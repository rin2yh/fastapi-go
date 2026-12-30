//go:build !arm64 && !amd64

package p38

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p37"
	"unsafe"
)

func Fn2930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, da, b, a4, aH, aI, a5, aJ, a6, aK, a7, db, a8, dc, a9, dd int32
	var ae, ba, aL, bb, de, af, bc, aM, df, ag, dg, dh, di, ah, bd, be int32
	var ai, bf, bg, aj, bh, aN, aO, aP, bi, dj, ak, bj, aQ, dk, al, bk int32
	var am, an, dl, bl, aR, dm, bm, dn, z, do, bn, bo, bp, dp, dq, dr int32
	var ao, bq, br, ap, bs, bt, bu, ds, c, aq, aS, ar, A, r, g, f int32
	var bv, dt, du, G, H, bw, bx, aT, aU, by, bz, s, w, as, at, bA int32
	var d, bB, bC, bD, bE, bF, bG, bH, dv, dw, I, J, bI, bJ, aV, aW int32
	var bK, bL, x, au, t, av, bM, n, bN, bO, bP, bQ, bR, dx, dy, dz int32
	var dA, aX, dB, dC, dD, dE, e, bS, bT, bU, bV, bW, bX, bY, dF, aY int32
	var dG, K, bZ, b0, dH, dI, dJ, b1, u, b2, dK, dL, dM, dN, aZ, dO int32
	var dP, dQ, dR, y, B, b3, b4, b5, b6, o, b7, b8, b9, ca, p, cb int32
	var dS, dT, dU, dV, a0, dW, dX, dY, dZ, v, cc, cd, ce, cf, cg, d0 int32
	var a1, d1, L, ch, ci, d2, d3, d4, cj, q, d5, d6, a2, a3, ck, cl int32
	var cm, cn, co, N, C, cp, D, cq, cr, cs, ct, E, cu, cv, cw, cx int32
	var cy, F, cz, cA, cB, cC, cD, cE, aw, ax, ay, az, cF, cG, aA, O int32
	var aB, aC, aD, cH, cI, P, Q, R, S, T, cJ, cK, cL, cM, cN, cO int32
	var cP, h, i, j, k, l, cQ, U, V, W, X, Y, cR, cS, cT, cU int32
	var cV, cW, cX, cY, cZ, c0, aE, c1, c2, aF, c3, c4, aG, c5, c6, Z int32
	var d7, d8 int64
	var d9, c7, aa, ea, c8, ab, eb, c9, ac float64
	_, _, _ = di, do, dr
	ad = 0
	da = m.G0
	b = da - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a4 = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d7
	d8 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d8
	if l3 == ad {
		goto D
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto h
	}
	if aH == 0 {
		goto D
	}
	switch l2 {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	case 3:
		goto ag
	default:
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 43874
	do = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ai
	}
	bn = z + 4318
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bn
	if l2 < 1 {
		goto ak
	}
	bo = 3
al:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bo
	if l2 < 1 {
		goto am
	}
	bp = z + 18628
an:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bp
	dp = m.G13
	dq = *(*int32)(unsafe.Add(a, uint32(dp)))
	dr = m.Env.PyErr_Format(m, dq, z+88888, b)
	a = m.M
b:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
i:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ap == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
j:
	bu = m.G1
	Fn2755(m, bu+43860, 536, bu+1948)
	a = m.M
	Z = 0
c:
	m.G0 = b + 96
	return Z
H:
	if c != 0 {
		goto ao
	}
	aq = 0
	h = aq
	i = aq
	j = 547
	k = aq
	l = aq
a:
	cQ = m.G1
	Fn2755(m, cQ+43860, j, cQ+1948)
	a = m.M
	U = h
	V = i
	W = 0
	X = k
	Y = l
ap:
	if c == 0 {
		goto k
	}
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cR {
		goto k
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cS
	if cS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if U == 0 {
		goto l
	}
	cT = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cT {
		goto l
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cU
	if cU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	if V == 0 {
		goto m
	}
	cV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cV {
		goto m
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cW
	if cW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
m:
	if X == 0 {
		goto n
	}
	cX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cX {
		goto n
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	if cY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	if Y == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
p:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		goto q
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c3 {
		goto q
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c4
	if c4 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
q:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aG == 0 {
		Z = W
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < c5 {
		Z = W
		goto c
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = c6
	if c6 != 0 {
		Z = W
		goto c
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	Z = W
	goto c
aq:
	ds = m.Env.PyObject_GetAttr(m, aR, bl)
	a = m.M
	c = ds
	goto H
d:
	dl = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[2])))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	dm = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dm)+72))
	if bm == 0 {
		goto aq
	}
	dn = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, aR, bl)
	a = m.M
	c = dn
	goto H
D:
	switch l2 + -1 {
	case 0:
		aN = ad
		aO = 0
		goto I
	case 1:
		bg = ad
		goto J
	case 2:
		goto ar
	default:
		goto ah
	}
h:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ah == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto b
E:
	db = m.G1
	a8 = 0
	dc = Fn2840(m, l3, l1+l2<<2, b+64, b+80, l2, aH, db+43874, a8)
	a = m.M
	if dc < a8 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a9 != 0 {
		aL = a9
		goto as
	}
	dd = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[3])))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	aL = ae
as:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bb != 0 {
		aM = bb
		goto au
	}
	de = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[4])))
	bc = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bc {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bc + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	aM = af
au:
	if l2 != 0 {
		am = aM
		an = aL
		goto d
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if df != 0 {
		am = aM
		an = aL
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ag + 43874
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ag + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ag + 89434
	dg = m.G13
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, ag+88888, b+32)
	a = m.M
	goto h
F:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < a7 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = a7 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	goto E
G:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < a6 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = a6 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto F
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	goto G
I:
	aP = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bi {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bi + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aP
	if aO != 0 {
		aQ = aO
		goto aA
	}
	dj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bj {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bj + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	aQ = ak
aA:
	if aN != 0 {
		am = aN
		an = aQ
		goto d
	}
	dk = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[4])))
	bk = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bk {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bk + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = al
	am = al
	an = aQ
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bh {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bh + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	aN = bg
	aO = aj
	goto I
ar:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
	bg = ai
	goto J
ai:
	bn = z + 5029
	goto aj
ak:
	bo = 1
	goto al
am:
	bp = z + 89434
	goto an
ao:
	aS = b + 68
	ar = 0
	A = ar
	r = ar
	g = ar
	f = ar
aF:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bv + 1
aG:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G28
	if dt == du {
		goto aH
	}
	s = 0
	w = c
	as = -2147483648
	at = aS
r:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	d = Fn2741(m, w, at, as)
	a = m.M
	if s == bA {
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bB {
		goto s
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	if bC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	bD = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bD {
		goto K
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bE
	if bE != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	if d != 0 {
		goto aI
	}
	h = A
	i = r
	j = 549
	k = g
	l = f
	goto a
L:
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
	h = d
	i = cM
	j = cN
	k = cO
	l = cP
	goto a
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cJ {
		h = d
		i = Q
		j = R
		k = S
		l = T
		goto a
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cK
	if cK != 0 {
		h = d
		i = Q
		j = R
		k = S
		l = T
		goto a
	}
	cL = P
	cM = Q
	cN = R
	cO = S
	cP = T
	goto L
u:
	cH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cH {
		goto M
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cI
	if cI != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
M:
	if aA == 0 {
		h = d
		i = aB
		j = aC
		k = aD
		l = f
		goto a
	}
	P = aA
	Q = aB
	R = aC
	S = aD
	T = f
	goto t
N:
	P = u
	Q = e
	R = 551
	S = g
	T = f
	goto t
O:
	cF = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cF {
		h = d
		i = e
		j = ax
		k = ay
		l = az
		goto a
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cG
	if cG != 0 {
		h = d
		i = e
		j = ax
		k = ay
		l = az
		goto a
	}
	cL = aw
	cM = e
	cN = ax
	cO = ay
	cP = az
	goto L
P:
	aA = bS
	O = p
	aB = e
	aC = 552
	aD = o
	goto u
Q:
	h = d
	i = e
	j = cE
	k = o
	l = v
	goto a
v:
	cE = 553
	goto Q
aJ:
	cC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cC {
		goto R
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cD
	if cD != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	U = d
	V = e
	W = cz
	X = o
	Y = v
	goto ap
S:
	P = cA
	Q = e
	R = cB
	S = o
	T = v
	goto t
aK:
	F = Fn2881(m, o, am, 0)
	a = m.M
	if F != 0 {
		goto aL
	}
	cE = 555
	goto Q
aH:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bw {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bw + 1
aM:
	bx = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bx {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bx + 1
aN:
	aT = 1
	aU = b + 64
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		s = H
		w = G
		as = aT
		at = aU
		goto r
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		s = H
		w = G
		as = aT
		at = aU
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	s = H
	w = G
	as = aT
	at = aU
	goto r
aI:
	if A == 0 {
		goto w
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto w
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bH {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bH + 1
aO:
	dv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dw = m.G28
	if dv == dw {
		goto aP
	}
	x = c
	au = -2147483648
	t = 0
	av = aS
x:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn2741(m, x, av, au)
	a = m.M
	if t == bM {
		goto y
	}
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto y
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto T
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
T:
	if n != 0 {
		goto aQ
	}
	h = d
	i = r
	j = 550
	k = g
	l = f
	goto a
aP:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bI + 1
aR:
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ + 1
aS:
	aV = 1
	aW = b + 64
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		x = I
		au = aV
		t = J
		av = aW
		goto x
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		x = I
		au = aV
		t = J
		av = aW
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = I
	au = aV
	t = J
	av = aW
	goto x
aQ:
	bR = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dx = m.G27
	dy = m.G1
	if bR != dx {
		goto aT
	}
	d9 = *(*float64)(unsafe.Add(a, uint32(n)+8))
	aa = d9
e:
	dE = m.Env.PyFloat_FromDouble(m, base.F64_sub(float64(1), aa))
	a = m.M
	e = dE
aU:
	bS = 0
	if e != 0 {
		goto aV
	}
	bT = bS
aW:
	aA = bT
	O = n
	aB = r
	aC = 550
	aD = g
	goto u
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bU {
		goto U
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bV
	if bV != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	if r == 0 {
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto z
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	bY = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[5])))
	aY = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[6])))
	dG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dF, aY, dG)
	a = m.M
	if K == 0 {
		goto aX
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		u = K
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bZ + 1
	u = K
V:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dK = m.G27
	dL = m.G1
	if b2 != dK {
		goto aY
	}
	ea = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ab = ea
f:
	dR = m.Env.PyFloat_FromDouble(m, base.F64_add(ab, float64(-0.5)))
	a = m.M
	y = dR
aZ:
	if y == 0 {
		goto N
	}
	B = Fn2881(m, u, y, 0)
	a = m.M
	if B != 0 {
		goto a0
	}
	aA = u
	O = y
	aB = e
	aC = 551
	aD = g
	goto u
aT:
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[4])))
	dA = m.G26
	if bR != dA {
		goto a1
	}
	aX = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if aX&1 == 0 {
		goto a2
	}
	aa = float64(0)
	goto e
a3:
	aa = float64(-1)
	goto e
a1:
	dD = m.Env.PyNumber_Subtract(m, dz, n)
	a = m.M
	e = dD
	goto aU
a2:
	if !(15 < uint32(aX)) {
		dB = *(*int32)(unsafe.Add(a, uint32(n)+12))
		aa = base.F64_convert_i32_s(dB * (1 - aX&2))
		goto e
	}
	c7 = m.Env.PyLong_AsDouble(m, n)
	a = m.M
	if base.F64_ne(c7, float64(-1)) != 0 {
		aa = c7
		goto e
	}
	dC = m.Env.PyErr_Occurred(m)
	a = m.M
	if dC == 0 {
		goto a3
	}
	bT = 0
	goto aW
aX:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto W
	}
	dH = m.G15
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	dJ = m.Env.PyErr_GivenExceptionMatches(m, b0, dI)
	a = m.M
	if dJ != 0 {
		goto a4
	}
	h = d
	i = e
	j = 551
	k = g
	l = f
	goto a
W:
	b1 = Fn2758(m, aY)
	a = m.M
	if b1 != 0 {
		u = b1
		goto V
	}
	h = d
	i = e
	j = 551
	k = g
	l = f
	goto a
a4:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto W
aY:
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[7])))
	dN = m.G26
	if b2 != dN {
		goto a5
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ&1 == 0 {
		goto a6
	}
	ab = float64(0)
	goto f
a7:
	ab = float64(-1)
	goto f
a5:
	dQ = m.Env.PyNumber_Subtract(m, d, dM)
	a = m.M
	y = dQ
	goto aZ
a6:
	if !(15 < uint32(aZ)) {
		dO = *(*int32)(unsafe.Add(a, uint32(d)+12))
		ab = base.F64_convert_i32_s(dO * (1 - aZ&2))
		goto f
	}
	c8 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(c8, float64(-1)) != 0 {
		ab = c8
		goto f
	}
	dP = m.Env.PyErr_Occurred(m)
	a = m.M
	if dP == 0 {
		goto a7
	}
	goto N
a0:
	b3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b3 {
		goto X
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b4
	if b4 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	b5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < b5 {
		goto Y
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = b6
	if b6 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Y:
	o = m.Env.PyNumber_TrueDivide(m, B, e)
	a = m.M
	if o == 0 {
		aw = B
		ax = 551
		ay = g
		az = f
		goto O
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < b7 {
		goto Z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = b8
	if b8 != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Z:
	if g == 0 {
		goto A
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b9 {
		goto A
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ca
	if ca != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	p = Fn2881(m, o, o, 0)
	a = m.M
	if p == 0 {
		h = d
		i = e
		j = 552
		k = o
		l = f
		goto a
	}
	cb = *(*int32)(unsafe.Add(a, uint32(p)+4))
	dS = m.G27
	dT = m.G1
	if cb != dS {
		goto a8
	}
	eb = *(*float64)(unsafe.Add(a, uint32(p)+8))
	ac = eb
g:
	dZ = m.Env.PyFloat_FromDouble(m, base.F64_mul(ac, float64(0.25)))
	a = m.M
	v = dZ
a9:
	if v == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cc {
		goto aa
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cd
	if cd != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
aa:
	if f == 0 {
		goto B
	}
	ce = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ce {
		goto B
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cf
	if cf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	cg = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[5])))
	a1 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[8])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a1, d1)
	a = m.M
	if L == 0 {
		goto ba
	}
	ch = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ch {
		q = L
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ch + 1
	q = L
ab:
	d5 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d6 = m.G28
	if d5 == d6 {
		goto bb
	}
	co = -2147483647
	N = q
	C = 0
	cp = aS
bc:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = Fn2741(m, N, cp, co)
	a = m.M
	if C == 0 {
		goto C
	}
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto C
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
C:
	cs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cs {
		goto ac
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ct
	if ct != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
ac:
	if D == 0 {
		goto v
	}
	E = m.Env.PyNumber_Negative(m, D)
	a = m.M
	if E != 0 {
		goto bd
	}
	aw = D
	ax = 553
	ay = o
	az = v
	goto O
a8:
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[9])))
	dV = m.G26
	if cb != dV {
		goto be
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if a0&1 == 0 {
		goto bf
	}
	ac = float64(0)
	goto g
bg:
	ac = float64(-1)
	goto g
be:
	dY = m.Env.PyNumber_TrueDivide(m, p, dU)
	a = m.M
	v = dY
	goto a9
bf:
	if !(15 < uint32(a0)) {
		dW = *(*int32)(unsafe.Add(a, uint32(p)+12))
		ac = base.F64_convert_i32_s(dW * (1 - a0&2))
		goto g
	}
	c9 = m.Env.PyLong_AsDouble(m, p)
	a = m.M
	if base.F64_ne(c9, float64(-1)) != 0 {
		ac = c9
		goto g
	}
	dX = m.Env.PyErr_Occurred(m)
	a = m.M
	if dX == 0 {
		goto bg
	}
	goto P
ba:
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto bh
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, ci, d3)
	a = m.M
	if d4 == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bh:
	cj = Fn2758(m, a1)
	a = m.M
	if cj == 0 {
		goto v
	}
	q = cj
	goto ab
bb:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ck = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < ck {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a3))) = ck + 1
bi:
	cl = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < cl {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cl + 1
bj:
	cm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cm {
		goto ad
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cn
	if cn != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
ad:
	co = 2
	N = a2
	C = a3
	cp = b + 64
	goto bc
bd:
	cu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cu {
		goto ae
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cv
	if cv != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
ae:
	cw = Fn2931(m, v, E)
	a = m.M
	if !(0 <= cw) {
		cA = E
		cB = 553
		goto S
	}
	cx = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cx {
		goto af
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = cy
	if cy != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
af:
	if cw == 0 {
		A = d
		r = e
		g = o
		f = v
		goto aF
	}
	goto aK
aL:
	cz = Fn2852(m, an, F, 0)
	a = m.M
	if cz != 0 {
		goto aJ
	}
	cA = F
	cB = 555
	goto S
}
func Fn4064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, j7, b, dK, j8, j9, dL, dM, bv, dN, ka, dO, bw, dP, dQ, aL int32
	var kb, kc, kd, ke, ct, dR, dS, dT, kf, kg, kh, aM, dU, bx, dV, by int32
	var t, ki, cu, ao, aN, dW, kj, kk, dX, dY, i, j, cv, c, C, dZ int32
	var d0, kl, cw, km, aO, d1, d2, kn, ko, kp, d3, E, d4, kq, cx, kr int32
	var aP, d5, d6, ks, kt, ku, d7, ap, kv, kw, bz, cy, d8, d9, ea, eb int32
	var ec, ed, aQ, ee, kx, ky, u, bA, ef, eg, eh, ei, ej, ek, bB, cz int32
	var el, kz, kA, em, en, eo, bC, kB, ep, kC, cA, bD, bE, bF, eq, f int32
	var bG, aR, er, es, et, cB, eu, ev, ag, n, D, F, o, p, q, r int32
	var s, kD, kE, ew, kF, cC, ex, cD, ey, cE, ez, cF, eA, eB, kG, kH int32
	var kI, cG, eC, eD, bH, kJ, eE, eF, kK, kL, bI, eG, eH, eI, eJ, kM int32
	var cH, kN, aS, eK, eL, kO, kP, kQ, eM, cI, cJ, kR, kS, J, aT, kT int32
	var kU, aq, aU, eN, eO, cK, cL, eP, eQ, ah, aV, bJ, bK, kV, kW, aW int32
	var eR, eS, cM, bL, eT, eU, ac, eV, kX, eW, cN, kY, kZ, k0, eX, eY int32
	var k1, k2, ar, eZ, e0, e1, e2, e3, e4, as, e5, e6, e7, e8, e9, ai int32
	var k3, bM, aj, at, bN, fa, fb, fc, bO, fd, fe, ff, bP, fg, fh, fi int32
	var K, cO, k4, fj, fk, fl, cP, fm, aX, fn, cQ, fo, au, av, cR, k5 int32
	var aw, k6, cS, k7, fp, k8, cT, k9, la, lb, lc, ld, le, lf, lg, aY int32
	var lh, fq, fr, li, lj, lk, fs, ll, ft, L, lm, fu, ln, lo, fv, fw int32
	var fx, bQ, fy, fz, fA, fB, fC, fD, ax, bR, bS, lp, lq, bT, fE, fF int32
	var fG, fH, fI, fJ, fK, fL, fM, ay, az, cU, e, aZ, fN, fO, fP, lr int32
	var ls, fQ, fR, cV, fS, lt, cW, cX, fT, lu, cY, cZ, fU, lv, c0, c1 int32
	var fV, lw, fW, c2, fX, fY, a0, lx, ly, lz, lA, c3, fZ, f0, f1, lB int32
	var lC, lD, bU, f2, bV, f3, c4, f4, c5, f5, c6, f6, k, f7, lE, lF int32
	var aA, a1, f8, lG, ad, lH, f9, lI, ga, lJ, gb, lK, lL, gc, gd, v int32
	var w, ge, gf, gg, gh, ak, gi, gj, gk, aB, gl, gm, gn, al, gp, gq int32
	var lM, gr, lN, gs, gt, N, lO, c7, am, lP, gu, c8, gv, c9, gw, lQ int32
	var gx, gy, gz, lR, da, lS, a2, gA, gB, lT, lU, lV, lW, db, lX, ae int32
	var lY, lZ, bW, bX, gC, gD, gE, gF, gG, gH, gI, gJ, d, bY, gK, gL int32
	var dc, gM, gN, l4, l5, gO, l6, gP, l7, gQ, l8, dd, l9, a3, de, gR int32
	var gS, ma, mb, mc, bZ, md, a4, b0, gT, gU, me, mf, a5, gV, gW, gX int32
	var gY, gZ, g0, g1, mg, mh, a6, g2, g3, g4, g5, g6, mi, mj, a7, g7 int32
	var g8, g9, ha, mk, aC, ml, df, mm, hb, mn, dg, mo, mp, mq, mr, ms int32
	var mt, mu, mv, a8, mw, hc, hd, mx, my, mz, he, mA, hf, G, hg, hh int32
	var hi, hj, hk, hl, b1, mB, b2, b3, hm, hn, ho, hp, hq, hr, dh, a9 int32
	var ba, b4, hs, ht, l, b5, af, di, hu, aD, hv, aE, hw, O, g, hx int32
	var mC, dj, mD, bb, hy, hz, mE, mF, mG, hA, h, mH, mI, mJ, mK, hB int32
	var mL, hC, dk, hD, dl, dm, hE, hF, dn, hG, mM, bc, hH, do, dp, hI int32
	var mN, hJ, dq, aF, mO, mP, mQ, b6, dr, hK, ds, hL, mR, hM, dt, hN int32
	var mS, hO, bd, du, mT, b7, hP, hQ, mU, mV, b8, hR, hS, hT, hU, hV int32
	var hW, dv, hX, x, hY, hZ, h0, mW, aG, mX, dw, mY, h1, mZ, dx, m0 int32
	var m1, m2, m3, m4, m5, m6, m7, be, m8, h2, h3, m9, na, nb, h4, nc int32
	var h5, P, h6, h7, h8, b9, h9, nd, ne, nf, ia, ib, ng, nh, ca, ic int32
	var id, ie, ig, ih, ii, cb, ij, ik, il, cc, im, in, io, cd, ip, iq int32
	var ir, ce, ni, is, cf, cg, it, iu, iv, iw, ix, iy, ch, bf, iz, Q int32
	var dy, nj, iA, iB, dz, iC, bg, iD, dA, iE, iF, bh, bi, iG, iH, iI int32
	var ci, iJ, iK, iL, iM, iN, iO, aH, cj, ck, nk, nl, cl, iP, iQ, iR int32
	var iS, iT, iU, dB, cm, iV, cn, nm, co, cp, iW, iX, iY, iZ, i0, i1 int32
	var i2, i3, bj, aI, bk, i4, i5, i6, nn, no, np, nq, nr, dC, dD, dE int32
	var dF, i7, i8, i9, ja, jb, jc, jd, je, jf, dG, dH, dI, jg, jh, ji int32
	var jj, jk, jl, an, jm, jn, jo, jp, ns, jq, jr, nt, nu, nv, aJ, aK int32
	var dJ, js, jt, ju, jv, jw, H, R, S, T, U, V, y, z, A, B int32
	var W, X, Y, Z, aa, ab, cq, jx, jy, jz, jA, jB, jC, jD, jE, cr int32
	var jF, jG, cs, jH, jI, jJ, jK, jL, bl, bm, bn, bo, jM, bp, bq, br int32
	var bs, bt, bu, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6 int32
	_, _, _, _, _, _, _, _, _ = ke, kh, lq, lA, lD, mV, nl, nr, nv
	I = 0
	j7 = m.G0
	b = j7 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j8 = m.G21
	if dK == j8 {
		goto bM
	}
	j9 = m.G20
	if dK != j9 {
		goto bN
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dL != 2 {
		aL = dL
		goto aL
	}
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(dM)))
	dN = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < dN {
		dO = dM
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = dN + 1
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dO = ka
bO:
	bw = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	dP = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < dP {
		i = bv
		j = bw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bw))) = dP + 1
	i = bv
	j = bw
b:
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cv
	c = m.Env.PyList_New(m, cv)
	a = m.M
	if c != 0 {
		goto bP
	}
	C = 0
	R = C
	S = C
	T = i
	U = j
	V = 858
	y = cv
	z = C
	A = C
	B = C
	W = C
	X = C
	Y = C
	Z = C
	aa = C
	ab = C
a:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cq == 0 {
		goto t
	}
	jx = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jx {
		goto t
	}
	jy = jx + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = jy
	if jy != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
t:
	if y == 0 {
		goto u
	}
	jz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < jz {
		goto u
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = jA
	if jA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	if z == 0 {
		goto v
	}
	jB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < jB {
		goto v
	}
	jC = jB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = jC
	if jC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if A == 0 {
		goto w
	}
	jD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < jD {
		goto w
	}
	jE = jD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = jE
	if jE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cr == 0 {
		goto x
	}
	jF = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < jF {
		goto x
	}
	jG = jF + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = jG
	if jG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
x:
	cs = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cs == 0 {
		goto y
	}
	jH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < jH {
		goto y
	}
	jI = jH + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jI
	if jI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
y:
	if B == 0 {
		goto z
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < jJ {
		goto z
	}
	jK = jJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = jK
	if jK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
z:
	jL = m.G1
	Fn3895(m, jL+33232, V, jL+820)
	a = m.M
	bl = R
	bm = S
	bn = T
	bo = U
	jM = 0
	bp = W
	bq = X
	br = Y
	bs = Z
	bt = aa
	bu = ab
bQ:
	if bn == 0 {
		goto A
	}
	jN = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < jN {
		goto A
	}
	jO = jN + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = jO
	if jO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
A:
	if bo == 0 {
		goto B
	}
	jP = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < jP {
		goto B
	}
	jQ = jP + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = jQ
	if jQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
B:
	if bp == 0 {
		goto C
	}
	jR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < jR {
		goto C
	}
	jS = jR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = jS
	if jS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
C:
	if bm == 0 {
		goto D
	}
	jT = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < jT {
		goto D
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = jU
	if jU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
D:
	if bu == 0 {
		goto E
	}
	jV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < jV {
		goto E
	}
	jW = jV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = jW
	if jW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
E:
	if bt == 0 {
		goto F
	}
	jX = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < jX {
		goto F
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = jY
	if jY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
F:
	if bs == 0 {
		goto G
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < jZ {
		goto G
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = j0
	if j0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
G:
	if br == 0 {
		goto H
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < j1 {
		goto H
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = j2
	if j2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
H:
	if bq == 0 {
		goto I
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < j3 {
		goto I
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = j4
	if j4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
I:
	if bl == 0 {
		goto J
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < j5 {
		goto J
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = j6
	if j6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
J:
	m.G0 = b + 160
	return jM
aM:
	H = 0
	R = H
	S = H
	T = H
	U = H
	V = js
	y = jt
	z = ju
	A = jv
	B = jw
	W = H
	X = H
	Y = H
	Z = H
	aa = H
	ab = H
	goto a
c:
	dJ = 0
	js = aJ
	jt = aK
	ju = dJ
	jv = dJ
	jw = dJ
	goto aM
aN:
	jn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < jn {
		goto aO
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = jo
	if jo != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
aO:
	jp = 0
	ns = Fn3998(m)
	a = m.M
	if ns != 0 {
		aJ = by
		aK = jp
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = jm
	jq = m.G1
	if ao != 0 {
		goto bR
	}
	jr = 18628
bS:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = jq + jr
	nt = m.G38
	nu = *(*int32)(unsafe.Add(a, uint32(nt)))
	nv = m.Env.PyErr_Format(m, nu, jq+37992, b+80)
	a = m.M
	aJ = by
	aK = jp
	goto c
bN:
	by = 857
	t = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if t != 0 {
		goto bT
	}
	aJ = by
	aK = 0
	goto c
bU:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aM
	dU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < dU {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = dU + 1
bV:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < dV {
		i = aM
		j = bx
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = dV + 1
	i = aM
	j = bx
	goto b
aL:
	if aL < 3 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 2
	kb = m.G1
	kc = m.G38
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = m.Env.PyErr_Format(m, kd, kb+88972, b+48)
	a = m.M
	aJ = 857
	aK = 0
	goto c
bM:
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dQ == 2 {
		goto bU
	}
	aL = dQ
	goto aL
bW:
	ct = 0
	dR = 857
	if aL < ct {
		aJ = dR
		aK = ct
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	dS = m.G1
	if aL == 1 {
		goto bX
	}
	dT = 18628
bY:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dS + dT
	kf = m.G38
	kg = *(*int32)(unsafe.Add(a, uint32(kf)))
	kh = m.Env.PyErr_Format(m, kg, dS+37992, b+64)
	a = m.M
	aJ = dR
	aK = ct
	goto c
bX:
	dT = 89434
	goto bY
bT:
	ki = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(ki)+112))
	ao = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ao
	if ao == 0 {
		jm = 0
		goto aN
	}
	aN = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	if aN == 0 {
		jm = 1
		goto aN
	}
	dW = 0
	kj = m.T0[cu].(func(*base.Module, int32) int32)(m, t)
	a = m.M
	kk = Fn3997(m, kj, 2)
	a = m.M
	if !(dW <= kk) {
		js = by
		jt = aN
		ju = t
		jv = dW
		jw = 0
		goto aM
	}
	dX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < dX {
		i = ao
		j = aN
		goto b
	}
	dY = dX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = dY
	if dY != 0 {
		i = ao
		j = aN
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = ao
	j = aN
	goto b
bP:
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dZ
	d0 = m.G1
	kl = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[10])))
	cw = *(*int32)(unsafe.Add(a, uint32(d0)+uint32(_consts[11])))
	km = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	aO = m.Env.X_PyDict_GetItem_KnownHash(m, kl, cw, km)
	a = m.M
	if aO == dZ {
		goto bZ
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < d1 {
		E = aO
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = d1 + 1
	E = aO
aP:
	d4 = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[10])))
	cx = *(*int32)(unsafe.Add(a, uint32(d4)+uint32(_consts[12])))
	kr = *(*int32)(unsafe.Add(a, uint32(cx)+12))
	aP = m.Env.X_PyDict_GetItem_KnownHash(m, kq, cx, kr)
	a = m.M
	if aP == 0 {
		goto b0
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < d5 {
		ap = aP
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = d5 + 1
	ap = aP
aQ:
	kv = *(*int32)(unsafe.Add(a, uint32(E)+4))
	kw = m.G28
	if kv == kw {
		goto b1
	}
	ec = 0
	ed = b + 96 | 4
	aQ = E
	ee = -2147483644
b2:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ec
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ap
	kx = m.G1
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ky
	u = Fn3901(m, aQ, ed, ee)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bA == 0 {
		goto K
	}
	ef = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ef {
		goto K
	}
	eg = ef + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = eg
	if eg != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eh = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < eh {
		goto aR
	}
	ei = eh + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ei
	if ei != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
aR:
	ej = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < ej {
		goto aS
	}
	ek = ej + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = ek
	if ek != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aS:
	bB = 859
	cz = 0
	if u != 0 {
		goto b3
	}
	dG = bB
	dH = 0
	dI = cz
aT:
	jg = 0
	jh = dG
	ji = dH
	jj = jg
	jk = dI
	jl = jg
b4:
	an = 0
	R = an
	S = an
	T = i
	U = j
	V = jh
	y = ji
	z = jj
	A = jk
	B = jl
	W = c
	X = an
	Y = an
	Z = an
	aa = an
	ab = an
	goto a
aU:
	jf = 0
	dG = 859
	dH = jf
	dI = jf
	goto aT
bZ:
	d2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d2 == 0 {
		goto b5
	}
	kn = m.G15
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	kp = m.Env.PyErr_GivenExceptionMatches(m, d2, ko)
	a = m.M
	if kp == 0 {
		goto aU
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b5:
	d3 = Fn3919(m, cw)
	a = m.M
	if d3 == 0 {
		goto aU
	}
	E = d3
	goto aP
aV:
	jh = jb
	ji = jc
	jj = jd
	jk = je
	jl = 0
	goto b4
aW:
	ja = 0
	jb = 859
	jc = ja
	jd = E
	je = ja
	goto aV
b0:
	d6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d6 == 0 {
		goto b6
	}
	ks = m.G15
	kt = *(*int32)(unsafe.Add(a, uint32(ks)))
	ku = m.Env.PyErr_GivenExceptionMatches(m, d6, kt)
	a = m.M
	if ku == 0 {
		goto aW
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b6:
	d7 = Fn3919(m, cx)
	a = m.M
	if d7 == 0 {
		goto aW
	}
	ap = d7
	goto aQ
b1:
	bz = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	cy = *(*int32)(unsafe.Add(a, uint32(E)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < d8 {
		goto b7
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = d8 + 1
b7:
	d9 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < d9 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(cy))) = d9 + 1
b8:
	ea = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ea {
		goto aX
	}
	eb = ea + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = eb
	if eb != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	ec = bz
	ed = b + 96
	aQ = cy
	ee = 5
	goto b2
b3:
	el = *(*int32)(unsafe.Add(a, uint32(u)+4))
	kz = m.G20
	if el == kz {
		goto b9
	}
	kA = m.G21
	if el != kA {
		goto ca
	}
b9:
	em = *(*int32)(unsafe.Add(a, uint32(u)))
	if em <= 1073741823 {
		goto cb
	}
	f = u
	bG = 0
	aR = 0
L:
	er = m.G5
	es = m.G12
	et = m.G11
	cB = base.B2i32(l3 == et)
	eu = cB | (base.B2i32(l3 == es) | base.B2i32(l3 == er))
	ev = base.B2i32(l2 == et)
	ag = 0
	n = ag
	D = ag
	F = bG
	o = ag
	p = ag
	q = ag
	r = ag
	s = ag
n:
	if aR != 0 {
		goto cc
	}
	kD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	kE = m.G20
	ew = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if kD != kE {
		goto cd
	}
	if ew <= F {
		goto o
	}
	kF = *(*int32)(unsafe.Add(a, uint32(f)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(kF+F<<2)))
	ex = *(*int32)(unsafe.Add(a, uint32(cC)))
	if ex < 1073741824 {
		cE = cC
		ez = ex
		goto aY
	}
	cF = cC
aZ:
	e = cF
	aZ = F + 1
ce:
	if D == 0 {
		goto M
	}
	fN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fN {
		goto M
	}
	fO = fN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fO
	if fO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
M:
	fP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	lr = m.G21
	if fP == lr {
		goto cf
	}
	ls = m.G20
	if fP != ls {
		goto cg
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fQ != 5 {
		a0 = fQ
		goto a0
	}
	fR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(fR)))
	fS = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < fS {
		cW = fR
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = fS + 1
	lt = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cW = lt
ch:
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < fT {
		cY = cW
		goto ci
	}
	*(*int32)(unsafe.Add(a, uint32(cX))) = fT + 1
	lu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cY = lu
ci:
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < fU {
		c0 = cY
		goto cj
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = fU + 1
	lv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c0 = lv
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	fV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < fV {
		fW = c0
		goto ck
	}
	*(*int32)(unsafe.Add(a, uint32(c1))) = fV + 1
	lw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	fW = lw
ck:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(fW)+16))
	fX = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < fX {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(c2))) = fX + 1
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c2
	v = cV
	w = cX
e:
	if s == 0 {
		goto N
	}
	ge = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ge {
		goto N
	}
	gf = ge + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = gf
	if gf != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
N:
	if r == 0 {
		goto O
	}
	gg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gg {
		goto O
	}
	gh = gg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gh
	if gh != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
O:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if q == 0 {
		goto P
	}
	gi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < gi {
		goto P
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = gj
	if gj != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gk
	aB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if p == gk {
		goto Q
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < gl {
		goto Q
	}
	gm = gl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = gm
	if gm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Q:
	gn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gn
	al = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if o == gn {
		goto R
	}
	gp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < gp {
		goto R
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = gq
	if gq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	lM = m.G5
	gr = *(*int32)(unsafe.Add(a, uint32(lM)))
	if 1073741823 < gr {
		goto cm
	}
	lN = m.G5
	*(*int32)(unsafe.Add(a, uint32(lN))) = gr + 1
cm:
	if n == 0 {
		goto S
	}
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gs {
		goto S
	}
	gt = gs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gt
	if gt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	lO = *(*int32)(unsafe.Add(a, uint32(N)+92))
	c7 = lO
cn:
	am = *(*int32)(unsafe.Add(a, uint32(c7)))
	if am == 0 {
		goto co
	}
	lP = m.G5
	if am != lP {
		goto cp
	}
co:
	gu = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	if gu != 0 {
		c7 = gu
		goto cn
	}
	c8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c8
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = c8
	gx = c8
cq:
	gy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = gy
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = gx
	gz = m.G1
	lR = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[10])))
	da = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[14])))
	lS = *(*int32)(unsafe.Add(a, uint32(da)+12))
	a2 = m.Env.X_PyDict_GetItem_KnownHash(m, lR, da, lS)
	a = m.M
	if a2 == gy {
		goto cr
	}
	gA = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gA {
		goto cs
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = gA + 1
cs:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = a2
	ae = a2
ct:
	lY = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	lZ = m.G28
	if lY == lZ {
		goto cu
	}
	gG = ae
	gH = 0
	gI = -2147483645
	gJ = b + 96 | 4
cv:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = gH
	d = Fn3901(m, gG, gJ, gI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d
	bY = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bY == 0 {
		goto T
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < gK {
		goto T
	}
	gL = gK + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = gL
	if gL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = 0
	dc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gM = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < gM {
		goto a1
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = gN
	if gN != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
a1:
	l4 = m.G5
	if d == 0 {
		dh = l4
		goto U
	}
	l5 = m.G5
	gO = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < gO {
		goto a2
	}
	l6 = m.G5
	gP = gO + -1
	*(*int32)(unsafe.Add(a, uint32(l6))) = gP
	if gP != 0 {
		goto a2
	}
	l7 = m.G5
	m.Env.X_Py_Dealloc(m, l7)
	a = m.M
a2:
	gQ = m.G1
	l8 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[10])))
	dd = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[15])))
	l9 = *(*int32)(unsafe.Add(a, uint32(dd)+12))
	a3 = m.Env.X_PyDict_GetItem_KnownHash(m, l8, dd, l9)
	a = m.M
	if a3 == 0 {
		goto cw
	}
	de = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < de {
		a4 = a3
		b0 = de
		goto a3
	}
	gR = de + 1
	*(*int32)(unsafe.Add(a, uint32(a3))) = gR
	a4 = a3
	b0 = gR
a3:
	if 1073741823 < b0 {
		goto a4
	}
	gT = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = gT
	if gT != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	if l1 == a4 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	gU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gU {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = gU + 1
cx:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l1
	me = m.G1
	mf = *(*int32)(unsafe.Add(a, uint32(me)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a5 = m.Env.PyObject_VectorcallMethod(m, mf, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a5
	gV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < gV {
		goto a6
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = gW
	if gW != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a5 != 0 {
		goto cy
	}
	a9 = d
	ba = 865
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if b4 == 0 {
		goto V
	}
	hs = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hs {
		goto V
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = ht
	if ht != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
V:
	l = a9
	b5 = ba
a7:
	af = *(*int32)(unsafe.Add(a, uint32(N)+88))
	di = 0
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = di
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = af
	if af != 0 {
		goto cz
	}
	hu = 0
	O = hu
	g = hu
W:
	hx = m.G1
	mC = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[10])))
	dj = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[17])))
	mD = *(*int32)(unsafe.Add(a, uint32(dj)+12))
	bb = m.Env.X_PyDict_GetItem_KnownHash(m, mC, dj, mD)
	a = m.M
	if bb == 0 {
		goto cA
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hy {
		h = bb
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = hy + 1
	h = bb
a8:
	if g == h {
		b7 = 1
		goto X
	}
	mH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+84))
	if -1 < mI {
		goto Y
	}
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if mJ&64 == 0 {
		goto Y
	}
	mK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(mK)+84))
	if -1 < hB {
		goto a9
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if mL&64 == 0 {
		goto a9
	}
	hC = 1
	if g == h {
		bc = hC
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dk == 0 {
		goto cB
	}
	hD = *(*int32)(unsafe.Add(a, uint32(dk)+8))
	if 1 <= hD {
		goto cC
	}
	hH = 0
cD:
	b7 = hH
X:
	hP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < hP {
		goto ba
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = hQ
	if hQ != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ba:
	if af == 0 {
		goto bb
	}
	mU = *(*int32)(unsafe.Add(a, uint32(af)+20))
	if mU == O {
		goto bb
	}
	mV = m.Env.PyException_SetTraceback(m, af, O)
	a = m.M
bb:
	b8 = *(*int32)(unsafe.Add(a, uint32(N)+88))
	*(*int32)(unsafe.Add(a, uint32(N)+88)) = af
	if b8 == 0 {
		goto Z
	}
	hR = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < hR {
		goto Z
	}
	hS = hR + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = hS
	if hS != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
Z:
	if g == 0 {
		goto aa
	}
	hT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hT {
		goto aa
	}
	hU = hT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hU
	if hU != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
aa:
	if O == 0 {
		goto ab
	}
	hV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < hV {
		goto ab
	}
	hW = hV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = hW
	if hW != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
ab:
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = dv
	if b7 != 0 {
		goto cE
	}
	cm = b5
ac:
	iV = *(*int32)(unsafe.Add(a, uint32(N)+92))
	cn = *(*int32)(unsafe.Add(a, uint32(iV)))
	nm = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(iV))) = nm
	co = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cn == 0 {
		goto ad
	}
	iW = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < iW {
		goto ad
	}
	iX = iW + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = iX
	if iX != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
ad:
	if cp == 0 {
		goto ae
	}
	iY = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < iY {
		goto ae
	}
	iZ = iY + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = iZ
	if iZ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
ae:
	i0 = 0
	if co == i0 {
		goto af
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < i1 {
		goto af
	}
	i2 = i1 + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = i2
	if i2 != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
af:
	i3 = 0
	R = l
	S = e
	T = i
	U = j
	V = cm
	y = i0
	z = f
	A = i3
	B = i3
	W = c
	X = al
	Y = aB
	Z = ak
	aa = w
	ab = v
	goto a
bc:
	if 1073741823 < cA {
		f = bD
		bG = bE
		aR = bF
		goto L
	}
	eq = cA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = eq
	if eq != 0 {
		f = bD
		bG = bE
		aR = bF
		goto L
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = bD
	bG = bE
	aR = bF
	goto L
ca:
	bC = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if bC == 0 {
		dG = bB
		dH = u
		dI = cz
		goto aT
	}
	kB = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(kB)+112))
	if ep == 0 {
		jb = bB
		jc = u
		jd = bC
		je = cz
		goto aV
	}
	kC = *(*int32)(unsafe.Add(a, uint32(u)))
	cA = kC
	bD = bC
	bE = -1
	bF = ep
	goto bc
cb:
	en = em + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = en
	eo = 0
	cA = en
	bD = u
	bE = eo
	bF = eo
	goto bc
bd:
	R = n
	S = e
	T = i
	U = j
	V = i7
	y = i8
	z = f
	A = i9
	B = 0
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
ag:
	i7 = dE
	i8 = dF
	i9 = 0
	goto bd
ah:
	R = n
	S = e
	T = i
	U = j
	V = 860
	y = a1
	z = f
	A = dD
	B = dC
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
g:
	i4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < i4 {
		goto be
	}
	i5 = i4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = i5
	if i5 != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
be:
	i6 = 0
	nn = Fn3998(m)
	a = m.M
	if nn != 0 {
		dC = i6
		dD = aI
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bj
	no = m.G1
	np = m.G38
	nq = *(*int32)(unsafe.Add(a, uint32(np)))
	nr = m.Env.PyErr_Format(m, nq, no+37992, b+32)
	a = m.M
	dC = i6
	dD = aI
	goto ah
cF:
	bf = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	iz = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(iz)))
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(iz))) = dy
	if Q == dy {
		goto cG
	}
	nj = m.G5
	if Q != nj {
		goto cH
	}
cG:
	if Q == 0 {
		goto ai
	}
	iA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < iA {
		goto ai
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = iB
	if iB != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
ai:
	iE = 0
	iF = dy
	bh = iE
	bi = iE
cI:
	Fn3896(m, bf, b+132, b+128, b+124)
	a = m.M
	iG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < iG {
		goto bf
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = iH
	if iH != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bf:
	iI = *(*int32)(unsafe.Add(a, uint32(bf)+92))
	ci = *(*int32)(unsafe.Add(a, uint32(iI)))
	*(*int32)(unsafe.Add(a, uint32(iI))) = iF
	if ci == 0 {
		goto aj
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < iJ {
		goto aj
	}
	iK = iJ + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = iK
	if iK != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
aj:
	if bi == 0 {
		goto ak
	}
	iL = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < iL {
		goto ak
	}
	iM = iL + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = iM
	if iM != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
ak:
	if bh == 0 {
		goto al
	}
	iN = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < iN {
		goto al
	}
	iO = iN + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = iO
	if iO != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
al:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ck = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ck == 0 {
		goto bg
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ck)+20))
	if nk == aH {
		goto bg
	}
	nl = m.Env.PyException_SetTraceback(m, ck, aH)
	a = m.M
bg:
	cl = *(*int32)(unsafe.Add(a, uint32(bf)+88))
	*(*int32)(unsafe.Add(a, uint32(bf)+88)) = ck
	if cl == 0 {
		goto am
	}
	iP = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < iP {
		goto am
	}
	iQ = iP + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = iQ
	if iQ != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
am:
	if cj == 0 {
		goto an
	}
	iR = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < iR {
		goto an
	}
	iS = iR + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = iS
	if iS != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
an:
	if aH == 0 {
		goto ao
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < iT {
		goto ao
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = iU
	if iU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
ao:
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dB
	cm = ch
	goto ac
o:
	eC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < eC {
		goto bh
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = eD
	if eD != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bh:
	bH = 0
	kJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	switch kJ + 1 {
	case 0:
		R = n
		S = D
		T = i
		U = j
		V = 880
		y = bH
		z = bH
		A = bH
		B = bH
		W = c
		X = o
		Y = p
		Z = q
		aa = r
		ab = s
		goto a
	case 1:
		goto cJ
	default:
	}
	if eu != 0 {
		eF = cB
		goto bi
	}
	eE = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if 0 <= eE {
		eF = eE
		goto bi
	}
	ai = 882
d:
	k3 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bM = ai
	aj = k3
ap:
	at = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	if aj == bN {
		goto aq
	}
	fa = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < fa {
		goto aq
	}
	fb = fa + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = fb
	if fb != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aq:
	fc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fc
	bO = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bO == fc {
		goto ar
	}
	fd = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < fd {
		goto ar
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = fe
	if fe != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
ar:
	ff = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ff
	bP = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bP == ff {
		goto as
	}
	fg = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < fg {
		goto as
	}
	fh = fg + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = fh
	if fh != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
as:
	fi = *(*int32)(unsafe.Add(a, uint32(at)+92))
	K = *(*int32)(unsafe.Add(a, uint32(fi)))
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(fi))) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cO
	if K == cO {
		goto cK
	}
	k4 = m.G5
	if K != k4 {
		goto cL
	}
cK:
	fj = 0
	if K == fj {
		goto at
	}
	fk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < fk {
		goto at
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = fl
	if fl != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
at:
	fo = 0
	au = fo
	av = fo
	cR = fj
cM:
	Fn3896(m, at, b+136, b+140, b+144)
	a = m.M
	k5 = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[18])))
	if aw == 0 {
		goto bj
	}
	k6 = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(k6)+uint32(_consts[19])))
	if cS == 4 {
		goto cN
	}
	switch cS + -128 {
	case 0:
		goto cO
	case 1:
		goto bj
	case 2:
		goto cP
	default:
	}
	switch cS + -1 {
	case 0:
		goto cQ
	default:
	case 2:
		goto cR
	}
bj:
	lg = m.G0
	aY = lg - 16
	m.G0 = aY
	lh = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[20])))
	if fq != 0 {
		fs = fq
		goto cS
	}
	fr = 0
	li = Fn4067(m)
	a = m.M
	if li < fr {
		ft = fr
		goto cT
	}
	lj = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(lj)+uint32(_consts[20])))
	fs = lk
cS:
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(aY)+8)) = 0
	ll = Fn3901(m, fs, aY+12, -2147483647)
	a = m.M
	ft = ll
cT:
	m.G0 = aY + 16
	L = ft
h:
	if L != 0 {
		goto cU
	}
	Fn3897(m, at, av, cR, au)
	a = m.M
	lm = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn3881(m, lm)
	a = m.M
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fu
	ln = *(*int32)(unsafe.Add(a, uint32(b)+140))
	Fn3881(m, ln)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fu
	lo = *(*int32)(unsafe.Add(a, uint32(b)+144))
	Fn3881(m, lo)
	a = m.M
	fL = 887
cV:
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fM
	ay = fL
	az = fM
i:
	cU = 0
	R = n
	S = D
	T = i
	U = j
	V = ay
	y = az
	z = cU
	A = cU
	B = cU
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
cc:
	eA = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if eA != 0 {
		e = eA
		aZ = F
		goto ce
	}
	eB = m.Env.PyErr_Occurred(m)
	a = m.M
	if eB == 0 {
		goto o
	}
	kG = m.G37
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = Fn3971(m, eB, kH)
	a = m.M
	if kI != 0 {
		goto cW
	}
	cG = 0
	R = n
	S = D
	T = i
	U = j
	V = bB
	y = cG
	z = f
	A = cG
	B = cG
	W = c
	X = o
	Y = p
	Z = q
	aa = r
	ab = s
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(cE))) = ez + 1
	cF = cE
	goto aZ
cd:
	if ew <= F {
		goto o
	}
	cD = *(*int32)(unsafe.Add(a, uint32(f+16+F<<2)))
	ey = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < ey {
		cF = cD
		goto aZ
	}
	cE = cD
	ez = ey
	goto aY
cW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
bk:
	m.Env.X_Py_Dealloc(m, e9)
	a = m.M
	ai = e8
	goto d
au:
	Fn3994(m, as, 0)
	a = m.M
	e5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if e5 <= 1073741823 {
		goto cX
	}
	ai = 883
	goto d
bl:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	eV = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kX
	eW = b + 100
	cN = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	kY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[22])))
	if cN != kY {
		goto cY
	}
	eX = 24
