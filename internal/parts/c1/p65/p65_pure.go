//go:build !arm64 && !amd64

package p65

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p64"
	"unsafe"
)

func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, dD, b, dE, aL, aM, ba, dF, dG, G, ag, dH, dI, dJ, ah, bb int32
	var o, ai, e, aj, dK, dL, dM, bc, bd, be, dN, bf, dO, bg, dP, dQ int32
	var d, ak, al, dR, bh, dS, dT, dU, bi, dV, dW, bj, dX, bk, bl, bm int32
	var bn, H, bo, bp, dY, dZ, aN, aO, bq, br, d0, am, an, aP, aQ, V int32
	var I, bs, bt, p, bu, bv, bw, f, q, r, h, c, bx, d1, aR, by int32
	var bz, bA, N, bB, bC, d2, bD, d3, bE, d4, d5, J, bF, bG, bH, aS int32
	var bI, d6, aT, d7, W, bJ, bK, d8, d9, ea, bL, g, bM, eb, aU, ec int32
	var X, bN, bO, ed, ee, ef, bP, ao, Y, K, eg, bQ, eh, ei, ej, ek int32
	var ap, aV, bR, bS, bT, bU, Z, bV, bW, bX, bY, el, aq, bZ, b0, b1 int32
	var b2, b3, b4, aW, i, em, en, eo, ep, b5, b6, b7, b8, b9, ca, cb int32
	var cc, cd, ce, eq, aX, er, aa, cf, cg, es, et, eu, ch, j, ev, ew int32
	var aY, aZ, ci, cj, ck, cl, ab, O, cm, cn, co, ex, cp, cq, cr, cs int32
	var a0, k, ey, ez, eA, eB, ct, cu, cv, cw, eC, cx, eD, cy, eE, eF int32
	var ar, cz, cA, a1, a2, cB, eG, cC, eH, eI, cD, eJ, cE, eK, eL, l int32
	var cF, eM, a3, eN, ac, cG, cH, eO, eP, eQ, cI, n, eR, eS, a4, a5 int32
	var cJ, cK, cL, cM, P, L, cN, cO, eT, ad, cP, eU, cQ, cR, a6, cS int32
	var cT, cU, cV, s, cW, cX, cY, cZ, as, c0, eV, eW, a7, c1, c2, c3 int32
	var c4, c5, c6, c7, t, u, v, w, x, c8, c9, da, db, dc, dd, at int32
	var au, av, aw, ax, ay, az, aA, de, df, aB, aC, Q, R, y, z, S int32
	var T, ae, U, A, aD, dg, dh, aE, di, dj, dk, dl, dm, dn, do, dp int32
	var dq, eX, aF, a8, aG, aH, aI, aJ, dr, B, C, D, E, F, ds, dt int32
	var du, dv, dw, dx, dy, dz, aK, dA, dB, dC, af int32
	var eY int64
	_, _, _ = dJ, dM, dU
	a9 = 0
	dD = m.G0
	b = dD - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	dE = m.G1
	eY = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eY
	if l3 == a9 {
		goto B
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aL < 0 {
		goto b
	}
	if aL == 0 {
		goto B
	}
	switch l2 {
	case 0:
		goto C
	case 1:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aj + 23703
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aj + 95378
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, aj+94797, b+16)
	a = m.M
b:
	dC = m.G1
	Fn969(m, dC+23684, 458, dC+4316)
	a = m.M
	af = 0
f:
	m.G0 = b + 112
	return af
c:
	if B == 0 {
		goto i
	}
	ds = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ds {
		goto i
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dt
	if dt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	if D == 0 {
		goto j
	}
	du = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < du {
		goto j
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = dv
	if dv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	if E == 0 {
		goto k
	}
	dw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dw {
		goto k
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dx
	if dx != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if F == 0 {
		goto l
	}
	dy = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dy {
		goto l
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dz
	if dz != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aK == 0 {
		af = C
		goto f
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dA {
		af = C
		goto f
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = dB
	if dB != 0 {
		af = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	af = C
	goto f
D:
	if 1073741823 < a8 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	dr = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = dr
	if dr != 0 {
		B = aF
		C = aG
		D = aH
		E = aI
		F = aJ
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = aF
	C = aG
	D = aH
	E = aI
	F = aJ
	goto c
d:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aD == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aE == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
n:
	if y == 0 {
		goto o
	}
	dk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dk {
		goto o
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = dl
	if dl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	if z == 0 {
		goto p
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < dm {
		goto p
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = dn
	if dn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	if A == 0 {
		goto q
	}
	do = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < do {
		goto q
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = dp
	if dp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	dq = m.G1
	Fn969(m, dq+23684, ae, dq+4316)
	a = m.M
	if e != 0 {
		goto ai
	}
	B = R
	C = 0
	D = S
	E = T
	F = U
	goto c
g:
	Q = 0
	R = aB
	y = Q
	z = Q
	S = Q
	T = Q
	ae = aC
	U = Q
	A = Q
	goto d
aj:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	dN = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[1])))
	dO = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bg == be {
		goto ak
	}
	dP = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, o, bf)
	a = m.M
	d = dP
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	ak = 460
	al = 0
	if d == al {
		aB = al
		aC = ak
		goto g
	}
	dR = m.G5
	if d != dR {
		goto am
	}
	bh = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bh + 18391
	dS = m.G4
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = m.Env.PyErr_Format(m, dT, bh+95018, b)
	a = m.M
	aB = al
	aC = ak
	goto g
an:
	if G == 0 {
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
r:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	e = m.Env.PyList_New(m, ai)
	a = m.M
	if e != 0 {
		goto aj
	}
	aB = ai
	aC = 459
	goto g
B:
	if l2 != 1 {
		goto ah
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bb + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	o = ah
	goto r
C:
	dF = m.G1
	dG = Fn1066(m, l3, l1+l2<<2, b+80, b+76, l2, aL, dF+23703)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if dG < 0 {
		goto an
	}
	if l2 != 0 {
		o = G
		goto r
	}
	if G != 0 {
		o = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag + 23703
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag + 95378
	dH = m.G10
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, ag+94797, b+48)
	a = m.M
	goto b
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ba {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ba + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aM
	goto C
ak:
	dQ = m.Env.PyObject_GetAttr(m, o, bf)
	a = m.M
	d = dQ
	goto al
am:
	bi = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dV = m.G9
	dW = m.G1
	if bi == dV {
		goto aq
	}
	bj = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[2])))
	dX = m.G32
	if bi != dX {
		goto ar
	}
aq:
	bk = m.Env.PyDict_Size(m, d)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if bl <= 1073741823 {
		goto as
	}
	aP = bk
	aQ = 1
	V = d
E:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	I = 0
	if V == I {
		R = al
		y = I
		z = I
		S = I
		T = I
		ae = ak
		U = I
		A = I
		goto d
	}
	bs = aP
	bt = aQ
	p = V
at:
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto F
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bv
	if bv != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bw = b + 84
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	q = f
	r = f
	h = f
	c = f
au:
	bx = 0
	d1 = Fn1093(m, p, bs, b+108, b+100, b+104, bt)
	a = m.M
	switch d1 + 1 {
	case 0:
		at = q
		au = bx
		av = bx
		aw = r
		ax = h
		ay = 460
		az = c
		aA = f
		goto av
	case 1:
		goto aw
	default:
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == bA {
		goto t
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto t
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bC
	if bC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	d2 = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[3])))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bE == 0 {
		goto ax
	}
	d4 = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, N, bD)
	a = m.M
	J = d4
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	if J != 0 {
		goto az
	}
	bF = 0
	c8 = bF
	c9 = bF
	da = h
	db = 461
	dc = c
	dd = f
aA:
	at = aR
	au = c8
	av = c9
	aw = N
	ax = da
	ay = db
	az = dc
	aA = dd
av:
	de = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < de {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = df
	if df != 0 {
		R = at
		y = au
		z = av
		S = aw
		T = ax
		ae = ay
		U = az
		A = aA
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	R = at
	y = au
	z = av
	S = aw
	T = ax
	ae = ay
	U = az
	A = aA
	goto d
G:
	bs = 0
	bt = bn
	p = H
	goto at
ar:
	if bj == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bn = 0
	H = m.Env.PyObject_VectorcallMethod(m, bj, b+80, int32(-2147483647), bn)
	a = m.M
	if H != 0 {
		goto aC
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bo
	aB = bo
	aC = ak
	goto g
as:
	bm = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl + bm
	aP = bk
	aQ = bm
	V = d
	goto E
h:
	aP = am
	aQ = 0
	V = an
	goto E
aB:
	d0 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	am = 0
	an = d0
	goto h
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dY = m.G31
	if bp == dY {
		goto G
	}
	dZ = m.G30
	if bp == dZ {
		goto G
	}
	aN = m.Env.PyObject_GetIter(m, H)
	a = m.M
	aO = 0
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		am = aO
		an = aN
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		am = aO
		an = aN
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	am = aO
	an = aN
	goto h
a:
	c8 = t
	c9 = u
	da = J
	db = v
	dc = w
	dd = x
	goto aA
H:
	c7 = 0
	t = c7
	u = c7
	v = c5
	w = c
	x = c6
	goto a
I:
	c5 = 462
	c6 = f
	goto H
J:
	t = g
	u = 0
	v = 462
	w = c
	x = f
	goto a
u:
	c4 = 0
	t = aW
	u = c4
	v = Y
	w = c
	x = c4
	goto a
aD:
	c3 = 0
	t = aW
	u = c3
	v = 467
	w = l
	x = c3
	goto a
e:
	cF = m.G1
	eM = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[4])))
	a3 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[5])))
	eN = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eM, a3, eN)
	a = m.M
	if ac == 0 {
		goto aE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cG {
		n = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cG + 1
	n = ac
K:
	eR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eS = m.G21
	if eR == eS {
		goto aF
	}
	P = n
	L = 0
	cN = -2147483648
	cO = b + 80 | 4
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	eT = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	if ad != 0 {
		goto aH
	}
	cX = P
	cY = L
aI:
	t = cX
	u = 0
	v = 467
	w = l
	x = cY
	goto a
L:
	eG = m.G5
	cC = *(*int32)(unsafe.Add(a, uint32(eG)))
	if 1073741823 < cC {
		goto aJ
	}
	eH = m.G5
	*(*int32)(unsafe.Add(a, uint32(eH))) = cC + 1
aJ:
	eI = m.G5
	if c == 0 {
		l = eI
		goto e
	}
	cD = *(*int32)(unsafe.Add(a, uint32(c)))
	eJ = m.G5
	if 1073741823 < cD {
		l = eJ
		goto e
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cE
	eK = m.G5
	if cE != 0 {
		l = eK
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	eL = m.G5
	l = eL
	goto e
v:
	cB = 0
	t = cB
	u = a1
	v = a2
	w = c
	x = cB
	goto a
M:
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto N
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cb != 0 {
		goto L
	}
	ce = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[4])))
	aX = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[7])))
	er = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, eq, aX, er)
	a = m.M
	if aa == 0 {
		goto aK
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cf {
		j = aa
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf + 1
	j = aa
O:
	ev = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ew = m.G21
	if ev == ew {
		goto aL
	}
	ab = j
	O = 0
	cm = -2147483647
	cn = bw
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	co = 0
	ex = Fn965(m, ab, cn, cm, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ex
	if O == co {
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cp {
		goto w
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cq
	if cq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		goto P
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
P:
	a0 = 0
	k = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if k == a0 {
		a1 = a0
		a2 = Y
		goto v
	}
	ey = m.G12
	if k == ey {
		goto Q
	}
	ez = m.G11
	if k == ez {
		goto Q
	}
	eA = m.G5
	if k != eA {
		goto aN
	}
Q:
	eB = m.G12
	cu = base.B2i32(k == eB)
aO:
	cv = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cv {
		goto R
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cw
	if cw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if cu != 0 {
		goto L
	}
	eC = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[8])))
	eD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(eD)+72))
	if cy == 0 {
		goto aP
	}
	eE = m.T0[cy].(func(*base.Module, int32, int32) int32)(m, o, cx)
	a = m.M
	ar = eE
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	if ar != 0 {
		goto aR
	}
	a1 = a0
	a2 = 465
	goto v
aw:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	b9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if b9 <= 1073741823 {
		goto aS
	}
	B = q
	C = e
	D = r
	E = h
	F = c
	goto c
ax:
	d5 = m.Env.PyObject_GetAttr(m, N, bD)
	a = m.M
	J = d5
	goto ay
az:
	if h == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aS
	bI = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	aT = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[9])))
	d7 = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d6, aT, d7)
	a = m.M
	if W == aS {
		goto aT
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		g = W
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ + 1
	g = W
T:
	bM = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[4])))
	aU = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[10])))
	ec = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, eb, aU, ec)
	a = m.M
	if X == 0 {
		goto aU
	}
	bN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bN {
		ao = X
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bN + 1
	ao = X
U:
	Y = 462
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K == 0 {
		t = g
		u = ao
		v = Y
		w = c
		x = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = ao
	eg = m.G9
	bQ = *(*int32)(unsafe.Add(a, uint32(eg)))
	if 1073741823 < bQ {
		goto aV
	}
	eh = m.G9
	*(*int32)(unsafe.Add(a, uint32(eh))) = bQ + 1
aV:
	ei = m.G9
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ek = m.G21
	if ej == ek {
		goto aW
	}
	Z = g
	bV = 0
	bW = -2147483646
	bX = bw
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bY = 0
	el = Fn965(m, Z, bX, bW, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = el
	aq = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aq == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b1 {
		goto V
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b2
	if b2 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
W:
	aW = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if i == aW {
		goto u
	}
	em = m.G12
	if i == em {
		goto X
	}
	en = m.G11
	if i == en {
		goto X
	}
	eo = m.G5
	if i != eo {
		goto aY
	}
X:
	ep = m.G12
	cb = base.B2i32(i == ep)
	goto M
aT:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aZ
	}
	d8 = m.G15
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	ea = m.Env.PyErr_GivenExceptionMatches(m, bK, d9)
	a = m.M
	if ea == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aZ:
	bL = Fn972(m, aT)
	a = m.M
	if bL == 0 {
		goto I
	}
	g = bL
	goto T
aU:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto a0
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.Env.PyErr_GivenExceptionMatches(m, bO, ee)
	a = m.M
	if ef == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a0:
	bP = Fn972(m, aU)
	a = m.M
	if bP == 0 {
		goto J
	}
	ao = bP
	goto U
aW:
	ap = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ap
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bR {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bR + 1
a1:
	bS = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bS {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bS + 1
a2:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Y:
	Z = aV
	bV = ap
	bW = 3
	bX = b + 80
	goto aX
aY:
	b5 = 0
	b6 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if b5 <= b6 {
		cb = b6
		goto M
	}
	a1 = b5
	a2 = Y
	goto v
aS:
	ca = b9 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ca
	aF = q
	a8 = ca
	aG = e
	aH = r
	aI = h
	aJ = c
	goto D
aK:
	cg = m.Env.PyErr_Occurred(m)
	a = m.M
	if cg == 0 {
		goto a3
	}
	es = m.G15
	et = *(*int32)(unsafe.Add(a, uint32(es)))
	eu = m.Env.PyErr_GivenExceptionMatches(m, cg, et)
	a = m.M
	if eu == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	ch = Fn972(m, aX)
	a = m.M
	if ch == 0 {
		goto u
	}
	j = ch
	goto O
aL:
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < ci {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = ci + 1
a4:
	cj = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cj {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cj + 1
a5:
	ck = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ck {
		goto Z
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cl
	if cl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
Z:
	ab = aY
	O = aZ
	cm = 2
	cn = b + 80
	goto aM
aN:
	ct = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ct {
		cu = ct
		goto aO
	}
	c5 = Y
	c6 = 0
	goto H
aP:
	eF = m.Env.PyObject_GetAttr(m, o, cx)
	a = m.M
	ar = eF
	goto aQ
aR:
	if c == 0 {
		goto z
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cz {
		goto z
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	l = ar
	goto e
aa:
	goto aD
aE:
	cH = m.Env.PyErr_Occurred(m)
	a = m.M
	if cH == 0 {
		goto a6
	}
	eO = m.G15
	eP = *(*int32)(unsafe.Add(a, uint32(eO)))
	eQ = m.Env.PyErr_GivenExceptionMatches(m, cH, eP)
	a = m.M
	if eQ == 0 {
		goto aa
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cI = Fn972(m, a3)
	a = m.M
	if cI == 0 {
		goto aa
	}
	n = cI
	goto K
aF:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < cJ {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = cJ + 1
a7:
	cK = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cK {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = cK + 1
a8:
	cL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cL {
		goto ab
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cM
	if cM != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ab:
	P = a4
	L = a5
	cN = 1
	cO = b + 80
	goto aG
a9:
	cZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cZ <= as {
		goto ac
	}
	if as <= cZ>>1 {
		goto ac
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c0 + 1
ba:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = as + 1
	eV = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(eV+as<<2))) = s
bb:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c1 {
		goto ad
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c2
	if c2 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	q = aR
	r = N
	h = J
	c = l
	goto au
aH:
	cP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cP {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = cP + 1
bc:
	eU = m.Env.PyObject_Vectorcall(m, P, cO, cN, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = eU
	if L == 0 {
		goto A
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto A
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cS = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < cS {
		goto ae
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = cT
	if cT != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cU {
		goto af
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cV
	if cV != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
af:
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if s != 0 {
		goto a9
	}
	cW = 0
	cX = cW
	cY = cW
	goto aI
ac:
	eW = m.Env.PyList_Append(m, e, s)
	a = m.M
	if eW != -1 {
		goto bb
	}
	a7 = 0
	t = a7
	u = a7
	v = 466
	w = l
	x = a7
	goto a
ai:
	eX = *(*int32)(unsafe.Add(a, uint32(e)))
	aF = R
	a8 = eX
	aG = 0
	aH = S
	aI = T
	aJ = U
	goto D
}
func Fn2154(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var at, dy, b, c, dz, dA, au, a0, dB, dC, dD, a1, dE, av, dF, F int32
	var a2, a3, dG, dH, dI, a4, s, a5, dJ, a6, a7, a8, C, a9, aw, dK int32
	var dL, ba, bb, bc, bd, dM, ax, dN, G, be, bf, dO, dP, dQ, bg, t int32
	var dR, bh, bi, bj, p, bk, ay, dS, dT, bl, bm, bn, bo, dU, dV, bp int32
	var bq, W, dW, br, bs, az, dX, dY, bt, bu, bv, H, bw, dZ, d0, bx int32
	var by, X, d1, bz, bA, aA, d2, d3, d4, i, aB, d5, d6, bB, Y, d7 int32
	var aC, bC, aD, bD, bE, aE, aF, d8, bF, Z, bG, d9, ea, eb, bH, bI int32
	var aa, ec, bJ, d, bK, ed, ee, bL, bM, ab, bN, ef, bO, aG, bP, bQ int32
	var I, ac, eg, eh, ei, ej, bR, bS, bT, ek, el, em, ad, bU, aH, bV int32
	var aI, bW, bX, J, K, bY, bZ, b0, n, b1, b2, en, aJ, r, L, b3 int32
	var b4, b5, b6, b7, b8, eo, b9, ca, ep, eq, er, cb, es, et, cc, cd int32
	var ce, cf, cg, N, O, ae, ch, ci, af, cj, ck, cl, eu, ev, cm, aK int32
	var aL, D, ew, ex, ey, o, cn, co, ez, eA, P, cp, ag, cq, eB, cr int32
	var eC, eD, eE, cs, ah, ct, cu, cv, cw, cx, aM, q, aN, cy, eF, ai int32
	var eG, cz, cA, aj, eH, ak, cB, cC, cD, aO, eI, eJ, aP, eK, aQ, aR int32
	var cE, eL, al, Q, aS, cF, eM, cG, eN, am, cH, cI, cJ, cK, cL, cM int32
	var cN, R, S, T, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, U, eO int32
	var eP, cX, an, eQ, aT, cY, aU, cZ, aV, c0, aW, eR, c1, c2, eS, eT int32
	var eU, c3, c4, c5, c6, c7, c8, c9, ao, da, db, dc, eV, eW, dd, u int32
	var de, eX, eY, eZ, aX, aY, df, dg, dh, V, aZ, di, e0, dj, e1, ap int32
	var dk, dl, e, f, g, h, v, w, x, y, dm, dn, z, A, B, do int32
	var dp, j, l, aq, dq, dr, ar, ds, dt, du, dv, e2, dw, dx, E, as int32
	_, _, _, _ = ej, em, er, ey
	at = 0
	dy = m.G0
	b = dy - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dz {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	default:
		as = at
	}
l:
	m.G0 = b + 64
	return as
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1817(m, l0)
	a = m.M
	as = E
	goto l
b:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if aq == 0 {
		goto m
	}
	dq = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < dq {
		goto m
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = dr
	if dr != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
m:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if ar == 0 {
		goto n
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ds {
		goto n
	}
	dt = ds + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dt
	if dt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < du {
		goto o
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = dv
	if dv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e2 != 0 {
		goto af
	}
	E = 0
	goto c
x:
	j = 0
	l = 983
	goto b
y:
	j = 0
	l = 986
	goto b
g:
	if B == 0 {
		j = z
		l = A
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < do {
		j = z
		l = A
		goto b
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = dp
	if dp != 0 {
		j = z
		l = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	j = z
	l = A
	goto b
e:
	dm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < dm {
		z = v
		A = w
		B = y
		goto g
	}
	dn = dm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = dn
	if dn != 0 {
		z = v
		A = w
		B = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	z = v
	A = w
	B = y
	goto g
a:
	if g == 0 {
		z = e
		A = f
		B = h
		goto g
	}
	v = e
	w = f
	x = g
	y = h
	goto e
h:
	if U != 0 {
		goto ag
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)+4))
	eP = m.G30
	cX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	an = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if eO != eP {
		goto ah
	}
	if cX <= an {
		goto i
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(eQ+an<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if cY < 1073741824 {
		aV = aT
		c0 = cY
		goto z
	}
	aW = aT
A:
	eR = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = eR + 1
	c9 = aW
ai:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c9
	if ao == 0 {
		goto p
	}
	da = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < da {
		goto p
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = db
	if db != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	dc = 0
	eV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dd = m.Env.PySequence_Contains(m, eV, eW)
	a = m.M
	if dc <= dd {
		goto aj
	}
	e = dc
	f = 991
	g = k
	h = 0
	goto a
B:
	cW = 0
	v = cW
	w = cU
	x = cV
	y = cW
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cQ
	e = cR
	f = cS
	g = i
	h = cT
	goto a
f:
	cO = 0
	cP = R
	cQ = S
	cR = cO
	cS = T
	cT = cO
	goto C
D:
	cy = 0
	eF = Fn2103(m, q, aM, b+52, b+44, b+48, aN)
	a = m.M
	switch eF + 1 {
	case 0:
		e = cy
		f = 1000
		g = q
		h = cy
		goto a
	case 1:
		goto ak
	default:
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+16))
	eG = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eG
	if ai == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
q:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = eH
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ak
	if aj == ak {
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cB {
		goto r
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cC
	if cC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
r:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cD
	aO = 1001
	eI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	eJ = m.Env.PyObject_Size(m, eI)
	a = m.M
	switch eJ + 1 {
	case 0:
		e = ak
		f = aO
		g = q
		h = cD
		goto a
	default:
	case 2:
		goto al
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+32))
	cE = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < cE {
		al = aR
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = cE + 1
	eL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	al = eL
E:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	Q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q
	if Q != 0 {
		goto am
	}
	e = ak
	f = aO
	g = q
	h = 0
	goto a
d:
	if aB != 0 {
		goto an
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d6 = m.G30
	bB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if d5 != d6 {
		goto ao
	}
	if bB <= Y {
		goto F
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(d7+Y<<2)))
	bC = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bC < 1073741824 {
		bE = bC
		aE = aC
		goto G
	}
	aF = aC
H:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d8 + 1
	d = aF
ap:
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ed = m.G31
	if bK == ed {
		goto aq
	}
	ee = m.G30
	if bK != ee {
		goto ar
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bL != 2 {
		I = bL
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bN {
		bO = bM
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bN + 1
	ef = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = ef
as:
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bP <= 1073741823 {
		aI = aG
		bW = bP
		bX = ab
		goto J
	}
	J = aG
	K = ab
K:
	bY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bY {
		N = J
		O = K
		goto j
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bZ
	if bZ == 0 {
		ce = J
		cf = d
		cg = K
		goto L
	}
	N = J
	O = K
j:
	ae = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	if ae == 0 {
		goto s
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ch {
		goto s
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ci
	if ci != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
s:
	af = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	if af == 0 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cj {
		goto t
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ck
	if ck != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
t:
	cl = 0
	eu = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cm = m.Env.PySequence_Contains(m, eu, ev)
	a = m.M
	if cl <= cm {
		goto at
	}
	R = cl
	S = 0
	T = 998
	goto f
ae:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aA
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = d2
	if l2 == aA {
		goto au
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aM = d4
	q = bA
	aN = d3
	goto D
M:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bt
	bu = 0
	bv = m.Env.PyDict_New(m)
	a = m.M
	if bv != 0 {
		goto av
	}
	j = bu
	l = 996
	goto b
ad:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = az
	dX = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dX
	if l2 == az {
		goto aw
	}
	dY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	k = bs
	U = dY
	goto h
ac:
	dA = m.G5
	if l2 == dA {
		goto ax
	}
	au = 0
	a0 = 980
	if l2 == au {
		j = au
		l = a0
		goto b
	}
	dB = m.G1
	dC = m.G10
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	m.Env.PyErr_SetString(m, dD, dB+32934)
	a = m.M
	j = au
	l = a0
	goto b
ax:
	a1 = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[11])))
	av = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
	dF = *(*int32)(unsafe.Add(a, uint32(av)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dE, av, dF)
	a = m.M
	if F == 0 {
		goto ay
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		s = F
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a2 + 1
	s = F
N:
	a5 = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a6 = m.Env.PyObject_IsInstance(m, dJ, s)
	a = m.M
	if a6 != -1 {
		goto az
	}
	v = 0
	w = 983
	x = s
	y = a5
	goto e
ay:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aA
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, a3, dH)
	a = m.M
	if dI == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aA:
	a4 = Fn1813(m, av)
	a = m.M
	if a4 == 0 {
		goto x
	}
	s = a4
	goto N
az:
	a7 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a7 {
		goto O
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a8
	if a8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	if a6 == 0 {
		goto aB
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a9 + 1
aC:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	ba = m.Env.PyObject_VectorcallMethod(m, dL, b+56, int32(-2147483647), aw)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto P
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
P:
	if ba != 0 {
		bt = ba
		goto M
	}
	j = aw
	l = 985
	goto b
aB:
	bd = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	ax = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[14])))
	dN = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dM, ax, dN)
	a = m.M
	if G == 0 {
		goto aD
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		t = G
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = be + 1
	t = G
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bh = m.Env.PyObject_IsInstance(m, dR, t)
	a = m.M
	if bh != -1 {
		goto aE
	}
	v = 0
	w = 986
	x = t
	y = a5
	goto e
aD:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aF
	}
	dO = m.G15
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, bf, dP)
	a = m.M
	if dQ == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	bg = Fn1813(m, ax)
	a = m.M
	if bg == 0 {
		goto y
	}
	t = bg
	goto Q
aE:
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto R
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	p = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bh == 0 {
		goto aG
	}
	bk = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bk {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bk + 1
aH:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bl = m.Env.PyObject_VectorcallMethod(m, dT, b+56, int32(-2147483647), ay)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto S
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
S:
	if bl != 0 {
		bt = bl
		goto M
	}
	j = ay
	l = 988
	goto b
aG:
	bo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dU = m.G30
	if bo == dU {
		goto aI
	}
	dV = m.G31
	if bo != dV {
		goto aJ
	}
aI:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bp + 1
aK:
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	k = p
	U = bq
	goto h
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	W = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if W == 0 {
		j = 0
		l = 990
		goto b
	}
	dW = *(*int32)(unsafe.Add(a, uint32(W)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	if br != 0 {
		k = W
		U = br
		goto h
	}
	cU = 990
	cV = W
	goto B
aw:
	e = az
	f = 992
	g = bs
	h = 0
	goto a
av:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bv
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dZ = m.G30
	if bw == dZ {
		goto aL
	}
	d0 = m.G31
	if bw != d0 {
		goto aM
	}
aL:
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bx + 1
aN:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	i = H
	aB = by
	goto d
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = -1
	X = m.Env.PyObject_GetIter(m, H)
	a = m.M
	if X == 0 {
		j = bu
		l = 997
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	if bz != 0 {
		i = X
		aB = bz
		goto d
	}
	cU = 997
	cV = X
	goto B
au:
	e = aA
	f = 1001
	g = bA
	h = 0
	goto a
u:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto T
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ec = m.Env.PyDict_Size(m, aa)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bJ {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bJ + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	aM = ec
	q = aa
	aN = 1
	goto D
F:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	goto u
an:
	bF = m.T0[aB].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bF != 0 {
		d = bF
		goto ap
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == Z {
		goto u
	}
	d9 = m.G25
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = Fn1841(m, bG, ea)
	a = m.M
	if eb != 0 {
		goto aP
	}
	v = 0
	w = 997
	x = i
	y = Z
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE + 1
	aF = aE
	goto H
ao:
	if bB <= Y {
		goto F
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i+16+Y<<2)))
	bD = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bD {
		aF = aD
		goto H
	}
	bE = bD
	aE = aD
	goto G
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	N = ce
	O = cg
	goto j
ar:
	b0 = 997
	n = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if n != 0 {
		goto aQ
	}
	R = 0
	S = d
	T = b0
	goto f
J:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bW + 1
	J = aI
	K = bX
	goto K
aR:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bU = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bU + 1
aS:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741824 <= bV {
		J = aH
		K = ad
		goto K
	}
	aI = aH
	bW = bV
	bX = ad
	goto J
I:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	if I < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	eg = m.G1
	eh = m.G24
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_Format(m, ei, eg+94881, b)
	a = m.M
	e = ac
	f = 997
	g = i
	h = 0
	goto a
aq:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bQ == 2 {
		goto aR
	}
	I = bQ
	goto I
aT:
	bR = 997
	if !(0 <= I) {
		e = ac
		f = bR
		g = i
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	bS = m.G1
	if I == 1 {
		goto aU
	}
	bT = 24961
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bS + bT
	ek = m.G24
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, bS+48057, b+16)
	a = m.M
	e = ac
	f = bR
	g = i
	h = 0
	goto a
aU:
	bT = 95378
	goto aV
aQ:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	en = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(en)+112))
	r = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if r != 0 {
		goto aW
	}
	b3 = 0
aX:
	b4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b5 {
		goto V
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b6
	if b6 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
V:
	b7 = 0
	b8 = 997
	eo = Fn2077(m)
	a = m.M
	if eo != 0 {
		e = b7
		f = b8
		g = i
		h = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b3
	b9 = m.G1
	if r != 0 {
		goto aY
	}
	ca = 24961
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	ep = m.G24
	eq = *(*int32)(unsafe.Add(a, uint32(ep)))
	er = m.Env.PyErr_Format(m, eq, b9+48057, b+32)
	a = m.M
	e = b7
	f = b8
	g = i
	h = r
	goto a
a0:
	cb = 0
	es = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	et = Fn2080(m, es, 2)
	a = m.M
	if et < cb {
		cP = L
		cQ = cb
		cR = n
		cS = b0
		cT = r
		goto C
	}
	cc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cc {
		N = L
		O = r
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cd
	if cd != 0 {
		N = L
		O = r
		goto j
	}
	ce = L
	cf = n
	cg = r
	goto L
aW:
	L = m.T0[aJ].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if L != 0 {
		goto a0
	}
	b3 = 1
	goto aX
aY:
	ca = 95378
	goto aZ
at:
	if cm != 0 {
		goto d
	}
	aK = 999
	aL = 0
	D = m.Env.PyList_New(m, aL)
	a = m.M
	if D == 0 {
		R = aL
		S = 0
		T = aK
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ey = m.Env.PyDict_SetDefaultRef(m, ew, ex, D, b+56)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		R = aL
		S = D
		T = aK
		goto f
	}
	cn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cn {
		goto W
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = co
	if co != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
W:
	ez = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eA = m.G30
	P = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if ez != eA {
		goto a1
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if cp <= ag {
		goto X
	}
	if ag <= cp>>1 {
		goto X
	}
	cq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cq {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = cq + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ag + 1
	eB = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(eB+ag<<2))) = P
k:
	cw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
a3:
	cu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto k
Y:
	R = o
	S = ct
	T = aK
	goto f
a1:
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	cs = 0
	ah = m.Env.PyObject_VectorcallMethod(m, eE, b+56, int32(-2147483646), cs)
	a = m.M
	if ah != 0 {
		goto a3
	}
	ct = cs
	goto Y
X:
	cr = 0
	eC = m.Env.PyList_Append(m, o, P)
	a = m.M
	if eC < cr {
		ct = cr
		goto Y
	}
	goto k
ak:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cJ {
		goto Z
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cK
	if cK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Z:
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < cM {
		E = cL
		goto c
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	E = cN
	goto c
al:
	aP = 0
	eK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	aQ = Fn2111(m, eK, aP, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aQ
	if aQ != 0 {
		al = aQ
		goto E
	}
	e = 0
	f = aO
	g = q
	h = aP
	goto a
am:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < cF {
		cG = aS
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = cF + 1
	eM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cG = eM
a4:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = al
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = cG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aM
	eN = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = eN
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if am == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cH {
		goto v
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cI
	if cI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	as = Q
	goto l
a5:
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	de = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < de {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = de + 1
a6:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eX
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	aX = 0
	aY = m.Env.PyObject_VectorcallMethod(m, eZ, b+56, int32(-2147483646), aX)
	a = m.M
	df = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < df {
		goto aa
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = dg
	if dg != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	dh = 992
	if aY != 0 {
		goto a7
	}
	e = aX
	f = dh
	g = k
	h = 0
	goto a
i:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c4 {
		goto ab
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
ab:
	c6 = m.G5
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < c7 {
		E = c6
		goto c
	}
	c8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c8))) = c7 + 1
	E = c8
	goto c
ag:
	c1 = m.T0[U].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if c1 != 0 {
		c9 = c1
		goto ai
	}
	c2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c2 == 0 {
		goto i
	}
	eS = m.G25
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	eU = Fn1841(m, c2, eT)
	a = m.M
	if eU != 0 {
		goto a8
	}
	c3 = 0
	e = c3
	f = 990
	g = k
	h = c3
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(aV))) = c0 + 1
	aW = aV
	goto A
ah:
	if cX <= an {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k+16+an<<2)))
	cZ = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < cZ {
		aW = aU
		goto A
	}
	aV = aU
	c0 = cZ
	goto z
a8:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
aj:
	if dd != 0 {
		goto h
	}
	goto a5
a7:
	V = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = V
	if V == 0 {
		e = aX
		f = dh
		g = k
		h = aY
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	di = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < di {
		dj = aZ
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = di + 1
	e0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dj = e0
a9:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = aY
	*(*int32)(unsafe.Add(a, uint32(V)+16)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	e1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ap == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dk {
		goto w
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = dl
	if dl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	as = V
	goto l
af:
	dw = 0
	Fn2095(m, dw)
	a = m.M
	dx = m.G1
	Fn1806(m, dx+24365, l, dx+2056)
	a = m.M
	E = dw
	goto c
}
func Fn4100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, dq, b, dr, aq, ar, aX, ds, dt, x, af, du, dv, dw, ag, aY int32
	var d, aZ, dx, as, dy, W, a0, ah, dz, dA, dB, a1, a2, a3, dC, dD int32
	var dE, a4, j, dF, dG, at, au, a5, a6, a7, a8, X, a9, O, ba, av int32
	var c, bb, bc, bd, be, P, dH, bf, bg, aw, bh, dI, bi, dJ, bj, dK int32
	var dL, Q, bk, bl, dM, bm, dN, ax, dO, Y, bn, bo, dP, dQ, dR, bp int32
	var y, bq, br, bs, dS, bt, dT, bu, dU, dV, k, dW, bv, dX, bw, dY int32
	var dZ, l, bx, by, bz, bA, d0, bB, d1, bC, d2, d3, bD, bE, bF, bG int32
	var bH, bI, bJ, bK, d4, d5, r, bL, bM, d6, bN, d7, bO, d8, d9, n int32
	var ay, ea, bP, eb, bQ, ec, ed, bR, bS, bT, bU, bV, bW, ee, bX, ef int32
	var bY, eg, eh, R, bZ, b0, ei, e, b1, ai, ej, ek, S, b2, b3, az int32
	var b4, b5, b6, T, b7, el, em, en, b8, b9, eo, ca, ep, cb, eq, er int32
	var U, cc, cd, es, et, ce, eu, cf, ev, ew, z, cg, ex, ey, ez, ch int32
	var ci, eA, cj, eB, ck, eC, eD, i, cl, cm, cn, eE, aA, eF, Z, co int32
	var cp, eG, eH, eI, cq, o, eJ, eK, aB, aC, cr, cs, ct, cu, aa, cv int32
	var V, cw, aD, s, cx, cy, cz, cA, aE, cB, cC, eL, aF, eM, ab, cD int32
	var cE, eN, eO, eP, cF, p, eQ, cG, eR, cH, eS, eT, A, cI, cJ, aj int32
	var eU, eV, eW, B, cK, eX, eY, ak, cL, cM, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, cW, ac, cX, cY, cZ, aG, C, D, E, F, c0, aH, q int32
	var t, u, v, c1, c2, c3, c4, c5, c6, c7, c8, aI, aJ, aK, aL, aM int32
	var aN, c9, aO, aP, aQ, aR, aS, da, aT, db, G, H, I, J, K, dc int32
	var dd, de, df, dg, dh, di, f, g, h, dj, al, am, ad, eZ, an, ao int32
	var aU, aV, dk, L, N, dl, dm, w, ap, dn, do, dp, ae int32
	var e0 int64
	_, _ = dw, dB
	aW = 0
	dq = m.G0
	b = dq - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aW
	dr = m.G1
	e0 = *(*int64)(unsafe.Add(a, uint32(dr)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e0
	if l3 == aW {
		goto t
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto b
	}
	if aq == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah + 64490
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah + 95378
	dz = m.G10
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, ah+94797, b)
	a = m.M
b:
	dp = m.G1
	Fn4018(m, dp+64467, 158, dp+2956)
	a = m.M
	ae = 0
f:
	m.G0 = b + 96
	return ae
d:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ap == 0 {
		ae = w
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < dn {
		ae = w
		goto f
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = do
	if do != 0 {
		ae = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	ae = w
	goto f
g:
	if N == 0 {
		w = L
		goto d
	}
	dl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < dl {
		w = L
		goto d
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = dm
	if dm != 0 {
		w = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	w = L
	goto d
v:
	if 1073741823 < aV {
		L = an
		N = ao
		goto g
	}
	dk = aV + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dk
	if dk != 0 {
		L = an
		N = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	L = an
	N = ao
	goto g
l:
	if ad == 0 {
		L = al
		N = am
		goto g
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	an = al
	ao = am
	aU = ad
	aV = eZ
	goto v
a:
	dj = m.G1
	Fn4018(m, dj+64467, h, dj+2956)
	a = m.M
	al = 0
	am = f
	ad = g
	goto l
w:
	f = di
	g = 0
	h = 161
	goto a
x:
	di = 0
	goto w
m:
	dF = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dG = m.G21
	if dF == dG {
		goto af
	}
	X = j
	a9 = b + 68
	O = 0
	ba = -2147483648
ag:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	c = Fn4012(m, X, a9, ba, av)
	a = m.M
	if O == av {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto y
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = be
	if be != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	P = 0
	if c == P {
		di = P
		goto w
	}
	dH = m.G5
	if c != dH {
		goto ah
	}
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		w = bf
		goto d
	}
	aw = m.G5
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bh
	an = aw
	ao = 0
	aU = aw
	aV = bh
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto aj
	}
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_GivenExceptionMatches(m, a3, dD)
	a = m.M
	if dE == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	a4 = Fn4020(m, as)
	a = m.M
	if a4 == 0 {
		goto x
	}
	j = a4
	goto m
ak:
	if x == 0 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
o:
	aZ = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[19])))
	as = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[20])))
	dy = *(*int32)(unsafe.Add(a, uint32(as)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dx, as, dy)
	a = m.M
	if W == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a0 {
		j = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a0 + 1
	j = W
	goto m
t:
	if l2 != 1 {
		goto ae
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aY {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aY + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	d = ag
	goto o
u:
	ds = m.G1
	dt = Fn4094(m, l3, l1+l2<<2, b+64, b+60, l2, aq, ds+64490)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dt < 0 {
		goto ak
	}
	if l2 != 0 {
		d = x
		goto o
	}
	if x != 0 {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 64490
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 95378
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, af+94797, b+32)
	a = m.M
	goto b
ad:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aX + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto u
af:
	at = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a5 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a5 + 1
an:
	a6 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < a6 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = a6 + 1
ao:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	X = at
	a9 = b + 64
	O = au
	ba = 1
	goto ag
ah:
	dI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[21])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	if bj == 0 {
		goto ap
	}
	dK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	Q = dK
aq:
	if Q != 0 {
		goto ar
	}
	f = P
	g = c
	h = 164
	goto a
ap:
	dL = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	Q = dL
	goto aq
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto A
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
A:
	dM = m.G5
	if Q == dM {
		goto h
	}
	bm = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[19])))
	ax = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[22])))
	dO = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dN, ax, dO)
	a = m.M
	if Y == 0 {
		goto as
	}
	bn = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bn {
		y = Y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bn + 1
	y = Y
B:
	bq = m.Env.PyObject_IsInstance(m, d, y)
	a = m.M
	if bq != -1 {
		goto at
	}
	by = y
	bz = 165
au:
	bA = 0
	q = by
	t = bA
	u = bz
	v = bA
c:
	c1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c1 {
		goto C
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c2
	if c2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if t != 0 {
		goto av
	}
	f = v
	g = c
	h = u
	goto a
i:
	if I == 0 {
		goto p
	}
	dc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dc {
		goto p
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dd
	if dd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
p:
	if K == 0 {
		goto q
	}
	de = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < de {
		goto q
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = df
	if df != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
q:
	if G == 0 {
		f = H
		g = c
		h = J
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dg {
		f = H
		g = c
		h = J
		goto a
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dh
	if dh != 0 {
		f = H
		g = c
		h = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	f = H
	g = c
	h = J
	goto a
D:
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		G = aO
		H = aP
		I = aQ
		J = aS
		K = aT
		goto i
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
	G = aO
	H = aP
	I = aQ
	J = aS
	K = aT
	goto i
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < c9 {
		G = aI
		H = aJ
		I = aK
		J = aM
		K = aN
		goto i
	}
	aO = aI
	aP = aJ
	aQ = aK
	aR = aL
	aS = aM
	da = c9
	aT = aN
	goto D
F:
	aI = c4
	aJ = c5
	aK = 0
	aL = c6
	aM = c7
	aN = c8
	goto E
h:
	ee = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[23])))
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ef)+72))
	if bY == 0 {
		goto aw
	}
	eg = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	R = eg
ax:
	if R != 0 {
		goto ay
	}
	f = P
	g = c
	h = 168
	goto a
as:
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo == 0 {
		goto G
	}
	dP = m.G15
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)))
	dR = m.Env.PyErr_GivenExceptionMatches(m, bo, dQ)
	a = m.M
	if dR != 0 {
		goto az
	}
	f = P
	g = c
	h = 165
	goto a
G:
	bp = Fn4020(m, ax)
	a = m.M
	if bp != 0 {
		y = bp
		goto B
	}
	f = P
	g = c
	h = 165
	goto a
az:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
j:
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ + 1
aA:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	r = m.Env.PyObject_VectorcallMethod(m, d5, b+64, int32(-2147483647), bK)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if r != 0 {
		goto aB
	}
	f = 0
	g = c
	h = 167
	goto a
aC:
	d0 = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[25])))
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(d1)+76))
	if bC == 0 {
		goto aD
	}
	d2 = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, l, bB, k)
	a = m.M
	bD = d2
aE:
	bE = 0
	if bD < bE {
		q = k
		t = l
		u = bx
		v = bE
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto I
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	bH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bH {
		goto j
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bI
	if bI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
at:
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto J
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
J:
	if bq == 0 {
		goto j
	}
	dS = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[25])))
	dT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dT)+72))
	if bu == 0 {
		goto aF
	}
	dU = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, d, bt)
	a = m.M
	k = dU
aG:
	if k != 0 {
		goto aH
	}
	f = 0
	g = c
	h = 166
	goto a
aF:
	dV = m.Env.PyObject_GetAttr(m, d, bt)
	a = m.M
	k = dV
	goto aG
aH:
	dW = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[21])))
	dX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bw == 0 {
		goto aI
	}
	dY = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	l = dY
aJ:
	bx = 166
	if l != 0 {
		goto aC
	}
	by = k
	bz = bx
	goto au
aI:
	dZ = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	l = dZ
	goto aJ
aD:
	d3 = m.Env.PyObject_SetAttr(m, l, bB, k)
	a = m.M
	bD = d3
	goto aE
aB:
	d6 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[21])))
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bO == 0 {
		goto aK
	}
	d8 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, c, bN)
	a = m.M
	n = d8
aL:
	if n != 0 {
		goto aM
	}
	ay = 0
	c4 = ay
	c5 = ay
	c6 = r
	c7 = 167
	c8 = ay
	goto F
aK:
	d9 = m.Env.PyObject_GetAttr(m, c, bN)
	a = m.M
	n = d9
	goto aL
aM:
	ea = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[24])))
	eb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(eb)+76))
	if bQ == 0 {
		goto aN
	}
	ec = m.T0[bQ].(func(*base.Module, int32, int32, int32) int32)(m, n, bP, r)
	a = m.M
	bR = ec
aO:
	bS = 0
	if bS <= bR {
		goto aP
	}
	q = n
	t = r
	u = 167
	v = bS
	goto c
aN:
	ed = m.Env.PyObject_SetAttr(m, n, bP, r)
	a = m.M
	bR = ed
	goto aO
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	bV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto h
aw:
	eh = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	R = eh
	goto ax
ay:
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto L
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
L:
	ei = m.G5
	if R != ei {
		goto aQ
	}
	ac = 0
r:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		al = cX
		am = ac
		ad = c
		goto l
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	al = cZ
	am = ac
	ad = c
	goto l
M:
	q = e
	t = 0
	u = az
	v = ai
	goto c
e:
	c0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < c0 {
		G = C
		H = e
		I = D
		J = E
		K = F
		goto i
	}
	aH = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		aO = C
		aP = e
		aQ = D
		aR = i
		aS = E
		da = aH
		aT = F
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aI = C
	aJ = e
	aK = D
	aL = i
	aM = E
	aN = F
	goto E
N:
	aG = 0
	C = aG
	D = aG
	E = 176
	F = aG
	goto e
O:
	C = 0
	D = s
	E = 177
	F = aE
	goto e
aR:
	C = 0
	D = s
	E = 174
	F = A
	goto e
aQ:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		f = 0
		g = c
		h = 170
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b1 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b1 + 1
aS:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	S = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483647), ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b2 {
		goto P
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	if b3 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	az = 170
	if S == 0 {
		goto M
	}
	b4 = m.Env.PyObject_Size(m, S)
	a = m.M
	if b4 == -1 {
		q = e
		t = S
		u = az
		v = ai
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto Q
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
Q:
	T = m.Env.PyLong_FromSsize_t(m, b4)
	a = m.M
	if T == 0 {
		goto M
	}
	b7 = 0
	el = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[26])))
	en = m.Env.PyDict_SetItem(m, e, em, T)
	a = m.M
	if !(b7 <= en) {
		q = e
		t = T
		u = az
		v = b7
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b8 {
		goto R
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b9
	if b9 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
R:
	eo = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[27])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cb == 0 {
		goto aT
	}
	eq = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	U = eq
aU:
	if U != 0 {
		goto aV
	}
	f = e
	g = c
	h = 172
	goto a
aT:
	er = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	U = er
	goto aU
aV:
	cc = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cc {
		goto S
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cd
	if cd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
S:
	es = m.G5
	if U == es {
		goto k
	}
	et = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[27])))
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(eu)+72))
	if cf == 0 {
		goto aW
	}
	ev = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, c, ce)
	a = m.M
	z = ev
aX:
	if z != 0 {
		goto aY
	}
	f = e
	g = c
	h = 173
	goto a
k:
	eA = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[23])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(eB)+72))
	if ck == 0 {
		goto aZ
	}
	eC = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	i = eC
a0:
	cl = 174
	if i == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cm {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = cm + 1
a1:
	cn = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[19])))
	aA = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[28])))
	eF = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eE, aA, eF)
	a = m.M
	if Z == 0 {
		goto a2
	}
	co = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < co {
		o = Z
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = co + 1
	o = Z
T:
	eJ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eK = m.G21
	if eJ == eK {
		goto a3
	}
	aa = o
	cv = b + 68
	V = 0
	cw = -2147483648
a4:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	s = Fn4012(m, aa, cv, cw, aD)
	a = m.M
	if V == aD {
		goto s
	}
	cx = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cx {
		goto s
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cy
	if cy != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
s:
	cz = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
U:
	aE = 0
	if s != 0 {
		goto a5
	}
	cB = 0
	C = cB
	D = cB
	E = 176
	F = aE
	goto e
aW:
	ew = m.Env.PyObject_GetAttr(m, c, ce)
	a = m.M
	z = ew
	goto aX
aY:
	cg = 0
	ex = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[29])))
	ez = m.Env.PyDict_SetItem(m, e, ey, z)
	a = m.M
	if !(cg <= ez) {
		q = z
		t = cg
		u = 173
		v = e
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto k
aZ:
	eD = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	i = eD
	goto a0
a2:
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp == 0 {
		goto a6
	}
	eG = m.G15
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = m.Env.PyErr_GivenExceptionMatches(m, cp, eH)
	a = m.M
	if eI == 0 {
		goto N
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cq = Fn4020(m, aA)
	a = m.M
	if cq == 0 {
		goto N
	}
	o = cq
	goto T
a3:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cr = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cs {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cs + 1
a8:
	ct = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ct {
		goto V
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cu
	if cu != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	aa = aB
	cv = b + 64
	V = aC
	cw = 1
	goto a4
a5:
	cC = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[19])))
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[30])))
	eM = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, eL, aF, eM)
	a = m.M
	if ab == 0 {
		goto a9
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cD {
		p = ab
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = cD + 1
	p = ab
W:
	eQ = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[31])))
	eR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(eR)+72))
	if cH == 0 {
		goto ba
	}
	eS = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, p, cG)
	a = m.M
	A = eS
