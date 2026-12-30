//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p83"
	"unsafe"
)

func Fn388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var cP, d, aZ, cQ, au, cR, H, a0, cS, a1, a2, cT, cU, cV, av, cW int32
	var I, aw, a3, cX, cY, a4, cZ, ax, c0, J, a5, a6, c1, c2, c3, a7 int32
	var p, c4, a8, c5, a9, c6, c7, l, ba, bb, bc, bd, c8, ay, c9, K int32
	var be, bf, da, db, dc, bg, e, az, dd, bh, bi, de, df, dg, dh, di int32
	var dj, dk, dl, dm, dn, do, Z, dp, aA, aa, bj, b, bk, dq, aB, dr int32
	var L, bl, bm, ds, dt, du, bn, f, aC, dv, bo, bp, dw, dx, dy, dz int32
	var dA, dB, dC, dD, dE, dF, dG, ab, dH, aD, ac, bq, c, br, dI, aE int32
	var dJ, N, bs, bt, dK, dL, dM, bu, g, aF, dN, bv, bw, dO, dP, dQ int32
	var dR, dS, dT, dU, dV, dW, dX, dY, ad, dZ, aG, ae, bx, h, by, d0 int32
	var aH, d1, O, bz, bA, d2, d3, d4, bB, i, aI, d5, bC, bD, d6, d7 int32
	var d8, d9, ea, eb, ec, ed, ee, ef, eg, af, eh, aJ, ag, bE, n, bF int32
	var ei, aK, ej, P, bG, bH, ek, el, em, bI, j, aL, en, bJ, bK, eo int32
	var ep, eq, er, es, et, eu, ev, ew, ex, ey, ah, ez, ai, aM, bL, o int32
	var eA, eB, bM, bN, eC, eD, eE, eF, eG, Q, R, S, T, bO, bP, bQ int32
	var x, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, eH, aN, eI, U int32
	var b2, b3, eJ, eK, eL, b4, q, eM, b5, eN, b6, eO, eP, F, aj, b7 int32
	var b8, eQ, eR, aO, aP, b9, ca, cb, cc, G, V, cd, ce, cf, y, cg int32
	var ch, ci, cj, ck, cl, cm, cn, ak, co, eS, eT, eU, al, cp, cq, eV int32
	var aQ, eW, W, cr, cs, eX, eY, eZ, ct, cu, cv, aR, am, X, aS, aT int32
	var cw, cx, cy, cz, aU, aV, aW, aX, aY, Y, an, ao, ap, aq, ar, as int32
	var cA, cB, r, s, t, u, v, w, cC, cD, z, A, B, C, D, E int32
	var cE, cF, cG, cH, cI, cJ, cK, cL, cM, cN, k, cO, at int32
	cP = m.G0
	d = cP - 48
	m.G0 = d
	aZ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[0])))
	au = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[1])))
	cR = *(*int32)(unsafe.Add(a, uint32(au)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, au, cR)
	a = m.M
	if H == 0 {
		goto ai
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(H)))
	if a0 < 1073741824 {
		goto aj
	}
	cS = m.G5
	if H == cS {
		goto e
	}
c:
	cq = m.G1
	eV = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[0])))
	aQ = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[1])))
	eW = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, eV, aQ, eW)
	a = m.M
	if W == 0 {
		goto ak
	}
	cr = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cr {
		at = W
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = cr + 1
	at = W
f:
	m.G0 = d + 48
	return at
a:
	cO = m.G1
	Fn265(m, cO+3668, k, cO+1573)
	a = m.M
	at = 0
	goto f
d:
	if B == 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cE {
		goto g
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cF
	if cF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	if C == 0 {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cG {
		goto h
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cH
	if cH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	if D == 0 {
		goto i
	}
	cI = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cI {
		goto i
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cJ
	if cJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	if E == 0 {
		goto j
	}
	cK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cK {
		goto j
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cL
	if cL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	if A == 0 {
		k = z
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cM {
		k = z
		goto a
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cN
	if cN != 0 {
		k = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = z
	goto a
b:
	cC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cC {
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		goto d
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cD
	if cD != 0 {
		z = r
		A = s
		B = t
		C = u
		D = v
		E = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = r
	A = s
	B = t
	C = u
	D = v
	E = w
	goto d
k:
	cA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cA {
		goto t
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cB
	if cB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
t:
	if l == 0 {
		z = an
		A = ao
		B = ap
		C = aq
		D = ar
		E = as
		goto d
	}
	r = an
	s = ao
	t = ap
	u = aq
	v = ar
	w = as
	goto b
l:
	Y = aU
	an = aV
	ao = ba
	ap = aW
	aq = aX
	ar = aY
	as = 0
	goto k
u:
	cz = 0
	aU = cw
	aV = cx
	aW = cy
	aX = cz
	aY = cz
	goto l
m:
	cw = aS
	cx = aT
	cy = 0
	goto u
v:
	X = 0
	r = 133
	s = X
	t = X
	u = X
	v = X
	w = X
	goto b
w:
	am = 0
	r = 133
	s = am
	t = b
	u = am
	v = am
	w = am
	goto b
x:
	aR = 0
	r = 135
	s = aR
	t = b
	u = c
	v = aR
	w = aR
	goto b
y:
	cv = 0
	r = 135
	s = cv
	t = b
	u = c
	v = h
	w = cv
	goto b
z:
	r = 135
	s = 0
	t = b
	u = c
	v = h
	w = n
	goto b
A:
	aS = x
	aT = 136
	goto m
al:
	if 1073741823 < al {
		k = ak
		goto a
	}
	cu = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		k = ak
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = ak
	goto a
e:
	a4 = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	ax = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[2])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ax, c0)
	a = m.M
	if J == 0 {
		goto am
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		p = J
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a5 + 1
	p = J
B:
	c4 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[3])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if a9 == 0 {
		goto an
	}
	c6 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, p, a8)
	a = m.M
	l = c6
ao:
	ba = 0
	if l != 0 {
		goto ap
	}
	aS = p
	aT = 132
	goto m
C:
	if 1073741823 < aw {
		goto D
	}
	a3 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	cX = m.G5
	if I == cX {
		goto e
	}
	goto c
ai:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto E
	}
	cT = m.G18
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_GivenExceptionMatches(m, a2, cU)
	a = m.M
	if cV != 0 {
		goto aq
	}
	k = 131
	goto a
aj:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(H))) = a1
	I = H
	aw = a1
	goto C
E:
	av = Fn268(m, au)
	a = m.M
	if av != 0 {
		goto ar
	}
	k = 131
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ar:
	cW = *(*int32)(unsafe.Add(a, uint32(av)))
	I = av
	aw = cW
	goto C
D:
	cY = m.G5
	if I != cY {
		goto c
	}
	goto e
am:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto F
	}
	c1 = m.G18
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, a6, c2)
	a = m.M
	if c3 != 0 {
		goto as
	}
	k = 132
	goto a
F:
	a7 = Fn268(m, ax)
	a = m.M
	if a7 != 0 {
		p = a7
		goto B
	}
	k = 132
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
an:
	c7 = m.Env.PyObject_GetAttr(m, p, a8)
	a = m.M
	l = c7
	goto ao
ap:
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bb {
		goto G
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bc
	if bc != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	bd = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	ay = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[4])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, c8, ay, c9)
	a = m.M
	if K == 0 {
		goto at
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		e = K
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = be + 1
	e = K
H:
	az = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G14
	if az != dd {
		goto au
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if bh <= 1073741823 {
		goto av
	}
	b = e
n:
	bk = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[5])))
	dr = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dq, aB, dr)
	a = m.M
	if L == 0 {
		goto aw
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		f = L
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bl + 1
	f = L
I:
	aC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dv = m.G14
	if aC != dv {
		goto ax
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if bo <= 1073741823 {
		goto ay
	}
	c = f
o:
	br = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[0])))
	aE = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dI, aE, dJ)
	a = m.M
	if N == 0 {
		goto az
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		g = N
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bs + 1
	g = N
J:
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dN = m.G14
	if aF != dN {
		goto aA
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if bv <= 1073741823 {
		goto aB
	}
	h = g
p:
	by = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[0])))
	aH = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[7])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aH, d1)
	a = m.M
	if O == 0 {
		goto aC
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		i = O
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bz + 1
	i = O
K:
	aI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	d5 = m.G14
	if aI != d5 {
		goto aD
	}
	bC = *(*int32)(unsafe.Add(a, uint32(i)))
	if bC <= 1073741823 {
		goto aE
	}
	n = i
q:
	bF = m.G1
	ei = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[0])))
	aK = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[8])))
	ej = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, ei, aK, ej)
	a = m.M
	if P == 0 {
		goto aF
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		j = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bG + 1
	j = P
L:
	aL = *(*int32)(unsafe.Add(a, uint32(j)+4))
	en = m.G14
	if aL != en {
		goto aG
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if bJ <= 1073741823 {
		goto aH
	}
	o = j
r:
	eA = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eB
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	bM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = c
	bN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	eC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(n)+8))
	eG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Q = 25
	R = 31
	S = 2
	T = 7
	bO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+16))
	x = Fn387(m, d+16, 6, eC+eD+eE+eF+eG+18, bN<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bN)>>(uint(S)%32))&T|(bM<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bM)>>(uint(S)%32))&T)|(bO<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bO)>>(uint(S)%32))&T)|(bP<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bP)>>(uint(S)%32))&T)|(bQ<<(uint(Q)%32)>>(uint(R)%32)+int32(uint32(bQ)>>(uint(S)%32))&T))
	a = m.M
	if x != 0 {
		goto aI
	}
	r = 133
	s = o
	t = b
	u = c
	v = h
	w = n
	goto b
at:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto aJ
	}
	da = m.G18
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bf, db)
	a = m.M
	if dc == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aJ:
	bg = Fn268(m, ay)
	a = m.M
	if bg == 0 {
		goto v
	}
	e = bg
	goto H
M:
	if 1073741823 < aA {
		b = aa
		goto n
	}
	bj = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	if bj != 0 {
		b = aa
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = aa
	goto n
au:
	de = m.G12
	if az != de {
		goto aK
	}
	df = m.G12
	dg = *(*int32)(unsafe.Add(a, uint32(df)+44))
	dh = m.T0[dg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	Z = dh
N:
	if Z != 0 {
		goto aL
	}
	aS = e
	aT = 133
	goto m
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	aA = bi
	aa = e
	goto M
aK:
	di = m.G34
	if az == di {
		dj = m.G34
		dk = *(*int32)(unsafe.Add(a, uint32(dj)+44))
		dl = m.T0[dk].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		Z = dl
		goto N
	}
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[10])))
	do = m.Env.PyObject_Format(m, e, dn)
	a = m.M
	Z = do
	goto N
aL:
	dp = *(*int32)(unsafe.Add(a, uint32(e)))
	aA = dp
	aa = Z
	goto M
aw:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aM
	}
	ds = m.G18
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bm, dt)
	a = m.M
	if du == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bn = Fn268(m, aB)
	a = m.M
	if bn == 0 {
		goto w
	}
	f = bn
	goto I
O:
	if 1073741823 < aD {
		c = ac
		goto o
	}
	bq = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		c = ac
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = ac
	goto o
ax:
	dw = m.G12
	if aC != dw {
		goto aN
	}
	dx = m.G12
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+44))
	dz = m.T0[dy].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	ab = dz
P:
	if ab != 0 {
		goto aO
	}
	cw = f
	cx = 133
	cy = b
	goto u
ay:
	bp = bo + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bp
	aD = bp
	ac = f
	goto O
aN:
	dA = m.G34
	if aC == dA {
		dB = m.G34
		dC = *(*int32)(unsafe.Add(a, uint32(dB)+44))
		dD = m.T0[dC].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		ab = dD
		goto P
	}
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[10])))
	dG = m.Env.PyObject_Format(m, f, dF)
	a = m.M
	ab = dG
	goto P
aO:
	dH = *(*int32)(unsafe.Add(a, uint32(f)))
	aD = dH
	ac = ab
	goto O
az:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto aP
	}
	dK = m.G18
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_GivenExceptionMatches(m, bt, dL)
	a = m.M
	if dM == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aP:
	bu = Fn268(m, aE)
	a = m.M
	if bu == 0 {
		goto x
	}
	g = bu
	goto J
Q:
	if 1073741823 < aG {
		h = ae
		goto p
	}
	bx = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		h = ae
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = ae
	goto p
aA:
	dO = m.G12
	if aF != dO {
		goto aQ
	}
	dP = m.G12
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+44))
	dR = m.T0[dQ].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	ad = dR
R:
	if ad != 0 {
		goto aR
	}
	aU = g
	aV = 135
	aW = b
	aX = c
	aY = 0
	goto l
aB:
	bw = bv + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	aG = bw
	ae = g
	goto Q
aQ:
	dS = m.G34
	if aF == dS {
		dT = m.G34
		dU = *(*int32)(unsafe.Add(a, uint32(dT)+44))
		dV = m.T0[dU].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		ad = dV
		goto R
	}
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[10])))
	dY = m.Env.PyObject_Format(m, g, dX)
	a = m.M
	ad = dY
	goto R
aR:
	dZ = *(*int32)(unsafe.Add(a, uint32(g)))
	aG = dZ
	ae = ad
	goto Q
aC:
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		goto aS
	}
	d2 = m.G18
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bA, d3)
	a = m.M
	if d4 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aS:
	bB = Fn268(m, aH)
	a = m.M
	if bB == 0 {
		goto y
	}
	i = bB
	goto K
S:
	if 1073741823 < aJ {
		n = ag
		goto q
	}
	bE = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		n = ag
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = ag
	goto q
aD:
	d6 = m.G12
	if aI != d6 {
		goto aT
	}
	d7 = m.G12
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+44))
	d9 = m.T0[d8].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	af = d9
T:
	if af != 0 {
		goto aU
	}
	aU = i
	aV = 135
	aW = b
	aX = c
	aY = h
	goto l
aE:
	bD = bC + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = bD
	aJ = bD
	ag = i
	goto S
aT:
	ea = m.G34
	if aI == ea {
		eb = m.G34
		ec = *(*int32)(unsafe.Add(a, uint32(eb)+44))
		ed = m.T0[ec].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		af = ed
		goto T
	}
	ee = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[10])))
	eg = m.Env.PyObject_Format(m, i, ef)
	a = m.M
	af = eg
	goto T
aU:
	eh = *(*int32)(unsafe.Add(a, uint32(i)))
	aJ = eh
	ag = af
	goto S
aF:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aV
	}
	ek = m.G18
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_GivenExceptionMatches(m, bH, el)
	a = m.M
	if em == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aV:
	bI = Fn268(m, aK)
	a = m.M
	if bI == 0 {
		goto z
	}
	j = bI
	goto L
U:
	if 1073741823 < aM {
		o = ai
		goto r
	}
	bL = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bL
	if bL != 0 {
		o = ai
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = ai
	goto r
aG:
	eo = m.G12
	if aL != eo {
		goto aW
	}
	ep = m.G12
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+44))
	er = m.T0[eq].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	ah = er
V:
	if ah != 0 {
		goto aX
	}
	Y = j
	an = 135
	ao = ba
	ap = b
	aq = c
	ar = h
	as = n
	goto k
aH:
	bK = bJ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	ai = j
	aM = bK
	goto U
aW:
	es = m.G34
	if aL == es {
		et = m.G34
		eu = *(*int32)(unsafe.Add(a, uint32(et)+44))
		ev = m.T0[eu].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		ah = ev
		goto V
	}
	ew = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[10])))
	ey = m.Env.PyObject_Format(m, j, ex)
	a = m.M
	ah = ey
	goto V
aX:
	ez = *(*int32)(unsafe.Add(a, uint32(j)))
	ai = ah
	aM = ez
	goto U
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bR {
		goto W
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	if bS != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
W:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto Y
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		goto Z
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto aa
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
aa:
	b1 = m.G1
	eH = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[0])))
	aN = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[2])))
	eI = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, eH, aN, eI)
	a = m.M
	if U == 0 {
		goto aY
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		q = U
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = b2 + 1
	q = U
ab:
	eM = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eM)+uint32(_consts[11])))
	eN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eN)+72))
	if b6 == 0 {
		goto aZ
	}
	eO = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, q, b5)
	a = m.M
	F = eO
a0:
	if F != 0 {
		goto a1
	}
	aj = 0
	Y = x
	an = 136
	ao = q
	ap = aj
	aq = aj
	ar = aj
	as = aj
	goto k
aY:
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		goto a2
	}
	eJ = m.G18
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)))
	eL = m.Env.PyErr_GivenExceptionMatches(m, b3, eK)
	a = m.M
	if eL == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a2:
	b4 = Fn268(m, aN)
	a = m.M
	if b4 == 0 {
		goto A
	}
	q = b4
	goto ab
aZ:
	eP = m.Env.PyObject_GetAttr(m, q, b5)
	a = m.M
	F = eP
	goto a0
a1:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		goto ac
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ac:
	eQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eR = m.G23
	if eQ == eR {
		goto a3
	}
	G = 0
	V = l
	cd = d + 8
	ce = -2147483646
a4:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = G
	cf = 0
	y = Fn261(m, V, cd, ce, cf)
	a = m.M
	if G == cf {
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto s
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
s:
	ci = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ci {
		goto ad
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cj
	if cj != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
ad:
	ck = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ck {
		goto ae
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cl
	if cl != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
ae:
	cm = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cm {
		goto af
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cn
	if cn != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
af:
	ak = 132
	if y == 0 {
		k = ak
		goto a
	}
	co = m.G1
	eS = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[0])))
	eT = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[1])))
	eU = m.Env.PyDict_SetItem(m, eS, eT, y)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(y)))
	if eU < 0 {
		goto al
	}
	if 1073741823 < al {
		goto c
	}
	cp = al + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cp
	if cp != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a3:
	aO = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b9 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b9 + 1
a5:
	ca = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ca {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = ca + 1
a6:
	cb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cb {
		goto ag
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cc
	if cc != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ag:
	G = aP
	V = aO
	cd = d + 4
	ce = 3
	goto a4
ak:
	cs = m.Env.PyErr_Occurred(m)
	a = m.M
	if cs == 0 {
		goto ah
	}
	eX = m.G18
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	eZ = m.Env.PyErr_GivenExceptionMatches(m, cs, eY)
	a = m.M
	if eZ != 0 {
		goto a7
	}
	k = 138
	goto a
ah:
	ct = Fn268(m, aQ)
	a = m.M
	if ct != 0 {
		at = ct
		goto f
	}
	k = 138
	goto a
a7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto ah
}
func Fn1189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var db, b, aY, dc, aj, aZ, aA, a0, aB, a1, dd, de, aC, a2, aD, a3 int32
	var ak, df, dg, dh, di, dj, a4, aE, aF, a5, dk, a6, a7, aG, y, z int32
	var dl, dm, dn, do, a8, c, e, a9, dp, ba, dq, bb, dr, ds, h, aH int32
	var dt, du, dv, dw, bc, bd, be, bf, bg, bh, q, dx, bi, dy, bj, dz int32
	var dA, r, bk, bl, bm, bn, bo, bp, dB, bq, dC, br, dD, dE, n, bs int32
	var aI, dF, bt, aJ, bu, F, dG, bv, bw, bx, by, bz, bA, bB, d, dH int32
	var bC, dI, bD, dJ, dK, i, dL, dM, dN, dO, bE, bF, dP, dQ, dR, dS int32
	var dT, bG, bH, bI, bJ, dU, aK, dV, G, bK, bL, dW, dX, dY, bM, o int32
	var dZ, bN, d0, bO, d1, d2, k, bP, bQ, bR, d3, bS, d4, bT, d5, d6 int32
	var A, d7, d8, aL, aM, bU, bV, bW, bX, bY, B, H, bZ, b0, l, b1 int32
	var b2, b3, b4, b5, b6, d9, ea, eb, ec, b7, b8, b9, ca, cb, ed, ee int32
	var p, ef, cc, eg, cd, eh, ei, j, ce, cf, cg, ch, ej, ci, ek, cj int32
	var el, em, C, ck, cl, en, eo, D, cm, cn, co, cp, ep, eq, aN, aO int32
	var cq, cr, cs, ct, cu, E, al, cv, er, s, cw, I, cx, cy, cz, cA int32
	var cB, cC, aP, cD, cE, cF, cG, cH, cI, cJ, cK, cL, am, an, ao, ap int32
	var cM, J, t, K, L, cN, cO, aQ, aR, aS, aT, aU, aV, N, O, P int32
	var Q, R, S, cP, cQ, T, U, V, W, X, Y, Z, aa, ab, ac, cR int32
	var cS, ad, ae, af, ag, aq, ar, as, at, cT, cU, u, v, w, cV, cW int32
	var cX, cY, cZ, f, g, c0, es, aW, au, aX, c1, x, av, c2, c3, aw int32
	var c4, c5, ah, ax, et, eu, ev, ay, c6, c7, az, c8, c9, da, ai int32
	var ew int64
	_, _, _ = dh, dT, ev
	db = m.G0
	b = db - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aY = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dc
	ew = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ew
	if l3 == 0 {
		goto q
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto c
	}
	if aj == 0 {
		goto q
	}
	aZ = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto r
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + 20997
	df = m.G15
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, ak+99579, b+16)
	a = m.M
d:
	az = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if az == 0 {
		goto i
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c8 {
		goto i
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c9
	if c9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
i:
	da = m.G1
	Fn942(m, da+49515, 433, da+1742)
	a = m.M
	ai = 0
e:
	m.G0 = b + 96
	return ai
c:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ay == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c6 {
		goto d
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c7
	if c7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax + 20997
	et = m.G15
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	ev = m.Env.PyErr_Format(m, eu, ax+99579, b+48)
	a = m.M
	goto c
aa:
	ah = y + 2
	goto b
ab:
	ah = y + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a9 + 1
ac:
	dp = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[14])))
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dq)+72))
	if bb == 0 {
		goto ad
	}
	dr = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	h = dr
ae:
	aH = 435
	if h == 0 {
		f = e
		g = aH
		goto a
	}
	dt = m.G9
	if h == dt {
		goto s
	}
	du = m.G10
	if h == du {
		goto s
	}
	dv = m.G5
	if h != dv {
		goto af
	}
s:
	dw = m.G9
	be = base.B2i32(h == dw)
ag:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto t
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if be == 0 {
		d = e
		goto j
	}
	bh = m.Env.PyObject_Size(m, e)
	a = m.M
	if bh == -1 {
		f = e
		g = aH
		goto a
	}
	q = m.Env.PyLong_FromSsize_t(m, bh)
	a = m.M
	if q == 0 {
		f = e
		g = aH
		goto a
	}
	dx = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[14])))
	dy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bj == 0 {
		goto ah
	}
	dz = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	r = dz
ai:
	bk = 435
	if r != 0 {
		goto aj
	}
	J = 0
	t = q
	K = e
	L = bk
