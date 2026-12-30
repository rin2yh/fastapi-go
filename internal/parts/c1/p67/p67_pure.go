//go:build !arm64 && !amd64

package p67

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p66"
	"unsafe"
)

func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, df, b, aR, au, av, aS, aw, aT, ax, aU, dg, dh, w, di, aV int32
	var dj, aW, Y, aX, dk, aY, dl, aZ, Z, a0, dm, a1, dn, aa, a2, a3 int32
	var ab, a4, ay, az, H, a5, do, a6, dp, a7, a8, a9, dq, ba, dr, bb int32
	var ac, aA, ad, ds, bc, dt, I, du, bd, be, dv, dw, dx, bf, bg, ae int32
	var bh, bi, af, bj, bk, bl, ag, ah, bm, x, d, q, bn, bo, dy, bp int32
	var dz, aB, dA, J, bq, br, dB, dC, dD, dE, dF, bs, g, dG, bt, dH int32
	var bu, dI, dJ, h, dK, aC, bv, bw, dL, dM, aD, aE, bx, by, bz, bA int32
	var K, y, bB, bC, bD, bE, bF, bG, bH, bI, dN, dO, bJ, dP, bK, dQ int32
	var f, bL, dR, aF, dS, L, bM, bN, dT, dU, dV, bO, i, dW, bP, dX int32
	var bQ, dY, dZ, e, bR, bS, bT, bU, d0, aG, d1, N, bV, bW, d2, d3 int32
	var d4, bX, j, d5, bY, d6, bZ, d7, d8, k, b0, b1, d9, b2, ea, b3 int32
	var eb, ec, z, b4, b5, ed, ee, c, b6, b7, b8, b9, ca, cb, ef, eg int32
	var eh, ei, cc, ai, cd, ce, cf, cg, ch, ej, ek, aj, ci, cj, ck, cl int32
	var el, cm, em, cn, en, co, cp, eo, ep, eq, er, cq, cr, cs, es, et int32
	var r, ct, eu, ev, ak, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, n int32
	var o, cE, ew, aH, ex, O, cF, cG, ey, ez, eA, cH, l, eB, eC, aI int32
	var aJ, cI, cJ, cK, cL, cM, P, A, cN, cO, cP, cQ, cR, cS, aK, aL int32
	var aM, aN, aO, al, am, an, cT, cU, B, C, D, E, F, G, cV, cW int32
	var s, Q, R, t, ao, cX, cY, cZ, c0, c1, aP, S, T, U, V, c2 int32
	var c3, aQ, ap, aq, c4, p, u, v, c5, c6, c7, c8, ar, c9, da, as int32
	var db, dc, at, dd, de, W int32
	var eD, eE int64
	_, _ = du, dx
	X = 0
	df = m.G0
	b = df - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	aR = m.G1
	eD = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = eD
	eE = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = eE
	if l3 == X {
		goto u
	}
	au = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if au <= -1 {
		goto b
	}
	if au == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	case 3:
		goto aj
	default:
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 53484
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 24961
	du = base.B2i32(l2 < 0)
	if l2 < 0 {
		goto al
	}
	bd = I + 7248
am:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	if l2 < 0 {
		goto an
	}
	be = 3
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = be
	dv = m.G10
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, I+94797, b)
	a = m.M
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	bl = m.G1
	Fn481(m, bl+53472, 239, bl+2093)
	a = m.M
	W = 0
c:
	m.G0 = b + 64
	return W
j:
	bn = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bn {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bn + 1
ap:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bo + 1
aq:
	dy = m.G5
	if x != dy {
		f = x
		goto y
	}
	bp = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	aB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[4])))
	dA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aB, dA)
	a = m.M
	if J == 0 {
		goto ar
	}
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		g = J
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
	g = J
z:
	dG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[4])))
	dH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dH)+72))
	if bu == 0 {
		goto as
	}
	dI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, g, bt)
	a = m.M
	h = dI
at:
	dK = m.G5
	if h != 0 {
		goto au
	}
	aC = 0
	B = aC
	C = g
	D = dK
	E = aC
	F = aC
	G = 258
k:
	cV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cV {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cW
	if cW != 0 {
		s = B
		Q = D
		R = E
		t = F
		ao = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = B
	Q = D
	R = E
	t = F
	ao = G
l:
	if s == 0 {
		goto m
	}
	cX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cX {
		goto m
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cY
	if cY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if t == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	c1 = m.G1
	Fn481(m, c1+53472, ao, c1+2093)
	a = m.M
	aP = 0
	if R == aP {
		p = aP
		u = Q
		v = d
		goto d
	}
	S = aP
	T = Q
	U = d
	V = R
A:
	c2 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < c2 {
		p = S
		u = T
		v = U
		goto d
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = c3
	if c3 != 0 {
		p = S
		u = T
		v = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	p = S
	u = T
	v = U
d:
	c5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < c5 {
		goto B
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = c6
	if c6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	c7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < c7 {
		goto C
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = c8
	if c8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
C:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if ar == 0 {
		goto o
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c9 {
		goto o
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = da
	if da != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if as == 0 {
		goto p
	}
	db = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < db {
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = dc
	if dc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if at == 0 {
		W = p
		goto c
	}
	dd = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < dd {
		W = p
		goto c
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = de
	if de != 0 {
		W = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	W = p
	goto c
e:
	bm = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bm
	x = ag
	d = bm
	q = ah
	goto j
av:
	if w == 0 {
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
u:
	switch l2 {
	case 0:
		goto aw
	case 1:
		ay = X
		az = 0
		goto D
	case 2:
		a3 = X
		goto E
	case 3:
		goto ax
	default:
		goto ak
	}
v:
	dg = m.G1
	dh = Fn569(m, l3, l1+l2<<2, b+32, b+48, l2, au, dg+53484)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if dh < 0 {
		goto av
	}
	if w != 0 {
		Y = w
		goto ay
	}
	di = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < aV {
		goto az
	}
	dj = m.G5
	*(*int32)(unsafe.Add(a, uint32(dj))) = aV + 1
az:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aW
	Y = aW
ay:
	aX = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aX != 0 {
		Z = aX
		goto aA
	}
	dk = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < aY {
		goto aB
	}
	dl = m.G11
	*(*int32)(unsafe.Add(a, uint32(dl))) = aY + 1
aB:
	aZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aZ
	Z = aZ
aA:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a0 != 0 {
		x = Y
		d = a0
		q = Z
		goto j
	}
	dm = m.G11
	a1 = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < a1 {
		ag = Y
		ah = Z
		goto e
	}
	dn = m.G11
	*(*int32)(unsafe.Add(a, uint32(dn))) = a1 + 1
	ag = Y
	ah = Z
	goto e
w:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aU {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aU + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax
	goto v
x:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aT + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aw
	goto w
aj:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aS {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aS + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = av
	goto x
F:
	if aA != 0 {
		x = ac
		d = aA
		q = ad
		goto j
	}
	ds = m.G11
	bc = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < bc {
		ag = ac
		ah = ad
		goto e
	}
	dt = m.G11
	*(*int32)(unsafe.Add(a, uint32(dt))) = bc + 1
	ag = ac
	ah = ad
	goto e
G:
	dq = m.G11
	ba = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < ba {
		goto aF
	}
	dr = m.G11
	*(*int32)(unsafe.Add(a, uint32(dr))) = ba + 1
aF:
	bb = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	ac = a8
	aA = a9
	ad = bb
	goto F
aw:
	do = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < a6 {
		goto aG
	}
	dp = m.G5
	*(*int32)(unsafe.Add(a, uint32(dp))) = a6 + 1
aG:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7
	a8 = a7
	a9 = 0
	goto G
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a5 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = H
	if az == 0 {
		a8 = H
		a9 = ay
		goto G
	}
	ac = H
	aA = ay
	ad = az
	goto F
E:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a4 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a4 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	ay = a3
	az = ab
	goto D
ax:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a2 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a2 + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	a3 = aa
	goto E
al:
	bd = I + 7675
	goto am
an:
	be = 0
	goto ao
f:
	c4 = m.G1
	Fn481(m, c4+53472, ap, c4+2093)
	a = m.M
	p = 0
	u = aq
	v = d
	goto d
q:
	ap = 258
	aq = aQ
	goto f
y:
	bL = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[2])))
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[3])))
	dS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dR, aF, dS)
	a = m.M
	if L == 0 {
		goto aK
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		i = L
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bM + 1
	i = L
H:
	dW = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[3])))
	dX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(dX)+72))
	if bQ == 0 {
		goto aL
	}
	dY = m.T0[bQ].(func(*base.Module, int32, int32) int32)(m, i, bP)
	a = m.M
	e = dY
aM:
	if e == 0 {
		ai = i
		goto I
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bT {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bT + 1
aN:
	bU = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[2])))
	aG = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[3])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d0, aG, d1)
	a = m.M
	if N == 0 {
		goto aO
	}
	bV = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bV {
		j = N
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bV + 1
	j = N
K:
	d5 = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[5])))
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(d6)+72))
	if bZ == 0 {
		goto aP
	}
	d7 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, j, bY)
	a = m.M
	k = d7
aQ:
	if k == 0 {
		ai = j
		goto I
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b0 {
		goto L
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b1
	if b1 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	d9 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[6])))
	ea = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	if b3 == 0 {
		goto aR
	}
	eb = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, k, b2)
	a = m.M
	z = eb
aS:
	if z != 0 {
		goto aT
	}
	B = e
	C = e
	D = f
	E = 0
	F = k
	G = 259
	goto k
ar:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.G5
	dE = m.Env.PyErr_GivenExceptionMatches(m, br, dC)
	a = m.M
	if dE == 0 {
		aQ = dD
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	dF = m.G5
	bs = Fn484(m, aB)
	a = m.M
	if bs == 0 {
		aQ = dF
		goto q
	}
	g = bs
	goto z
as:
	dJ = m.Env.PyObject_GetAttr(m, g, bt)
	a = m.M
	h = dJ
	goto at
au:
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto M
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bw
	if bw != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
M:
	dL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dM = m.G21
	if dL == dM {
		goto aV
	}
	K = h
	y = 0
	bB = b + 36
	bC = -2147483648
aW:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	bE = Fn479(m, K, bB, bC)
	a = m.M
	if y == bD {
		goto r
	}
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		goto r
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	bH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
N:
	dN = m.G5
	if bE == 0 {
		aQ = dN
		goto q
	}
	dO = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < bJ {
		goto O
	}
	dP = m.G5
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = bK
	if bK != 0 {
		goto O
	}
	dQ = m.G5
	m.Env.X_Py_Dealloc(m, dQ)
	a = m.M
O:
	f = bE
	goto y
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bx {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bx + 1
aX:
	by = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < by {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = by + 1
aY:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
P:
	K = aD
	y = aE
	bB = b + 32
	bC = 1
	goto aW
aK:
	bN = m.Env.PyErr_Occurred(m)
	a = m.M
	if bN == 0 {
		goto Q
	}
	dT = m.G15
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = m.Env.PyErr_GivenExceptionMatches(m, bN, dU)
	a = m.M
	if dV != 0 {
		goto aZ
	}
	ap = 259
	aq = f
	goto f
Q:
	bO = Fn484(m, aF)
	a = m.M
	if bO != 0 {
		i = bO
		goto H
	}
	ap = 259
	aq = f
	goto f
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto Q
aL:
	dZ = m.Env.PyObject_GetAttr(m, i, bP)
	a = m.M
	e = dZ
	goto aM
R:
	cU = 0
	B = e
	C = e
	D = f
	E = cU
	F = cU
	G = 259
	goto k
g:
	cT = m.G1
	Fn481(m, cT+53472, al, cT+2093)
	a = m.M
	S = 0
	T = f
	U = am
	V = an
	goto A
s:
	al = 266
	am = o
	an = n
	goto g
S:
	aO = 0
	if aL == aO {
		s = aK
		Q = f
		R = aM
		t = aO
		ao = aN
		goto l
	}
	B = aK
	C = aL
	D = f
	E = aM
	F = aO
	G = aN
	goto k
T:
	if cf == 0 {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
a1:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ch
	ej = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	aj = m.Env.PyObject_VectorcallMethod(m, ek, b+32, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto U
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if aj != 0 {
		goto a2
	}
	al = 262
	am = d
	an = c
	goto g
I:
	cd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cd {
		goto V
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ce
	if ce != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
V:
	aK = e
	aL = e
	aM = 0
	aN = 259
	goto S
aO:
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW == 0 {
		goto a3
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bW, d3)
	a = m.M
	if d4 == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	bX = Fn484(m, aG)
	a = m.M
	if bX == 0 {
		goto R
	}
	j = bX
	goto K
aP:
	d8 = m.Env.PyObject_GetAttr(m, j, bY)
	a = m.M
	k = d8
	goto aQ
aR:
	ec = m.Env.PyObject_GetAttr(m, k, b2)
	a = m.M
	z = ec
	goto aS
aT:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b4 {
		goto W
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b5
	if b5 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	c = m.Env.PyObject_VectorcallMethod(m, ee, b+32, int32(-2147483645), int32(0))
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto X
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b7
	if b7 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
X:
	b8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < b8 {
		goto Y
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = b9
	if b9 != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Y:
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto Z
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	if c == 0 {
		ap = 259
		aq = f
		goto f
	}
	ef = m.G12
	if q == ef {
		goto aa
	}
	eg = m.G11
	if q == eg {
		goto aa
	}
	eh = m.G5
	if q != eh {
		goto a4
	}
aa:
	ei = m.G12
	cf = base.B2i32(q == ei)
	goto T
a4:
	cc = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	if 0 <= cc {
		cf = cc
		goto T
	}
	al = 261
	am = d
	an = c
	goto g
a:
	cE = m.G1
	ew = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[2])))
	aH = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[9])))
	ex = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, ew, aH, ex)
	a = m.M
	if O == 0 {
		goto a5
	}
	cF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cF {
		l = O
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = cF + 1
	l = O
ab:
	eB = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eC = m.G21
	if eB == eC {
		goto a6
	}
	cM = b + 36
	P = l
	A = 0
	cN = -2147483646
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A
	cO = Fn479(m, P, cM, cN)
	a = m.M
	if A == 0 {
		goto t
	}
	cP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cP {
		goto t
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cQ
	if cQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	cR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cR {
		goto ac
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cS
	if cS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
ac:
	if cO == 0 {
		goto s
	}
	S = cO
	T = f
	U = o
	V = n
	goto A
ad:
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
	n = cB
	o = cD
	goto a
a0:
	eo = m.G12
	if d == eo {
		goto ae
	}
	ep = m.G11
	if d == ep {
		goto ae
	}
	eq = m.G5
	if d != eq {
		goto a8
	}
ae:
	er = m.G12
	cr = base.B2i32(d == er)
a9:
	if cr == 0 {
		goto ba
	}
	n = c
	o = d
	goto a
a2:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		goto af
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
af:
	el = m.G11
	cm = *(*int32)(unsafe.Add(a, uint32(el)))
	if 1073741823 < cm {
		goto bb
	}
	em = m.G11
	*(*int32)(unsafe.Add(a, uint32(em))) = cm + 1
bb:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	en = m.G11
	if 1073741823 < cn {
		n = aj
		o = en
		goto a
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = co
	cp = m.G11
	if co == 0 {
		cB = aj
		cC = d
		cD = cp
		goto ad
	}
	n = aj
	o = cp
	goto a
a8:
	cq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= cq {
		cr = cq
		goto a9
	}
	al = 264
	am = d
	an = c
	goto g
ba:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cs + 1
bc:
	es = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = es
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	et = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[10])))
	if r == 0 {
		cy = c
		goto bd
	}
	ct = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ct {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ct + 1
be:
	eu = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[11])))
	ak = m.Env.PyObject_VectorcallMethod(m, ev, b+32, int32(-2147483647), r)
	a = m.M
	cu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cu {
		goto ag
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cv
	if cv != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
ag:
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto ah
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
ah:
	if ak != 0 {
		goto bf
	}
	cy = 0
bd:
	aK = 0
	aL = cy
	aM = c
	aN = 265
	goto S
bf:
	cz = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(cz <= 1073741823) {
		n = ak
		o = d
		goto a
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cA
	if cA != 0 {
		n = ak
		o = d
		goto a
	}
	cB = ak
	cC = c
	cD = d
	goto ad
a5:
	cG = m.Env.PyErr_Occurred(m)
	a = m.M
	if cG == 0 {
		goto bg
	}
	ey = m.G15
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = m.Env.PyErr_GivenExceptionMatches(m, cG, ez)
	a = m.M
	if eA == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	cH = Fn484(m, aH)
	a = m.M
	if cH == 0 {
		goto s
	}
	l = cH
	goto ab
a6:
	aI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cI {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cI + 1
bh:
	cJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < cJ {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = cJ + 1
bi:
	cK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cK {
		goto ai
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cL
	if cL != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ai:
	cM = b + 32
	P = aI
	A = aJ
	cN = 3
	goto a7
}
func Fn3449(m *base.Module, l0 int32) int32 {
	a := m.M
	var cK, i, cL, aP, cM, cN, cO, aQ, aR, P, Q, aS, aT, aU, aV, aW int32
	var aX, ag, cP, cQ, cR, cS, ah, aY, ai, aZ, cT, a0, aj, cU, ak, cV int32
	var a1, al, a2, a3, am, a4, a5, an, R, ao, ap, a6, cW, a7, a8, S int32
	var cX, T, cY, a9, d, e, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, dv, dw, dx, dy, dz, dA, dB, dC, dD, dE int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU int32
	var dV, dW, dX, dY, aq, dZ, d0, d1, d2, ar, d3, d4, ba, d5, d6, as int32
	var d7, U, bb, o, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, d8, at int32
	var I, B, d9, bm, au, bn, bo, C, bp, bq, br, bs, V, t, bt, ea int32
	var eb, D, bu, ec, ed, ee, bv, bw, bx, by, bz, ef, eg, g, E, j int32
	var bA, eh, ei, ej, bB, ek, el, em, en, eo, ep, bC, eq, er, bD, bE int32
	var bF, bG, es, et, u, eu, bH, ev, ew, ex, bI, bJ, bK, bL, F, bM int32
	var bN, ey, ez, eA, bO, bP, v, av, aw, l, p, n, bQ, bR, W, bS int32
	var bT, bU, c, b, eB, eC, eD, eE, eF, J, K, eG, X, bV, eH, Y int32
	var ax, L, ay, az, aA, eI, eJ, eK, eL, eM, bW, bX, aB, bY, eN, Z int32
	var bZ, q, aC, w, b0, k, b1, b2, aD, b3, b4, b5, b6, b7, b8, eO int32
	var eP, b9, ca, cb, G, f, H, aa, cc, cd, ce, cf, cg, ch, eQ, x int32
	var ab, ci, cj, eR, r, ck, eS, ac, aE, N, aF, aG, aH, eT, cl, cm int32
	var O, aI, eU, aJ, cn, co, cp, y, eV, eW, cq, aK, aL, eX, s, ad int32
	var aM, ae, cr, cs, aN, z, ct, cu, cv, cw, cx, eY, eZ, cy, e0, cz int32
	var cA, h, e1, e2, cB, A, e3, cC, cD, cE, cF, cG, e4, af, e5, cH int32
	var cI, e6, e7, cJ, aO int32
	var e8, e9, fa, fb, fc int64
	_, _, _, _ = cT, eu, eP, e3
	cK = m.G0
	i = cK - 240
	m.G0 = i
	cL = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[12])))
	if aP == 0 {
		goto G
	}
	if aP != l0 {
		goto H
	}
	aO = 0
r:
	m.G0 = i + 240
	return aO
G:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aQ {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aQ + 1
I:
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[12]))) = l0
	P = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[13]))) = P
	Q = 0
	if P == Q {
		v = Q
		goto e
	}
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
J:
	aT = m.G1
	aU = m.Env.PyImport_AddModuleRef(m, aT+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[14]))) = aU
	if aU == 0 {
		v = Q
		goto e
	}
	aV = m.G1
	aW = m.Env.PyImport_AddModuleRef(m, aV+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[15]))) = aW
	if aW == 0 {
		v = Q
		goto e
	}
	aX = 0
	ag = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[12])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[14])))
	cR = m.Env.PyObject_SetAttrString(m, cP, ag+76223, cQ)
	a = m.M
	if cR < aX {
		v = aX
		goto e
	}
	cS = m.G7
	ah = *(*int32)(unsafe.Add(a, uint32(cS)))
	if ah&-65536 == 51314688 {
		goto K
	}
	aY = 16
	*(*int32)(unsafe.Add(a, uint32(i+aY))) = int32(uint32(ah) >> 24)
	*(*int32)(unsafe.Add(a, uint32(i+20))) = int32(uint32(ah)>>(uint(aY)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(i))) = 64424509443
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ai + 54716
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ai + 49329
	aZ = i + 32
	cT = m.Env.PyOS_snprintf(m, aZ, int32(200), ai+66380, i)
	a = m.M
	a0 = 1
	aj = 0
	cU = m.Env.PyErr_WarnEx(m, aj, aZ, a0)
	a = m.M
	if cU < aj {
		c = aj
		b = a0
		goto a
	}
K:
	ak = 0
	cV = m.G1
	a1 = m.Env.PyTuple_New(m, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[16]))) = a1
	if a1 == ak {
		v = ak
		goto e
	}
	al = 0
	a2 = m.G1
	a3 = m.Env.PyBytes_FromStringAndSize(m, a2+95378, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[17]))) = a3
	if a3 == al {
		v = al
		goto e
	}
	am = 0
	a4 = m.G1
	a5 = m.Env.PyUnicode_FromStringAndSize(m, a4+95378, am)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[18]))) = a5
	if a5 == am {
		c = am
		b = 1
		goto a
	}
	an = 0
	R = an
	ao = an
	ap = an
L:
	a6 = m.G1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a6+197856+R))))
	a7 = cW & 31
	a8 = 0
	S = m.Env.PyUnicode_DecodeUTF8(m, a6+197936+ao, a7, a8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = S
	if S == a8 {
		T = S
		goto s
	}
	if uint32(ap) < 2 {
		T = S
		goto s
	}
	m.Env.PyUnicode_InternInPlace(m, i+32)
	a = m.M
	cX = *(*int32)(unsafe.Add(a, uint32(i)+32))
	T = cX
s:
	if T == 0 {
		goto M
	}
	cY = m.G1
	*(*int32)(unsafe.Add(a, uint32(cY+842516+R+24))) = T
	a9 = ap + 1
	if a9 != 20 {
		R = R + 4
		ao = ao + a7
		ap = a9
		goto L
	}
	d = 0
	e = 1
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[19])))
	c1 = m.Env.PyObject_Hash(m, c0)
	a = m.M
	if c1 == -1 {
		c = d
		b = e
		goto a
	}
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[20])))
	c4 = m.Env.PyObject_Hash(m, c3)
	a = m.M
	if c4 == -1 {
		c = d
		b = e
		goto a
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[21])))
	c7 = m.Env.PyObject_Hash(m, c6)
	a = m.M
	if c7 == -1 {
		c = d
		b = e
		goto a
	}
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[22])))
	da = m.Env.PyObject_Hash(m, c9)
	a = m.M
	if da == -1 {
		c = d
		b = e
		goto a
	}
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[23])))
	dd = m.Env.PyObject_Hash(m, dc)
	a = m.M
	if dd == -1 {
		c = d
		b = e
		goto a
	}
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[24])))
	dg = m.Env.PyObject_Hash(m, df)
	a = m.M
	if dg == -1 {
		c = d
		b = e
		goto a
	}
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[25])))
	dj = m.Env.PyObject_Hash(m, di)
	a = m.M
	if dj == -1 {
		c = d
		b = e
		goto a
	}
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[26])))
	dm = m.Env.PyObject_Hash(m, dl)
	a = m.M
	if dm == -1 {
		c = d
		b = e
		goto a
	}
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[27])))
	dp = m.Env.PyObject_Hash(m, do)
	a = m.M
	if dp == -1 {
		c = d
		b = e
		goto a
	}
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[28])))
	ds = m.Env.PyObject_Hash(m, dr)
	a = m.M
	if ds == -1 {
		c = d
		b = e
		goto a
	}
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[29])))
	dv = m.Env.PyObject_Hash(m, du)
	a = m.M
	if dv == -1 {
		c = d
		b = e
		goto a
	}
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[30])))
	dy = m.Env.PyObject_Hash(m, dx)
	a = m.M
	if dy == -1 {
		c = d
		b = e
		goto a
	}
	dz = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+uint32(_consts[31])))
	dB = m.Env.PyObject_Hash(m, dA)
	a = m.M
	if dB == -1 {
		c = d
		b = e
		goto a
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[32])))
	dE = m.Env.PyObject_Hash(m, dD)
	a = m.M
	if dE == -1 {
		c = d
		b = e
		goto a
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[33])))
	dH = m.Env.PyObject_Hash(m, dG)
	a = m.M
	if dH == -1 {
		c = d
		b = e
		goto a
	}
	dI = m.G1
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[34])))
	dK = m.Env.PyObject_Hash(m, dJ)
	a = m.M
	if dK == -1 {
		c = d
		b = e
		goto a
	}
	dL = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[35])))
	dN = m.Env.PyObject_Hash(m, dM)
	a = m.M
	if dN == -1 {
		c = d
		b = e
		goto a
	}
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[36])))
	dQ = m.Env.PyObject_Hash(m, dP)
	a = m.M
	if dQ == -1 {
		c = d
		b = e
		goto a
	}
	dR = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[37])))
	dT = m.Env.PyObject_Hash(m, dS)
	a = m.M
	if dT == -1 {
		c = d
		b = e
		goto a
	}
	dU = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[38])))
	dW = m.Env.PyObject_Hash(m, dV)
	a = m.M
	if dW == -1 {
		c = d
		b = e
		goto a
	}
	dX = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[39])))
	if dY == 0 {
		goto N
	}
	aq = m.G1
	dZ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[12])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[28])))
	d1 = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[25])))
	d2 = m.Env.PyObject_SetAttr(m, dZ, d0, d1)
	a = m.M
	if d2 < 0 {
		goto g
	}
N:
	ar = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ar == 0 {
		goto g
	}
	d3 = m.G1
	d4 = m.Env.PyDict_GetItemString(m, ar, d3+54716)
	a = m.M
	if d4 != 0 {
		goto O
	}
	ba = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[12])))
	d6 = m.Env.PyDict_SetItemString(m, ar, ba+54716, d5)
	a = m.M
	if d6 < 0 {
		goto g
	}
O:
	as = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[13])))
	U = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[21])))
	bb = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	o = m.Env.PyImport_GetModule(m, bb)
	a = m.M
	if o == 0 {
		goto P
	}
	bc = m.Env.PyObject_HasAttrWithError(m, o, U)
	a = m.M
	if bc != 0 {
		goto Q
	}
	bd = 6
R:
	if bc == -1 {
		goto S
	}
	be = bd
T:
	switch be {
	default:
		t = o
	case 1, 2, 3, 4:
		goto U
	case 5:
		goto V
	case 6:
		goto W
	}
X:
	bt = 1
	ea = m.G1
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[21])))
	D = Fn3450(m, t, eb)
	a = m.M
	if D == 0 {
		av = bt
		aw = t
		goto j
	}
	bu = m.G1
	ec = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[13])))
	ed = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[22])))
	ee = m.Env.PyDict_SetItem(m, ec, ed, D)
	a = m.M
	if ee < 0 {
		l = bt
		p = t
		n = D
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		goto t
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto u
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	bz = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[21])))
	eg = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[34])))
	g = Fn3451(m, ef, eg)
	a = m.M
	if g != 0 {
		goto Y
	}
	c = 1
	b = 4
a:
	eB = m.G1
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[12])))
	if eC == 0 {
		goto Z
	}
	eD = m.G1
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[13])))
	if c^1|base.B2i32(eE == 0) != 0 {
		goto c
	}
	eF = m.G1
	J = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[40])))
	if K == 0 {
		goto h
	}
	eG = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[41])))
	if X < 1 {
		goto v
	}
	bV = X + -1
	eH = *(*int32)(unsafe.Add(a, uint32(K+bV<<3)+4))
	if eH < b {
		goto h
	}
	if X == 1 {
		goto v
	}
	Y = 0
	ax = bV
aa:
	L = int32(uint32(ax-Y)>>1) + Y
	ay = *(*int32)(unsafe.Add(a, uint32(K+L<<3)+4))
	if b < ay {
		az = Y
		aA = L
		goto ab
	}
	if b <= ay {
		aB = L
		goto ac
	}
	az = L + 1
	aA = ax
ab:
	if az < aA {
		Y = az
		ax = aA
		goto aa
	}
	bW = L
	bX = ay
ad:
	aB = bW + base.B2i32(bX < b)
ac:
	if X <= aB {
		goto h
	}
	bY = K + aB<<3
	eN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if eN != b {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(bY)))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bZ {
		h = Z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ + 1
	h = Z
b:
	e1 = m.G1
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[13])))
	cB = 0
	A = m.Env.PyFrame_New(m, J, h, e2, cB)
	a = m.M
	if A == cB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = b
	e3 = m.Env.PyTraceBack_Here(m, A)
	a = m.M
ae:
	cC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cC {
		goto w
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cD
	if cD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if A == 0 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cE {
		goto c
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cF
	if cF != 0 {
		goto c
	}
	cG = A
af:
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
c:
	e4 = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[12])))
	if af == 0 {
		goto d
	}
	e5 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[12]))) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cH {
		goto d
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cI
	if cI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
d:
	e6 = m.G1
	e7 = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[12])))
	if e7 != 0 {
		goto ag
	}
	cJ = -1