cZ:
	eY = *(*int32)(unsafe.Add(a, uint32(ac+eX)))
	if eY == 0 {
		goto bm
	}
	k1 = m.T0[eY].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, eW, -2147483646, 0)
	a = m.M
	ar = k1
c0:
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < e0 {
		goto bn
	}
	e1 = e0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = e1
	if e1 != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if ar != 0 {
		goto c1
	}
	bM = 884
	aj = eZ
	goto ap
cJ:
	cJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cJ
	kR = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(kR)+uint32(_consts[17])))
	J = Fn3898(m, kS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	aT = 889
	if J == cJ {
		ay = aT
		az = cJ
		goto i
	}
	kT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	kU = m.G28
	if kT == kU {
		goto c2
	}
	ah = J
	aV = 0
	bJ = b + 100
	bK = -2147483647
av:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	kV = m.G1
	kW = *(*int32)(unsafe.Add(a, uint32(kV)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = kW
	aW = Fn3901(m, ah, bJ, bK)
	a = m.M
	Fn3881(m, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	eR = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eR {
		goto bo
	}
	eS = eR + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = eS
	if eS != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
bo:
	cM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = cM
	if aW == cM {
		ay = aT
		az = cM
		goto i
	}
	bL = 0
	Fn3994(m, aW, bL)
	a = m.M
	eT = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < eT {
		ay = aT
		az = bL
		goto i
	}
	eU = eT + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = eU
	if eU != 0 {
		ay = aT
		az = bL
		goto i
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	ay = aT
	az = bL
	goto i
bi:
	if eF != 0 {
		goto c3
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if kK == 0 {
		goto c4
	}
	kL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(kL)))
	eG = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < eG {
		as = bI
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = eG + 1
	as = bI
	goto au
c3:
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = eI
	eJ = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[10])))
	cH = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[24])))
	kN = *(*int32)(unsafe.Add(a, uint32(cH)+12))
	aS = m.Env.X_PyDict_GetItem_KnownHash(m, kM, cH, kN)
	a = m.M
	if aS == eI {
		goto c5
	}
	eK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < eK {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = eK + 1
c6:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aS
	ac = aS
	goto bl
c4:
	eH = Fn4065(m, c)
	a = m.M
	if eH != 0 {
		as = eH
		goto au
	}
	ai = 883
	goto d
c5:
	eL = m.Env.PyErr_Occurred(m)
	a = m.M
	if eL == 0 {
		goto bp
	}
	kO = m.G15
	kP = *(*int32)(unsafe.Add(a, uint32(kO)))
	kQ = m.Env.PyErr_GivenExceptionMatches(m, eL, kP)
	a = m.M
	if kQ != 0 {
		goto c7
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = eM
	bM = 884
	aj = eM
	goto ap
bp:
	cI = Fn3919(m, cH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = cI
	if cI != 0 {
		ac = cI
		goto bl
	}
	bM = 884
	aj = 0
	goto ap
c7:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bp
c2:
	aq = *(*int32)(unsafe.Add(a, uint32(J)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(J)+12))
	eN = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < eN {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = eN + 1
c8:
	eO = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < eO {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = eO + 1
c9:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aq
	cK = 2
	cL = b + 96
	eP = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eP {
		ah = aq
		aV = aU
		bJ = cL
		bK = cK
		goto av
	}
	eQ = eP + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eQ
	if eQ != 0 {
		ah = aq
		aV = aU
		bJ = cL
		bK = cK
		goto av
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	ah = aq
	aV = aU
	bJ = cL
	bK = cK
	goto av
bm:
	k2 = m.Env.PyObject_VectorcallDict(m, ac, eW, int32(-2147483646), int32(0))
	a = m.M
	ar = k2
	goto c0
cY:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+85)))
	if kZ&8 == 0 {
		goto bm
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(cN)+28))
	eX = k0
	goto cZ
c1:
	Fn3994(m, ar, 0)
	a = m.M
	e2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if !(e2 <= 1073741823) {
		ai = 884
		goto d
	}
	e3 = e2 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = e3
	e4 = 884
	if e3 != 0 {
		ai = e4
		goto d
	}
	e8 = e4
	e9 = ar
	goto bk
cX:
	e6 = e5 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = e6
	e7 = 883
	if e6 != 0 {
		ai = e7
		goto d
	}
	e8 = e7
	e9 = as
	goto bk
cL:
	cP = *(*int32)(unsafe.Add(a, uint32(K)+4))
	fm = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fm {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fm + 1
da:
	aX = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if aX != 0 {
		goto db
	}
	cQ = 0
bq:
	au = cQ
	av = cP
	cR = K
	goto cM
db:
	fn = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fn {
		cQ = aX
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = fn + 1
	cQ = aX
	goto bq
cQ:
	ld = m.G1
	le = *(*int32)(unsafe.Add(a, uint32(ld)+uint32(_consts[25])))
	lf = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, le)
	a = m.M
	L = lf
	goto h
cR:
	la = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[25])))
	lc = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, lb, 0)
	a = m.M
	L = lc
	goto h
cP:
	cT = 0
	k9 = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, cT, cT, cT)
	a = m.M
	L = k9
	goto h
cO:
	fp = 0
	k8 = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, fp, fp)
	a = m.M
	L = k8
	goto h
cN:
	k7 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	L = k7
	goto h
cU:
	fv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fv {
		goto br
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fw
	if fw != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
br:
	fx = *(*int32)(unsafe.Add(a, uint32(at)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(fx)))
	*(*int32)(unsafe.Add(a, uint32(fx))) = cR
	if bQ == 0 {
		goto aw
	}
	fy = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < fy {
		goto aw
	}
	fz = fy + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = fz
	if fz != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
aw:
	if av == 0 {
		goto ax
	}
	fA = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fA {
		goto ax
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	if fB != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
ax:
	if au == 0 {
		goto ay
	}
	fC = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fC {
		goto ay
	}
	fD = fC + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fD
	if fD != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ay:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+144))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bS == 0 {
		goto bs
	}
	lp = *(*int32)(unsafe.Add(a, uint32(bS)+20))
	if lp == ax {
		goto bs
	}
	lq = m.Env.PyException_SetTraceback(m, bS, ax)
	a = m.M
bs:
	bT = *(*int32)(unsafe.Add(a, uint32(at)+88))
	*(*int32)(unsafe.Add(a, uint32(at)+88)) = bS
	if bT == 0 {
		goto az
	}
	fE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < fE {
		goto az
	}
	fF = fE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = fF
	if fF != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
az:
	if bR == 0 {
		goto aA
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < fG {
		goto aA
	}
	fH = fG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = fH
	if fH != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
aA:
	if ax == 0 {
		goto aB
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < fI {
		goto aB
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = fJ
	if fJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aB:
	fK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = fK
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = fK
	fL = bM
	goto cV
cg:
	k = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if k != 0 {
		goto dc
	}
	f7 = 0
	i7 = 860
	i8 = f7
	i9 = f7
	goto bd
dd:
	bU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f2 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < f2 {
		goto de
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = f2 + 1
de:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+20))
	f3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f3 {
		goto df
	}
	*(*int32)(unsafe.Add(a, uint32(bV))) = f3 + 1
df:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = c4
	f4 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < f4 {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(c4))) = f4 + 1
dg:
	c5 = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c5
	f5 = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < f5 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(c5))) = f5 + 1
dh:
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = c6
	f6 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < f6 {
		v = bU
		w = bV
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c6))) = f6 + 1
	v = bU
	w = bV
	goto e
a0:
	if a0 < 6 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 5
	lx = m.G1
	ly = m.G38
	lz = *(*int32)(unsafe.Add(a, uint32(ly)))
	lA = m.Env.PyErr_Format(m, lz, lx+88972, b)
	a = m.M
	dE = 860
	dF = 0
	goto ag
cf:
	fY = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if fY == 5 {
		goto dd
	}
	a0 = fY
	goto a0
di:
	c3 = 0
	fZ = 860
	if a0 < c3 {
		dE = fZ
		dF = c3
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a0
	f0 = m.G1
	if a0 == 1 {
		goto dj
	}
	f1 = 18628
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f0 + f1
	lB = m.G38
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	lD = m.Env.PyErr_Format(m, lC, f0+37992, b+16)
	a = m.M
	dE = fZ
	dF = c3
	goto ag
dj:
	f1 = 89434
	goto dk
dc:
	lE = m.G1
	lF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(lF)+112))
	a1 = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if a1 == 0 {
		f8 = 0
		bj = lE + 18628
		aI = f8
		bk = f8
		goto g
	}
	lG = m.G1
	ad = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ad == 0 {
		bj = lG + 89434
		aI = 0
		bk = 1
		goto g
	}
	lH = m.G1
	f9 = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if f9 == 0 {
		bj = lH + 18628
		aI = ad
		bk = 2
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = f9
	lI = m.G1
	ga = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if ga == 0 {
		bj = lI + 18628
		aI = ad
		bk = 3
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ga
	lJ = m.G1
	gb = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if gb == 0 {
		bj = lJ + 18628
		aI = ad
		bk = 4
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = gb
	lK = m.T0[aA].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	lL = Fn3997(m, lK, 5)
	a = m.M
	if lL < 0 {
		dC = k
		dD = ad
		goto ah
	}
	gc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gc {
		v = a1
		w = ad
		goto e
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gd
	if gd != 0 {
		v = a1
		w = ad
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = a1
	w = ad
	goto e
cp:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = am
	gv = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < gv {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = gv + 1
dl:
	c9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = c9
	gw = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < gw {
		goto dm
	}
	*(*int32)(unsafe.Add(a, uint32(c9))) = gw + 1
dm:
	lQ = m.Env.PyException_GetTraceback(m, am)
	a = m.M
	gx = lQ
	goto cq
U:
	a9 = dh
	ba = 863
	goto p
cr:
	gB = m.Env.PyErr_Occurred(m)
	a = m.M
	if gB == 0 {
		goto dn
	}
	lT = m.G15
	lU = *(*int32)(unsafe.Add(a, uint32(lT)))
	lV = m.G5
	lW = m.Env.PyErr_GivenExceptionMatches(m, gB, lU)
	a = m.M
	if lW == 0 {
		dh = lV
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dn:
	db = Fn3919(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = db
	lX = m.G5
	if db == 0 {
		dh = lX
		goto U
	}
	ae = db
	goto ct
cu:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	gC = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < gC {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(bW))) = gC + 1
do:
	gD = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < gD {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(bX))) = gD + 1
dp:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bX
	gE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < gE {
		goto bt
	}
	gF = gE + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = gF
	if gF != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
bt:
	gG = bX
	gH = bW
	gI = 4
	gJ = b + 96
	goto cv
bu:
	l = d
	b5 = 864
	goto a7
cw:
	gS = m.Env.PyErr_Occurred(m)
	a = m.M
	if gS == 0 {
		goto bv
	}
	ma = m.G15
	mb = *(*int32)(unsafe.Add(a, uint32(ma)))
	mc = m.Env.PyErr_GivenExceptionMatches(m, gS, mb)
	a = m.M
	if mc != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto bu
bv:
	bZ = Fn3919(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bZ
	if bZ == 0 {
		goto bu
	}
	md = *(*int32)(unsafe.Add(a, uint32(bZ)))
	a4 = bZ
	b0 = md
	goto a3
dq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bv
a5:
	if ev|(base.B2i32(l2 == es)|base.B2i32(l2 == er)) != 0 {
		g0 = ev
		goto bw
	}
	gZ = m.Env.PyObject_IsTrue(m, l2)
	a = m.M
	if 0 <= gZ {
		g0 = gZ
		goto bw
	}
	a9 = d
	ba = 866
	goto p
cy:
	gX = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < gX {
		goto bx
	}
	gY = gX + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = gY
	if gY != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	goto a5
bw:
	if g0 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	g1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g1 {
		goto dr
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g1 + 1
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l2
	mg = m.G1
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a6 = m.Env.PyObject_VectorcallMethod(m, mh, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a6
	g2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g2 {
		goto by
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g3
	if g3 != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
by:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a6 != 0 {
		goto ds
	}
	a9 = d
	ba = 867
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	g6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g6 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g6 + 1
dt:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	mi = m.G1
	mj = *(*int32)(unsafe.Add(a, uint32(mi)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	a7 = m.Env.PyObject_VectorcallMethod(m, mj, b+96, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = a7
	g7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g7 {
		goto bz
	}
	g8 = g7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g8
	if g8 != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	if a7 != 0 {
		goto du
	}
	a9 = d
	ba = 868
	goto p
ds:
	g4 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < g4 {
		goto q
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = g5
	if g5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	goto q
du:
	g9 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < g9 {
		goto bA
	}
	ha = g9 + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = ha
	if ha != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
bA:
	mk = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[18])))
	if aC == 0 {
		goto bB
	}
	ml = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(ml)+uint32(_consts[19])))
	if df == 4 {
		goto dv
	}
	switch df + -128 {
	case 0:
		goto dw
	case 1:
		goto bB
	case 2:
		goto dx
	default:
	}
	switch df + -1 {
	case 0:
		goto dy
	default:
	case 2:
		goto dz
	}
bB:
	mv = m.G0
	a8 = mv - 16
	m.G0 = a8
	mw = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[20])))
	if hc != 0 {
		he = hc
		goto dA
	}
	hd = 0
	mx = Fn4067(m)
	a = m.M
	if mx < hd {
		hf = hd
		goto dB
	}
	my = m.G1
	mz = *(*int32)(unsafe.Add(a, uint32(my)+uint32(_consts[20])))
	he = mz
dA:
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(a8)+8)) = 0
	mA = Fn3901(m, he, a8+12, -2147483647)
	a = m.M
	hf = mA
dB:
	m.G0 = a8 + 16
	G = hf
j:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = G
	if G != 0 {
		goto dC
	}
	l = d
	b5 = 870
	goto a7
dy:
	ms = m.G1
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+uint32(_consts[25])))
	mu = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, mt)
	a = m.M
	G = mu
	goto j
dz:
	mp = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+uint32(_consts[25])))
	mr = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, mq, 0)
	a = m.M
	G = mr
	goto j
dx:
	dg = 0
	mo = m.T0[aC].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, dg, dg, dg)
	a = m.M
	G = mo
	goto j
dw:
	hb = 0
	mn = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, hb, hb)
	a = m.M
	G = mn
	goto j
dv:
	mm = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	G = mm
	goto j
dC:
	hg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < hg {
		goto bC
	}
	hh = hg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = hh
	if hh != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
bC:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = 0
	hi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < hi {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = hi + 1
dD:
	hj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < hj {
		goto bD
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = hk
	if hk != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bD:
	hl = *(*int32)(unsafe.Add(a, uint32(N)+92))
	b1 = *(*int32)(unsafe.Add(a, uint32(hl)))
	mB = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(hl))) = mB
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if b1 == 0 {
		goto aC
	}
	hm = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < hm {
		goto aC
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = hn
	if hn != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
aC:
	if b3 == 0 {
		goto aD
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ho {
		goto aD
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = hp
	if hp != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
aD:
	if b2 == 0 {
		goto aE
	}
	hq = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < hq {
		goto aE
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = hr
	if hr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
aE:
	bl = d
	bm = e
	bn = i
	bo = j
	jM = d
	bp = c
	bq = al
	br = aB
	bs = ak
	bt = w
	bu = v
	goto bQ
cz:
	aD = *(*int32)(unsafe.Add(a, uint32(af)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aD
	hv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < hv {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = hv + 1
dE:
	aE = *(*int32)(unsafe.Add(a, uint32(af)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aE
	if aE == 0 {
		O = 0
		g = aD
		goto W
	}
	hw = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < hw {
		O = aE
		g = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = hw + 1
	O = aE
	g = aD
	goto W
cA:
	hz = m.Env.PyErr_Occurred(m)
	a = m.M
	if hz == 0 {
		goto bE
	}
	mE = m.G15
	mF = *(*int32)(unsafe.Add(a, uint32(mE)))
	mG = m.Env.PyErr_GivenExceptionMatches(m, hz, mF)
	a = m.M
	if mG != 0 {
		goto dF
	}
	cm = 873
	goto ac
bE:
	hA = Fn3919(m, dj)
	a = m.M
	if hA != 0 {
		h = hA
		goto a8
	}
	cm = 873
	goto ac
dF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bE
Y:
	mT = m.Env.PyErr_GivenExceptionMatches(m, g, h)
	a = m.M
	b7 = mT
	goto X
a9:
	if hB&67108864 == 0 {
		goto Y
	}
	do = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 1 <= do {
		goto dG
	}
	du = 0
bF:
	b7 = du
	goto X
f:
	hH = bc
	goto cD
cB:
	dn = g
dH:
	if dn == 0 {
		goto dI
	}
	hG = *(*int32)(unsafe.Add(a, uint32(dn)+128))
	if hG != h {
		dn = hG
		goto dH
	}
	bc = hC
	goto f
cC:
	dl = dk + 16
	dm = hD + -1
dJ:
	hE = *(*int32)(unsafe.Add(a, uint32(dl)))
	hF = base.B2i32(hE == h)
	if hE == h {
		bc = hF
		goto f
	}
	if dm != 0 {
		dl = dl + 4
		dm = dm + -1
		goto dJ
	}
	bc = hF
	goto f
dI:
	mM = m.G18
	bc = base.B2i32(h == mM)
	goto f
dG:
	dp = h + 16
	hI = do
dK:
	mN = *(*int32)(unsafe.Add(a, uint32(dp)))
	if g == mN {
		goto dL
	}
	hJ = hI + -1
	if hJ != 0 {
		dp = dp + 4
		hI = hJ
		goto dK
	}
	dq = 0
dM:
	aF = *(*int32)(unsafe.Add(a, uint32(h+16+dq<<2)))
	mO = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	mP = *(*int32)(unsafe.Add(a, uint32(mO)+84))
	if -1 < mP {
		goto k
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+87)))
	if mQ&64 == 0 {
		goto k
	}
	b6 = 1
	if g == aF {
		bd = b6
		goto l
	}
	dr = *(*int32)(unsafe.Add(a, uint32(g)+172))
	if dr == 0 {
		goto dN
	}
	hK = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	if hK < 1 {
		goto k
	}
	ds = dr + 16
	hL = hK
dO:
	mR = *(*int32)(unsafe.Add(a, uint32(ds)))
	if mR == aF {
		bd = b6
		goto l
	}
	hM = hL + -1
	if hM == 0 {
		goto k
	}
	ds = ds + 4
	hL = hM
	goto dO
dL:
	du = 1
	goto bF
l:
	du = bd
	goto bF
dP:
	bd = 0
	goto l
k:
	hO = dq + 1
	if hO != do {
		dq = hO
		goto dM
	}
	goto dP
dN:
	dt = g
dQ:
	if dt == 0 {
		goto dR
	}
	hN = *(*int32)(unsafe.Add(a, uint32(dt)+128))
	if hN != aF {
		dt = hN
		goto dQ
	}
	bd = b6
	goto l
dR:
	mS = m.G18
	if aF == mS {
		bd = b6
		goto l
	}
	goto k
cE:
	hX = m.G1
	Fn3895(m, hX+33232, b5, hX+820)
	a = m.M
	Fn3896(m, N, b+152, b+156, b+148)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+156))
	hY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hY {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = hY + 1
dS:
	if eu != 0 {
		h0 = cB
		goto bG
	}
	hZ = m.Env.PyObject_IsTrue(m, l3)
	a = m.M
	if 0 <= hZ {
		h0 = hZ
		goto bG
	}
	ch = 874
aF:
	goto cF
bG:
	if h0 != 0 {
		goto r
	}
	mW = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(mW)+uint32(_consts[18])))
	if aG == 0 {
		goto bH
	}
	mX = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(mX)+uint32(_consts[19])))
	if dw == 4 {
		goto dT
	}
	switch dw + -128 {
	case 0:
		goto dU
	case 1:
		goto bH
	case 2:
		goto dV
	default:
	}
	switch dw + -1 {
	case 0:
		goto dW
	default:
	case 2:
		goto dX
	}
bH:
	m7 = m.G0
	be = m7 - 16
	m.G0 = be
	m8 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[20])))
	if h2 != 0 {
		h4 = h2
		goto dY
	}
	h3 = 0
	m9 = Fn4067(m)
	a = m.M
	if m9 < h3 {
		h5 = h3
		goto dZ
	}
	na = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[20])))
	h4 = nb
dY:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = 0
	nc = Fn3901(m, h4, be+12, -2147483647)
	a = m.M
	h5 = nc
dZ:
	m.G0 = be + 16
	P = h5
m:
	if P != 0 {
		goto d0
	}
	ch = 875
	goto aF
r:
	h8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if h8 <= b9 {
		goto bI
	}
	if b9 <= h8>>1 {
		goto bI
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < h9 {
		goto d1
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = h9 + 1
d1:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b9 + 1
	nd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(nd+b9<<2))) = x
d2:
	nf = m.G5
	if l == nf {
		goto s
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ia {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ia + 1
d3:
	ib = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ib
	ng = m.G1
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l
	ca = m.Env.PyObject_VectorcallMethod(m, nh, b+96, int32(-2147483647), ib)
	a = m.M
	ic = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ic {
		goto bJ
	}
	id = ic + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = id
	if id != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bJ:
	if ca != 0 {
		goto d4
	}
	ch = 878
	goto aF
dW:
	m4 = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(m4)+uint32(_consts[25])))
	m6 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, m5)
	a = m.M
	P = m6
	goto m
dX:
	m1 = m.G1
	m2 = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[25])))
	m3 = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, m2, 0)
	a = m.M
	P = m3
	goto m
dV:
	dx = 0
	m0 = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, dx, dx, dx)
	a = m.M
	P = m0
	goto m
dU:
	h1 = 0
	mZ = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, c, h1, h1)
	a = m.M
	P = mZ
	goto m
dT:
	mY = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	P = mY
	goto m
d0:
	h6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < h6 {
		goto r
	}
	h7 = h6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = h7
	if h7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto r
bI:
	ne = m.Env.PyList_Append(m, c, x)
	a = m.M
	if ne != -1 {
		goto d2
	}
	ch = 876
	goto aF
s:
	ih = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ih {
		goto bK
	}
	ii = ih + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ii
	if ii != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bK:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cb == 0 {
		goto aG
	}
	ij = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < ij {
		goto aG
	}
	ik = ij + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = ik
	if ik != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
aG:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = il
	cc = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cc == il {
		goto aH
	}
	im = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < im {
		goto aH
	}
	in = im + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = in
	if in != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
aH:
	io = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = io
	cd = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cd == io {
		goto aI
	}
	ip = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < ip {
		goto aI
	}
	iq = ip + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iq
	if iq != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
aI:
	ir = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ce = *(*int32)(unsafe.Add(a, uint32(ir)))
	ni = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(ir))) = ni
	is = 0
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = is
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ce == is {
		goto aJ
	}
	it = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < it {
		goto aJ
	}
	iu = it + -1
	*(*int32)(unsafe.Add(a, uint32(ce))) = iu
	if iu != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, ce)
	a = m.M
aJ:
	if cg == 0 {
		goto aK
	}
	iv = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < iv {
		goto aK
	}
	iw = iv + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = iw
	if iw != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