g:
	cN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cN {
		goto u
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cO
	if cO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aQ = J
	aR = K
	aS = 0
	aT = 0
	aU = L
ak:
	aV = 0
	if aQ == aV {
		T = aV
		U = aR
		V = aS
		W = aT
		X = aU
		goto k
	}
	N = aV
	O = aQ
	P = aR
	Q = aS
	R = aT
	S = aU
v:
	cP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cP {
		T = N
		U = P
		V = Q
		W = R
		X = S
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cQ
	if cQ != 0 {
		T = N
		U = P
		V = Q
		W = R
		X = S
		goto k
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	T = N
	U = P
	V = Q
	W = R
	X = S
k:
	if V == 0 {
		ad = T
		ae = U
		af = W
		ag = X
		goto l
	}
	Y = T
	Z = U
	aa = V
	ab = W
	ac = X
w:
	cR = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cR {
		ad = Y
		ae = Z
		af = ab
		ag = ac
		goto l
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cS
	if cS != 0 {
		ad = Y
		ae = Z
		af = ab
		ag = ac
		goto l
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	ad = Y
	ae = Z
	af = ab
	ag = ac
l:
	if af == 0 {
		u = ad
		v = ae
		w = ag
		goto m
	}
	aq = ad
	ar = ae
	as = af
	at = ag
al:
	cT = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cT {
		u = aq
		v = ar
		w = at
		goto m
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cU
	if cU != 0 {
		u = aq
		v = ar
		w = at
		goto m
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	u = aq
	v = ar
	w = at
m:
	if u == 0 {
		f = v
		g = w
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cV {
		f = v
		g = w
		goto a
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cW
	if cW != 0 {
		f = v
		g = w
		goto a
	}
	cX = u
	cY = v
	cZ = w
am:
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
	f = cY
	g = cZ
a:
	c0 = m.G1
	Fn942(m, c0+49515, g, c0+1742)
	a = m.M
	es = *(*int32)(unsafe.Add(a, uint32(f)))
	aW = es
	au = 0
	aX = f
an:
	if 1073741823 < aW {
		x = au
		goto n
	}
	c1 = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c1
	if c1 != 0 {
		x = au
		goto n
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	x = au
n:
	av = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if av == 0 {
		goto o
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < c2 {
		goto o
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = c3
	if c3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
o:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aw == 0 {
		ai = x
		goto e
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < c4 {
		ai = x
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = c5
	if c5 != 0 {
		ai = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ai = x
	goto e
x:
	a4 = (2 - l2) & 3
	if a4 == 0 {
		aG = l2
		goto ao
	}
	aE = l2
	aF = b + 72 + l2<<2
	a5 = a4
ap:
	dk = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dk == 0 {
		ah = aE
		goto b
	}
	a6 = aE + 1
	a7 = a5 + -1
	if a7 != 0 {
		aE = a6
		aF = aF + 4
		a5 = a7
		goto ap
	}
	aG = a6
ao:
	if uint32(l2+1) < 3 {
		goto f
	}
	y = aG
	z = b + 72 + aG<<2
aq:
	dl = *(*int32)(unsafe.Add(a, uint32(z)))
	if dl == 0 {
		ah = y
		goto b
	}
	dm = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if dm != 0 {
		goto ar
	}
	ah = y + 1
	goto b
X:
	di = m.G1
	dj = Fn1153(m, l3, aZ, b+80, b+72, l2, aj, di+49986)
	a = m.M
	if dj < 0 {
		goto c
	}
	goto x
q:
	if l2 != 2 {
		goto Z
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a2 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a2 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a3 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	goto f
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a1 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a1 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	dd = m.G1
	de = Fn1153(m, l3, aZ, b+80, b+72, l2, aj, dd+49986)
	a = m.M
	if de < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto x
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a0 + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aA
	goto r
ar:
	dn = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if dn == 0 {
		goto aa
	}
	do = *(*int32)(unsafe.Add(a, uint32(z+12)))
	if do == 0 {
		goto ab
	}
	a8 = y + 4
	if a8 != 2 {
		y = a8
		z = z + 16
		goto aq
	}
	goto f
ad:
	ds = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	h = ds
	goto ae
af:
	bc = 0
	bd = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bc <= bd {
		be = bd
		goto ag
	}
	J = bc
	t = h
	K = e
	L = 435
	goto g
h:
	cM = 0
	N = cM
	O = am
	P = an
	Q = cM
	R = ao
	S = ap
	goto v
y:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto z
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bI
	if bI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if bG == 0 {
		goto A
	}
	bJ = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[15])))
	aK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[16])))
	dV = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dU, aK, dV)
	a = m.M
	if G == 0 {
		goto aw
	}
	bK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bK {
		o = G
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bK + 1
	o = G
B:
	dZ = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[17])))
	d0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(d0)+72))
	if bO == 0 {
		goto ax
	}
	d1 = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, o, bN)
	a = m.M
	k = d1
ay:
	if k != 0 {
		goto az
	}
	bP = 0
	Y = bP
	Z = d
	aa = o
	ab = bP
	ac = 439
	goto w
C:
	dP = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dP
	dQ = m.G1
	dR = m.G15
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	dT = m.Env.PyErr_Format(m, dS, dQ+58385, b)
	a = m.M
	am = n
	an = e
	ao = 0
	ap = 436
	goto h
j:
	dH = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[18])))
	dI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dI)+72))
	if bD == 0 {
		goto aA
	}
	dJ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	i = dJ
aB:
	if i != 0 {
		goto aC
	}
	f = d
	g = 438
	goto a
ah:
	dA = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	r = dA
	goto ai
aj:
	bl = Fn1190(m, q, r)
	a = m.M
	if bl < 0 {
		J = r
		t = q
		K = e
		L = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		goto D
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	if bl == 0 {
		d = e
		goto j
	}
	dB = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[14])))
	dC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if br == 0 {
		goto aD
	}
	dD = m.T0[br].(func(*base.Module, int32, int32) int32)(m, c, bq)
	a = m.M
	n = dD
aE:
	if n != 0 {
		goto aF
	}
	f = e
	g = 436
	goto a
aD:
	dE = m.Env.PyObject_GetAttr(m, c, bq)
	a = m.M
	n = dE
	goto aE
aF:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bs)+56))
	if aI == 0 {
		goto C
	}
	dF = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if dF == 0 {
		goto C
	}
	bt = 436
	aJ = 0
	bu = m.G5
	F = m.Env.PySlice_New(m, bu, n, bu)
	a = m.M
	if F == aJ {
		am = n
		an = e
		ao = aJ
		ap = bt
		goto h
	}
	dG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bv = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, e, F)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto F
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
F:
	if bv == 0 {
		am = n
		an = e
		ao = aJ
		ap = bt
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto H
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	d = bv
	goto j
aA:
	dK = m.Env.PyObject_GetAttr(m, c, bC)
	a = m.M
	i = dK
	goto aB
aC:
	dL = m.G9
	if i == dL {
		goto I
	}
	dM = m.G10
	if i == dM {
		goto I
	}
	dN = m.G5
	if i != dN {
		goto aG
	}
I:
	dO = m.G9
	bG = base.B2i32(i == dO)
	goto y
aG:
	bE = 0
	bF = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE <= bF {
		bG = bF
		goto y
	}
	J = bE
	t = i
	K = d
	L = 438
	goto g
A:
	cK = *(*int32)(unsafe.Add(a, uint32(d)))
	if cK <= 1073741823 {
		goto aH
	}
	x = d
	goto n
aw:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto J
	}
	dW = m.G18
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = m.Env.PyErr_GivenExceptionMatches(m, bL, dX)
	a = m.M
	if dY != 0 {
		goto aI
	}
	f = d
	g = 439
	goto a
J:
	bM = Fn945(m, aK)
	a = m.M
	if bM != 0 {
		o = bM
		goto B
	}
	f = d
	g = 439
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ax:
	d2 = m.Env.PyObject_GetAttr(m, o, bN)
	a = m.M
	k = d2
	goto ay
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto K
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	d3 = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[18])))
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if bT == 0 {
		goto aJ
	}
	d5 = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, c, bS)
	a = m.M
	A = d5
aK:
	if A != 0 {
		goto aL
	}
	aq = 0
	ar = d
	as = k
	at = 439
	goto al
aJ:
	d6 = m.Env.PyObject_GetAttr(m, c, bS)
	a = m.M
	A = d6
	goto aK
aL:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d8 = m.G23
	if d7 == d8 {
		goto aM
	}
	bY = b + 84
	B = 0
	H = k
	bZ = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	b0 = 0
	l = Fn931(m, H, bY, bZ, b0)
	a = m.M
	if B == b0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b3 {
		goto L
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b4
	if b4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
L:
	b5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b5 {
		goto M
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b6
	if b6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
M:
	if l != 0 {
		goto aO
	}
	f = d
	g = 439
	goto a
aM:
	aL = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
aP:
	bV = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bV {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bV + 1
aQ:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	bY = b + 80
	B = aM
	H = aL
	bZ = 3
	goto aN
aO:
	d9 = m.G9
	if l == d9 {
		goto O
	}
	ea = m.G10
	if l == ea {
		goto O
	}
	eb = m.G5
	if l != eb {
		goto aR
	}
O:
	ec = m.G9
	b9 = base.B2i32(l == ec)
aS:
	ca = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ca {
		goto P
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cb
	if cb != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	if b9 != 0 {
		goto A
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[19])))
	p = Fn929(m, ee)
	a = m.M
	if p != 0 {
		goto aT
	}
	f = d
	g = 440
	goto a
aR:
	b7 = 0
	b8 = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if b7 <= b8 {
		b9 = b8
		goto aS
	}
	J = b7
	t = l
	K = d
	L = 439
	goto g
aT:
	ef = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[20])))
	eg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(eg)+72))
	if cd == 0 {
		goto aU
	}
	eh = m.T0[cd].(func(*base.Module, int32, int32) int32)(m, p, cc)
	a = m.M
	j = eh
aV:
	if j != 0 {
		goto aW
	}
	ce = 0
	Y = ce
	Z = d
	aa = p
	ab = ce
	ac = 440
	goto w
aU:
	ei = m.Env.PyObject_GetAttr(m, p, cc)
	a = m.M
	j = ei
	goto aV
aW:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto Q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ch {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ch + 1
aX:
	ej = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[18])))
	ek = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ek)+72))
	if cj == 0 {
		goto aY
	}
	el = m.T0[cj].(func(*base.Module, int32, int32) int32)(m, c, ci)
	a = m.M
	C = el
aZ:
	ck = 440
	if C != 0 {
		goto a0
	}
	cl = 0
	N = c
	O = j
	P = d
	Q = cl
	R = cl
	S = ck
	goto v
aY:
	em = m.Env.PyObject_GetAttr(m, c, ci)
	a = m.M
	C = em
	goto aZ
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	en = m.G1
	eo = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	D = m.Env.PyObject_VectorcallMethod(m, eo, b+80, int32(-2147483646), int32(0))
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto R
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	co = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < co {
		goto S
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cp
	if cp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
S:
	if D == 0 {
		am = j
		an = d
		ao = 0
		ap = ck
		goto h
	}
	ep = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eq = m.G23
	if ep == eq {
		goto a1
	}
	cu = b + 84
	E = j
	al = 0
	cv = -2147483648
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = al
	er = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[22])))
	if s == 0 {
		cD = E
		cE = D
		cF = al
		goto a3
	}
	cw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cw {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = cw + 1
a4:
	I = m.Env.PyObject_Vectorcall(m, E, cu, cv, s)
	a = m.M
	Fn894(m, al)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cx {
		goto T
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cy
	if cy != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
T:
	cz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
U:
	cB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cB {
		goto V
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cC
	if cC != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
V:
	if I != 0 {
		goto a5
	}
	aP = 0
	cD = aP
	cE = aP
	cF = aP
a3:
	aQ = cD
	aR = d
	aS = cE
	aT = cF
	aU = 440
	goto ak
a1:
	aN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < cq {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = cq + 1
a6:
	cr = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < cr {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = cr + 1
a7:
	cs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
W:
	cu = b + 80
	E = aN
	al = aO
	cv = 1
	goto a2
a5:
	cG = 0
	Fn983(m, I, cG, cG)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(I)))
	if !(cH <= 1073741823) {
		f = d
		g = 440
		goto a
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cI
	cJ = 440
	if cI != 0 {
		f = d
		g = cJ
		goto a
	}
	cX = I
	cY = d
	cZ = cJ
	goto am
aH:
	cL = cK + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cL
	aW = cL
	au = d
	aX = d
	goto an
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 27908
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 20997
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+99579, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn942(m, dc+27875, 503, dc+1742)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 27908
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 20997
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+99579, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn1153(m, l3, a0, b+56, b+72, l2, ae, dk+27908)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn1153(m, l3, a0, b+56, b+72, l2, ae, df+27908)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn942(m, c2+27875, f, c2+1742)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 508
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 512
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 512
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[25])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G23
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn931(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 509
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G18
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn945(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[26])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 511
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 511
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[27])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 514
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[27])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 514
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn1198(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	l = Fn929(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 512
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[28])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 512
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[26])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 512
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G23
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[29])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn894(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 512
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn983(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 512
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn1190(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[19])))
	n = Fn929(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 515
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[30])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 515
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[27])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 515
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G23
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[29])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 515
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn983(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 515
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn894(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 515
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn1205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 27848
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 20997
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+99579, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn942(m, dc+27809, 545, dc+1742)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 27848
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 20997
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+99579, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn1153(m, l3, a0, b+56, b+72, l2, ae, dk+27848)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn1153(m, l3, a0, b+56, b+72, l2, ae, df+27848)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn942(m, c2+27809, f, c2+1742)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 550
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 554
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 554
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[31])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G23
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn931(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 551
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G18
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn945(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[26])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 553
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 553
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[27])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 556
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[27])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 556
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn1198(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	l = Fn929(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 554
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[32])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 554
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[26])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 554
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G23
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[29])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn894(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 554
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn983(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 554
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn1190(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[19])))
	n = Fn929(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 557
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[33])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 557
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[27])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 557
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G23
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[29])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 557
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn983(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 557
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn894(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 557
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn1211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var dd, b, aZ, de, ae, a0, au, a1, av, a2, df, dg, aw, a3, ax, a4 int32
	var af, dh, di, dj, dk, dl, a5, ay, az, a6, dm, a7, a8, aA, w, x int32
	var dn, do, dp, dq, a9, k, ba, d, dr, bb, bc, ds, bd, dt, aB, du int32
	var C, be, bf, dv, dw, dx, bg, i, dy, dz, aC, aD, bh, bi, bj, bk int32
	var bl, D, y, bm, bn, c, bo, bp, bq, br, bs, bt, aE, dA, bu, dB int32
	var bv, dC, dD, z, bw, bx, by, dE, p, dF, bz, dG, bA, dH, dI, q int32
	var bB, aF, bC, bD, bE, bF, bG, bH, dJ, dK, l, dL, bI, dM, bJ, dN int32
	var dO, g, bK, bL, dP, bM, dQ, bN, dR, dS, j, dT, dU, ag, E, bO int32
	var bP, bQ, bR, dV, bS, aG, dW, bT, r, F, bU, bV, bW, bX, G, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, dX, b9, dY, ca, dZ, d0 int32
	var A, cb, cc, cd, d1, s, d2, ce, d3, cf, d4, d5, t, cg, ch, ci int32
	var cj, ck, cl, cm, cn, d6, d7, n, d8, co, d9, cp, ea, eb, h, cq int32
	var cr, ec, cs, ed, ct, ee, ef, u, eg, eh, aH, aI, cu, cv, cw, cx int32
	var ah, cy, cz, B, ei, v, cA, H, cB, cC, cD, cE, cF, cG, aJ, cH int32
	var cI, cJ, cK, cL, cM, cN, cO, ai, aK, aL, aM, aN, I, aO, cP, cQ int32
	var aP, aQ, aR, aS, aT, cR, cS, cT, aU, J, K, L, N, O, cU, cV int32
	var P, Q, R, S, T, U, V, W, cW, cX, X, Y, Z, aj, ak, al int32
	var cY, cZ, aa, ab, am, an, c0, c1, aV, aW, e, f, c2, ej, ao, aX int32
	var aY, c3, o, ap, c4, c5, aq, c6, c7, ac, ar, ek, el, em, as, c8 int32
	var c9, at, da, db, dc, ad int32
	var en int64
	_, _ = dj, em
	dd = m.G0
	b = dd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = de
	en = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = en
	if l3 == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto c
	}
	if ae == 0 {
		goto s
	}
	a0 = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto t
	case 2:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = af + 27787
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af + 20997
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, af+99579, b)
	a = m.M
d:
	at = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if at == 0 {
		goto k
	}
	da = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < da {
		goto k
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = db
	if db != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
k:
	dc = m.G1
	Fn942(m, dc+27753, 598, dc+1742)
	a = m.M
	ad = 0
e:
	m.G0 = b + 80
	return ad
c:
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as == 0 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c8 {
		goto d
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c9
	if c9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 27787
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ar + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ar + 20997
	ek = m.G15
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	em = m.Env.PyErr_Format(m, el, ar+99579, b+32)
	a = m.M
	goto c
Z:
	ac = w + 2
	goto b
aa:
	ac = w + 3
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ba + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	dr = m.G5
	if k != dr {
		goto ac
	}
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < bc {
		o = bb
		goto g
	}
	ds = m.G5
	ai = ds
	aK = bc + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aK
	ao = ai
	aX = ai
	aY = aK
ae:
	if 1073741823 < aY {
		o = ao
		goto g
	}
	c3 = aY + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = c3
	if c3 != 0 {
		o = ao
		goto g
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	o = ao
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ap == 0 {
		goto l
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < c4 {
		goto l
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = c5
	if c5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
l:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aq == 0 {
		ad = o
		goto e
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < c6 {
		ad = o
		goto e
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c7
	if c7 != 0 {
		ad = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	ad = o
	goto e
u:
	a5 = (2 - l2) & 3
	if a5 == 0 {
		aA = l2
		goto af
	}
	ay = l2
	az = b + 72 + l2<<2
	a6 = a5
ag:
	dm = *(*int32)(unsafe.Add(a, uint32(az)))
	if dm == 0 {
		ac = ay
		goto b
	}
	a7 = ay + 1
	a8 = a6 + -1
	if a8 != 0 {
		ay = a7
		az = az + 4
		a6 = a8
		goto ag
	}
	aA = a7
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	w = aA
	x = b + 72 + aA<<2
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(x)))
	if dn == 0 {
		ac = w
		goto b
	}
	do = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if do != 0 {
		goto ai
	}
	ac = w + 1
	goto b
W:
	dk = m.G1
	dl = Fn1153(m, l3, a0, b+56, b+72, l2, ae, dk+27787)
	a = m.M
	if dl < 0 {
		goto c
	}
	goto u
s:
	if l2 != 2 {
		goto Y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a3 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a4 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a4 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	goto f
t:
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a2 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a2 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	df = m.G1
	dg = Fn1153(m, l3, a0, b+56, b+72, l2, ae, df+27787)
	a = m.M
	if dg < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
X:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	goto t
ai:
	dp = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if dp == 0 {
		goto Z
	}
	dq = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if dq == 0 {
		goto aa
	}
	a9 = w + 4
	if a9 != 2 {
		w = a9
		x = x + 16
		goto ah
	}
	goto f
a:
	c2 = m.G1
	Fn942(m, c2+27753, f, c2+1742)
	a = m.M
	ej = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = 0
	aX = e
	aY = ej
	goto ae
m:
	e = k
	f = 603
	goto a
n:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = c
	f = aV
	goto a
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < c0 {
		e = c
		f = am
		goto a
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = c1
	if c1 != 0 {
		e = c
		f = am
		goto a
	}
	aV = am
	aW = an
	goto n
h:
	if ab == 0 {
		e = c
		f = aa
		goto a
	}
	am = aa
	an = ab
	goto v
w:
	cY = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cY {
		aa = aj
		ab = al
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cZ
	if cZ != 0 {
		aa = aj
		ab = al
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	aa = aj
	ab = al
	goto h
i:
	if Y == 0 {
		aa = X
		ab = Z
		goto h
	}
	aj = X
	ak = Y
	al = Z
	goto w
o:
	cW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cW {
		X = U
		Y = V
		Z = W
		goto i
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cX
	if cX != 0 {
		X = U
		Y = V
		Z = W
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	X = U
	Y = V
	Z = W
	goto i
j:
	if P == 0 {
		X = Q
		Y = R
		Z = S
		goto i
	}
	T = P
	U = Q
	V = R
	W = S
	goto o
p:
	cU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cU {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cV
	if cV != 0 {
		P = J
		Q = K
		R = L
		S = N
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	P = J
	Q = K
	R = L
	S = N
	goto j
x:
	aU = 0
	J = aU
	K = cS
	L = aU
	N = aU
	O = cT
	goto p
an:
	cR = 0
	J = cR
	K = 607
	L = g
	N = cR
	O = j
	goto p
y:
	if aT == 0 {
		P = aP
		Q = aQ
		R = aR
		S = aS
		goto j
	}
	J = aP
	K = aQ
	L = aR
	N = aS
	O = aT
	goto p
q:
	cP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cP {
		goto z
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cQ
	if cQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
z:
	aP = aL
	aQ = aN
	aR = aM
	aS = 0
	aT = aO
	goto y
ao:
	aL = 0
	aM = ag
	aN = 607
	I = E
	aO = j
	goto q
ac:
	bd = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[15])))
	aB = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[34])))
	du = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aB, du)
	a = m.M
	if C == 0 {
		goto ap
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		i = C
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	i = C
A:
	dy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dz = m.G23
	if dy == dz {
		goto aq
	}
	bl = b + 60
	D = i
	y = 0
	bm = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bn = 0
	c = Fn931(m, D, bl, bm, bn)
	a = m.M
	if y == bn {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	if c == 0 {
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto C
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	aE = m.Env.PyObject_Size(m, c)
	a = m.M
	if aE != -1 {
		goto as
	}
	e = c
	f = 604
	goto a
ap:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto at
	}
	dv = m.G18
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bf, dw)
	a = m.M
	if dx == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	bg = Fn945(m, aB)
	a = m.M
	if bg == 0 {
		goto m
	}
	i = bg
	goto A
aq:
	aC = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = bh + 1
au:
	bi = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bi {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bi + 1
av:
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bl = b + 56
	D = aC
	y = aD
	bm = 2
	goto ar
as:
	dA = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[26])))
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bv == 0 {
		goto aw
	}
	dC = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, d, bu)
	a = m.M
	z = dC
ax:
	bw = 606
	if z == 0 {
		e = c
		f = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto E
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	dE = m.G5
	if z == dE {
		goto F
	}
	p = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if p == 0 {
		e = c
		f = bw
		goto a
	}
	dF = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[26])))
	dG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(dG)+72))
	if bA == 0 {
		goto ay
	}
	dH = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, d, bz)
	a = m.M
	q = dH
az:
	bB = 606
	if q != 0 {
		goto aA
	}
	aF = 0
	aL = aF
	aM = aF
	aN = bB
	I = p
	aO = aF
	goto q
aw:
	dD = m.Env.PyObject_GetAttr(m, d, bu)
	a = m.M
	z = dD
	goto ax
F:
	dX = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[27])))
	dY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if ca == 0 {
		goto aB
	}
	dZ = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, d, b9)
	a = m.M
	A = dZ
aC:
	cb = 609
	if A == 0 {
		e = c
		f = cb
		goto a
	}
	cc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cc {
		goto G
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cd
	if cd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	d1 = m.G5
	if A == d1 {
		goto H
	}
	s = m.Env.PyLong_FromSsize_t(m, aE)
	a = m.M
	if s == 0 {
		e = c
		f = cb
		goto a
	}
	d2 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[27])))
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if cf == 0 {
		goto aD
	}
	d4 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, d, ce)
	a = m.M
	t = d4
aE:
	cg = 609
	if t != 0 {
		goto aF
	}
	ch = 0
	T = s
	U = cg
	V = ch
	W = ch
	goto o
ay:
	dI = m.Env.PyObject_GetAttr(m, d, bz)
	a = m.M
	q = dI
	goto az
aA:
	bC = 0
	bD = Fn1198(m, p, q)
	a = m.M
	if !(bC <= bD) {
		aL = q
		aM = 0
		aN = bB
		I = p
		aO = bC
		goto q
	}
	bE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bE {
		goto I
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bF
	if bF != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto J
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bH
	if bH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	if bD == 0 {
		goto F
	}
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[19])))
	l = Fn929(m, dK)
	a = m.M
	if l == 0 {
		e = c
		f = 607
		goto a
	}
	dL = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[35])))
	dM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bJ == 0 {
		goto aG
	}
	dN = m.T0[bJ].(func(*base.Module, int32, int32) int32)(m, l, bI)
	a = m.M
	g = dN
aH:
	if g != 0 {
		goto aI
	}
	cS = 607
	cT = l
	goto x
aG:
	dO = m.Env.PyObject_GetAttr(m, l, bI)
	a = m.M
	g = dO
	goto aH
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto K
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	dP = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[26])))
	dQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(dQ)+72))
	if bN == 0 {
		goto aJ
	}
	dR = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, d, bM)
	a = m.M
	j = dR
aK:
	if j != 0 {
		goto aL
	}
	aj = 607
	ak = g
	al = 0
	goto w
aJ:
	dS = m.Env.PyObject_GetAttr(m, d, bM)
	a = m.M
	j = dS
	goto aK
aL:
	dT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dU = m.G23
	if dT != dU {
		goto aM
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bO + 1
aN:
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bP + 1
aO:
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	dV = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[29])))
	if bS == 0 {
		goto ao
	}
	r = bS
	F = ag
	bU = b + 56
	bV = E
	bW = 1