ah:
	aO = cJ
	goto r
H:
	cM = m.G1
	cN = m.G6
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	m.Env.PyErr_SetString(m, cO, cM+93131)
	a = m.M
	aO = -1
	goto r
g:
	bU = 1
	c = bU
	b = bU
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bQ {
		goto x
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bR
	if bR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	W = 1
	if n == 0 {
		c = W
		b = l
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		c = W
		b = l
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bT
	if bT != 0 {
		c = W
		b = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = W
	b = l
	goto a
j:
	l = av
	p = aw
	n = 0
	goto f
e:
	c = v
	b = 1
	goto a
M:
	v = 0
	goto e
k:
	if V == 0 {
		goto g
	}
	t = V
	goto X
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	V = bs
	goto k
i:
	at = 0
	I = m.Env.PyFrozenDict_New(m, at)
	a = m.M
	if I == at {
		goto g
	}
	B = m.Env.PyList_New(m, int32(1))
	a = m.M
	if B == 0 {
		C = at
		goto l
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(d9))) = U
	bm = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bm {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bm + 1
ai:
	au = m.Env.PyImport_ImportModuleLevelObject(m, bb, d7, I, B, int32(0))
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		C = au
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		C = au
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	C = au
l:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		V = C
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		V = C
		goto k
	}
	br = I
	bs = C
	goto y
P:
	bl = 1
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if d8 != 0 {
		c = bl
		b = bl
		goto a
	}
	goto i
U:
	base.Wasm_trap_unreachable()
	for {
	}
W:
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto i
V:
	bf = 1
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		c = bf
		b = bf
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	bi = 1
	if bh != 0 {
		c = bi
		b = bi
		goto a
	}
	br = o
	bs = 0
	goto y
Q:
	bd = 0
	goto R
S:
	be = 5
	goto T
Y:
	E = 4
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == 0 {
		av = E
		aw = g
		goto j
	}
	bA = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	ei = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[22])))
	ej = m.Env.PyDict_SetItem(m, j, eh, ei)
	a = m.M
	if ej < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bB = m.G1
	ek = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[36])))
	el = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[38])))
	em = m.Env.PyDict_SetItem(m, j, ek, el)
	a = m.M
	if em < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	en = *(*int32)(unsafe.Add(a, uint32(g)+4))
	eo = m.G9
	ep = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[23])))
	if en != eo {
		goto aj
	}
	eq = m.Env.PyDict_SetItem(m, g, bC, j)
	a = m.M
	bD = eq
ak:
	if bD < 0 {
		l = E
		p = g
		n = j
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto z
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	bG = m.G1
	es = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[21])))
	et = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[16])))
	u = Fn3452(m, es, et, g)
	a = m.M
	if u == 0 {
		av = E
		aw = g
		goto j
	}
	eu = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, u)
	a = m.M
	bH = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[13])))
	ew = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[21])))
	ex = m.Env.PyDict_SetItem(m, ev, ew, u)
	a = m.M
	if ex < 0 {
		l = E
		p = g
		n = u
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bI {
		goto A
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bJ
	if bJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto B
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bL
	if bL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	F = m.Env.PyDict_New(m)
	a = m.M
	if F == 0 {
		goto g
	}
	bM = 0
	bN = m.G1
	ey = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[13])))
	ez = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[31])))
	eA = m.Env.PyDict_SetItem(m, ey, ez, F)
	a = m.M
	if bM <= eA {
		goto al
	}
	l = 1
	p = F
	n = bM
	goto f
aj:
	er = m.Env.PyObject_SetItem(m, g, bC, j)
	a = m.M
	bD = er
	goto ak
al:
	bO = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bO {
		goto d
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bP
	if bP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
h:
	q = *(*int32)(unsafe.Add(a, uint32(J)+88))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = aC
	if q == aC {
		goto am
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b0 + 1
an:
	k = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if k == 0 {
		goto C
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b1 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = b1 + 1
C:
	b2 = m.G1
	aD = m.Env.PyCode_NewEmpty(m, b2+3146, b2+54711, b)
	a = m.M
	if aD != 0 {
		goto ao
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b3 {
		goto D
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b4
	if b4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	b5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b5 {
		goto E
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b6
	if b6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	if k == 0 {
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 == 0 {
		cG = k
		goto af
	}
	goto c
v:
	eM = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bW = 0
	bX = eM
	goto ad
Z:
	eI = m.Env.PyErr_Occurred(m)
	a = m.M
	if eI != 0 {
		goto d
	}
	eJ = m.G1
	eK = m.G3
	eL = *(*int32)(unsafe.Add(a, uint32(eK)))
	m.Env.PyErr_SetString(m, eL, eJ+54711)
	a = m.M
	goto d
m:
	aa = *(*int32)(unsafe.Add(a, uint32(J)+88))
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = q
	if aa == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
n:
	if H == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
o:
	if G == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	eQ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[40])))
	if x != 0 {
		goto ap
	}
	ab = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if ab == 0 {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(ab))) = f
	ci = m.G1
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[40]))) = ab
	*(*int64)(unsafe.Add(a, uint32(ci)+uint32(_consts[41]))) = 274877906945
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cj {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cj + 1
	h = f
	goto b
am:
	b9 = 0
	ca = m.G1
	cb = m.Env.PyCode_NewEmpty(m, ca+3146, ca+54711, b)
	a = m.M
	if cb == b9 {
		goto c
	}
	G = b9
	f = cb
	H = aC
	goto m
ao:
	eO = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if eO == k {
		G = k
		f = aD
		H = w
		goto m
	}
	eP = m.Env.PyException_SetTraceback(m, q, k)
	a = m.M
	G = k
	f = aD
	H = w
	goto m
ap:
	eR = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[41])))
	if r < 1 {
		goto F
	}
	ck = r + -1
	eS = *(*int32)(unsafe.Add(a, uint32(x+ck<<3)+4))
	if eS < b {
		y = r
		goto q
	}
	if r == 1 {
		goto F
	}
	ac = 0
	aE = ck
aq:
	N = int32(uint32(aE-ac)>>1) + ac
	aF = *(*int32)(unsafe.Add(a, uint32(x+N<<3)+4))
	if b < aF {
		aG = ac
		aH = N
		goto ar
	}
	if b <= aF {
		O = N
		goto as
	}
	aG = N + 1
	aH = aE
ar:
	if aG < aH {
		ac = aG
		aE = aH
		goto aq
	}
	cl = N
	cm = aF
at:
	O = cl + base.B2i32(cm < b)
as:
	if r <= O {
		y = O
		goto q
	}
	aI = x + O<<3
	eU = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if eU != b {
		y = O
		goto q
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = f
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cn + 1
au:
	co = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < co {
		h = f
		goto b
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cp
	if cp != 0 {
		h = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	h = f
	goto b
q:
	eV = m.G1
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[42])))
	if r != eW {
		s = r
		ad = x
		goto av
	}
	cq = r + 64
	aK = m.Env.PyMem_Realloc(m, x, cq<<3)
	a = m.M
	if aK == 0 {
		h = f
		goto b
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[42]))) = cq
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[40]))) = aK
	eX = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[41])))
	s = eX
	ad = aK
av:
	if s <= y {
		cy = s
		goto aw
	}
	aM = (s - y) & 3
	if aM == 0 {
		aN = s
		goto ax
	}
	ae = s<<3 + ad + -8
	cr = aM
ay:
	e8 = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae+8))) = e8
	cs = cr + -1
	if cs != 0 {
		ae = ae + -8
		cr = cs
		goto ay
	}
	aN = s - aM
ax:
	if 4294967292 < uint32(y-s) {
		goto az
	}
	z = aN<<3 + ad + -32
	ct = aN
aA:
	cu = z + 24
	e9 = *(*int64)(unsafe.Add(a, uint32(cu)))
	*(*int64)(unsafe.Add(a, uint32(z+32))) = e9
	cv = z + 16
	fa = *(*int64)(unsafe.Add(a, uint32(cv)))
	cw = z + 8
	fb = *(*int64)(unsafe.Add(a, uint32(cw)))
	*(*int64)(unsafe.Add(a, uint32(cv))) = fb
	*(*int64)(unsafe.Add(a, uint32(cu))) = fa
	fc = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(cw))) = fc
	cx = ct + -4
	if y < cx {
		z = z + -32
		ct = cx
		goto aA
	}
az:
	eY = m.G1
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[41])))
	cy = eZ
aw:
	e0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[41]))) = cy + 1
	cz = ad + y<<3
	*(*int32)(unsafe.Add(a, uint32(cz))) = f
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = b
	cA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cA {
		h = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = cA + 1
	h = f
	goto b
F:
	eT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	cl = 0
	cm = eT
	goto at
ag:
	cJ = 0
	goto ah
}
func Fn4308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, dj, b, dk, aR, aS, a6, dl, dm, p, an, dn, do, dp, ao, a7 int32
	var c, dq, a8, dr, a9, ds, ap, dt, du, dv, ba, bb, dw, g, bc, dx int32
	var dy, bd, dz, dA, dB, f, Q, be, bf, dC, dD, dE, dF, bg, bh, aT int32
	var bi, q, bj, bk, dG, aU, dH, R, bl, bm, dI, dJ, dK, bn, h, dL int32
	var bo, dM, bp, dN, dO, i, aV, bq, br, dP, dQ, aW, aX, bs, bt, bu int32
	var bv, bw, S, A, bx, by, j, bz, bA, bB, bC, T, aY, d, dR, bD int32
	var dS, bE, dT, dU, B, bF, bG, bH, bI, dV, aZ, dW, U, bJ, bK, dX int32
	var dY, dZ, bL, k, bM, d0, a0, d1, V, bN, bO, d2, d3, d4, bP, r int32
	var bQ, d5, s, bR, d6, d7, e, bS, bT, bU, bV, bW, bX, bY, bZ, a1 int32
	var b0, b1, b2, b3, b4, b5, d8, a2, d9, W, b6, b7, ea, eb, ec, b8 int32
	var t, aq, ed, ee, ef, u, b9, eg, eh, v, ca, cb, cc, cd, ce, cf int32
	var cg, ch, ci, cj, ei, ck, ej, cl, ek, el, cm, cn, co, cp, cq, ar int32
	var em, en, eo, w, cr, ep, eq, x, cs, ct, cu, cv, cw, er, cx, es int32
	var cy, et, eu, cz, cA, cB, cC, ev, cD, ew, cE, ex, ey, cF, cG, cH int32
	var cI, cJ, l, ez, eA, eB, cK, eC, cL, eD, eE, C, a3, cM, cN, eF int32
	var eG, cO, eH, cP, eI, eJ, D, cQ, cR, eK, eL, eM, cS, eN, cT, eO int32
	var cU, eP, eQ, X, eR, cV, eS, cW, eT, eU, as, cX, at, E, F, cY int32
	var au, av, aw, G, cZ, c0, c1, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, aH, aI, aJ, c2, c3, H, I, J, K, L, N, aK, aL, aM, aN int32
	var aO, aP, c4, c5, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, c6, c7 int32
	var ai, O, P, n, c8, c9, da, a4, aj, ak, al, db, dc, y, z, dd int32
	var de, df, o, aQ, dg, dh, di, am int32
	var eV int64
	_, _ = dp, dv
	a5 = 0
	dj = m.G0
	b = dj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	dk = m.G1
	eV = *(*int64)(unsafe.Add(a, uint32(dk)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eV
	if l3 == a5 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aR < 0 {
		goto b
	}
	if aR == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	ap = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ap + 14376
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ap + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap + 95378
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ap+94797, b)
	a = m.M
b:
	di = m.G1
	Fn4144(m, di+14336, 213, di+2989)
	a = m.M
	am = 0
d:
	m.G0 = b + 96
	return am
r:
	if g == 0 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dx = m.G9
	dy = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[45])))
	if bc == dx {
		goto ab
	}
	dz = m.G32
	if bc != dz {
		goto ac
	}
ab:
	dA = Fn4286(m, g, bd)
	a = m.M
	f = dA
ad:
	if f != 0 {
		goto ae
	}
	Q = 0
	aD = 214
	aE = Q
	aF = g
	aG = Q
	aH = Q
	aI = Q
	aJ = Q
af:
	c2 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c2 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c3
	if c3 != 0 {
		H = aD
		I = aE
		J = aG
		K = aH
		L = aI
		N = aJ
		goto f
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	H = aD
	I = aE
	J = aG
	K = aH
	L = aI
	N = aJ
f:
	if L == 0 {
		Y = H
		Z = I
		aa = J
		ab = K
		ac = N
		goto j
	}
	aK = H
	aL = I
	aM = J
	aN = K
	aO = L
	aP = N
ag:
	c4 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < c4 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = c5
	if c5 != 0 {
		Y = aK
		Z = aL
		aa = aM
		ab = aN
		ac = aP
		goto j
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	Y = aK
	Z = aL
	aa = aM
	ab = aN
	ac = aP
j:
	if ab == 0 {
		ai = Y
		O = Z
		P = aa
		n = ac
		goto g
	}
	ad = Y
	ae = Z
	af = aa
	ag = ab
	ah = ac
s:
	c6 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c6 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	c7 = c6 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c7
	if c7 != 0 {
		ai = ad
		O = ae
		P = af
		n = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	ai = ad
	O = ae
	P = af
	n = ah
g:
	if n == 0 {
		goto k
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < c8 {
		goto k
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = c9
	if c9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	da = m.G1
	Fn4144(m, da+14336, ai, da+2989)
	a = m.M
	a4 = 0
	if O == a4 {
		y = P
		z = a4
		goto l
	}
	aj = O
	ak = P
	al = a4
t:
	db = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < db {
		y = ak
		z = al
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = dc
	if dc != 0 {
		y = ak
		z = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	y = ak
	z = al
l:
	if y == 0 {
		o = z
		goto h
	}
	dd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < dd {
		o = z
		goto h
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = de
	if de != 0 {
		o = z
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	o = z
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aQ == 0 {
		am = o
		goto d
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < dg {
		am = o
		goto d
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = dh
	if dh != 0 {
		am = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	am = o
	goto d
ah:
	dw = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	g = dw
	goto r
ai:
	if p == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	dq = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[44])))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(dr)+72))
	if a9 == 0 {
		goto ah
	}
	ds = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	g = ds
	goto r
p:
	if l2 != 1 {
		goto aa
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao
	c = ao
	goto m
q:
	dl = m.G1
	dm = Fn4275(m, l3, l1+l2<<2, b+64, b+60, l2, aR, dl+14376)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if dm < 0 {
		goto ai
	}
	if l2 != 0 {
		c = p
		goto m
	}
	if p != 0 {
		c = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = an + 14376
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = an + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = an + 95378
	dn = m.G10
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, an+94797, b+32)
	a = m.M
	goto b
Z:
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < a6 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = a6 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	goto q
e:
	df = m.G1
	Fn4144(m, df+14336, 214, df+2989)
	a = m.M
	o = 0
	goto h
ac:
	dB = m.Env.PyObject_GetItem(m, g, bd)
	a = m.M
	f = dB
	goto ad
ae:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	dC = m.G12
	if f == dC {
		goto v
	}
	dD = m.G11
	if f == dD {
		goto v
	}
	dE = m.G5
	if f != dE {
		goto al
	}
v:
	dF = m.G12
	bi = base.B2i32(f == dF)
am:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi != 0 {
		goto an
	}
	if 1073741823 < q {
		goto w
	}
	bj = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bk = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[46])))
	aU = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[47])))
	dH = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, dG, aU, dH)
	a = m.M
	if R == 0 {
		goto ao
	}
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bl {
		h = R
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bl + 1
	h = R
x:
	dL = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[48])))
	dM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dM)+72))
	if bp == 0 {
		goto ap
	}
	dN = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, h, bo)
	a = m.M
	i = dN
aq:
	if i != 0 {
		goto ar
	}
	aV = 0
	ad = 214
	ae = aV
	af = aV
	ag = h
	ah = aV
	goto s
al:
	bg = 0
	bh = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if bg <= bh {
		bi = bh
		goto am
	}
	aT = 0
	H = 214
	I = aT
	J = aT
	K = bg
	L = f
	N = aT
	goto f
a:
	dR = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[49])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bE == 0 {
		goto as
	}
	dT = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, c, bD)
	a = m.M
	B = dT
at:
	if B != 0 {
		goto au
	}
	E = 215
	F = 0
c:
	cY = m.G1
	Fn4144(m, cY+14336, E, cY+2989)
	a = m.M
	aj = d
	ak = F
	al = 0
	goto t
y:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aY
	goto a
an:
	if 1073741823 < q {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	if q == 1073741823 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q == 0 {
		aY = f
		goto y
	}
	d = f
	goto a
ao:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto av
	}
	dI = m.G15
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_GivenExceptionMatches(m, bm, dJ)
	a = m.M
	if dK == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bn = Fn4147(m, aU)
	a = m.M
	if bn != 0 {
		h = bn
		goto x
	}
	goto e
ap:
	dO = m.Env.PyObject_GetAttr(m, h, bo)
	a = m.M
	i = dO
	goto aq
ar:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	dP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dQ = m.G21
	if dP == dQ {
		goto aw
	}
	bw = b + 68
	S = i
	A = 0
	bx = -2147483648
ax:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	j = Fn4143(m, S, bw, bx)
	a = m.M
	if A == by {
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bz {
		goto n
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bA
	if bA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto A
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
A:
	if j == 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T + 1
	if T == 1073741823 {
		d = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		d = j
		goto a
	}
	aY = j
	goto y
aw:
	aW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < bs {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = bs + 1
ay:
	bt = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = bt + 1
az:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto B
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bw = b + 64
	S = aW
	A = aX
	bx = 1
	goto ax
as:
	dU = m.Env.PyObject_GetAttr(m, c, bD)
	a = m.M
	B = dU
	goto at
o:
	if ay == 0 {
		H = ax
		I = d
		J = az
		K = aA
		L = aB
		N = aC
		goto f
	}
	aD = ax
	aE = d
	aF = ay
	aG = az
	aH = aA
	aI = aB
	aJ = aC
	goto af
i:
	cZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < cZ {
		goto C
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = c0
	if c0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	c1 = 0
	ax = au
	ay = av
	az = aw
	aA = c1
	aB = c1
	aC = 0
	goto o
au:
	bF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
D:
	if d != B {
		goto aA
	}
	l = 0
aB:
	ez = m.G1
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[50])))
	if eA == 0 {
		goto E
	}
	eB = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[51])))
	eC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eC)+72))
	if cL == 0 {
		goto aC
	}
	eD = m.T0[cL].(func(*base.Module, int32, int32) int32)(m, c, cK)
	a = m.M
	C = eD
aD:
	a3 = 229
	if C == 0 {
		E = a3
		F = l
		goto c
	}
	cM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cM {
		goto F
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cN
	if cN != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	eF = m.G5
	if C == eF {
		goto aE
	}
	eG = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[52])))
	eH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(eH)+72))
	if cP == 0 {
		goto aF
	}
	eI = m.T0[cP].(func(*base.Module, int32, int32) int32)(m, c, cO)
	a = m.M
	D = eI
aG:
	if D == 0 {
		E = a3
		F = l
		goto c
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	eK = m.G5
	if D != eK {
		goto E
	}
aE:
	eL = m.G51
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	cS = 0
	Fn4179(m, eM, cS, cS)
	a = m.M
	E = a3
	F = l
	goto c
aA:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + 1
aH:
	bI = m.G1
	dV = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[46])))
	aZ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[53])))
	dW = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dV, aZ, dW)
	a = m.M
	if U == 0 {
		goto aI
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bJ {
		k = U
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bJ + 1
	k = U
H:
	bM = m.G1
	d0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[46])))
	a0 = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	d1 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	V = m.Env.X_PyDict_GetItem_KnownHash(m, d0, a0, d1)
	a = m.M
	if V == 0 {
		goto aJ
	}
	bN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bN {
		r = V
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bN + 1
	r = V
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	bQ = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d5
	s = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	if s != 0 {
		goto aK
	}
	b0 = r
	b1 = d
	b2 = k
aL:
	b3 = 0
	ax = 216
	ay = b0
	az = b3
	aA = b3
	aB = b1
	aC = b2
	goto o
J:
	aK = cH
	aL = d
	aM = cI
	aN = 0
	aO = d
	aP = cJ
	goto ag
K:
	cG = 0
	cH = 216
	cI = cG
	cJ = cG
	goto J
aI:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aM
	}
	dX = m.G15
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = m.Env.PyErr_GivenExceptionMatches(m, bK, dY)
	a = m.M
	if dZ == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bL = Fn4147(m, aZ)
	a = m.M
	if bL == 0 {
		goto K
	}
	k = bL
	goto H
L:
	cH = 216
	cI = 0
	cJ = k
	goto J
aJ:
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		goto aN
	}
	d2 = m.G15
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	d4 = m.Env.PyErr_GivenExceptionMatches(m, bO, d3)
	a = m.M
	if d4 == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aN:
	bP = Fn4147(m, a0)
	a = m.M
	if bP == 0 {
		goto L
	}
	r = bP
	goto I
aO:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b4 + 1
aP:
	b5 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[46])))
	a2 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[57])))
	d9 = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, d8, a2, d9)
	a = m.M
	if W == 0 {
		goto aQ
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		t = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = b6 + 1
	t = W
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	aq = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ed
	ee = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ef
	u = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[61])))
	if u != 0 {
		goto aR
	}
	ch = t
	ci = e
aS:
	cj = 0
	ax = 217
	ay = ch
	az = e
	aA = ci
	aB = cj
	aC = cj
	goto o
aK:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bR + 1
aT:
	d6 = m.G1
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[62])))
	e = m.Env.PyObject_VectorcallMethod(m, d7, b+64, int32(-2147483645), s)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bW {
		goto P
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bX
	if bX != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
P:
	bY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bY {
		goto Q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bZ
	if bZ != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if e != 0 {
		goto aO
	}
	a1 = 0
	b0 = a1
	b1 = a1
	b2 = a1
	goto aL
R:
	ad = 221
	ae = d
	af = e
	ag = e
	ah = 0
	goto s
aQ:
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 == 0 {
		goto aU
	}
	ea = m.G15
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	ec = m.Env.PyErr_GivenExceptionMatches(m, b7, eb)
	a = m.M
	if ec == 0 {
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	b8 = Fn4147(m, a2)
	a = m.M
	if b8 == 0 {
		goto R
	}
	t = b8
	goto M
aV:
	ei = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[51])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cl == 0 {
		goto aW
	}
	ek = m.T0[cl].(func(*base.Module, int32, int32, int32) int32)(m, c, ck, v)
	a = m.M
	cm = ek
aX:
	cn = 0
	if cn <= cm {
		goto aY
	}
	au = 217
	av = cn
	aw = e
	G = v
	goto i
aR:
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = b9 + 1
aZ:
	eg = m.G1
	eh = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[63])))
	v = m.Env.PyObject_VectorcallMethod(m, eh, b+64, int32(-2147483646), u)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ca {
		goto S
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	if cb != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto T
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cd
	if cd != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		goto U
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	if v != 0 {
		goto aV
	}
	cg = 0
	ch = cg
	ci = cg
	goto aS
aW:
	el = m.Env.PyObject_SetAttr(m, c, ck, v)
	a = m.M
	cm = el
	goto aX
aY:
	co = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < co {
		goto V
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cp
	if cp != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
V:
	cq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cq {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cq + 1
a0:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ar = m.G1
	em = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = em
	en = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = eo
	w = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[67])))
	if w == 0 {
		cw = e
		goto a1
	}
	cr = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cr {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = cr + 1
a2:
	ep = m.G1
	eq = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[68])))
	x = m.Env.PyObject_VectorcallMethod(m, eq, b+64, int32(-2147483646), w)
	a = m.M
	cs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cs {
		goto W
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ct
	if ct != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
W:
	cu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cu {
		goto X
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cv
	if cv != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if x != 0 {
		goto a3
	}
	cw = 0
a1:
	ai = 223
	O = d
	P = e
	n = cw
	goto g
a3:
	er = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[52])))
	es = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = *(*int32)(unsafe.Add(a, uint32(es)+76))
	if cy == 0 {
		goto a4
	}
	et = m.T0[cy].(func(*base.Module, int32, int32, int32) int32)(m, c, cx, x)
	a = m.M
	cz = et
a5:
	cA = 0
	if cA <= cz {
		goto a6
	}
	au = 223
	av = cA
	aw = e
	G = x
	goto i
a4:
	eu = m.Env.PyObject_SetAttr(m, c, cx, x)
	a = m.M
	cz = eu
	goto a5
a6:
	cB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cB {
		goto Y
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cC
	if cC != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	ev = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[49])))
	ew = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(ew)+76))
	if cE == 0 {
		goto a7
	}
	ex = m.T0[cE].(func(*base.Module, int32, int32, int32) int32)(m, c, cD, d)
	a = m.M
	cF = ex
a8:
	if 0 <= cF {
		l = e
		goto aB
	}
	E = 228
	F = e
	goto c
a7:
	ey = m.Env.PyObject_SetAttr(m, c, cD, d)
	a = m.M
	cF = ey
	goto a8
E:
	eN = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[51])))
	eO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(eO)+72))
	if cU == 0 {
		goto a9
	}
	eP = m.T0[cU].(func(*base.Module, int32, int32) int32)(m, c, cT)
	a = m.M
	X = eP
ba:
	if X != 0 {
		goto bb
	}
	E = 230
	F = l
	goto c
aC:
	eE = m.Env.PyObject_GetAttr(m, c, cK)
	a = m.M
	C = eE
	goto aD
aF:
	eJ = m.Env.PyObject_GetAttr(m, c, cO)
	a = m.M
	D = eJ
	goto aG
a9:
	eQ = m.Env.PyObject_GetAttr(m, c, cT)
	a = m.M
	X = eQ
	goto ba
bb:
	eR = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[52])))
	eS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(eS)+72))
	if cW == 0 {
		goto bc
	}
	eT = m.T0[cW].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	as = eT
bd:
	cX = 230
	if as != 0 {
		goto be
	}
	au = cX
	av = 0
	aw = l
	G = X
	goto i
bc:
	eU = m.Env.PyObject_GetAttr(m, c, cV)
	a = m.M
	as = eU
	goto bd
be:
	at = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if at == 0 {
		au = cX
		av = as
		aw = l
		G = X
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = X
	aj = d
	ak = l
	al = at
	goto t
}
func Fn4322(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, cb, c, d, cc, cd, ap, ce, cf, cg, S, aq, ch, ci, ar, cj int32
	var ck, cl, e, cm, C, cn, co, T, cp, cq, cr, as, s, cs, ct, cu int32
	var cv, cw, U, at, au, cx, D, av, aw, V, ax, cy, cz, ay, cA, cB int32
	var cC, t, cD, N, az, cE, cF, cG, cH, aA, cI, aB, cJ, cK, aC, aD int32
	var aE, cL, aF, W, cM, aG, cN, cO, i, cP, aH, cQ, aI, X, cR, cS int32
	var aJ, cT, cU, cV, cW, aK, aL, aM, aN, aO, O, aP, aQ, cX, P, aR int32
	var cY, cZ, c0, aS, c1, c2, z, c3, c4, Y, Z, aT, aU, aV, aW, A int32
	var E, aX, aY, c5, F, aZ, a0, a1, a2, a3, a4, a5, a6, aa, a7, a8 int32
	var Q, a9, ba, ab, bb, c6, c7, bc, c8, c9, da, f, db, G, dc, dd int32
	var ac, de, df, dg, bd, u, dh, di, dj, dk, dl, ad, be, bf, dm, H int32
	var bg, bh, dn, bi, ae, do, bj, dp, dq, j, dr, bk, ds, bl, af, dt int32
	var du, bm, dv, dw, dx, dy, bn, o, bo, bp, dz, dA, dB, dC, bq, br int32
	var bs, bt, dD, B, bu, dE, dF, dG, dH, dI, dJ, dK, bv, bw, ag, bx int32
	var dL, dM, by, dN, dO, dP, g, dQ, I, dR, dS, ah, dT, dU, dV, bz int32
	var v, dW, dX, dY, dZ, d0, ai, bA, bB, d1, J, bC, bD, d2, bE, aj int32
	var d3, bF, d4, d5, k, d6, bG, d7, bH, ak, d8, d9, bI, ea, eb, ec int32
	var ed, bJ, p, bK, bL, ee, ef, eg, eh, bM, bN, bO, bP, al, bQ, ei int32
	var ej, bR, ek, el, em, h, en, K, eo, ep, am, eq, er, es, bS, w int32
	var et, eu, ev, ew, ex, an, bT, bU, ey, L, bV, bW, ez, bX, bY, eA int32
	var eB, eC, R, bZ, b0, b1, b2, eD, x, y, b3, b4, l, n, b5, b6 int32
	var q, r, b7, b8, b, eE, b9, eF, ca int32
	_, _, _, _ = cG, c0, dG, eC
	ao = 0
	cb = m.G0
	c = cb - 64
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ao
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch cc {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
		ca = ao
	}
aa:
	m.G0 = c + 64
	return ca
t:
	eF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ca = eF
	goto aa
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn4157(m, l0)
	a = m.M
	goto t
a:
	eE = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if eE == 0 {
		goto f
	}
	b9 = m.G1
	Fn4289(m)
	a = m.M
	Fn4144(m, b9+62209, b, b9+2989)
	a = m.M
	goto f
c:
	b7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b7 {
		b = r
		goto a
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b8
	if b8 != 0 {
		b = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	b = r
	goto a
u:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	c6 = m.G9
	c7 = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[69])))
	if bb == c6 {
		goto ab
	}
	c8 = m.G32
	if bb != c8 {
		goto ac
	}