aK:
	if cf == 0 {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	ix = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ix {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	iy = ix + -1
	*(*int32)(unsafe.Add(a, uint32(cf))) = iy
	if iy != 0 {
		n = l
		D = e
		F = aZ
		o = al
		p = aB
		q = ak
		r = w
		s = v
		goto n
	}
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	n = l
	D = e
	F = aZ
	o = al
	p = aB
	q = ak
	r = w
	s = v
	goto n
d4:
	ie = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < ie {
		goto s
	}
	ig = ie + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ig
	if ig != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	goto s
cH:
	dz = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < iC {
		goto d5
	}
	*(*int32)(unsafe.Add(a, uint32(dz))) = iC + 1
d5:
	bg = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	if bg != 0 {
		goto d6
	}
	dA = 0
bL:
	iF = Q
	bh = dA
	bi = dz
	goto cI
d6:
	iD = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < iD {
		dA = bg
		goto bL
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = iD + 1
	dA = bg
	goto bL
bR:
	jr = 89434
	goto bS
}
func Fn4629(m *base.Module) int32 {
	a := m.M
	var cR, b, a5, c, at, cS, cT, cU, cV, cW, a6, H, cX, cY, cZ, c0 int32
	var c1, c2, c3, a7, aa, c4, c5, c6, c7, c8, c9, a8, ab, da, db, dc int32
	var dd, de, df, a9, au, dg, dh, di, dj, dk, ba, I, dl, dm, dn, do int32
	var dp, dq, dr, bb, d, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC int32
	var dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, bc, av, dN, dO, dP, dQ int32
	var dR, bd, aw, dS, dT, dU, dV, dW, be, ax, dX, dY, dZ, d0, d1, bf int32
	var ay, d2, d3, d4, d5, d6, bg, az, d7, d8, d9, ea, eb, bh, aA, ec int32
	var ed, ee, ef, eg, bi, aB, eh, ei, ej, ek, el, bj, aC, em, en, eo int32
	var ep, eq, bk, aD, er, es, et, eu, ev, bl, aE, ew, ex, ey, ez, eA int32
	var bm, aF, eB, eC, eD, eE, eF, bn, e, eG, eH, eI, eJ, eK, eL, eM int32
	var eN, eO, eP, eQ, eR, eS, eT, bo, j, eU, eV, eW, eX, eY, eZ, e0 int32
	var e1, e2, e3, bp, k, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, bq int32
	var q, fe, ff, fg, fh, fi, fj, fk, fl, fm, br, r, fn, fo, fp, fq int32
	var fr, fs, ft, fu, fv, bs, ac, fw, fx, fy, fz, fA, fB, bt, aG, fC int32
	var fD, fE, fF, fG, bu, ad, fH, fI, fJ, fK, fL, fM, bv, y, fN, fO int32
	var fP, fQ, fR, fS, fT, fU, bw, z, fV, fW, fX, fY, fZ, f0, f1, f2 int32
	var bx, s, f3, f4, f5, f6, f7, f8, f9, ga, gb, by, ae, gc, gd, ge int32
	var gf, gg, gh, bz, af, gi, gj, gk, gl, gm, gn, bA, aH, gp, gq, gr int32
	var gs, gt, bB, aI, gu, gv, gw, gx, gy, bC, A, gz, gA, gB, gC, gD int32
	var gE, gF, gG, bD, aJ, gH, gI, gJ, gK, gL, bE, ag, gM, gN, gO, gP int32
	var gQ, gR, bF, aK, gS, gT, gU, gV, gW, bG, B, gX, gY, gZ, g0, g1 int32
	var g2, g3, g4, bH, ah, g5, bI, g6, g7, g8, g9, bJ, f, ha, hb, hc int32
	var hd, he, hf, hg, hh, hi, hj, hk, bK, J, hl, hm, hn, ho, hp, hq int32
	var bL, aL, hr, hs, ht, hu, hv, bM, aM, hw, hx, hy, hz, hA, bN, aN int32
	var hB, hC, hD, hE, hF, bO, aO, hG, hH, hI, hJ, hK, bP, ai, hL, hM int32
	var hN, hO, hP, hQ, bQ, aj, hR, hS, hT, hU, hV, hW, bR, aP, hX, hY int32
	var hZ, h0, h1, bS, aQ, h2, h3, h4, h5, h6, bT, ak, h7, h8, h9, ia int32
	var ib, ic, bU, K, id, ie, ig, ih, ii, ij, ik, bV, L, il, im, in int32
	var io, ip, iq, ir, bW, C, is, it, iu, iv, iw, ix, iy, iz, bX, t int32
	var iA, iB, iC, iD, iE, iF, iG, iH, iI, bY, u, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, bZ, v, iS, iT, iU, iV, iW, iX, iY, iZ, i0, b0 int32
	var aR, i1, i2, i3, i4, i5, b1, N, i6, i7, i8, i9, ja, jb, jc, b2 int32
	var g, jd, je, jf, jg, jh, ji, jj, jk, jl, jm, jn, b3, O, jo, jp int32
	var jq, jr, js, jt, ju, b4, h, jv, jw, jx, jy, jz, jA, jB, jC, jD int32
	var jE, jF, b5, l, jG, jH, jI, jJ, b6, b7, jK, jL, jM, jN, b8, aS int32
	var jO, jP, jQ, jR, jS, b9, P, jT, jU, jV, jW, jX, jY, jZ, ca, w int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, cb, aT, j9, ka, kb, kc, kd int32
	var cc, al, ke, kf, kg, kh, ki, kj, cd, Q, kk, kl, km, kn, ko, kp int32
	var kq, ce, aU, kr, ks, kt, ku, kv, cf, R, kw, kx, ky, kz, kA, kB int32
	var kC, cg, n, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, ch, aV, kN int32
	var kO, kP, kQ, kR, ci, S, kS, kT, kU, kV, kW, kX, kY, cj, T, kZ int32
	var k0, k1, k2, k3, k4, k5, ck, U, k6, k7, k8, k9, la, lb, lc, cl int32
	var D, ld, le, lf, lg, lh, li, lj, cm, aW, lk, ll, lm, ln, lo, cn int32
	var E, lp, lq, lr, ls, lt, lu, lv, co, F, lw, lx, ly, lz, lA, lB int32
	var lC, cp, aX, lD, lE, lF, lG, lH, cq, aY, lI, lJ, lK, lL, lM, cr int32
	var am, lN, lO, lP, lQ, lR, lS, cs, V, lT, lU, lV, lW, lX, lY, lZ int32
	var ct, i, l0, l1, l2, l3, l4, l5, l6, l7, l8, cu, o, l9, ma, mb int32
	var mc, md, me, mf, mg, mh, cv, an, mi, mj, mk, ml, mm, mn, cw, W int32
	var mo, mp, mq, mr, ms, mt, mu, cx, aZ, mv, mw, mx, my, mz, cy, p int32
	var mA, mB, mC, mD, mE, mF, mG, mH, cz, G, mI, mJ, mK, mL, mM, mN int32
	var mO, mP, cA, x, mQ, mR, mS, mT, mU, mV, mW, mX, mY, cB, ao, mZ int32
	var m0, m1, m2, m3, m4, cC, ap, m5, m6, m7, m8, m9, na, cD, X, nb int32
	var nc, nd, ne, nf, ng, nh, cE, Y, ni, nj, nk, nl, nm, nn, no, cF int32
	var aq, np, nq, nr, ns, nt, nu, cG, ar, nv, nw, nx, ny, nz, nA, cH int32
	var Z, nB, nC, nD, nE, nF, nG, nH, cI, as, nI, nJ, nK, nL, nM, nN int32
	var cJ, a0, nO, nP, nQ, nR, nS, cK, a1, nT, nU, nV, nW, nX, cL, cM int32
	var cN, a3, cO, a4, cP, cQ, a2 int32
	var nY, nZ, n0, n1, n2, n3, n4, n5, n6 int64
	cR = m.G0
	b = cR - 496
	m.G0 = b
	a5 = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		a2 = a5
		goto b
	}
	at = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+412)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[31])))
	cV = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[32])))
	cW = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[33])))
	a6 = Fn4650(m, b+412, b+416, cU, cV, cW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[34]))) = a6
	if a6 == 0 {
		goto a
	}
	H = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+408)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[31])))
	c2 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	c3 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[40])))
	a7 = Fn4650(m, b+408, b+416, c1, c2, c3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[41]))) = a7
	if a7 == 0 {
		goto a
	}
	aa = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+404)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[31])))
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[44])))
	c9 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[45])))
	a8 = Fn4650(m, b+404, b+416, c7, c8, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[46]))) = a8
	if a8 == 0 {
		goto a
	}
	ab = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = da
	db = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+400)) = dc
	dd = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[31])))
	de = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[49])))
	df = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[50])))
	a9 = Fn4650(m, b+400, b+416, dd, de, df, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[51]))) = a9
	if a9 == 0 {
		goto a
	}
	au = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+396)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[31])))
	dj = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[53])))
	dk = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[54])))
	ba = Fn4650(m, b+396, b+416, di, dj, dk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[55]))) = ba
	if ba == 0 {
		goto a
	}
	I = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dm
	dn = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = dn
	do = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+392)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[31])))
	dq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[53])))
	dr = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	bb = Fn4650(m, b+392, b+416, dp, dq, dr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[59]))) = bb
	if bb == 0 {
		goto a
	}
	d = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = dw
	dx = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+456)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+460)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+464)) = dE
	dF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+468)) = dF
	dG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+472)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+476)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = dI
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[74])))
	dL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	dM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+388)) = dM
	bc = Fn4650(m, b+388, b+416, dJ, dK, dL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = bc
	if bc == 0 {
		goto a
	}
	av = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dN
	dO = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+384)) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[31])))
	dQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[62])))
	dR = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[79])))
	bd = Fn4650(m, b+384, b+416, dP, dQ, dR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[80]))) = bd
	if bd == 0 {
		goto a
	}
	aw = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[31])))
	dV = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[63])))
	dW = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[82])))
	be = Fn4650(m, b+380, b+416, dU, dV, dW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[83]))) = be
	if be == 0 {
		goto a
	}
	ax = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = dY
	dZ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	d0 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[69])))
	d1 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[82])))
	bf = Fn4650(m, b+376, b+416, dZ, d0, d1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[85]))) = bf
	if bf == 0 {
		goto a
	}
	ay = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = d3
	d4 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[31])))
	d5 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[65])))
	d6 = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[87])))
	bg = Fn4650(m, b+372, b+416, d4, d5, d6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[88]))) = bg
	if bg == 0 {
		goto a
	}
	az = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = d7
	d8 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = d8
	d9 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	ea = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[73])))
	eb = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90])))
	bh = Fn4650(m, b+368, b+416, d9, ea, eb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91]))) = bh
	if bh == 0 {
		goto a
	}
	aA = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[31])))
	ef = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[93])))
	eg = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	bi = Fn4650(m, b+364, b+416, ee, ef, eg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95]))) = bi
	if bi == 0 {
		goto a
	}
	aB = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eh
	ei = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[31])))
	ek = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[97])))
	el = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[94])))
	bj = Fn4650(m, b+360, b+416, ej, ek, el, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[98]))) = bj
	if bj == 0 {
		goto a
	}
	aC = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = em
	en = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+356)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[31])))
	ep = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[100])))
	eq = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[94])))
	bk = Fn4650(m, b+356, b+416, eo, ep, eq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[101]))) = bk
	if bk == 0 {
		goto a
	}
	aD = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = er
	es = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = es
	et = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[31])))
	eu = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[103])))
	ev = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	bl = Fn4650(m, b+352, b+416, et, eu, ev, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[104]))) = bl
	if bl == 0 {
		goto a
	}
	aE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ew
	ex = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+348)) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[31])))
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[71])))
	eA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[87])))
	bm = Fn4650(m, b+348, b+416, ey, ez, eA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[106]))) = bm
	if bm == 0 {
		goto a
	}
	aF = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eB
	eC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[31])))
	eE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[108])))
	eF = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[109])))
	bn = Fn4650(m, b+344, b+416, eD, eE, eF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[110]))) = bn
	if bn == 0 {
		goto a
	}
	e = m.G1
	eG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eG
	eH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eH
	eI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eJ
	eK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eK
	eL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = eM
	eN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+448)) = eO
	eP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+452)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+340)) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	eS = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	bo = Fn4650(m, b+340, b+416, eR, eS, eT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = bo
	if bo == 0 {
		goto a
	}
	j = m.G1
	eU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = eW
	eX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = eX
	eY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = e0
	e1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	e2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	bp = Fn4650(m, b+336, b+416, e1, e2, e3, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124]))) = bp
	if bp == 0 {
		goto a
	}
	k = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = e4
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = e5
	e6 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[31])))
	fc = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126])))
	fd = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	bq = Fn4650(m, b+332, b+416, fb, fc, fd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128]))) = bq
	if bq == 0 {
		goto a
	}
	q = m.G1
	fe = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ff
	fg = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fh
	fi = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fi
	fj = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31])))
	fl = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	fm = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[131])))
	br = Fn4650(m, b+328, b+416, fk, fl, fm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[132]))) = br
	if br == 0 {
		goto a
	}
	r = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fp
	fq = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[31])))
	fu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[135])))
	fv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	bs = Fn4650(m, b+324, b+416, ft, fu, fv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[137]))) = bs
	if bs == 0 {
		goto a
	}
	ac = m.G1
	fw = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = fy
	fz = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[31])))
	fA = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[140])))
	fB = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[141])))
	bt = Fn4650(m, b+320, b+416, fz, fA, fB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[142]))) = bt
	if bt == 0 {
		goto a
	}
	aG = m.G1
	fC = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fC
	fD = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = fD
	fE = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[31])))
	fF = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[144])))
	fG = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[145])))
	bu = Fn4650(m, b+316, b+416, fE, fF, fG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[146]))) = bu
	if bu == 0 {
		goto a
	}
	ad = m.G1
	fH = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fH
	fI = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[31])))
	fL = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[148])))
	fM = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[149])))
	bv = Fn4650(m, b+312, b+416, fK, fL, fM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[150]))) = bv
	if bv == 0 {
		goto a
	}
	y = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fN
	fO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fO
	fP = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fP
	fQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[31])))
	fT = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[154])))
	fU = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[155])))
	bw = Fn4650(m, b+308, b+416, fS, fT, fU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[156]))) = bw
	if bw == 0 {
		goto a
	}
	z = m.G1
	fV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = fZ
	f0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[31])))
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[74])))
	f2 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[158])))
	bx = Fn4650(m, b+304, b+416, f0, f1, f2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[159]))) = bx
	if bx == 0 {
		goto a
	}
	s = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = f3
	f4 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = f4
	f5 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = f5
	f6 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f6
	f7 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = f7
	f8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	ga = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[162])))
	gb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[163])))
	by = Fn4650(m, b+300, b+416, f9, ga, gb, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[164]))) = by
	if by == 0 {
		goto a
	}
	ae = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gc
	gd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gd
	ge = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = ge
	gf = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[31])))
	gg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[74])))
	gh = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[166])))
	bz = Fn4650(m, b+296, b+416, gf, gg, gh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[167]))) = bz
	if bz == 0 {
		goto a
	}
	af = m.G1
	gi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gi
	gj = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gj
	gk = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+292)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
	gm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[148])))
	gn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[170])))
	bA = Fn4650(m, b+292, b+416, gl, gm, gn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[171]))) = bA
	if bA == 0 {
		goto a
	}
	aH = m.G1
	gp = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+288)) = gq
	gr = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[31])))
	gs = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[144])))
	gt = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[145])))
	bB = Fn4650(m, b+288, b+416, gr, gs, gt, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[173]))) = bB
	if bB == 0 {
		goto a
	}
	aI = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = gv
	gw = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[31])))
	gx = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[175])))
	gy = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[176])))
	bC = Fn4650(m, b+284, b+416, gw, gx, gy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[177]))) = bC
	if bC == 0 {
		goto a
	}
	A = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gz
	gA = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gA
	gB = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gB
	gC = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = gC
	gD = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = gD
	gE = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[31])))
	gF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[74])))
	gG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[180])))
	bD = Fn4650(m, b+280, b+416, gE, gF, gG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[181]))) = bD
	if bD == 0 {
		goto a
	}
	aJ = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gH
	gI = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+276)) = gI
	gJ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[31])))
	gK = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[183])))
	gL = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[184])))
	bE = Fn4650(m, b+276, b+416, gJ, gK, gL, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[185]))) = bE
	if bE == 0 {
		goto a
	}
	ag = m.G1
	gM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gM
	gN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+272)) = gO
	gP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[31])))
	gQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[188])))
	gR = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[189])))
	bF = Fn4650(m, b+272, b+416, gP, gQ, gR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[190]))) = bF
	if bF == 0 {
		goto a
	}
	aK = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gS
	gT = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+268)) = gT
	gU = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[31])))
	gV = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[192])))
	gW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[176])))
	bG = Fn4650(m, b+268, b+416, gU, gV, gW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[193]))) = bG
	if bG == 0 {
		goto a
	}
	B = m.G1
	gX = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = gX
	gY = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = gY
	gZ = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = g0
	g1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+264)) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[31])))
	g3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[148])))
	g4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[196])))
	bH = Fn4650(m, b+264, b+416, g2, g3, g4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[197]))) = bH
	if bH == 0 {
		goto a
	}
	ah = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = g5
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = bI
	g6 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	g8 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[144])))
	g9 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[199])))
	bJ = Fn4650(m, b+260, b+416, g7, g8, g9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[200]))) = bJ
	if bJ == 0 {
		goto a
	}
	f = m.G1
	ha = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hb
	hc = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = hc
	hd = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = he
	hf = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = hg
	hh = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31])))
	hi = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74])))
	hj = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	hk = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+256)) = hk
	bK = Fn4650(m, b+256, b+416, hh, hi, hj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = bK
	if bK == 0 {
		goto a
	}
	J = m.G1
	hl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hm
	nY = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = nY
	hn = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+252)) = hn
	ho = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[31])))
	hp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[210])))
	hq = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[211])))
	bL = Fn4650(m, b+252, b+416, ho, hp, hq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[212]))) = bL
	if bL == 0 {
		goto a
	}
	aL = m.G1
	hr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hr
	hs = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+248)) = hs
	ht = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[31])))
	hu = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[133])))
	hv = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[214])))
	bM = Fn4650(m, b+248, b+416, ht, hu, hv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[215]))) = bM
	if bM == 0 {
		goto a
	}
	aM = m.G1
	hw = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+244)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[31])))
	hz = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[217])))
	hA = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[218])))
	bN = Fn4650(m, b+244, b+416, hy, hz, hA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[219]))) = bN
	if bN == 0 {
		goto a
	}
	aN = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hB
	hC = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+240)) = hC
	hD = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[31])))
	hE = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[194])))
	hF = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[221])))
	bO = Fn4650(m, b+240, b+416, hD, hE, hF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[222]))) = bO
	if bO == 0 {
		goto a
	}
	aO = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+236)) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[31])))
	hJ = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[224])))
	hK = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[225])))
	bP = Fn4650(m, b+236, b+416, hI, hJ, hK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[226]))) = bP
	if bP == 0 {
		goto a
	}
	ai = m.G1
	hL = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hL
	hM = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hM
	hN = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = hN
	hO = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[31])))
	hP = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[188])))
	hQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[228])))
	bQ = Fn4650(m, b+232, b+416, hO, hP, hQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[229]))) = bQ
	if bQ == 0 {
		goto a
	}
	aj = m.G1
	hR = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hS
	hT = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[230])))
	*(*int32)(unsafe.Add(a, uint32(b)+228)) = hT
	hU = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[31])))
	hV = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[231])))
	hW = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[232])))
	bR = Fn4650(m, b+228, b+416, hU, hV, hW, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[233]))) = bR
	if bR == 0 {
		goto a
	}
	aP = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = hY
	hZ = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[31])))
	h0 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[192])))
	h1 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[235])))
	bS = Fn4650(m, b+224, b+416, hZ, h0, h1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[236]))) = bS
	if bS == 0 {
		goto a
	}
	aQ = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[31])))
	h5 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[183])))
	h6 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[184])))
	bT = Fn4650(m, b+220, b+416, h4, h5, h6, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[238]))) = bT
	if bT == 0 {
		goto a
	}
	ak = m.G1
	h7 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h8
	h9 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = h9
	ia = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
	ib = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[140])))
	ic = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[240])))
	bU = Fn4650(m, b+216, b+416, ia, ib, ic, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[241]))) = bU
	if bU == 0 {
		goto a
	}
	K = m.G1
	id = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[31])))
	ij = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[148])))
	ik = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[243])))
	bV = Fn4650(m, b+212, b+416, ii, ij, ik, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[244]))) = bV
	if bV == 0 {
		goto a
	}
	L = m.G1
	il = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = il
	im = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = im
	in = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = in
	io = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = io
	ip = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[31])))
	iq = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[246])))
	ir = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[247])))
	bW = Fn4650(m, b+208, b+416, ip, iq, ir, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[248]))) = bW
	if bW == 0 {
		goto a
	}
	C = m.G1
	is = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = is
	it = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = it
	iu = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iu
	iv = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iv
	iw = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = iw
	ix = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	iy = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[250])))
	iz = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[251])))
	bX = Fn4650(m, b+204, b+416, ix, iy, iz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[252]))) = bX
	if bX == 0 {
		goto a
	}
	t = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iA
	iB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iB
	iC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iE
	iF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = iF
	iG = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	iH = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255])))
	iI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256])))
	bY = Fn4650(m, b+200, b+416, iG, iH, iI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[257]))) = bY
	if bY == 0 {
		goto a
	}
	u = m.G1
	iJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iJ
	iK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iL
	iM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iM
	iN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = iO
	iP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[31])))
	iQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[259])))
	iR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[260])))
	bZ = Fn4650(m, b+196, b+416, iP, iQ, iR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[261]))) = bZ
	if bZ == 0 {
		goto a
	}
	v = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[31])))
	iZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[263])))
	i0 = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[264])))
	b0 = Fn4650(m, b+192, b+416, iY, iZ, i0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[265]))) = b0
	if b0 == 0 {
		goto a
	}
	aR = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = i1
	i2 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = i2
	i3 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[31])))
	i4 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[267])))
	i5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[268])))
	b1 = Fn4650(m, b+188, b+416, i3, i4, i5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[269]))) = b1
	if b1 == 0 {
		goto a
	}
	N = m.G1
	i6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = i6
	i7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = i7
	i8 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = i8
	i9 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[270])))
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = i9
	ja = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[31])))
	jb = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[271])))
	jc = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[272])))
	b2 = Fn4650(m, b+184, b+416, ja, jb, jc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[273]))) = b2
	if b2 == 0 {
		goto a
	}
	g = m.G1
	jd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jd
	je = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = je
	jf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jf
	jg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jg
	jh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = ji
	jj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	jl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[275])))
	jm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[276])))
	jn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = jn
	b3 = Fn4650(m, b+180, b+416, jk, jl, jm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[278]))) = b3
	if b3 == 0 {
		goto a
	}
	O = m.G1
	jo = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jo
	jp = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jq
	jr = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[279])))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = jr
	js = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[31])))
	jt = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[280])))
	ju = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[281])))
	b4 = Fn4650(m, b+176, b+416, js, jt, ju, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[282]))) = b4
	if b4 == 0 {
		goto a
	}
	h = m.G1
	jv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jv
	jw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jw
	jx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	jD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	jE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284])))
	jF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = jF
	b5 = Fn4650(m, b+172, b+416, jC, jD, jE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[286]))) = b5
	if b5 == 0 {
		goto a
	}
	l = m.G1
	jG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jG
	jH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jH
	jI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jI
	jJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = jJ
	b6 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = b6
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = b7
	jK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	jL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	jM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287])))
	jN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = jN
	b8 = Fn4650(m, b+168, b+416, jK, jL, jM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289]))) = b8
	if b8 == 0 {
		goto a
	}
	aS = m.G1
	jO = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jO
	jP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = jP
	jQ = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[31])))
	jR = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[144])))
	jS = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[291])))
	b9 = Fn4650(m, b+164, b+416, jQ, jR, jS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[292]))) = b9
	if b9 == 0 {
		goto a
	}
	P = m.G1
	jT = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = jU
	jV = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = jV
	jW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = jW
	jX = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	jY = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[148])))
	jZ = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[294])))
	ca = Fn4650(m, b+160, b+416, jX, jY, jZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[295]))) = ca
	if ca == 0 {
		goto a
	}
	w = m.G1
	j0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j0
	j1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[296])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[297])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31])))
	j7 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[74])))
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[300])))
	cb = Fn4650(m, b+156, b+416, j6, j7, j8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[301]))) = cb
	if cb == 0 {
		goto a
	}
	aT = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ka
	kb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[31])))
	kc = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[303])))
	kd = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[304])))
	cc = Fn4650(m, b+152, b+416, kb, kc, kd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[305]))) = cc
	if cc == 0 {
		goto a
	}
	al = m.G1
	ke = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ke
	kf = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kf
	kg = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = kg
	kh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	ki = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[308])))
	kj = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[309])))
	cd = Fn4650(m, b+148, b+416, kh, ki, kj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[310]))) = cd
	if cd == 0 {
		goto a
	}
	Q = m.G1
	kk = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = km
	kn = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = kn
	ko = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[31])))
	kp = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[314])))
	kq = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[315])))
	ce = Fn4650(m, b+144, b+416, ko, kp, kq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[316]))) = ce
	if ce == 0 {
		goto a
	}
	aU = m.G1
	kr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ks
	kt = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[31])))
	ku = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[148])))
	kv = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[318])))
	cf = Fn4650(m, b+140, b+416, kt, ku, kv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[319]))) = cf
	if cf == 0 {
		goto a
	}
	R = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kw
	kx = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ky
	kz = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = kz
	kA = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[31])))
	kB = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	kC = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[321])))
	cg = Fn4650(m, b+136, b+416, kA, kB, kC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[322]))) = cg
	if cg == 0 {
		goto a
	}
	n = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kE
	kF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kF
	kG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = kG
	kH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = kH
	kI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = kI
	kJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = kJ
	kK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	kL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74])))
	kM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[325])))
	ch = Fn4650(m, b+132, b+416, kK, kL, kM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[326]))) = ch
	if ch == 0 {
		goto a
	}
	aV = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kN
	kO = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kO
	kP = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[31])))
	kQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[323])))
	kR = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[328])))
	ci = Fn4650(m, b+128, b+416, kP, kQ, kR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[329]))) = ci
	if ci == 0 {
		goto a
	}
	S = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kS
	kT = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = kU
	kV = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = kV
	kW = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[31])))
	kX = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[133])))
	kY = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[331])))
	cj = Fn4650(m, b+124, b+416, kW, kX, kY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[332]))) = cj
	if cj == 0 {
		goto a
	}
	T = m.G1
	kZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = kZ
	k0 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k1
	k2 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k2
	k3 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[31])))
	k4 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[217])))
	k5 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[334])))
	ck = Fn4650(m, b+120, b+416, k3, k4, k5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[335]))) = ck
	if ck == 0 {
		goto a
	}
	U = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = k6
	k7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = k7
	k8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = k8
	k9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = k9
	la = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	lb = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
	lc = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[337])))
	cl = Fn4650(m, b+116, b+416, la, lb, lc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[338]))) = cl
	if cl == 0 {
		goto a
	}
	D = m.G1
	ld = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ld
	le = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = le
	lf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lf
	nZ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = nZ
	lg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[31])))
	li = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[210])))
	lj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[341])))
	cm = Fn4650(m, b+112, b+416, lh, li, lj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[342]))) = cm
	if cm == 0 {
		goto a
	}
	aW = m.G1
	lk = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ll
	lm = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[31])))
	ln = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[344])))
	lo = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[345])))
	cn = Fn4650(m, b+108, b+416, lm, ln, lo, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[346]))) = cn
	if cn == 0 {
		goto a
	}
	E = m.G1
	lp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lr
	n0 = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n0
	ls = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	lu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[188])))
	lv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[349])))
	co = Fn4650(m, b+104, b+416, lt, lu, lv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[350]))) = co
	if co == 0 {
		goto a
	}
	F = m.G1
	lw = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lw
	lx = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lx
	ly = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = ly
	n1 = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[347])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n1
	lz = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lz
	lA = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[31])))
	lB = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[231])))
	lC = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[352])))
	cp = Fn4650(m, b+100, b+416, lA, lB, lC, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[353]))) = cp
	if cp == 0 {
		goto a
	}
	aX = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lD
	lE = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = lE
	lF = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[31])))
	lG = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[192])))
	lH = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[235])))
	cq = Fn4650(m, b+96, b+416, lF, lG, lH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[355]))) = cq
	if cq == 0 {
		goto a
	}
	aY = m.G1
	lI = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lI
	lJ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = lJ
	lK = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[31])))
	lL = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[183])))
	lM = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[184])))
	cr = Fn4650(m, b+92, b+416, lK, lL, lM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[357]))) = cr
	if cr == 0 {
		goto a
	}
	am = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lN
	lO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lO
	lP = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = lP
	lQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	lR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[140])))
	lS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[359])))
	cs = Fn4650(m, b+88, b+416, lQ, lR, lS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[360]))) = cs
	if cs == 0 {
		goto a
	}
	V = m.G1
	lT = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = lT
	lU = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = lU
	lV = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = lV
	lW = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = lW
	lX = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[31])))
	lY = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[148])))
	lZ = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[363])))
	ct = Fn4650(m, b+84, b+416, lX, lY, lZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[364]))) = ct
	if ct == 0 {
		goto a
	}
	i = m.G1
	l0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l0
	l1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = l1
	l2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = l2
	n2 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n2
	l3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = l3
	l4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = l4
	n3 = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+444)) = n3
	l5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[368])))
	l6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	l7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	l8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l8
	cu = Fn4650(m, b+80, b+416, l7, l6, l5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[370]))) = cu
	if cu == 0 {
		goto a
	}
	o = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = l9
	ma = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = ma
	mb = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mb
	mc = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mc
	md = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = md
	n4 = *(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = n4
	me = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = me
	mf = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[31])))
	mg = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[250])))
	mh = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[374])))
	cv = Fn4650(m, b+76, b+416, mf, mg, mh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[375]))) = cv
	if cv == 0 {
		goto a
	}
	an = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mi
	mj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mj
	mk = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = mk
	ml = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[31])))
	mm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[377])))
	mn = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[378])))
	cw = Fn4650(m, b+72, b+416, ml, mm, mn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[379]))) = cw
	if cw == 0 {
		goto a
	}
	W = m.G1
	mo = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mo
	mp = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mp
	mq = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mq
	mr = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[381])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = mr
	ms = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[31])))
	mt = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[382])))
	mu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[383])))
	cx = Fn4650(m, b+68, b+416, ms, mt, mu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[384]))) = cx
	if cx == 0 {
		goto a
	}
	aZ = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mv
	mw = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[385])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[31])))
	my = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[323])))
	mz = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[386])))
	cy = Fn4650(m, b+64, b+416, mx, my, mz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[387]))) = cy
	if cy == 0 {
		goto a
	}
	p = m.G1
	mA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mB
	mC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mC
	n5 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[365])))
	*(*int64)(unsafe.Add(a, uint32(b)+428)) = n5
	mD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = mD
	n6 = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n6
	mE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = mE
	mF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[31])))
	mG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[271])))
	mH = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[389])))
	cz = Fn4650(m, b+60, b+416, mF, mG, mH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[390]))) = cz
	if cz == 0 {
		goto a
	}
	G = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mI
	mJ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mK
	mL = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = mM
	mN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[31])))
	mO = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[283])))
	mP = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[393])))
	cA = Fn4650(m, b+56, b+416, mN, mO, mP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[394]))) = cA
	if cA == 0 {
		goto a
	}
	x = m.G1
	mQ = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mQ
	mR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = mR
	mS = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = mS
	mT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = mU
	mV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[397])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = mV
	mW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[31])))
	mX = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[280])))
	mY = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[398])))
	cB = Fn4650(m, b+52, b+416, mW, mX, mY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[399]))) = cB
	if cB == 0 {
		goto a
	}
	ao = m.G1
	mZ = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m0
	m1 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = m1
	m2 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	m3 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[402])))
	m4 = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[403])))
	cC = Fn4650(m, b+48, b+416, m2, m3, m4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[404]))) = cC
	if cC == 0 {
		goto a
	}
	ap = m.G1
	m5 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = m5
	m6 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[405])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = m6
	m7 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[406])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = m7
	m8 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[31])))
	m9 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[74])))
	na = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[407])))
	cD = Fn4650(m, b+44, b+416, m8, m9, na, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[408]))) = cD
	if cD == 0 {
		goto a
	}
	X = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nb
	nc = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nc
	nd = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nd
	ne = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[409])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ne
	nf = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	ng = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[410])))
	nh = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[411])))
	cE = Fn4650(m, b+40, b+416, nf, ng, nh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[412]))) = cE
	if cE == 0 {
		goto a
	}
	Y = m.G1
	ni = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = ni
	nj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nj
	nk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[413])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nk
	nl = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[414])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = nl
	nm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	nn = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[415])))
	no = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[416])))
	cF = Fn4650(m, b+36, b+416, nm, nn, no, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[417]))) = cF
	if cF == 0 {
		goto a
	}
	aq = m.G1
	np = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = np
	nq = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nq
	nr = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[418])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = nr
	ns = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[31])))
	nt = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[419])))
	nu = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[420])))
	cG = Fn4650(m, b+32, b+416, ns, nt, nu, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[421]))) = cG
	if cG == 0 {
		goto a
	}
	ar = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nv
	nw = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nw
	nx = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[422])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = nx
	ny = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[31])))
	nz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[188])))
	nA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[423])))
	cH = Fn4650(m, b+28, b+416, ny, nz, nA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[424]))) = cH
	if cH == 0 {
		goto a
	}
	Z = m.G1
	nB = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nB
	nC = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nC
	nD = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = nD
	nE = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[425])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = nE
	nF = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[31])))
	nG = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[246])))
	nH = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[411])))
	cI = Fn4650(m, b+24, b+416, nF, nG, nH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[426]))) = cI
	if cI == 0 {
		goto a
	}
	as = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nI
	nJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = nJ
	nK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[427])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = nK
	nL = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[31])))
	nM = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[250])))
	nN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[420])))
	cJ = Fn4650(m, b+20, b+416, nL, nM, nN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[428]))) = cJ
	if cJ == 0 {
		goto a
	}
	a0 = m.G1
	nO = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[429])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = nP
	nQ = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[31])))
	nR = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[192])))
	nS = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[176])))
	cK = Fn4650(m, b+16, b+416, nQ, nR, nS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[430]))) = cK
	if cK == 0 {
		goto a
	}
	a1 = m.G1
	nT = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = nT
	nU = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[431])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[31])))
	nW = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[183])))
	nX = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[184])))
	cL = Fn4650(m, b+12, b+416, nV, nW, nX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[432]))) = cL
	if cL == 0 {
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cM {
		a2 = 0
		goto b
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cN
	a3 = 0
	if cN == a3 {
		cQ = a3
		goto c
	}
	a2 = a3
b:
	m.G0 = b + 496
	return a2
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = cQ
	goto b
a:
	cO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cO {
		a2 = a5
		goto b
	}
	a4 = -1
	cP = cO + a4
	*(*int32)(unsafe.Add(a, uint32(c))) = cP
	if cP != 0 {
		a2 = a4
		goto b
	}
	cQ = a4
	goto c
}
func Fn6605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var mP, b, d, e7, d1, d2, e8, d3, e9, fa, mQ, mR, bS, mS, cP, fb int32
	var cQ, fc, c, n, mT, fd, mU, fe, mV, cR, mW, mX, mY, ff, fg, cS int32
	var fh, fi, fj, mZ, aX, fk, fl, fm, m0, m1, fn, m2, fo, m3, m4, av int32
	var bT, fp, fq, fr, fs, d4, m5, m6, ft, fu, m7, m8, D, fv, fw, m9 int32
	var na, fx, aY, fy, d5, fz, fA, fB, cT, fC, nb, nc, nd, fD, fE, fF int32
	var ne, d6, nf, bU, fG, fH, ng, nh, ni, fI, A, nj, fJ, nk, fK, nl int32
	var nm, aw, fL, fM, nn, fN, no, fO, np, nq, aZ, nr, ns, d7, d8, fP int32
	var fQ, fR, fS, a0, fT, bV, fU, fV, k, fW, fX, fY, fZ, f0, f1, f2 int32
	var f3, f4, nt, nu, f5, f6, cU, f7, nv, f8, d9, f9, ga, bW, nw, nx int32
	var ny, nz, ea, gb, gc, gd, nA, nB, nC, cV, ge, eb, gf, ec, gg, gh int32
	var bX, bY, gi, gj, y, gk, gl, nD, ed, ax, bZ, gm, nE, nF, gn, gp int32
	var gq, gr, gs, t, V, nG, nH, nI, nJ, gt, nK, gu, nL, gv, nM, nN int32
	var a1, gw, gx, nO, gy, nP, gz, nQ, gA, nR, nS, ay, gB, gC, nT, nU int32
	var b0, gD, gE, nV, nW, E, gF, gG, gH, gI, nX, nY, nZ, n0, gJ, gK int32
	var ah, gL, gM, gN, az, n1, gO, n2, gP, n3, n4, a2, gQ, gR, n5, gS int32
	var n6, gT, n7, gU, n8, n9, aA, gV, gW, gX, gY, ee, oa, ef, cW, b1 int32
	var gZ, b2, g0, g1, ob, g2, g3, g4, cX, f, oc, od, g5, oe, of, e int32
	var g6, eg, g7, og, oh, oi, g8, oj, eh, ok, b3, g9, ha, ol, om, on int32
	var hb, F, oo, hc, op, hd, oq, or, aB, os, he, ot, hf, ou, ov, a3 int32
	var hg, ow, ox, ei, ej, hh, hi, hj, hk, hl, b4, hm, a4, hn, l, ho int32
	var hp, hq, hr, hs, ht, hu, hv, hw, oy, oz, hx, hy, cY, hz, oA, hA int32
	var ek, hB, hC, b5, oB, oC, oD, oE, el, hD, hE, hF, oF, oG, oH, cZ int32
	var hG, em, hH, en, hI, hJ, b6, b7, hK, hL, z, hM, hN, oI, eo, aC int32
	var b8, hO, oJ, oK, hP, hQ, hR, hS, hT, h, g, oL, oM, oN, oO, oP int32
	var hU, oQ, hV, oR, oS, o, hW, oT, oU, oV, oW, hX, hY, c0, oX, oY int32
	var oZ, o0, o1, hZ, aD, h0, h1, ai, b9, ep, p, h2, o2, o3, h3, h4 int32
	var h5, h6, h7, c1, o4, h8, o5, eq, c2, c3, c4, h9, c5, i, ca, er int32
	var ia, G, H, s, o6, o7, ib, o8, es, ic, et, id, ie, eu, ev, ig int32
	var ih, o9, pa, pb, ew, ii, ij, cb, u, ik, il, I, pc, ex, aE, pd int32
	var im, ey, in, ez, io, pe, c6, v, w, pf, ip, pg, iq, ph, pi, B int32
	var ir, pj, pk, pl, pm, pn, po, is, eA, pp, it, cc, pq, pr, eB, eC int32
	var iu, iv, iw, ix, cd, a5, iy, iz, r, iA, iB, iC, iD, iE, iF, iG int32
	var iH, iI, ps, eD, pt, ce, iJ, iK, pu, pv, pw, iL, x, iM, iN, px int32
	var py, aF, iO, iP, pz, pA, iQ, iR, iS, aG, W, iT, iU, iV, iW, pB int32
	var iX, pC, iY, pD, pE, aH, iZ, pF, pG, eE, eF, i0, i1, i2, i3, aI int32
	var i4, a6, i5, pH, aJ, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg int32
	var jh, ji, jj, jk, c7, jl, jm, jn, jo, jp, jq, eG, eH, c8, eI, jr int32
	var js, c9, da, db, jt, ju, cf, cg, ch, dc, dd, de, jv, jw, ci, cj int32
	var jx, ck, df, dg, dh, jy, jz, cl, cm, cn, jA, jB, di, dj, dk, C int32
	var aj, jC, co, jD, cp, jE, j, J, jF, pI, eJ, pJ, cq, jG, jH, pK int32
	var pL, pM, jI, q, pN, pO, pP, pQ, jJ, pR, jK, eK, jL, eL, eM, jM int32
	var jN, eN, jO, pS, cr, jP, eO, eP, jQ, pT, jR, eQ, a7, pU, pV, pW int32
	var dl, eR, jS, eS, jT, pX, jU, eT, jV, pY, jW, cs, eU, pZ, dm, jX int32
	var jY, p0, p1, dn, jZ, j0, j1, j2, j3, j4, eV, do, j5, j6, j7, j8 int32
	var dp, j9, ka, kb, kc, kd, ke, ct, cu, cv, cw, kf, dq, kg, kh, ki int32
	var kj, kk, kl, a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, eW, km int32
	var kn, ko, p2, kp, kq, p3, p4, p5, bj, kr, ks, kt, ku, kv, eX, eY int32
	var eZ, kw, cx, p6, p7, ak, p8, p9, e0, e1, kx, ky, kz, kA, kB, kC int32
	var bk, dr, qa, aK, kD, kE, kF, kG, kH, kI, kJ, kK, kL, bl, cy, al int32
	var am, an, ao, ap, aq, ar, kM, qb, e2, qc, cz, kN, kO, qd, qe, qf int32
	var kP, X, qg, qh, e3, e4, kQ, kR, kS, kT, bm, cA, kU, kV, kW, cB int32
	var kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6, k7, bn, k8, k9, la, qi int32
	var lb, lc, qj, qk, ql, as, bo, bp, bq, ld, ds, dt, du, dv, dw, le int32
	var lf, lg, lh, li, lj, lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, lu int32
	var lv, lw, lx, dx, ly, lz, lA, lB, lC, lD, lE, lF, lG, lH, lI, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, e5, dy, dz, dA, dB, lJ int32
	var lK, lL, lM, lN, cC, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var dC, dD, dE, dF, dG, dH, dI, dJ, dK, dL, dM, dN, lZ, l4, bC, bD int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, l5, l6, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk int32
	var ml, K, L, N, O, P, Q, R, Y, S, T, mm, e6, cD, cE, cF int32
	var cG, cH, cI, cJ, cK, cL, cM, mn, mo, Z, aa, mp, mq, mr, ms, bN int32
	var bO, bP, bQ, bR, mt, mu, ab, U, at, au, ac, ad, ae, af, ag, mv int32
	var mw, mx, my, mz, mA, mB, mC, mD, mE, mF, mG, dZ, mH, mI, d0, mJ int32
	var mK, mL, mM, mN, mO, cN, cO int32
	_, _, _, _, _, _, _, _, _ = mY, nz, nC, oE, oH, o1, p1, p5, ql
	mP = m.G0
	b = mP - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto bV
	}
	cN = b
	cO = 0