bb:
	if A != 0 {
		goto bc
	}
	C = p
	D = s
	E = 177
	F = aE
	goto e
a9:
	cE = m.Env.PyErr_Occurred(m)
	a = m.M
	if cE == 0 {
		goto bd
	}
	eN = m.G15
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = m.Env.PyErr_GivenExceptionMatches(m, cE, eO)
	a = m.M
	if eP == 0 {
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bd:
	cF = Fn4020(m, aF)
	a = m.M
	if cF == 0 {
		goto O
	}
	p = cF
	goto W
ba:
	eT = m.Env.PyObject_GetAttr(m, p, cG)
	a = m.M
	A = eT
	goto bb
bc:
	cI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	aj = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eW
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[34])))
	if B == 0 {
		goto aR
	}
	cK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cK {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = cK + 1
be:
	eX = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[35])))
	ak = m.Env.PyObject_VectorcallMethod(m, eY, b+64, int32(-2147483647), B)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cL {
		goto Y
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	if cM != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	cN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cN {
		goto Z
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cO
	if cO != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Z:
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto aa
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aa:
	cR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cR {
		goto ab
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cS
	if cS != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
ab:
	cT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cT {
		goto ac
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cU
	if cU != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ac:
	if ak == 0 {
		f = e
		g = c
		h = cl
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cV {
		ac = e
		goto r
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cW
	if cW != 0 {
		ac = e
		goto r
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	ac = e
	goto r
av:
	c3 = 0
	c4 = c3
	c5 = v
	c6 = t
	c7 = u
	c8 = c3
	goto F
}
func Fn5936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 39593
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 24961
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+94797, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn5816(m, c3+39587, 274, c3+2650)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 39593
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 24961
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+94797, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 275
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn5816(m, cK+39587, O, cK+2650)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn5894(m, l3, aT, b+64, b+56, l2, an, dj+39593)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn5894(m, l3, aT, b+64, b+56, l2, an, de+39593)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 277
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn5928(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn5929(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G34
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 280
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 279
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G33
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 279
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G33
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G34
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G34
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[39])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G34
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn5937(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 280
	af = l
	goto u
H:
	r = e
	s = h
	t = 283
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 283
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 280
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G34
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[39])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn5937(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 286
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 282
	u = l
	goto a
w:
	r = e
	s = h
	t = 292
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 291
	u = l
	goto a
aV:
	dZ = m.G33
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[41])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G21
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn5815(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn5825(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn5913(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 283
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn5928(m, f, e)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn5929(m, f, e)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn5928(m, f, g)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn5929(m, f, g)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn5928(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn5929(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 286
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G34
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[38])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[39])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 288
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G33
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 288
	goto J
bj:
	ex = m.G33
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G34
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[39])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G34
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn5939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dc, b, aS, dd, an, aT, aE, aU, aF, aV, de, df, aG, aW, aH, aX int32
	var ao, dg, dh, di, dj, dk, aY, aI, aJ, aZ, dl, a0, a1, aK, x, y int32
	var dm, dn, do, dp, a2, f, c, a3, ap, aq, a4, a5, a6, a7, a8, dq int32
	var dr, ds, dt, o, aL, a9, du, dv, ba, ar, bb, dw, dx, bc, bd, dy int32
	var dz, dA, dB, dC, dD, dE, dF, i, be, bf, dG, dH, bg, dI, as, z int32
	var k, bh, bi, bj, dJ, dK, dL, dM, dN, dO, dP, dQ, bk, bl, dR, A int32
	var B, aM, at, S, bm, bn, bo, C, e, h, l, bp, bq, br, bs, dS int32
	var dT, D, aN, bt, bu, bv, dU, dV, dW, dX, dY, dZ, d0, d1, d2, bw int32
	var d3, aO, d4, T, bx, by, d5, d6, d7, bz, p, d8, d9, aP, aQ, bA int32
	var bB, bC, bD, E, U, bE, bF, au, bG, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, bQ, ea, bR, F, g, bS, bT, G, bU, bV, bW, bX, bY, bZ int32
	var b0, eb, ec, ed, ee, q, b1, b2, b3, b4, ef, eg, eh, ei, v, b5 int32
	var b6, b7, b8, b9, ca, cb, cc, d, cd, ce, cf, cg, ej, ek, el, em int32
	var w, aR, en, ch, ci, cj, ck, cl, cm, eo, ep, cn, av, co, eq, er int32
	var cp, cq, es, et, eu, ev, ew, ex, ey, ez, j, cr, eA, eB, cs, eC int32
	var H, n, aw, ct, cu, cv, eD, eE, eF, eG, eH, eI, eJ, eK, cw, cx int32
	var eL, I, J, ax, V, cy, cz, cA, cB, cC, cD, cE, cF, W, X, K int32
	var Y, Z, aa, cG, cH, ab, ac, ad, ae, af, cI, cJ, r, s, t, u int32
	var L, N, O, P, Q, R, cK, ag, ah, ay, ai, aj, ak, cL, cM, cN int32
	var cO, cP, cQ, cR, cS, cT, cU, az, cV, cW, aA, cX, cY, al, aB, eM int32
	var eN, eO, aC, cZ, c0, aD, c1, c2, c3, am int32
	var eP, eQ, eR, c4, c5, eS, eT, c6, c7, eU, eV, c8, c9 int64
	var da, eW, eX, db, eY float64
	_, _ = di, eO
	dc = m.G0
	b = dc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aS = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dd
	eP = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eP
	if l3 == 0 {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto g
	}
	if an == 0 {
		goto y
	}
	aT = l1 + l2<<2
	switch l2 {
	case 0:
		goto af
	case 1:
		goto z
	case 2:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ao + 5627
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao + 24961
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ao+94797, b)
	a = m.M
h:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
o:
	c3 = m.G1
	Fn5816(m, c3+5621, 309, c3+2650)
	a = m.M
	am = 0
i:
	m.G0 = b + 80
	return am
g:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aC == 0 {
		goto h
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < cZ {
		goto h
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c0
	if c0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aB + 5627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aB + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aB + 24961
	eM = m.G10
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = m.Env.PyErr_Format(m, eN, aB+94797, b+32)
	a = m.M
	goto g
ai:
	al = x + 2
	goto b
aj:
	al = x + 3
	goto b
j:
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a3 + 1
ak:
	ap = m.Env.PyObject_Size(m, f)
	a = m.M
	if ap != -1 {
		goto al
	}
	aq = 0
	L = aq
	N = aq
	O = 311
	P = c
	Q = aq
	R = aq
c:
	cK = m.G1
	Fn5816(m, cK+5621, O, cK+2650)
	a = m.M
	ag = L
	ah = N
	ay = P
	ai = 0
	aj = Q
	ak = R
am:
	if ah == 0 {
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if ak == 0 {
		goto q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cN {
		goto q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cO
	if cO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
q:
	if ag == 0 {
		goto r
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cP {
		goto r
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cQ
	if cQ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	if aj == 0 {
		goto s
	}
	cR = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cR {
		goto s
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cS
	if cS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
s:
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		goto A
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if az == 0 {
		goto t
	}
	cV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cV {
		goto t
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cW
	if cW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
t:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aA == 0 {
		am = ai
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cX {
		am = ai
		goto i
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cY
	if cY != 0 {
		am = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	am = ai
	goto i
B:
	aY = (2 - l2) & 3
	if aY == 0 {
		aK = l2
		goto an
	}
	aI = l2
	aJ = b + 56 + l2<<2
	aZ = aY
ao:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == 0 {
		al = aI
		goto b
	}
	a0 = aI + 1
	a1 = aZ + -1
	if a1 != 0 {
		aI = a0
		aJ = aJ + 4
		aZ = a1
		goto ao
	}
	aK = a0
an:
	if uint32(l2+1) < 3 {
		goto j
	}
	x = aK
	y = b + 56 + aK<<2
ap:
	dm = *(*int32)(unsafe.Add(a, uint32(y)))
	if dm == 0 {
		al = x
		goto b
	}
	dn = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if dn != 0 {
		goto aq
	}
	al = x + 1
	goto b
af:
	dj = m.G1
	dk = Fn5894(m, l3, aT, b+64, b+56, l2, an, dj+5627)
	a = m.M
	if dk < 0 {
		goto g
	}
	goto B
y:
	if l2 != 2 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = aW + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = aX + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aH
	goto j
z:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aF
	de = m.G1
	df = Fn5894(m, l3, aT, b+64, b+56, l2, an, de+5627)
	a = m.M
	if df < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto B
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	goto z
aq:
	do = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if do == 0 {
		goto ai
	}
	dp = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if dp == 0 {
		goto aj
	}
	a2 = x + 4
	if a2 != 2 {
		x = a2
		y = y + 16
		goto ap
	}
	goto j
al:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(a5)+56))
	if a7 == 0 {
		goto C
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if a8 == 0 {
		goto C
	}
	dq = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, f, c)
	a = m.M
	o = dq
D:
	if o != 0 {
		goto aw
	}
	aL = 0
	L = aL
	N = c
	O = 313
	P = c
	Q = aL
	R = aL
	goto c
C:
	if a6 == 0 {
		goto ax
	}
	dr = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if dr != 0 {
		ds = Fn5928(m, f, c)
		a = m.M
		o = ds
		goto D
	}
ax:
	dt = Fn5929(m, f, c)
	a = m.M
	o = dt
	goto D
aw:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G34
	dv = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[38])))
	if a9 != du {
		goto ay
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
aA:
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[39])))
	as = ar
	z = dx
	k = c
aB:
	if as&1 == 0 {
		goto aC
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		at = z
		S = k
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bh + 1
	at = z
	S = k
E:
	bm = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
F:
	bo = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if bo != 0 {
		goto aD
	}
	L = at
	N = c
	O = 316
	P = c
	Q = 0
	R = o
	goto c
a:
	L = r
	N = c
	O = t
	P = s
	Q = u
	R = o
	goto c
u:
	cI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cI {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cJ
	if cJ != 0 {
		r = ac
		s = ad
		t = ae
		u = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	r = ac
	s = ad
	t = ae
	u = af
	goto a
k:
	cG = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cG {
		goto G
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cH
	if cH != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
G:
	if W == 0 {
		r = X
		s = Y
		t = Z
		u = aa
		goto a
	}
	ab = W
	ac = X
	ad = Y
	ae = Z
	af = aa
	goto u
d:
	if A != 0 {
		at = A
		S = B
		goto E
	}
	aM = 0
	W = aM
	X = aM
	K = B
	Y = c
	Z = 315
	aa = aM
	goto k
aE:
	bk = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bi != 0 {
		goto aF
	}
	bl = bk
aG:
	dR = m.Env.PyLong_FromLong(m, bl+1)
	a = m.M
	A = dR
	B = k
	goto d
aH:
	dO = m.G33
	if bf != dO {
		goto aI
	}
	eW = *(*float64)(unsafe.Add(a, uint32(i)+8))
	dP = m.Env.PyFloat_FromDouble(m, base.F64_add(eW, float64(1)))
	a = m.M
	A = dP
	B = i
	goto d
l:
	if i != 0 {
		goto aJ
	}
	be = 0
	L = be
	N = c
	O = 315
	P = c
	Q = be
	R = o
	goto c
ay:
	dD = m.G33
	if a9 != dD {
		goto aK
	}
	da = *(*float64)(unsafe.Add(a, uint32(c)+8))
	dE = m.Env.PyFloat_FromDouble(m, base.F64_add(da, da))
	a = m.M
	i = dE
	goto l
az:
	if ar&-8 != 8 {
		goto aL
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar&2 != 0 {
		goto aM
	}
	bd = bc
aN:
	dy = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(bd)<<1)
	a = m.M
	i = dy
	goto l
aL:
	dz = m.G34
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+48))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+8))
	dC = m.T0[dB].(func(*base.Module, int32, int32) int32)(m, ba, c)
	a = m.M
	i = dC
	goto l
aM:
	bd = 0 - bc
	goto aN
aK:
	dF = m.Env.PyNumber_Multiply(m, ba, c)
	a = m.M
	i = dF
	goto l
aJ:
	bf = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dG = m.G34
	dH = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[39])))
	if bf != dG {
		goto aH
	}
	dI = *(*int32)(unsafe.Add(a, uint32(i)+8))
	as = dI
	z = bg
	k = i
	goto aB
aC:
	bi = as & 2
	bj = int32(uint32(as) >> 3)
	if bj == 1 {
		goto aE
	}
	if bj != 2 {
		goto aO
	}
	eQ = int64(*(*uint32)(unsafe.Add(a, uint32(k)+16)))
	eR = int64(*(*uint32)(unsafe.Add(a, uint32(k)+12)))
	c4 = eQ<<30 | eR
	if bi != 0 {
		goto aP
	}
	c5 = c4
aQ:
	dJ = m.Env.PyLong_FromLongLong(m, c5+1)
	a = m.M
	A = dJ
	B = k
	goto d
aO:
	dK = m.G34
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+48))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.T0[dM].(func(*base.Module, int32, int32) int32)(m, k, z)
	a = m.M
	A = dN
	B = k
	goto d
aP:
	c5 = 0 - c4
	goto aQ
aI:
	dQ = m.Env.PyNumber_Add(m, i, bg)
	a = m.M
	A = dQ
	B = i
	goto d
aF:
	bl = 0 - bk
	goto aG
aD:
	C = bo
	e = at
	h = c
	l = 0
aR:
	bp = Fn5937(m, e, C)
	a = m.M
	if 0 <= bp {
		goto aS
	}
	ab = C
	ac = e
	ad = h
	ae = 316
	af = l
	goto u
H:
	r = e
	s = h
	t = 319
	u = g
	goto a
I:
	ab = cF
	ac = e
	ad = h
	ae = 319
	af = g
	goto u
J:
	L = cD
	N = c
	O = cE
	P = d
	Q = g
	R = o
	goto c
aT:
	cD = ax
	cE = 316
	goto J
aS:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if bp == 0 {
		goto aU
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dS = m.G34
	dT = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[39])))
	if bs != dS {
		goto aV
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aN&1 == 0 {
		goto aW
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		g = D
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	g = D
L:
	if l == 0 {
		goto v
	}
	bS = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bS {
		goto v
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bT
	if bT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	G = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if G == 0 {
		goto H
	}
	bU = Fn5937(m, g, G)
	a = m.M
	if bU < 0 {
		cF = G
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bV {
		goto M
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bW
	if bW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
M:
	if bU != 0 {
		goto aX
	}
	d = e
m:
	cd = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+52))
	cf = *(*int32)(unsafe.Add(a, uint32(cd)+56))
	if cf == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if cg == 0 {
		goto N
	}
	ej = m.T0[cg].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	w = ej
O:
	if w != 0 {
		goto aY
	}
	r = d
	s = h
	t = 322
	u = g
	goto a
e:
	if F != 0 {
		g = F
		goto L
	}
	r = e
	s = h
	t = 318
	u = l
	goto a
w:
	r = e
	s = h
	t = 328
	u = l
	goto a
P:
	ag = e
	ah = c
	ay = h
	ai = bR
	aj = l
	ak = o
	goto am
aZ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bu != 0 {
		goto a0
	}
	bQ = bP
a1:
	ea = m.Env.PyLong_FromLong(m, bQ+1)
	a = m.M
	F = ea
	goto e
aU:
	d2 = m.Env.PyObject_SetItem(m, f, h, o)
	a = m.M
	if 0 <= d2 {
		goto a2
	}
	r = e
	s = h
	t = 327
	u = l
	goto a
aV:
	dZ = m.G33
	if bs != dZ {
		goto a3
	}
	eX = *(*float64)(unsafe.Add(a, uint32(e)+8))
	d0 = m.Env.PyFloat_FromDouble(m, base.F64_add(eX, float64(1)))
	a = m.M
	F = d0
	goto e
aW:
	bu = aN & 2
	bv = int32(uint32(aN) >> 3)
	if bv == 1 {
		goto aZ
	}
	if bv != 2 {
		goto a4
	}
	eS = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	eT = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	c6 = eS<<30 | eT
	if bu != 0 {
		goto a5
	}
	c7 = c6
a6:
	dU = m.Env.PyLong_FromLongLong(m, c7+1)
	a = m.M
	F = dU
	goto e
a4:
	dV = m.G34
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+48))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.T0[dX].(func(*base.Module, int32, int32) int32)(m, e, D)
	a = m.M
	F = dY
	goto e
a5:
	c7 = 0 - c6
	goto a6
a3:
	d1 = m.Env.PyNumber_Add(m, e, D)
	a = m.M
	F = d1
	goto e
a2:
	bw = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	aO = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[42])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	T = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if T == 0 {
		goto a7
	}
	bx = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bx {
		p = T
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bx + 1
	p = T
Q:
	d8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d9 = m.G21
	if d8 == d9 {
		goto a8
	}
	E = 0
	U = p
	bE = -2147483645
	bF = b + 64 | 4
a9:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	au = Fn5815(m, U, bF, bE)
	a = m.M
	if E == 0 {
		goto x
	}
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto x
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
R:
	if au == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
S:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		bR = bM
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	bR = bO
	goto P
a7:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto ba
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, by, d6)
	a = m.M
	if d7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ba:
	bz = Fn5825(m, aO)
	a = m.M
	if bz == 0 {
		goto w
	}
	p = bz
	goto Q
a8:
	aP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bA {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bA + 1
bb:
	bB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bB {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bB + 1
bc:
	bC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bC {
		goto T
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bD
	if bD != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
T:
	E = aQ
	U = aP
	bE = 4
	bF = b + 64
	goto a9
a0:
	bQ = 0 - bP
	goto a1
aX:
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+52))
	bZ = *(*int32)(unsafe.Add(a, uint32(bX)+56))
	if bZ == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto U
	}
	eb = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	q = eb
V:
	if q == 0 {
		goto H
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+52))
	b3 = *(*int32)(unsafe.Add(a, uint32(b1)+56))
	if b3 == 0 {
		goto W
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if b4 == 0 {
		goto W
	}
	ef = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	v = ef
X:
	if v == 0 {
		cF = q
		goto I
	}
	b5 = Fn5913(m, q, v)
	a = m.M
	if 0 <= b5 {
		goto bd
	}
	W = q
	X = e
	K = v
	Y = h
	Z = 319
	aa = g
	goto k
U:
	if bY == 0 {
		goto be
	}
	ec = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	if ec != 0 {
		ed = Fn5928(m, f, g)
		a = m.M
		q = ed
		goto V
	}
be:
	ee = Fn5929(m, f, g)
	a = m.M
	q = ee
	goto V
W:
	if b2 == 0 {
		goto bf
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b2)+12))
	if eg != 0 {
		eh = Fn5928(m, f, e)
		a = m.M
		v = eh
		goto X
	}
bf:
	ei = Fn5929(m, f, e)
	a = m.M
	v = ei
	goto X
bd:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b6 {
		goto Y
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b7
	if b7 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto Z
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Z:
	if b5 != 0 {
		d = e
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ca {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ca + 1
bg:
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		d = g
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		d = g
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = g
	goto m
N:
	if ce == 0 {
		goto bh
	}
	ek = *(*int32)(unsafe.Add(a, uint32(ce)+12))
	if ek != 0 {
		el = Fn5928(m, f, d)
		a = m.M
		w = el
		goto O
	}
bh:
	em = Fn5929(m, f, d)
	a = m.M
	w = em
	goto O
aY:
	aR = 0
	en = m.Env.PyObject_SetItem(m, f, h, w)
	a = m.M
	if !(aR <= en) {
		W = aR
		X = d
		K = w
		Y = h
		Z = 322
		aa = g
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ch {
		goto aa
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ci
	if ci != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
aa:
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = cj + 1
bi:
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto ab
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eo = m.G34
	ep = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[38])))
	if cm != eo {
		goto bj
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if av&1 == 0 {
		goto bk
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < co {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = co + 1
bl:
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[39])))
	H = er
	n = d
	aw = av
bm:
	if aw&1 == 0 {
		goto bn
	}
	ct = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ct {
		ax = H
		V = n
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ct + 1
	ax = H
	V = n
ac:
	cy = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cy {
		goto ad
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cz
	if cz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ad:
	cA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cA {
		goto ae
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cB
	if cB != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	cC = m.Env.PyLong_FromSsize_t(m, ap)
	a = m.M
	if cC != 0 {
		C = cC
		e = ax
		h = d
		l = g
		goto aR
	}
	goto aT
f:
	if I != 0 {
		ax = I
		V = J
		goto ac
	}
	W = aR
	X = d
	K = J
	Y = d
	Z = 324
	aa = g
	goto k
bo:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cu != 0 {
		goto bp
	}
	cx = cw
bq:
	eL = m.Env.PyLong_FromLong(m, cx+1)
	a = m.M
	I = eL
	J = n
	goto f
br:
	eI = m.G33
	if cr != eI {
		goto bs
	}
	eY = *(*float64)(unsafe.Add(a, uint32(j)+8))
	eJ = m.Env.PyFloat_FromDouble(m, base.F64_add(eY, float64(1)))
	a = m.M
	I = eJ
	J = j
	goto f
n:
	if j != 0 {
		goto bt
	}
	cD = d
	cE = 324
	goto J
bj:
	ex = m.G33
	if cm != ex {
		goto bu
	}
	db = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ey = m.Env.PyFloat_FromDouble(m, base.F64_add(db, db))
	a = m.M
	j = ey
	goto n
bk:
	if av&-8 != 8 {
		goto bv
	}
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if av&2 != 0 {
		goto bw
	}
	cq = cp
bx:
	es = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(cq)<<1)
	a = m.M
	j = es
	goto n
bv:
	et = m.G34
	eu = *(*int32)(unsafe.Add(a, uint32(et)+48))
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+8))
	ew = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, cn, d)
	a = m.M
	j = ew
	goto n
bw:
	cq = 0 - cp
	goto bx
bu:
	ez = m.Env.PyNumber_Multiply(m, cn, d)
	a = m.M
	j = ez
	goto n
bt:
	cr = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eA = m.G34
	eB = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[39])))
	if cr != eA {
		goto br
	}
	eC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	H = cs
	n = j
	aw = eC
	goto bm
bn:
	cu = aw & 2
	cv = int32(uint32(aw) >> 3)
	if cv == 1 {
		goto bo
	}
	if cv != 2 {
		goto by
	}
	eU = int64(*(*uint32)(unsafe.Add(a, uint32(n)+16)))
	eV = int64(*(*uint32)(unsafe.Add(a, uint32(n)+12)))
	c8 = eU<<30 | eV
	if cu != 0 {
		goto bz
	}
	c9 = c8
bA:
	eD = m.Env.PyLong_FromLongLong(m, c9+1)
	a = m.M
	I = eD
	J = n
	goto f
by:
	eE = m.G34
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+48))
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.T0[eG].(func(*base.Module, int32, int32) int32)(m, n, H)
	a = m.M
	I = eH
	J = n
	goto f
bz:
	c9 = 0 - c8
	goto bA
bs:
	eK = m.Env.PyNumber_Add(m, j, cs)
	a = m.M
	I = eK
	J = j
	goto f
bp:
	cx = 0 - cw
	goto bq
}
func Fn6557(m *base.Module) int32 {
	a := m.M
	var aL, b, T, c, F, aM, aN, aO, aP, aQ, U, w, aR, V, aS, aT int32
	var aU, aV, W, G, aW, aX, aY, aZ, a0, X, H, a1, a2, a3, a4, a5 int32
	var Y, I, a6, a7, a8, a9, ba, Z, d, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, aa, J, bu, bv int32
	var bw, bx, by, ab, K, bz, bA, bB, bC, bD, ac, L, bE, bF, bG, bH int32
	var bI, ad, N, bJ, bK, bL, bM, bN, ae, r, bO, bP, bQ, bR, bS, bT int32
	var bU, af, s, bV, bW, bX, bY, bZ, b0, b1, ag, x, b2, b3, b4, b5 int32
	var b6, b7, ah, y, b8, b9, ca, cb, cc, cd, ai, i, ce, cf, cg, ch int32
	var ci, cj, ck, cl, cm, aj, z, cn, co, cp, cq, cr, cs, ak, A, ct int32
	var cu, cv, cw, cx, cy, al, o, cz, cA, cB, cC, cD, cE, cF, cG, am int32
	var O, cH, cI, cJ, cK, cL, an, j, cM, cN, cO, cP, cQ, cR, cS, cT int32
	var cU, ao, t, cV, cW, cX, cY, cZ, c0, c1, ap, P, c2, c3, c4, c5 int32
	var c6, aq, p, c7, c8, c9, da, db, dc, dd, ar, B, de, df, dg, dh int32
	var di, dj, as, g, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, at int32
	var C, dv, dw, dx, dy, dz, dA, au, u, dB, dC, dD, dE, dF, dG, dH int32
	var av, D, dI, dJ, dK, dL, dM, dN, aw, k, dO, dP, dQ, dR, dS, dT int32
	var dU, dV, dW, ax, l, dX, dY, dZ, d0, d1, d2, d3, d4, d5, ay, f int32
	var d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh, ei, az, n, ej int32
	var ek, el, em, en, eo, ep, eq, er, aA, h, es, et, eu, ev, ew, ex int32
	var ey, ez, eA, eB, aB, q, eC, eD, eE, eF, eG, eH, eI, eJ, aC, e int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, aD, E, e2, e3, e4, e5, e6, e7, aE, v, e8, e9, fa, fb int32
	var fc, fd, fe, aF, aG, aH, R, aI, S, aJ, aK, Q int32
	var ff, fg int64
	aL = m.G0
	b = aL - 224
	m.G0 = b
	T = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		Q = T
		goto b
	}
	F = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[45])))
	aP = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[46])))
	aQ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[47])))
	U = Fn6579(m, b+156, b+160, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[48]))) = U
	if U == 0 {
		goto a
	}
	w = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aR
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = V
	aS = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[45])))
	aU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[51])))
	aV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	W = Fn6579(m, b+152, b+160, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[53]))) = W
	if W == 0 {
		goto a
	}
	G = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[45])))
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[57])))
	X = Fn6579(m, b+148, b+160, aY, aZ, a0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[58]))) = X
	if X == 0 {
		goto a
	}
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[45])))
	a4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[61])))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	Y = Fn6579(m, b+144, b+160, a3, a4, a5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[63]))) = Y
	if Y == 0 {
		goto a
	}
	I = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[45])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[65])))
	ba = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[66])))
	Z = Fn6579(m, b+140, b+160, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[67]))) = Z
	if Z == 0 {
		goto a
	}
	d = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	bs = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[84])))
	bt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	aa = Fn6579(m, b+136, b+160, br, bs, bt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = aa
	if aa == 0 {
		goto a
	}
	J = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	ab = Fn6579(m, b+132, b+160, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[91]))) = ab
	if ab == 0 {
		goto a
	}
	K = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	bC = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[93])))
	bD = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[94])))
	ac = Fn6579(m, b+128, b+160, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[95]))) = ac
	if ac == 0 {
		goto a
	}
	L = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[45])))
	bH = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[97])))
	bI = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[94])))
	ad = Fn6579(m, b+124, b+160, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[98]))) = ad
	if ad == 0 {
		goto a
	}
	N = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[45])))
	bM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[100])))
	bN = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[94])))
	ae = Fn6579(m, b+120, b+160, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[101]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[45])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[105])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	af = Fn6579(m, b+116, b+160, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[107]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[109])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	ag = Fn6579(m, b+112, b+160, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111]))) = ag
	if ag == 0 {
		goto a
	}
	x = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[115])))
	ah = Fn6579(m, b+108, b+160, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[116]))) = ah
	if ah == 0 {
		goto a
	}
	y = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[45])))
	cc = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[118])))
	cd = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[119])))
	ai = Fn6579(m, b+104, b+160, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[120]))) = ai
	if ai == 0 {
		goto a
	}
	i = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	cl = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[124])))
	cm = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[125])))
	aj = Fn6579(m, b+100, b+160, ck, cl, cm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[126]))) = aj
	if aj == 0 {
		goto a
	}
	z = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[45])))
	cr = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[128])))
	cs = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[129])))
	ak = Fn6579(m, b+96, b+160, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130]))) = ak
	if ak == 0 {
		goto a
	}
	A = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[45])))
	cx = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	cy = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	al = Fn6579(m, b+92, b+160, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134]))) = al
	if al == 0 {
		goto a
	}
	o = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	cG = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	am = Fn6579(m, b+88, b+160, cE, cF, cG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139]))) = am
	if am == 0 {
		goto a
	}
	O = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[45])))
	cK = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	cL = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[142])))
	an = Fn6579(m, b+84, b+160, cJ, cK, cL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[143]))) = an
	if an == 0 {
		goto a
	}
	j = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45])))
	cT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	ao = Fn6579(m, b+80, b+160, cS, cT, cU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))) = ao
	if ao == 0 {
		goto a
	}
	t = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[45])))
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[152])))
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[153])))
	ap = Fn6579(m, b+76, b+160, cZ, c0, c1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[154]))) = ap
	if ap == 0 {
		goto a
	}
	P = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c3
	c4 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	c5 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[156])))
	c6 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[157])))
	aq = Fn6579(m, b+72, b+160, c4, c5, c6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[158]))) = aq
	if aq == 0 {
		goto a
	}
	p = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	ff = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+172)) = base.I64_rotl(ff, int64(32))
	db = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[45])))
	dc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	dd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[163])))
	ar = Fn6579(m, b+68, b+160, db, dc, dd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[164]))) = ar
	if ar == 0 {
		goto a
	}
	B = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = de
	df = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[45])))
	di = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[166])))
	dj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[167])))
	as = Fn6579(m, b+64, b+160, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[45])))
	ds = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[172])))
	dt = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[173])))
	du = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = du
	at = Fn6579(m, b+60, b+160, dr, ds, dt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[175]))) = at
	if at == 0 {
		goto a
	}
	C = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[45])))
	dz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	dA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	au = Fn6579(m, b+56, b+160, dy, dz, dA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179]))) = au
	if au == 0 {
		goto a
	}
	u = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45])))
	dG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[182])))
	dH = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[183])))
	av = Fn6579(m, b+52, b+160, dF, dG, dH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[184]))) = av
	if av == 0 {
		goto a
	}
	D = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	dM = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[89])))
	dN = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[187])))
	aw = Fn6579(m, b+48, b+160, dL, dM, dN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[188]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[45])))
	dV = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[192])))
	dW = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[193])))
	ax = Fn6579(m, b+44, b+160, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d0
	d1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = d1
	d2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105])))
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[198])))
	ay = Fn6579(m, b+40, b+160, d3, d4, d5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[199]))) = ay
	if ay == 0 {
		goto a
	}
	f = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = d6
	d7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = d9
	ea = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eb
	ec = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45])))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	az = Fn6579(m, b+36, b+160, eg, eh, ei, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204]))) = az
	if az == 0 {
		goto a
	}
	n = m.G1
	ej = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ek
	el = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = el
	em = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = em
	en = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = eo
	ep = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	eq = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156])))
	er = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[207])))
	aA = Fn6579(m, b+32, b+160, ep, eq, er, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[208]))) = aA
	if aA == 0 {
		goto a
	}
	h = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = es
	et = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = et
	eu = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ey
	ez = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	eA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[166])))
	eB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[210])))
	aB = Fn6579(m, b+28, b+160, ez, eA, eB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[211]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eF
	eG = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[45])))
	eI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[214])))
	eJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[215])))
	aC = Fn6579(m, b+24, b+160, eH, eI, eJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[216]))) = aC
	if aC == 0 {
		goto a
	}
	e = m.G1
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = eQ
	fg = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+188)) = fg
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = eR
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = eT
	eU = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	e0 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
	aD = Fn6579(m, b+20, b+160, eZ, e0, e1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228]))) = aD
	if aD == 0 {
		goto a
	}
	E = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[45])))
	e6 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[177])))
	e7 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[230])))
	aE = Fn6579(m, b+16, b+160, e5, e6, e7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[231]))) = aE
	if aE == 0 {
		goto a
	}
	v = m.G1
	e8 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = fb
	fc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	fd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[182])))
	fe = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[233])))
	aF = Fn6579(m, b+12, b+160, fc, fd, fe, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[234]))) = aF
	if aF == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		Q = 0
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	R = 0
	if aH == R {
		aK = R
		goto c
	}
	Q = R