ab:
	c9 = Fn4286(m, ab, bc)
	a = m.M
	f = c9
ad:
	if f != 0 {
		goto ae
	}
	b = 409
	goto a
Z:
	if l2 != 0 {
		goto u
	}
	b = 406
	goto a
Y:
	cd = m.G5
	if l2 == cd {
		goto af
	}
	ap = 401
	if l2 == 0 {
		b = ap
		goto a
	}
	ce = m.G1
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	m.Env.PyErr_SetString(m, cg, ce+56311)
	a = m.M
	b = ap
	goto a
af:
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ch = m.G9
	ci = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[69])))
	if aq == ch {
		goto ag
	}
	cj = m.G32
	if aq != cj {
		goto ah
	}
ag:
	ck = Fn4286(m, S, ar)
	a = m.M
	e = ck
ai:
	if e != 0 {
		goto aj
	}
	b = 403
	goto a
ah:
	cl = m.Env.PyObject_GetItem(m, S, ar)
	a = m.M
	e = cl
	goto ai
aj:
	cm = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[70])))
	cn = m.G5
	if C != cn {
		goto ak
	}
	co = m.G5
	if e != co {
		goto g
	}
	D = 1
h:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if D == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cy = m.G9
	cz = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[71])))
	if ax == cy {
		goto al
	}
	cA = m.G32
	if ax != cA {
		goto am
	}
al:
	cB = Fn4286(m, V, ay)
	a = m.M
	t = cB
an:
	if t != 0 {
		goto ao
	}
	b = 404
	goto a
ap:
	cx = m.Env.PyUnicode_Equal(m, e, C)
	a = m.M
	D = base.B2i32(cx != 0)
	goto h
g:
	as = 403
	s = m.Env.PyObject_RichCompare(m, e, C, int32(2))
	a = m.M
	if s == 0 {
		q = e
		r = as
		goto c
	}
	cs = m.G12
	if s == cs {
		goto w
	}
	ct = m.G11
	if s == ct {
		goto w
	}
	cu = m.G5
	if s != cu {
		goto aq
	}
w:
	cv = m.G12
	U = base.B2i32(s == cv)
ar:
	at = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if 0 <= U {
		D = U
		goto h
	}
	q = e
	r = as
	goto c
ak:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cp = m.G33
	if T == cp {
		goto g
	}
	cq = m.G34
	if T != cq {
		goto as
	}
	if e != C {
		goto g
	}
	D = 1
	goto h
as:
	cr = m.G20
	if T != cr {
		goto g
	}
	if e != C {
		goto ap
	}
	D = 1
	goto h
aq:
	cw = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	U = cw
	goto ar
e:
	cX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(cX)+116))
	if P != 0 {
		goto at
	}
	aR = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 62405
	cY = m.G16
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, aR+55760, c)
	a = m.M
	b = 406
	goto a
am:
	cC = m.Env.PyObject_GetItem(m, V, ay)
	a = m.M
	t = cC
	goto an
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(cD)+104))
	if N == 0 {
		az = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+48)) = az + 261
		cE = m.G16
		cF = *(*int32)(unsafe.Add(a, uint32(cE)))
		cG = m.Env.PyErr_Format(m, cF, az+55760, c+48)
		a = m.M
		q = t
		r = 404
		goto c
	}
	cH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[72])))
	cI = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aB == 0 {
		goto au
	}
	cJ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, N, aA, t)
	a = m.M
	aC = cJ
av:
	if 0 <= aC {
		goto aw
	}
	q = t
	r = 404
	goto c
au:
	cK = m.Env.PyObject_SetAttr(m, N, aA, t)
	a = m.M
	aC = cK
	goto av
aw:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	cL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[73])))
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if aG == 0 {
		goto ax
	}
	cN = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, W, aF)
	a = m.M
	i = cN
ay:
	if i != 0 {
		goto az
	}
	b = 405
	goto a
ax:
	cO = m.Env.PyObject_GetAttr(m, W, aF)
	a = m.M
	i = cO
	goto ay
az:
	cP = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[74])))
	cQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cQ)+64))
	if aI == 0 {
		goto aA
	}
	X = 405
	cR = m.G1
	cS = m.Env.Py_EnterRecursiveCall(m, cR+12646)
	a = m.M
	if cS != 0 {
		q = i
		r = X
		goto c
	}
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, i, aH, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		aL = aJ
		goto z
	}
	cT = m.Env.PyErr_Occurred(m)
	a = m.M
	if cT != 0 {
		q = i
		r = X
		goto c
	}
	cU = m.G1
	cV = m.G14
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	m.Env.PyErr_SetString(m, cW, cU+45831)
	a = m.M
	q = i
	r = X
	goto c
z:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(aO)+148))
	*(*int32)(unsafe.Add(a, uint32(aO)+148)) = aL
	if O == 0 {
		goto e
	}
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ
	if aQ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
aA:
	aK = m.Env.PyObject_Call(m, i, aH, int32(0))
	a = m.M
	if aK != 0 {
		aL = aK
		goto z
	}
	q = i
	r = 405
	goto c
at:
	aS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aS {
		z = P
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aS + 1
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+116))
	z = c2
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	c4 = m.G21
	if c3 == c4 {
		goto aC
	}
	A = 0
	E = z
	aX = c + 60
	aY = -2147483647
aD:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = A
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = c5
	F = Fn4143(m, E, aX, aY)
	a = m.M
	if A == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto B
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	a3 = 406
	if F == 0 {
		b = a3
		goto a
	}
	a4 = Fn4302(m, l0, F, c+52)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
C:
	if a4 == 1 {
		goto aE
	}
	if a4 != 0 {
		b = a3
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+52))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		goto D
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = a8
	if a8 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 0
	goto u
aC:
	Y = *(*int32)(unsafe.Add(a, uint32(z)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(z)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aF:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	A = Z
	E = Y
	aX = c + 56
	aY = 2
	goto aD
aE:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a9 {
		goto q
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ba
	if ba != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto t
ac:
	da = m.Env.PyObject_GetItem(m, ab, bc)
	a = m.M
	f = da
	goto ad
ae:
	db = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[75])))
	dc = m.G5
	if G != dc {
		goto aH
	}
	dd = m.G5
	if f != dd {
		goto i
	}
	H = 1
j:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if H == 0 {
		goto r
	}
	dn = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[73])))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	do = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bj == 0 {
		goto aI
	}
	dp = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, ae, bi)
	a = m.M
	j = dp
aJ:
	if j != 0 {
		goto aK
	}
	b = 410
	goto a
b:
	b5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b5 {
		b = n
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b6
	if b6 != 0 {
		b = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	b = n
	goto a
aL:
	dm = m.Env.PyUnicode_Equal(m, f, G)
	a = m.M
	H = base.B2i32(dm != 0)
	goto j
i:
	bd = 409
	u = m.Env.PyObject_RichCompare(m, f, G, int32(2))
	a = m.M
	if u == 0 {
		l = f
		n = bd
		goto b
	}
	dh = m.G12
	if u == dh {
		goto G
	}
	di = m.G11
	if u == di {
		goto G
	}
	dj = m.G5
	if u != dj {
		goto aM
	}
G:
	dk = m.G12
	ad = base.B2i32(u == dk)
aN:
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if 0 <= ad {
		H = ad
		goto j
	}
	l = f
	n = bd
	goto b
aH:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	de = m.G33
	if ac == de {
		goto i
	}
	df = m.G34
	if ac != df {
		goto aO
	}
	if f != G {
		goto i
	}
	H = 1
	goto j
aO:
	dg = m.G20
	if ac != dg {
		goto i
	}
	if f != G {
		goto aL
	}
	H = 1
	goto j
aM:
	dl = m.Env.PyObject_IsTrue(m, u)
	a = m.M
	ad = dl
	goto aN
d:
	b3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b3 {
		b = y
		goto a
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b4
	if b4 != 0 {
		b = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = y
	goto a
k:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		goto f
	}
	eD = m.G5
	*(*int32)(unsafe.Add(a, uint32(eD))) = b2 + 1
	goto f
s:
	ez = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(ez)+44))
	if bX != 0 {
		goto aP
	}
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bY + 49046
	eA = m.G16
	eB = *(*int32)(unsafe.Add(a, uint32(eA)))
	eC = m.Env.PyErr_Format(m, eB, bY+55760, c+16)
	a = m.M
	b = 419
	goto a
r:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dL = m.G9
	dM = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[69])))
	if bx == dL {
		goto aQ
	}
	dN = m.G32
	if bx != dN {
		goto aR
	}
aQ:
	dO = Fn4286(m, ag, by)
	a = m.M
	g = dO
aS:
	if g != 0 {
		goto aT
	}
	b = 414
	goto a
aI:
	dq = m.Env.PyObject_GetAttr(m, ae, bi)
	a = m.M
	j = dq
	goto aJ
aK:
	dr = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[76])))
	ds = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	if bl == 0 {
		goto aU
	}
	af = 410
	dt = m.G1
	du = m.Env.Py_EnterRecursiveCall(m, dt+12646)
	a = m.M
	if du != 0 {
		l = j
		n = af
		goto b
	}
	bm = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, j, bk, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bm != 0 {
		o = bm
		goto I
	}
	dv = m.Env.PyErr_Occurred(m)
	a = m.M
	if dv != 0 {
		l = j
		n = af
		goto b
	}
	dw = m.G1
	dx = m.G14
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	m.Env.PyErr_SetString(m, dy, dw+45831)
	a = m.M
	l = j
	n = af
	goto b
I:
	bo = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bo {
		goto J
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	dz = m.G12
	if o == dz {
		goto K
	}
	dA = m.G11
	if o == dA {
		goto K
	}
	dB = m.G5
	if o != dB {
		goto aV
	}
K:
	dC = m.G12
	br = base.B2i32(o == dC)
aW:
	bs = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bs {
		goto L
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bt
	if bt != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
L:
	if br != 0 {
		goto r
	}
	dD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(dD)+148))
	if B != 0 {
		goto aX
	}
	bu = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bu + 16646
	dE = m.G16
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	dG = m.Env.PyErr_Format(m, dF, bu+55760, c+32)
	a = m.M
	b = 411
	goto a
aU:
	bn = m.Env.PyObject_Call(m, j, bk, int32(0))
	a = m.M
	if bn != 0 {
		o = bn
		goto I
	}
	l = j
	n = 410
	goto b
aV:
	bq = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if 0 <= bq {
		br = bq
		goto aW
	}
	x = o
	y = 410
	goto d
aX:
	dH = m.G12
	if B == dH {
		goto M
	}
	dI = m.G11
	if B == dI {
		goto M
	}
	dJ = m.G5
	if B != dJ {
		goto aY
	}
M:
	dK = m.G12
	bw = base.B2i32(B == dK)
aZ:
	if bw == 0 {
		goto s
	}
	goto r
aY:
	bv = m.Env.PyObject_IsTrue(m, B)
	a = m.M
	if 0 <= bv {
		bw = bv
		goto aZ
	}
	b = 411
	goto a
aR:
	dP = m.Env.PyObject_GetItem(m, ag, by)
	a = m.M
	g = dP
	goto aS
aT:
	dQ = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[77])))
	dR = m.G5
	if I != dR {
		goto a0
	}
	dS = m.G5
	if g != dS {
		goto l
	}
	J = 1
m:
	bC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if J == 0 {
		goto O
	}
	d2 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[73])))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if bF == 0 {
		goto a1
	}
	d4 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, aj, bE)
	a = m.M
	k = d4
a2:
	if k != 0 {
		goto a3
	}
	b = 415
	goto a
a4:
	d1 = m.Env.PyUnicode_Equal(m, g, I)
	a = m.M
	J = base.B2i32(d1 != 0)
	goto m
l:
	bz = 414
	v = m.Env.PyObject_RichCompare(m, g, I, int32(2))
	a = m.M
	if v == 0 {
		x = g
		y = bz
		goto d
	}
	dW = m.G12
	if v == dW {
		goto P
	}
	dX = m.G11
	if v == dX {
		goto P
	}
	dY = m.G5
	if v != dY {
		goto a5
	}
P:
	dZ = m.G12
	ai = base.B2i32(v == dZ)
a6:
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto Q
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	if 0 <= ai {
		J = ai
		goto m
	}
	x = g
	y = bz
	goto d
a0:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dT = m.G33
	if ah == dT {
		goto l
	}
	dU = m.G34
	if ah != dU {
		goto a7
	}
	if g != I {
		goto l
	}
	J = 1
	goto m
a7:
	dV = m.G20
	if ah != dV {
		goto l
	}
	if g != I {
		goto a4
	}
	J = 1
	goto m
a5:
	d0 = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	ai = d0
	goto a6
O:
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	ei = m.G9
	ej = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[69])))
	if bQ == ei {
		goto a8
	}
	ek = m.G32
	if bQ != ek {
		goto a9
	}
a8:
	el = Fn4286(m, al, bR)
	a = m.M
	h = el
ba:
	if h != 0 {
		goto bb
	}
	b = 417
	goto a
a1:
	d5 = m.Env.PyObject_GetAttr(m, aj, bE)
	a = m.M
	k = d5
	goto a2
a3:
	d6 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[78])))
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(d7)+64))
	if bH == 0 {
		goto bc
	}
	ak = 415
	d8 = m.G1
	d9 = m.Env.Py_EnterRecursiveCall(m, d8+12646)
	a = m.M
	if d9 != 0 {
		x = k
		y = ak
		goto d
	}
	bI = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, k, bG, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bI != 0 {
		p = bI
		goto R
	}
	ea = m.Env.PyErr_Occurred(m)
	a = m.M
	if ea != 0 {
		x = k
		y = ak
		goto d
	}
	eb = m.G1
	ec = m.G14
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	m.Env.PyErr_SetString(m, ed, eb+45831)
	a = m.M
	x = k
	y = ak
	goto d
R:
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		goto S
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
S:
	ee = m.G12
	if p == ee {
		goto T
	}
	ef = m.G11
	if p == ef {
		goto T
	}
	eg = m.G5
	if p != eg {
		goto bd
	}
T:
	eh = m.G12
	bN = base.B2i32(p == eh)
be:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		goto U
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
U:
	if bN == 0 {
		goto s
	}
	goto O
bc:
	bJ = m.Env.PyObject_Call(m, k, bG, int32(0))
	a = m.M
	if bJ != 0 {
		p = bJ
		goto R
	}
	x = k
	y = 415
	goto d
bd:
	bM = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= bM {
		bN = bM
		goto be
	}
	l = p
	n = 415
	goto b
a9:
	em = m.Env.PyObject_GetItem(m, al, bR)
	a = m.M
	h = em
	goto ba
bb:
	en = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[79])))
	eo = m.G5
	if K != eo {
		goto bf
	}
	ep = m.G5
	if h != ep {
		goto n
	}
	L = 1
o:
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bV {
		goto V
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bW
	if bW != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
V:
	if L == 0 {
		goto k
	}
	goto s
bg:
	ey = m.Env.PyUnicode_Equal(m, h, K)
	a = m.M
	L = base.B2i32(ey != 0)
	goto o
n:
	bS = 417
	w = m.Env.PyObject_RichCompare(m, h, K, int32(2))
	a = m.M
	if w == 0 {
		l = h
		n = bS
		goto b
	}
	et = m.G12
	if w == et {
		goto W
	}
	eu = m.G11
	if w == eu {
		goto W
	}
	ev = m.G5
	if w != ev {
		goto bh
	}
W:
	ew = m.G12
	an = base.B2i32(w == ew)
bi:
	bT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bT {
		goto X
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bU
	if bU != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
X:
	if an < 0 {
		l = h
		n = bS
		goto b
	}
	L = an
	goto o
bf:
	am = *(*int32)(unsafe.Add(a, uint32(h)+4))
	eq = m.G33
	if am == eq {
		goto n
	}
	er = m.G34
	if am != er {
		goto bj
	}
	if h != K {
		goto n
	}
	L = 1
	goto o
bj:
	es = m.G20
	if am != es {
		goto n
	}
	if h != K {
		goto bg
	}
	L = 1
	goto o
bh:
	ex = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	an = ex
	goto bi
aP:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	R = Fn4143(m, bX, c+56|4, -2147483648)
	a = m.M
	if R == 0 {
		b = 419
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bZ {
		goto k
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b0
	if b0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
}
func Fn4997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var de, b, bc, df, ak, bd, aJ, be, aK, bf, dg, dh, aL, bg, aM, bh int32
	var al, di, dj, dk, dl, dm, bi, aN, aO, bj, dn, bk, bl, aP, L, N int32
	var do, dp, dq, dr, bm, c, bn, O, bo, ds, dt, p, bp, du, am, dv int32
	var bq, dw, dx, aQ, dy, dz, dA, aR, br, W, dB, dC, an, aS, dD, bs int32
	var bt, ao, aT, aU, aV, d, X, bu, bv, bw, dE, aW, dF, Y, bx, by int32
	var dG, dH, dI, bz, dJ, dK, dL, dM, ap, q, dN, bA, dO, bB, dP, dQ int32
	var D, bC, bD, bE, bF, bG, bH, bI, dR, dS, bJ, bK, dT, dU, bL, dV int32
	var bM, dW, dX, s, dY, bN, bO, aq, dZ, d0, d1, bP, g, bQ, bR, d2 int32
	var ar, as, d3, d4, d5, bS, i, d6, bT, aX, d7, bU, d8, d9, t, ea int32
	var at, eb, ec, ed, bV, u, bW, bX, aY, ee, ef, eg, bY, bZ, eh, ei int32
	var ej, aZ, a0, a1, a2, b0, Z, b1, b2, b3, b4, b5, b6, ek, el, aa int32
	var b7, b8, au, b9, ca, cb, a3, a4, a5, cc, P, E, Q, R, S, T int32
	var cd, ce, ab, ac, ad, ae, af, cf, cg, U, em, en, ag, ah, ch, ci int32
	var a6, a7, cj, ck, v, F, av, aw, cl, cm, cn, co, cp, cq, cr, cs int32
	var ct, e, eo, cu, ep, cv, eq, er, f, cw, ax, es, et, j, cx, cy int32
	var V, eu, ev, cz, cA, cB, ew, ay, a8, cC, h, ex, cD, ey, ez, a9 int32
	var cE, eA, eB, eC, eD, ba, cF, az, cG, cH, cI, cJ, w, r, x, y int32
	var z, cK, cL, k, l, cM, aA, aB, aC, aD, cN, cO, cP, cQ, cR, cS int32
	var cT, cU, cV, A, n, B, o, G, cW, cX, cY, cZ, c0, bb, H, I int32
	var J, c1, c2, K, C, c3, c4, aE, c5, c6, aF, c7, c8, ai, aG, eE int32
	var eF, eG, aH, c9, da, aI, db, dc, dd, aj int32
	var eH int64
	_, _, _ = dk, dM, eG
	de = m.G0
	b = de - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	bc = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = df
	eH = *(*int64)(unsafe.Add(a, uint32(bc)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = eH
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto e
	}
	if ak == 0 {
		goto u
	}
	bd = l1 + l2<<2
	switch l2 {
	case 0:
		goto ad
	case 1:
		goto v
	case 2:
		goto ae
	default:
	}
af:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 46677
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = al + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = al + 24961
	di = m.G10
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, al+94797, b+16)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aI == 0 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < db {
		goto l
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = dc
	if dc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
l:
	dd = m.G1
	Fn4859(m, dd+46658, 349, dd+1878)
	a = m.M
	aj = 0
g:
	m.G0 = b + 128
	return aj
e:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aH == 0 {
		goto f
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < c9 {
		goto f
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = da
	if da != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG + 46677
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aG + 24961
	eE = m.G10
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	eG = m.Env.PyErr_Format(m, eF, aG+94797, b+48)
	a = m.M
	goto e
ag:
	ai = L + 2
	goto d
ah:
	ai = L + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bn + 1
ai:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bo = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[83])))
	p = Fn4842(m, dt, b+96, 1)
	a = m.M
	if p != 0 {
		goto aj
	}
	bp = m.G1
	Fn4859(m, bp+46658, 352, bp+1878)
	a = m.M
	K = c
	C = 0
i:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto w
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aE == 0 {
		goto m
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < c5 {
		goto m
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = c6
	if c6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
m:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aF == 0 {
		aj = C
		goto g
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < c7 {
		aj = C
		goto g
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = c8
	if c8 != 0 {
		aj = C
		goto g
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	aj = C
	goto g
x:
	bi = (2 - l2) & 3
	if bi == 0 {
		aP = l2
		goto ak
	}
	aN = l2
	aO = b + 80 + l2<<2
	bj = bi
al:
	dn = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dn == 0 {
		ai = aN
		goto d
	}
	bk = aN + 1
	bl = bj + -1
	if bl != 0 {
		aN = bk
		aO = aO + 4
		bj = bl
		goto al
	}
	aP = bk
ak:
	if uint32(l2+1) < 3 {
		goto h
	}
	L = aP
	N = b + 80 + aP<<2
am:
	do = *(*int32)(unsafe.Add(a, uint32(N)))
	if do == 0 {
		ai = L
		goto d
	}
	dp = *(*int32)(unsafe.Add(a, uint32(N+4)))
	if dp != 0 {
		goto an
	}
	ai = L + 1
	goto d
ad:
	dl = m.G1
	dm = Fn4959(m, l3, bd, b+96, b+80, l2, ak, dl+46677)
	a = m.M
	if dm < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto af
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	bg = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bg + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bh + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	goto h
v:
	aK = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bf {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bf + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	dg = m.G1
	dh = Fn4959(m, l3, bd, b+96, b+80, l2, ak, dg+46677)
	a = m.M
	if dh < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
ae:
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	be = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < be {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = be + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aJ
	goto v
an:
	dq = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if dq == 0 {
		goto ag
	}
	dr = *(*int32)(unsafe.Add(a, uint32(N+12)))
	if dr == 0 {
		goto ah
	}
	bm = L + 4
	if bm != 2 {
		L = bm
		N = N + 16
		goto am
	}
	goto h
aj:
	du = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[82])))
	dv = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dv)+72))
	if bq == 0 {
		goto as
	}
	dw = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, p, am)
	a = m.M
	aQ = dw
at:
	if aQ != 0 {
		d = aQ
		goto au
	}
	dy = m.G4
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_ExceptionMatches(m, dz)
	a = m.M
	if dA == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	aR = 0
	br = m.Env.PyModule_GetName(m, p)
	a = m.M
	if br == aR {
		goto z
	}
	W = m.Env.PyUnicode_FromString(m, br)
	a = m.M
	if W == 0 {
		goto z
	}
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[84])))
	an = m.Env.PyUnicode_Concat(m, W, dC)
	a = m.M
	if an == 0 {
		bs = W
		goto A
	}
	aS = m.Env.PyUnicode_Concat(m, an, am)
	a = m.M
	if aS != 0 {
		goto av
	}
	ao = aR
	aT = W
	aU = an
	aV = 0
B:
	Fn4830(m, aV)
	a = m.M
	Fn4830(m, aU)
	a = m.M
	Fn4830(m, aT)
	a = m.M
	if ao == 0 {
		goto y
	}
	d = ao
au:
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X + 1
	if X == 1073741823 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bw = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[85])))
	aW = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[86])))
	dF = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, dE, aW, dF)
	a = m.M
	if Y == 0 {
		goto aw
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bx {
		q = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bx + 1
	q = Y
D:
	dN = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[87])))
	dO = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if bB == 0 {
		goto ax
	}
	dP = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, q, bA)
	a = m.M
	D = dP
ay:
	if D != 0 {
		goto az
	}
	a3 = q
	a4 = 0
	a5 = 353
E:
	cc = 0
	P = cc
	E = a3
	Q = d
	R = a4
	S = cc
	T = a5
j:
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto F
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if R == 0 {
		A = c
		n = P
		B = Q
		o = S
		G = T
		goto c
	}
	ab = P
	ac = Q
	ad = R
	ae = S
	af = T
G:
	cf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cf {
		A = c
		n = ab
		B = ac
		o = ae
		G = af
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cg
	if cg != 0 {
		A = c
		n = ab
		B = ac
		o = ae
		G = af
		goto c
	}
	cQ = c
	cR = ab
	cS = ac
	cT = ad
	cU = ae
	cV = af
aA:
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
	A = cQ
	n = cR
	B = cS
	o = cU
	G = cV
c:
	if o == 0 {
		goto o
	}
	cW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cW {
		goto o
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cX
	if cX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if n == 0 {
		goto p
	}
	cY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cY {
		goto p
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cZ
	if cZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	c0 = m.G1
	Fn4859(m, c0+46658, G, c0+1878)
	a = m.M
	bb = 0
	if B == bb {
		K = A
		C = bb
		goto i
	}
	H = A
	I = bb
	J = B
k:
	c1 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < c1 {
		K = H
		C = I
		goto i
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = c2
	if c2 != 0 {
		K = H
		C = I
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	K = H
	C = I
	goto i
as:
	dx = m.Env.PyObject_GetAttr(m, p, am)
	a = m.M
	aQ = dx
	goto at
H:
	cN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cN <= 1073741823 {
		goto aB
	}
	A = aA
	n = 0
	B = d
	o = aC
	G = aD
	goto c
a:
	cM = m.G1
	Fn4859(m, cM+46658, l, cM+1878)
	a = m.M
	H = k
	I = 0
	J = d
	goto k
b:
	cK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cK {
		goto I
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cL
	if cL != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
I:
	if x != 0 {
		aA = w
		aB = x
		aC = y
		aD = z
		goto H
	}
	A = w
	n = 0
	B = d
	o = y
	G = z
	goto c
J:
	eo = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[88])))
	ep = *(*int32)(unsafe.Add(a, uint32(O)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ep)+72))
	if cv == 0 {
		goto aC
	}
	eq = m.T0[cv].(func(*base.Module, int32, int32) int32)(m, O, cu)
	a = m.M
	f = eq
aD:
	if f != 0 {
		goto aE
	}
	k = e
	l = 359
	goto a
q:
	em = *(*int32)(unsafe.Add(a, uint32(d)+4))
	en = m.G21
	if em == en {
		goto aF
	}
	v = 0
	F = d
	av = b + 100
	aw = -2147483647
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = v
	cl = Fn4845(m, F, av, aw)
	a = m.M
	if v == 0 {
		goto s
	}
	cm = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cm {
		goto s
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cn
	if cn != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	co = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < co {
		goto K
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cp
	if cp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
K:
	cq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cq {
		goto L
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cr
	if cr != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
L:
	if cl != 0 {
		goto aG
	}
	k = c
	l = 354
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	dJ = m.G1
	dK = m.G3
	dL = *(*int32)(unsafe.Add(a, uint32(dK)))
	dM = m.Env.PyErr_Format(m, dL, dJ+84550, b)
	a = m.M
	ap = 0
	P = ap
	E = p
	Q = ap
	R = ap
	S = ap
	T = 352
	goto j
A:
	bt = 0
	ao = aR
	aT = bs
	aU = bt
	aV = bt
	goto B
z:
	bs = 0
	goto A
av:
	dD = m.Env.PyImport_GetModule(m, aS)
	a = m.M
	ao = dD
	aT = W
	aU = an
	aV = aS
	goto B
aw:
	by = m.Env.PyErr_Occurred(m)
	a = m.M
	if by == 0 {
		goto M
	}
	dG = m.G15
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_GivenExceptionMatches(m, by, dH)
	a = m.M
	if dI != 0 {
		goto aH
	}
	k = c
	l = 353
	goto a
M:
	bz = Fn4855(m, aW)
	a = m.M
	if bz != 0 {
		q = bz
		goto D
	}
	k = c
	l = 353
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ax:
	dQ = m.Env.PyObject_GetAttr(m, q, bA)
	a = m.M
	D = dQ
	goto ay
az:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bE = m.Env.PyObject_IsInstance(m, c, D)
	a = m.M
	if bE == -1 {
		bF = 0
		w = c
		r = D
		x = bF
		y = bF
		z = 353
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bG {
		goto O
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bH
	if bH != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
O:
	if bE == 0 {
		goto aI
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dS = m.G34
	if dR != dS {
		goto aK
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bJ {
		U = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bJ + 1
	U = c
	goto q
aI:
	dT = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch dT + 1 {
	case 0:
		k = c
		l = 355
		goto a
	case 1:
		goto aL
	default:
		e = c
		goto J
	}
aK:
	bK = m.Env.PyNumber_Long(m, c)
	a = m.M
	if bK != 0 {
		U = bK
		goto q
	}
	aA = c
	aB = d
	aC = 0
	aD = 354
	goto H
aL:
	dU = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[89])))
	dV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if bM == 0 {
		goto aM
	}
	dW = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, O, bL)
	a = m.M
	s = dW
aN:
	if s != 0 {
		goto aO
	}
	k = c
	l = 358
	goto a
aM:
	dX = m.Env.PyObject_GetAttr(m, O, bL)
	a = m.M
	s = dX
	goto aN
aO:
	dY = m.G1
	bN = 358
	bO = 0
	aq = m.Env.PyObject_Str(m, s)
	a = m.M
	if aq == 0 {
		ab = 0
		ac = d
		ad = s
		ae = bO
		af = bN
		goto G
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+uint32(_consts[90])))
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	d1 = m.G20
	if d0 == d1 {
		g = aq
		goto P
	}
	bP = Fn4995(m, aq, dZ)
	a = m.M
	if bP != 0 {
		g = bP
		goto P
	}
	ab = 0
	ac = d
	ad = s
	ae = bO
	af = bN
	goto G
P:
	bQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bQ {
		goto Q
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bR
	if bR != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	d2 = m.G1
	ar = 358
	as = m.Env.PyObject_Repr(m, c)
	a = m.M
	if as == 0 {
		goto R
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[90])))
	d4 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	d5 = m.G20
	if d4 == d5 {
		i = as
		goto aP
	}
	bS = Fn4995(m, as, d3)
	a = m.M
	if bS == 0 {
		goto R
	}
	i = bS
aP:
	d6 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d6)+uint32(_consts[89])))
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d7 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d7)+72))
	if bU == 0 {
		goto aQ
	}
	d8 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, aX, bT)
	a = m.M
	t = d8
