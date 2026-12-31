//go:build !arm64 && !amd64

package p50

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p49"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32) int32 {
	Fn380(m, l0)
	return 0
}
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 20970
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aM + 107070
	fI = m.G16
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	fK = m.Env.PyErr_Format(m, fJ, aM+106450, b)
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
	Fn277(m, cf+20966, 659, cf+2009)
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
	Fn277(m, eY+20966, F, eY+2009)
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
	Fn277(m, eW+20966, a2, eW+2009)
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
	Fn277(m, c0+20966, 670, c0+2009)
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
	fl = Fn411(m, l3, l1+l2<<2, b+80, bb, b+64, l2, a9, fk+20970, bb)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aI + 20970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aI + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aI + 107070
	fv = m.G16
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = m.Env.PyErr_Format(m, fw, aI+106450, b+32)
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
	Fn277(m, dN+20966, 678, dN+2009)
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
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var kT, c, b, kU, kV, eA, kW, kX, kY, eB, kZ, cJ, k0, a5, eC, eD int32
	var k1, k2, k3, eE, eF, eG, k4, N, eH, k5, k6, eI, k7, k8, k9, cK int32
	var cL, eJ, eK, la, eL, cM, lb, eM, lc, ld, cN, le, eN, cO, lf, eO int32
	var lg, lh, cP, i, eP, li, cQ, lj, a6, eQ, eR, lk, ll, lm, eS, K int32
	var ln, eT, cR, lo, eU, lp, lq, aK, eV, lr, ls, cS, cT, eW, eX, eY int32
	var eZ, e0, a7, aL, e1, e2, z, e3, e4, e5, e6, e7, e8, e9, lt, lu int32
	var fa, fb, fc, fd, fe, bV, lv, ff, lw, cU, bW, bX, bY, fg, j, bZ int32
	var a8, O, lx, ly, fh, lz, cV, fi, cW, fj, fk, cX, cY, fl, fm, lA int32
	var lB, lC, fn, fo, lD, cZ, fp, lE, lF, lG, a9, c0, fq, fr, h, b0 int32
	var fs, lH, lI, ft, fu, b1, fv, lJ, c1, b2, fw, lK, c2, b3, fx, lL int32
	var fy, c3, fz, fA, ba, lM, lN, lO, lP, c4, fB, fC, fD, lQ, lR, lS int32
	var b4, fE, b5, fF, b6, fG, c5, fH, fI, fJ, fK, c6, fL, bb, bc, bd int32
	var be, fM, fN, s, fO, fP, lT, lU, bf, aa, c7, lV, fQ, ab, lW, aM int32
	var lX, bg, lY, lZ, fR, fS, fT, fU, fV, fW, fX, bh, bi, bj, bk, b7 int32
	var fY, fZ, c8, f0, f1, b8, f2, f3, b9, f4, f5, f6, l3, c9, l4, bl int32
	var f7, f8, l5, l6, l7, f9, d, g, bm, l8, ga, l9, ma, da, gb, mb int32
	var db, gc, dc, P, mc, md, me, mf, mg, ca, gd, ge, mh, gf, mi, cb int32
	var dd, gg, gh, gi, gj, gk, bn, gl, gm, de, df, dg, mj, mk, gn, gp int32
	var ml, dh, gq, mm, di, gr, dj, Q, mn, mo, mp, mq, mr, cc, gs, gt int32
	var ms, mt, mu, mv, mw, gu, mx, dk, dl, my, mz, mA, gv, mB, mC, dm int32
	var dn, mD, mE, gw, mF, mG, mH, gx, mI, do, cd, mJ, gy, mK, gz, mL int32
	var mM, mN, dp, ce, mO, gA, mP, gB, mQ, mR, R, mS, mT, mU, mV, mW int32
	var cf, gC, gD, dq, dr, U, gE, mX, mY, e, gF, gG, S, ds, gH, mZ int32
	var gI, dt, gJ, m0, gK, m1, du, m2, m3, gL, gM, k, dv, dw, gN, f int32
	var ac, m4, m5, l, gO, gP, m6, m7, gQ, gR, cg, gS, m8, gT, dx, gU int32
	var gV, bo, m9, na, nb, nc, dy, gW, gX, gY, nd, ne, nf, ch, gZ, dz int32
	var g0, dA, g1, g2, bp, bq, g3, g4, A, g5, g6, ng, dB, ad, br, g7 int32
	var nh, ni, g8, g9, ha, hb, hc, bs, bt, ci, hd, he, cj, hf, hg, hh int32
	var ck, hi, hj, hk, nj, nk, aN, dC, hl, hm, hn, nl, nm, nn, no, np int32
	var nq, nr, ns, ho, hp, hq, hr, hs, ht, hu, hv, hw, nt, aO, B, hx int32
	var hy, dD, hz, nu, nv, hA, bu, nw, ae, nx, L, hB, ny, nz, nA, bv int32
	var dE, hC, dF, hD, hE, hF, hG, bw, hH, hI, dG, dH, dI, nB, nC, dJ int32
	var hJ, nD, nE, dK, hK, nF, nG, bx, hL, cl, hM, nH, E, hN, nI, nJ int32
	var hO, dL, nK, hP, hQ, nL, nM, nN, nO, nP, nQ, nR, nS, hR, hS, nT int32
	var x, hT, cm, hU, hV, hW, hX, nU, nV, nW, nX, cn, hY, hZ, co, h0 int32
	var h1, V, h2, nY, nZ, h3, dM, n0, h4, h5, n1, n2, n3, n4, n5, n6 int32
	var n7, n8, h6, h7, n9, y, h8, dN, cp, h9, ia, ib, ic, oa, ob, oc int32
	var od, cq, id, ie, cr, ig, ih, dO, oe, af, ii, ij, of, dP, og, by int32
	var ik, il, oh, oi, oj, im, ag, in, io, ip, iq, ir, dQ, aP, ok, W int32
	var is, ol, dR, om, bz, it, iu, on, oo, op, iv, ah, iw, ix, iy, iz int32
	var iA, cs, oq, ai, iB, iC, or, dS, os, bA, iD, iE, ot, ou, ov, iF int32
	var aj, iG, iH, iI, iJ, iK, dT, aQ, ow, X, iL, ox, dU, oy, bB, iM int32
	var iN, oz, oA, oB, iO, ak, iP, iQ, iR, iS, iT, dV, oC, al, iU, iV int32
	var oD, dW, oE, bC, iW, iX, oF, oG, oH, iY, am, iZ, i0, i1, i2, i3 int32
	var i4, oI, dX, oJ, bD, i5, i6, oK, oL, oM, i7, F, dY, dZ, oN, aR int32
	var i8, i9, oO, bE, oP, oQ, bF, bG, ja, jb, d0, d1, jc, jd, an, Y int32
	var ct, cu, oR, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, d2, cv, jo int32
	var jp, jq, oS, d3, oT, bH, jr, js, oU, oV, oW, jt, G, d4, d5, oX int32
	var aS, ju, oY, bI, oZ, o0, bJ, bK, jv, jw, d6, d7, jx, jy, Z, ao int32
	var cw, cx, o1, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, bL, cy, jJ int32
	var jK, H, o2, o3, o4, jL, d8, jM, jN, jO, o5, o6, o7, o8, o9, jP int32
	var d9, pa, pb, bM, jQ, T, cz, jR, jS, jT, jU, pc, pd, pe, pf, bN int32
	var jV, jW, jX, bO, ea, jY, pg, jZ, eb, j0, ph, j1, cA, j2, j3, j4 int32
	var j5, ec, ed, ee, ef, eg, j6, j7, j8, eh, ei, ej, j9, ka, cB, cC int32
	var cD, cE, kb, t, u, v, w, ek, el, em, en, eo, kc, kd, ke, pi int32
	var kf, kg, pj, pk, pl, ep, cF, cG, bP, bQ, kh, ki, kj, eq, pm, pn int32
	var po, pp, pq, er, o, n, p, q, r, kk, kl, es, et, eu, ev, km int32
	var kn, ko, kp, kq, kr, ks, ap, aq, ar, as, at, au, av, aw, ax, ay int32
	var az, kt, ku, kv, bR, kw, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, kx, ky, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, C, I, D, J, ew, pr int32
	var kL, bS, cH, cI, ex, ey int32
	var ps, pt, bT, bU, pu, pv, pw float64
	var px, py, kM, kN, pz, pA, kO, kP, pB, pC, kQ, kR, pD, pE, kS, ez int64
	_, _, _, _, _, _ = lP, lS, nc, nf, pl, pq
	kT = m.G0
	c = kT - 112
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	kU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch kU {
	case 0:
		goto bE
	case 1:
		goto bF
	default:
		ex = c
		ey = 0
	}
ah:
	m.G0 = ex + 112
	return ey
l:
	*(*int32)(unsafe.Add(a, uint32(bS)+56)) = -1
	Fn294(m, bS)
	a = m.M
	ex = cH
	ey = cI
	goto ah
e:
	ew = 0
	pr = *(*int32)(unsafe.Add(a, uint32(I)+88))
	if pr == ew {
		bS = C
		cH = D
		cI = ew
		goto l
	}
	kL = m.G1
	Fn475(m)
	a = m.M
	Fn277(m, kL+15994, J, kL+2009)
	a = m.M
	bS = C
	cH = D
	cI = ew
	goto l
m:
	if aJ == 0 {
		goto x
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kz {
		goto x
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kA
	if kA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
x:
	if aF == 0 {
		goto y
	}
	kB = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < kB {
		goto y
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = kC
	if kC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
y:
	if aH == 0 {
		goto z
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < kD {
		goto z
	}
	kE = kD + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = kE
	if kE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
z:
	if aC == 0 {
		goto A
	}
	kF = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < kF {
		goto A
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = kG
	if kG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
A:
	if aI == 0 {
		goto B
	}
	kH = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < kH {
		goto B
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = kI
	if kI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
B:
	if aG == 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < kJ {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = kK
	if kK != 0 {
		C = aA
		I = aB
		D = aD
		J = aE
		goto e
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	C = aA
	I = aB
	D = aD
	J = aE
	goto e
n:
	kx = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < kx {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = ky
	if ky != 0 {
		aA = aU
		aB = aV
		aC = aW
		aD = aX
		aE = aY
		aF = aZ
		aG = a1
		aH = a2
		aI = a3
		aJ = a4
		goto m
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	aA = aU
	aB = aV
	aC = aW
	aD = aX
	aE = aY
	aF = aZ
	aG = a1
	aH = a2
	aI = a3
	aJ = a4
	goto m
ai:
	aT = 0
	aU = l0
	aV = l1
	aW = aT
	aX = c
	aY = kw
	aZ = aT
	a0 = i
	a1 = aT
	a2 = aT
	a3 = aT
	a4 = aT
	goto n
aj:
	kw = 1018
	goto ai
ak:
	bR = 0
	aU = l0
	aV = l1
	aW = bR
	aX = c
	aY = kt
	aZ = ku
	a0 = kv
	a1 = bR
	a2 = bR
	a3 = bR
	a4 = bR
	goto n
g:
	if av == 0 {
		aA = ap
		aB = aq
		aC = ar
		aD = as
		aE = at
		aF = au
		aG = aw
		aH = ax
		aI = ay
		aJ = az
		goto m
	}
	aU = ap
	aV = aq
	aW = ar
	aX = as
	aY = at
	aZ = au
	a0 = av
	a1 = aw
	a2 = ax
	a3 = ay
	a4 = az
	goto n
al:
	ks = 0
	ap = l0
	aq = l1
	ar = km
	as = c
	at = kn
	au = ko
	av = kp
	aw = ks
	ax = kq
	ay = ks
	az = kr
	goto g
C:
	ev = 0
	km = ev
	kn = es
	ko = et
	kp = eu
	kq = ev
	kr = ev
	goto al
am:
	es = 1018
	et = j
	eu = i
	goto C
c:
	kk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < kk {
		goto an
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = kl
	if kl != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
an:
	km = o
	kn = p
	ko = q
	kp = r
	kq = 0
	kr = 0
	goto al
D:
	o = 0
	n = er
	p = 1018
	q = j
	r = i
	goto c
o:
	kh = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < kh {
		goto ao
	}
	ki = kh + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ki
	if ki != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ao:
	kj = 1018
	eq = 0
	pm = Fn281(m)
	a = m.M
	if pm == eq {
		goto bG
	}
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
ap:
	es = 1019
	et = j
	eu = i
	goto C
E:
	o = 0
	n = d
	p = 1019
	q = j
	r = i
	goto c
F:
	gN = c + 96 | 4
	f = dv
	ac = dw
p:
	m4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if m4 <= ac {
		goto bH
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	l = *(*int32)(unsafe.Add(a, uint32(m5+ac<<2)))
	gO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < gO {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = gO + 1
bI:
	gP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	m6 = m.G13
	if gP == m6 {
		goto bJ
	}
	m7 = m.G11
	if gP != m7 {
		goto bK
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gQ != 2 {
		bo = gQ
		goto aq
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < gS {
		gT = gR
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(cg))) = gS + 1
	m8 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gT = m8
bL:
	dx = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(dx)))
	if gU <= 1073741823 {
		dA = dx
		g1 = gU
		g2 = cg
		goto ar
	}
	bp = dx
	bq = cg
as:
	g3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g3 {
		bs = bp
		bt = bq
		goto q
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g4
	if g4 == 0 {
		ha = bp
		hb = l
		hc = bq
		goto at
	}
	bs = bp
	bt = bq
q:
	ci = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bt
	if ci == 0 {
		goto G
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < hd {
		goto G
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = he
	if he != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
G:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bs
	if cj == 0 {
		goto H
	}
	hf = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < hf {
		goto H
	}
	hg = hf + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = hg
	if hg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
H:
	hh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hh {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = hh + 1
bM:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	if ck == 0 {
		goto I
	}
	hi = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < hi {
		goto I
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = hj
	if hj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
I:
	hk = *(*int32)(unsafe.Add(a, uint32(f)+4))
	nj = m.G27
	nk = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[19])))
	if hk != nj {
		goto bN
	}
	dC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dC&1 == 0 {
		goto bO
	}
	hl = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hl {
		B = aN
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = hl + 1
	B = aN
au:
	hx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hx {
		goto av
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hy
	if hy != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
av:
	dD = 0
	hz = 1021
	nu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	nv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hA = Fn440(m, nu, nv)
	a = m.M
	if hA < dD {
		cD = hz
		cE = dD
		goto r
	}
	bu = ac + 1
	if hA == 0 {
		f = B
		ac = bu
		goto p
	}
	nw = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(nw)+uint32(_consts[20])))
	nx = m.G5
	L = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if ae == nx {
		goto aw
	}
	if L == ae {
		E = L
		goto J
	}
	hB = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ny = m.G25
	if hB != ny {
		goto bP
	}
	nz = Fn517(m, L, ae)
	a = m.M
	dK = nz
bQ:
	hK = 0
	if dK < hK {
		ef = hz
		eg = hK
		goto K
	}
	hM = dK
bR:
	if hM == 0 {
		f = B
		ac = bu
		goto p
	}
	nH = *(*int32)(unsafe.Add(a, uint32(b)+36))
	E = nH
J:
	hN = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nI = m.G27
	nJ = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(nJ)+uint32(_consts[19])))
	if hN != nI {
		goto bS
	}
	dL = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if dL&1 == 0 {
		goto bT
	}
	nK = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	x = nK
i:
	if x != 0 {
		goto bU
	}
	hT = 0
	t = hT
	u = 1022
	v = dD
	w = hT
d:
	ek = t
	el = u
	em = v
	en = 0
	eo = w
ax:
	aU = l0
	aV = l1
	aW = ek
	aX = c
	aY = el
	aZ = k
	a0 = B
	a1 = 0
	a2 = em
	a3 = en
	a4 = eo
	goto n
L:
	eH = *(*int32)(unsafe.Add(a, uint32(N)+4))
	k5 = m.G9
	k6 = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[21])))
	if eH == k5 {
		goto bV
	}
	k7 = m.G10
	if eH != k7 {
		goto bW
	}
bV:
	k8 = Fn260(m, N, eI)
	a = m.M
	cK = k8
bX:
	if cK != 0 {
		goto bY
	}
	cL = 0
	o = cL
	n = N
	p = 1014
	q = cL
	r = cL
	goto c
bF:
	eF = *(*int32)(unsafe.Add(a, uint32(b)+72))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = 0
	if l2 == 0 {
		goto bZ
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	k = eF
	dv = eG
	dw = k4
	goto F
bE:
	kV = m.G5
	if l2 == kV {
		goto b0
	}
	eA = 1007
	if l2 == 0 {
		C = l0
		I = l1
		D = c
		J = eA
		goto e
	}
	kW = m.G1
	kX = m.G16
	kY = *(*int32)(unsafe.Add(a, uint32(kX)))
	m.Env.PyErr_SetString(m, kY, kW+38840)
	a = m.M
	C = l0
	I = l1
	D = c
	J = eA
	goto e
b0:
	eB = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[3])))
	cJ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[22])))
	k0 = *(*int32)(unsafe.Add(a, uint32(cJ)+12))
	a5 = m.Env.X_PyDict_GetItem_KnownHash(m, kZ, cJ, k0)
	a = m.M
	if a5 == 0 {
		goto b1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < eC {
		N = a5
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = eC + 1
	N = a5
	goto L
b1:
	eD = m.Env.PyErr_Occurred(m)
	a = m.M
	if eD == 0 {
		goto ay
	}
	k1 = m.G20
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)))
	k3 = m.Env.PyErr_GivenExceptionMatches(m, eD, k2)
	a = m.M
	if k3 != 0 {
		goto b2
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
ay:
	eE = Fn278(m, cJ)
	a = m.M
	if eE != 0 {
		N = eE
		goto L
	}
	C = l0
	I = l1
	D = c
	J = 1014
	goto e
b2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ay
bZ:
	es = 1031
	et = eF
	eu = eG
	goto C
bW:
	k9 = m.Env.PyObject_GetItem(m, N, eI)
	a = m.M
	cK = k9
	goto bX
bY:
	eJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < eJ {
		goto az
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = eK
	if eK != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cK
	la = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[6])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lb = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(lb)+72))
	if eM == 0 {
		goto b3
	}
	lc = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, cM, eL)
	a = m.M
	cN = lc
b4:
	if cN != 0 {
		goto b5
	}
	C = l0
	I = l1
	D = c
	J = 1016
	goto e
b3:
	ld = m.Env.PyObject_GetAttr(m, cM, eL)
	a = m.M
	cN = ld
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	le = m.G1
	eN = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[13])))
	cO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lf = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if eO == 0 {
		goto b6
	}
	lg = m.T0[eO].(func(*base.Module, int32, int32) int32)(m, cO, eN)
	a = m.M
	cP = lg
b7:
	if cP != 0 {
		goto b8
	}
	C = l0
	I = l1
	D = c
	J = 1017
	goto e
b6:
	lh = m.Env.PyObject_GetAttr(m, cO, eN)
	a = m.M
	cP = lh
	goto b7
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cP
	i = m.Env.PyList_New(m, int32(0))
	a = m.M
	if i == 0 {
		C = l0
		I = l1
		D = c
		J = 1018
		goto e
	}
	eP = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[3])))
	cQ = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[23])))
	lj = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	a6 = m.Env.X_PyDict_GetItem_KnownHash(m, li, cQ, lj)
	a = m.M
	if a6 == 0 {
		goto b9
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < eQ {
		K = a6
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(a6))) = eQ + 1
	K = a6
aA:
	ln = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[8])))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lo = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	eU = *(*int32)(unsafe.Add(a, uint32(lo)+72))
	if eU == 0 {
		goto ca
	}
	lp = m.T0[eU].(func(*base.Module, int32, int32) int32)(m, cR, eT)
	a = m.M
	aK = lp
cb:
	eV = 1018
	if aK == 0 {
		kt = eV
		ku = K
		kv = i
		goto ak
	}
	lr = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ls = m.G32
	if lr == ls {
		goto cc
	}
	e0 = c + 100
	a7 = K
	aL = 0
	e1 = -2147483647
cd:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aL
	e2 = 0
	z = Fn261(m, a7, e0, e1, e2)
	a = m.M
	if aL == e2 {
		goto M
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < e3 {
		goto M
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = e4
	if e4 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
M:
	e5 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < e5 {
		goto aB
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = e6
	if e6 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aB:
	e7 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < e7 {
		goto aC
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = e8
	if e8 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aC:
	if z == 0 {
		kw = eV
		goto ai
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	lt = m.G11
	if e9 == lt {
		goto ce
	}
	lu = m.G13
	if e9 != lu {
		goto cf
	}
ce:
	fa = *(*int32)(unsafe.Add(a, uint32(z)))
	if fa <= 1073741823 {
		goto cg
	}
	j = z
	bZ = 0
	a8 = 0
N:
	O = bZ
O:
	if a8 != 0 {
		goto ch
	}
	lx = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ly = m.G11
	fh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if lx != ly {
		goto ci
	}
	if fh <= O {
		goto s
	}
	lz = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(lz+O<<2)))
	fi = *(*int32)(unsafe.Add(a, uint32(cV)))
	if fi < 1073741824 {
		fk = fi
		cX = cV
		goto aD
	}
	cY = cV
aE:
	h = cY
	b0 = O + 1
cj:
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lH = m.G13
	if fs == lH {
		goto ck
	}
	lI = m.G11
	if fs != lI {
		goto cl
	}
	ft = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ft != 4 {
		ba = ft
		goto aF
	}
	fu = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b1 = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < fv {
		c1 = fu
		goto cm
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = fv + 1
	lJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c1 = lJ
cm:
	b2 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	fw = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < fw {
		c2 = c1
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(b2))) = fw + 1
	lK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c2 = lK
cn:
	b3 = *(*int32)(unsafe.Add(a, uint32(c2)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < fx {
		fy = c2
		goto co
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = fx + 1
	lL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fy = lL
co:
	c3 = *(*int32)(unsafe.Add(a, uint32(fy)+12))
	fz = *(*int32)(unsafe.Add(a, uint32(c3)))
	if fz <= 1073741823 {
		fI = b3
		fJ = fz
		fK = b1
		c6 = c3
		fL = b2
		goto aG
	}
	bb = b3
	bc = b1
	bd = c3
	be = b2
aH:
	fM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fM {
		bh = bb
		bi = bc
		bj = bd
		bk = be
		goto t
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fN
	if fN == 0 {
		fT = bb
		fU = h
		fV = bc
		fW = bd
		fX = be
		goto aI
	}
	bh = bb
	bi = bc
	bj = bd
	bk = be
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bi
	if b7 == 0 {
		goto P
	}
	fY = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < fY {
		goto P
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(b7))) = fZ
	if fZ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, b7)
	a = m.M
P:
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	f0 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < f0 {
		goto aJ
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = f1
	if f1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
aJ:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bh
	if b8 == 0 {
		goto Q
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < f2 {
		goto Q
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = f3
	if f3 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Q:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bj
	if b9 == 0 {
		goto R
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < f4 {
		goto R
	}
	f5 = f4 + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = f5
	if f5 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
R:
	f6 = m.G1
	l3 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[3])))
	c9 = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[24])))
	l4 = *(*int32)(unsafe.Add(a, uint32(c9)+12))
	bl = m.Env.X_PyDict_GetItem_KnownHash(m, l3, c9, l4)
	a = m.M
	if bl == 0 {
		goto cp
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < f7 {
		d = bl
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = f7 + 1
	d = bl
aK:
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l8 = m.G25
	if bm != l8 {
		goto cq
	}
	ga = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l9 = m.G25
	if ga != l9 {
		goto cr
	}
	ps = *(*float64)(unsafe.Add(a, uint32(g)+8))
	pt = *(*float64)(unsafe.Add(a, uint32(d)+8))
	if base.F64_eq(ps, pt) != 0 {
		goto b
	}
	e = 1
a:
	gF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gF {
		goto aL
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gG
	if gG != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aL:
	if e == 0 {
		O = b0
		goto O
	}
	S = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if S == 0 {
		goto am
	}
	ds = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gH = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < gH {
		gI = ds
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = gH + 1
	mZ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	gI = mZ
cs:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = gI
	dt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < gJ {
		gK = dt
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(dt))) = gJ + 1
	m0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gK = m0
ct:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gK
	m1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	du = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if m1 <= du {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = du + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(m2+du<<2))) = S
	O = b0
	goto O
b9:
	eR = m.Env.PyErr_Occurred(m)
	a = m.M
	if eR == 0 {
		goto cv
	}
	lk = m.G20
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_GivenExceptionMatches(m, eR, ll)
	a = m.M
	if lm == 0 {
		goto aj
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cv:
	eS = Fn278(m, cQ)
	a = m.M
	if eS == 0 {
		goto aj
	}
	K = eS
	goto aA
ca:
	lq = m.Env.PyObject_GetAttr(m, cR, eT)
	a = m.M
	aK = lq
	goto cb
cc:
	cS = *(*int32)(unsafe.Add(a, uint32(K)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(K)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < eW {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = eW + 1
cw:
	eX = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < eX {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = eX + 1
cx:
	eY = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aM:
	e0 = c + 96
	a7 = cS
	aL = cT
	e1 = 2
	goto cd
aN:
	if 1073741823 < cU {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	fg = cU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = fg
	if fg != 0 {
		j = bW
		bZ = bX
		a8 = bY
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = bW
	bZ = bX
	a8 = bY
	goto N
cf:
	fd = 1018
	fe = 0
	bV = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if bV != 0 {
		goto cy
	}
	o = fe
	n = z
	p = fd
	q = 0
	r = i
	goto c
cg:
	fb = fa + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = fb
	fc = 0
	cU = fb
	bW = z
	bX = fc
	bY = fc
	goto aN
cy:
	lv = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	ff = *(*int32)(unsafe.Add(a, uint32(lv)+112))
	if ff == 0 {
		o = fe
		n = z
		p = fd
		q = bV
		r = i
		goto c
	}
	lw = *(*int32)(unsafe.Add(a, uint32(z)))
	cU = lw
	bW = bV
	bX = -1
	bY = ff
	goto aN
s:
	fn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fn {
		goto aO
	}
	fo = fn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fo
	if fo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	lD = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(lD)+uint32(_consts[9])))
	fp = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if fp <= 1073741823 {
		goto cz
	}
	a9 = i
	c0 = cZ
cA:
	fq = 0
	fr = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < fr {
		k = a9
		dv = c0
		dw = fq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = fr + 1
	k = a9
	dv = c0
	dw = fq
	goto F
ch:
	fl = m.T0[a8].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if fl != 0 {
		h = fl
		b0 = O
		goto cj
	}
	fm = m.Env.PyErr_Occurred(m)
	a = m.M
	if fm == 0 {
		goto s
	}
	lA = m.G15
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = Fn276(m, fm, lB)
	a = m.M
	if lC == 0 {
		goto am
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
aD:
	*(*int32)(unsafe.Add(a, uint32(cX))) = fk + 1
	cY = cX
	goto aE
ci:
	if fh <= O {
		goto s
	}
	cW = *(*int32)(unsafe.Add(a, uint32(j+16+O<<2)))
	fj = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < fj {
		cY = cW
		goto aE
	}
	fk = fj
	cX = cW
	goto aD
cz:
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fp + 1
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+uint32(_consts[9])))
	lG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a9 = lG
	c0 = lF
	goto cA
aI:
	m.Env.X_Py_Dealloc(m, fU)
	a = m.M
	bh = fT
	bi = fV
	bj = fW
	bk = fX
	goto t
cl:
	s = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if s == 0 {
		er = h
		goto D
	}
	fO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < fO {
		goto aP
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = fP
	if fP != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aP:
	lT = m.G1
	lU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(lU)+112))
	aa = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aa != 0 {
		goto cB
	}
	c7 = 0
	cF = lT + 29262
	cG = c7
	bP = c7
	bQ = c7
	goto o
aG:
	*(*int32)(unsafe.Add(a, uint32(c6))) = fJ + 1
	bb = fI
	bc = fK
	bd = c6
	be = fL
	goto aH
cC:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fE = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < fE {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = fE + 1
cD:
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	fF = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < fF {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(b5))) = fF + 1
cE:
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	fG = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < fG {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(b6))) = fG + 1
cF:
	c5 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	fH = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741824 <= fH {
		bb = b6
		bc = b4
		bd = c5
		be = b5
		goto aH
	}
	fI = b6
	fJ = fH
	fK = b4
	c6 = c5
	fL = b5
	goto aG
aF:
	if ba < 5 {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 4
	lM = m.G1
	lN = m.G34
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = m.Env.PyErr_Format(m, lO, lM+106534, c)
	a = m.M
	er = h
	goto D
ck:
	fA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fA == 4 {
		goto cC
	}
	ba = fA
	goto aF
cG:
	c4 = 0
	fB = 1018
	if ba < c4 {
		o = c4
		n = h
		p = fB
		q = j
		r = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ba
	fC = m.G1
	if ba == 1 {
		goto cH
	}
	fD = 29262
cI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fC + fD
	lQ = m.G34
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lS = m.Env.PyErr_Format(m, lR, fC+55352, c+16)
	a = m.M
	o = c4
	n = h
	p = fB
	q = j
	r = i
	goto c
cH:
	fD = 107070
	goto cI
cB:
	lV = m.G1
	fQ = 0
	ab = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if ab == 0 {
		cF = lV + 107070
		cG = 1
		bP = 0
		bQ = fQ
		goto o
	}
	lW = m.G1
	aM = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aM == 0 {
		cF = lW + 29262
		cG = 2
		bP = ab
		bQ = fQ
		goto o
	}
	lX = m.G1
	bg = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if bg == 0 {
		cF = lX + 29262
		cG = 3
		bP = ab
		bQ = aM
		goto o
	}
	lY = m.T0[bf].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	lZ = Fn409(m, lY, 4)
	a = m.M
	if !(0 <= lZ) {
		ap = l0
		aq = l1
		ar = aM
		as = c
		at = 1018
		au = j
		av = i
		aw = s
		ax = aa
		ay = bg
		az = ab
		goto g
	}
	fR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fR {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fS
	if fS != 0 {
		bh = aM
		bi = aa
		bj = bg
		bk = ab
		goto t
	}
	fT = aM
	fU = s
	fV = aa
	fW = bg
	fX = ab
	goto aI
cp:
	f8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if f8 == 0 {
		goto cJ
	}
	l5 = m.G20
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	l7 = m.Env.PyErr_GivenExceptionMatches(m, f8, l6)
	a = m.M
	if l7 == 0 {
		goto ap
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cJ:
	f9 = Fn278(m, c9)
	a = m.M
	if f9 == 0 {
		goto ap
	}
	d = f9
	goto aK
cK:
	mX = *(*int32)(unsafe.Add(a, uint32(g)+12))
	mY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	e = base.B2i32(mX-mY != 0)
	goto a
f:
	gE = 0
	if gE <= U {
		e = U
		goto a
	}
	o = gE
	n = d
	p = 1019
	q = j
	r = i
	goto c
S:
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
	U = dr
	goto f
h:
	R = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if R == 0 {
		goto E
	}
	mS = m.G26
	if R == mS {
		goto aQ
	}
	mT = m.G14
	if R == mT {
		goto aQ
	}
	mU = m.G5
	if R != mU {
		goto cL
	}
aQ:
	mV = m.G26
	cf = base.B2i32(R == mV)
cM:
	gC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < gC {
		U = cf
		goto f
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gD
	if gD != 0 {
		U = cf
		goto f
	}
	dq = R
	dr = cf
	goto S
b:
	e = 0
	goto a
cq:
	mh = m.G27
	if bm != mh {
		goto cN
	}
	if g == d {
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mi = m.G27
	if gf != mi {
		goto cO
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cb != dd {
		goto cP
	}
	bn = int32(uint32(cb) >> 3)
cQ:
	if bn != 0 {
		goto cR
	}
	e = 0
	goto a
cr:
	ma = m.G27
	if ga != ma {
		goto h
	}
	bT = *(*float64)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(da) {
		goto cS
	}
	gb = 1
	mb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if base.F64_ne(bT, base.F64_convert_i32_s(mb*(gb-da&3))) != 0 {
		e = gb
		goto a
	}
	goto b
cS:
	db = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bT)<<1) {
		e = db
		goto a
	}
	gc = da & 3
	if base.F64_ge(bT, float64(0)) == 0 {
		goto cT
	}
	dc = 1
	if uint32(dc) < uint32(gc) {
		e = dc
		goto a
	}
	if base.F64_lt(bT, float64(1.073741824e+09)) != 0 {
		e = dc
		goto a
	}
cU:
	P = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if P == 0 {
		goto E
	}
	mc = m.G26
	if P == mc {
		goto aR
	}
	md = m.G14
	if P == md {
		goto aR
	}
	me = m.G5
	if P != me {
		goto cV
	}
aR:
	mf = m.G26
	ca = base.B2i32(P == mf)
cW:
	gd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < gd {
		U = ca
		goto f
	}
	ge = gd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ge
	if ge == 0 {
		dq = P
		dr = ca
		goto S
	}
	U = ca
	goto f
cT:
	if gc == 0 {
		e = db
		goto a
	}
	if base.F64_gt(bT, float64(-1.073741824e+09)) != 0 {
		e = db
		goto a
	}
	goto cU
cV:
	mg = m.Env.PyObject_IsTrue(m, P)
	a = m.M
	ca = mg
	goto cW
cN:
	ms = m.G33
	if bm != ms {
		goto cX
	}
	if g == d {
		goto b
	}
	mt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mu = m.G33
	if mt != mu {
		goto h
	}
	mv = m.Env.PyUnicode_Equal(m, g, d)
	a = m.M
	e = base.B2i32(mv == 0)
	goto a
cO:
	ml = m.G25
	if gf != ml {
		goto h
	}
	bU = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(dh) {
		goto cY
	}
	gq = 1
	mm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if base.F64_ne(bU, base.F64_convert_i32_s(mm*(gq-dh&3))) != 0 {
		e = gq
		goto a
	}
	goto b
cP:
	gg = 3
	gh = cb & gg
	if gh != dd&gg {
		e = 1
		goto a
	}
	gi = 1
	gj = 3
	gk = int32(uint32(cb) >> (uint(gj) % 32))
	if base.B2i32(gk-int32(uint32(dd)>>(uint(gj)%32)) != 0)&base.B2i32(gh != gi) != 0 {
		e = gi
		goto a
	}
	bn = gk
	goto cQ
cR:
	if bn == 1 {
		goto cK
	}
	gl = bn << 2
	gm = 8
	de = g + gl + gm
	df = d + gl + gm
	dg = bn
cZ:
	mj = *(*int32)(unsafe.Add(a, uint32(de)))
	mk = *(*int32)(unsafe.Add(a, uint32(df)))
	gn = mj - mk
	if uint32(dg) < 2 {
		goto c0
	}
	gp = -4
	if gn == 0 {
		de = de + gp
		df = df + gp
		dg = dg + -1
		goto cZ
	}
c0:
	e = base.B2i32(gn != 0)
	goto a
cY:
	di = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(bU)<<1) {
		e = di
		goto a
	}
	gr = dh & 3
	if base.F64_ge(bU, float64(0)) == 0 {
		goto c1
	}
	dj = 1
	if uint32(dj) < uint32(gr) {
		e = dj
		goto a
	}
	if base.F64_lt(bU, float64(1.073741824e+09)) != 0 {
		e = dj
		goto a
	}
c2:
	Q = m.Env.PyObject_RichCompare(m, g, d, int32(3))
	a = m.M
	if Q == 0 {
		goto E
	}
	mn = m.G26
	if Q == mn {
		goto aS
	}
	mo = m.G14
	if Q == mo {
		goto aS
	}
	mp = m.G5
	if Q != mp {
		goto c3
	}
aS:
	mq = m.G26
	cc = base.B2i32(Q == mq)
c4:
	gs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < gs {
		U = cc
		goto f
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = gt
	if gt == 0 {
		dq = Q
		dr = cc
		goto S
	}
	U = cc
	goto f
c1:
	if gr == 0 {
		e = di
		goto a
	}
	if base.F64_gt(bU, float64(-1.073741824e+09)) != 0 {
		e = di
		goto a
	}
	goto c2
c3:
	mr = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	cc = mr
	goto c4
cX:
	mw = m.G42
	if bm != mw {
		goto c5
	}
	if g == d {
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mx = m.G42
	if gu != mx {
		goto c6
	}
	dk = 1
	dl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	my = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dl != my {
		e = dk
		goto a
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if mz != mA {
		e = dk
		goto a
	}
	if dl == 1 {
		goto b
	}
	gv = 16
	mB = m.Env.Memcmp(m, g+gv, d+gv, dl)
	a = m.M
	if mB != 0 {
		e = dk
		goto a
	}
	goto b
c5:
	mH = m.G38
	if bm != mH {
		goto h
	}
	if g == d {
		goto b
	}
	gx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mI = m.G38
	if gx != mI {
		goto c7
	}
	do = 1
	cd = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cd != mJ {
		e = do
		goto a
	}
	if cd == 0 {
		goto b
	}
	gy = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(gy))))
	gz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(gz))))
	if mK != mL {
		e = do
		goto a
	}
	if cd == 1 {
		goto b
	}
	mM = m.Env.Memcmp(m, gy, gz, cd)
	a = m.M
	if mM == 0 {
		goto b
	}
	e = do
	goto a
c6:
	mC = m.G38
	if gu != mC {
		goto h
	}
	dm = 1
	dn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dn != mD {
		e = dm
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	gw = *(*int32)(unsafe.Add(a, uint32(d)+20))
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(gw))))
	if mE != mF {
		e = dm
		goto a
	}
	if dn == 1 {
		goto b
	}
	mG = m.Env.Memcmp(m, g+16, gw, dn)
	a = m.M
	if mG != 0 {
		e = dm
		goto a
	}
	goto b
c7:
	mN = m.G42
	if gx != mN {
		goto h
	}
	dp = 1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+8))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ce != mO {
		e = dp
		goto a
	}
	if ce == 0 {
		goto b
	}
	gA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(gA))))
	gB = d + 16
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(gB))))
	if mP != mQ {
		e = dp
		goto a
	}
	if ce == 1 {
		goto b
	}
	mR = m.Env.Memcmp(m, gA, gB, ce)
	a = m.M
	if mR != 0 {
		e = dp
		goto a
	}
	goto b
cL:
	mW = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	cf = mW
	goto cM
cu:
	m3 = m.Env.PyList_Append(m, i, S)
	a = m.M
	gL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gL {
		goto aT
	}
	gM = gL + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gM
	if gM != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aT:
	if m3 == 0 {
		O = b0
		goto O
	}
	er = S
	goto D