b:
	m.G0 = b + 224
	return Q
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aK
	goto b
a:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		Q = T
		goto b
	}
	S = -1
	aJ = aI + S
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		Q = S
		goto b
	}
	aK = S
	goto c
}
func Fn7619(m *base.Module, l0 int32) int32 {
	a := m.M
	var cD, d, cE, aB, cF, cG, cH, aC, aD, O, Z, aE, aF, aG, aH, aI int32
	var aJ, aa, cI, cJ, cK, cL, ab, aK, ac, aL, cM, aM, ad, cN, aN, cO int32
	var aO, aP, aQ, aR, aS, aT, aU, ae, i, D, aV, aW, af, cP, cQ, x int32
	var P, s, cR, cS, aX, aY, cT, aZ, a0, ag, E, cU, cV, ah, Q, ai int32
	var aj, R, S, ak, T, al, am, cW, cX, a1, a2, U, cY, V, a3, a4 int32
	var cZ, a5, a6, c0, n, a7, c1, a8, c2, a9, c3, ba, c4, bb, c5, bc int32
	var c6, bd, c7, be, bf, bg, an, c8, c9, da, bh, db, bi, F, bj, bk int32
	var bl, bm, dc, dd, bn, de, df, dg, dh, ao, di, dj, dk, dl, ap, dm int32
	var dn, bo, do, dp, l, aq, dq, bp, bq, dr, ds, dt, du, dv, dw, dx int32
	var ar, y, br, bs, dy, dz, dA, bt, bu, W, dB, dC, z, bv, dD, dE int32
	var dF, bw, bx, by, dG, bz, dH, t, bA, dI, bB, A, dJ, dK, dL, bC int32
	var bD, bE, bF, bG, dM, j, dN, u, bH, dO, bI, B, dP, dQ, dR, bJ int32
	var bK, bL, bM, G, dS, dT, dU, dV, o, dW, dX, as, bN, bO, bP, dY int32
	var dZ, d0, bQ, bR, bS, H, d1, d2, d3, d4, v, d5, bT, d6, d7, d8 int32
	var bU, bV, bW, I, d9, ea, eb, ec, w, ed, bX, ee, ef, eg, bY, bZ int32
	var b0, eh, ei, J, ej, ek, C, b1, b2, b3, b4, el, em, en, b5, b6 int32
	var k, b7, at, b8, eo, ep, eq, b9, ca, er, es, et, au, K, eu, ev int32
	var ew, ex, p, ey, L, cb, ez, eA, eB, cc, cd, h, N, ce, eC, eD int32
	var eE, cf, eF, eG, eH, cg, eI, eJ, eK, ch, eL, eM, eN, ci, eO, eP int32
	var eQ, cj, ck, q, r, cl, cm, g, e, f, cn, co, X, cp, cq, cr int32
	var av, aw, cs, ct, eR, eS, eT, ax, ay, cu, cv, cw, cx, b, c, eU int32
	var cy, eV, eW, az, cz, Y, eX, cA, cB, eY, eZ, e0, e1, e2, e3, cC int32
	var aA int32
	_, _, _, _, _ = cM, dW, d5, ed, ey
	cD = m.G0
	d = cD - 256
	m.G0 = d
	cE = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[235])))
	if aB == 0 {
		goto B
	}
	if aB != l0 {
		goto C
	}
	aA = 0