aP:
	bX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bX {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bX + 1
aQ:
	G = m.Env.PyObject_Vectorcall(m, F, bU, bW, r)
	a = m.M
	Fn894(m, bV)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
M:
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
O:
	b4 = 607
	if G == 0 {
		e = c
		f = b4
		goto a
	}
	b5 = 0
	Fn983(m, G, b5, b5)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b6 {
		e = c
		f = b4
		goto a
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b7
	b8 = 607
	if b7 == 0 {
		aV = b8
		aW = G
		goto n
	}
	e = c
	f = b8
	goto a
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aG
	dW = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[29])))
	if bT == aG {
		goto an
	}
	r = bT
	F = g
	bU = b + 60
	bV = aG
	bW = -2147483648
	goto aP
aB:
	d0 = m.Env.PyObject_GetAttr(m, d, b9)
	a = m.M
	A = d0
	goto aC
H:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if cO <= 1073741823 {
		goto aR
	}
	o = c
	goto g
aD:
	d5 = m.Env.PyObject_GetAttr(m, d, ce)
	a = m.M
	t = d5
	goto aE
aF:
	ci = 0
	cj = Fn1190(m, s, t)
	a = m.M
	if cj < ci {
		T = s
		U = cg
		V = t
		W = ci
		goto o
	}
	ck = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ck {
		goto P
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cl
	if cl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
P:
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if cj == 0 {
		goto H
	}
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[19])))
	n = Fn929(m, d7)
	a = m.M
	if n == 0 {
		e = c
		f = 610
		goto a
	}
	d8 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[36])))
	d9 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(d9)+72))
	if cp == 0 {
		goto aS
	}
	ea = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, n, co)
	a = m.M
	h = ea
aT:
	if h != 0 {
		goto aU
	}
	am = 610
	an = n
	goto v
aS:
	eb = m.Env.PyObject_GetAttr(m, n, co)
	a = m.M
	h = eb
	goto aT
aU:
	cq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cq {
		goto R
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cr
	if cr != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ec = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[27])))
	ed = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if ct == 0 {
		goto aV
	}
	ee = m.T0[ct].(func(*base.Module, int32, int32) int32)(m, d, cs)
	a = m.M
	u = ee
aW:
	if u != 0 {
		goto aX
	}
	cS = 610
	cT = h
	goto x
aV:
	ef = m.Env.PyObject_GetAttr(m, d, cs)
	a = m.M
	u = ef
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eh = m.G23
	if eg == eh {
		goto aY
	}
	ah = 0
	cy = b + 60
	cz = -2147483648
	B = h
aZ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	ei = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[29])))
	if v != 0 {
		goto a0
	}
	cH = ah
	cI = u
	cJ = B
a1:
	aP = cH
	aQ = 610
	aR = 0
	aS = cI
	aT = cJ
	goto y
aY:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cu {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cu + 1
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = cv + 1
a3:
	cw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cw {
		goto S
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cx
	if cx != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
S:
	ah = aI
	cy = b + 56
	cz = 1
	B = aH
	goto aZ
a4:
	cK = 0
	Fn983(m, H, cK, cK)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(H)))
	if cL <= 1073741823 {
		goto a5
	}
	e = c
	f = 610
	goto a
a0:
	cA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cA {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = cA + 1
a6:
	H = m.Env.PyObject_Vectorcall(m, B, cy, cz, v)
	a = m.M
	Fn894(m, ah)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cB {
		goto T
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cC
	if cC != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	cD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cD {
		goto U
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cE
	if cE != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
U:
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cF {
		goto V
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cG
	if cG != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
V:
	if H != 0 {
		goto a4
	}
	aJ = 0
	cH = aJ
	cI = aJ
	cJ = aJ
	goto a1
a5:
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cM
	cN = 610
	if cM == 0 {
		aV = cN
		aW = H
		goto n
	}
	e = c
	f = cN
	goto a
aR:
	ai = c
	aK = cO + 1
	goto ad
}
func Fn2019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cF, b, aW, cG, W, aX, as, aY, at, aZ, cH, cI, au, a0, av, a1 int32
	var X, cJ, cK, cL, cM, cN, a2, aw, ax, a3, cO, a4, a5, ay, F, G int32
	var cP, cQ, cR, cS, a6, u, H, cT, cU, a7, cV, a8, a9, v, cW, az int32
	var w, cX, ba, aA, bb, aB, bc, cY, aC, g, h, bd, cZ, c0, x, be int32
	var bf, c1, bg, Y, bh, bi, bj, bk, bl, bm, Z, c2, aa, c3, y, z int32
	var A, n, c4, bn, c5, c6, c7, c8, c9, aD, bo, aE, bp, da, bq, aF int32
	var br, db, dc, aG, dd, aH, bs, de, B, o, df, bt, dg, dh, di, dj int32
	var dk, aI, bu, aJ, bv, dl, bw, aK, bx, dm, dn, aL, aM, do, aN, dp int32
	var K, by, bz, dq, dr, ds, dt, du, bA, i, dv, bB, dw, bC, dx, dy int32
	var j, dz, aO, bD, bE, dA, dB, L, N, bF, bG, aP, aQ, bH, bI, p int32
	var ab, ac, C, bJ, O, bK, bL, bM, bN, dC, ad, dD, bO, bP, dE, bQ int32
	var aR, dF, aS, dG, P, bR, bS, dH, dI, dJ, dK, dL, bT, k, dM, bU int32
	var dN, bV, dO, dP, l, dQ, aT, bW, bX, dR, dS, Q, R, bY, bZ, aU int32
	var aV, b0, b1, D, q, ae, af, b2, S, b3, b4, b5, b6, dT, b7, b8 int32
	var b9, ag, dU, ca, cb, dV, cc, cd, ce, dW, e, f, c, r, d, s int32
	var cf, ah, cg, ch, ci, cj, ck, cl, ai, cm, cn, aj, co, cp, ak, cq int32
	var cr, cs, ct, cu, cv, dX, dY, I, J, al, am, an, cw, cx, E, t int32
	var ao, cy, cz, T, ap, dZ, d0, d1, aq, cA, cB, ar, cC, cD, cE, U int32
	var V int32
	var d2 int64
	_, _ = cL, d1
	cF = m.G0
	b = cF - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aW = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cG
	d2 = *(*int64)(unsafe.Add(a, uint32(aW)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d2
	if l3 == 0 {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto d
	}
	if W == 0 {
		goto C
	}
	aX = l1 + l2<<2
	switch l2 {
	case 0:
		goto S
	case 1:
		goto D
	case 2:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = X + 35486
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = X + 20997
	cJ = m.G15
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, X+99579, b)
	a = m.M
e:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ar == 0 {
		goto l
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cC {
		goto l
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cD
	if cD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	cE = m.G1
	Fn1806(m, cE+35463, 535, cE+1136)
	a = m.M
	U = 0
	V = b
f:
	m.G0 = V + 96
	return U
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aq == 0 {
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cA {
		goto e
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cB
	if cB != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ap + 35486
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ap + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ap + 20997
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_Format(m, d0, ap+99579, b+32)
	a = m.M
	goto d
V:
	T = F + 2
	goto c
W:
	T = F + 3
	goto c
g:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	cT = m.G5
	if H != cT {
		goto X
	}
	cU = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a7 {
		goto Y
	}
	cV = m.G5
	*(*int32)(unsafe.Add(a, uint32(cV))) = a7 + 1
Y:
	a8 = m.G5
	al = a8
	am = b
	an = a8
Z:
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		E = al
		t = am
		goto m
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		E = al
		t = am
		goto m
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	E = al
	t = am
m:
	ao = *(*int32)(unsafe.Add(a, uint32(t)+76))
	if ao == 0 {
		U = E
		V = t
		goto f
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cy {
		U = E
		V = t
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cz
	if cz != 0 {
		U = E
		V = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
	U = E
	V = t
	goto f
E:
	a2 = (2 - l2) & 3
	if a2 == 0 {
		ay = l2
		goto aa
	}
	aw = l2
	ax = b + 72 + l2<<2
	a3 = a2
ab:
	cO = *(*int32)(unsafe.Add(a, uint32(ax)))
	if cO == 0 {
		T = aw
		goto c
	}
	a4 = aw + 1
	a5 = a3 + -1
	if a5 != 0 {
		aw = a4
		ax = ax + 4
		a3 = a5
		goto ab
	}
	ay = a4
aa:
	if uint32(l2+1) < 3 {
		goto g
	}
	F = ay
	G = b + 72 + ay<<2
ac:
	cP = *(*int32)(unsafe.Add(a, uint32(G)))
	if cP == 0 {
		T = F
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(G+4)))
	if cQ != 0 {
		goto ad
	}
	T = F + 1
	goto c
S:
	cM = m.G1
	cN = Fn1933(m, l3, aX, b+56, b+72, l2, W, cM+35486)
	a = m.M
	if cN < 0 {
		goto d
	}
	goto E
C:
	if l2 != 2 {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	a0 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a0 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a1 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = av
	goto g
D:
	at = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aZ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aZ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	cH = m.G1
	cI = Fn1933(m, l3, aX, b+56, b+72, l2, W, cH+35486)
	a = m.M
	if cI < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto E
T:
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aY {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aY + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	goto D
ad:
	cR = *(*int32)(unsafe.Add(a, uint32(G+8)))
	if cR == 0 {
		goto V
	}
	cS = *(*int32)(unsafe.Add(a, uint32(G+12)))
	if cS == 0 {
		goto W
	}
	a6 = F + 4
	if a6 != 2 {
		F = a6
		G = G + 16
		goto ac
	}
	goto g
X:
	a9 = b + 60
	v = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(v)+92))
	az = cW
ai:
	w = *(*int32)(unsafe.Add(a, uint32(az)))
	if w == 0 {
		goto aj
	}
	cX = m.G5
	if w != cX {
		goto ak
	}
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if ba != 0 {
		az = ba
		goto ai
	}
	aA = 0
	aC = aA
	g = aA
	h = aA
al:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bd + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	x = m.Env.PyObject_VectorcallMethod(m, c0, b+56, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	c1 = m.G1
	if x == 0 {
		goto an
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = aC
	if Y == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
n:
	if g == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if h == 0 {
		I = x
		J = H
		goto h
	}
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		I = x
		J = H
		goto h
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		I = x
		J = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	I = x
	J = H
h:
	if J == 0 {
		E = I
		t = b
		goto m
	}
	al = I
	am = b
	an = J
	goto Z
ak:
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bb + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bc {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bc + 1
ap:
	cY = m.Env.PyException_GetTraceback(m, w)
	a = m.M
	aC = w
	g = aB
	h = cY
	goto al
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	c2 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(v)+88))
	c3 = m.G26
	if aa != 0 {
		goto aq
	}
	e = 540
	f = c2 + 1136
a:
	c = 0
	r = e
	d = Z
	s = f
b:
	cf = *(*int32)(unsafe.Add(a, uint32(v)+92))
	ah = *(*int32)(unsafe.Add(a, uint32(cf)))
	*(*int32)(unsafe.Add(a, uint32(cf))) = aC
	if ah == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if h == 0 {
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ck {
		goto r
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cl
	if cl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if ai == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
s:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj == 0 {
		goto t
	}
	co = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < co {
		goto t
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cp
	if cp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
t:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ak == 0 {
		goto u
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cq {
		goto u
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cr
	if cr != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cs {
		goto v
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ct
	if ct != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto w
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	dX = m.G1
	Fn1806(m, dX+35463, r, s)
	a = m.M
	dY = *(*int32)(unsafe.Add(a, uint32(b)+72))
	I = 0
	J = dY
	goto h
aq:
	if x != 0 {
		goto ar
	}
	y = 540
as:
	if x != 0 {
		goto at
	}
	z = c1 + 1136
au:
	A = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	n = *(*int32)(unsafe.Add(a, uint32(c3)))
	if A == n {
		goto i
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if bn&67108864 == 0 {
		goto av
	}
	c5 = Fn1946(m, A, n)
	a = m.M
	aG = c5
G:
	if aG != 0 {
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(v)+88))
	aH = dd
aw:
	if aH == 0 {
		e = y
		f = z
		goto a
	}
	bs = aH
ax:
	de = m.G15
	B = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	o = *(*int32)(unsafe.Add(a, uint32(de)))
	if B == o {
		goto x
	}
	df = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if bt&67108864 == 0 {
		goto ay
	}
	dg = Fn1946(m, B, o)
	a = m.M
	aL = dg
H:
	if aL == 0 {
		e = y
		f = z
		goto a
	}
x:
	aM = m.G1
	Fn1806(m, aM+35463, y, z)
	a = m.M
	Fn1943(m, v, b+84, b+88, b+92)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[40])))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[41])))
	dp = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, do, aN, dp)
	a = m.M
	if K == 0 {
		goto az
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		i = K
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = by + 1
	i = K
I:
	dv = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[42])))
	dw = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if bC == 0 {
		goto aA
	}
	dx = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, i, bB)
	a = m.M
	j = dx
aB:
	dz = m.G1
	aO = 544
	if j != 0 {
		goto aC
	}
	c = 0
	r = aO
	d = i
	s = dz + 1136
	goto b
ar:
	y = 0
	goto as
at:
	z = 0
	goto au
J:
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
	dW = m.G1
	e = ce
	f = dW + 1136
	goto a
aD:
	ag = 0
	Fn1843(m, S, ag, ag)
	a = m.M
	dU = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if ca <= 1073741823 {
		goto aE
	}
	c = ag
	r = aT
	d = 0
	s = dU + 1136
	goto b
K:
	b9 = 0
	c = b9
	r = b7
	d = b9
	s = b8
	goto b
i:
	aR = m.G1
	Fn1806(m, aR+35463, y, z)
	a = m.M
	Fn1943(m, v, b+92, b+88, b+84)
	a = m.M
	dF = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[41])))
	dG = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	P = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aS, dG)
	a = m.M
	if P == 0 {
		goto aF
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		k = P
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bR + 1
	k = P
L:
	dM = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[43])))
	dN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(dN)+72))
	if bV == 0 {
		goto aG
	}
	dO = m.T0[bV].(func(*base.Module, int32, int32) int32)(m, k, bU)
	a = m.M
	l = dO
aH:
	dQ = m.G1
	aT = 542
	if l != 0 {
		goto aI
	}
	c = k
	r = aT
	d = Z
	s = dQ + 1136
	goto b
av:
	c6 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+84))
	if -1 < c7 {
		goto j
	}
	if -1 < bn {
		goto j
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if c8&1073741824 == 0 {
		goto j
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if c9&64 == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)+172))
	if aD == 0 {
		goto aJ
	}
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if bo < 1 {
		bs = aa
		goto ax
	}
	aE = aD + 16
	bp = bo
aK:
	da = *(*int32)(unsafe.Add(a, uint32(aE)))
	if da == n {
		goto i
	}
	bq = bp + -1
	if bq == 0 {
		aH = aa
		goto aw
	}
	aE = aE + 4
	bp = bq
	goto aK
j:
	dc = m.Env.PyErr_GivenExceptionMatches(m, A, n)
	a = m.M
	aG = dc
	goto G
aJ:
	aF = A
aL:
	if aF == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(aF)+128))
	if br == n {
		goto i
	}
	aF = br
	goto aL
aM:
	db = m.G21
	aG = base.B2i32(n == db)
	goto G
ay:
	dh = *(*int32)(unsafe.Add(a, uint32(B)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+84))
	if -1 < di {
		goto k
	}
	if -1 < bt {
		goto k
	}
	dj = *(*int32)(unsafe.Add(a, uint32(B)+84))
	if dj&1073741824 == 0 {
		goto k
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(o)+87)))
	if dk&64 == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(B)+172))
	if aI == 0 {
		goto aN
	}
	bu = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if bu < 1 {
		e = y
		f = z
		goto a
	}
	aJ = aI + 16
	bv = bu
aO:
	dl = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if dl == o {
		goto x
	}
	bw = bv + -1
	if bw == 0 {
		e = y
		f = z
		goto a
	}
	aJ = aJ + 4
	bv = bw
	goto aO
k:
	dn = m.Env.PyErr_GivenExceptionMatches(m, B, o)
	a = m.M
	aL = dn
	goto H
aN:
	aK = B
aP:
	if aK == 0 {
		goto aQ
	}
	bx = *(*int32)(unsafe.Add(a, uint32(aK)+128))
	if bx != o {
		aK = bx
		goto aP
	}
	goto x
aQ:
	dm = m.G21
	aL = base.B2i32(o == dm)
	goto H
az:
	bz = m.Env.PyErr_Occurred(m)
	a = m.M
	if bz == 0 {
		goto M
	}
	dq = m.G1
	dr = m.G18
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_GivenExceptionMatches(m, bz, ds)
	a = m.M
	if dt != 0 {
		goto aR
	}
	e = 544
	f = dq + 1136
	goto a
M:
	du = m.G1
	bA = Fn1809(m, aN)
	a = m.M
	if bA != 0 {
		i = bA
		goto I
	}
	e = 544
	f = du + 1136
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aA:
	dy = m.Env.PyObject_GetAttr(m, i, bB)
	a = m.M
	j = dy
	goto aB
aC:
	bD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bD {
		goto N
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bE
	if bE != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
N:
	dA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dB = m.G23
	if dA == dB {
		goto aS
	}
	p = 0
	ab = -2147483648
	ac = a9
	C = j
y:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	O = Fn1802(m, C, ac, ab)
	a = m.M
	if p == bJ {
		goto z
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto z
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	bM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	dC = m.G1
	if O != 0 {
		goto aT
	}
	b7 = aO
	b8 = dC + 1136
	goto K
aS:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bF + 1
aU:
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bG + 1
aV:
	aP = 1
	aQ = b + 56
	bH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bH {
		p = N
		ab = aP
		ac = aQ
		C = L
		goto y
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bI
	if bI != 0 {
		p = N
		ab = aP
		ac = aQ
		C = L
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = N
	ab = aP
	ac = aQ
	C = L
	goto y
aT:
	ad = 0
	Fn1843(m, O, ad, ad)
	a = m.M
	dD = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(O)))
	if !(bO <= 1073741823) {
		c = ad
		r = aO
		d = 0
		s = dD + 1136
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bP
	dE = m.G1
	bQ = 544
	if bP == 0 {
		cd = O
		ce = bQ
		goto J
	}
	c = ad
	r = bQ
	d = 0
	s = dE + 1136
	goto b
aF:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto P
	}
	dH = m.G1
	dI = m.G18
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bS, dJ)
	a = m.M
	if dK != 0 {
		goto aW
	}
	e = 542
	f = dH + 1136
	goto a
P:
	dL = m.G1
	bT = Fn1809(m, aS)
	a = m.M
	if bT != 0 {
		k = bT
		goto L
	}
	e = 542
	f = dL + 1136
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aG:
	dP = m.Env.PyObject_GetAttr(m, k, bU)
	a = m.M
	l = dP
	goto aH
aI:
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto Q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dS = m.G23
	if dR == dS {
		goto aX
	}
	D = l
	q = 0
	ae = a9
	af = -2147483648
A:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	S = Fn1802(m, D, ae, af)
	a = m.M
	if q == b2 {
		goto B
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b3 {
		goto B
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b4
	if b4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
R:
	dT = m.G1
	if S != 0 {
		goto aD
	}
	b7 = aT
	b8 = dT + 1136
	goto K
aX:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bY + 1
aY:
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bZ {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ + 1
aZ:
	aU = 1
	aV = b + 56
	b0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b0 {
		D = Q
		q = R
		ae = aV
		af = aU
		goto A
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b1
	if b1 != 0 {
		D = Q
		q = R
		ae = aV
		af = aU
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	D = Q
	q = R
	ae = aV
	af = aU
	goto A
aE:
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	dV = m.G1
	cc = 542
	if cb == 0 {
		cd = S
		ce = cc
		goto J
	}
	c = ag
	r = cc
	d = 0
	s = dV + 1136
	goto b
}
func Fn3052(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, ce, b, at, G, au, V, av, W, aw, X, ax, cf, cg, Y, ay int32
	var Z, az, aa, aA, H, ch, ci, cj, ck, cl, aB, aC, ab, ac, cm, ad int32
	var ae, o, p, cn, co, cp, cq, aD, d, cr, aE, cs, ct, cu, aF, aG int32
	var aH, q, cv, aI, aJ, aK, I, aL, aM, aN, aO, cw, cx, cy, cz, aP int32
	var h, cA, cB, e, i, aQ, cC, cD, cE, af, cF, aR, cG, cH, cI, cJ int32
	var cK, cL, cM, cN, cO, cP, cQ, cR, t, j, aS, cS, cT, cU, aT, u int32
	var aU, aV, cV, cW, ag, ah, aW, aX, aY, aZ, v, a0, ai, a1, w, a2 int32
	var a3, a4, a5, a6, a7, a8, aj, a9, cX, cY, cZ, c0, ba, c1, ak, c2 int32
	var x, bb, bc, c3, c4, c5, bd, f, k, be, c6, c7, c8, bf, c9, da int32
	var y, bg, bh, db, dc, al, am, bi, bj, bk, bl, r, z, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, J, bw, bx, K, by, dd, de, df, dg int32
	var dh, di, dj, bz, an, dk, bA, ao, A, dl, dm, bB, bC, dn, g, bD int32
	var do, dp, dq, bE, bF, ap, dr, bG, ds, B, dt, C, bH, bI, du, dv int32
	var L, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, dw, dx, dy, dz, dA, dB int32
	var dC, dD, dE, dF, D, bS, bT, bU, bV, aq, N, ar, bW, bX, l, n int32
	var bY, bZ, c, b0, s, O, b1, b2, P, b3, b4, Q, b5, b6, E, R int32
	var dG, dH, dI, S, b7, b8, T, b9, ca, U, cb, cc, cd, F int32
	var dJ, dK int64
	_, _, _, _, _, _, _, _, _, _, _ = cj, cu, cy, cE, cZ, c8, df, dq, dA, dF, dI
	as = 0
	ce = m.G0
	b = ce - 256
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 0
	at = m.G1
	dJ = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = dK
	if l3 == as {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto p
	}
	au = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+160))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = H + 66288
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = H + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H + 20997
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, H+99579, b+144)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if T == 0 {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b9 {
		goto h
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ca
	if ca != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	U = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if U == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	cd = m.G1
	Fn2794(m, cd+66241, 1938, cd+779)
	a = m.M
	F = 0
e:
	m.G0 = b + 256
	return F
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if S == 0 {
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b7 {
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b8
	if b8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+192))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = R + 66288
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = R + 20997
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, R+99579, b+176)
	a = m.M
	goto c
S:
	E = p + 2
	goto b
T:
	E = p + 3
	goto b
U:
	E = l2 + ac
	goto b
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cr = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if cr != 0 {
		goto V
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE + 45640
	cs = m.G16
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, aE+54049, b)
	a = m.M
	c = 1940
a:
	b0 = m.G1
	Fn2794(m, b0+66241, c, b0+779)
	a = m.M
	s = 0
s:
	O = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if O == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+236))
	if P == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+240))
	if Q == 0 {
		F = s
		goto e
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b5 {
		F = s
		goto e
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b6
	if b6 != 0 {
		F = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	F = s
	goto e
t:
	aB = 3
	aC = l2 & aB
	if aC == aB {
		ae = l2
		goto W
	}
	ab = b + 232 + l2<<2
	ac = 0
X:
	cm = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cm == 0 {
		goto U
	}
	ad = ac + 1
	if aC^ad != 3 {
		ab = ab + 4
		ac = ad
		goto X
	}
	ae = l2 + ad
W:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 232 + ae<<2
	p = ae
Y:
	cn = *(*int32)(unsafe.Add(a, uint32(o)))
	if cn == 0 {
		E = p
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if co != 0 {
		goto Z
	}
	E = p + 1
	goto b
P:
	ck = m.G1
	cl = Fn2901(m, l3, au, b+208, b+232, l2, G, ck+66288)
	a = m.M
	if cl < 0 {
		goto c
	}
	goto t
p:
	if l2 != 3 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < az {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = az + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = aa
	goto f
q:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = X
	cf = m.G1
	cg = Fn2901(m, l3, au, b+208, b+232, l2, G, cf+66288)
	a = m.M
	if cg < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
r:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = W
	goto q
Q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = V
	goto r
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cp == 0 {
		goto S
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cq == 0 {
		goto T
	}
	aD = p + 4
	if aD != 3 {
		o = o + 16
		p = aD
		goto Y
	}
	goto f
V:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+232))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+240))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+236))
	q = Fn2993(m, aG, aH)
	a = m.M
	if q == 0 {
		c = 1940
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = Fn2915(m, cv, q, 1)
	a = m.M
	if aI != 0 {
		goto ag
	}
	aq = 1940
	N = q
	ar = 0
ah:
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto u
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if ar == 0 {
		c = aq
		goto a
	}
	l = aq
	n = ar
g:
	bY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bY {
		c = l
		goto a
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ
	if bZ != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = l
	goto a
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	I = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = aI
	if I == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if aN == 0 {
		aO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = aO + 45636
		cw = m.G16
		cx = *(*int32)(unsafe.Add(a, uint32(cw)))
		cy = m.Env.PyErr_Format(m, cx, aO+54049, b+16)
		a = m.M
		c = 1941
		goto a
	}
	cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aP = Fn2963(m, cz, aN)
	a = m.M
	if !(0 <= aP) {
		c = 1941
		goto a
	}
	if aP == 0 {
		goto ai
	}
	h = 1942
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[46])))
	e = Fn2776(m, cB)
	a = m.M
	if e == 0 {
		c = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if i != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aQ + 45636
	cC = m.G16
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, aQ+54049, b+128)
	a = m.M