l:
	m.G0 = cN + 160
	return cO
bV:
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = e7
	if l3 == e7 {
		goto an
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d1 <= -1 {
		goto c
	}
	if d1 == 0 {
		goto an
	}
	if l2 != 2 {
		goto ao
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e8 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if 1073741823 < e8 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(d2))) = e8 + 1
bW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e9 = *(*int32)(unsafe.Add(a, uint32(d3)))
	if 1073741823 < e9 {
		goto bX
	}
	*(*int32)(unsafe.Add(a, uint32(d3))) = e9 + 1
bX:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d3
	fa = 0
	mQ = m.G1
	mR = Fn6525(m, l3, l1+l2<<2, b+144, d, b+136, fa, d1, mQ+25980, 1)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if mR < fa {
		goto bY
	}
	mS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	c = bS
	n = mS
bZ:
	mT = m.G1
	fd = *(*int32)(unsafe.Add(a, uint32(mT)+uint32(_consts[433])))
	mU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = *(*int32)(unsafe.Add(a, uint32(mU)+72))
	if fe == 0 {
		goto b0
	}
	mV = m.T0[fe].(func(*base.Module, int32, int32) int32)(m, c, fd)
	a = m.M
	aX = mV
b1:
	fk = 451
	if aX != 0 {
		goto b2
	}
	Z = 0
	aa = fk
a:
	mp = Z
	mq = aa
	mr = 0
b3:
	ms = 0
	bN = mp
	bO = mq
	bP = mr
	bQ = ms
	bR = ms
e:
	mt = m.G1
	Fn6328(m, mt+25748, bO, mt+2057)
	a = m.M
	mu = 0
	ab = bN
	U = b
	at = d
	au = mu
	ac = 0
	ad = bP
	ae = bQ
	af = bR
	ag = mu
f:
	if ab == 0 {
		goto u
	}
	mv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < mv {
		goto u
	}
	mw = mv + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = mw
	if mw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
u:
	if ad == 0 {
		goto v
	}
	mx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < mx {
		goto v
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = my
	if my != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
v:
	if ae == 0 {
		goto w
	}
	mz = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < mz {
		goto w
	}
	mA = mz + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = mA
	if mA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	if af == 0 {
		goto x
	}
	mB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < mB {
		goto x
	}
	mC = mB + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = mC
	if mC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
x:
	if ac == 0 {
		goto y
	}
	mD = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < mD {
		goto y
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = mE
	if mE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	if ag == 0 {
		goto z
	}
	mF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < mF {
		goto z
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = mG
	if mG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
z:
	dZ = *(*int32)(unsafe.Add(a, uint32(U)+136))
	if dZ == 0 {
		goto A
	}
	mH = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if 1073741823 < mH {
		goto A
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(dZ))) = mI
	if mI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, dZ)
	a = m.M
A:
	d0 = *(*int32)(unsafe.Add(a, uint32(U)+140))
	if d0 == 0 {
		goto B
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(d0)))
	if 1073741823 < mJ {
		goto B
	}
	mK = mJ + -1
	*(*int32)(unsafe.Add(a, uint32(d0))) = mK
	if mK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d0)
	a = m.M
B:
	mL = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741824 <= mL {
		cN = U
		cO = au
		goto l
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = mM
	if mM != 0 {
		cN = U
		cO = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	cN = U
	cO = au
	goto l
C:
	mO = m.G1
	Fn6328(m, mO+25748, 450, mO+2057)
	a = m.M
	cN = b
	cO = 0
	goto l
b4:
	mN = fj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = mN
	if mN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto C
b0:
	mZ = m.Env.PyObject_GetAttr(m, c, fd)
	a = m.M
	aX = mZ
	goto b1
c:
	cS = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cS == 0 {
		goto D
	}
	fh = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < fh {
		goto D
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = fi
	if fi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
D:
	fj = *(*int32)(unsafe.Add(a, uint32(d)))
	if fj < 1073741824 {
		goto b4
	}
	goto C
bY:
	if bS == 0 {
		goto c
	}
	ff = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ff {
		goto c
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = fg
	if fg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto c
ao:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	cR = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cR + 25980
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cR + 18628
	mW = m.G13
	mX = *(*int32)(unsafe.Add(a, uint32(mW)))
	mY = m.Env.PyErr_Format(m, mX, cR+88888, b+112)
	a = m.M
	goto c
an:
	if l2 != 2 {
		goto ao
	}
	cP = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < fb {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(cP))) = fb + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < fc {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = fc + 1
b6:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cQ
	c = cP
	n = cQ
	goto bZ
b2:
	fl = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < fl {
		goto ap
	}
	fm = fl + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = fm
	if fm != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
ap:
	m0 = m.G5
	if aX == m0 {
		goto E
	}
	m1 = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(m1)+uint32(_consts[433])))
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(m2)+72))
	if fo == 0 {
		goto b7
	}
	m3 = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	av = m3
b8:
	bT = 0
	if av == bT {
		bN = bT
		bO = fk
		bP = bT
		bQ = bT
		bR = bT
		goto e
	}
	fp = 0
	fq = Fn6606(m, n, av)
	a = m.M
	if fp <= fq {
		goto b9
	}
	bo = fp
	bp = av
	bq = 451
g:
	ld = 0
	ds = bo
	dt = bp
	du = ld
	dv = bq
	dw = ld
F:
	le = 0
	lf = ds
	lg = dt
	lh = le
	li = du
	lj = le
	lk = dv
	ll = dw
ca:
	lm = 0
	ln = lf
	lo = lg
	lp = lh
	lq = li
	lr = lj
	ls = lk
	lt = lm
	lu = lm
	lv = ll
cb:
	lw = 0
	lx = ln
	dx = lo
	ly = lp
	lz = lw
	lA = lq
	lB = lr
	lC = ls
	lD = lw
	lE = lt
	lF = lu
	lG = lv
cc:
	lH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < lH {
		goto aq
	}
	lI = lH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = lI
	if lI != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
aq:
	br = lx
	bs = lF
	bt = ly
	bu = lz
	bv = lG
	bw = lA
	bx = lB
	by = lC
	bz = lD
	bA = lE
	bB = 0
m:
	e5 = 0
	if bu == e5 {
		bC = br
		bD = bs
		bE = e5
		bF = bt
		bG = bv
		bH = bw
		bI = bx
		bJ = by
		bK = bz
		bL = bA
		bM = bB
		goto n
	}
	dC = br
	dD = bs
	dE = e5
	dF = bt
	dG = bu
	dH = bv
	dI = bw
	dJ = bx
	dK = by
	dL = bz
	dM = bA
	dN = bB
cd:
	lZ = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < lZ {
		bC = dC
		bD = dD
		bE = dE
		bF = dF
		bG = dH
		bH = dI
		bI = dJ
		bJ = dK
		bK = dL
		bL = dM
		bM = dN
		goto n
	}
	l4 = lZ + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = l4
	if l4 != 0 {
		bC = dC
		bD = dD
		bE = dE
		bF = dF
		bG = dH
		bH = dI
		bI = dJ
		bJ = dK
		bK = dL
		bL = dM
		bM = dN
		goto n
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
	bC = dC
	bD = dD
	bE = dE
	bF = dF
	bG = dH
	bH = dI
	bI = dJ
	bJ = dK
	bK = dL
	bL = dM
	bM = dN
n:
	if bD == 0 {
		aL = bC
		aM = b
		aN = d
		aO = bE
		aP = bF
		aQ = bG
		aR = bH
		aS = bI
		aT = bJ
		aU = bK
		aV = bL
		aW = bM
		goto G
	}
	dO = bC
	dP = bD
	dQ = bE
	dR = bF
	dS = bG
	dT = bH
	dU = bI
	dV = bJ
	dW = bK
	dX = bL
	dY = bM
ce:
	l5 = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < l5 {
		aL = dO
		aM = b
		aN = d
		aO = dQ
		aP = dR
		aQ = dS
		aR = dT
		aS = dU
		aT = dV
		aU = dW
		aV = dX
		aW = dY
		goto G
	}
	l6 = l5 + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = l6
	if l6 != 0 {
		aL = dO
		aM = b
		aN = d
		aO = dQ
		aP = dR
		aQ = dS
		aR = dT
		aS = dU
		aT = dV
		aU = dW
		aV = dX
		aW = dY
		goto G
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	aL = dO
	aM = b
	aN = d
	aO = dQ
	aP = dR
	aQ = dS
	aR = dT
	aS = dU
	aT = dV
	aU = dW
	aV = dX
	aW = dY
G:
	if aO == 0 {
		goto H
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < l7 {
		goto H
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = l8
	if l8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
H:
	if aU == 0 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < l9 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	ma = l9 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = ma
	if ma != 0 {
		K = aL
		L = aM
		N = aN
		O = aP
		P = aQ
		Q = aR
		R = aS
		Y = aT
		S = aV
		T = aW
		goto b
	}
	mb = aL
	mc = aM
	md = aN
	me = aP
	mf = aQ
	mg = aR
	mh = aS
	mi = aT
	mj = aU
	mk = aV
	ml = aW
cf:
	m.Env.X_Py_Dealloc(m, mj)
	a = m.M
	K = mb
	L = mc
	N = md
	O = me
	P = mf
	Q = mg
	R = mh
	Y = mi
	S = mk
	T = ml
b:
	mm = m.G1
	Fn6328(m, mm+25748, Y, mm+2057)
	a = m.M
	e6 = 0
	if T == e6 {
		ab = K
		U = L
		at = N
		au = e6
		ac = O
		ad = P
		ae = Q
		af = R
		ag = S
		goto f
	}
	cD = K
	cE = L
	cF = N
	cG = e6
	cH = O
	cI = P
	cJ = Q
	cK = R
	cL = S
	cM = T
ar:
	mn = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < mn {
		ab = cD
		U = cE
		at = cF
		au = cG
		ac = cH
		ad = cI
		ae = cJ
		af = cK
		ag = cL
		goto f
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = mo
	if mo != 0 {
		ab = cD
		U = cE
		at = cF
		au = cG
		ac = cH
		ad = cI
		ae = cJ
		af = cK
		ag = cL
		goto f
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
	ab = cD
	U = cE
	at = cF
	au = cG
	ac = cH
	ad = cI
	ae = cJ
	af = cK
	ag = cL
	goto f
I:
	Z = 0
	aa = 454
	goto a
as:
	lY = 0
	dC = lY
	dD = lO
	dE = lP
	dF = lQ
	dG = lR
	dH = lS
	dI = lT
	dJ = lU
	dK = lV
	dL = lW
	dM = lX
	dN = lY
	goto cd
at:
	cC = 0
	lO = lJ
	lP = lK
	lQ = cC
	lR = lL
	lS = cC
	lT = cC
	lU = cC
	lV = lM
	lW = lN
	lX = cC
	goto as
o:
	lJ = 0
	lK = dy
	lL = dz
	lM = dA
	lN = dB
	goto at
au:
	k9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < k9 {
		goto av
	}
	la = k9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = la
	if la != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
av:
	qi = Fn6559(m)
	a = m.M
	if qi != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = k8
	lb = m.G1
	if ax != 0 {
		goto ch
	}
	lc = 18628
ci:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = lb + lc
	qj = m.G38
	qk = *(*int32)(unsafe.Add(a, uint32(qj)))
	ql = m.Env.PyErr_Format(m, qk, lb+37992, b+96)
	a = m.M
cg:
	as = 0
	br = as
	bs = as
	bt = as
	bu = ax
	bv = as
	bw = as
	bx = as
	by = 454
	bz = as
	bA = as
	bB = 0
	goto m
aw:
	k7 = m.G1
	Fn6328(m, k7+25748, k6, k7+2057)
	a = m.M
	bn = 0
	cD = t
	cE = b
	cF = d
	cG = bn
	cH = bn
	cI = bn
	cJ = bn
	cK = bn
	cL = bn
	cM = V
	goto ar
J:
	kM = m.G1
	qb = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[434])))
	e2 = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[435])))
	qc = *(*int32)(unsafe.Add(a, uint32(e2)+12))
	cz = m.Env.X_PyDict_GetItem_KnownHash(m, qb, e2, qc)
	a = m.M
	if cz == 0 {
		goto cj
	}
	kN = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < kN {
		X = cz
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(cz))) = kN + 1
	X = cz
ax:
	qg = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qh = m.G28
	if qg == qh {
		goto ck
	}
	bm = 0
	cA = X
	kU = -2147483646
	kV = b + 148
cl:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bm
	kW = 0
	cB = Fn6326(m, cA, kV, kU, kW)
	a = m.M
	if bm == kW {
		goto K
	}
	kX = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < kX {
		goto K
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = kY
	if kY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
K:
	kZ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < kZ {
		goto ay
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = k0
	if k0 != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
ay:
	k1 = 475
	if cB == 0 {
		K = al
		L = b
		N = d
		O = am
		P = an
		Q = ao
		R = ap
		Y = k1
		S = aq
		T = ar
		goto b
	}
	k2 = 0
	Fn6363(m, cB, k2, k2)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < k3 {
		K = al
		L = b
		N = d
		O = am
		P = an
		Q = ao
		R = ap
		Y = k1
		S = aq
		T = ar
		goto b
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = k4
	k5 = 475
	if k4 == 0 {
		mb = al
		mc = b
		md = d
		me = am
		mf = an
		mg = ao
		mh = ap
		mi = k5
		mj = cB
		mk = aq
		ml = ar
		goto cf
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = k5
	S = aq
	T = ar
	goto b
az:
	if kw == 0 {
		goto cm
	}
	cx = 0
	al = t
	am = cx
	an = cx
	ao = cx
	ap = cx
	aq = cx
	ar = V
	goto J
E:
	nK = m.G1
	gu = *(*int32)(unsafe.Add(a, uint32(nK)+uint32(_consts[433])))
	nL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(nL)+72))
	if gv == 0 {
		goto cn
	}
	nM = m.T0[gv].(func(*base.Module, int32, int32) int32)(m, c, gu)
	a = m.M
	a1 = nM
co:
	if a1 == 0 {
		goto aA
	}
	gw = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < gw {
		goto aB
	}
	gx = gw + -1
	*(*int32)(unsafe.Add(a, uint32(a1))) = gx
	if gx != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
aB:
	nO = m.G5
	if a1 == nO {
		goto aC
	}
	gy = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gy {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gy + 1
cp:
	nP = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(nP)+uint32(_consts[433])))
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(nQ)+72))
	if gA == 0 {
		goto cq
	}
	nR = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	ay = nR
cr:
	gB = 457
	gC = 0
	if ay != 0 {
		goto cs
	}
	dy = 0
	dz = n
	dA = gB
	dB = gC
	goto o
b7:
	m4 = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	av = m4
	goto b8
b9:
	fr = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < fr {
		goto aD
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = fs
	if fs != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
aD:
	if fq == 0 {
		goto E
	}
	d4 = 0
	m5 = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(m5)+uint32(_consts[436])))
	ft = m.Env.PyDict_Contains(m, d, m6)
	a = m.M
	if !(d4 <= ft) {
		Z = d4
		aa = 451
		goto a
	}
	if ft != 1 {
		goto E
	}
	fu = 453
	m7 = m.G1
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[436])))
	D = Fn6569(m, d, m8)
	a = m.M
	if D == 0 {
		Z = d4
		aa = fu
		goto a
	}
	fv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fv {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fv + 1
ct:
	fw = m.G1
	m9 = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = m9
	na = *(*int32)(unsafe.Add(a, uint32(fw)+uint32(_consts[438])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	fx = 0
	aY = m.Env.PyObject_VectorcallMethod(m, na, b+144, int32(-2147483646), fx)
	a = m.M
	fy = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fy {
		goto L
	}
	d5 = fy + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = d5
	if d5 != 0 {
		fA = d5
		goto cu
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fz {
		goto L
	}
	fA = fz
cu:
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fB
	if fB != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
L:
	cT = 0
	if aY == cT {
		bN = fx
		bO = fu
		bP = cT
		bQ = cT
		bR = cT
		goto e
	}
	fC = 0
	nb = m.G1
	nc = *(*int32)(unsafe.Add(a, uint32(nb)+uint32(_consts[436])))
	nd = m.Env.PyDict_SetItem(m, d, nc, aY)
	a = m.M
	if !(fC <= nd) {
		bo = fC
		bp = aY
		bq = 453
		goto g
	}
	fD = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < fD {
		goto aE
	}
	fE = fD + -1
	*(*int32)(unsafe.Add(a, uint32(aY))) = fE
	if fE != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
aE:
	fF = m.G1
	ne = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[434])))
	d6 = *(*int32)(unsafe.Add(a, uint32(fF)+uint32(_consts[439])))
	nf = *(*int32)(unsafe.Add(a, uint32(d6)+12))
	bU = m.Env.X_PyDict_GetItem_KnownHash(m, ne, d6, nf)
	a = m.M
	if bU == 0 {
		goto cv
	}
	fG = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < fG {
		A = bU
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bU))) = fG + 1
	A = bU
aF:
	nj = m.G1
	fJ = *(*int32)(unsafe.Add(a, uint32(nj)+uint32(_consts[440])))
	nk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fK = *(*int32)(unsafe.Add(a, uint32(nk)+72))
	if fK == 0 {
		goto cw
	}
	nl = m.T0[fK].(func(*base.Module, int32, int32) int32)(m, c, fJ)
	a = m.M
	aw = nl
cx:
	fL = 454
	fM = 0
	if aw != 0 {
		goto cy
	}
	dy = 0
	dz = A
	dA = fL
	dB = fM
	goto o
cv:
	fH = m.Env.PyErr_Occurred(m)
	a = m.M
	if fH == 0 {
		goto cz
	}
	ng = m.G15
	nh = *(*int32)(unsafe.Add(a, uint32(ng)))
	ni = m.Env.PyErr_GivenExceptionMatches(m, fH, nh)
	a = m.M
	if ni == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cz:
	fI = Fn6335(m, d6)
	a = m.M
	if fI == 0 {
		goto I
	}
	A = fI
	goto aF
cw:
	nm = m.Env.PyObject_GetAttr(m, c, fJ)
	a = m.M
	aw = nm
	goto cx
cy:
	nn = m.G1
	fN = *(*int32)(unsafe.Add(a, uint32(nn)+uint32(_consts[441])))
	no = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(no)+72))
	if fO == 0 {
		goto cA
	}
	np = m.T0[fO].(func(*base.Module, int32, int32) int32)(m, c, fN)
	a = m.M
	aZ = np
cB:
	if aZ == 0 {
		dy = aw
		dz = A
		dA = fL
		dB = fM
		goto o
	}
	nr = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ns = m.G28
	if nr == ns {
		goto cC
	}
	a0 = 0
	fT = b + 144 | 4
	bV = A
	fU = -2147483645
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a0
	fV = 0
	k = Fn6326(m, bV, fT, fU, fV)
	a = m.M
	if a0 == fV {
		goto M
	}
	fW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < fW {
		goto M
	}
	fX = fW + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = fX
	if fX != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
M:
	fY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < fY {
		goto aG
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = fZ
	if fZ != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aG:
	f0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < f0 {
		goto aH
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = f1
	if f1 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
aH:
	f2 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < f2 {
		goto aI
	}
	f3 = f2 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = f3
	if f3 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
aI:
	if k == 0 {
		goto I
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	nt = m.G21
	if f4 == nt {
		goto cE
	}
	nu = m.G20
	if f4 != nu {
		goto cF
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if f5 != 2 {
		bW = f5
		goto aJ
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cU = *(*int32)(unsafe.Add(a, uint32(f6)))
	f7 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < f7 {
		f8 = f6
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(cU))) = f7 + 1
	nv = *(*int32)(unsafe.Add(a, uint32(k)+12))
	f8 = nv
cG:
	d9 = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	f9 = *(*int32)(unsafe.Add(a, uint32(d9)))
	if f9 <= 1073741823 {
		ec = d9
		gg = cU
		gh = f9
		goto aK
	}
	bX = d9
	bY = cU
aL:
	gi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gi {
		t = bX
		V = bY
		goto p
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gj
	if gj == 0 {
		gq = bX
		gr = bY
		gs = k
		goto aM
	}
	t = bX
	V = bY
p:
	nG = m.G11
	if t == nG {
		goto aN
	}
	nH = m.G12
	if t == nH {
		goto aN
	}
	nI = m.G5
	if t != nI {
		goto cH
	}
aN:
	nJ = m.G11
	kw = base.B2i32(t == nJ)
	goto az
cA:
	nq = m.Env.PyObject_GetAttr(m, c, fN)
	a = m.M
	aZ = nq
	goto cB
cC:
	d7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	d8 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	fP = *(*int32)(unsafe.Add(a, uint32(d8)))
	if 1073741823 < fP {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(d8))) = fP + 1
cI:
	fQ = *(*int32)(unsafe.Add(a, uint32(d7)))
	if 1073741823 < fQ {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(d7))) = fQ + 1
cJ:
	fR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < fR {
		goto aO
	}
	fS = fR + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = fS
	if fS != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
aO:
	a0 = d8
	fT = b + 144
	bV = d7
	fU = 4
	goto cD
aM:
	m.Env.X_Py_Dealloc(m, gs)
	a = m.M
	t = gq
	V = gr
	goto p
cK:
	gk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < gk {
		goto aP
	}
	gl = gk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = gl
	if gl != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aP:
	nD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(nD)+112))
	ax = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if ax != 0 {
		goto cL
	}
	k8 = 0
	goto au
aQ:
	bo = 0
	bp = k
	bq = 454
	goto g
cF:
	y = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if y != 0 {
		goto cK
	}
	goto aQ
aK:
	*(*int32)(unsafe.Add(a, uint32(ec))) = gh + 1
	bX = ec
	bY = gg
	goto aL
cM:
	cV = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ge = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < ge {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(cV))) = ge + 1
cN:
	eb = *(*int32)(unsafe.Add(a, uint32(k)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(eb)))
	if 1073741824 <= gf {
		bX = eb
		bY = cV
		goto aL
	}
	ec = eb
	gg = cV
	gh = gf
	goto aK
aJ:
	if bW < 3 {
		goto cO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 2
	nw = m.G1
	nx = m.G38
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	nz = m.Env.PyErr_Format(m, ny, nw+88972, b+64)
	a = m.M
	goto aQ
cE:
	ga = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if ga == 2 {
		goto cM
	}
	bW = ga
	goto aJ
cO:
	ea = 0
	gb = 454
	if bW < ea {
		bo = ea
		bp = k
		bq = gb
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	gc = m.G1
	if bW == 1 {
		goto cP
	}
	gd = 18628
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = gc + gd
	nA = m.G38
	nB = *(*int32)(unsafe.Add(a, uint32(nA)))
	nC = m.Env.PyErr_Format(m, nB, gc+37992, b+80)
	a = m.M
	bo = ea
	bp = k
	bq = gb
	goto g
cP:
	gd = 89434
	goto cQ
cL:
	bZ = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	if bZ == 0 {
		k8 = 1
		goto au
	}
	gm = 0
	nE = m.T0[ed].(func(*base.Module, int32) int32)(m, y)
	a = m.M
	nF = Fn6558(m, nE, 2)
	a = m.M
	if !(gm <= nF) {
		lJ = gm
		lK = y
		lL = ax
		lM = 454
		lN = bZ
		goto at
	}
	gn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < gn {
		t = bZ
		V = ax
		goto p
	}
	gp = gn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = gp
	if gp != 0 {
		t = bZ
		V = ax
		goto p
	}
	gq = bZ
	gr = ax
	gs = y
	goto aM
cH:
	gt = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if 0 <= gt {
		kw = gt
		goto az
	}
	k6 = 455
	goto aw
cn:
	nN = m.Env.PyObject_GetAttr(m, c, gu)
	a = m.M
	a1 = nN
	goto co
aA:
	Z = 0
	aa = 457
	goto a
aR:
	Z = 0
	aa = 463
	goto a
N:
	bN = eY
	bO = eZ
	bP = f
	bQ = e
	bR = 0
	goto e
aS:
	eY = eg
	eZ = 466
	goto N
aT:
	eX = 0
	lO = kr
	lP = ks
	lQ = eX
	lR = kt
	lS = f
	lT = e
	lU = eX
	lV = ku
	lW = kv
	lX = eX
	goto as
aU:
	kn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < kn {
		goto aV
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ko
	if ko != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
aV:
	p2 = Fn6559(m)
	a = m.M
	if p2 != 0 {
		goto cR
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = km
	kp = m.G1
	if aC != 0 {
		goto cS
	}
	kq = 18628
cT:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kp + kq
	p3 = m.G38
	p4 = *(*int32)(unsafe.Add(a, uint32(p3)))
	p5 = m.Env.PyErr_Format(m, p4, kp+37992, b+32)
	a = m.M
cR:
	bj = 0
	br = bj
	bs = bj
	bt = bj
	bu = aC
	bv = f
	bw = e
	bx = bj
	by = 466
	bz = bj
	bA = bj
	bB = 0
	goto m
O:
	bN = h
	bO = eW
	bP = f
	bQ = e
	bR = g
	goto e
h:
	if a9 == 0 {
		goto cU
	}
	lx = a8
	dx = a9
	ly = bh
	lz = bf
	lA = bb
	lB = ba
	lC = bc
	lD = bd
	lE = be
	lF = bg
	lG = bi
	goto cc
aC:
	n1 = m.G1
	gO = *(*int32)(unsafe.Add(a, uint32(n1)+uint32(_consts[433])))
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gP = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	if gP == 0 {
		goto cV
	}
	n3 = m.T0[gP].(func(*base.Module, int32, int32) int32)(m, c, gO)
	a = m.M
	a2 = n3
cW:
	if a2 != 0 {
		goto cX
	}
	Z = 0
	aa = 458
	goto a
cq:
	nS = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	ay = nS
	goto cr
cs:
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[442])))
	b0 = m.Env.PyNumber_Add(m, ay, nU)
	a = m.M
	if b0 == 0 {
		dy = ay
		dz = n
		dA = gB
		dB = gC
		goto o
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < gD {
		goto aW
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = gE
	if gE != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b0
	nV = m.G1
	nW = *(*int32)(unsafe.Add(a, uint32(nV)+uint32(_consts[443])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = n
	E = m.Env.PyObject_VectorcallMethod(m, nW, b+144, int32(-2147483646), int32(0))
	a = m.M
	gF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gF {
		goto aX
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = gG
	if gG != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aX:
	gH = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < gH {
		goto aY
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = gI
	if gI != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
aY:
	if E == 0 {
		goto aA
	}
	nX = m.G11
	if E == nX {
		goto aZ
	}
	nY = m.G12
	if E == nY {
		goto aZ
	}
	nZ = m.G5
	if E != nZ {
		goto cY
	}
aZ:
	n0 = m.G11
	gL = base.B2i32(E == n0)
cZ:
	gM = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < gM {
		goto a0
	}
	gN = gM + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = gN
	if gN != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
a0:
	if gL != 0 {
		goto aC
	}
	az = 0
	al = az
	am = az
	an = az
	ao = az
	ap = az
	aq = az
	ar = az
	goto J
cY:
	gJ = 0
	gK = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if gJ <= gK {
		gL = gK
		goto cZ
	}
	ah = 0
	a8 = ah
	a9 = E
	ba = ah
	bb = ah
	bc = 457
	bd = ah
	be = ah
	bf = gJ
	bg = ah
	bh = ah
	bi = ah
	goto h
cV:
	n4 = m.Env.PyObject_GetAttr(m, c, gO)
	a = m.M
	a2 = n4
	goto cW
cX:
	gQ = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < gQ {
		goto a1
	}
	gR = gQ + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = gR
	if gR != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
a1:
	n5 = m.G5
	if a2 != n5 {
		goto c0
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < gS {
		f = n
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = gS + 1
	f = n
a2:
	oc = m.G1
	od = *(*int32)(unsafe.Add(a, uint32(oc)+uint32(_consts[436])))
	g5 = m.Env.PyDict_GetItemWithError(m, d, od)
	a = m.M
	if g5 != 0 {
		e = g5
		goto a3
	}
	oe = m.G5
	of = m.Env.PyErr_Occurred(m)
	a = m.M
	if of == 0 {
		e = oe
		goto a3
	}
	mp = 0
	mq = 464
	mr = f
	goto b3
a4:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if hZ != 0 {
		goto c1
	}
	if 1073741823 < aD {
		goto a5
	}
	h0 = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = h0
	if h0 != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
a5:
	h1 = 0
	ai = m.Env.PyList_New(m, h1)
	a = m.M
	if ai == h1 {
		eW = hW
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		p = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9 + 1
	if b9 == 1073741823 {
		p = ai
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = b9
	if b9 == 0 {
		ep = ai
		goto a6
	}
	p = ai
d:
	h2 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	o2 = m.G20
	if h2 == o2 {
		goto c2
	}
	o3 = m.G21
	if h2 != o3 {
		goto c3
	}
c2:
	h3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h3 <= 1073741823 {
		goto c4
	}
	c5 = 0
	i = p
	ca = 0
P:
	er = b + 148
	ia = 0
	G = ia
	H = c5
	s = ia
q:
	if ca != 0 {
		goto c5
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	o7 = m.G20
	ib = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if o6 != o7 {
		goto c6
	}
	if ib <= H {
		goto r
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	es = *(*int32)(unsafe.Add(a, uint32(o8+H<<2)))
	ic = *(*int32)(unsafe.Add(a, uint32(es)))
	if ic < 1073741824 {
		ie = ic
		eu = es
		goto a7
	}
	ev = es
a8:
	cb = H + 1
	u = ev
c7:
	if G == 0 {
		goto Q
	}
	ik = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ik {
		goto Q
	}
	il = ik + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = il
	if il != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
Q:
	I = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	pc = *(*int32)(unsafe.Add(a, uint32(I)+92))
	ex = pc
c8:
	aE = *(*int32)(unsafe.Add(a, uint32(ex)))
	if aE == 0 {
		goto c9
	}
	pd = m.G5
	if aE != pd {
		goto da
	}
c9:
	im = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	if im != 0 {
		ex = im
		goto c8
	}
	ey = 0
	c6 = ey
	v = ey
	w = ey
db:
	pf = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(pf)+uint32(_consts[444])))
	pg = *(*int32)(unsafe.Add(a, uint32(u)+4))
	iq = *(*int32)(unsafe.Add(a, uint32(pg)+72))
	if iq == 0 {
		goto dc
	}
	ph = m.T0[iq].(func(*base.Module, int32, int32) int32)(m, u, ip)
	a = m.M
	B = ph
dd:
	ir = 471
	if B == 0 {
		dk = ir
		C = s
		goto R
	}
	pj = m.G5
	if h != pj {
		goto de
	}
	pk = m.G1
	pl = m.G13
	pm = *(*int32)(unsafe.Add(a, uint32(pl)))
	m.Env.PyErr_SetString(m, pm, pk+48097)
	a = m.M
df:
	ck = B
	df = 471
	dg = s
	dh = 0
a9:
	jy = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < jy {
		goto ba
	}
	jz = jy + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = jz
	if jz != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
ba:
	if dh == 0 {
		dk = df
		C = dg
		goto R
	}
	cl = df
	cm = dg
	cn = dh
bb:
	jA = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < jA {
		di = cl
		dj = cm
		goto S
	}
	jB = jA + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = jB
	if jB != 0 {
		di = cl
		dj = cm
		goto S
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
	di = cl
	dj = cm
S:
	dk = di
	C = dj
R:
	aj = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = 0
	if aj != 0 {
		goto dg
	}
	jC = 0
	j = jC
	J = jC
T:
	jF = m.G1
	pI = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[434])))
	eJ = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[435])))
	pJ = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	cq = m.Env.X_PyDict_GetItem_KnownHash(m, pI, eJ, pJ)
	a = m.M
	if cq == 0 {
		goto dh
	}
	jG = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < jG {
		q = cq
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(cq))) = jG + 1
	q = cq
bc:
	if j == q {
		dm = 1
		goto U
	}
	pN = *(*int32)(unsafe.Add(a, uint32(j)+4))
	pO = *(*int32)(unsafe.Add(a, uint32(pN)+84))
	if -1 < pO {
		goto V
	}
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if pP&64 == 0 {
		goto V
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	jJ = *(*int32)(unsafe.Add(a, uint32(pQ)+84))
	if -1 < jJ {
		goto bd
	}
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+87)))
	if pR&64 == 0 {
		goto bd
	}
	jK = 1
	if j == q {
		cr = jK
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eK == 0 {
		goto di
	}
	jL = *(*int32)(unsafe.Add(a, uint32(eK)+8))
	if 1 <= jL {
		goto dj
	}
	jP = 0
dk:
	dm = jP
U:
	jX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < jX {
		goto be
	}
	jY = jX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = jY
	if jY != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
be:
	if aj == 0 {
		goto bf
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if p0 == J {
		goto bf
	}
	p1 = m.Env.PyException_SetTraceback(m, aj, J)
	a = m.M
bf:
	dn = *(*int32)(unsafe.Add(a, uint32(I)+88))
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = aj
	if dn == 0 {
		goto W
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < jZ {
		goto W
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = j0
	if j0 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
W:
	if j == 0 {
		goto X
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < j1 {
		goto X
	}
	j2 = j1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = j2
	if j2 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	if J == 0 {
		goto Y
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < j3 {
		goto Y
	}
	j4 = j3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = j4
	if j4 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
Y:
	if dm != 0 {
		goto dl
	}
	eV = 0
	ct = eV
	cu = dk
	cv = eV
	cw = eV
dm:
	kf = *(*int32)(unsafe.Add(a, uint32(I)+92))
	dq = *(*int32)(unsafe.Add(a, uint32(kf)))
	*(*int32)(unsafe.Add(a, uint32(kf))) = c6
	if dq == 0 {
		goto Z
	}
	kg = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < kg {
		goto Z
	}
	kh = kg + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = kh
	if kh != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
Z:
	if v == 0 {
		goto aa
	}
	ki = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ki {
		goto aa
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kj
	if kj != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aa:
	if w == 0 {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	kk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kk {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = kl
	if kl != 0 {
		a8 = h
		a9 = ct
		ba = g
		bb = e
		bc = cu
		bd = cv
		be = C
		bf = cw
		bg = i
		bh = u
		bi = f
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	a8 = h
	a9 = ct
	ba = g
	bb = e
	bc = cu
	bd = cv
	be = C
	bf = cw
	bg = i
	bh = u
	bi = f
	goto h
bg:
	oX = *(*int32)(unsafe.Add(a, uint32(gY)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = oX
	oY = m.G1
	oZ = m.G13
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)))
	o1 = m.Env.PyErr_Format(m, o0, oY+52105, b+48)
	a = m.M
	goto aR
c0:
	n6 = m.G1
	gT = *(*int32)(unsafe.Add(a, uint32(n6)+uint32(_consts[433])))
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(n7)+72))
	if gU == 0 {
		goto dn
	}
	n8 = m.T0[gU].(func(*base.Module, int32, int32) int32)(m, c, gT)
	a = m.M
	aA = n8
do:
	if aA == 0 {
		goto aR
	}
	gV = m.Env.PyObject_Size(m, aA)
	a = m.M
	if gV != -1 {
		goto dp
	}
	bo = 0
	bp = aA
	bq = 463
	goto g
dn:
	n9 = m.Env.PyObject_GetAttr(m, c, gT)
	a = m.M
	aA = n9
	goto do
dp:
	gW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < gW {
		goto bh
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = gX
	if gX != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
bh:
	gY = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ee = *(*int32)(unsafe.Add(a, uint32(gY)+56))
	if ee == 0 {
		goto bg
	}
	oa = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	if oa == 0 {
		goto bg
	}
	ef = 463
	cW = 0
	b1 = m.Env.PyLong_FromSsize_t(m, gV+1)
	a = m.M
	if b1 == cW {
		Z = cW
		aa = ef
		goto a
	}
	gZ = m.G5
	b2 = m.Env.PySlice_New(m, b1, gZ, gZ)
	a = m.M
	g0 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < g0 {
		goto bi
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = g1
	if g1 != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
bi:
	if b2 == 0 {
		Z = cW
		aa = ef
		goto a
	}
	ob = *(*int32)(unsafe.Add(a, uint32(ee)+4))
	g2 = m.T0[ob].(func(*base.Module, int32, int32) int32)(m, n, b2)
	a = m.M
	g3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < g3 {
		goto bj
	}
	g4 = g3 + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = g4
	if g4 != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
bj:
	cX = 0
	if g2 == cX {
		bN = cW
		bO = ef
		bP = cX
		bQ = cX
		bR = cX
		goto e
	}
	f = g2
	goto a2
a3:
	g6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g6 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g6 + 1
dq:
	eg = 0
	g7 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[436])))
	oh = *(*int32)(unsafe.Add(a, uint32(g7)+uint32(_consts[445])))
	oi = m.Env.PyDict_SetItem(m, d, og, oh)
	a = m.M
	if !(eg <= oi) {
		eY = eg
		eZ = 465
		goto N
	}
	g8 = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[434])))
	eh = *(*int32)(unsafe.Add(a, uint32(g8)+uint32(_consts[439])))
	ok = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	b3 = m.Env.X_PyDict_GetItem_KnownHash(m, oj, eh, ok)
	a = m.M
	if b3 == 0 {
		goto dr
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < g9 {
		F = b3
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b3))) = g9 + 1
	F = b3
bk:
	oo = m.G1
	hc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[440])))
	op = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(op)+72))
	if hd == 0 {
		goto ds
	}
	oq = m.T0[hd].(func(*base.Module, int32, int32) int32)(m, c, hc)
	a = m.M
	aB = oq