aU:
	kd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < kd {
		goto aV
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ke
	if ke != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aV:
	pi = Fn281(m)
	a = m.M
	if pi != 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kc
	kf = m.G1
	if ad != 0 {
		goto c9
	}
	kg = 29262
da:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = kf + kg
	pj = m.G34
	pk = *(*int32)(unsafe.Add(a, uint32(pj)))
	pl = m.Env.PyErr_Format(m, pk, kf+55352, c+80)
	a = m.M
c8:
	ep = 0
	ap = l0
	aq = l1
	ar = ep
	as = c
	at = 1020
	au = k
	av = f
	aw = ep
	ax = 0
	ay = ad
	az = ep
	goto g
r:
	kb = 0
	t = kb
	u = cD
	v = cE
	w = kb
	goto d
u:
	o = 0
	n = cB
	p = cC
	q = k
	r = B
	goto c
aW:
	cB = af
	cC = 1024
	goto u
aX:
	o = j9
	n = ka
	p = 1024
	q = k
	r = B
	goto c
T:
	t = eh
	u = ei
	v = ej
	w = 0
	goto d
aY:
	cB = ai
	cC = 1025
	goto u
aZ:
	o = j7
	n = j8
	p = 1025
	q = k
	r = B
	goto c
K:
	j6 = 0
	t = j6
	u = ef
	v = j6
	w = eg
	goto d
U:
	t = ec
	u = ed
	v = 0
	w = ee
	goto d
a0:
	cB = al
	cC = 1026
	goto u
db:
	i4 = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[3])))
	dX = *(*int32)(unsafe.Add(a, uint32(i4)+uint32(_consts[25])))
	oJ = *(*int32)(unsafe.Add(a, uint32(dX)+12))
	bD = m.Env.X_PyDict_GetItem_KnownHash(m, oI, dX, oJ)
	a = m.M
	if bD == 0 {
		goto dc
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i5 {
		F = bD
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bD))) = i5 + 1
	F = bD
a1:
	dY = 1027
	dZ = 0
	oN = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aR = Fn434(m, oN, dZ, dZ)
	a = m.M
	if aR != 0 {
		goto dd
	}
	i8 = 0
	ek = i8
	el = dY
	em = dZ
	en = F
	eo = i8
	goto ax
j:
	if aO != 0 {
		B = aO
		goto au
	}
	kt = 1020
	ku = k
	kv = f
	goto ak
de:
	hv = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if hm != 0 {
		goto df
	}
	hw = hv
dg:
	nt = m.Env.PyLong_FromLong(m, hw+1)
	a = m.M
	aO = nt
	goto j
bH:
	ho = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ho {
		goto a2
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = hp
	if hp != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
a2:
	hq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hq {
		goto a3
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hr
	if hr != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a3:
	hs = m.G5
	ht = *(*int32)(unsafe.Add(a, uint32(hs)))
	if 1073741823 < ht {
		bS = l0
		cH = c
		cI = hs
		goto l
	}
	hu = m.G5
	*(*int32)(unsafe.Add(a, uint32(hu))) = ht + 1
	bS = l0
	cH = c
	cI = hu
	goto l
at:
	m.Env.X_Py_Dealloc(m, hb)
	a = m.M
	bs = ha
	bt = hc
	goto q
dh:
	g5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < g5 {
		goto a4
	}
	g6 = g5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = g6
	if g6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
a4:
	ng = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(ng)+112))
	ad = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if ad != 0 {
		goto di
	}
	kc = 0
	goto aU
a5:
	o = 0
	n = l
	p = 1020
	q = k
	r = f
	goto c
bK:
	A = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if A != 0 {
		goto dh
	}
	goto a5
ar:
	*(*int32)(unsafe.Add(a, uint32(dA))) = g1 + 1
	bp = dA
	bq = g2
	goto as
dj:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < gZ {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(ch))) = gZ + 1
dk:
	dz = *(*int32)(unsafe.Add(a, uint32(l)+20))
	g0 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741824 <= g0 {
		bp = dz
		bq = ch
		goto as
	}
	dA = dz
	g1 = g0
	g2 = ch
	goto ar
aq:
	if bo < 3 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 2
	m9 = m.G1
	na = m.G34
	nb = *(*int32)(unsafe.Add(a, uint32(na)))
	nc = m.Env.PyErr_Format(m, nb, m9+106534, c+48)
	a = m.M
	goto a5
bJ:
	gV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if gV == 2 {
		goto dj
	}
	bo = gV
	goto aq
dl:
	dy = 0
	gW = 1020
	if bo < dy {
		o = dy
		n = l
		p = gW
		q = k
		r = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bo
	gX = m.G1
	if bo == 1 {
		goto dm
	}
	gY = 29262
dn:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = gX + gY
	nd = m.G34
	ne = *(*int32)(unsafe.Add(a, uint32(nd)))
	nf = m.Env.PyErr_Format(m, ne, gX+55352, c+64)
	a = m.M
	o = dy
	n = l
	p = gW
	q = k
	r = f
	goto c
dm:
	gY = 107070
	goto dn
di:
	br = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	if br == 0 {
		kc = 1
		goto aU
	}
	g7 = 0
	nh = m.T0[dB].(func(*base.Module, int32) int32)(m, A)
	a = m.M
	ni = Fn409(m, nh, 2)
	a = m.M
	if !(g7 <= ni) {
		ap = l0
		aq = l1
		ar = br
		as = c
		at = 1020
		au = k
		av = f
		aw = 0
		ax = g7
		ay = ad
		az = A
		goto g
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < g8 {
		bs = br
		bt = ad
		goto q
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = g9
	if g9 != 0 {
		bs = br
		bt = ad
		goto q
	}
	ha = br
	hb = A
	hc = ad
	goto at
bN:
	nq = m.G25
	if hk != nq {
		goto do
	}
	pu = *(*float64)(unsafe.Add(a, uint32(f)+8))
	nr = m.Env.PyFloat_FromDouble(m, base.F64_add(pu, float64(1)))
	a = m.M
	aO = nr
	goto j
bO:
	hm = dC & 2
	hn = int32(uint32(dC) >> 3)
	if hn == 1 {
		goto de
	}
	if hn != 2 {
		goto dp
	}
	px = int64(*(*uint32)(unsafe.Add(a, uint32(f)+16)))
	py = int64(*(*uint32)(unsafe.Add(a, uint32(f)+12)))
	kM = px<<30 | py
	if hm != 0 {
		goto dq
	}
	kN = kM
dr:
	nl = m.Env.PyLong_FromLongLong(m, kN+1)
	a = m.M
	aO = nl
	goto j
dp:
	nm = m.G27
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+48))
	no = *(*int32)(unsafe.Add(a, uint32(nn)))
	np = m.T0[no].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	aO = np
	goto j
dq:
	kN = 0 - kM
	goto dr
do:
	ns = m.Env.PyNumber_Add(m, f, aN)
	a = m.M
	aO = ns
	goto j
df:
	hw = 0 - hv
	goto dg
v:
	hM = int32(uint32(cl^-1) >> 31)
	goto bR
V:
	if bx == 0 {
		E = L
		goto J
	}
	if bv&2 != 0 {
		goto ds
	}
	hL = bx
dt:
	cl = hL
	goto v
du:
	nF = *(*int32)(unsafe.Add(a, uint32(L)+12))
	nG = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	bx = nF - nG
	goto V
aw:
	nD = m.Env.PyObject_RichCompare(m, L, ae, int32(5))
	a = m.M
	nE = Fn284(m, nD)
	a = m.M
	dK = nE
	goto bQ
bP:
	nA = m.G27
	if hB != nA {
		goto aw
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dE = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if bv != dE {
		goto dv
	}
	bw = int32(uint32(bv) >> 3)
dw:
	if bw == 0 {
		E = L
		goto J
	}
	if bw == 1 {
		goto du
	}
	hH = bw << 2
	hI = 8
	dG = L + hH + hI
	dH = bw
	dI = ae + hH + hI
dx:
	nB = *(*int32)(unsafe.Add(a, uint32(dG)))
	nC = *(*int32)(unsafe.Add(a, uint32(dI)))
	dJ = nB - nC
	if uint32(dH) < 2 {
		bx = dJ
		goto V
	}
	hJ = -4
	if dJ == 0 {
		dG = dG + hJ
		dH = dH + -1
		dI = dI + hJ
		goto dx
	}
	bx = dJ
	goto V
dv:
	hC = 3
	dF = bv & hC
	hD = dE & hC
	if !(uint32(dF) <= uint32(hD)) {
		cl = -1
		goto v
	}
	if !(uint32(hD) <= uint32(dF)) {
		cl = 1
		goto v
	}
	hE = 3
	hF = int32(uint32(bv) >> (uint(hE) % 32))
	hG = (hF - int32(uint32(dE)>>(uint(hE)%32))) * (1 - dF)
	if hG != 0 {
		cl = hG
		goto v
	}
	bw = hF
	goto dw
ds:
	hL = 0 - bx
	goto dt
dy:
	hR = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if hP != 0 {
		goto dz
	}
	hS = hR
dA:
	nT = m.Env.PyLong_FromLong(m, hS+-1)
	a = m.M
	x = nT
	goto i
bS:
	nQ = m.G25
	if hN != nQ {
		goto dB
	}
	pv = *(*float64)(unsafe.Add(a, uint32(E)+8))
	nR = m.Env.PyFloat_FromDouble(m, base.F64_add(pv, float64(-1)))
	a = m.M
	x = nR
	goto i
bT:
	hP = dL & 2
	hQ = int32(uint32(dL) >> 3)
	if hQ == 1 {
		goto dy
	}
	if hQ != 2 {
		goto dC
	}
	pz = int64(*(*uint32)(unsafe.Add(a, uint32(E)+16)))
	pA = int64(*(*uint32)(unsafe.Add(a, uint32(E)+12)))
	kO = pz<<30 | pA
	if hP != 0 {
		goto dD
	}
	kP = kO
dE:
	nL = m.Env.PyLong_FromLongLong(m, kP+-1)
	a = m.M
	x = nL
	goto i
dC:
	nM = m.G27
	nN = *(*int32)(unsafe.Add(a, uint32(nM)+48))
	nO = *(*int32)(unsafe.Add(a, uint32(nN)+4))
	nP = m.T0[nO].(func(*base.Module, int32, int32) int32)(m, E, hO)
	a = m.M
	x = nP
	goto i
dD:
	kP = 0 - kO
	goto dE
dB:
	nS = m.Env.PyNumber_Subtract(m, E, hO)
	a = m.M
	x = nS
	goto i
dz:
	hS = 0 - hR
	goto dA
bU:
	cm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	hU = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+52))
	hW = *(*int32)(unsafe.Add(a, uint32(hU)+56))
	if hW == 0 {
		goto a6
	}
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+4))
	if hX == 0 {
		goto a6
	}
	nU = m.T0[hX].(func(*base.Module, int32, int32) int32)(m, cm, x)
	a = m.M
	cn = nU
a7:
	if cn != 0 {
		goto dF
	}
	cB = x
	cC = 1022
	goto u
a6:
	if hV == 0 {
		goto dG
	}
	nV = *(*int32)(unsafe.Add(a, uint32(hV)+12))
	if nV != 0 {
		nW = Fn430(m, cm, x)
		a = m.M
		cn = nW
		goto a7
	}
dG:
	nX = Fn431(m, cm, x)
	a = m.M
	cn = nX
	goto a7
dF:
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto a8
	}
	hZ = hY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hZ
	if hZ != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
a8:
	co = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	if co == 0 {
		goto W
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < h0 {
		goto W
	}
	h1 = h0 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = h1
	if h1 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
W:
	V = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h2 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	nY = m.G27
	nZ = m.G1
	h3 = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[20])))
	if h2 != nY {
		goto dH
	}
	dM = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if dM&1 == 0 {
		goto dI
	}
	n0 = m.Env.PyLong_FromLong(m, int32(-2))
	a = m.M
	y = n0
k:
	h8 = 1023
	dN = 0
	if y == dN {
		cD = h8
		cE = dN
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h9 = *(*int32)(unsafe.Add(a, uint32(cp)+4))
	ia = *(*int32)(unsafe.Add(a, uint32(h9)+52))
	ib = *(*int32)(unsafe.Add(a, uint32(h9)+56))
	if ib == 0 {
		goto a9
	}
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+4))
	if ic == 0 {
		goto a9
	}
	oa = m.T0[ic].(func(*base.Module, int32, int32) int32)(m, cp, y)
	a = m.M
	cq = oa
ba:
	if cq == 0 {
		eh = y
		ei = h8
		ej = dN
		goto T
	}
	id = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < id {
		goto bb
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ie
	if ie != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bb:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cq
	if cr == 0 {
		goto X
	}
	ig = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < ig {
		goto X
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = ih
	if ih != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
X:
	dO = 0
	oe = *(*int32)(unsafe.Add(a, uint32(b)+28))
	af = Fn434(m, oe, dO, dO)
	a = m.M
	if af != 0 {
		goto dJ
	}
	ii = 0
	t = ii
	u = 1024
	v = dO
	w = ii
	goto d
dK:
	h6 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if h4 != 0 {
		goto dL
	}
	h7 = h6
dM:
	n9 = m.Env.PyLong_FromLong(m, h7+-2)
	a = m.M
	y = n9
	goto k
dH:
	n6 = m.G25
	if h2 != n6 {
		goto dN
	}
	pw = *(*float64)(unsafe.Add(a, uint32(V)+8))
	n7 = m.Env.PyFloat_FromDouble(m, base.F64_add(pw, float64(-2)))
	a = m.M
	y = n7
	goto k
dI:
	h4 = dM & 2
	h5 = int32(uint32(dM) >> 3)
	if h5 == 1 {
		goto dK
	}
	if h5 != 2 {
		goto dO
	}
	pB = int64(*(*uint32)(unsafe.Add(a, uint32(V)+16)))
	pC = int64(*(*uint32)(unsafe.Add(a, uint32(V)+12)))
	kQ = pB<<30 | pC
	if h4 != 0 {
		goto dP
	}
	kR = kQ
dQ:
	n1 = m.Env.PyLong_FromLongLong(m, kR+-2)
	a = m.M
	y = n1
	goto k
dO:
	n2 = m.G27
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+48))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3)+4))
	n5 = m.T0[n4].(func(*base.Module, int32, int32) int32)(m, V, h3)
	a = m.M
	y = n5
	goto k
dP:
	kR = 0 - kQ
	goto dQ
dN:
	n8 = m.Env.PyNumber_Subtract(m, V, h3)
	a = m.M
	y = n8
	goto k
dL:
	h7 = 0 - h6
	goto dM
a9:
	if ia == 0 {
		goto dR
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ia)+12))
	if ob != 0 {
		oc = Fn430(m, cp, y)
		a = m.M
		cq = oc
		goto ba
	}
dR:
	od = Fn431(m, cp, y)
	a = m.M
	cq = od
	goto ba
dJ:
	ij = m.G1
	of = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[3])))
	dP = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[26])))
	og = *(*int32)(unsafe.Add(a, uint32(dP)+12))
	by = m.Env.X_PyDict_GetItem_KnownHash(m, of, dP, og)
	a = m.M
	if by == 0 {
		goto dS
	}
	ik = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ik {
		ag = by
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = ik + 1
	ag = by
bc:
	in = m.Env.PySequence_Contains(m, ag, af)
	a = m.M
	if in < 0 {
		j9 = ag
		ka = af
		goto aX
	}
	io = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < io {
		goto bd
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ip
	if ip != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
bd:
	iq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < iq {
		goto be
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ir
	if ir != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
be:
	if in == 1 {
		goto dT
	}
	dQ = 1024
	aP = 0
	ok = *(*int32)(unsafe.Add(a, uint32(b)+28))
	W = Fn434(m, ok, aP, aP)
	a = m.M
	if W == aP {
		cD = dQ
		cE = aP
		goto r
	}
	is = m.G1
	ol = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[3])))
	dR = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[27])))
	om = *(*int32)(unsafe.Add(a, uint32(dR)+12))
	bz = m.Env.X_PyDict_GetItem_KnownHash(m, ol, dR, om)
	a = m.M
	if bz == 0 {
		goto dU
	}
	it = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < it {
		ah = bz
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = it + 1
	ah = bz
bf:
	iw = Fn440(m, W, ah)
	a = m.M
	if iw < 0 {
		j9 = W
		ka = ah
		goto aX
	}
	ix = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ix {
		goto bg
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = iy
	if iy != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bg:
	iz = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < iz {
		goto bh
	}
	iA = iz + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = iA
	if iA != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bh:
	if iw == 0 {
		f = B
		ac = bu
		goto p
	}
dT:
	cs = 0
	oq = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ai = Fn434(m, oq, cs, cs)
	a = m.M
	if ai != 0 {
		goto dV
	}
	iB = 0
	t = iB
	u = 1025
	v = cs
	w = iB
	goto d
dS:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto dW
	}
	oh = m.G20
	oi = *(*int32)(unsafe.Add(a, uint32(oh)))
	oj = m.Env.PyErr_GivenExceptionMatches(m, il, oi)
	a = m.M
	if oj == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dW:
	im = Fn278(m, dP)
	a = m.M
	if im == 0 {
		goto aW
	}
	ag = im
	goto bc
dU:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto dX
	}
	on = m.G20
	oo = *(*int32)(unsafe.Add(a, uint32(on)))
	op = m.Env.PyErr_GivenExceptionMatches(m, iu, oo)
	a = m.M
	if op == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dX:
	iv = Fn278(m, dR)
	a = m.M
	if iv == 0 {
		eh = W
		ei = dQ
		ej = aP
		goto T
	}
	ah = iv
	goto bf
dV:
	iC = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(iC)+uint32(_consts[26])))
	os = *(*int32)(unsafe.Add(a, uint32(dS)+12))
	bA = m.Env.X_PyDict_GetItem_KnownHash(m, or, dS, os)
	a = m.M
	if bA == 0 {
		goto dY
	}
	iD = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < iD {
		aj = bA
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = iD + 1
	aj = bA
bi:
	iG = m.Env.PySequence_Contains(m, aj, ai)
	a = m.M
	if iG < 0 {
		j7 = aj
		j8 = ai
		goto aZ
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < iH {
		goto bj
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = iI
	if iI != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
bj:
	iJ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < iJ {
		goto bk
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = iK
	if iK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
bk:
	if iG == 1 {
		goto Y
	}
	dT = 1025
	aQ = 0
	ow = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = Fn434(m, ow, aQ, aQ)
	a = m.M
	if X == aQ {
		ef = dT
		eg = aQ
		goto K
	}
	iL = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[3])))
	dU = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[28])))
	oy = *(*int32)(unsafe.Add(a, uint32(dU)+12))
	bB = m.Env.X_PyDict_GetItem_KnownHash(m, ox, dU, oy)
	a = m.M
	if bB == 0 {
		goto dZ
	}
	iM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < iM {
		ak = bB
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(bB))) = iM + 1
	ak = bB
bl:
	iP = Fn440(m, X, ak)
	a = m.M
	if iP < 0 {
		j7 = X
		j8 = ak
		goto aZ
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < iQ {
		goto bm
	}
	iR = iQ + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = iR
	if iR != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bm:
	iS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < iS {
		goto bn
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = iT
	if iT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bn:
	if iP != 0 {
		goto Y
	}
	dV = 0
	oC = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = Fn434(m, oC, dV, dV)
	a = m.M
	if al != 0 {
		goto d0
	}
	iU = 0
	t = iU
	u = 1026
	v = iU
	w = dV
	goto d
dY:
	iE = m.Env.PyErr_Occurred(m)
	a = m.M
	if iE == 0 {
		goto d1
	}
	ot = m.G20
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = m.Env.PyErr_GivenExceptionMatches(m, iE, ou)
	a = m.M
	if ov == 0 {
		goto aY
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d1:
	iF = Fn278(m, dS)
	a = m.M
	if iF == 0 {
		goto aY
	}
	aj = iF
	goto bi
Y:
	goto db
dZ:
	iN = m.Env.PyErr_Occurred(m)
	a = m.M
	if iN == 0 {
		goto d2
	}
	oz = m.G20
	oA = *(*int32)(unsafe.Add(a, uint32(oz)))
	oB = m.Env.PyErr_GivenExceptionMatches(m, iN, oA)
	a = m.M
	if oB == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	iO = Fn278(m, dU)
	a = m.M
	if iO == 0 {
		ec = X
		ed = dT
		ee = aQ
		goto U
	}
	ak = iO
	goto bl
d0:
	iV = m.G1
	oD = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[3])))
	dW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[27])))
	oE = *(*int32)(unsafe.Add(a, uint32(dW)+12))
	bC = m.Env.X_PyDict_GetItem_KnownHash(m, oD, dW, oE)
	a = m.M
	if bC == 0 {
		goto d3
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < iW {
		am = bC
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bC))) = iW + 1
	am = bC
bo:
	iZ = Fn440(m, al, am)
	a = m.M
	if 0 <= iZ {
		goto d4
	}
	o = am
	n = al
	p = 1026
	q = k
	r = B
	goto c