ak:
	D = 0
al:
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto w
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	if D == 0 {
		c = h
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bU {
		c = h
		goto a
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bV
	if bV != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = h
	goto a
ai:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aj != 0 {
		goto am
	}
	a9 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a9 + 45334
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a9+54049, b+32)
	a = m.M
	c = 1943
	goto a
aj:
	af = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cF = m.G14
	if af != cF {
		goto an
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		j = i
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aR + 1
	cG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	t = cG
m:
	if t == 0 {
		goto ak
	}
	j = t
ao:
	aS = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = j
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = Fn2942(m, b+208, 3, cU+38, aT<<25>>31+int32(uint32(aT)>>2)&7)
	a = m.M
	if u == 0 {
		D = j
		goto al
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	cV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G23
	if cV == cW {
		goto ap
	}
	v = e
	a0 = b + 252
	ai = 0
	a1 = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = u
	w = Fn2784(m, v, a0, a1, 0)
	a = m.M
	Fn2762(m, ai)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if w == 0 {
		c = h
		goto a
	}
	a6 = 0
	Fn2831(m, w, a6, a6)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		c = h
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = h
	goto a
an:
	cH = m.G12
	if af == cH {
		cI = m.G12
		cJ = *(*int32)(unsafe.Add(a, uint32(cI)+44))
		cK = m.T0[cJ].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		t = cK
		goto m
	}
	cL = m.G34
	if af == cL {
		cM = m.G34
		cN = *(*int32)(unsafe.Add(a, uint32(cM)+44))
		cO = m.T0[cN].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		t = cO
		goto m
	}
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[49])))
	cR = m.Env.PyObject_Format(m, i, cQ)
	a = m.M
	t = cR
	goto m
ap:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aX {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX + 1
as:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	v = ag
	a0 = b + 248
	ai = ah
	a1 = 2
	goto aq
am:
	c0 = m.G5
	if aj != c0 {
		g = aj
		goto B
	}
	ba = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[50])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[51])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if x == 0 {
		goto at
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		f = x
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
	f = x
C:
	k = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if k != 0 {
		goto au
	}
	be = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = be + 31632
	c6 = m.G16
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, be+54049, b+48)
	a = m.M
	l = 1944
	n = f
	goto g
D:
	dB = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = dB
	dC = m.G1
	dD = m.G15
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+58385, b+112)
	a = m.M
	l = 1946
	n = g
	goto g
E:
	dw = *(*int32)(unsafe.Add(a, uint32(bz)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dw
	dx = m.G1
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+36157, b+80)
	a = m.M
	c = 1945
	goto a
B:
	if g != 0 {
		goto av
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD + 45334
	do = m.G16
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, bD+54049, b+96)
	a = m.M
	c = 1946
	goto a
at:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto F
	}
	c3 = m.G18
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bc, c4)
	a = m.M
	if c5 != 0 {
		goto aw
	}
	c = 1944
	goto a
F:
	bd = Fn2797(m, ak)
	a = m.M
	if bd != 0 {
		f = bd
		goto C
	}
	c = 1944
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
au:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bf + 1
ax:
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[52])))
	y = m.Env.PyBytes_Join(m, da, k)
	a = m.M
	if y == 0 {
		aq = 1944
		N = k
		ar = f
		goto ah
	}
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	db = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dc = m.G23
	if db == dc {
		goto ay
	}
	r = 0
	z = f
	bm = b + 212
	bn = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = r
	bo = 0
	bp = Fn2784(m, z, bm, bn, bo)
	a = m.M
	if r == bo {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto H
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto I
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	if bp != 0 {
		goto aA
	}
	c = 1944
	goto a
ay:
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	am = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bi + 1
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bj + 1
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto J
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	r = am
	z = al
	bm = b + 208
	bn = 2
	goto az
aA:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bp
	if J == 0 {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if K == 0 {
		by = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = by + 31632
		dd = m.G16
		de = *(*int32)(unsafe.Add(a, uint32(dd)))
		df = m.Env.PyErr_Format(m, de, by+54049, b+64)
		a = m.M
		c = 1945
		goto a
	}
	dg = m.G5
	if K == dg {
		dh = m.G1
		di = m.G15
		dj = *(*int32)(unsafe.Add(a, uint32(di)))
		m.Env.PyErr_SetString(m, dj, dh+57993)
		a = m.M
		c = 1945
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bz)+56))
	if an == 0 {
		goto E
	}
	dk = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if dk == 0 {
		goto E
	}
	bA = 1945
	ao = m.G5
	A = m.Env.PySlice_New(m, ao, ao, ao)
	a = m.M
	if A == 0 {
		c = bA
		goto a
	}
	dl = *(*int32)(unsafe.Add(a, uint32(an)+8))
	dm = m.T0[dl].(func(*base.Module, int32, int32, int32) int32)(m, K, A, 0)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if dm < 0 {
		c = bA
		goto a
	}
	dn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	g = dn
	goto B
av:
	bE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bE {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bE + 1
aD:
	bF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if ap == 0 {
		goto D
	}
	dr = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if dr == 0 {
		goto D
	}
	bG = 1946
	ds = m.G5
	B = m.Env.PySlice_New(m, aH, aG, ds)
	a = m.M
	if B == 0 {
		l = bG
		n = g
		goto g
	}
	dt = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	C = m.T0[dt].(func(*base.Module, int32, int32) int32)(m, aF, B)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bH {
		goto L
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bI
	if bI != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
L:
	if C == 0 {
		l = bG
		n = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = C
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = g
	L = m.Env.PyObject_VectorcallMethod(m, dv, b+208, int32(-2147483646), int32(0))
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto M
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto N
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
N:
	if L == 0 {
		c = 1946
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
O:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		s = bP
		goto s
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	s = bR
	goto s
}
func Fn3501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cX, b, au, cY, av, aw, a5, ax, a6, ay, a7, az, a8, cZ, a9, c0 int32
	var ba, c1, J, bb, aA, bc, c2, K, bd, aB, be, c3, bf, c4, bg, aC int32
	var c5, L, c6, c7, c8, N, bh, bi, q, O, bj, bk, P, bl, bm, bn int32
	var Q, bo, aD, aE, aF, aG, bp, c9, R, bq, aH, da, S, br, aI, db int32
	var bs, dc, bt, f, d, B, r, bu, bv, bw, aJ, dd, de, e, bx, by int32
	var s, df, bz, bA, bB, dg, dh, di, T, bC, bD, U, bE, bF, V, bG int32
	var bH, bI, t, dj, aK, i, dk, bJ, aL, bK, aM, bL, dl, j, k, l int32
	var dm, dn, aN, bM, do, dp, aO, u, v, W, aP, dq, dr, ds, X, bN int32
	var bO, bP, bQ, bR, bS, bT, bU, c, bV, bW, bX, bY, bZ, b0, b1, b2 int32
	var dt, du, dv, dw, aQ, dx, dy, dz, dA, Y, b3, b4, b5, dB, dC, dD int32
	var dE, aR, dF, dG, dH, dI, aS, b6, b7, C, Z, aa, ab, h, b8, dJ int32
	var aT, dK, D, b9, ca, dL, dM, dN, cb, g, aU, E, dO, dP, aV, aW int32
	var cc, cd, ce, cf, F, cg, w, ch, x, ci, cj, ck, cl, cm, cn, aX int32
	var y, co, cp, cq, cr, cs, ct, cu, cv, cw, ac, ad, cx, cy, ae, af int32
	var cz, cA, n, cB, cC, aY, aZ, ag, ah, ai, aj, ak, cD, a0, a1, a2 int32
	var a3, a4, al, am, an, ao, ap, cE, cF, o, z, A, p, cG, cH, cI int32
	var cJ, cK, cL, aq, cM, cN, ar, cO, cP, as, cQ, cR, at, cS, cT, G int32
	var cU, dQ, dR int64
	var dS, cV, H, dT, cW, I float64
	_, _, _ = c8, df, di
	cX = m.G0
	b = cX - 112
	m.G0 = b
	cU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cU
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	au = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cY
	dQ = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dQ
	dR = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dR
	if l3 == 0 {
		goto z
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av < 0 {
		goto j
	}
	if av == 0 {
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
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 32451
	df = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto af
	}
	bz = s + 4790
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	if l2 < 1 {
		goto ah
	}
	bA = 4
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	if l2 < 1 {
		goto aj
	}
	bB = s + 20997
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bB
	dg = m.G15
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, s+99579, b)
	a = m.M
b:
	T = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if T == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	bI = m.G1
	Fn3334(m, bI+32437, 511, bI+2103)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
d:
	if o == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	cI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cI {
		goto E
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cJ
	if cJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	cK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cK {
		goto F
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cL
	if cL != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aq == 0 {
		goto o
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cM {
		goto o
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cN
	if cN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ar == 0 {
		goto p
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cO {
		goto p
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cP
	if cP != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as == 0 {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cQ {
		goto q
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cR
	if cR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at == 0 {
		G = p
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cS {
		G = p
		goto c
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cT
	if cT != 0 {
		G = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	G = p
	goto c
G:
	cE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cE {
		o = al
		z = am
		A = an
		p = ao
		goto d
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cF
	if cF != 0 {
		o = al
		z = am
		A = an
		p = ao
		goto d
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	o = al
	z = am
	A = an
	p = ao
	goto d
H:
	if a4 == 0 {
		o = a0
		z = a1
		A = a2
		p = a3
		goto d
	}
	al = a0
	am = a1
	an = a2
	ao = a3
	ap = a4
	goto G
e:
	cD = m.G1
	Fn3334(m, cD+32437, ak, cD+2103)
	a = m.M
	a0 = ag
	a1 = ah
	a2 = ai
	a3 = 0
	a4 = aj
	goto H
al:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(t)+92))
	aK = dj
am:
	i = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i == 0 {
		goto an
	}
	dk = m.G5
	if i != dk {
		goto ao
	}
an:
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if bJ != 0 {
		aK = bJ
		goto am
	}
	aL = 0
	j = aL
	k = aL
	l = aL
ap:
	dm = m.G5
	if B != dm {
		goto aq
	}
	dn = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[57])))
	bM = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bM {
		c = aN
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bM + 1
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[57])))
	c = dp
f:
	if k == 0 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto r
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bX {
		goto s
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bY
	if bY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if l == 0 {
		goto t
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bZ {
		goto t
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b0
	if b0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	b1 = Fn3502(m, e, c)
	a = m.M
	if 0 <= b1 {
		goto ar
	}
	aY = c
	aZ = 530
I:
	ag = aY
	ah = d
	ai = f
	aj = e
	ak = aZ
	goto e
g:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
as:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
at:
	bw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bw {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bw + 1
au:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	e = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), aJ)
	a = m.M
	bx = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bx {
		goto J
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = by
	if by != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if e != 0 {
		goto al
	}
	ag = aJ
	ah = d
	ai = f
	aj = 0
	ak = 525
	goto e
z:
	q = 0
	switch l2 + -1 {
	case 0:
		aD = q
		aE = q
		aF = q
		goto K
	case 1:
		bm = q
		bn = q
		goto L
	case 2:
		bk = q
		goto M
	case 3:
		goto av
	default:
		goto ae
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bi
	if bi != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
A:
	cZ = m.G1
	a9 = 0
	c0 = Fn3419(m, l3, l1+l2<<2, b+64, b+96, l2, av, cZ+32451, a9)
	a = m.M
	if c0 < a9 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ba != 0 {
		aA = ba
		goto aw
	}
	c1 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[59])))
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bb + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	aA = J
aw:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bc != 0 {
		aB = bc
		goto ay
	}
	c2 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[60])))
	bd = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bd {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bd + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	aB = K
ay:
	be = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if be != 0 {
		aC = be
		goto aA
	}
	c3 = m.G5
	bf = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bf {
		goto aB
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bf + 1
aB:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bg
	aC = bg
aA:
	if l2 != 0 {
		f = aB
		d = aA
		B = aC
		goto g
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if c5 != 0 {
		f = aB
		d = aA
		B = aC
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 32451
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 100125
	c6 = m.G15
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, L+99579, b+32)
	a = m.M
	goto j
B:
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a8 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a8 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	goto A
C:
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < a7 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = a7 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
	goto B
D:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < a6 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = a6 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	goto C
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < a5 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = a5 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	goto D
K:
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	bp = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bp {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bp + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aG
	if aE != 0 {
		aH = aE
		goto aH
	}
	c9 = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[59])))
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bq + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = R
	aH = R
aH:
	if aD != 0 {
		aI = aD
		goto aJ
	}
	da = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[60])))
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = br + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	aI = S
aJ:
	if aF != 0 {
		f = aI
		d = aH
		B = aF
		goto g
	}
	db = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < bs {
		goto aL
	}
	dc = m.G5
	*(*int32)(unsafe.Add(a, uint32(dc))) = bs + 1
aL:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	f = aI
	d = aH
	B = bt
	goto g
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	aD = bm
	aE = Q
	aF = bn
	goto K
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bl {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bl + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	bm = P
	bn = bk
	goto L
av:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bj {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bj + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	bk = O
	goto M
af:
	bz = s + 5543
	goto ag
ah:
	bA = 1
	goto ai
aj:
	bB = s + 100125
	goto ak
ao:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bK + 1
aP:
	aM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bL {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bL + 1
aQ:
	dl = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	j = i
	k = aM
	l = dl
	goto ap
N:
	aY = c
	aZ = 531
	goto I
O:
	ag = c
	ah = d
	ai = f
	aj = Y
	ak = 532
	goto e
P:
	h = Fn3461(m, ab, C)
	a = m.M
	if h == 0 {
		goto h
	}
	b8 = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[61])))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62])))
	dK = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dJ, aT, dK)
	a = m.M
	if D == 0 {
		goto aR
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b9 {
		g = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b9 + 1
	g = D
Q:
	aU = 0
	E = Fn3460(m, Z, aa, aU)
	a = m.M
	if E == aU {
		ac = g
		ad = aU
		goto u
	}
	dO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dP = m.G23
	if dO == dP {
		goto aS
	}
	F = g
	cg = -2147483647
	w = 0
	ch = b + 68
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	x = Fn3320(m, F, ch, cg)
	a = m.M
	if w == 0 {
		goto v
	}
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto v
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	ck = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ck {
		goto R
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cl
	if cl != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
R:
	cm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cm {
		goto S
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cn
	if cn != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	if x == 0 {
		goto w
	}
	aX = 0
	y = Fn3460(m, h, x, aX)
	a = m.M
	if y == aX {
		ac = aX
		ad = x
		goto u
	}
	co = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < co {
		goto T
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cp
	if cp != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	cq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cq {
		goto U
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cr
	if cr != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	cs = 0
	ct = Fn3431(m, C, y, cs)
	a = m.M
	if ct != 0 {
		goto aU
	}
	ae = y
	af = cs
aV:
	cz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cz {
		n = af
		goto x
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cA
	if cA != 0 {
		n = af
		goto x
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	n = af
x:
	if n == 0 {
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cB {
		goto h
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cC
	if cC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	ag = aa
	ah = C
	ai = ab
	aj = Z
	ak = 534
	goto e
V:
	if Y == 0 {
		goto N
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto W
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b4
	if b4 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dB = m.G34
	dC = m.G1
	if b5 != dB {
		goto aW
	}
	dT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	I = dT
i:
	dI = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), I))
	a = m.M
	aS = dI
aX:
	if aS == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
X:
	C = f
	Z = Y
	aa = aS
	ab = d
	goto P
a:
	dA = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), H))
	a = m.M
	Y = dA
	goto V
aY:
	Fn3430(m, t, k, j, l)
	a = m.M
	aY = 0
	aZ = 527
	goto I
aq:
	aO = 0
	u = Fn3461(m, B, d)
	a = m.M
	if u == aO {
		aP = aO
		goto Y
	}
	v = Fn3461(m, f, d)
	a = m.M
	if v == 0 {
		aP = aO
		goto Y
	}
	W = m.Env.PyNumber_TrueDivide(m, u, v)
	a = m.M
	if W != 0 {
		goto aZ
	}
	aP = v
Y:
	Fn3307(m, u)
	a = m.M
	Fn3307(m, aP)
	a = m.M
	dq = m.G52
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = Fn3436(m, t, dr)
	a = m.M
	if ds == 0 {
		goto aY
	}
	X = *(*int32)(unsafe.Add(a, uint32(t)+88))
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = bN
	if X == bN {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
y:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
a0:
	Fn3430(m, t, k, j, l)
	a = m.M
	a0 = 0
	a1 = d
	a2 = f
	a3 = d
	a4 = e
	goto H
aZ:
	bR = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bR {
		goto Z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bS
	if bS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
Z:
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		c = W
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		c = W
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = W
	goto f
ar:
	if b1 == 0 {
		C = d
		Z = e
		aa = c
		ab = f
		goto P
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dt = m.G34
	du = m.G1
	if b2 == dt {
		dS = *(*float64)(unsafe.Add(a, uint32(e)+8))
		H = dS
		goto a
	}
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[60])))
	dw = m.G12
	if b2 != dw {
		goto a1
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aQ&1 != 0 {
		H = float64(0)
		goto a
	}
	if 15 < uint32(aQ) {
		goto a2
	}
	dx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	H = base.F64_convert_i32_s(dx * (1 - aQ&2))
	goto a
a1:
	dz = m.Env.PyNumber_Subtract(m, dv, e)
	a = m.M
	Y = dz
	goto V
a2:
	cV = m.Env.PyLong_AsDouble(m, e)
	a = m.M
	if base.F64_ne(cV, float64(-1)) != 0 {
		H = cV
		goto a
	}
	dy = m.Env.PyErr_Occurred(m)
	a = m.M
	if dy == 0 {
		H = float64(-1)
		goto a
	}
	goto N
aW:
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[60])))
	dE = m.G12
	if b5 != dE {
		goto a3
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aR&1 != 0 {
		I = float64(0)
		goto i
	}
	if 15 < uint32(aR) {
		goto a4
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = base.F64_convert_i32_s(dF * (1 - aR&2))
	goto i
a3:
	dH = m.Env.PyNumber_Subtract(m, dD, c)
	a = m.M
	aS = dH
	goto aX
a4:
	cW = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(cW, float64(-1)) != 0 {
		I = cW
		goto i
	}
	dG = m.Env.PyErr_Occurred(m)
	a = m.M
	if dG == 0 {
		I = float64(-1)
		goto i
	}
	goto O
u:
	cx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cx {
		goto aa
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cy
	if cy != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
aa:
	if ac == 0 {
		n = ad
		goto x
	}
	ae = ac
	af = ad
	goto aV
w:
	cw = 0
	ac = cw
	ad = cw
	goto u
aR:
	ca = m.Env.PyErr_Occurred(m)
	a = m.M
	if ca == 0 {
		goto a5
	}
	dL = m.G18
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_GivenExceptionMatches(m, ca, dM)
	a = m.M
	if dN == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a5:
	cb = Fn3337(m, aT)
	a = m.M
	if cb == 0 {
		goto w
	}
	g = cb
	goto Q
aS:
	aV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cc {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cc + 1
a6:
	cd = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < cd {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aV))) = cd + 1
a7:
	ce = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ce {
		goto ab
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cf
	if cf != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ab:
	F = aV
	cg = 2
	w = aW
	ch = b + 64
	goto aT
aU:
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		goto ac
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
ac:
	al = aa
	am = C
	an = ab
	ao = ct
	ap = Z
	goto G
}
func Fn3542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, cW, b, cX, az, aA, aN, cY, aO, cZ, w, V, c0, c1, c2, W int32
	var aP, aB, X, c3, c4, e, aQ, c5, aR, c6, aS, c7, Y, c8, c9, da int32
	var aT, aU, db, x, aC, dc, y, aV, dd, de, c, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, Z, df, dg, d, a7, a8, dh, a9, di, ba int32
	var dj, dk, h, aD, l, bb, dl, dm, dn, bc, do, dp, dq, dr, bd, ds int32
	var be, aE, dt, du, bf, dv, dw, dx, dy, bg, aa, bh, bi, bj, bk, bl int32
	var bm, dz, bn, dA, bo, dB, dC, f, ab, g, bp, dD, dE, dF, dG, bq int32
	var br, dH, dI, dJ, D, bs, dK, dL, dM, dN, bt, dO, bu, aF, dP, dQ int32
	var bv, dR, dS, dT, dU, bw, ac, bx, by, bz, bA, bB, bC, dV, bD, dW int32
	var bE, dX, dY, o, ad, n, dZ, d0, d1, d2, bF, d3, d4, d5, bG, d6 int32
	var d7, d8, d9, ea, ae, bH, bI, bJ, bK, bL, bM, bN, eb, bO, ec, bP int32
	var ed, ee, z, ef, af, eg, eh, ei, A, bQ, ej, ek, ag, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, ah, el, em, en, B, b0, eo, ep, ai, b1 int32
	var b2, b3, b4, b5, aG, aH, aI, aJ, aK, aj, ak, al, am, an, b6, b7 int32
	var Q, R, S, T, b8, b9, ca, cb, cc, cd, ce, cf, eq, er, C, cg int32
	var ch, ci, cj, es, et, aL, ck, cl, ao, cm, i, j, k, cn, co, cp int32
	var cq, cr, cs, ct, cu, cv, p, q, r, s, t, u, cw, cx, cy, cz int32
	var cA, cB, cC, cD, E, F, G, H, I, ap, aq, ar, as, at, cE, cF int32
	var au, av, aw, ax, cG, J, K, cH, cI, cJ, cK, L, N, O, P, cL int32
	var cM, cN, cO, cP, cQ, cR, cS, v, ay, cT, cU, cV, U int32
	var eu int64
	_, _ = c2, da
	aM = 0
	cW = m.G0
	b = cW - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	cX = m.G1
	eu = *(*int64)(unsafe.Add(a, uint32(cX)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eu
	if l3 == aM {
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if az < 0 {
		goto c
	}
	if az == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 16721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 100125
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, Y+99579, b)
	a = m.M
c:
	cV = m.G1
	Fn3334(m, cV+16714, 1020, cV+2103)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ay == 0 {
		U = v
		goto g
	}
	cT = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cT {
		U = v
		goto g
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cU
	if cU != 0 {
		U = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	U = v
	goto g
i:
	cL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cL {
		goto p
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cM
	if cM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if L == 0 {
		goto j
	}
	cN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cN {
		goto j
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cO
	if cO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if N == 0 {
		goto k
	}
	cP = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cP {
		goto k
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cQ
	if cQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	if P == 0 {
		v = O
		goto e
	}
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		v = O
		goto e
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		v = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	v = O
	goto e
q:
	L = cI
	N = cJ
	O = 0
	P = cK
	goto i
d:
	cH = m.G1
	Fn3334(m, cH+16714, J, cH+2103)
	a = m.M
	cI = c
	cJ = d
	cK = K
	goto q
h:
	cG = m.G1
	Fn3334(m, cG+16714, ax, cG+2103)
	a = m.M
	cI = au
	cJ = av
	cK = aw
	goto q
r:
	cE = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cE {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cF
	if cF != 0 {
		au = ap
		av = aq
		aw = as
		ax = at
		goto h
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	au = ap
	av = aq
	aw = as
	ax = at
	goto h
f:
	if G == 0 {
		au = E
		av = F
		aw = H
		ax = I
		goto h
	}
	ap = E
	aq = F
	ar = G
	as = H
	at = I
	goto r
s:
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
	E = cy
	F = cA
	G = cB
	H = cC
	I = cD
	goto f
b:
	cw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cw {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cx
	if cx != 0 {
		E = p
		F = r
		G = s
		H = t
		I = u
		goto f
	}
	cy = p
	cz = q
	cA = r
	cB = s
	cC = t
	cD = u
	goto s
t:
	cu = m.G1
	Fn3334(m, cu+16714, ct, cu+2103)
	a = m.M
	cv = 0
	L = cr
	N = cs
	O = cv
	P = cv
	goto i
V:
	cq = m.G1
	Fn3334(m, cq+16714, 1021, cq+2103)
	a = m.M
	v = X
	goto e
u:
	if x != 0 {
		goto W
	}
	aC = 0
	aj = aC
	ak = aC
	al = aC
	am = e
	an = 1023
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b6 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b7
	if b7 != 0 {
		Q = aj
		R = ak
		S = al
		T = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	Q = aj
	R = ak
	S = al
	T = an
l:
	if R == 0 {
		cr = Q
		cs = S
		ct = T
		goto t
	}
	b8 = Q
	b9 = R
	ca = S
	cb = T
Y:
	cc = 0
	p = b8
	q = b9
	r = ca
	s = cc
	t = cc
	u = cb
	goto b
Z:
	db = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	x = db
	goto u
aa:
	if w == 0 {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
m:
	X = 0
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[64])))
	e = Fn3316(m, c4, X, X)
	a = m.M
	if e == X {
		goto V
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
ab:
	c5 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[65])))
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if aS == 0 {
		goto Z
	}
	c7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	x = c7
	goto u
n:
	if l2 != 1 {
		goto U
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aP {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aP + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	aB = W
	goto m
o:
	cY = m.G1
	aO = 0
	cZ = Fn3419(m, l3, l1+l2<<2, b+64, b+60, l2, az, cY+16721, aO)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cZ < aO {
		goto aa
	}
	if l2 != 0 {
		aB = w
		goto m
	}
	if w != 0 {
		aB = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 16721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 100125
	c0 = m.G15
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, V+99579, b+32)
	a = m.M
	goto c
T:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = aN + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aA
	goto o
a:
	cn = *(*int32)(unsafe.Add(a, uint32(i)))
	if cn <= 1073741823 {
		goto ae
	}
	E = c
	F = d
	G = j
	H = 0
	I = k
	goto f
af:
	i = z
	j = d
	k = 1034
	goto a
ag:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto v
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
v:
	cf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cf {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cf + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, er, b+64, int32(-2147483646), int32(0))
	a = m.M
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto w
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ch
	if ch != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if C != 0 {
		goto ai
	}
	J = 1043
	K = 0
	goto d
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	dc = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[66])))
	if y != 0 {
		goto aj
	}
	a3 = x
	a4 = e
ak:
	a5 = 0
	aG = a5
	aH = a3
	aI = a5
	aJ = a4
	aK = 1022
al:
	if aJ == 0 {
		Q = aG
		R = aH
		S = aI
		T = aK
		goto l
	}
	aj = aG
	ak = aH
	al = aI
	am = aJ
	an = aK
	goto X
am:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
an:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, dg, b+64, int32(-2147483647), Z)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if d != 0 {
		goto ao
	}
	J = 1024
	K = Z
	goto d
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
ap:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[67])))
	c = m.Env.PyObject_VectorcallMethod(m, de, b+64, int32(-2147483647), y)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if c != 0 {
		goto am
	}
	a2 = 0
	a3 = a2
	a4 = a2
	goto ak
ao:
	dh = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[69])))
	di = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(di)+72))
	if ba == 0 {
		goto aq
	}
	dj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	h = dj
ar:
	if h != 0 {
		goto as
	}
	J = 1025
	K = Z
	goto d
aq:
	dk = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	h = dk
	goto ar
as:
	aD = 1026
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		i = h
		j = 0
		k = aD
		goto a
	}
	bb = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[70])))
	dm = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[71])))
	dn = m.Env.PyDict_SetItem(m, l, dl, dm)
	a = m.M
	if dn < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	bc = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[72])))
	dp = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[73])))
	dq = m.Env.PyDict_SetItem(m, l, do, dp)
	a = m.M
	if dq < 0 {
		i = h
		j = l
		k = aD
		goto a
	}
	dr = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[75])))
	ds = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if be == 0 {
		goto at
	}
	aE = 1025
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+10430)
	a = m.M
	if du != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	bf = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, h, bd, l)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bf != 0 {
		aa = bf
		goto B
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		i = h
		j = l
		k = aE
		goto a
	}
	dw = m.G1
	dx = m.G19
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+41256)
	a = m.M
	i = h
	j = l
	k = aE
	goto a
B:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto C
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	bl = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
E:
	dz = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[69])))
	dA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(dA)+72))
	if bo == 0 {
		goto au
	}
	dB = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, d, bn)
	a = m.M
	f = dB
av:
	if f != 0 {
		goto aw
	}
	J = 1028
	K = 0
	goto d
at:
	bg = m.Env.PyObject_Call(m, h, bd, l)
	a = m.M
	if bg != 0 {
		aa = bg
		goto B
	}
	i = h
	j = l
	k = 1025
	goto a
au:
	dC = m.Env.PyObject_GetAttr(m, d, bn)
	a = m.M
	f = dC
	goto av
aw:
	ab = 1029
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		b8 = c
		b9 = f
		ca = d
		cb = ab
		goto Y
	}
	bp = 0
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[76])))
	dF = m.G12
	dG = m.Env.PyDict_SetItem(m, g, dE, dF)
	a = m.M
	if dG < bp {
		p = c
		q = f
		r = d
		s = g
		t = bp
		u = ab
		goto b
	}
	bq = 0
	br = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[77])))
	dI = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[78])))
	dJ = m.Env.PyDict_SetItem(m, g, dH, dI)
	a = m.M
	if dJ < bq {
		p = c
		q = f
		r = d
		s = g
		t = bq
		u = ab
		goto b
	}
	D = 0
	bs = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[72])))
	dL = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[79])))
	dM = m.Env.PyDict_SetItem(m, g, dK, dL)
	a = m.M
	if dM < D {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = ab
		goto b
	}
	dN = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[80])))
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dO)+64))
	if bu == 0 {
		goto ax
	}
	aF = 1028
	dP = m.G1
	dQ = m.Env.Py_EnterRecursiveCall(m, dP+10430)
	a = m.M
	if dQ != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	bv = m.T0[bu].(func(*base.Module, int32, int32, int32) int32)(m, f, bt, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bv != 0 {
		ac = bv
		goto F
	}
	dR = m.Env.PyErr_Occurred(m)
	a = m.M
	if dR != 0 {
		p = c
		q = f
		r = d
		s = g
		t = D
		u = aF
		goto b
	}
	dS = m.G1
	dT = m.G19
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	m.Env.PyErr_SetString(m, dU, dS+41256)
	a = m.M
	p = c
	q = f
	r = d
	s = g
	t = D
	u = aF
	goto b
F:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
I:
	dV = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[69])))
	dW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dW)+72))
	if bE == 0 {
		goto ay
	}
	dX = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, d, bD)
	a = m.M
	o = dX
az:
	if o != 0 {
		goto aA
	}
	J = 1031
	K = 0
	goto d
ax:
	bw = m.Env.PyObject_Call(m, f, bt, g)
	a = m.M
	if bw != 0 {
		ac = bw
		goto F
	}
	p = c
	q = f
	r = d
	s = g
	t = D
	u = 1028
	goto b
ay:
	dY = m.Env.PyObject_GetAttr(m, d, bD)
	a = m.M
	o = dY
	goto az
aA:
	ad = 1032
	n = m.Env.PyDict_New(m)
	a = m.M
	if n == 0 {
		i = o
		j = 0
		k = ad
		goto a
	}
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[76])))
	d1 = m.G34
	d2 = m.Env.PyDict_SetItem(m, n, d0, d1)
	a = m.M
	if d2 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bF = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[77])))
	d4 = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[78])))
	d5 = m.Env.PyDict_SetItem(m, n, d3, d4)
	a = m.M
	if d5 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	bG = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[72])))
	d7 = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[81])))
	d8 = m.Env.PyDict_SetItem(m, n, d6, d7)
	a = m.M
	if d8 < 0 {
		i = o
		j = n
		k = ad
		goto a
	}
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[82])))
	ae = Fn3368(m, o, ea, n)
	a = m.M
	if ae == 0 {
		i = o
		j = n
		k = 1031
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto J
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
J:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto K
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	bL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
L:
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
aB:
	eb = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[83])))
	ec = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(ec)+72))
	if bP == 0 {
		goto aC
	}
	ed = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, e, bO)
	a = m.M
	z = ed
aD:
	if z != 0 {
		goto aE
	}
	ap = c
	aq = d
	ar = d
	as = 0
	at = 1036
	goto r
aC:
	ee = m.Env.PyObject_GetAttr(m, e, bO)
	a = m.M
	z = ee
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ef = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ef
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	af = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eg
	eh = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ei
	A = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[87])))
	if A == 0 {
		goto af
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bQ + 1
aF:
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[69])))
	ag = m.Env.PyObject_VectorcallMethod(m, ek, b+64, int32(-2147483646), A)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto M
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bT {
		goto N
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bU
	if bU != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		goto O
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if ag == 0 {
		cr = c
		cs = d
		ct = 1034
		goto t
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bX {
		goto P
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bY
	if bY != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
P:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bZ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bZ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ah = m.G1
	el = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = el
	em = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = en
	B = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[91])))
	if B == 0 {
		b5 = c
		goto aH
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = b0 + 1
aI:
	eo = m.G1
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[69])))
	ai = m.Env.PyObject_VectorcallMethod(m, ep, b+64, int32(-2147483646), B)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto Q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	b3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b3 {
		goto R
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b4
	if b4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	if ai != 0 {
		goto ag
	}
	b5 = 0
aH:
	aG = c
	aH = 0
	aI = d
	aJ = b5
	aK = 1037
	goto al
ai:
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ci + 1
aJ:
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cj
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aL = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), cj)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto S
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if aL == 0 {
		J = 1044
		K = C
		goto d
	}
	ao = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ao == 0 {
		p = c
		q = aL
		r = d
		s = 0
		t = C
		u = 1044
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = cm + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = aL
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = C
	L = c
	N = d
	O = ao
	P = C
	goto i
ae:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = co
	cp = 0
	if co != 0 {
		E = c
		F = d
		G = j
		H = cp
		I = k
		goto f
	}
	cy = c
	cz = i
	cA = d
	cB = j
	cC = cp
	cD = k
	goto s
}
func Fn3999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, cG, b, ay, aj, ak, az, al, aA, am, aB, cH, cI, aC, cJ, aD int32
	var cK, aE, N, cL, an, cM, O, aF, ao, ap, aG, aq, aH, cN, aI, cO int32
	var aJ, z, cP, aK, aL, cQ, cR, cS, n, i, aM, c, cT, cU, aN, cV int32
	var ar, cW, A, aO, aP, cX, cY, cZ, aQ, j, c0, c1, as, at, aR, aS int32
	var aT, aU, B, t, aV, aW, aX, aY, aZ, a0, a1, a2, a3, d, c2, a4 int32
	var c3, a5, c4, c5, g, a6, c6, a7, c7, a8, c8, c9, u, au, a9, da int32
	var ba, db, bb, dc, dd, C, de, bc, df, bd, dg, dh, P, l, di, dj int32
	var Q, be, bf, bg, bh, bi, bj, bk, bl, dk, bm, dl, bn, dm, dn, bo int32
	var do, bp, dp, bq, dq, dr, br, bs, bt, bu, ds, bv, dt, du, bw, dv int32
	var bx, dw, by, dx, dy, h, bz, dz, dA, dB, dC, bA, bB, bC, bD, dD int32
	var dE, R, dF, bE, dG, dH, k, bF, dI, S, dJ, dK, dL, bG, v, bH int32
	var bI, dM, dN, D, bJ, bK, dO, dP, T, bL, bM, bN, bO, dQ, bP, dR int32
	var dS, o, dT, bQ, U, dU, dV, dW, bR, w, bS, bT, dX, dY, E, bU int32
	var bV, dZ, d0, V, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, b6, b7 int32
	var b8, b9, av, ca, cb, cc, cd, ce, x, F, G, H, I, J, cf, cg int32
	var W, X, Y, Z, aa, ch, ci, p, q, r, s, cj, ck, cl, cm, cn int32
	var co, aw, ax, e, f, cp, y, K, cq, cr, ab, cs, ct, ac, cu, cv int32
	var ad, cw, cx, cy, ae, d1, d2, d3, af, cz, cA, ag, cB, cC, ah, cD int32
	var cE, cF, L int32
	var d4, d5 int64
	_, _, _ = cP, cS, d3
	ai = 0
	cG = m.G0
	b = cG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ay = m.G1
	d4 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d4
	d5 = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d5
	if l3 == ai {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aj < 0 {
		goto f
	}
	if aj == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 60182
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 20997
	cP = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto W
	}
	aK = z + 4790
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aK
	if l2 < 2 {
		goto Y
	}
	aL = 3
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, z+99579, b)
	a = m.M
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ag == 0 {
		goto g
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cB {
		goto g
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cC
	if cC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ah == 0 {
		goto h
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cD {
		goto h
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cE
	if cE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
h:
	cF = m.G1
	Fn3911(m, cF+60170, 76, cF+720)
	a = m.M
	L = 0
e:
	m.G0 = b + 96
	return L
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if af == 0 {
		goto d
	}
	cz = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cz {
		goto d
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cA
	if cA != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cy
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ae = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ae + 60182
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ae + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ae + 20997
	d1 = m.G15
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	d3 = m.Env.PyErr_Format(m, d2, ae+99579, b+32)
	a = m.M
	goto f
c:
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aM + 1
aa:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+87)))
	if cU&16 == 0 {
		d = i
		goto u
	}
	aN = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[102])))
	ar = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[103])))
	cW = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cV, ar, cW)
	a = m.M
	if A == 0 {
		goto ab
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		j = A
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
	j = A
v:
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = m.G23
	if c0 == c1 {
		goto ac
	}
	B = j
	t = 0
	aV = b + 68
	aW = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aX = Fn3903(m, B, aV, aW)
	a = m.M
	if t == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	if aX != 0 {
		goto ae
	}
	e = i
	f = 79
a:
	cp = m.G1
	Fn3911(m, cp+60170, f, cp+720)
	a = m.M
	y = 0
	K = e
x:
	cq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cq {
		goto y
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cr
	if cr != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab == 0 {
		goto j
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cs {
		goto j
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ct
	if ct != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
j:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ac == 0 {
		goto k
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cu {
		goto k
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cv
	if cv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad == 0 {
		L = y
		goto e
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cw {
		L = y
		goto e
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cx
	if cx != 0 {
		L = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	L = y
	goto e
p:
	switch l2 + -2 {
	case 0:
		ao = ai
		goto z
	case 1:
		goto af
	default:
		goto V
	}
q:
	cH = m.G1
	cI = Fn3990(m, l3, l1+l2<<2, b+64, b+80, l2, aj, cH+60182)
	a = m.M
	if cI < 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aC != 0 {
		N = aC
		goto ag
	}
	cJ = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < aD {
		goto ah
	}
	cK = m.G5
	*(*int32)(unsafe.Add(a, uint32(cK))) = aD + 1
ah:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	N = aE
ag:
	if 1 < uint32(l2) {
		n = N
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cL == 0 {
		cy = l2
		goto t
	}
	an = l2 + 1
	if an == 2 {
		n = N
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(b+80+an<<2)))
	if cM == 0 {
		cy = an
		goto t
	}
	n = N
	goto c
r:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	goto q
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	goto r
U:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = az + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	goto s
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aG + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aH {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aH + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	if ao != 0 {
		n = ao
		goto c
	}
	cN = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < aI {
		goto an
	}
	cO = m.G5
	*(*int32)(unsafe.Add(a, uint32(cO))) = aI + 1
an:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aJ
	n = aJ
	goto c
af:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	ao = O
	goto z
W:
	aK = z + 5543
	goto X
Y:
	aL = 2
	goto Z
u:
	c2 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[95])))
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if a5 == 0 {
		goto ap
	}
	c4 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	g = c4
aq:
	if g != 0 {
		goto ar
	}
	e = d
	f = 80
	goto a
ab:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	cX = m.G18
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_GivenExceptionMatches(m, aP, cY)
	a = m.M
	if cZ != 0 {
		goto as
	}
	e = i
	f = 79
	goto a
A:
	aQ = Fn3920(m, ar)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto v
	}
	e = i
	f = 79
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aR {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aR + 1
at:
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
au:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	B = as
	t = at
	aV = b + 64
	aW = 2
	goto ad
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	d = aX
	goto u
ap:
	c5 = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	g = c5
	goto aq
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a6 + 1
av:
	c6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[96])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if a8 == 0 {
		goto aw
	}
	c8 = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, c, a7)
	a = m.M
	u = c8
ax:
	au = 80
	a9 = 0
	if u != 0 {
		goto ay
	}
	ce = 0
az:
	x = g
	F = g
	G = a9
	H = au
	I = ce
	J = 0
l:
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto D
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	if F == 0 {
		p = G
		q = H
		r = I
		s = J
		goto m
	}
	W = F
	X = G
	Y = H
	Z = I
	aa = J
aA:
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		p = X
		q = Y
		r = Z
		s = aa
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		p = X
		q = Y
		r = Z
		s = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = X
	q = Y
	r = Z
	s = aa
m:
	if r == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if p == 0 {
		e = d
		f = q
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cn {
		e = d
		f = q
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = co
	if co != 0 {
		e = d
		f = q
		goto a
	}
	aw = p
	ax = q
E:
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	e = d
	f = ax
	goto a
aw:
	c9 = m.Env.PyObject_GetAttr(m, c, a7)
	a = m.M
	u = c9
	goto ax
ay:
	da = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[97])))
	db = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bb == 0 {
		goto aB
	}
	dc = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, c, ba)
	a = m.M
	C = dc
aC:
	if C != 0 {
		goto aD
	}
	ce = u
	goto az
aB:
	dd = m.Env.PyObject_GetAttr(m, c, ba)
	a = m.M
	C = dd
	goto aC
aD:
	de = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[98])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bd == 0 {
		goto aE
	}
	dg = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	P = dg
aF:
	if P != 0 {
		goto aG
	}
	x = g
	F = g
	G = a9
	H = au
	I = u
	J = C
	goto l
aE:
	dh = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	P = dh
	goto aF
aG:
	l = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if l == 0 {
		x = g
		F = g
		G = P
		H = au
		I = u
		J = C
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	Q = m.Env.PyObject_VectorcallMethod(m, dj, b+64, int32(-2147483646), int32(0))
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto F
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto G
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	if Q == 0 {
		e = d
		f = 80
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
I:
	dk = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[96])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bn == 0 {
		goto aH
	}
	dm = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, n)
	a = m.M
	bo = dm
aI:
	if 0 <= bo {
		goto aJ
	}
	e = d
	f = 81
	goto a
aH:
	dn = m.Env.PyObject_SetAttr(m, c, bm, n)
	a = m.M
	bo = dn
	goto aI
aJ:
	do = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[97])))
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dp)+76))
	if bq == 0 {
		goto aK
	}
	dq = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, d)
	a = m.M
	br = dq
aL:
	if 0 <= br {
		goto aM
	}
	e = d
	f = 82
	goto a
aK:
	dr = m.Env.PyObject_SetAttr(m, c, bp, d)
	a = m.M
	br = dr
	goto aL
aM:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[100])))
	bu = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[98])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bv == 0 {
		goto aN
	}
	dt = m.T0[bv].(func(*base.Module, int32, int32, int32) int32)(m, c, bu, bt)
	a = m.M
	bw = dt
aO:
	if 0 <= bw {
		goto aP
	}
	e = d
	f = 83
	goto a
aN:
	du = m.Env.PyObject_SetAttr(m, c, bu, bt)
	a = m.M
	bw = du
	goto aO
aP:
	dv = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[101])))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	if by == 0 {
		goto aQ
	}
	dx = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	h = dx
aR:
	bz = 84
	if h == 0 {
		e = d
		f = bz
		goto a
	}
	dz = m.G9
	if h == dz {
		goto J
	}
	dA = m.G10
	if h == dA {
		goto J
	}
	dB = m.G5
	if h != dB {
		goto aS
	}
J:
	dC = m.G9
	bB = base.B2i32(h == dC)
aT:
	bC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bC {
		goto K
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bD
	if bD != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	if bB == 0 {
		goto b
	}
	dD = m.G5
	dE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(dE)+72))
	if n == dD {
		goto aU
	}
	dF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[96])))
	if R == 0 {
		goto aV
	}
	dG = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	k = dG
aW:
	bF = 86
	if k == 0 {
		e = d
		f = bF
		goto a
	}
	dI = m.G1
	S = m.Env.PyObject_Str(m, k)
	a = m.M
	if S == 0 {
		goto L
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[104])))
	dK = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dL = m.G14
	if dK == dL {
		v = S
		goto aX
	}
	bG = Fn4000(m, S, dJ)
	a = m.M
	if bG == 0 {
		goto L
	}
	v = bG
aX:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto M
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
M:
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[105])))
	D = m.Env.PyUnicode_Concat(m, dN, v)
	a = m.M
	if D != 0 {
		goto aY
	}
	ca = v
	cb = 0
	cc = 86
aZ:
	cd = 0
	W = ca
	X = cb
	Y = cc
	Z = cd
	aa = cd
	goto aA
aQ:
	dy = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	h = dy
	goto aR
N:
	av = 0
	x = o
	F = av
	G = av
	H = 88
	I = bQ
	J = av
	goto l
L:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		e = d
		f = bF
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	b9 = 86
	if b8 != 0 {
		e = d
		f = b9
		goto a
	}
	aw = k
	ax = b9
	goto E
a0:
	b4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b4 {
		e = d
		f = bz
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b5
	b6 = 84
	if b5 == 0 {
		aw = h
		ax = b6
		goto E
	}
	e = d
	f = b6
	goto a
aS:
	bA = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bA < 0 {
		goto a0
	}
	bB = bA
	goto aT
b:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		y = b1
		K = d
		goto x
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	y = b3
	K = d
	goto x
O:
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
	goto b
aU:
	dQ = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[97])))
	if R == 0 {
		goto a1
	}
	dR = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, bP)
	a = m.M
	o = dR
a2:
	if o != 0 {
		goto a3
	}
	e = d
	f = 88
	goto a
aV:
	dH = m.Env.PyObject_GetAttr(m, c, bE)
	a = m.M
	k = dH
	goto aW
aY:
	bJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bJ {
		goto P
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bK
	if bK != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	T = Fn3903(m, dP, b+68, -2147483647)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bL {
		goto Q
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bM
	if bM != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
Q:
	if T == 0 {
		e = d
		f = 86
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bO
	if bO == 0 {
		b0 = T
		goto O
	}
	goto b
a1:
	dS = m.Env.PyObject_GetAttr(m, c, bP)
	a = m.M
	o = dS
	goto a2
a3:
	dT = m.G1
	bQ = 0
	U = m.Env.PyObject_Str(m, o)
	a = m.M
	if U == bQ {
		goto N
	}
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[104])))
	dV = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dW = m.G14
	if dV == dW {
		w = U
		goto a4
	}
	bR = Fn4000(m, U, dU)
	a = m.M
	if bR == 0 {
		goto N
	}
	w = bR