aR:
	if t == 0 {
		a3 = g
		a4 = i
		a5 = ar
		goto E
	}
	ea = m.G1
	at = m.Env.PyObject_Str(m, t)
	a = m.M
	if at != 0 {
		goto aS
	}
	P = 0
	E = g
	Q = d
	R = i
	S = t
	T = ar
	goto j
R:
	a3 = g
	a4 = 0
	a5 = ar
	goto E
aQ:
	d9 = m.Env.PyObject_GetAttr(m, aX, bT)
	a = m.M
	t = d9
	goto aR
aS:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[90])))
	ec = *(*int32)(unsafe.Add(a, uint32(at)+4))
	ed = m.G20
	if ec == ed {
		u = at
		goto S
	}
	bV = Fn4995(m, at, eb)
	a = m.M
	if bV != 0 {
		u = bV
		goto S
	}
	P = 0
	E = g
	Q = d
	R = i
	S = t
	T = ar
	goto j
S:
	bW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
T:
	aY = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ee
	ef = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ef
	eg = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eg
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	eh = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(u)+8))
	aZ = 25
	a0 = 31
	a1 = 2
	a2 = 7
	b0 = *(*int32)(unsafe.Add(a, uint32(u)+16))
	Z = Fn4996(m, b+96, 6, eh+ei+ej+44, bZ<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bZ)>>(uint(a1)%32))&a2|(bY<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(bY)>>(uint(a1)%32))&a2)|(b0<<(uint(aZ)%32)>>(uint(a0)%32)+int32(uint32(b0)>>(uint(a1)%32))&a2))
	a = m.M
	if Z == 0 {
		P = u
		E = g
		Q = d
		R = i
		S = 0
		T = 357
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto U
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
U:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto V
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b4
	if b4 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
V:
	b5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b5 {
		goto W
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b6
	if b6 != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	ek = m.G10
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	aa = Fn4845(m, el, b+92, -2147483647)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
X:
	au = 356
	if aa == 0 {
		k = c
		l = au
		goto a
	}
	b9 = 0
	Fn4891(m, aa, b9, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ca {
		k = c
		l = au
		goto a
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cb
	if cb != 0 {
		k = c
		l = au
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	k = c
	l = au
	goto a
aF:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ch {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ch + 1
aT:
	ci = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ci {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ci + 1
aU:
	a6 = 2
	a7 = b + 96
	cj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cj {
		v = ah
		F = ag
		av = a7
		aw = a6
		goto r
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ck
	if ck != 0 {
		v = ah
		F = ag
		av = a7
		aw = a6
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = ah
	F = ag
	av = a7
	aw = a6
	goto r
aG:
	cs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cs {
		goto Y
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	e = cl
	goto J
aC:
	er = m.Env.PyObject_GetAttr(m, O, cu)
	a = m.M
	f = er
	goto aD
aE:
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cw {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = cw + 1
aV:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ax
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	j = m.Env.PyObject_VectorcallMethod(m, et, b+96, int32(-2147483647), ax)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cx {
		goto Z
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cy
	if cy != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Z:
	V = 359
	if j == 0 {
		w = e
		r = f
		x = 0
		y = ax
		z = V
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ev = m.G31
	if eu != ev {
		goto aW
	}
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if cz <= 1073741823 {
		goto aX
	}
	h = j
t:
	ex = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(ex)+64))
	if cD == 0 {
		goto aY
	}
	ey = m.G1
	ez = m.Env.Py_EnterRecursiveCall(m, ey+12646)
	a = m.M
	if ez != 0 {
		w = e
		r = f
		x = h
		y = ax
		z = V
		goto b
	}
	a9 = 0
	cE = m.T0[cD].(func(*base.Module, int32, int32, int32) int32)(m, f, h, a9)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if cE != 0 {
		az = cE
		goto aa
	}
	eA = m.Env.PyErr_Occurred(m)
	a = m.M
	if eA != 0 {
		w = e
		r = f
		x = h
		y = a9
		z = V
		goto b
	}
	eB = m.G1
	eC = m.G14
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	m.Env.PyErr_SetString(m, eD, eB+45831)
	a = m.M
	w = e
	r = f
	x = h
	y = a9
	z = V
	goto b
ab:
	if 1073741823 < a8 {
		h = ay
		goto t
	}
	cC = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cC
	if cC != 0 {
		h = ay
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = ay
	goto t
aW:
	cB = m.Env.PySequence_Tuple(m, j)
	a = m.M
	if cB != 0 {
		goto aZ
	}
	w = e
	r = f
	x = 0
	y = j
	z = V
	goto b
aX:
	cA = cz + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = cA
	ay = j
	a8 = cA
	goto ab
aZ:
	ew = *(*int32)(unsafe.Add(a, uint32(j)))
	ay = cB
	a8 = ew
	goto ab
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cG {
		goto ac
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cH
	if cH != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
ac:
	cI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < cI {
		H = e
		I = az
		J = d
		goto k
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cJ
	if cJ != 0 {
		H = e
		I = az
		J = d
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	H = e
	I = az
	J = d
	goto k
aY:
	ba = 0
	cF = m.Env.PyObject_Call(m, f, h, ba)
	a = m.M
	if cF == ba {
		w = e
		r = f
		x = h
		y = ba
		z = V
		goto b
	}
	az = cF
	goto aa
aB:
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(aB))) = cO
	cP = 0
	if cO != 0 {
		A = aA
		n = cP
		B = d
		o = aC
		G = aD
		goto c
	}
	cQ = aA
	cR = cP
	cS = d
	cT = aB
	cU = aC
	cV = aD
	goto aA
}
func Fn5044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cx, b, aA, cy, I, aB, ag, aC, ah, aD, cz, cA, ai, aE, aj, aF int32
	var J, cB, cC, cD, cE, cF, aG, ak, al, aH, cG, aI, aJ, am, q, r int32
	var cH, cI, cJ, cK, aK, o, e, an, aL, h, cL, ao, cM, y, aM, aN int32
	var cN, cO, cP, aO, n, aP, K, aQ, aR, L, aS, cQ, cR, cS, aT, cT int32
	var i, cU, cV, N, O, aU, aV, aW, aX, aY, aZ, z, s, a0, a1, a2 int32
	var a3, a4, a5, ap, cW, a6, P, a7, cX, cY, cZ, a8, c0, a9, ba, c1 int32
	var aq, c2, A, bb, bc, c3, c4, c5, bd, j, c6, c7, ar, as, be, bf int32
	var bg, bh, bi, bj, B, t, C, bk, bl, bm, bn, p, c8, c9, da, Q int32
	var R, bo, bp, bq, br, bs, bt, u, D, bu, bv, bw, bx, by, bz, bA int32
	var bB, db, dc, dd, bC, S, bD, de, df, dg, bE, dh, f, di, dj, bF int32
	var at, bG, dk, dl, dm, v, bH, dn, do, dp, dq, dr, ds, dt, bI, bJ int32
	var au, av, bK, bL, bM, du, dv, dw, dx, T, bN, U, bO, dy, dz, dA int32
	var bP, dB, k, dC, dD, bQ, aw, dE, dF, bR, dG, dH, dI, V, ax, bS int32
	var bT, bU, bV, bW, E, ay, bX, W, bY, bZ, b0, b1, b2, b3, dJ, dK int32
	var X, az, b4, b5, b6, b7, b8, F, w, b9, Y, ca, cb, cc, cd, ce int32
	var cf, cg, c, d, Z, ch, ci, x, l, aa, cj, ck, cl, cm, cn, g int32
	var ab, co, cp, ac, cq, cr, G, ad, dL, dM, dN, ae, cs, ct, af, cu int32
	var cv, cw, H int32
	var dO int64
	_, _, _, _, _, _, _ = cD, cS, cZ, dg, dp, dA, dN
	cx = m.G0
	b = cx - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	aA = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = cy
	dO = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = dO
	if l3 == 0 {
		goto s
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto s
	}
	aB = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto t
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J + 61456
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = J + 24961
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, J+94797, b+80)
	a = m.M
f:
	af = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if af == 0 {
		goto i
	}
	cu = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cu {
		goto i
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cv
	if cv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
i:
	cw = m.G1
	Fn4859(m, cw+61417, 697, cw+1878)
	a = m.M
	H = 0
g:
	m.G0 = b + 176
	return H
e:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ae == 0 {
		goto f
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cs {
		goto f
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ct
	if ct != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+128))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ad + 61456
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ad + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad + 24961
	dL = m.G10
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = m.Env.PyErr_Format(m, dM, ad+94797, b+112)
	a = m.M
	goto e
T:
	G = q + 2
	goto c
U:
	G = q + 3
	goto c
h:
	o = *(*int32)(unsafe.Add(a, uint32(b)+148))
	e = *(*int32)(unsafe.Add(a, uint32(b)+144))
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = an
	aL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[85])))
	ao = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[97])))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ao, cM)
	a = m.M
	if y == an {
		goto V
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		n = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
	n = y
u:
	aP = m.Env.PyObject_IsInstance(m, o, n)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(n)))
	if aP == -1 {
		goto W
	}
	if 1073741823 < K {
		goto v
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if aP == 0 {
		goto X
	}
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aR
	L = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if L != 0 {
		goto Y
	}
	aS = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS + 32681
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, aS+55760, b+64)
	a = m.M
	c = 699
	d = aR
a:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if Z == 0 {
		x = c
		l = d
		goto d
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		x = c
		l = d
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		x = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	x = c
	l = d
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aa == 0 {
		goto j
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cj {
		goto j
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ck
	if ck != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cl {
		goto k
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cm
	if cm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	cn = m.G1
	Fn4859(m, cn+61417, x, cn+1878)
	a = m.M
	g = 0
b:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ab == 0 {
		goto l
	}
	co = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < co {
		goto l
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cp
	if cp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
l:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ac == 0 {
		H = g
		goto g
	}
	cq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cq {
		H = g
		goto g
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cr
	if cr != 0 {
		H = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	H = g
	goto g
w:
	aG = (2 - l2) & 3
	if aG == 0 {
		am = l2
		goto Z
	}
	ak = l2
	al = b + 144 + l2<<2
	aH = aG
aa:
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if cG == 0 {
		G = ak
		goto c
	}
	aI = ak + 1
	aJ = aH + -1
	if aJ != 0 {
		ak = aI
		al = al + 4
		aH = aJ
		goto aa
	}
	am = aI
Z:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = am
	r = b + 144 + am<<2
ab:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	if cH == 0 {
		G = q
		goto c
	}
	cI = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cI != 0 {
		goto ac
	}
	G = q + 1
	goto c
Q:
	cE = m.G1
	cF = Fn4959(m, l3, aB, b+152, b+144, l2, I, cE+61456)
	a = m.M
	if cF < 0 {
		goto e
	}
	goto w
s:
	if l2 != 2 {
		goto S
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = aj
	goto h
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ah
	cz = m.G1
	cA = Fn4959(m, l3, aB, b+152, b+144, l2, I, cz+61456)
	a = m.M
	if cA < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
R:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ag
	goto t
ac:
	cJ = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cJ == 0 {
		goto T
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cK == 0 {
		goto U
	}
	aK = q + 4
	if aK != 2 {
		q = aK
		r = r + 16
		goto ab
	}
	goto h
x:
	c = 698
	d = 0
	goto a
V:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ah
	}
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aN, cO)
	a = m.M
	if cP == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aO = Fn4855(m, ao)
	a = m.M
	if aO == 0 {
		goto x
	}
	n = aO
	goto u
m:
	c = 701
	d = 0
	goto a
n:
	dJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dK = m.G21
	if dJ == dK {
		goto ai
	}
	b8 = b + 156
	F = f
	w = 0
	b9 = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	Y = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = Y
	ca = Fn4845(m, F, b8, b9)
	a = m.M
	if w == 0 {
		goto o
	}
	cb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cb {
		goto o
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cc
	if cc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	cd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cd {
		goto y
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = ce
	if ce != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	cf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cf {
		goto z
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cg
	if cg != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if ca != 0 {
		g = ca
		goto b
	}
	c = 703
	d = 0
	goto a
A:
	if bL == 0 {
		goto ak
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	du = m.G66
	if bM == du {
		goto B
	}
	dv = m.G66
	dw = m.Env.PyType_IsSubtype(m, bM, dv)
	a = m.M
	if dw != 0 {
		goto B
	}
ak:
	dx = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[98])))
	bN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bN {
		g = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bN + 1
	g = T
	goto b
W:
	au = 698
	av = 0
	if 1073741823 < K {
		c = au
		d = av
		goto a
	}
	bK = K + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		c = au
		d = av
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = au
	d = av
	goto a
X:
	ap = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+87)))
	if cW&1 == 0 {
		goto al
	}
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a6
	P = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if P != 0 {
		goto am
	}
	a7 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a7 + 32681
	cX = m.G16
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = m.Env.PyErr_Format(m, cY, a7+55760, b+48)
	a = m.M
	c = 701
	d = a6
	goto a
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		i = L
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aT + 1
	cT = *(*int32)(unsafe.Add(a, uint32(h)+16))
	i = cT
an:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G21
	if cU == cV {
		goto ao
	}
	aY = -2147483646
	aZ = b + 156
	z = i
	s = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = s
	a0 = Fn4845(m, z, aZ, aY)
	a = m.M
	if s == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto C
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if a0 != 0 {
		g = a0
		goto b
	}
	c = 699
	d = a3
	goto a
ao:
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = N
	O = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aU {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aU + 1
aq:
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aV + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = O
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	aY = 3
	aZ = b + 152
	z = O
	s = N
	goto ap
al:
	db = m.G33
	if ap == db {
		goto as
	}
	dc = m.G33
	dd = m.Env.PyType_IsSubtype(m, ap, dc)
	a = m.M
	if dd == 0 {
		goto at
	}
as:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bC
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 0 {
		goto au
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + 32663
	de = m.G16
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, bD+55760, b)
	a = m.M
	c = 703
	d = bC
	goto a
am:
	a8 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a8 {
		a9 = P
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a8 + 1
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	a9 = c0
av:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a9
	ba = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[85])))
	aq = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[97])))
	c2 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c1, aq, c2)
	a = m.M
	if A == 0 {
		goto aw
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		j = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bb + 1
	j = A
E:
	c6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c7 = m.G21
	if c6 == c7 {
		goto ax
	}
	bi = -2147483647
	bj = b + 156
	B = j
	t = 0
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = t
	C = Fn4845(m, B, bj, bi)
	a = m.M
	if t == 0 {
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto q
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	if C == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+172))
	c8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	c9 = m.G21
	if c8 == c9 {
		goto az
	}
	da = *(*int32)(unsafe.Add(a, uint32(b)+168))
	bs = -2147483646
	bt = b + 156
	u = da
	D = p
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = u
	bu = Fn4845(m, D, bt, bs)
	a = m.M
	if u == 0 {
		goto r
	}
	bv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bv {
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bw
	if bw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bB
	if bu != 0 {
		g = bu
		goto b
	}
	x = 701
	l = bB
	goto d
aw:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aB
	}
	c3 = m.G15
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bc, c4)
	a = m.M
	if c5 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bd = Fn4855(m, aq)
	a = m.M
	if bd == 0 {
		goto m
	}
	j = bd
	goto E
ax:
	ar = *(*int32)(unsafe.Add(a, uint32(j)+8))
	as = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < be {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = be + 1
aC:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aD:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto I
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bi = 2
	bj = b + 152
	B = ar
	t = as
	goto ay
az:
	Q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(p)+8))
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bo + 1
aE:
	bp = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bp {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bp + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = R
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	bs = 3
	bt = b + 152
	u = Q
	D = R
	goto aA
at:
	v = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if v != 0 {
		goto aG
	}
	bH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bH + 5531
	dn = m.G16
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bH+55760, b+16)
	a = m.M
	c = 704
	d = 0
	goto a
au:
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		f = S
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
	dh = *(*int32)(unsafe.Add(a, uint32(h)+8))
	f = dh
aH:
	di = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dj = m.G33
	if di != dj {
		goto aI
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bF {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bF + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = e
	goto n
aI:
	at = Fn5045(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = at
	bG = 703
	if at == 0 {
		c = bG
		d = f
		goto a
	}
	dk = *(*int32)(unsafe.Add(a, uint32(at)+4))
	dl = m.G33
	if dk == dl {
		goto n
	}
	dm = Fn5046(m, b+168)
	a = m.M
	if 0 <= dm {
		goto n
	}
	c = bG
	d = f
	goto a
aG:
	dq = m.G12
	if v == dq {
		goto K
	}
	dr = m.G11
	if v == dr {
		goto K
	}
	ds = m.G5
	if v != ds {
		goto aK
	}
K:
	dt = m.G12
	bL = base.B2i32(v == dt)
	goto A
aK:
	bI = 0
	bJ = m.Env.PyObject_IsTrue(m, v)
	a = m.M
	if bI <= bJ {
		bL = bJ
		goto A
	}
	c = 704
	d = bI
	goto a
B:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if U == 0 {
		bO = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = bO + 32663
		dy = m.G16
		dz = *(*int32)(unsafe.Add(a, uint32(dy)))
		dA = m.Env.PyErr_Format(m, dz, bO+55760, b+32)
		a = m.M
		c = 705
		d = 0
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bP {
		k = U
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bP + 1
	dB = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = dB
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = k
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dD = m.G33
	if dC != dD {
		goto aM
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = e
L:
	dH = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dI = m.G21
	if dH == dI {
		goto aO
	}
	bW = b + 156
	E = k
	ay = 0
	bX = -2147483646
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = o
	W = *(*int32)(unsafe.Add(a, uint32(b)+172))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = W
	bY = Fn4845(m, E, bW, bX)
	a = m.M
	Fn4830(m, ay)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bZ {
		goto M
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b0
	if b0 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
M:
	b1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < b2 {
		goto N
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = b3
	if b3 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
N:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	if bY != 0 {
		g = bY
		goto b
	}
	c = 705
	d = b1
	goto a
aM:
	aw = Fn5045(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aw
	if aw == 0 {
		x = 705
		l = 0
		goto d
	}
	dE = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	dF = m.G33
	if dE == dF {
		goto L
	}
	bR = 0
	dG = Fn5046(m, b+172)
	a = m.M
	if bR <= dG {
		goto L
	}
	c = 705
	d = bR
	goto a
aO:
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bS {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bS + 1
aQ:
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bT + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = V
	bU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bU {
		goto O
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bV
	if bV != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
O:
	bW = b + 152
	E = V
	ay = ax
	bX = 3
	goto aP
ai:
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = X
	az = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b4 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b4 + 1
aS:
	b5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < b5 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = b5 + 1
aT:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto P
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	b8 = b + 152
	F = az
	w = X
	b9 = 3
	goto aj
}
func Fn5661(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var dM, c, b, dN, dO, bd, dP, dQ, dR, be, dS, aH, dT, W, bf, bg int32
	var dU, dV, dW, bh, e, aj, ak, al, X, dX, dY, dZ, d0, bi, bj, bk int32
	var bl, am, bm, d1, d2, d3, d4, bn, bo, d5, aI, d6, Y, bp, bq, d7 int32
	var d8, d9, br, i, ea, eb, aJ, aK, bs, bt, bu, bv, Z, K, bw, bx int32
	var ec, ed, by, bz, bA, bB, bC, aL, bD, ee, aM, an, bE, bF, bG, ef int32
	var aN, eg, aa, bH, bI, eh, ei, ej, bJ, j, ek, el, aO, aP, bK, bL int32
	var bM, bN, L, w, bO, bP, em, en, eo, ep, eq, x, bQ, f, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, er, es, b1, b2, b3, b4, b5, ao int32
	var et, b6, eu, aQ, ap, aq, ar, b7, y, k, u, z, ab, N, as, v int32
	var at, au, O, ev, ew, b8, ex, aR, b9, aS, ca, cb, aT, aU, cc, cd int32
	var ey, ez, eA, ce, P, Q, R, S, cf, cg, ch, ci, aV, aW, cj, ck int32
	var cl, av, cm, cn, co, eB, aX, eC, ac, cp, cq, eD, eE, eF, cr, l int32
	var eG, eH, aY, aZ, cs, ct, cu, cv, cw, ad, T, cx, cy, cz, cA, cB int32
	var cC, aw, cD, cE, cF, cG, cH, n, eI, eJ, a0, a1, cI, cJ, cK, cL int32
	var cM, ae, U, cN, eK, A, cO, cP, cQ, cR, cS, eL, eM, cT, cU, ax int32
	var eN, cV, a2, af, d, B, C, eO, eP, cW, eQ, a3, cX, a4, cY, cZ int32
	var a5, a6, c0, c1, eR, eS, eT, c2, c3, c4, c5, c6, a7, c7, ay, c8 int32
	var c9, ag, eU, eV, eW, eX, da, db, dc, dd, eY, a8, eZ, ah, de, df int32
	var e0, e1, e2, dg, o, e3, e4, a9, ba, dh, di, dj, dk, dl, dm, ai int32
	var V, e5, g, dn, do, dp, dq, dr, e6, e7, e8, e9, ds, dt, du, dv int32
	var dw, dx, D, E, F, dy, p, q, r, s, t, az, aA, aB, aC, aD int32
	var dz, dA, G, H, I, J, dB, dC, dD, dE, dF, dG, bb, dH, fa, dI int32
	var aE, dJ, dK, h, bc, fb, dL, aF, aG int32
	var fc, fd int64
	dM = m.G0
	c = dM - 32
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch dN {
	case 0:
		goto aj
	case 1:
		goto ak
	case 2:
		goto al
	default:
		aG = 0
	}
j:
	m.G0 = c + 32
	return aG
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5488(m, l0)
	a = m.M
	aG = aF
	goto j
a:
	bc = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if fb == bc {
		aF = bc
		goto e
	}
	dL = m.G1
	Fn5644(m)
	a = m.M
	Fn5477(m, dL+33898, h, dL+3391)
	a = m.M
	aF = bc
	goto e
z:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < dH {
		dI = bb
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(bb))) = dH + 1
	fa = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dI = fa
am:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a7
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	dJ = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < dJ {
		goto k
	}
	dK = dJ + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = dK
	if dK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aG = dI
	goto j
f:
	if G == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dB {
		goto l
	}
	dC = dB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = dC
	if dC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	dD = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < dD {
		goto m
	}
	dE = dD + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = dE
	if dE != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if I == 0 {
		h = H
		goto a
	}
	dF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < dF {
		h = H
		goto a
	}
	dG = dF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dG
	if dG != 0 {
		h = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	goto a
A:
	dz = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < dz {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	dA = dz + -1
	*(*int32)(unsafe.Add(a, uint32(aC))) = dA
	if dA != 0 {
		G = az
		H = aA
		I = aB
		J = aD
		goto f
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	G = az
	H = aA
	I = aB
	J = aD
	goto f
b:
	if s == 0 {
		G = p
		H = q
		I = r
		J = t
		goto f
	}
	az = p
	aA = q
	aB = r
	aC = s
	aD = t
	goto A
c:
	dy = 0
	p = dy
	q = D
	r = E
	s = F
	t = dy
	goto b
d:
	C = af
an:
	if B != 0 {
		goto ao
	}
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	eP = m.G30
	cW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if eO != eP {
		goto ap
	}
	if cW <= C {
		goto g
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(eQ+C<<2)))
	cX = *(*int32)(unsafe.Add(a, uint32(a3)))
	if cX < 1073741824 {
		cZ = cX
		a5 = a3
		goto B
	}
	a6 = a3
C:
	a7 = C + 1
	c7 = a6
aq:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	if ay == 0 {
		goto n
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < c8 {
		goto n
	}
	c9 = c8 + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = c9
	if c9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eU = m.G12
	if ag == eU {
		goto D
	}
	eV = m.G11
	if ag == eV {
		goto D
	}
	eW = m.G5
	if ag != eW {
		goto ar
	}
D:
	eX = m.G12
	dc = base.B2i32(ag == eX)
as:
	if dc != 0 {
		goto z
	}
	dd = m.G1
	eY = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[99])))
	a8 = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[100])))
	eZ = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	ah = m.Env.X_PyDict_GetItem_KnownHash(m, eY, a8, eZ)
	a = m.M
	if ah == 0 {
		goto at
	}
	de = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < de {
		o = ah
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = de + 1
	o = ah
E:
	e3 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	e4 = m.G21
	if e3 == e4 {
		goto au
	}
	dl = -2147483647
	dm = c + 4
	ai = o
	V = 0
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e5
	g = Fn5470(m, ai, dm, dl)
	a = m.M
	if V == 0 {
		goto o
	}
	dn = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < dn {
		goto o
	}
	do = dn + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = do
	if do != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
o:
	dp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < dp {
		goto F
	}
	dq = dp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dq
	if dq != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
F:
	dr = 206
	if g != 0 {
		goto aw
	}
	D = dr
	E = 0
	F = d
	goto c
p:
	eI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	eJ = m.G21
	if eI == eJ {
		goto ax
	}
	cM = c | 4
	ae = n
	U = 0
	cN = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	fd = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eK
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = base.I64_rotl(fd, int64(32))
	A = Fn5470(m, ae, cM, cN)
	a = m.M
	if U == 0 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cO {
		goto q
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cP
	if cP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cQ {
		goto G
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cR
	if cR != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
G:
	if A != 0 {
		goto az
	}
	h = 204
	goto a
H:
	D = 208
	E = aj
	F = e
	goto c
I:
	D = 209
	E = aj
	F = e
	goto c
J:
	p = 0
	q = 211
	r = cF
	s = cG
	t = cH
	goto b
K:
	av = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ci
	if av == 0 {
		goto r
	}
	cm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cm {
		goto r
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cn
	if cn != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
r:
	co = m.G1
	eB = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[99])))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
	eC = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	ac = m.Env.X_PyDict_GetItem_KnownHash(m, eB, aX, eC)
	a = m.M
	if ac == 0 {
		goto aA
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		l = ac
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = cp + 1
	l = ac
L:
	eG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	eH = m.G21
	if eG == eH {
		goto aB
	}
	cw = c + 4
	ad = l
	T = 0
	cx = -2147483646
aC:
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	fc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = fc
	cy = Fn5470(m, ad, cw, cx)
	a = m.M
	if T == 0 {
		goto s
	}
	cz = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cz {
		goto s
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cA
	if cA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
s:
	cB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cB {
		goto M
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cC
	if cC != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
M:
	if cy == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cj
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ch
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cl
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ck
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aw == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto u
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aG = cy
	goto j
h:
	cf = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cf {
		af = P
		d = R
		B = S
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cg
	if cg != 0 {
		af = P
		d = R
		B = S
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	af = P
	d = R
	B = S
	goto d
aD:
	cc = m.T0[N].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if cc != 0 {
		ch = y
		ci = cc
		aV = k
		aW = u
		cj = z
		ck = ab
		cl = N
		goto K
	}
	cd = m.Env.PyErr_Occurred(m)
	a = m.M
	if cd == 0 {
		P = y
		Q = k
		R = u
		S = z
		goto h
	}
	ey = m.G25
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	eA = Fn5501(m, cd, ez)
	a = m.M
	if eA != 0 {
		goto aE
	}
	ce = 0
	p = ce
	q = 209
	r = k
	s = u
	t = ce
	goto b
N:
	ev = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ew = m.G30
	b8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ev != ew {
		goto aF
	}
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	ex = *(*int32)(unsafe.Add(a, uint32(v)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ex+O<<2)))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b9 < 1073741824 {
		cb = b9
		aT = aR
		goto O
	}
	aU = aR
P:
	ch = as
	ci = aU
	aV = v
	aW = at
	cj = au
	ck = O + 1
	cl = 0
	goto K
i:
	if N != 0 {
		goto aD
	}
	as = y
	v = k
	at = u
	au = z
	O = ab
	goto N
Q:
	if bn == 0 {
		goto aG
	}
	bo = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[99])))
	aI = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[101])))
	d6 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	Y = m.Env.X_PyDict_GetItem_KnownHash(m, d5, aI, d6)
	a = m.M
	if Y == 0 {
		goto aH
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bp {
		i = Y
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bp + 1
	i = Y
R:
	ea = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eb = m.G21
	if ea == eb {
		goto aI
	}
	Z = i
	K = 0
	bw = c + 4
	bx = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	ec = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ec
	ed = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ed
	by = Fn5470(m, Z, bw, bx)
	a = m.M
	if K == 0 {
		goto v
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bz {
		goto v
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bA
	if bA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
v:
	bB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bB {
		goto S
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bC
	if bC != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	if by != 0 {
		aM = by
		goto w
	}
	D = 208
	E = 0
	F = e
	goto c
al:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+40))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = am
	bm = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	if l2 == am {
		cF = bm
		cG = bl
		cH = am
		goto J
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	y = d4
	k = bm
	u = bl
	z = d3
	ab = d2
	N = d1
	goto i
ak:
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aj
	if l2 != 0 {
		goto aK
	}
	D = 207
	E = aj
	F = e
	goto c
aj:
	dO = m.G5
	if l2 == dO {
		goto aL
	}
	bd = 203
	if l2 == 0 {
		h = bd
		goto a
	}
	dP = m.G1
	dQ = m.G10
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	m.Env.PyErr_SetString(m, dR, dP+32934)
	a = m.M
	h = bd
	goto a
aL:
	be = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[99])))
	aH = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[102])))
	dT = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	W = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aH, dT)
	a = m.M
	if W == 0 {
		goto aM
	}
	bf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bf {
		n = W
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bf + 1
	n = W
	goto p
aM:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto T
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bg, dV)
	a = m.M
	if dW != 0 {
		goto aN
	}
	h = 204
	goto a
T:
	bh = Fn5484(m, aH)
	a = m.M
	if bh != 0 {
		n = bh
		goto p
	}
	h = 204
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aK:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+48))
	al = *(*int32)(unsafe.Add(a, uint32(b)+44))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dX = m.G12
	if X == dX {
		goto U
	}
	dY = m.G11
	if X == dY {
		goto U
	}
	dZ = m.G5
	if X != dZ {
		goto aO
	}
U:
	d0 = m.G12
	bn = base.B2i32(X == d0)
	goto Q
aO:
	bi = 0
	bj = m.Env.PyObject_IsTrue(m, X)
	a = m.M
	if bi <= bj {
		bn = bj
		goto Q
	}
	bk = 0
	p = bk
	q = 208
	r = bk
	s = e
	t = bi
	goto b
w:
	an = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aM
	if an == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
x:
	bG = m.G1
	ef = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[99])))
	aN = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[103])))
	eg = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	aa = m.Env.X_PyDict_GetItem_KnownHash(m, ef, aN, eg)
	a = m.M
	if aa == 0 {
		goto aP
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bH {
		j = aa
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bH + 1
	j = aa
V:
	ek = *(*int32)(unsafe.Add(a, uint32(j)+4))
	el = m.G21
	if ek == el {
		goto aQ
	}
	L = j
	w = 0
	bO = c | 4
	bP = -2147483645
aR:
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	em = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = em
	en = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = en
	eo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eo
	eq = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[104])))
	if x != 0 {
		goto aS
	}
	bY = L
	bZ = w