d3:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto d5
	}
	oF = m.G20
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_GivenExceptionMatches(m, iX, oG)
	a = m.M
	if oH == 0 {
		goto a0
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d5:
	iY = Fn278(m, dW)
	a = m.M
	if iY == 0 {
		goto a0
	}
	am = iY
	goto bo
d4:
	i0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < i0 {
		goto bp
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = i1
	if i1 != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
bp:
	i2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < i2 {
		goto bq
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = i3
	if i3 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
bq:
	if iZ == 0 {
		f = B
		ac = bu
		goto p
	}
	goto Y
br:
	j5 = 0
	t = j5
	u = 1027
	v = cs
	w = j5
	goto d
dc:
	i6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i6 == 0 {
		goto d6
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, i6, oL)
	a = m.M
	if oM == 0 {
		goto br
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d6:
	i7 = Fn278(m, dX)
	a = m.M
	if i7 == 0 {
		goto br
	}
	F = i7
	goto a1
dd:
	i9 = 0
	oO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bE = Fn434(m, oO, 1, i9)
	a = m.M
	if bE == 0 {
		ek = 0
		el = dY
		em = i9
		en = F
		eo = aR
		goto ax
	}
	oP = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oQ = m.G32
	if oP == oQ {
		goto d7
	}
	an = F
	Y = 0
	ct = -2147483645
	cu = gN
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Y
	oR = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = oR
	je = 0
	jf = Fn261(m, an, cu, ct, je)
	a = m.M
	if Y == je {
		goto aa
	}
	jg = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < jg {
		goto aa
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = jh
	if jh != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aa:
	ji = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < ji {
		goto bs
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jj
	if jj != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bs:
	jk = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < jk {
		goto bt
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = jl
	if jl != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
bt:
	jm = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < jm {
		goto bu
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = jn
	if jn != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
bu:
	d2 = 0
	if jf == d2 {
		cD = dY
		cE = d2
		goto r
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = jf
	if cv == 0 {
		goto ab
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jo {
		goto ab
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jp
	if jp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
ab:
	jq = m.G1
	oS = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[3])))
	d3 = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[25])))
	oT = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	bH = m.Env.X_PyDict_GetItem_KnownHash(m, oS, d3, oT)
	a = m.M
	if bH == 0 {
		goto d8
	}
	jr = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < jr {
		G = bH
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = jr + 1
	G = bH
bv:
	d4 = 1028
	d5 = 0
	oX = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aS = Fn434(m, oX, d5, d5)
	a = m.M
	if aS != 0 {
		goto d9
	}
	t = 0
	u = d4
	v = G
	w = d5
	goto d
d7:
	bF = *(*int32)(unsafe.Add(a, uint32(F)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(F)+12))
	ja = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ja {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = ja + 1
ea:
	jb = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < jb {
		goto eb
	}
	*(*int32)(unsafe.Add(a, uint32(bF))) = jb + 1
eb:
	d0 = 4
	d1 = c + 96
	jc = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < jc {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = jd
	if jd != 0 {
		an = bF
		Y = bG
		ct = d0
		cu = d1
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	an = bF
	Y = bG
	ct = d0
	cu = d1
	goto Z
bw:
	j4 = 0
	t = j4
	u = 1028
	v = d2
	w = j4
	goto d
d8:
	js = m.Env.PyErr_Occurred(m)
	a = m.M
	if js == 0 {
		goto ec
	}
	oU = m.G20
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	oW = m.Env.PyErr_GivenExceptionMatches(m, js, oV)
	a = m.M
	if oW == 0 {
		goto bw
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ec:
	jt = Fn278(m, d3)
	a = m.M
	if jt == 0 {
		goto bw
	}
	G = jt
	goto bv
d9:
	ju = 0
	oY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bI = Fn434(m, oY, 1, ju)
	a = m.M
	if bI == 0 {
		t = ju
		u = d4
		v = G
		w = aS
		goto d
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	o0 = m.G32
	if oZ == o0 {
		goto ed
	}
	Z = 0
	ao = G
	cw = -2147483645
	cx = gN
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = Z
	o1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = o1
	jz = 0
	jA = Fn261(m, ao, cx, cw, jz)
	a = m.M
	if Z == jz {
		goto ad
	}
	jB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < jB {
		goto ad
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = jC
	if jC != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
ad:
	jD = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jD {
		goto bx
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jE
	if jE != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bx:
	jF = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < jF {
		goto by
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = jG
	if jG != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
by:
	jH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < jH {
		goto bz
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = jI
	if jI != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
bz:
	bL = 0
	if jA == bL {
		ef = d4
		eg = bL
		goto K
	}
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = jA
	if cy == 0 {
		goto ae
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < jJ {
		goto ae
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = jK
	if jK != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
ae:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	o2 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o3 = m.G27
	o4 = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[20])))
	if o2 != o3 {
		goto af
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if d8&1 == 0 {
		goto ee
	}
	jM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < jM {
		T = H
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = jM + 1
	T = H
bA:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+48))
	jR = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+52))
	jT = *(*int32)(unsafe.Add(a, uint32(jR)+56))
	if jT == 0 {
		goto bB
	}
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+4))
	if jU == 0 {
		goto bB
	}
	pc = m.T0[jU].(func(*base.Module, int32, int32) int32)(m, cz, T)
	a = m.M
	bN = pc
bC:
	jV = 1031
	if bN == 0 {
		ec = T
		ed = jV
		ee = bL
		goto U
	}
	jW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jW {
		goto bD
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jX
	if jX != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
bD:
	bO = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if bO != 0 {
		goto ef
	}
	t = 0
	u = jV
	v = bN
	w = bL
	goto d
ed:
	bJ = *(*int32)(unsafe.Add(a, uint32(G)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(G)+12))
	jv = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < jv {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = jv + 1
eg:
	jw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < jw {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(bJ))) = jw + 1
eh:
	d6 = 4
	d7 = c + 96
	jx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < jx {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = jy
	if jy != 0 {
		Z = bK
		ao = bJ
		cw = d6
		cx = d7
		goto ac
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	Z = bK
	ao = bJ
	cw = d6
	cx = d7
	goto ac
w:
	if bM != 0 {
		T = bM
		goto bA
	}
	jQ = 0
	t = jQ
	u = 1031
	v = jQ
	w = bL
	goto d
ei:
	pb = m.Env.PyLong_FromLong(m, int32(uint32(d9)>>2))
	a = m.M
	bM = pb
	goto w
af:
	pa = m.Env.PyNumber_Rshift(m, H, jL)
	a = m.M
	bM = pa
	goto w
ee:
	jN = d8 & 2
	jO = int32(uint32(d8) >> 3)
	if jO == 1 {
		goto ej
	}
	if jO != 2 {
		goto ek
	}
	pD = int64(*(*uint32)(unsafe.Add(a, uint32(H)+16)))
	pE = int64(*(*uint32)(unsafe.Add(a, uint32(H)+12)))
	kS = pD<<30 | pE
	if jN != 0 {
		goto el
	}
	ez = kS
em:
	if ez < 0 {
		goto af
	}
	o5 = m.Env.PyLong_FromLongLong(m, int64(uint64(ez)>>2))
	a = m.M
	bM = o5
	goto w
ej:
	jP = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if jN != 0 {
		goto en
	}
	d9 = jP
eo:
	if 0 <= d9 {
		goto ei
	}
	goto af
ek:
	o6 = m.G27
	o7 = *(*int32)(unsafe.Add(a, uint32(o6)+48))
	o8 = *(*int32)(unsafe.Add(a, uint32(o7)+48))
	o9 = m.T0[o8].(func(*base.Module, int32, int32) int32)(m, H, jL)
	a = m.M
	bM = o9
	goto w
el:
	ez = 0 - kS
	goto em
en:
	d9 = 0 - jP
	goto eo
bB:
	if jS == 0 {
		goto ep
	}
	pd = *(*int32)(unsafe.Add(a, uint32(jS)+12))
	if pd != 0 {
		pe = Fn430(m, cz, T)
		a = m.M
		bN = pe
		goto bC
	}
ep:
	pf = Fn431(m, cz, T)
	a = m.M
	bN = pf
	goto bC
ef:
	*(*int32)(unsafe.Add(a, uint32(bO)+16)) = bN
	ea = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jY = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < jY {
		jZ = ea
		goto eq
	}
	*(*int32)(unsafe.Add(a, uint32(ea))) = jY + 1
	pg = *(*int32)(unsafe.Add(a, uint32(b)+40))
	jZ = pg
eq:
	*(*int32)(unsafe.Add(a, uint32(bO)+20)) = jZ
	eb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j0 = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < j0 {
		j1 = eb
		goto er
	}
	*(*int32)(unsafe.Add(a, uint32(eb))) = j0 + 1
	ph = *(*int32)(unsafe.Add(a, uint32(b)+32))
	j1 = ph
er:
	*(*int32)(unsafe.Add(a, uint32(bO)+24)) = j1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if cA == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j2 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < j2 {
		goto ag
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = j3
	if j3 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ex = c
	ey = bO
	goto ah
c9:
	kg = 107070
	goto da
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cF
	pn = m.G1
	po = m.G34
	pp = *(*int32)(unsafe.Add(a, uint32(po)))
	pq = m.Env.PyErr_Format(m, pp, pn+55352, c+32)
	a = m.M
	ap = l0
	aq = l1
	ar = bQ
	as = c
	at = kj
	au = j
	av = i
	aw = 0
	ax = aa
	ay = eq
	az = bP
	goto g
}
func Fn1154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var di, iR, b, cs, bA, dj, ct, dk, cu, dl, cv, dm, cw, dn, cx, iS int32
	var iT, cy, iU, iV, iW, iX, bB, iY, iZ, i0, cz, i1, i2, do, dp, dq int32
	var cA, cB, i3, dr, ds, cC, az, aA, i4, i5, i6, i7, dt, du, bC, dv int32
	var i8, i9, ja, jb, jc, jd, dw, h, je, cD, aR, jf, Y, dx, jg, cE int32
	var dy, aB, aC, ah, d, f, e, dz, dA, dB, jh, c, aS, dC, dD, ji int32
	var jj, dE, cF, jk, aT, g, dF, dG, aU, jl, cG, ai, jm, dH, cH, dI int32
	var cI, dJ, jn, aj, r, E, dK, jo, jp, aD, dL, dM, bD, jq, bE, dN int32
	var dO, dP, dQ, dR, dS, dT, dU, dV, R, jr, dW, js, dX, ak, ad, jt int32
	var dY, ju, jv, jw, jx, jy, cJ, jz, dZ, cK, d0, jA, d1, cL, d2, jB int32
	var jC, cM, d3, d4, jD, d5, jE, jF, K, jG, d6, bF, d7, jH, d8, d9 int32
	var aV, jI, jJ, ea, eb, ec, ed, al, ee, jK, aW, jL, jM, jN, jO, jP int32
	var S, ef, eg, eh, ei, jQ, jR, ej, ek, jS, jT, aX, bG, el, em, en int32
	var eo, jU, jV, jW, jX, ep, jY, eq, T, er, es, jZ, j0, j1, j2, j3 int32
	var et, eu, ev, ew, ex, j4, ey, j5, ez, j6, j7, L, j8, am, eA, j9 int32
	var ka, kb, kc, kd, eB, eC, bH, eD, eE, eF, bI, eG, eH, eI, bJ, eJ int32
	var eK, eL, bK, eM, eN, eO, eP, eQ, eR, eS, ke, eT, eU, aE, kf, aF int32
	var kg, kh, eV, eW, eX, aG, ki, aH, kj, eY, eZ, N, kk, e0, e1, e2 int32
	var e3, e4, e5, aI, kl, cN, aJ, km, e6, e7, cO, kn, ko, e8, e9, fa int32
	var kp, fb, kq, fc, kr, ks, O, kt, fd, ku, kv, kw, kx, ky, fe, ff int32
	var fg, fh, fi, fj, kz, cP, fk, aK, kA, kB, cQ, fl, fm, fn, fo, fp int32
	var fq, kC, cR, kD, aY, fr, fs, kE, kF, kG, ft, kH, cS, kI, ae, kJ int32
	var kK, bL, bM, fu, fv, fw, fx, aZ, aL, fy, fz, s, fA, fB, fC, fD int32
	var cT, kL, fE, fF, kM, kN, kO, kP, kQ, fG, fH, fI, fJ, fK, kR, kS int32
	var U, fL, fM, fN, kT, fO, kU, kV, kW, kX, kY, fP, fQ, fR, fS, fT int32
	var i, fU, bN, kZ, k0, V, k1, k2, k3, fV, bO, fW, k4, k5, fX, k6 int32
	var fY, k7, fZ, bP, f0, f1, f2, f3, f4, an, k8, f5, f6, f7, a0, k9 int32
	var bQ, f8, f9, ga, gb, gc, la, cU, lb, a1, gd, ge, lc, ld, le, gf int32
	var lf, cV, lg, af, lh, li, bR, bS, gg, gh, gi, gj, a2, aM, gk, gl int32
	var j, gm, gn, gp, gq, cW, lj, gr, gs, lk, ll, lm, ln, lo, gt, gu int32
	var gv, gw, gx, lp, lq, W, gy, gz, bT, lr, gA, ls, lt, lu, lv, lw int32
	var gB, gC, gD, gE, gF, gG, X, lx, cX, ly, lz, gH, bU, gI, lA, lB int32
	var gJ, lC, gK, lD, gL, bV, gM, gN, gO, gP, gQ, aN, lE, cY, aO, lF int32
	var gR, gS, cZ, lG, lH, gT, gU, gV, a3, a4, a5, a6, a7, P, t, F int32
	var G, lI, c0, c1, c2, c3, c4, gW, gX, gY, bW, bX, bY, a8, a9, ba int32
	var bb, gZ, g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, c5, c6, c7, ha int32
	var hb, hc, hd, he, hf, hg, hh, hi, aP, u, v, w, x, bZ, b0, b1 int32
	var b2, b3, c8, hj, hk, hl, lJ, lK, lL, lM, b4, lN, aQ, hm, lO, ag int32
	var lP, hn, lQ, ho, lR, lS, y, lT, hp, hq, hr, lU, hs, lV, ht, lW int32
	var lX, q, lY, hu, c9, lZ, hv, hw, l4, l5, l6, l7, l8, l9, ma, mb int32
	var mc, md, me, b5, mf, mg, da, b6, hx, Q, db, mh, hy, mi, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, b7, mt, Z, b8, mu, mv, mw, hz int32
	var mx, my, hA, hB, hC, hD, hE, bc, hF, hG, hH, hI, mz, mA, dc, dd int32
	var hJ, hK, hL, hM, hN, de, bd, hO, be, hP, hQ, hR, hS, mB, bf, mC int32
	var hT, hU, mD, mE, b9, ca, cb, cc, hV, bg, bh, bi, bj, df, aa, ab int32
	var ac, dg, ao, ap, aq, ar, as, at, bk, bl, bm, bn, bo, bp, bq, hW int32
	var cd, hX, hY, hZ, h0, h1, h2, z, A, k, l, B, n, H, I, o int32
	var p, C, D, ce, h3, h4, cf, h5, h6, cg, h7, h8, h9, ia, ib, ic int32
	var id, ie, ig, ih, ii, ij, mF, dh, br, bs, bt, bu, bv, bw, ik, il int32
	var au, av, aw, J, ax, ay, im, in, io, ip, iq, ir, is, it, ch, iu int32
	var iv, ci, iw, ix, cj, iy, iz, ck, iA, iB, cl, iC, iD, bx, cm, mG int32
	var mH, mI, cn, iE, iF, co, iG, iH, cp, iI, iJ, cq, iK, iL, cr, iM int32
	var iN, iO, by, bz int32
	var iP, mJ, mK, mL, iQ int64
	_, _, _, _, _, _ = iX, i0, jc, jI, jX, mI
	di = 0
	iR = m.G0
	b = iR - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = di
	iP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = iP
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = iP
	cs = m.G1
	mJ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mJ
	mK = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = mK
	mL = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = mL
	if l3 == di {
		goto al
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bA < 0 {
		goto f
	}
	if bA == 0 {
		goto al
	}
	dj = l1 + l2<<2
	switch l2 {
	case 0:
		goto bm
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto bn
	default:
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	bB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bB + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bB + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB + 29262
	iY = m.G16
	iZ = *(*int32)(unsafe.Add(a, uint32(iY)))
	i0 = m.Env.PyErr_Format(m, iZ, bB+106450, b+16)
	a = m.M
m:
	co = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if co == 0 {
		goto u
	}
	iG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < iG {
		goto u
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = iH
	if iH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cp == 0 {
		goto v
	}
	iI = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iI {
		goto v
	}
	iJ = iI + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iJ
	if iJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
v:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cq == 0 {
		goto w
	}
	iK = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < iK {
		goto w
	}
	iL = iK + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = iL
	if iL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cr == 0 {
		goto x
	}
	iM = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < iM {
		goto x
	}
	iN = iM + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = iN
	if iN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	iO = m.G1
	Fn780(m, iO+5423, 2858, iO+2244)
	a = m.M
	by = 0
	bz = b
n:
	m.G0 = bz + 176
	return by
f:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if cn == 0 {
		goto m
	}
	iE = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iE {
		goto m
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iF
	if iF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	goto m
i:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	cm = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cm + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cm + 29262
	mG = m.G16
	mH = *(*int32)(unsafe.Add(a, uint32(mG)))
	mI = m.Env.PyErr_Format(m, mH, cm+106450, b+64)
	a = m.M
	goto f
bp:
	bx = aA + 2
	goto i
bq:
	bx = aA + 3
	goto i
y:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bC != 0 {
		goto br
	}
	dv = m.G1
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dv + 5450
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = i9
	ja = m.G16
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = m.Env.PyErr_Format(m, jb, dv+96562, b+48)
	a = m.M
	goto f
ap:
	do = 0
	dp = (do - l2) & 3
	if dp == do {
		cC = l2
		goto bs
	}
	dq = dp
	cA = b + 128 + l2<<2
	cB = l2
bt:
	i3 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if i3 == 0 {
		bx = cB
		goto i
	}
	dr = cB + 1
	ds = dq + -1
	if ds != 0 {
		dq = ds
		cA = cA + 4
		cB = dr
		goto bt
	}
	cC = dr
bs:
	if uint32(l2+-1) < 3 {
		goto y
	}
	az = b + 128 + cC<<2
	aA = cC
bu:
	i4 = *(*int32)(unsafe.Add(a, uint32(az)))
	if i4 == 0 {
		bx = aA
		goto i
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(az+4)))
	if i5 != 0 {
		goto bv
	}
	bx = aA + 1
	goto i
bm:
	cz = 0
	i1 = m.G1
	i2 = Fn927(m, l3, dj, b+96, cz, b+128, l2, bA, i1+5450, cz)
	a = m.M
	if i2 < cz {
		goto f
	}
	goto ap
al:
	if l2 != 4 {
		goto bo
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = cy + 5450
	iU = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = iU
	iV = m.G16
	iW = *(*int32)(unsafe.Add(a, uint32(iV)))
	iX = m.Env.PyErr_Format(m, iW, cy+96562, b)
	a = m.M
	goto f
am:
	cw = *(*int32)(unsafe.Add(a, uint32(l1)))
	dn = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < dn {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(cw))) = dn + 1
bw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = 0
	iS = m.G1
	iT = Fn927(m, l3, dj, b+96, cx, b+128, l2, bA, iS+5450, cx)
	a = m.M
	if iT < cx {
		goto f
	}
	if 3 < uint32(l2) {
		goto y
	}
	goto ap
an:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dm = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < dm {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(cv))) = dm + 1
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	goto am
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < dl {
		goto by
	}
	*(*int32)(unsafe.Add(a, uint32(cu))) = dl + 1
by:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cu
	goto an
bn:
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < dk {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ct))) = dk + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ct
	goto ao
bv:
	i6 = *(*int32)(unsafe.Add(a, uint32(az+8)))
	if i6 == 0 {
		goto bp
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(az+12)))
	if i7 == 0 {
		goto bq
	}
	dt = 4
	du = aA + dt
	if du != dt {
		az = az + 16
		aA = du
		goto bu
	}
	goto y
br:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	dw = *(*int32)(unsafe.Add(a, uint32(b)+136))
	h = *(*int32)(unsafe.Add(a, uint32(b)+132))
	je = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cD
	aR = m.Env.PySequence_List(m, je)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	jf = m.G1
	if aR != 0 {
		goto bA
	}
	Y = 0
	z = Y
	A = Y
	k = Y
	l = Y
	B = Y
	n = cD
	H = jf + 2244
	I = 2859
	o = Y
	p = Y
	C = Y
	D = Y
b:
	ce = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ce == 0 {
		goto z
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < h3 {
		goto z
	}
	h4 = h3 + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = h4
	if h4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
z:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cf == 0 {
		goto A
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < h5 {
		goto A
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = h6
	if h6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
A:
	cg = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cg == 0 {
		goto B
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < h7 {
		goto B
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = h8
	if h8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
B:
	if k == 0 {
		goto C
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h9 {
		goto C
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ia
	if ia != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if l == 0 {
		goto D
	}
	ib = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ib {
		goto D
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ic
	if ic != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if p == 0 {
		goto E
	}
	id = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < id {
		goto E
	}
	ie = id + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ie
	if ie != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if o == 0 {
		goto F
	}
	ig = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ig {
		goto F
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ih
	if ih != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if n == 0 {
		goto G
	}
	ii = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ii {
		goto G
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ij
	if ij != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	mF = m.G1
	Fn780(m, mF+5423, I, H)
	a = m.M
	dh = 0
	if B == dh {
		au = z
		av = A
		aw = dh
		J = b
		ax = C
		ay = D
		goto H
	}
	br = z
	bs = A
	bt = dh
	bu = B
	bv = C
	bw = D
aq:
	ik = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ik {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = il
	if il != 0 {
		au = br
		av = bs
		aw = bt
		J = b
		ax = bv
		ay = bw
		goto H
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
	au = br
	av = bs
	aw = bt
	J = b
	ax = bv
	ay = bw
H:
	if au == 0 {
		goto I
	}
	im = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < im {
		goto I
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = in
	if in != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	if av == 0 {
		goto J
	}
	io = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < io {
		goto J
	}
	ip = io + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = ip
	if ip != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
J:
	if ay == 0 {
		goto K
	}
	iq = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < iq {
		goto K
	}
	ir = iq + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = ir
	if ir != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
K:
	if ax == 0 {
		goto L
	}
	is = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < is {
		goto L
	}
	it = is + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = it
	if it != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
L:
	ch = *(*int32)(unsafe.Add(a, uint32(J)+128))
	if ch == 0 {
		goto M
	}
	iu = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < iu {
		goto M
	}
	iv = iu + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = iv
	if iv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
M:
	ci = *(*int32)(unsafe.Add(a, uint32(J)+132))
	if ci == 0 {
		goto N
	}
	iw = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iw {
		goto N
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = ix
	if ix != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
N:
	cj = *(*int32)(unsafe.Add(a, uint32(J)+136))
	if cj == 0 {
		goto O
	}
	iy = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iy {
		goto O
	}
	iz = iy + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iz
	if iz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
O:
	ck = *(*int32)(unsafe.Add(a, uint32(J)+140))
	if ck == 0 {
		goto P
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < iA {
		goto P
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = iB
	if iB != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
P:
	cl = *(*int32)(unsafe.Add(a, uint32(J)+144))
	if cl == 0 {
		by = aw
		bz = J
		goto n
	}
	iC = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iC {
		by = aw
		bz = J
		goto n
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iD
	if iD != 0 {
		by = aw
		bz = J
		goto n
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
	by = aw
	bz = J
	goto n
bA:
	dx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dx
	jg = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if jg != 0 {
		goto bB
	}
	cE = 0
	c0 = cE
	c1 = cE
	c2 = aR
	c3 = dx
	c4 = cE
bC:
	gW = m.G5
	gX = *(*int32)(unsafe.Add(a, uint32(gW)))
	if 1073741823 < gX {
		br = c0
		bs = c1
		bt = gW
		bu = c2
		bv = c3
		bw = c4
		goto aq
	}
	gY = m.G5
	*(*int32)(unsafe.Add(a, uint32(gY))) = gX + 1
	br = c0
	bs = c1
	bt = gY
	bu = c2
	bv = c3
	bw = c4
	goto aq
ar:
	hW = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cd = *(*int32)(unsafe.Add(a, uint32(hW)))
	*(*int32)(unsafe.Add(a, uint32(hW))) = aj
	if cd == 0 {
		goto Q
	}
	hX = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < hX {
		goto Q
	}
	hY = hX + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = hY
	if hY != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
Q:
	if r == 0 {
		goto R
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < hZ {
		goto R
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = h0
	if h0 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	if E == 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < h1 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	h2 = h1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = h2
	if h2 != 0 {
		z = c
		A = g
		k = bk
		l = bl
		B = d
		n = bm
		H = bn
		I = bo
		o = bp
		p = bq
		C = f
		D = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = c
	A = g
	k = bk
	l = bl
	B = d
	n = bm
	H = bn
	I = bo
	o = bp
	p = bq
	C = f
	D = e
	goto b
e:
	bk = 0
	bl = ao
	bm = ap
	bn = aq
	bo = ar
	bp = as
	bq = at
	goto ar
d:
	dg = 0
	ao = dg
	ap = aa
	aq = ab
	ar = ac
	as = dg
	at = dg
	goto e
as:
	aa = R
	ab = bE
	ac = bD
	goto d
j:
	df = 0
	bk = bg
	bl = df
	bm = bh
	bn = bi
	bo = bj
	bp = df
	bq = df
	goto ar
o:
	hV = 0
	ao = b9
	ap = ca
	aq = cb
	ar = cc
	as = hV
	at = hV
	goto e
at:
	hk = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hk {
		goto au
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hl
	if hl != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
au:
	if hj == 0 {
		goto bD
	}
	lJ = m.Env.PyThreadState_Get(m)
	a = m.M
	lK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	lL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	lM = *(*int32)(unsafe.Add(a, uint32(b)+164))
	Fn805(m, lJ, lK, lL, lM)
	a = m.M
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b4
	lN = m.G1
	aa = b4
	ab = lN + 2244
	ac = 2873
	goto d
p:
	c8 = 0
	z = c
	A = g
	k = c8
	l = c8
	B = d
	n = bZ
	H = b0
	I = b1
	o = b2
	p = c8
	C = f
	D = b3
	goto b
a:
	bZ = u
	b0 = v
	b1 = w
	b2 = 0
	b3 = x
	goto p
g:
	u = 0
	v = aP
	w = eT
	x = e
	goto a
av:
	bZ = 0
	b0 = hh
	b1 = 2887
	b2 = hi
	b3 = e
	goto p
aw:
	hg = 0
	z = c
	A = g
	k = hg
	l = hg
	B = d
	n = hb
	H = hc
	I = hd
	o = he
	p = hf
	C = f
	D = s
	goto b
S:
	ha = 0
	hb = ha
	hc = c5
	hd = c6
	he = ha
	hf = c7
	goto aw
ax:
	hb = g7
	hc = g8
	hd = 2889
	he = g9
	hf = 0
	goto aw
ay:
	g7 = g5
	g8 = g6
	g9 = 0
	goto ax
az:
	g4 = 0
	z = c
	A = g
	k = g4
	l = g4
	B = d
	n = gZ
	H = g0
	I = g1
	o = g2
	p = g3
	C = f
	D = j
	goto b
k:
	gZ = a8
	g0 = a9
	g1 = ba
	g2 = bb
	g3 = 0
	goto az
q:
	a8 = 0
	a9 = bW
	ba = bX
	bb = bY
	goto k
bB:
	dy = b + 100
	aB = 0
	aC = aB
	ah = aB
	d = aR
	f = aB
	e = aB
	dz = aB
	dA = aB
bE:
	dB = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[33])))
	c = Fn1014(m, d, jh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	if c != 0 {
		goto bF
	}
	aS = 0
	z = aC
	A = ah
	k = aS
	l = aS
	B = d
	n = aS
	H = dB + 2244
	I = 2861
	o = aS
	p = aS
	C = f
	D = e
	goto b
bG:
	c0 = c
	c1 = g
	c2 = t
	c3 = F
	c4 = G
	goto bC
bF:
	if aC == 0 {
		goto T
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dC {
		goto T
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dD
	if dD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	jj = m.G33
	if ji != jj {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dE {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dE + 1
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	g = c
bJ:
	if ah == 0 {
		goto U
	}
	dF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < dF {
		goto U
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = dG
	if dG != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	aU = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	jl = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	cG = jl
bK:
	ai = *(*int32)(unsafe.Add(a, uint32(cG)))
	if ai == 0 {
		goto bL
	}
	jm = m.G5
	if ai != jm {
		goto bM
	}
bL:
	dH = *(*int32)(unsafe.Add(a, uint32(cG)+4))
	if dH != 0 {
		cG = dH
		goto bK
	}
	cH = 0
	aj = cH
	r = cH
	E = cH
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = g
	dK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dK {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = dK + 1
bO:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = jd
	jo = m.G1
	jp = *(*int32)(unsafe.Add(a, uint32(jo)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	aD = m.Env.PyObject_VectorcallMethod(m, jp, b+96, int32(-2147483646), int32(0))
	a = m.M
	dL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dL {
		goto aA
	}
	dM = dL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dM
	if dM != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if aD != 0 {
		goto bP
	}
	bD = 2864
bQ:
	jq = m.G1
	if aD != 0 {
		goto bR
	}
	bE = jq + 2244
bS:
	if aD == 0 {
		goto bT
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dN {
		goto aB
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dO
	if dO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
aB:
	dP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dP
	if r == dP {
		goto V
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < dQ {
		goto V
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = dR
	if dR != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
V:
	if aj == 0 {
		goto W
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < dS {
		goto W
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dT
	if dT != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
W:
	if E == 0 {
		goto h
	}
	dU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dU {
		goto h
	}
	dV = dU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dV
	if dV == 0 {
		goto aC
	}
h:
	ke = m.G1
	eT = 2879
	eU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if eU != -1 {
		goto bU
	}
	aP = ke + 2244
	goto g
bH:
	cF = m.Env.PyObject_Str(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cF
	jk = m.G1
	if cF != 0 {
		g = cF
		goto bJ
	}
	aT = 0
	z = c
	A = ah
	k = aT
	l = aT
	B = d
	n = aT
	H = jk + 2244
	I = 2862
	o = aT
	p = aT
	C = f
	D = e
	goto b
bM:
	dI = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dI {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = dI + 1
bV:
	cI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dJ {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dJ + 1
bW:
	jn = m.Env.PyException_GetTraceback(m, ai)
	a = m.M
	aj = ai
	r = cI
	E = jn
	goto bN
bP:
	bD = dA
	goto bQ
bR:
	bE = dz
	goto bS
aC:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto h
bT:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	jr = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(aU)+88))
	js = m.G51
	dX = 2864
	if dW == 0 {
		aa = R
		ab = jr + 2244
		ac = dX
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(js)))
	if ak == ad {
		goto X
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	dY = *(*int32)(unsafe.Add(a, uint32(jt)+84))
	if dY&67108864 == 0 {
		goto bX
	}
	ju = Fn1041(m, ak, ad)
	a = m.M
	cM = ju
aD:
	if cM == 0 {
		goto as
	}
X:
	d3 = m.G1
	Fn780(m, d3+5423, bD, bE)
	a = m.M
	Fn941(m, aU, b+172, b+168, b+164)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[35])))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if d5 == 0 {
		goto bY
	}
	jE = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, c, d4)
	a = m.M
	K = jE
bZ:
	jG = m.G1
	if K != 0 {
		goto b0
	}
	aa = R
	ab = jG + 2244
	ac = 2867
	goto d
bX:
	jv = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+84))
	if -1 < jw {
		goto r
	}
	if -1 < dY {
		goto r
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ak)+84))
	if jx&1073741824 == 0 {
		goto r
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+87)))
	if jy&64 == 0 {
		goto r
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if cJ == 0 {
		goto b1
	}
	jz = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	if 1 <= dZ {
		goto b2
	}
	aa = R
	ab = jz + 2244
	ac = dX
	goto d
r:
	jC = m.Env.PyErr_GivenExceptionMatches(m, ak, ad)
	a = m.M
	cM = jC
	goto aD
b1:
	cL = ak
b3:
	if cL == 0 {
		goto b4
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(cL)+128))
	if d2 != ad {
		cL = d2
		goto b3
	}
	goto X
b2:
	cK = cJ + 16
	d0 = dZ
b5:
	jA = *(*int32)(unsafe.Add(a, uint32(cK)))
	if jA == ad {
		goto X
	}
	d1 = d0 + -1
	if d1 != 0 {
		cK = cK + 4
		d0 = d1
		goto b5
	}
	goto as
b4:
	jB = m.G23
	cM = base.B2i32(ad == jB)
	goto aD
bY:
	jF = m.Env.PyObject_GetAttr(m, c, d4)
	a = m.M
	K = jF
	goto bZ
b0:
	d6 = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[36])))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[37])))
	if d7 < 1 {
		goto aE
	}
	jH = *(*int32)(unsafe.Add(a, uint32(bF)+16))
	if jH != 16 {
		goto aE
	}
	d8 = m.G1
	d9 = d7 + -1
	*(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[37]))) = d9
	aV = *(*int32)(unsafe.Add(a, uint32(d8+909828+d9<<2)+uint32(_consts[38])))
	iQ = 0
	*(*int64)(unsafe.Add(a, uint32(aV)+8)) = iQ
	*(*int64)(unsafe.Add(a, uint32(aV))) = iQ
	jI = m.Env.PyObject_Init(m, aV, bF)
	a = m.M
	m.Env.PyObject_GC_Track(m, aV)
	a = m.M
	al = aV
b6:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = K
	ee = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ee {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ee + 1
b7:
	jK = m.G2
	aW = m.G1
	jL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[39])))
	jM = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[40])))
	jN = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[41])))
	jO = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[42])))
	jP = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[43])))
	S = Fn939(m, jL, jK+322, jM, al, jN, jO, jP)
	a = m.M
	if S == 0 {
		aX = al
		goto Y
	}
	ef = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ef {
		goto aF
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = eg
	if eg != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aF:
	eh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eh {
		goto aG
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ei
	if ei != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aG:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(S)+60)))
	jR = 1
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(jR)
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ej
	if jQ != ej {
		ek = m.G1
		jS = m.G34
		jT = *(*int32)(unsafe.Add(a, uint32(jS)))
		m.Env.PyErr_SetString(m, jT, ek+57949)
		a = m.M
		b9 = S
		ca = R
		cb = ek + 2244
		cc = 2866
		goto o
	}
	jW = m.G5
	jX = Fn796(m, S, jW, b+96)
	a = m.M
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(S)+60)) = uint8(ep)
	jY = m.G1
	eq = 2866
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if T != 0 {
		goto b8
	}
	b9 = S
	ca = ep
	cb = jY + 2244
	cc = eq
	goto o
Y:
	bG = 2866
	el = m.G1
	em = el + 2244
	Fn780(m, el+33811, bG, em)
	a = m.M
	en = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < en {
		bg = K
		bh = R
		bi = em
		bj = bG
		goto j
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = eo
	jU = m.G1
	if eo == 0 {
		goto b9
	}
	bg = K
	bh = R
	bi = jU + 2244
	bj = bG
	goto j
aE:
	jJ = *(*int32)(unsafe.Add(a, uint32(bF)+152))
	ea = m.T0[jJ].(func(*base.Module, int32, int32) int32)(m, bF, 0)
	a = m.M
	if ea != 0 {
		al = ea
		goto b6
	}
	eb = m.G5
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741823 < ec {
		aX = eb
		goto Y
	}
	ed = m.G5
	*(*int32)(unsafe.Add(a, uint32(ed))) = ec + 1
	aX = ed
	goto Y
b9:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	jV = m.G1
	bg = K
	bh = R
	bi = jV + 2244
	bj = bG
	goto j
b8:
	er = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < er {
		goto aH
	}
	es = er + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = es
	if es != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aH:
	jZ = m.G26
	if T == jZ {
		goto aI
	}
	j0 = m.G14
	if T == j0 {
		goto aI
	}
	j1 = m.G5
	if T != j1 {
		goto ca
	}
aI:
	j2 = m.G26
	ev = base.B2i32(T == j2)
cb:
	ew = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ew {
		goto aJ
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ex
	if ex != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
aJ:
	if ev != 0 {
		goto cc
	}
	j4 = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[44])))
	j5 = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(j5)+72))
	if ez == 0 {
		goto cd
	}
	j6 = m.T0[ez].(func(*base.Module, int32, int32) int32)(m, bC, ey)
	a = m.M
	L = j6
ce:
	j8 = m.G1
	am = 0
	eA = 2871
	if L != 0 {
		goto cf
	}
	b9 = am
	ca = 0
	cb = j8 + 2244
	cc = eA
	goto o
ca:
	j3 = m.G1
	et = 0
	eu = m.Env.PyObject_IsTrue(m, T)
	a = m.M
	if et <= eu {
		ev = eu
		goto cb
	}
	bg = T
	bh = et
	bi = j3 + 2244
	bj = eq
	goto j
cc:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bH == 0 {
		goto Z
	}
	eD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < eD {
		goto Z
	}
	eE = eD + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = eE
	if eE != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
Z:
	eF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	bI = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bI == eF {
		goto aa
	}
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		goto aa
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = eH
	if eH != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aa:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eI
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bJ == eI {
		goto ab
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < eJ {
		goto ab
	}
	eK = eJ + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = eK
	if eK != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
ab:
	eL = *(*int32)(unsafe.Add(a, uint32(aU)+92))
	bK = *(*int32)(unsafe.Add(a, uint32(eL)))
	*(*int32)(unsafe.Add(a, uint32(eL))) = aj
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eM
	if bK == eM {
		goto ac
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < eN {
		goto ac
	}
	eO = eN + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = eO
	if eO != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
ac:
	if r == 0 {
		goto ad
	}
	eP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < eP {
		goto ad
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = eQ
	if eQ != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ad:
	if E == 0 {
		goto h
	}
	eR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < eR {
		goto h
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eS
	if eS != 0 {
		goto h
	}
	goto aC
cd:
	j7 = m.Env.PyObject_GetAttr(m, bC, ey)
	a = m.M
	L = j7
	goto ce
cf:
	j9 = m.G26
	if L == j9 {
		goto aK
	}
	ka = m.G14
	if L == ka {
		goto aK
	}
	kb = m.G5
	if L != kb {
		goto cg
	}
aK:
	kc = m.G26
	hj = base.B2i32(L == kc)
	goto at
cg:
	kd = m.G1
	eB = 0
	eC = m.Env.PyObject_IsTrue(m, L)
	a = m.M
	if eB <= eC {
		hj = eC
		goto at
	}
	bg = L
	bh = eB
	bi = kd + 2244
	bj = eA
	goto j
bU:
	aE = m.Env.PyLong_FromSsize_t(m, eU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aE
	kf = m.G1
	if aE == 0 {
		aP = kf + 2244
		goto g
	}
	aF = Fn948(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aF
	kg = m.G1
	if aF == 0 {
		aP = kg + 2244
		goto g
	}
	kh = m.G1
	eV = m.Env.PyObject_Size(m, aF)
	a = m.M
	if eV == -1 {
		aP = kh + 2244
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < eW {
		goto aL
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = eX
	if eX != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
aL:
	aG = m.Env.PyLong_FromSsize_t(m, eV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aG
	ki = m.G1
	if aG == 0 {
		aP = ki + 2244
		goto g
	}
	aH = Fn1156(m, dw, aG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aH
	kj = m.G1
	if aH == 0 {
		aP = kj + 2244
		goto g
	}
	eY = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < eY {
		goto aM
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eZ
	if eZ != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
aM:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = N
	kk = m.G1
	e0 = Fn1157(m, aE, aH)
	a = m.M
	if !(N <= e0) {
		u = N
		v = kk + 2244
		w = eT
		x = e
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < e1 {
		goto aN
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = e2
	if e2 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < e3 {
		goto aO
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = e4
	if e4 != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
aO:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e5
	if e0 == e5 {
		goto ch
	}
	aI = Fn948(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aI
	kl = m.G1
	cN = 2880
	if aI != 0 {
		goto ci
	}
	u = N
	v = kl + 2244
	w = cN
	x = e
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	lI = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if lI != 0 {
		aC = c
		ah = g
		d = t
		f = F
		e = G
		dz = bE
		dA = bD
		goto bE
	}
	goto bG
l:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	P = a4
	t = a5
	F = a6
	G = a7
	goto c
ch:
	kp = m.G1
	fb = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[45])))
	kq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(kq)+72))
	if fc == 0 {
		goto cj
	}
	kr = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	O = kr
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	kt = m.G1
	fd = 2885
	if O != 0 {
		goto cl
	}
	u = N
	v = kt + 2244
	w = fd
	x = e
	goto a
ci:
	aJ = m.Env.PyNumber_InPlaceAdd(m, aI, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aJ
	km = m.G1
	if aJ == 0 {
		u = N
		v = km + 2244
		w = cN
		x = e
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < e6 {
		goto aP
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = e7
	if e7 != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
aP:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cO
	kn = Fn1016(m, h, -1, aJ, 1)
	a = m.M
	ko = m.G1
	if !(cO <= kn) {
		u = cO
		v = ko + 2244
		w = cN
		x = e
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if !(e8 <= 1073741823) {
		P = b + 164
		t = d
		F = f
		G = e
		goto c
	}
	e9 = e8 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = e9
	fa = b + 164
	if e9 == 0 {
		a3 = aJ
		a4 = fa
		a5 = d
		a6 = f
		a7 = e
		goto l
	}
	P = fa
	t = d
	F = f
	G = e
	goto c
cj:
	ks = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	O = ks
	goto ck
cl:
	ku = m.G26
	if O == ku {
		goto aQ
	}
	kv = m.G14
	if O == kv {
		goto aQ
	}
	kw = m.G5
	if O != kw {
		goto cm
	}
aQ:
	kx = m.G26
	fg = base.B2i32(O == kx)
cn:
	fh = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fh {
		goto aR
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = fi
	if fi != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
aR:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fj
	if fg == fj {
		i = e
		goto ae
	}
	kz = m.G1
	cP = 2886
	fk = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if fk != -1 {
		goto co
	}
	u = N
	v = kz + 2244
	w = cP
	x = e
	goto a
cm:
	ky = m.G1
	fe = 0
	ff = m.Env.PyObject_IsTrue(m, O)
	a = m.M
	if fe <= ff {
		fg = ff
		goto cn
	}
	bZ = 0
	b0 = ky + 2244
	b1 = fd
	b2 = fe
	b3 = e
	goto p
cp:
	gb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = gb
	gc = m.G1
	la = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[46])))
	cU = *(*int32)(unsafe.Add(a, uint32(gc)+uint32(_consts[47])))
	lb = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	a1 = m.Env.X_PyDict_GetItem_KnownHash(m, la, cU, lb)
	a = m.M
	if a1 == gb {
		goto cq
	}
	gd = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gd {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = gd + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a1
	af = a1
cs:
	lh = *(*int32)(unsafe.Add(a, uint32(af)+4))
	li = m.G32
	if lh == li {
		goto ct
	}
	a2 = af
	aM = 0
	gk = -2147483647
	gl = dy
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aM
	j = Fn772(m, a2, gl, gk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = j
	if aM == 0 {
		goto af
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gm {
		goto af
	}
	gn = gm + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gn
	if gn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
af:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	gp = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gp {
		goto aS
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gq
	if gq != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aS:
	cW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cW
	lj = m.G1
	if j != 0 {
		goto cv
	}
	u = cW
	v = lj + 2244
	w = 2897
	x = i
	goto a
cw:
	an = m.Env.PySequence_List(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = an
	k8 = m.G1
	if an != 0 {
		goto cx
	}
	u = N
	v = k8 + 2244
	w = 2893
	x = i
	goto a
aT:
	V = m.Env.PyNumber_Add(m, s, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	k1 = m.G1
	if V != 0 {
		goto cy
	}
	g7 = 0
	g8 = k1 + 2244
	g9 = cT
	goto ax
ae:
	fU = m.G1
	bN = 0
	kZ = *(*int32)(unsafe.Add(a, uint32(fU)+uint32(_consts[34])))
	k0 = m.Env.PyObject_HasAttrWithError(m, c, kZ)
	a = m.M
	switch k0 + 1 {
	case 0:
		z = c
		A = g
		k = bN
		l = bN
		B = d
		n = N
		H = fU + 2244
		I = 2891
		o = bN
		p = bN
		C = f
		D = i
		goto b
	case 1:
		goto cw
	default:
		goto cp
	}
co:
	aK = m.Env.PyLong_FromSsize_t(m, fk+1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aK
	kA = m.G1
	if aK == 0 {
		u = N
		v = kA + 2244
		w = cP
		x = e
		goto a
	}
	kB = m.G1
	cQ = 0
	fl = Fn1157(m, aK, dw)
	a = m.M
	if !(cQ <= fl) {
		bZ = 0
		b0 = kB + 2244
		b1 = cP
		b2 = cQ
		b3 = e
		goto p
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < fm {
		goto aU
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = fn
	if fn != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aU:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = fo
	if fl == fo {
		i = e
		goto ae
	}
	fp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fp
	fq = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[46])))
	cR = *(*int32)(unsafe.Add(a, uint32(fq)+uint32(_consts[47])))
	kD = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	aY = m.Env.X_PyDict_GetItem_KnownHash(m, kC, cR, kD)
	a = m.M
	if aY == fp {
		goto cz
	}
	fr = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fr {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = fr + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aY
	ae = aY
cB:
	kJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	kK = m.G32
	if kJ == kK {
		goto cC
	}
	aZ = ae
	aL = 0
	fy = -2147483647
	fz = dy
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aL
	s = Fn772(m, aZ, fz, fy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = s
	if aL == 0 {
		goto ag
	}
	fA = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < fA {
		goto ag
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = fB
	if fB != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	fC = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < fC {
		goto aV
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fD
	if fD != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aV:
	cT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cT
	kL = m.G1
	if s != 0 {
		goto cE
	}
	hh = kL + 2244
	hi = cT
	goto av
cz:
	fs = m.Env.PyErr_Occurred(m)
	a = m.M
	if fs == 0 {
		goto aW
	}
	kE = m.G20
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = m.Env.PyErr_GivenExceptionMatches(m, fs, kF)
	a = m.M
	if kG != 0 {
		goto cF
	}
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ft
	kH = m.G1
	u = ft
	v = kH + 2244
	w = 2887
	x = e
	goto a
aW:
	cS = Fn783(m, cR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cS
	kI = m.G1
	if cS != 0 {
		ae = cS
		goto cB
	}
	hh = kI + 2244
	hi = cQ
	goto av
cF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aW
cC:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fu = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < fu {
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = fu + 1
cG:
	fv = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < fv {
		goto cH
	}
	*(*int32)(unsafe.Add(a, uint32(bM))) = fv + 1
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bM
	fw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < fw {
		goto aX
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = fx
	if fx != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aX:
	aZ = bM
	aL = bL
	fy = 2
	fz = b + 96
	goto cD
cE:
	if e == 0 {
		goto ah
	}
	fE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < fE {
		goto ah
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = fF
	if fF != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	kM = m.G26
	if s == kM {
		goto aY
	}
	kN = m.G14
	if s == kN {
		goto aY
	}
	kO = m.G5
	if s != kO {
		goto cI
	}
aY:
	kP = m.G26
	fI = base.B2i32(s == kP)
cJ:
	if fI != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c
	fJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fJ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = fJ + 1
cK:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = fK
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	U = m.Env.PyObject_VectorcallMethod(m, kS, b+96, int32(-2147483647), fK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = U
	fL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < fL {
		goto aZ
	}
	fM = fL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fM
	if fM != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aZ:
	fN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fN
	kT = m.G1
	fO = 2888
	if U != 0 {
		goto cL
	}
	c5 = kT + 2244
	c6 = fO
	c7 = fN
	goto S
cI:
	kQ = m.G1
	fG = 0
	fH = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if fG <= fH {
		fI = fH
		goto cJ
	}
	c5 = kQ + 2244
	c6 = 2888
	c7 = fG
	goto S
cL:
	kU = m.G26
	if U == kU {
		goto a0
	}
	kV = m.G14
	if U == kV {
		goto a0
	}
	kW = m.G5
	if U != kW {
		goto cM
	}
a0:
	kX = m.G26
	fR = base.B2i32(U == kX)
cN:
	fS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < fS {
		goto a1
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = fT
	if fT != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	if fR != 0 {
		goto aT
	}
	i = s
	goto ae
cM:
	kY = m.G1
	fP = 0
	fQ = m.Env.PyObject_IsTrue(m, U)
	a = m.M
	if fP <= fQ {
		fR = fQ
		goto cN
	}
	c5 = kY + 2244
	c6 = fO
	c7 = fP
	goto S
cy:
	k2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	k3 = m.G11
	if k2 != k3 {
		goto cO
	}
	fV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if fV <= bO {
		goto a2
	}
	if bO <= fV>>1 {
		goto a2
	}
	fW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fW {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fW + 1
cP:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bO + 1
	k4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(k4+bO<<2))) = V
s:
	f2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if f2 <= 1073741823 {
		goto cQ
	}
	P = b + 164
	t = d
	F = f
	G = s
	goto c
cO:
	fY = m.G1
	k7 = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	fZ = 0
	bP = m.Env.PyObject_VectorcallMethod(m, k7, b+96, int32(-2147483646), fZ)
	a = m.M
	if bP != 0 {
		goto cR
	}
	g5 = fZ
	g6 = fY + 2244
	goto ay
a2:
	k5 = m.G1
	fX = 0
	k6 = m.Env.PyList_Append(m, h, V)
	a = m.M
	if fX <= k6 {
		goto s
	}
	g5 = fX
	g6 = k5 + 2244
	goto ay
cR:
	f0 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < f0 {
		goto s
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = f1
	if f1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto s
cQ:
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = f3
	f4 = b + 164
	if f3 == 0 {
		a3 = V
		a4 = f4
		a5 = d
		a6 = f
		a7 = s
		goto l
	}
	P = f4
	t = d
	F = f
	G = s
	goto c
cx:
	if f == 0 {
		goto ai
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < f5 {
		goto ai
	}
	f6 = f5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = f6
	if f6 != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ai:
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f7
	a0 = m.Env.PyNumber_Add(m, an, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a0
	k9 = m.G1
	if a0 == 0 {
		bQ = 0
		z = c
		A = g
		k = bQ
		l = bQ
		B = d
		n = f7
		H = k9 + 2244
		I = 2894
		o = bQ
		p = bQ
		C = an
		D = i
		goto b
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(f8 <= 1073741823) {
		P = b + 164
		t = a0
		F = an
		G = i
		goto c
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f9
	ga = b + 164
	if f9 == 0 {
		a3 = d
		a4 = ga
		a5 = a0
		a6 = an
		a7 = i
		goto l
	}
	P = ga
	t = a0
	F = an
	G = i
	goto c
cq:
	ge = m.Env.PyErr_Occurred(m)
	a = m.M
	if ge == 0 {
		goto a3
	}
	lc = m.G20
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	le = m.Env.PyErr_GivenExceptionMatches(m, ge, ld)
	a = m.M
	if le != 0 {
		goto cS
	}
	gf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gf
	lf = m.G1
	u = gf
	v = lf + 2244
	w = 2897
	x = i
	goto a
a3:
	cV = Fn783(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cV
	lg = m.G1
	if cV != 0 {
		af = cV
		goto cs
	}
	u = N
	v = lg + 2244
	w = 2897
	x = i
	goto a
cS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a3
ct:
	bR = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(af)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < gg {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = gg + 1
cT:
	gh = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < gh {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = gh + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bS
	gi = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gi {
		goto a4
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gj
	if gj != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
a4:
	a2 = bS
	aM = bR
	gk = 2
	gl = b + 96
	goto cu
cv:
	if i == 0 {
		goto aj
	}
	gr = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gr {
		goto aj
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	if gs != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	lk = m.G26
	if j == lk {
		goto a5
	}
	ll = m.G14
	if j == ll {
		goto a5
	}
	lm = m.G5
	if j != lm {
		goto cV
	}
a5:
	ln = m.G26
	gv = base.B2i32(j == ln)
cW:
	if gv != 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = c
	gw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gw {
		goto cX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = gw + 1
cX:
	gx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gx
	lp = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	W = m.Env.PyObject_VectorcallMethod(m, lq, b+96, int32(-2147483647), gx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = W
	gy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < gy {
		goto a7
	}
	gz = gy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = gz
	if gz != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bT
	lr = m.G1
	gA = 2898
	if W != 0 {
		goto cY
	}
	bW = lr + 2244
	bX = gA
	bY = bT
	goto q
cV:
	lo = m.G1
	gt = 0
	gu = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if gt <= gu {
		gv = gu
		goto cW
	}
	bW = lo + 2244
	bX = 2898
	bY = gt
	goto q
cZ:
	aN = Fn948(m, h, -1, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aN
	lE = m.G1
	cY = 2902
	if aN != 0 {
		goto c0
	}
	bW = lE + 2244
	bX = cY
	bY = bT
	goto q
a6:
	X = m.Env.PyNumber_Add(m, j, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = X
	lx = m.G1
	cX = 2899
	if X != 0 {
		goto c1
	}
	a8 = cW
	a9 = lx + 2244
	ba = cX
	bb = 0
	goto k
cY:
	ls = m.G26
	if W == ls {
		goto a8
	}
	lt = m.G14
	if W == lt {
		goto a8
	}
	lu = m.G5
	if W != lu {
		goto c2
	}
a8:
	lv = m.G26
	gE = base.B2i32(W == lv)
c3:
	gF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gF {
		goto a9
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gG
	if gG != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
a9:
	if gE == 0 {
		goto cZ
	}
	goto a6
c2:
	lw = m.G1
	gB = 0
	gC = m.Env.PyObject_IsTrue(m, W)
	a = m.M
	if gB <= gC {
		gE = gC
		goto c3
	}
	gD = 0
	gZ = gD
	g0 = lw + 2244
	g1 = gA
	g2 = gD
	g3 = gB
	goto az
c1:
	ly = *(*int32)(unsafe.Add(a, uint32(h)+4))
	lz = m.G11
	if ly != lz {
		goto c4
	}
	gH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if gH <= bU {
		goto ba
	}
	if bU <= gH>>1 {
		goto ba
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = gI + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bU + 1
	lA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(lA+bU<<2))) = X
t:
	gO = *(*int32)(unsafe.Add(a, uint32(X)))
	if gO <= 1073741823 {
		goto c6
	}
	P = b + 164
	t = d
	F = f
	G = j
	goto c
c4:
	gK = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(gK)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	gL = 0
	bV = m.Env.PyObject_VectorcallMethod(m, lD, b+96, int32(-2147483646), gL)
	a = m.M
	if bV != 0 {
		goto c7
	}
	a8 = gL
	a9 = gK + 2244
	ba = cX
	bb = 0
	goto k
ba:
	lB = m.G1
	gJ = 0
	lC = m.Env.PyList_Append(m, h, X)
	a = m.M
	if gJ <= lC {
		goto t
	}
	a8 = gJ
	a9 = lB + 2244
	ba = cX
	bb = 0
	goto k
c7:
	gM = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < gM {
		goto t
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = gN
	if gN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	goto t
c6:
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gP
	gQ = b + 164
	if gP == 0 {
		a3 = X
		a4 = gQ
		a5 = d
		a6 = f
		a7 = j
		goto l
	}
	P = gQ
	t = d
	F = f
	G = j
	goto c
c0:
	aO = m.Env.PyNumber_InPlaceAdd(m, aN, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aO
	lF = m.G1
	if aO == 0 {
		bW = lF + 2244
		bX = cY
		bY = bT
		goto q
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gR {
		goto bb
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gS
	if gS != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bb:
	cZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cZ
	lG = Fn1016(m, h, -1, aO, 1)
	a = m.M
	lH = m.G1
	if !(cZ <= lG) {
		a8 = cZ
		a9 = lH + 2244
		ba = cY
		bb = 0
		goto k
	}
	gT = *(*int32)(unsafe.Add(a, uint32(aO)))
	if !(gT <= 1073741823) {
		P = b + 172
		t = d
		F = f
		G = j
		goto c
	}
	gU = gT + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = gU
	gV = b + 172
	if gU != 0 {
		P = gV
		t = d
		F = f
		G = j
		goto c
	}
	a3 = aO
	a4 = gV
	a5 = d
	a6 = f
	a7 = j
	goto l
bD:
	aQ = 2875
	hm = m.G1
	lO = *(*int32)(unsafe.Add(a, uint32(hm)+uint32(_consts[50])))
	ag = Fn769(m, lO)
	a = m.M
	if ag == 0 {
		b9 = am
		ca = 0
		cb = hm + 2244
		cc = aQ
		goto o
	}
	lP = m.G1
	hn = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[51])))
	lQ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(lQ)+72))
	if ho == 0 {
		goto c8
	}
	lR = m.T0[ho].(func(*base.Module, int32, int32) int32)(m, ag, hn)
	a = m.M
	y = lR
c9:
	lT = m.G1
	if y != 0 {
		goto da
	}
	hp = 0
	ao = am
	ap = hp
	aq = lT + 2244
	ar = aQ
	as = hp
	at = ag
	goto e
c8:
	lS = m.Env.PyObject_GetAttr(m, ag, hn)
	a = m.M
	y = lS
	goto c9
da:
	hq = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < hq {
		goto bc
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = hr
	if hr != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
bc:
	lU = m.G1
	hs = *(*int32)(unsafe.Add(a, uint32(lU)+uint32(_consts[52])))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ht = *(*int32)(unsafe.Add(a, uint32(lV)+72))
	if ht == 0 {
		goto db
	}
	lW = m.T0[ht].(func(*base.Module, int32, int32) int32)(m, c, hs)
	a = m.M
	q = lW
dc:
	lY = m.G1
	if q != 0 {
		goto dd
	}
	hu = 0
	ao = am
	ap = hu
	aq = lY + 2244
	ar = 2876
	as = y
	at = hu
	goto e
db:
	lX = m.Env.PyObject_GetAttr(m, c, hs)
	a = m.M
	q = lX
	goto dc
dd:
	c9 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	lZ = m.G33
	if c9 != lZ {
		goto de
	}
	hv = *(*int32)(unsafe.Add(a, uint32(q)))
	if hv <= 1073741823 {
		goto df
	}
	Q = q
ak:
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mh = m.G33
	if db != mh {
		goto dg
	}
	hy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hy {
		Z = c
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = hy + 1
	Z = c
bd:
	b8 = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = mu
	mv = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = mw
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	hz = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	mx = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	my = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	hB = 25
	hC = 31
	hD = 2
	hE = 7
	bc = Fn935(m, b+96, 5, mx+my+66, hA<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hA)>>(uint(hD)%32))&hE|(hz<<(uint(hB)%32)>>(uint(hC)%32)+int32(uint32(hz)>>(uint(hD)%32))&hE))
	a = m.M
	if bc != 0 {
		goto dh
	}
	ao = am
	ap = Q
	aq = b8 + 2244
	ar = 2876
	as = y
	at = Z
	goto e
be:
	if 1073741823 < da {
		Q = b6
		goto ak
	}
	hx = da + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = hx
	if hx != 0 {
		Q = b6
		goto ak
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	Q = b6
	goto ak
de:
	l4 = m.G27
	if c9 != l4 {
		goto di
	}
	l5 = m.G27
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+44))
	l7 = m.T0[l6].(func(*base.Module, int32) int32)(m, q)
	a = m.M
	b5 = l7
bf:
	mf = m.G1
	if b5 != 0 {
		goto dj
	}
	ao = am
	ap = 0
	aq = mf + 2244
	ar = 2876
	as = y
	at = q
	goto e
df:
	hw = hv + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = hw
	da = hw
	b6 = q
	goto be
di:
	l8 = m.G25
	if c9 == l8 {
		l9 = m.G25
		ma = *(*int32)(unsafe.Add(a, uint32(l9)+44))
		mb = m.T0[ma].(func(*base.Module, int32) int32)(m, q)
		a = m.M
		b5 = mb
		goto bf
	}
	mc = m.G1
	md = *(*int32)(unsafe.Add(a, uint32(mc)+uint32(_consts[56])))
	me = m.Env.PyObject_Format(m, q, md)
	a = m.M
	b5 = me
	goto bf
dj:
	mg = *(*int32)(unsafe.Add(a, uint32(q)))
	da = mg
	b6 = b5
	goto be
dg:
	mi = m.G27
	if db != mi {
		goto dk
	}
	mj = m.G27
	mk = *(*int32)(unsafe.Add(a, uint32(mj)+44))
	ml = m.T0[mk].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	b7 = ml
bg:
	mt = m.G1
	if b7 != 0 {
		Z = b7
		goto bd
	}
	ao = am
	ap = Q
	aq = mt + 2244
	ar = 2876
	as = y
	at = 0
	goto e
dk:
	mm = m.G25
	if db == mm {
		mn = m.G25
		mo = *(*int32)(unsafe.Add(a, uint32(mn)+44))
		mp = m.T0[mo].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		b7 = mp
		goto bg
	}
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[56])))
	ms = m.Env.PyObject_Format(m, c, mr)
	a = m.M
	b7 = ms
	goto bg
dh:
	hF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < hF {
		goto bh
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = hG
	if hG != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bh:
	hH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < hH {
		goto bi
	}
	hI = hH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = hI
	if hI != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
bi:
	mz = *(*int32)(unsafe.Add(a, uint32(y)+4))
	mA = m.G32
	if mz == mA {
		goto dl
	}
	hN = -2147483647
	de = 0
	bd = y
	hO = b + 160
dm:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = de
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bc
	be = Fn772(m, bd, hO, hN)
	a = m.M
	Fn746(m, de)
	a = m.M
	hP = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < hP {
		goto bj
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = hQ
	if hQ != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
bj:
	hR = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < hR {
		goto bk
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = hS
	if hS != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
bk:
	mB = m.G1
	if be != 0 {
		goto dn
	}
	aa = 0
	ab = mB + 2244
	ac = aQ
	goto d
dl:
	dc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(y)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < hJ {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = hJ + 1
do:
	hK = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < hK {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = hK + 1
dp:
	hL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hL {
		goto bl
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hM
	if hM != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
bl:
	hN = 2
	de = dd
	bd = dc
	hO = b + 156
	goto dm
dn:
	bf = 0
	Fn815(m, be, bf, bf)
	a = m.M
	mC = m.G1
	hT = *(*int32)(unsafe.Add(a, uint32(be)))
	if !(hT <= 1073741823) {
		aa = bf
		ab = mC + 2244
		ac = aQ
		goto d
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hU
	mD = m.G1
	if hU != 0 {
		aa = bf
		ab = mD + 2244
		ac = aQ
		goto d
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	mE = m.G1
	aa = bf
	ab = mE + 2244
	ac = aQ
	goto d
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var jF, b, a1, jG, cy, cz, dR, cA, dS, cB, dT, cC, dU, cD, dV, cE int32
	var dW, cF, dX, cG, dY, cH, jH, jI, jJ, jK, cI, dZ, jL, jM, d0, jN int32
	var jO, jP, jQ, d1, jR, jS, d2, jT, bG, d3, a2, d4, jU, d5, jV, d6 int32
	var a3, jW, cJ, jX, cK, jY, cL, d7, cM, d8, cN, d9, cO, ea, cP, eb int32
	var cQ, ec, cR, ed, cS, ee, jZ, j0, cT, ef, j1, j2, eg, j3, j4, j5 int32
	var j6, eh, j7, j8, ei, j9, bH, ej, cU, ek, ka, el, kb, em, a4, kc int32
	var en, eo, kd, ke, kf, P, B, Q, a5, q, C, c, s, ep, kg, kh int32
	var ki, kj, kk, kl, eq, er, es, R, et, eu, ev, ew, ex, e, ey, ez int32
	var eA, cV, km, kn, w, eB, eC, ko, a6, kp, kq, cW, kr, ks, kt, eD int32
	var G, eE, ku, kv, kw, kx, ky, cX, eF, eG, eH, kz, a7, eI, eJ, kA int32
	var cY, eK, kB, kC, eL, kD, kE, eM, eN, eO, eP, f, eQ, kF, S, eR int32
	var kG, kH, D, eS, eT, eU, eV, eW, bI, kI, kJ, kK, kL, eX, eY, eZ int32
	var e0, e1, kM, kN, kO, kP, e2, e3, kQ, cZ, e4, kR, kS, a8, e5, e6 int32
	var e7, kT, T, e8, kU, kV, x, e9, fa, fb, fc, fd, bJ, fe, kW, kX int32
	var ff, fg, fh, fi, fj, bK, bL, bM, bN, bO, bP, kY, fk, fl, kZ, c0 int32
	var bQ, bR, bS, fm, g, bT, a9, fn, c1, j, k, l, d, z, k0, k1 int32
	var fo, k2, c2, fp, c3, fq, c4, fr, c5, fs, ft, k3, k4, k5, fu, fv int32
	var n, av, fw, k6, k7, fx, fy, bU, fz, k8, fA, c6, fB, fC, ba, k9 int32
	var la, lb, lc, fD, fE, fF, ld, le, lf, bV, fG, c7, fH, fI, fJ, c8 int32
	var bb, bc, fK, fL, y, fM, fN, lg, c9, U, bd, lh, li, fO, fP, fQ int32
	var fR, fS, h, o, fT, fU, fV, fW, lj, da, fX, lk, ll, H, fY, fZ int32
	var f0, f1, lm, ln, V, f2, f3, f4, f5, lo, lp, aw, f6, f7, f8, f9 int32
	var ga, gb, gc, gd, ge, lq, bW, lr, E, gf, gg, ls, lt, lu, gh, I int32
	var lv, lw, db, dc, gi, gj, gk, gl, be, gm, ax, gn, bX, gp, gq, gr int32
	var gs, gt, gu, gv, gw, lx, ly, lz, gx, J, lA, lB, dd, de, gy, gz int32
	var gA, gB, bf, gC, ay, gD, bY, gE, gF, gG, gH, gI, gJ, gK, i, lC int32
	var lD, lE, lF, gL, gM, gN, gO, gP, gQ, lG, df, lH, bg, gR, gS, lI int32
	var lJ, lK, gT, K, lL, gU, lM, gV, lN, lO, F, gW, gX, W, gY, gZ int32
	var g0, lP, g1, lQ, lR, dg, dh, g2, g3, g4, g5, az, g6, g7, bh, bZ int32
	var g8, g9, ha, hb, hc, hd, he, hf, hg, hh, di, hi, hj, hk, hl, hm int32
	var lS, hn, ho, lT, lU, lV, hp, hq, hr, hs, ht, hu, hv, X, bi, bj int32
	var bk, bl, bm, bn, bo, hw, hx, hy, lW, hz, lX, dj, lY, bp, hA, hB int32
	var lZ, l4, l5, hC, L, l6, l7, dk, dl, hD, hE, hF, hG, bq, aA, hH int32
	var hI, b0, hJ, hK, hL, hM, hN, hO, Y, l8, dm, l9, br, hP, hQ, ma int32
	var mb, mc, hR, N, md, hS, me, hT, mf, mg, A, bs, hU, hV, hW, mh int32
	var dn, mi, bt, hX, hY, mj, mk, ml, hZ, O, mm, mn, do, dp, h0, h1 int32
	var h2, h3, aB, h4, bu, h5, dq, h6, h7, h8, h9, aC, b1, ia, ib, mo int32
	var mp, dr, ds, ic, id, ie, ig, bv, aD, ih, ii, b2, ij, ik, il, im int32
	var in, io, ip, iq, aE, dt, du, dv, dw, dx, b3, ir, dy, t, p, u int32
	var v, is, mq, mr, aF, it, iu, iv, iw, ix, ms, mt, mu, mv, iy, iz int32
	var iA, mw, mx, b4, iB, iC, iD, iE, my, mz, iF, iG, iH, dz, dA, dB int32
	var dC, dD, dE, dF, dG, dH, iI, dI, dJ, dK, dL, dM, dN, dO, dP, b5 int32
	var iJ, iK, aG, aH, aI, aJ, aK, aL, aM, aN, iL, iM, Z, aa, ab, ac int32
	var ad, ae, af, bw, bx, by, bz, bA, bB, bC, iN, iO, ag, ah, ai, aj int32
	var ak, al, am, an, aO, aP, aQ, aR, aS, aT, aU, aV, iP, iQ, b6, b7 int32
	var b8, b9, ca, cb, cc, iR, cd, ce, cf, iS, iT, iU, iV, iW, ao, ap int32
	var aq, ar, as, at, au, iX, bD, aW, aX, r, aY, aZ, a0, iY, iZ, i0 int32
	var i1, i2, i3, i4, i5, i6, i7, cg, i8, i9, ch, ja, jb, ci, jc, jd int32
	var cj, je, jf, ck, jg, jh, cl, ji, jj, cm, jk, jl, cn, jm, jn, dQ int32
	var co, mA, mB, mC, cp, jo, jp, cq, jq, jr, cr, js, jt, cs, ju, jv int32
	var ct, jw, jx, cu, jy, jz, cv, jA, jB, cw, jC, jD, jE, bE, bF int32
	var cx, mD, mE, mF, mG int64
	_, _, _, _, _, _ = kc, kf, lc, lf, lV, mC
	jF = m.G0
	b = jF - 192
	m.G0 = b
	cx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = cx
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cx
	a1 = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = jG
	mD = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = mD
	mE = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = mE
	mF = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = mG
	if l3 == 0 {
		goto ah
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if cy < 0 {
		goto u
	}
	if cy == 0 {
		goto ah
	}
	switch l2 {
	case 0:
		goto ai
	case 1:
		goto aj
	case 2:
		goto ak
	case 3:
		goto al
	case 4:
		goto am
	case 5:
		goto an
	case 6:
		goto ao
	case 7:
		goto ap
	case 8:
		goto bF
	default:
	}
bG:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = a4 + 51831
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4 + 29262
	kc = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto bH
	}
	en = a4 + 7868
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = en
	if l2 < 3 {
		goto bJ
	}
	eo = 8
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eo
	kd = m.G16
	ke = *(*int32)(unsafe.Add(a, uint32(kd)))
	kf = m.Env.PyErr_Format(m, ke, a4+106450, b)
	a = m.M
i:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cq == 0 {
		goto v
	}
	jq = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jq {
		goto v
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jr
	if jr != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
v:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cr == 0 {
		goto w
	}
	js = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < js {
		goto w
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jt
	if jt != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
w:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cs == 0 {
		goto x
	}
	ju = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < ju {
		goto x
	}
	jv = ju + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jv
	if jv != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
x:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if ct == 0 {
		goto y
	}
	jw = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < jw {
		goto y
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = jx
	if jx != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
y:
	cu = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cu == 0 {
		goto z
	}
	jy = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < jy {
		goto z
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = jz
	if jz != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
z:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cv == 0 {
		goto A
	}
	jA = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < jA {
		goto A
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = jB
	if jB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
A:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cw == 0 {
		goto B
	}
	jC = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < jC {
		goto B
	}
	jD = jC + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = jD
	if jD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
B:
	jE = m.G1
	Fn2591(m, jE+51809, 745, jE+2886)
	a = m.M
	bE = 0
	bF = b
j:
	m.G0 = bF + 192
	return bE
u:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cp == 0 {
		goto i
	}
	jo = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jo {
		goto i
	}
	jp = jo + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = jp
	if jp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	goto i
C:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 3
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co + 51831
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = co + 8549
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = co + 29262
	mA = m.G16
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	mC = m.Env.PyErr_Format(m, mB, co+106450, b+80)
	a = m.M
	goto u
a:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+180))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	q = *(*int32)(unsafe.Add(a, uint32(b)+172))
	C = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	s = *(*int32)(unsafe.Add(a, uint32(b)+168))
	ep = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ep {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ep + 1
bL:
	kg = *(*int32)(unsafe.Add(a, uint32(s)+4))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(kg)+87)))
	if kh&4 == 0 {
		goto bM
	}
	e = s
k:
	ey = 0
	ez = m.Env.PySequence_Contains(m, c, q)
	a = m.M
	if ez < ey {
		iR = ey
		goto aq
	}
	if ez != 0 {
		goto ar
	}
	eA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eA {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = eA + 1
bN:
	cV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cV
	km = m.G1
	kn = *(*int32)(unsafe.Add(a, uint32(km)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	w = m.Env.PyObject_VectorcallMethod(m, kn, b+112, int32(-2147483647), cV)
	a = m.M
	eB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < eB {
		goto as
	}
	eC = eB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = eC
	if eC != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
as:
	if w == 0 {
		iR = cV
		goto aq
	}
	ko = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[63])))
	kp = m.G5
	if a6 != kp {
		goto bO
	}
	kq = m.G5
	if w != kq {
		goto l
	}
	a7 = 1
m:
	eI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < eI {
		goto at
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = eJ
	if eJ != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
at:
	if a7 == 0 {
		goto ar
	}
	kA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[64])))
	eK = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < eK {
		f = cY
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = eK + 1
	kB = m.G1
	kC = *(*int32)(unsafe.Add(a, uint32(kB)+uint32(_consts[64])))
	f = kC
au:
	eQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eQ {
		goto bP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eQ + 1
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kF = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(kF)+uint32(_consts[65])))
	if S == 0 {
		eW = c
		goto bQ
	}
	eR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eR {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = eR + 1
bR:
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[66])))
	D = m.Env.PyObject_VectorcallMethod(m, kH, b+112, int32(-2147483646), S)
	a = m.M
	eS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eS {
		goto av
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eT
	if eT != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
av:
	eU = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < eU {
		goto aw
	}
	eV = eU + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = eV
	if eV != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if D != 0 {
		goto bS
	}
	eW = 0
bQ:
	bI = 0
	dB = bI
	dC = bI
	dD = bI
	dE = eW
	dF = 770
	dG = f
	dH = bI
bT:
	if dE != 0 {
		goto bU
	}
	ag = dB
	ah = b
	ai = dC
	aj = dD
	ak = e
	al = dF
	am = dH
	an = dG
e:
	if ai == 0 {
		b6 = ag
		b7 = ah
		b8 = aj
		b9 = ak
		ca = al
		cb = am
		cc = an
		goto D
	}
	aO = ag
	aP = ah
	aQ = ai
	aR = aj
	aS = ak
	aT = al
	aU = am
	aV = an
E:
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iP {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iQ
	if iQ != 0 {
		b6 = aO
		b7 = aP
		b8 = aR
		b9 = aS
		ca = aT
		cb = aU
		cc = aV
		goto D
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	b6 = aO
	b7 = aP
	b8 = aR
	b9 = aS
	ca = aT
	cb = aU
	cc = aV
D:
	ao = b9
	ap = b6
	aq = b7
	ar = cc
	as = b8
	at = ca
	au = cb
b:
	iX = m.G1
	Fn2591(m, iX+51809, at, iX+2886)
	a = m.M
	bD = ao
	aW = 0
	aX = ap
	r = aq
	aY = ar
	aZ = as
	a0 = au
ax:
	if aY == 0 {
		goto F
	}
	iY = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < iY {
		goto F
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = iZ
	if iZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
F:
	if aZ == 0 {
		goto G
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < i0 {
		goto G
	}
	i1 = i0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = i1
	if i1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
G:
	if a0 == 0 {
		goto H
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < i2 {
		goto H
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = i3
	if i3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
H:
	if aX == 0 {
		goto I
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < i4 {
		goto I
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = i5
	if i5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
I:
	i6 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < i6 {
		goto ay
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = i7
	if i7 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
ay:
	cg = *(*int32)(unsafe.Add(a, uint32(r)+160))
	if cg == 0 {
		goto J
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < i8 {
		goto J
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = i9
	if i9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
J:
	ch = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if ch == 0 {
		goto K
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < ja {
		goto K
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = jb
	if jb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
K:
	ci = *(*int32)(unsafe.Add(a, uint32(r)+168))
	if ci == 0 {
		goto L
	}
	jc = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < jc {
		goto L
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = jd
	if jd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
L:
	cj = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if cj == 0 {
		goto M
	}
	je = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < je {
		goto M
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = jf
	if jf != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
M:
	ck = *(*int32)(unsafe.Add(a, uint32(r)+176))
	if ck == 0 {
		goto N
	}
	jg = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jg {
		goto N
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jh
	if jh != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
N:
	cl = *(*int32)(unsafe.Add(a, uint32(r)+180))
	if cl == 0 {
		goto O
	}
	ji = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ji {
		goto O
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = jj
	if jj != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
O:
	cm = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if cm == 0 {
		goto P
	}
	jk = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < jk {
		goto P
	}
	jl = jk + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = jl
	if jl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
P:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if cn == 0 {
		bE = aW
		bF = r
		goto j
	}
	jm = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jm {
		bE = aW
		bF = r
		goto j
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jn
	if jn != 0 {
		bE = aW
		bF = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	bE = aW
	bF = r
	goto j
ah:
	switch l2 + -3 {
	case 0:
		goto az
	case 1:
		goto aA
	case 2:
		goto aB
	case 3:
		goto aC
	case 4:
		goto aD
	case 5:
		goto bV
	default:
		goto bG
	}
ai:
	cH = 0
	jH = m.G1
	jI = Fn2694(m, l3, l1+l2<<2, b+112, cH, b+160, l2, cy, jH+51831, cH)
	a = m.M
	if jI < cH {
		goto u
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jJ != 0 {
		goto bW
	}
	jK = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[67])))
	dZ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < dZ {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(cI))) = dZ + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cI
bW:
	jL = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if jL != 0 {
		goto bY
	}
	jM = m.G26
	d0 = *(*int32)(unsafe.Add(a, uint32(jM)))
	if 1073741823 < d0 {
		goto bZ
	}
	jN = m.G26
	*(*int32)(unsafe.Add(a, uint32(jN))) = d0 + 1
bZ:
	jO = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jO
bY:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if jP != 0 {
		goto b0
	}
	jQ = m.G5
	d1 = *(*int32)(unsafe.Add(a, uint32(jQ)))
	if 1073741823 < d1 {
		goto b1
	}
	jR = m.G5
	*(*int32)(unsafe.Add(a, uint32(jR))) = d1 + 1
b1:
	jS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jS
b0:
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if d2 != 0 {
		a2 = d2
		goto b2
	}
	jT = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[68])))
	d3 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < d3 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(bG))) = d3 + 1
b3:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bG
	a2 = bG
b2:
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if d4 != 0 {
		a3 = d4
		goto b4
	}
	jU = m.G14
	d5 = *(*int32)(unsafe.Add(a, uint32(jU)))
	if 1073741823 < d5 {
		goto b5
	}
	jV = m.G14
	*(*int32)(unsafe.Add(a, uint32(jV))) = d5 + 1
b5:
	d6 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = d6
	a3 = d6
b4:
	if 2 < uint32(l2) {
		P = a2
		B = a3
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if jW != 0 {
		goto b6
	}
	dQ = l2
	goto C
aj:
	cG = *(*int32)(unsafe.Add(a, uint32(l1)))
	dY = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < dY {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(cG))) = dY + 1
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cG
	goto ai
ak:
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	dX = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < dX {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cF))) = dX + 1
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cF
	goto aj
al:
	cE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	dW = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < dW {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(cE))) = dW + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	goto ak
am:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	dV = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < dV {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = dV + 1
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cD
	goto al
an:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	dU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < dU {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(cC))) = dU + 1
cb:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cC
	goto am
ao:
	cB = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < dT {
		goto cc
	}
	*(*int32)(unsafe.Add(a, uint32(cB))) = dT + 1
cc:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cB
	goto an
ap:
	cA = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < dS {
		goto cd
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = dS + 1
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cA
	goto ao
bF:
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < dR {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = dR + 1
ce:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cz
	goto ap
b6:
	cJ = l2 + 1
	if cJ == 3 {
		P = a2
		B = a3
		goto a
	}
	jX = *(*int32)(unsafe.Add(a, uint32(b+160+cJ<<2)))
	if jX == 0 {
		dQ = cJ
		goto C
	}
	cK = l2 + 2
	if cK == 3 {
		P = a2
		B = a3
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(b+160+cK<<2)))
	if jY == 0 {
		dQ = cK
		goto C
	}
	P = a2
	B = a3
	goto a
az:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < ec {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = ec + 1
cf:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ed {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cR))) = ed + 1
cg:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ee {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cS))) = ee + 1
ch:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cS
	jZ = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if jZ != 0 {
		goto ci
	}
	j0 = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(j0)+uint32(_consts[67])))
	ef = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < ef {
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = ef + 1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cT
ci:
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if j1 != 0 {
		goto ck
	}
	j2 = m.G26
	eg = *(*int32)(unsafe.Add(a, uint32(j2)))
	if 1073741823 < eg {
		goto cl
	}
	j3 = m.G26
	*(*int32)(unsafe.Add(a, uint32(j3))) = eg + 1
cl:
	j4 = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j4
ck:
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if j5 != 0 {
		goto cm
	}
	j6 = m.G5
	eh = *(*int32)(unsafe.Add(a, uint32(j6)))
	if 1073741823 < eh {
		goto cn
	}
	j7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(j7))) = eh + 1
cn:
	j8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j8
cm:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if ei != 0 {
		cU = ei
		goto co
	}
	j9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(j9)+uint32(_consts[68])))
	ej = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < ej {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(bH))) = ej + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bH
	cU = bH
co:
	ek = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if ek != 0 {
		P = cU
		B = ek
		goto a
	}
	ka = m.G14
	el = *(*int32)(unsafe.Add(a, uint32(ka)))
	if 1073741823 < el {
		goto cq
	}
	kb = m.G14
	*(*int32)(unsafe.Add(a, uint32(kb))) = el + 1
cq:
	em = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = em
	P = cU
	B = em
	goto a
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < eb {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = eb + 1
cr:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	goto az
aB:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ea = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < ea {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(cO))) = ea + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cO
	goto aA
aC:
	cN = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d9 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < d9 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = d9 + 1
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cN
	goto aB
aD:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	d8 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < d8 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(cM))) = d8 + 1
cu:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cM
	goto aC
bV:
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d7 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < d7 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(cL))) = d7 + 1
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = cL
	goto aD
bH:
	en = a4 + 8549
	goto bI
bJ:
	eo = 3
	goto bK
aE:
	iW = 0
	ao = iS
	ap = iW
	aq = b
	ar = iT
	as = iU
	at = iV
	au = iW
	goto b
n:
	iS = cd
	iT = ce
	iU = 0
	iV = cf
	goto aE
bM:
	ki = m.G26
	if Q == ki {
		goto aF
	}
	kj = m.G14
	if Q == kj {
		goto aF
	}
	kk = m.G5
	if Q != kk {
		goto cw
	}
aF:
	kl = m.G26
	es = base.B2i32(Q == kl)
cx:
	if es != 0 {
		goto cy
	}
	e = s
	goto k
cw:
	eq = 0
	er = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	if eq <= er {
		es = er
		goto cx
	}
	cd = s
	ce = eq
	cf = 763
	goto n
cy:
	R = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if R == 0 {
		cd = s
		ce = 0
		cf = 764
		goto n
	}
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < et {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = et + 1
cz:
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = Q
	eu = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < eu {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = eu + 1
cA:
	*(*int32)(unsafe.Add(a, uint32(R)+20)) = P
	ev = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ev {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ev + 1
cB:
	*(*int32)(unsafe.Add(a, uint32(R)+24)) = s
	ew = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ew {
		e = R
		goto k
	}
	ex = ew + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ex
	if ex != 0 {
		e = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = R
	goto k
aq:
	cd = e
	ce = iR
	cf = 766
	goto n
Q:
	iN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < iN {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = iO
	if iO != 0 {
		ag = bx
		ah = b
		ai = by
		aj = bz
		ak = e
		al = bA
		am = bB
		an = bC
		goto e
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
	ag = bx
	ah = b
	ai = by
	aj = bz
	ak = e
	al = bA
	am = bB
	an = bC
	goto e
c:
	if Z == 0 {
		ag = aa
		ah = b
		ai = ab
		aj = ac
		ak = e
		al = ad
		am = ae
		an = af
		goto e
	}
	bw = Z
	bx = aa
	by = ab
	bz = ac
	bA = ad
	bB = ae
	bC = af
	goto Q
o:
	iL = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < iL {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = iM
	if iM != 0 {
		Z = aG
		aa = aH
		ab = aI
		ac = aJ
		ad = aK
		ae = aL
		af = aM
		goto c
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	Z = aG
	aa = aH
	ab = aI
	ac = aJ
	ad = aK
	ae = aL
	af = aM
	goto c
aG:
	iJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < iJ {
		goto aH
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(b5))) = iK
	if iK != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
aH:
	if dP == 0 {
		Z = dI
		aa = dJ
		ab = dK
		ac = dL
		ad = dM
		ae = dN
		af = dO
		goto c
	}
	aG = dI
	aH = dJ
	aI = dK
	aJ = dL
	aK = dM
	aL = dN
	aM = dO
	aN = dP
	goto o
R:
	iS = e
	iT = f
	iU = dz
	iV = dA
	goto aE
S:
	dz = 0
	dA = 772
	goto R
d:
	is = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < is {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = is + 1
cC:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aF = m.Env.PyObject_VectorcallMethod(m, mr, b+112, int32(-2147483646), int32(0))
	a = m.M
	it = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < it {
		goto aI
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iu
	if iu != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aI:
	if aF != 0 {
		goto cD
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 789
	au = v
	goto b
aJ:
	dy = 0
	t = dy
	p = ir
	u = dy
	v = dy
	goto d
T:
	dz = 0
	dA = 774
	goto R
U:
	b3 = 0
	bw = A
	bx = b3
	by = b3
	bz = b3
	bA = 775
	bB = b3
	bC = f
	goto Q
V:
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
	t = dt
	p = du
	u = dv
	v = dx
	goto d
aK:
	lW = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[70])))
	if hy != 0 {
		goto cE
	}
	lX = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[71])))
	lY = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bp = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dj, lY)
	a = m.M
	if bp == 0 {
		goto cF
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < hA {
		L = bp
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bp))) = hA + 1
	L = bp
aL:
	l6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	l7 = m.G32
	if l6 == l7 {
		goto cG
	}
	bq = L
	aA = 0
	hH = -2147483645
	hI = b + 112 | 4
cH:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aA
	b0 = Fn2583(m, bq, hI, hH)
	a = m.M
	if aA == 0 {
		goto W
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < hJ {
		goto W
	}
	hK = hJ + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = hK
	if hK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
W:
	hL = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < hL {
		goto aM
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = hM
	if hM != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
aM:
	if b0 == 0 {
		goto S
	}
	hN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hN {
		ir = b0
		goto aJ
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hO
	Y = 0
	if hO == Y {
		dt = Y
		du = b0
		dv = Y
		dw = f
		dx = Y
		goto V
	}
	t = Y
	p = b0
	u = Y
	v = Y
	goto d
f:
	hw = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aN:
	dB = bi
	dC = bk
	dD = bl
	dE = bm
	dF = bn
	dG = bj
	dH = bo
	goto bT
aO:
	X = hp
	bi = hq
	bj = hr
	bk = hu
	bl = hs
	bm = 0
	bn = ht
	bo = hv
	goto f
p:
	fn = b + 112 | 4
	c1 = 0
	j = c1
	k = c1
	l = c1
	d = a8
	z = bT
g:
	if a9 != 0 {
		goto cI
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	k1 = m.G11
	fo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if k0 != k1 {
		goto cJ
	}
	if fo <= z {
		goto q
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(k2+z<<2)))
	fp = *(*int32)(unsafe.Add(a, uint32(c2)))
	if fp < 1073741824 {
		c4 = c2
		fr = fp
		goto aP
	}
	c5 = c2
aQ:
	n = c5
	av = z + 1
cK:
	fw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	k6 = m.G13
	if fw == k6 {
		goto cL
	}
	k7 = m.G11
	if fw != k7 {
		goto cM
	}
	fx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fx != 2 {
		ba = fx
		goto aR
	}
	fy = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(fy)))
	fz = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fz {
		fA = fy
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fz + 1
	k8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fA = k8
cN:
	c6 = *(*int32)(unsafe.Add(a, uint32(fA)+4))
	fB = *(*int32)(unsafe.Add(a, uint32(c6)))
	if fB <= 1073741823 {
		fI = bU
		fJ = fB
		c8 = c6
		goto aS
	}
	bb = bU
	bc = c6
aT:
	fK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fK {
		h = bb
		o = bc
		goto r
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fL
	if fL == 0 {
		fQ = n
		fR = bb
		fS = bc
		goto aU
	}
	h = bb
	o = bc
r:
	if k == 0 {
		goto X
	}
	fT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < fT {
		goto X
	}
	fU = fT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = fU
	if fU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	if l == 0 {
		goto Y
	}
	fV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < fV {
		goto Y
	}
	fW = fV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = fW
	if fW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Y:
	lj = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[68])))
	fX = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < fX {
		H = da
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(da))) = fX + 1
	lk = m.G1
	ll = *(*int32)(unsafe.Add(a, uint32(lk)+uint32(_consts[68])))
	H = ll
cO:
	if j == 0 {
		goto Z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < fY {
		goto Z
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = fZ
	if fZ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f0 {
		goto cP
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f0 + 1
cP:
	f1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f1
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	V = m.Env.PyObject_VectorcallMethod(m, ln, b+112, int32(-2147483647), f1)
	a = m.M
	f2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < f2 {
		goto aV
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = f3
	if f3 != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aV:
	if V != 0 {
		goto cQ
	}
	di = 781
aW:
	hi = H
	hj = di
cR:
	ag = hi
	ah = b
	ai = g
	aj = h
	ak = e
	al = hj
	am = o
	an = d
	goto e
aX:
	if 1073741823 < c0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	fm = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = fm
	if fm != 0 {
		g = bQ
		bT = bR
		a9 = bS
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	g = bQ
	bT = bR
	a9 = bS
	goto p
cS:
	kY = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	fk = *(*int32)(unsafe.Add(a, uint32(kY)+112))
	if fk != 0 {
		goto cT
	}
	fl = 0
	hp = x
	hq = fl
	hr = a8
	hs = fj
	ht = fi
	hu = bK
	hv = fl
	goto aO
s:
	bP = 0
	X = bL
	bi = bP
	bj = bM
	bk = bP
	bl = bN
	bm = bP
	bn = bO
	bo = bP
	goto f
ar:
	eL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eL {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = eL + 1
cU:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	eM = 0
	eN = m.Env.PyObject_VectorcallMethod(m, kE, b+112, int32(-2147483646), eM)
	a = m.M
	eO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < eO {
		goto aY
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = eP
	if eP != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
aY:
	if eN != 0 {
		f = eN
		goto au
	}
	cd = e
	ce = eM
	cf = 769
	goto n
cV:
	kz = m.Env.PyUnicode_Equal(m, w, a6)
	a = m.M
	a7 = base.B2i32(kz != 0)
	goto m
l:
	eD = 766
	G = m.Env.PyObject_RichCompare(m, w, a6, int32(2))
	a = m.M
	if G != 0 {
		goto cW
	}
	eE = 0
	bL = w
	bM = eE
	bN = eE
	bO = eD
	goto s
bO:
	cW = *(*int32)(unsafe.Add(a, uint32(w)+4))
	kr = m.G25
	if cW == kr {
		goto l
	}
	ks = m.G27
	if cW != ks {
		goto cX
	}
	if w != a6 {
		goto l
	}
	a7 = 1
	goto m
cX:
	kt = m.G33
	if cW != kt {
		goto l
	}
	if w != a6 {
		goto cV
	}
	a7 = 1
	goto m
cW:
	ku = m.G26
	if G == ku {
		goto aZ
	}
	kv = m.G14
	if G == kv {
		goto aZ
	}
	kw = m.G5
	if G != kw {
		goto cY
	}
aZ:
	kx = m.G26
	cX = base.B2i32(G == kx)
cZ:
	eF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < eF {
		goto a0
	}
	eG = eF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = eG
	if eG != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
a0:
	eH = 0
	if eH <= cX {
		a7 = cX
		goto m
	}
	bL = w
	bM = eH
	bN = 0
	bO = eD
	goto s
cY:
	ky = m.Env.PyObject_IsTrue(m, G)
	a = m.M
	cX = ky
	goto cZ
bS:
	kI = m.G26
	if D == kI {
		goto a1
	}
	kJ = m.G14
	if D == kJ {
		goto a1
	}
	kK = m.G5
	if D != kK {
		goto c0
	}
a1:
	kL = m.G26
	eZ = base.B2i32(D == kL)
c1:
	e0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < e0 {
		goto a2
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = e1
	if e1 != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
a2:
	if eZ != 0 {
		goto c2
	}
	kM = m.G26
	if f == kM {
		goto a3
	}
	kN = m.G14
	if f == kN {
		goto a3
	}
	kO = m.G5
	if f != kO {
		goto c3
	}
a3:
	kP = m.G26
	hy = base.B2i32(f == kP)
	goto aK
c0:
	eX = 0
	eY = m.Env.PyObject_IsTrue(m, D)
	a = m.M
	if eX <= eY {
		eZ = eY
		goto c1
	}
	bL = D
	bM = f
	bN = eX
	bO = 770
	goto s
c2:
	kQ = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[68])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < e4 {
		a8 = cZ
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = e4 + 1
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[68])))
	a8 = kS
c4:
	e5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e5 {
		goto a4
	}
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = e6
	if e6 != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a4:
	e7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e7 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e7 + 1
c5:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	kT = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[72])))
	if T != 0 {
		goto c6
	}
	fd = c
c7:
	bJ = 0
	Z = fd
	aa = bJ
	ab = bJ
	ac = bJ
	ad = 778
	ae = bJ
	af = a8
	goto c
c3:
	e2 = 0
	e3 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if e2 <= e3 {
		hy = e3
		goto aK
	}
	dz = e2
	dA = 771
	goto R
c8:
	fe = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kW = m.G11
	if fe == kW {
		goto c9
	}
	kX = m.G13
	if fe != kX {
		goto da
	}
c9:
	ff = *(*int32)(unsafe.Add(a, uint32(x)))
	if ff <= 1073741823 {
		goto db
	}
	g = x
	bT = 0
	a9 = 0
	goto p
c6:
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < e8 {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = e8 + 1
dc:
	kU = m.G1
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+uint32(_consts[73])))
	x = m.Env.PyObject_VectorcallMethod(m, kV, b+112, int32(-2147483647), T)
	a = m.M
	e9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e9 {
		goto a5
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = fa
	if fa != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a5:
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fb {
		goto a6
	}
	fc = fb + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
a6:
	if x != 0 {
		goto c8
	}
	fd = 0
	goto c7
da:
	fi = 778
	fj = 0
	bK = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if bK != 0 {
		goto cS
	}
	bL = x
	bM = a8
	bN = fj
	bO = fi
	goto s
db:
	fg = ff + 1
	*(*int32)(unsafe.Add(a, uint32(x))) = fg
	fh = 0
	c0 = fg
	bQ = x
	bR = fh
	bS = fh
	goto aX
cT:
	kZ = *(*int32)(unsafe.Add(a, uint32(x)))
	c0 = kZ
	bQ = bK
	bR = -1
	bS = fk
	goto aX
a7:
	hl = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hl {
		goto a8
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hm
	if hm != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a8:
	lS = Fn2729(m)
	a = m.M
	if lS != 0 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hk
	hn = m.G1
	if U != 0 {
		goto de
	}
	ho = 29262
df:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hn + ho
	lT = m.G34
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.Env.PyErr_Format(m, lU, hn+55352, b+64)
	a = m.M
dd:
	Z = U
	aa = j
	ab = g
	ac = k
	ad = 778
	ae = l
	af = d
	goto c
aa:
	di = 782
	goto aW
ab:
	di = 784
	goto aW
a9:
	hi = i
	hj = hh
	goto cR
dg:
	hh = 788
	goto a9
q:
	fu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < fu {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	fv = fu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = fv
	if fv != 0 {
		t = j
		p = d
		u = k
		v = l
		goto d
	}
	dt = j
	du = d
	dv = k
	dw = g
	dx = l
	goto V
cI:
	fs = m.T0[a9].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if fs != 0 {
		n = fs
		av = z
		goto cK
	}
	ft = m.Env.PyErr_Occurred(m)
	a = m.M
	if ft == 0 {
		goto q
	}
	k3 = m.G15
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)))
	k5 = Fn2615(m, ft, k4)
	a = m.M
	if k5 != 0 {
		goto dh
	}
	aO = j
	aP = b
	aQ = g
	aR = k
	aS = e
	aT = 778
	aU = l
	aV = d
	goto E
aP:
	*(*int32)(unsafe.Add(a, uint32(c4))) = fr + 1
	c5 = c4
	goto aQ
cJ:
	if fo <= z {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+16+z<<2)))
	fq = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < fq {
		c5 = c3
		goto aQ
	}
	c4 = c3
	fr = fq
	goto aP
dh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
aU:
	m.Env.X_Py_Dealloc(m, fQ)
	a = m.M
	h = fR
	o = fS
	goto r
di:
	fM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < fM {
		goto ba
	}
	fN = fM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fN
	if fN != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ba:
	lg = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(lg)+112))
	U = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if U != 0 {
		goto dj
	}
	hk = 0
	goto a7
bb:
	hp = n
	hq = j
	hr = d
	hs = k
	ht = 778
	hu = g
	hv = l
	goto aO
cM:
	y = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if y != 0 {
		goto di
	}
	goto bb
aS:
	*(*int32)(unsafe.Add(a, uint32(c8))) = fJ + 1
	bb = fI
	bc = c8
	goto aT
dk:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+16))
	fG = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < fG {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = fG + 1
dl:
	c7 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	fH = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741824 <= fH {
		bb = bV
		bc = c7
		goto aT
	}
	fI = bV
	fJ = fH
	c8 = c7
	goto aS
aR:
	if ba < 3 {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	k9 = m.G1
	la = m.G34
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = m.Env.PyErr_Format(m, lb, k9+106534, b+32)
	a = m.M
	goto bb
cL:
	fC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fC == 2 {
		goto dk
	}
	ba = fC
	goto aR
dm:
	fD = 0
	if ba < fD {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ba
	fE = m.G1
	if ba == 1 {
		goto do
	}
	fF = 29262
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = fE + fF
	ld = m.G34
	le = *(*int32)(unsafe.Add(a, uint32(ld)))
	lf = m.Env.PyErr_Format(m, le, fE+55352, b+48)
	a = m.M
dn:
	X = n
	bi = j
	bj = d
	bk = g
	bl = k
	bm = fD
	bn = 778
	bo = l
	goto f
do:
	fF = 107070
	goto dp
dj:
	bd = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bd == 0 {
		hk = 1
		goto a7
	}
	lh = m.T0[c9].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	li = Fn2728(m, lh, 2)
	a = m.M
	if !(0 <= li) {
		dI = U
		dJ = j
		dK = g
		dL = k
		dM = 778
		dN = l
		dO = d
		dP = y
		b5 = bd
		goto aG
	}
	fO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < fO {
		h = U
		o = bd
		goto r
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = fP
	if fP != 0 {
		h = U
		o = bd
		goto r
	}
	fQ = y
	fR = U
	fS = bd
	goto aU
cQ:
	f4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f4 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = f4 + 1
dq:
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f5
	lo = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = C
	aw = m.Env.PyObject_VectorcallMethod(m, lp, b+112, int32(-2147483647), f5)
	a = m.M
	f6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < f6 {
		goto bc
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = f7
	if f7 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bc:
	f8 = 781
	if aw == 0 {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = 0
		bn = f8
		bo = o
		goto f
	}
	f9 = Fn2716(m, V, aw)
	a = m.M
	if !(0 <= f9) {
		X = V
		bi = H
		bj = d
		bk = g
		bl = h
		bm = aw
		bn = f8
		bo = o
		goto f
	}
	ga = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ga {
		goto bd
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gb
	if gb != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
bd:
	gc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gc {
		goto be
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gd
	if gd != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
be:
	ge = m.G1
	lq = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[70])))
	bW = *(*int32)(unsafe.Add(a, uint32(ge)+uint32(_consts[71])))
	lr = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, lq, bW, lr)
	a = m.M
	if f9 == 0 {
		goto dr
	}
	if E == 0 {
		goto ds
	}
	gf = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gf {
		I = E
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gf + 1
	I = E
bf:
	lv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	lw = m.G32
	if lv == lw {
		goto dt
	}
	be = I
	gm = -2147483645
	ax = 0
	gn = fn
du:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	bX = Fn2583(m, be, gn, gm)
	a = m.M
	if ax == 0 {
		goto ac
	}
	gp = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gp {
		goto ac
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gq
	if gq != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
ac:
	gr = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < gr {
		goto bg
	}
	gs = gr + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = gs
	if gs != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
bg:
	if bX == 0 {
		goto aa
	}
	gt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gt {
		i = bX
		goto t
	}
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gu
	if gu == 0 {
		gK = bX
		goto bh
	}
	i = bX
t:
	lC = m.G26
	if d == lC {
		goto bi
	}
	lD = m.G14
	if d == lD {
		goto bi
	}
	lE = m.G5
	if d != lE {
		goto dv
	}
bi:
	lF = m.G26
	gM = base.B2i32(d == lF)
dw:
	if gM != 0 {
		goto dx
	}
	gN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < gN {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = gN + 1
dy:
	gO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gO {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gP
	if gP != 0 {
		j = i
		k = h
		l = o
		d = i
		z = av
		goto g
	}
	hg = i
dz:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = i
	k = h
	l = o
	d = hg
	z = av
	goto g
bh:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	i = gK
	goto t
dr:
	if E == 0 {
		goto dA
	}
	gv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gv {
		J = E
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = gv + 1
	J = E
bj:
	lA = *(*int32)(unsafe.Add(a, uint32(J)+4))
	lB = m.G32
	if lA == lB {
		goto dB
	}
	bf = J
	gC = -2147483645
	ay = 0
	gD = fn
dC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	bY = Fn2583(m, bf, gD, gC)
	a = m.M
	if ay == 0 {
		goto ad
	}
	gE = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gE {
		goto ad
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gF
	if gF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
ad:
	gG = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < gG {
		goto bk
	}
	gH = gG + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = gH
	if gH != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
bk:
	if bY == 0 {
		goto ab
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < gI {
		i = bY
		goto t
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	if gJ != 0 {
		i = bY
		goto t
	}
	gK = bY
	goto bh
ds:
	gg = m.Env.PyErr_Occurred(m)
	a = m.M
	if gg == 0 {
		goto dD
	}
	ls = m.G20
	lt = *(*int32)(unsafe.Add(a, uint32(ls)))
	lu = m.Env.PyErr_GivenExceptionMatches(m, gg, lt)
	a = m.M
	if lu == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dD:
	gh = Fn2594(m, bW)
	a = m.M
	if gh == 0 {
		goto aa
	}
	I = gh
	goto bf
dt:
	db = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(I)+12))
	gi = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(dc))) = gi + 1
dE:
	gj = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < gj {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(db))) = gj + 1
dF:
	gk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < gk {
		goto bl
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = gl
	if gl != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
bl:
	be = db
	gm = 4
	ax = dc
	gn = b + 112
	goto du
dA:
	gw = m.Env.PyErr_Occurred(m)
	a = m.M
	if gw == 0 {
		goto dG
	}
	lx = m.G20
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	lz = m.Env.PyErr_GivenExceptionMatches(m, gw, ly)
	a = m.M
	if lz == 0 {
		goto ab
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dG:
	gx = Fn2594(m, bW)
	a = m.M
	if gx == 0 {
		goto ab
	}
	J = gx
	goto bj
dB:
	dd = *(*int32)(unsafe.Add(a, uint32(J)+8))
	de = *(*int32)(unsafe.Add(a, uint32(J)+12))
	gy = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < gy {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(de))) = gy + 1
dH:
	gz = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < gz {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(dd))) = gz + 1
dI:
	gA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < gA {
		goto bm
	}
	gB = gA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = gB
	if gB != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bm:
	bf = dd
	gC = 4
	ay = de
	gD = b + 112
	goto dC
dv:
	gL = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= gL {
		gM = gL
		goto dw
	}
	hh = 785
	goto a9
bn:
	goto dg
dx:
	gQ = m.G1
	lG = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[70])))
	df = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[74])))
	lH = *(*int32)(unsafe.Add(a, uint32(df)+12))
	bg = m.Env.X_PyDict_GetItem_KnownHash(m, lG, df, lH)
	a = m.M
	if bg == 0 {
		goto dJ
	}
	gR = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < gR {
		K = bg
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = gR + 1
	K = bg
bo:
	lL = m.G1
	gU = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[75])))
	lM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gV == 0 {
		goto dK
	}
	lN = m.T0[gV].(func(*base.Module, int32, int32) int32)(m, K, gU)
	a = m.M
	F = lN
dL:
	if F != 0 {
		goto dM
	}
	bw = K
	bx = i
	by = g
	bz = h
	bA = 788
	bB = o
	bC = d
	goto Q
dJ:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto dN
	}
	lI = m.G20
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)))
	lK = m.Env.PyErr_GivenExceptionMatches(m, gS, lJ)
	a = m.M
	if lK == 0 {
		goto bn
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dN:
	gT = Fn2594(m, df)
	a = m.M
	if gT == 0 {
		goto bn
	}
	K = gT
	goto bo
dK:
	lO = m.Env.PyObject_GetAttr(m, K, gU)
	a = m.M
	F = lO
	goto dL
dM:
	gW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < gW {
		goto bp
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = gX
	if gX != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
bp:
	W = m.Env.PyList_New(m, int32(2))
	a = m.M
	if W == 0 {
		aG = 0
		aH = i
		aI = g
		aJ = h
		aK = 788
		aL = o
		aM = d
		aN = F
		goto o
	}
	gY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gY {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gY + 1
dO:
	gZ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	*(*int32)(unsafe.Add(a, uint32(gZ))) = d
	g0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < g0 {
		g1 = gZ
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = g0 + 1
	lP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	g1 = lP
dP:
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = i
	lQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	lR = m.G32
	if lQ == lR {
		goto dQ
	}
	az = 0
	g6 = -2147483647
	g7 = b + 116
	bh = F
dR:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	bZ = Fn2583(m, bh, g7, g6)
	a = m.M
	if az == 0 {
		goto ae
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < g8 {
		goto ae
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = g9
	if g9 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
ae:
	ha = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ha {
		goto bq
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = hb
	if hb != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bq:
	hc = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hc {
		goto br
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hd
	if hd != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
br:
	if bZ != 0 {
		goto dS
	}
	aO = i
	aP = b
	aQ = g
	aR = h
	aS = e
	aT = 788
	aU = o
	aV = d
	goto E
dQ:
	dg = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(F)+12))
	g2 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < g2 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = g2 + 1
dT:
	g3 = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < g3 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(dg))) = g3 + 1
dU:
	g4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < g4 {
		goto bs
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = g5
	if g5 != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bs:
	az = dh
	g6 = 2
	g7 = b + 112
	bh = dg
	goto dR
dS:
	he = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < he {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hf = he + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = hf
	if hf != 0 {
		j = i
		k = h
		l = o
		d = bZ
		z = av
		goto g
	}
	hg = bZ
	goto dz
de:
	ho = 107070
	goto df
cE:
	l8 = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(l8)+uint32(_consts[74])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dm)+12))
	br = m.Env.X_PyDict_GetItem_KnownHash(m, hz, dm, l9)
	a = m.M
	if br == 0 {
		goto dV
	}
	hP = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < hP {
		N = br
		goto bt
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = hP + 1
	N = br
bt:
	md = m.G1
	hS = *(*int32)(unsafe.Add(a, uint32(md)+uint32(_consts[75])))
	me = *(*int32)(unsafe.Add(a, uint32(N)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(me)+72))
	if hT == 0 {
		goto dW
	}
	mf = m.T0[hT].(func(*base.Module, int32, int32) int32)(m, N, hS)
	a = m.M
	A = mf
dX:
	if A != 0 {
		goto dY
	}
	bs = 0
	aG = bs
	aH = bs
	aI = bs
	aJ = bs
	aK = 774
	aL = bs
	aM = f
	aN = N
	goto o
cF:
	hB = m.Env.PyErr_Occurred(m)
	a = m.M
	if hB == 0 {
		goto dZ
	}
	lZ = m.G20
	l4 = *(*int32)(unsafe.Add(a, uint32(lZ)))
	l5 = m.Env.PyErr_GivenExceptionMatches(m, hB, l4)
	a = m.M
	if l5 == 0 {
		goto S
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dZ:
	hC = Fn2594(m, dj)
	a = m.M
	if hC == 0 {
		goto S
	}
	L = hC
	goto aL
cG:
	dk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	hD = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < hD {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = hD + 1
d0:
	hE = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < hE {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(dk))) = hE + 1
d1:
	hF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < hF {
		goto bu
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = hG
	if hG != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
bu:
	bq = dk
	aA = dl
	hH = 4
	hI = b + 112
	goto cH
dV:
	hQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if hQ == 0 {
		goto d2
	}
	ma = m.G20
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, hQ, mb)
	a = m.M
	if mc == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d2:
	hR = Fn2594(m, dm)
	a = m.M
	if hR == 0 {
		goto T
	}
	N = hR
	goto bt
dW:
	mg = m.Env.PyObject_GetAttr(m, N, hS)
	a = m.M
	A = mg
	goto dX
dY:
	hU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < hU {
		goto bv
	}
	hV = hU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = hV
	if hV != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
bv:
	hW = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[70])))
	dn = *(*int32)(unsafe.Add(a, uint32(hW)+uint32(_consts[71])))
	mi = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	bt = m.Env.X_PyDict_GetItem_KnownHash(m, mh, dn, mi)
	a = m.M
	if bt == 0 {
		goto d3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < hX {
		O = bt
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bt))) = hX + 1
	O = bt
bw:
	mm = *(*int32)(unsafe.Add(a, uint32(O)+4))
	mn = m.G32
	if mm == mn {
		goto d4
	}
	aB = 0
	h4 = b + 112 | 4
	bu = O
	h5 = -2147483645
d5:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	dq = Fn2583(m, bu, h4, h5)
	a = m.M
	if aB == 0 {
		goto af
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < h6 {
		goto af
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = h7
	if h7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
af:
	h8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < h8 {
		goto bx
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = h9
	if h9 != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bx:
	if dq == 0 {
		goto U
	}
	aC = m.Env.PyList_New(m, int32(2))
	a = m.M
	if aC != 0 {
		goto d6
	}
	b1 = 0
	aG = A
	aH = b1
	aI = b1
	aJ = b1
	aK = 775
	aL = b1
	aM = f
	aN = dq
	goto o
d3:
	hY = m.Env.PyErr_Occurred(m)
	a = m.M
	if hY == 0 {
		goto d7
	}
	mj = m.G20
	mk = *(*int32)(unsafe.Add(a, uint32(mj)))
	ml = m.Env.PyErr_GivenExceptionMatches(m, hY, mk)
	a = m.M
	if ml == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d7:
	hZ = Fn2594(m, dn)
	a = m.M
	if hZ == 0 {
		goto U
	}
	O = hZ
	goto bw
d4:
	do = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(O)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < h0 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(dp))) = h0 + 1
d8:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < h1 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(do))) = h1 + 1
d9:
	h2 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < h2 {
		goto by
	}
	h3 = h2 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = h3
	if h3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
by:
	aB = dp
	h4 = b + 112
	bu = do
	h5 = 4
	goto d5
d6:
	ia = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ia {
		goto ea
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ia + 1
ea:
	ib = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = dq
	*(*int32)(unsafe.Add(a, uint32(ib))) = f
	mo = *(*int32)(unsafe.Add(a, uint32(A)+4))
	mp = m.G32
	if mo == mp {
		goto eb
	}
	bv = A
	aD = 0
	ih = b + 116
	ii = -2147483647
ec:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	b2 = Fn2583(m, bv, ih, ii)
	a = m.M
	if aD == 0 {
		goto ag
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < ij {
		goto ag
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ik
	if ik != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ag:
	il = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < il {
		goto bz
	}
	im = il + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = im
	if im != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
bz:
	in = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < in {
		goto bA
	}
	io = in + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = io
	if io != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bA:
	if b2 == 0 {
		goto T
	}
	ip = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ip {
		ir = b2
		goto aJ
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = iq
	aE = 0
	if iq != 0 {
		t = aE
		p = b2
		u = aE
		v = aE
		goto d
	}
	dt = aE
	du = b2
	dv = aE
	dw = f
	dx = aE
	goto V
eb:
	dr = *(*int32)(unsafe.Add(a, uint32(A)+8))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < ic {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ds))) = ic + 1
ed:
	id = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < id {
		goto ee
	}
	*(*int32)(unsafe.Add(a, uint32(dr))) = id + 1
ee:
	ie = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ie {
		goto bB
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ig
	if ig != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bB:
	bv = dr
	aD = ds
	ih = b + 112
	ii = 2
	goto ec
cD:
	iv = Fn2746(m, p, aF)
	a = m.M
	if !(0 <= iv) {
		aO = t
		aP = b
		aQ = aF
		aR = u
		aS = e
		aT = 789
		aU = v
		aV = p
		goto E
	}
	iw = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iw {
		goto bC
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ix
	if ix != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bC:
	if iv == 0 {
		goto h
	}
	ms = m.G26
	if B == ms {
		goto bD
	}
	mt = m.G14
	if B == mt {
		goto bD
	}
	mu = m.G5
	if B != mu {
		goto ef
	}
bD:
	mv = m.G26
	iz = base.B2i32(B == mv)
eg:
	if iz == 0 {
		goto eh
	}
	iA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iA {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = iA + 1
ei:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = q
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	b4 = m.Env.PyObject_VectorcallMethod(m, mx, b+112, int32(-2147483645), int32(0))
	a = m.M
	iB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < iB {
		goto bE
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = iC
	if iC != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bE:
	if b4 != 0 {
		goto ej
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 791
	au = v
	goto b
h:
	iF = m.G5
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG <= 1073741823 {
		goto ek
	}
	bD = e
	aW = iF
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
ef:
	iy = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= iy {
		iz = iy
		goto eg
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 790
	au = v
	goto b
eh:
	my = m.Env.PyObject_DelItem(m, c, q)
	a = m.M
	if 0 <= my {
		goto el
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 793
	au = v
	goto b
ej:
	iD = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < iD {
		goto h
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = iE
	if iE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
	goto h
el:
	mz = m.Env.PyObject_SetItem(m, c, q, p)
	a = m.M
	if 0 <= mz {
		goto h
	}
	ao = e
	ap = t
	aq = b
	ar = p
	as = u
	at = 794
	au = v
	goto b
ek:
	iH = m.G5
	*(*int32)(unsafe.Add(a, uint32(iH))) = iG + 1
	bD = e
	aW = iH
	aX = t
	r = b
	aY = p
	aZ = u
	a0 = v
	goto ax
bU:
	iI = 0
	dI = iI
	dJ = dB
	dK = dC
	dL = dD
	dM = dF
	dN = dH
	dO = dG
	dP = iI
	b5 = dE
	goto aG
}
func Fn3979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var gS, nX, b, nY, fJ, fK, gT, fL, nZ, n0, af, ed, n1, n2, n3, ee int32
	var gU, o, n4, gV, n5, gW, n6, ef, n7, n8, n9, gX, gY, oa, h, q int32
	var K, ob, gZ, oc, od, n, Y, g0, oe, g1, of, g2, og, oh, s, oi int32
	var ag, oj, g3, ok, ol, om, y, g4, g5, on, oo, g6, op, g7, g8, g9 int32
	var ha, ah, oq, hb, or, os, fM, fN, hc, hd, ot, eg, eh, ei, fO, fP int32
	var ou, j, he, hf, hg, hh, hi, fQ, ov, hj, f, ej, ek, c, d, ow int32
	var ox, fR, hk, oy, fS, fT, hl, oz, hm, oA, fU, oB, fV, hn, oC, fW int32
	var oD, oE, fX, ho, hp, fY, hq, fZ, hr, hs, oF, oG, oH, el, ht, hu int32
	var hv, hw, hx, hy, oI, f0, oJ, bN, hz, hA, oK, oL, oM, hB, F, hC int32
	var oN, f1, oO, bO, hD, hE, oP, oQ, oR, hF, ai, oS, oT, f2, f3, hG int32
	var hH, hI, hJ, aj, hK, hL, aN, oU, ak, hM, G, hN, hO, hP, hQ, hR int32
	var hS, hT, hU, f4, hV, hW, hX, L, hY, oV, f5, oW, bP, hZ, h0, oX int32
	var oY, oZ, h1, H, h2, o0, f6, o1, bQ, h3, h4, o2, o3, o4, h5, aO int32
	var o5, o6, f7, f8, h6, h7, h8, h9, aP, ia, ib, bR, al, ic, id, ie int32
	var ig, ih, ii, em, ij, o7, f9, o8, bS, ik, il, o9, pa, pb, im, E int32
	var in, pc, ga, pd, bT, io, ip, pe, pf, pg, iq, Z, ph, ir, pi, is int32
	var pj, pk, am, it, bU, pl, pm, gb, gc, iu, iv, iw, ix, aQ, an, iy int32
	var iz, pn, ao, iA, gd, iB, iC, iD, iE, iF, iG, iH, iI, iJ, iK, en int32
	var iL, iM, iN, iO, ap, aa, ge, po, iP, pp, iQ, pq, pr, aq, ab, A int32
	var ac, iR, iS, iT, iU, iV, ps, gf, pt, bV, iW, iX, pu, pv, pw, iY int32
	var I, iZ, px, gg, py, bW, i0, i1, pz, pA, pB, i2, ar, pC, pD, gh int32
	var gi, i3, i4, i5, i6, as, i7, aR, i8, pE, at, i9, bX, ja, jb, jc int32
	var jd, je, jf, jg, jh, gj, ji, pF, gk, pG, bY, jj, jk, pH, pI, pJ int32
	var jl, J, jm, pK, gl, pL, bZ, jn, jo, pM, pN, pO, jp, aS, pP, pQ int32
	var gm, gn, jq, jr, js, jt, aT, ju, b0, jv, gp, jw, jx, jy, jz, jA int32
	var jB, au, jC, B, aU, jD, jE, jF, jG, pR, jH, pS, jI, pT, pU, aV int32
	var eo, jJ, pV, pW, C, jK, jL, pX, pY, jM, jN, jO, jP, jQ, ep, pZ int32
	var jR, gq, p0, gr, eq, er, es, jS, i, et, b1, gs, u, v, w, g int32
	var N, p1, p2, jT, p3, gt, jU, gu, jV, jW, gv, gw, jX, jY, p4, p5 int32
	var p6, jZ, j0, j1, k, eu, j2, p7, p8, j3, j4, ev, j5, p9, gx, ew int32
	var j6, qa, j7, gy, j8, j9, b2, qb, qc, qd, qe, gz, ka, kb, kc, qf int32
	var qg, qh, ex, kd, ey, ke, gA, kf, kg, kh, gB, ki, b3, b4, b5, kj int32
	var kk, z, kl, km, qi, qj, ez, aW, kn, qk, aX, ql, b6, ko, qm, qn int32
	var kp, kq, kr, ks, kt, ku, p, t, x, kv, kw, kx, ky, kz, kA, ad int32
	var kB, qo, qp, kC, kD, av, aw, kE, kF, kG, kH, qq, qr, qs, qt, qu int32
	var kI, gC, kJ, qv, kK, kL, O, qw, kM, qx, qy, kN, qz, qA, qB, kO int32
	var eA, kP, kQ, kR, kS, kT, kU, qC, qD, qE, ae, kV, kW, kX, qF, kY int32
	var kZ, eB, eC, eD, eE, gD, gE, gF, k0, k1, qG, qH, qI, qJ, qK, k2 int32
	var b7, b8, b9, ca, cb, cc, cd, ce, k3, k4, k5, k6, k7, k8, k9, la int32
	var lb, gG, eF, lc, ld, le, lf, lg, lh, li, lj, gH, lk, ll, eG, lm int32
	var ln, lo, lp, cf, cg, lq, lr, ls, lt, ch, lu, lv, lw, lx, ly, lz int32
	var lA, lB, lC, lD, lE, lF, lG, lH, lI, lJ, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, ci, lZ, l4, l5, l6, l7, cj int32
	var l8, l9, ma, mb, mc, md, me, mf, eH, ck, r, qL, qM, cl, cm, mg int32
	var cn, mh, mi, mj, co, eI, qN, qO, qP, qQ, qR, mk, ml, mm, qS, qT int32
	var qU, P, mn, mo, mp, qV, gI, ax, cp, mq, qW, mr, ms, qX, qY, qZ int32
	var q0, q1, gJ, gK, gL, mt, mu, l, e, mv, mw, mx, my, gM, mz, mA int32
	var q2, mB, mC, q3, q4, q5, q6, mD, Q, q7, q8, q9, ra, rb, gN, mE int32
	var mF, mG, gO, rc, gP, mH, mI, rd, re, R, rf, rg, rh, ri, rj, gQ int32
	var mJ, mK, mL, mM, mN, mO, mP, mQ, mR, rk, mS, mT, mU, mV, mW, mX int32
	var S, T, U, V, W, X, mY, mZ, m0, m1, m2, m3, m4, m5, gR, m6 int32
	var m7, m8, m9, na, nb, nc, nd, ne, nf, cq, eJ, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, eS, eT, eU, eV, eW, eX, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, cG, ng, nh, ni, nj, nk, D, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, eY int32
	var eZ, e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, nl int32
	var nm, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, nn, no, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, de, df, dg, np, nq, dh, di, dj, dk, dl int32
	var dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw, dx, fe, ff, fg, fh int32
	var fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, nr, ns, dy int32
	var dz, dA, dB, dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, ay, az, nt int32
	var nu, nv, nw, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, nx, ny, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH int32
	var aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, nz, d0, bM int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, nA, nB, nC, nD, nE, nF int32
	var nG, nH, nI, nJ, nK, nL, nM, nN, nO, nP, nQ, nR, nS, nT, fI, nU int32
	var nV, nW, eb, ec int32
	var rl int64
	var rm float64
	_, _, _, _, _, _, _, _, _ = n3, n9, om, qe, qh, qK, qS, qU, qZ
	gS = 0
	nX = m.G0
	b = nX - 208
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = gS
	nY = m.G1
	rl = *(*int64)(unsafe.Add(a, uint32(nY)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = rl
	if l3 == gS {
		goto X
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if fJ < 0 {
		goto d
	}
	if fJ == 0 {
		goto X
	}
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto bK
	default:
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 1
	ef = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ef + 55329
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ef + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ef + 107070
	n7 = m.G16
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)))
	n9 = m.Env.PyErr_Format(m, n8, ef+106450, b+112)
	a = m.M
d:
	nW = m.G1
	Fn3811(m, nW+55300, 1063, nW+1634)
	a = m.M
	eb = b
	ec = 0
g:
	m.G0 = eb + 208
	return ec
Z:
	q = 0
	if h != 0 {
		goto bM
	}
	K = 0
	aA = K
	aB = b
	aC = K
	aD = h
	aE = q
	aF = 1066
	aG = K
	aH = K
	aI = K
	aJ = K
	aK = K
	aL = K
	aM = K
e:
	nz = m.G1
	Fn3811(m, nz+55300, aF, nz+1634)
	a = m.M
	d0 = aA
	bM = aB
	d1 = aC
	d2 = aD
	d3 = aE
	d4 = aG
	d5 = aH
	d6 = aI
	d7 = aJ
	d8 = aK
	d9 = aL
	ea = aM
bN:
	if d2 == 0 {
		goto q
	}
	nA = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < nA {
		goto q
	}
	nB = nA + -1
	*(*int32)(unsafe.Add(a, uint32(d2))) = nB
	if nB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d2)
	a = m.M
q:
	if ea == 0 {
		goto r
	}
	nC = *(*int32)(unsafe.Add(a, uint32(ea)))
	if 1073741823 < nC {
		goto r
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(ea))) = nD
	if nD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ea)
	a = m.M
r:
	if d9 == 0 {
		goto s
	}
	nE = *(*int32)(unsafe.Add(a, uint32(d9)))
	if 1073741823 < nE {
		goto s
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(d9))) = nF
	if nF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d9)
	a = m.M
s:
	if d0 == 0 {
		goto t
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < nG {
		goto t
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = nH
	if nH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
t:
	if d1 == 0 {
		goto u
	}
	nI = *(*int32)(unsafe.Add(a, uint32(d1)))
	if 1073741823 < nI {
		goto u
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(d1))) = nJ
	if nJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d1)
	a = m.M
u:
	if d8 == 0 {
		goto v
	}
	nK = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < nK {
		goto v
	}
	nL = nK + -1
	*(*int32)(unsafe.Add(a, uint32(d8))) = nL
	if nL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d8)
	a = m.M
v:
	if d7 == 0 {
		goto w
	}
	nM = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < nM {
		goto w
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(d7))) = nN
	if nN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d7)
	a = m.M
w:
	if d6 == 0 {
		goto x
	}
	nO = *(*int32)(unsafe.Add(a, uint32(d6)))
	if 1073741823 < nO {
		goto x
	}
	nP = nO + -1
	*(*int32)(unsafe.Add(a, uint32(d6))) = nP
	if nP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d6)
	a = m.M
x:
	if d5 == 0 {
		goto y
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < nQ {
		goto y
	}
	nR = nQ + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = nR
	if nR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
y:
	if d4 == 0 {
		goto z
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d4)))
	if 1073741823 < nS {
		goto z
	}
	nT = nS + -1
	*(*int32)(unsafe.Add(a, uint32(d4))) = nT
	if nT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d4)
	a = m.M
z:
	fI = *(*int32)(unsafe.Add(a, uint32(bM)+172))
	if fI == 0 {
		eb = bM
		ec = d3
		goto g
	}
	nU = *(*int32)(unsafe.Add(a, uint32(fI)))
	if 1073741823 < nU {
		eb = bM
		ec = d3
		goto g
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(fI))) = nV
	if nV != 0 {
		eb = bM
		ec = d3
		goto g
	}
	m.Env.X_Py_Dealloc(m, fI)
	a = m.M
	eb = bM
	ec = d3
	goto g
bO:
	oa = m.Env.PyObject_GetAttr(m, o, gV)
	a = m.M
	h = oa
	goto Z
bP:
	if af == 0 {
		goto d
	}
	gX = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < gX {
		goto d
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = gY
	if gY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
A:
	n4 = m.G1
	gV = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[78])))
	n5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(n5)+72))
	if gW == 0 {
		goto bO
	}
	n6 = m.T0[gW].(func(*base.Module, int32, int32) int32)(m, o, gV)
	a = m.M
	h = n6
	goto Z
X:
	if l2 != 1 {
		goto bL
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l1)))
	gU = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < gU {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = gU + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ee
	o = ee
	goto A
Y:
	fL = 0
	nZ = m.G1
	n0 = Fn3972(m, l3, l1+l2<<2, b+176, fL, b+172, l2, fJ, nZ+55329, fL)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if n0 < fL {
		goto bP
	}
	if l2 != 0 {
		o = af
		goto A
	}
	if af != 0 {
		o = af
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 1
	ed = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ed + 55329
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ed + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ed + 107070
	n1 = m.G16
	n2 = *(*int32)(unsafe.Add(a, uint32(n1)))
	n3 = m.Env.PyErr_Format(m, n2, ed+106450, b+144)
	a = m.M
	goto d
bK:
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = *(*int32)(unsafe.Add(a, uint32(fK)))
	if 1073741823 < gT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(fK))) = gT + 1
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = fK
	goto Y
bM:
	ob = m.G5
	gZ = *(*int32)(unsafe.Add(a, uint32(ob)))
	if 1073741823 < gZ {
		goto bS
	}
	oc = m.G5
	*(*int32)(unsafe.Add(a, uint32(oc))) = gZ + 1
bS:
	od = m.G5
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		Y = 0
		aA = Y
		aB = b
		aC = Y
		aD = h
		aE = q
		aF = 1068
		aG = Y
		aH = Y
		aI = Y
		aJ = Y
		aK = Y
		aL = Y
		aM = od
		goto e
	}
	g0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g0
	oe = m.G1
	g1 = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[79])))
	of = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g2 = *(*int32)(unsafe.Add(a, uint32(of)+72))
	if g2 == g0 {
		goto bT
	}
	og = m.T0[g2].(func(*base.Module, int32, int32) int32)(m, o, g1)
	a = m.M
	s = og
bU:
	oi = m.G5
	if s != 0 {
		goto bV
	}
	ag = 0
	aA = ag
	aB = b
	aC = ag
	aD = h
	aE = q
	aF = 1070
	aG = ag
	aH = ag
	aI = ag
	aJ = ag
	aK = ag
	aL = n
	aM = oi
	goto e
bT:
	oh = m.Env.PyObject_GetAttr(m, o, g1)
	a = m.M
	s = oh
	goto bU
bV:
	oj = m.G5
	if s != oj {
		goto bW
	}
	g3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g3 + 21344
	ok = m.G4
	ol = *(*int32)(unsafe.Add(a, uint32(ok)))
	om = m.Env.PyErr_Format(m, ol, g3+106710, b)
	a = m.M
	y = 0
	g4 = m.G5
	eY = y
	eZ = y
	e0 = g4
	e1 = y
	e2 = y
	e3 = 1070
	e4 = y
	e5 = y
	e6 = y
	e7 = y
	e8 = g4
	e9 = y
	fa = y
	fb = y
	fc = y
	fd = y
bX:
	nl = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < nl {
		be = eY
		bf = eZ
		bg = e1
		bh = e2
		bi = e3
		bj = e4
		bk = e5
		bl = e6
		bm = e7
		bn = e8
		bo = e9
		bp = fa
		bq = fb
		br = fc
		bs = fd
		goto h
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(e0))) = nm
	if nm != 0 {
		be = eY
		bf = eZ
		bg = e1
		bh = e2
		bi = e3
		bj = e4
		bk = e5
		bl = e6
		bm = e7
		bn = e8
		bo = e9
		bp = fa
		bq = fb
		br = fc
		bs = fd
		goto h
	}
	m.Env.X_Py_Dealloc(m, e0)
	a = m.M
	be = eY
	bf = eZ
	bg = e1
	bh = e2
	bi = e3
	bj = e4
	bk = e5
	bl = e6
	bm = e7
	bn = e8
	bo = e9
	bp = fa
	bq = fb
	br = fc
	bs = fd
h:
	if bo == 0 {
		cH = be
		cI = bf
		cJ = b
		cK = bg
		cL = bh
		cM = h
		cN = q
		cO = bi
		cP = bj
		cQ = bk
		cR = bl
		cS = bm
		cT = n
		cU = bn
		cV = bp
		cW = bq
		cX = br
		cY = bs
		goto B
	}
	bt = be
	bu = bf
	bv = b
	bw = bg
	bx = bh
	by = h
	bz = q
	bA = bi
	bB = bj
	bC = bk
	bD = bl
	bE = bm
	bF = n
	bG = bn
	bH = bo
	bI = bp
	bJ = bq
	bK = br
	bL = bs
C:
	nn = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < nn {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bI
		cW = bJ
		cX = bK
		cY = bL
		goto B
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = no
	if no != 0 {
		cH = bt
		cI = bu
		cJ = bv
		cK = bw
		cL = bx
		cM = by
		cN = bz
		cO = bA
		cP = bB
		cQ = bC
		cR = bD
		cS = bE
		cT = bF
		cU = bG
		cV = bI
		cW = bJ
		cX = bK
		cY = bL
		goto B
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	cH = bt
	cI = bu
	cJ = bv
	cK = bw
	cL = bx
	cM = by
	cN = bz
	cO = bA
	cP = bB
	cQ = bC
	cR = bD
	cS = bE
	cT = bF
	cU = bG
	cV = bI
	cW = bJ
	cX = bK
	cY = bL
B:
	if cY == 0 {
		dh = cH
		di = cI
		dj = cJ
		dk = cK
		dl = cL
		dm = cM
		dn = cN
		do = cO
		dp = cP
		dq = cQ
		dr = cR
		ds = cS
		dt = cT
		du = cU
		dv = cV
		dw = cW
		dx = cX
		goto D
	}
	cZ = cH
	c0 = cI
	c1 = cJ
	c2 = cK
	c3 = cL
	c4 = cM
	c5 = cN
	c6 = cO
	c7 = cP
	c8 = cQ
	c9 = cR
	da = cS
	db = cT
	dc = cU
	dd = cV
	de = cW
	df = cX
	dg = cY
aa:
	np = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < np {
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		dm = c4
		dn = c5
		do = c6
		dp = c7
		dq = c8
		dr = c9
		ds = da
		dt = db
		du = dc
		dv = dd
		dw = de
		dx = df
		goto D
	}
	nq = np + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nq
	if nq != 0 {
		dh = cZ
		di = c0
		dj = c1
		dk = c2
		dl = c3
		dm = c4
		dn = c5
		do = c6
		dp = c7
		dq = c8
		dr = c9
		ds = da
		dt = db
		du = dc
		dv = dd
		dw = de
		dx = df
		goto D
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
	dh = cZ
	di = c0
	dj = c1
	dk = c2
	dl = c3
	dm = c4
	dn = c5
	do = c6
	dp = c7
	dq = c8
	dr = c9
	ds = da
	dt = db
	du = dc
	dv = dd
	dw = de
	dx = df
D:
	if dh == 0 {
		dy = di
		dz = dj
		dA = dk
		dB = dl
		dC = dm
		dD = dn
		dE = do
		dF = dp
		dG = dq
		dH = dr
		dI = ds
		dJ = dt
		dK = du
		dL = dv
		ay = dw
		az = dx
		goto E
	}
	fe = dh
	ff = di
	fg = dj
	fh = dk
	fi = dl
	fj = dm
	fk = dn
	fl = do
	fm = dp
	fn = dq
	fo = dr
	fp = ds
	fq = dt
	fr = du
	fs = dv
	ft = dw
	fu = dx
bY:
	nr = *(*int32)(unsafe.Add(a, uint32(fe)))
	if 1073741823 < nr {
		dy = ff
		dz = fg
		dA = fh
		dB = fi
		dC = fj
		dD = fk
		dE = fl
		dF = fm
		dG = fn
		dH = fo
		dI = fp
		dJ = fq
		dK = fr
		dL = fs
		ay = ft
		az = fu
		goto E
	}
	ns = nr + -1
	*(*int32)(unsafe.Add(a, uint32(fe))) = ns
	if ns != 0 {
		dy = ff
		dz = fg
		dA = fh
		dB = fi
		dC = fj
		dD = fk
		dE = fl
		dF = fm
		dG = fn
		dH = fo
		dI = fp
		dJ = fq
		dK = fr
		dL = fs
		ay = ft
		az = fu
		goto E
	}
	m.Env.X_Py_Dealloc(m, fe)
	a = m.M
	dy = ff
	dz = fg
	dA = fh
	dB = fi
	dC = fj
	dD = fk
	dE = fl
	dF = fm
	dG = fn
	dH = fo
	dI = fp
	dJ = fq
	dK = fr
	dL = fs
	ay = ft
	az = fu
E:
	if az == 0 {
		goto F
	}
	nt = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < nt {
		goto F
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = nu
	if nu != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
F:
	if ay == 0 {
		goto G
	}
	nv = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < nv {
		goto G
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = nw
	if nw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
G:
	if dL == 0 {
		fv = dy
		fw = dz
		fx = dA
		fy = dB
		fz = dC
		fA = dD
		fB = dE
		fC = dF
		fD = dG
		fE = dH
		fF = dI
		fG = dJ
		fH = dK
		goto H
	}
	dM = dy
	dN = dz
	dO = dA
	dP = dB
	dQ = dC
	dR = dD
	dS = dE
	dT = dF
	dU = dG
	dV = dH
	dW = dI
	dX = dJ
	dY = dK
	dZ = dL
ab:
	nx = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < nx {
		fv = dM
		fw = dN
		fx = dO
		fy = dP
		fz = dQ
		fA = dR
		fB = dS
		fC = dT
		fD = dU
		fE = dV
		fF = dW
		fG = dX
		fH = dY
		goto H
	}
	ny = nx + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = ny
	if ny != 0 {
		fv = dM
		fw = dN
		fx = dO
		fy = dP
		fz = dQ
		fA = dR
		fB = dS
		fC = dT
		fD = dU
		fE = dV
		fF = dW
		fG = dX
		fH = dY
		goto H
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
	fv = dM
	fw = dN
	fx = dO
	fy = dP
	fz = dQ
	fA = dR
	fB = dS
	fC = dT
	fD = dU
	fE = dV
	fF = dW
	fG = dX
	fH = dY
H:
	aA = fv
	aB = fw
	aC = fx
	aD = fz
	aE = fA
	aF = fB
	aG = fC
	aH = fD
	aI = fE
	aJ = fy
	aK = fF
	aL = fG
	aM = fH
	goto e
bW:
	g5 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	on = m.G9
	oo = m.G1
	if g5 == on {
		goto bZ
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[80])))
	op = m.G10
	if g5 != op {
		goto b0
	}
bZ:
	g7 = m.Env.PyDict_Size(m, s)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if g8 <= 1073741823 {
		goto b1
	}
	ei = s
	fO = 1
	fP = g7
ac:
	ou = m.G5
	if ei != 0 {
		j = ei
		he = fO
		hf = fP
		goto ad
	}
	ni = 0
	nj = 1070
	nk = ou
b2:
	D = 0
	aY = D
	aZ = ni
	a0 = s
	a1 = D
	a2 = D
	a3 = nj
	a4 = D
	a5 = D
	a6 = D
	a7 = D
	a8 = nk
	a9 = D
	ba = D
	bb = D
	bc = D
	bd = D
i:
	if a0 == 0 {
		be = aY
		bf = aZ
		bg = a1
		bh = a2
		bi = a3
		bj = a4
		bk = a5
		bl = a6
		bm = a7
		bn = a8
		bo = a9
		bp = ba
		bq = bb
		br = bc
		bs = bd
		goto h
	}
	eY = aY
	eZ = aZ
	e0 = a0
	e1 = a1
	e2 = a2
	e3 = a3
	e4 = a4
	e5 = a5
	e6 = a6
	e7 = a7
	e8 = a8
	e9 = a9
	fa = ba
	fb = bb
	fc = bc
	fd = bd
	goto bX
ad:
	hg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hg {
		goto ae
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hh
	if hh != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	hi = b + 176 | 4
	fQ = b + 180
	ov = m.G5
	hj = 0
	f = ov
	ej = hj
	ek = hj
I:
	c = ej
	d = ek
b3:
	if he == 0 {
		goto b4
	}
	ow = m.Env.PyDict_Size(m, j)
	a = m.M
	if hf != ow {
		goto b5
	}
	ox = m.Env.PyDict_Next(m, j, b+200, b+176, b+204)
	a = m.M
	if ox == 0 {
		goto a
	}
	fR = *(*int32)(unsafe.Add(a, uint32(b)+176))
	hk = *(*int32)(unsafe.Add(a, uint32(fR)))
	if 1073741823 < hk {
		fS = fR
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = hk + 1
	oy = *(*int32)(unsafe.Add(a, uint32(b)+176))
	fS = oy
b6:
	fT = *(*int32)(unsafe.Add(a, uint32(b)+204))
	hl = *(*int32)(unsafe.Add(a, uint32(fT)))
	if 1073741823 < hl {
		l = fT
		e = fS
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(fT))) = hl + 1
	oz = *(*int32)(unsafe.Add(a, uint32(b)+204))
	l = oz
	e = fS
c:
	if c == 0 {
		goto J
	}
	mv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < mv {
		goto J
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = mw
	if mw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if d == 0 {
		goto K
	}
	mx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < mx {
		goto K
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = my
	if my != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	gM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < gM {
		mA = gM
		goto b7
	}
	mz = gM + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = mz
	mA = mz
b7:
	q2 = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[81])))
	if e == mB {
		gP = mA
		goto b8
	}
	mC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q3 = m.G27
	if mC != q3 {
		goto b9
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if q4&-6 != 8 {
		goto af
	}
	q5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	gO = base.B2i32(q5 == 500)
ag:
	if gO == 0 {
		goto af
	}
	rc = *(*int32)(unsafe.Add(a, uint32(e)))
	gP = rc
b8:
	if 1073741823 < gP {
		goto j
	}
	mH = gP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mH
	if mH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	mO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < mO {
		goto ca
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = mO + 1
ca:
	mP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < mP {
		f = l
		ej = e
		ek = l
		goto I
	}
	mQ = mP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = mQ
	if mQ != 0 {
		f = l
		ej = e
		ek = l
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	f = l
	ej = e
	ek = l
	goto I
ah:
	j = ah
	he = 0
	hf = 0
	goto ad
b0:
	if g6 == 0 {
		goto cb
	}
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = s
	ha = 0
	ah = m.Env.PyObject_VectorcallMethod(m, g6, b+176, int32(-2147483647), ha)
	a = m.M
	oq = m.G5
	if ah != 0 {
		goto cc
	}
	ni = ha
	nj = 1070
	nk = oq
	goto b2
b1:
	g9 = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8 + g9
	ei = s
	fO = g9
	fP = g7
	goto ac
k:
	ei = eg
	fO = 0
	fP = eh
	goto ac
cb:
	ot = m.Env.PyObject_GetIter(m, s)
	a = m.M
	eg = ot
	eh = 0
	goto k
cc:
	hb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	or = m.G13
	if hb == or {
		goto ah
	}
	os = m.G11
	if hb == os {
		goto ah
	}
	fM = m.Env.PyObject_GetIter(m, ah)
	a = m.M
	fN = 0
	hc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < hc {
		eg = fM
		eh = fN
		goto k
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = hd
	if hd != 0 {
		eg = fM
		eh = fN
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	eg = fM
	eh = fN
	goto k
L:
	ng = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < ng {
		aY = cr
		aZ = cs
		a0 = ct
		a1 = cu
		a2 = cv
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = f
		a9 = cC
		ba = cD
		bb = cE
		bc = cF
		bd = cG
		goto i
	}
	nh = ng + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nh
	if nh != 0 {
		aY = cr
		aZ = cs
		a0 = ct
		a1 = cu
		a2 = cv
		a3 = cx
		a4 = cy
		a5 = cz
		a6 = cA
		a7 = cB
		a8 = f
		a9 = cC
		ba = cD
		bb = cE
		bc = cF
		bd = cG
		goto i
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	aY = cr
	aZ = cs
	a0 = ct
	a1 = cu
	a2 = cv
	a3 = cx
	a4 = cy
	a5 = cz
	a6 = cA
	a7 = cB
	a8 = f
	a9 = cC
	ba = cD
	bb = cE
	bc = cF
	bd = cG
	goto i
l:
	cr = eJ
	cs = eK
	ct = 0
	cu = eL
	cv = eM
	cw = eN
	cx = eO
	cy = eP
	cz = eQ
	cA = eR
	cB = eS
	cC = eT
	cD = eU
	cE = eV
	cF = eW
	cG = eX
	goto L
ai:
	cq = 0
	eJ = cq
	eK = m6
	eL = m7
	eM = m8
	eN = m9
	eO = na
	eP = nb
	eQ = nc
	eR = nd
	eS = ne
	eT = cq
	eU = cq
	eV = cq
	eW = cq
	eX = nf
	goto l
aj:
	gR = 0
	m6 = mZ
	m7 = m0
	m8 = m1
	m9 = m2
	na = m3
	nb = gR
	nc = gR
	nd = m4
	ne = m5
	nf = gR
	goto ai
b:
	mY = 0
	mZ = T
	m0 = U
	m1 = mY
	m2 = V
	m3 = W
	m4 = mY
	m5 = X
	goto aj
ak:
	S = 0
	cr = S
	cs = e
	ct = e
	cu = l
	cv = mV
	cw = j
	cx = mW
	cy = S
	cz = S
	cA = S
	cB = mX
	cC = S
	cD = S
	cE = S
	cF = S
	cG = S
	goto L
al:
	mV = 0
	mW = mT
	mX = mU
	goto ak
am:
	mT = mS
	mU = 0
	goto al
cd:
	T = e
	U = l
	V = j
	W = 1074
	X = mR
	goto b
m:
	qL = *(*int32)(unsafe.Add(a, uint32(r)+4))
	qM = int32(*(*uint8)(unsafe.Add(a, uint32(qL)+87)))
	if qM&4 == 0 {
		goto ce
	}
	cl = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cl != 2 {
		goto cf
	}
	cm = *(*int32)(unsafe.Add(a, uint32(r)+16))
	mg = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < mg {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(cm))) = mg + 1
cg:
	cn = *(*int32)(unsafe.Add(a, uint32(r)+20))
	mh = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < mh {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cn))) = mh + 1
ch:
	mi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mi {
		l = cn
		e = cm
		goto c
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mj
	if mj != 0 {
		l = cn
		e = cm
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	l = cn
	e = cm
	goto c
an:
	T = c
	U = d
	V = j
	W = 1070
	X = 0
	goto b
ao:
	ck = 0
	aA = c
	aB = b
	aC = d
	aD = h
	aE = q
	aF = 1078
	aG = ck
	aH = ck
	aI = ck
	aJ = ck
	aK = ck
	aL = n
	aM = f
	goto e
ap:
	eH = 0
	bt = eH
	bu = c
	bv = b
	bw = d
	bx = l8
	by = h
	bz = q
	bA = l9
	bB = ma
	bC = mb
	bD = mc
	bE = md
	bF = n
	bG = f
	bH = me
	bI = eH
	bJ = eH
	bK = eH
	bL = mf
	goto C
aq:
	cj = 0
	l8 = cj
	l9 = l5
	ma = cj
	mb = cj
	mc = cj
	md = l6
	me = l7
	mf = cj
	goto ap
ar:
	l5 = lZ
	l6 = 0
	l7 = l4
	goto aq
as:
	lZ = 1078
	l4 = F
	goto ar
at:
	T = c
	U = d
	V = G
	W = 1079
	X = 0
	goto b
au:
	ci = 0
	m6 = c
	m7 = d
	m8 = ci
	m9 = G
	na = 1079
	nb = ci
	nc = ci
	nd = ci
	ne = ci
	nf = H
	goto ai
av:
	lY = 0
	eJ = lN
	eK = c
	eL = d
	eM = lO
	eN = lP
	eO = lQ
	eP = lR
	eQ = lS
	eR = lT
	eS = lU
	eT = lV
	eU = lY
	eV = lY
	eW = lW
	eX = lX
	goto l
aw:
	lN = lD
	lO = lE
	lP = lF
	lQ = lG
	lR = lH
	lS = lI
	lT = lJ
	lU = lK
	lV = lL
	lW = 0
	lX = lM
	goto av
ax:
	lD = 0
	lE = lu
	lF = lv
	lG = lw
	lH = lx
	lI = ly
	lJ = lz
	lK = lA
	lL = lB
	lM = lC
	goto aw
ay:
	ch = 0
	lu = ch
	lv = lq
	lw = lr
	lx = ch
	ly = ch
	lz = ch
	lA = ls
	lB = lt
	lC = ch
	goto ax
az:
	lq = G
	lr = 1080
	ls = em
	lt = al
	goto ay
aA:
	cg = 0
	lD = E
	lE = cg
	lF = G
	lG = 1080
	lH = cg
	lI = cg
	lJ = cg
	lK = em
	lL = al
	lM = cg
	goto aw
aB:
	cf = 0
	lu = cf
	lv = lm
	lw = ln
	lx = cf
	ly = cf
	lz = cf
	lA = cf
	lB = lo
	lC = lp
	goto ax
aC:
	lZ = 1084
	l4 = A
	goto ar
aD:
	lq = I
	lr = 1085
	ls = 0
	lt = A
	goto ay
aE:
	eG = 0
	l8 = eG
	l9 = lk
	ma = eG
	mb = eG
	mc = eG
	md = ll
	me = A
	mf = bX
	goto ap
aF:
	lk = 1108
	ll = gj
	goto aE
aG:
	gH = 0
	bt = gH
	bu = c
	bv = b
	bw = d
	bx = lc
	by = h
	bz = q
	bA = ld
	bB = le
	bC = lf
	bD = lg
	bE = lh
	bF = n
	bG = f
	bH = A
	bI = li
	bJ = gH
	bK = gH
	bL = lj
	goto C
aH:
	eF = 0
	lc = eF
	ld = 1108
	le = eF
	lf = eF
	lg = eF
	lh = gj
	li = J
	lj = bX
	goto aG
aI:
	gG = 0
	eJ = k3
	eK = c
	eL = d
	eM = k4
	eN = k5
	eO = k6
	eP = k7
	eQ = k8
	eR = k9
	eS = B
	eT = gG
	eU = la
	eV = gG
	eW = gG
	eX = lb
	goto l
f:
	k3 = 0
	k4 = b7
	k5 = b8
	k6 = b9
	k7 = ca
	k8 = cb
	k9 = cc
	la = cd
	lb = ce
	goto aI
M:
	k0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < k0 {
		goto aJ
	}
	k1 = k0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = k1
	if k1 != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aJ:
	qG = Fn3981(m)
	a = m.M
	if qG != 0 {
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gF
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = gE
	qH = m.G1
	qI = m.G34
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)))
	qK = m.Env.PyErr_Format(m, qJ, qH+55352, b+96)
	a = m.M
ci:
	k2 = 0
	be = k2
	bf = c
	bg = d
	bh = g
	bi = 1113
	bj = u
	bk = v
	bl = w
	bm = B
	bn = f
	bo = aW
	bp = i
	bq = 0
	br = k2
	bs = gD
	goto h
n:
	cZ = eB
	c0 = c
	c1 = b
	c2 = d
	c3 = g
	c4 = h
	c5 = q
	c6 = eC
	c7 = t
	c8 = p
	c9 = x
	da = B
	db = n
	dc = f
	dd = i
	de = eD
	df = eE
	dg = aw
	goto aa
aK:
	eB = kY
	eC = 1114
	eD = kZ
	eE = 0
	goto n
aL:
	qF = *(*int32)(unsafe.Add(a, uint32(kW)))
	m.Env.PyErr_SetString(m, qF, kX)
	a = m.M
	kY = kV
	kZ = 0
	goto aK
aM:
	eB = O
	eC = 1114
	eD = 0
	eE = 0
	goto n
cj:
	ae = 0
	eJ = as
	eK = c
	eL = d
	eM = ae
	eN = aR
	eO = 1084
	eP = ae
	eQ = ae
	eR = ae
	eS = ae
	eT = A
	eU = ar
	eV = ae
	eW = ae
	eX = ae
	goto l
b5:
	qC = m.G1
	qD = m.G6
	qE = *(*int32)(unsafe.Add(a, uint32(qD)))
	m.Env.PyErr_SetString(m, qE, qC+49079)
	a = m.M
	goto an
a:
	hw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < hw {
		goto aN
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = hx
	if hx != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
aN:
	hy = m.G1
	oI = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[82])))
	f0 = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[83])))
	oJ = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	bN = m.Env.X_PyDict_GetItem_KnownHash(m, oI, f0, oJ)
	a = m.M
	if bN == 0 {
		goto ck
	}
	hz = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < hz {
		F = bN
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = hz + 1
	F = bN
aO:
	hC = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[82])))
	f1 = *(*int32)(unsafe.Add(a, uint32(hC)+uint32(_consts[84])))
	oO = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	bO = m.Env.X_PyDict_GetItem_KnownHash(m, oN, f1, oO)
	a = m.M
	if bO == 0 {
		goto cl
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < hD {
		ai = bO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(bO))) = hD + 1
	ai = bO
aP:
	oS = *(*int32)(unsafe.Add(a, uint32(F)+4))
	oT = m.G32
	if oS == oT {
		goto cm
	}
	aj = 0
	hK = -2147483647
	hL = hi
	aN = F
cn:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aj
	oU = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[85])))
	if ak == 0 {
		hV = aj
		hW = aN
		hX = ai
		goto co
	}
	hM = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hM {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = hM + 1
cp:
	G = m.Env.PyObject_Vectorcall(m, aN, hL, hK, ak)
	a = m.M
	if aj == 0 {
		goto N
	}
	hN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < hN {
		goto N
	}
	hO = hN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = hO
	if hO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
N:
	hP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hP {
		goto aQ
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hQ
	if hQ != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aQ:
	hR = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hR {
		goto aR
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = hS
	if hS != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aR:
	hT = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < hT {
		goto aS
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = hU
	if hU != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aS:
	if G != 0 {
		goto cq
	}
	f4 = 0
	hV = f4
	hW = f4
	hX = f4
co:
	L = 0
	aY = L
	aZ = c
	a0 = hV
	a1 = d
	a2 = L
	a3 = 1078
	a4 = L
	a5 = L
	a6 = L
	a7 = L
	a8 = f
	a9 = hW
	ba = L
	bb = L
	bc = L
	bd = hX
	goto i
b4:
	hm = *(*int32)(unsafe.Add(a, uint32(j)+4))
	oA = m.G13
	if hm != oA {
		goto cr
	}
	fU = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oB = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oB <= fU {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fU + 1
	fV = *(*int32)(unsafe.Add(a, uint32(j+16+fU<<2)))
	hn = *(*int32)(unsafe.Add(a, uint32(fV)))
	if hn < 1073741824 {
		hp = hn
		fY = fV
		goto aT
	}
	r = fV
	goto m
cs:
	hq = m.Env.PyIter_Next(m, j)
	a = m.M
	if hq != 0 {
		r = hq
		goto m
	}
	fZ = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	hr = *(*int32)(unsafe.Add(a, uint32(fZ)+88))
	if hr == 0 {
		goto a
	}
	hs = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	if hs == 0 {
		goto a
	}
	oF = m.G15
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = Fn3845(m, hs, oG)
	a = m.M
	if oH == 0 {
		goto an
	}
	el = *(*int32)(unsafe.Add(a, uint32(fZ)+88))
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(fZ)+88)) = ht
	if el == ht {
		goto a
	}
	hu = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < hu {
		goto a
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(el))) = hv
	if hv != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, el)
	a = m.M
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(fY))) = hp + 1
	r = fY
	goto m
cr:
	oC = m.G11
	if hm != oC {
		goto cs
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b)+200))
	oD = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if oD <= fW {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = fW + 1
	oE = *(*int32)(unsafe.Add(a, uint32(j)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(oE+fW<<2)))
	ho = *(*int32)(unsafe.Add(a, uint32(fX)))
	if 1073741824 <= ho {
		r = fX
		goto m
	}
	hp = ho
	fY = fX
	goto aT
ck:
	hA = m.Env.PyErr_Occurred(m)
	a = m.M
	if hA == 0 {
		goto ct
	}
	oK = m.G20
	oL = *(*int32)(unsafe.Add(a, uint32(oK)))
	oM = m.Env.PyErr_GivenExceptionMatches(m, hA, oL)
	a = m.M
	if oM == 0 {
		goto ao
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ct:
	hB = Fn3814(m, f0)
	a = m.M
	if hB == 0 {
		goto ao
	}
	F = hB
	goto aO
cl:
	hE = m.Env.PyErr_Occurred(m)
	a = m.M
	if hE == 0 {
		goto cu
	}
	oP = m.G20
	oQ = *(*int32)(unsafe.Add(a, uint32(oP)))
	oR = m.Env.PyErr_GivenExceptionMatches(m, hE, oQ)
	a = m.M
	if oR == 0 {
		goto as
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cu:
	hF = Fn3814(m, f1)
	a = m.M
	if hF == 0 {
		goto as
	}
	ai = hF
	goto aP
cm:
	f2 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	f3 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hG = *(*int32)(unsafe.Add(a, uint32(f3)))
	if 1073741823 < hG {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(f3))) = hG + 1
cv:
	hH = *(*int32)(unsafe.Add(a, uint32(f2)))
	if 1073741823 < hH {
		goto cw
	}
	*(*int32)(unsafe.Add(a, uint32(f2))) = hH + 1
cw:
	hI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hI {
		goto aU
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hJ
	if hJ != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aU:
	aj = f3
	hK = 2
	hL = b + 176
	aN = f2
	goto cn
cq:
	hY = m.G1
	oV = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[82])))
	f5 = *(*int32)(unsafe.Add(a, uint32(hY)+uint32(_consts[83])))
	oW = *(*int32)(unsafe.Add(a, uint32(f5)+12))
	bP = m.Env.X_PyDict_GetItem_KnownHash(m, oV, f5, oW)
	a = m.M
	if bP == 0 {
		goto cx
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < hZ {
		H = bP
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(bP))) = hZ + 1
	H = bP
aV:
	h2 = m.G1
	o0 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[82])))
	f6 = *(*int32)(unsafe.Add(a, uint32(h2)+uint32(_consts[86])))
	o1 = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	bQ = m.Env.X_PyDict_GetItem_KnownHash(m, o0, f6, o1)
	a = m.M
	if bQ == 0 {
		goto cy
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < h3 {
		aO = bQ
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(bQ))) = h3 + 1
	aO = bQ
aW:
	o5 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	o6 = m.G32
	if o5 == o6 {
		goto cz
	}
	aP = 0
	ia = -2147483647
	ib = fQ
	bR = H
cA:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	al = Fn3796(m, bR, ib, ia)
	a = m.M
	if aP == 0 {
		goto O
	}
	ic = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < ic {
		goto O
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = id
	if id != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
O:
	ie = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ie {
		goto aX
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = ig
	if ig != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aX:
	ih = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ih {
		goto aY
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = ii
	if ii != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aY:
	em = 0
	if al != 0 {
		goto cB
	}
	T = c
	U = d
	V = G
	W = 1079
	X = em
	goto b
cx:
	h0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h0 == 0 {
		goto cC
	}
	oX = m.G20
	oY = *(*int32)(unsafe.Add(a, uint32(oX)))
	oZ = m.Env.PyErr_GivenExceptionMatches(m, h0, oY)
	a = m.M
	if oZ == 0 {
		goto at
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cC:
	h1 = Fn3814(m, f5)
	a = m.M
	if h1 == 0 {
		goto at
	}
	H = h1
	goto aV
cy:
	h4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if h4 == 0 {
		goto cD
	}
	o2 = m.G20
	o3 = *(*int32)(unsafe.Add(a, uint32(o2)))
	o4 = m.Env.PyErr_GivenExceptionMatches(m, h4, o3)
	a = m.M
	if o4 == 0 {
		goto au
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cD:
	h5 = Fn3814(m, f6)
	a = m.M
	if h5 == 0 {
		goto au
	}
	aO = h5
	goto aW
cz:
	f7 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	f8 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	h6 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if 1073741823 < h6 {
		goto cE
	}
	*(*int32)(unsafe.Add(a, uint32(f8))) = h6 + 1
cE:
	h7 = *(*int32)(unsafe.Add(a, uint32(f7)))
	if 1073741823 < h7 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = h7 + 1
cF:
	h8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < h8 {
		goto aZ
	}
	h9 = h8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = h9
	if h9 != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
aZ:
	aP = f8
	ia = 2
	ib = b + 176
	bR = f7
	goto cA
cB:
	ij = m.G1
	o7 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[82])))
	f9 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[83])))
	o8 = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	bS = m.Env.X_PyDict_GetItem_KnownHash(m, o7, f9, o8)
	a = m.M
	if bS == 0 {
		goto cG
	}
	ik = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ik {
		E = bS
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(bS))) = ik + 1
	E = bS
a0:
	in = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[82])))
	ga = *(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[87])))
	pd = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	bT = m.Env.X_PyDict_GetItem_KnownHash(m, pc, ga, pd)
	a = m.M
	if bT == 0 {
		goto cH
	}
	io = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < io {
		Z = bT
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(bT))) = io + 1
	Z = bT
a1:
	ph = m.G1
	ir = *(*int32)(unsafe.Add(a, uint32(ph)+uint32(_consts[88])))
	pi = *(*int32)(unsafe.Add(a, uint32(o)+4))
	is = *(*int32)(unsafe.Add(a, uint32(pi)+72))
	if is == 0 {
		goto cI
	}
	pj = m.T0[is].(func(*base.Module, int32, int32) int32)(m, o, ir)
	a = m.M
	am = pj
cJ:
	it = 1080
	if am != 0 {
		goto cK
	}
	bU = 0
	lN = E
	lO = bU
	lP = G
	lQ = it
	lR = bU
	lS = bU
	lT = bU
	lU = em
	lV = al
	lW = Z
	lX = bU
	goto av
cG:
	il = m.Env.PyErr_Occurred(m)
	a = m.M
	if il == 0 {
		goto cL
	}
	o9 = m.G20
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = m.Env.PyErr_GivenExceptionMatches(m, il, pa)
	a = m.M
	if pb == 0 {
		goto az
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cL:
	im = Fn3814(m, f9)
	a = m.M
	if im == 0 {
		goto az
	}
	E = im
	goto a0
cH:
	ip = m.Env.PyErr_Occurred(m)
	a = m.M
	if ip == 0 {
		goto cM
	}
	pe = m.G20
	pf = *(*int32)(unsafe.Add(a, uint32(pe)))
	pg = m.Env.PyErr_GivenExceptionMatches(m, ip, pf)
	a = m.M
	if pg == 0 {
		goto aA
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cM:
	iq = Fn3814(m, ga)
	a = m.M
	if iq == 0 {
		goto aA
	}
	Z = iq
	goto a1
cI:
	pk = m.Env.PyObject_GetAttr(m, o, ir)
	a = m.M
	am = pk
	goto cJ
cK:
	pl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	pm = m.G32
	if pl == pm {
		goto cN
	}
	aQ = E
	an = 0
	iy = fQ
	iz = -2147483647
cO:
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = an
	pn = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(pn)+uint32(_consts[89])))
	if ao == 0 {
		iL = aQ
		iM = an
		iN = am
		iO = Z
		goto cP
	}
	iA = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iA {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = iA + 1
cQ:
	gd = m.Env.PyObject_Vectorcall(m, aQ, iy, iz, ao)
	a = m.M
	if an == 0 {
		goto P
	}
	iB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < iB {
		goto P
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = iC
	if iC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
P:
	iD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < iD {
		goto a2
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = iE
	if iE != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
a2:
	iF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < iF {
		goto a3
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = iG
	if iG != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
a3:
	iH = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < iH {
		goto a4
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = iI
	if iI != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
a4:
	iJ = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < iJ {
		goto a5
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = iK
	if iK != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
a5:
	if gd != 0 {
		goto cR
	}
	en = 0
	iL = en
	iM = en
	iN = en
	iO = en
cP:
	ap = 0
	cr = iL
	cs = c
	ct = iM
	cu = d
	cv = ap
	cw = G
	cx = it
	cy = ap
	cz = ap
	cA = ap
	cB = ap
	cC = al
	cD = ap
	cE = iN
	cF = iO
	cG = ap
	goto L
cN:
	gb = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gc = *(*int32)(unsafe.Add(a, uint32(E)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(gc)))
	if 1073741823 < iu {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(gc))) = iu + 1
cS:
	iv = *(*int32)(unsafe.Add(a, uint32(gb)))
	if 1073741823 < iv {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(gb))) = iv + 1
cT:
	iw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < iw {
		goto a6
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ix
	if ix != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a6:
	aQ = gb
	an = gc
	iy = b + 176
	iz = 2
	goto cO
cR:
	aa = m.Env.PyList_New(m, int32(3))
	a = m.M
	if aa == 0 {
		lm = G
		ln = 1077
		lo = al
		lp = gd
		goto aB
	}
	ge = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(ge)+8)) = gd
	*(*int32)(unsafe.Add(a, uint32(ge)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(ge))) = G
	po = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[90])))
	pp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(pp)+72))
	if iQ == 0 {
		goto cU
	}
	pq = m.T0[iQ].(func(*base.Module, int32, int32) int32)(m, o, iP)
	a = m.M
	aq = pq
cV:
	if aq != 0 {
		goto cW
	}
	ab = 0
	fe = aa
	ff = c
	fg = b
	fh = d
	fi = ab
	fj = h
	fk = q
	fl = 1082
	fm = ab
	fn = ab
	fo = ab
	fp = ab
	fq = n
	fr = f
	fs = ab
	ft = ab
	fu = ab
	goto bY
cU:
	pr = m.Env.PyObject_GetAttr(m, o, iP)
	a = m.M
	aq = pr
	goto cV
cW:
	A = m.Env.PyNumber_Add(m, aa, aq)
	a = m.M
	if A == 0 {
		ac = 0
		cZ = aa
		c0 = c
		c1 = b
		c2 = d
		c3 = ac
		c4 = h
		c5 = q
		c6 = 1082
		c7 = ac
		c8 = ac
		c9 = ac
		da = ac
		db = n
		dc = f
		dd = ac
		de = ac
		df = ac
		dg = aq
		goto aa
	}
	iR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < iR {
		goto a7
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = iS
	if iS != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
a7:
	iT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < iT {
		goto a8
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = iU
	if iU != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a8:
	iV = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[82])))
	gf = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[83])))
	pt = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	bV = m.Env.X_PyDict_GetItem_KnownHash(m, ps, gf, pt)
	a = m.M
	if bV == 0 {
		goto cX
	}
	iW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < iW {
		I = bV
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = iW + 1
	I = bV
a9:
	iZ = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[82])))
	gg = *(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[91])))
	py = *(*int32)(unsafe.Add(a, uint32(gg)+12))
	bW = m.Env.X_PyDict_GetItem_KnownHash(m, px, gg, py)
	a = m.M
	if bW == 0 {
		goto cY
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < i0 {
		ar = bW
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = i0 + 1
	ar = bW
ba:
	pC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	pD = m.G32
	if pC == pD {
		goto cZ
	}
	as = 0
	i7 = -2147483647
	aR = I
	i8 = hi
c0:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = as
	pE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[92])))
	if at == 0 {
		goto cj
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < i9 {
		goto c1
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = i9 + 1
c1:
	bX = m.Env.PyObject_Vectorcall(m, aR, i8, i7, at)
	a = m.M
	if as == 0 {
		goto Q
	}
	ja = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ja {
		goto Q
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = jb
	if jb != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
Q:
	jc = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < jc {
		goto bb
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = jd
	if jd != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
bb:
	je = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < je {
		goto bc
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = jf
	if jf != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
bc:
	jg = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < jg {
		goto bd
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = jh
	if jh != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bd:
	gj = 0
	if bX != 0 {
		goto c2
	}
	l5 = 1084
	l6 = gj
	l7 = A
	goto aq
cX:
	iX = m.Env.PyErr_Occurred(m)
	a = m.M
	if iX == 0 {
		goto c3
	}
	pu = m.G20
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iX, pv)
	a = m.M
	if pw == 0 {
		goto aC
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c3:
	iY = Fn3814(m, gf)
	a = m.M
	if iY == 0 {
		goto aC
	}
	I = iY
	goto a9
cY:
	i1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if i1 == 0 {
		goto c4
	}
	pz = m.G20
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	pB = m.Env.PyErr_GivenExceptionMatches(m, i1, pA)
	a = m.M
	if pB == 0 {
		goto aD
	}
	m.Env.PyErr_Clear(m)
	a = m.M
c4:
	i2 = Fn3814(m, gg)
	a = m.M
	if i2 == 0 {
		goto aD
	}
	ar = i2
	goto ba
cZ:
	gh = *(*int32)(unsafe.Add(a, uint32(I)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(I)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(gi)))
	if 1073741823 < i3 {
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(gi))) = i3 + 1
c5:
	i4 = *(*int32)(unsafe.Add(a, uint32(gh)))
	if 1073741823 < i4 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(gh))) = i4 + 1
c6:
	i5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < i5 {
		goto be
	}
	i6 = i5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = i6
	if i6 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
be:
	as = gi
	i7 = 2
	aR = gh
	i8 = b + 176
	goto c0
c2:
	ji = m.G1
	pF = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[82])))
	gk = *(*int32)(unsafe.Add(a, uint32(ji)+uint32(_consts[83])))
	pG = *(*int32)(unsafe.Add(a, uint32(gk)+12))
	bY = m.Env.X_PyDict_GetItem_KnownHash(m, pF, gk, pG)
	a = m.M
	if bY == 0 {
		goto c7
	}
	jj = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < jj {
		J = bY
		goto bf
	}
	*(*int32)(unsafe.Add(a, uint32(bY))) = jj + 1
	J = bY