a4:
	bS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bS {
		goto R
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bT
	if bT != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[107])))
	E = m.Env.PyUnicode_Concat(m, dY, w)
	a = m.M
	if E == 0 {
		ca = w
		cb = 0
		cc = 88
		goto aZ
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		goto S
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	dZ = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	V = Fn3903(m, d0, b+68, -2147483647)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
T:
	if V == 0 {
		e = d
		f = 88
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		goto b
	}
	b0 = V
	goto O
}
func Fn4252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, c1, b, aK, ak, al, aL, am, aM, c2, aN, c3, aO, c4, aP, c5 int32
	var aQ, T, c6, an, c7, ao, aR, ap, aS, c8, aT, c9, aU, U, da, db int32
	var dc, G, c, aV, aq, aW, dd, ar, de, H, aX, aY, df, dg, dh, aZ int32
	var k, di, a0, dj, a1, dk, dl, i, a2, a3, a4, a5, dm, dn, h, a6 int32
	var as, a7, a8, a9, ba, do, dp, dq, dr, bb, bc, bd, be, bf, ds, at int32
	var dt, I, bg, bh, du, dv, dw, bi, bj, bk, bl, l, dx, bm, dy, bn int32
	var dz, dA, d, bo, bp, bq, br, bs, dB, au, dC, J, bt, bu, dD, dE int32
	var dF, bv, n, dG, bw, dH, bx, dI, dJ, j, by, bz, bA, bB, dK, dL int32
	var bC, K, bD, av, bE, bF, bG, dM, dN, bH, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, g, bQ, dO, aw, dP, L, bR, bS, dQ, dR, dS, bT, o, dT int32
	var dU, ax, ay, bU, bV, bW, bX, q, E, bY, bZ, dV, r, b0, V, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, dW, az, dX, N, cd int32
	var ce, dY, dZ, d0, cf, p, d1, d2, aA, aB, cg, ch, ci, cj, F, s int32
	var ck, cl, d3, t, cm, W, cn, co, cp, cq, cr, cs, ct, cu, cv, aC int32
	var aD, aE, aF, X, Y, Z, aa, ab, cw, cx, O, P, Q, R, aG, cy int32
	var cz, cA, cB, u, v, w, x, y, cC, cD, z, A, B, C, cE, cF int32
	var cG, cH, cI, cJ, cK, e, f, cL, d4, ac, aH, aI, cM, D, ad, cN int32
	var cO, ae, cP, cQ, af, cR, cS, cT, ag, d5, d6, d7, ah, cU, cV, ai int32
	var cW, cX, aj, cY, cZ, c0, S int32
	var d8, d9 int64
	_, _ = dc, d7
	aJ = 0
	c1 = m.G0
	b = c1 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aJ
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aK = m.G1
	d8 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d8
	d9 = *(*int64)(unsafe.Add(a, uint32(aK)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d9
	if l3 == aJ {
		goto s
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto f
	}
	if ak == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 20997
	da = m.G15
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, U+99579, b)
	a = m.M
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ai == 0 {
		goto g
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cW {
		goto g
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cX
	if cX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cY {
		goto h
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cZ
	if cZ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	c0 = m.G1
	Fn4056(m, c0+682, 475, c0+2134)
	a = m.M
	S = 0
c:
	m.G0 = b + 96
	return S
f:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ah == 0 {
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cU {
		goto b
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cV
	if cV != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 20997
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_Format(m, d6, ag+99579, b+32)
	a = m.M
	goto f
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aV + 1
aa:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aW = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[110])))
	ar = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[111])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ar, de)
	a = m.M
	if H == 0 {
		goto ab
	}
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aX {
		k = H
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aX + 1
	k = H
w:
	di = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[112])))
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if a1 == 0 {
		goto ac
	}
	dk = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	i = dk
ad:
	if i != 0 {
		goto ae
	}
	a2 = 0
	u = a2
	v = k
	w = a2
	x = c
	y = 487
e:
	cC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cC {
		z = u
		A = w
		B = x
		C = y
		goto i
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cD
	if cD != 0 {
		z = u
		A = w
		B = x
		C = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	z = u
	A = w
	B = x
	C = y
i:
	if z == 0 {
		goto j
	}
	cE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cE {
		goto j
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cF
	if cF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	if A == 0 {
		e = B
		f = C
		goto a
	}
	cG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cG {
		e = B
		f = C
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cH
	if cH != 0 {
		e = B
		f = C
		goto a
	}
	cI = A
	cJ = B
	cK = C
af:
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
	e = cJ
	f = cK
a:
	cL = m.G1
	Fn4056(m, cL+682, f, cL+2134)
	a = m.M
	d4 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = 0
	aH = d4
	aI = e
ag:
	if 1073741823 < aH {
		D = ac
		goto k
	}
	cM = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = cM
	if cM != 0 {
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	D = ac
k:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ad == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cN {
		goto l
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cO
	if cO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ae == 0 {
		goto m
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cP {
		goto m
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cQ
	if cQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
m:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af == 0 {
		S = D
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cR {
		S = D
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cS
	if cS != 0 {
		S = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	S = D
	goto c
s:
	if l2 != 2 {
		goto Z
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	c8 = m.G9
	aT = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aT {
		goto aj
	}
	c9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c9))) = aT + 1
aj:
	aU = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	G = aU
	goto d
t:
	c2 = m.G1
	aN = 0
	c3 = Fn4199(m, l3, l1+l2<<2, b+80, b+64, l2, ak, c2+689, aN)
	a = m.M
	if c3 < aN {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aO != 0 {
		T = aO
		goto ak
	}
	c4 = m.G9
	aP = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < aP {
		goto al
	}
	c5 = m.G9
	*(*int32)(unsafe.Add(a, uint32(c5))) = aP + 1
al:
	aQ = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aQ
	T = aQ
ak:
	if 1 < uint32(l2) {
		G = T
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if c6 == 0 {
		cT = l2
		goto v
	}
	an = l2 + 1
	if an == 2 {
		G = T
		goto d
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b+64+an<<2)))
	if c7 == 0 {
		cT = an
		goto v
	}
	G = T
	goto d
u:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aM {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aM + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto t
Y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aL + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = al
	goto u
ab:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto x
	}
	df = m.G18
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, aY, dg)
	a = m.M
	if dh != 0 {
		goto ao
	}
	e = c
	f = 487
	goto a
x:
	aZ = Fn4080(m, ar)
	a = m.M
	if aZ != 0 {
		k = aZ
		goto w
	}
	e = c
	f = 487
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
ac:
	dl = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	i = dl
	goto ad
ae:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	h = m.Env.PyObject_VectorcallMethod(m, dn, b+80, int32(-2147483646), int32(0))
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto n
	}
	as = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		a8 = as
		goto aq
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7
aq:
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	ba = 487
	if h == 0 {
		e = c
		f = ba
		goto a
	}
	do = m.G9
	if h == do {
		goto z
	}
	dp = m.G10
	if h == dp {
		goto z
	}
	dq = m.G5
	if h != dq {
		goto ar
	}
z:
	dr = m.G9
	bc = base.B2i32(h == dr)
as:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if bc == 0 {
		g = c
		goto B
	}
	bf = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[110])))
	at = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[111])))
	dt = *(*int32)(unsafe.Add(a, uint32(at)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, ds, at, dt)
	a = m.M
	if I == 0 {
		goto at
	}
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bg {
		l = I
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bg + 1
	l = I
C:
	dx = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[112])))
	dy = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bn == 0 {
		goto au
	}
	dz = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, bm)
	a = m.M
	d = dz
av:
	if d != 0 {
		goto aw
	}
	bo = 0
	X = bo
	Y = bo
	Z = l
	aa = c
	ab = 488
ax:
	cw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cw {
		O = X
		P = Y
		Q = aa
		R = ab
		goto o
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cx
	if cx != 0 {
		O = X
		P = Y
		Q = aa
		R = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	O = X
	P = Y
	Q = aa
	R = ab
o:
	aG = 0
	if P == aG {
		z = O
		A = aG
		B = Q
		C = R
		goto i
	}
	u = O
	v = P
	w = aG
	x = Q
	y = R
	goto e
D:
	u = d
	v = d
	w = 0
	x = c
	y = 488
	goto e
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cy {
		goto E
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cz
	if cz != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
E:
	cA = *(*int32)(unsafe.Add(a, uint32(g)))
	if cA <= 1073741823 {
		goto az
	}
	D = g
	goto k
B:
	bQ = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[110])))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[114])))
	dP = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dO, aw, dP)
	a = m.M
	if L == 0 {
		goto aA
	}
	bR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bR {
		o = L
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bR + 1
	o = L
F:
	dT = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dU = m.G23
	if dT == dU {
		goto aB
	}
	q = 0
	E = o
	bY = b + 80 | 4
	bZ = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	dV = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[115])))
	if r == 0 {
		b8 = q
		b9 = E
		goto aD
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b0 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = b0 + 1
aE:
	V = m.Env.PyObject_Vectorcall(m, E, bY, bZ, r)
	a = m.M
	if q == 0 {
		goto p
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b1 {
		goto p
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b2
	if b2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		goto G
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b5 {
		goto H
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b6
	if b6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	if V != 0 {
		goto aF
	}
	b7 = 0
	b8 = b7
	b9 = b7
aD:
	aC = 0
	aD = b8
	aE = b9
	aF = 489
aG:
	if aE == 0 {
		O = aC
		P = aD
		Q = g
		R = aF
		goto o
	}
	X = aC
	Y = aD
	Z = aE
	aa = g
	ab = aF
	goto ax
aH:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		e = c
		f = ba
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	bl = 487
	if bk != 0 {
		e = c
		f = bl
		goto a
	}
	cI = h
	cJ = c
	cK = bl
	goto af
ar:
	bb = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if bb < 0 {
		goto aH
	}
	bc = bb
	goto as
at:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto I
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bh, dv)
	a = m.M
	if dw != 0 {
		goto aI
	}
	e = c
	f = 488
	goto a
I:
	bi = Fn4080(m, at)
	a = m.M
	if bi != 0 {
		l = bi
		goto C
	}
	e = c
	f = 488
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
au:
	dA = m.Env.PyObject_GetAttr(m, l, bm)
	a = m.M
	d = dA
	goto av
aw:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = br + 1
aJ:
	bs = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[110])))
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[111])))
	dC = *(*int32)(unsafe.Add(a, uint32(au)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dB, au, dC)
	a = m.M
	if J == 0 {
		goto aK
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		n = J
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
	n = J
K:
	dG = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[112])))
	dH = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bx == 0 {
		goto aL
	}
	dI = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, n, bw)
	a = m.M
	j = dI
aM:
	by = 488
	if j != 0 {
		goto aN
	}
	u = d
	v = d
	w = n
	x = c
	y = by
	goto e
aK:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto aO
	}
	dD = m.G18
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, bu, dE)
	a = m.M
	if dF == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aO:
	bv = Fn4080(m, au)
	a = m.M
	if bv == 0 {
		goto D
	}
	n = bv
	goto K
aL:
	dJ = m.Env.PyObject_GetAttr(m, n, bw)
	a = m.M
	j = dJ
	goto aM
aN:
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
L:
	bB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bB {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bB + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	bC = 0
	K = m.Env.PyObject_VectorcallMethod(m, dL, b+80, int32(-2147483646), bC)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto q
	}
	av = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		bF = av
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto q
	}
	bF = bE
aQ:
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if K == 0 {
		u = d
		v = d
		w = bC
		x = c
		y = by
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bH = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483645), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto N
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	bM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bM {
		goto O
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bN
	if bN != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
O:
	if bH == 0 {
		e = c
		f = 488
		goto a
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		goto P
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	g = bH
	goto B
aA:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS == 0 {
		goto Q
	}
	dQ = m.G18
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	dS = m.Env.PyErr_GivenExceptionMatches(m, bS, dR)
	a = m.M
	if dS != 0 {
		goto aR
	}
	e = g
	f = 489
	goto a
Q:
	bT = Fn4080(m, aw)
	a = m.M
	if bT != 0 {
		o = bT
		goto F
	}
	e = g
	f = 489
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aB:
	ax = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bU {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bU + 1
aS:
	bV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bV {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bV + 1
aT:
	bW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	q = ay
	E = ax
	bY = b + 80
	bZ = 3
	goto aC
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
S:
	cc = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[110])))
	az = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[118])))
	dX = *(*int32)(unsafe.Add(a, uint32(az)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, dW, az, dX)
	a = m.M
	if N == 0 {
		goto aU
	}
	cd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cd {
		p = N
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cd + 1
	p = N
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	d2 = m.G23
	if d1 == d2 {
		goto aV
	}
	F = p
	s = 0
	ck = b + 80 | 4
	cl = -2147483646
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	d3 = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[115])))
	if t == 0 {
		cu = F
		cv = s
		goto aX
	}
	cm = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cm + 1
aY:
	W = m.Env.PyObject_Vectorcall(m, F, ck, cl, t)
	a = m.M
	if s == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cp {
		goto U
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cq
	if cq != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
U:
	cr = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cr {
		goto V
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cs
	if cs != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
V:
	if W != 0 {
		goto ay
	}
	ct = 0
	cu = ct
	cv = ct
aX:
	aC = cu
	aD = 0
	aE = cv
	aF = 490
	goto aG
aU:
	ce = m.Env.PyErr_Occurred(m)
	a = m.M
	if ce == 0 {
		goto W
	}
	dY = m.G18
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_GivenExceptionMatches(m, ce, dZ)
	a = m.M
	if d0 != 0 {
		goto aZ
	}
	e = g
	f = 490
	goto a
W:
	cf = Fn4080(m, az)
	a = m.M
	if cf != 0 {
		p = cf
		goto T
	}
	e = g
	f = 490
	goto a
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aV:
	aA = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cg = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cg {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = cg + 1
a0:
	ch = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < ch {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = ch + 1
a1:
	ci = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ci {
		goto X
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cj
	if cj != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
X:
	F = aA
	s = aB
	ck = b + 80
	cl = 3
	goto aW
az:
	cB = cA + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	ac = g
	aH = cB
	aI = g
	goto ag
}
func Fn5377(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, b, w, V, h, x, p, y, q, z, W, X, r, A, s, B int32
	var i, Y, Z, aa, ab, ac, C, t, u, D, ad, E, F, v, d, e int32
	var ae, af, ag, ah, G, c, ai, aj, H, I, J, f, j, K, L, N int32
	var O, g, k, ak, al, am, l, P, Q, n, R, S, T, o int32
	var an int64
	_, _ = aa, am
	U = m.G0
	b = U - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	w = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	an = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	if l3 == 0 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h < 0 {
		goto b
	}
	if h == 0 {
		goto i
	}
	x = l1 + l2<<2
	switch l2 {
	case 0:
		goto l
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 20997
	Y = m.G15
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	aa = m.Env.PyErr_Format(m, Z, i+99579, b)
	a = m.M
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if n == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = S
	if S != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
e:
	T = m.G1
	Fn5323(m, T+5953, 36, T+1085)
	a = m.M
	o = 0
f:
	m.G0 = b + 80
	return o
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < P {
		goto c
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Q
	if Q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 20997
	ak = m.G15
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, k+99579, b+32)
	a = m.M
	goto b
o:
	g = d + 2
	goto a
p:
	g = d + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = m.G14
	if ai != aj {
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	f = c
g:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < K {
		goto h
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		o = f
		goto f
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		o = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	goto f
k:
	C = (2 - l2) & 3
	if C == 0 {
		v = l2
		goto r
	}
	t = l2
	u = b + 72 + l2<<2
	D = C
s:
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if ad == 0 {
		g = t
		goto a
	}
	E = t + 1
	F = D + -1
	if F != 0 {
		t = E
		u = u + 4
		D = F
		goto s
	}
	v = E
r:
	if uint32(l2+1) < 3 {
		goto d
	}
	d = v
	e = b + 72 + v<<2
t:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if ae == 0 {
		g = d
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if af != 0 {
		goto u
	}
	g = d + 1
	goto a
l:
	ab = m.G1
	ac = Fn5368(m, l3, x, b+56, b+72, l2, h, ab+6190)
	a = m.M
	if ac < 0 {
		goto b
	}
	goto k
i:
	if l2 != 2 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = A + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = B + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto d
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < z {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = z + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	X = Fn5368(m, l3, x, b+56, b+72, l2, h, W+6190)
	a = m.M
	if X < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto k
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = y + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	goto j
u:
	ag = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if ag == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if ah == 0 {
		goto p
	}
	G = d + 4
	if G != 2 {
		d = G
		e = e + 16
		goto t
	}
	goto d
q:
	I = m.Env.PyObject_Str(m, c)
	a = m.M
	if I != 0 {
		f = I
		goto g
	}
	J = m.G1
	Fn5323(m, J+5953, 37, J+1085)
	a = m.M
	f = 0
	goto g
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var az, cP, b, d, cQ, cR, aA, cS, cT, cU, x, aB, cV, cW, cX, e int32
	var aC, aD, aE, cY, cZ, aF, aG, V, aH, c0, aI, aa, aJ, aK, B, c1 int32
	var c2, c3, c4, ab, aL, aM, aN, c5, c6, c7, W, aO, ac, aP, ad, aQ int32
	var aR, C, D, aS, aT, f, aU, aV, c8, ae, i, E, c9, da, aW, aX int32
	var aY, aZ, a0, F, G, a1, db, af, dc, H, a2, a3, dd, de, df, a4 int32
	var g, dg, a5, dh, a6, di, dj, y, a7, a8, dk, a9, ba, h, bb, dl int32
	var dm, bc, dn, do, dp, o, bd, dq, dr, be, bf, bg, bh, ds, dt, j int32
	var du, dv, ag, ah, bi, bj, bk, bl, I, p, bm, bn, ai, dw, dx, q int32
	var bo, J, bp, bq, br, bs, bt, dy, k, dz, dA, aj, ak, bu, bv, bw int32
	var bx, K, by, bz, al, dB, dC, dD, L, bA, bB, bC, bD, bE, bF, am int32
	var bG, bH, an, bI, dE, dF, bJ, dG, dH, dI, r, bK, dJ, dK, bL, bM int32
	var bN, bO, dL, dM, l, dN, dO, ao, ap, bP, bQ, bR, bS, N, bT, aq int32
	var bU, bV, O, bW, bX, bY, dP, n, dQ, dR, ar, as, bZ, b0, b1, b2 int32
	var at, P, b3, b4, dS, dT, dU, Q, b5, b6, b7, b8, b9, ca, au, cb int32
	var cc, cd, dV, dW, dX, X, ce, cf, cg, ch, Y, ci, dY, dZ, d0, d1 int32
	var d2, cj, R, ck, cl, cm, cn, av, co, cp, cq, cr, d3, cs, s, t int32
	var u, ct, cu, cv, cw, cx, d4, cy, cz, cA, cB, d5, cC, cD, d6, d7 int32
	var d8, z, A, cE, cF, cG, aw, ax, Z, ay, cH, cI, S, T, U, cJ int32
	var cK, v, w, cL, cM, c, d9, cN, ea, cO int32
	_, _, _ = c4, c7, d8
	az = 0
	cP = m.G0
	b = cP - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cQ {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	default:
		cO = az
	}
V:
	m.G0 = b + 80
	return cO
f:
	ea = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cO = ea
	goto V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7759(m, l0)
	a = m.M
	goto f
a:
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if d9 == 0 {
		goto c
	}
	cN = m.G1
	Fn7955(m)
	a = m.M
	Fn7746(m, cN+89794, c, cN+2212)
	a = m.M
	goto c
g:
	if w == 0 {
		c = v
		goto a
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cL {
		c = v
		goto a
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cM
	if cM != 0 {
		c = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = v
	goto a
j:
	cJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cJ {
		v = T
		w = U
		goto g
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cK
	if cK != 0 {
		v = T
		w = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	v = T
	w = U
	goto g
l:
	cH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
m:
	if aw == 0 {
		v = ax
		w = ay
		goto g
	}
	S = aw
	T = ax
	U = ay
	goto j
n:
	cG = 0
	aw = cG
	ax = cE
	Z = cF
	ay = cG
	goto l
d:
	if A == 0 {
		c = z
		goto a
	}
	cE = z
	cF = A
	goto n
o:
	cz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cz {
		goto p
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cA
	if cA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	cB = 206
	d5 = Fn7977(m)
	a = m.M
	if d5 != 0 {
		z = cB
		A = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cy
	cC = m.G1
	if i != 0 {
		goto W
	}
	cD = 20997
X:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cC + cD
	d6 = m.G26
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	d8 = m.Env.PyErr_Format(m, d7, cC+42843, b+32)
	a = m.M
	z = cB
	A = i
	goto d
b:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < cx {
		goto c
	}
	d4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d4))) = cx + 1
	goto c
q:
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
	goto b
e:
	ct = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ct {
		z = t
		A = u
		goto d
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cu
	if cu != 0 {
		z = t
		A = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	z = t
	A = u
	goto d
Y:
	cs = 209
	if I == 0 {
		cE = cs
		cF = p
		goto n
	}
	s = I
	t = cs
	u = p
	goto e
Z:
	Fn7769(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	goto f
h:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < cr {
		goto c
	}
	d3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(d3))) = cr + 1
	goto c
k:
	dg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[124])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if a6 == 0 {
		goto aa
	}
	di = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, g, a5)
	a = m.M
	y = di
ab:
	if y != 0 {
		goto ac
	}
	s = g
	t = 207
	u = 0
	goto e
U:
	if l2 != 0 {
		goto h
	}
	c = 217
	goto a
T:
	if l2 != 0 {
		goto b
	}
	c = 213
	goto a
S:
	if l2 != 0 {
		goto b
	}
	c = 210
	goto a
R:
	cR = m.G5
	if l2 == cR {
		goto ad
	}
	aA = 200
	if l2 == 0 {
		c = aA
		goto a
	}
	cS = m.G1
	cT = m.G15
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	m.Env.PyErr_SetString(m, cU, cS+54604)
	a = m.M
	c = aA
	goto a
ad:
	x = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aB + 1
ae:
	cV = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cV
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = x
	e = m.Env.PyObject_VectorcallMethod(m, cX, b+48, int32(-2147483646), int32(0))
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if e == 0 {
		c = 206
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cY = m.G32
	if aE == cY {
		goto af
	}
	cZ = m.G31
	if aE != cZ {
		goto ag
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 2 {
		B = aF
		goto s
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		aI = aG
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aI = c0
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aJ <= 1073741823 {
		ad = aa
		aQ = aJ
		aR = V
		goto t
	}
	C = aa
	D = V
u:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		F = C
		G = D
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT == 0 {
		aY = C
		aZ = e
		a0 = D
		goto v
	}
	F = C
	G = D
i:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = G
	a1 = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[122])))
	af = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	dc = *(*int32)(unsafe.Add(a, uint32(af)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, db, af, dc)
	a = m.M
	if H == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		g = H
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a2 + 1
	g = H
	goto k
v:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	F = aY
	G = a0
	goto i
aj:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	i = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if i != 0 {
		goto ak
	}
	cy = 0
	goto o
x:
	s = e
	t = 206
	u = 0
	goto e
ag:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f != 0 {
		goto aj
	}
	goto x
t:
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
	C = ad
	D = aR
	goto u
al:
	W = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aO = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aO + 1
am:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aP {
		C = ac
		D = W
		goto u
	}
	ad = ac
	aQ = aP
	aR = W
	goto t
s:
	if B < 3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	c1 = m.G1
	c2 = m.G26
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, c1+99663, b)
	a = m.M
	goto x
af:
	aK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aK == 2 {
		goto al
	}
	B = aK
	goto s
an:
	ab = 0
	aL = 206
	if B < ab {
		s = e
		t = aL
		u = ab
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	aM = m.G1
	if B == 1 {
		goto ao
	}
	aN = 20997
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aM + aN
	c5 = m.G26
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, aM+42843, b+16)
	a = m.M
	s = e
	t = aL
	u = ab
	goto e
ao:
	aN = 100125
	goto ap
ak:
	E = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if E == 0 {
		cy = 1
		goto o
	}
	c9 = m.T0[ae].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	da = Fn7976(m, c9, 2)
	a = m.M
	if !(0 <= da) {
		aw = E
		ax = 206
		Z = i
		ay = f
		goto l
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		F = E
		G = i
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		F = E
		G = i
		goto i
	}
	aY = E
	aZ = f
	a0 = i
	goto v
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto y
	}
	dd = m.G18
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, a3, de)
	a = m.M
	if df != 0 {
		goto aq
	}
	c = 207
	goto a
y:
	a4 = Fn7753(m, af)
	a = m.M
	if a4 != 0 {
		g = a4
		goto k
	}
	c = 207
	goto a
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
aa:
	dj = m.Env.PyObject_GetAttr(m, g, a5)
	a = m.M
	y = dj
	goto ab
ac:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	dk = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	h = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if dk != y {
		goto ar
	}
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G11
	dm = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[127])))
	if bb == dl {
		goto as
	}
	dn = m.G33
	if bb != dn {
		goto at
	}
as:
	do = Fn7987(m, h, bc)
	a = m.M
	o = do
au:
	if o != 0 {
		goto av
	}
	c = 208
	goto a
ar:
	cd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = cd + 1
aw:
	dV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dV
	dW = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	X = m.Env.PyObject_VectorcallMethod(m, dX, b+48, int32(-2147483646), int32(0))
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	if X != 0 {
		goto ax
	}
	c = 216
	goto a
at:
	dp = m.Env.PyObject_GetItem(m, h, bc)
	a = m.M
	o = dp
	goto au
av:
	bd = 0
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[128])))
	be = Fn7979(m, o, dr)
	a = m.M
	if !(bd <= be) {
		S = o
		T = 208
		U = bd
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if be == 0 {
		goto ay
	}
	bh = 209
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[129])))
	j = Fn7743(m, dt)
	a = m.M
	if j == 0 {
		c = bh
		goto a
	}
	du = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dv = m.G23
	if du == dv {
		goto az
	}
	I = 0
	p = j
	bm = b + 52
	bn = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I
	ai = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dx
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[132])))
	if q == 0 {
		goto Y
	}
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bo + 1
aB:
	J = m.Env.PyObject_Vectorcall(m, p, bm, bn, q)
	a = m.M
	Fn7707(m, I)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	br = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	if J == 0 {
		c = bh
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = J
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		k = J
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bt + 1
	dy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = dy
aC:
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dA = m.G23
	if dz == dA {
		goto aD
	}
	K = k
	by = b + 48 | 4
	bz = -2147483645
	al = 0
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = al
	dB = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dD
	L = Fn7744(m, K, by, bz, 0)
	a = m.M
	Fn7707(m, al)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		goto F
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	bC = 210
	if L == 0 {
		c = bC
		goto a
	}
	bD = Fn7954(m, l0, L, b+76)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bE {
		goto G
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bF
	if bF != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
G:
	if bD == 1 {
		goto aF
	}
	if bD != 0 {
		c = bC
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bG = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bG {
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bH
	if bH != 0 {
		goto b
	}
	cv = am
	goto q
ay:
	an = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+4))
	dE = m.G11
	dF = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[127])))
	if bI == dE {
		goto aG
	}
	dG = m.G33
	if bI != dG {
		goto aH
	}