i:
	m.G0 = d + 256
	return aA
B:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aC {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC + 1
D:
	aD = m.G1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[235]))) = l0
	O = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[236]))) = O
	Z = 0
	if O != 0 {
		goto E
	}
	b = Z
	c = 1
a:
	eU = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[235])))
	if cy == 0 {
		goto F
	}
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[236])))
	if b^1|base.B2i32(eW == 0) != 0 {
		Y = cy
		goto G
	}
	az = m.G1
	Fn7631(m, az+18642, c, az+1963)
	a = m.M
	cz = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[235])))
	if cz == 0 {
		goto d
	}
	Y = cz
G:
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[235]))) = 0
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto d
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
d:
	e2 = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[235])))
	if e3 != 0 {
		goto H
	}
	cC = -1
I:
	aA = cC
	goto i
C:
	cF = m.G1
	cG = m.G6
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	m.Env.PyErr_SetString(m, cH, cF+89739)
	a = m.M
	aA = -1
	goto i
E:
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
J:
	aF = m.G1
	aG = m.Env.PyImport_AddModuleRef(m, aF+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237]))) = aG
	if aG == 0 {
		b = Z
		c = 1
		goto a
	}
	aH = m.G1
	aI = m.Env.PyImport_AddModuleRef(m, aH+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[238]))) = aI
	if aI == 0 {
		b = Z
		c = 1
		goto a
	}
	aJ = 0
	aa = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[235])))
	cJ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[237])))
	cK = m.Env.PyObject_SetAttrString(m, cI, aa+76223, cJ)
	a = m.M
	if !(aJ <= cK) {
		b = aJ
		c = 1
		goto a
	}
	cL = m.G7
	ab = *(*int32)(unsafe.Add(a, uint32(cL)))
	if ab&-65536 == 51314688 {
		goto K
	}
	aK = 16
	*(*int32)(unsafe.Add(a, uint32(d+32))) = int32(uint32(ab) >> 24)
	*(*int32)(unsafe.Add(a, uint32(d+36))) = int32(uint32(ab)>>(uint(aK)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 64424509443
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 18647
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ac + 49329
	aL = d + 48
	cM = m.Env.PyOS_snprintf(m, aL, int32(200), ac+66380, d+aK)
	a = m.M
	aM = 1
	ad = 0
	cN = m.Env.PyErr_WarnEx(m, ad, aL, aM)
	a = m.M
	if cN < ad {
		b = ad
		c = aM
		goto a
	}
K:
	aN = 0
	cO = m.G1
	aO = m.Env.PyTuple_New(m, aN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[239]))) = aO
	if aO == 0 {
		b = aN
		c = 1
		goto a
	}
	aP = 0
	aQ = m.G1
	aR = m.Env.PyBytes_FromStringAndSize(m, aQ+95378, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[240]))) = aR
	if aR == 0 {
		b = aP
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+95378, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[241]))) = aU
	if aU == 0 {
		b = aS
		c = 1
		goto a
	}
	ae = 0
	i = m.Env.PyBytes_FromStringAndSize(m, ae, int32(3131))
	a = m.M
	if i == ae {
		b = ae
		c = 1
		goto a
	}
	D = i + 16
	aV = 0
	aW = aV
	af = aV
L:
	cP = m.G1
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP+407184+af))))
	x = aW
	P = cQ | 65280
	s = af + 1
M:
	if P&1 == 0 {
		goto N
	}
	cR = m.G1
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(cR+407184+s))))
	*(*uint8)(unsafe.Add(a, uint32(D+x))) = uint8(cS)
	aX = 1
	R = x + aX
	S = s + aX
O:
	if 3131 <= uint32(R) {
		goto P
	}
	if P&512 == 0 {
		aW = R
		af = S
		goto L
	}
	x = R
	P = int32(uint32(P) >> 1)
	s = S
	goto M
P:
	if S != 1969 {
		goto Q
	}
	ak = 0
	T = ak
	al = ak
	am = ak
R:
	cW = m.G1
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(cW+406912+T))))
	a1 = cX & 2047
	a2 = 0
	U = m.Env.PyUnicode_DecodeUTF8(m, D+al, a1, a2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = U
	if U == a2 {
		V = U
		goto j
	}
	if uint32(am) < 17 {
		V = U
		goto j
	}
	m.Env.PyUnicode_InternInPlace(m, d+48)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(d)+48))
	V = cY
j:
	if V != 0 {
		goto S
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	b = 0
	c = 1
	goto a
N:
	aY = s + 2
	cT = m.G1
	aZ = cT + 407184 + s
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(aZ))))
	ag = a0 & 255
	E = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	if a0 <= -1 {
		goto T
	}
	ah = aY
	Q = E
	ai = ag
k:
	aj = Q + 3
	if aj == 0 {
		goto U
	}
	base.MemoryCopy(m, D+x, D+(x-(ai+Q))+-3, aj)
U:
	R = aj + x
	S = ah
	goto O
T:
	if !(base.I32_extend8_s(E) < 0) {
		ah = aY
		Q = E & 31
		ai = E<<2&384 + ag
		goto k
	}
	cU = m.G1
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(cU+407184+s+2))))
	ah = s + 3
	Q = cV
	ai = E<<7&16256 + ag
	goto k
l:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	b = cw
	c = cx
	goto a