bf:
	jm = m.G1
	pK = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[82])))
	gl = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[93])))
	pL = *(*int32)(unsafe.Add(a, uint32(gl)+12))
	bZ = m.Env.X_PyDict_GetItem_KnownHash(m, pK, gl, pL)
	a = m.M
	if bZ == 0 {
		goto c8
	}
	jn = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < jn {
		aS = bZ
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(bZ))) = jn + 1
	aS = bZ
bg:
	pP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	pQ = m.G32
	if pP == pQ {
		goto c9
	}
	aT = 0
	ju = -2147483647
	b0 = J
	jv = fQ
da:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aT
	gp = Fn3796(m, b0, jv, ju)
	a = m.M
	if aT == 0 {
		goto R
	}
	jw = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < jw {
		goto R
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = jx
	if jx != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
R:
	jy = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < jy {
		goto bh
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = jz
	if jz != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
bh:
	jA = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < jA {
		goto bi
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = jB
	if jB != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
bi:
	if gp != 0 {
		goto db
	}
	lk = 1108
	ll = 0
	goto aE
c7:
	jk = m.Env.PyErr_Occurred(m)
	a = m.M
	if jk == 0 {
		goto dc
	}
	pH = m.G20
	pI = *(*int32)(unsafe.Add(a, uint32(pH)))
	pJ = m.Env.PyErr_GivenExceptionMatches(m, jk, pI)
	a = m.M
	if pJ == 0 {
		goto aF
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dc:
	jl = Fn3814(m, gk)
	a = m.M
	if jl == 0 {
		goto aF
	}
	J = jl
	goto bf
c8:
	jo = m.Env.PyErr_Occurred(m)
	a = m.M
	if jo == 0 {
		goto dd
	}
	pM = m.G20
	pN = *(*int32)(unsafe.Add(a, uint32(pM)))
	pO = m.Env.PyErr_GivenExceptionMatches(m, jo, pN)
	a = m.M
	if pO == 0 {
		goto aH
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dd:
	jp = Fn3814(m, gl)
	a = m.M
	if jp == 0 {
		goto aH
	}
	aS = jp
	goto bg
c9:
	gm = *(*int32)(unsafe.Add(a, uint32(J)+8))
	gn = *(*int32)(unsafe.Add(a, uint32(J)+12))
	jq = *(*int32)(unsafe.Add(a, uint32(gn)))
	if 1073741823 < jq {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(gn))) = jq + 1
de:
	jr = *(*int32)(unsafe.Add(a, uint32(gm)))
	if 1073741823 < jr {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(gm))) = jr + 1
df:
	js = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < js {
		goto bj
	}
	jt = js + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = jt
	if jt != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
bj:
	aT = gn
	ju = 2
	b0 = gm
	jv = b + 176
	goto da
db:
	au = m.Env.PyList_New(m, int32(2))
	a = m.M
	if au == 0 {
		lm = gp
		ln = 1083
		lo = A
		lp = bX
		goto aB
	}
	jC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(jC)+4)) = gp
	*(*int32)(unsafe.Add(a, uint32(jC))) = bX
	B = m.Env.PyNumber_Add(m, A, au)
	a = m.M
	if B == 0 {
		aU = 0
		lc = aU
		ld = 1083
		le = aU
		lf = aU
		lg = aU
		lh = aU
		li = au
		lj = aU
		goto aG
	}
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto bk
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
bk:
	jF = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < jF {
		goto bl
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = jG
	if jG != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
bl:
	pR = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(pR)+uint32(_consts[94])))
	pS = *(*int32)(unsafe.Add(a, uint32(o)+4))
	jI = *(*int32)(unsafe.Add(a, uint32(pS)+72))
	if jI == 0 {
		goto dg
	}
	pT = m.T0[jI].(func(*base.Module, int32, int32) int32)(m, o, jH)
	a = m.M
	aV = pT