dt:
	if aB != 0 {
		goto du
	}
	hg = 0
dv:
	kr = 0
	ks = hg
	kt = F
	ku = 466
	kv = 0
	goto aT
dr:
	ha = m.Env.PyErr_Occurred(m)
	a = m.M
	if ha == 0 {
		goto dw
	}
	ol = m.G15
	om = *(*int32)(unsafe.Add(a, uint32(ol)))
	on = m.Env.PyErr_GivenExceptionMatches(m, ha, om)
	a = m.M
	if on == 0 {
		goto aS
	}
	m.Env.PyErr_Clear(m)
	a = m.M
dw:
	hb = Fn6335(m, eh)
	a = m.M
	if hb == 0 {
		goto aS
	}
	F = hb
	goto bk
ds:
	or = m.Env.PyObject_GetAttr(m, c, hc)
	a = m.M
	aB = or
	goto dt
dx:
	ow = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ox = m.G28
	if ow == ox {
		goto dy
	}
	hl = b + 144 | 4
	b4 = F
	hm = -2147483645
	a4 = 0
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = a3
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a4
	hn = 0
	l = Fn6326(m, b4, hl, hm, hn)
	a = m.M
	if a4 == hn {
		goto ab
	}
	ho = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < ho {
		goto ab
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(a4))) = hp
	if hp != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
ab:
	hq = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < hq {
		goto bl
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = hr
	if hr != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
bl:
	hs = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < hs {
		goto bm
	}
	ht = hs + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = ht
	if ht != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
bm:
	hu = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < hu {
		goto bn
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = hv
	if hv != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
bn:
	if l != 0 {
		goto dA
	}
	eY = 0
	eZ = 466
	goto N
du:
	os = m.G1
	he = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[441])))
	ot = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hf = *(*int32)(unsafe.Add(a, uint32(ot)+72))
	if hf == 0 {
		goto dB
	}
	ou = m.T0[hf].(func(*base.Module, int32, int32) int32)(m, c, he)
	a = m.M
	a3 = ou
dC:
	if a3 != 0 {
		goto dx
	}
	hg = aB
	goto dv
dB:
	ov = m.Env.PyObject_GetAttr(m, c, he)
	a = m.M
	a3 = ov
	goto dC
dy:
	ei = *(*int32)(unsafe.Add(a, uint32(F)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(F)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(ej)))
	if 1073741823 < hh {
		goto dD
	}
	*(*int32)(unsafe.Add(a, uint32(ej))) = hh + 1
dD:
	hi = *(*int32)(unsafe.Add(a, uint32(ei)))
	if 1073741823 < hi {
		goto dE
	}
	*(*int32)(unsafe.Add(a, uint32(ei))) = hi + 1
dE:
	hj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < hj {
		goto bo
	}
	hk = hj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = hk
	if hk != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
bo:
	hl = b + 144
	b4 = ei
	hm = 4
	a4 = ej
	goto dz
dA:
	hw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	oy = m.G21
	if hw == oy {
		goto dF
	}
	oz = m.G20
	if hw != oz {
		goto dG
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hx != 2 {
		b5 = hx
		goto bp
	}
	hy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cY = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < hz {
		hA = hy
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(cY))) = hz + 1
	oA = *(*int32)(unsafe.Add(a, uint32(l)+12))
	hA = oA
dH:
	ek = *(*int32)(unsafe.Add(a, uint32(hA)+4))
	hB = *(*int32)(unsafe.Add(a, uint32(ek)))
	if hB <= 1073741823 {
		en = ek
		hI = hB
		hJ = cY
		goto bq
	}
	b6 = ek
	b7 = cY
br:
	hK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hK {
		h = b6
		g = b7
		goto s
	}
	hL = hK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hL
	if hL == 0 {
		hR = b6
		hS = l
		hT = b7
		goto bs
	}
	h = b6
	g = b7
s:
	oL = m.G5
	if e == oL {
		goto bt
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[436])))
	oO = m.Env.PyObject_SetItem(m, h, oN, e)
	a = m.M
	if 0 <= oO {
		goto bt
	}
	eW = 468
	goto O
bs:
	m.Env.X_Py_Dealloc(m, hS)
	a = m.M
	h = hR
	g = hT
	goto s
dI:
	hM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hM {
		goto bu
	}
	hN = hM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hN
	if hN != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
bu:
	oI = *(*int32)(unsafe.Add(a, uint32(z)+4))
	eo = *(*int32)(unsafe.Add(a, uint32(oI)+112))
	aC = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if aC != 0 {
		goto dJ
	}
	km = 0
	goto aU
bv:
	ds = 0
	dt = l
	du = e
	dv = 466
	dw = f
	goto F
dG:
	z = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if z != 0 {
		goto dI
	}
	goto bv
bq:
	*(*int32)(unsafe.Add(a, uint32(en))) = hI + 1
	b6 = en
	b7 = hJ
	goto br
dK:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < hG {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(cZ))) = hG + 1
dL:
	em = *(*int32)(unsafe.Add(a, uint32(l)+20))
	hH = *(*int32)(unsafe.Add(a, uint32(em)))
	if 1073741824 <= hH {
		b6 = em
		b7 = cZ
		goto br
	}
	en = em
	hI = hH
	hJ = cZ
	goto bq
bp:
	if b5 < 3 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	oB = m.G1
	oC = m.G38
	oD = *(*int32)(unsafe.Add(a, uint32(oC)))
	oE = m.Env.PyErr_Format(m, oD, oB+88972, b)
	a = m.M
	goto bv
dF:
	hC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hC == 2 {
		goto dK
	}
	b5 = hC
	goto bp
dM:
	el = 0
	hD = 466
	if b5 < el {
		ds = el
		dt = l
		du = e
		dv = hD
		dw = f
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b5
	hE = m.G1
	if b5 == 1 {
		goto dN
	}
	hF = 18628
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hE + hF
	oF = m.G38
	oG = *(*int32)(unsafe.Add(a, uint32(oF)))
	oH = m.Env.PyErr_Format(m, oG, hE+37992, b+16)
	a = m.M
	ds = el
	dt = l
	du = e
	dv = hD
	dw = f
	goto F
dN:
	hF = 89434
	goto dO
dJ:
	b8 = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	if b8 == 0 {
		km = 1
		goto aU
	}
	hO = 0
	oJ = m.T0[eo].(func(*base.Module, int32) int32)(m, z)
	a = m.M
	oK = Fn6558(m, oJ, 2)
	a = m.M
	if !(hO <= oK) {
		kr = b8
		ks = z
		kt = aC
		ku = 466
		kv = hO
		goto aT
	}
	hP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hP {
		h = b8
		g = aC
		goto s
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hQ
	if hQ != 0 {
		h = b8
		g = aC
		goto s
	}
	hR = b8
	hS = z
	hT = aC
	goto bs
bt:
	oP = m.G1
	hU = *(*int32)(unsafe.Add(a, uint32(oP)+uint32(_consts[446])))
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(oQ)+72))
	if hV == 0 {
		goto dP
	}
	oR = m.T0[hV].(func(*base.Module, int32, int32) int32)(m, c, hU)
	a = m.M
	o = oR
dQ:
	hW = 469
	if o == 0 {
		eW = hW
		goto O
	}
	oT = m.G11
	if o == oT {
		goto bw
	}
	oU = m.G12
	if o == oU {
		goto bw
	}
	oV = m.G5
	if o != oV {
		goto dR
	}
bw:
	oW = m.G11
	hZ = base.B2i32(o == oW)
	goto a4
dP:
	oS = m.Env.PyObject_GetAttr(m, c, hU)
	a = m.M
	o = oS
	goto dQ
dR:
	hX = 0
	hY = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if hX <= hY {
		hZ = hY
		goto a4
	}
	c0 = 0
	bC = h
	bD = o
	bE = c0
	bF = c0
	bG = f
	bH = e
	bI = g
	bJ = 469
	bK = hX
	bL = c0
	bM = c0
	goto n
a6:
	m.Env.X_Py_Dealloc(m, ep)
	a = m.M
	p = ep
	goto d
c1:
	if 1073741823 < aD {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	if aD == 1073741823 {
		p = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		p = o
		goto d
	}
	ep = o
	goto a6
bx:
	if 1073741823 < eq {
		c5 = c2
		i = c3
		ca = c4
		goto P
	}
	h9 = eq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = h9
	if h9 != 0 {
		c5 = c2
		i = c3
		ca = c4
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c5 = c2
	i = c3
	ca = c4
	goto P
c3:
	h6 = 469
	h7 = 0
	c1 = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if c1 != 0 {
		goto dS
	}
	lf = h
	lg = p
	lh = h7
	li = e
	lj = g
	lk = h6
	ll = f
	goto ca
c4:
	h4 = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = h4
	h5 = 0
	eq = h4
	c2 = h5
	c3 = p
	c4 = h5
	goto bx
dS:
	o4 = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(o4)+112))
	if h8 == 0 {
		ln = h
		lo = p
		lp = h7
		lq = e
		lr = g
		ls = h6
		lt = 0
		lu = c1
		lv = f
		goto cb
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(p)))
	eq = o5
	c2 = -1
	c3 = c1
	c4 = h8
	goto bx
r:
	ii = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ii {
		goto by
	}
	ij = ii + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ij
	if ij != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
by:
	al = h
	am = G
	an = f
	ao = e
	ap = g
	aq = s
	ar = 0
	goto J
c5:
	ig = m.T0[ca].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if ig != 0 {
		cb = H
		u = ig
		goto c7
	}
	ih = m.Env.PyErr_Occurred(m)
	a = m.M
	if ih == 0 {
		goto r
	}
	o9 = m.G37
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = Fn6364(m, ih, pa)
	a = m.M
	if pb != 0 {
		goto dT
	}
	ew = 0
	dO = h
	dP = i
	dQ = ew
	dR = G
	dS = f
	dT = e
	dU = g
	dV = 469
	dW = ew
	dX = s
	dY = ew
	goto ce
a7:
	*(*int32)(unsafe.Add(a, uint32(eu))) = ie + 1
	ev = eu
	goto a8
c6:
	if ib <= H {
		goto r
	}
	et = *(*int32)(unsafe.Add(a, uint32(i+16+H<<2)))
	id = *(*int32)(unsafe.Add(a, uint32(et)))
	if 1073741823 < id {
		ev = et
		goto a8
	}
	ie = id
	eu = et
	goto a7
dT:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
da:
	in = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < in {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = in + 1
dU:
	ez = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	io = *(*int32)(unsafe.Add(a, uint32(ez)))
	if 1073741823 < io {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(ez))) = io + 1
dV:
	pe = m.Env.PyException_GetTraceback(m, aE)
	a = m.M
	c6 = aE
	v = ez
	w = pe
	goto db
dc:
	pi = m.Env.PyObject_GetAttr(m, u, ip)
	a = m.M
	B = pi
	goto dd
ac:
	di = 472
	dj = r
	goto S
t:
	ab = h
	U = b
	at = d
	au = i7
	ac = u
	ad = f
	ae = e
	af = g
	ag = r
	goto f
bz:
	pq = *(*int32)(unsafe.Add(a, uint32(B)+4))
	pr = m.G28
	if pq == pr {
		goto dW
	}
	cd = B
	a5 = 0
	iy = -2147483647
	iz = er
dX:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a5
	r = m.Env.PyObject_VectorcallDict(m, cd, iz, iy, cc)
	a = m.M
	if a5 == 0 {
		goto ad
	}
	iA = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < iA {
		goto ad
	}
	iB = iA + -1
	*(*int32)(unsafe.Add(a, uint32(a5))) = iB
	if iB != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
ad:
	iC = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < iC {
		goto bA
	}
	iD = iC + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = iD
	if iD != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
bA:
	iE = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < iE {
		goto bB
	}
	iF = iE + -1
	*(*int32)(unsafe.Add(a, uint32(cd))) = iF
	if iF != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, cd)
	a = m.M
bB:
	if r == 0 {
		dk = ir
		C = s
		goto R
	}
	if s == 0 {
		goto ae
	}
	iG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < iG {
		goto ae
	}
	iH = iG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = iH
	if iH != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
ae:
	iI = m.G1
	ps = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[434])))
	eD = *(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[447])))
	pt = *(*int32)(unsafe.Add(a, uint32(eD)+12))
	ce = m.Env.X_PyDict_GetItem_KnownHash(m, ps, eD, pt)
	a = m.M
	if ce == 0 {
		goto dY
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < iJ {
		x = ce
		goto bC
	}
	*(*int32)(unsafe.Add(a, uint32(ce))) = iJ + 1
	x = ce
bC:
	iM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iM {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = iM + 1
dZ:
	iN = m.G1
	px = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[437])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = px
	py = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[448])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = g
	aF = m.Env.PyObject_VectorcallMethod(m, py, b+144, int32(-2147483646), int32(0))
	a = m.M
	iO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < iO {
		goto bD
	}
	iP = iO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = iP
	if iP != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bD:
	if aF != 0 {
		goto d0
	}
	cl = 472
	cm = r
	cn = x
	goto bb
d1:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = h
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = eA
	pp = m.G9
	it = Fn6326(m, pp, er, -2147483647, eA)
	a = m.M
	if it != 0 {
		cc = it
		goto bz
	}
	ck = B
	df = 471
	dg = s
	dh = eA
	goto a9
de:
	pn = *(*int32)(unsafe.Add(a, uint32(h)+4))
	po = m.G9
	if pn != po {
		goto d1
	}
	is = m.Env.PyDict_Copy(m, h)
	a = m.M
	if is != 0 {
		cc = is
		goto bz
	}
	goto df
dW:
	eB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eC = *(*int32)(unsafe.Add(a, uint32(B)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(eC)))
	if 1073741823 < iu {
		goto d2
	}
	*(*int32)(unsafe.Add(a, uint32(eC))) = iu + 1
d2:
	iv = *(*int32)(unsafe.Add(a, uint32(eB)))
	if 1073741823 < iv {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(eB))) = iv + 1
d3:
	iw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < iw {
		goto bE
	}
	ix = iw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ix
	if ix != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bE:
	cd = eB
	a5 = eC
	iy = 2
	iz = b + 144
	goto dX
dY:
	iK = m.Env.PyErr_Occurred(m)
	a = m.M
	if iK == 0 {
		goto d4
	}
	pu = m.G15
	pv = *(*int32)(unsafe.Add(a, uint32(pu)))
	pw = m.Env.PyErr_GivenExceptionMatches(m, iK, pv)
	a = m.M
	if pw == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
d4:
	iL = Fn6335(m, eD)
	a = m.M
	if iL == 0 {
		goto ac
	}
	x = iL
	goto bC
d0:
	pz = *(*int32)(unsafe.Add(a, uint32(r)+4))
	pA = m.G10
	if pz != pA {
		goto d5
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < iQ {
		aG = r
		goto bF
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = iQ + 1
	aG = r
bF:
	W = m.Env.PyNumber_Add(m, aF, aG)
	a = m.M
	if W != 0 {
		goto d6
	}
	eG = 0
	eH = aF
	c8 = aG
	eI = x
d7:
	jr = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < jr {
		goto bG
	}
	js = jr + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = js
	if js != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bG:
	if W == 0 {
		cf = eG
		cg = eH
		ch = eI
		goto af
	}
	c9 = eG
	da = eH
	db = eI
d8:
	jt = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < jt {
		cf = c9
		cg = da
		ch = db
		goto af
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ju
	if ju != 0 {
		cf = c9
		cg = da
		ch = db
		goto af
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	cf = c9
	cg = da
	ch = db
af:
	if cg == 0 {
		ci = cf
		cj = ch
		goto ag
	}
	dc = cf
	dd = cg
	de = ch
d9:
	jv = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < jv {
		ci = dc
		cj = de
		goto ag
	}
	jw = jv + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = jw
	if jw != 0 {
		ci = dc
		cj = de
		goto ag
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
	ci = dc
	cj = de
ag:
	jx = 472
	if ci == 0 {
		cl = jx
		cm = r
		cn = cj
		goto bb
	}
	ck = ci
	df = jx
	dg = r
	dh = cj
	goto a9
d5:
	iR = 0
	iS = m.Env.PyObject_Str(m, r)
	a = m.M
	if iS == iR {
		dc = iR
		dd = aF
		de = x
		goto d9
	}
	aG = iS
	goto bF
d6:
	iT = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < iT {
		goto bH
	}
	iU = iT + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = iU
	if iU != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
bH:
	iV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < iV {
		goto bI
	}
	iW = iV + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = iW
	if iW != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
bI:
	pB = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[449])))
	pC = *(*int32)(unsafe.Add(a, uint32(r)+4))
	iY = *(*int32)(unsafe.Add(a, uint32(pC)+72))
	if iY == 0 {
		goto ea
	}
	pD = m.T0[iY].(func(*base.Module, int32, int32) int32)(m, r, iX)
	a = m.M
	aH = pD
eb:
	if aH != 0 {
		goto ec
	}
	iZ = 0
	c9 = iZ
	da = iZ
	db = x
	goto d8
ea:
	pE = m.Env.PyObject_GetAttr(m, r, iX)
	a = m.M
	aH = pE
	goto eb
ec:
	pF = *(*int32)(unsafe.Add(a, uint32(x)+4))
	pG = m.G28
	if pF == pG {
		goto ed
	}
	aI = 0
	i4 = -2147483648
	a6 = x
	i5 = er
ee:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aI
	pH = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(pH)+uint32(_consts[450])))
	if aJ == 0 {
		goto ef
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < i6 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i6 + 1
eg:
	i7 = m.Env.PyObject_Vectorcall(m, a6, i5, i4, aJ)
	a = m.M
	if aI == 0 {
		goto ah
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < i8 {
		goto ah
	}
	i9 = i8 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = i9
	if i9 != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
ah:
	ja = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ja {
		goto bJ
	}
	jb = ja + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = jb
	if jb != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
bJ:
	jc = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < jc {
		goto bK
	}
	jd = jc + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = jd
	if jd != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
bK:
	je = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < je {
		goto bL
	}
	jf = je + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = jf
	if jf != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
bL:
	jg = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < jg {
		goto bM
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = jh
	if jh != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
bM:
	if i7 == 0 {
		goto ac
	}
	ji = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ji {
		goto bN
	}
	jj = ji + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = jj
	if jj != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
bN:
	jk = *(*int32)(unsafe.Add(a, uint32(I)+92))
	c7 = *(*int32)(unsafe.Add(a, uint32(jk)))
	*(*int32)(unsafe.Add(a, uint32(jk))) = c6
	if c7 == 0 {
		goto ai
	}
	jl = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < jl {
		goto ai
	}
	jm = jl + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = jm
	if jm != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
ai:
	if v == 0 {
		goto aj
	}
	jn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < jn {
		goto aj
	}
	jo = jn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = jo
	if jo != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
aj:
	if w == 0 {
		goto t
	}
	jp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < jp {
		goto t
	}
	jq = jp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = jq
	if jq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto t
ed:
	eE = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eF = *(*int32)(unsafe.Add(a, uint32(x)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(eF)))
	if 1073741823 < i0 {
		goto eh
	}
	*(*int32)(unsafe.Add(a, uint32(eF))) = i0 + 1
eh:
	i1 = *(*int32)(unsafe.Add(a, uint32(eE)))
	if 1073741823 < i1 {
		goto ei
	}
	*(*int32)(unsafe.Add(a, uint32(eE))) = i1 + 1
ei:
	i2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < i2 {
		goto bO
	}
	i3 = i2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = i3
	if i3 != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
bO:
	aI = eF
	i4 = 1
	a6 = eE
	i5 = b + 144
	goto ee
ef:
	eG = aI
	eH = 0
	c8 = aH
	eI = a6
	goto d7
dg:
	co = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	jD = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < jD {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = jD + 1
ej:
	cp = *(*int32)(unsafe.Add(a, uint32(aj)+20))
	if cp == 0 {
		j = co
		J = 0
		goto T
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < jE {
		j = co
		J = cp
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(cp))) = jE + 1
	j = co
	J = cp
	goto T
dh:
	jH = m.Env.PyErr_Occurred(m)
	a = m.M
	if jH == 0 {
		goto ek
	}
	pK = m.G15
	pL = *(*int32)(unsafe.Add(a, uint32(pK)))
	pM = m.Env.PyErr_GivenExceptionMatches(m, jH, pL)
	a = m.M
	if pM == 0 {
		goto el
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ek:
	jI = Fn6335(m, eJ)
	a = m.M
	if jI != 0 {
		q = jI
		goto bc
	}
el:
	ct = j
	cu = 473
	cv = aj
	cw = J
	goto dm
V:
	pZ = m.Env.PyErr_GivenExceptionMatches(m, j, q)
	a = m.M
	dm = pZ
	goto U
bd:
	if jJ&67108864 == 0 {
		goto V
	}
	eO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if 1 <= eO {
		goto em
	}
	eU = 0
bP:
	dm = eU
	goto U
i:
	jP = cr
	goto dk
di:
	eN = j
en:
	if eN == 0 {
		goto eo
	}
	jO = *(*int32)(unsafe.Add(a, uint32(eN)+128))
	if jO != q {
		eN = jO
		goto en
	}
	cr = jK
	goto i
dj:
	eL = eK + 16
	eM = jL + -1
ep:
	jM = *(*int32)(unsafe.Add(a, uint32(eL)))
	jN = base.B2i32(jM == q)
	if jM == q {
		cr = jN
		goto i
	}
	if eM != 0 {
		eL = eL + 4
		eM = eM + -1
		goto ep
	}
	cr = jN
	goto i
eo:
	pS = m.G18
	cr = base.B2i32(q == pS)
	goto i
em:
	eP = q + 16
	jQ = eO
eq:
	pT = *(*int32)(unsafe.Add(a, uint32(eP)))
	if j == pT {
		goto er
	}
	jR = jQ + -1
	if jR != 0 {
		eP = eP + 4
		jQ = jR
		goto eq
	}
	eQ = 0
es:
	a7 = *(*int32)(unsafe.Add(a, uint32(q+16+eQ<<2)))
	pU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+84))
	if -1 < pV {
		goto j
	}
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(a7)+87)))
	if pW&64 == 0 {
		goto j
	}
	dl = 1
	if j == a7 {
		cs = dl
		goto k
	}
	eR = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if eR == 0 {
		goto et
	}
	jS = *(*int32)(unsafe.Add(a, uint32(eR)+8))
	if jS < 1 {
		goto j
	}
	eS = eR + 16
	jT = jS
eu:
	pX = *(*int32)(unsafe.Add(a, uint32(eS)))
	if pX == a7 {
		cs = dl
		goto k
	}
	jU = jT + -1
	if jU == 0 {
		goto j
	}
	eS = eS + 4
	jT = jU
	goto eu
er:
	eU = 1
	goto bP
k:
	eU = cs
	goto bP
ev:
	cs = 0
	goto k
j:
	jW = eQ + 1
	if jW != eO {
		eQ = jW
		goto es
	}
	goto ev
et:
	eT = j
ew:
	if eT == 0 {
		goto ex
	}
	jV = *(*int32)(unsafe.Add(a, uint32(eT)+128))
	if jV != a7 {
		eT = jV
		goto ew
	}
	cs = dl
	goto k
ex:
	pY = m.G18
	if a7 == pY {
		cs = dl
		goto k
	}
	goto j
dl:
	do = *(*int32)(unsafe.Add(a, uint32(I)+88))
	j5 = 0
	*(*int32)(unsafe.Add(a, uint32(I)+88)) = j5
	if do == j5 {
		goto ak
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < j6 {
		goto ak
	}
	j7 = j6 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = j7
	if j7 != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
ak:
	j8 = *(*int32)(unsafe.Add(a, uint32(I)+92))
	dp = *(*int32)(unsafe.Add(a, uint32(j8)))
	*(*int32)(unsafe.Add(a, uint32(j8))) = c6
	if dp == 0 {
		goto al
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < j9 {
		goto al
	}
	ka = j9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = ka
	if ka != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
al:
	if v == 0 {
		goto am
	}
	kb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < kb {
		goto am
	}
	kc = kb + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = kc
	if kc != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
am:
	if w == 0 {
		G = u
		H = cb
		s = C
		goto q
	}
	kd = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < kd {
		G = u
		H = cb
		s = C
		goto q
	}
	ke = kd + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ke
	if ke != 0 {
		G = u
		H = cb
		s = C
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	G = u
	H = cb
	s = C
	goto q
cU:
	br = a8
	bs = bg
	bt = bh
	bu = bf
	bv = bi
	bw = bb
	bx = ba
	by = bc
	bz = bd
	bA = be
	bB = 0
	goto m
cS:
	kq = 89434
	goto cT
cm:
	p6 = m.G1
	p7 = *(*int32)(unsafe.Add(a, uint32(p6)+uint32(_consts[447])))
	ak = Fn6325(m, p7)
	a = m.M
	if ak == 0 {
		k6 = 456
		goto aw
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	p9 = m.G28
	if p8 == p9 {
		goto ey
	}
	kB = b + 148
	kC = -2147483648
	bk = ak
	dr = 0
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dr
	qa = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(qa)+uint32(_consts[451])))
	if aK == 0 {
		kK = bk
		kL = dr
		goto eA
	}
	kD = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kD {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = kD + 1
eB:
	kE = m.Env.PyObject_Vectorcall(m, bk, kB, kC, aK)
	a = m.M
	Fn6289(m, dr)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < kF {
		goto bQ
	}
	kG = kF + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = kG
	if kG != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
bQ:
	kH = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < kH {
		goto bR
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = kI
	if kI != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bR:
	if kE != 0 {
		goto eC
	}
	kJ = 0
	kK = kJ
	kL = kJ
eA:
	bl = 0
	br = t
	bs = bl
	bt = bl
	bu = kK
	bv = bl
	bw = bl
	bx = bl
	by = 456
	bz = kL
	bA = bl
	bB = V
	goto m
ey:
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(e1)))
	if 1073741823 < kx {
		goto eD
	}
	*(*int32)(unsafe.Add(a, uint32(e1))) = kx + 1
eD:
	ky = *(*int32)(unsafe.Add(a, uint32(e0)))
	if 1073741823 < ky {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(e0))) = ky + 1
eE:
	kz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < kz {
		goto bS
	}
	kA = kz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kA
	if kA != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
bS:
	kB = b + 144
	kC = 1
	bk = e0
	dr = e1
	goto ez
eC:
	cy = 0
	cD = t
	cE = b
	cF = d
	cG = kE
	cH = cy
	cI = cy
	cJ = cy
	cK = cy
	cL = cy
	cM = V
	goto ar
cj:
	kO = m.Env.PyErr_Occurred(m)
	a = m.M
	if kO == 0 {
		goto bT
	}
	qd = m.G15
	qe = *(*int32)(unsafe.Add(a, uint32(qd)))
	qf = m.Env.PyErr_GivenExceptionMatches(m, kO, qe)
	a = m.M
	if qf != 0 {
		goto eF
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = 475
	S = aq
	T = ar
	goto b
bT:
	kP = Fn6335(m, e2)
	a = m.M
	if kP != 0 {
		X = kP
		goto ax
	}
	K = al
	L = b
	N = d
	O = am
	P = an
	Q = ao
	R = ap
	Y = 475
	S = aq
	T = ar
	goto b
eF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto bT
ck:
	e3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	e4 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kQ = *(*int32)(unsafe.Add(a, uint32(e4)))
	if 1073741823 < kQ {
		goto eG
	}
	*(*int32)(unsafe.Add(a, uint32(e4))) = kQ + 1
eG:
	kR = *(*int32)(unsafe.Add(a, uint32(e3)))
	if 1073741823 < kR {
		goto eH
	}
	*(*int32)(unsafe.Add(a, uint32(e3))) = kR + 1
eH:
	kS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < kS {
		goto bU
	}
	kT = kS + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = kT
	if kT != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
bU:
	bm = e4
	cA = e3
	kU = 3
	kV = b + 144
	goto cl
ch:
	lc = 89434
	goto ci
}
func Fn7750(m *base.Module, l0 int32) int32 {
	a := m.M
	var hS, c, hT, cm, hU, hV, hW, cn, co, bj, bA, cp, cq, cr, cs, ct int32
	var cu, bB, hX, hY, hZ, h0, bC, bD, cv, h1, cw, bE, h2, cx, h3, cy int32
	var cz, cA, cB, cC, cD, cE, bF, l, aP, cF, cG, bG, h4, h5, ay, bk int32
	var am, h6, h7, cH, cI, h8, cJ, cK, bH, aQ, h9, ia, bI, bl, bJ, bK int32
	var bm, bn, bL, bM, bo, bN, ib, ic, cL, cM, bp, id, bq, cN, cO, ie int32
	var cP, cQ, bO, br, cR, ig, cS, cT, bP, bQ, cU, cV, cW, cX, cY, bR int32
	var cZ, ih, ii, ij, c0, D, ik, c1, az, il, c2, im, c3, in, c4, io int32
	var c5, ip, c6, iq, ir, c7, aR, c8, c9, da, db, is, it, dc, iu, iv int32
	var bS, iw, dd, ix, iy, iz, bT, iA, iB, iC, iD, bU, iE, iF, de, iG int32
	var iH, iI, iJ, iK, iL, iM, i, iN, iO, aA, df, dg, iP, iQ, iR, dh int32
	var di, aB, iS, iT, iU, iV, iW, iX, aC, dj, dk, iY, iZ, i0, dl, dm int32
	var bV, i1, i2, i3, i4, bW, i5, i6, i7, b, i8, dn, i9, ja, jb, aS int32
	var jc, bX, aD, jd, je, jf, aT, jg, jh, aU, do, dp, dq, dr, ji, ds int32
	var jj, jk, dt, an, du, jl, dv, jm, dw, dx, jn, jo, jp, dy, jq, jr int32
	var dz, dA, dB, dC, js, jt, dD, dE, dF, ju, jv, dG, dH, jw, jx, dI int32
	var dJ, dK, jy, jz, dL, aV, aE, jA, jB, E, jC, dM, jD, dN, jE, jF int32
	var ao, dO, dP, jG, jH, aW, F, dQ, dR, dS, dT, bY, jI, bZ, jJ, dU int32
	var jK, jL, jM, jN, G, dV, dW, jO, jP, jQ, dX, jR, jS, dY, bs, dZ int32
	var d0, jT, jU, d1, jV, jW, d2, H, d3, d4, d5, jX, jY, jZ, j0, j1 int32
	var b0, j2, j3, aF, d6, d7, j4, j5, ap, d8, d9, ea, j6, j7, j8, eb int32
	var j9, ka, ec, ed, ee, ef, bt, kb, kc, I, kd, eg, ke, eh, kf, kg int32
	var j, ei, ej, aq, k, kh, ki, ek, kj, kk, el, aG, em, kl, km, kn int32
	var en, eo, ko, kp, ep, kq, kr, eq, aH, er, ks, kt, ku, es, et, kv int32
	var kw, eu, kx, ky, ev, aI, ew, kz, kA, kB, ex, ey, kC, kD, ez, kE int32
	var kF, eA, aJ, eB, kG, kH, kI, eC, eD, kJ, kK, ar, eE, eF, eG, eH int32
	var kL, kM, J, kN, eI, kO, eJ, kP, kQ, aK, eK, eL, as, eM, eN, eO int32
	var eP, eQ, eR, eS, kR, kS, kT, eT, kU, kV, eU, eV, bu, eW, eX, kW int32
	var kX, kY, eY, b1, kZ, k0, k1, eZ, k2, k3, k4, k5, k6, k7, e0, b2 int32
	var k8, k9, la, e1, lb, lc, ld, le, lf, lg, e2, b3, lh, li, lj, e3 int32
	var lk, ll, lm, aL, aX, ln, lo, K, lp, e4, lq, e5, lr, ls, L, e6 int32
	var e7, e8, lt, lu, e9, lv, lw, fa, fb, N, lx, b4, ly, fc, lz, lA int32
	var lB, lC, aM, b5, fd, fe, at, ff, fg, fh, fi, lD, lE, lF, fj, lG int32
	var lH, fk, fl, fm, fn, lI, lJ, lK, fo, b6, lL, lM, lN, fp, lO, lP int32
	var lQ, bv, b7, lR, lS, O, lT, fq, lU, fr, lV, lW, aN, fs, ft, fu int32
	var lX, lY, au, fv, fw, lZ, l1, l2, fx, l3, l4, fy, fz, fA, fB, aY int32
	var o, fC, l5, l6, l7, l8, b8, fD, l9, ma, mb, aZ, mc, md, me, mf int32
	var s, mg, mh, b9, fE, a0, mi, mj, mk, fF, ml, mm, fG, fH, fI, fJ int32
	var fK, a1, mn, mo, mp, mq, P, mr, ms, mt, mu, fL, mv, mw, fM, fN int32
	var fO, fP, fQ, a2, mx, my, mz, mA, Q, mB, mC, mD, mE, fR, mF, mG int32
	var fS, fT, fU, fV, fW, a3, mH, mI, mJ, mK, R, mL, mM, mN, mO, fX int32
	var mP, mQ, fY, fZ, f0, f1, f2, a4, mR, mS, mT, mU, S, mV, mW, mX int32
	var mY, f3, mZ, m0, f4, f5, f6, f7, f8, a5, m1, m2, m3, m4, T, m5 int32
	var m6, m7, m8, f9, m9, na, ga, gb, gc, gd, ge, a6, nb, nc, nd, ne int32
	var U, nf, ng, nh, ni, gf, nj, nk, gg, gh, gi, gj, gk, a7, nl, nm int32
	var nn, no, V, np, nq, nr, ns, gl, nt, nu, gm, gn, gp, gq, gr, a8 int32
	var nv, nw, nx, ny, W, nz, nA, nB, nC, gs, nD, nE, gt, gu, gv, gw int32
	var gx, gy, nF, nG, av, nH, gz, gA, nI, nJ, nK, gB, gC, gD, gE, a9 int32
	var nL, nM, nN, nO, X, nP, nQ, ca, gF, gG, gH, nR, nS, nT, gI, gJ int32
	var ba, nU, nV, nW, nX, Y, nY, nZ, cb, gK, gL, gM, n0, n1, n2, gN int32
	var gO, bb, n3, n4, n5, n6, aw, n7, gP, gQ, n8, n9, oa, gR, gS, bc int32
	var ob, oc, od, oe, ax, of, gT, gU, og, oh, oi, gV, gW, bd, oj, ok int32
	var ol, om, Z, on, oo, cc, gX, gY, gZ, op, oq, or, g0, g1, os, ot int32
	var aO, g2, ou, ov, g3, g4, g5, cd, ow, ox, be, oy, oz, bf, g6, g7 int32
	var oA, oB, bw, g8, g9, ha, hb, aa, hc, hd, he, oC, oD, oE, hf, hg int32
	var oF, oG, oH, hh, hi, ab, ac, ad, ae, af, hj, p, q, r, ce, cf int32
	var bx, t, u, v, by, n, f, g, h, hk, cg, ch, hl, bg, bh, bi int32
	var ag, ah, ai, aj, ak, hm, hn, ho, hp, hq, hr, hs, w, al, x, y int32
	var z, A, B, C, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, hH, oI, oJ, oK, ci, cj, hI, hJ, hK, hL, hM, d, e, oL int32
	var hN, oM, oN, ck, hO, bz, oO, hP, hQ, oP, oQ, oR, oS, oT, oU, hR int32
	var cl int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = h1, j1, k4, ld, lm, lQ, mg, mr, mB, mL, mV, m5, nf, np, nz, nH
	_, _, _, _, _ = nP, nY, n7, of, on
	hS = m.G0
	c = hS - 336
	m.G0 = c
	hT = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[452])))
	if cm == 0 {
		goto aJ
	}
	if cm != l0 {
		goto aK
	}
	cl = 0