Q:
	eR = m.G1
	eS = m.G6
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	m.Env.PyErr_SetString(m, eT, eR+64509)
	a = m.M
	ax = 1
	ay = 0
	cu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cu {
		b = ay
		c = ax
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cv
	if cv != 0 {
		b = ay
		c = ax
		goto a
	}
	cw = ay
	cx = ax
	goto l
V:
	c0 = m.G1
	n = D + a5
	a7 = m.Env.PyBytes_FromStringAndSize(m, n, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[242]))) = a7
	if a7 == 0 {
		goto e
	}
	c1 = m.G1
	a8 = m.Env.PyBytes_FromStringAndSize(m, n+2, int32(22))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[243]))) = a8
	if a8 == 0 {
		goto e
	}
	c2 = m.G1
	a9 = m.Env.PyBytes_FromStringAndSize(m, n+24, int32(23))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[244]))) = a9
	if a9 == 0 {
		goto e
	}
	c3 = m.G1
	ba = m.Env.PyBytes_FromStringAndSize(m, n+47, int32(24))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[245]))) = ba
	if ba == 0 {
		goto e
	}
	c4 = m.G1
	bb = m.Env.PyBytes_FromStringAndSize(m, n+71, int32(48))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[246]))) = bb
	if bb == 0 {
		goto e
	}
	c5 = m.G1
	bc = m.Env.PyBytes_FromStringAndSize(m, n+119, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[247]))) = bc
	if bc == 0 {
		goto e
	}
	c6 = m.G1
	bd = m.Env.PyBytes_FromStringAndSize(m, n+123, int32(36))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[248]))) = bd
	if bd == 0 {
		goto e
	}
	c7 = m.G1
	be = m.Env.PyBytes_FromStringAndSize(m, n+159, int32(38))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[249]))) = be
	if be == 0 {
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	an = 144
W:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+895124+an)))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		goto g
	}
	bh = an + 4
	if bh != 436 {
		an = bh
		goto W
	}
	db = m.G8
	*(*int32)(unsafe.Add(a, uint32(d))) = db
	bi = 1
	F = m.Env.PyTuple_Pack(m, bi, d)
	a = m.M
	if F == 0 {
		goto X
	}
	bj = m.G1
	bk = Fn7620(m, 0, bj+750160, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[250]))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		bn = bk
		goto Y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Z:
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[250])))
	bn = dd
Y:
	if bn != 0 {
		goto n
	}
X:
	de = m.Env.PyErr_Occurred(m)
	a = m.M
	if de == 0 {
		goto n
	}
	b = bi
	c = 1
	goto a
S:
	cZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(cZ+895124+T+144))) = V
	a5 = al + a1
	a6 = am + 1
	if a6 != 65 {
		T = T + 4
		al = a5
		am = a6
		goto R
	}
	goto V
e:
	av = 1
	aw = 0
	cs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cs {
		b = aw
		c = av
		goto a
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ct
	if ct == 0 {
		cw = aw
		cx = av
		goto l
	}
	b = aw
	c = av
	goto a
n:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		goto c
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[251])))
	if dh == 0 {
		goto aa
	}
	ao = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[235])))
	dj = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[252])))
	dk = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[253])))
	dl = m.Env.PyObject_SetAttr(m, di, dj, dk)
	a = m.M
	if dl < 0 {
		goto c
	}
aa:
	ap = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ap == 0 {
		goto c
	}
	dm = m.G1
	dn = m.Env.PyDict_GetItemString(m, ap, dm+18647)
	a = m.M
	if dn != 0 {
		goto ab
	}
	bo = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[235])))
	dp = m.Env.PyDict_SetItemString(m, ap, bo+18647, do)
	a = m.M
	if dp < 0 {
		goto c
	}
ab:
	l = m.G1
	aq = m.G9
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[254]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[255]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[256]))) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[257]))) = l + 895516
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258]))) = l + 895492
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259]))) = l + 895440
	dq = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dq
	bp = 1
	bq = m.Env.PyTuple_FromArray(m, d+48, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[260]))) = bq
	if bq != 0 {
		goto ac
	}
	b = bp
	c = 1
	goto a
c:
	cr = 1
	b = cr
	c = cr
	goto a
ac:
	dr = Fn7621(m)
	a = m.M
	if dr < 0 {
		goto c
	}
	ds = Fn7622(m)
	a = m.M
	if ds < 0 {
		goto c
	}
	dt = Fn7623(m)
	a = m.M
	if dt < 0 {
		goto c
	}
	du = Fn7624(m)
	a = m.M
	if du < 0 {
		goto c
	}
	dv = Fn7625(m)
	a = m.M
	if dv < 0 {
		goto c
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[261])))
	ar = 0
	y = Fn7626(m, dx, ar, ar)
	a = m.M
	if y == ar {
		goto c
	}
	br = 0
	bs = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[236])))
	dz = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[261])))
	dA = m.Env.PyDict_SetItem(m, dy, dz, y)
	a = m.M
	if br <= dA {
		goto ad
	}
	g = y
	e = 1
	f = br
b:
	cn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cn {
		goto o
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = co
	if co != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	X = 1
	if f == 0 {
		b = X
		c = e
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cp {
		b = X
		c = e
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cq
	if cq != 0 {
		b = X
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = X
	c = e
	goto a
ad:
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bt {
		goto p
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	W = 0
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[262])))
	z = Fn7626(m, dC, W, W)
	a = m.M
	if z == 0 {
		b = 1
		c = 2
		goto a
	}
	bv = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[236])))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[262])))
	dF = m.Env.PyDict_SetItem(m, dD, dE, z)
	a = m.M
	if !(0 <= dF) {
		g = z
		e = 2
		f = W
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	by = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dG
	bz = 1
	dH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[264])))
	t = Fn7626(m, dH, d+48, bz)
	a = m.M
	if t == 0 {
		b = bz
		c = 3
		goto a
	}
	bA = 3
	dI = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[263])))
	A = Fn7627(m, t, bB)
	a = m.M
	if A == 0 {
		g = t
		e = bA
		f = W
		goto b
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[236])))
	dL = m.Env.PyDict_SetItem(m, dK, bB, A)
	a = m.M
	if !(0 <= dL) {
		g = t
		e = bA
		f = A
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	bE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	bG = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dM
	j = 1
	dN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[266])))
	u = Fn7626(m, dN, d+48, j)
	a = m.M
	if u == 0 {
		b = j
		c = 4
		goto a
	}
	bH = 4
	dO = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[265])))
	B = Fn7627(m, u, bI)
	a = m.M
	if B == 0 {
		g = u
		e = bH
		f = 0
		goto b
	}
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[236])))
	dR = m.Env.PyDict_SetItem(m, dQ, bI, B)
	a = m.M
	if dR < 0 {
		g = u
		e = bH
		f = B
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bK
	if bK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	bL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	G = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[267])))
	dT = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
	dU = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[236])))
	dV = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[269])))
	o = Fn7628(m, G+750096, dS, 0, dT, dU, dV)
	a = m.M
	if o == 0 {
		b = j
		c = 8
		goto a
	}
	dW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, o)
	a = m.M
	dX = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = as
	bN = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bN + 1
ae:
	bO = 0
	bP = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[236])))
	dZ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[267])))
	d0 = m.Env.PyDict_SetItem(m, dY, dZ, o)
	a = m.M
	if !(bO <= d0) {
		g = o
		e = 8
		f = bO
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	bS = 0
	H = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[270])))
	d2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[268])))
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[236])))
	d4 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[271])))
	v = Fn7628(m, H+750112, d1, bS, d2, d3, d4)
	a = m.M
	if v == 0 {
		b = j
		c = 91
		goto a
	}
	d5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, v)
	a = m.M
	bT = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[236])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[270])))
	d8 = m.Env.PyDict_SetItem(m, d6, d7, v)
	a = m.M
	if !(0 <= d8) {
		g = v
		e = 91
		f = bS
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bW = 0
	I = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[272])))
	ea = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[268])))
	eb = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[236])))
	ec = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[273])))
	w = Fn7628(m, I+750128, d9, bW, ea, eb, ec)
	a = m.M
	if w == 0 {
		b = j
		c = 110
		goto a
	}
	ed = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, w)
	a = m.M
	bX = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[236])))
	ef = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[272])))
	eg = m.Env.PyDict_SetItem(m, ee, ef, w)
	a = m.M
	if !(0 <= eg) {
		g = w
		e = 110
		f = bW
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bY {
		goto x
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bZ
	if bZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	b0 = 118
	eh = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[265])))
	J = Fn7629(m, ei)
	a = m.M
	if J == 0 {
		b = j
		c = b0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ek
	C = Fn7630(m, J, d+52, -2147483647)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b1 {
		goto y
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b2
	if b2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
y:
	if C == 0 {
		b = j
		c = b0
		goto a
	}
	b3 = 0
	b4 = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[236])))
	em = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[274])))
	en = m.Env.PyDict_SetItem(m, el, em, C)
	a = m.M
	if !(b3 <= en) {
		g = C
		e = 118
		f = b3
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < b5 {
		goto z
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = b6
	if b6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		b = j
		c = 122
		goto a
	}
	b7 = 0
	at = 122
	b8 = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[275])))
	ep = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[276])))
	eq = m.Env.PyDict_SetItem(m, k, eo, ep)
	a = m.M
	if eq < b7 {
		g = k
		e = at
		f = b7
		goto b
	}
	b9 = 0
	ca = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[277])))
	es = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[278])))
	et = m.Env.PyDict_SetItem(m, k, er, es)
	a = m.M
	if et < b9 {
		g = k
		e = at
		f = b9
		goto b
	}
	au = 0
	K = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[279])))
	ev = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[268])))
	ew = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[236])))
	ex = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[280])))
	p = Fn7628(m, K+750144, eu, au, ev, ew, ex)
	a = m.M
	if p == au {
		g = k
		e = at
		f = au
		goto b
	}
	ey = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+76)) = k
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < L {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L + 1
	if L == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	cb = m.G1
	ez = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[236])))
	eA = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[279])))
	eB = m.Env.PyDict_SetItem(m, ez, eA, p)
	a = m.M
	if 0 <= eB {
		goto af
	}
	q = 122
	r = p
f:
	cl = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cl {
		b = j
		c = q
		goto a
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cm
	if cm != 0 {
		b = j
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	b = j
	c = q
	goto a
af:
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto A
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto c
	}
	N = 1
	ce = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[281])))
	eD = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[282])))
	eE = m.Env.PyDict_SetItem(m, h, eC, eD)
	a = m.M
	if eE < 0 {
		q = N
		r = h
		goto f
	}
	cf = m.G1
	eF = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[283])))
	eG = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[284])))
	eH = m.Env.PyDict_SetItem(m, h, eF, eG)
	a = m.M
	if eH < 0 {
		q = N
		r = h
		goto f
	}
	cg = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[285])))
	eJ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[286])))
	eK = m.Env.PyDict_SetItem(m, h, eI, eJ)
	a = m.M
	if eK < 0 {
		q = N
		r = h
		goto f
	}
	ch = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[287])))
	eM = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[288])))
	eN = m.Env.PyDict_SetItem(m, h, eL, eM)
	a = m.M
	if eN < 0 {
		q = N
		r = h
		goto f
	}
	ci = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[236])))
	eP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[289])))
	eQ = m.Env.PyDict_SetItem(m, eO, eP, h)
	a = m.M
	if eQ < 0 {
		q = N
		r = h
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cj {
		goto d
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ck
	if ck != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto d
F:
	eY = m.Env.PyErr_Occurred(m)
	a = m.M
	if eY != 0 {
		goto d
	}
	eZ = m.G1
	e0 = m.G3
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	m.Env.PyErr_SetString(m, e1, eZ+18642)
	a = m.M
	goto d
H:
	cC = 0
	goto I
}
func Fn8593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b7, b, b8, af, ag, aE, ah, b9, ca, q, U, cb, cc, cd, V int32
	var aF, g, ce, u, cf, cg, W, ch, ci, cj, aG, aH, ai, ck, cl, cm int32
	var cn, aI, h, co, cp, cq, cr, cs, aj, aJ, aK, aL, aM, ct, aN, cu int32
	var ak, l, cv, cw, c, v, aO, aP, aQ, cx, cy, w, x, aR, aS, al int32
	var am, aT, aU, n, X, Y, i, an, cz, cA, r, aV, Z, aW, aX, aY int32
	var aZ, a0, a1, a2, a3, a4, a5, a6, cB, ao, a7, cC, cD, a8, cE, ap int32
	var cF, y, a9, ba, cG, cH, cI, bb, bc, bd, be, o, cJ, aq, bf, aa int32
	var cK, cL, cM, bg, f, bh, bi, cN, bj, ar, ab, cO, cP, cQ, bk, j int32
	var as, cR, cS, bl, cT, cU, at, bm, bn, bo, bp, bq, br, bs, au, cV int32
	var d, ac, bt, bu, cW, bv, bw, bx, t, av, z, A, aw, by, cX, bz int32
	var bA, bB, cY, bC, bD, bE, bF, bG, bH, bI, cZ, c0, B, bJ, bK, bL int32
	var bM, bN, bO, bP, bQ, c1, c2, c3, bR, bS, e, bT, bU, ax, ay, az int32
	var aA, aB, C, D, E, F, G, bV, bW, s, H, I, J, bX, bY, K int32
	var L, N, bZ, b0, O, ad, b1, aC, P, Q, R, b2, b3, p, k, ae int32
	var b4, b5, b6, S, T int32
	var c4 int64
	_, _ = cd, cj
	aD = 0
	b7 = m.G0
	b = b7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aD
	b8 = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(b8)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == aD {
		goto s
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 76770
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 95378
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, W+94797, b)
	a = m.M
b:
	b6 = m.G1
	Fn8530(m, b6+76765, 389, b6+3810)
	a = m.M
	S = 0
	T = b
d:
	m.G0 = T + 80
	return S
c:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if ae == 0 {
		S = p
		T = k
		goto d
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b4 {
		S = p
		T = k
		goto d
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b5
	if b5 != 0 {
		S = p
		T = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	S = p
	T = k
	goto d
i:
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		p = Q
		k = R
		goto c
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b3
	if b3 != 0 {
		p = Q
		k = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	p = Q
	k = R
	goto c
e:
	b1 = m.G1
	Fn8530(m, b1+76765, ad, b1+3810)
	a = m.M
	aC = 0
	if O == aC {
		p = aC
		k = b
		goto c
	}
	P = O
	Q = aC
	R = b
	goto i
j:
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		O = K
		ad = L
		goto e
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		O = K
		ad = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	ad = L
	goto e
f:
	if s == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	if J == 0 {
		O = H
		ad = I
		goto e
	}
	K = H
	L = I
	N = J
	goto j
l:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		s = C
		H = D
		I = E
		J = G
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		s = C
		H = D
		I = E
		J = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	s = C
	H = D
	I = E
	J = G
	goto f
u:
	if aA == 0 {
		s = ax
		H = ay
		I = az
		J = aB
		goto f
	}
	C = ax
	D = ay
	E = az
	F = aA
	G = aB
	goto l
v:
	bU = 0
	C = bU
	D = ar
	E = bj
	F = f
	G = bU
	goto l
a:
	bT = m.G1
	Fn8530(m, bT+76765, e, bT+3810)
	a = m.M
	p = 0
	k = b
	goto c
w:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ax = 0
	ay = 0
	az = 395
	aA = f
	aB = j
	goto u
y:
	c1 = m.G1
	c2 = m.G28
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+50295)
	a = m.M
	goto w
z:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	e = bP
	goto a
m:
	cJ = m.G1
	aq = 0
	bf = 395
	aa = m.Env.PyObject_Repr(m, o)
	a = m.M
	if aa == aq {
		K = aq
		L = bf
		N = o
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[291])))
	cL = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cM = m.G20
	if cL == cM {
		f = aa
		goto O
	}
	bg = Fn8594(m, aa, cK)
	a = m.M
	if bg == 0 {
		K = aq
		L = bf
		N = o
		goto j
	}
	f = bg
O:
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto A
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	cN = m.G1
	bj = 395
	ar = 0
	ab = m.Env.PyObject_Repr(m, g)
	a = m.M
	if ab == ar {
		goto v
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[291])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	cQ = m.G20
	if cP == cQ {
		j = ab
		goto P
	}
	bk = Fn8594(m, ab, cO)
	a = m.M
	if bk == 0 {
		goto v
	}
	j = bk
P:
	as = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[292])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cS
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = 25
	bm = cT + cU + at
	bn = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bo = 31
	bp = 2
	bq = 7
	br = bn<<(uint(at)%32)>>(uint(bo)%32) + int32(uint32(bn)>>(uint(bp)%32))&bq | (bl<<(uint(at)%32)>>(uint(bo)%32) + int32(uint32(bl)>>(uint(bp)%32))&bq)
	bs = 4
	if br < bs {
		goto Q
	}
	au = bs
R:
	cV = *(*int32)(unsafe.Add(a, uint32(as+471792+au<<2)))
	d = m.Env.PyUnicode_New(m, bm, cV)
	a = m.M
	if d != 0 {
		goto S
	}
	C = 0
	D = ar
	E = bj
	F = f
	G = j
	goto l
T:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		e = aN
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	be = 391
	if bd == 0 {
		bP = be
		bQ = l
		goto z
	}
	e = be
	goto a
U:
	a8 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[294])))
	ap = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[295])))
	cF = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ap, cF)
	a = m.M
	if y == 0 {
		goto V
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		o = y
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
	o = y
	goto m
g:
	aM = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ct
	aN = 391
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[297])))
	ak = 0
	l = Fn8525(m, cu, b+64, 1, ak, ak)
	a = m.M
	if l == ak {
		e = aN
		goto a
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[296])))
	c = Fn8526(m, l, cw)
	a = m.M
	if c == 0 {
		goto T
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto B
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
W:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G21
	if cx == cy {
		goto X
	}
	n = c
	X = b + 68
	Y = -2147483647
	i = 0
o:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	an = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[300])))
	if r == 0 {
		a3 = n
		a4 = i
		goto Y
	}
	aV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aV {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aV + 1
Z:
	Z = m.Env.PyObject_Vectorcall(m, n, X, Y, r)
	a = m.M
	if i == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if Z != 0 {
		goto aa
	}
	a2 = 0
	a3 = a2
	a4 = a2
Y:
	ax = a3
	ay = c
	az = 393
	aA = a4
	aB = 0
	goto u
E:
	if aL == 0 {
		goto U
	}
	goto g
h:
	aI = 390
	h = m.Env.PyObject_RichCompare(m, g, u, int32(2))
	a = m.M
	if h == 0 {
		e = aI
		goto a
	}
	co = m.G12
	if h == co {
		goto F
	}
	cp = m.G11
	if h == cp {
		goto F
	}
	cq = m.G5
	if h != cq {
		goto ab
	}
F:
	cr = m.G12
	aj = base.B2i32(h == cr)
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	if aj < 0 {
		e = aI
		goto a
	}
	aL = aj
	goto E
ad:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ck = m.G33
	if ai == ck {
		goto h
	}
	cl = m.G34
	if ai != cl {
		goto ae
	}
	if g == u {
		goto g
	}
	goto h
af:
	if q == 0 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto b
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	ce = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[298])))
	cf = m.G5
	if u != cf {
		goto ad
	}
	cg = m.G5
	if g != cg {
		goto h
	}
	goto g
s:
	if l2 != 1 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aF + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	g = V
	goto q
t:
	ah = 0
	b9 = m.G1
	ca = Fn8570(m, l3, l1+l2<<2, b+64, ah, b+52, l2, af, b9+76770, ah)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ca < ah {
		goto af
	}
	if l2 != 0 {
		g = q
		goto q
	}
	if q != 0 {
		g = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 76770
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 95378
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, U+94797, b+32)
	a = m.M
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto t
ae:
	cm = m.G20
	if ai != cm {
		goto h
	}
	if g == u {
		goto g
	}
	cn = m.Env.PyUnicode_Equal(m, g, u)
	a = m.M
	aL = base.B2i32(cn != 0)
	goto E
ab:
	cs = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aj = cs
	goto ac
X:
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
aj:
	al = 2
	am = b + 64
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		n = w
		X = am
		Y = al
		i = x
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		n = w
		X = am
		Y = al
		i = x
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = w
	X = am
	Y = al
	i = x
	goto o
aa:
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
H:
	cB = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[301])))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		P = c
		Q = ao
		R = b
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[301])))
	P = c
	Q = cD
	R = b
	goto i
V:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto I
	}
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, ba, cH)
	a = m.M
	if cI != 0 {
		goto ak
	}
	e = 395
	goto a
I:
	bb = Fn8532(m, ap)
	a = m.M
	if bb != 0 {
		o = bb
		goto m
	}
	e = 395
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
S:
	ac = au >> 1
	bt = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bt&32 == 0 {
		goto al
	}
	if bt&64 != 0 {
		goto am
	}
	bu = 28
an:
	bv = d + bu
ao:
	bw = int32(base.Ui32(int32(2147483647)) >> (uint(ac) % 32))
	if bw < bm {
		goto y
	}
	bx = 0
	t = bx
	av = bx