dh:
	if aV != 0 {
		goto di
	}
	eo = 0
	aA = c
	aB = b
	aC = d
	aD = h
	aE = q
	aF = 1112
	aG = eo
	aH = eo
	aI = eo
	aJ = eo
	aK = B
	aL = n
	aM = f
	goto e
dg:
	pU = m.Env.PyObject_GetAttr(m, o, jH)
	a = m.M
	aV = pU
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = B
	jJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jJ
	pV = m.G1
	pW = *(*int32)(unsafe.Add(a, uint32(pV)+uint32(_consts[95])))
	C = Fn3796(m, pW, b+180, -2147483647)
	a = m.M
	if C == 0 {
		jK = 0
		aA = c
		aB = b
		aC = d
		aD = h
		aE = q
		aF = 1113
		aG = jJ
		aH = jK
		aI = jK
		aJ = aV
		aK = B
		aL = n
		aM = f
		goto e
	}
	jL = *(*int32)(unsafe.Add(a, uint32(C)+4))
	pX = m.G11
	if jL == pX {
		goto dj
	}
	pY = m.G13
	if jL != pY {
		goto dk
	}
dj:
	jM = *(*int32)(unsafe.Add(a, uint32(C)))
	if jM <= 1073741823 {
		goto dl
	}
	i = C
	et = 0
	b1 = 0