u:
	m.G0 = c + 336
	return cl
aJ:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < cn {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = cn + 1
aL:
	co = m.G1
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[452]))) = l0
	bj = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[453]))) = bj
	bA = 0
	if bj != 0 {
		goto aM
	}
	d = bA
	e = 1
a:
	oL = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(oL)+uint32(_consts[452])))
	if hN == 0 {
		goto aN
	}
	oM = m.G1
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[453])))
	if d^1|base.B2i32(oN == 0) != 0 {
		bz = hN
		goto aO
	}
	ck = m.G1
	Fn7766(m, ck+30025, e, ck+1722)
	a = m.M
	hO = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[452])))
	if hO == 0 {
		goto g
	}
	bz = hO
aO:
	oO = m.G1
	*(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[452]))) = 0
	hP = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < hP {
		goto g
	}
	hQ = hP + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = hQ
	if hQ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
g:
	oT = m.G1
	oU = *(*int32)(unsafe.Add(a, uint32(oT)+uint32(_consts[452])))
	if oU != 0 {
		goto aP
	}
	hR = -1
aQ:
	cl = hR
	goto u
aK:
	hU = m.G1
	hV = m.G6
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	m.Env.PyErr_SetString(m, hW, hU+86232)
	a = m.M
	cl = -1
	goto u
aM:
	cp = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < cp {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = cp + 1
aR:
	cq = m.G1
	cr = m.Env.PyImport_AddModuleRef(m, cq+13360)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[454]))) = cr
	if cr == 0 {
		d = bA
		e = 1
		goto a
	}
	cs = m.G1
	ct = m.Env.PyImport_AddModuleRef(m, cs+49106)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[455]))) = ct
	if ct == 0 {
		d = bA
		e = 1
		goto a
	}
	cu = 0
	bB = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[452])))
	hY = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[454])))
	hZ = m.Env.PyObject_SetAttrString(m, hX, bB+71284, hY)
	a = m.M
	if !(cu <= hZ) {
		d = cu
		e = 1
		goto a
	}
	h0 = m.G7
	bC = *(*int32)(unsafe.Add(a, uint32(h0)))
	if bC&-65536 == 51314688 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c+112))) = int32(uint32(bC) >> 24)
	*(*int32)(unsafe.Add(a, uint32(c+116))) = int32(uint32(bC)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 64424509443
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bD + 30030
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = bD + 38923
	cv = c + 128
	h1 = m.Env.PyOS_snprintf(m, cv, int32(200), bD+58098, c+96)
	a = m.M
	cw = 1
	bE = 0
	h2 = m.Env.PyErr_WarnEx(m, bE, cv, cw)
	a = m.M
	if h2 < bE {
		d = bE
		e = cw
		goto a
	}
aS:
	cx = 0
	h3 = m.G1
	cy = m.Env.PyTuple_New(m, cx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[456]))) = cy
	if cy == 0 {
		d = cx
		e = 1
		goto a
	}
	cz = 0
	cA = m.G1
	cB = m.Env.PyBytes_FromStringAndSize(m, cA+89434, cz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[457]))) = cB
	if cB == 0 {
		d = cz
		e = 1
		goto a
	}
	cC = 0
	cD = m.G1
	cE = m.Env.PyUnicode_FromStringAndSize(m, cD+89434, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[458]))) = cE
	if cE == 0 {
		d = cC
		e = 1
		goto a
	}
	bF = 0
	l = m.Env.PyBytes_FromStringAndSize(m, bF, int32(6338))
	a = m.M
	if l == bF {
		d = bF
		e = 1
		goto a
	}
	aP = l + 16
	cF = 0
	cG = cF
	bG = cF
aT:
	h4 = m.G1
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(h4+444384+bG))))
	ay = cG
	bk = h5 | 65280
	am = bG + 1
aU:
	if bk&1 == 0 {
		goto aV
	}
	h6 = m.G1
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h6+444384+am))))
	*(*uint8)(unsafe.Add(a, uint32(aP+ay))) = uint8(h7)
	cH = 1
	bm = ay + cH
	bn = am + cH
aW:
	if 6338 <= uint32(bm) {
		goto aX
	}
	if bk&512 == 0 {
		cG = bm
		bG = bn
		goto aT
	}
	ay = bm
	bk = int32(uint32(bk) >> 1)
	am = bn
	goto aU
aX:
	if bn != 4183 {
		goto aY
	}
	bL = 0
	bM = bL
	bo = bL
	bN = bL
aZ:
	ib = m.G1
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ib+443696+bo))))
	cL = ic & 4095
	cM = 0
	bp = m.Env.PyUnicode_DecodeUTF8(m, aP+bM, cL, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bp
	if bp == cM {
		bq = bp
		goto v
	}
	if uint32(bN) < 28 {
		bq = bp
		goto v
	}
	m.Env.PyUnicode_InternInPlace(m, c+128)
	a = m.M
	id = *(*int32)(unsafe.Add(a, uint32(c)+128))
	bq = id
v:
	if bq != 0 {
		goto a0
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cN {
		goto w
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cO
	if cO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	hM = 1
a1:
	d = 0
	e = hM
	goto a
aV:
	cI = am + 2
	h8 = m.G1
	cJ = h8 + 444384 + am
	cK = int32(*(*int8)(unsafe.Add(a, uint32(cJ))))
	bH = cK & 255
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(cJ+1))))
	if cK <= -1 {
		goto a2
	}
	bI = cI
	bl = aQ
	bJ = bH
x:
	bK = bl + 3
	if bK == 0 {
		goto a3
	}
	base.MemoryCopy(m, aP+ay, aP+(ay-(bJ+bl))+-3, bK)
a3:
	bm = bK + ay
	bn = bI
	goto aW
a2:
	if !(base.I32_extend8_s(aQ) < 0) {
		bI = cI
		bl = aQ & 31
		bJ = aQ<<2&384 + bH
		goto x
	}
	h9 = m.G1
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(h9+444384+am+2))))
	bI = am + 3
	bl = ia
	bJ = aQ<<7&16256 + bH
	goto x
y:
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	d = hK
	e = hL
	goto a
aY:
	oI = m.G1
	oJ = m.G6
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	m.Env.PyErr_SetString(m, oK, oI+57320)
	a = m.M
	ci = 1
	cj = 0
	hI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < hI {
		d = cj
		e = ci
		goto a
	}
	hJ = hI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = hJ
	if hJ != 0 {
		d = cj
		e = ci
		goto a
	}
	hK = cj
	hL = ci
	goto y
a4:
	bO = cP
	br = -60
a5:
	cR = m.G1
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(cR+444320+br+60))))
	cS = ig & 1023
	cT = m.Env.PyBytes_FromStringAndSize(m, aP+bO, cS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cR+819956+br+876))) = cT
	if cT != 0 {
		goto a6
	}
	bP = 1
	bQ = 0
	cU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cU {
		d = bQ
		e = bP
		goto a
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cV
	if cV == 0 {
		hK = bQ
		hL = bP
		goto y
	}
	d = bQ
	e = bP
	goto a
a0:
	ie = m.G1
	*(*int32)(unsafe.Add(a, uint32(ie+819956+bo+192))) = bq
	cP = bM + cL
	cQ = bN + 1
	if cQ != 156 {
		bM = cP
		bo = bo + 4
		bN = cQ
		goto aZ
	}
	goto a4
a7:
	cX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cX {
		goto z
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cY
	if cY != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	bR = 192
a8:
	cZ = 1
	ih = m.G1
	ii = *(*int32)(unsafe.Add(a, uint32(ih+819956+bR)))
	ij = m.Env.PyObject_Hash(m, ii)
	a = m.M
	if ij == -1 {
		hM = cZ
		goto a1
	}
	c0 = bR + 4
	if c0 != 876 {
		bR = c0
		goto a8
	}
	D = 0
	ik = m.G1
	c1 = m.Env.PyLong_FromLong(m, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[459]))) = c1
	if c1 == D {
		d = D
		e = cZ
		goto a
	}
	az = 1
	il = m.G1
	c2 = m.Env.PyLong_FromLong(m, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(il)+uint32(_consts[460]))) = c2
	if c2 == 0 {
		d = D
		e = az
		goto a
	}
	im = m.G1
	c3 = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(im)+uint32(_consts[461]))) = c3
	if c3 == 0 {
		d = D
		e = az
		goto a
	}
	in = m.G1
	c4 = m.Env.PyLong_FromLong(m, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(in)+uint32(_consts[462]))) = c4
	if c4 == 0 {
		d = D
		e = az
		goto a
	}
	io = m.G1
	c5 = m.Env.PyLong_FromLong(m, int32(32))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[463]))) = c5
	if c5 == 0 {
		d = D
		e = az
		goto a
	}
	ip = m.G1
	c6 = m.Env.PyLong_FromLong(m, int32(70))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ip)+uint32(_consts[464]))) = c6
	if c6 == 0 {
		d = D
		e = az
		goto a
	}
	iq = m.Env.PyErr_Occurred(m)
	a = m.M
	if iq != 0 {
		goto c
	}
	ir = m.G8
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ir
	c7 = 1
	aR = m.Env.PyTuple_Pack(m, c7, c+80)
	a = m.M
	if aR == 0 {
		goto a9
	}
	c8 = m.G1
	c9 = Fn7751(m, 0, c8+713024, aR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[465]))) = c9
	da = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < da {
		dc = c9
		goto ba
	}
	db = da + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = db
	if db != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
bb:
	is = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(is)+uint32(_consts[465])))
	dc = it
ba:
	if dc != 0 {
		goto A
	}
a9:
	iu = m.Env.PyErr_Occurred(m)
	a = m.M
	if iu == 0 {
		goto A
	}
	d = c7
	e = 1
	goto a
a6:
	cW = br + 4
	if cW != 0 {
		bO = bO + cS
		br = cW
		goto a5
	}
	goto a7
c:
	hH = 1
	d = hH
	e = hH
	goto a
A:
	iv = m.Env.PyErr_Occurred(m)
	a = m.M
	if iv != 0 {
		goto c
	}
	bS = m.G1
	iw = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[465])))
	dd = Fn7751(m, iw, bS+713112, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[466]))) = dd
	if dd != 0 {
		goto bc
	}
	ix = m.Env.PyErr_Occurred(m)
	a = m.M
	if ix != 0 {
		goto c
	}
bc:
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[467])))
	if iz == 0 {
		goto bd
	}
	bT = m.G1
	iA = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[452])))
	iB = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[468])))
	iC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[469])))
	iD = m.Env.PyObject_SetAttr(m, iA, iB, iC)
	a = m.M
	if iD < 0 {
		goto c
	}
bd:
	bU = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if bU == 0 {
		goto c
	}
	iE = m.G1
	iF = m.Env.PyDict_GetItemString(m, bU, iE+30030)
	a = m.M
	if iF != 0 {
		goto be
	}
	de = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[452])))
	iH = m.Env.PyDict_SetItemString(m, bU, de+30030, iG)
	a = m.M
	if iH < 0 {
		goto c
	}
be:
	iI = Fn7752(m)
	a = m.M
	if iI < 0 {
		goto c
	}
	iJ = Fn7753(m)
	a = m.M
	if iJ < 0 {
		goto c
	}
	iK = Fn7754(m)
	a = m.M
	if iK < 0 {
		goto c
	}
	iL = Fn7755(m)
	a = m.M
	if iL < 0 {
		goto c
	}
	iM = Fn7756(m)
	a = m.M
	if iM < 0 {
		goto c
	}
	i = 1
	iN = m.G1
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[470])))
	aA = Fn7757(m, iO)
	a = m.M
	if aA == 0 {
		d = i
		e = 8
		goto a
	}
	df = 0
	dg = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[453])))
	iQ = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[470])))
	iR = m.Env.PyDict_SetItem(m, iP, iQ, aA)
	a = m.M
	if df <= iR {
		goto bf
	}
	f = 8
	g = aA
	h = df
b:
	hk = 0
	ag = f
	ah = g
	ai = h
	aj = hk
	ak = hk
h:
	hm = ag
	hn = ah
	ho = 0
	hp = ai
	hq = aj
	hr = ak
bg:
	hs = 0
	w = hm
	al = hn
	x = ho
	y = hp
	z = hq
	A = hs
	B = hr
	C = hs
j:
	ht = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ht {
		goto B
	}
	hu = ht + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = hu
	if hu != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
B:
	if y == 0 {
		goto l
	}
	hv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < hv {
		goto l
	}
	hw = hv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = hw
	if hw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	if B == 0 {
		goto m
	}
	hx = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < hx {
		goto m
	}
	hy = hx + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = hy
	if hy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	hz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < hz {
		goto n
	}
	hA = hz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = hA
	if hA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	if x == 0 {
		goto o
	}
	hB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < hB {
		goto o
	}
	hC = hB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = hC
	if hC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if A == 0 {
		goto p
	}
	hD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < hD {
		goto p
	}
	hE = hD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = hE
	if hE != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if C == 0 {
		d = i
		e = w
		goto a
	}
	hF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < hF {
		d = i
		e = w
		goto a
	}
	hG = hF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = hG
	if hG != 0 {
		d = i
		e = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	d = i
	e = w
	goto a
k:
	ag = bg
	ah = b
	ai = bh
	aj = 0
	ak = bi
	goto h
q:
	hl = 0
	ag = cg
	ah = b
	ai = hl
	aj = hl
	ak = ch
	goto h
bf:
	dh = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dh {
		goto C
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = di
	if di != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
C:
	aB = m.G1
	iS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[471])))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = iS
	iT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[472])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = iT
	iU = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[473])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = iU
	iV = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[474])))
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = iV
	iW = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[475])))
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = iW
	iX = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[476])))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = iX
	aC = Fn7758(m, c+128)
	a = m.M
	if aC == 0 {
		d = i
		e = 10
		goto a
	}
	dj = 0
	dk = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[453])))
	iZ = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[477])))
	i0 = m.Env.PyDict_SetItem(m, iY, iZ, aC)
	a = m.M
	if !(dj <= i0) {
		f = 10
		g = aC
		h = dj
		goto b
	}
	dl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dl {
		goto D
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dm
	if dm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
D:
	bV = m.G1
	i1 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[453])))
	i2 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[478])))
	i3 = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[479])))
	i4 = m.Env.PyDict_SetItem(m, i1, i2, i3)
	a = m.M
	if !(0 <= i4) {
		d = i
		e = 15
		goto a
	}
	bW = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[471])))
	i6 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[480])))
	i7 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[481])))
	b = Fn7759(m, i5, i6, i7)
	a = m.M
	if b == 0 {
		d = i
		e = 17
		goto a
	}
	i8 = m.G9
	dn = *(*int32)(unsafe.Add(a, uint32(i8)))
	if 1073741823 < dn {
		goto bh
	}
	i9 = m.G9
	*(*int32)(unsafe.Add(a, uint32(i9))) = dn + 1
bh:
	ja = m.G1
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+uint32(_consts[482])))
	aS = 66
	jc = m.G9
	bX = 0
	aD = Fn7760(m, jb)
	a = m.M
	if aD == bX {
		bg = aS
		bh = bX
		bi = jc
		goto k
	}
	jd = m.G1
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[478])))
	jf = m.G9
	aT = Fn7761(m, je)
	a = m.M
	if aT != 0 {
		goto bi
	}
	ab = aS
	ac = bX
	ad = 0
	ae = aD
	af = jf
i:
	hj = 0
	w = ab
	al = b
	x = hj
	y = ac
	z = ad
	A = ae
	B = af
	C = hj
	goto j
d:
	f = n
	g = b
	h = 0
	goto b
f:
	by = 0
	w = t
	al = b
	x = by
	y = u
	z = by
	A = by
	B = by
	C = v
	goto j
r:
	bx = 0
	w = 78
	al = b
	x = bx
	y = ce
	z = bx
	A = bx
	B = cf
	C = bx
	goto j
e:
	ag = p
	ah = b
	ai = q
	aj = r
	ak = 0
	goto h
bi:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aT
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	jg = m.G1
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+uint32(_consts[483])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aD
	aU = Fn7762(m, jh, c+132, -2147483646)
	a = m.M
	do = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < do {
		goto E
	}
	dp = do + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = dp
	if dp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
E:
	dq = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < dq {
		goto F
	}
	dr = dq + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = dr
	if dr != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
F:
	ji = m.G9
	if aU == 0 {
		cg = aS
		ch = ji
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aU
	ds = m.G1
	jj = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[463])))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = jj
	jk = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[484])))
	dt = m.G9
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dt
	an = m.Env.PyObject_VectorcallMethod(m, jk, c+128, int32(-2147483645), int32(0))
	a = m.M
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < du {
		goto G
	}
	jl = m.G9
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(jl))) = dv
	if dv != 0 {
		goto G
	}
	jm = m.G9
	m.Env.X_Py_Dealloc(m, jm)
	a = m.M
G:
	dw = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < dw {
		goto H
	}
	dx = dw + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = dx
	if dx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
H:
	if an == 0 {
		n = aS
		goto d
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jo = m.G9
	jp = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(jp)+uint32(_consts[485])))
	if jn != jo {
		goto bj
	}
	jq = m.Env.PyDict_SetItem(m, b, dy, an)
	a = m.M
	dz = jq
bk:
	dA = 0
	if dz < dA {
		bg = aS
		bh = an
		bi = dA
		goto k
	}
	dB = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < dB {
		goto I
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = dC
	if dC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
I:
	js = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jt = m.G9
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[486])))
	dF = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[487])))
	if js != jt {
		goto bl
	}
	ju = m.Env.PyDict_SetItem(m, b, dF, dE)
	a = m.M
	dG = ju
bm:
	dH = 0
	if dH <= dG {
		goto bn
	}
	f = 74
	g = b
	h = dH
	goto b
bj:
	jr = m.Env.PyObject_SetItem(m, b, dy, an)
	a = m.M
	dz = jr
	goto bk
bl:
	jv = m.Env.PyObject_SetItem(m, b, dF, dE)
	a = m.M
	dG = jv
	goto bm
bn:
	jw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jx = m.G9
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[488])))
	dK = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[489])))
	if jw != jx {
		goto bo
	}
	jy = m.Env.PyDict_SetItem(m, b, dK, dJ)
	a = m.M
	dL = jy
bp:
	aV = 0
	if aV <= dL {
		goto bq
	}
	f = 75
	g = b
	h = aV
	goto b
bo:
	jz = m.Env.PyObject_SetItem(m, b, dK, dJ)
	a = m.M
	dL = jz
	goto bp
bq:
	aE = 76
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[470])))
	E = Fn7761(m, jB)
	a = m.M
	if E == 0 {
		f = aE
		g = b
		h = aV
		goto b
	}
	jC = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(jC)+uint32(_consts[490])))
	jD = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dN = *(*int32)(unsafe.Add(a, uint32(jD)+72))
	if dN == 0 {
		goto br
	}
	jE = m.T0[dN].(func(*base.Module, int32, int32) int32)(m, E, dM)
	a = m.M
	ao = jE
bs:
	if ao == 0 {
		bg = aE
		bh = aV
		bi = E
		goto k
	}
	dO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < dO {
		goto J
	}
	dP = dO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = dP
	if dP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	jG = m.G1
	jH = *(*int32)(unsafe.Add(a, uint32(jG)+uint32(_consts[478])))
	aW = Fn7761(m, jH)
	a = m.M
	if aW == 0 {
		t = aE
		u = aV
		v = ao
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aW
	F = Fn7762(m, ao, c+132, -2147483647)
	a = m.M
	dQ = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < dQ {
		goto K
	}
	dR = dQ + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR
	if dR != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
K:
	dS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < dS {
		goto L
	}
	dT = dS + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = dT
	if dT != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
L:
	bY = 0
	if F == bY {
		cg = aE
		ch = bY
		goto q
	}
	jI = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[491])))
	jJ = m.G5
	if bZ == jJ {
		goto bt
	}
	dU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	jK = *(*int32)(unsafe.Add(a, uint32(dU)+84))
	jL = m.G10
	if dU == jL {
		goto M
	}
	if jK&268435456 == 0 {
		goto M
	}
bt:
	jM = m.Env.PyNumber_Remainder(m, bZ, F)
	a = m.M
	G = jM
bu:
	if G == 0 {
		bg = aE
		bh = F
		bi = bY
		goto k
	}
	dV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < dV {
		goto N
	}
	dW = dV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = dW
	if dW != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
N:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	jP = m.G9
	jQ = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(jQ)+uint32(_consts[492])))
	if jO != jP {
		goto bv
	}
	jR = m.Env.PyDict_SetItem(m, b, dX, G)
	a = m.M
	dY = jR
bw:
	bs = 0
	if dY < bs {
		t = aE
		u = bs
		v = G
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dZ {
		goto O
	}
	d0 = dZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
O:
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+uint32(_consts[492])))
	d1 = m.Env.PyObject_GetItem(m, b, jU)
	a = m.M
	if d1 != 0 {
		H = d1
		goto P
	}
	jV = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[492])))
	d2 = Fn7761(m, jW)
	a = m.M
	if d2 != 0 {
		H = d2
		goto P
	}
	f = 77
	g = b
	h = 0
	goto b
br:
	jF = m.Env.PyObject_GetAttr(m, E, dM)
	a = m.M
	ao = jF
	goto bs
M:
	jN = m.Env.PyUnicode_Format(m, bZ, F)
	a = m.M
	G = jN
	goto bu
bv:
	jS = m.Env.PyObject_SetItem(m, b, dX, G)
	a = m.M
	dY = jS
	goto bw
P:
	d3 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+56))
	if d4 == 0 {
		goto bx
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if d5 != 0 {
		goto by
	}
bx:
	jX = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = jX
	jY = m.G1
	jZ = m.G13
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j1 = m.Env.PyErr_Format(m, j0, jY+52105, c)
	a = m.M
	t = 77
	u = bs
	v = H
	goto f
by:
	b0 = 77
	j2 = m.G1
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[493])))
	aF = m.T0[d5].(func(*base.Module, int32, int32) int32)(m, H, j3)
	a = m.M
	if aF == 0 {
		t = b0
		u = bs
		v = H
		goto f
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < d6 {
		goto Q
	}
	d7 = d6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = d7
	if d7 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Q:
	j4 = m.G1
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[494])))
	ap = m.Env.PyNumber_Add(m, j5, aF)
	a = m.M
	if ap == 0 {
		d8 = 0
		ag = b0
		ah = b
		ai = aF
		aj = d8
		ak = d8
		goto h
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < d9 {
		goto R
	}
	ea = d9 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = ea
	if ea != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
R:
	j6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j7 = m.G9
	j8 = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[495])))
	if j6 != j7 {
		goto bz
	}
	j9 = m.Env.PyDict_SetItem(m, b, eb, ap)
	a = m.M
	ec = j9
bA:
	ed = 0
	if ec < ed {
		t = b0
		u = ed
		v = ap
		goto f
	}
	ee = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < ee {
		goto S
	}
	ef = ee + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ef
	if ef != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
S:
	bt = 0
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb)+uint32(_consts[470])))
	I = Fn7761(m, kc)
	a = m.M
	if I != 0 {
		goto bB
	}
	ce = bt
	cf = 0
	goto r
bz:
	ka = m.Env.PyObject_SetItem(m, b, eb, ap)
	a = m.M
	ec = ka
	goto bA
bB:
	kd = m.G1
	eg = *(*int32)(unsafe.Add(a, uint32(kd)+uint32(_consts[496])))
	ke = *(*int32)(unsafe.Add(a, uint32(I)+4))
	eh = *(*int32)(unsafe.Add(a, uint32(ke)+72))
	if eh == 0 {
		goto bC
	}
	kf = m.T0[eh].(func(*base.Module, int32, int32) int32)(m, I, eg)
	a = m.M
	j = kf
bD:
	if j == 0 {
		ce = bt
		cf = I
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ei {
		goto T
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ej
	if ej != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
T:
	aq = 93
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		p = aq
		q = bt
		r = j
		goto e
	}
	kh = m.G1
	ki = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[487])))
	ek = m.Env.PyObject_GetItem(m, b, ki)
	a = m.M
	if ek != 0 {
		aG = ek
		goto bE
	}
	kj = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kk = *(*int32)(unsafe.Add(a, uint32(kj)+uint32(_consts[487])))
	el = Fn7761(m, kk)
	a = m.M
	if el == 0 {
		ag = aq
		ah = b
		ai = bt
		aj = j
		ak = k
		goto h
	}
	aG = el
bE:
	em = 0
	kl = m.G1
	km = *(*int32)(unsafe.Add(a, uint32(kl)+uint32(_consts[497])))
	kn = m.Env.PyDict_SetItem(m, k, km, aG)
	a = m.M
	if kn < em {
		ab = aq
		ac = em
		ad = j
		ae = aG
		af = k
		goto i
	}
	en = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < en {
		goto U
	}
	eo = en + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = eo
	if eo != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
U:
	ko = m.G1
	kp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[489])))
	ep = m.Env.PyObject_GetItem(m, b, kp)
	a = m.M
	if ep != 0 {
		aH = ep
		goto bF
	}
	kq = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+uint32(_consts[489])))
	eq = Fn7761(m, kr)
	a = m.M
	if eq == 0 {
		goto V
	}
	aH = eq
bF:
	er = 0
	ks = m.G1
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+uint32(_consts[498])))
	ku = m.Env.PyDict_SetItem(m, k, kt, aH)
	a = m.M
	if ku < er {
		ab = aq
		ac = er
		ad = j
		ae = aH
		af = k
		goto i
	}
	es = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < es {
		goto W
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = et
	if et != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
W:
	kv = m.G1
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+uint32(_consts[492])))
	eu = m.Env.PyObject_GetItem(m, b, kw)
	a = m.M
	if eu != 0 {
		aI = eu
		goto bG
	}
	kx = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+uint32(_consts[492])))
	ev = Fn7761(m, ky)
	a = m.M
	if ev == 0 {
		goto X
	}
	aI = ev
bG:
	ew = 0
	kz = m.G1
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+uint32(_consts[499])))
	kB = m.Env.PyDict_SetItem(m, k, kA, aI)
	a = m.M
	if kB < ew {
		ab = aq
		ac = ew
		ad = j
		ae = aI
		af = k
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ex {
		goto Y
	}
	ey = ex + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = ey
	if ey != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
Y:
	kC = m.G1
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[495])))
	ez = m.Env.PyObject_GetItem(m, b, kD)
	a = m.M
	if ez != 0 {
		aJ = ez
		goto bH
	}
	kE = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	kF = *(*int32)(unsafe.Add(a, uint32(kE)+uint32(_consts[495])))
	eA = Fn7761(m, kF)
	a = m.M
	if eA == 0 {
		goto X
	}
	aJ = eA
bH:
	eB = 0
	kG = m.G1
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[500])))
	kI = m.Env.PyDict_SetItem(m, k, kH, aJ)
	a = m.M
	if kI < eB {
		ab = aq
		ac = eB
		ad = j
		ae = aJ
		af = k
		goto i
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eC {
		goto Z
	}
	eD = eC + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eD
	if eD != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
Z:
	kJ = m.G1
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+uint32(_consts[501])))
	ar = m.Env.PyUnicode_Format(m, kK, k)
	a = m.M
	if ar == 0 {
		goto V
	}
	eE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < eE {
		goto aa
	}
	eF = eE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = eF
	if eF != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
aa:
	eG = 95
	eH = 0
	kL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[470])))
	J = Fn7761(m, kM)
	a = m.M
	if J != 0 {
		goto bI
	}
	ab = eG
	ac = eH
	ad = j
	ae = ar
	af = 0
	goto i
bC:
	kg = m.Env.PyObject_GetAttr(m, I, eg)
	a = m.M
	j = kg
	goto bD
V:
	ag = aq
	ah = b
	ai = 0
	aj = j
	ak = k
	goto h
X:
	ag = 94
	ah = b
	ai = 0
	aj = j
	ak = k
	goto h
bI:
	kN = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(kN)+uint32(_consts[502])))
	kO = *(*int32)(unsafe.Add(a, uint32(J)+4))
	eJ = *(*int32)(unsafe.Add(a, uint32(kO)+72))
	if eJ == 0 {
		goto bJ
	}
	kP = m.T0[eJ].(func(*base.Module, int32, int32) int32)(m, J, eI)
	a = m.M
	aK = kP
bK:
	if aK == 0 {
		ab = eG
		ac = eH
		ad = j
		ae = ar
		af = J
		goto i
	}
	eK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eK {
		goto ab
	}
	eL = eK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = eL
	if eL != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aK
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = ar
	as = Fn7762(m, j, c+132, -2147483646)
	a = m.M
	eM = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < eM {
		goto ac
	}
	eN = eM + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = eN
	if eN != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
ac:
	eO = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eO {
		goto ad
	}
	eP = eO + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = eP
	if eP != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ad:
	eQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < eQ {
		goto ae
	}
	eR = eQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = eR
	if eR != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
ae:
	if as != 0 {
		goto bL
	}
	eS = 0
	ce = eS
	cf = eS
	goto r
bJ:
	kQ = m.Env.PyObject_GetAttr(m, J, eI)
	a = m.M
	aK = kQ
	goto bK
bL:
	kR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	kS = m.G9
	kT = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(kT)+uint32(_consts[503])))
	if kR != kS {
		goto bM
	}
	kU = m.Env.PyDict_SetItem(m, b, eT, as)
	a = m.M
	eU = kU
bN:
	eV = 0
	if eV <= eU {
		goto bO
	}
	bu = 0
	w = 78
	al = b
	x = bu
	y = eV
	z = bu
	A = bu
	B = bu
	C = as
	goto j
bM:
	kV = m.Env.PyObject_SetItem(m, b, eT, as)
	a = m.M
	eU = kV
	goto bN
bO:
	eW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < eW {
		goto af
	}
	eX = eW + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = eX
	if eX != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
af:
	kW = m.G1
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[487])))
	kY = m.Env.PyObject_DelItem(m, b, kX)
	a = m.M
	if -1 < kY {
		goto bP
	}
	eY = 96
	b1 = 0
	kZ = m.G46
	k0 = *(*int32)(unsafe.Add(a, uint32(kZ)))
	k1 = m.Env.PyErr_ExceptionMatches(m, k0)
	a = m.M
	if k1 == b1 {
		f = eY
		g = b
		h = b1
		goto b
	}
	eZ = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ + 8937
	k2 = m.G19
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)))
	k4 = m.Env.PyErr_Format(m, k3, eZ+57270, c+16)
	a = m.M
	f = eY
	g = b
	h = b1
	goto b
bP:
	k5 = m.G1
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+uint32(_consts[489])))
	k7 = m.Env.PyObject_DelItem(m, b, k6)
	a = m.M
	if -1 < k7 {
		goto bQ
	}
	e0 = 96
	b2 = 0
	k8 = m.G46
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)))
	la = m.Env.PyErr_ExceptionMatches(m, k9)
	a = m.M
	if la == b2 {
		f = e0
		g = b
		h = b2
		goto b
	}
	e1 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e1 + 26470
	lb = m.G19
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	ld = m.Env.PyErr_Format(m, lc, e1+57270, c+32)
	a = m.M
	f = e0
	g = b
	h = b2
	goto b
bQ:
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[495])))
	lg = m.Env.PyObject_DelItem(m, b, lf)
	a = m.M
	if -1 < lg {
		goto bR
	}
	e2 = 96
	b3 = 0
	lh = m.G46
	li = *(*int32)(unsafe.Add(a, uint32(lh)))
	lj = m.Env.PyErr_ExceptionMatches(m, li)
	a = m.M
	if lj == b3 {
		f = e2
		g = b
		h = b3
		goto b
	}
	e3 = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = e3 + 53812
	lk = m.G19
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	lm = m.Env.PyErr_Format(m, ll, e3+57270, c+48)
	a = m.M
	f = e2
	g = b
	h = b3
	goto b
bR:
	aL = 102
	aX = 0
	ln = m.G1
	lo = *(*int32)(unsafe.Add(a, uint32(ln)+uint32(_consts[470])))
	K = Fn7761(m, lo)
	a = m.M
	if K == aX {
		f = aL
		g = b
		h = aX
		goto b
	}
	lp = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[496])))
	lq = *(*int32)(unsafe.Add(a, uint32(K)+4))
	e5 = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	if e5 == 0 {
		goto bS
	}
	lr = m.T0[e5].(func(*base.Module, int32, int32) int32)(m, K, e4)
	a = m.M
	L = lr
bT:
	if L != 0 {
		goto bU
	}
	e6 = 0
	hm = aL
	hn = b
	ho = K
	hp = aX
	hq = e6
	hr = e6
	goto bg
bS:
	ls = m.Env.PyObject_GetAttr(m, K, e4)
	a = m.M
	L = ls
	goto bT
bU:
	e7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < e7 {
		goto ag
	}
	e8 = e7 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e8
	if e8 != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ag:
	lt = m.G1
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[492])))
	e9 = m.Env.PyObject_GetItem(m, b, lu)
	a = m.M
	if e9 != 0 {
		N = e9
		goto ah
	}
	lv = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[492])))
	fa = Fn7761(m, lw)
	a = m.M
	if fa != 0 {
		N = fa
		goto ah
	}
	fb = 0
	ab = aL
	ac = aX
	ad = fb
	ae = L
	af = fb
	goto i
ah:
	lx = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(lx)+uint32(_consts[504])))
	ly = m.G5
	if b4 == ly {
		goto bV
	}
	fc = *(*int32)(unsafe.Add(a, uint32(N)+4))
	lz = *(*int32)(unsafe.Add(a, uint32(fc)+84))
	lA = m.G10
	if fc == lA {
		goto ai
	}
	if lz&268435456 == 0 {
		goto ai
	}
bV:
	lB = m.Env.PyNumber_Remainder(m, b4, N)
	a = m.M
	aM = lB
bW:
	if aM != 0 {
		goto bX
	}
	b5 = 0
	w = aL
	al = b
	x = N
	y = aX
	z = b5
	A = L
	B = b5
	C = b5
	goto j
ai:
	lC = m.Env.PyUnicode_Format(m, b4, N)
	a = m.M
	aM = lC
	goto bW
bX:
	fd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < fd {
		goto aj
	}
	fe = fd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = fe
	if fe != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aM
	at = Fn7762(m, L, c+132, -2147483647)
	a = m.M
	ff = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < ff {
		goto ak
	}
	fg = ff + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = fg
	if fg != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < fh {
		goto al
	}
	fi = fh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = fi
	if fi != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
al:
	if at == 0 {
		n = aL
		goto d
	}
	lD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	lE = m.G9
	lF = m.G1
	fj = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[505])))
	if lD != lE {
		goto bY
	}
	lG = m.Env.PyDict_SetItem(m, b, fj, at)
	a = m.M
	fk = lG
bZ:
	fl = 0
	if fk < fl {
		t = aL
		u = fl
		v = at
		goto f
	}
	fm = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < fm {
		goto am
	}
	fn = fm + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = fn
	if fn != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