ap:
	z = *(*int32)(unsafe.Add(a, uint32(b+64+av)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if A == 0 {
		bC = t
		goto aq
	}
	if bw-A < t {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if aw&32 == 0 {
		goto ar
	}
	if aw&64 != 0 {
		goto as
	}
	by = 28
at:
	bz = z + by
au:
	if int32(uint32(aw)>>2)&7 != int32(1)<<(uint(ac)%32) {
		goto av
	}
	bA = A << (uint(ac) % 32)
	if bA == 0 {
		goto r
	}
	base.MemoryCopy(m, int32(int64(bv)+int64(t<<(uint(ac)%32))), bz, bA)
r:
	bC = A + t
aq:
	bD = av + 4
	if bD != 16 {
		t = bC
		av = bD
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bE {
		goto J
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
K:
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cZ = m.G4
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	B = Fn8529(m, c0, b+60, -2147483647, bI)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bL = 395
	if B == 0 {
		e = bL
		goto a
	}
	Fn8592(m, B)
	a = m.M
	bM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bM {
		e = bL
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bN
	bO = 395
	if bN != 0 {
		e = bO
		goto a
	}
	bP = bO
	bQ = B
	goto z
Q:
	au = br
	goto R
al:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bv = cW
	goto ao
am:
	bu = 20
	goto an
ar:
	cX = *(*int32)(unsafe.Add(a, uint32(z)+28))
	bz = cX
	goto au
as:
	by = 20
	goto at
av:
	bB = 0
	cY = m.Env.PyUnicode_CopyCharacters(m, d, t, z, bB, A)
	a = m.M
	if cY < bB {
		goto w
	}
	goto r
	goto r
}
func Fn8719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, dl, b, a2, a3, au, av, a4, aw, a5, ax, a6, dm, dn, a7, X int32
	var a8, Y, do, ay, dp, Z, a9, az, aA, ba, aB, bb, aa, bc, E, dq int32
	var bd, be, dr, ds, dt, c, r, bf, F, bg, du, dv, G, H, bh, bi int32
	var aC, aD, bj, bk, ab, s, y, ac, dw, dx, j, bl, bm, bn, bo, bp int32
	var ad, dy, dz, A, bq, aE, br, bs, bt, dA, z, bu, dB, dC, e, bv int32
	var bw, bx, by, bz, bA, bB, dD, dE, bC, bD, ae, bE, dF, bF, aF, bG int32
	var bH, I, dG, dH, dI, dJ, bI, bJ, bK, dK, dL, dM, af, bL, aG, bM int32
	var bN, aH, bO, J, K, bP, bQ, h, bR, bS, bT, dN, aI, t, L, dO int32
	var dP, bU, bV, bW, bX, bY, k, i, bZ, dQ, dR, aJ, aK, b0, b1, b2 int32
	var b3, B, b4, N, b5, l, b6, b7, b8, b9, ca, cb, cc, dS, dT, d int32
	var cd, aL, ce, cf, cg, ch, ci, cj, ck, f, dU, dV, cl, dW, aM, cm int32
	var dX, aN, cn, aO, n, dY, dZ, d0, d1, d2, ag, co, cp, d3, ah, aP int32
	var cq, cr, cs, ct, cu, O, cv, cw, aQ, aR, aS, d4, d5, aT, cx, d6 int32
	var d7, P, d8, d9, aU, g, cy, cz, Q, ea, eb, u, ec, ed, aV, aW int32
	var cA, cB, cC, cD, cE, R, aX, cF, ee, ef, S, cG, cH, cI, cJ, o int32
	var p, cK, cL, cM, ai, T, aj, aY, cN, cO, cP, cQ, aZ, eg, ak, a0 int32
	var a1, al, cR, v, w, cS, cT, cU, cV, cW, eh, cX, cY, ei, ej, ek int32
	var cZ, U, C, D, c0, c1, c2, c3, q, c4, c5, c6, x, am, c7, c8 int32
	var an, c9, da, ao, db, dc, dd, ap, el, em, en, aq, de, df, ar, dg int32
	var dh, as, di, dj, dk, V int32
	var eo, ep int64
	var W float64
	_, _, _, _, _, _ = dq, dt, dJ, dM, ek, en
	at = 0
	dl = m.G0
	b = dl - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	a2 = m.G1
	eo = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = eo
	ep = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[303])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ep
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == at {
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au < 0 {
		goto l
	}
	if au == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 60250
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 24961
	dq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ad
	}
	bd = E + 7248
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 2 {
		goto af
	}
	be = 3
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, E+94797, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ar == 0 {
		goto m
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < dg {
		goto m
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = dh
	if dh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
m:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if as == 0 {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < di {
		goto n
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dj
	if dj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
n:
	dk = m.G1
	Fn8610(m, dk+60225, 353, dk+2627)
	a = m.M
	V = 0
f:
	m.G0 = b + 144
	return V
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq == 0 {
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < de {
		goto e
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = df
	if df != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = dd
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap + 60250
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ap + 24961
	el = m.G10
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_Format(m, em, ap+94797, b+80)
	a = m.M
	goto l
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bf + 1
ah:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bg + 1
ai:
	du = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dv = m.G21
	if du == dv {
		goto aj
	}
	ab = b + 132
	s = 0
	y = c
	ac = -2147483646
o:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = s
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dx
	j = Fn8622(m, y, ab, ac)
	a = m.M
	if s == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j != 0 {
		goto ak
	}
	cZ = 0
al:
	U = r
	C = 0
	D = cZ
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < c0 {
		goto E
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = c1
	if c1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
E:
	if C == 0 {
		q = D
		goto d
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < c2 {
		q = D
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = c3
	if c3 != 0 {
		q = D
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = D
d:
	if q == 0 {
		goto g
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c4 {
		goto g
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c5
	if c5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	c6 = m.G1
	Fn8610(m, c6+60225, 358, c6+2627)
	a = m.M
	x = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am == 0 {
		goto q
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c7 {
		goto q
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c8
	if c8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
q:
	an = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if an == 0 {
		goto r
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c9 {
		goto r
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = da
	if da != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
r:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ao == 0 {
		V = x
		goto f
	}
	db = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < db {
		V = x
		goto f
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dc
	if dc != 0 {
		V = x
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	V = x
	goto f
x:
	switch l2 + -2 {
	case 0:
		az = at
		goto F
	case 1:
		goto am
	default:
		goto ac
	}
y:
	dm = m.G1
	dn = Fn8688(m, l3, l1+l2<<2, b+128, b+112, l2, au, dm+60250)
	a = m.M
	if dn < 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if a7 != 0 {
		Y = a7
		goto an
	}
	X = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a8 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a8 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = X
an:
	if 1 < uint32(l2) {
		c = Y
		goto c
	}
	do = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if do == 0 {
		dd = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		c = Y
		goto c
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b+112+ay<<2)))
	if dp == 0 {
		dd = ay
		goto B
	}
	c = Y
	goto c
z:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ax
	goto y
A:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aw
	goto z
ab:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a4 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a4 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	goto A
F:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ba + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	bb = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bb + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aB
	if az != 0 {
		c = az
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aa
	c = aa
	goto c
am:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a9 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Z
	az = Z
	goto F
ad:
	bd = E + 7675
	goto ae
af:
	be = 2
	goto ag
aj:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bh + 1
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bi + 1
ax:
	aC = 3
	aD = b + 128
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		ab = aD
		s = H
		y = G
		ac = aC
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ab = aD
	s = H
	y = G
	ac = aC
	goto o
ak:
	bp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bp + 1
ay:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ad
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = j
	A = m.Env.PyObject_VectorcallMethod(m, dz, b+128, int32(-2147483647), ad)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bq {
		goto s
	}
	aE = bq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		bs = aE
		goto az
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < br {
		goto s
	}
	bs = br
az:
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if A == 0 {
		cZ = ad
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	dA = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[306])))
	if z == 0 {
		U = r
		C = A
		D = ad
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bu + 1
aA:
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[307])))
	e = m.Env.PyObject_VectorcallMethod(m, dC, b+128, int32(-2147483646), z)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto G
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bw
	if bw != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	bx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bx {
		goto H
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = by
	if by != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	bz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bz {
		goto I
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bA
	if bA != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if e == 0 {
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G31
	if bB == dD {
		goto aB
	}
	dE = m.G30
	if bB != dE {
		goto aC
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bC != 2 {
		I = bC
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bE {
		bF = bD
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bE + 1
	dF = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bF = dF
aD:
	aF = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bG <= 1073741823 {
		bN = bG
		aH = aF
		bO = ae
		goto K
	}
	J = aF
	K = ae
L:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		k = J
		i = K
		goto i
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ == 0 {
		bW = e
		bX = J
		bY = K
		goto M
	}
	k = J
	i = K
i:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aE:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dR = m.G21
	if dQ == dR {
		goto aF
	}
	B = 0
	b4 = b + 132
	N = c
	b5 = -2147483646
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = B
	l = Fn8622(m, N, b4, b5)
	a = m.M
	if B == 0 {
		goto t
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b6 {
		goto t
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b7
	if b7 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto N
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	ca = 359
	if l != 0 {
		goto aH
	}
	o = k
	p = ca
b:
	cK = m.G1
	Fn8610(m, cK+60225, p, cK+2627)
	a = m.M
	cQ = o
	aZ = i
aI:
	eg = *(*int32)(unsafe.Add(a, uint32(aZ)))
	ak = cQ
	a0 = eg
	a1 = aZ
	al = 0
aJ:
	if 1073741823 < a0 {
		v = ak
		w = al
		goto j
	}
	cR = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = cR
	if cR != 0 {
		v = ak
		w = al
		goto j
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	v = ak
	w = al
j:
	if v == 0 {
		x = w
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cS {
		x = w
		goto h
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cT
	if cT != 0 {
		x = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	x = w
	goto h
O:
	cV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cV {
		goto P
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cW
	if cW != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	eh = Fn8700(m)
	a = m.M
	if eh != 0 {
		q = t
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cU
	cX = m.G1
	if t != 0 {
		goto aK
	}
	cY = 24961
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cX + cY
	ei = m.G24
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_Format(m, ej, cX+48057, b+64)
	a = m.M
	q = t
	goto d
u:
	cN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cN {
		goto Q
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cO
	if cO != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
Q:
	cP = m.G1
	Fn8610(m, cP+60225, aY, cP+2627)
	a = m.M
	if aj != 0 {
		cQ = ai
		aZ = aj
		goto aI
	}
	v = ai
	w = 0
	goto j
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	k = bX
	i = bY
	goto i
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
R:
	dN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	t = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if t != 0 {
		goto aN
	}
	cU = 0
	goto O
S:
	bR = 0
	ai = bR
	T = e
	aj = bR
	aY = 358
	goto u
aC:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aM
	}
	goto S
K:
	*(*int32)(unsafe.Add(a, uint32(aH))) = bN + 1
	J = aH
	K = bO
	goto L
aO:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bL + 1
aP:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741824 <= bM {
		J = aG
		K = af
		goto L
	}
	bN = bM
	aH = aG
	bO = af
	goto K
J:
	if I < 3 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	dG = m.G1
	dH = m.G24
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_Format(m, dI, dG+94881, b+32)
	a = m.M
	goto S
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bH == 2 {
		goto aO
	}
	I = bH
	goto J
aQ:
	bI = 0
	if I < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	bJ = m.G1
	if I != 0 {
		goto aS
	}
	bK = 24961
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bJ + bK
	dK = m.G24
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, bJ+48057, b+48)
	a = m.M
aR:
	ai = 0
	T = e
	aj = bI
	aY = 358
	goto u
aS:
	bK = 95378
	goto aT
aN:
	L = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if L == 0 {
		cU = 1
		goto O
	}
	dO = m.T0[aI].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	dP = Fn8701(m, dO)
	a = m.M
	if dP < 0 {
		U = h
		C = L
		D = t
		goto D
	}
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		k = L
		i = t
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		k = L
		i = t
		goto i
	}
	bW = h
	bX = L
	bY = t
	goto M
aF:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = b0 + 1
aU:
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b1 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b1 + 1
aV:
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	B = aK
	b4 = b + 128
	N = aJ
	b5 = 3
	goto aG
U:
	ai = d
	T = f
	aj = i
	aY = 360
	goto u
aW:
	cL = *(*int32)(unsafe.Add(a, uint32(i)))
	if cL <= 1073741823 {
		goto aX
	}
	v = d
	w = i
	goto j
aH:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = cb + 1
aY:
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cc
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	d = m.Env.PyObject_VectorcallMethod(m, dT, b+128, int32(-2147483647), cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cd {
		goto v
	}
	aL = cd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		cf = aL
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ce {
		goto v
	}
	cf = ce
aZ:
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if d == 0 {
		o = k
		p = ca
		goto b
	}
	ch = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ch {
		goto V
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ci
	if ci != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	cj = 360
	ck = m.Env.PyObject_Size(m, F)
	a = m.M
	if ck == -1 {
		o = d
		p = cj
		goto b
	}
	f = m.Env.PyLong_FromSsize_t(m, ck)
	a = m.M
	if f == 0 {
		o = d
		p = cj
		goto b
	}
	dU = m.G5
	if f != dU {
		goto a0
	}
	dV = m.G5
	if d != dV {
		goto W
	}
	g = 0
a:
	cy = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cy {
		goto X
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cz
	if cz != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
X:
	if g == 0 {
		goto aW
	}
	Q = 361
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[308])))
	u = Fn8614(m, eb)
	a = m.M
	if u == 0 {
		o = d
		p = Q
		goto b
	}
	ec = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ed = m.G21
	if ec == ed {
		goto a1
	}
	cE = b + 128 | 4
	R = u
	aX = 0
	cF = -2147483645
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aX
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = F
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ef
	S = Fn8622(m, R, cE, cF)
	a = m.M
	Fn8597(m, aX)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cG {
		goto Y
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cH
	if cH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Y:
	if S == 0 {
		o = d
		p = Q
		goto b
	}
	Fn8697(m, S, 0)
	a = m.M
	cI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cI {
		o = d
		p = Q
		goto b
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cJ
	if cJ != 0 {
		o = d
		p = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	o = d
	p = Q
	goto b
w:
	g = base.B2i32(aU != 0)
	goto a
a3:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = d8 - d9
	goto w
k:
	if P < 0 {
		goto U
	}
	g = P
	goto a
W:
	d6 = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	d7 = Fn8702(m, d6)
	a = m.M
	P = d7
	goto k
a0:
	if d == f {
		g = 0
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dW = m.G33
	if cl != dW {
		goto a4
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aM) {
		goto a5
	}
	cm = 1
	dX = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(W, base.F64_convert_i32_s(dX*(cm-aM&3))) != 0 {
		g = cm
		goto a
	}
	g = 0
	goto a
a4:
	d3 = m.G34
	if cl != d3 {
		goto W
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if ah != aP {
		goto a6
	}
	O = int32(uint32(ah) >> 3)
a7:
	cv = 0
	if O == cv {
		g = cv
		goto a
	}
	if O == 1 {
		goto a3
	}
	cw = O<<2 + 8
	aQ = d + cw
	aR = O
	aS = f + cw
a8:
	d4 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	d5 = *(*int32)(unsafe.Add(a, uint32(aS)))
	aT = d4 - d5
	if uint32(aR) < 2 {
		aU = aT
		goto w
	}
	cx = -4
	if aT == 0 {
		aQ = aQ + cx
		aR = aR + -1
		aS = aS + cx
		goto a8
	}
	aU = aT
	goto w
a5:
	aN = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(W)<<1) {
		g = aN
		goto a
	}
	cn = aM & 3
	if base.F64_ge(W, float64(0)) == 0 {
		goto a9
	}
	aO = 1
	if uint32(aO) < uint32(cn) {
		g = aO
		goto a
	}
	if base.F64_lt(W, float64(1.073741824e+09)) != 0 {
		g = aO
		goto a
	}
ba:
	n = m.Env.PyObject_RichCompare(m, d, f, int32(3))
	a = m.M
	if n == 0 {
		goto U
	}
	dY = m.G12
	if n == dY {
		goto Z
	}
	dZ = m.G11
	if n == dZ {
		goto Z
	}
	d0 = m.G5
	if n != d0 {
		goto bb
	}
Z:
	d1 = m.G12
	ag = base.B2i32(n == d1)
bc:
	co = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < co {
		P = ag
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cp
	if cp != 0 {
		P = ag
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	P = ag
	goto k
a9:
	if cn == 0 {
		g = aN
		goto a
	}
	if base.F64_gt(W, float64(-1.073741824e+09)) != 0 {
		g = aN
		goto a
	}
	goto ba
bb:
	d2 = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ag = d2
	goto bc
a6:
	cq = 3
	cr = ah & cq
	if cr != aP&cq {
		g = 1
		goto a
	}
	cs = 1
	ct = 3
	cu = int32(uint32(ah) >> (uint(ct) % 32))
	if base.B2i32(cu-int32(uint32(aP)>>(uint(ct)%32)) != 0)&base.B2i32(cr != cs) != 0 {
		g = cs
		goto a
	}
	O = cu
	goto a7
a1:
	aV = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cA {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cA + 1
bd:
	cB = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cB {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cB + 1
be:
	cC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cC {
		goto aa
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cD
	if cD != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
aa:
	cE = b + 128
	R = aV
	aX = aW
	cF = 4
	goto a2
aX:
	cM = cL + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = cM
	ak = d
	a0 = cM
	a1 = i
	al = i
	goto aJ
aK:
	cY = 95378
	goto aL
}
func Fn9173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, dF, c, dG, aF, aG, a5, dH, dI, J, aH, a6, aI, a7, K, dJ int32
	var a8, a9, dK, dL, dM, ba, bb, aJ, bc, aK, aq, U, f, bd, be, bf int32
	var dN, dO, dP, dQ, dR, bg, dS, aL, dT, V, bh, dU, bi, bj, dV, dW int32
	var dX, aM, dY, aN, W, bk, dZ, d0, bl, d1, aO, d2, X, bm, bn, d3 int32
	var d4, d5, bo, t, d6, d7, aP, aQ, bp, bq, br, bs, L, Y, bt, bu int32
	var bv, h, bw, bx, by, bz, bA, aR, d8, d9, ar, bB, bC, bD, bE, ea int32
	var bF, eb, as, ec, q, bG, bH, ed, ee, ef, eg, eh, bI, aS, ei, bJ int32
	var ej, bK, ek, bL, bM, el, em, en, bN, u, w, at, bO, bP, bQ, bR int32
	var bS, bT, bU, bV, bW, au, bX, bY, aT, aU, bZ, eo, aV, ep, Z, b0 int32
	var b1, eq, er, es, b2, b, d, av, et, eu, g, b3, ev, ew, b4, b5 int32
	var b6, aw, ex, b7, b8, aW, i, ax, e, r, ey, ez, b9, eA, aX, ca int32
	var aY, cb, aZ, cc, a0, cd, ce, eB, eC, eD, cf, cg, eE, ch, eF, ci int32
	var eG, eH, E, cj, ck, eI, eJ, eK, cl, cm, eL, cn, eM, co, eN, eO int32
	var F, cp, cq, eP, eQ, eR, cr, cs, eS, ct, eT, cu, eU, eV, G, cv int32
	var N, cw, cx, cy, eW, eX, eY, cz, cA, eZ, cB, e0, cC, e1, e2, H int32
	var cD, O, cE, cF, cG, cH, e3, e4, e5, cI, cJ, cK, e6, e7, e8, cL int32
	var cM, cN, o, aa, cO, cP, e9, cQ, fa, cR, fb, fc, p, a1, a2, cS int32
	var fd, fe, s, cT, a3, cU, cV, cW, ff, fg, fh, fi, cX, cY, cZ, c0 int32
	var c1, fj, fk, ay, c2, c3, c4, c5, j, k, l, n, c6, c7, c8, c9 int32
	var da, db, dc, dd, de, df, dg, dh, di, dj, dk, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, am, dl, dm, az, aA, aB, aC, aD, dn, x int32
	var y, z, A, B, do, dp, dq, dr, ds, P, Q, R, S, an, T, dt int32
	var du, dv, dw, dx, dy, C, dz, D, v, I, dA, dB, aE, dC, dD, dE int32
	var ao, ap int32
	var fl int64
	_ = dM
	a4 = 0
	dF = m.G0
	c = dF - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = a4
	dG = m.G1
	fl = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[310])))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fl
	if l3 == a4 {
		goto t
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aF <= -1 {
		goto e
	}
	if aF == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 10393
	dJ = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dJ
	if -1 < l2 {
		goto ak
	}
	a8 = K + 7675
al:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a8
	if -1 < l2 {
		goto am
	}
	a9 = K + 24961
an:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9
	dK = m.G10
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, K+94797, c)
	a = m.M
e:
	dE = m.G1
	Fn9023(m, dE+10383, 413, dE+2340)
	a = m.M
	ao = 0
	ap = c
f:
	m.G0 = ap + 32
	return ao
v:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bd + 1
ao:
	be = 0
	bf = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[311])))
	dO = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[312])))
	dP = m.G12
	dQ = m.Env.PyDict_SetItem(m, dN, dO, dP)
	a = m.M
	if be <= dQ {
		goto ap
	}
	C = 416
b:
	dz = m.G1
	Fn9023(m, dz+10383, C, dz+2340)
	a = m.M
	D = be
	v = c
	I = f
g:
	dA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dA {
		goto w
	}
	dB = dA + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dB
	if dB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if aE == 0 {
		ao = D
		ap = v
		goto f
	}
	dC = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dC {
		ao = D
		ap = v
		goto f
	}
	dD = dC + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dD
	if dD != 0 {
		ao = D
		ap = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	ao = D
	ap = v
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = U
	f = U
	goto v
n:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
	U = aq
	goto h
aq:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bc = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741824 <= bc {
		U = aJ
		goto h
	}
	aK = bc
	aq = aJ
	goto n
ar:
	if J == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto e
t:
	switch l2 {
	case 0:
		goto as
	case 1:
		goto aq
	default:
		goto aj
	}
u:
	dH = m.G1
	dI = Fn9127(m, l3, l1+l2<<2, c+24, c+20, l2, aF, dH+10393)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dI < 0 {
		goto ar
	}
	if J != 0 {
		f = J
		goto v
	}
	aH = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if a6 < 1073741824 {
		aK = a6
		aq = aH
		goto n
	}
	U = aH
	goto h
ai:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = a5 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aG
	goto u
as:
	aI = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if a7 < 1073741824 {
		aK = a7
		aq = aI
		goto n
	}
	U = aI
	goto h
ak:
	a8 = K + 7248
	goto al
am:
	a9 = K + 95378
	goto an
ap:
	dR = m.G5
	if f == dR {
		goto i
	}
	bg = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[311])))
	aL = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[313])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if V == 0 {
		goto au
	}
	bh = *(*int32)(unsafe.Add(a, uint32(V)))
	if bh < 1073741824 {
		goto av
	}
	dU = m.G5
	if V == dU {
		goto i
	}
x:
	bZ = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[311])))
	aV = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[313])))
	ep = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, eo, aV, ep)
	a = m.M
	if Z == 0 {
		goto aw
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b0 {
		b = Z
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = b0 + 1
	b = Z
	d = f
d:
	av = 0
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[314])))
	g = Fn9019(m, eu, av, av)
	a = m.M
	if g != 0 {
		goto ax
	}
	x = 0
	y = av
	z = 431
	A = b
	B = d
c:
	do = m.G1
	Fn9023(m, do+10383, z, do+2340)
	a = m.M
	dp = x
	dq = y
	dr = A
	ds = B
ay:
	P = dp
	Q = dq
	R = 0
	S = c
	an = dr
	T = ds
y:
	dt = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dt {
		goto z
	}
	du = dt + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = du
	if du != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
z:
	if P == 0 {
		goto o
	}
	dv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < dv {
		goto o
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = dw
	if dw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	if Q == 0 {
		D = R
		v = S
		I = T
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < dx {
		D = R
		v = S
		I = T
		goto g
	}
	dy = dx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = dy
	if dy != 0 {
		D = R
		v = S
		I = T
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	D = R
	v = S
	I = T
	goto g
j:
	dn = m.G1
	Fn9023(m, dn+10383, aD, dn+2340)
	a = m.M
	dp = az
	dq = aA
	dr = aB
	ds = aC
	goto ay
p:
	dl = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < dl {
		az = ah
		aA = ai
		aB = aj
		aC = ak
		aD = am
		goto j
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = dm
	if dm != 0 {
		az = ah
		aA = ai
		aB = aj
		aC = ak
		aD = am
		goto j
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
	az = ah
	aA = ai
	aB = aj
	aC = ak
	aD = am
	goto j
k:
	if af == 0 {
		az = ab
		aA = ac
		aB = ad
		aC = ae
		aD = ag
		goto j
	}
	ah = ab
	ai = ac
	aj = ad
	ak = ae
	al = af
	am = ag
	goto p
A:
	ab = di
	ac = df
	ad = dg
	ae = dh
	af = dj
	ag = dk
	goto k
B:
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
	df = c8
	dg = da
	dh = db
	di = dc
	dj = dd
	dk = de
	goto A
i:
	bl = m.G1
	d1 = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[311])))
	aO = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[315])))
	d2 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	X = m.Env.X_PyDict_GetItem_KnownHash(m, d1, aO, d2)
	a = m.M
	if X == 0 {
		goto az
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		t = X
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bm + 1
	t = X
C:
	d6 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	d7 = m.G21
	if d6 == d7 {
		goto aA
	}
	L = 0
	Y = t
	bt = c + 28
	bu = -2147483648
aB:
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = L
	h = Fn9033(m, Y, bt, bu)
	a = m.M
	if L == bv {
		goto q
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
q:
	by = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < by {
		goto D
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bz
	if bz != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
D:
	if h != 0 {
		goto aC
	}
	C = 419
	goto b
E:
	if 1073741823 < aN {
		goto F
	}
	bk = aN + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bk
	if bk != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	dZ = m.G5
	if W != dZ {
		goto x
	}
	goto i
au:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto G
	}
	dV = m.G15
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_GivenExceptionMatches(m, bj, dW)
	a = m.M
	if dX != 0 {
		goto aD
	}
	C = 418
	goto b
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = bi
	aN = bi
	W = V
	goto E
G:
	aM = Fn9040(m, aL)
	a = m.M
	if aM != 0 {
		goto aE
	}
	C = 418
	goto b
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aE:
	dY = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = dY
	W = aM
	goto E
F:
	d0 = m.G5
	if W != d0 {
		goto x
	}
	goto i
az:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto H
	}
	d3 = m.G15
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_GivenExceptionMatches(m, bn, d4)
	a = m.M
	if d5 != 0 {
		goto aF
	}
	C = 419
	goto b
H:
	bo = Fn9040(m, aO)
	a = m.M
	if bo != 0 {
		t = bo
		goto C
	}
	C = 419
	goto b
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aA:
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(t)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bp + 1
aG:
	bq = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bq {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bq + 1
aH:
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto I
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
I:
	L = aQ
	Y = aP
	bt = c + 24
	bu = 1
	goto aB
aC:
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bA + 1
aI:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR
	d8 = m.G1
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	ar = m.Env.PyObject_VectorcallMethod(m, d9, c+24, int32(-2147483647), aR)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto J
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if ar != 0 {
		goto aJ
	}
	aT = 421
	aU = f
K:
	x = aR
	y = 0
	z = aT
	A = h
	B = aU
	goto c
aJ:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
L:
	ea = m.G5
	bF = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[311])))
	as = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[317])))
	ec = *(*int32)(unsafe.Add(a, uint32(as)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, eb, as, ec)
	a = m.M
	if f != ea {
		goto aK
	}
	if q == 0 {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		aS = q
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bG + 1
	aS = q
M:
	ei = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < bJ {
		goto N
	}
	ej = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ej))) = bK
	if bK != 0 {
		goto N
	}
	ek = m.G5
	m.Env.X_Py_Dealloc(m, ek)
	a = m.M
N:
	b = h
	d = aS
	goto d
O:
	aT = 424
	aU = bY
	goto K
aK:
	if q == 0 {
		goto aM
	}
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bL {
		u = q
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bL + 1
	u = q
P:
	w = m.Env.PySequence_List(m, f)
	a = m.M
	if w == 0 {
		goto Q
	}
	at = m.Env.PyNumber_Add(m, u, w)
	a = m.M
	if at == 0 {
		goto Q
	}
	bO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bO {
		goto R
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bP
	if bP != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
R:
	bQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bQ {
		goto S
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bR
	if bR != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto aN
	}
	b = h
	d = at
	goto d
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aO
	}
	ed = m.G15
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	ef = m.G5
	eg = m.Env.PyErr_GivenExceptionMatches(m, bH, ee)
	a = m.M
	if eg == 0 {
		bY = ef
		goto O
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	eh = m.G5
	bI = Fn9040(m, as)
	a = m.M
	if bI == 0 {
		bY = eh
		goto O
	}
	aS = bI
	goto M
T:
	aT = 426
	aU = f
	goto K
aM:
	bM = m.Env.PyErr_Occurred(m)
	a = m.M
	if bM == 0 {
		goto aP
	}
	el = m.G15
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	en = m.Env.PyErr_GivenExceptionMatches(m, bM, em)
	a = m.M
	if en == 0 {
		goto T
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bN = Fn9040(m, as)
	a = m.M
	if bN == 0 {
		goto T
	}
	u = bN
	goto P
Q:
	bU = *(*int32)(unsafe.Add(a, uint32(u)))
	if bU <= 1073741823 {
		goto aQ
	}
	bV = 0
	ab = bV
	ac = bV
	ad = h
	ae = f
	af = w
	ag = 426
	goto k
aN:
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		b = h
		d = at
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	b = h
	d = at
	goto d
aQ:
	bW = bU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	au = 0
	bX = 426
	if bW != 0 {
		ab = au
		ac = au
		ad = h
		ae = f
		af = w
		ag = bX
		goto k
	}
	c8 = au
	c9 = u
	da = h
	db = f
	dc = au
	dd = w
	de = bX
	goto B
aw:
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto U
	}
	eq = m.G15
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	es = m.Env.PyErr_GivenExceptionMatches(m, b1, er)
	a = m.M
	if es != 0 {
		goto aR
	}
	C = 428
	goto b
U:
	b2 = Fn9040(m, aV)
	a = m.M
	if b2 != 0 {
		b = b2
		d = f
		goto d
	}
	C = 428
	goto b
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto U
ax:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ev = m.G30
	if b3 == ev {
		goto aS
	}
	ew = m.G31
	if b3 != ew {
		goto aT
	}
aS:
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		aW = b4
		i = d
		ax = b4
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b5 + 1
	b6 = 0
	aW = b6
	i = d
	ax = b6
V:
	e = 0
	r = aW
l:
	if ax != 0 {
		goto aU
	}
	ey = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ez = m.G30
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ey != ez {
		goto aV
	}
	if b9 <= r {
		goto m
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(eA+r<<2)))
	ca = *(*int32)(unsafe.Add(a, uint32(aX)))
	if ca < 1073741824 {
		aZ = aX
		cc = ca
		goto W
	}
	a0 = aX
X:
	o = a0
	aa = r + 1
aW:
	if e == 0 {
		goto r
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cO {
		goto r
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cP
	if cP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	e9 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(e9)+uint32(_consts[318])))
	fa = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(fa)+72))
	if cR == 0 {
		goto aX
	}
	fb = m.T0[cR].(func(*base.Module, int32, int32) int32)(m, g, cQ)
	a = m.M
	p = fb
aY:
	a1 = 0
	a2 = 434
	if p != 0 {
		goto aZ
	}
	j = o
	k = i
	l = a1
	n = a2
a:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c6 {
		df = j
		dg = b
		dh = d
		di = g
		dj = l
		dk = n
		goto A
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c7
	if c7 != 0 {
		ab = g
		ac = j
		ad = b
		ae = d
		af = l
		ag = n
		goto k
	}
	c8 = j
	c9 = k
	da = b
	db = d
	dc = g
	dd = l
	de = n
	goto B
aT:
	aw = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if aw == 0 {
		x = g
		y = av
		z = 433
		A = b
		B = d
		goto c
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(ex)+112))
	if b7 != 0 {
		aW = -1
		i = aw
		ax = b7
		goto V
	}
	b8 = 0
	j = b8
	k = aw
	l = b8
	n = 433
	goto a
m:
	cf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cf {
		goto Y
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cg
	if cg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
Y:
	eE = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[319])))
	eF = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eF)+72))
	if ci == 0 {
		goto a0
	}
	eG = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, b, ch)
	a = m.M
	E = eG
a1:
	if E != 0 {
		goto a2
	}
	x = g
	y = e
	z = 436
	A = b
	B = d
	goto c
aU:
	cd = m.T0[ax].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if cd != 0 {
		o = cd
		aa = r
		goto aW
	}
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto m
	}
	eB = m.G25
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	eD = Fn9061(m, ce, eC)
	a = m.M
	if eD != 0 {
		goto a3
	}
	j = e
	k = i
	l = 0
	n = 433
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cc + 1
	a0 = aZ
	goto X
aV:
	if b9 <= r {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+16+r<<2)))
	cb = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cb {
		a0 = aY
		goto X
	}
	aZ = aY
	cc = cb
	goto W
a3:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
a0:
	eH = m.Env.PyObject_GetAttr(m, b, ch)
	a = m.M
	E = eH
	goto a1
a2:
	cj = 0
	ck = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[311])))
	eJ = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[319])))
	eK = m.Env.PyDict_SetItem(m, eI, eJ, E)
	a = m.M
	if !(cj <= eK) {
		j = e
		k = E
		l = cj
		n = 436
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cl {
		goto Z
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cm
	if cm != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
Z:
	eL = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[320])))
	eM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(eM)+72))
	if co == 0 {
		goto a4
	}
	eN = m.T0[co].(func(*base.Module, int32, int32) int32)(m, b, cn)
	a = m.M
	F = eN