S:
	gs = 0
	u = gs
	v = gs
	w = gs
	g = aV
	N = et
T:
	if b1 != 0 {
		goto dm
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	p2 = m.G11
	jT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if p1 != p2 {
		goto dn
	}
	if jT <= N {
		goto o
	}
	p3 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gt = *(*int32)(unsafe.Add(a, uint32(p3+N<<2)))
	jU = *(*int32)(unsafe.Add(a, uint32(gt)))
	if jU < 1073741824 {
		jW = jU
		gv = gt
		goto bm
	}
	gw = gt
bn:
	k = gw
	eu = N + 1
do:
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	p7 = m.G13
	if j2 == p7 {
		goto dp
	}
	p8 = m.G11
	if j2 != p8 {
		goto dq
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j3 != 3 {
		b2 = j3
		goto bo
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ev = *(*int32)(unsafe.Add(a, uint32(j4)))
	j5 = *(*int32)(unsafe.Add(a, uint32(ev)))
	if 1073741823 < j5 {
		gx = j4
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(ev))) = j5 + 1
	p9 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	gx = p9
dr:
	ew = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	j6 = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 1073741823 < j6 {
		j7 = gx
		goto ds
	}
	*(*int32)(unsafe.Add(a, uint32(ew))) = j6 + 1
	qa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	j7 = qa
ds:
	gy = *(*int32)(unsafe.Add(a, uint32(j7)+8))
	j8 = *(*int32)(unsafe.Add(a, uint32(gy)))
	if j8 <= 1073741823 {
		kg = j8
		kh = ew
		gB = gy
		ki = ev
		goto bp
	}
	b3 = ew
	b4 = gy
	b5 = ev
bq:
	kj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kj {
		p = b3
		t = b4
		x = b5
		goto p
	}
	kk = kj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = kk
	if kk == 0 {
		kr = b3
		ks = k
		kt = b4
		ku = b5
		goto br
	}
	p = b3
	t = b4
	x = b5
p:
	if w == 0 {
		goto U
	}
	kv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kv {
		goto U
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kw
	if kw != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
U:
	if v == 0 {
		goto V
	}
	kx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kx {
		goto V
	}
	ky = kx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ky
	if ky != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	if u == 0 {
		goto W
	}
	kz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < kz {
		goto W
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = kA
	if kA != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	ad = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if ad != 0 {
		goto dt
	}
	dM = c
	dN = b
	dO = d
	dP = g
	dQ = h
	dR = q
	dS = 1114
	dT = t
	dU = p
	dV = x
	dW = B
	dX = n
	dY = f
	dZ = i
	goto ab
bs:
	if 1073741823 < gr {
		i = eq
		et = er
		b1 = es
		goto S
	}
	jS = gr + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = jS
	if jS != 0 {
		i = eq
		et = er
		b1 = es
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	i = eq
	et = er
	b1 = es
	goto S
dk:
	jP = 1113
	jQ = 0
	ep = m.Env.PyObject_GetIter(m, C)
	a = m.M
	if ep != 0 {
		goto du
	}
	mZ = c
	m0 = d
	m1 = aV
	m2 = C
	m3 = jP
	m4 = jQ
	m5 = B
	goto aj
dl:
	jN = jM + 1
	*(*int32)(unsafe.Add(a, uint32(C))) = jN
	jO = 0
	gr = jN
	eq = C
	er = jO
	es = jO
	goto bs
du:
	pZ = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	jR = *(*int32)(unsafe.Add(a, uint32(pZ)+112))
	if jR == 0 {
		gq = 0
		b7 = aV
		b8 = C
		b9 = jP
		ca = gq
		cb = gq
		cc = jQ
		cd = ep
		ce = gq
		goto f
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(C)))
	gr = p0
	eq = ep
	er = -1
	es = jR
	goto bs
o:
	jZ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < jZ {
		goto bt
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = j0
	if j0 != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bt:
	j1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j1 {
		goto dv
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j1 + 1
dv:
	d0 = c
	bM = b
	d1 = d
	d2 = h
	d3 = g
	d4 = u
	d5 = v
	d6 = w
	d7 = g
	d8 = B
	d9 = n
	ea = f
	goto bN
dm:
	jX = m.T0[b1].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if jX != 0 {
		k = jX
		eu = N
		goto do
	}
	jY = m.Env.PyErr_Occurred(m)
	a = m.M
	if jY == 0 {
		goto o
	}
	p4 = m.G15
	p5 = *(*int32)(unsafe.Add(a, uint32(p4)))
	p6 = Fn3845(m, jY, p5)
	a = m.M
	if p6 != 0 {
		goto dw
	}
	dM = c
	dN = b
	dO = d
	dP = g
	dQ = h
	dR = q
	dS = 1113
	dT = u
	dU = v
	dV = w
	dW = B
	dX = n
	dY = f
	dZ = i
	goto ab
bm:
	*(*int32)(unsafe.Add(a, uint32(gv))) = jW + 1
	gw = gv
	goto bn
dn:
	if jT <= N {
		goto o
	}
	gu = *(*int32)(unsafe.Add(a, uint32(i+16+N<<2)))
	jV = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < jV {
		gw = gu
		goto bn
	}
	jW = jV
	gv = gu
	goto bm
dw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
br:
	m.Env.X_Py_Dealloc(m, ks)
	a = m.M
	p = kr
	t = kt
	x = ku
	goto p
dx:
	kl = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < kl {
		goto bu
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = km
	if km != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
bu:
	qi = m.G1
	qj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ez = *(*int32)(unsafe.Add(a, uint32(qj)+112))
	aW = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aW != 0 {
		goto dy
	}
	kn = 0
	gD = kn
	gE = qi + 29262
	gF = kn
	goto M
bv:
	b7 = g
	b8 = k
	b9 = 1113
	ca = u
	cb = v
	cc = w
	cd = i
	ce = 0
	goto f
dq:
	z = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if z != 0 {
		goto dx
	}
	goto bv
bp:
	*(*int32)(unsafe.Add(a, uint32(gB))) = kg + 1
	b3 = kh
	b4 = gB
	b5 = ki
	goto bq
dz:
	ex = *(*int32)(unsafe.Add(a, uint32(k)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(ex)))
	if 1073741823 < kd {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(ex))) = kd + 1
dA:
	ey = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ke = *(*int32)(unsafe.Add(a, uint32(ey)))
	if 1073741823 < ke {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = ke + 1
dB:
	gA = *(*int32)(unsafe.Add(a, uint32(k)+24))
	kf = *(*int32)(unsafe.Add(a, uint32(gA)))
	if 1073741824 <= kf {
		b3 = ey
		b4 = gA
		b5 = ex
		goto bq
	}
	kg = kf
	kh = ey
	gB = gA
	ki = ex
	goto bp
bo:
	if b2 < 4 {
		goto dC
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 3
	qb = m.G1
	qc = m.G34
	qd = *(*int32)(unsafe.Add(a, uint32(qc)))
	qe = m.Env.PyErr_Format(m, qd, qb+106534, b+64)
	a = m.M
	goto bv
dp:
	j9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if j9 == 3 {
		goto dz
	}
	b2 = j9
	goto bo
dC:
	gz = 0
	ka = 1113
	if b2 < gz {
		b7 = g
		b8 = k
		b9 = ka
		ca = u
		cb = v
		cc = w
		cd = i
		ce = gz
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	kb = m.G1
	if b2 == 1 {
		goto dD
	}
	kc = 29262
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = kb + kc
	qf = m.G34
	qg = *(*int32)(unsafe.Add(a, uint32(qf)))
	qh = m.Env.PyErr_Format(m, qg, kb+55352, b+80)
	a = m.M
	b7 = g
	b8 = k
	b9 = ka
	ca = u
	cb = v
	cc = w
	cd = i
	ce = gz
	goto f
dD:
	kc = 107070
	goto dE
dy:
	qk = m.G1
	aX = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aX == 0 {
		gD = 0
		gE = qk + 107070
		gF = 1
		goto M
	}
	ql = m.G1
	b6 = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b6 == 0 {
		gD = aX
		gE = ql + 29262
		gF = 2
		goto M
	}
	ko = 0
	qm = m.T0[ez].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	qn = Fn3980(m, qm, 3)
	a = m.M
	if !(ko <= qn) {
		bt = b6
		bu = c
		bv = b
		bw = d
		bx = g
		by = h
		bz = q
		bA = 1113
		bB = u
		bC = v
		bD = w
		bE = B
		bF = n
		bG = f
		bH = aW
		bI = i
		bJ = z
		bK = ko
		bL = aX
		goto C
	}
	kp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kp {
		p = aX
		t = b6
		x = aW
		goto p
	}
	kq = kp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = kq
	if kq != 0 {
		p = aX
		t = b6
		x = aW
		goto p
	}
	kr = aX
	ks = z
	kt = b6
	ku = aW
	goto br
dt:
	kB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kB {
		goto dF
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = kB + 1
dF:
	*(*int32)(unsafe.Add(a, uint32(ad)+16)) = g
	qo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	qp = m.G13
	if qo != qp {
		goto dG
	}
	kC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < kC {
		av = p
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = kC + 1
	av = p
bw:
	aw = m.Env.PyNumber_Add(m, ad, av)
	a = m.M
	if aw != 0 {
		goto dH
	}
	k3 = av
	k4 = g
	k5 = ad
	k6 = 1114
	k7 = t
	k8 = p
	k9 = x
	la = i
	lb = 0
	goto aI
dG:
	kD = m.Env.PySequence_Tuple(m, p)
	a = m.M
	if kD != 0 {
		av = kD
		goto bw
	}
	b7 = g
	b8 = ad
	b9 = 1114
	ca = t
	cb = p
	cc = x
	cd = i
	ce = 0
	goto f
dH:
	kE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < kE {
		goto bx
	}
	kF = kE + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = kF
	if kF != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
bx:
	kG = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < kG {
		goto by
	}
	kH = kG + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = kH
	if kH != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
by:
	qq = m.G1
	qr = m.G5
	qs = m.G16
	if t == qr {
		kV = 0
		kW = qs
		kX = qq + 67162
		goto aL
	}
	qt = *(*int32)(unsafe.Add(a, uint32(t)+4))
	qu = m.G9
	if qt != qu {
		goto dI
	}
	kI = m.Env.PyDict_Copy(m, t)
	a = m.M
	if kI != 0 {
		O = kI
		goto bz
	}
	gC = 0
	eB = gC
	eC = 1114
	eD = gC
	eE = gC
	goto n
bz:
	qw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	kM = *(*int32)(unsafe.Add(a, uint32(qw)+64))
	if kM == 0 {
		goto dJ
	}
	qx = m.G1
	qy = m.Env.Py_EnterRecursiveCall(m, qx+14230)
	a = m.M
	if qy != 0 {
		goto aM
	}
	kN = m.T0[kM].(func(*base.Module, int32, int32, int32) int32)(m, x, aw, O)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if kN != 0 {
		eA = kN
		goto bA
	}
	qz = m.G1
	qA = m.G24
	qB = m.Env.PyErr_Occurred(m)
	a = m.M
	if qB != 0 {
		goto aM
	}
	kV = O
	kW = qA
	kX = qz + 53042
	goto aL
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = t
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = kJ
	qv = m.G9
	kK = Fn3796(m, qv, b+180, -2147483647)
	a = m.M
	if kK != 0 {
		O = kK
		goto bz
	}
	kL = 0
	eB = kL
	eC = 1114
	eD = kL
	eE = kJ
	goto n
bA:
	kP = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < kP {
		goto bB
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = kQ
	if kQ != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
bB:
	kR = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < kR {
		goto bC
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = kS
	if kS != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
bC:
	kT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < kT {
		u = t
		v = p
		w = x
		g = eA
		N = eu
		goto T
	}
	kU = kT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = kU
	if kU != 0 {
		u = t
		v = p
		w = x
		g = eA
		N = eu
		goto T
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	u = t
	v = p
	w = x
	g = eA
	N = eu
	goto T
dJ:
	kO = m.Env.PyObject_Call(m, x, aw, O)
	a = m.M
	if kO != 0 {
		eA = kO
		goto bA
	}
	kY = O
	kZ = 0
	goto aK
ce:
	P = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if P != 0 {
		goto dK
	}
	mn = 0
	gJ = mn
	gK = mn
	gL = r
bD:
	Fn3769(m, P)
	a = m.M
	Fn3769(m, gK)
	a = m.M
	Fn3769(m, gJ)
	a = m.M
	Fn3769(m, gL)
	a = m.M
	T = c
	U = d
	V = j
	W = 1070
	X = 0
	goto b
cf:
	co = 0
	eI = 1070
	if cl < co {
		T = c
		U = d
		V = j
		W = eI
		X = co
		goto b
	}
	qN = m.G5
	if r == qN {
		qO = m.G1
		qP = m.G16
		qQ = *(*int32)(unsafe.Add(a, uint32(qP)))
		m.Env.PyErr_SetString(m, qQ, qO+71181)
		a = m.M
		T = c
		U = d
		V = j
		W = eI
		X = co
		goto b
	}
	qR = m.G34
	mk = *(*int32)(unsafe.Add(a, uint32(qR)))
	if 1 < uint32(cl) {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cl
	ml = m.G1
	if cl == 1 {
		goto dM
	}
	mm = 29262
dN:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ml + mm
	qS = m.Env.PyErr_Format(m, mk, ml+55352, b+32)
	a = m.M
	T = c
	U = d
	V = j
	W = eI
	X = co
	goto b
dL:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	qT = m.G1
	qU = m.Env.PyErr_Format(m, mk, qT+106534, b+48)
	a = m.M
	T = c
	U = d
	V = j
	W = eI
	X = co
	goto b
dM:
	mm = 107070
	goto dN
dO:
	mt = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < mt {
		l = cp
		e = ax
		goto c
	}
	mu = mt + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = mu
	if mu != 0 {
		l = cp
		e = ax
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	l = cp
	e = ax
	goto c
dK:
	mo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < mo {
		goto bE
	}
	mp = mo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = mp
	if mp != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
bE:
	qV = *(*int32)(unsafe.Add(a, uint32(P)+4))
	gI = *(*int32)(unsafe.Add(a, uint32(qV)+112))
	ax = m.T0[gI].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if ax != 0 {
		goto dP
	}
	mq = 0
dQ:
	qW = Fn3981(m)
	a = m.M
	if qW != 0 {
		goto dR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = mq
	mr = m.G1
	if ax != 0 {
		goto dS
	}
	ms = 29262
dT:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = mr + ms
	qX = m.G34
	qY = *(*int32)(unsafe.Add(a, uint32(qX)))
	qZ = m.Env.PyErr_Format(m, qY, mr+55352, b+16)
	a = m.M
dR:
	gJ = 0
	gK = ax
	gL = 0
	goto bD
dU:
	q0 = m.T0[gI].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	q1 = Fn3980(m, q0, 2)
	a = m.M
	if q1 == 0 {
		goto dO
	}
	gJ = cp
	gK = ax
	gL = 0
	goto bD
dP:
	cp = m.T0[gI].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	if cp != 0 {
		goto dU
	}
	mq = 1
	goto dQ
dS:
	ms = 107070
	goto dT
dV:
	mR = 0
	rk = m.Env.PyDict_SetItem(m, n, e, l)
	a = m.M
	if mR <= rk {
		c = e
		d = l
		goto b3
	}
	goto cd
af:
	mI = 1071
	rd = m.G20
	re = *(*int32)(unsafe.Add(a, uint32(rd)))
	R = m.Env.PyObject_RichCompare(m, e, re, int32(2))
	a = m.M
	if R == 0 {
		mS = mI
		goto am
	}
	rf = m.G26
	if R == rf {
		goto bF
	}
	rg = m.G14
	if R == rg {
		goto bF
	}
	rh = m.G5
	if R != rh {
		goto dW
	}
bF:
	ri = m.G26
	gQ = base.B2i32(R == ri)
dX:
	mJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < mJ {
		goto bG
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = mK
	if mK != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
bG:
	mL = 0
	if mL <= gQ {
		goto dY
	}
	mV = mL
	mW = mI
	mX = 0
	goto ak
b9:
	q6 = m.G25
	if mC == q6 {
		rm = *(*float64)(unsafe.Add(a, uint32(e)+8))
		gO = base.F64_eq(rm, float64(500))
		goto ag
	}
	mD = 1071
	Q = m.Env.PyObject_RichCompare(m, e, mB, int32(2))
	a = m.M
	if Q == 0 {
		mS = mD
		goto am
	}
	q7 = m.G26
	if Q == q7 {
		goto bH
	}
	q8 = m.G14
	if Q == q8 {
		goto bH
	}
	q9 = m.G5
	if Q != q9 {
		goto dZ
	}
bH:
	ra = m.G26
	gN = base.B2i32(Q == ra)
d0:
	mE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < mE {
		goto bI
	}
	mF = mE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = mF
	if mF != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
bI:
	mG = 0
	if gN < mG {
		mT = mD
		mU = mG
		goto al
	}
	gO = gN
	goto ag
dZ:
	rb = m.Env.PyObject_IsTrue(m, Q)
	a = m.M
	gN = rb
	goto d0
dW:
	rj = m.Env.PyObject_IsTrue(m, R)
	a = m.M
	gQ = rj
	goto dX
dY:
	mM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < mM {
		goto bJ
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = mN
	if mN != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
bJ:
	if gQ == 0 {
		goto dV
	}
	goto j
	goto j
}
func Fn11578(m *base.Module, l0 int32) int32 {
	a := m.M
	var i1, c, i2, dL, i3, i4, i5, dM, dN, ck, cQ, dO, dP, dQ, dR, dS int32
	var dT, cR, i6, i7, i8, i9, cS, dU, cT, dV, ja, dW, cU, jb, dX, jc int32
	var dY, dZ, d0, d1, d2, d3, d4, cV, A, bm, d5, d6, cW, jd, je, aX int32
	var cl, aC, jf, jg, d7, d8, jh, d9, ea, cX, bn, ji, jj, cY, cm, cZ int32
	var c0, cn, co, c1, c2, cp, c3, jk, jl, eb, ec, cq, jm, cr, ed, ee int32
	var jn, ef, eg, c4, cs, eh, jo, ei, ej, c5, c6, ek, el, em, en, eo int32
	var c7, jp, jq, jr, ep, js, eq, bo, er, es, et, eu, jt, ju, ev, jv int32
	var jw, jx, jy, c8, jz, jA, jB, jC, c9, jD, jE, ew, jF, jG, jH, jI int32
	var ex, jJ, ey, jK, aY, jL, ct, jM, jN, aZ, ez, jO, jP, jQ, eA, eB int32
	var eC, jR, jS, aD, eD, jT, eE, a0, eF, jU, jV, jW, eG, eH, eI, eJ int32
	var bp, jX, jY, jZ, j0, j1, B, cu, eK, eL, eM, bq, eN, a1, eO, j2 int32
	var j3, j4, eP, eQ, a2, eR, j5, j6, j7, eS, eT, a3, eU, j8, j9, ka int32
	var eV, eW, a4, eX, kb, kc, kd, eY, eZ, e0, e1, e2, ke, kf, br, kg int32
	var kh, a5, e3, e4, cv, e5, ki, kj, kk, e6, e7, kl, km, a6, e8, r int32
	var e9, fa, fb, e, bs, fc, fd, f, da, fe, ff, fg, kn, b, cw, fh int32
	var ko, kp, fi, fj, cx, W, db, fk, kq, kr, ks, bt, kt, ku, kv, kw int32
	var X, kx, bu, ky, kz, kA, fl, kB, kC, fm, fn, fo, fp, bv, L, fq int32
	var fr, kD, kE, kF, dc, fs, kG, kH, kI, bw, kJ, kK, kL, kM, Y, kN int32
	var bx, kO, kP, kQ, ft, kR, kS, fu, fv, fw, fx, by, N, fy, fz, kT int32
	var kU, kV, dd, fA, kW, kX, kY, bz, kZ, k0, k1, k2, Z, k3, bA, k4 int32
	var k5, k6, fB, k7, k8, fC, fD, fE, fF, cy, aa, de, fG, k9, la, lb int32
	var bB, lc, ld, le, lf, ab, lg, bC, lh, li, lj, fH, lk, ll, fI, fJ int32
	var fK, fL, df, au, lm, ln, Q, C, fM, fN, lo, lp, lq, fO, fP, lr int32
	var ls, lt, dg, fQ, lu, lv, lw, bD, lx, ly, lz, lA, av, lB, lC, dh int32
	var fR, bE, aE, fS, fT, fU, fV, lD, lE, lF, fW, lG, lH, fX, fY, fZ int32
	var f0, f1, aw, lI, lJ, R, f2, D, f3, f4, lK, lL, lM, f5, f6, lN int32
	var lO, lP, di, f7, lQ, lR, lS, bF, lT, lU, lV, lW, aF, lX, bG, aG int32
	var f8, f9, ga, gb, lY, lZ, l1, gc, l2, l3, gd, ge, gf, gg, dj, ax int32
	var l4, l5, S, E, gh, gi, l6, l7, l8, gj, gk, l9, ma, mb, dk, gl int32
	var mc, md, me, bH, mf, mg, mh, mi, ay, mj, mk, dl, gm, bI, aH, gn int32
	var gp, gq, gr, ml, mm, mn, gs, mo, mp, gt, gu, gv, gw, dm, bJ, mq int32
	var mr, aI, T, gx, gy, ms, mt, mu, gz, gA, mv, mw, mx, dn, gB, my int32
	var mz, mA, bK, mB, mC, mD, mE, aJ, mF, bL, aK, gC, gD, gE, gF, mG int32
	var mH, mI, gG, mJ, mK, gH, gI, gJ, gK, bM, ac, do, gL, mL, mM, mN int32
	var bN, mO, mP, mQ, mR, aL, mS, bO, gM, mT, mU, aM, gN, gO, mV, mW int32
	var mX, gP, mY, mZ, gQ, gR, gS, gT, m0, m1, aN, dp, m2, gU, gV, m3 int32
	var m4, m5, gW, gX, gY, gZ, g0, g1, g2, g3, m6, m7, a7, s, cz, g4 int32
	var g5, g6, cA, g, a8, g7, g8, g9, h, dq, dr, ha, m8, m9, d, hb int32
	var na, nb, hc, hd, O, he, hf, ds, hg, nc, nd, ne, dt, hh, nf, ng int32
	var nh, bP, ni, nj, nk, nl, ad, nm, bQ, nn, no, np, hi, nq, nr, hj int32
	var hk, hl, hm, cB, P, hn, ho, ns, nt, nu, du, hp, nv, nw, nx, bR int32
	var ny, nz, nA, nB, ae, nC, bS, nD, nE, nF, hq, nG, nH, hr, hs, ht int32
	var hu, cC, af, dv, hv, nI, nJ, nK, bT, nL, nM, nN, nO, aO, nP, bU int32
	var hw, nQ, nR, aP, hx, hy, nS, nT, nU, hz, nV, nW, hA, hB, hC, hD int32
	var ag, hE, dw, hF, hG, nX, nY, nZ, bV, n0, n1, n2, n3, U, n4, n5 int32
	var dx, hH, bW, n6, n7, n8, hI, n9, oa, hJ, hK, hL, hM, dy, ah, dz int32
	var hN, ob, oc, od, bX, oe, of, og, oh, ai, oi, bY, oj, ok, ol, hO int32
	var om, on, hP, hQ, hR, hS, aj, hT, dA, hU, hV, oo, op, oq, bZ, or int32
	var os, ot, ou, ak, ov, b0, ow, ox, oy, hW, oz, oA, hX, hY, hZ, h0 int32
	var h1, oB, oC, aQ, oD, h2, h3, oE, oF, oG, h4, h5, h6, h7, h8, h9 int32
	var ia, ib, ic, a9, id, ie, oH, oI, oJ, dB, ig, ih, cD, cE, cF, ii int32
	var cG, ij, F, G, H, I, J, K, ik, cH, il, im, in, dC, dD, dE int32
	var b1, b2, b3, b4, b5, io, az, aA, aB, ba, bb, bc, bd, ip, al, dF int32
	var t, u, v, w, x, y, z, iq, ir, is, k, l, n, o, p, q int32
	var dG, b6, b7, b8, b9, ca, cb, cc, cd, cI, it, iu, iv, iw, ix, iy int32
	var iz, iA, am, V, an, ao, ap, aq, ar, as, at, iB, iC, be, bf, bg int32
	var bh, bi, bj, bk, bl, iD, iE, ce, cf, cg, ch, aR, ci, cj, iF, iG int32
	var cJ, cK, cL, cM, cN, cO, iH, iI, aS, aT, aU, aV, aW, iJ, iK, iL int32
	var iM, iN, iO, iP, iQ, iR, oK, oL, oM, dH, dI, iS, iT, iU, iV, i int32
	var j, oN, iW, oO, oP, dJ, iX, cP, oQ, iY, iZ, oR, oS, oT, oU, oV int32
	var oW, i0, dK int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ja, kx, kN, k3, lg, lB, lX, mj, mF, mS, m2, nm, nC, nP, n4, oi
	_, _ = ov, oD
	i1 = m.G0
	c = i1 - 256
	m.G0 = c
	i2 = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(i2)+uint32(_consts[96])))
	if dL == 0 {
		goto aV
	}
	if dL != l0 {
		goto aW
	}
	dK = 0
P:
	m.G0 = c + 256
	return dK
aV:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < dM {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = dM + 1
aX:
	dN = m.G1
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[96]))) = l0
	ck = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[97]))) = ck
	cQ = 0
	if ck != 0 {
		goto aY
	}
	i = cQ
	j = 1
a:
	oN = m.G1
	iW = *(*int32)(unsafe.Add(a, uint32(oN)+uint32(_consts[96])))
	if iW == 0 {
		goto aZ
	}
	oO = m.G1
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[97])))
	if i^1|base.B2i32(oP == 0) != 0 {
		cP = iW
		goto a0
	}
	dJ = m.G1
	Fn11592(m, dJ+80240, j, dJ+3087)
	a = m.M
	iX = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[96])))
	if iX == 0 {
		goto f
	}
	cP = iX
a0:
	oQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[96]))) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < iY {
		goto f
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = iZ
	if iZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
f:
	oV = m.G1
	oW = *(*int32)(unsafe.Add(a, uint32(oV)+uint32(_consts[96])))
	if oW != 0 {
		goto a1
	}
	i0 = -1
a2:
	dK = i0
	goto P
aW:
	i3 = m.G1
	i4 = m.G6
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	m.Env.PyErr_SetString(m, i5, i3+106049)
	a = m.M
	dK = -1
	goto P
aY:
	dO = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < dO {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(ck))) = dO + 1
a3:
	dP = m.G1
	dQ = m.Env.PyImport_AddModuleRef(m, dP+21121)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[98]))) = dQ
	if dQ == 0 {
		i = cQ
		j = 1
		goto a
	}
	dR = m.G1
	dS = m.Env.PyImport_AddModuleRef(m, dR+68504)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[99]))) = dS
	if dS == 0 {
		i = cQ
		j = 1
		goto a
	}
	dT = 0
	cR = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[96])))
	i7 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[98])))
	i8 = m.Env.PyObject_SetAttrString(m, i6, cR+88218, i7)
	a = m.M
	if !(dT <= i8) {
		i = dT
		j = 1
		goto a
	}
	i9 = m.G7
	cS = *(*int32)(unsafe.Add(a, uint32(i9)))
	if cS&-65536 == 51314688 {
		goto a4
	}
	dU = 16
	*(*int32)(unsafe.Add(a, uint32(c+32))) = int32(uint32(cS) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+36))) = int32(uint32(cS)>>(uint(dU)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 64424509443
	cT = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cT + 80245
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cT + 57751
	dV = c + 48
	ja = m.Env.PyOS_snprintf(m, dV, int32(200), cT+79204, c+dU)
	a = m.M
	dW = 1
	cU = 0
	jb = m.Env.PyErr_WarnEx(m, cU, dV, dW)
	a = m.M
	if jb < cU {
		i = cU
		j = dW
		goto a
	}
a4:
	dX = 0
	jc = m.G1
	dY = m.Env.PyTuple_New(m, dX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[100]))) = dY
	if dY == 0 {
		i = dX
		j = 1
		goto a
	}
	dZ = 0
	d0 = m.G1
	d1 = m.Env.PyBytes_FromStringAndSize(m, d0+107070, dZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[101]))) = d1
	if d1 == 0 {
		i = dZ
		j = 1
		goto a
	}
	d2 = 0
	d3 = m.G1
	d4 = m.Env.PyUnicode_FromStringAndSize(m, d3+107070, d2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[102]))) = d4
	if d4 == 0 {
		i = d2
		j = 1
		goto a
	}
	cV = 0
	A = m.Env.PyBytes_FromStringAndSize(m, cV, int32(1066))
	a = m.M
	if A == cV {
		i = cV
		j = 1
		goto a
	}
	bm = A + 16
	d5 = 0
	d6 = d5
	cW = d5