aG:
	dH = Fn7987(m, an, bJ)
	a = m.M
	r = dH
aI:
	if r != 0 {
		goto aJ
	}
	c = 211
	goto a
az:
	ag = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bi {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bi + 1
aK:
	bj = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bj {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bj + 1
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	I = ah
	p = ag
	bm = b + 48
	bn = 2
	goto aA
aD:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bu {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bu + 1
aM:
	bv = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bv {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bv + 1
aN:
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	K = aj
	by = b + 48
	bz = 4
	al = ak
	goto aE
aF:
	Fn7769(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto f
aH:
	dI = m.Env.PyObject_GetItem(m, an, bJ)
	a = m.M
	r = dI
	goto aI
aJ:
	bK = 0
	dJ = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[133])))
	bL = Fn7979(m, r, dK)
	a = m.M
	if !(bK <= bL) {
		S = r
		T = 211
		U = bK
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto J
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	if bL == 0 {
		goto b
	}
	bO = 212
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[134])))
	l = Fn7743(m, dM)
	a = m.M
	if l == 0 {
		c = bO
		goto a
	}
	dN = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dO = m.G23
	if dN == dO {
		goto aO
	}
	N = l
	bT = b + 52
	aq = 0
	bU = -2147483648
aP:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aq
	O = Fn7744(m, N, bT, bU, bV)
	a = m.M
	Fn7707(m, aq)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bW {
		goto K
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bX
	if bX != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
K:
	if O == 0 {
		c = bO
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = O
	bY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bY {
		n = O
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bY + 1
	dP = *(*int32)(unsafe.Add(a, uint32(d)+36))
	n = dP
aQ:
	dQ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dR = m.G23
	if dQ == dR {
		goto aR
	}
	at = 0
	P = n
	b3 = -2147483645
	b4 = b + 48 | 4
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at
	dS = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dU
	Q = Fn7744(m, P, b4, b3, 0)
	a = m.M
	Fn7707(m, at)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		goto L
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
L:
	b7 = 213
	if Q == 0 {
		c = b7
		goto a
	}
	b8 = Fn7954(m, l0, Q, b+76)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b9 {
		goto M
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ca
	if ca != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
M:
	if b8 == 1 {
		goto aT
	}
	if b8 != 0 {
		c = b7
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	cb = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cb {
		goto b
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cc
	if cc == 0 {
		cv = au
		goto q
	}
	goto b
aO:
	ao = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bP {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bP + 1
aU:
	bQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bQ {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bQ + 1
aV:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
N:
	N = ao
	bT = b + 48
	aq = ap
	bU = 1
	goto aP
aR:
	ar = *(*int32)(unsafe.Add(a, uint32(n)+8))
	as = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bZ = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bZ + 1
aW:
	b0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = b0 + 1
aX:
	b1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b1 {
		goto O
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b2
	if b2 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	at = as
	P = ar
	b3 = 4
	b4 = b + 48
	goto aS
aT:
	Fn7769(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto f
ax:
	cg = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cg {
		goto P
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ch
	if ch != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
P:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ci = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ci {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ci + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y
	dY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d0
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[126])))
	cj = 0
	R = m.Env.PyObject_VectorcallMethod(m, d2, b+48, int32(-2147483644), cj)
	a = m.M
	Fn7707(m, Y)
	a = m.M
	ck = 217
	if R == cj {
		c = ck
		goto a
	}
	cl = Fn7954(m, l0, R, b+76)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cm {
		goto Q
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cn
	if cn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
Q:
	if cl == 1 {
		goto Z
	}
	if cl != 0 {
		c = ck
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	goto h
W:
	cD = 100125
	goto X
}
func Fn9528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, ap, cy, Z, aa, aq, ab, ar, ac, cz, cA, as, cB, at, cC int32
	var au, ad, cD, F, cE, cF, cG, G, av, aw, H, ax, ae, af, ay, cH int32
	var az, cI, aA, I, k, ag, cJ, aB, cK, aC, cL, s, cM, aD, aE, aF int32
	var cN, cO, cP, J, aG, aH, aI, cQ, i, cR, aJ, aK, n, cS, aL, aM int32
	var aN, c, cT, aO, aP, o, aQ, aR, aS, K, cU, p, aT, cV, L, ah int32
	var aU, aV, aW, aX, B, t, aY, aZ, a0, C, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, D, cW, ai, q, cX, ba, aj, bb, ak, bc, cY, N, e int32
	var f, cZ, bd, c0, be, c1, c2, d, c3, c4, c5, c6, bf, c7, c8, al int32
	var bg, bh, c9, da, bi, db, bj, dc, bk, dd, de, g, bl, bm, df, dg int32
	var bn, bo, am, bp, bq, br, bs, bt, bu, j, bv, bw, O, bx, by, bz int32
	var bA, bB, bC, dh, bD, di, bE, dj, dk, dl, bF, dm, dn, do, dp, u int32
	var bG, bH, bI, bJ, P, bK, v, w, x, y, dq, bL, dr, ds, dt, bM int32
	var du, dv, dw, dx, h, bN, bO, bP, bQ, dy, dz, dA, dB, dC, an, bR int32
	var bS, dD, ao, bT, bU, bV, bW, bX, bY, bZ, b0, b1, Q, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, ca, cb, cc, R, cd, ce, cf, cg, ch, ci, l int32
	var S, cj, ck, cl, T, cm, cn, U, co, cp, cq, V, W, z, A, cr int32
	var cs, r, X, ct, cu, Y, cv, cw, E int32
	var dE int64
	_, _, _ = cG, cM, cP
	cx = m.G0
	b = cx - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cy
	dE = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dE
	if l3 == 0 {
		goto C
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9042
	cM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ac
	}
	aD = s + 4790
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto ae
	}
	aE = 2
af:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto ag
	}
	aF = s + 20997
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, s+99579, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	aI = m.G1
	Fn9343(m, aI+8978, 646, aI+2269)
	a = m.M
	E = 0
c:
	m.G0 = b + 96
	return E
F:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	if i != 0 {
		goto ai
	}
	cl = 0
aj:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto g
	}
	cm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cm {
		goto g
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cn
	if cn != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto h
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto h
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
h:
	cq = m.G1
	Fn9343(m, cq+8978, 662, cq+2269)
	a = m.M
	V = 0
	W = cl
G:
	if W == 0 {
		r = V
		goto i
	}
	z = V
	A = W
j:
	cr = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cr {
		r = z
		goto i
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cs
	if cs != 0 {
		r = z
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	r = z
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		E = r
		goto c
	}
	cv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cv {
		E = r
		goto c
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cw
	if cw != 0 {
		E = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	E = r
	goto c
ak:
	cQ = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	i = cQ
	goto F
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	cJ = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[137])))
	cK = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aC == ag {
		goto ak
	}
	cL = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	i = cL
	goto F
C:
	switch l2 + -1 {
	case 0:
		ae = 0
		goto H
	case 1:
		goto al
	default:
		goto ab
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
D:
	ac = 0
	cz = m.G1
	cA = Fn9435(m, l3, l1+l2<<2, b+72, ac, b+64, l2, Z, cz+9042, ac)
	a = m.M
	if cA < ac {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if as != 0 {
		ad = as
		goto am
	}
	cB = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < at {
		goto an
	}
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(cC))) = at + 1
an:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	ad = au
am:
	if l2 != 0 {
		I = ad
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cD != 0 {
		I = ad
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 9042
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 100125
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, F+99579, b+32)
	a = m.M
	goto e
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ar {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ar + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto D
aa:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aq {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aq + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto E
H:
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ay {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ay + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	if ae != 0 {
		I = ae
		goto d
	}
	cH = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < az {
		goto ar
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = az + 1
ar:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aA
	I = aA
	goto d
al:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	ae = H
	goto H
ac:
	aD = s + 5543
	goto ad
ae:
	aE = 1
	goto af
ag:
	aF = s + 100125
	goto ah
ai:
	cR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[138])))
	n = m.Env.X_PyType_Lookup(m, aJ, aK)
	a = m.M
	if n == 0 {
		goto at
	}
	cS = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cS)+136))
	if aL != 0 {
		goto au
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		c = n
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aM + 1
	c = n
I:
	cT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[139])))
	o = m.Env.X_PyType_Lookup(m, aO, aP)
	a = m.M
	if o == 0 {
		goto av
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+136))
	if aR != 0 {
		goto aw
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aS + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	p = o
	aT = aQ
ay:
	cV = m.G23
	if aT == cV {
		goto az
	}
	B = p
	t = 0
	aY = b + 76
	aZ = -2147483648
aA:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = t
	C = Fn9355(m, B, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	if t == a0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a5
	if C == a5 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto K
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto L
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	D = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(D)+92))
	ai = cW
aB:
	q = *(*int32)(unsafe.Add(a, uint32(ai)))
	if q == 0 {
		goto aC
	}
	cX = m.G5
	if q != cX {
		goto aD
	}
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if ba != 0 {
		ai = ba
		goto aB
	}
	aj = 0
	N = aj
	e = aj
	f = aj
aE:
	cZ = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[140])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if be == 0 {
		goto aF
	}
	c1 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, k, bd)
	a = m.M
	d = c1
aG:
	if d != 0 {
		goto aH
	}
	P = 663
n:
	bK = m.G1
	Fn9343(m, bK+8978, P, bK+2269)
	a = m.M
	Fn9344(m, D, b+92, b+84, b+88)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	y = m.Env.PyTuple_FromArray(m, b+72, int32(3))
	a = m.M
	if y == 0 {
		goto o
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dq)+64))
	if bL != 0 {
		goto aI
	}
	dr = m.Env.PyObject_Call(m, c, y, int32(0))
	a = m.M
	h = dr
M:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto N
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		goto O
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	if bQ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if h == 0 {
		goto o
	}
	dy = m.G9
	if h == dy {
		goto P
	}
	dz = m.G10
	if h == dz {
		goto P
	}
	dA = m.G5
	if h != dA {
		goto aJ
	}
P:
	dB = m.G9
	an = base.B2i32(h == dB)
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	if an < 0 {
		goto o
	}
	if an != 0 {
		goto aL
	}
	dD = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn9433(m, dD, v, w, x)
	a = m.M
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
o:
	cc = *(*int32)(unsafe.Add(a, uint32(D)+92))
	R = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(cc))) = N
	if R == 0 {
		goto p
	}
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto p
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
p:
	if e == 0 {
		goto q
	}
	cf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cf {
		goto q
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cg
	if cg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if f == 0 {
		l = d
		goto a
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		l = d
		goto a
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = d
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		goto r
	}
	cj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cj {
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = ck
	if ck != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
r:
	cl = l
	goto aj
R:
	if bi == 0 {
		goto aM
	}
	j = d
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bv + 1
aO:
	bw = *(*int32)(unsafe.Add(a, uint32(D)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bw)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = N
	if O == 0 {
		goto s
	}
	bx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bx {
		goto s
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = by
	if by != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if e == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto t
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto u
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bC
	if bC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	dh = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[141])))
	di = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(di)+64))
	if bE != 0 {
		goto aP
	}
	dj = m.Env.PyObject_Call(m, c, bD, int32(0))
	a = m.M
	u = dj
S:
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto T
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if u != 0 {
		goto aQ
	}
	l = j
	goto a
U:
	l = 0
	goto a
at:
	c9 = m.G4
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetObject(m, da, aK)
	a = m.M
	goto U
au:
	aN = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, n, i, aJ)
	a = m.M
	if aN == 0 {
		goto U
	}
	c = aN
	goto I
m:
	al = 0
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		l = al
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		l = al
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = al
	goto a
av:
	c7 = m.G4
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	m.Env.PyErr_SetObject(m, c8, aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	goto m
aw:
	K = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, o, i, aO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	if K == 0 {
		goto m
	}
	cU = *(*int32)(unsafe.Add(a, uint32(K)+4))
	p = K
	aT = cU
	goto ay
az:
	L = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
aR:
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aV {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aV + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto V
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
V:
	B = L
	t = ah
	aY = b + 72
	aZ = 1
	goto aA
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
aT:
	ak = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bc {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bc + 1
aU:
	cY = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	N = q
	e = ak
	f = cY
	goto aE
aF:
	c2 = m.Env.PyObject_GetAttr(m, k, bd)
	a = m.M
	d = c2
	goto aG
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	c3 = m.G9
	if d == c3 {
		goto W
	}
	c4 = m.G10
	if d == c4 {
		goto W
	}
	c5 = m.G5
	if d != c5 {
		goto aV
	}
W:
	c6 = m.G9
	bi = base.B2i32(d == c6)
	goto R
aV:
	bf = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bf {
		bi = bf
		goto R
	}
	P = 664
	goto n
aM:
	db = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[137])))
	dc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	if bk == 0 {
		goto aW
	}
	dd = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, k, bj)
	a = m.M
	g = dd