a5:
	if F != 0 {
		goto a6
	}
	x = g
	y = e
	z = 437
	A = b
	B = d
	goto c
a4:
	eO = m.Env.PyObject_GetAttr(m, b, cn)
	a = m.M
	F = eO
	goto a5
a6:
	cp = 0
	cq = m.G1
	eP = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[311])))
	eQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[320])))
	eR = m.Env.PyDict_SetItem(m, eP, eQ, F)
	a = m.M
	if !(cp <= eR) {
		j = e
		k = F
		l = cp
		n = 437
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto aa
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
aa:
	eS = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[321])))
	eT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eT)+72))
	if cu == 0 {
		goto a7
	}
	eU = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, b, ct)
	a = m.M
	G = eU
a8:
	if G != 0 {
		goto a9
	}
	x = g
	y = e
	z = 438
	A = b
	B = d
	goto c
a7:
	eV = m.Env.PyObject_GetAttr(m, b, ct)
	a = m.M
	G = eV
	goto a8
a9:
	cv = 0
	N = Fn9143(m, G, 1, cv)
	a = m.M
	if N == 0 {
		j = e
		k = G
		l = cv
		n = 438
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cw {
		goto ab
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cx
	if cx != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ab:
	cy = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[311])))
	eX = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[321])))
	eY = m.Env.PyDict_SetItem(m, eW, eX, N)
	a = m.M
	if !(0 <= eY) {
		ah = g
		ai = e
		aj = b
		ak = d
		al = N
		am = 438
		goto p
	}
	cz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cz {
		goto ac
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cA
	if cA != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	eZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[321])))
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(e0)+72))
	if cC == 0 {
		goto ba
	}
	e1 = m.T0[cC].(func(*base.Module, int32, int32) int32)(m, b, cB)
	a = m.M
	H = e1
bb:
	if H != 0 {
		goto bc
	}
	x = g
	y = e
	z = 439
	A = b
	B = d
	goto c
ba:
	e2 = m.Env.PyObject_GetAttr(m, b, cB)
	a = m.M
	H = e2
	goto bb
bc:
	cD = 0
	O = Fn9143(m, H, cD, cD)
	a = m.M
	if O == 0 {
		ah = g
		ai = e
		aj = b
		ak = d
		al = H
		am = 439
		goto p
	}
	cE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cE {
		goto ad
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cF
	if cF != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ad:
	cG = 0
	cH = m.G1
	e3 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[311])))
	e4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[322])))
	e5 = m.Env.PyDict_SetItem(m, e3, e4, O)
	a = m.M
	if !(cG <= e5) {
		j = e
		k = O
		l = cG
		n = 439
		goto a
	}
	cI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cI {
		goto ae
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cJ
	if cJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ae:
	cK = m.G1
	e6 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[311])))
	e7 = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[313])))
	e8 = m.Env.PyDict_SetItem(m, e6, e7, b)
	a = m.M
	if !(0 <= e8) {
		x = g
		y = e
		z = 441
		A = b
		B = d
		goto c
	}
	cL = m.G5
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if !(cM <= 1073741823) {
		P = g
		Q = e
		R = cL
		S = c
		an = b
		T = d
		goto y
	}
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(cN))) = cM + 1
	P = g
	Q = e
	R = cN
	S = c
	an = b
	T = d
	goto y
aX:
	fc = m.Env.PyObject_GetAttr(m, g, cQ)
	a = m.M
	p = fc
	goto aY