am:
	lI = m.G1
	lJ = *(*int32)(unsafe.Add(a, uint32(lI)+uint32(_consts[492])))
	lK = m.Env.PyObject_DelItem(m, b, lJ)
	a = m.M
	if -1 < lK {
		goto b0
	}
	fo = 103
	b6 = 0
	lL = m.G46
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	lN = m.Env.PyErr_ExceptionMatches(m, lM)
	a = m.M
	if lN == b6 {
		f = fo
		g = b
		h = b6
		goto b
	}
	fp = m.G1
	m.Env.PyErr_Clear(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fp + 53947
	lO = m.G19
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	lQ = m.Env.PyErr_Format(m, lP, fp+57270, c+64)
	a = m.M
	f = fo
	g = b
	h = b6
	goto b
bY:
	lH = m.Env.PyObject_SetItem(m, b, fj, at)
	a = m.M
	fk = lH
	goto bZ
b0:
	bv = 107
	b7 = 0
	lR = m.G1
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[470])))
	O = Fn7761(m, lS)
	a = m.M
	if O == b7 {
		cg = bv
		ch = b7
		goto q
	}
	lT = m.G1
	fq = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[496])))
	lU = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(lU)+72))
	if fr == 0 {
		goto b1
	}
	lV = m.T0[fr].(func(*base.Module, int32, int32) int32)(m, O, fq)
	a = m.M
	aN = lV
b2:
	if aN == 0 {
		bg = bv
		bh = O
		bi = b7
		goto k
	}
	fs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < fs {
		goto an
	}
	ft = fs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = ft
	if ft != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
an:
	fu = 0
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = fu
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[506])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = lY
	au = Fn7762(m, aN, c+132, -2147483647)
	a = m.M
	fv = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < fv {
		goto ao
	}
	fw = fv + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = fw
	if fw != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
ao:
	if au == 0 {
		f = bv
		g = b
		h = fu
		goto b
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	l1 = m.G9
	l2 = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(l2)+uint32(_consts[507])))
	if lZ != l1 {
		goto b3
	}
	l3 = m.Env.PyDict_SetItem(m, b, fx, au)
	a = m.M
	fy = l3
b4:
	fz = 0
	if fy < fz {
		t = bv
		u = fz
		v = au
		goto f
	}
	fA = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < fA {
		goto ap
	}
	fB = fA + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = fB
	if fB != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
ap:
	aY = 112
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == 0 {
		n = aY
		goto d
	}
	fC = 0
	l5 = m.G1
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)+uint32(_consts[508])))
	l7 = m.G5
	l8 = m.Env.PyDict_SetItem(m, o, l6, l7)
	a = m.M
	if l8 < fC {
		t = aY
		u = fC
		v = o
		goto f
	}
	b8 = 0
	fD = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[509])))
	ma = *(*int32)(unsafe.Add(a, uint32(fD)+uint32(_consts[510])))
	mb = m.Env.PyDict_SetItem(m, o, l9, ma)
	a = m.M
	if mb < b8 {
		t = aY
		u = b8
		v = o
		goto f
	}
	aZ = m.G1
	mc = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[511])))
	md = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[480])))
	me = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[453])))
	mf = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[512])))
	s = Fn7763(m, aZ+712800, mc, md, me, mf)
	a = m.M
	if s == 0 {
		t = aY
		u = b8
		v = o
		goto f
	}
	mg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, s)
	a = m.M
	mh = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(mh)+uint32(_consts[513])))
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = b9
	fE = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < fE {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = fE + 1
b5:
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = o
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0 + 1
	if a0 == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	mi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mj = m.G9
	mk = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(mk)+uint32(_consts[514])))
	if mi != mj {
		goto b6
	}
	ml = m.Env.PyDict_SetItem(m, b, fF, s)
	a = m.M
	fG = ml
b7:
	fH = 0
	if fG < fH {
		p = aY
		q = fH
		r = s
		goto e
	}
	fI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < fI {
		goto aq
	}
	fJ = fI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = fJ
	if fJ != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
aq:
	fK = 143
	a1 = m.G1
	mn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[515])))
	mo = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[480])))
	mp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[453])))
	mq = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[516])))
	P = Fn7763(m, a1+712816, mn, mo, mp, mq)
	a = m.M
	if P == 0 {
		n = fK
		goto d
	}
	mr = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, P)
	a = m.M
	ms = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mt = m.G9
	mu = m.G1
	fL = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[517])))
	if ms != mt {
		goto b8
	}
	mv = m.Env.PyDict_SetItem(m, b, fL, P)
	a = m.M
	fM = mv
b9:
	fN = 0
	if fM < fN {
		p = fK
		q = fN
		r = P
		goto e
	}
	fO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < fO {
		goto ar
	}
	fP = fO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = fP
	if fP != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ar:
	fQ = 157
	a2 = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[518])))
	my = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[480])))
	mz = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[453])))
	mA = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[519])))
	Q = Fn7763(m, a2+712832, mx, my, mz, mA)
	a = m.M
	if Q == 0 {
		n = fQ
		goto d
	}
	mB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Q)
	a = m.M
	mC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mD = m.G9
	mE = m.G1
	fR = *(*int32)(unsafe.Add(a, uint32(mE)+uint32(_consts[520])))
	if mC != mD {
		goto ca
	}
	mF = m.Env.PyDict_SetItem(m, b, fR, Q)
	a = m.M
	fS = mF
cb:
	fT = 0
	if fS < fT {
		p = fQ
		q = fT
		r = Q
		goto e
	}
	fU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < fU {
		goto as
	}
	fV = fU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = fV
	if fV != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
as:
	fW = 179
	a3 = m.G1
	mH = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[521])))
	mI = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[480])))
	mJ = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[453])))
	mK = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[522])))
	R = Fn7763(m, a3+712848, mH, mI, mJ, mK)
	a = m.M
	if R == 0 {
		n = fW
		goto d
	}
	mL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, R)
	a = m.M
	mM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mN = m.G9
	mO = m.G1
	fX = *(*int32)(unsafe.Add(a, uint32(mO)+uint32(_consts[523])))
	if mM != mN {
		goto cc
	}
	mP = m.Env.PyDict_SetItem(m, b, fX, R)
	a = m.M
	fY = mP
cd:
	fZ = 0
	if fY < fZ {
		p = fW
		q = fZ
		r = R
		goto e
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < f0 {
		goto at
	}
	f1 = f0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = f1
	if f1 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
at:
	f2 = 197
	a4 = m.G1
	mR = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[524])))
	mS = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[480])))
	mT = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[453])))
	mU = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[525])))
	S = Fn7763(m, a4+712864, mR, mS, mT, mU)
	a = m.M
	if S == 0 {
		n = f2
		goto d
	}
	mV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, S)
	a = m.M
	mW = *(*int32)(unsafe.Add(a, uint32(b)+4))
	mX = m.G9
	mY = m.G1
	f3 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[526])))
	if mW != mX {
		goto ce
	}
	mZ = m.Env.PyDict_SetItem(m, b, f3, S)
	a = m.M
	f4 = mZ
cf:
	f5 = 0
	if f4 < f5 {
		p = f2
		q = f5
		r = S
		goto e
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < f6 {
		goto au
	}
	f7 = f6 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = f7
	if f7 != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
au:
	f8 = 238
	a5 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[527])))
	m2 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[480])))
	m3 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[453])))
	m4 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[528])))
	T = Fn7763(m, a5+712880, m1, m2, m3, m4)
	a = m.M
	if T == 0 {
		n = f8
		goto d
	}
	m5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, T)
	a = m.M
	m6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	m7 = m.G9
	m8 = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(m8)+uint32(_consts[529])))
	if m6 != m7 {
		goto cg
	}
	m9 = m.Env.PyDict_SetItem(m, b, f9, T)
	a = m.M
	ga = m9
ch:
	gb = 0
	if ga < gb {
		p = f8
		q = gb
		r = T
		goto e
	}
	gc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < gc {
		goto av
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = gd
	if gd != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
av:
	ge = 341
	a6 = m.G1
	nb = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[530])))
	nc = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[480])))
	nd = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[453])))
	ne = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[531])))
	U = Fn7763(m, a6+712896, nb, nc, nd, ne)
	a = m.M
	if U == 0 {
		n = ge
		goto d
	}
	nf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, U)
	a = m.M
	ng = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nh = m.G9
	ni = m.G1
	gf = *(*int32)(unsafe.Add(a, uint32(ni)+uint32(_consts[532])))
	if ng != nh {
		goto ci
	}
	nj = m.Env.PyDict_SetItem(m, b, gf, U)
	a = m.M
	gg = nj
cj:
	gh = 0
	if gg < gh {
		p = ge
		q = gh
		r = U
		goto e
	}
	gi = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < gi {
		goto aw
	}
	gj = gi + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = gj
	if gj != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
aw:
	gk = 347
	a7 = m.G1
	nl = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[533])))
	nm = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[480])))
	nn = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[453])))
	no = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[534])))
	V = Fn7763(m, a7+712912, nl, nm, nn, no)
	a = m.M
	if V == 0 {
		n = gk
		goto d
	}
	np = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, V)
	a = m.M
	nq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nr = m.G9
	ns = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(ns)+uint32(_consts[472])))
	if nq != nr {
		goto ck
	}
	nt = m.Env.PyDict_SetItem(m, b, gl, V)
	a = m.M
	gm = nt
cl:
	gn = 0
	if gm < gn {
		p = gk
		q = gn
		r = V
		goto e
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < gp {
		goto ax
	}
	gq = gp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = gq
	if gq != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	gr = 361
	a8 = m.G1
	nv = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[535])))
	nw = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[480])))
	nx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[453])))
	ny = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[536])))
	W = Fn7763(m, a8+712928, nv, nw, nx, ny)
	a = m.M
	if W == 0 {
		n = gr
		goto d
	}
	nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	nA = *(*int32)(unsafe.Add(a, uint32(b)+4))
	nB = m.G9
	nC = m.G1
	gs = *(*int32)(unsafe.Add(a, uint32(nC)+uint32(_consts[473])))
	if nA != nB {
		goto cm
	}
	nD = m.Env.PyDict_SetItem(m, b, gs, W)
	a = m.M
	gt = nD
cn:
	gu = 0
	if gt < gu {
		p = gr
		q = gu
		r = W
		goto e
	}
	gv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < gv {
		goto ay
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = gw
	if gw != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
ay:
	gx = 17
	gy = m.G1
	nF = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[471])))
	nG = *(*int32)(unsafe.Add(a, uint32(gy)+uint32(_consts[456])))
	av = Fn7764(m, nF, nG, b)
	a = m.M
	if av == 0 {
		n = gx
		goto d
	}
	nH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, av)
	a = m.M
	gz = 0
	gA = m.G1
	nI = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[453])))
	nJ = *(*int32)(unsafe.Add(a, uint32(gA)+uint32(_consts[471])))
	nK = m.Env.PyDict_SetItem(m, nI, nJ, av)
	a = m.M
	if nK < gz {
		p = gx
		q = gz
		r = av
		goto e
	}
	gB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < gB {
		goto az
	}
	gC = gB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = gC
	if gC != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
az:
	gD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < gD {
		goto aA
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = gE
	if gE != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
aA:
	a9 = m.G1
	nL = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[472])))
	nM = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[480])))
	nN = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[453])))
	nO = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[537])))
	X = Fn7763(m, a9+712944, nL, nM, nN, nO)
	a = m.M
	if X != 0 {
		goto co
	}
	d = i
	e = 373
	goto a
b1:
	lW = m.Env.PyObject_GetAttr(m, O, fq)
	a = m.M
	aN = lW
	goto b2
b3:
	l4 = m.Env.PyObject_SetItem(m, b, fx, au)
	a = m.M
	fy = l4
	goto b4
b6:
	mm = m.Env.PyObject_SetItem(m, b, fF, s)
	a = m.M
	fG = mm
	goto b7
b8:
	mw = m.Env.PyObject_SetItem(m, b, fL, P)
	a = m.M
	fM = mw
	goto b9
ca:
	mG = m.Env.PyObject_SetItem(m, b, fR, Q)
	a = m.M
	fS = mG
	goto cb
cc:
	mQ = m.Env.PyObject_SetItem(m, b, fX, R)
	a = m.M
	fY = mQ
	goto cd
ce:
	m0 = m.Env.PyObject_SetItem(m, b, f3, S)
	a = m.M
	f4 = m0
	goto cf
cg:
	na = m.Env.PyObject_SetItem(m, b, f9, T)
	a = m.M
	ga = na
	goto ch
ci:
	nk = m.Env.PyObject_SetItem(m, b, gf, U)
	a = m.M
	gg = nk
	goto cj
ck:
	nu = m.Env.PyObject_SetItem(m, b, gl, V)
	a = m.M
	gm = nu
	goto cl
cm:
	nE = m.Env.PyObject_SetItem(m, b, gs, W)
	a = m.M
	gt = nE
	goto cn
co:
	nP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, X)
	a = m.M
	nQ = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(nQ)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(X)+64)) = ca
	gF = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < gF {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(ca))) = gF + 1
cp:
	gG = 0
	gH = m.G1
	nR = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[453])))
	nS = *(*int32)(unsafe.Add(a, uint32(gH)+uint32(_consts[472])))
	nT = m.Env.PyDict_SetItem(m, nR, nS, X)
	a = m.M
	if !(gG <= nT) {
		f = 373
		g = X
		h = gG
		goto b
	}
	gI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < gI {
		goto aB
	}
	gJ = gI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = gJ
	if gJ != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
aB:
	ba = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[473])))
	nV = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[480])))
	nW = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[453])))
	nX = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[539])))
	Y = Fn7763(m, ba+712960, nU, nV, nW, nX)
	a = m.M
	if Y == 0 {
		d = i
		e = 386
		goto a
	}
	nY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Y)
	a = m.M
	nZ = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(nZ)+uint32(_consts[538])))
	*(*int32)(unsafe.Add(a, uint32(Y)+64)) = cb
	gK = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < gK {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(cb))) = gK + 1
cq:
	gL = 0
	gM = m.G1
	n0 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[453])))
	n1 = *(*int32)(unsafe.Add(a, uint32(gM)+uint32(_consts[473])))
	n2 = m.Env.PyDict_SetItem(m, n0, n1, Y)
	a = m.M
	if !(gL <= n2) {
		f = 386
		g = Y
		h = gL
		goto b
	}
	gN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < gN {
		goto aC
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = gO
	if gO != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
aC:
	bb = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[476])))
	n4 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[480])))
	n5 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[453])))
	n6 = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[540])))
	aw = Fn7763(m, bb+712976, n3, n4, n5, n6)
	a = m.M
	if aw == 0 {
		d = i
		e = 398
		goto a
	}
	n7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aw)
	a = m.M
	gP = 0
	gQ = m.G1
	n8 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[453])))
	n9 = *(*int32)(unsafe.Add(a, uint32(gQ)+uint32(_consts[476])))
	oa = m.Env.PyDict_SetItem(m, n8, n9, aw)
	a = m.M
	if !(gP <= oa) {
		f = 398
		g = aw
		h = gP
		goto b
	}
	gR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < gR {
		goto aD
	}
	gS = gR + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = gS
	if gS != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
aD:
	bc = m.G1
	ob = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[474])))
	oc = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[480])))
	od = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[453])))
	oe = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[541])))
	ax = Fn7763(m, bc+712992, ob, oc, od, oe)
	a = m.M
	if ax == 0 {
		d = i
		e = 416
		goto a
	}
	of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ax)
	a = m.M
	gT = 0
	gU = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[453])))
	oh = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[474])))
	oi = m.Env.PyDict_SetItem(m, og, oh, ax)
	a = m.M
	if !(gT <= oi) {
		f = 416
		g = ax
		h = gT
		goto b
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < gV {
		goto aE
	}
	gW = gV + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = gW
	if gW != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
aE:
	bd = m.G1
	oj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[475])))
	ok = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[480])))
	ol = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[453])))
	om = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[542])))
	Z = Fn7763(m, bd+713008, oj, ok, ol, om)
	a = m.M
	if Z == 0 {
		d = i
		e = 447
		goto a
	}
	on = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, Z)
	a = m.M
	oo = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(oo)+uint32(_consts[543])))
	*(*int32)(unsafe.Add(a, uint32(Z)+64)) = cc
	gX = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < gX {
		goto cr
	}
	*(*int32)(unsafe.Add(a, uint32(cc))) = gX + 1
cr:
	gY = 0
	gZ = m.G1
	op = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[453])))
	oq = *(*int32)(unsafe.Add(a, uint32(gZ)+uint32(_consts[475])))
	or = m.Env.PyDict_SetItem(m, op, oq, Z)
	a = m.M
	if !(gY <= or) {
		f = 447
		g = Z
		h = gY
		goto b
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < g0 {
		goto aF
	}
	g1 = g0 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = g1
	if g1 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
aF:
	os = m.G1
	ot = *(*int32)(unsafe.Add(a, uint32(os)+uint32(_consts[468])))
	aO = Fn7761(m, ot)
	a = m.M
	if aO == 0 {
		d = i
		e = 472
		goto a
	}
	g2 = 0
	ou = m.G1
	ov = *(*int32)(unsafe.Add(a, uint32(ou)+uint32(_consts[469])))
	g3 = Fn7765(m, aO, ov)
	a = m.M
	if !(g2 <= g3) {
		f = 472
		g = aO
		h = g2
		goto b
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < g4 {
		goto aG
	}
	g5 = g4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = g5
	if g5 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
aG:
	if g3 == 0 {
		goto t
	}
	cd = 475
	ow = m.G1
	ox = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[474])))
	be = Fn7761(m, ox)
	a = m.M
	if be == 0 {
		d = i
		e = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	oy = m.G1
	oz = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[544])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = oz
	bf = Fn7762(m, be, c+132, -2147483647)
	a = m.M
	g6 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < g6 {
		goto aH
	}
	g7 = g6 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = g7
	if g7 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aH:
	if bf == 0 {
		d = i
		e = cd
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 0
	oA = m.G1
	oB = *(*int32)(unsafe.Add(a, uint32(oA)+uint32(_consts[545])))
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = bf
	bw = Fn7762(m, oB, c+132, -2147483647)
	a = m.M
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < g8 {
		goto aI
	}
	g9 = g8 + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = g9
	if g9 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aI:
	if bw == 0 {
		d = i
		e = cd
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ha {
		goto t
	}
	hb = ha + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = hb
	if hb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
t:
	aa = m.Env.PyDict_New(m)
	a = m.M
	if aa == 0 {
		goto c
	}
	hc = 0
	hd = 1
	he = m.G1
	oC = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[546])))
	oD = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[547])))
	oE = m.Env.PyDict_SetItem(m, aa, oC, oD)
	a = m.M
	if oE < hc {
		f = hd
		g = aa
		h = hc
		goto b
	}
	hf = 0
	hg = m.G1
	oF = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[453])))
	oG = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[548])))
	oH = m.Env.PyDict_SetItem(m, oF, oG, aa)
	a = m.M
	if oH < hf {
		f = hd
		g = aa
		h = hf
		goto b
	}
	hh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < hh {
		goto g
	}
	hi = hh + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = hi
	if hi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto g
aN:
	oP = m.Env.PyErr_Occurred(m)
	a = m.M
	if oP != 0 {
		goto g
	}
	oQ = m.G1
	oR = m.G3
	oS = *(*int32)(unsafe.Add(a, uint32(oR)))
	m.Env.PyErr_SetString(m, oS, oQ+30025)
	a = m.M
	goto g
aP:
	hR = 0
	goto aQ
}
func Fn9093(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = Fn9094(m)
	return a
}
func Fn9766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var hF, b, b7, hG, aV, b8, bj, b9, bk, ca, hH, hI, bl, cb, bm, cc int32
	var aW, hJ, hK, hL, hM, hN, cd, bn, bo, ce, hO, cf, cg, bp, aw, ax int32
	var hP, hQ, hR, hS, ch, c, d, ay, ci, hT, cj, hU, ck, hV, hW, C int32
	var cl, cm, hX, hY, hZ, h0, cn, co, cp, cq, cr, bq, h1, h2, cs, h3 int32
	var br, ct, h4, h5, h6, cu, h7, cv, h8, h9, V, cw, ia, bs, ib, aF int32
	var cx, cy, ic, id, ie, cz, bt, aG, cA, cB, cC, cD, cE, cF, cG, ig int32
	var aX, ih, cH, ii, cI, ij, N, ik, cJ, il, cK, im, in, k, cL, cM int32
	var cN, cO, cP, az, cQ, cR, cS, cT, aY, cU, cV, aA, aB, cW, cX, io int32
	var ip, aC, cY, cZ, c0, c1, bu, aH, c2, c3, c4, c5, iq, c6, ir, is int32
	var Y, bv, aZ, c7, it, bw, iu, aI, c8, c9, iv, iw, ix, da, Z, db int32
	var dc, dd, de, df, dg, dh, iy, iz, di, dj, dk, dl, iA, dm, iB, dn int32
	var iC, iD, aa, do, iE, iF, iG, H, dp, dq, iH, iI, iJ, iK, dr, ds int32
	var dt, du, dv, dw, iL, iM, dx, bx, dy, dz, iN, by, dA, iO, iP, i int32
	var iQ, dB, iR, dC, iS, iT, ab, bz, a0, dD, iU, bA, iV, aJ, dE, dF int32
	var iW, iX, iY, dG, ac, dH, dI, dJ, dK, dL, iZ, a1, i0, dM, i1, i2 int32
	var ad, i3, i4, ae, dN, dO, i5, dP, i6, dQ, i7, i8, dR, dS, dT, dU int32
	var i9, dV, ja, jb, af, bB, a2, dW, jc, bC, jd, aK, dX, dY, je, jf int32
	var jg, dZ, ag, d0, d1, d2, d3, d4, jh, d5, ji, d6, jj, jk, I, d7 int32
	var d8, d9, jl, ea, eb, bD, aL, ec, x, ed, ee, ef, bE, eg, eh, ei int32
	var ej, jm, ek, jn, el, jo, jp, z, em, en, jq, jr, O, eo, bF, ep int32
	var eq, er, bG, es, et, js, eu, jt, ev, ju, jv, P, jw, ew, jx, ex int32
	var jy, jz, l, ey, ez, jA, jB, jC, jD, eA, eB, eC, ah, eD, jE, eE int32
	var jF, eF, jG, jH, ai, a3, jI, jJ, p, eG, eH, eI, jK, jL, jM, jN int32
	var eJ, eK, aM, jO, eL, jP, eM, jQ, jR, J, a4, eN, jS, eO, jT, eP int32
	var jU, jV, K, eQ, eR, eS, eT, eU, eV, jW, eW, eX, aN, bH, eY, aj int32
	var eZ, e0, jX, jY, jZ, e1, e2, e3, e4, e5, bI, e6, e7, a5, e8, e9 int32
	var fa, a6, j0, j1, j2, bJ, bK, bL, j3, bM, j4, j5, j6, j7, j8, bN int32
	var fb, j9, fc, ka, kb, D, fd, fe, kc, kd, ff, fg, bO, fh, fi, fj int32
	var fk, fl, ke, fm, kf, kg, kh, ki, kj, Q, kk, fn, kl, fo, km, kn int32
	var R, ko, fp, kp, fq, kq, kr, n, bP, fr, fs, ks, kt, ku, kv, ft int32
	var fu, fv, ak, fw, kw, fx, kx, fy, ky, kz, al, kA, kB, q, fz, fA int32
	var kC, kD, kE, kF, fB, fC, fD, am, fE, kG, fF, kH, fG, kI, kJ, an int32
	var kK, kL, kM, aO, fH, fI, fJ, kN, aP, fK, fL, kO, ao, kP, fM, kQ int32
	var fN, kR, kS, fO, fP, fQ, fR, bQ, bR, kT, kU, kV, fS, ap, fT, kW int32
	var fU, kX, fV, kY, kZ, S, a7, k0, fW, k1, fX, k2, k3, E, fY, fZ int32
	var k4, k5, k6, k7, f0, f1, f2, f3, f4, k8, f5, k9, aQ, f6, f7, bS int32
	var T, r, f8, la, f9, lb, ga, lc, ld, gb, gc, gd, le, ge, lf, gf int32
	var lg, lh, F, gg, li, lj, lk, ll, gh, gi, gj, gk, lm, gl, ln, gm int32
	var lo, lp, A, gn, gp, gq, lq, lr, aD, gr, bT, gs, gt, gu, bU, bV int32
	var gv, gw, gx, gy, G, o, ls, gz, lt, gA, lu, lv, a8, bW, bX, gB int32
	var bY, lw, gC, aR, lx, j, gD, gE, bZ, gF, gG, gH, gI, ly, gJ, lz int32
	var gK, lA, lB, lC, lD, lE, lF, gL, lG, aq, b0, b1, gM, aE, ar, gN int32
	var gO, gP, gQ, gR, lH, gS, lI, gT, lJ, lK, gU, gV, gW, gX, lL, gY int32
	var lM, gZ, lN, lO, as, g0, lP, lQ, g1, g2, g3, g4, lR, g5, lS, g6 int32
	var lT, lU, lV, lW, g7, g8, g9, lX, lY, ha, aS, hb, hc, hd, he, hf int32
	var hg, b2, b3, b4, hh, W, X, s, t, u, v, hi, hj, at, au, av int32
	var e, f, g, h, a9, hk, hl, hm, hn, w, y, B, ba, ho, hp, bb int32
	var hq, hr, hs, lZ, b5, bc, bd, b6, ht, L, U, hu, hv, be, hw, hx int32
	var bf, hy, hz, aT, bg, l4, l5, l6, bh, hA, hB, bi, hC, hD, hE, aU int32
	var l7 int64
	_, _, _ = hL, lF, l6
	hF = m.G0
	b = hF - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	b7 = m.G1
	hG = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[549])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = hG
	l7 = *(*int64)(unsafe.Add(a, uint32(b7)+uint32(_consts[550])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l7
	if l3 == 0 {
		goto E
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aV < 0 {
		goto j
	}
	if aV == 0 {
		goto E
	}
	b8 = l1 + l2<<2
	switch l2 {
	case 0:
		goto a9
	case 1:
		goto F
	case 2:
		goto ba
	default:
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	aW = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aW + 82507
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aW + 18628
	hJ = m.G13
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hL = m.Env.PyErr_Format(m, hK, aW+88888, b+16)
	a = m.M
k:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bi == 0 {
		goto o
	}
	hC = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < hC {
		goto o
	}
	hD = hC + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = hD
	if hD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
o:
	hE = m.G1
	Fn9467(m, hE+82488, 1171, hE+2593)
	a = m.M
	aU = 0
l:
	m.G0 = b + 128
	return aU
j:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bh == 0 {
		goto k
	}
	hA = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < hA {
		goto k
	}
	hB = hA + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = hB
	if hB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
	goto k
i:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = aT
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	bg = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bg + 82507
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bg + 18628
	l4 = m.G13
	l5 = *(*int32)(unsafe.Add(a, uint32(l4)))
	l6 = m.Env.PyErr_Format(m, l5, bg+88888, b+48)
	a = m.M
	goto j
bc:
	aT = aw + 2
	goto i
bd:
	aT = aw + 3
	goto i
m:
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	ci = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ci {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ci + 1
be:
	hT = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(hT)+uint32(_consts[551])))
	hU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(hU)+72))
	if ck == 0 {
		goto bf
	}
	hV = m.T0[ck].(func(*base.Module, int32, int32) int32)(m, c, cj)
	a = m.M
	C = hV
bg:
	cl = 1174
	if C != 0 {
		goto bh
	}
	cm = 0
	e = cm
	f = d
	g = cm
	h = cl
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a9 == 0 {
		goto p
	}
	hk = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < hk {
		goto p
	}
	hl = hk + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = hl
	if hl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
p:
	if g == 0 {
		w = e
		y = f
		B = h
		goto c
	}
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < hm {
		w = e
		y = f
		B = h
		goto c
	}
	hn = hm + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = hn
	if hn != 0 {
		w = e
		y = f
		B = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	w = e
	y = f
	B = h
c:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ba == 0 {
		goto q
	}
	ho = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ho {
		goto q
	}
	hp = ho + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = hp
	if hp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
q:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bb == 0 {
		goto r
	}
	hq = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < hq {
		goto r
	}
	hr = hq + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = hr
	if hr != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
r:
	hs = m.G1
	Fn9467(m, hs+82488, B, hs+2593)
	a = m.M
	if w != 0 {
		goto bi
	}
	L = 0
	U = y
h:
	hu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < hu {
		goto G
	}
	hv = hu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = hv
	if hv != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if be == 0 {
		goto s
	}
	hw = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < hw {
		goto s
	}
	hx = hw + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = hx
	if hx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
s:
	bf = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bf == 0 {
		aU = L
		goto l
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < hy {
		aU = L
		goto l
	}
	hz = hy + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = hz
	if hz != 0 {
		aU = L
		goto l
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	aU = L
	goto l
H:
	cd = (2 - l2) & 3
	if cd == 0 {
		bp = l2
		goto bj
	}
	bn = l2
	bo = b + 80 + l2<<2
	ce = cd
bk:
	hO = *(*int32)(unsafe.Add(a, uint32(bo)))
	if hO == 0 {
		aT = bn
		goto i
	}
	cf = bn + 1
	cg = ce + -1
	if cg != 0 {
		bn = cf
		bo = bo + 4
		ce = cg
		goto bk
	}
	bp = cf
bj:
	if uint32(l2+1) < 3 {
		goto m
	}
	aw = bp
	ax = b + 80 + bp<<2
bl:
	hP = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hP == 0 {
		aT = aw
		goto i
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ax+4)))
	if hQ != 0 {
		goto bm
	}
	aT = aw + 1
	goto i
a9:
	hM = m.G1
	hN = Fn9620(m, l3, b8, b+88, b+80, l2, aV, hM+82507)
	a = m.M
	if hN < 0 {
		goto j
	}
	goto H
E:
	if l2 != 2 {
		goto bb
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cb = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < cb {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(bl))) = cb + 1
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < cc {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = cc + 1
bo:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bm
	goto m
F:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < ca {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(bk))) = ca + 1
bp:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bk
	hH = m.G1
	hI = Fn9620(m, l3, b8, b+88, b+80, l2, aV, hH+82507)
	a = m.M
	if hI < 0 {
		goto j
	}
	if 1 < uint32(l2) {
		goto m
	}
	goto H
ba:
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < b9 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = b9 + 1
bq:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bj
	goto F
bm:
	hR = *(*int32)(unsafe.Add(a, uint32(ax+8)))
	if hR == 0 {
		goto bc
	}
	hS = *(*int32)(unsafe.Add(a, uint32(ax+12)))
	if hS == 0 {
		goto bd
	}
	ch = aw + 4
	if ch != 2 {
		aw = ch
		ax = ax + 16
		goto bl
	}
	goto m
bf:
	hW = m.Env.PyObject_GetAttr(m, c, cj)
	a = m.M
	C = hW
	goto bg
I:
	if 1073741823 < b5 {
		L = bc
		U = bd
		goto h
	}
	ht = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(b6))) = ht
	if ht != 0 {
		L = bc
		U = bd
		goto h
	}
	m.Env.X_Py_Dealloc(m, b6)
	a = m.M
	L = bc
	U = bd
	goto h
bh:
	hX = m.G11
	if C == hX {
		goto J
	}
	hY = m.G12
	if C == hY {
		goto J
	}
	hZ = m.G5
	if C != hZ {
		goto br
	}
J:
	h0 = m.G11
	cp = base.B2i32(C == h0)
bs:
	cq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cq {
		goto K
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cr
	if cr != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if cp != 0 {
		goto bt
	}
	bq = 0
	h1 = m.G1
	h2 = *(*int32)(unsafe.Add(a, uint32(h1)+uint32(_consts[552])))
	cs = Fn9767(m, d, h2)
	a = m.M
	if cs < bq {
		at = bq
		au = d
		av = cl
		goto g
	}
	if cs == 0 {
		goto bu
	}
bt:
	h3 = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(h3)+uint32(_consts[553])))
	ct = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ct {
		L = br
		U = d
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(br))) = ct + 1
	h4 = m.G1
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+uint32(_consts[553])))
	L = h5
	U = d
	goto h
g:
	e = at
	f = au
	g = 0
	h = av
	goto a
b:
	hi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < hi {
		at = s
		au = u
		av = v
		goto g
	}
	hj = hi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = hj
	if hj != 0 {
		at = s
		au = u
		av = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	at = s
	au = u
	av = v
	goto g
br:
	cn = 0
	co = m.Env.PyObject_IsTrue(m, C)
	a = m.M
	if cn <= co {
		cp = co
		goto bs
	}
	s = cn
	t = C
	u = d
	v = 1174
	goto b
bu:
	h6 = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(h6)+uint32(_consts[554])))
	h7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(h7)+72))
	if cv == 0 {
		goto bv
	}
	h8 = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, c, cu)
	a = m.M
	V = h8
bw:
	if V != 0 {
		goto bx
	}
	e = bq
	f = d
	g = 0
	h = 1178
	goto a
bv:
	h9 = m.Env.PyObject_GetAttr(m, c, cu)
	a = m.M
	V = h9
	goto bw
bx:
	cw = m.G1
	ia = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[555])))
	bs = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[556])))
	ib = *(*int32)(unsafe.Add(a, uint32(bs)+12))
	aF = m.Env.X_PyDict_GetItem_KnownHash(m, ia, bs, ib)
	a = m.M
	if aF == 0 {
		goto by
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < cx {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = cx + 1
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = aF
bA:
	cA = 0
	cB = Fn9641(m, V, aG)
	a = m.M
	if cB < cA {
		cI = cA
		goto L
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cC {
		goto M
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cD
	if cD != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
M:
	cE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < cE {
		goto N
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cF
	if cF != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
N:
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cG
	ig = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ig)+72))
	if cB == cG {
		goto bB
	}
	ih = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(ih)+uint32(_consts[557])))
	if aX == 0 {
		goto bC
	}
	ii = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, cH)
	a = m.M
	N = ii
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = N
	if N != 0 {
		goto bE
	}
	w = 0
	y = d
	B = 1180
	goto c
e:
	iQ = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(iQ)+uint32(_consts[554])))
	iR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dC = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	if dC == 0 {
		goto bF
	}
	iS = m.T0[dC].(func(*base.Module, int32, int32) int32)(m, c, dB)
	a = m.M
	ab = iS
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	bz = 1193
	a0 = 0
	if ab == a0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	dD = m.G1
	iU = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[555])))
	bA = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[558])))
	iV = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	aJ = m.Env.X_PyDict_GetItem_KnownHash(m, iU, bA, iV)
	a = m.M
	if aJ == 0 {
		goto bH
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < dE {
		ac = aJ
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = dE + 1
	ac = aJ
O:
	dH = Fn9641(m, ab, ac)
	a = m.M
	if 0 <= dH {
		goto bI
	}
	s = i
	t = ac
	u = d
	v = 1193
	goto b
bB:
	iq = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[554])))
	if aX == 0 {
		goto bJ
	}
	ir = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, c, c6)
	a = m.M
	Y = ir
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	bv = 1183
	aZ = 0
	if Y == aZ {
		at = aZ
		au = d
		av = bv
		goto g
	}
	c7 = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[555])))
	bw = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[558])))
	iu = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	aI = m.Env.X_PyDict_GetItem_KnownHash(m, it, bw, iu)
	a = m.M
	if aI == 0 {
		goto bL
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < c8 {
		Z = aI
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = c8 + 1
	Z = aI
P:
	db = 0
	dc = Fn9641(m, Y, Z)
	a = m.M
	if db <= dc {
		goto bM
	}
	s = db
	t = Z
	u = d
	v = 1183
	goto b
bC:
	ij = m.Env.PyObject_GetAttr(m, c, cH)
	a = m.M
	N = ij
	goto bD
L:
	s = cI
	t = V
	u = d
	v = 1178
	goto b
by:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy == 0 {
		goto Q
	}
	ic = m.G15
	id = *(*int32)(unsafe.Add(a, uint32(ic)))
	ie = m.Env.PyErr_GivenExceptionMatches(m, cy, id)
	a = m.M
	if ie != 0 {
		goto bN
	}
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cz
	cI = cz
	goto L
Q:
	bt = Fn9486(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	if bt != 0 {
		aG = bt
		goto bA
	}
	s = 0
	t = V
	u = d
	v = 1178
	goto b
bN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
bE:
	ik = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ik)+uint32(_consts[559])))
	il = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(il)+72))
	if cK == 0 {
		goto bO
	}
	im = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, N, cJ)
	a = m.M
	k = im
bP:
	if k != 0 {
		goto bQ
	}
	cL = 0
	e = cL
	f = d
	g = cL
	h = 1180
	goto a
bO:
	in = m.Env.PyObject_GetAttr(m, N, cJ)
	a = m.M
	k = in
	goto bP