a5:
	jd = m.G1
	je = int32(*(*uint8)(unsafe.Add(a, uint32(jd+639552+cW))))
	aX = d6
	cl = je | 65280
	aC = cW + 1
a6:
	if cl&1 == 0 {
		goto a7
	}
	jf = m.G1
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(jf+639552+aC))))
	*(*uint8)(unsafe.Add(a, uint32(bm+aX))) = uint8(jg)
	d7 = 1
	cn = aX + d7
	co = aC + d7
a8:
	if 1066 <= uint32(cn) {
		goto a9
	}
	if cl&512 == 0 {
		d6 = cn
		cW = co
		goto a5
	}
	aX = cn
	cl = int32(uint32(cl) >> 1)
	aC = co
	goto a6
a9:
	if co != 748 {
		goto ba
	}
	c1 = 0
	c2 = c1
	cp = c1
	c3 = c1
bb:
	jk = m.G1
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(jk+639152+cp))))
	eb = jl & 127
	ec = 0
	cq = m.Env.PyUnicode_DecodeUTF8(m, bm+c2, eb, ec)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cq
	if cq == ec {
		cr = cq
		goto Q
	}
	if uint32(c3) < 11 {
		cr = cq
		goto Q
	}
	m.Env.PyUnicode_InternInPlace(m, c+48)
	a = m.M
	jm = *(*int32)(unsafe.Add(a, uint32(c)+48))
	cr = jm
Q:
	if cr != 0 {
		goto bc
	}
	ed = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ed {
		goto q
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ee
	if ee != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	i = 0
	j = 1
	goto a
a7:
	d8 = aC + 2
	jh = m.G1
	d9 = jh + 639552 + aC
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d9))))
	cX = ea & 255
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d9+1))))
	if ea <= -1 {
		goto bd
	}
	cY = d8
	cm = bn
	cZ = cX
R:
	c0 = cm + 3
	if c0 == 0 {
		goto be
	}
	base.MemoryCopy(m, bm+aX, bm+(aX-(cZ+cm))+-3, c0)
be:
	cn = c0 + aX
	co = cY
	goto a8
bd:
	if !(base.I32_extend8_s(bn) < 0) {
		cY = d8
		cm = bn & 31
		cZ = bn<<2&384 + cX
		goto R
	}
	ji = m.G1
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji+639552+aC+2))))
	cY = aC + 3
	cm = jj
	cZ = bn<<7&16256 + cX
	goto R
S:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = iU
	j = iV
	goto a
ba:
	oK = m.G1
	oL = m.G6
	oM = *(*int32)(unsafe.Add(a, uint32(oL)))
	m.Env.PyErr_SetString(m, oM, oK+77708)
	a = m.M
	dH = 0
	dI = 1
	iS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < iS {
		i = dH
		j = dI
		goto a
	}
	iT = iS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = iT
	if iT != 0 {
		i = dH
		j = dI
		goto a
	}
	iU = dH
	iV = dI
	goto S
bf:
	c4 = ef
	cs = -52
bg:
	eh = m.G1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(eh+639488+cs+52))))
	ei = jo & 15
	ej = m.Env.PyBytes_FromStringAndSize(m, bm+c4, ei)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(eh+1023412+cs+528))) = ej
	if ej != 0 {
		goto bh
	}
	c5 = 0
	c6 = 1
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ek {
		i = c5
		j = c6
		goto a
	}
	el = ek + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = el
	if el == 0 {
		iU = c5
		iV = c6
		goto S
	}
	i = c5
	j = c6
	goto a
bc:
	jn = m.G1
	*(*int32)(unsafe.Add(a, uint32(jn+1023412+cp+148))) = cr
	ef = c2 + eb
	eg = c3 + 1
	if eg != 82 {
		c2 = ef
		cp = cp + 4
		c3 = eg
		goto bb
	}
	goto bf
bi:
	en = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < en {
		goto T
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = eo
	if eo != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
T:
	c7 = 148
bj:
	jp = m.G1
	jq = *(*int32)(unsafe.Add(a, uint32(jp+1023412+c7)))
	jr = m.Env.PyObject_Hash(m, jq)
	a = m.M
	if jr == -1 {
		goto q
	}
	ep = c7 + 4
	if ep != 528 {
		c7 = ep
		goto bj
	}
	js = m.G8
	*(*int32)(unsafe.Add(a, uint32(c))) = js
	eq = 1
	bo = m.Env.PyTuple_Pack(m, eq, c)
	a = m.M
	if bo == 0 {
		goto bk
	}
	er = m.G1
	es = Fn11579(m, 0, er+891024, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[103]))) = es
	et = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < et {
		ev = es
		goto bl
	}
	eu = et + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = eu
	if eu != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	jt = m.G1
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+uint32(_consts[103])))
	ev = ju
bl:
	if ev != 0 {
		goto U
	}
bk:
	jv = m.Env.PyErr_Occurred(m)
	a = m.M
	if jv == 0 {
		goto U
	}
	i = 1
	j = eq
	goto a
bh:
	em = cs + 4
	if em != 0 {
		c4 = c4 + ei
		cs = em
		goto bg
	}
	goto bi
U:
	jw = m.Env.PyErr_Occurred(m)
	a = m.M
	if jw != 0 {
		goto h
	}
	jx = m.G1
	jy = *(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[104])))
	if jy == 0 {
		goto bn
	}
	c8 = m.G1
	jz = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[96])))
	jA = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[105])))
	jB = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[106])))
	jC = m.Env.PyObject_SetAttr(m, jz, jA, jB)
	a = m.M
	if jC < 0 {
		goto h
	}
bn:
	c9 = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if c9 == 0 {
		goto h
	}
	jD = m.G1
	jE = m.Env.PyDict_GetItemString(m, c9, jD+80245)
	a = m.M
	if jE != 0 {
		goto bo
	}
	ew = m.G1
	jF = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[96])))
	jG = m.Env.PyDict_SetItemString(m, c9, ew+80245, jF)
	a = m.M
	if jG < 0 {
		goto h
	}
bo:
	jH = Fn11580(m)
	a = m.M
	if jH < 0 {
		goto h
	}
	jI = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jI
	ex = 1
	jJ = m.G1
	ey = m.Env.PyTuple_FromArray(m, c+48, ex)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[107]))) = ey
	if ey != 0 {
		goto bp
	}
	i = 1
	j = ex
	goto a
h:
	iR = 1
	i = iR
	j = iR
	goto a
bp:
	jK = Fn11581(m)
	a = m.M
	if jK < 0 {
		goto h
	}
	aY = 1
	jL = Fn11582(m)
	a = m.M
	if !(0 <= jL) {
		i = aY
		j = 1
		goto a
	}
	ct = 0
	jM = m.G1
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[108])))
	aZ = Fn11583(m, jN, ct, ct)
	a = m.M
	if aZ == 0 {
		i = aY
		j = 3
		goto a
	}
	ez = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[97])))
	jP = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[108])))
	jQ = m.Env.PyDict_SetItem(m, jO, jP, aZ)
	a = m.M
	if 0 <= jQ {
		goto bq
	}
	cb = 3
	cc = aZ
	cd = ct
m:
	cI = 0
	it = cb
	iu = cc
	iv = cI
	iw = cI
	ix = cd
	iy = cI
	iz = cI
br:
	iA = 0
	am = it
	V = iu
	an = iv
	ao = iA
	ap = iw
	aq = ix
	ar = iA
	as = iy
	at = iz
i:
	iB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < iB {
		goto V
	}
	iC = iB + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = iC
	if iC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
V:
	if ao == 0 {
		ce = am
		cf = an
		cg = ap
		ch = aq
		aR = ar
		ci = as
		cj = at
		goto r
	}
	be = am
	bf = an
	bg = ao
	bh = ap
	bi = aq
	bj = ar
	bk = as
	bl = at
s:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	iE = iD + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = iE
	if iE != 0 {
		ce = be
		cf = bf
		cg = bh
		ch = bi
		aR = bj
		ci = bk
		cj = bl
		goto r
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	ce = be
	cf = bf
	cg = bh
	ch = bi
	aR = bj
	ci = bk
	cj = bl
r:
	if aR == 0 {
		goto t
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < iF {
		goto t
	}
	iG = iF + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = iG
	if iG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
t:
	if cg == 0 {
		aS = ce
		aT = cf
		aU = ch
		aV = ci
		aW = cj
		goto u
	}
	cJ = ce
	cK = cf
	cL = cg
	cM = ch
	cN = ci
	cO = cj
bs:
	iH = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < iH {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	iI = iH + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = iI
	if iI != 0 {
		aS = cJ
		aT = cK
		aU = cM
		aV = cN
		aW = cO
		goto u
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	aS = cJ
	aT = cK
	aU = cM
	aV = cN
	aW = cO
u:
	if aV == 0 {
		goto v
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < iJ {
		goto v
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = iK
	if iK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
v:
	if aW == 0 {
		goto w
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < iL {
		goto w
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = iM
	if iM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
w:
	if aT == 0 {
		goto x
	}
	iN = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < iN {
		goto x
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = iO
	if iO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
x:
	if aU == 0 {
		i = aY
		j = aS
		goto a
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < iP {
		i = aY
		j = aS
		goto a
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = iQ
	if iQ != 0 {
		i = aY
		j = aS
		goto a
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	i = aY
	j = aS
	goto a
bq:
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
	eC = m.G1
	jR = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jR
	jS = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[110])))
	aD = Fn11583(m, jS, c+48, 1)
	a = m.M
	if aD == 0 {
		i = 1
		j = 4
		goto a
	}
	eD = 4
	jT = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[109])))
	a0 = Fn11584(m, aD, eE)
	a = m.M
	if a0 == 0 {
		cb = eD
		cc = aD
		cd = ct
		goto m
	}
	eF = 0
	jU = m.G1
	jV = *(*int32)(unsafe.Add(a, uint32(jU)+uint32(_consts[97])))
	jW = m.Env.PyDict_SetItem(m, jV, eE, a0)
	a = m.M
	if jW < eF {
		b6 = eD
		b7 = aD
		b8 = a0
		b9 = eF
		goto k
	}
	eG = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < eG {
		goto X
	}
	eH = eG + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = eH
	if eH != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
X:
	eI = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < eI {
		goto Y
	}
	eJ = eI + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = eJ
	if eJ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
Y:
	bp = m.G1
	jX = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jX
	jY = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[115])))
	B = Fn11583(m, j1, c+48, 4)
	a = m.M
	if B != 0 {
		goto bt
	}
	i = 1
	j = 5
	goto a
n:
	cb = bq
	cc = B
	cd = 0
	goto m
k:
	ca = 0
	am = b6
	V = b7
	an = ca
	ao = b8
	ap = ca
	aq = b9
	ar = ca
	as = ca
	at = ca
	goto i
bt:
	cu = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[114])))
	eL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[113])))
	eM = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[112])))
	bq = 5
	eN = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[111])))
	a1 = Fn11584(m, B, eN)
	a = m.M
	if a1 == 0 {
		goto n
	}
	eO = 0
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[97])))
	j4 = m.Env.PyDict_SetItem(m, j3, eN, a1)
	a = m.M
	if j4 < eO {
		b6 = bq
		b7 = B
		b8 = a1
		b9 = eO
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < eP {
		goto Z
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = eQ
	if eQ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
Z:
	a2 = Fn11584(m, B, eM)
	a = m.M
	if a2 == 0 {
		goto n
	}
	eR = 0
	j5 = m.G1
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+uint32(_consts[97])))
	j7 = m.Env.PyDict_SetItem(m, j6, eM, a2)
	a = m.M
	if j7 < eR {
		b6 = bq
		b7 = B
		b8 = a2
		b9 = eR
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < eS {
		goto aa
	}
	eT = eS + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = eT
	if eT != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
aa:
	a3 = Fn11584(m, B, eL)
	a = m.M
	if a3 == 0 {
		goto n
	}
	eU = 0
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[97])))
	ka = m.Env.PyDict_SetItem(m, j9, eL, a3)
	a = m.M
	if ka < eU {
		b6 = bq
		b7 = B
		b8 = a3
		b9 = eU
		goto k
	}
	eV = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < eV {
		goto ab
	}
	eW = eV + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = eW
	if eW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
ab:
	a4 = Fn11584(m, B, eK)
	a = m.M
	if a4 == 0 {
		goto n
	}
	eX = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[97])))
	kd = m.Env.PyDict_SetItem(m, kc, eK, a4)
	a = m.M
	if kd < eX {
		b6 = bq
		b7 = B
		b8 = a4
		b9 = eX
		goto k
	}
	eY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < eY {
		goto ac
	}
	eZ = eY + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = eZ
	if eZ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ac:
	e0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < e0 {
		goto ad
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = e1
	if e1 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ad:
	e2 = 12
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+uint32(_consts[113])))
	br = Fn11585(m, kf)
	a = m.M
	if br == 0 {
		i = 1
		j = e2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	kg = m.G1
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = kh
	a5 = Fn11586(m, br, c+52, -2147483647)
	a = m.M
	e3 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < e3 {
		goto ae
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = e4
	if e4 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
ae:
	if a5 == 0 {
		i = 1
		j = e2
		goto a
	}
	cv = 0
	e5 = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[97])))
	kj = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[116])))
	kk = m.Env.PyDict_SetItem(m, ki, kj, a5)
	a = m.M
	if !(cv <= kk) {
		cb = 12
		cc = a5
		cd = cv
		goto m
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < e6 {
		goto af
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = e7
	if e7 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
af:
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[112])))
	a6 = Fn11585(m, km)
	a = m.M
	if a6 == 0 {
		i = 1
		j = 15
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a6
	e8 = 15
	r = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if r == 0 {
		cb = e8
		cc = a6
		cd = cv
		goto m
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < e9 {
		goto ag
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = fa
	if fa != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ag:
	fb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fb {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = fb + 1
bu:
	e = Fn11587(m, r)
	a = m.M
	if e == 0 {
		bs = 0
		am = e8
		V = r
		an = bs
		ao = bs
		ap = bs
		aq = cv
		ar = r
		as = bs
		at = bs
		goto i
	}
	fc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fc {
		goto ah
	}
	fd = fc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fd
	if fd != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	f = Fn11588(m, e)
	a = m.M
	if f != 0 {
		goto bv
	}
	da = 0
	F = 15
	G = e
	H = da
	I = r
	J = da
	K = da
d:
	ik = 0
	be = F
	bf = ik
	bg = G
	bh = H
	bi = ik
	bj = I
	bk = J
	bl = K
	goto s
b:
	dG = 0
	am = k
	V = l
	an = dG
	ao = n
	ap = o
	aq = p
	ar = q
	as = dG
	at = dG
	goto i
ai:
	k = 15
	l = f
	n = e
	o = b
	p = ir
	q = is
	goto b
c:
	iq = 0
	am = t
	V = u
	an = v
	ao = w
	ap = x
	aq = y
	ar = iq
	as = iq
	at = z
	goto i
e:
	dF = 0
	t = al
	u = f
	v = dF
	w = e
	x = b
	y = dF
	z = dF
	goto c
j:
	ip = 0
	am = ba
	V = f
	an = bb
	ao = e
	ap = b
	aq = bc
	ar = ip
	as = bd
	at = ip
	goto i
g:
	ba = az
	bb = 0
	bc = aA
	bd = aB
	goto j
l:
	io = 0
	t = b1
	u = b2
	v = io
	w = b3
	x = b4
	y = b5
	z = io
	goto c
y:
	t = dC
	u = f
	v = 0
	w = e
	x = b
	y = dD
	z = dE
	goto c
aj:
	t = il
	u = f
	v = im
	w = e
	x = b
	y = in
	z = 0
	goto c
o:
	ba = bJ
	bb = cH
	bc = T
	bd = aI
	goto j
bv:
	fe = 0
	ff = m.G1
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[117])))
	kn = *(*int32)(unsafe.Add(a, uint32(ff)+uint32(_consts[118])))
	b = Fn11589(m, f, e, fg, fg, kn, fe)
	a = m.M
	if b == 0 {
		cw = 0
		am = 15
		V = f
		an = cw
		ao = e
		ap = cw
		aq = fe
		ar = r
		as = cw
		at = cw
		goto i
	}
	if e == r {
		goto bw
	}
	fh = 0
	ko = m.G1
	kp = m.Env.PyDict_SetItemString(m, b, ko+88550, r)
	a = m.M
	if kp < fh {
		ir = fh
		is = r
		goto ai
	}
bw:
	fi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < fi {
		goto ak
	}
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	if fj != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ak:
	cx = 16
	W = m.Env.PyDict_New(m)
	a = m.M
	if W == 0 {
		al = cx
		goto e
	}
	db = 0
	fk = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[119])))
	kr = *(*int32)(unsafe.Add(a, uint32(fk)+uint32(_consts[120])))
	ks = m.Env.PyDict_SetItem(m, W, kq, kr)
	a = m.M
	if ks < db {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	bt = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[121])))
	ku = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[118])))
	kv = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
	kw = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[122])))
	X = Fn11590(m, bt+890784, kt, ku, kv, kw)
	a = m.M
	if X == 0 {
		k = cx
		l = f
		n = e
		o = b
		p = db
		q = W
		goto b
	}
	kx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = W
	bu = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bu {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu + 1
	if bu == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bu
	if bu != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	ky = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kz = m.G9
	kA = m.G1
	fl = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[123])))
	if ky != kz {
		goto bx
	}
	kB = m.Env.PyDict_SetItem(m, b, fl, X)
	a = m.M
	fm = kB
by:
	fn = 0
	if fm < fn {
		az = cx
		aA = fn
		aB = X
		goto g
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < fo {
		goto al
	}
	fp = fo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = fp
	if fp != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
al:
	bv = 18
	L = m.Env.PyDict_New(m)
	a = m.M
	if L == 0 {
		al = bv
		goto e
	}
	fq = 0
	fr = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[124])))
	kE = *(*int32)(unsafe.Add(a, uint32(fr)+uint32(_consts[125])))
	kF = m.Env.PyDict_SetItem(m, L, kD, kE)
	a = m.M
	if kF < fq {
		az = bv
		aA = fq
		aB = L
		goto g
	}
	dc = 0
	fs = m.G1
	kG = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[119])))
	kH = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[126])))
	kI = m.Env.PyDict_SetItem(m, L, kG, kH)
	a = m.M
	if kI < dc {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	bw = m.G1
	kJ = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[127])))
	kK = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[118])))
	kL = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[97])))
	kM = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[128])))
	Y = Fn11590(m, bw+890800, kJ, kK, kL, kM)
	a = m.M
	if Y == 0 {
		az = bv
		aA = dc
		aB = L
		goto g
	}
	kN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+76)) = L
	bx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bx {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx + 1
	if bx == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	kO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kP = m.G9
	kQ = m.G1
	ft = *(*int32)(unsafe.Add(a, uint32(kQ)+uint32(_consts[129])))
	if kO != kP {
		goto bz
	}
	kR = m.Env.PyDict_SetItem(m, b, ft, Y)
	a = m.M
	fu = kR
bA:
	fv = 0
	if fu < fv {
		k = bv
		l = f
		n = e
		o = b
		p = fv
		q = Y
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < fw {
		goto am
	}
	fx = fw + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = fx
	if fx != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
am:
	by = 20
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		al = by
		goto e
	}
	fy = 0
	fz = m.G1
	kT = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[130])))
	kU = *(*int32)(unsafe.Add(a, uint32(fz)+uint32(_consts[125])))
	kV = m.Env.PyDict_SetItem(m, N, kT, kU)
	a = m.M
	if kV < fy {
		k = by
		l = f
		n = e
		o = b
		p = fy
		q = N
		goto b
	}
	dd = 0
	fA = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[119])))
	kX = *(*int32)(unsafe.Add(a, uint32(fA)+uint32(_consts[125])))
	kY = m.Env.PyDict_SetItem(m, N, kW, kX)
	a = m.M
	if kY < dd {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	bz = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[131])))
	k0 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[118])))
	k1 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[97])))
	k2 = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[132])))
	Z = Fn11590(m, bz+890816, kZ, k0, k1, k2)
	a = m.M
	if Z == 0 {
		k = by
		l = f
		n = e
		o = b
		p = dd
		q = N
		goto b
	}
	k3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+76)) = N
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA + 1
	if bA == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
B:
	k4 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k5 = m.G9
	k6 = m.G1
	fB = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[133])))
	if k4 != k5 {
		goto bB
	}
	k7 = m.Env.PyDict_SetItem(m, b, fB, Z)
	a = m.M
	fC = k7
bC:
	fD = 0
	if fC < fD {
		az = by
		aA = fD
		aB = Z
		goto g
	}
	fE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < fE {
		goto an
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = fF
	if fF != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
an:
	cy = 22
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		al = cy
		goto e
	}
	de = 0
	fG = m.G1
	k9 = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[119])))
	la = *(*int32)(unsafe.Add(a, uint32(fG)+uint32(_consts[134])))
	lb = m.Env.PyDict_SetItem(m, aa, k9, la)
	a = m.M
	if lb < de {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	bB = m.G1
	lc = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[135])))
	ld = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[118])))
	le = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[97])))
	lf = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[136])))
	ab = Fn11590(m, bB+890832, lc, ld, le, lf)
	a = m.M
	if ab == 0 {
		az = cy
		aA = de
		aB = aa
		goto g
	}
	lg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+76)) = aa
	bC = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bC {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC + 1
	if bC == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bC
	if bC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+4))
	li = m.G9
	lj = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[137])))
	if lh != li {
		goto bD
	}
	lk = m.Env.PyDict_SetItem(m, b, fH, ab)
	a = m.M
	fI = lk
bE:
	fJ = 0
	if fI < fJ {
		k = cy
		l = f
		n = e
		o = b
		p = fJ
		q = ab
		goto b
	}
	fK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < fK {
		goto ao
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = fL
	if fL != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ao:
	df = 0
	au = 24
	lm = m.G1
	ln = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[114])))
	Q = Fn11585(m, ln)
	a = m.M
	if Q == df {
		b1 = au
		b2 = f
		b3 = e
		b4 = b
		b5 = df
		goto l
	}
	C = m.Env.PyDict_New(m)
	a = m.M
	if C == 0 {
		dC = au
		dD = df
		dE = Q
		goto y
	}
	fM = 0
	fN = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[138])))
	lp = *(*int32)(unsafe.Add(a, uint32(fN)+uint32(_consts[125])))
	lq = m.Env.PyDict_SetItem(m, C, lo, lp)
	a = m.M
	if lq < fM {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fM
		z = Q
		goto c
	}
	fO = 0
	fP = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[139])))
	ls = *(*int32)(unsafe.Add(a, uint32(fP)+uint32(_consts[140])))
	lt = m.Env.PyDict_SetItem(m, C, lr, ls)
	a = m.M
	if lt < fO {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = fO
		z = Q
		goto c
	}
	dg = 0
	fQ = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[119])))
	lv = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[141])))
	lw = m.Env.PyDict_SetItem(m, C, lu, lv)
	a = m.M
	if lw < dg {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	bD = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[142])))
	ly = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[118])))
	lz = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[97])))
	lA = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[143])))
	av = Fn11590(m, bD+890848, lx, ly, lz, lA)
	a = m.M
	if av == 0 {
		t = au
		u = f
		v = C
		w = e
		x = b
		y = dg
		z = Q
		goto c
	}
	lB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	lC = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(lC)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(av)+64)) = dh
	fR = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < fR {
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(dh))) = fR + 1
bF:
	*(*int32)(unsafe.Add(a, uint32(av)+76)) = C
	bE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bE {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE + 1
	if bE == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = av
	aE = Fn11586(m, Q, c+52, -2147483647)
	a = m.M
	fS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fS {
		goto ap
	}
	fT = fS + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fT
	if fT != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ap:
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto aq
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
aq:
	if aE == 0 {
		al = au
		goto e
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[144])))
	if lD != lE {
		goto bG
	}
	lG = m.Env.PyDict_SetItem(m, b, fW, aE)
	a = m.M
	fX = lG
bH:
	fY = 0
	if fX < fY {
		k = au
		l = f
		n = e
		o = b
		p = fY
		q = aE
		goto b
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < fZ {
		goto ar
	}
	f0 = fZ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = f0
	if f0 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ar:
	f1 = 0
	aw = 29
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[114])))
	R = Fn11585(m, lJ)
	a = m.M
	if R != 0 {
		goto bI
	}
	f2 = 0
	t = aw
	u = f
	v = f1
	w = e
	x = b
	y = f2
	z = f2
	goto c
bx:
	kC = m.Env.PyObject_SetItem(m, b, fl, X)
	a = m.M
	fm = kC
	goto by
bz:
	kS = m.Env.PyObject_SetItem(m, b, ft, Y)
	a = m.M
	fu = kS
	goto bA
bB:
	k8 = m.Env.PyObject_SetItem(m, b, fB, Z)
	a = m.M
	fC = k8
	goto bC
bD:
	ll = m.Env.PyObject_SetItem(m, b, fH, ab)
	a = m.M
	fI = ll
	goto bE
bG:
	lH = m.Env.PyObject_SetItem(m, b, fW, aE)
	a = m.M
	fX = lH
	goto bH
bI:
	D = m.Env.PyDict_New(m)
	a = m.M
	if D == 0 {
		il = aw
		im = f1
		in = R
		goto aj
	}
	f3 = 0
	f4 = m.G1
	lK = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[138])))
	lL = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[125])))
	lM = m.Env.PyDict_SetItem(m, D, lK, lL)
	a = m.M
	if lM < f3 {
		ba = aw
		bb = f3
		bc = R
		bd = D
		goto j
	}
	f5 = 0
	f6 = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[139])))
	lO = *(*int32)(unsafe.Add(a, uint32(f6)+uint32(_consts[116])))
	lP = m.Env.PyDict_SetItem(m, D, lN, lO)
	a = m.M
	if lP < f5 {
		ba = aw
		bb = f5
		bc = R
		bd = D
		goto j
	}
	di = 0
	f7 = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[119])))
	lR = *(*int32)(unsafe.Add(a, uint32(f7)+uint32(_consts[145])))
	lS = m.Env.PyDict_SetItem(m, D, lQ, lR)
	a = m.M
	if lS < di {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	bF = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[142])))
	lU = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[118])))
	lV = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[97])))
	lW = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[146])))
	aF = Fn11590(m, bF+890864, lT, lU, lV, lW)
	a = m.M
	if aF == 0 {
		ba = aw
		bb = di
		bc = R
		bd = D
		goto j
	}
	lX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+76)) = D
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG + 1
	if bG == 1073741823 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aF
	aG = Fn11586(m, R, c+52, -2147483647)
	a = m.M
	f8 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < f8 {
		goto as
	}
	f9 = f8 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = f9
	if f9 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
as:
	ga = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ga {
		goto at
	}
	gb = ga + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = gb
	if gb != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	if aG == 0 {
		al = aw
		goto e
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lZ = m.G9
	l1 = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[144])))
	if lY != lZ {
		goto bJ
	}
	l2 = m.Env.PyDict_SetItem(m, b, gc, aG)
	a = m.M
	gd = l2
bK:
	ge = 0
	if gd < ge {
		k = aw
		l = f
		n = e
		o = b
		p = ge
		q = aG
		goto b
	}
	gf = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < gf {
		goto au
	}
	gg = gf + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = gg
	if gg != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
au:
	dj = 0
	ax = 33
	l4 = m.G1
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)+uint32(_consts[114])))
	S = Fn11585(m, l5)
	a = m.M
	if S == dj {
		b1 = ax
		b2 = f
		b3 = e
		b4 = b
		b5 = dj
		goto l
	}
	E = m.Env.PyDict_New(m)
	a = m.M
	if E == 0 {
		il = ax
		im = S
		in = dj
		goto aj
	}
	gh = 0
	gi = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[138])))
	l7 = *(*int32)(unsafe.Add(a, uint32(gi)+uint32(_consts[125])))
	l8 = m.Env.PyDict_SetItem(m, E, l6, l7)
	a = m.M
	if l8 < gh {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gh
		z = E
		goto c
	}
	gj = 0
	gk = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[139])))
	ma = *(*int32)(unsafe.Add(a, uint32(gk)+uint32(_consts[140])))
	mb = m.Env.PyDict_SetItem(m, E, l9, ma)
	a = m.M
	if mb < gj {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = gj
		z = E
		goto c
	}
	dk = 0
	gl = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[119])))
	md = *(*int32)(unsafe.Add(a, uint32(gl)+uint32(_consts[147])))
	me = m.Env.PyDict_SetItem(m, E, mc, md)
	a = m.M
	if me < dk {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	bH = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[148])))
	mg = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[118])))
	mh = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[97])))
	mi = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[149])))
	ay = Fn11590(m, bH+890880, mf, mg, mh, mi)
	a = m.M
	if ay == 0 {
		t = ax
		u = f
		v = S
		w = e
		x = b
		y = dk
		z = E
		goto c
	}
	mj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ay)
	a = m.M
	mk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(ay)+64)) = dl
	gm = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < gm {
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(dl))) = gm + 1
bL:
	*(*int32)(unsafe.Add(a, uint32(ay)+76)) = E
	bI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bI {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI + 1
	if bI == 1073741823 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bI
	if bI != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ay
	aH = Fn11586(m, S, c+52, -2147483647)
	a = m.M
	gn = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gn {
		goto av
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gp
	if gp != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
av:
	gq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < gq {
		goto aw
	}
	gr = gq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = gr
	if gr != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aw:
	if aH == 0 {
		al = ax
		goto e
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mm = m.G9
	mn = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(mn)+uint32(_consts[150])))
	if ml != mm {
		goto bM
	}
	mo = m.Env.PyDict_SetItem(m, b, gs, aH)
	a = m.M
	gt = mo
bN:
	gu = 0
	if gt < gu {
		k = ax
		l = f
		n = e
		o = b
		p = gu
		q = aH
		goto b
	}
	gv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < gv {
		goto ax
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = gw
	if gw != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ax:
	dm = 0
	bJ = 38
	mq = m.G1
	mr = *(*int32)(unsafe.Add(a, uint32(mq)+uint32(_consts[114])))
	aI = Fn11585(m, mr)
	a = m.M
	if aI == dm {
		b1 = bJ
		b2 = f
		b3 = e
		b4 = b
		b5 = dm
		goto l
	}
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		az = bJ
		aA = dm
		aB = aI
		goto g
	}
	gx = 0
	gy = m.G1
	ms = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[138])))
	mt = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[125])))
	mu = m.Env.PyDict_SetItem(m, T, ms, mt)
	a = m.M
	if mu < gx {
		cH = gx
		goto o
	}
	gz = 0
	gA = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[139])))
	mw = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[116])))
	mx = m.Env.PyDict_SetItem(m, T, mv, mw)
	a = m.M
	if mx < gz {
		cH = gz
		goto o
	}
	dn = 0
	gB = m.G1
	my = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[119])))
	mz = *(*int32)(unsafe.Add(a, uint32(gB)+uint32(_consts[151])))
	mA = m.Env.PyDict_SetItem(m, T, my, mz)
	a = m.M
	if mA < dn {
		cH = dn
		goto o
	}
	bK = m.G1
	mB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[148])))
	mC = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[118])))
	mD = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[97])))
	mE = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[152])))
	aJ = Fn11590(m, bK+890896, mB, mC, mD, mE)
	a = m.M
	if aJ == 0 {
		cH = dn
		goto o
	}
	mF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+76)) = T
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bL {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL + 1
	if bL == 1073741823 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aJ
	aK = Fn11586(m, aI, c+52, -2147483647)
	a = m.M
	gC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < gC {
		goto ay
	}
	gD = gC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = gD
	if gD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	gE = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < gE {
		goto az
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = gF
	if gF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
az:
	if aK == 0 {
		al = bJ
		goto e
	}
	mG = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mH = m.G9
	mI = m.G1
	gG = *(*int32)(unsafe.Add(a, uint32(mI)+uint32(_consts[150])))
	if mG != mH {
		goto bO
	}
	mJ = m.Env.PyDict_SetItem(m, b, gG, aK)
	a = m.M
	gH = mJ
bP:
	gI = 0
	if gH < gI {
		k = bJ
		l = f
		n = e
		o = b
		p = gI
		q = aK
		goto b
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < gJ {
		goto aA
	}
	gK = gJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = gK
	if gK != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aA:
	bM = 44
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		al = bM
		goto e
	}
	do = 0
	gL = m.G1
	mL = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[119])))
	mM = *(*int32)(unsafe.Add(a, uint32(gL)+uint32(_consts[153])))
	mN = m.Env.PyDict_SetItem(m, ac, mL, mM)
	a = m.M
	if mN < do {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	bN = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[154])))
	mP = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[118])))
	mQ = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[97])))
	mR = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[155])))
	aL = Fn11590(m, bN+890912, mO, mP, mQ, mR)
	a = m.M
	if aL == 0 {
		dC = bM
		dD = do
		dE = ac
		goto y
	}
	mS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+76)) = ac
	bO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bO {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO + 1
	if bO == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bO
	if bO != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
H:
	gM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gM
	mT = m.G1
	mU = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aL
	aM = Fn11586(m, mU, c+52, -2147483647)
	a = m.M
	gN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < gN {
		goto aB
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = gO
	if gO != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aB:
	if aM == 0 {
		b1 = bM
		b2 = f
		b3 = e
		b4 = b
		b5 = gM
		goto l
	}
	mV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mW = m.G9
	mX = m.G1
	gP = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[157])))
	if mV != mW {
		goto bQ
	}
	mY = m.Env.PyDict_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mY
bR:
	gR = 0
	if gQ < gR {
		k = bM
		l = f
		n = e
		o = b
		p = gR
		q = aM
		goto b
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < gS {
		goto aC
	}
	gT = gS + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = gT
	if gT != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
aC:
	m0 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+uint32(_consts[117])))
	aN = Fn11591(m, f, m1, e, b)
	a = m.M
	if aN != 0 {
		goto bS
	}
	dp = 0
	t = 15
	u = f
	v = dp
	w = e
	x = b
	y = dp
	z = dp
	goto c
bJ:
	l3 = m.Env.PyObject_SetItem(m, b, gc, aG)
	a = m.M
	gd = l3
	goto bK
bM:
	mp = m.Env.PyObject_SetItem(m, b, gs, aH)
	a = m.M
	gt = mp
	goto bN
bO:
	mK = m.Env.PyObject_SetItem(m, b, gG, aK)
	a = m.M
	gH = mK
	goto bP
bQ:
	mZ = m.Env.PyObject_SetItem(m, b, gP, aM)
	a = m.M
	gQ = mZ
	goto bR
bS:
	m2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	gU = 0
	gV = m.G1
	m3 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[97])))
	m4 = *(*int32)(unsafe.Add(a, uint32(gV)+uint32(_consts[117])))
	m5 = m.Env.PyDict_SetItem(m, m3, m4, aN)
	a = m.M
	if m5 < gU {
		ir = gU
		is = aN
		goto ai
	}
	gW = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < gW {
		goto aD
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = gX
	if gX != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
aD:
	gY = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gY {
		goto aE
	}
	gZ = gY + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gZ
	if gZ != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aE:
	g0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
aF:
	g2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g2 {
		goto aG
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g3
	if g3 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
aG:
	m6 = m.G1
	m7 = *(*int32)(unsafe.Add(a, uint32(m6)+uint32(_consts[112])))
	a7 = Fn11585(m, m7)
	a = m.M
	if a7 == 0 {
		i = 1
		j = 51
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = a7
	s = m.Env.PyTuple_FromArray(m, c+48, int32(1))
	a = m.M
	if s == 0 {
		cz = 0
		F = 51
		G = a7
		H = cz
		I = cz
		J = cz
		K = cz
		goto d
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g4 {
		goto aH
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = g5
	if g5 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
aH:
	g6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g6 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = g6 + 1
bT:
	cA = 51
	g = Fn11587(m, s)
	a = m.M
	if g == 0 {
		a8 = 0
		am = cA
		V = s
		an = a8
		ao = s
		ap = a8
		aq = a8
		ar = a8
		as = a8
		at = a8
		goto i
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < g7 {
		goto aI
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = g8
	if g8 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aI:
	g9 = 0
	h = Fn11588(m, g)
	a = m.M
	if h == 0 {
		dq = 0
		it = cA
		iu = s
		iv = dq
		iw = g
		ix = g9
		iy = dq
		iz = dq
		goto br
	}
	dr = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[158])))
	m8 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[118])))
	m9 = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[159])))
	d = Fn11589(m, h, g, ha, ha, m8, m9)
	a = m.M
	if d == 0 {
		b1 = cA
		b2 = s
		b3 = h
		b4 = g
		b5 = g9
		goto l
	}
	if g == s {
		goto bU
	}
	hb = 0
	na = m.G1
	nb = m.Env.PyDict_SetItemString(m, d, na+88550, s)
	a = m.M
	if nb < hb {
		k = cA
		l = s
		n = h
		o = g
		p = hb
		q = d
		goto b
	}
bU:
	hc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < hc {
		goto aJ
	}
	hd = hc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = hd
	if hd != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aJ:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		he = 0
		F = 56
		G = h
		H = g
		I = d
		J = he
		K = he
		goto d
	}
	hf = 0
	ds = 56
	hg = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[160])))
	nd = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[161])))
	ne = m.Env.PyDict_SetItem(m, O, nc, nd)
	a = m.M
	if ne < hf {
		k = ds
		l = O
		n = h
		o = g
		p = hf
		q = d
		goto b
	}
	dt = 0
	hh = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[119])))
	ng = *(*int32)(unsafe.Add(a, uint32(hh)+uint32(_consts[158])))
	nh = m.Env.PyDict_SetItem(m, O, nf, ng)
	a = m.M
	if nh < dt {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	bP = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[162])))
	nj = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[118])))
	nk = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[97])))
	nl = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[163])))
	ad = Fn11590(m, bP+890928, ni, nj, nk, nl)
	a = m.M
	if ad == 0 {
		k = ds
		l = O
		n = h
		o = g
		p = dt
		q = d
		goto b
	}
	nm = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+76)) = O
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ + 1
	if bQ == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bQ
	if bQ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	nn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	no = m.G9
	np = m.G1
	hi = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[164])))
	if nn != no {
		goto bV
	}
	nq = m.Env.PyDict_SetItem(m, d, hi, ad)
	a = m.M
	hj = nq
bW:
	hk = 0
	if hk <= hj {
		goto bX
	}
	cD = 56
	cE = ad
	cF = hk
J:
	ii = 0
	be = cD
	bf = cE
	bg = h
	bh = g
	bi = ii
	bj = d
	bk = cF
	bl = ii
	goto s
bV:
	nr = m.Env.PyObject_SetItem(m, d, hi, ad)
	a = m.M
	hj = nr
	goto bW
p:
	ij = 0
	F = cG
	G = h
	H = g
	I = d
	J = ij
	K = ij
	goto d
bX:
	hl = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < hl {
		goto aK
	}
	hm = hl + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = hm
	if hm != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
aK:
	cB = 60
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		cG = cB
		goto p
	}
	hn = 0
	ho = m.G1
	ns = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[160])))
	nt = *(*int32)(unsafe.Add(a, uint32(ho)+uint32(_consts[161])))
	nu = m.Env.PyDict_SetItem(m, P, ns, nt)
	a = m.M
	if nu < hn {
		cD = cB
		cE = P
		cF = hn
		goto J
	}
	du = 0
	hp = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[119])))
	nw = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[158])))
	nx = m.Env.PyDict_SetItem(m, P, nv, nw)
	a = m.M
	if nx < du {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	bR = m.G1
	ny = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[165])))
	nz = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[118])))
	nA = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[97])))
	nB = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[166])))
	ae = Fn11590(m, bR+890944, ny, nz, nA, nB)
	a = m.M
	if ae == 0 {
		cD = cB
		cE = P
		cF = du
		goto J
	}
	nC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+76)) = P
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS + 1
	if bS == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
K:
	nD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nE = m.G9
	nF = m.G1
	hq = *(*int32)(unsafe.Add(a, uint32(nF)+uint32(_consts[167])))
	if nD != nE {
		goto bY
	}
	nG = m.Env.PyDict_SetItem(m, d, hq, ae)
	a = m.M
	hr = nG
bZ:
	hs = 0
	if hs <= hr {
		goto b0
	}
	k = 60
	l = ae
	n = h
	o = g
	p = hs
	q = d
	goto b
bY:
	nH = m.Env.PyObject_SetItem(m, d, hq, ae)
	a = m.M
	hr = nH
	goto bZ
b0:
	ht = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ht {
		goto aL
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = hu
	if hu != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
aL:
	cC = 64
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		cG = cC
		goto p
	}
	dv = 0
	hv = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[119])))
	nJ = *(*int32)(unsafe.Add(a, uint32(hv)+uint32(_consts[158])))
	nK = m.Env.PyDict_SetItem(m, af, nI, nJ)
	a = m.M
	if nK < dv {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	bT = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[168])))
	nM = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[118])))
	nN = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[97])))
	nO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[169])))
	aO = Fn11590(m, bT+890960, nL, nM, nN, nO)
	a = m.M
	if aO == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = af
		K = dv
		goto d
	}
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+76)) = af
	bU = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU + 1
	if bU == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
L:
	hw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = hw
	nQ = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	aP = Fn11586(m, nR, c+52, -2147483647)
	a = m.M
	hx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < hx {
		goto aM
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = hy
	if hy != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aM:
	if aP == 0 {
		F = cC
		G = h
		H = g
		I = d
		J = hw
		K = 0
		goto d
	}
	nS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nT = m.G9
	nU = m.G1
	hz = *(*int32)(unsafe.Add(a, uint32(nU)+uint32(_consts[170])))
	if nS != nT {
		goto b1
	}
	nV = m.Env.PyDict_SetItem(m, d, hz, aP)
	a = m.M
	hA = nV
b2:
	hB = 0
	if hB <= hA {
		goto b3
	}
	k = 64
	l = aP
	n = h
	o = g
	p = hB
	q = d
	goto b
b1:
	nW = m.Env.PyObject_SetItem(m, d, hz, aP)
	a = m.M
	hA = nW
	goto b2
b3:
	hC = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < hC {
		goto aN
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = hD
	if hD != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aN:
	ag = m.Env.PyDict_New(m)
	a = m.M
	if ag == 0 {
		hE = 0
		F = 67
		G = h
		H = g
		I = d
		J = hE
		K = hE
		goto d
	}
	dw = 0
	hF = 67
	hG = m.G1
	nX = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[119])))
	nY = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[125])))
	nZ = m.Env.PyDict_SetItem(m, ag, nX, nY)
	a = m.M
	if nZ < dw {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	bV = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[171])))
	n1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[118])))
	n2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[97])))
	n3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[172])))
	U = Fn11590(m, bV+890976, n0, n1, n2, n3)
	a = m.M
	if U == 0 {
		k = hF
		l = ag
		n = h
		o = g
		p = dw
		q = d
		goto b
	}
	n4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	n5 = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(n5)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(U)+64)) = dx
	hH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < hH {
		goto b4
	}
	*(*int32)(unsafe.Add(a, uint32(dx))) = hH + 1
b4:
	*(*int32)(unsafe.Add(a, uint32(U)+76)) = ag
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW + 1
	if bW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
M:
	n6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n7 = m.G9
	n8 = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(n8)+uint32(_consts[173])))
	if n6 != n7 {
		goto b5
	}
	n9 = m.Env.PyDict_SetItem(m, d, hI, U)
	a = m.M
	hJ = n9
b6:
	hK = 0
	if hK <= hJ {
		goto b7
	}
	F = 67
	G = h
	H = g
	I = d
	J = hK
	K = U
	goto d
b5:
	oa = m.Env.PyObject_SetItem(m, d, hI, U)
	a = m.M
	hJ = oa
	goto b6
b7:
	hL = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hL {
		goto aO
	}
	hM = hL + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hM
	if hM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aO:
	dy = 69
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		cG = dy
		goto p
	}
	dz = 0
	hN = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[119])))
	oc = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[174])))
	od = m.Env.PyDict_SetItem(m, ah, ob, oc)
	a = m.M
	if od < dz {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	bX = m.G1
	oe = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[175])))
	of = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[118])))
	og = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[97])))
	oh = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[176])))
	ai = Fn11590(m, bX+890992, oe, of, og, oh)
	a = m.M
	if ai == 0 {
		F = dy
		G = h
		H = g
		I = d
		J = dz
		K = ah
		goto d
	}
	oi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+76)) = ah
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY + 1
	if bY == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bY
	if bY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
N:
	oj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ok = m.G9
	ol = m.G1
	hO = *(*int32)(unsafe.Add(a, uint32(ol)+uint32(_consts[177])))
	if oj != ok {
		goto b8
	}
	om = m.Env.PyDict_SetItem(m, d, hO, ai)
	a = m.M
	hP = om
b9:
	hQ = 0
	if hQ <= hP {
		goto ca
	}
	k = 69
	l = ai
	n = h
	o = g
	p = hQ
	q = d
	goto b
b8:
	on = m.Env.PyObject_SetItem(m, d, hO, ai)
	a = m.M
	hP = on
	goto b9
ca:
	hR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < hR {
		goto aP
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = hS
	if hS != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aP:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		hT = 0
		F = 71
		G = h
		H = g
		I = d
		J = hT
		K = hT
		goto d
	}
	dA = 0
	hU = 71
	hV = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[119])))
	op = *(*int32)(unsafe.Add(a, uint32(hV)+uint32(_consts[126])))
	oq = m.Env.PyDict_SetItem(m, aj, oo, op)
	a = m.M
	if oq < dA {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	bZ = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[178])))
	os = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[118])))
	ot = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[97])))
	ou = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[179])))
	ak = Fn11590(m, bZ+891008, or, os, ot, ou)
	a = m.M
	if ak == 0 {
		k = hU
		l = aj
		n = h
		o = g
		p = dA
		q = d
		goto b
	}
	ov = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+76)) = aj
	b0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0 + 1
	if b0 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
O:
	ow = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ox = m.G9
	oy = m.G1
	hW = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[180])))
	if ow != ox {
		goto cb
	}
	oz = m.Env.PyDict_SetItem(m, d, hW, ak)
	a = m.M
	hX = oz
cc:
	hY = 0
	if hY <= hX {
		goto cd
	}
	F = 71
	G = h
	H = g
	I = d
	J = hY
	K = ak
	goto d
cb:
	oA = m.Env.PyObject_SetItem(m, d, hW, ak)
	a = m.M
	hX = oA
	goto cc
cd:
	hZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < hZ {
		goto aQ
	}
	h0 = hZ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = h0
	if h0 != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
aQ:
	h1 = 51
	oB = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[158])))
	aQ = Fn11591(m, h, oC, g, d)
	a = m.M
	if aQ == 0 {
		cG = h1
		goto p
	}
	oD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	h2 = 0
	h3 = m.G1
	oE = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[97])))
	oF = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[158])))
	oG = m.Env.PyDict_SetItem(m, oE, oF, aQ)
	a = m.M
	if !(h2 <= oG) {
		h4 = 0
		be = h1
		bf = h4
		bg = h
		bh = g
		bi = h2
		bj = d
		bk = h4
		bl = aQ
		goto s
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < h5 {
		goto aR
	}
	h6 = h5 + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = h6
	if h6 != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aR:
	h7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h7 {
		goto aS
	}
	h8 = h7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h8
	if h8 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
aS:
	h9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < h9 {
		goto aT
	}
	ia = h9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ia
	if ia != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aT:
	ib = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ib {
		goto aU
	}
	ic = ib + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ic
	if ic != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aU:
	a9 = m.Env.PyDict_New(m)
	a = m.M
	if a9 == 0 {
		goto h
	}
	id = 0
	ie = m.G1
	oH = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[97])))
	oI = *(*int32)(unsafe.Add(a, uint32(ie)+uint32(_consts[181])))
	oJ = m.Env.PyDict_SetItem(m, oH, oI, a9)
	a = m.M
	if !(id <= oJ) {
		dB = 0
		cJ = 1
		cK = dB
		cL = a9
		cM = dB
		cN = id
		cO = dB
		goto bs
	}
	ig = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ig {
		goto f
	}
	ih = ig + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = ih
	if ih != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	goto f
aZ:
	oR = m.Env.PyErr_Occurred(m)
	a = m.M
	if oR != 0 {
		goto f
	}
	oS = m.G1
	oT = m.G3
	oU = *(*int32)(unsafe.Add(a, uint32(oT)))
	m.Env.PyErr_SetString(m, oU, oS+80240)
	a = m.M
	goto f
a1:
	i0 = 0
	goto a2
}