aZ:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cS {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = cS + 1
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fd = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(fd)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	s = m.Env.PyObject_VectorcallMethod(m, fe, c+24, int32(-2147483646), int32(0))
	a = m.M
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cT {
		goto s
	}
	a3 = cT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a3
	if a3 != 0 {
		cV = a3
		goto be
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cU {
		goto s
	}
	cV = cU
be:
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cW
	if cW != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if s == 0 {
		j = o
		k = i
		l = a1
		n = a2
		goto a
	}
	ff = m.G12
	if s == ff {
		goto af
	}
	fg = m.G11
	if s == fg {
		goto af
	}
	fh = m.G5
	if s != fh {
		goto bf
	}
af:
	fi = m.G12
	cY = base.B2i32(s == fi)
bg:
	cZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cZ {
		goto ag
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c0
	if c0 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ag:
	if cY == 0 {
		e = o
		r = aa
		goto l
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c1 {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c1 + 1
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
	fj = m.G1
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b
	ay = m.Env.PyObject_VectorcallMethod(m, fk, c+24, int32(-2147483646), int32(0))
	a = m.M
	c2 = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c2 {
		goto ah
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = c3
	if c3 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
ah:
	if ay != 0 {
		goto bi
	}
	j = o
	k = i
	l = a1
	n = 435
	goto a
bf:
	cX = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if 0 <= cX {
		cY = cX
		goto bg
	}
	j = o
	k = i
	l = s
	n = a2
	goto a
bi:
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c4 {
		e = o
		r = aa
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c5
	if c5 != 0 {
		e = o
		r = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	e = o
	r = aa
	goto l
}
func Fn10134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, aO, dc, U, aP, ar, aQ, as, aR, dd, aS, de, at, aT, au int32
	var aU, V, df, dg, dh, di, aV, dj, aW, av, aw, aX, dk, aY, aZ, ax int32
	var B, C, dl, dm, dn, do, a0, ay, l, az, dp, a1, dq, a2, dr, ds int32
	var k, a3, dt, a4, a5, t, du, a6, a7, dv, dw, a8, c, dx, a9, ba int32
	var u, bb, bc, bd, W, dy, be, v, dz, X, aA, bf, bg, bh, bi, D int32
	var L, bj, bk, aB, N, bl, bm, bn, bo, bp, bq, br, bs, bt, Y, dA int32
	var aC, w, dB, bu, aD, bv, aE, bw, dC, x, f, g, dD, bx, dE, by int32
	var dF, dG, bz, E, dH, bA, dI, bB, dJ, dK, d, O, bC, dL, dM, bD int32
	var bE, bF, Z, dN, bG, dO, aF, aa, ab, ac, bH, ad, r, P, h, n int32
	var dP, dQ, bI, dR, aG, bJ, aH, bK, bL, aI, aJ, bM, aK, bN, dS, dT int32
	var dU, bO, aL, bP, bQ, bR, bS, bT, bU, bV, bW, bX, dV, bY, dW, bZ int32
	var dX, dY, dZ, b0, d0, d1, d2, d3, F, b1, b2, b3, b4, i, ae, b5 int32
	var b6, b7, d4, d5, af, b8, b9, ca, cb, d6, d7, aM, cc, cd, Q, ce int32
	var cf, e, y, ag, cg, ch, ci, G, H, o, I, d8, cj, d9, ea, eb int32
	var ck, ec, ed, ee, ef, j, cl, cm, cn, co, eg, eh, ei, ej, ek, aN int32
	var cp, cq, el, ah, z, cr, ai, cs, ct, cu, cv, cw, cx, cy, cz, cA int32
	var cB, cC, cD, cE, cF, cG, aj, cH, cI, cJ, cK, cL, cM, cN, cO, cP int32
	var p, q, ak, cQ, cR, R, s, al, cS, cT, cU, cV, cW, A, cX, cY int32
	var cZ, J, K, c0, c1, am, c2, c3, an, c4, c5, S, ao, em, en, eo int32
	var ap, c6, c7, aq, c8, c9, da, T int32
	var ep int64
	_, _ = dh, eo
	db = m.G0
	b = db - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aO = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	ep = *(*int64)(unsafe.Add(a, uint32(aO)+uint32(_consts[326])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ep
	if l3 == 0 {
		goto H
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto f
	}
	if U == 0 {
		goto H
	}
	aP = l1 + l2<<2
	switch l2 {
	case 0:
		goto ah
	case 1:
		goto I
	case 2:
		goto ai
	default:
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 38140
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 24961
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, V+94797, b)
	a = m.M
g:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aq == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
k:
	da = m.G1
	Fn10076(m, da+38088, 176, da+4010)
	a = m.M
	T = 0
h:
	m.G0 = b + 96
	return T
f:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ap == 0 {
		goto g
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c6 {
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c7
	if c7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ao + 38140
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ao + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ao + 24961
	em = m.G10
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, ao+94797, b+32)
	a = m.M
	goto f
ak:
	S = B + 2
	goto c
al:
	S = B + 3
	goto c
i:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dp = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[327])))
	dq = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if a2 == az {
		goto am
	}
	dr = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, l, a1)
	a = m.M
	k = dr
an:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto ao
	}
	a3 = 0
	R = a3
	s = a3
j:
	al = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if al == 0 {
		goto l
	}
	cS = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cS {
		goto l
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cT
	if cT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
l:
	if s == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cU {
		goto m
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cV
	if cV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	cW = m.G1
	Fn10076(m, cW+38088, 177, cW+4010)
	a = m.M
	J = R
	K = 0
J:
	if J == 0 {
		goto n
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c0 {
		goto n
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c1
	if c1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		T = K
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c4 {
		T = K
		goto h
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c5
	if c5 != 0 {
		T = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	T = K
	goto h
K:
	aW = (2 - l2) & 3
	if aW == 0 {
		ax = l2
		goto ap
	}
	av = l2
	aw = b + 64 + l2<<2
	aX = aW
aq:
	dk = *(*int32)(unsafe.Add(a, uint32(aw)))
	if dk == 0 {
		S = av
		goto c
	}
	aY = av + 1
	aZ = aX + -1
	if aZ != 0 {
		av = aY
		aw = aw + 4
		aX = aZ
		goto aq
	}
	ax = aY
ap:
	if uint32(l2+1) < 3 {
		goto i
	}
	B = ax
	C = b + 64 + ax<<2
ar:
	dl = *(*int32)(unsafe.Add(a, uint32(C)))
	if dl == 0 {
		S = B
		goto c
	}
	dm = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if dm != 0 {
		goto as
	}
	S = B + 1
	goto c
ah:
	di = m.G1
	aV = 0
	dj = Fn10125(m, l3, aP, b+72, b+64, l2, U, di+38140, aV)
	a = m.M
	if dj < aV {
		goto f
	}
	goto K
H:
	if l2 != 2 {
		goto aj
	}
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aT {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aT + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	goto i
I:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aR {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aR + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = as
	dd = m.G1
	aS = 0
	de = Fn10125(m, l3, aP, b+72, b+64, l2, U, dd+38140, aS)
	a = m.M
	if de < aS {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto K
ai:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	goto I
as:
	dn = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if dn == 0 {
		goto ak
	}
	do = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if do == 0 {
		goto al
	}
	a0 = B + 4
	if a0 != 2 {
		B = a0
		C = C + 16
		goto ar
	}
	goto i
am:
	ds = m.Env.PyObject_GetAttr(m, l, a1)
	a = m.M
	k = ds
	goto an
a:
	cX = m.G5
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < cY {
		J = A
		K = cX
		goto J
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = cY + 1
	J = A
	K = cZ
	goto J
ao:
	dt = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[328])))
	t = m.Env.X_PyType_Lookup(m, a4, a5)
	a = m.M
	if t == 0 {
		goto ax
	}
	du = *(*int32)(unsafe.Add(a, uint32(t)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(du)+136))
	if a6 != 0 {
		goto ay
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		c = t
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a7 + 1
	c = t
L:
	dx = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[329])))
	u = m.Env.X_PyType_Lookup(m, a9, ba)
	a = m.M
	if u == 0 {
		goto az
	}
	bb = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+136))
	if bc != 0 {
		goto aA
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	be = bb
	v = u
aC:
	dz = m.G21
	if be == dz {
		goto aD
	}
	D = 0
	L = v
	bj = b + 76
	bk = -2147483648
aE:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	N = Fn10068(m, L, bj, bk, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	if D == aB {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
M:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	if N == bp {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bq {
		goto N
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = br
	if br != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto O
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aC = dA
aF:
	w = *(*int32)(unsafe.Add(a, uint32(aC)))
	if w == 0 {
		goto aG
	}
	dB = m.G5
	if w != dB {
		goto aH
	}
aG:
	bu = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if bu != 0 {
		aC = bu
		goto aF
	}
	aD = 0
	x = aD
	f = aD
	g = aD
aI:
	dD = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[330])))
	dE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dE)+76))
	if by == 0 {
		goto aJ
	}
	dF = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, l, bx, ay)
	a = m.M
	bz = dF
aK:
	E = 0
	if E <= bz {
		goto aL
	}
	e = E
	y = 178
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ci = m.G1
	Fn10076(m, ci+38088, y, ci+4010)
	a = m.M
	Fn10131(m, Y, b+88, b+92, b+84)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	o = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	I = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if I == 0 {
		z = o
		goto s
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(d8)+64))
	if cj != 0 {
		goto aM
	}
	d9 = m.Env.PyObject_Call(m, c, I, int32(0))
	a = m.M
	j = d9
P:
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto R
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
R:
	if j == 0 {
		z = o
		goto s
	}
	eg = m.G12
	if j == eg {
		goto S
	}
	eh = m.G11
	if j == eh {
		goto S
	}
	ei = m.G5
	if j != ei {
		goto aN
	}
S:
	ej = m.G12
	aN = base.B2i32(j == ej)
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cp {
		goto T
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cq
	if cq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
T:
	if aN < 0 {
		z = o
		goto s
	}
	if aN != 0 {
		goto aP
	}
	el = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn10132(m, el, G, H, o)
	a = m.M
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	z = ah
s:
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(cr)))
	*(*int32)(unsafe.Add(a, uint32(cr))) = x
	if ai == 0 {
		goto t
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cs {
		goto t
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ct
	if ct != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cu {
		goto u
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	if cv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if f == 0 {
		p = e
		q = z
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cw {
		p = e
		q = z
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cx
	if cx != 0 {
		p = e
		q = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = e
	q = z
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ak == 0 {
		R = p
		s = q
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cQ {
		R = p
		s = q
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cR
	if cR != 0 {
		R = p
		s = q
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	R = p
	s = q
	goto j
U:
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
	A = cO
	goto a
V:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		e = E
		y = O
		goto b
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		e = E
		y = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = E
	y = O
	goto b
e:
	p = 0
	q = Q
	goto d
ay:
	a8 = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, t, k, a4)
	a = m.M
	if a8 != 0 {
		c = a8
		goto L
	}
	Q = 0
	goto e
ax:
	dv = m.G4
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	m.Env.PyErr_SetObject(m, dw, a5)
	a = m.M
	Q = 0
	goto e
q:
	aM = 0
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		Q = aM
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cd
	if cd != 0 {
		Q = aM
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Q = aM
	goto e
az:
	d6 = m.G4
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	m.Env.PyErr_SetObject(m, d7, ba)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto q
aA:
	W = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, u, k, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	if W == 0 {
		goto q
	}
	dy = *(*int32)(unsafe.Add(a, uint32(W)+4))
	be = dy
	v = W
	goto aC
aD:
	X = *(*int32)(unsafe.Add(a, uint32(v)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bf {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bf + 1
aQ:
	bg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bg {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bg + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = X
	bh = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bh {
		goto W
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bi
	if bi != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
W:
	D = aA
	L = X
	bj = b + 72
	bk = 1
	goto aE
aH:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bv + 1
aS:
	aE = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bw + 1
aT:
	dC = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	x = w
	f = dC
	g = aE
	goto aI
aJ:
	dG = m.Env.PyObject_SetAttr(m, l, bx, ay)
	a = m.M
	bz = dG
	goto aK
aL:
	dH = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[331])))
	dI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bB == 0 {
		goto aU
	}
	dJ = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, l, bA)
	a = m.M
	d = dJ
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	O = 179
	if d == 0 {
		e = E
		y = O
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dL = m.G30
	if bC == dL {
		goto aW
	}
	dM = m.G31
	if bC != dM {
		goto aX
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if bD <= 1073741823 {
		goto aY
	}
	ad = 0
	r = d
	P = 0
v:
	h = 0
	n = ad
w:
	if P != 0 {
		goto aZ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dQ = m.G30
	bI = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if dP != dQ {
		goto a0
	}
	if bI <= n {
		goto X
	}
	dR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(dR+n<<2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bJ < 1073741824 {
		bL = bJ
		aI = aG
		goto Y
	}
	aJ = aG
Z:
	i = aJ
	ae = n + 1
a1:
	if h == 0 {
		goto x
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b5 {
		goto x
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b6
	if b6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b7 + 1
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	d4 = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	af = m.Env.PyObject_VectorcallMethod(m, d5, b+72, int32(-2147483646), int32(0))
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b8 {
		goto aa
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b9
	if b9 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aa:
	if af != 0 {
		goto a3
	}
	e = i
	y = 180
	goto b
aU:
	dK = m.Env.PyObject_GetAttr(m, l, bA)
	a = m.M
	d = dK
	goto aV
ab:
	if 1073741823 < aF {
		ad = aa
		r = ab
		P = ac
		goto v
	}
	bH = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		ad = aa
		r = ab
		P = ac
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ad = aa
	r = ab
	P = ac
	goto v
aX:
	Z = m.Env.PyObject_GetIter(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	if Z == 0 {
		goto V
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(dN)+112))
	if bG == 0 {
		goto V
	}
	dO = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = dO
	aa = -1
	ab = Z
	ac = bG
	goto ab
aY:
	bE = bD + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	bF = 0
	aF = bE
	aa = bF
	ab = d
	ac = bF
	goto ab
y:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bP = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bP {
		goto ac
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = bQ
	if bQ != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
ac:
	bR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bR
	if g == bR {
		goto z
	}
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto z
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if x == 0 {
		goto A
	}
	bU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bU {
		goto A
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bV
	if bV != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bW {
		goto B
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	dV = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[333])))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(dW)+64))
	if bZ != 0 {
		goto a4
	}
	dX = m.Env.PyObject_Call(m, c, bY, int32(0))
	a = m.M
	F = dX
ad:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto ae
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ae:
	if F != 0 {
		goto a5
	}
	p = h
	q = 0
	goto d
X:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	goto y
aZ:
	bM = m.T0[P].(func(*base.Module, int32) int32)(m, r)
	a = m.M
	if bM != 0 {
		i = bM
		ae = n
		goto a1
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aK
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == aK {
		goto y
	}
	dS = m.G25
	dT = *(*int32)(unsafe.Add(a, uint32(dS)))
	dU = Fn10135(m, bN, dT)
	a = m.M
	if dU == 0 {
		e = h
		y = O
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
Y:
	*(*int32)(unsafe.Add(a, uint32(aI))) = bL + 1
	aJ = aI
	goto Z
a0:
	if bI <= n {
		goto X
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r+16+n<<2)))
	bK = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bK {
		aJ = aH
		goto Z
	}
	bL = bK
	aI = aH
	goto Y
a4:
	dY = m.G1
	dZ = m.Env.Py_EnterRecursiveCall(m, dY+12646)
	a = m.M
	if dZ != 0 {
		goto af
	}
	b0 = m.T0[bZ].(func(*base.Module, int32, int32, int32) int32)(m, c, bY, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if b0 != 0 {
		F = b0
		goto ad
	}
	d0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d0 != 0 {
		goto af
	}
	d1 = m.G1
	d2 = m.G14
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	m.Env.PyErr_SetString(m, d3, d1+45831)
	a = m.M
af:
	F = 0
	goto ad
a5:
	b3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b3 {
		A = h
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b4
	if b4 != 0 {
		A = h
		goto a
	}
	cO = h
	cP = F
	goto U
a3:
	ca = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ca {
		h = i
		n = ae
		goto w
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cb
	if cb != 0 {
		h = i
		n = ae
		goto w
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = i
	n = ae
	goto w
aP:
	if G == 0 {
		goto C
	}
	cy = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cy {
		goto C
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = cz
	if cz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	cA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cA
	if H == cA {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cB {
		goto D
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cC
	if cC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cD
	if o == cD {
		goto E
	}
	cE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cE {
		goto E
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cF
	if cF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aj = *(*int32)(unsafe.Add(a, uint32(cG)))
	*(*int32)(unsafe.Add(a, uint32(cG))) = x
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cH
	if aj == cH {
		goto F
	}
	cI = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cI {
		goto F
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cJ
	if cJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
F:
	if g == 0 {
		goto G
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cK {
		goto G
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cL
	if cL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if f == 0 {
		A = e
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cM {
		A = e
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cN
	if cN != 0 {
		A = e
		goto a
	}
	cO = e
	cP = f
	goto U
aM:
	ea = m.G1
	eb = m.Env.Py_EnterRecursiveCall(m, ea+12646)
	a = m.M
	if eb != 0 {
		goto ag
	}
	ck = m.T0[cj].(func(*base.Module, int32, int32, int32) int32)(m, c, I, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ck != 0 {
		j = ck
		goto P
	}
	ec = m.Env.PyErr_Occurred(m)
	a = m.M
	if ec != 0 {
		goto ag
	}
	ed = m.G1
	ee = m.G14
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	m.Env.PyErr_SetString(m, ef, ed+45831)
	a = m.M
ag:
	j = 0
	goto P
aN:
	ek = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	aN = ek
	goto aO
}
func Fn10164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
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
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35087
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 7248
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+94797, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn10076(m, dh+34992, 763, dh+4010)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 35087
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 24961
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+94797, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn10076(m, cU+34992, al, cU+4010)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 775
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[337])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[338])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G21
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn10068(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 778
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn10078(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[337])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[339])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn10123(m, a7, b+96, aD, b+92, dn+35087)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[340])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[340])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn10124(m, l3, b+96, b+64, l2, U, dq+35087, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[340])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[340])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7675
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 778
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn10078(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn10076(m, b5+34992, 773, b5+4010)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[342])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 780
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G12
	if d == d1 {
		goto R
	}
	d2 = m.G11
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G12
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[337])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[343])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[344])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 783
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 783
	N = c
	goto u
ba:
	cM = 789
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn10076(m, cL+34992, k, cL+4010)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G21
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[345])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 789
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[337])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[339])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn10078(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 781
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 789
	goto a
aa:
	cu = Fn10078(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 789
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn10165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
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
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 59119
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 7248
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+94797, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn10076(m, dh+59026, 791, dh+4010)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 59119
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 24961
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+94797, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn10076(m, cU+59026, al, cU+4010)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 803
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[337])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[338])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G21
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn10068(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 806
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn10078(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[337])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[347])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn10123(m, a7, b+96, aD, b+92, dn+59119)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[340])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[340])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn10124(m, l3, b+96, b+64, l2, U, dq+59119, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[340])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[340])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7675
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 806
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn10078(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn10076(m, b5+59026, 801, b5+4010)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[342])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 808
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G12
	if d == d1 {
		goto R
	}
	d2 = m.G11
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G12
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[337])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[348])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[344])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 811
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 811
	N = c
	goto u
ba:
	cM = 816
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn10076(m, cL+59026, k, cL+4010)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G21
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[345])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 816
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[337])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[347])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn10078(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 809
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 816
	goto a
aa:
	cu = Fn10078(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 816
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
func Fn10166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, dj, b, ax, U, ay, a2, az, a3, aA, a4, aB, a5, dk, dl, aC int32
	var a6, aD, aE, aF, a7, a8, a9, aG, aH, dm, ba, bb, dn, do, aI, bc int32
	var aJ, bd, dp, be, dq, dr, bf, ds, V, bg, W, bh, dt, X, bi, Y int32
	var bj, du, bk, dv, bl, Z, bm, aK, aL, bn, dw, bo, bp, aM, p, q int32
	var dx, dy, dz, dA, bq, aa, br, bs, ab, bt, aN, aO, aP, bu, aQ, bv int32
	var dB, ac, bw, bx, dC, ad, by, bz, dD, bA, dE, bB, r, s, ae, c int32
	var bC, aR, bD, dF, aS, dG, w, bE, x, dH, bF, bG, dI, dJ, dK, bH int32
	var dL, dM, dN, bI, i, bJ, dO, aT, dP, y, bK, bL, dQ, dR, dS, bM int32
	var f, dT, dU, aU, aV, bN, bO, bP, bQ, z, bR, bS, t, bT, A, bU int32
	var bV, bW, bX, bY, dV, dW, e, bZ, b0, b1, b2, b3, b4, b5, dX, b6 int32
	var dY, b7, dZ, d0, d, af, d1, d2, d3, d4, b8, b9, ca, cb, cc, cd int32
	var d5, aW, d6, B, ce, cf, d7, d8, d9, cg, g, ea, ch, eb, ci, ec int32
	var ed, u, cj, ck, ee, ef, ag, cl, cm, cn, co, cp, cq, cr, eg, aX int32
	var eh, C, cs, ct, ei, ej, ek, cu, cv, cw, h, el, em, aY, aZ, cx int32
	var cy, cz, cA, cB, j, cC, n, en, o, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, k, cL, cM, cN, a0, D, E, v, F, G, cO, cP, ah, ai, aj int32
	var ak, cQ, cR, H, I, J, K, L, N, cS, cT, O, al, cU, a1, P int32
	var Q, cV, cW, l, am, cX, cY, an, cZ, c0, ao, c1, c2, ap, c3, c4 int32
	var aq, c5, c6, R, ar, eo, ep, eq, as, c7, c8, at, c9, da, au, db int32
	var dc, av, dd, de, aw, df, dg, dh, S int32
	var di, er, es, et int64
	_, _, _ = dH, dK, eq
	T = 0
	dj = m.G0
	b = dj - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	di = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = di
	ax = m.G1
	er = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[334])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = er
	es = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[335])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = es
	et = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = et
	if l3 == T {
		goto z
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto d
	}
	if U == 0 {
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
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 34684
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	dH = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto ae
	}
	bF = x + 7248
af:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	if l2 < 2 {
		goto ag
	}
	bG = 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	dI = m.G10
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, x+94797, b)
	a = m.M
e:
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if at == 0 {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < c9 {
		goto l
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = da
	if da != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
l:
	au = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if au == 0 {
		goto m
	}
	db = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < db {
		goto m
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = dc
	if dc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
m:
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if av == 0 {
		goto n
	}
	dd = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dd {
		goto n
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = de
	if de != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
n:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto o
	}
	df = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < df {
		goto o
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = dg
	if dg != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
o:
	dh = m.G1
	Fn10076(m, dh+34581, 818, dh+4010)
	a = m.M
	S = 0
f:
	m.G0 = b + 128
	return S
d:
	as = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if as == 0 {
		goto e
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c7 {
		goto e
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c8
	if c8 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = R
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 34684
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 24961
	eo = m.G10
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	eq = m.Env.PyErr_Format(m, ep, ar+94797, b+32)
	a = m.M
	goto d
ai:
	R = q + 2
	goto b
aj:
	R = q + 3
	goto b
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if am == 0 {
		goto p
	}
	cX = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cX {
		goto p
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cY
	if cY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if an == 0 {
		goto q
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cZ {
		goto q
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c0
	if c0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
q:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ao == 0 {
		goto r
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < c1 {
		goto r
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = c2
	if c2 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ap == 0 {
		goto s
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c3 {
		goto s
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c4
	if c4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
s:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aq == 0 {
		S = l
		goto f
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c5 {
		S = l
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c6
	if c6 != 0 {
		S = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	S = l
	goto f
t:
	cV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cV {
		l = P
		goto c
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cW
	if cW != 0 {
		l = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	l = P
	goto c
g:
	cU = m.G1
	Fn10076(m, cU+34581, al, cU+4010)
	a = m.M
	a1 = 0
	if O == a1 {
		l = a1
		goto c
	}
	P = a1
	Q = O
	goto t
u:
	cS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cS {
		O = K
		al = L
		goto g
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cT
	if cT != 0 {
		O = K
		al = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = K
	al = L
	goto g
h:
	if J == 0 {
		O = H
		al = I
		goto g
	}
	K = H
	L = I
	N = J
	goto u
E:
	cQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cQ {
		H = ai
		I = aj
		J = ak
		goto h
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cR
	if cR != 0 {
		H = ai
		I = aj
		J = ak
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	H = ai
	I = aj
	J = ak
	goto h
i:
	cO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cO {
		goto F
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cP
	if cP != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if D == 0 {
		H = E
		I = F
		J = G
		goto h
	}
	ah = D
	ai = E
	aj = F
	ak = G
	goto E
G:
	a0 = 0
	D = a0
	E = a0
	v = c
	F = 830
	G = a0
	goto i
v:
	bJ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[337])))
	aT = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[338])))
	dP = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aT, dP)
	a = m.M
	if y == 0 {
		goto ak
	}
	bK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bK {
		f = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bK + 1
	f = y
H:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dU = m.G21
	if dT == dU {
		goto al
	}
	z = f
	bR = -2147483647
	bS = b + 100
	t = 0
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	bT = 0
	A = Fn10068(m, z, bS, bR, bT)
	a = m.M
	if t == bT {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bW {
		goto I
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bX
	if bX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if A != 0 {
		goto an
	}
	bY = 0
	D = i
	E = bY
	v = c
	F = 833
	G = bY
	goto i
ao:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto ap
	}
	dL = m.G15
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, bH, dM)
	a = m.M
	if dN == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	bI = Fn10078(m, aS)
	a = m.M
	if bI == 0 {
		goto G
	}
	i = bI
	goto v
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bC + 1
aq:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bD = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[337])))
	aS = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[349])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if w == 0 {
		goto ao
	}
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		i = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bE + 1
	i = w
	goto v
z:
	switch l2 + -2 {
	case 0:
		aN = T
		aO = 0
		goto J
	case 1:
		bs = T
		goto K
	case 2:
		goto ar
	default:
		goto ad
	}
A:
	dk = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+87)))
	if dl&4 == 0 {
		goto as
	}
	aC = l2 << 2
	a6 = l1 + aC
	aD = b + 96 + aC
	aE = 0
at:
	aF = aE << 2
	a7 = *(*int32)(unsafe.Add(a, uint32(l3+16+aF)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if a8 == 0 {
		goto au
	}
	a9 = a8
	aG = aD + 4
	aH = b + 64 + aC
av:
	dm = *(*int32)(unsafe.Add(a, uint32(a9)))
	if dm == a7 {
		goto aw
	}
	ba = 4
	bb = *(*int32)(unsafe.Add(a, uint32(aG)))
	if bb != 0 {
		a9 = bb
		aG = aG + ba
		aH = aH + ba
		goto av
	}
au:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	dn = m.G1
	do = Fn10123(m, a7, b+96, aD, b+92, dn+34684)
	a = m.M
	switch do + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto ax
	}
L:
	be = aE + 1
	if be != U {
		aE = be
		goto at
	}
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bf != 0 {
		W = bf
		goto az
	}
	ds = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[340])))
	bg = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bg + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	W = V
az:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bh != 0 {
		Y = bh
		goto aB
	}
	dt = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[340])))
	bi = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bi {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bi + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	Y = X
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bj != 0 {
		Z = bj
		goto aD
	}
	du = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < bk {
		goto aE
	}
	dv = m.G5
	*(*int32)(unsafe.Add(a, uint32(dv))) = bk + 1
aE:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	Z = bl
aD:
	if 1 < l2 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	bm = (2 - l2) & 3
	if bm == 0 {
		aM = l2
		goto aF
	}
	aK = b + 64 + l2<<2
	aL = l2
	bn = bm
aG:
	dw = *(*int32)(unsafe.Add(a, uint32(aK)))
	if dw == 0 {
		R = aL
		goto b
	}
	bo = aL + 1
	bp = bn + -1
	if bp != 0 {
		aK = aK + 4
		aL = bo
		bn = bp
		goto aG
	}
	aM = bo
aF:
	if uint32(l2+1) < 3 {
		r = Y
		s = W
		ae = Z
		goto j
	}
	p = b + 64 + aM<<2
	q = aM
aH:
	dx = *(*int32)(unsafe.Add(a, uint32(p)))
	if dx == 0 {
		R = q
		goto b
	}
	dy = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if dy != 0 {
		goto aI
	}
	R = q + 1
	goto b
B:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a5 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a5 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aB
	goto A
C:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a4 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a4 + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	goto B
D:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a3 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a3 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	goto C
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a2 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a2 + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	goto D
as:
	dq = m.G1
	dr = Fn10124(m, l3, b+96, b+64, l2, U, dq+34684, 1)
	a = m.M
	if dr < 0 {
		goto d
	}
	goto ay
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bd = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bd {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bd + 1
aN:
	dp = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b+64+dp<<2))) = aJ
	goto L
aw:
	aI = *(*int32)(unsafe.Add(a, uint32(a6+aF)))
	bc = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = bc + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	goto L
aI:
	dz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if dz == 0 {
		goto ai
	}
	dA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if dA == 0 {
		goto aj
	}
	bq = q + 4
	if bq != 2 {
		p = p + 16
		q = bq
		goto aH
	}
	r = Y
	s = W
	ae = Z
	goto j
J:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bu + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	bv = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = bv + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	if aO != 0 {
		bx = aO
		goto aR
	}
	dB = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[340])))
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	bx = ac
aR:
	if aN != 0 {
		bz = aN
		goto aT
	}
	dC = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[340])))
	by = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < by {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = by + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bz = ad
aT:
	dD = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < bA {
		goto aV
	}
	dE = m.G5
	*(*int32)(unsafe.Add(a, uint32(dE))) = bA + 1
aV:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bB
	r = bz
	s = bx
	ae = bB
	goto j
K:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bt + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	aN = bs
	aO = ab
	goto J
ar:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	br = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < br {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = br + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	bs = aa
	goto K
ae:
	bF = x + 7675
	goto af
ag:
	bG = 2
	goto ah
M:
	cN = 0
	D = i
	E = cN
	v = c
	F = 833
	G = cN
	goto i
ak:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aY
	}
	dQ = m.G15
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bL, dR)
	a = m.M
	if dS == 0 {
		goto M
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	bM = Fn10078(m, aT)
	a = m.M
	if bM == 0 {
		goto M
	}
	f = bM
	goto H
al:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < bN {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = bN + 1
aZ:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < bO {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = bO + 1
a0:
	bP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	z = aU
	bR = 2
	bS = b + 96
	t = aV
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	e = m.Env.PyObject_VectorcallMethod(m, dW, b+96, int32(-2147483642), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b1 {
		goto P
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b2
	if b2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
Q:
	if e == 0 {
		b5 = m.G1
		Fn10076(m, b5+34581, 828, b5+4010)
		a = m.M
		l = 0
		goto c
	}
	dX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[342])))
	dY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b7 == 0 {
		goto a1
	}
	dZ = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, e, b6)
	a = m.M
	d = dZ
a2:
	af = 835
	if d == 0 {
		k = af
		goto a
	}
	d1 = m.G12
	if d == d1 {
		goto R
	}
	d2 = m.G11
	if d == d2 {
		goto R
	}
	d3 = m.G5
	if d != d3 {
		goto a3
	}
R:
	d4 = m.G12
	b9 = base.B2i32(d == d4)
a4:
	ca = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	if b9 == 0 {
		goto k
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cc {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cc + 1
a5:
	cd = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[337])))
	aW = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[350])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aW, d6)
	a = m.M
	if B == 0 {
		goto a6
	}
	ce = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ce {
		g = B
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ce + 1
	g = B
T:
	ea = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[344])))
	eb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(eb)+72))
	if ci == 0 {
		goto a7
	}
	ec = m.T0[ci].(func(*base.Module, int32, int32) int32)(m, g, ch)
	a = m.M
	u = ec
a8:
	if u != 0 {
		goto a9
	}
	ah = g
	ai = e
	aj = 838
	ak = c
	goto E
a1:
	d0 = m.Env.PyObject_GetAttr(m, e, b6)
	a = m.M
	d = d0
	goto a2
U:
	K = e
	L = 838
	N = c
	goto u
ba:
	cM = 843
	if j == 0 {
		K = e
		L = cM
		N = n
		goto u
	}
	D = 0
	E = e
	v = j
	F = cM
	G = n
	goto i
a:
	cL = m.G1
	Fn10076(m, cL+34581, k, cL+4010)
	a = m.M
	P = 0
	Q = e
	goto t
x:
	el = *(*int32)(unsafe.Add(a, uint32(h)+4))
	em = m.G21
	if el == em {
		goto bb
	}
	cB = b + 96 | 4
	j = 0
	cC = -2147483647
	n = h
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = j
	en = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[345])))
	if o == 0 {
		goto ba
	}
	cD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cD {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = cD + 1
bd:
	cE = m.Env.PyObject_Vectorcall(m, n, cB, cC, o)
	a = m.M
	if j == 0 {
		goto y
	}
	cF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cF {
		goto y
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cG
	if cG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto V
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto W
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
W:
	if cE != 0 {
		P = cE
		Q = e
		goto t
	}
	k = 843
	goto a
be:
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		k = af
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		k = af
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = af
	goto a
a3:
	b8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if b8 < 0 {
		goto be
	}
	b9 = b8
	goto a4
k:
	cr = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[337])))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[349])))
	eh = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, eg, aX, eh)
	a = m.M
	if C == 0 {
		goto bf
	}
	cs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cs {
		h = C
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cs + 1
	h = C
	goto x
a6:
	cf = m.Env.PyErr_Occurred(m)
	a = m.M
	if cf == 0 {
		goto bg
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, cf, d8)
	a = m.M
	if d9 == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cg = Fn10078(m, aW)
	a = m.M
	if cg == 0 {
		goto U
	}
	g = cg
	goto T
a7:
	ed = m.Env.PyObject_GetAttr(m, g, ch)
	a = m.M
	u = ed
	goto a8
a9:
	cj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cj {
		goto X
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ck
	if ck != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aR
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	ag = m.Env.PyObject_VectorcallMethod(m, ef, b+96, int32(-2147483642), int32(0))
	a = m.M
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cl {
		goto Y
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cm
	if cm != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cn {
		goto Z
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = co
	if co != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	if ag == 0 {
		k = 836
		goto a
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cp {
		goto k
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cq
	if cq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto k
bf:
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		goto aa
	}
	ei = m.G15
	ej = *(*int32)(unsafe.Add(a, uint32(ei)))
	ek = m.Env.PyErr_GivenExceptionMatches(m, ct, ej)
	a = m.M
	if ek != 0 {
		goto bh
	}
	k = 843
	goto a
aa:
	cu = Fn10078(m, aX)
	a = m.M
	if cu != 0 {
		h = cu
		goto x
	}
	k = 843
	goto a
bh:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto aa
bb:
	aY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cx {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cx + 1
bi:
	cy = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cy {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cy + 1
bj:
	cz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cz {
		goto ab
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cA
	if cA != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ab:
	cB = b + 96
	j = aZ
	cC = 2
	n = aY
	goto bc
}