aT:
	p = 0
	q = 209
	r = bY
	s = e
	t = bZ
	goto b
aG:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bD = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < bD {
		aM = aL
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = bD + 1
	ee = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aM = ee
	goto w
aH:
	bq = m.Env.PyErr_Occurred(m)
	a = m.M
	if bq == 0 {
		goto aU
	}
	d7 = m.G15
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = m.Env.PyErr_GivenExceptionMatches(m, bq, d8)
	a = m.M
	if d9 == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	br = Fn5484(m, aI)
	a = m.M
	if br == 0 {
		goto H
	}
	i = br
	goto R
aI:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bs = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < bs {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = bs + 1
aV:
	bt = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bt {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bt + 1
aW:
	bu = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bu {
		goto W
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bv
	if bv != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
W:
	Z = aJ
	K = aK
	bw = c
	bx = 3
	goto aJ
aP:
	bI = m.Env.PyErr_Occurred(m)
	a = m.M
	if bI == 0 {
		goto aX
	}
	eh = m.G15
	ei = *(*int32)(unsafe.Add(a, uint32(eh)))
	ej = m.Env.PyErr_GivenExceptionMatches(m, bI, ei)
	a = m.M
	if ej == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bJ = Fn5484(m, aN)
	a = m.M
	if bJ == 0 {
		goto I
	}
	j = bJ
	goto V
aQ:
	aO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bK {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bK + 1
aY:
	bL = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < bL {
		goto aZ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = bL + 1
aZ:
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto X
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bN
	if bN != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
X:
	L = aO
	w = aP
	bO = c
	bP = 4
	goto aR
a0:
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	er = m.G30
	if b0 == er {
		goto a1
	}
	es = m.G31
	if b0 != es {
		goto a2
	}
a1:
	b1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if b1 <= 1073741823 {
		goto a3
	}
	as = al
	v = f
	at = e
	au = ak
	O = 0
	goto N
aS:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bQ {
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ + 1
a4:
	f = m.Env.PyObject_Vectorcall(m, L, bO, bP, x)
	a = m.M
	if w == 0 {
		goto y
	}
	bR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bR {
		goto y
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bS
	if bS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
y:
	bT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bT {
		goto Y
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bU
	if bU != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
Y:
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto Z
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Z:
	if f != 0 {
		goto a0
	}
	bX = 0
	bY = bX
	bZ = bX
	goto aT
aa:
	if 1073741823 < aQ {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	b7 = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		y = al
		k = ap
		u = e
		z = ak
		ab = aq
		N = ar
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = al
	k = ap
	u = e
	z = ak
	ab = aq
	N = ar
	goto i
a2:
	b4 = 0
	b5 = 209
	ao = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if ao != 0 {
		goto a5
	}
	p = f
	q = b5
	r = 0
	s = e
	t = b4
	goto b
a3:
	b2 = b1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = b2
	b3 = 0
	aQ = b2
	ap = f
	aq = b3
	ar = b3
	goto aa
a5:
	et = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(et)+112))
	if b6 == 0 {
		p = f
		q = b5
		r = ao
		s = e
		t = b4
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(f)))
	aQ = eu
	ap = ao
	aq = -1
	ar = b6
	goto aa
O:
	*(*int32)(unsafe.Add(a, uint32(aT))) = cb + 1
	aU = aT
	goto P
aF:
	if b8 <= O {
		P = as
		Q = v
		R = at
		S = au
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(v+O<<2+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < ca {
		aU = aS
		goto P
	}
	cb = ca
	aT = aS
	goto O
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	P = y
	Q = k
	R = u
	S = z
	goto h
t:
	cF = aV
	cG = aW
	cH = 0
	goto J
aA:
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		goto a6
	}
	eD = m.G15
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	eF = m.Env.PyErr_GivenExceptionMatches(m, cq, eE)
	a = m.M
	if eF == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cr = Fn5484(m, aX)
	a = m.M
	if cr == 0 {
		goto t
	}
	l = cr
	goto L
aB:
	aY = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < cs {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(aZ))) = cs + 1
a7:
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < ct {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = ct + 1
a8:
	cu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cu {
		goto ab
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cv
	if cv != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
ab:
	cw = c
	ad = aY
	T = aZ
	cx = 3
	goto aC
ax:
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < cI {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(a1))) = cI + 1
a9:
	cJ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < cJ {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(a0))) = cJ + 1
ba:
	cK = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cK {
		goto ac
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cL
	if cL != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
ac:
	cM = c
	ae = a0
	U = a1
	cN = 4
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	cS = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eL = m.G30
	if cS == eL {
		goto bb
	}
	eM = m.G31
	if cS != eM {
		goto bc
	}
bb:
	cT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cT {
		cU = 0
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = cT + 1
	cU = 0
bd:
	af = 0
	d = A
	B = cU
	goto d
bc:
	ax = m.Env.PyObject_GetIter(m, A)
	a = m.M
	if ax == 0 {
		h = 205
		goto a
	}
	eN = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(eN)+112))
	if cV != 0 {
		af = -1
		d = ax
		B = cV
		goto d
	}
	a2 = 0
	az = a2
	aA = 205
	aB = a2
	aC = ax
	aD = a2
	goto A
ad:
	D = 206
	E = dx
	F = d
	goto c
be:
	dx = 0
	goto ad
g:
	c2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < c2 {
		goto ae
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = c3
	if c3 != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
ae:
	c4 = m.G5
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < c5 {
		aF = c4
		goto e
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = c5 + 1
	aF = c6
	goto e
ao:
	c0 = m.T0[B].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if c0 != 0 {
		a7 = C
		c7 = c0
		goto aq
	}
	c1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c1 == 0 {
		goto g
	}
	eR = m.G25
	eS = *(*int32)(unsafe.Add(a, uint32(eR)))
	eT = Fn5501(m, c1, eS)
	a = m.M
	if eT != 0 {
		goto bf
	}
	D = 205
	E = 0
	F = d
	goto c
B:
	*(*int32)(unsafe.Add(a, uint32(a5))) = cZ + 1
	a6 = a5
	goto C
ap:
	if cW <= C {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d+16+C<<2)))
	cY = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < cY {
		a6 = a4
		goto C
	}
	cZ = cY
	a5 = a4
	goto B
bf:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
ar:
	da = 0
	db = m.Env.PyObject_IsTrue(m, ag)
	a = m.M
	if db < da {
		dx = da
		goto ad
	}
	dc = db
	goto as
af:
	goto be
at:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df == 0 {
		goto bg
	}
	e0 = m.G15
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)))
	e2 = m.Env.PyErr_GivenExceptionMatches(m, df, e1)
	a = m.M
	if e2 == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
bg:
	dg = Fn5484(m, a8)
	a = m.M
	if dg == 0 {
		goto af
	}
	o = dg
	goto E
au:
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < dh {
		goto bh
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = dh + 1
bh:
	di = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < di {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = di + 1
bi:
	dj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < dj {
		goto ag
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = dk
	if dk != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ag:
	dl = 2
	dm = c
	ai = a9
	V = ba
	goto av
aw:
	e6 = m.G12
	if g == e6 {
		goto ah
	}
	e7 = m.G11
	if g == e7 {
		goto ah
	}
	e8 = m.G5
	if g != e8 {
		goto bj
	}
ah:
	e9 = m.G12
	du = base.B2i32(g == e9)
bk:
	dv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < dv {
		goto ai
	}
	dw = dv + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = dw
	if dw != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
ai:
	if du != 0 {
		C = a7
		goto an
	}
	goto z
bj:
	ds = 0
	dt = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if ds <= dt {
		du = dt
		goto bk
	}
	p = g
	q = dr
	r = ds
	s = d
	t = 0
	goto b
}
func Fn5700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, cL, b, aQ, Y, aR, ao, aS, ap, aT, aq, aU, cM, cN, ar, aV int32
	var as, aW, at, aX, Z, cO, cP, cQ, cR, cS, aY, aZ, au, av, cT, aw int32
	var ax, A, B, cU, cV, cW, cX, a0, a1, aa, d, j, ay, a2, cY, a3 int32
	var a4, x, cZ, c0, a5, a6, a7, a8, a9, c, ba, bb, c1, c2, c3, ab int32
	var az, bc, bd, k, c4, I, c5, c6, aA, c7, c8, c9, be, l, da, db int32
	var dc, dd, de, aB, bf, bg, bh, df, J, bi, bj, dg, dh, bk, di, bl int32
	var dj, dk, dl, dm, C, bm, bn, dn, bo, aC, do, bp, dp, dq, n, bq int32
	var dr, aD, ds, K, br, bs, dt, du, dv, bt, s, bu, bv, bw, bx, dw int32
	var dx, dy, ac, by, e, bz, bA, t, bB, dz, aE, dA, L, bC, bD, dB int32
	var dC, dD, bE, y, bF, bG, bH, bI, bJ, dE, bK, aF, dF, bL, dG, dH int32
	var u, dI, dJ, bM, dK, bN, dL, dM, dN, dO, v, bO, z, bP, bQ, bR int32
	var bS, ad, ae, bT, bU, bV, f, dP, N, dQ, dR, aG, dS, dT, dU, dV int32
	var bW, bX, bY, o, dW, dX, dY, dZ, d0, aH, bZ, b0, b1, b2, b3, b4 int32
	var D, b5, d1, d2, b6, b7, b8, aI, b9, ca, E, cb, d3, d4, cc, cd int32
	var ce, O, d5, d6, d7, d8, p, d9, aJ, cf, aK, P, ea, eb, ec, ed int32
	var cg, ch, ci, cj, ee, af, aL, ck, aM, aN, aO, F, Q, R, S, cl int32
	var cm, T, U, V, cn, co, cp, cq, cr, G, H, cs, g, h, i, ct int32
	var q, r, w, cu, cv, cw, cx, ag, cy, cz, ah, cA, cB, ai, cC, cD int32
	var W, aj, ef, eg, eh, ak, cE, cF, al, cG, cH, am, cI, cJ, cK, X int32
	var ei, ej, an int64
	_, _, _, _ = cQ, cZ, dy, eh
	aP = 0
	cL = m.G0
	b = cL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aQ = m.G1
	ei = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ei
	ej = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ej
	if l3 == aP {
		goto y
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto e
	}
	if Y == 0 {
		goto y
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto ag
	case 1:
		goto z
	case 2:
		goto A
	case 3:
		goto ah
	default:
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 32469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 24961
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, Z+94797, b)
	a = m.M
f:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al == 0 {
		goto n
	}
	cG = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cG {
		goto n
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cH
	if cH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
n:
	am = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if am == 0 {
		goto o
	}
	cI = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cI {
		goto o
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cJ
	if cJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
o:
	cK = m.G1
	Fn5477(m, cK+32451, 463, cK+3391)
	a = m.M
	X = 0
g:
	m.G0 = b + 96
	return X
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak == 0 {
		goto f
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cE {
		goto f
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cF
	if cF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 32469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 24961
	ef = m.G10
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	eh = m.Env.PyErr_Format(m, eg, aj+94797, b+32)
	a = m.M
	goto e
aj:
	W = B + 2
	goto c
ak:
	W = B + 3
	goto c
al:
	W = l2 + av
	goto c
h:
	a1 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[107])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[108])))
	if a2 < 1 {
		goto B
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cY != 32 {
		goto B
	}
	a3 = m.G1
	a4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[108]))) = a4
	x = *(*int32)(unsafe.Add(a, uint32(a3+858884+a4<<2)+1844))
	an = 0
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = an
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = an
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = an
	*(*int64)(unsafe.Add(a, uint32(x))) = an
	cZ = m.Env.PyObject_Init(m, x, aa)
	a = m.M
	m.Env.PyObject_GC_Track(m, x)
	a = m.M
	c = x
am:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ay
	ba = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = ba + 1
an:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ao:
	c1 = m.G5
	c2 = m.G11
	c3 = m.G12
	ab = base.B2i32(d == c3)
	az = ab | (base.B2i32(d == c2) | base.B2i32(d == c1))
p:
	if az != 0 {
		bd = ab
		goto C
	}
	bc = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bc {
		bd = bc
		goto C
	}
	g = 468
	h = j
	i = c
a:
	ct = m.G1
	Fn5477(m, ct+32451, g, ct+3391)
	a = m.M
	q = 0
	r = h
	w = i
d:
	if r == 0 {
		goto q
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cu {
		goto q
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cv
	if cv != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cw {
		goto D
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cx
	if cx != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ag == 0 {
		goto r
	}
	cy = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cy {
		goto r
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cz
	if cz != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
r:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto s
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto s
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai == 0 {
		X = q
		goto g
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cC {
		X = q
		goto g
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cD
	if cD != 0 {
		X = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	X = q
	goto g
E:
	aY = 3
	aZ = l2 & aY
	if aZ == aY {
		ax = l2
		goto ap
	}
	au = b + 80 + l2<<2
	av = 0
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(au)))
	if cT == 0 {
		goto al
	}
	aw = av + 1
	if aZ^aw != 3 {
		au = au + 4
		av = aw
		goto aq
	}
	ax = l2 + aw
ap:
	if uint32(l2) < 3 {
		goto h
	}
	A = b + 80 + ax<<2
	B = ax
ar:
	cU = *(*int32)(unsafe.Add(a, uint32(A)))
	if cU == 0 {
		W = B
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(A+4)))
	if cV != 0 {
		goto as
	}
	W = B + 1
	goto c
ag:
	cR = m.G1
	cS = Fn5627(m, l3, aR, b+64, b+80, l2, Y, cR+32469)
	a = m.M
	if cS < 0 {
		goto e
	}
	goto E
y:
	if l2 != 3 {
		goto ai
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aV {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aV + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aW + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aX + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	goto h
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aU + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	cM = m.G1
	cN = Fn5627(m, l3, aR, b+64, b+80, l2, Y, cM+32469)
	a = m.M
	if cN < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto E
A:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aT {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aT + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	goto z
ah:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aS {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aS + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ao
	goto A
as:
	cW = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if cW == 0 {
		goto aj
	}
	cX = *(*int32)(unsafe.Add(a, uint32(A+12)))
	if cX == 0 {
		goto ak
	}
	a0 = B + 4
	if a0 != 3 {
		A = A + 16
		B = a0
		goto ar
	}
	goto h
B:
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+152))
	a5 = m.T0[c0].(func(*base.Module, int32, int32) int32)(m, aa, 0)
	a = m.M
	if a5 != 0 {
		c = a5
		goto am
	}
	a6 = 463
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		g = a6
		h = j
		i = a7
		goto a
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	g = a6
	h = j
	i = a9
	goto a
b:
	cs = m.G1
	Fn5477(m, cs+32451, H, cs+3391)
	a = m.M
	q = 0
	r = G
	w = c
	goto d
F:
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
	G = cq
	H = cr
	goto b
t:
	cn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cn {
		G = U
		H = V
		goto b
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = co
	if co != 0 {
		G = U
		H = V
		goto b
	}
	cp = T
	cq = U
	cr = V
	goto F
i:
	cl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cl {
		goto G
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cm
	if cm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
G:
	if Q == 0 {
		G = R
		H = S
		goto b
	}
	T = Q
	U = R
	V = S
	goto t
u:
	F = aM
	Q = 0
	R = aN
	S = aO
	goto i
az:
	dn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[109])))
	aC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	do = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bp == 0 {
		goto aA
	}
	dp = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, aC, bo)
	a = m.M
	n = dp
aB:
	if n != 0 {
		goto aC
	}
	g = 477
	h = j
	i = c
	goto a
C:
	if bd == 0 {
		goto H
	}
	k = Fn5667(m, d, -1, 1)
	a = m.M
	if k != 0 {
		goto aD
	}
	g = 468
	h = j
	i = c
	goto a
H:
	goto az
aD:
	c4 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[110])))
	c5 = m.G5
	if I != c5 {
		goto aE
	}
	c6 = m.G5
	if k != c6 {
		goto j
	}
	J = 1
k:
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto I
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
I:
	if J == 0 {
		goto H
	}
	dg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dh = m.G30
	if dg != dh {
		goto aF
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+8))
	di = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bk <= di>>1 {
		goto aG
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bl
	dj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(dj+bl<<2)))
	C = dk
J:
	if C != 0 {
		goto aH
	}
	g = 469
	h = j
	i = c
	goto a
aI:
	df = m.Env.PyUnicode_Equal(m, k, I)
	a = m.M
	J = base.B2i32(df != 0)
	goto k
j:
	be = 468
	l = m.Env.PyObject_RichCompare(m, k, I, int32(2))
	a = m.M
	if l == 0 {
		aM = k
		aN = j
		aO = be
		goto u
	}
	da = m.G12
	if l == da {
		goto K
	}
	db = m.G11
	if l == db {
		goto K
	}
	dc = m.G5
	if l != dc {
		goto aJ
	}
K:
	dd = m.G12
	aB = base.B2i32(l == dd)
aK:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	bh = 0
	if aB < bh {
		F = k
		Q = bh
		R = j
		S = be
		goto i
	}
	J = aB
	goto k
aE:
	aA = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c7 = m.G33
	if aA == c7 {
		goto j
	}
	c8 = m.G34
	if aA != c8 {
		goto aL
	}
	if k != I {
		goto j
	}
	J = 1
	goto k
aL:
	c9 = m.G20
	if aA != c9 {
		goto j
	}
	if k != I {
		goto aI
	}
	J = 1
	goto k
aJ:
	de = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	aB = de
	goto aK
aF:
	dm = Fn5689(m, d)
	a = m.M
	C = dm
	goto J
aG:
	dl = Fn5688(m, d)
	a = m.M
	C = dl
	goto J
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto p
aA:
	dq = m.Env.PyObject_GetAttr(m, aC, bo)
	a = m.M
	n = dq
	goto aB
aC:
	bq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[99])))
	aD = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[111])))
	ds = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dr, aD, ds)
	a = m.M
	if K == 0 {
		goto aM
	}
	br = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < br {
		s = K
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = br + 1
	s = K
M:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto N
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto O
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dw = m.G12
	dx = m.G11
	dy = base.B2i32(n == s)
	if n == s {
		goto aN
	}
	ac = dw
aO:
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ac
	if n == s {
		f = j
		goto v
	}
	e = j
w:
	if az != 0 {
		bA = ab
		goto P
	}
	bz = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= bz {
		bA = bz
		goto P
	}
	g = 479
	h = e
	i = c
	goto a
Q:
	aM = n
	aN = j
	aO = 477
	goto u
aM:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto aQ
	}
	dt = m.G15
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_GivenExceptionMatches(m, bs, du)
	a = m.M
	if dv == 0 {
		goto Q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aQ:
	bt = Fn5484(m, aD)
	a = m.M
	if bt == 0 {
		goto Q
	}
	s = bt
	goto M
aN:
	ac = dx
	goto aO
x:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aI
	if az != 0 {
		ca = ab
		goto R
	}
	b9 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= b9 {
		ca = b9
		goto R
	}
	g = 483
	h = f
	i = c
	goto a
aR:
	D = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b5 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = b5 + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	b6 = m.Env.PyObject_VectorcallMethod(m, d2, b+64, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b7 {
		goto S
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b8
	if b8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
S:
	if b6 != 0 {
		aI = b6
		goto x
	}
	g = 482
	h = f
	i = c
	goto a
l:
	b2 = m.G5
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < b3 {
		aI = b2
		goto x
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = b3 + 1
	aI = b4
	goto x
T:
	if b1 == 0 {
		goto aR
	}
	goto l
m:
	bY = 482
	o = m.Env.PyObject_RichCompare(m, f, N, int32(2))
	a = m.M
	if o == 0 {
		g = bY
		h = f
		i = c
		goto a
	}
	dW = m.G12
	if o == dW {
		goto U
	}
	dX = m.G11
	if o == dX {
		goto U
	}
	dY = m.G5
	if o != dY {
		goto aT
	}
U:
	dZ = m.G12
	aH = base.B2i32(o == dZ)
aU:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto V
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
V:
	if aH < 0 {
		g = bY
		h = f
		i = c
		goto a
	}
	b1 = aH
	goto T
aV:
	if 1073741823 < ae {
		G = e
		H = 480
		goto b
	}
	bW = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bW
	bX = 480
	if bW != 0 {
		G = e
		H = bX
		goto b
	}
	cp = z
	cq = e
	cr = bX
	goto F
v:
	dP = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[110])))
	dQ = m.G5
	if N != dQ {
		goto aW
	}
	dR = m.G5
	if f != dR {
		goto m
	}
	goto l
P:
	if bA == 0 {
		f = e
		goto v
	}
	t = Fn5667(m, d, -1, 1)
	a = m.M
	if t == 0 {
		g = 479
		h = e
		i = c
		goto a
	}
	bB = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	aE = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[113])))
	dA = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dz, aE, dA)
	a = m.M
	if L == 0 {
		goto aX
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		y = L
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bC + 1
	y = L
W:
	bF = m.Env.PySequence_Contains(m, y, t)
	a = m.M
	if 0 <= bF {
		goto aY
	}
	F = y
	Q = t
	R = e
	S = 479
	goto i
aX:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto X
	}
	dB = m.G15
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bD, dC)
	a = m.M
	if dD != 0 {
		goto aZ
	}
	T = t
	U = e
	V = 479
	goto t
X:
	bE = Fn5484(m, aE)
	a = m.M
	if bE != 0 {
		y = bE
		goto W
	}
	T = t
	U = e
	V = 479
	goto t
aZ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto X
aY:
	bG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bG {
		goto Y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bH
	if bH != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Y:
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto Z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
Z:
	if bF != 0 {
		f = e
		goto v
	}
	dE = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[114])))
	aF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dF = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bL == 0 {
		goto a0
	}
	dG = m.T0[bL].(func(*base.Module, int32, int32) int32)(m, aF, bK)
	a = m.M
	u = dG
a1:
	if u != 0 {
		goto a2
	}
	g = 480
	h = e
	i = c
	goto a
a0:
	dH = m.Env.PyObject_GetAttr(m, aF, bK)
	a = m.M
	u = dH
	goto a1
a2:
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dJ = m.G30
	if dI != dJ {
		goto a3
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bM <= dK>>1 {
		goto a4
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bN
	dL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL+bN<<2)))
	v = dM
aa:
	bO = 480
	if v == 0 {
		aM = u
		aN = e
		aO = bO
		goto u
	}
	z = Fn5673(m, u, v, 0)
	a = m.M
	if z != 0 {
		goto a5
	}
	F = u
	Q = v
	R = e
	S = bO
	goto i
a3:
	dO = Fn5689(m, d)
	a = m.M
	v = dO
	goto aa
a4:
	dN = Fn5688(m, d)
	a = m.M
	v = dN
	goto aa
a5:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto ab
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
ab:
	bR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bR {
		goto ac
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bS
	if bS != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
ac:
	ad = Fn5673(m, e, z, 1)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad == 0 {
		goto aV
	}
	if 1073741823 < ae {
		goto ad
	}
	bT = ae + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bT
	if bT != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
ad:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		e = ad
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		e = ad
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	e = ad
	goto w
aW:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dS = m.G33
	if aG == dS {
		goto m
	}
	dT = m.G34
	if aG != dT {
		goto a6
	}
	if f == N {
		goto l
	}
	goto m
a6:
	dU = m.G20
	if aG != dU {
		goto m
	}
	if f == N {
		goto l
	}
	dV = m.Env.PyUnicode_Equal(m, f, N)
	a = m.M
	b1 = base.B2i32(dV != 0)
	goto T
aT:
	d0 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	aH = d0
	goto aU
R:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(ca != 0)
	E = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cb {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = cb + 1
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	d3 = m.G1
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	cc = m.Env.PyObject_VectorcallMethod(m, d4, b+64, int32(-2147483646), int32(0))
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cd {
		goto ae
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ce
	if ce != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
ae:
	if cc == 0 {
		g = 484
		h = f
		i = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cc
	O = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[116])))
	d6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[117])))
	d7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[99])))
	d8 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[118])))
	p = Fn5468(m, O+722064, 0, d5, c, d6, d7, d8)
	a = m.M
	if p == 0 {
		g = 486
		h = f
		i = c
		goto a
	}
	d9 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = aJ
	cf = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < cf {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = cf + 1
a8:
	aK = 0
	P = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[120])))
	eb = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[117])))
	ec = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[99])))
	ed = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[121])))
	cg = Fn5468(m, P+722080, aK, ea, c, eb, ec, ed)
	a = m.M
	if cg == aK {
		goto a9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(p)))
	if ch <= 1073741823 {
		goto ba
	}
	q = p
	r = f
	w = c
	goto d
af:
	if 1073741823 < aL {
		q = af
		r = f
		w = c
		goto d
	}
	ck = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ck
	if ck != 0 {
		q = af
		r = f
		w = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = af
	r = f
	w = c
	goto d
a9:
	cj = m.G1
	Fn5477(m, cj+32451, 495, cj+3391)
	a = m.M
	ee = *(*int32)(unsafe.Add(a, uint32(p)))
	af = aK
	aL = ee
	goto af
ba:
	ci = ch + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = ci
	af = p
	aL = ci
	goto af
}
func Fn5791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, c5, b, c6, at, au, aO, av, aP, X, c7, c8, aQ, c9, Y, aR int32
	var aw, aS, ax, aT, da, Z, aU, aa, db, dc, dd, ab, aV, aW, ac, aX int32
	var aY, ad, aZ, a0, a1, C, a2, e, n, a3, de, a4, df, ay, dg, D int32
	var a5, a6, dh, di, dj, a7, a8, dk, az, aA, a9, ba, bb, bc, bd, z int32
	var E, be, bf, bg, bh, bi, bj, bk, o, dl, dm, aB, aC, bl, bm, bn int32
	var bo, bp, F, A, bq, br, bs, bt, bu, bv, d, ae, dn, do, dp, bw int32
	var bx, by, dq, dr, G, bz, bA, ds, dt, af, bB, bC, bD, bE, bF, bG int32
	var bH, bI, aD, aE, du, dv, dw, aF, dx, dy, dz, bJ, aG, dA, dB, l int32
	var bK, bL, bM, dC, dD, dE, dF, bN, bO, bP, bQ, bR, dG, bS, ag, dH int32
	var dI, dJ, ah, bT, q, bU, dK, dL, dM, bV, H, bW, bX, bY, dN, dO int32
	var I, bZ, b0, b1, ai, b2, b3, s, b4, aH, dP, j, b5, k, r, b6 int32
	var dQ, dR, c, b7, b8, b9, ca, dS, cb, dT, dU, dV, dW, J, dX, cc int32
	var cd, dY, ce, cf, cg, dZ, ch, ci, d0, d1, d2, d3, cj, aI, ck, aJ int32
	var cl, cm, d4, d5, cn, co, cp, cq, d6, K, aK, cr, cs, B, d7, d8 int32
	var aL, aj, aM, ct, cu, L, d9, ea, ak, cv, cw, cx, cy, cz, cA, cB int32
	var cC, cD, cE, cF, cG, cH, cI, cJ, t, cK, al, am, cL, cM, u, cN int32
	var N, O, P, Q, R, an, ao, cO, f, g, h, i, cP, eb, ap, S int32
	var T, U, V, cQ, v, w, x, y, cR, cS, cT, cU, cV, cW, cX, cY int32
	var p, aq, cZ, c0, ar, c1, c2, as, c3, c4, W int32
	var ec int64
	var ed float64
	_ = dd
	aN = 0
	c5 = m.G0
	b = c5 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	c6 = m.G1
	ec = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ec
	if l3 == aN {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at <= -1 {
		goto b
	}
	if at == 0 {
		goto v
	}
	if l2 != 2 {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aO + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aP {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aP + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = av
	X = 0
	c7 = m.G1
	c8 = Fn5778(m, l3, l1+l2<<2, b+48, X, b+32, X, at, c7+7634, X)
	a = m.M
	if c8 < X {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if aQ != 0 {
		a2 = aQ
		goto aa
	}
	c9 = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[123])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aR {
		C = Y
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aR + 1
	C = Y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C
	a2 = C
aa:
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	n = *(*int32)(unsafe.Add(a, uint32(b)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	de = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+87)))
	if de&16 == 0 {
		goto ab
	}
	a4 = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[124])))
	ay = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[125])))
	dg = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, df, ay, dg)
	a = m.M
	if D == 0 {
		goto ac
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		o = D
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	o = D
x:
	dl = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dm = m.G21
	if dl == dm {
		goto ad
	}
	bp = b + 52
	F = o
	A = 0
	bq = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	br = Fn5724(m, F, bp, bq)
	a = m.M
	if A == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	bu = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bu {
		goto y
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bv
	if bv != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	if br == 0 {
		goto k
	}
	d = br
af:
	ae = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[126])))
	dp = m.Env.PyObject_HasAttrWithError(m, e, do)
	a = m.M
	switch dp + 1 {
	case 0:
		f = ae
		g = ae
		h = ae
		i = 234
		goto a
	case 1:
		goto ag
	default:
	}
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bw + 1
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
ai:
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = by
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	G = m.Env.PyObject_VectorcallMethod(m, dr, b+48, int32(-2147483647), by)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if G != 0 {
		goto aj
	}
	al = d
	am = 236