aX:
	bl = 665
	if g == 0 {
		P = bl
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bm {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bm + 1
aY:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	bn = m.Env.PyObject_VectorcallMethod(m, dg, b+72, int32(-2147483646), int32(0))
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if bo < 1073741824 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
v:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
	if bn == bs {
		P = bl
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto X
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	j = bn
	goto aN
aW:
	de = m.Env.PyObject_GetAttr(m, k, bj)
	a = m.M
	g = de
	goto aX
aZ:
	am = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = am
	if am == 0 {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bq = am
a1:
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto v
a0:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto v
	}
	bq = bp
	goto a1
aP:
	dk = m.G1
	dl = m.Env.Py_EnterRecursiveCall(m, dk+10430)
	a = m.M
	if dl != 0 {
		goto Y
	}
	bF = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, c, bD, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bF != 0 {
		u = bF
		goto S
	}
	dm = m.Env.PyErr_Occurred(m)
	a = m.M
	if dm != 0 {
		goto Y
	}
	dn = m.G1
	do = m.G19
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	m.Env.PyErr_SetString(m, dp, dn+41256)
	a = m.M
Y:
	u = 0
	goto S
aQ:
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if !(bI <= 1073741823) {
		z = j
		A = j
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		z = j
		A = j
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	z = j
	A = j
	goto j
aI:
	ds = m.G1
	dt = m.Env.Py_EnterRecursiveCall(m, ds+10430)
	a = m.M
	if dt != 0 {
		goto Z
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, y, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		h = bM
		goto M
	}
	du = m.Env.PyErr_Occurred(m)
	a = m.M
	if du != 0 {
		goto Z
	}
	dv = m.G1
	dw = m.G19
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	m.Env.PyErr_SetString(m, dx, dv+41256)
	a = m.M
Z:
	h = 0
	goto M
aJ:
	dC = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	an = dC
	goto aK
aL:
	if v == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bV
	if w == bV {
		goto x
	}
	bW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bW {
		goto x
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bX
	if bX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bY
	if x == bY {
		goto y
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bZ {
		goto y
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b0
	if b0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = N
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	if Q == b2 {
		goto z
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b3 {
		goto z
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b4
	if b4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
z:
	if e == 0 {
		goto A
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto A
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if f == 0 {
		goto B
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b7 {
		goto B
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b8
	if b8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	b9 = m.G5
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	if !(ca <= 1073741823) {
		V = b9
		W = d
		goto G
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca + 1
	V = cb
	W = d
	goto G
}
func Fn10209(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dl, c, b, dm, dn, aZ, do, dp, dq, dr, ar, a0, ds, dt, a1, a2 int32
	var du, as, dv, J, a3, a4, dw, dx, dy, a5, y, K, dz, dA, a6, dB int32
	var at, dC, L, a7, a8, dD, dE, dF, a9, o, au, av, dG, N, dH, dI int32
	var aw, ax, ba, bb, bc, bd, be, O, D, bf, p, bg, bh, bi, bj, bk int32
	var bl, bm, dJ, dK, dL, dM, bn, bo, bp, ay, bq, br, bs, Z, bt, bu int32
	var aa, az, aA, aB, aC, bv, dN, bw, aD, bx, by, bz, bA, bB, aE, aF int32
	var q, dO, bC, dP, bD, dQ, dR, r, bE, bF, bG, dS, dT, aG, aH, bH int32
	var bI, bJ, bK, E, bL, P, bM, dU, f, bN, bO, bP, bQ, bR, dV, dW int32
	var bS, bT, bU, bV, ab, dX, bW, dY, aI, ac, ad, ae, bX, n, z, t int32
	var u, F, dZ, d0, bY, d1, aJ, bZ, aK, b0, aL, b1, aM, b2, b3, d2 int32
	var d3, d4, b4, b5, b6, G, b7, b8, b9, ca, aN, d5, cb, d6, cc, Q int32
	var d7, cd, ce, cf, af, cg, ch, d8, d9, ea, eb, ec, ci, g, cj, ck int32
	var ag, cl, cm, H, cn, I, ed, ee, d, co, cp, cq, ef, eg, cr, cs int32
	var ah, ct, eh, cu, aO, cv, cw, R, ei, ej, ek, el, cx, cy, cz, em int32
	var en, eo, ai, cA, aP, cB, aQ, cC, cD, S, T, cE, cF, h, cG, cH int32
	var ep, aR, s, U, eq, er, cI, cJ, cK, cL, cM, V, W, aj, cN, cO int32
	var ak, cP, cQ, cR, cS, aS, es, cT, et, eu, ev, X, ew, cU, cV, cW int32
	var al, cX, cY, ex, ey, ez, eA, eB, cZ, c0, c1, c2, c3, eC, c4, c5 int32
	var eD, eE, eF, aT, aU, aV, c6, c7, c8, v, w, x, aW, c9, da, A int32
	var B, C, db, am, an, ao, ap, aX, dc, dd, i, j, k, l, de, df int32
	var dg, dh, di, dj, e, aY, eG, dk, aq, Y int32
	_, _, _, _, _ = ec, el, eo, eB, eF
	dl = m.G0
	c = dl - 80
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dm {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	default:
		Y = 0
	}
f:
	m.G0 = c + 80
	return Y
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9984(m, l0)
	a = m.M
	Y = aq
	goto f
a:
	aY = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eG == aY {
		aq = aY
		goto g
	}
	dk = m.G1
	Fn10113(m)
	a = m.M
	Fn9973(m, dk+12009, e, dk+2323)
	a = m.M
	aq = aY
	goto g
b:
	if k == 0 {
		goto j
	}
	de = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < de {
		goto j
	}
	df = de + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = df
	if df != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < dg {
		goto k
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = dh
	if dh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	if i == 0 {
		e = j
		goto a
	}
	di = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < di {
		e = j
		goto a
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = dj
	if dj != 0 {
		e = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = j
	goto a
w:
	aX = 0
	dc = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < dc {
		i = aX
		j = an
		k = ao
		l = ap
		goto b
	}
	dd = dc + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = dd
	if dd != 0 {
		i = aX
		j = an
		k = ao
		l = ap
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	i = aX
	j = an
	k = ao
	l = ap
	goto b
x:
	i = 0
	j = 829
	k = g
	l = db
	goto b
c:
	i = 0
	j = A
	k = B
	l = C
	goto b
d:
	aW = 0
	c9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c9 {
		A = w
		B = x
		C = aW
		goto c
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = da
	if da != 0 {
		A = w
		B = x
		C = aW
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	A = w
	B = x
	C = aW
	goto c
y:
	c6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < c6 {
		goto z
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	if c7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	c8 = 829
	if aU != 0 {
		am = aU
		an = c8
		ao = g
		ap = aV
		goto w
	}
	A = c8
	B = g
	C = aV
	goto c
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c2 {
		goto B
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	eC = Fn10135(m)
	a = m.M
	if eC != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = c1
	c4 = m.G1
	if s != 0 {
		goto ah
	}
	c5 = 20997
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c4 + c5
	eD = m.G26
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_Format(m, eE, c4+42843, c+48)
	a = m.M
ag:
	aT = 0
	if s == aT {
		db = aT
		goto x
	}
	aU = 0
	aV = aT
	goto y
C:
	i = 0
	j = 830
	k = cZ
	l = c0
	goto b
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ci
	if ag == 0 {
		goto l
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cl {
		goto l
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cm
	if cm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cn {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = cn + 1
aj:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = H
	d = m.Env.PyObject_VectorcallMethod(m, ee, c+68, int32(-2147483647), I)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto E
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	if d == 0 {
		db = I
		goto x
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ef = m.G32
	if cq == ef {
		goto ak
	}
	eg = m.G31
	if cq != eg {
		goto al
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cr != 2 {
		R = cr
		goto F
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		cu = cs
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct + 1
	eh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cu = eh
am:
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cv <= 1073741823 {
		aQ = aO
		cC = ah
		cD = cv
		goto G
	}
	S = aO
	T = ah
H:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cE {
		V = S
		W = T
		goto h
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	if cF == 0 {
		cK = S
		cL = d
		cM = T
		goto I
	}
	V = S
	W = T
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	if aj == 0 {
		goto m
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cN {
		goto m
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cO
	if cO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	if ak == 0 {
		goto n
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cP {
		goto n
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cQ
	if cQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
n:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cS)+56))
	if aS == 0 {
		goto J
	}
	es = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	if es == 0 {
		goto J
	}
	cT = 830
	et = *(*int32)(unsafe.Add(a, uint32(b)+24))
	eu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ev = m.G5
	X = m.Env.PySlice_New(m, et, eu, ev)
	a = m.M
	if X == 0 {
		A = cT
		B = g
		C = I
		goto c
	}
	ew = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cU = m.T0[ew].(func(*base.Module, int32, int32) int32)(m, cR, X)
	a = m.M
	cV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cV {
		goto K
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cW
	if cW != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
K:
	if cU == 0 {
		A = cT
		B = g
		C = I
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ck
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cj
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cX = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cX {
		goto o
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cY
	if cY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	Y = cU
	goto f
i:
	b7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b7 {
		goto L
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b8
	if b8 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+56))
	if aN == 0 {
		goto M
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if d5 == 0 {
		goto M
	}
	cb = 834
	d6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cc = m.G5
	Q = m.Env.PySlice_New(m, d6, cc, cc)
	a = m.M
	if Q == 0 {
		e = cb
		goto a
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	cd = m.T0[d7].(func(*base.Module, int32, int32) int32)(m, b9, Q)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ce {
		goto N
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cf
	if cf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
N:
	if cd == 0 {
		e = cb
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if af == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	Y = cd
	goto f
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	G = n
	goto i
O:
	b6 = 0
	i = b6
	j = b4
	k = b5
	l = b6
	goto b
ao:
	b2 = m.T0[t].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if b2 != 0 {
		ci = b2
		g = n
		cj = z
		ck = t
		goto D
	}
	b3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b3 == 0 {
		G = n
		goto i
	}
	d2 = m.G27
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = Fn9995(m, b3, d3)
	a = m.M
	if d4 != 0 {
		goto an
	}
	b4 = 828
	b5 = n
	goto O
P:
	dZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	d0 = m.G31
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if dZ != d0 {
		goto ap
	}
	if bY <= F {
		G = u
		goto i
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(d1+F<<2)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if bZ < 1073741824 {
		aL = aJ
		b1 = bZ
		goto Q
	}
	aM = aJ
R:
	ci = aM
	g = u
	cj = F + 1
	ck = 0
	goto D
e:
	if t != 0 {
		goto ao
	}
	u = n
	F = z
	goto P
q:
	dO = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[146])))
	dP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(dP)+72))
	if bD == 0 {
		goto aq
	}
	dQ = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, q, bC)
	a = m.M
	r = dQ
ar:
	if r != 0 {
		goto as
	}
	bE = 0
	am = q
	an = 828
	ao = bE
	ap = bE
	goto w
r:
	i = 0
	j = 832
	k = aE
	l = aF
	goto b
af:
	if l2 != 0 {
		goto at
	}
	e = 834
	goto a
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+36))
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = az
	if l2 == az {
		aE = aa
		aF = az
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bv {
		bw = aC
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bv + 1
	dN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bw = dN
au:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < bx {
		n = aa
		z = aA
		t = aB
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = by
	if by != 0 {
		n = aa
		z = aA
		t = aB
		goto e
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	n = aa
	z = aA
	t = aB
	goto e
ad:
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	if l2 == K {
		cZ = y
		c0 = K
		goto C
	}
	dz = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+40))
	a6 = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[144])))
	at = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[148])))
	dC = *(*int32)(unsafe.Add(a, uint32(at)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dB, at, dC)
	a = m.M
	if L == 0 {
		goto av
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		o = L
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a7 + 1
	o = L
S:
	au = 832
	av = 0
	dG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = Fn10127(m, dG, 1, av)
	a = m.M
	if N == av {
		i = o
		j = au
		k = y
		l = av
		goto b
	}
	dH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dI = m.G23
	if dH == dI {
		goto aw
	}
	be = c + 72
	O = o
	D = 0
	bf = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = D
	p = Fn9963(m, O, be, bf)
	a = m.M
	if D == 0 {
		goto s
	}
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		goto s
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
s:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto T
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto U
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
U:
	if p == 0 {
		b4 = au
		b5 = y
		goto O
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bm + 1
ay:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dK
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = p
	bn = 0
	bo = m.Env.PyObject_VectorcallMethod(m, dM, c+68, int32(-2147483645), bn)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto t
	}
	ay = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		br = ay
		goto az
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto t
	}
	br = bq
az:
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if bo == 0 {
		A = au
		B = y
		C = bn
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dz
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dA
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bt = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bt {
		goto u
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bu
	if bu != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	Y = bo
	goto f
ac:
	dn = m.G5
	if l2 == dn {
		goto aA
	}
	aZ = 826
	if l2 == 0 {
		e = aZ
		goto a
	}
	do = m.G1
	dp = m.G15
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	m.Env.PyErr_SetString(m, dq, do+25810)
	a = m.M
	e = aZ
	goto a
aA:
	dr = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[143])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < a0 {
		a1 = ar
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = a0 + 1
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[143])))
	a1 = dt
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a1
	a2 = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[144])))
	as = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[145])))
	dv = *(*int32)(unsafe.Add(a, uint32(as)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, du, as, dv)
	a = m.M
	if J == 0 {
		goto aC
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		q = J
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a3 + 1
	q = J
	goto q
aC:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto V
	}
	dw = m.G18
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_GivenExceptionMatches(m, a4, dx)
	a = m.M
	if dy != 0 {
		goto aD
	}
	e = 828
	goto a
V:
	a5 = Fn9980(m, as)
	a = m.M
	if a5 != 0 {
		q = a5
		goto q
	}
	e = 828
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto V
av:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	dD = m.G18
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_GivenExceptionMatches(m, a8, dE)
	a = m.M
	if dF == 0 {
		aE = y
		aF = K
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn9980(m, at)
	a = m.M
	if a9 == 0 {
		aE = y
		aF = K
		goto r
	}
	o = a9
	goto S
aw:
	aw = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < ba {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = ba + 1
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bb {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
aG:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto W
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	be = c + 68
	O = aw
	D = ax
	bf = 2
	goto ax
at:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		aq = bz
		goto g
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	aq = bB
	goto g
aq:
	dR = m.Env.PyObject_GetAttr(m, q, bC)
	a = m.M
	r = dR
	goto ar
as:
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto X
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bG
	if bG != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
X:
	dS = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = m.G23
	if dS == dT {
		goto aH
	}
	E = 0
	bL = c + 72
	P = r
	bM = -2147483647
aI:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = E
	dU = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dU
	f = Fn9963(m, P, bL, bM)
	a = m.M
	if E == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bP {
		goto Y
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bQ
	if bQ != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
Y:
	if f != 0 {
		goto aJ
	}
	e = 828
	goto a
aH:
	aG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bH {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bH + 1
aK:
	bI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < bI {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = bI + 1
aL:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bJ {
		goto Z
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bK
	if bK != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
Z:
	E = aH
	bL = c + 68
	P = aG
	bM = 2
	goto aI
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dV = m.G31
	if bR == dV {
		goto aM
	}
	dW = m.G32
	if bR != dW {
		goto aN
	}
aM:
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if bS <= 1073741823 {
		goto aO
	}
	u = f
	F = 0
	goto P
aa:
	if 1073741823 < aI {
		n = ac
		z = ad
		t = ae
		goto e
	}
	bX = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bX
	if bX != 0 {
		n = ac
		z = ad
		t = ae
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = ac
	z = ad
	t = ae
	goto e
aN:
	bV = 828
	ab = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ab != 0 {
		goto aP
	}
	v = f
	w = bV
	x = 0
	goto d
aO:
	bT = bS + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	bU = 0
	aI = bT
	ac = f
	ad = bU
	ae = bU
	goto aa
aP:
	dX = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dX)+112))
	if bW == 0 {
		v = f
		w = bV
		x = ab
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(f)))
	aI = dY
	ac = ab
	ad = -1
	ae = bW
	goto aa
Q:
	*(*int32)(unsafe.Add(a, uint32(aL))) = b1 + 1
	aM = aL
	goto R
ap:
	if bY <= F {
		G = u
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u+F<<2+16)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < b0 {
		aM = aK
		goto R
	}
	aL = aK
	b1 = b0
	goto Q
M:
	d8 = *(*int32)(unsafe.Add(a, uint32(ca)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = d8
	d9 = m.G1
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_Format(m, eb, d9+58385, c+64)
	a = m.M
	e = 834
	goto a
I:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	V = cK
	W = cM
	goto h
al:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aQ
	}
	v = d
	w = 829
	x = g
	goto d
G:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = cD + 1
	S = aQ
	T = cC
	goto H
aR:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cA {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = cA + 1
aS:
	aP = *(*int32)(unsafe.Add(a, uint32(d)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741824 <= cB {
		S = aP
		T = ai
		goto H
	}
	aQ = aP
	cC = ai
	cD = cB
	goto G
F:
	if R < 3 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	ei = m.G1
	ej = m.G26
	ek = *(*int32)(unsafe.Add(a, uint32(ej)))
	el = m.Env.PyErr_Format(m, ek, ei+99663, c+16)
	a = m.M
	v = d
	w = 829
	x = g
	goto d
ak:
	cw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw == 2 {
		goto aR
	}
	R = cw
	goto F
aT:
	cx = 829
	if R < 0 {
		v = d
		w = cx
		x = g
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	cy = m.G1
	if R == 1 {
		goto aU
	}
	cz = 20997
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cy + cz
	em = m.G26
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	eo = m.Env.PyErr_Format(m, en, cy+42843, c+32)
	a = m.M
	v = d
	w = cx
	x = g
	goto d
aU:
	cz = 100125
	goto aV
aQ:
	cG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cG {
		goto ab
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cH
	if cH != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ab:
	ep = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ep)+112))
	s = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if s == 0 {
		c1 = 0
		goto A
	}
	U = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if U == 0 {
		c1 = 1
		goto A
	}
	eq = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	er = Fn10133(m, eq, 2)
	a = m.M
	if !(0 <= er) {
		aU = U
		aV = h
		goto y
	}
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		V = U
		W = s
		goto h
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		V = U
		W = s
		goto h
	}
	cK = U
	cL = h
	cM = s
	goto I
J:
	ex = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = ex
	ey = m.G1
	ez = m.G15
	eA = *(*int32)(unsafe.Add(a, uint32(ez)))
	eB = m.Env.PyErr_Format(m, eA, ey+58385, c)
	a = m.M
	cZ = g
	c0 = I
	goto C
ah:
	c5 = 100125
	goto ai
}
func Fn11619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cJ, b, aL, cK, V, aM, aj, aN, ak, aO, cL, cM, al, aP, am, aQ int32
	var W, cN, cO, cP, cQ, cR, aR, an, ao, aS, cS, aT, aU, ap, x, y int32
	var cT, cU, cV, cW, aV, f, aW, aq, aX, cX, cY, c, aY, aZ, cZ, c0 int32
	var c1, c2, a0, a1, u, a2, a3, c3, ar, c4, E, a4, a5, c5, c6, c7 int32
	var a6, l, c8, a7, c9, a8, da, db, j, a9, ba, bb, bc, dc, dd, F int32
	var bd, be, de, df, as, at, bf, bg, bh, bi, bj, z, G, bk, p, bl int32
	var bm, bn, bo, bp, bq, dg, br, dh, bs, di, dj, g, bt, bu, dk, bv int32
	var dl, bw, au, dm, dn, bx, do, dp, dq, dr, by, d, bz, bA, bB, bC int32
	var ds, av, dt, H, bD, bE, du, dv, dw, bF, n, dx, bG, dy, bH, dz int32
	var dA, q, bI, bJ, dB, bK, dC, bL, dD, dE, v, bM, e, bN, bO, bP int32
	var bQ, aw, dF, bR, bS, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ int32
	var X, dR, Y, ax, bT, k, bU, dS, dT, dU, bV, I, bW, bX, bY, dV int32
	var dW, r, bZ, b0, b1, b2, b3, b4, dX, b5, dY, b6, dZ, d0, h, b7 int32
	var b8, d1, b9, d2, ca, ay, d3, d4, az, cb, d5, d6, d7, d8, cc, cd int32
	var A, ce, cf, J, K, L, N, cg, ch, ci, cj, ck, B, C, D, cl int32
	var aA, aB, aC, aD, aE, aF, cm, aG, aH, aI, aJ, aK, cn, co, O, P int32
	var Q, w, cp, cq, Z, aa, ab, cr, cs, R, S, s, t, ct, cu, ac int32
	var ad, cv, cw, cx, cy, i, cz, o, ae, cA, cB, af, cC, cD, T, ag int32
	var d9, ea, eb, ah, cE, cF, ai, cG, cH, cI, U int32
	var ec int64
	_, _ = cP, eb
	cJ = m.G0
	b = cJ - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aL = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	ec = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ec
	if l3 == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto e
	}
	if V == 0 {
		goto s
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto aa
	case 1:
		goto t
	case 2:
		goto ab
	default:
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 60600
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 20997
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, W+99579, b)
	a = m.M
f:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		goto k
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cG {
		goto k
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cH
	if cH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cI = m.G1
	Fn11523(m, cI+60533, 66, cI+2439)
	a = m.M
	U = 0
g:
	m.G0 = b + 96
	return U
e:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 60600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 20997
	d9 = m.G15
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = m.Env.PyErr_Format(m, ea, ag+99579, b+32)
	a = m.M
	goto e
ad:
	T = x + 2
	goto b
ae:
	T = x + 3
	goto b
h:
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aW + 1
af:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aX = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	c = m.Env.PyObject_VectorcallMethod(m, cY, b+80, int32(-2147483646), int32(0))
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if c != 0 {
		goto ag
	}
	i = 70
a:
	cz = m.G1
	Fn11523(m, cz+60533, i, cz+2439)
	a = m.M
	o = 0
c:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ae == 0 {
		goto l
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cA {
		goto l
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cB
	if cB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af == 0 {
		U = o
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cC {
		U = o
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cD
	if cD != 0 {
		U = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	U = o
	goto g
v:
	aR = (2 - l2) & 3
	if aR == 0 {
		ap = l2
		goto ah
	}
	an = l2
	ao = b + 56 + l2<<2
	aS = aR
ai:
	cS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if cS == 0 {
		T = an
		goto b
	}
	aT = an + 1
	aU = aS + -1
	if aU != 0 {
		an = aT
		ao = ao + 4
		aS = aU
		goto ai
	}
	ap = aT
ah:
	if uint32(l2+1) < 3 {
		goto h
	}
	x = ap
	y = b + 56 + ap<<2
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(y)))
	if cT == 0 {
		T = x
		goto b
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cU != 0 {
		goto ak
	}
	T = x + 1
	goto b
aa:
	cQ = m.G1
	cR = Fn11608(m, l3, aM, b+80, b+56, l2, V, cQ+60600)
	a = m.M
	if cR < 0 {
		goto e
	}
	goto v
s:
	if l2 != 2 {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aQ + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto h
t:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aO {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aO + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	cL = m.G1
	cM = Fn11608(m, l3, aM, b+80, b+56, l2, V, cL+60600)
	a = m.M
	if cM < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto v
ab:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aj
	goto t
ak:
	cV = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cV == 0 {
		goto ad
	}
	cW = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cW == 0 {
		goto ae
	}
	aV = x + 4
	if aV != 2 {
		x = aV
		y = y + 16
		goto aj
	}
	goto h
ag:
	cZ = m.G9
	if c == cZ {
		goto w
	}
	c0 = m.G10
	if c == c0 {
		goto w
	}
	c1 = m.G5
	if c != c1 {
		goto ap
	}
w:
	c2 = m.G9
	a1 = base.B2i32(c == c2)
aq:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if a1 != 0 {
		goto ar
	}
	if 1073741823 < u {
		goto x
	}
	a2 = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	a3 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[154])))
	ar = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[155])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ar, c4)
	a = m.M
	if E == 0 {
		goto as
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		l = E
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a4 + 1
	l = E
y:
	c8 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[156])))
	c9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if a8 == 0 {
		goto at
	}
	da = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, l, a7)
	a = m.M
	j = da
au:
	if j != 0 {
		goto av
	}
	Z = 71
	aa = 0
	ab = l
aw:
	cr = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cr {
		R = Z
		S = aa
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cs
	if cs != 0 {
		R = Z
		S = aa
		goto m
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	R = Z
	S = aa
m:
	if S == 0 {
		i = R
		goto a
	}
	s = R
	t = S
d:
	ct = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ct {
		i = s
		goto a
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cu
	if cu == 0 {
		cx = s
		cy = t
		goto z
	}
	i = s
	goto a
z:
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
	i = cx
	goto a
A:
	cv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cv {
		i = ac
		goto a
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cw
	if cw != 0 {
		i = ac
		goto a
	}
	cx = ac
	cy = ad
	goto z
ap:
	a0 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a0 {
		a1 = a0
		goto aq
	}
	ac = 70
	ad = c
	goto A
ar:
	if 1073741823 < u {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	if u == 1073741823 {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		o = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = c
	goto c
as:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto B
	}
	c5 = m.G18
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, a5, c6)
	a = m.M
	if c7 != 0 {
		goto ax
	}
	i = 71
	goto a
B:
	a6 = Fn11526(m, ar)
	a = m.M
	if a6 != 0 {
		l = a6
		goto y
	}
	i = 71
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
at:
	db = m.Env.PyObject_GetAttr(m, l, a7)
	a = m.M
	j = db
	goto au
av:
	a9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bb + 1
ay:
	bc = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	F = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if F == 0 {
		s = 71
		t = j
		goto d
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	df = m.G23
	if de == df {
		goto az
	}
	bj = b + 84
	z = 0
	G = j
	bk = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = z
	p = Fn11548(m, G, bj, bk)
	a = m.M
	if z == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	bp = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bp {
		goto F
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bq
	if bq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	if p != 0 {
		goto aB
	}
	i = 71
	goto a
az:
	as = *(*int32)(unsafe.Add(a, uint32(j)+8))
	at = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bf = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bf {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bf + 1
aC:
	bg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bg {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bg + 1
aD:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	bj = b + 80
	z = at
	G = as
	bk = 2
	goto aA
aB:
	dg = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[158])))
	dh = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dh)+72))
	if bs == 0 {
		goto aE
	}
	di = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, p, br)
	a = m.M
	g = di
aF:
	if g != 0 {
		goto aG
	}
	K = p
	L = 72
	N = 0
i:
	cg = 0
	aB = K
	aC = L
	aD = N
	aE = cg
	aF = cg
aH:
	cm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < cm {
		O = aC
		P = aD
		Q = aE
		w = aF
		goto o
	}
	aG = aB
	aH = aC
	aI = aD
	aJ = aE
	aK = aF
	cn = cm
aI:
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = co
	if co != 0 {
		O = aH
		P = aI
		Q = aJ
		w = aK
		goto o
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	O = aH
	P = aI
	Q = aJ
	w = aK
o:
	if w == 0 {
		goto p
	}
	cp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cp {
		goto p
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cq
	if cq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if Q == 0 {
		R = O
		S = P
		goto m
	}
	Z = O
	aa = P
	ab = Q
	goto aw
aE:
	dj = m.Env.PyObject_GetAttr(m, p, br)
	a = m.M
	g = dj
	goto aF
j:
	cl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cl {
		O = 73
		P = B
		Q = C
		w = D
		goto o
	}
	aA = cl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		aG = d
		aH = 73
		aI = B
		aJ = C
		aK = D
		cn = aA
		goto aI
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aB = d
	aC = 73
	aD = B
	aE = C
	aF = D
	goto aH
H:
	ck = 0
	B = ck
	C = ck
	D = cj
	goto j
I:
	cj = 0
	goto H
J:
	ci = 0
	B = ch
	C = ci
	D = ci
	goto j
aG:
	bt = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	dk = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[159])))
	dl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dl)+64))
	if bw == 0 {
		goto aJ
	}
	au = 72
	dm = m.G1
	dn = m.Env.Py_EnterRecursiveCall(m, dm+10430)
	a = m.M
	if dn != 0 {
		s = au
		t = g
		goto d
	}
	bx = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, g, bv, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bx != 0 {
		d = bx
		goto L
	}
	do = m.Env.PyErr_Occurred(m)
	a = m.M
	if do != 0 {
		s = au
		t = g
		goto d
	}
	dp = m.G1
	dq = m.G19
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	m.Env.PyErr_SetString(m, dr, dp+41256)
	a = m.M
	s = au
	t = g
	goto d
L:
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto M
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bB + 1
aK:
	bC = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[154])))
	av = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[155])))
	dt = *(*int32)(unsafe.Add(a, uint32(av)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, ds, av, dt)
	a = m.M
	if H == 0 {
		goto aL
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		n = H
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bD + 1
	n = H
N:
	dx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[156])))
	dy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bH == 0 {
		goto aM
	}
	dz = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, n, bG)
	a = m.M
	q = dz
aN:
	if q == 0 {
		ch = n
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto O
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
O:
	dB = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[160])))
	dC = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bL == 0 {
		goto aO
	}
	dD = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aq, bK)
	a = m.M
	v = dD
aP:
	if v != 0 {
		goto aQ
	}
	bM = 0
	B = bM
	C = q
	D = bM
	goto j
aJ:
	by = m.Env.PyObject_Call(m, g, bv, int32(0))
	a = m.M
	if by != 0 {
		d = by
		goto L
	}
	s = 72
	t = g
	goto d
aL:
	bE = m.Env.PyErr_Occurred(m)
	a = m.M
	if bE == 0 {
		goto aR
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bE, dv)
	a = m.M
	if dw == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aR:
	bF = Fn11526(m, av)
	a = m.M
	if bF == 0 {
		goto I
	}
	n = bF
	goto N
aM:
	dA = m.Env.PyObject_GetAttr(m, n, bG)
	a = m.M
	q = dA
	goto aN
aO:
	dE = m.Env.PyObject_GetAttr(m, aq, bK)
	a = m.M
	v = dE
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	e = Fn11548(m, q, b+84, -2147483647)
	a = m.M
	if e == 0 {
		B = v
		C = q
		D = 0
		goto j
	}
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto P
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bP {
		goto Q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bQ
	if bQ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dF = m.G14
	if aw != dF {
		goto aS
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if bR <= 1073741823 {
		goto aT
	}
	k = e
q:
	bU = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dT
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	dU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	I = Fn11616(m, b+80, dU+4, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if I == 0 {
		ch = k
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto R
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	bY = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	r = m.Env.PyObject_VectorcallMethod(m, dW, b+68, int32(-2147483645), int32(0))
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bZ {
		goto S
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b0
	if b0 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
S:
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
U:
	if r != 0 {
		goto aU
	}
	i = 73
	goto a
V:
	if 1073741823 < ax {
		k = Y
		goto q
	}
	bT = ax + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		k = Y
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = Y
	goto q
aS:
	dG = m.G12
	if aw != dG {
		goto aV
	}
	dH = m.G12
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+44))
	dJ = m.T0[dI].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	X = dJ
W:
	if X == 0 {
		cj = e
		goto H
	}
	dR = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = X
	ax = dR
	goto V
aT:
	bS = bR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	Y = e
	ax = bS
	goto V
aV:
	dK = m.G34
	if aw == dK {
		dL = m.G34
		dM = *(*int32)(unsafe.Add(a, uint32(dL)+44))
		dN = m.T0[dM].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		X = dN
		goto W
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[164])))
	dQ = m.Env.PyObject_Format(m, e, dP)
	a = m.M
	X = dQ
	goto W
aU:
	dX = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[158])))
	dY = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if b6 == 0 {
		goto aW
	}
	dZ = m.T0[b6].(func(*base.Module, int32, int32) int32)(m, r, b5)
	a = m.M
	h = dZ
aX:
	if h != 0 {
		goto aY
	}
	ac = 74
	ad = r
	goto A
aW:
	d0 = m.Env.PyObject_GetAttr(m, r, b5)
	a = m.M
	h = d0
	goto aX
aY:
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	d1 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[165])))
	d2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ca = *(*int32)(unsafe.Add(a, uint32(d2)+64))
	if ca == 0 {
		goto aZ
	}
	ay = 74
	d3 = m.G1
	d4 = m.Env.Py_EnterRecursiveCall(m, d3+10430)
	a = m.M
	if d4 == 0 {
		goto a0
	}
	K = h
	L = ay
	N = 0
	goto i
Y:
	ce = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ce {
		goto Z
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cf
	if cf != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Z:
	J = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < J {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J + 1
	if J == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = J
	if J != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	o = A
	goto c
aZ:
	cc = 0
	cd = m.Env.PyObject_Call(m, h, b9, cc)
	a = m.M
	if cd != 0 {
		A = cd
		goto Y
	}
	K = h
	L = 74
	N = cc
	goto i
a0:
	az = 0
	cb = m.T0[ca].(func(*base.Module, int32, int32, int32) int32)(m, h, b9, az)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cb != 0 {
		A = cb
		goto Y
	}
	d5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d5 != 0 {
		K = h
		L = ay
		N = az
		goto i
	}
	d6 = m.G1
	d7 = m.G19
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	m.Env.PyErr_SetString(m, d8, d6+41256)
	a = m.M
	K = h
	L = ay
	N = az
	goto i
}