bQ:
	cM = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cM {
		goto R
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cN
	if cN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
R:
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cO
	cP = m.Env.PyObject_Size(m, k)
	a = m.M
	if cP == -1 {
		w = k
		y = d
		B = 1181
		goto c
	}
	az = m.Env.PyLong_FromSsize_t(m, cP)
	a = m.M
	if az == 0 {
		e = k
		f = d
		g = cO
		h = 1181
		goto a
	}
	cQ = Fn9666(m, d, az)
	a = m.M
	if !(0 <= cQ) {
		s = k
		t = az
		u = d
		v = 1181
		goto b
	}
	cR = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < cR {
		goto S
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = cS
	if cS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
S:
	if cQ == 0 {
		i = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	cT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cT {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cT + 1
bR:
	aY = 1182
	cU = 0
	cV = m.Env.PyObject_Size(m, k)
	a = m.M
	if cV == -1 {
		e = k
		f = d
		g = cU
		h = aY
		goto a
	}
	aA = m.Env.PyLong_FromSsize_t(m, cV)
	a = m.M
	if aA == 0 {
		e = k
		f = d
		g = cU
		h = aY
		goto a
	}
	aB = Fn9761(m, d, aA, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aB
	if aB == 0 {
		e = k
		f = d
		g = aA
		h = aY
		goto a
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < cW {
		goto T
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = cX
	if cX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	io = m.G1
	ip = *(*int32)(unsafe.Add(a, uint32(io)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aC = m.Env.PyObject_VectorcallMethod(m, ip, b+88, int32(-2147483646), int32(0))
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cY {
		goto U
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cZ
	if cZ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	c0 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < c0 {
		goto V
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = c1
	if c1 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
V:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bu
	if aC == bu {
		e = k
		f = d
		g = bu
		h = aY
		goto a
	}
	aH = Fn9667(m, k, aC, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	if aH == 0 {
		s = k
		t = aC
		u = d
		v = 1182
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < c2 {
		goto W
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = c3
	if c3 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
W:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if !(c4 <= 1073741823) {
		i = aH
		goto e
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c5
	if c5 != 0 {
		i = aH
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = aH
	goto e
bJ:
	is = m.Env.PyObject_GetAttr(m, c, c6)
	a = m.M
	Y = is
	goto bK
bL:
	c9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c9 == 0 {
		goto bS
	}
	iv = m.G15
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	ix = m.Env.PyErr_GivenExceptionMatches(m, c9, iw)
	a = m.M
	if ix == 0 {
		at = aZ
		au = d
		av = bv
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bS:
	da = Fn9486(m, bw)
	a = m.M
	if da == 0 {
		at = aZ
		au = d
		av = bv
		goto g
	}
	Z = da
	goto P
bM:
	dd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < dd {
		goto X
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = de
	if de != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	df = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < df {
		goto Y
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = dg
	if dg != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
Y:
	if dc == 0 {
		goto bT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c
	dh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dh {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 1
bU:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	iy = m.G1
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	di = 0
	dj = m.Env.PyObject_VectorcallMethod(m, iz, b+88, int32(-2147483646), di)
	a = m.M
	dk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dk {
		goto Z
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dl
	if dl != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	if dj != 0 {
		i = dj
		goto e
	}
	e = 0
	f = d
	g = di
	h = 1184
	goto a
bT:
	iA = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(iA)+uint32(_consts[557])))
	iB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	if dn == 0 {
		goto bV
	}
	iC = m.T0[dn].(func(*base.Module, int32, int32) int32)(m, c, dm)
	a = m.M
	aa = iC
bW:
	if aa != 0 {
		goto bX
	}
	do = 0
	e = do
	f = d
	g = do
	h = 1188
	goto a
bV:
	iD = m.Env.PyObject_GetAttr(m, c, dm)
	a = m.M
	aa = iD
	goto bW
bX:
	iE = m.G1
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+uint32(_consts[561])))
	iG = m.G11
	H = Fn9768(m, aa, iF, iG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = H
	if H == 0 {
		s = 0
		t = aa
		u = d
		v = 1188
		goto b
	}
	dp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < dp {
		goto aa
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = dq
	if dq != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aa:
	iH = m.G11
	if H == iH {
		goto ab
	}
	iI = m.G12
	if H == iI {
		goto ab
	}
	iJ = m.G5
	if H != iJ {
		goto bY
	}
ab:
	iK = m.G11
	dt = base.B2i32(H == iK)
bZ:
	du = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < du {
		goto ac
	}
	dv = du + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = dv
	if dv != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
ac:
	if dt == 0 {
		goto b0
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dw {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dw + 1
b1:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[560])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	dx = 0
	bx = m.Env.PyObject_VectorcallMethod(m, iM, b+88, int32(-2147483646), dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bx
	dy = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < dy {
		goto ad
	}
	dz = dy + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = dz
	if dz != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ad:
	if bx != 0 {
		i = bx
		goto e
	}
	e = 0
	f = d
	g = dx
	h = 1189
	goto a
bY:
	dr = 0
	ds = m.Env.PyObject_IsTrue(m, H)
	a = m.M
	if dr <= ds {
		dt = ds
		goto bZ
	}
	e = dr
	f = d
	g = 0
	h = 1188
	goto a
b0:
	iN = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(iN)+uint32(_consts[553])))
	dA = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < dA {
		i = by
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = dA + 1
	iO = m.G1
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[553])))
	i = iP
	goto e
bF:
	iT = m.Env.PyObject_GetAttr(m, c, dB)
	a = m.M
	ab = iT
	goto bG
bH:
	dF = m.Env.PyErr_Occurred(m)
	a = m.M
	if dF == 0 {
		goto b2
	}
	iW = m.G15
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	iY = m.Env.PyErr_GivenExceptionMatches(m, dF, iX)
	a = m.M
	if iY == 0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
b2:
	dG = Fn9486(m, bA)
	a = m.M
	if dG == 0 {
		e = i
		f = d
		g = a0
		h = bz
		goto a
	}
	ac = dG
	goto O
bI:
	dI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dI {
		goto ae
	}
	dJ = dI + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = dJ
	if dJ != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	dK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dK {
		goto af
	}
	dL = dK + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = dL
	if dL != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
af:
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(iZ)+72))
	if dH == 0 {
		goto b3
	}
	i0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[562])))
	if a1 == 0 {
		goto b4
	}
	i1 = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, dM)
	a = m.M
	ad = i1
b5:
	if ad != 0 {
		goto b6
	}
	e = i
	f = d
	g = 0
	h = 1194
	goto a
f:
	e = O
	f = x
	g = W
	h = X
	goto a
ag:
	W = hh
	X = 1198
	goto f
t:
	w = O
	y = x
	B = b4
	goto c
u:
	s = O
	t = b2
	u = x
	v = b3
	goto b
n:
	ls = m.G1
	gz = *(*int32)(unsafe.Add(a, uint32(ls)+uint32(_consts[563])))
	lt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gA = *(*int32)(unsafe.Add(a, uint32(lt)+72))
	if gA == 0 {
		goto b7
	}
	lu = m.T0[gA].(func(*base.Module, int32, int32) int32)(m, c, gz)
	a = m.M
	a8 = lu
b8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a8
	bW = 1216
	bX = 0
	if a8 == bX {
		e = G
		f = o
		g = bX
		h = bW
		goto a
	}
	gB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(gB)+56))
	if bY == 0 {
		goto ah
	}
	lw = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if lw == 0 {
		goto ah
	}
	gC = m.G5
	aR = m.Env.PySlice_New(m, gC, a8, gC)
	a = m.M
	if aR == 0 {
		goto ai
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	j = m.T0[lx].(func(*base.Module, int32, int32) int32)(m, G, aR)
	a = m.M
	gD = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < gD {
		goto aj
	}
	gE = gD + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = gE
	if gE != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = j
	if j == 0 {
		e = G
		f = o
		g = bX
		h = bW
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	gF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < gF {
		goto ak
	}
	gG = gF + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = gG
	if gG != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < gH {
		goto al
	}
	gI = gH + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = gI
	if gI != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
al:
	ly = m.G1
	gJ = *(*int32)(unsafe.Add(a, uint32(ly)+uint32(_consts[563])))
	lz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gK = *(*int32)(unsafe.Add(a, uint32(lz)+72))
	if gK == 0 {
		goto b9
	}
	lA = m.T0[gK].(func(*base.Module, int32, int32) int32)(m, c, gJ)
	a = m.M
	aq = lA
ca:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	b0 = 1217
	b1 = 0
	if aq != 0 {
		goto cb
	}
	e = j
	f = o
	g = b1
	h = b0
	goto a
b3:
	i9 = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[554])))
	if a1 == 0 {
		goto cc
	}
	ja = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, dV)
	a = m.M
	af = ja
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	bB = 1195
	a2 = 0
	if af == a2 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	dW = m.G1
	jc = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[555])))
	bC = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[556])))
	jd = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	aK = m.Env.X_PyDict_GetItem_KnownHash(m, jc, bC, jd)
	a = m.M
	if aK == 0 {
		goto ce
	}
	dX = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < dX {
		ag = aK
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = dX + 1
	ag = aK
am:
	d0 = Fn9641(m, af, ag)
	a = m.M
	if 0 <= d0 {
		goto cf
	}
	s = i
	t = ag
	u = d
	v = 1195
	goto b
b4:
	i2 = m.Env.PyObject_GetAttr(m, c, dM)
	a = m.M
	ad = i2
	goto b5
b6:
	i3 = m.G1
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)+uint32(_consts[552])))
	ae = Fn9769(m, ad, i4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	if ae == 0 {
		s = i
		t = ad
		u = d
		v = 1194
		goto b
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < dN {
		goto an
	}
	dO = dN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = dO
	if dO != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
an:
	i5 = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(i5)+uint32(_consts[551])))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dQ = *(*int32)(unsafe.Add(a, uint32(i6)+76))
	if dQ == 0 {
		goto cg
	}
	i7 = m.T0[dQ].(func(*base.Module, int32, int32, int32) int32)(m, c, dP, ae)
	a = m.M
	dR = i7
ch:
	dS = 0
	if dS <= dR {
		goto ci
	}
	e = i
	f = d
	g = dS
	h = 1194
	goto a
cg:
	i8 = m.Env.PyObject_SetAttr(m, c, dP, ae)
	a = m.M
	dR = i8
	goto ch
ci:
	dT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < dT {
		goto ao
	}
	dU = dT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = dU
	if dU != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	G = i
	o = d
	goto n
cc:
	jb = m.Env.PyObject_GetAttr(m, c, dV)
	a = m.M
	af = jb
	goto cd
ce:
	dY = m.Env.PyErr_Occurred(m)
	a = m.M
	if dY == 0 {
		goto cj
	}
	je = m.G15
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = m.Env.PyErr_GivenExceptionMatches(m, dY, jf)
	a = m.M
	if jg == 0 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
cj:
	dZ = Fn9486(m, bC)
	a = m.M
	if dZ == 0 {
		e = i
		f = d
		g = a2
		h = bB
		goto a
	}
	ag = dZ
	goto am
cf:
	d1 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < d1 {
		goto ap
	}
	d2 = d1 + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = d2
	if d2 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < d3 {
		goto aq
	}
	d4 = d3 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = d4
	if d4 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
aq:
	if d0 == 0 {
		goto ck
	}
	jh = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jh)+uint32(_consts[564])))
	ji = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(ji)+72))
	if d6 == 0 {
		goto cl
	}
	jj = m.T0[d6].(func(*base.Module, int32, int32) int32)(m, c, d5)
	a = m.M
	I = jj
cm:
	if I != 0 {
		goto cn
	}
	e = i
	f = d
	g = 0
	h = 1196
	goto a
d:
	f8 = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = f8
	la = m.G1
	f9 = *(*int32)(unsafe.Add(a, uint32(la)+uint32(_consts[551])))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ga = *(*int32)(unsafe.Add(a, uint32(lb)+76))
	if ga == f8 {
		goto co
	}
	lc = m.T0[ga].(func(*base.Module, int32, int32, int32) int32)(m, c, f9, r)
	a = m.M
	gb = lc
cp:
	if 0 <= gb {
		goto cq
	}
	b2 = r
	b3 = 1198
	goto u
ar:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	T = f7
	r = bS
	goto d
as:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if fS == 0 {
		goto cr
	}
	if 1073741823 < ap {
		goto at
	}
	fT = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = fT
	if fT != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
at:
	kW = m.G1
	fU = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[557])))
	kX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(kX)+72))
	if fV == 0 {
		goto cs
	}
	kY = m.T0[fV].(func(*base.Module, int32, int32) int32)(m, c, fU)
	a = m.M
	S = kY
ct:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	if S != 0 {
		goto cu
	}
	W = 0
	X = 1200
	goto f
ck:
	aM = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn9464(m, aM, b+116, b+112, b+108)
	a = m.M
	jO = m.G1
	eL = *(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[557])))
	jP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eM = *(*int32)(unsafe.Add(a, uint32(jP)+72))
	if eM == 0 {
		goto cv
	}
	jQ = m.T0[eM].(func(*base.Module, int32, int32) int32)(m, c, eL)
	a = m.M
	J = jQ
cw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = J
	a4 = 0
	if J == a4 {
		bJ = a4
		bK = a4
		bL = a4
		goto au
	}
	eN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < eN {
		goto cx
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = eN + 1
cx:
	jS = m.G1
	eO = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[564])))
	jT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(jT)+72))
	if eP == 0 {
		goto cy
	}
	jU = m.T0[eP].(func(*base.Module, int32, int32) int32)(m, c, eO)
	a = m.M
	K = jU
cz:
	if K != 0 {
		goto cA
	}
	eQ = 0
	eT = eQ
	eU = eQ
cB:
	bJ = eT
	bK = eU
	bL = J
au:
	Fn9445(m, bK)
	a = m.M
	j3 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9445(m, j3)
	a = m.M
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
	Fn9445(m, bL)
	a = m.M
	j4 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9445(m, j4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bM
	Fn9445(m, bJ)
	a = m.M
	j5 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9445(m, j5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bM
	j6 = m.G13
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	j8 = Fn9466(m, aM, j7)
	a = m.M
	if j8 != 0 {
		goto cC
	}
	bR = 1208
av:
	kT = *(*int32)(unsafe.Add(a, uint32(b)+116))
	kU = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9469(m, aM, kT, kU, kV)
	a = m.M
	e = i
	f = d
	g = 0
	h = bR
	goto a
cl:
	jk = m.Env.PyObject_GetAttr(m, c, d5)
	a = m.M
	I = jk
	goto cm
cn:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < d7 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = d7 + 1
cD:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	d8 = Fn9677(m, I, d)
	a = m.M
	if !(0 <= d8) {
		s = i
		t = I
		u = d
		v = 1196
		goto b
	}
	if d8 == 0 {
		goto cE
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < d9 {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = d9 + 1
cF:
	jl = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = jl
	aL = I
cG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aL
	if 1073741823 < bD {
		x = aL
		goto v
	}
	ec = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ec
	if ec != 0 {
		x = aL
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	x = aL
v:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ed = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ed {
		goto aw
	}
	ee = ed + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = ee
	if ee != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aw:
	ef = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ef {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ef + 1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	eg = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < eg {
		goto w
	}
	eh = eg + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = eh
	if eh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ei = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ei {
		goto ax
	}
	ej = ei + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ej
	if ej != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ax:
	jm = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(jm)+uint32(_consts[557])))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	el = *(*int32)(unsafe.Add(a, uint32(jn)+72))
	if el == 0 {
		goto cH
	}
	jo = m.T0[el].(func(*base.Module, int32, int32) int32)(m, c, ek)
	a = m.M
	z = jo
cI:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	em = 1197
	if z != 0 {
		goto cJ
	}
	e = i
	f = x
	g = 0
	h = em
	goto a
cE:
	ea = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(ea < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
		x = d
		goto v
	}
	eb = ea + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eb
	bD = eb
	aL = d
	goto cG
cH:
	jp = m.Env.PyObject_GetAttr(m, c, ek)
	a = m.M
	z = jp
	goto cI
cJ:
	en = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < en {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = en + 1
cK:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	jq = m.G1
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	O = m.Env.PyObject_VectorcallMethod(m, jr, b+88, int32(-2147483645), int32(0))
	a = m.M
	eo = *(*int32)(unsafe.Add(a, uint32(z)))
	if eo < 1073741824 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
x:
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
	if O != 0 {
		goto cM
	}
	e = i
	f = x
	g = bG
	h = em
	goto a
cL:
	bF = eo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bF
	if bF == 0 {
		goto cN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	eq = bF
cO:
	er = eq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = er
	if er != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto x
cN:
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ep = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ep {
		goto x
	}
	eq = ep
	goto cO
cM:
	es = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < es {
		goto ay
	}
	et = es + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = et
	if et != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
ay:
	js = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(js)+uint32(_consts[557])))
	jt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ev = *(*int32)(unsafe.Add(a, uint32(jt)+72))
	if ev == 0 {
		goto cP
	}
	ju = m.T0[ev].(func(*base.Module, int32, int32) int32)(m, c, eu)
	a = m.M
	P = ju
cQ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = P
	if P == 0 {
		hh = bG
		goto ag
	}
	jw = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(jw)+uint32(_consts[566])))
	jx = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(jx)+72))
	if ex == 0 {
		goto cR
	}
	jy = m.T0[ex].(func(*base.Module, int32, int32) int32)(m, P, ew)
	a = m.M
	l = jy
cS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l
	if l != 0 {
		goto cT
	}
	b4 = 1198
	goto t
cP:
	jv = m.Env.PyObject_GetAttr(m, c, eu)
	a = m.M
	P = jv
	goto cQ
cR:
	jz = m.Env.PyObject_GetAttr(m, P, ew)
	a = m.M
	l = jz
	goto cS
cT:
	ey = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ey {
		goto az
	}
	ez = ey + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ez
	if ez != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
az:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	jA = m.G11
	if l == jA {
		goto aA
	}
	jB = m.G12
	if l == jB {
		goto aA
	}
	jC = m.G5
	if l != jC {
		goto cU
	}
aA:
	jD = m.G11
	eC = base.B2i32(l == jD)
cV:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if eC != 0 {
		goto cW
	}
	if 1073741823 < ah {
		goto aB
	}
	eD = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = eD
	if eD != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
aB:
	jE = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[562])))
	jF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(jF)+72))
	if eF == 0 {
		goto cX
	}
	jG = m.T0[eF].(func(*base.Module, int32, int32) int32)(m, c, eE)
	a = m.M
	ai = jG
cY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	if ai != 0 {
		goto cZ
	}
	b4 = 1199
	goto t
cU:
	eA = 0
	eB = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if eB < eA {
		hh = eA
		goto ag
	}
	eC = eB
	goto cV
cZ:
	jI = m.G1
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+uint32(_consts[552])))
	p = Fn9769(m, ai, jJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	eG = 1199
	if p != 0 {
		goto c0
	}
	W = 0
	X = eG
	goto f
cW:
	a3 = b + 124
	if 1073741823 < ah {
		T = a3
		r = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
	if ah == 1073741823 {
		T = a3
		r = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah
	if ah != 0 {
		T = a3
		r = l
		goto d
	}
	f7 = a3
	bS = l
	goto ar
cX:
	jH = m.Env.PyObject_GetAttr(m, c, eE)
	a = m.M
	ai = jH
	goto cY
c0:
	eH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eH {
		goto aC
	}
	eI = eH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = eI
	if eI != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	jK = m.G11
	if p == jK {
		goto aD
	}
	jL = m.G12
	if p == jL {
		goto aD
	}
	jM = m.G5
	if p != jM {
		goto c1
	}
aD:
	jN = m.G11
	fS = base.B2i32(p == jN)
	goto as
c1:
	eJ = 0
	eK = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if eJ <= eK {
		fS = eK
		goto as
	}
	W = eJ
	X = eG
	goto f
cv:
	jR = m.Env.PyObject_GetAttr(m, c, eL)
	a = m.M
	J = jR
	goto cw
aE:
	kk = m.G1
	fn = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[557])))
	kl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fo = *(*int32)(unsafe.Add(a, uint32(kl)+72))
	if fo == 0 {
		goto c2
	}
	km = m.T0[fo].(func(*base.Module, int32, int32) int32)(m, c, fn)
	a = m.M
	R = km
c3:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = R
	if R != 0 {
		goto c4
	}
	w = Q
	y = d
	B = 1212
	goto c
cy:
	jV = m.Env.PyObject_GetAttr(m, c, eO)
	a = m.M
	K = jV
	goto cz
c5:
	if eS == 0 {
		goto c6
	}
	eV = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eV {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = eV + 1
c7:
	jW = *(*int32)(unsafe.Add(a, uint32(d)))
	aN = K
	bH = jW
c8:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	if 1073741823 < bH {
		aj = aN
		goto y
	}
	eY = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = eY
	if eY != 0 {
		aj = aN
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aj = aN
y:
	eZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < eZ {
		goto aF
	}
	e0 = eZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = e0
	if e0 != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	jX = m.G1
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	jZ = m.Env.PyObject_VectorcallMethod(m, jY, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = jZ
	e1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < e1 {
		goto aG
	}
	e2 = e1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = e2
	if e2 != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
aG:
	e3 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < e3 {
		goto aH
	}
	e4 = e3 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = e4
	if e4 != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
aH:
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e5
	bI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	e6 = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < e6 {
		goto aI
	}
	e7 = e6 + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = e7
	if e7 != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
aI:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a5
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if e8 == a5 {
		bJ = a5
		bK = e5
		bL = a5
		goto au
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < e9 {
		goto aJ
	}
	fa = e9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fa
	if fa != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aJ:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a6
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn9445(m, j0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a6
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	Fn9445(m, j1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a6
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9445(m, j2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a6
	Q = e8
	goto aE
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < eR {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = eR + 1
c9:
	eS = Fn9677(m, K, d)
	a = m.M
	if 0 <= eS {
		goto c5
	}
	eT = K
	eU = d
	goto cB
c6:
	eW = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(eW < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
		aj = d
		goto y
	}
	eX = eW + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = eX
	aN = d
	bH = eX
	goto c8
cC:
	bN = m.G1
	Fn9467(m, bN+82488, 1208, bN+2593)
	a = m.M
	Fn9468(m, aM, b+120, b+124, b+104)
	a = m.M
	fb = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[557])))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fc = *(*int32)(unsafe.Add(a, uint32(j9)+72))
	if fc == 0 {
		goto da
	}
	ka = m.T0[fc].(func(*base.Module, int32, int32) int32)(m, c, fb)
	a = m.M
	D = ka
db:
	fd = 1211
	if D == 0 {
		bR = fd
		goto av
	}
	fe = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fe {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = fe + 1
dc:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	kc = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(kc)+uint32(_consts[565])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	ff = m.Env.PyObject_VectorcallMethod(m, kd, b+88, int32(-2147483646), int32(0))
	a = m.M
	fg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fg {
		goto z
	}
	bO = fg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bO
	if bO != 0 {
		fi = bO
		goto dd
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	fh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < fh {
		goto z
	}
	fi = fh
dd:
	fj = fi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = fj
	if fj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
z:
	if ff == 0 {
		bR = fd
		goto av
	}
	fk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < fk {
		goto aK
	}
	fl = fk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = fl
	if fl != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
aK:
	ke = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn9445(m, ke)
	a = m.M
	fm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fm
	kf = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn9445(m, kf)
	a = m.M
	kg = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn9445(m, kg)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fm
	kh = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ki = *(*int32)(unsafe.Add(a, uint32(b)+112))
	kj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Fn9469(m, aM, kh, ki, kj)
	a = m.M
	Q = ff
	goto aE
da:
	kb = m.Env.PyObject_GetAttr(m, c, fb)
	a = m.M
	D = kb
	goto db
c2:
	kn = m.Env.PyObject_GetAttr(m, c, fn)
	a = m.M
	R = kn
	goto c3
c4:
	ko = m.G1
	fp = *(*int32)(unsafe.Add(a, uint32(ko)+uint32(_consts[566])))
	kp = *(*int32)(unsafe.Add(a, uint32(R)+4))
	fq = *(*int32)(unsafe.Add(a, uint32(kp)+72))
	if fq == 0 {
		goto de
	}
	kq = m.T0[fq].(func(*base.Module, int32, int32) int32)(m, R, fp)
	a = m.M
	n = kq
df:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = n
	bP = 1212
	if n == 0 {
		bQ = bP
		goto aL
	}
	fr = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < fr {
		goto aM
	}
	fs = fr + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = fs
	if fs != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ks = m.G11
	if n == ks {
		goto aN
	}
	kt = m.G12
	if n == kt {
		goto aN
	}
	ku = m.G5
	if n != ku {
		goto dg
	}
aN:
	kv = m.G11
	fv = base.B2i32(n == kv)
dh:
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if fv != 0 {
		goto di
	}
	if 1073741823 < ak {
		goto aO
	}
	fw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = fw
	if fw != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
aO:
	kw = m.G1
	fx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[562])))
	kx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fy = *(*int32)(unsafe.Add(a, uint32(kx)+72))
	if fy == 0 {
		goto dj
	}
	ky = m.T0[fy].(func(*base.Module, int32, int32) int32)(m, c, fx)
	a = m.M
	al = ky
dk:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = al
	if al != 0 {
		goto dl
	}
	bQ = 1213
aL:
	e = Q
	f = d
	g = 0
	h = bQ
	goto a
de:
	kr = m.Env.PyObject_GetAttr(m, R, fp)
	a = m.M
	n = kr
	goto df
dg:
	ft = 0
	fu = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if ft <= fu {
		fv = fu
		goto dh
	}
	e = Q
	f = d
	g = ft
	h = bP
	goto a
A:
	kP = m.G1
	fM = *(*int32)(unsafe.Add(a, uint32(kP)+uint32(_consts[551])))
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fN = *(*int32)(unsafe.Add(a, uint32(kQ)+76))
	if fN == 0 {
		goto dm
	}
	kR = m.T0[fN].(func(*base.Module, int32, int32, int32) int32)(m, c, fM, ao)
	a = m.M
	fO = kR
dn:
	fP = 0
	if fP <= fO {
		goto do
	}
	e = Q
	f = d
	g = fP
	h = bP
	goto a
dl:
	kA = m.G1
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+uint32(_consts[552])))
	q = Fn9769(m, al, kB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = q
	if q != 0 {
		goto dp
	}
	w = Q
	y = d
	B = 1213
	goto c
di:
	if ak < 1073741824 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
B:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	ao = n
	goto A
dj:
	kz = m.Env.PyObject_GetAttr(m, c, fx)
	a = m.M
	al = kz
	goto dk
dq:
	*(*int32)(unsafe.Add(a, uint32(n))) = ak + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	if ak == 1073741823 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto B
dp:
	fz = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < fz {
		goto aP
	}
	fA = fz + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = fA
	if fA != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kC = m.G11
	if q == kC {
		goto aQ
	}
	kD = m.G12
	if q == kD {
		goto aQ
	}
	kE = m.G5
	if q != kE {
		goto dr
	}
aQ:
	kF = m.G11
	fD = base.B2i32(q == kF)
ds:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if fD == 0 {
		goto dt
	}
	if 1073741823 < am {
		goto aR
	}
	fE = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = fE
	if fE != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
aR:
	kG = m.G1
	fF = *(*int32)(unsafe.Add(a, uint32(kG)+uint32(_consts[557])))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(kH)+72))
	if fG == 0 {
		goto du
	}
	kI = m.T0[fG].(func(*base.Module, int32, int32) int32)(m, c, fF)
	a = m.M
	an = kI
dv:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	if an != 0 {
		goto dw
	}
	w = Q
	y = d
	B = 1214
	goto c
dr:
	fB = 0
	fC = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if fB <= fC {
		fD = fC
		goto ds
	}
	e = Q
	f = d
	g = fB
	h = 1213
	goto a
dw:
	kK = m.G1
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[561])))
	kM = m.G11
	aO = Fn9768(m, an, kL, kM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aO
	if aO != 0 {
		goto dx
	}
	bQ = 1214
	goto aL
dt:
	if am < 1073741824 {
		goto dy
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ao = q
	goto A
du:
	kJ = m.Env.PyObject_GetAttr(m, c, fF)
	a = m.M
	an = kJ
	goto dv
dy:
	*(*int32)(unsafe.Add(a, uint32(q))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	if am == 1073741823 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = am
	if am != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto C
dx:
	fH = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fH {
		goto aS
	}
	fI = fH + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = fI
	if fI != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	fJ = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < fJ {
		aP = aO
		goto dz
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = fJ + 1
	kN = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aP = kN
dz:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aP
	fK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < fK {
		goto aT
	}
	fL = fK + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = fL
	if fL != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	kO = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ao = kO
	goto A
dm:
	kS = m.Env.PyObject_SetAttr(m, c, fM, ao)
	a = m.M
	fO = kS
	goto dn
do:
	fQ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < fQ {
		goto aU
	}
	fR = fQ + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = fR
	if fR != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
aU:
	G = Q
	o = d
	goto n
cu:
	k0 = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[559])))
	k1 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	fX = *(*int32)(unsafe.Add(a, uint32(k1)+72))
	if fX == 0 {
		goto dA
	}
	k2 = m.T0[fX].(func(*base.Module, int32, int32) int32)(m, S, fW)
	a = m.M
	E = k2
dB:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	if E != 0 {
		goto dC
	}
	b4 = 1200
	goto t
cr:
	a7 = b + 120
	if 1073741823 < ap {
		T = a7
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	if ap == 1073741823 {
		T = a7
		r = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap == 0 {
		f7 = a7
		bS = p
		goto ar
	}
	T = a7
	r = p
	goto d
cs:
	kZ = m.Env.PyObject_GetAttr(m, c, fU)
	a = m.M
	S = kZ
	goto ct
dA:
	k3 = m.Env.PyObject_GetAttr(m, S, fW)
	a = m.M
	E = k3
	goto dB
dC:
	fY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < fY {
		goto aV
	}
	fZ = fY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = fZ
	if fZ != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	k4 = m.G11
	if E == k4 {
		goto aW
	}
	k5 = m.G12
	if E == k5 {
		goto aW
	}
	k6 = m.G5
	if E != k6 {
		goto dD
	}
aW:
	k7 = m.G11
	f2 = base.B2i32(E == k7)
dE:
	f3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < f3 {
		goto aX
	}
	f4 = f3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = f4
	if f4 != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
aX:
	k8 = m.G11
	f5 = b + 124
	k9 = m.G12
	if f2 != 0 {
		goto dF
	}
	aQ = k8
dG:
	f6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < f6 {
		T = f5
		r = aQ
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = f6 + 1
	T = f5
	r = aQ
	goto d
dD:
	f0 = 0
	f1 = m.Env.PyObject_IsTrue(m, E)
	a = m.M
	if f0 <= f1 {
		f2 = f1
		goto dE
	}
	W = f0
	X = 1200
	goto f
dF:
	aQ = k9
	goto dG
co:
	ld = m.Env.PyObject_SetAttr(m, c, f9, r)
	a = m.M
	gb = ld
	goto cp
cq:
	gc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < gc {
		goto aY
	}
	gd = gc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = gd
	if gd != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
aY:
	le = m.G1
	ge = *(*int32)(unsafe.Add(a, uint32(le)+uint32(_consts[551])))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(lf)+72))
	if gf == 0 {
		goto dH
	}
	lg = m.T0[gf].(func(*base.Module, int32, int32) int32)(m, c, ge)
	a = m.M
	F = lg
dI:
	gg = 0
	if F != 0 {
		goto dJ
	}
	W = gg
	X = 1201
	goto f
dH:
	lh = m.Env.PyObject_GetAttr(m, c, ge)
	a = m.M
	F = lh
	goto dI
dJ:
	li = m.G11
	if F == li {
		goto aZ
	}
	lj = m.G12
	if F == lj {
		goto aZ
	}
	lk = m.G5
	if F != lk {
		goto dK
	}
aZ:
	ll = m.G11
	gi = base.B2i32(F == ll)
dL:
	gj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < gj {
		goto a0
	}
	gk = gj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = gk
	if gk != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
a0:
	if gi != 0 {
		goto dM
	}
	G = O
	o = x
	goto n
dK:
	gh = m.Env.PyObject_IsTrue(m, F)
	a = m.M
	if 0 <= gh {
		gi = gh
		goto dL
	}
	b2 = F
	b3 = 1201
	goto u
dM:
	lm = m.G1
	gl = *(*int32)(unsafe.Add(a, uint32(lm)+uint32(_consts[557])))
	ln = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gm = *(*int32)(unsafe.Add(a, uint32(ln)+72))
	if gm == 0 {
		goto dN
	}
	lo = m.T0[gm].(func(*base.Module, int32, int32) int32)(m, c, gl)
	a = m.M
	A = lo
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	gn = 1202
	if A == 0 {
		W = gg
		X = gn
		goto f
	}
	gp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gp {
		goto dP
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = gp + 1
dP:
	gq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = gq
	lq = m.G1
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+uint32(_consts[567])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aD = m.Env.PyObject_VectorcallMethod(m, lr, b+88, int32(-2147483647), gq)
	a = m.M
	gr = *(*int32)(unsafe.Add(a, uint32(A)))
	if gr < 1073741824 {
		goto dQ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
D:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bU
	if aD == bU {
		W = bU
		X = gn
		goto f
	}
	bV = Fn9667(m, O, aD, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bV
	if bV != 0 {
		goto dR
	}
	b2 = aD
	b3 = 1202
	goto u
dN:
	lp = m.Env.PyObject_GetAttr(m, c, gl)
	a = m.M
	A = lp
	goto dO
dQ:
	bT = gr + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT == 0 {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gt = bT
dT:
	gu = gt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = gu
	if gu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto D
dS:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	gs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < gs {
		goto D
	}
	gt = gs
	goto dT
dR:
	gv = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < gv {
		goto a1
	}
	gw = gv + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = gw
	if gw != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
a1:
	gx = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < gx {
		goto a2
	}
	gy = gx + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = gy
	if gy != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
a2:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	G = bV
	o = x
	goto n
b7:
	lv = m.Env.PyObject_GetAttr(m, c, gz)
	a = m.M
	a8 = lv
	goto b8
b9:
	lG = m.Env.PyObject_GetAttr(m, c, gJ)
	a = m.M
	aq = lG
	goto ca
ai:
	gL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = gL
	e = G
	f = o
	g = gL
	h = bW
	goto a
ah:
	lB = *(*int32)(unsafe.Add(a, uint32(gB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = lB
	lC = m.G1
	lD = m.G13
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = m.Env.PyErr_Format(m, lE, lC+52105, b)
	a = m.M
	goto ai
cb:
	gM = m.Env.PyObject_Size(m, j)
	a = m.M
	if gM == -1 {
		e = j
		f = o
		g = b1
		h = b0
		goto a
	}
	aE = m.Env.PyLong_FromSsize_t(m, gM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	if aE == 0 {
		e = j
		f = o
		g = b1
		h = b0
		goto a
	}
	ar = Fn9761(m, aq, aE, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ar
	if ar == 0 {
		w = j
		y = o
		B = 1217
		goto c
	}
	gN = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < gN {
		goto a3
	}
	gO = gN + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = gO
	if gO != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	gP = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < gP {
		goto a4
	}
	gQ = gP + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = gQ
	if gQ != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
a4:
	gR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = gR
	lH = m.G1
	gS = *(*int32)(unsafe.Add(a, uint32(lH)+uint32(_consts[563])))
	lI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(lI)+76))
	if gT == gR {
		goto dU
	}
	lJ = m.T0[gT].(func(*base.Module, int32, int32, int32) int32)(m, c, gS, ar)
	a = m.M
	gU = lJ
dV:
	gV = 0
	if gV <= gU {
		goto dW
	}
	e = j
	f = o
	g = gV
	h = 1217
	goto a
dU:
	lK = m.Env.PyObject_SetAttr(m, c, gS, ar)
	a = m.M
	gU = lK
	goto dV
dW:
	gW = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < gW {
		goto a5
	}
	gX = gW + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = gX
	if gX != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
a5:
	lL = m.G1
	gY = *(*int32)(unsafe.Add(a, uint32(lL)+uint32(_consts[563])))
	lM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(lM)+72))
	if gZ == 0 {
		goto dX
	}
	lN = m.T0[gZ].(func(*base.Module, int32, int32) int32)(m, c, gY)
	a = m.M
	as = lN
dY:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = as
	if as != 0 {
		goto dZ
	}
	w = j
	y = o
	B = 1218
	goto c
dX:
	lO = m.Env.PyObject_GetAttr(m, c, gY)
	a = m.M
	as = lO
	goto dY
dZ:
	g0 = 0
	lP = m.G1
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)+uint32(_consts[552])))
	g1 = Fn9767(m, as, lQ)
	a = m.M
	if !(g0 <= g1) {
		e = j
		f = o
		g = g0
		h = 1218
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < g2 {
		goto a6
	}
	g3 = g2 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = g3
	if g3 != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
a6:
	g4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g4
	if g1 == g4 {
		goto d0
	}
	lR = m.G1
	g5 = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[551])))
	lS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	g6 = *(*int32)(unsafe.Add(a, uint32(lS)+76))
	if g6 == 0 {
		goto d1
	}
	lT = m.G11
	lU = m.T0[g6].(func(*base.Module, int32, int32, int32) int32)(m, c, g5, lT)
	a = m.M
	g7 = lU
d2:
	g8 = 0
	if !(g8 <= g7) {
		e = j
		f = o
		g = g8
		h = 1219
		goto a
	}
d0:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	g9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g9 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g9 + 1
d3:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	lX = m.G1
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[568])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ha = 0
	aS = m.Env.PyObject_VectorcallMethod(m, lY, b+88, int32(-2147483646), ha)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aS
	hb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < hb {
		goto a7
	}
	hc = hb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = hc
	if hc != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	if aS != 0 {
		goto d4
	}
	e = j
	f = o
	g = ha
	h = 1220
	goto a
d1:
	lV = m.G11
	lW = m.Env.PyObject_SetAttr(m, c, g5, lV)
	a = m.M
	g7 = lW
	goto d2
d4:
	hd = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < hd {
		goto a8
	}
	he = hd + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = he
	if he != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
a8:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	hf = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(hf <= 1073741823) {
		L = j
		U = o
		goto h
	}
	hg = hf + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = hg
	b5 = hg
	bc = j
	bd = o
	b6 = j
	goto I
bi:
	lZ = *(*int32)(unsafe.Add(a, uint32(w)))
	b5 = lZ
	bc = 0
	bd = y
	b6 = w
	goto I
}