ak:
	cL = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cL {
		cN = am
		goto A
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cM
	u = 0
	if cM == u {
		N = al
		O = u
		P = u
		Q = u
		R = am
		goto c
	}
	f = u
	g = u
	h = u
	i = am
a:
	cP = m.G1
	Fn5726(m, cP+7626, i, cP+3406)
	a = m.M
	eb = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = eb
	S = f
	T = g
	U = h
	V = ae
B:
	if 1073741823 < ap {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	cQ = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cQ
	if cQ != 0 {
		v = S
		w = T
		x = U
		y = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = S
	w = T
	x = U
	y = V
l:
	if w == 0 {
		goto m
	}
	cR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cR {
		goto m
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cS
	if cS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if x == 0 {
		goto n
	}
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cT {
		goto n
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cU
	if cU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	if v == 0 {
		p = y
		goto d
	}
	cV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cV {
		p = y
		goto d
	}
	cW = cV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cW
	if cW != 0 {
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = y
d:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if aq == 0 {
		goto o
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cZ {
		goto o
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = c0
	if c0 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ar == 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < c1 {
		goto p
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = c2
	if c2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
p:
	as = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if as == 0 {
		W = p
		goto e
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < c3 {
		W = p
		goto e
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = c4
	if c4 != 0 {
		W = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	W = p
e:
	m.G0 = b + 64
	return W
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if ac == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if ad == 0 {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aZ {
		goto r
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0
	if a0 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	a1 = m.G1
	Fn5726(m, a1+7626, 216, a1+3406)
	a = m.M
	W = 0
	goto e
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ab == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 7634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 24961
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, aa+94797, b)
	a = m.M
	goto b
v:
	if l2 != 2 {
		goto w
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aS + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ax
	da = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[123])))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		C = Z
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
	C = Z
	goto i
C:
	cY = m.G1
	Fn5726(m, cY+7626, cX, cY+3406)
	a = m.M
	p = 0
	goto d
k:
	cX = 230
	goto C
ab:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a8 + 1
an:
	dk = m.G21
	if a3 == dk {
		goto ao
	}
	bd = b + 52
	z = 0
	E = n
	be = -2147483648
ap:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	bg = Fn5724(m, E, bd, be)
	a = m.M
	if z == bf {
		goto s
	}
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	if bg != 0 {
		d = bg
		goto af
	}
	cX = 232
	goto C
ac:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aq
	}
	dh = m.G15
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_GivenExceptionMatches(m, a6, di)
	a = m.M
	if dj == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a7 = Fn5735(m, ay)
	a = m.M
	if a7 != 0 {
		o = a7
		goto x
	}
	goto k
ao:
	az = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
as:
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bd = b + 48
	z = aA
	E = az
	be = 1
	goto ap
ad:
	aB = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < bl {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = bl + 1
at:
	bm = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bm {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bm + 1
au:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	bp = b + 48
	F = aB
	A = aC
	bq = 2
	goto ae
f:
	cO = 0
	f = cO
	g = an
	h = cO
	i = ao
	goto a
c:
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	f = O
	g = P
	h = Q
	i = R
	goto a
A:
	an = 0
	ao = cN
	goto f
ag:
	aE = 0
	du = m.G1
	dv = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[127])))
	dw = m.Env.PyObject_HasAttrWithError(m, e, dv)
	a = m.M
	switch dw + 1 {
	case 0:
		f = aE
		g = aE
		h = aE
		i = 241
		goto a
	case 1:
		goto G
	default:
	}
	aF = 0
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[128])))
	dz = m.Env.PyObject_HasAttrWithError(m, e, dy)
	a = m.M
	switch dz + 1 {
	case 0:
		f = aF
		g = aF
		h = aF
		i = 242
		goto a
	case 1:
		goto G
	default:
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ + 1
av:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aG
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	l = m.Env.PyObject_VectorcallMethod(m, dB, b+48, int32(-2147483647), aG)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	bM = 243
	if l == 0 {
		an = aG
		ao = bM
		goto f
	}
	dC = m.G12
	if l == dC {
		goto I
	}
	dD = m.G11
	if l == dD {
		goto I
	}
	dE = m.G5
	if l != dE {
		goto aw
	}
I:
	dF = m.G12
	bP = base.B2i32(l == dF)
ax:
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	if bP != 0 {
		goto ay
	}
G:
	dG = m.G1
	bS = 246
	ag = m.Env.PyObject_Repr(m, e)
	a = m.M
	if ag == 0 {
		cN = bS
		goto A
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[129])))
	dI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dJ = m.G20
	if dI == dJ {
		q = ag
		goto az
	}
	ah = 0
	bT = Fn5792(m, ag, dH)
	a = m.M
	if bT == ah {
		f = ah
		g = ah
		h = ah
		i = bS
		goto a
	}
	q = bT
az:
	bU = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = dL
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q
	dM = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+16))
	H = Fn5731(m, b+48, 3, dM+52, bV<<25>>31+int32(uint32(bV)>>2)&7)
	a = m.M
	if H != 0 {
		goto aA
	}
	al = q
	am = 246
	goto ak
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	af = m.Env.PyObject_VectorcallMethod(m, dt, b+48, int32(-2147483646), int32(0))
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
L:
	if af == 0 {
		an = 0
		ao = 236
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
M:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(bH <= 1073741823) {
		p = d
		goto d
	}
	bI = bH + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	aD = 0
	ap = bI
	S = aD
	T = aD
	U = aD
	V = d
	goto B
aB:
	cH = 0
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		f = cH
		g = bN
		h = cH
		i = bM
		goto a
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	t = 0
	cK = 243
	if cJ == t {
		N = l
		O = t
		P = t
		Q = t
		R = cK
		goto c
	}
	f = t
	g = t
	h = t
	i = cK
	goto a
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a2
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aH
	dP = m.G36
	j = Fn5724(m, dP, b+52, -2147483647)
	a = m.M
	if j != 0 {
		goto aC
	}
	b5 = 0
	f = aH
	g = b5
	h = b5
	i = 251
	goto a
aw:
	bN = 0
	bO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if bO < bN {
		goto aB
	}
	bP = bO
	goto ax
aA:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		goto N
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	dN = m.G24
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	I = Fn5724(m, dO, b+44, -2147483647)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto O
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
O:
	b1 = 245
	if I == 0 {
		an = bY
		ao = b1
		goto f
	}
	ai = 0
	Fn5779(m, I, ai)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b2 {
		f = ai
		g = ai
		h = ai
		i = b1
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b3
	s = 0
	b4 = 245
	if b3 == s {
		N = I
		O = s
		P = s
		Q = s
		R = b4
		goto c
	}
	f = s
	g = s
	h = s
	i = b4
	goto a
aC:
	k = m.Env.PyMemoryView_FromObject(m, j)
	a = m.M
	if k == 0 {
		f = aH
		g = j
		h = 0
		i = 252
		goto a
	}
	r = 0
t:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b6 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b6 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = j
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	c = m.Env.PyObject_VectorcallMethod(m, dR, b+48, int32(-2147483646), int32(0))
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto P
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
P:
	if c != 0 {
		goto aE
	}
	f = r
	g = j
	h = k
	i = 254
	goto a
g:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE <= 1073741823 {
		goto aF
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
aG:
	if 1073741823 < aL {
		goto g
	}
	cD = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cD
	if cD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
aH:
	cB = *(*int32)(unsafe.Add(a, uint32(d)))
	if cB <= 1073741823 {
		goto aI
	}
	v = c
	w = j
	x = k
	y = d
	goto l
aE:
	if r == 0 {
		goto u
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	dS = m.G5
	if c != dS {
		goto aJ
	}
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cb
	dT = m.G1
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = dU
	dV = m.G70
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	J = Fn5724(m, dW, b+52, -2147483647)
	a = m.M
	dX = m.G5
	cc = 256
	if J == cb {
		f = dX
		g = j
		h = k
		i = cc
		goto a
	}
	Fn5779(m, J, 0)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(J)))
	dY = m.G5
	if 1073741823 < cd {
		f = dY
		g = j
		h = k
		i = cc
		goto a
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ce
	cf = m.G5
	cg = 256
	if ce == 0 {
		N = J
		O = cf
		P = j
		Q = k
		R = cg
		goto c
	}
	f = cf
	g = j
	h = k
	i = cg
	goto a
aJ:
	dZ = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[134])))
	if c == ch {
		goto Q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d0 = m.G34
	if ci != d0 {
		goto aK
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aI = d1 & 1
R:
	if aI != 0 {
		goto Q
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ck {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ck + 1
aL:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		cm = aJ
		goto aM
	}
	cl = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	cm = cl
aM:
	d4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+87)))
	if d5&1 == 0 {
		goto aN
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)+8))
	co = int32(uint32(cn) >> 3)
	switch co {
	case 0:
		aj = cm
		aM = co
		goto S
	case 1:
		goto aO
	default:
	}
	d6 = m.Env.PyLong_AsSsize_t(m, c)
	a = m.M
	B = d6
h:
	if B == -1 {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = d7
	aM = B
S:
	if 1073741823 < aj {
		goto U
	}
	ct = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ct
	if ct != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	cu = 0
	L = m.Env.PySequence_GetSlice(m, k, cu, aM)
	a = m.M
	if L == cu {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	d9 = m.G1
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = d
	ak = m.Env.PyObject_VectorcallMethod(m, ea, b+48, int32(-2147483646), int32(0))
	a = m.M
	cv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cv {
		goto V
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cw
	if cw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	cx = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cx {
		goto W
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cy
	if cy != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
W:
	if ak != 0 {
		goto aP
	}
	f = c
	g = j
	h = k
	i = 259
	goto a
Q:
	goto aH
aK:
	d2 = m.G33
	if ci == d2 {
		ed = *(*float64)(unsafe.Add(a, uint32(c)+8))
		aI = base.F64_eq(ed, float64(0))
		goto R
	}
	d3 = m.Env.PyObject_RichCompare(m, c, ch, int32(2))
	a = m.M
	cj = Fn5786(m, d3)
	a = m.M
	if 0 <= cj {
		aI = cj
		goto R
	}
	f = c
	g = j
	h = k
	i = 257
	goto a
T:
	d8 = m.Env.PyErr_Occurred(m)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if d8 != 0 {
		goto aG
	}
	aj = aL
	aM = -1
	goto S
aN:
	K = m.Env.PyNumber_Index(m, c)
	a = m.M
	if K == 0 {
		goto T
	}
	aK = Fn5793(m, K)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cr {
		B = aK
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cs
	if cs != 0 {
		B = aK
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	B = aK
	goto h
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cn&2 != 0 {
		goto aQ
	}
	cq = cp
aR:
	B = cq
	goto h
aQ:
	cq = 0 - cp
	goto aR
aP:
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		r = c
		goto t
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		r = c
		goto t
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	r = c
	goto t
aI:
	cC = cB + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = cC
	ap = cC
	S = c
	T = j
	U = k
	V = d
	goto B
aF:
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cF
	cG = 259
	if cF != 0 {
		f = c
		g = j
		h = k
		i = cG
		goto a
	}
	N = d
	O = c
	P = j
	Q = k
	R = cG
	goto c
}
func Fn6491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cI, b, aw, cJ, ae, af, ax, ag, ay, ah, cK, cL, az, cM, L, aA int32
	var ai, cN, N, cO, cP, cQ, O, aB, aC, P, aD, aj, ak, aE, cR, Q int32
	var aF, d, c, aG, cS, aH, cT, aI, cU, C, cV, aJ, aK, aL, cW, cX int32
	var cY, R, aM, aN, aO, cZ, D, aP, aQ, aR, c0, c1, aS, c2, aT, c3 int32
	var c4, i, c5, I, c6, c7, al, c8, c9, da, aU, t, db, dc, dd, de int32
	var df, am, aV, aW, aX, dg, J, aY, aZ, dh, an, a0, di, dj, dk, a1 int32
	var dl, a2, dm, dn, o, do, dp, dq, dr, a3, a4, a5, a6, a7, v, ds int32
	var dt, du, a8, a9, ba, S, ao, dv, dw, dx, bb, bc, dy, dz, p, bd int32
	var be, bf, bg, dA, dB, bh, bi, ap, bj, bk, bl, dC, bm, dD, bn, dE int32
	var dF, E, aq, bo, bp, dG, dH, dI, bq, dJ, br, dK, bs, dL, dM, w int32
	var bt, bu, bv, bw, dN, bx, dO, by, dP, dQ, ar, bz, bA, e, dR, bB int32
	var dS, bC, dT, dU, q, bD, bE, dV, dW, f, bF, as, bG, bH, bI, dX int32
	var dY, dZ, d0, bJ, bK, d1, d2, d3, d4, bL, bM, bN, bO, d5, d6, T int32
	var bP, bQ, bR, bS, d7, bT, d8, bU, d9, ea, F, bV, bW, eb, ec, bX int32
	var ed, bY, ee, ef, u, bZ, at, b0, G, x, b1, b2, b3, b4, eg, b5 int32
	var eh, b6, ei, ej, b7, b8, b9, ek, ca, el, cb, em, en, r, eo, ep int32
	var eq, er, cc, cd, ce, cf, cg, ch, es, et, U, ci, cj, ck, cl, cm int32
	var cn, co, V, W, cp, cq, k, l, cr, X, Y, Z, y, H, z, A int32
	var B, cs, ct, cu, cv, cw, cx, cy, cz, h, g, j, cA, eu, au, aa int32
	var ab, av, cB, n, s, cC, cD, ac, cE, cF, ad, cG, cH, K int32
	var ev int64
	_, _, _ = cQ, cV, cY
	cI = m.G0
	b = cI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aw = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cJ
	ev = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ev
	if l3 == 0 {
		goto r
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ae < 0 {
		goto l
	}
	if ae == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 56496
	cV = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto ab
	}
	aJ = C + 7248
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 1 {
		goto ad
	}
	aK = 2
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	if l2 < 1 {
		goto af
	}
	aL = C + 24961
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aL
	cW = m.G10
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, C+94797, b)
	a = m.M
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	aO = m.G1
	Fn6298(m, aO+56471, 733, aO+1266)
	a = m.M
	K = 0
f:
	m.G0 = b + 80
	return K
u:
	aP = 734
	if D == 0 {
		k = d
		l = aP
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
v:
	c0 = m.G5
	if D == c0 {
		goto ah
	}
	c1 = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[140])))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(c2)+72))
	if aT == 0 {
		goto ai
	}
	c3 = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, c, aS)
	a = m.M
	i = c3
aj:
	if i == 0 {
		k = d
		l = aP
		goto b
	}
	c5 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[141])))
	c6 = m.G5
	if I != c6 {
		goto ak
	}
	c7 = m.G5
	if i != c7 {
		goto g
	}
	J = 1
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if J == 0 {
		goto al
	}
ah:
	dh = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[139])))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		n = an
		s = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	di = m.G1
	dj = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[139])))
	n = dj
	s = d
c:
	cC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cC {
		goto x
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cD
	if cD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto n
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cE {
		goto n
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cF
	if cF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
n:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ad == 0 {
		K = n
		goto f
	}
	cG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cG {
		K = n
		goto f
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cH
	if cH != 0 {
		K = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
	K = n
	goto f
am:
	cZ = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	D = cZ
	goto u
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
an:
	cS = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[138])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cT)+72))
	if aI == 0 {
		goto am
	}
	cU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	D = cU
	goto u
r:
	switch l2 + -1 {
	case 0:
		aj = 0
		goto y
	case 1:
		goto ao
	default:
		goto aa
	}
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aC
	if aC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto e
s:
	ah = 0
	cK = m.G1
	cL = Fn6398(m, l3, l1+l2<<2, b+64, ah, b+56, l2, ae, cK+56496, ah)
	a = m.M
	if cL < ah {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if az != 0 {
		ai = az
		goto ap
	}
	cM = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[137])))
	aA = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aA {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aA + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	ai = L
ap:
	if l2 != 0 {
		d = ai
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cN != 0 {
		d = ai
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 56496
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 95378
	cO = m.G10
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, N+94797, b+32)
	a = m.M
	goto l
t:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ag
	goto s
Z:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	goto t
y:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aE {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aE + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ak
	if aj != 0 {
		d = aj
		goto i
	}
	cR = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[137])))
	aF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aF {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	d = Q
	goto i
ao:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aD {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aj = P
	goto y
ab:
	aJ = C + 7675
	goto ac
ad:
	aK = 1
	goto ae
af:
	aL = C + 95378
	goto ag
z:
	if 1073741823 < au {
		n = aa
		s = ab
		goto c
	}
	cB = au + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cB
	if cB != 0 {
		n = aa
		s = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	n = aa
	s = ab
	goto c
a:
	cA = m.G1
	Fn6298(m, cA+56471, j, cA+1266)
	a = m.M
	if g != 0 {
		goto aw
	}
	n = 0
	s = h
	goto c
A:
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
	h = cx
	g = cy
	j = cz
	goto a
j:
	cs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cs {
		goto B
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ct
	if ct != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
B:
	if y == 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cu {
		h = z
		g = A
		j = B
		goto a
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cv
	if cv != 0 {
		h = z
		g = A
		j = B
		goto a
	}
	cw = y
	cx = z
	cy = A
	cz = B
	goto A
k:
	y = 0
	H = X
	z = d
	A = Y
	B = Z
	goto j
b:
	cr = m.G1
	Fn6298(m, cr+56471, l, cr+1266)
	a = m.M
	n = 0
	s = k
	goto c
al:
	dk = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[142])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(dl)+72))
	if a2 == 0 {
		goto ax
	}
	dm = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	o = dm
ay:
	if o != 0 {
		goto az
	}
	k = d
	l = 736
	goto b
ai:
	c4 = m.Env.PyObject_GetAttr(m, c, aS)
	a = m.M
	i = c4
	goto aj
aA:
	dg = m.Env.PyUnicode_Equal(m, i, I)
	a = m.M
	J = base.B2i32(dg != 0)
	goto h
g:
	aU = 734
	t = m.Env.PyObject_RichCompare(m, i, I, int32(2))
	a = m.M
	if t != 0 {
		goto aB
	}
	X = i
	Y = 0
	Z = aU
	goto k
ak:
	al = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c8 = m.G33
	if al == c8 {
		goto g
	}
	c9 = m.G34
	if al != c9 {
		goto aC
	}
	if i != I {
		goto g
	}
	J = 1
	goto h
aC:
	da = m.G20
	if al != da {
		goto g
	}
	if i != I {
		goto aA
	}
	J = 1
	goto h
aB:
	db = m.G12
	if t == db {
		goto C
	}
	dc = m.G11
	if t == dc {
		goto C
	}
	dd = m.G5
	if t != dd {
		goto aD
	}
C:
	de = m.G12
	am = base.B2i32(t == de)
aE:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if am < aX {
		X = i
		Y = aX
		Z = aU
		goto k
	}
	J = am
	goto h
aD:
	df = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	am = df
	goto aE
ax:
	dn = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	o = dn
	goto ay
az:
	do = m.G12
	if o == do {
		goto E
	}
	dp = m.G11
	if o == dp {
		goto E
	}
	dq = m.G5
	if o != dq {
		goto aF
	}
E:
	dr = m.G12
	a5 = base.B2i32(o == dr)
aG:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if a5 == 0 {
		goto aH
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v != 0 {
		goto aI
	}
	ds = m.G1
	dt = m.G6
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	m.Env.PyErr_SetString(m, du, ds+45664)
	a = m.M
	k = d
	l = 738
	goto b
aF:
	a3 = 0
	a4 = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if a3 <= a4 {
		a5 = a4
		goto aG
	}
	X = o
	Y = a3
	Z = 736
	goto k
aH:
	dC = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[143])))
	dD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dD)+72))
	if bn == 0 {
		goto aJ
	}
	dE = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	E = dE
aK:
	aq = 739
	if E == 0 {
		k = d
		l = aq
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	dG = m.G5
	if E == dG {
		e = d
		goto o
	}
	dH = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[144])))
	bq = Fn6429(m, d, dI)
	a = m.M
	if bq < 0 {
		k = d
		l = aq
		goto b
	}
	if bq != 0 {
		goto H
	}
	dJ = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[143])))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(dK)+72))
	if bs == 0 {
		goto aL
	}
	dL = m.T0[bs].(func(*base.Module, int32, int32) int32)(m, c, br)
	a = m.M
	w = dL
aM:
	if w == 0 {
		k = d
		l = aq
		goto b
	}
	bt = 0
	bu = Fn6451(m, d, w)
	a = m.M
	if bt <= bu {
		goto aN
	}
	X = w
	Y = bt
	Z = 739
	goto k
aI:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	a9 = b + 68
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[145])))
	ao = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dv = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[146])))
	if ao != dv {
		goto aP
	}
	bb = 24
aQ:
	bc = *(*int32)(unsafe.Add(a, uint32(S+bb)))
	if bc == 0 {
		goto I
	}
	dy = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, S, a9, -2147483646, 0)
	a = m.M
	p = dy
aR:
	bd = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
J:
	bf = 738
	if p == 0 {
		k = d
		l = bf
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bg {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bg + 1
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bh = m.Env.PyObject_VectorcallMethod(m, dB, b+64, int32(-2147483646), int32(0))
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto p
	}
	ap = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		bk = ap
		goto aT
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj
aT:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if bh != 0 {
		n = bh
		s = d
		goto c
	}
	k = d
	l = bf
	goto b
I:
	dz = m.Env.PyObject_VectorcallDict(m, S, a9, int32(-2147483646), int32(0))
	a = m.M
	p = dz
	goto aR
aP:
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+85)))
	if dw&8 == 0 {
		goto I
	}
	dx = *(*int32)(unsafe.Add(a, uint32(ao)+28))
	bb = dx
	goto aQ
aJ:
	dF = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	E = dF
	goto aK
o:
	dR = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[138])))
	dS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(dS)+72))
	if bC == 0 {
		goto aU
	}
	dT = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, c, bB)
	a = m.M
	q = dT
aV:
	bD = 741
	if q == 0 {
		k = e
		l = bD
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bE + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = m.Env.PyObject_VectorcallMethod(m, dW, b+64, int32(-2147483646), int32(0))
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bF {
		goto q
	}
	as = bF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		bH = as
		goto aX
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bG {
		goto q
	}
	bH = bG
aX:
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if f == 0 {
		k = e
		l = bD
		goto b
	}
	dX = m.G12
	if f == dX {
		goto K
	}
	dY = m.G11
	if f == dY {
		goto K
	}
	dZ = m.G5
	if f != dZ {
		goto aY
	}
K:
	d0 = m.G12
	bK = base.B2i32(f == d0)
aZ:
	if bK != 0 {
		goto L
	}
	d1 = m.G12
	if e == d1 {
		goto M
	}
	d2 = m.G11
	if e == d2 {
		goto M
	}
	d3 = m.G5
	if e != d3 {
		goto a0
	}
M:
	d4 = m.G12
	bM = base.B2i32(e == d4)
a1:
	if bM == 0 {
		goto L
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bN + 1
a2:
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bO
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = m.Env.PyObject_VectorcallMethod(m, d6, b+64, int32(-2147483647), bO)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto N
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if T != 0 {
		goto a3
	}
	h = e
	g = f
	j = 743
	goto a
H:
	dN = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[143])))
	dO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dO)+72))
	if by == 0 {
		goto a4
	}
	dP = m.T0[by].(func(*base.Module, int32, int32) int32)(m, c, bx)
	a = m.M
	ar = dP
a5:
	if ar != 0 {
		goto a6
	}
	k = d
	l = 740
	goto b
aL:
	dM = m.Env.PyObject_GetAttr(m, c, br)
	a = m.M
	w = dM
	goto aM
aN:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto O
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
O:
	if bu == 0 {
		e = d
		goto o
	}
	goto H
a4:
	dQ = m.Env.PyObject_GetAttr(m, c, bx)
	a = m.M
	ar = dQ
	goto a5
a6:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto P
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	e = ar
	goto o
aU:
	dU = m.Env.PyObject_GetAttr(m, c, bB)
	a = m.M
	q = dU
	goto aV
aY:
	bJ = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bJ {
		bK = bJ
		goto aZ
	}
	h = e
	g = f
	j = 742
	goto a
Q:
	cp = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cp {
		h = e
		g = f
		j = W
		goto a
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cq
	if cq != 0 {
		h = e
		g = f
		j = W
		goto a
	}
	cw = V
	cx = e
	cy = f
	cz = W
	goto A
d:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if cn <= 1073741823 {
		goto a7
	}
	n = f
	s = e
	goto c
R:
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
	goto d
L:
	d7 = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[143])))
	d8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(d8)+72))
	if bU == 0 {
		goto a8
	}
	d9 = m.T0[bU].(func(*base.Module, int32, int32) int32)(m, c, bT)
	a = m.M
	F = d9
a9:
	if F != 0 {
		goto ba
	}
	h = e
	g = f
	j = 744
	goto a
a0:
	bL = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bL {
		bM = bL
		goto a1
	}
	h = e
	g = f
	j = 742
	goto a
a3:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bR {
		goto d
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bS
	if bS == 0 {
		cm = T
		goto R
	}
	goto d
a8:
	ea = m.Env.PyObject_GetAttr(m, c, bT)
	a = m.M
	F = ea
	goto a9
ba:
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bV {
		goto S
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bW
	if bW != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
S:
	eb = m.G5
	if F == eb {
		goto d
	}
	ec = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[143])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(ed)+72))
	if bY == 0 {
		goto bb
	}
	ee = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, c, bX)
	a = m.M
	u = ee
bc:
	if u != 0 {
		goto bd
	}
	h = e
	g = f
	j = 745
	goto a
bb:
	ef = m.Env.PyObject_GetAttr(m, c, bX)
	a = m.M
	u = ef
	goto bc
bd:
	bZ = 0
	at = 745
	b0 = m.Env.PyObject_Size(m, f)
	a = m.M
	if b0 == -1 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	G = m.Env.PyLong_FromSsize_t(m, b0)
	a = m.M
	if G == 0 {
		y = bZ
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	x = Fn6452(m, u, G, 1)
	a = m.M
	if x == 0 {
		y = G
		H = u
		z = e
		A = f
		B = at
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b1 {
		goto T
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b2
	if b2 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
T:
	b3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b3 {
		goto U
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b4
	if b4 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
U:
	eg = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[143])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = *(*int32)(unsafe.Add(a, uint32(eh)+76))
	if b6 == 0 {
		goto be
	}
	ei = m.T0[b6].(func(*base.Module, int32, int32, int32) int32)(m, c, b5, x)
	a = m.M
	b7 = ei
bf:
	if 0 <= b7 {
		goto bg
	}
	V = x
	W = 745
	goto Q
be:
	ej = m.Env.PyObject_SetAttr(m, c, b5, x)
	a = m.M
	b7 = ej
	goto bf
bg:
	b8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b8 {
		goto V
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b9
	if b9 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
V:
	ek = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[143])))
	el = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cb == 0 {
		goto bh
	}
	em = m.T0[cb].(func(*base.Module, int32, int32) int32)(m, c, ca)
	a = m.M
	r = em
bi:
	if r != 0 {
		goto bj
	}
	h = e
	g = f
	j = 746
	goto a
bh:
	en = m.Env.PyObject_GetAttr(m, c, ca)
	a = m.M
	r = en
	goto bi
bj:
	eo = m.G12
	if r == eo {
		goto W
	}
	ep = m.G11
	if r == ep {
		goto W
	}
	eq = m.G5
	if r != eq {
		goto bk
	}
W:
	er = m.G12
	cd = base.B2i32(r == er)
bl:
	ce = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ce {
		goto X
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cf
	if cf != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
X:
	if cd != 0 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cg {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cg + 1
bm:
	ch = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	U = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483647), ch)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ci {
		goto Y
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cj
	if cj != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Y:
	if U != 0 {
		goto bn
	}
	h = e
	g = f
	j = 747
	goto a
bk:
	cc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if 0 <= cc {
		cd = cc
		goto bl
	}
	V = r
	W = 746
	goto Q
bn:
	ck = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ck {
		goto d
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cl
	if cl != 0 {
		goto d
	}
	cm = U
	goto R
a7:
	co = cn + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	au = co
	aa = f
	ab = e
	av = f
	goto z
aw:
	eu = *(*int32)(unsafe.Add(a, uint32(g)))
	au = eu
	aa = 0
	ab = h
	av = g
	goto z
}
func Fn7420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aW, de, b, aX, S, aY, aj, aZ, ak, a0, al, a1, df, a2, dg, am int32
	var a3, an, a4, ao, a5, T, dh, di, dj, dk, a6, dl, a7, a8, ap, aq int32
	var dm, ar, as, t, u, dn, do, dp, dq, a9, dr, ba, ds, o, v, dt int32
	var bb, du, dv, d, bc, bd, be, dw, at, dx, z, bf, bg, dy, dz, dA int32
	var bh, l, dB, bi, dC, bj, dD, dE, h, au, bk, bl, bm, av, A, dF int32
	var dG, dH, dI, w, bn, dJ, dK, aw, ax, bo, bp, bq, br, x, q, bs int32
	var bt, bu, dL, r, bv, i, bw, bx, by, bz, bA, bB, bC, bD, ay, bE int32
	var bF, bG, bH, az, dM, dN, j, bI, aA, bJ, bK, bL, bM, aB, dO, dP int32
	var B, bN, aC, bO, bP, bQ, dQ, dR, e, bR, bS, bT, bU, bV, bW, aD int32
	var dS, bX, dT, dU, dV, dW, dX, dY, dZ, d0, d1, d2, d3, U, f, aE int32
	var d4, bY, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, V, W, g int32
	var eg, bZ, eh, b0, ei, ej, c, b1, aF, ek, b2, b3, el, em, en, eo int32
	var ep, eq, er, es, et, eu, ev, X, ew, aG, Y, b4, k, b5, ex, b6 int32
	var b7, ey, ez, eA, Z, b8, aH, aI, aJ, b9, ca, cb, aK, eB, n, aa int32
	var cc, cd, eC, ce, cf, cg, y, aL, C, D, aM, ch, eD, ci, cj, ck int32
	var eE, cl, cm, cn, co, cp, cq, cr, cs, eF, eG, eH, ct, cu, E, F int32
	var G, cv, cw, cx, s, aN, aO, cy, cz, cA, cB, cC, aP, aQ, aR, aS int32
	var aT, cD, cE, cF, cG, cH, cI, cJ, ab, cK, cL, H, I, J, K, cM int32
	var L, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, aU, aV, cY, p int32
	var N, O, cZ, c0, ac, c1, c2, ad, c3, c4, ae, c5, c6, P, af, eI int32
	var eJ, eK, ag, c7, c8, ah, c9, da, ai, db, dc, dd, Q, R int32
	var eL, eM int64
	_, _ = dj, eK
	aW = 0
	de = m.G0
	b = de - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aW
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aX = m.G1
	eL = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = eL
	eM = *(*int64)(unsafe.Add(a, uint32(aX)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = eM
	if l3 == aW {
		goto x
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto x
	}
	aY = l1 + l2<<2
	switch l2 {
	case 0:
		goto ab
	case 1:
		goto y
	case 2:
		goto z
	case 3:
		goto ac
	default:
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 62643
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 24961
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, T+94797, b)
	a = m.M
c:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ah == 0 {
		goto g
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < c9 {
		goto g
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = da
	if da != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ai == 0 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < db {
		goto h
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = dc
	if dc != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
h:
	dd = m.G1
	Fn7375(m, dd+62574, 10, dd+1612)
	a = m.M
	Q = b
	R = 0
d:
	m.G0 = Q + 96
	return R
b:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ag == 0 {
		goto c
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c7 {
		goto c
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c8
	if c8 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = af + 62643
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = af + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = af + 24961
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, af+94797, b+32)
	a = m.M
	goto b
ae:
	P = u + 2
	goto a
af:
	P = u + 3
	goto a
ag:
	P = l2 + aq
	goto a
e:
	dr = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[151])))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	dt = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bb == 0 {
		goto ah
	}
	du = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, v, ba)
	a = m.M
	d = du
ai:
	bc = 0
	if d == bc {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bd + 1
aj:
	be = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[152])))
	at = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[153])))
	dx = *(*int32)(unsafe.Add(a, uint32(at)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dw, at, dx)
	a = m.M
	if z == 0 {
		goto ak
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		l = z
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bf + 1
	l = z
B:
	dB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[154])))
	dC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bj == 0 {
		goto al
	}
	dD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, l, bi)
	a = m.M
	h = dD
am:
	au = 13
	if h != 0 {
		goto an
	}
	bk = 0
	cz = l
	cA = bk
	cB = au
	cC = bk
ao:
	aP = cz
	aQ = 0
	aR = cA
	aS = cB
	aT = cC
C:
	cD = aP
	cE = d
	cF = aQ
	cG = aR
	cH = aS
	cI = aT
	cJ = 0
	ab = d
ap:
	cK = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cK {
		goto D
	}
	cL = cK + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cL
	if cL != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
D:
	H = cD
	I = cE
	J = cG
	K = cF
	cM = cH
	L = cI
	cN = cJ
aq:
	if I == 0 {
		goto i
	}
	cO = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cO {
		goto i
	}
	cP = cO + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cP
	if cP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	if L == 0 {
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cQ {
		goto j
	}
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cR
	if cR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if J == 0 {
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cS {
		goto k
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cT
	if cT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	if H == 0 {
		goto l
	}
	cU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < cU {
		goto l
	}
	cV = cU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cV
	if cV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if K == 0 {
		goto m
	}
	cW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cW {
		goto m
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cX
	if cX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	aU = cM
	aV = cN
E:
	cY = m.G1
	Fn7375(m, cY+62574, aU, cY+1612)
	a = m.M
	p = b
	N = bc
	O = aV
ar:
	if O == 0 {
		goto n
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cZ {
		goto n
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = c0
	if c0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(p)+64))
	if ac == 0 {
		goto o
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < c1 {
		goto o
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = c2
	if c2 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(p)+68))
	if ad == 0 {
		goto p
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < c3 {
		goto p
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = c4
	if c4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	ae = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if ae == 0 {
		Q = p
		R = N
		goto d
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < c5 {
		Q = p
		R = N
		goto d
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = c6
	if c6 != 0 {
		Q = p
		R = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	Q = p
	R = N
	goto d
F:
	a7 = 3
	a8 = l2 & a7
	if a8 == a7 {
		as = l2
		goto as
	}
	ap = b + 64 + l2<<2
	aq = 0
at:
	dm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if dm == 0 {
		goto ag
	}
	ar = aq + 1
	if a8^ar != 3 {
		ap = ap + 4
		aq = ar
		goto at
	}
	as = l2 + ar
as:
	if uint32(l2) < 3 {
		goto e
	}
	t = b + 64 + as<<2
	u = as
au:
	dn = *(*int32)(unsafe.Add(a, uint32(t)))
	if dn == 0 {
		P = u
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if do != 0 {
		goto av
	}
	P = u + 1
	goto a
ab:
	dk = m.G1
	a6 = 0
	dl = Fn7421(m, l3, aY, b+80, b+64, l2, S, dk+62643, a6)
	a = m.M
	if dl < a6 {
		goto b
	}
	goto F
x:
	if l2 != 3 {
		goto ad
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a3 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a3 + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a4 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a4 + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	goto e
y:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a1 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = al
	df = m.G1
	a2 = 0
	dg = Fn7421(m, l3, aY, b+80, b+64, l2, S, df+62643, a2)
	a = m.M
	if dg < a2 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto F
z:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a0 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ak
	goto y
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aZ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aZ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aj
	goto z
av:
	dp = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if dp == 0 {
		goto ae
	}
	dq = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if dq == 0 {
		goto af
	}
	a9 = u + 4
	if a9 != 3 {
		t = t + 16
		u = a9
		goto au
	}
	goto e
ah:
	dv = m.Env.PyObject_GetAttr(m, v, ba)
	a = m.M
	d = dv
	goto ai
q:
	cy = 0
	cz = cy
	cA = cy
	cB = aN
	cC = aO
	goto ao
G:
	aN = 12
	aO = 0
	goto q
aC:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dS = m.G20
	if aD != dS {
		goto aD
	}
	bX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bX {
		f = o
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bX + 1
	f = o
H:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d4 = m.G20
	if aE != d4 {
		goto aE
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bY {
		g = e
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bY + 1
	g = e
I:
	eg = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[151])))
	eh = *(*int32)(unsafe.Add(a, uint32(v)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if b0 == 0 {
		goto aF
	}
	ei = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, v, bZ)
	a = m.M
	c = ei
aG:
	b1 = 0
	if c != 0 {
		goto aH
	}
	E = g
	F = b1
	G = 0
r:
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cv {
		goto J
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cw
	if cw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	cx = 17
	s = 0
	if G == s {
		H = s
		I = E
		J = s
		K = s
		cM = cx
		L = F
		cN = e
		goto aq
	}
	cD = s
	cE = E
	cF = s
	cG = s
	cH = cx
	cI = F
	cJ = e
	ab = G
	goto ap
A:
	aU = 11
	aV = 0
	goto E
ak:
	bg = m.Env.PyErr_Occurred(m)
	a = m.M
	if bg == 0 {
		goto aI
	}
	dy = m.G15
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bg, dz)
	a = m.M
	if dA == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	bh = Fn7377(m, at)
	a = m.M
	if bh == 0 {
		goto G
	}
	l = bh
	goto B
al:
	dE = m.Env.PyObject_GetAttr(m, l, bi)
	a = m.M
	h = dE
	goto am
an:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	av = 0
	A = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	dG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[156])))
	dH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152])))
	dI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[157])))
	w = Fn7369(m, A+747376, av, dF, av, dG, dH, dI)
	a = m.M
	if w == 0 {
		bn = 0
		aP = bn
		aQ = h
		aR = bn
		aS = au
		aT = av
		goto C
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dK = m.G21
	if dJ == dK {
		goto aJ
	}
	x = h
	q = 0
	bs = b + 80 | 4
	bt = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ds
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	bu = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dL
	r = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[159])))
	if r == 0 {
		bE = w
		bF = x
		bG = q
		goto aL
	}
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bv {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bv + 1
aM:
	i = m.Env.PyObject_Vectorcall(m, x, bs, bt, r)
	a = m.M
	if q == 0 {
		goto s
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto s
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	by = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	bA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
M:
	bC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bC {
		goto N
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bD
	if bD != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
N:
	if i != 0 {
		goto aN
	}
	ay = 0
	bE = ay
	bF = ay
	bG = ay
aL:
	aP = bE
	aQ = bF
	aR = bG
	aS = au
	aT = 0
	goto C
aJ:
	aw = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bo {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bo + 1
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bp {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bp + 1
aP:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto O
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	x = aw
	q = ax
	bs = b + 80
	bt = 2
	goto aK
aN:
	bH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bH {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bH + 1
aQ:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = az
	dM = m.G1
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	j = m.Env.PyObject_VectorcallMethod(m, dN, b+80, int32(-2147483647), az)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto t
	}
	aA = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aA
	if aA != 0 {
		bK = aA
		goto aR
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bJ {
		goto t
	}
	bK = bJ
aR:
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if j == 0 {
		aN = 14
		aO = az
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bM {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bM + 1
aS:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	dO = m.G1
	dP = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	B = m.Env.PyObject_VectorcallMethod(m, dP, b+80, int32(-2147483647), aB)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bN {
		goto u
	}
	aC = bN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	if aC != 0 {
		bP = aC
		goto aT
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO
aT:
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if B == 0 {
		aN = 15
		aO = aB
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, dR, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto P
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
P:
	bT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
Q:
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto R
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
R:
	if e != 0 {
		goto aC
	}
	goto A
aD:
	dT = m.G34
	if aD != dT {
		goto aU
	}
	dU = m.G34
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+44))
	dW = m.T0[dV].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	U = dW
S:
	if U != 0 {
		f = U
		goto H
	}
	aU = 17
	aV = e
	goto E
aU:
	dX = m.G33
	if aD == dX {
		dY = m.G33
		dZ = *(*int32)(unsafe.Add(a, uint32(dY)+44))
		d0 = m.T0[dZ].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		U = d0
		goto S
	}
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[163])))
	d3 = m.Env.PyObject_Format(m, o, d2)
	a = m.M
	U = d3
	goto S
aE:
	d5 = m.G34
	if aE != d5 {
		goto aV
	}
	d6 = m.G34
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)+44))
	d8 = m.T0[d7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	V = d8
T:
	W = 0
	if V == W {
		E = W
		F = W
		G = W
		goto r
	}
	g = V
	goto I
aV:
	d9 = m.G33
	if aE == d9 {
		ea = m.G33
		eb = *(*int32)(unsafe.Add(a, uint32(ea)+44))
		ec = m.T0[eb].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		V = ec
		goto T
	}
	ed = m.G1
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[163])))
	ef = m.Env.PyObject_Format(m, e, ee)
	a = m.M
	V = ef
	goto T
aF:
	ej = m.Env.PyObject_GetAttr(m, v, bZ)
	a = m.M
	c = ej
	goto aG
aH:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ek = m.G20
	if aF != ek {
		goto aW
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if b2 <= 1073741823 {
		goto aX
	}
	k = c
v:
	b5 = m.G1
	ex = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ex
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	ey = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Z = 2
	b8 = ey + ez + eA + Z
	aH = 25
	aI = 31
	aJ = 7
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	ca = b7<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b7)>>(uint(Z)%32))&aJ | (b6<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b6)>>(uint(Z)%32))&aJ) | (b9<<(uint(aH)%32)>>(uint(aI)%32) + int32(uint32(b9)>>(uint(Z)%32))&aJ)
	cb = 4
	if ca < cb {
		goto aY
	}
	aK = cb
aZ:
	eB = *(*int32)(unsafe.Add(a, uint32(b5+403088+aK<<2)))
	n = m.Env.PyUnicode_New(m, b8, eB)
	a = m.M
	if n == 0 {
		goto f
	}
	aa = aK >> 1
	cc = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if cc&32 == 0 {
		goto a0
	}
	if cc&64 != 0 {
		goto a1
	}
	cd = 28
a2:
	ce = n + cd
a3:
	cf = int32(base.Ui32(int32(2147483647)) >> (uint(aa) % 32))
	if cf < b8 {
		goto U
	}
	cg = 0
	y = cg
	aL = cg
a4:
	C = *(*int32)(unsafe.Add(a, uint32(b+80+aL)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		cl = y
		goto a5
	}
	if cf-D < y {
		goto U
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)+16))
	if aM&32 == 0 {
		goto a6
	}
	if aM&64 != 0 {
		goto a7
	}
	ch = 28
a8:
	ci = C + ch
a9:
	if int32(uint32(aM)>>2)&7 != int32(1)<<(uint(aa)%32) {
		goto ba
	}
	cj = D << (uint(aa) % 32)
	if cj == 0 {
		goto w
	}
	base.MemoryCopy(m, int32(int64(ce)+int64(y<<(uint(aa)%32))), ci, cj)
w:
	cl = D + y
a5:
	cm = aL + 4
	if cm != 16 {
		y = cl
		aL = cm
		goto a4
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cn {
		goto V
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	if co != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
V:
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cp {
		goto W
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cq
	if cq != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
W:
	cr = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cr {
		goto X
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cs
	if cs != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
X:
	p = b
	N = n
	O = e
	goto ar
Y:
	if 1073741823 < aG {
		k = Y
		goto v
	}
	b4 = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b4
	if b4 != 0 {
		k = Y
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = Y
	goto v
aW:
	el = m.G34
	if aF != el {
		goto bb
	}
	em = m.G34
	en = *(*int32)(unsafe.Add(a, uint32(em)+44))
	eo = m.T0[en].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	X = eo
Z:
	if X != 0 {
		goto bc
	}
	E = g
	F = c
	G = 0
	goto r
aX:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	aG = b3
	Y = c
	goto Y
bb:
	ep = m.G33
	if aF == ep {
		eq = m.G33
		er = *(*int32)(unsafe.Add(a, uint32(eq)+44))
		es = m.T0[er].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		X = es
		goto Z
	}
	et = m.G1
	eu = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[163])))
	ev = m.Env.PyObject_Format(m, c, eu)
	a = m.M
	X = ev
	goto Z
bc:
	ew = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = ew
	Y = X
	goto Y
f:
	E = g
	F = b1
	G = k
	goto r
aY:
	aK = ca
	goto aZ
a0:
	eC = *(*int32)(unsafe.Add(a, uint32(n)+28))
	ce = eC
	goto a3
a1:
	cd = 20
	goto a2
aa:
	ct = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ct {
		goto f
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cu
	if cu != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto f
U:
	eF = m.G1
	eG = m.G28
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	m.Env.PyErr_SetString(m, eH, eF+50295)
	a = m.M
	goto aa
a6:
	eD = *(*int32)(unsafe.Add(a, uint32(C)+28))
	ci = eD
	goto a9
a7:
	ch = 20
	goto a8
ba:
	ck = 0
	eE = m.Env.PyUnicode_CopyCharacters(m, n, y, C, ck, D)
	a = m.M
	if eE < ck {
		goto aa
	}
	goto w
	goto w
}
func Fn8444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 24961
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+94797, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn8063(m, dn+74138, 1415, dn+1558)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 24961
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+94797, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn8063(m, bf+74138, 1416, bf+1558)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn8248(m, l3, a2, b+112, b+104, l2, aq, dv+74495)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn8248(m, l3, a2, b+112, b+104, l2, aq, dq+74495)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G31
	if bg == dF {
		goto ao
	}
	dG = m.G30
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[168])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[169])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[170])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 1418
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn8063(m, da+74138, R, da+1558)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn8323(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 24961
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G24
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+48057, b+32)
	a = m.M
aw:
	aT = 0
	aU = 1416
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn8063(m, cU+74138, ac, cU+1558)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 1418
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 1416
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G24
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+94881, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 24961
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G24
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+48057, b+16)
	a = m.M
aE:
	v = 1416
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 95378
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn8324(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 1416
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn8070(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn8056(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[168])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[171])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 1419
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 1419
	goto c
P:
	b3 = Fn8070(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 1419
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G21
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[172])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 1419
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[173])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 1419
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[173])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 1420
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[174])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 1420
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[174])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 1420
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[173])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 1421
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[175])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 1421
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[175])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 1421
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 95378
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn8498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var do, b, a1, dp, aq, a2, aA, a3, aB, a4, dq, dr, aC, a5, aD, a6 int32
	var ar, ds, dt, du, dv, dw, a7, aE, aF, a8, dx, a9, ba, aG, H, I int32
	var dy, dz, dA, dB, bb, dC, c, bc, dD, dE, f, bd, be, bf, bg, dF int32
	var dG, bh, bi, as, bj, dH, bk, aH, bl, bm, V, dI, dJ, dK, dL, bn int32
	var bo, bp, dM, dN, dO, at, bq, aI, br, bs, bt, aJ, W, X, bu, bv int32
	var g, bw, bx, by, dP, aK, r, Y, bz, dQ, dR, bA, bB, bC, bD, bE int32
	var d, e, bF, dS, aL, dT, Z, bG, bH, dU, dV, dW, bI, i, dX, bJ int32
	var dY, bK, dZ, d0, j, bL, bM, bN, d1, d2, aM, aN, bO, bP, bQ, bR int32
	var bS, aa, J, bT, au, bU, bV, bW, bX, bY, bZ, b0, d3, aO, d4, ab int32
	var b1, b2, d5, d6, d7, b3, h, n, b4, b5, d8, d9, aP, aQ, b6, b7 int32
	var b8, b9, K, ca, s, cb, ea, eb, t, cc, u, cd, ce, cf, cg, ch int32
	var ci, cj, ck, aR, cl, cm, cn, ec, co, ed, cp, ee, ef, cq, cr, cs int32
	var eg, ct, eh, cu, ei, ej, k, ek, cv, el, cw, em, en, o, cx, cy int32
	var eo, cz, ep, cA, eq, er, cB, aS, cC, cD, es, cE, et, cF, eu, ev int32
	var l, ew, cG, ex, cH, ey, ez, p, cI, cJ, eA, cK, eB, cL, eC, eD int32
	var cM, cN, cO, cP, cQ, cR, v, w, x, y, cS, cT, ac, cU, cV, cW int32
	var cX, eE, cY, cZ, eF, eG, eH, aT, aU, aV, aW, aX, aY, aZ, ad, ae int32
	var af, ag, ah, ai, c0, c1, aj, ak, al, am, an, L, N, O, P, Q int32
	var c2, c3, z, A, B, C, c4, c5, c6, c7, c8, c9, R, D, E, da int32
	var a0, S, T, U, db, dc, F, G, dd, de, q, av, df, dg, aw, dh int32
	var di, ao, ax, eI, eJ, eK, ay, dj, dk, az, dl, dm, dn, ap int32
	var eL int64
	_, _, _, _, _ = du, dL, dO, eH, eK
	do = m.G0
	b = do - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	a1 = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = dp
	eL = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eL
	if l3 == 0 {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto e
	}
	if aq == 0 {
		goto u
	}
	a2 = l1 + l2<<2
	switch l2 {
	case 0:
		goto Z
	case 1:
		goto v
	case 2:
		goto aa
	default:
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ar + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar + 24961
	ds = m.G10
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_Format(m, dt, ar+94797, b+48)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az == 0 {
		goto k
	}
	dl = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < dl {
		goto k
	}
	dm = dl + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = dm
	if dm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
k:
	dn = m.G1
	Fn8063(m, dn+74105, 2209, dn+1558)
	a = m.M
	ap = 0
g:
	m.G0 = b + 128
	return ap
e:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay == 0 {
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < dj {
		goto f
	}
	dk = dj + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = dk
	if dk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = ao
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ax + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax + 24961
	eI = m.G10
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)))
	eK = m.Env.PyErr_Format(m, eJ, ax+94797, b+80)
	a = m.M
	goto e
ac:
	ao = H + 2
	goto a
ad:
	ao = H + 3
	goto a
h:
	dC = *(*int32)(unsafe.Add(a, uint32(b)+108))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bc + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dC
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	f = m.Env.PyObject_VectorcallMethod(m, dE, b+112, int32(-2147483646), int32(0))
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if f != 0 {
		goto af
	}
	bf = m.G1
	Fn8063(m, bf+74105, 2210, bf+1558)
	a = m.M
	q = 0
i:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av == 0 {
		goto l
	}
	df = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < df {
		goto l
	}
	dg = df + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = dg
	if dg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
l:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aw == 0 {
		ap = q
		goto g
	}
	dh = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dh {
		ap = q
		goto g
	}
	di = dh + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = di
	if di != 0 {
		ap = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	ap = q
	goto g
x:
	a7 = (2 - l2) & 3
	if a7 == 0 {
		aG = l2
		goto ag
	}
	aE = l2
	aF = b + 104 + l2<<2
	a8 = a7
ah:
	dx = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dx == 0 {
		ao = aE
		goto a
	}
	a9 = aE + 1
	ba = a8 + -1
	if ba != 0 {
		aE = a9
		aF = aF + 4
		a8 = ba
		goto ah
	}
	aG = a9
ag:
	if uint32(l2+1) < 3 {
		goto h
	}
	H = aG
	I = b + 104 + aG<<2
ai:
	dy = *(*int32)(unsafe.Add(a, uint32(I)))
	if dy == 0 {
		ao = H
		goto a
	}
	dz = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if dz != 0 {
		goto aj
	}
	ao = H + 1
	goto a
Z:
	dv = m.G1
	dw = Fn8248(m, l3, a2, b+112, b+104, l2, aq, dv+74495)
	a = m.M
	if dw < 0 {
		goto e
	}
	goto x
u:
	if l2 != 2 {
		goto ab
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l1)))
	a5 = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < a5 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = a5 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a6 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a6 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	goto h
v:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a4 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a4 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a4 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	dq = m.G1
	dr = Fn8248(m, l3, a2, b+112, b+104, l2, aq, dq+74495)
	a = m.M
	if dr < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto x
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a3 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a3 + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	goto v
aj:
	dA = *(*int32)(unsafe.Add(a, uint32(I+8)))
	if dA == 0 {
		goto ac
	}
	dB = *(*int32)(unsafe.Add(a, uint32(I+12)))
	if dB == 0 {
		goto ad
	}
	bb = H + 4
	if bb != 2 {
		H = bb
		I = I + 16
		goto ai
	}
	goto h
af:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dF = m.G31
	if bg == dF {
		goto ao
	}
	dG = m.G30
	if bg != dG {
		goto ap
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bh != 2 {
		V = bh
		goto y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(f)+12))
	as = *(*int32)(unsafe.Add(a, uint32(bi)))
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bj {
		bk = bi
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + 1
	dH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bk = dH
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bl <= 1073741823 {
		bs = bl
		bt = as
		aJ = aH
		goto z
	}
	W = as
	X = aH
A:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		d = W
		e = X
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv == 0 {
		bC = f
		bD = W
		bE = X
		goto B
	}
	d = W
	e = X
j:
	bF = m.G1
	dS = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[168])))
	aL = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[176])))
	dT = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	Z = m.Env.X_PyDict_GetItem_KnownHash(m, dS, aL, dT)
	a = m.M
	if Z == 0 {
		goto ar
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		i = Z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bG + 1
	i = Z
C:
	dX = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[170])))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dY)+72))
	if bK == 0 {
		goto as
	}
	dZ = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, i, bJ)
	a = m.M
	j = dZ
at:
	if j != 0 {
		goto au
	}
	bL = 0
	ad = 2212
	ae = bL
	af = bL
	ag = i
	ah = e
	ai = d
D:
	c0 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < c0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = c1
	if c1 != 0 {
		aj = ad
		ak = ae
		al = af
		am = ah
		an = ai
		goto m
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	aj = ad
	ak = ae
	al = af
	am = ah
	an = ai
m:
	if ak == 0 {
		z = aj
		A = al
		B = am
		C = an
		goto n
	}
	L = aj
	N = ak
	O = al
	P = am
	Q = an
o:
	c2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < c2 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = c3
	if c3 != 0 {
		z = L
		A = O
		B = P
		C = Q
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = L
	A = O
	B = P
	C = Q
n:
	if A != 0 {
		goto av
	}
	R = z
	D = C
	E = B
b:
	da = m.G1
	Fn8063(m, da+74105, R, da+1558)
	a = m.M
	a0 = 0
	if D == a0 {
		F = a0
		G = E
		goto p
	}
	S = a0
	T = D
	U = E
q:
	db = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < db {
		F = S
		G = U
		goto p
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = dc
	if dc != 0 {
		F = S
		G = U
		goto p
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = S
	G = U
p:
	if G == 0 {
		q = F
		goto i
	}
	dd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < dd {
		q = F
		goto i
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = de
	if de != 0 {
		q = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	q = F
	goto i
E:
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	R = c6
	D = c8
	E = c9
	goto b
F:
	if aX == 0 {
		aj = aU
		ak = aV
		al = aW
		am = aY
		an = aZ
		goto m
	}
	ad = aU
	ae = aV
	af = aW
	ag = aX
	ah = aY
	ai = aZ
	goto D
G:
	cW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cW {
		goto H
	}
	cX = cW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cX
	if cX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	eE = Fn8323(m)
	a = m.M
	if eE != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	cY = m.G1
	if r != 0 {
		goto ax
	}
	cZ = 24961
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cY + cZ
	eF = m.G24
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	eH = m.Env.PyErr_Format(m, eG, cY+48057, b+32)
	a = m.M
aw:
	aT = 0
	aU = 2210
	aV = aT
	aW = aT
	aX = r
	aY = aT
	aZ = 0
	goto F
c:
	cU = m.G1
	Fn8063(m, cU+74105, ac, cU+1558)
	a = m.M
	S = 0
	T = d
	U = e
	goto q
r:
	ac = 2212
	goto c
d:
	cS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cS {
		R = v
		D = x
		E = y
		goto b
	}
	cT = cS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cT
	if cT == 0 {
		c6 = v
		c7 = w
		c8 = x
		c9 = y
		goto E
	}
	R = v
	D = x
	E = y
	goto b
B:
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
	d = bD
	e = bE
	goto j
az:
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto I
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = by
	if by != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	dP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	r = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if r != 0 {
		goto aA
	}
	cV = 0
	goto G
J:
	bw = 0
	v = 2210
	w = f
	x = bw
	y = bw
	goto d
ap:
	g = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if g != 0 {
		goto az
	}
	goto J
z:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bs + 1
	W = bt
	X = aJ
	goto A
aB:
	at = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bq {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bq + 1
aC:
	aI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	br = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= br {
		W = at
		X = aI
		goto A
	}
	bs = br
	bt = at
	aJ = aI
	goto z
y:
	if V < 3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dI = m.G1
	dJ = m.G24
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	dL = m.Env.PyErr_Format(m, dK, dI+94881, b)
	a = m.M
	goto J
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bm == 2 {
		goto aB
	}
	V = bm
	goto y
aD:
	bn = 0
	if V < bn {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	bo = m.G1
	if V == 1 {
		goto aF
	}
	bp = 24961
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bo + bp
	dM = m.G24
	dN = *(*int32)(unsafe.Add(a, uint32(dM)))
	dO = m.Env.PyErr_Format(m, dN, bo+48057, b+16)
	a = m.M
aE:
	v = 2210
	w = f
	x = bn
	y = 0
	goto d
aF:
	bp = 95378
	goto aG
aA:
	Y = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if Y == 0 {
		cV = 1
		goto G
	}
	bz = 0
	dQ = m.T0[aK].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	dR = Fn8324(m, dQ, 2)
	a = m.M
	if !(bz <= dR) {
		ad = 2210
		ae = Y
		af = g
		ag = r
		ah = 0
		ai = bz
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bA {
		d = r
		e = Y
		goto j
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		d = r
		e = Y
		goto j
	}
	bC = g
	bD = r
	bE = Y
	goto B
ar:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto aH
	}
	dU = m.G15
	dV = *(*int32)(unsafe.Add(a, uint32(dU)))
	dW = m.Env.PyErr_GivenExceptionMatches(m, bH, dV)
	a = m.M
	if dW == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aH:
	bI = Fn8070(m, aL)
	a = m.M
	if bI == 0 {
		goto r
	}
	i = bI
	goto C
as:
	d0 = m.Env.PyObject_GetAttr(m, i, bJ)
	a = m.M
	j = d0
	goto at
au:
	bM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bM {
		goto K
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bN
	if bN != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = m.G21
	if d1 == d2 {
		goto aI
	}
	bS = b + 116
	aa = j
	J = 0
	bT = -2147483646
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	au = Fn8056(m, aa, bS, bT)
	a = m.M
	if J == 0 {
		goto s
	}
	bU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bU {
		goto s
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bV
	if bV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
s:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bW {
		goto L
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bX
	if bX != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
L:
	if au == 0 {
		goto r
	}
	bY = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bY {
		goto M
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = bZ
	if bZ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
M:
	b0 = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[168])))
	aO = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[177])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ab = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aO, d4)
	a = m.M
	if ab == 0 {
		goto aK
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b1 {
		h = ab
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b1 + 1
	h = ab
N:
	n = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if n != 0 {
		goto aL
	}
	L = 2213
	N = h
	O = 0
	P = e
	Q = d
	goto o
aI:
	aM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < bO {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = bO + 1
aM:
	bP = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bP {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bP + 1
aN:
	bQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bQ {
		goto O
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bR
	if bR != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
O:
	bS = b + 112
	aa = aM
	J = aN
	bT = 3
	goto aJ
aK:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto P
	}
	d5 = m.G15
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, b2, d6)
	a = m.M
	if d7 != 0 {
		goto aO
	}
	ac = 2213
	goto c
P:
	b3 = Fn8070(m, aO)
	a = m.M
	if b3 != 0 {
		h = b3
		goto N
	}
	ac = 2213
	goto c
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aL:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = d
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b5 + 1
aQ:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = e
	d8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d9 = m.G21
	if d8 == d9 {
		goto aR
	}
	K = h
	ca = b + 116
	s = 0
	cb = -2147483647
aS:
	ea = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ea
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	eb = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[172])))
	if t != 0 {
		goto aT
	}
	cl = K
	cm = s
	cn = n
aU:
	aU = 2213
	aV = cl
	aW = cm
	aX = cn
	aY = e
	aZ = d
	goto F
aR:
	aP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < b6 {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = b6 + 1
aV:
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < b7 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = b7 + 1
aW:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b8 {
		goto Q
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	if b9 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
Q:
	K = aP
	ca = b + 112
	s = aQ
	cb = 2
	goto aS
aX:
	ec = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[173])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cp == 0 {
		goto aY
	}
	ee = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, u)
	a = m.M
	cq = ee
aZ:
	if 0 <= cq {
		goto a0
	}
	v = 2213
	w = u
	x = d
	y = e
	goto d
aT:
	cc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cc {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = cc + 1
a1:
	u = m.Env.PyObject_Vectorcall(m, K, ca, cb, t)
	a = m.M
	if s == 0 {
		goto t
	}
	cd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cd {
		goto t
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ce
	if ce != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	cf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cf {
		goto R
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cg
	if cg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	ch = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ch {
		goto S
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ci
	if ci != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
S:
	cj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cj {
		goto T
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ck
	if ck != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
T:
	if u != 0 {
		goto aX
	}
	aR = 0
	cl = aR
	cm = aR
	cn = aR
	goto aU
aY:
	ef = m.Env.PyObject_SetAttr(m, c, co, u)
	a = m.M
	cq = ef
	goto aZ
a0:
	cr = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cr {
		goto U
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cs
	if cs != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
U:
	eg = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[173])))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = *(*int32)(unsafe.Add(a, uint32(eh)+72))
	if cu == 0 {
		goto a2
	}
	ei = m.T0[cu].(func(*base.Module, int32, int32) int32)(m, c, ct)
	a = m.M
	k = ei
a3:
	if k != 0 {
		goto a4
	}
	ac = 2214
	goto c
a2:
	ej = m.Env.PyObject_GetAttr(m, c, ct)
	a = m.M
	k = ej
	goto a3
a4:
	ek = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[174])))
	el = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(el)+72))
	if cw == 0 {
		goto a5
	}
	em = m.T0[cw].(func(*base.Module, int32, int32) int32)(m, k, cv)
	a = m.M
	o = em
a6:
	if o != 0 {
		goto a7
	}
	v = 2214
	w = k
	x = d
	y = e
	goto d
a5:
	en = m.Env.PyObject_GetAttr(m, k, cv)
	a = m.M
	o = en
	goto a6
a7:
	cx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cx {
		goto V
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cy
	if cy != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
V:
	eo = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[174])))
	ep = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(ep)+76))
	if cA == 0 {
		goto a8
	}
	eq = m.T0[cA].(func(*base.Module, int32, int32, int32) int32)(m, c, cz, o)
	a = m.M
	cB = eq
a9:
	aS = 0
	if aS <= cB {
		goto ba
	}
	L = 2214
	N = o
	O = aS
	P = e
	Q = d
	goto o
a8:
	er = m.Env.PyObject_SetAttr(m, c, cz, o)
	a = m.M
	cB = er
	goto a9
ba:
	cC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cC {
		goto W
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cD
	if cD != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
W:
	es = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[173])))
	et = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(et)+72))
	if cF == 0 {
		goto bb
	}
	eu = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, c, cE)
	a = m.M
	l = eu
bc:
	if l != 0 {
		goto bd
	}
	ac = 2215
	goto c
bb:
	ev = m.Env.PyObject_GetAttr(m, c, cE)
	a = m.M
	l = ev
	goto bc
bd:
	ew = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[175])))
	ex = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(ex)+72))
	if cH == 0 {
		goto be
	}
	ey = m.T0[cH].(func(*base.Module, int32, int32) int32)(m, l, cG)
	a = m.M
	p = ey
bf:
	if p != 0 {
		goto bg
	}
	L = 2215
	N = l
	O = aS
	P = e
	Q = d
	goto o
be:
	ez = m.Env.PyObject_GetAttr(m, l, cG)
	a = m.M
	p = ez
	goto bf
bg:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto X
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
X:
	eA = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[175])))
	eB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = *(*int32)(unsafe.Add(a, uint32(eB)+76))
	if cL == 0 {
		goto bh
	}
	eC = m.T0[cL].(func(*base.Module, int32, int32, int32) int32)(m, c, cK, p)
	a = m.M
	cM = eC
bi:
	if 0 <= cM {
		goto bj
	}
	v = 2215
	w = p
	x = d
	y = e
	goto d
bh:
	eD = m.Env.PyObject_SetAttr(m, c, cK, p)
	a = m.M
	cM = eD
	goto bi
bj:
	cN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cN {
		goto Y
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cO
	if cO != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
Y:
	cP = m.G5
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < cQ {
		S = cP
		T = d
		U = e
		goto q
	}
	cR = m.G5
	*(*int32)(unsafe.Add(a, uint32(cR))) = cQ + 1
	S = cR
	T = d
	U = e
	goto q
ax:
	cZ = 95378
	goto ay
av:
	c4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if !(c4 <= 1073741823) {
		R = z
		D = C
		E = B
		goto b
	}
	c5 = c4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = c5
	if c5 != 0 {
		R = z
		D = C
		E = B
		goto b
	}
	c6 = z
	c7 = A
	c8 = C
	c9 = B
	goto E
}
func Fn9463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cV, b, x, cW, W, X, av, Y, aw, Z, ax, aa, ay, ab, az, ac int32
	var aA, cX, cY, aB, cZ, aC, c0, aD, ad, aE, c1, aF, c2, aG, ae, aH int32
	var c3, aI, c4, aJ, af, aK, c5, aL, c6, aM, ag, c7, c8, aN, c9, da int32
	var db, y, dc, dd, de, z, aO, aP, e, q, ah, aQ, aR, A, aS, aT int32
	var aU, B, aV, aW, aX, aY, C, aZ, a0, a1, a2, a3, D, a4, ai, aj int32
	var ak, al, a5, am, a6, df, a7, dg, a8, an, dh, a9, di, ba, ao, dj int32
	var bb, dk, bc, ap, dl, bd, dm, be, aq, dn, bf, do, dp, i, j, g int32
	var r, dq, c, dr, ds, bg, n, dt, bh, bi, bj, du, dv, dw, E, bk int32
	var bl, F, bm, bn, G, bo, bp, H, bq, br, I, bs, bt, bu, bv, dx int32
	var dy, bw, dz, dA, s, bx, by, bz, bA, dB, dC, dD, bB, bC, dE, dF int32
	var bD, dG, dH, t, bE, bF, bG, bH, k, dI, bI, dJ, bJ, dK, dL, bK int32
	var bL, bM, dM, bN, dN, bO, dO, dP, bP, bQ, bR, bS, dQ, bT, dR, dS int32
	var bU, dT, bV, dU, bW, dV, dW, bX, bY, dX, ar, dY, u, bZ, b0, dZ int32
	var d0, d1, b1, f, d2, b2, d3, b3, d4, d5, h, J, b4, d6, d7, as int32
	var at, b5, b6, b7, b8, b9, o, v, ca, cb, l, cc, cd, ce, cf, d8 int32
	var cg, d9, ch, ea, eb, ci, cj, ck, ec, cl, ed, cm, ee, ef, eg, eh int32
	var cn, ei, co, ej, cp, ek, el, em, en, cq, eo, ep, eq, er, cr, cs int32
	var ct, cu, cv, es, et, K, cw, cx, cy, cz, eu, cA, ev, cB, ew, ex int32
	var cC, cD, cE, cF, L, N, cG, cH, O, P, d, cI, p, Q, cJ, cK int32
	var R, cL, cM, S, cN, cO, T, cP, cQ, U, cR, cS, V, cT, cU, w int32
	var au, ey, ez, eA int64
	_, _, _ = de, dt, dw
	cV = m.G0
	b = cV - 128
	m.G0 = b
	au = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = au
	x = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cW
	ey = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[179])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ey
	ez = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[180])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ez
	eA = *(*int64)(unsafe.Add(a, uint32(x)+uint32(_consts[181])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = eA
	if l3 == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto y
	case 5:
		goto z
	case 6:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 74495
	dt = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	bh = n + 7248
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	if l2 < 1 {
		goto V
	}
	bi = 6
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	if l2 < 1 {
		goto X
	}
	bj = n + 24961
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bj
	du = m.G10
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_Format(m, dv, n+94797, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if E == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if F == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if G == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if H == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if I == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	bu = m.G1
	Fn9351(m, bu+70578, 140, bu+3646)
	a = m.M
	w = 0
c:
	m.G0 = b + 128
	return w
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto o
	}
	cL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cL {
		goto o
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = cM
	if cM != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cN {
		goto p
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cO
	if cO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
p:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto q
	}
	cP = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cP {
		goto q
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cQ
	if cQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
q:
	U = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if U == 0 {
		goto r
	}
	cR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cR {
		goto r
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cS
	if cS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
r:
	V = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if V == 0 {
		w = p
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cT {
		w = p
		goto c
	}
	cU = cT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cU
	if cU != 0 {
		w = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	w = p
	goto c
a:
	cI = m.G1
	Fn9351(m, cI+70578, d, cI+3646)
	a = m.M
	p = 0
	goto m
d:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = O
	goto a
A:
	dB = m.G5
	if i == dB {
		goto B
	}
	dC = m.G1
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[184])))
	bB = Fn9464(m, i, dD)
	a = m.M
	if 0 <= bB {
		goto Z
	}
	d = 150
	goto a
aa:
	if bg == 0 {
		goto A
	}
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dy
	bw = 149
	dz = m.G24
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	s = Fn9344(m, dA, b+68, -2147483647)
	a = m.M
	if s == bv {
		d = bw
		goto a
	}
	bx = 0
	Fn9386(m, s, bx, bx)
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		d = bw
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	bA = 149
	if bz == 0 {
		O = bA
		P = s
		goto d
	}
	d = bA
	goto a
e:
	dq = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if j == dq {
		goto A
	}
	dr = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[184])))
	bg = Fn9464(m, j, ds)
	a = m.M
	if 0 <= bg {
		goto aa
	}
	d = 148
	goto a
t:
	e = 0
	q = 1
	switch l2 + -1 {
	case 0:
		ai = e
		aj = e
		ak = e
		al = e
		a5 = q
		goto C
	case 1:
		a0 = e
		a1 = q
		a2 = e
		a3 = e
		goto D
	case 2:
		aW = e
		aX = q
		aY = e
		goto E
	case 3:
		aT = e
		aU = q
		goto F
	case 4:
		aR = q
		goto G
	case 5:
		goto ab
	default:
		goto S
	}
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
u:
	cX = m.G1
	cY = Fn9438(m, l3, l1+l2<<2, b+64, b+96, l2, W, cX+74495)
	a = m.M
	if cY < 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if aB != 0 {
		ad = aB
		goto ac
	}
	cZ = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < aC {
		goto ad
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = aC + 1
ad:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aD
	ad = aD
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aE != 0 {
		ae = aE
		goto ae
	}
	c1 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < aF {
		goto af
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aG
	ae = aG
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aH != 0 {
		af = aH
		goto ag
	}
	c3 = m.G12
	aI = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < aI {
		goto ah
	}
	c4 = m.G12
	*(*int32)(unsafe.Add(a, uint32(c4))) = aI + 1
ah:
	aJ = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aJ
	af = aJ
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aK != 0 {
		ag = aK
		goto ai
	}
	c5 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < aL {
		goto aj
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	ag = aM
ai:
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if c7 != 0 {
		goto ak
	}
	c8 = m.G11
	aN = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < aN {
		goto al
	}
	c9 = m.G11
	*(*int32)(unsafe.Add(a, uint32(c9))) = aN + 1
al:
	da = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = da
ak:
	if l2 != 0 {
		i = ag
		j = ad
		g = ae
		r = af
		goto e
	}
	db = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if db != 0 {
		i = ag
		j = ad
		g = ae
		r = af
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 95378
	dc = m.G10
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, y+94797, b+32)
	a = m.M
	goto g
v:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	goto u
w:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto v
x:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	goto w
y:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	goto x
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	goto y
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto z
C:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	a6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a6 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	if aj != 0 {
		an = aj
		goto at
	}
	df = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < a7 {
		goto au
	}
	dg = m.G5
	*(*int32)(unsafe.Add(a, uint32(dg))) = a7 + 1
au:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a8
	an = a8
at:
	if ak != 0 {
		ao = ak
		goto av
	}
	dh = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < a9 {
		goto aw
	}
	di = m.G5
	*(*int32)(unsafe.Add(a, uint32(di))) = a9 + 1
aw:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ba
	ao = ba
av:
	if al != 0 {
		ap = al
		goto ax
	}
	dj = m.G12
	bb = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < bb {
		goto ay
	}
	dk = m.G12
	*(*int32)(unsafe.Add(a, uint32(dk))) = bb + 1
ay:
	bc = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bc
	ap = bc
ax:
	if ai != 0 {
		aq = ai
		goto az
	}
	dl = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < bd {
		goto aA
	}
	dm = m.G5
	*(*int32)(unsafe.Add(a, uint32(dm))) = bd + 1
aA:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = be
	aq = be
az:
	if a5 == 0 {
		i = aq
		j = an
		g = ao
		r = ap
		goto e
	}
	dn = m.G11
	bf = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < bf {
		goto aB
	}
	do = m.G11
	*(*int32)(unsafe.Add(a, uint32(do))) = bf + 1
aB:
	dp = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	i = aq
	j = an
	g = ao
	r = ap
	goto e
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a4 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	ai = a0
	aj = D
	ak = a3
	al = a2
	a5 = a1
	goto C
E:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	a0 = aW
	a1 = aX
	a2 = aY
	a3 = C
	goto D
F:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aV + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	aW = aT
	aX = aU
	aY = B
	goto E
G:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aS {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aS + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	aT = A
	aU = aR
	goto F
ab:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ah
	aR = 0
	goto G
T:
	bh = n + 7675
	goto U
V:
	bi = 1
	goto W
X:
	bj = n + 95378
	goto Y
B:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto aH
	}
	d = 152
	goto a
Z:
	if bB == 0 {
		goto B
	}
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bC
	dE = m.G1
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	bD = 151
	dG = m.G24
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	t = Fn9344(m, dH, b+68, -2147483647)
	a = m.M
	if t == bC {
		d = bD
		goto a
	}
	bE = 0
	Fn9386(m, t, bE, bE)
	a = m.M
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bF {
		d = bD
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bG
	bH = 151
	if bG == 0 {
		O = bH
		P = t
		goto d
	}
	d = bH
	goto a
aH:
	dI = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dI)+uint32(_consts[182])))
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(dJ)+76))
	if bJ == 0 {
		goto aI
	}
	dK = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, c, bI, k)
	a = m.M
	bK = dK
aJ:
	if 0 <= bK {
		goto aK
	}
	L = 152
	N = k
aL:
	cG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cG {
		d = L
		goto a
	}
	cH = cG + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cH
	if cH != 0 {
		d = L
		goto a
	}
	O = L
	P = N
	goto d
aI:
	dL = m.Env.PyObject_SetAttr(m, c, bI, k)
	a = m.M
	bK = dL
	goto aJ
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bL {
		goto H
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bM
	if bM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	dM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dM)+uint32(_consts[183])))
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dN)+76))
	if bO == 0 {
		goto aM
	}
	dO = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, c, bN, j)
	a = m.M
	bP = dO
aN:
	if 0 <= bP {
		goto aO
	}
	d = 153
	goto a
aM:
	dP = m.Env.PyObject_SetAttr(m, c, bN, j)
	a = m.M
	bP = dP
	goto aN
aO:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[184])))
	bS = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[185])))
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(dQ)+76))
	if bT == 0 {
		goto aP
	}
	dR = m.T0[bT].(func(*base.Module, int32, int32, int32) int32)(m, c, bS, bR)
	a = m.M
	bU = dR
aQ:
	if 0 <= bU {
		goto aR
	}
	d = 154
	goto a
aP:
	dS = m.Env.PyObject_SetAttr(m, c, bS, bR)
	a = m.M
	bU = dS
	goto aQ
aR:
	dT = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[186])))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dU)+76))
	if bW == 0 {
		goto aS
	}
	dV = m.T0[bW].(func(*base.Module, int32, int32, int32) int32)(m, c, bV, i)
	a = m.M
	bX = dV
aT:
	if 0 <= bX {
		goto aU
	}
	d = 155
	goto a
aS:
	dW = m.Env.PyObject_SetAttr(m, c, bV, i)
	a = m.M
	bX = dW
	goto aT
aU:
	bY = m.G1
	dX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[187])))
	ar = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[188])))
	dY = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, dX, ar, dY)
	a = m.M
	if u == 0 {
		goto aV
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bZ {
		f = u
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bZ + 1
	f = u
I:
	d2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(d2)+uint32(_consts[189])))
	d3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d3)+72))
	if b3 == 0 {
		goto aW
	}
	d4 = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, f, b2)
	a = m.M
	h = d4
aX:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if h == 0 {
		goto aY
	}
	if 1073741823 < J {
		goto J
	}
	b4 = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b4
	if b4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	d6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d7 = m.G21
	if d6 == d7 {
		goto aZ
	}
	b9 = b + 68
	o = 0
	v = h
	ca = -2147483648
a0:
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	l = Fn9344(m, v, b9, ca)
	a = m.M
	if o == cb {
		goto s
	}
	cc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	ce = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ce {
		goto K
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cf
	if cf != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
K:
	if l != 0 {
		goto a1
	}
	d = 156
	goto a
aV:
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto L
	}
	dZ = m.G15
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	d1 = m.Env.PyErr_GivenExceptionMatches(m, b0, d0)
	a = m.M
	if d1 != 0 {
		goto a2
	}
	d = 156
	goto a
L:
	b1 = Fn9354(m, ar)
	a = m.M
	if b1 != 0 {
		f = b1
		goto I
	}
	d = 156
	goto a
a2:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aW:
	d5 = m.Env.PyObject_GetAttr(m, f, b2)
	a = m.M
	h = d5
	goto aX
M:
	if cu == 0 {
		goto f
	}
	cv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cv {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = cv + 1
a3:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	es = m.G1
	et = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	K = m.Env.PyObject_VectorcallMethod(m, et, b+64, int32(-2147483646), int32(0))
	a = m.M
	cw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cw {
		goto N
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	if cx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	if K != 0 {
		goto a4
	}
	d = 163
	goto a
aY:
	if J <= 1073741823 {
		goto a5
	}
	d = 156
	goto a
aZ:
	as = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(h)+12))
	b5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < b5 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = b5 + 1
a6:
	b6 = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < b6 {
		goto a7
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = b6 + 1
a7:
	b7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b7 {
		goto O
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b8
	if b8 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	b9 = b + 64
	o = at
	v = as
	ca = 1
	goto a0
a1:
	d8 = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[190])))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = *(*int32)(unsafe.Add(a, uint32(d9)+76))
	if ch == 0 {
		goto a8
	}
	ea = m.T0[ch].(func(*base.Module, int32, int32, int32) int32)(m, c, cg, l)
	a = m.M
	ci = ea
a9:
	if 0 <= ci {
		goto ba
	}
	L = 156
	N = l
	goto aL
a8:
	eb = m.Env.PyObject_SetAttr(m, c, cg, l)
	a = m.M
	ci = eb
	goto a9
ba:
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto P
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	ec = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ec)+uint32(_consts[191])))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ed)+76))
	if cm == 0 {
		goto bb
	}
	ee = m.G11
	ef = m.T0[cm].(func(*base.Module, int32, int32, int32) int32)(m, c, cl, ee)
	a = m.M
	cn = ef
bc:
	if 0 <= cn {
		goto bd
	}
	d = 159
	goto a
bb:
	eg = m.G11
	eh = m.Env.PyObject_SetAttr(m, c, cl, eg)
	a = m.M
	cn = eh
	goto bc
bd:
	ei = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[192])))
	ej = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(ej)+76))
	if cp == 0 {
		goto be
	}
	ek = m.G11
	el = m.T0[cp].(func(*base.Module, int32, int32, int32) int32)(m, c, co, ek)
	a = m.M
	cq = el
bf:
	if 0 <= cq {
		goto bg
	}
	d = 161
	goto a
be:
	em = m.G11
	en = m.Env.PyObject_SetAttr(m, c, co, em)
	a = m.M
	cq = en
	goto bf
bg:
	eo = m.G12
	if g == eo {
		goto Q
	}
	ep = m.G11
	if g == ep {
		goto Q
	}
	eq = m.G5
	if g != eq {
		goto bh
	}
Q:
	er = m.G12
	cu = base.B2i32(g == er)
	goto M
bh:
	cr = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= cr {
		cu = cr
		goto M
	}
	d = 162
	goto a
a5:
	cs = J + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	ct = 156
	if cs != 0 {
		d = ct
		goto a
	}
	O = ct
	P = f
	goto d
f:
	eu = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[192])))
	ev = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	if cB == 0 {
		goto bi
	}
	ew = m.T0[cB].(func(*base.Module, int32, int32, int32) int32)(m, c, cA, r)
	a = m.M
	cC = ew
bj:
	if 0 <= cC {
		goto bk
	}
	d = 164
	goto a
a4:
	cy = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cy {
		goto f
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cz
	if cz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto f
bi:
	ex = m.Env.PyObject_SetAttr(m, c, cA, r)
	a = m.M
	cC = ex
	goto bj
bk:
	cD = m.G5
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < cE {
		p = cD
		goto m
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = cE + 1
	p = cF
	goto m
}
func Fn11183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, ac, b, ad, r, s, A, ae, af, d, j, ag, ah, ai, k, B int32
	var c, aj, C, ak, D, al, l, am, an, ao, E, F, ap, n, G, H int32
	var aq, I, ar, J, as, at, e, au, K, av, L, aw, ax, g, t, u int32
	var N, ay, O, az, P, aA, aB, h, aC, Q, aD, R, aE, aF, o, v int32
	var w, x, y, f, S, T, U, V, W, X, Y, p, q, Z, aa, ab int32
	var i int32
	var aG int64
	_, _ = ai, ao
	z = 0
	ac = m.G0
	b = ac - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	ad = m.G1
	aG = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[196])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == z {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto a
	}
	if r == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 76523
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 95378
	am = m.G10
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = m.Env.PyErr_Format(m, an, l+94797, b)
	a = m.M
a:
	ab = m.G1
	Fn11033(m, ab+76486, 475, ab+2830)
	a = m.M
	i = 0
b:
	m.G0 = b + 80
	return i
f:
	G = 479
	H = 0
	if n != 0 {
		goto k
	}
	t = 0
	u = G
g:
	N = 0
	v = t
	w = N
	x = u
	y = N
h:
	S = v
	T = w
	U = x
	V = y
	W = 0
l:
	Fn11010(m, n)
	a = m.M
	Fn11010(m, S)
	a = m.M
	Fn11010(m, T)
	a = m.M
	Fn11010(m, V)
	a = m.M
	Fn11010(m, W)
	a = m.M
	X = m.G1
	Fn11033(m, X+76486, U, X+2830)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		i = H
		goto b
	}
	p = H
	q = Y
m:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Z {
		i = p
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aa
	if aa != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
	goto b
n:
	ap = m.Env.PyObject_GetAttr(m, c, C)
	a = m.M
	n = ap
	goto f
o:
	if d == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	aj = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[197])))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	D = *(*int32)(unsafe.Add(a, uint32(ak)+72))
	if D == 0 {
		goto n
	}
	al = m.T0[D].(func(*base.Module, int32, int32) int32)(m, c, C)
	a = m.M
	n = al
	goto f
d:
	if l2 != 1 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	c = k
	goto c
e:
	ae = m.G1
	af = Fn11118(m, l3, l1+l2<<2, b+64, b+76, l2, r, ae+76523)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af < 0 {
		goto o
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 76523
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j + 95378
	ag = m.G10
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, j+94797, b+32)
	a = m.M
	goto a
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = A + 1
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	goto e
r:
	f = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if f == 0 {
		S = e
		T = g
		U = G
		V = h
		W = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = n
	p = f
	q = c
	goto m
s:
	ay = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[200])))
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = *(*int32)(unsafe.Add(a, uint32(az)+72))
	if P == 0 {
		goto t
	}
	aA = m.T0[P].(func(*base.Module, int32, int32) int32)(m, c, O)
	a = m.M
	h = aA
u:
	if h != 0 {
		goto v
	}
	v = e
	w = g
	x = 482
	y = 0
	goto h
k:
	aq = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[198])))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = *(*int32)(unsafe.Add(a, uint32(ar)+72))
	if J == 0 {
		goto w
	}
	as = m.T0[J].(func(*base.Module, int32, int32) int32)(m, c, I)
	a = m.M
	e = as
x:
	if e != 0 {
		goto y
	}
	t = 0
	u = 480
	goto g
w:
	at = m.Env.PyObject_GetAttr(m, c, I)
	a = m.M
	e = at
	goto x
y:
	au = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[199])))
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	L = *(*int32)(unsafe.Add(a, uint32(av)+72))
	if L == 0 {
		goto z
	}
	aw = m.T0[L].(func(*base.Module, int32, int32) int32)(m, c, K)
	a = m.M
	g = aw
A:
	if g != 0 {
		goto s
	}
	t = e
	u = 481
	goto g
z:
	ax = m.Env.PyObject_GetAttr(m, c, K)
	a = m.M
	g = ax
	goto A
t:
	aB = m.Env.PyObject_GetAttr(m, c, O)
	a = m.M
	h = aB
	goto u
v:
	aC = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[201])))
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+72))
	if R == 0 {
		goto B
	}
	aE = m.T0[R].(func(*base.Module, int32, int32) int32)(m, c, Q)
	a = m.M
	o = aE
C:
	if o != 0 {
		goto r
	}
	v = e
	w = g
	x = 483
	y = h
	goto h
B:
	aF = m.Env.PyObject_GetAttr(m, c, Q)
	a = m.M
	o = aF
	goto C
}
