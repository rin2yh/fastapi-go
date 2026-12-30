//go:build !arm64 && !amd64

package p84

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p83"
	"unsafe"
)

func Fn614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, co, b, au, aa, ab, av, ac, aw, ad, ax, ae, cp, cq, ay, cr int32
	var az, cs, aA, N, ct, af, cu, O, aB, ag, ah, aC, ai, aD, cv, aE int32
	var cw, aF, z, cx, aG, aH, cy, cz, cA, A, f, g, aI, aJ, aK, cB int32
	var aj, cC, B, aL, aM, cD, cE, cF, aN, j, cG, cH, ak, al, aO, aP int32
	var aQ, aR, aS, C, r, aT, d, aU, aV, aW, aX, aY, cI, cJ, aZ, a0 int32
	var P, a1, cK, a2, am, a3, a4, D, cL, cM, cN, cO, an, a5, a6, a7 int32
	var cP, cQ, cR, Q, a8, ao, a9, ba, ap, bb, E, F, bc, bd, h, be int32
	var bf, cS, aq, k, q, cT, cU, bg, bh, bi, bj, bk, c, e, bl, bm int32
	var bn, bo, cV, cW, bp, bq, cX, cY, br, i, bs, bt, cZ, c0, c1, c2 int32
	var bu, bv, bw, bx, by, bz, bA, bB, c3, c4, s, bC, bD, c5, c6, R int32
	var bE, bF, G, ar, as, bG, bH, bI, c7, bJ, bK, c8, c9, da, bL, H int32
	var bM, bN, at, bO, bP, bQ, bR, bS, t, u, v, w, x, bT, bU, bV int32
	var bW, bX, bY, bZ, l, n, o, p, b0, b1, b2, b3, I, b4, b5, J int32
	var y, K, b6, b7, b8, b9, S, ca, cb, T, cc, cd, U, ce, cf, cg int32
	var V, db, dc, dd, W, ch, ci, X, cj, ck, Y, cl, cm, cn, L int32
	var de, df int64
	_, _, _, _, _, _ = cx, cA, cO, cR, da, dd
	Z = 0
	co = m.G0
	b = co - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	au = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	if l3 == Z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 96823
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 6360
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Z
	}
	aH = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, z+124823, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cn = m.G1
	Fn389(m, cn+96772, 934, cn+2451)
	a = m.M
	L = 0
d:
	m.G0 = b + 144
	return L
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 96823
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30796
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+124823, b+80)
	a = m.M
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	aK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aj, cC)
	a = m.M
	if B == 0 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
	j = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cH = m.G43
	if cG == cH {
		goto ae
	}
	aS = b + 116
	C = j
	r = 0
	aT = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	d = Fn400(m, C, aS, aT)
	a = m.M
	if r == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if aY == cI {
		goto ag
	}
	cJ = m.G20
	if aY != cJ {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 2 {
		D = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		a2 = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK
ai:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		ba = P
		ap = am
		bb = a3
		goto y
	}
	E = P
	F = am
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		c = E
		e = F
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bi = d
		bj = E
		bk = F
		goto A
	}
	c = E
	e = F
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[4])))
	if e != cW {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp <= 1073741823 {
		goto ak
	}
	J = c
	y = e
	K = e
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		L = y
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		L = y
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		L = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = y
	goto d
q:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto G
	case 1:
		goto al
	default:
		goto W
	}
r:
	ae = 0
	cp = m.G1
	cq = Fn526(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+96823, ae)
	a = m.M
	if cq < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		N = ay
		goto am
	}
	cr = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < az {
		goto an
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = az + 1
an:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	N = aA
am:
	if 1 < uint32(l2) {
		A = N
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ct == 0 {
		cg = l2
		goto u
	}
	af = l2 + 1
	if af == 2 {
		A = N
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+128+af<<2)))
	if cu == 0 {
		cg = af
		goto u
	}
	A = N
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	goto s
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	goto t
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	if ag != 0 {
		A = ag
		goto b
	}
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		goto at
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	A = aF
	goto b
al:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	ag = O
	goto G
X:
	aG = z + 7330
	goto Y
Z:
	aH = 2
	goto aa
H:
	if I == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = b3
	y = b2
	K = b1
	goto D
a:
	b0 = m.G1
	Fn389(m, b0+96772, n, b0+2451)
	a = m.M
	b1 = l
	b2 = 0
	b3 = o
	I = p
	goto H
l:
	l = f
	n = 935
	o = g
	p = 0
	goto a
ad:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aM, cE)
	a = m.M
	if cF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn411(m, aj)
	a = m.M
	if aN == 0 {
		goto l
	}
	j = aN
	goto v
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aS = b + 112
	C = ak
	r = al
	aT = 3
	goto af
J:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	l = bW
	n = bX
	o = bY
	p = bZ
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bV = t
	bW = u
	bX = v
	bY = w
	bZ = x
	goto J
ay:
	l = f
	n = 935
	o = g
	p = bL
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	at = 0
	bO = 935
	if H == at {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	bR = 0
	bS = 935
	if bQ != 0 {
		l = f
		n = bS
		o = g
		p = bR
		goto a
	}
	bV = H
	bW = f
	bX = bS
	bY = g
	bZ = bR
	goto J
M:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	c7 = Fn555(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 30796
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+60307, b+64)
	a = m.M
az:
	bL = 0
	if k == bL {
		goto ay
	}
	H = 0
	goto K
p:
	l = e
	n = ar
	o = c
	p = as
	goto a
O:
	if bx == 0 {
		goto aC
	}
	by = m.G30
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		G = by
		goto g
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	G = bA
g:
	b1 = e
	b2 = G
	b3 = c
	I = i
	goto H
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	H = h
	goto K
A:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c = bj
	e = bk
	goto e
aE:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bG = 0
	goto M
R:
	t = d
	u = f
	v = 935
	w = g
	x = 0
	goto f
ah:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
	E = ba
	F = ap
	goto z
aG:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a9 {
		E = Q
		F = ao
		goto z
	}
	ba = Q
	ap = ao
	bb = a9
	goto y
x:
	if D < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cL = m.G1
	cM = m.G25
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+124907, b+32)
	a = m.M
	goto R
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 2 {
		goto aG
	}
	D = a4
	goto x
aI:
	an = 0
	a5 = 935
	if D < an {
		t = d
		u = f
		v = a5
		w = g
		x = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a6 = m.G1
	if D == 1 {
		goto aJ
	}
	a7 = 30796
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+60307, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 125401
	goto aK
aF:
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bG = 1
		goto M
	}
	cT = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn558(m, cT)
	a = m.M
	if cU < 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		c = k
		e = q
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		c = k
		e = q
		goto e
	}
	bi = h
	bj = k
	bk = q
	goto A
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	br = 0
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	ar = 938
	as = br
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	J = c
	y = e
	K = e
	goto D
aM:
	cZ = m.G31
	if i == cZ {
		goto T
	}
	c0 = m.G30
	if i == c0 {
		goto T
	}
	c1 = m.G5
	if i != c1 {
		goto aN
	}
T:
	c2 = m.G31
	bx = base.B2i32(i == c2)
	goto O
aN:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto O
	}
	ar = 939
	as = i
	goto p
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if s == 0 {
		ar = 941
		as = i
		goto p
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[7])))
	R = Fn615(m, s, c6)
	a = m.M
	if R == 0 {
		t = s
		u = e
		v = 941
		w = c
		x = i
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		G = R
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		G = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = R
	goto g
aA:
	bK = 125401
	goto aB
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, co, b, au, aa, ab, av, ac, aw, ad, ax, ae, cp, cq, ay, cr int32
	var az, cs, aA, N, ct, af, cu, O, aB, ag, ah, aC, ai, aD, cv, aE int32
	var cw, aF, z, cx, aG, aH, cy, cz, cA, A, f, g, aI, aJ, aK, cB int32
	var aj, cC, B, aL, aM, cD, cE, cF, aN, j, cG, cH, ak, al, aO, aP int32
	var aQ, aR, aS, C, r, aT, d, aU, aV, aW, aX, aY, cI, cJ, aZ, a0 int32
	var P, a1, cK, a2, am, a3, a4, D, cL, cM, cN, cO, an, a5, a6, a7 int32
	var cP, cQ, cR, Q, a8, ao, a9, ba, ap, bb, E, F, bc, bd, h, be int32
	var bf, cS, aq, k, q, cT, cU, bg, bh, bi, bj, bk, c, e, bl, bm int32
	var bn, bo, cV, cW, bp, bq, cX, cY, br, i, bs, bt, cZ, c0, c1, c2 int32
	var bu, bv, bw, bx, by, bz, bA, bB, c3, c4, s, bC, bD, c5, c6, R int32
	var bE, bF, G, ar, as, bG, bH, bI, c7, bJ, bK, c8, c9, da, bL, H int32
	var bM, bN, at, bO, bP, bQ, bR, bS, t, u, v, w, x, bT, bU, bV int32
	var bW, bX, bY, bZ, l, n, o, p, b0, b1, b2, b3, I, b4, b5, J int32
	var y, K, b6, b7, b8, b9, S, ca, cb, T, cc, cd, U, ce, cf, cg int32
	var V, db, dc, dd, W, ch, ci, X, cj, ck, Y, cl, cm, cn, L int32
	var de, df int64
	_, _, _, _, _, _ = cx, cA, cO, cR, da, dd
	Z = 0
	co = m.G0
	b = co - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	au = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	if l3 == Z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 104612
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 6360
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Z
	}
	aH = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, z+124823, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cn = m.G1
	Fn389(m, cn+104561, 952, cn+2451)
	a = m.M
	L = 0
d:
	m.G0 = b + 144
	return L
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 104612
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30796
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+124823, b+80)
	a = m.M
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	aK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aj, cC)
	a = m.M
	if B == 0 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
	j = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cH = m.G43
	if cG == cH {
		goto ae
	}
	aS = b + 116
	C = j
	r = 0
	aT = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	d = Fn400(m, C, aS, aT)
	a = m.M
	if r == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if aY == cI {
		goto ag
	}
	cJ = m.G20
	if aY != cJ {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 2 {
		D = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		a2 = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK
ai:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		ba = P
		ap = am
		bb = a3
		goto y
	}
	E = P
	F = am
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		c = E
		e = F
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bi = d
		bj = E
		bk = F
		goto A
	}
	c = E
	e = F
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[4])))
	if e != cW {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp <= 1073741823 {
		goto ak
	}
	J = c
	y = e
	K = e
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		L = y
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		L = y
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		L = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = y
	goto d
q:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto G
	case 1:
		goto al
	default:
		goto W
	}
r:
	ae = 0
	cp = m.G1
	cq = Fn526(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+104612, ae)
	a = m.M
	if cq < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		N = ay
		goto am
	}
	cr = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < az {
		goto an
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = az + 1
an:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	N = aA
am:
	if 1 < uint32(l2) {
		A = N
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ct == 0 {
		cg = l2
		goto u
	}
	af = l2 + 1
	if af == 2 {
		A = N
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+128+af<<2)))
	if cu == 0 {
		cg = af
		goto u
	}
	A = N
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	goto s
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	goto t
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	if ag != 0 {
		A = ag
		goto b
	}
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		goto at
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	A = aF
	goto b
al:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	ag = O
	goto G
X:
	aG = z + 7330
	goto Y
Z:
	aH = 2
	goto aa
H:
	if I == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = b3
	y = b2
	K = b1
	goto D
a:
	b0 = m.G1
	Fn389(m, b0+104561, n, b0+2451)
	a = m.M
	b1 = l
	b2 = 0
	b3 = o
	I = p
	goto H
l:
	l = f
	n = 953
	o = g
	p = 0
	goto a
ad:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aM, cE)
	a = m.M
	if cF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn411(m, aj)
	a = m.M
	if aN == 0 {
		goto l
	}
	j = aN
	goto v
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aS = b + 112
	C = ak
	r = al
	aT = 3
	goto af
J:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	l = bW
	n = bX
	o = bY
	p = bZ
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bV = t
	bW = u
	bX = v
	bY = w
	bZ = x
	goto J
ay:
	l = f
	n = 953
	o = g
	p = bL
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	at = 0
	bO = 953
	if H == at {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	bR = 0
	bS = 953
	if bQ != 0 {
		l = f
		n = bS
		o = g
		p = bR
		goto a
	}
	bV = H
	bW = f
	bX = bS
	bY = g
	bZ = bR
	goto J
M:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	c7 = Fn555(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 30796
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+60307, b+64)
	a = m.M
az:
	bL = 0
	if k == bL {
		goto ay
	}
	H = 0
	goto K
p:
	l = e
	n = ar
	o = c
	p = as
	goto a
O:
	if bx == 0 {
		goto aC
	}
	by = m.G30
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		G = by
		goto g
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	G = bA
g:
	b1 = e
	b2 = G
	b3 = c
	I = i
	goto H
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	H = h
	goto K
A:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c = bj
	e = bk
	goto e
aE:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bG = 0
	goto M
R:
	t = d
	u = f
	v = 953
	w = g
	x = 0
	goto f
ah:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
	E = ba
	F = ap
	goto z
aG:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a9 {
		E = Q
		F = ao
		goto z
	}
	ba = Q
	ap = ao
	bb = a9
	goto y
x:
	if D < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cL = m.G1
	cM = m.G25
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+124907, b+32)
	a = m.M
	goto R
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 2 {
		goto aG
	}
	D = a4
	goto x
aI:
	an = 0
	a5 = 953
	if D < an {
		t = d
		u = f
		v = a5
		w = g
		x = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a6 = m.G1
	if D == 1 {
		goto aJ
	}
	a7 = 30796
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+60307, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 125401
	goto aK
aF:
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bG = 1
		goto M
	}
	cT = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn558(m, cT)
	a = m.M
	if cU < 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		c = k
		e = q
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		c = k
		e = q
		goto e
	}
	bi = h
	bj = k
	bk = q
	goto A
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	br = 0
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	ar = 956
	as = br
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	J = c
	y = e
	K = e
	goto D
aM:
	cZ = m.G31
	if i == cZ {
		goto T
	}
	c0 = m.G30
	if i == c0 {
		goto T
	}
	c1 = m.G5
	if i != c1 {
		goto aN
	}
T:
	c2 = m.G31
	bx = base.B2i32(i == c2)
	goto O
aN:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto O
	}
	ar = 957
	as = i
	goto p
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if s == 0 {
		ar = 959
		as = i
		goto p
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[7])))
	R = Fn618(m, s, c6)
	a = m.M
	if R == 0 {
		t = s
		u = e
		v = 959
		w = c
		x = i
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		G = R
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		G = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = R
	goto g
aA:
	bK = 125401
	goto aB
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, co, b, au, aa, ab, av, ac, aw, ad, ax, ae, cp, cq, ay, cr int32
	var az, cs, aA, N, ct, af, cu, O, aB, ag, ah, aC, ai, aD, cv, aE int32
	var cw, aF, z, cx, aG, aH, cy, cz, cA, A, f, g, aI, aJ, aK, cB int32
	var aj, cC, B, aL, aM, cD, cE, cF, aN, j, cG, cH, ak, al, aO, aP int32
	var aQ, aR, aS, C, r, aT, d, aU, aV, aW, aX, aY, cI, cJ, aZ, a0 int32
	var P, a1, cK, a2, am, a3, a4, D, cL, cM, cN, cO, an, a5, a6, a7 int32
	var cP, cQ, cR, Q, a8, ao, a9, ba, ap, bb, E, F, bc, bd, h, be int32
	var bf, cS, aq, k, q, cT, cU, bg, bh, bi, bj, bk, c, e, bl, bm int32
	var bn, bo, cV, cW, bp, bq, cX, cY, br, i, bs, bt, cZ, c0, c1, c2 int32
	var bu, bv, bw, bx, by, bz, bA, bB, c3, c4, s, bC, bD, c5, c6, R int32
	var bE, bF, G, ar, as, bG, bH, bI, c7, bJ, bK, c8, c9, da, bL, H int32
	var bM, bN, at, bO, bP, bQ, bR, bS, t, u, v, w, x, bT, bU, bV int32
	var bW, bX, bY, bZ, l, n, o, p, b0, b1, b2, b3, I, b4, b5, J int32
	var y, K, b6, b7, b8, b9, S, ca, cb, T, cc, cd, U, ce, cf, cg int32
	var V, db, dc, dd, W, ch, ci, X, cj, ck, Y, cl, cm, cn, L int32
	var de, df int64
	_, _, _, _, _, _ = cx, cA, cO, cR, da, dd
	Z = 0
	co = m.G0
	b = co - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	au = m.G1
	de = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = de
	df = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = df
	if l3 == Z {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto h
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 114723
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 6360
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 2 {
		goto Z
	}
	aH = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	cy = m.G10
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, z+124823, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if X == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Y == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
j:
	cn = m.G1
	Fn389(m, cn+114638, 961, cn+2451)
	a = m.M
	L = 0
d:
	m.G0 = b + 144
	return L
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if W == 0 {
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ch {
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ci
	if ci != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = cg
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 114723
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 30796
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+124823, b+80)
	a = m.M
	goto h
b:
	f = *(*int32)(unsafe.Add(a, uint32(b)+132))
	g = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aI + 1
ab:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ac:
	aK = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[3])))
	cC = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cB, aj, cC)
	a = m.M
	if B == 0 {
		goto ad
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		j = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aL + 1
	j = B
v:
	cG = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cH = m.G43
	if cG == cH {
		goto ae
	}
	aS = b + 116
	C = j
	r = 0
	aT = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	d = Fn400(m, C, aS, aT)
	a = m.M
	if r == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	if d == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cI = m.G21
	if aY == cI {
		goto ag
	}
	cJ = m.G20
	if aY != cJ {
		goto ah
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aZ != 2 {
		D = aZ
		goto x
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		a2 = a0
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a1 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cK
ai:
	am = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a3 <= 1073741823 {
		ba = P
		ap = am
		bb = a3
		goto y
	}
	E = P
	F = am
z:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		c = E
		e = F
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd == 0 {
		bi = d
		bj = E
		bk = F
		goto A
	}
	c = E
	e = F
e:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto B
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto C
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[4])))
	if e != cW {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp <= 1073741823 {
		goto ak
	}
	J = c
	y = e
	K = e
D:
	b6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b6 {
		goto E
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b7
	if b7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
E:
	b8 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b8 {
		goto F
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b9
	if b9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
F:
	S = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if S == 0 {
		goto m
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto m
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if T == 0 {
		goto n
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if U == 0 {
		L = y
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ce {
		L = y
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = cf
	if cf != 0 {
		L = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	L = y
	goto d
q:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto G
	case 1:
		goto al
	default:
		goto W
	}
r:
	ae = 0
	cp = m.G1
	cq = Fn526(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+114723, ae)
	a = m.M
	if cq < ae {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if ay != 0 {
		N = ay
		goto am
	}
	cr = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < az {
		goto an
	}
	cs = m.G5
	*(*int32)(unsafe.Add(a, uint32(cs))) = az + 1
an:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aA
	N = aA
am:
	if 1 < uint32(l2) {
		A = N
		goto b
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if ct == 0 {
		cg = l2
		goto u
	}
	af = l2 + 1
	if af == 2 {
		A = N
		goto b
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+128+af<<2)))
	if cu == 0 {
		cg = af
		goto u
	}
	A = N
	goto b
s:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ad
	goto r
t:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ac
	goto s
V:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ab
	goto t
G:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ai
	if ag != 0 {
		A = ag
		goto b
	}
	cv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < aE {
		goto at
	}
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(cw))) = aE + 1
at:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aF
	A = aF
	goto b
al:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = O
	ag = O
	goto G
X:
	aG = z + 7330
	goto Y
Z:
	aH = 2
	goto aa
H:
	if I == 0 {
		goto o
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto o
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = b3
	y = b2
	K = b1
	goto D
a:
	b0 = m.G1
	Fn389(m, b0+114638, n, b0+2451)
	a = m.M
	b1 = l
	b2 = 0
	b3 = o
	I = p
	goto H
l:
	l = f
	n = 962
	o = g
	p = 0
	goto a
ad:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto av
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aM, cE)
	a = m.M
	if cF == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aN = Fn411(m, aj)
	a = m.M
	if aN == 0 {
		goto l
	}
	j = aN
	goto v
ae:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+8))
	al = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
aw:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
ax:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto I
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	aS = b + 112
	C = ak
	r = al
	aT = 3
	goto af
J:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	l = bW
	n = bX
	o = bY
	p = bZ
	goto a
f:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bT {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bU
	if bU != 0 {
		l = u
		n = v
		o = w
		p = x
		goto a
	}
	bV = t
	bW = u
	bX = v
	bY = w
	bZ = x
	goto J
ay:
	l = f
	n = 962
	o = g
	p = bL
	goto a
K:
	bM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bM {
		goto L
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bN
	if bN != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
L:
	at = 0
	bO = 962
	if H == at {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bP {
		l = f
		n = bO
		o = g
		p = at
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bQ
	bR = 0
	bS = 962
	if bQ != 0 {
		l = f
		n = bS
		o = g
		p = bR
		goto a
	}
	bV = H
	bW = f
	bX = bS
	bY = g
	bZ = bR
	goto J
M:
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto N
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	c7 = Fn555(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 30796
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+60307, b+64)
	a = m.M
az:
	bL = 0
	if k == bL {
		goto ay
	}
	H = 0
	goto K
p:
	l = e
	n = ar
	o = c
	p = as
	goto a
O:
	if bx == 0 {
		goto aC
	}
	by = m.G30
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		G = by
		goto g
	}
	bA = m.G30
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	G = bA
g:
	b1 = e
	b2 = G
	b3 = c
	I = i
	goto H
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	H = h
	goto K
A:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	c = bj
	e = bk
	goto e
aE:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto Q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Q:
	cS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	k = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aF
	}
	bG = 0
	goto M
R:
	t = d
	u = f
	v = 962
	w = g
	x = 0
	goto f
ah:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aE
	}
	goto R
y:
	*(*int32)(unsafe.Add(a, uint32(ap))) = bb + 1
	E = ba
	F = ap
	goto z
aG:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
aH:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741824 <= a9 {
		E = Q
		F = ao
		goto z
	}
	ba = Q
	ap = ao
	bb = a9
	goto y
x:
	if D < 3 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cL = m.G1
	cM = m.G25
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, cL+124907, b+32)
	a = m.M
	goto R
ag:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 2 {
		goto aG
	}
	D = a4
	goto x
aI:
	an = 0
	a5 = 962
	if D < an {
		t = d
		u = f
		v = a5
		w = g
		x = an
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = D
	a6 = m.G1
	if D == 1 {
		goto aJ
	}
	a7 = 30796
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+60307, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 125401
	goto aK
aF:
	q = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if q == 0 {
		bG = 1
		goto M
	}
	cT = m.T0[aq].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	cU = Fn558(m, cT)
	a = m.M
	if cU < 0 {
		goto aD
	}
	bg = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bg {
		c = k
		e = q
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bh
	if bh != 0 {
		c = k
		e = q
		goto e
	}
	bi = h
	bj = k
	bk = q
	goto A
aj:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	br = 0
	i = m.Env.PyObject_VectorcallMethod(m, cY, b+112, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto S
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
S:
	if i != 0 {
		goto aM
	}
	ar = 965
	as = br
	goto p
ak:
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
	J = c
	y = e
	K = e
	goto D
aM:
	cZ = m.G31
	if i == cZ {
		goto T
	}
	c0 = m.G30
	if i == c0 {
		goto T
	}
	c1 = m.G5
	if i != c1 {
		goto aN
	}
T:
	c2 = m.G31
	bx = base.B2i32(i == c2)
	goto O
aN:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bu {
		bx = bu
		goto O
	}
	ar = 966
	as = i
	goto p
aC:
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bB + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	s = m.Env.PyObject_VectorcallMethod(m, c4, b+112, int32(-2147483646), int32(0))
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto U
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
U:
	if s == 0 {
		ar = 968
		as = i
		goto p
	}
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[7])))
	R = Fn591(m, s, c6)
	a = m.M
	if R == 0 {
		t = s
		u = e
		v = 968
		w = c
		x = i
		goto f
	}
	bE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bE {
		G = R
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bF
	if bF != 0 {
		G = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	G = R
	goto g
aA:
	bK = 125401
	goto aB
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, aw, ci, N, ax, ab, ay, ac, az, ad, cj, ck, ae, aA, af int32
	var aB, O, cl, cm, cn, ag, co, cp, aC, ah, ai, aD, cq, aE, aF, aj int32
	var q, r, cr, cs, ct, cu, aG, cv, aH, c, aI, cw, cx, d, aJ, aK int32
	var aL, cy, cz, aM, aN, P, aO, cA, aP, ak, aQ, aR, u, cB, cC, cD int32
	var cE, aS, aT, cF, cG, cH, Q, aU, al, aV, aW, aX, am, v, w, aY int32
	var aZ, e, a0, a1, cI, an, i, x, cJ, cK, a2, a3, a4, a5, a6, g int32
	var h, a7, a8, cL, ao, cM, y, a9, ba, cN, cO, cP, bb, j, cQ, bc int32
	var cR, bd, cS, cT, f, R, be, bf, bg, bh, S, cU, cV, s, bi, bj int32
	var cW, bk, cX, cY, cZ, c0, c1, ap, aq, bl, bm, bn, bo, z, t, bp int32
	var bq, c2, A, br, bs, bt, bu, bv, bw, c3, c4, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, c5, bK, bL, c6, c7, c8, bM, bN int32
	var ar, as, bO, bP, bQ, k, B, C, n, D, E, F, G, bR, bS, at int32
	var au, H, I, bT, J, bU, bV, bW, bX, bY, bZ, b0, av, T, U, V int32
	var b1, b2, o, p, b3, b4, b5, b6, b7, l, W, b8, b9, X, ca, cb int32
	var K, Y, c9, da, db, Z, cc, cd, aa, ce, cf, cg, L int32
	var dc int64
	_, _, _, _, _, _ = cn, cE, cH, cZ, c8, db
	ch = m.G0
	b = ch - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aw = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	if l3 == 0 {
		goto r
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
		goto r
	}
	ax = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto s
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 44045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O + 30796
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, O+124823, b+64)
	a = m.M
d:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aa == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ce {
		goto k
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cf
	if cf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
k:
	cg = m.G1
	Fn1374(m, cg+44006, 538, cg+2848)
	a = m.M
	L = 0
e:
	m.G0 = b + 144
	return L
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Z == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = K
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y + 44045
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 30796
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Y+124823, b+96)
	a = m.M
	goto c
S:
	K = q + 2
	goto a
T:
	K = q + 3
	goto a
f:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cx, b+128, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G21
	if aL == cy {
		goto V
	}
	cz = m.G20
	if aL != cz {
		goto W
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aM != 2 {
		u = aM
		goto u
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	P = *(*int32)(unsafe.Add(a, uint32(aN)))
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		aP = aN
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aO + 1
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aP = cA
X:
	ak = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aQ <= 1073741823 {
		aW = P
		aX = aQ
		am = ak
		goto v
	}
	v = P
	w = ak
w:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		g = v
		h = w
		goto h
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ == 0 {
		a4 = d
		a5 = v
		a6 = w
		goto x
	}
	g = v
	h = w
h:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
Y:
	a8 = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[11])))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[12])))
	cM = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ao, cM)
	a = m.M
	if y == 0 {
		goto Z
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		j = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
	j = y
y:
	cQ = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[13])))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bd == 0 {
		goto aa
	}
	cS = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, j, bc)
	a = m.M
	f = cS
ab:
	R = 541
	if f != 0 {
		goto ac
	}
	be = 0
	B = j
	C = g
	n = c
	D = be
	E = h
	F = be
	G = R
i:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto z
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	at = E
	au = C
	H = F
	I = D
	bT = G
	J = B
ad:
	if H == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	if J == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	if I == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	b0 = m.G1
	Fn1374(m, b0+44006, bT, b0+2848)
	a = m.M
	av = 0
	if au == av {
		o = at
		p = av
		goto o
	}
	T = at
	U = av
	V = au
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		o = T
		p = U
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		o = T
		p = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	o = T
	p = U
o:
	if o == 0 {
		l = p
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		l = p
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		l = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = p
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if W == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
p:
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if X == 0 {
		L = l
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		L = l
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		L = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	L = l
	goto e
A:
	aC = (2 - l2) & 3
	if aC == 0 {
		aj = l2
		goto af
	}
	ah = l2
	ai = b + 120 + l2<<2
	aD = aC
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cq == 0 {
		K = ah
		goto a
	}
	aE = ah + 1
	aF = aD + -1
	if aF != 0 {
		ah = aE
		ai = ai + 4
		aD = aF
		goto ag
	}
	aj = aE
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = aj
	r = b + 120 + aj<<2
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(r)))
	if cr == 0 {
		K = q
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cs != 0 {
		goto ai
	}
	K = q + 1
	goto a
P:
	ag = 0
	co = m.G1
	cp = Fn1500(m, l3, ax, b+128, ag, b+120, l2, N, co+44045, ag)
	a = m.M
	if cp < ag {
		goto c
	}
	goto A
r:
	if l2 != 2 {
		goto R
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	goto f
s:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = 0
	cj = m.G1
	ck = Fn1500(m, l3, ax, b+128, ad, b+120, l2, N, cj+44045, ad)
	a = m.M
	if ck < ad {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
Q:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ab
	goto s
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if ct == 0 {
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cu == 0 {
		goto T
	}
	aG = q + 4
	if aG != 2 {
		q = aG
		r = r + 16
		goto ah
	}
	goto f
g:
	b7 = m.G1
	Fn1374(m, b7+44006, 539, b7+2848)
	a = m.M
	l = 0
	goto b
j:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
B:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bQ = 539
	k = 0
	if ar == k {
		at = k
		au = k
		H = as
		I = k
		bT = bQ
		J = k
		goto ad
	}
	B = k
	C = k
	n = ar
	D = k
	E = k
	F = as
	G = bQ
	goto i
D:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto E
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	c5 = Fn1525(m)
	a = m.M
	if c5 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	bK = m.G1
	if i != 0 {
		goto ao
	}
	bL = 30796
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + bL
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bK+60307, b+48)
	a = m.M
an:
	bM = 0
	if i != 0 {
		ar = bM
		as = bM
		goto B
	}
	bN = m.G1
	Fn1374(m, bN+44006, 539, bN+2848)
	a = m.M
	l = 0
	goto b
x:
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
	g = a5
	h = a6
	goto h
W:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cI)+112))
	i = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if i != 0 {
		goto aq
	}
	bH = 0
	goto D
v:
	*(*int32)(unsafe.Add(a, uint32(am))) = aX + 1
	v = aW
	w = am
	goto w
ar:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
as:
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= aV {
		v = Q
		w = al
		goto w
	}
	aW = Q
	aX = aV
	am = al
	goto v
u:
	if u < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cB = m.G1
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+124907, b+16)
	a = m.M
	goto j
V:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aR == 2 {
		goto ar
	}
	u = aR
	goto u
at:
	if u < 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aS = m.G1
	if u == 1 {
		goto au
	}
	aT = 30796
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + aT
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aS+60307, b+32)
	a = m.M
	goto j
au:
	aT = 125401
	goto av
aq:
	x = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bH = 1
		goto D
	}
	cJ = m.T0[an].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cK = Fn1531(m, cJ)
	a = m.M
	if !(0 <= cK) {
		ar = x
		as = e
		goto B
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		g = i
		h = x
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		g = i
		h = x
		goto h
	}
	a4 = e
	a5 = i
	a6 = x
	goto x
G:
	bG = 0
	B = bG
	C = g
	n = c
	D = bE
	E = h
	F = bG
	G = bF
	goto i
H:
	bE = 0
	bF = 541
	goto G
Z:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aw
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, ba, cO)
	a = m.M
	if cP == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bb = Fn1377(m, ao)
	a = m.M
	if bb == 0 {
		goto H
	}
	j = bb
	goto y
aa:
	cT = m.Env.PyObject_GetAttr(m, j, bc)
	a = m.M
	f = cT
	goto ab
ac:
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ax:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	s = m.Env.PyObject_VectorcallMethod(m, cV, b+128, int32(-2147483647), S)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto J
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if s == 0 {
		B = 0
		C = g
		n = c
		D = f
		E = h
		F = S
		G = R
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if cW == 0 {
		bk = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bk + 44203
		cX = m.G15
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		cZ = m.Env.PyErr_Format(m, cY, bk+77819, b)
		a = m.M
		B = s
		C = g
		n = c
		D = f
		E = h
		F = S
		G = R
		goto i
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ay
	}
	z = f
	t = 0
	bp = b + 128 | 4
	bq = -2147483645
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	c2 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = g
	A = Fn1366(m, z, bp, bq)
	a = m.M
	if t == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if A != 0 {
		goto aA
	}
	bE = 0
	bF = R
	goto G
ay:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bl {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bl + 1
aB:
	bm = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bm {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bm + 1
aC:
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	z = ap
	t = aq
	bp = b + 128
	bq = 4
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bx = m.Env.PyObject_VectorcallMethod(m, c4, b+128, int32(-2147483645), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto N
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto O
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if bx != 0 {
		bD = bx
		goto aD
	}
	bC = m.G1
	Fn1374(m, bC+44006, 540, bC+2848)
	a = m.M
	bD = 0
aD:
	T = h
	U = bD
	V = g
	goto ae
ao:
	bL = 125401
	goto ap
}
func Fn1575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ch, b, ay, ci, G, az, aa, aA, ab, aB, ac, cj, ck, ad, aC, ae int32
	var aD, H, cl, cm, cn, af, co, cp, aE, ag, ah, aF, cq, aG, aH, ai int32
	var p, q, cr, cs, ct, cu, aI, cv, aJ, c, aK, cw, cx, d, aL, aM int32
	var aN, cy, cz, aO, aP, I, aQ, cA, aR, aj, aS, aT, t, cB, cC, cD int32
	var cE, aU, aV, cF, cG, cH, J, aW, ak, aX, aY, aZ, al, u, v, a0 int32
	var a1, e, a2, a3, cI, am, g, w, cJ, cK, a4, a5, a6, a7, a8, h int32
	var i, a9, ba, cL, an, cM, x, bb, bc, cN, cO, cP, bd, j, cQ, be int32
	var cR, bf, cS, cT, f, K, bg, bh, bi, cU, bj, cV, cW, cX, bk, ao int32
	var cY, cZ, y, bl, bm, c0, c1, ap, aq, bn, bo, bp, bq, r, z, br int32
	var bs, c2, A, bt, bu, bv, bw, bx, by, c3, c4, bz, bA, bB, bC, bD int32
	var bE, bF, ar, as, bG, bH, bI, bJ, c5, bK, bL, c6, c7, c8, bM, bN int32
	var at, au, bO, bP, bQ, k, L, N, s, O, P, Q, R, bR, bS, av int32
	var aw, B, C, bT, D, bU, bV, bW, bX, bY, bZ, b0, ax, S, T, U int32
	var b1, b2, n, o, b3, b4, b5, b6, b7, l, V, b8, b9, W, ca, cb int32
	var E, X, c9, da, db, Y, cc, cd, Z, ce, cf, cg, F int32
	var dc int64
	_, _, _, _, _, _ = cn, cE, cH, cX, c8, db
	ch = m.G0
	b = ch - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ay = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dc
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto s
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto t
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + 43913
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H + 30796
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, H+124823, b+64)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto j
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ce {
		goto j
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cf
	if cf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
j:
	cg = m.G1
	Fn1374(m, cg+43873, 563, cg+2848)
	a = m.M
	F = 0
e:
	m.G0 = b + 144
	return F
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Y == 0 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		goto d
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X + 43913
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 30796
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, X+124823, b+96)
	a = m.M
	goto c
S:
	E = p + 2
	goto a
T:
	E = p + 3
	goto a
f:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aK + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cv
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	d = m.Env.PyObject_VectorcallMethod(m, cx, b+128, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cy = m.G21
	if aN == cy {
		goto V
	}
	cz = m.G20
	if aN != cz {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aO != 2 {
		t = aO
		goto v
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aP)))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		aR = aP
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aQ + 1
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = cA
X:
	aj = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if aS <= 1073741823 {
		aY = I
		aZ = aS
		al = aj
		goto w
	}
	u = I
	v = aj
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		h = u
		i = v
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 == 0 {
		a6 = d
		a7 = u
		a8 = v
		goto y
	}
	h = u
	i = v
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a9 + 1
Y:
	ba = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[11])))
	an = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[12])))
	cM = *(*int32)(unsafe.Add(a, uint32(an)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cL, an, cM)
	a = m.M
	if x == 0 {
		goto Z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		j = x
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bb + 1
	j = x
z:
	cQ = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[13])))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if bf == 0 {
		goto aa
	}
	cS = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, j, be)
	a = m.M
	f = cS
ab:
	K = 566
	if f != 0 {
		goto ac
	}
	bg = 0
	L = j
	N = h
	s = c
	O = bg
	P = i
	Q = bg
	R = K
k:
	bR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bR {
		goto A
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bS
	if bS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	av = P
	aw = N
	B = O
	C = Q
	bT = R
	D = L
ad:
	if C == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if D == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if B == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	b0 = m.G1
	Fn1374(m, b0+43873, bT, b0+2848)
	a = m.M
	ax = 0
	if aw == ax {
		n = av
		o = ax
		goto o
	}
	S = av
	T = ax
	U = aw
ae:
	b1 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b1 {
		n = S
		o = T
		goto o
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b2
	if b2 != 0 {
		n = S
		o = T
		goto o
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	n = S
	o = T
o:
	if n == 0 {
		l = o
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		l = o
		goto b
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		l = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	l = o
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto p
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if W == 0 {
		F = l
		goto e
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		F = l
		goto e
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		F = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	F = l
	goto e
B:
	aE = (2 - l2) & 3
	if aE == 0 {
		ai = l2
		goto af
	}
	ag = l2
	ah = b + 120 + l2<<2
	aF = aE
ag:
	cq = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cq == 0 {
		E = ag
		goto a
	}
	aG = ag + 1
	aH = aF + -1
	if aH != 0 {
		ag = aG
		ah = ah + 4
		aF = aH
		goto ag
	}
	ai = aG
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = ai
	q = b + 120 + ai<<2
ah:
	cr = *(*int32)(unsafe.Add(a, uint32(q)))
	if cr == 0 {
		E = p
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cs != 0 {
		goto ai
	}
	E = p + 1
	goto a
P:
	af = 0
	co = m.G1
	cp = Fn1500(m, l3, az, b+128, af, b+120, l2, G, co+43913, af)
	a = m.M
	if cp < af {
		goto c
	}
	goto B
s:
	if l2 != 2 {
		goto R
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	goto f
t:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = 0
	cj = m.G1
	ck = Fn1500(m, l3, az, b+128, ac, b+120, l2, G, cj+43913, ac)
	a = m.M
	if ck < ac {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto B
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aa
	goto t
ai:
	ct = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if ct == 0 {
		goto S
	}
	cu = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cu == 0 {
		goto T
	}
	aI = p + 4
	if aI != 2 {
		p = aI
		q = q + 16
		goto ah
	}
	goto f
g:
	b7 = m.G1
	Fn1374(m, b7+43873, 564, b7+2848)
	a = m.M
	l = 0
	goto b
i:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto g
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
C:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto D
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	bQ = 564
	k = 0
	if at == k {
		av = k
		aw = k
		B = k
		C = au
		bT = bQ
		D = k
		goto ad
	}
	L = k
	N = k
	s = at
	O = k
	P = k
	Q = au
	R = bQ
	goto k
E:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto F
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	c5 = Fn1525(m)
	a = m.M
	if c5 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bH
	bK = m.G1
	if g != 0 {
		goto ao
	}
	bL = 30796
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + bL
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bK+60307, b+48)
	a = m.M
an:
	bM = 0
	if g != 0 {
		at = bM
		au = bM
		goto C
	}
	bN = m.G1
	Fn1374(m, bN+43873, 564, bN+2848)
	a = m.M
	l = 0
	goto b
y:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	h = a7
	i = a8
	goto h
W:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	cI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	am = *(*int32)(unsafe.Add(a, uint32(cI)+112))
	g = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if g != 0 {
		goto aq
	}
	bH = 0
	goto E
w:
	*(*int32)(unsafe.Add(a, uint32(al))) = aZ + 1
	u = aY
	v = al
	goto x
ar:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aW = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aW + 1
as:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741824 <= aX {
		u = J
		v = ak
		goto x
	}
	aY = J
	aZ = aX
	al = ak
	goto w
v:
	if t < 3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	cB = m.G1
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, cB+124907, b+16)
	a = m.M
	goto i
V:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aT == 2 {
		goto ar
	}
	t = aT
	goto v
at:
	if t < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t
	aU = m.G1
	if t == 1 {
		goto au
	}
	aV = 30796
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aV
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aU+60307, b+32)
	a = m.M
	goto i
au:
	aV = 125401
	goto av
aq:
	w = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		bH = 1
		goto E
	}
	cJ = m.T0[am].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cK = Fn1531(m, cJ)
	a = m.M
	if !(0 <= cK) {
		at = w
		au = e
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		h = g
		i = w
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		h = g
		i = w
		goto h
	}
	a6 = e
	a7 = g
	a8 = w
	goto y
q:
	bG = 0
	L = bG
	N = h
	s = c
	O = ar
	P = i
	Q = bG
	R = as
	goto k
H:
	ar = 0
	as = 566
	goto q
Z:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto aw
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, bc, cO)
	a = m.M
	if cP == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bd = Fn1377(m, an)
	a = m.M
	if bd == 0 {
		goto H
	}
	j = bd
	goto z
aa:
	cT = m.Env.PyObject_GetAttr(m, j, be)
	a = m.M
	f = cT
	goto ab
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto I
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cU = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if cU == 0 {
		bj = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bj + 44203
		cV = m.G15
		cW = *(*int32)(unsafe.Add(a, uint32(cV)))
		cX = m.Env.PyErr_Format(m, cW, bj+77819, b)
		a = m.M
		ar = f
		as = K
		goto q
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ax:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ao
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cZ, b+128, int32(-2147483647), ao)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto J
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if y == 0 {
		L = ao
		N = h
		s = c
		O = f
		P = i
		Q = 0
		R = K
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ay
	}
	r = 0
	z = f
	br = b + 128 | 4
	bs = -2147483645
az:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = r
	c2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c2
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	A = Fn1366(m, z, br, bs)
	a = m.M
	if r == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto K
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if A != 0 {
		goto aA
	}
	ar = 0
	as = K
	goto q
ay:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = bn + 1
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bo + 1
aC:
	bp = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bp {
		goto M
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
M:
	r = aq
	z = ap
	br = b + 128
	bs = 4
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = A
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c
	bz = m.Env.PyObject_VectorcallMethod(m, c4, b+128, int32(-2147483645), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
O:
	if bz != 0 {
		bF = bz
		goto aD
	}
	bE = m.G1
	Fn1374(m, bE+43873, 565, bE+2848)
	a = m.M
	bF = 0
aD:
	S = i
	T = bF
	U = h
	goto ae
ao:
	bL = 125401
	goto ap
}
func Fn4221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aK, cz, b, cA, J, aL, ag, aM, cB, cC, cD, cE, cF, K, cG, cH int32
	var cI, ah, aN, ai, aO, i, cJ, aj, q, cK, aP, ak, L, cL, cM, cN int32
	var aQ, al, aR, cO, N, e, f, aS, cP, am, cQ, x, aT, aU, cR, cS int32
	var cT, aV, j, cU, cV, y, z, aW, aX, an, ao, aY, aZ, n, r, O int32
	var P, a0, cW, a1, a2, a3, a4, h, a5, a6, cX, cY, t, a7, ap, a8 int32
	var a9, ba, bb, bc, Q, bd, be, bf, bg, bh, bi, R, bj, bk, S, bl int32
	var bm, o, aq, bn, u, bo, v, bp, k, c, bq, cZ, ar, c0, A, br int32
	var bs, c1, c2, c3, bt, d, c4, c5, c6, c7, bu, c8, bv, as, bw, at int32
	var au, bx, by, av, bz, c9, B, bA, aw, ax, bB, da, bC, ay, w, db int32
	var dc, dd, T, az, bD, aA, bE, de, bF, aB, bG, df, bH, C, aC, dg int32
	var U, bI, bJ, dh, di, V, bK, bL, bM, bN, bO, bP, aD, W, dj, aE int32
	var dk, D, bQ, bR, dl, dm, dn, bS, l, do, dp, E, F, bT, bU, aF int32
	var aG, bV, bW, X, p, s, Y, bX, G, bY, bZ, b0, b1, aH, b2, b3 int32
	var aI, b4, b5, aJ, b6, b7, b8, Z, b9, ca, cb, cc, cd, ce, cf, H int32
	var cg, aa, ch, ci, cj, ck, cl, cm, ab, cn, co, ac, cp, cq, ad, cr int32
	var cs, ct, g, ae, cu, cv, af, cw, cx, cy, I int32
	var dq int64
	_, _, _ = cI, cN, di
	aK = 0
	cz = m.G0
	b = cz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aK
	cA = m.G1
	dq = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dq
	if l3 == aK {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto F
	}
	aL = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 125401
	cL = m.G10
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, L+124823, b)
	a = m.M
c:
	cy = m.G1
	Fn4009(m, cy+95135, 91, cy+2358)
	a = m.M
	I = 0
h:
	m.G0 = b + 80
	return I
G:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cw {
		goto c
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cx
	if cx != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	goto c
H:
	aS = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[17])))
	am = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[18])))
	cQ = *(*int32)(unsafe.Add(a, uint32(am)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cP, am, cQ)
	a = m.M
	if x == 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		j = x
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aT + 1
	j = x
I:
	cU = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cV = m.G43
	if cU == cV {
		goto aa
	}
	n = 0
	r = j
	O = aO
	P = -2147483648
i:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	cW = Fn4001(m, r, O, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	if n == a0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto J
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
J:
	h = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if h == 0 {
		goto ab
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
ac:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	t = m.Env.PyObject_VectorcallMethod(m, cY, b+56, int32(-2147483647), a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a7 < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
k:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	if t == bb {
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = N
	if Q == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
l:
	if e == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if f == 0 {
		g = t
		goto b
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		g = t
		goto b
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi == 0 {
		cf = t
		goto K
	}
	g = t
b:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		I = g
		goto h
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cu {
		I = g
		goto h
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cv
	if cv != 0 {
		I = g
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = g
	goto h
ae:
	aQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aQ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aQ + 1
af:
	al = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aR + 1
ag:
	cO = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	N = q
	e = al
	f = cO
	goto H
n:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	aO = b + 60
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aj = cJ
ah:
	q = *(*int32)(unsafe.Add(a, uint32(aj)))
	if q == 0 {
		goto ai
	}
	cK = m.G5
	if q != cK {
		goto ae
	}
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aP != 0 {
		aj = aP
		goto ah
	}
	ak = 0
	N = ak
	e = ak
	f = ak
	goto H
F:
	if l2 != 1 {
		goto Y
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aN {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aN + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto n
W:
	cD = m.G1
	cE = Fn4222(m, l3, aL, b+56, b+52, l2, J, cD+95816)
	a = m.M
	if cE < 0 {
		goto G
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cF != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 125401
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+124823, b+32)
	a = m.M
	goto c
X:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	cB = m.G1
	cC = Fn4222(m, l3, aL, b+56, b+52, l2, J, cB+95816)
	a = m.M
	if 0 <= cC {
		goto n
	}
	goto G
d:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+92))
	aa = *(*int32)(unsafe.Add(a, uint32(cg)))
	*(*int32)(unsafe.Add(a, uint32(cg))) = N
	if aa == 0 {
		goto o
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto o
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
o:
	if e == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
r:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac == 0 {
		goto s
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cp {
		goto s
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cq
	if cq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
s:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad == 0 {
		goto t
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cr {
		goto t
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cs
	if cs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
t:
	ct = m.G1
	Fn4009(m, ct+95135, H, ct+2358)
	a = m.M
	g = 0
	goto b
K:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = cf
	goto b
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		goto u
	}
	bl = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
u:
	o = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	if o != 0 {
		goto al
	}
	bn = 0
	k = bn
	c = bn
v:
	bq = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[17])))
	ar = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[20])))
	c0 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, ar, c0)
	a = m.M
	if A == 0 {
		goto am
	}
	br = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < br {
		d = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = br + 1
	d = A
L:
	if c == d {
		U = 1
		goto w
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+84))
	if -1 < c5 {
		goto x
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if c6&64 == 0 {
		goto x
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c7)+84))
	if -1 < bu {
		goto M
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if c8&64 == 0 {
		goto M
	}
	bv = 1
	if c == d {
		B = bv
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if as == 0 {
		goto an
	}
	bw = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if 1 <= bw {
		goto ao
	}
	bA = 0
ap:
	U = bA
w:
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if o == 0 {
		goto O
	}
	dh = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if dh == k {
		goto O
	}
	di = m.Env.PyException_SetTraceback(m, o, k)
	a = m.M
O:
	V = *(*int32)(unsafe.Add(a, uint32(i)+88))
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = o
	if V == 0 {
		goto y
	}
	bK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bK {
		goto y
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bL
	if bL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	if c == 0 {
		goto z
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bM {
		goto z
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bN
	if bN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if k == 0 {
		goto A
	}
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		goto A
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aD
	if U != 0 {
		goto aq
	}
	H = 93
	goto d
Z:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ar
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, aU, cS)
	a = m.M
	if cT == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aV = Fn4012(m, am)
	a = m.M
	if aV == 0 {
		goto a
	}
	j = aV
	goto I
aa:
	y = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aW + 1
as:
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
at:
	an = 1
	ao = b + 56
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		n = z
		r = y
		O = ao
		P = an
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		n = z
		r = y
		O = ao
		P = an
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	n = z
	r = y
	O = ao
	P = an
	goto i
ab:
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R == 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bj {
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bk
	if bk != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto a
ad:
	ap = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a9 = ap
av:
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto k
au:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8
	goto av
al:
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bo + 1
aw:
	v = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	if v == 0 {
		k = 0
		c = u
		goto v
	}
	bp = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bp {
		k = v
		c = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bp + 1
	k = v
	c = u
	goto v
am:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto ax
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bs, c2)
	a = m.M
	if c3 == 0 {
		goto ay
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	bt = Fn4012(m, ar)
	a = m.M
	if bt != 0 {
		d = bt
		goto L
	}
ay:
	H = 94
	goto d
x:
	dg = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	U = dg
	goto w
M:
	if bu&67108864 == 0 {
		goto x
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= aw {
		goto az
	}
	aC = 0
P:
	U = aC
	goto w
e:
	bA = B
	goto ap
an:
	av = c
aA:
	if av == 0 {
		goto aB
	}
	bz = *(*int32)(unsafe.Add(a, uint32(av)+128))
	if bz != d {
		av = bz
		goto aA
	}
	B = bv
	goto e
ao:
	at = as + 16
	au = bw + -1
aC:
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	by = base.B2i32(bx == d)
	if bx == d {
		B = by
		goto e
	}
	if au != 0 {
		at = at + 4
		au = au + -1
		goto aC
	}
	B = by
	goto e
aB:
	c9 = m.G14
	B = base.B2i32(d == c9)
	goto e
az:
	ax = d + 16
	bB = aw
aD:
	da = *(*int32)(unsafe.Add(a, uint32(ax)))
	if c == da {
		goto aE
	}
	bC = bB + -1
	if bC != 0 {
		ax = ax + 4
		bB = bC
		goto aD
	}
	ay = 0
aF:
	w = *(*int32)(unsafe.Add(a, uint32(d+16+ay<<2)))
	db = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(db)+84))
	if -1 < dc {
		goto f
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(w)+87)))
	if dd&64 == 0 {
		goto f
	}
	T = 1
	if c == w {
		C = T
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if az == 0 {
		goto aG
	}
	bD = *(*int32)(unsafe.Add(a, uint32(az)+8))
	if bD < 1 {
		goto f
	}
	aA = az + 16
	bE = bD
aH:
	de = *(*int32)(unsafe.Add(a, uint32(aA)))
	if de == w {
		C = T
		goto g
	}
	bF = bE + -1
	if bF == 0 {
		goto f
	}
	aA = aA + 4
	bE = bF
	goto aH
aE:
	aC = 1
	goto P
g:
	aC = C
	goto P
aI:
	C = 0
	goto g
f:
	bH = ay + 1
	if bH != aw {
		ay = bH
		goto aF
	}
	goto aI
aG:
	aB = c
aJ:
	if aB == 0 {
		goto aK
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aB)+128))
	if bG != w {
		aB = bG
		goto aJ
	}
	C = T
	goto g
aK:
	df = m.G14
	if w == df {
		C = T
		goto g
	}
	goto f
aq:
	W = m.G1
	Fn4009(m, W+95135, 93, W+2358)
	a = m.M
	Fn4223(m, i, b+72, b+68, b+76)
	a = m.M
	dj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[17])))
	aE = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[21])))
	dk = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, dj, aE, dk)
	a = m.M
	if D == 0 {
		goto aL
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bQ {
		l = D
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bQ + 1
	l = D
Q:
	do = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dp = m.G43
	if do == dp {
		goto aM
	}
	X = -2147483648
	p = 0
	s = l
	Y = aO
B:
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	G = Fn4001(m, s, Y, X)
	a = m.M
	if p == bX {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bY {
		goto C
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bZ
	if bZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto R
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b1
	if b1 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
R:
	if G != 0 {
		goto aN
	}
	H = 95
	goto d
aL:
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		goto S
	}
	dl = m.G11
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_GivenExceptionMatches(m, bR, dm)
	a = m.M
	if dn != 0 {
		goto aO
	}
	H = 95
	goto d
S:
	bS = Fn4012(m, aE)
	a = m.M
	if bS != 0 {
		l = bS
		goto Q
	}
	H = 95
	goto d
aO:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aM:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bT {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bT + 1
aP:
	bU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bU {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bU + 1
aQ:
	aF = 1
	aG = b + 56
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		X = aF
		p = F
		s = E
		Y = aG
		goto B
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		X = aF
		p = F
		s = E
		Y = aG
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	X = aF
	p = F
	s = E
	Y = aG
	goto B
aN:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+76))
	b2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b2 {
		goto T
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3
	if b3 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
T:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+68))
	b6 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < b6 {
		goto V
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = b7
	if b7 != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
V:
	b8 = *(*int32)(unsafe.Add(a, uint32(i)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(b8))) = N
	if Z == 0 {
		goto D
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		goto D
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
D:
	if e == 0 {
		goto E
	}
	cb = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cb {
		goto E
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	if cc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if f == 0 {
		g = G
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cd {
		g = G
		goto b
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ce
	if ce != 0 {
		g = G
		goto b
	}
	cf = G
	goto K
}
func Fn9569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bS, b, e, af, bT, C, ag, S, ah, T, ai, bU, bV, U, aj int32
	var V, ak, D, bW, bX, bY, bZ, b0, al, W, X, am, b1, an, ao, Y int32
	var p, q, b2, b3, b4, b5, ap, d, aq, ar, as, b6, b7, E, at, au int32
	var av, aw, b8, ax, b9, ay, ca, cb, r, az, aA, cc, cd, aB, ce, aC int32
	var cf, cg, f, aD, u, ch, ci, Z, aa, aE, aF, aG, aH, v, s, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, cj, ab, ck, w, aS, aT, cl int32
	var cm, cn, aU, aV, aW, aX, j, co, aY, cp, aZ, cq, cr, g, a0, a1 int32
	var i, a2, a3, cs, ct, cu, ac, cv, cw, cx, cy, cz, cA, a4, a5, cB int32
	var cC, ad, ae, a6, a7, a8, a9, ba, t, x, bb, c, bc, bd, be, bf int32
	var bg, bh, cD, bi, cE, bj, cF, cG, h, cH, cI, cJ, cK, bk, bl, bm int32
	var bn, cL, bo, cM, bp, cN, cO, l, cP, bq, br, y, F, G, bs, bt int32
	var z, bu, bv, bw, H, I, bx, by, J, K, bz, bA, n, bB, bC, bD int32
	var o, bE, k, L, bF, bG, N, bH, bI, bJ, bK, A, O, cQ, cR, cS int32
	var P, bL, bM, Q, bN, bO, bP, bQ, bR, B int32
	var cT int64
	_, _ = bY, cS
	R = 0
	bS = m.G0
	b = bS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == R {
		B = R
		goto e
	}
	af = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	cT = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto f
	}
	if C == 0 {
		goto s
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto O
	case 1:
		goto t
	case 2:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 58895
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 30796
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, D+124823, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	bR = m.G1
	Fn9193(m, bR+58861, 465, bR+967)
	a = m.M
	B = R
e:
	m.G0 = b + 80
	return B
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bL {
		goto g
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bM
	if bM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto g
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 58895
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 30796
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, O+124823, b+32)
	a = m.M
	goto f
R:
	A = p + 2
	goto b
S:
	A = p + 3
	goto b
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
T:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+60))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	E = m.Env.PyObject_VectorcallMethod(m, b7, b+64, int32(-2147483647), as)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if E != 0 {
		goto U
	}
	o = 470
a:
	bE = m.G1
	Fn9193(m, bE+58861, o, bE+967)
	a = m.M
c:
	k = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		goto l
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto m
	}
	bH = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bH {
		goto m
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bI
	if bI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= bJ {
		B = k
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		B = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = k
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		Y = l2
		goto V
	}
	W = l2
	X = b + 56 + l2<<2
	am = al
W:
	b1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if b1 == 0 {
		A = W
		goto b
	}
	an = W + 1
	ao = am + -1
	if ao != 0 {
		W = an
		X = X + 4
		am = ao
		goto W
	}
	Y = an
V:
	if uint32(l2+1) < 3 {
		goto h
	}
	p = Y
	q = b + 56 + Y<<2
X:
	b2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b2 == 0 {
		A = p
		goto b
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b3 != 0 {
		goto Y
	}
	A = p + 1
	goto b
O:
	bZ = m.G1
	b0 = Fn9492(m, l3, ag, b+64, e, b+56, l2, C, bZ+58895, 1)
	a = m.M
	if b0 < 0 {
		goto f
	}
	goto w
s:
	if l2 != 2 {
		goto Q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto h
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	bU = m.G1
	bV = Fn9492(m, l3, ag, b+64, e, b+56, l2, C, bU+58895, 1)
	a = m.M
	if bV < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto w
P:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto t
Y:
	b4 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b4 == 0 {
		goto R
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b5 == 0 {
		goto S
	}
	ap = p + 4
	if ap != 2 {
		p = ap
		q = q + 16
		goto X
	}
	goto h
U:
	av = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	b8 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[25])))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if ay == 0 {
		goto ad
	}
	ca = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, d, ax)
	a = m.M
	r = ca
ae:
	if r != 0 {
		goto af
	}
	o = 471
	goto a
ad:
	cb = m.Env.PyObject_GetAttr(m, d, ax)
	a = m.M
	r = cb
	goto ae
af:
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	cc = m.G5
	if r == cc {
		goto ag
	}
	cd = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[25])))
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aC == 0 {
		goto ah
	}
	cf = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, d, aB)
	a = m.M
	f = cf
ai:
	aD = 472
	if f == 0 {
		o = aD
		goto a
	}
	u = m.Env.PyDict_Copy(m, e)
	a = m.M
	if u == 0 {
		goto aj
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G43
	if ch == ci {
		goto ak
	}
	v = f
	s = 0
	aI = b + 68
	aJ = -2147483646
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aK = m.Env.PyObject_VectorcallDict(m, v, aI, aJ, u)
	a = m.M
	if s == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto z
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if aK != 0 {
		k = aK
		goto d
	}
	o = aD
	goto a
o:
	co = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[26])))
	cp = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aZ == 0 {
		goto am
	}
	cq = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, j, aY)
	a = m.M
	g = cq
an:
	if g != 0 {
		goto ao
	}
	J = j
	K = 0
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bz {
		n = K
		goto p
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bA
	if bA != 0 {
		n = K
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	n = K
p:
	if n == 0 {
		goto q
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto q
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bD = m.G1
	Fn9193(m, bD+58861, 474, bD+967)
	a = m.M
	goto c
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aX = m.G1
	Fn9193(m, aX+58861, 472, aX+967)
	a = m.M
	goto c
ag:
	aR = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[27])))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[28])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if w == 0 {
		goto aq
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		j = w
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
	j = w
	goto o
ah:
	cg = m.Env.PyObject_GetAttr(m, d, aB)
	a = m.M
	f = cg
	goto ai
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aE {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aE + 1
ar:
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
as:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	v = Z
	s = aa
	aI = b + 64
	aJ = 3
	goto al
aq:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto D
	}
	cl = m.G11
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aT, cm)
	a = m.M
	if cn != 0 {
		goto at
	}
	o = 474
	goto a
D:
	aU = Fn9213(m, ab)
	a = m.M
	if aU != 0 {
		j = aU
		goto o
	}
	o = 474
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
am:
	cr = m.Env.PyObject_GetAttr(m, j, aY)
	a = m.M
	g = cr
	goto an
ao:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	i = m.Env.PyDict_New(m)
	a = m.M
	if i != 0 {
		goto au
	}
	a2 = 0
	H = a2
	I = a2
F:
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	if H == 0 {
		n = I
		goto p
	}
	J = H
	K = I
	goto ap
au:
	a3 = 0
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[29])))
	cu = m.Env.PyDict_SetItem(m, i, ct, d)
	a = m.M
	if !(a3 <= cu) {
		H = a3
		I = i
		goto F
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cv = *(*int32)(unsafe.Add(a, uint32(ac)+84))
	cw = m.G28
	if ac == cw {
		goto H
	}
	if cv&536870912 != 0 {
		goto H
	}
	cx = m.G28
	cy = m.Env.PyType_IsSubtype(m, ac, cx)
	a = m.M
	if cy == 0 {
		goto av
	}
H:
	cz = Fn9570(m, i, e)
	a = m.M
	a4 = cz
aw:
	a5 = 0
	if a5 <= a4 {
		goto ax
	}
	H = i
	I = a5
	goto F
av:
	cA = Fn9571(m, i, e)
	a = m.M
	a4 = cA
	goto aw
ax:
	cB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cC = m.G43
	if cB == cC {
		goto ay
	}
	ba = b + 68
	t = 0
	x = g
	bb = -2147483647
az:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	c = m.Env.PyObject_VectorcallDict(m, x, ba, bb, i)
	a = m.M
	if t == 0 {
		goto r
	}
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto r
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bg {
		goto J
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bh
	if bh != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
J:
	if c != 0 {
		goto aA
	}
	o = 474
	goto a
ay:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a6 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a6 + 1
aB:
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a7 + 1
aC:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	ba = b + 64
	t = ae
	x = ad
	bb = 2
	goto az
aA:
	cD = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[30])))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if bj == 0 {
		goto aD
	}
	cF = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	h = cF
aE:
	if h != 0 {
		goto aF
	}
	z = 475
i:
	bu = m.G1
	Fn9193(m, bu+58861, z, bu+967)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto c
aD:
	cG = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	h = cG
	goto aE
aF:
	cH = m.G31
	if h == cH {
		goto L
	}
	cI = m.G30
	if h == cI {
		goto L
	}
	cJ = m.G5
	if h != cJ {
		goto aG
	}
L:
	cK = m.G31
	bl = base.B2i32(h == cK)
aH:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto M
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	if bl == 0 {
		goto j
	}
	cL = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[30])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bp == 0 {
		goto aI
	}
	cN = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, c, bo)
	a = m.M
	l = cN
aJ:
	if l != 0 {
		goto aK
	}
	z = 476
	goto i
N:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		z = F
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		z = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = F
	goto i
aG:
	bk = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bk {
		bl = bk
		goto aH
	}
	F = 475
	G = h
	goto N
j:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	if y == 1073741823 {
		k = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		k = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = c
	goto d
aI:
	cO = m.Env.PyObject_GetAttr(m, c, bo)
	a = m.M
	l = cO
	goto aJ
aK:
	cP = Fn9572(m, l)
	a = m.M
	if !(0 <= cP) {
		F = 476
		G = l
		goto N
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto j
}
func Fn10223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, cf, b, az, B, aA, Y, aB, Z, aC, aa, aD, cg, ch, ab, aE int32
	var ac, aF, ad, aG, C, ci, cj, ck, cl, cm, aH, aI, ae, af, cn, ag int32
	var ah, o, p, co, cp, cq, cr, aJ, cs, ai, k, D, ct, aj, aK, cu int32
	var cv, aL, d, l, cw, cx, cy, aM, aN, aO, E, ak, cz, cA, cB, aP int32
	var aQ, cC, cD, c, aR, aS, q, aT, aU, al, w, F, cE, aV, aW, aX int32
	var aY, G, cF, aZ, a0, cG, am, a1, an, cH, H, f, ao, I, n, a2 int32
	var J, a3, a4, cI, K, a5, L, N, O, cJ, a6, cK, a7, cL, a8, cM int32
	var ap, aq, ar, as, a9, cN, ba, bb, bc, cO, bd, j, cP, cQ, cR, g int32
	var be, at, cS, cT, bf, bg, bh, au, cU, cV, cW, bi, e, P, bj, bk int32
	var cX, bl, bm, bn, r, av, x, y, aw, bo, cY, bp, bq, br, cZ, bs int32
	var bt, bu, bv, bw, bx, c0, c1, Q, by, bz, bA, bB, bC, bD, bE, bF int32
	var c2, bG, c3, bH, c4, c5, c6, c7, bI, bJ, c8, bK, c9, bL, da, bM int32
	var db, dc, bN, bO, bP, bQ, s, t, bR, ax, bS, bT, bU, bV, bW, bX int32
	var bY, h, i, bZ, u, v, b0, b1, R, b2, b3, S, b4, b5, T, b6 int32
	var b7, z, U, dd, de, df, V, b8, b9, W, ca, cb, X, cc, cd, ce int32
	var A int32
	var dg, dh int64
	_, _, _ = ck, cG, df
	ay = 0
	cf = m.G0
	b = cf - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	az = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dh
	if l3 == ay {
		goto p
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto p
	}
	aA = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 30796
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, C+124823, b)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
i:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
j:
	ce = m.G1
	Fn10183(m, ce+101295, 36, ce+1325)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b8 {
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b9
	if b9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 104311
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 30796
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, U+124823, b+32)
	a = m.M
	goto c
L:
	z = p + 2
	goto b
M:
	z = p + 3
	goto b
N:
	z = l2 + af
	goto b
f:
	cs = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cs != D {
		goto O
	}
	ct = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[33])))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		d = aj
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[33])))
	d = cv
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto P
	}
	cw = m.G1
	cx = m.G6
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+55529)
	a = m.M
	h = d
	i = 38
a:
	bZ = m.G1
	Fn10183(m, bZ+101295, i, bZ+1325)
	a = m.M
	u = 0
	v = h
t:
	if v == 0 {
		goto k
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b0 {
		goto k
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b1
	if b1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto l
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		goto l
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if T == 0 {
		A = u
		goto e
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b6 {
		A = u
		goto e
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b7
	if b7 != 0 {
		A = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	A = u
	goto e
u:
	aH = 3
	aI = l2 & aH
	if aI == aH {
		ah = l2
		goto Q
	}
	ae = b + 56 + l2<<2
	af = 0
R:
	cn = *(*int32)(unsafe.Add(a, uint32(ae)))
	if cn == 0 {
		goto N
	}
	ag = af + 1
	if aI^ag != 3 {
		ae = ae + 4
		af = ag
		goto R
	}
	ah = l2 + ag
Q:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 56 + ah<<2
	p = ah
S:
	co = *(*int32)(unsafe.Add(a, uint32(o)))
	if co == 0 {
		z = p
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if cp != 0 {
		goto T
	}
	z = p + 1
	goto b
I:
	cl = m.G1
	cm = Fn10224(m, l3, aA, b+80, b+56, l2, B, cl+104311)
	a = m.M
	if cm < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto K
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aF {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aF + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aG {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aG + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	goto f
q:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	cg = m.G1
	ch = Fn10224(m, l3, aA, b+80, b+56, l2, B, cg+104311)
	a = m.M
	if ch < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	goto q
J:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto r
T:
	cq = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if cq == 0 {
		goto L
	}
	cr = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if cr == 0 {
		goto M
	}
	aJ = p + 4
	if aJ != 3 {
		o = o + 16
		p = aJ
		goto S
	}
	goto f
O:
	aL = m.Env.PyObject_Repr(m, D)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	h = 0
	i = 37
	goto a
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aN = b + 84
	aO = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[34])))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[35])))
	if ak != cz {
		goto ab
	}
	aP = 24
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(E+aP)))
	if aQ == 0 {
		goto v
	}
	cC = m.T0[aQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, E, aN, -2147483646, 0)
	a = m.M
	c = cC
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	q = 38
	if c == 0 {
		h = d
		i = q
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
ae:
	aU = 0
	al = m.Env.PyObject_Size(m, ai)
	a = m.M
	if al == -1 {
		a2 = aU
		goto af
	}
	w = b + 95
	F = al
ag:
	cE = m.G1
	aV = 100
	aW = base.I32_div_s(F, aV)
	aX = F - aW*aV
	aY = aX >> 31
	G = aX ^ aY - aY
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE+490240+G<<1))))
	*(*uint16)(unsafe.Add(a, uint32(w+-3))) = uint16(cF)
	aZ = w + -2
	if 198 < uint32(F+99) {
		w = aZ
		F = aW
		goto ag
	}
	a0 = w + -3
	cG = base.B2i32(uint32(G) < 10)
	if uint32(G) < 10 {
		goto ah
	}
	am = a0
ai:
	a1 = b + 94 - am
	if -1 < al {
		H = am
		f = a1
		goto aj
	}
	if uint32(G) < 10 {
		goto ak
	}
	an = w + -4
al:
	cH = 45
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(cH)
	H = an
	f = a1 + 1
aj:
	if f == 1 {
		goto am
	}
	ao = 0
	if ao < f {
		goto an
	}
	I = ao
ao:
	n = m.Env.PyUnicode_New(m, I, int32(127))
	a = m.M
	if n != 0 {
		goto ap
	}
	a2 = ao
af:
	s = a2
	t = 0
x:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		goto n
	}
	ax = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		bT = ax
		goto aq
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS
aq:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if t == 0 {
		goto o
	}
	bV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bV {
		goto o
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bW
	if bW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	if s == 0 {
		h = d
		i = q
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bX {
		h = d
		i = q
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bY
	if bY != 0 {
		h = d
		i = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = d
	i = q
	goto a
v:
	cD = m.Env.PyObject_VectorcallDict(m, E, aN, int32(-2147483646), int32(0))
	a = m.M
	c = cD
	goto ad
ab:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+85)))
	if cA&8 == 0 {
		goto v
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+28))
	aP = cB
	goto ac
g:
	cP = m.G5
	if d != cP {
		g = d
		goto ar
	}
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[36])))
	g = cR
ar:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
as:
	at = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cT
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	bf = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bg = bf<<25>>31 + int32(uint32(bf)>>2)&7
	bh = 4
	if bg < bh {
		goto at
	}
	au = bh
au:
	cU = *(*int32)(unsafe.Add(a, uint32(at+490448+au<<2)))
	cV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	cW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bi = cV + cW + 41
	e = m.Env.PyUnicode_New(m, bi, cU)
	a = m.M
	if e == 0 {
		goto h
	}
	P = au >> 1
	bj = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if bj&32 == 0 {
		goto av
	}
	if bj&64 != 0 {
		goto aw
	}
	bk = 28
ax:
	bl = e + bk
ay:
	bm = int32(base.Ui32(int32(2147483647)) >> (uint(P) % 32))
	if bm < bi {
		goto y
	}
	bn = 0
	r = bn
	av = bn
az:
	x = *(*int32)(unsafe.Add(a, uint32(b+80+av)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		bs = r
		goto aA
	}
	if bm-y < r {
		goto y
	}
	aw = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aw&32 == 0 {
		goto aB
	}
	if aw&64 != 0 {
		goto aC
	}
	bo = 28
aD:
	bp = x + bo
aE:
	if int32(uint32(aw)>>2)&7 != int32(1)<<(uint(P)%32) {
		goto aF
	}
	bq = y << (uint(P) % 32)
	if bq == 0 {
		goto z
	}
	base.MemoryCopy(m, int32(int64(bl)+int64(r<<(uint(P)%32))), bp, bq)
z:
	bs = y + r
aA:
	bt = av + 4
	if bt != 16 {
		r = bs
		av = bt
		goto az
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto A
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto B
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	Q = m.Env.PyObject_VectorcallMethod(m, c1, b+72, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto C
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto D
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if Q == 0 {
		h = d
		i = q
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
F:
	c2 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[40])))
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(c3)+76))
	if bH == 0 {
		goto aG
	}
	c4 = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, k, bG, ai)
	a = m.M
	bK = c4
aH:
	if 0 <= bK {
		goto aI
	}
	h = d
	i = 40
	goto a
am:
	bc = 0
	cO = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	bd = m.Env.PyUnicode_FromOrdinal(m, cO)
	a = m.M
	if bd == bc {
		s = aU
		t = bc
		goto x
	}
	j = bd
	goto g
ap:
	J = I - f
	a3 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if a3&32 == 0 {
		goto aJ
	}
	if a3&64 != 0 {
		goto aK
	}
	a4 = 28
aL:
	K = n + a4
aM:
	if J < 1 {
		goto G
	}
	if J == 0 {
		goto G
	}
	base.MemoryFill(m, K, int32(32), J)
G:
	if f < 1 {
		j = n
		goto g
	}
	a5 = f & 3
	if uint32(f) < 4 {
		aq = 0
		goto aN
	}
	L = 0
aO:
	N = K + J + L
	O = H + L
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(cJ)
	a6 = 1
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(O+a6))))
	*(*uint8)(unsafe.Add(a, uint32(N+a6))) = uint8(cK)
	a7 = 2
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(O+a7))))
	*(*uint8)(unsafe.Add(a, uint32(N+a7))) = uint8(cL)
	a8 = 3
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(O+a8))))
	*(*uint8)(unsafe.Add(a, uint32(N+a8))) = uint8(cM)
	ap = L + 4
	if f&2147483644 != ap {
		L = ap
		goto aO
	}
	if a5 == 0 {
		j = n
		goto g
	}
	aq = ap
aN:
	ar = H + aq
	as = K + (aq + I - f)
	a9 = a5
aP:
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(as))) = uint8(cN)
	ba = 1
	bb = a9 + -1
	if bb != 0 {
		ar = ar + ba
		as = as + ba
		a9 = bb
		goto aP
	}
	j = n
	goto g
ah:
	am = aZ
	goto ai
ak:
	an = a0
	goto al
an:
	I = f
	goto ao
aJ:
	cI = *(*int32)(unsafe.Add(a, uint32(n)+28))
	K = cI
	goto aM
aK:
	a4 = 20
	goto aL
at:
	au = bg
	goto au
aG:
	c8 = m.Env.PyObject_SetAttr(m, k, bG, ai)
	a = m.M
	bK = c8
	goto aH
h:
	s = j
	t = g
	goto x
av:
	cX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	bl = cX
	goto ay
aw:
	bk = 20
	goto ax
H:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto h
y:
	c5 = m.G1
	c6 = m.G44
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	m.Env.PyErr_SetString(m, c7, c5+63804)
	a = m.M
	goto H
aB:
	cY = *(*int32)(unsafe.Add(a, uint32(x)+28))
	bp = cY
	goto aE
aC:
	bo = 20
	goto aD
aF:
	br = 0
	cZ = m.Env.PyUnicode_CopyCharacters(m, e, r, x, br, y)
	a = m.M
	if cZ < br {
		goto H
	}
	goto z
aI:
	c9 = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[41])))
	da = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if bM == 0 {
		goto aQ
	}
	db = m.T0[bM].(func(*base.Module, int32, int32, int32) int32)(m, k, bL, D)
	a = m.M
	bN = db
aR:
	if 0 <= bN {
		goto aS
	}
	h = d
	i = 41
	goto a
aQ:
	dc = m.Env.PyObject_SetAttr(m, k, bL, D)
	a = m.M
	bN = dc
	goto aR
aS:
	bO = m.G5
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < bP {
		u = bO
		v = d
		goto t
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bP + 1
	u = bQ
	v = d
	goto t
}
func Fn10457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, cf, b, cg, aa, ab, av, ch, ci, w, G, cj, ck, cl, H, aw int32
	var e, x, cm, cn, co, I, cp, cq, cr, ax, ay, az, aA, aB, J, ac int32
	var cs, ct, cu, aC, aD, cv, cw, g, aE, aF, aG, aH, cx, cy, A, aI int32
	var ad, aJ, aK, aL, cz, aM, cA, aN, cB, cC, h, cD, cE, cF, cG, aO int32
	var aP, aQ, aR, aS, aT, ae, aU, aV, af, aW, aX, aY, aZ, cH, f, cI int32
	var a0, cJ, a1, cK, cL, i, cM, cN, cO, cP, a2, a3, a4, a5, a6, cQ int32
	var cR, cS, c, a7, cT, a8, cU, a9, cV, cW, y, ag, D, ah, ba, bb int32
	var E, K, cX, bc, bd, be, bf, L, cY, bg, bh, cZ, ai, bi, aj, c0 int32
	var j, N, ak, O, z, P, bj, bk, c1, Q, bl, R, S, T, c2, bm int32
	var c3, bn, c4, bo, c5, al, am, an, ao, bp, c6, bq, br, c7, bs, o int32
	var c8, c9, bt, da, db, bu, bv, bw, bx, by, bz, bA, k, bB, bC, bD int32
	var dc, dd, de, df, dg, dh, di, d, ap, dj, bE, bF, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, U, bG, dv, V, aq, bH, l, dw, dx int32
	var dy, n, bI, ar, dz, dA, dB, bJ, bK, dC, dD, bL, bM, bN, bO, bP int32
	var W, X, Y, bQ, bR, bS, bT, bU, bV, bW, as, at, bX, q, r, s int32
	var bY, bZ, b0, b1, b2, b3, p, B, C, b4, b5, b6, t, u, b7, b8 int32
	var b9, ca, cb, cc, v, Z, cd, ce, F int32
	var dE int64
	_, _, _, _ = cl, cr, cZ, dg
	au = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	cg = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	if l3 == au {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 125401
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, I+124823, b+16)
	a = m.M
a:
	cb = m.G1
	Fn10270(m, cb+107613, 79, cb+1767)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		F = v
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		F = v
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		F = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = v
	goto e
g:
	cc = m.G1
	Fn10270(m, cc+107613, 80, cc+1767)
	a = m.M
	v = 0
	goto d
J:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aA = b + 84
	aB = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[43])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	if ac != cs {
		goto L
	}
	aC = 24
M:
	aD = *(*int32)(unsafe.Add(a, uint32(J+aC)))
	if aD == 0 {
		goto o
	}
	cv = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, aA, -2147483646, 0)
	a = m.M
	g = cv
N:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if g == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
O:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto h
	}
	ad = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		aK = ad
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ
P:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if A == 0 {
		goto g
	}
	cz = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[46])))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aN == 0 {
		goto Q
	}
	cB = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = cB
R:
	if h != 0 {
		goto S
	}
	as = 81
	at = 0
q:
	bX = m.G1
	Fn10270(m, bX+107613, as, bX+1767)
	a = m.M
	t = 0
	u = at
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if u == 0 {
		v = t
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		v = t
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		v = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = t
	goto d
T:
	if w == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto J
	}
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+55529)
	a = m.M
	goto g
m:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	e = H
	goto i
n:
	ch = m.G1
	ci = Fn10443(m, l3, l1+l2<<2, b+80, b+76, l2, aa, ch+108023)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ci < 0 {
		goto T
	}
	if l2 != 0 {
		e = w
		goto i
	}
	if w != 0 {
		e = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 125401
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, G+124823, b+48)
	a = m.M
	goto a
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto n
o:
	cw = m.Env.PyObject_VectorcallDict(m, J, aA, int32(-2147483646), int32(0))
	a = m.M
	g = cw
	goto N
L:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	if ct&8 == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	aC = cu
	goto M
Q:
	cC = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = cC
	goto R
b:
	if p == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	b6 = m.G1
	Fn10270(m, b6+107613, C, b6+1767)
	a = m.M
	t = 0
	u = B
	goto f
s:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	p = b0
	B = b2
	C = b3
	goto b
c:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		p = q
		B = f
		C = s
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		p = q
		B = f
		C = s
		goto b
	}
	b0 = q
	b1 = r
	b2 = f
	b3 = s
	goto s
S:
	cD = m.G31
	if h == cD {
		goto t
	}
	cE = m.G30
	if h == cE {
		goto t
	}
	cF = m.G5
	if h != cF {
		goto W
	}
t:
	cG = m.G31
	aQ = base.B2i32(h == cG)
X:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if aQ == 0 {
		goto Y
	}
	aT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[47])))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aU {
		f = ae
		goto v
	}
	aX = aT + 992004
	aY = aU
	aZ = ae
Z:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	cH = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = cH
v:
	cI = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a1 == 0 {
		goto aa
	}
	cK = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, a0)
	a = m.M
	i = cK
ab:
	if i != 0 {
		goto ac
	}
	as = 82
	at = f
	goto q
W:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto X
	}
	p = h
	B = aO
	C = 81
	goto b
Y:
	aV = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[49])))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		f = af
		goto v
	}
	aX = aV + 992104
	aY = aW
	aZ = af
	goto Z
aa:
	cL = m.Env.PyObject_GetAttr(m, e, a0)
	a = m.M
	i = cL
	goto ab
ac:
	cM = m.G31
	if i == cM {
		goto w
	}
	cN = m.G30
	if i == cN {
		goto w
	}
	cO = m.G5
	if i != cO {
		goto ad
	}
w:
	cP = m.G31
	a4 = base.B2i32(i == cP)
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if a4 == 0 {
		k = f
		goto y
	}
	cQ = m.G5
	if f != cQ {
		c = f
		goto af
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[50])))
	c = cS
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ag:
	cT = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a9 == 0 {
		goto ah
	}
	cV = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, e, a8)
	a = m.M
	y = cV
ai:
	ag = 0
	D = 83
	if y == ag {
		q = ag
		r = c
		s = D
		goto c
	}
	ah = m.Env.PyObject_Size(m, y)
	a = m.M
	if ah != -1 {
		goto aj
	}
	q = y
	r = c
	s = D
	goto c
ad:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a2 <= a3 {
		a4 = a3
		goto ae
	}
	q = a2
	r = i
	s = 82
	goto c
y:
	bB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if bC == 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD != 0 {
		goto al
	}
ak:
	dc = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+82676, b)
	a = m.M
am:
	as = 84
	at = k
	goto q
ah:
	cW = m.Env.PyObject_GetAttr(m, e, a8)
	a = m.M
	y = cW
	goto ai
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	E = b + 95
	K = ah
an:
	cX = m.G1
	bc = 100
	bd = base.I32_div_s(K, bc)
	be = K - bd*bc
	bf = be >> 31
	L = be ^ bf - bf
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+495184+L<<1))))
	*(*uint16)(unsafe.Add(a, uint32(E+-3))) = uint16(cY)
	bg = E + -2
	if 198 < uint32(K+99) {
		E = bg
		K = bd
		goto an
	}
	bh = E + -3
	cZ = base.B2i32(uint32(L) < 10)
	if uint32(L) < 10 {
		goto ao
	}
	ai = bh
ap:
	bi = b + 94 - ai
	if -1 < ah {
		j = bi
		N = ai
		goto aq
	}
	if uint32(L) < 10 {
		goto ar
	}
	aj = E + -4
as:
	c0 = 45
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(c0)
	j = bi + 1
	N = aj
aq:
	if j == 1 {
		goto at
	}
	ak = 0
	if ak < j {
		goto au
	}
	O = ak
av:
	z = m.Env.PyUnicode_New(m, O, int32(127))
	a = m.M
	if z == 0 {
		q = ak
		r = c
		s = D
		goto c
	}
	P = O - j
	bj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bj&32 == 0 {
		goto aw
	}
	if bj&64 != 0 {
		goto ax
	}
	bk = 28
ay:
	Q = z + bk
az:
	if P < 1 {
		goto A
	}
	if P == 0 {
		goto A
	}
	base.MemoryFill(m, Q, int32(32), P)
A:
	if j < 1 {
		o = z
		goto k
	}
	bl = j & 3
	if uint32(j) < 4 {
		am = 0
		goto aA
	}
	R = 0
aB:
	S = Q + P + R
	T = N + R
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(c2)
	bm = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bm))))
	*(*uint8)(unsafe.Add(a, uint32(S+bm))) = uint8(c3)
	bn = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bn))))
	*(*uint8)(unsafe.Add(a, uint32(S+bn))) = uint8(c4)
	bo = 3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bo))))
	*(*uint8)(unsafe.Add(a, uint32(S+bo))) = uint8(c5)
	al = R + 4
	if j&2147483644 != al {
		R = al
		goto aB
	}
	if bl == 0 {
		o = z
		goto k
	}
	am = al
aA:
	an = N + am
	ao = Q + (am + O - j)
	bp = bl
aC:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(c6)
	bq = 1
	br = bp + -1
	if br != 0 {
		an = an + bq
		ao = ao + bq
		bp = br
		goto aC
	}
	o = z
k:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = Fn10458(m, b+100, 3, da+db+10, bt<<25>>31+int32(uint32(bt)>>2)&7)
	a = m.M
	if bu != 0 {
		goto aD
	}
	q = o
	r = c
	s = D
	goto c
ao:
	ai = bg
	goto ap
ar:
	aj = bh
	goto as
at:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	bs = m.Env.PyUnicode_FromOrdinal(m, c7)
	a = m.M
	if bs == 0 {
		q = ag
		r = c
		s = D
		goto c
	}
	o = bs
	goto k
au:
	O = j
	goto av
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	Q = c1
	goto az
ax:
	bk = 20
	goto ay
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	k = bu
	goto y
al:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	d = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, A, di)
	a = m.M
	if d == 0 {
		goto am
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G17
	if ap != dj {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE <= 1073741823 {
		goto aF
	}
	l = d
l:
	dw = m.G5
	if k != dw {
		n = k
		goto aG
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[50])))
	n = dy
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bI + 1
aH:
	ar = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bK = 5
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bM = 25
	bN = 31
	bO = 2
	bP = 7
	W = Fn10458(m, b+80, bK, dC+dD+bK, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bJ<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bJ)>>(uint(bO)%32))&bP))
	a = m.M
	if W != 0 {
		goto aI
	}
	X = l
	Y = n
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(bQ <= 1073741823) {
		p = X
		B = k
		C = 84
		goto b
	}
	bV = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	bW = 84
	if bV != 0 {
		p = X
		B = k
		C = bW
		goto b
	}
	b0 = X
	b1 = Y
	b2 = k
	b3 = bW
	goto s
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto E
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		t = W
		u = k
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		t = W
		u = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = W
	u = k
	goto f
F:
	if 1073741823 < aq {
		l = V
		goto l
	}
	bH = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		l = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = V
	goto l
aE:
	dk = m.G36
	if ap != dk {
		goto aK
	}
	dl = m.G36
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+44))
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = dn
G:
	bG = 0
	if U == bG {
		X = bG
		Y = d
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	V = U
	aq = dv
	goto F
aF:
	bF = bE + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	V = d
	aq = bF
	goto F
aK:
	do = m.G35
	if ap == do {
		dp = m.G35
		dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
		dr = m.T0[dq].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		U = dr
		goto G
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[56])))
	du = m.Env.PyObject_Format(m, d, dt)
	a = m.M
	U = du
	goto G
}
func Fn10471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, cf, b, cg, aa, ab, av, ch, ci, w, G, cj, ck, cl, H, aw int32
	var e, x, cm, cn, co, I, cp, cq, cr, ax, ay, az, aA, aB, J, ac int32
	var cs, ct, cu, aC, aD, cv, cw, g, aE, aF, aG, aH, cx, cy, A, aI int32
	var ad, aJ, aK, aL, cz, aM, cA, aN, cB, cC, h, cD, cE, cF, cG, aO int32
	var aP, aQ, aR, aS, aT, ae, aU, aV, af, aW, aX, aY, aZ, cH, f, cI int32
	var a0, cJ, a1, cK, cL, i, cM, cN, cO, cP, a2, a3, a4, a5, a6, cQ int32
	var cR, cS, c, a7, cT, a8, cU, a9, cV, cW, y, ag, D, ah, ba, bb int32
	var E, K, cX, bc, bd, be, bf, L, cY, bg, bh, cZ, ai, bi, aj, c0 int32
	var j, N, ak, O, z, P, bj, bk, c1, Q, bl, R, S, T, c2, bm int32
	var c3, bn, c4, bo, c5, al, am, an, ao, bp, c6, bq, br, c7, bs, o int32
	var c8, c9, bt, da, db, bu, bv, bw, bx, by, bz, bA, k, bB, bC, bD int32
	var dc, dd, de, df, dg, dh, di, d, ap, dj, bE, bF, dk, dl, dm, dn int32
	var do, dp, dq, dr, ds, dt, du, U, bG, dv, V, aq, bH, l, dw, dx int32
	var dy, n, bI, ar, dz, dA, dB, bJ, bK, dC, dD, bL, bM, bN, bO, bP int32
	var W, X, Y, bQ, bR, bS, bT, bU, bV, bW, as, at, bX, q, r, s int32
	var bY, bZ, b0, b1, b2, b3, p, B, C, b4, b5, b6, t, u, b7, b8 int32
	var b9, ca, cb, cc, v, Z, cd, ce, F int32
	var dE int64
	_, _, _, _ = cl, cr, cZ, dg
	au = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	cg = m.G1
	dE = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dE
	if l3 == au {
		goto m
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto a
	}
	if aa == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 125401
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, I+124823, b+16)
	a = m.M
a:
	cb = m.G1
	Fn10270(m, cb+106837, 171, cb+1767)
	a = m.M
	F = 0
e:
	m.G0 = b + 112
	return F
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		F = v
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cd {
		F = v
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ce
	if ce != 0 {
		F = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	F = v
	goto e
g:
	cc = m.G1
	Fn10270(m, cc+106837, 172, cc+1767)
	a = m.M
	v = 0
	goto d
J:
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aA = b + 84
	aB = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[43])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[44])))
	if ac != cs {
		goto L
	}
	aC = 24
M:
	aD = *(*int32)(unsafe.Add(a, uint32(J+aC)))
	if aD == 0 {
		goto o
	}
	cv = m.T0[aD].(func(*base.Module, int32, int32, int32, int32) int32)(m, J, aA, -2147483646, 0)
	a = m.M
	g = cv
N:
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	if g == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
O:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto h
	}
	ad = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	if ad != 0 {
		aK = ad
		goto P
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ
P:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if A == 0 {
		goto g
	}
	cz = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[57])))
	cA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aN == 0 {
		goto Q
	}
	cB = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	h = cB
R:
	if h != 0 {
		goto S
	}
	as = 173
	at = 0
q:
	bX = m.G1
	Fn10270(m, bX+106837, as, bX+1767)
	a = m.M
	t = 0
	u = at
f:
	b7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < b7 {
		goto r
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = b8
	if b8 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if u == 0 {
		v = t
		goto d
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b9 {
		v = t
		goto d
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ca
	if ca != 0 {
		v = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	v = t
	goto d
T:
	if w == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if x != 0 {
		goto J
	}
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+55529)
	a = m.M
	goto g
m:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aw {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aw + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	e = H
	goto i
n:
	ch = m.G1
	ci = Fn10443(m, l3, l1+l2<<2, b+80, b+76, l2, aa, ch+108023)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ci < 0 {
		goto T
	}
	if l2 != 0 {
		e = w
		goto i
	}
	if w != 0 {
		e = w
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 108023
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 125401
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, G+124823, b+48)
	a = m.M
	goto a
H:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ab
	goto n
o:
	cw = m.Env.PyObject_VectorcallDict(m, J, aA, int32(-2147483646), int32(0))
	a = m.M
	g = cw
	goto N
L:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	if ct&8 == 0 {
		goto o
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	aC = cu
	goto M
Q:
	cC = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	h = cC
	goto R
b:
	if p == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto j
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	b6 = m.G1
	Fn10270(m, b6+106837, C, b6+1767)
	a = m.M
	t = 0
	u = B
	goto f
s:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	p = b0
	B = b2
	C = b3
	goto b
c:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		p = q
		B = f
		C = s
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		p = q
		B = f
		C = s
		goto b
	}
	b0 = q
	b1 = r
	b2 = f
	b3 = s
	goto s
S:
	cD = m.G31
	if h == cD {
		goto t
	}
	cE = m.G30
	if h == cE {
		goto t
	}
	cF = m.G5
	if h != cF {
		goto W
	}
t:
	cG = m.G31
	aQ = base.B2i32(h == cG)
X:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if aQ == 0 {
		goto Y
	}
	aT = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[58])))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aU {
		f = ae
		goto v
	}
	aX = aT + 992080
	aY = aU
	aZ = ae
Z:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	cH = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = cH
v:
	cI = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[48])))
	cJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if a1 == 0 {
		goto aa
	}
	cK = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, e, a0)
	a = m.M
	i = cK
ab:
	if i != 0 {
		goto ac
	}
	as = 174
	at = f
	goto q
W:
	aO = 0
	aP = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aO <= aP {
		aQ = aP
		goto X
	}
	p = h
	B = aO
	C = 173
	goto b
Y:
	aV = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[59])))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		f = af
		goto v
	}
	aX = aV + 992108
	aY = aW
	aZ = af
	goto Z
aa:
	cL = m.Env.PyObject_GetAttr(m, e, a0)
	a = m.M
	i = cL
	goto ab
ac:
	cM = m.G31
	if i == cM {
		goto w
	}
	cN = m.G30
	if i == cN {
		goto w
	}
	cO = m.G5
	if i != cO {
		goto ad
	}
w:
	cP = m.G31
	a4 = base.B2i32(i == cP)
ae:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if a4 == 0 {
		k = f
		goto y
	}
	cQ = m.G5
	if f != cQ {
		c = f
		goto af
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[50])))
	c = cS
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ag:
	cT = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if a9 == 0 {
		goto ah
	}
	cV = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, e, a8)
	a = m.M
	y = cV
ai:
	ag = 0
	D = 175
	if y == ag {
		q = ag
		r = c
		s = D
		goto c
	}
	ah = m.Env.PyObject_Size(m, y)
	a = m.M
	if ah != -1 {
		goto aj
	}
	q = y
	r = c
	s = D
	goto c
ad:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if a2 <= a3 {
		a4 = a3
		goto ae
	}
	q = a2
	r = i
	s = 174
	goto c
y:
	bB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+56))
	if bC == 0 {
		goto ak
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if bD != 0 {
		goto al
	}
ak:
	dc = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dc
	dd = m.G1
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, dd+82676, b)
	a = m.M
am:
	as = 176
	at = k
	goto q
ah:
	cW = m.Env.PyObject_GetAttr(m, e, a8)
	a = m.M
	y = cW
	goto ai
aj:
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	E = b + 95
	K = ah
an:
	cX = m.G1
	bc = 100
	bd = base.I32_div_s(K, bc)
	be = K - bd*bc
	bf = be >> 31
	L = be ^ bf - bf
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+495184+L<<1))))
	*(*uint16)(unsafe.Add(a, uint32(E+-3))) = uint16(cY)
	bg = E + -2
	if 198 < uint32(K+99) {
		E = bg
		K = bd
		goto an
	}
	bh = E + -3
	cZ = base.B2i32(uint32(L) < 10)
	if uint32(L) < 10 {
		goto ao
	}
	ai = bh
ap:
	bi = b + 94 - ai
	if -1 < ah {
		j = bi
		N = ai
		goto aq
	}
	if uint32(L) < 10 {
		goto ar
	}
	aj = E + -4
as:
	c0 = 45
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(c0)
	j = bi + 1
	N = aj
aq:
	if j == 1 {
		goto at
	}
	ak = 0
	if ak < j {
		goto au
	}
	O = ak
av:
	z = m.Env.PyUnicode_New(m, O, int32(127))
	a = m.M
	if z == 0 {
		q = ak
		r = c
		s = D
		goto c
	}
	P = O - j
	bj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if bj&32 == 0 {
		goto aw
	}
	if bj&64 != 0 {
		goto ax
	}
	bk = 28
ay:
	Q = z + bk
az:
	if P < 1 {
		goto A
	}
	if P == 0 {
		goto A
	}
	base.MemoryFill(m, Q, int32(32), P)
A:
	if j < 1 {
		o = z
		goto k
	}
	bl = j & 3
	if uint32(j) < 4 {
		am = 0
		goto aA
	}
	R = 0
aB:
	S = Q + P + R
	T = N + R
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(c2)
	bm = 1
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bm))))
	*(*uint8)(unsafe.Add(a, uint32(S+bm))) = uint8(c3)
	bn = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bn))))
	*(*uint8)(unsafe.Add(a, uint32(S+bn))) = uint8(c4)
	bo = 3
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+bo))))
	*(*uint8)(unsafe.Add(a, uint32(S+bo))) = uint8(c5)
	al = R + 4
	if j&2147483644 != al {
		R = al
		goto aB
	}
	if bl == 0 {
		o = z
		goto k
	}
	am = al
aA:
	an = N + am
	ao = Q + (am + O - j)
	bp = bl
aC:
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(c6)
	bq = 1
	br = bp + -1
	if br != 0 {
		an = an + bq
		ao = ao + bq
		bp = br
		goto aC
	}
	o = z
k:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = Fn10458(m, b+100, 3, da+db+10, bt<<25>>31+int32(uint32(bt)>>2)&7)
	a = m.M
	if bu != 0 {
		goto aD
	}
	q = o
	r = c
	s = D
	goto c
ao:
	ai = bg
	goto ap
ar:
	aj = bh
	goto as
at:
	c7 = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	bs = m.Env.PyUnicode_FromOrdinal(m, c7)
	a = m.M
	if bs == 0 {
		q = ag
		r = c
		s = D
		goto c
	}
	o = bs
	goto k
au:
	O = j
	goto av
aw:
	c1 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	Q = c1
	goto az
ax:
	bk = 20
	goto ay
aD:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto C
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	k = bu
	goto y
al:
	dh = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[52])))
	d = m.T0[bD].(func(*base.Module, int32, int32) int32)(m, A, di)
	a = m.M
	if d == 0 {
		goto am
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dj = m.G17
	if ap != dj {
		goto aE
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE <= 1073741823 {
		goto aF
	}
	l = d
l:
	dw = m.G5
	if k != dw {
		n = k
		goto aG
	}
	dx = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[50])))
	n = dy
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bI + 1
aH:
	ar = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dB
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bK = 5
	dC = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dD = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bL = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bM = 25
	bN = 31
	bO = 2
	bP = 7
	W = Fn10458(m, b+80, bK, dC+dD+bK, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bJ<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bJ)>>(uint(bO)%32))&bP))
	a = m.M
	if W != 0 {
		goto aI
	}
	X = l
	Y = n
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if !(bQ <= 1073741823) {
		p = X
		B = k
		C = 176
		goto b
	}
	bV = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	bW = 176
	if bV != 0 {
		p = X
		B = k
		C = bW
		goto b
	}
	b0 = X
	b1 = Y
	b2 = k
	b3 = bW
	goto s
aI:
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		goto E
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bT {
		t = W
		u = k
		goto f
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		t = W
		u = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	t = W
	u = k
	goto f
F:
	if 1073741823 < aq {
		l = V
		goto l
	}
	bH = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		l = V
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = V
	goto l
aE:
	dk = m.G36
	if ap != dk {
		goto aK
	}
	dl = m.G36
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+44))
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	U = dn
G:
	bG = 0
	if U == bG {
		X = bG
		Y = d
		goto aJ
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)))
	V = U
	aq = dv
	goto F
aF:
	bF = bE + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	V = d
	aq = bF
	goto F
aK:
	do = m.G35
	if ap == do {
		dp = m.G35
		dq = *(*int32)(unsafe.Add(a, uint32(dp)+44))
		dr = m.T0[dq].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		U = dr
		goto G
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[56])))
	du = m.Env.PyObject_Format(m, d, dt)
	a = m.M
	U = du
	goto G
}
func Fn11435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, b6, b, ax, I, ay, W, az, X, aA, Y, aB, b7, b8, Z, aC int32
	var aa, aD, ab, aE, J, b9, ca, cb, cc, cd, aF, aG, ac, ad, ce, ae int32
	var af, p, q, cf, cg, ch, ci, aH, cj, c, t, h, ck, aI, cl, cm int32
	var aJ, ag, aK, aL, aM, cn, co, cp, cq, cr, cs, ct, cu, u, ah, aN int32
	var ai, aO, cv, cw, aP, aj, aQ, aR, cx, cy, cz, cA, cB, cC, cD, cE int32
	var k, aS, cF, e, cG, cH, cI, aT, ak, aU, aV, aW, cJ, cK, cL, cM int32
	var cN, cO, v, w, aX, aY, aZ, a0, al, a1, cP, x, a2, a3, d, f int32
	var a4, a5, a6, cQ, l, cR, a7, cS, cT, cU, y, am, a8, an, a9, ba int32
	var bb, bc, z, bd, ao, ap, aq, cV, cW, ar, be, cX, cY, as, cZ, c0 int32
	var A, bf, K, bg, c1, bh, L, c2, c3, c4, bi, i, c5, bj, at, N int32
	var c6, c7, c8, bk, j, au, c9, da, db, bl, dc, dd, bm, bn, bo, bp int32
	var bq, B, r, s, br, bs, bt, bu, bv, bw, bx, by, de, df, C, bz int32
	var bA, bB, bC, bD, bE, bF, bG, O, bH, bI, g, bJ, D, E, F, bK int32
	var bL, bM, bN, bO, n, o, bP, bQ, P, bR, bS, Q, bT, bU, R, bV int32
	var bW, G, S, dg, dh, di, T, bX, bY, U, bZ, b0, V, b1, b2, b3 int32
	var H int32
	var dj, dk, dl, dm, b4, av, b5 int64
	var dn, do float64
	_, _ = cb, di
	aw = 0
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	dj = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dj
	dk = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dk
	if l3 == aw {
		goto u
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto u
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 22484
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 30796
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, J+124823, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if U == 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bZ {
		goto m
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto n
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b1 {
		goto n
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b2
	if b2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
n:
	b3 = m.G1
	Fn11358(m, b3+22467, 61, b3+2301)
	a = m.M
	H = 0
g:
	m.G0 = b + 112
	return H
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if T == 0 {
		goto f
	}
	bX = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bX {
		goto f
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bY
	if bY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 22484
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 30796
	dg = m.G10
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_Format(m, dh, S+124823, b+32)
	a = m.M
	goto e
L:
	G = q + 2
	goto c
M:
	G = q + 3
	goto c
N:
	G = l2 + ad
	goto c
h:
	cj = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if cj != t {
		goto O
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ck = m.G5
	if c != ck {
		goto P
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cl = m.G36
	cm = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[62])))
	if aI != cl {
		goto Q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ag&1 == 0 {
		goto R
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		e = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
	e = h
o:
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cH = m.G36
	cI = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[63])))
	if cG != cH {
		goto S
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ak&1 == 0 {
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if aU <= 1073741823 {
		goto U
	}
	d = e
	f = e
b:
	a4 = 0
	a5 = 75
	a6 = Fn11436(m, f, d)
	a = m.M
	if a6 < a4 {
		g = a5
		goto a
	}
	if a6 == 0 {
		goto V
	}
	cQ = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[64])))
	cR = m.G5
	if l == cR {
		goto x
	}
	if d == l {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = m.G35
	if a7 != cS {
		goto W
	}
	cT = Fn11437(m, d, l)
	a = m.M
	as = cT
X:
	if as < 0 {
		g = a5
		goto a
	}
	bg = as
Y:
	if bg != 0 {
		goto i
	}
V:
	c1 = m.G1
	bh = 77
	L = m.Env.PyObject_Repr(m, f)
	a = m.M
	if L == 0 {
		g = bh
		goto a
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[65])))
	c3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	c4 = m.G17
	if c3 == c4 {
		i = L
		goto Z
	}
	bi = Fn11439(m, L, c2)
	a = m.M
	if bi == 0 {
		g = bh
		goto a
	}
	i = bi
Z:
	c5 = m.G1
	bj = 77
	at = 0
	N = m.Env.PyObject_Repr(m, d)
	a = m.M
	if N == at {
		r = bj
		s = at
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[65])))
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+4))
	c8 = m.G17
	if c7 == c8 {
		j = N
		goto aa
	}
	bk = Fn11439(m, N, c6)
	a = m.M
	if bk == 0 {
		r = bj
		s = at
		goto y
	}
	j = bk
aa:
	au = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bl = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	dc = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	B = Fn11440(m, b+80, 5, dc+dd+38, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if B != 0 {
		goto ab
	}
	r = 76
	s = j
y:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto z
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if s == 0 {
		g = r
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		g = r
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu == 0 {
		bF = r
		bG = s
		goto A
	}
	g = r
a:
	bJ = m.G1
	Fn11358(m, bJ+22467, g, bJ+2301)
	a = m.M
	D = d
	E = f
	F = a4
B:
	bK = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bK {
		n = D
		o = F
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bL
	if bL != 0 {
		n = D
		o = F
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	n = D
	o = F
p:
	if n == 0 {
		goto q
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto q
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto r
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto r
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
r:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto s
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto s
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		H = o
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bV {
		H = o
		goto g
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bW
	if bW != 0 {
		H = o
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	H = o
	goto g
C:
	aF = 3
	aG = l2 & aF
	if aG == aF {
		af = l2
		goto ac
	}
	ac = b + 56 + l2<<2
	ad = 0
ad:
	ce = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ce == 0 {
		goto N
	}
	ae = ad + 1
	if aG^ae != 3 {
		ac = ac + 4
		ad = ae
		goto ad
	}
	af = l2 + ae
ac:
	if uint32(l2) < 3 {
		goto h
	}
	p = b + 56 + af<<2
	q = af
ae:
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if cf == 0 {
		G = q
		goto c
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if cg != 0 {
		goto af
	}
	G = q + 1
	goto c
I:
	cc = m.G1
	cd = Fn11429(m, l3, ay, b+80, b+56, l2, I, cc+22484)
	a = m.M
	if cd < 0 {
		goto e
	}
	goto C
u:
	if l2 != 3 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aC + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aE {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aE + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	goto h
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	b7 = m.G1
	b8 = Fn11429(m, l3, ay, b+80, b+56, l2, I, b7+22484)
	a = m.M
	if b8 < 0 {
		goto e
	}
	if 2 < uint32(l2) {
		goto h
	}
	goto C
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto v
J:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	goto w
af:
	ch = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if ch == 0 {
		goto L
	}
	ci = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ci == 0 {
		goto M
	}
	aH = q + 4
	if aH != 3 {
		p = p + 16
		q = aH
		goto ae
	}
	goto h
D:
	bO = m.G1
	Fn11358(m, bO+22467, bN, bO+2301)
	a = m.M
	n = bM
	o = 0
	goto p
j:
	if x != 0 {
		d = x
		f = e
		goto b
	}
	a2 = m.G1
	Fn11358(m, a2+22467, 71, a2+2301)
	a = m.M
	a3 = 0
	D = a3
	E = e
	F = a3
	goto B
am:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aV != 0 {
		goto an
	}
	al = a0
ao:
	a1 = base.I32_div_s(al, int32(4))
	cP = m.Env.PyLong_FromLong(m, a1-base.B2i32(al < a1<<2))
	a = m.M
	x = cP
	goto j
E:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
ap:
	if v == 0 {
		d = c
		f = w
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aY {
		d = c
		f = w
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ
	if aZ != 0 {
		d = c
		f = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	d = c
	f = w
	goto b
O:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aS + 1
aq:
	cF = m.G5
	if c != cF {
		v = 0
		w = t
		goto E
	}
	e = t
	goto o
P:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		ai = ah
		goto ar
	}
	aN = ah + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	ai = aN
ar:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G36
	cw = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[63])))
	if aO != cv {
		goto as
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aj&1 == 0 {
		goto at
	}
	if 1073741823 < ai {
		k = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
	k = c
d:
	if k != 0 {
		v = c
		w = k
		goto E
	}
	bM = c
	bN = 67
	goto D
k:
	if u != 0 {
		e = u
		goto o
	}
	bM = 0
	bN = 64
	goto D
Q:
	cs = m.G35
	if aI != cs {
		goto au
	}
	dn = *(*float64)(unsafe.Add(a, uint32(h)+8))
	ct = m.Env.PyFloat_FromDouble(m, base.F64_mul(dn, float64(1024)))
	a = m.M
	u = ct
	goto k
R:
	if ag&-8 != 8 {
		goto av
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if ag&2 != 0 {
		goto aw
	}
	aM = aL
ax:
	cn = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aM)<<10)
	a = m.M
	u = cn
	goto k
av:
	co = m.G36
	cp = *(*int32)(unsafe.Add(a, uint32(co)+48))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+8))
	cr = m.T0[cq].(func(*base.Module, int32, int32) int32)(m, h, aJ)
	a = m.M
	u = cr
	goto k
aw:
	aM = 0 - aL
	goto ax
au:
	cu = m.Env.PyNumber_Multiply(m, h, aJ)
	a = m.M
	u = cu
	goto k
as:
	cC = m.G35
	if aO != cC {
		goto ay
	}
	do = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cD = m.Env.PyFloat_FromDouble(m, base.F64_mul(do, float64(4)))
	a = m.M
	k = cD
	goto d
at:
	if aj&-8 != 8 {
		goto az
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj&2 != 0 {
		goto aA
	}
	aR = aQ
aB:
	cx = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(aR)<<2)
	a = m.M
	k = cx
	goto d
az:
	cy = m.G36
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+48))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cB = m.T0[cA].(func(*base.Module, int32, int32) int32)(m, aP, c)
	a = m.M
	k = cB
	goto d
aA:
	aR = 0 - aQ
	goto aB
ay:
	cE = m.Env.PyNumber_Multiply(m, aP, c)
	a = m.M
	k = cE
	goto d
S:
	cO = m.Env.PyNumber_FloorDivide(m, e, aT)
	a = m.M
	x = cO
	goto j
T:
	aV = ak & 2
	aW = int32(uint32(ak) >> 3)
	if aW == 1 {
		goto am
	}
	if aW != 2 {
		goto aC
	}
	dl = int64(*(*uint32)(unsafe.Add(a, uint32(e)+16)))
	dm = int64(*(*uint32)(unsafe.Add(a, uint32(e)+12)))
	b4 = dl<<30 | dm
	if aV != 0 {
		goto aD
	}
	av = b4
aE:
	b5 = base.I64_div_s(av, int64(4))
	cJ = m.Env.PyLong_FromLongLong(m, b5-base.I64_extend_i32_u(base.B2i32(av < b5<<2)))
	a = m.M
	x = cJ
	goto j
U:
	*(*int32)(unsafe.Add(a, uint32(e))) = aU + 1
	d = e
	f = e
	goto b
aC:
	cK = m.G36
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+48))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+116))
	cN = m.T0[cM].(func(*base.Module, int32, int32) int32)(m, e, aT)
	a = m.M
	x = cN
	goto j
aD:
	av = 0 - b4
	goto aE
an:
	al = 0 - a0
	goto ao
i:
	O = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if O != 0 {
		goto aF
	}
	g = 79
	goto a
l:
	bg = int32(uint32(K^-1) >> 31)
	goto Y
t:
	if A == 0 {
		goto i
	}
	if y&2 != 0 {
		goto aG
	}
	bf = A
aH:
	K = bf
	goto l
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	A = cZ - c0
	goto t
x:
	cX = m.Env.PyObject_RichCompare(m, d, l, int32(5))
	a = m.M
	cY = Fn11438(m, cX)
	a = m.M
	as = cY
	goto X
W:
	cU = m.G36
	if a7 != cU {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if y != am {
		goto aJ
	}
	z = int32(uint32(y) >> 3)
aK:
	if z == 0 {
		goto i
	}
	if z == 1 {
		goto aI
	}
	bd = z<<2 + 8
	ao = z
	ap = d + bd
	aq = l + bd
aL:
	cV = *(*int32)(unsafe.Add(a, uint32(ap)))
	cW = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = cV - cW
	if uint32(ao) < 2 {
		A = ar
		goto t
	}
	be = -4
	if ar == 0 {
		ao = ao + -1
		ap = ap + be
		aq = aq + be
		goto aL
	}
	A = ar
	goto t
aJ:
	a8 = 3
	an = y & a8
	a9 = am & a8
	if !(uint32(an) <= uint32(a9)) {
		K = -1
		goto l
	}
	if !(uint32(a9) <= uint32(an)) {
		K = 1
		goto l
	}
	ba = 3
	bb = int32(uint32(y) >> (uint(ba) % 32))
	bc = (bb - int32(uint32(am)>>(uint(ba)%32))) * (1 - an)
	if bc != 0 {
		K = bc
		goto l
	}
	z = bb
	goto aK
aG:
	bf = 0 - A
	goto aH
A:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	g = bF
	goto a
ab:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto F
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bx = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bx {
		goto G
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = by
	if by != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	de = m.G25
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	C = Fn11369(m, df, b+76, -2147483647)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bz {
		goto H
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bA
	if bA != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	bB = 76
	if C == 0 {
		g = bB
		goto a
	}
	Fn11430(m, C)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		g = bB
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	bE = 76
	if bD != 0 {
		g = bE
		goto a
	}
	bF = bE
	bG = C
	goto A
aF:
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bH + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = f
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bI + 1
aN:
	*(*int32)(unsafe.Add(a, uint32(O)+20)) = d
	D = d
	E = f
	F = O
	goto B
}
func Fn11544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cn, b, ao, W, X, ap, Y, aq, Z, ar, co, cp, as, cq, at int32
	var cr, au, aa, av, cs, aw, ct, ax, ab, cu, H, cv, cw, cx, I, ay int32
	var az, J, aA, aB, K, aC, ac, ad, ae, aD, cy, aE, cz, aF, af, cA int32
	var aG, cB, aH, c, d, s, aI, aJ, aK, cC, ag, cD, x, aL, t, cE int32
	var aM, aN, aO, cF, cG, cH, L, aP, aQ, N, aR, aS, aT, aU, cI, cJ int32
	var cK, aV, g, aW, cL, ah, cM, y, aX, aY, cN, cO, cP, aZ, k, cQ int32
	var a0, cR, a1, cS, cT, u, a2, a3, cU, cV, ai, aj, a4, a5, a6, a7 int32
	var v, z, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, cW, cX, bi int32
	var bj, O, bk, cY, bl, ak, bm, bn, A, cZ, c0, c1, c2, bo, bp, c3 int32
	var c4, c5, P, bq, al, br, bs, bt, am, B, C, bu, bv, f, bw, bx int32
	var c6, an, l, D, by, c7, c8, Q, bz, bA, bB, bC, n, o, bD, bE int32
	var bF, bG, c9, bH, da, bI, db, dc, bJ, dd, bK, de, bL, df, dg, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, dh, bW, bX, di, dj, dk, bY int32
	var bZ, b0, b1, b2, b3, p, w, q, r, b4, b5, b6, b7, b8, b9, ca int32
	var cb, h, i, j, cc, E, R, S, cd, ce, cf, cg, T, ch, ci, U int32
	var cj, ck, V, cl, cm, F int32
	var dl, dm int64
	_, _, _, _, _, _ = cx, cE, cH, c2, c5, dk
	G = 0
	cn = m.G0
	b = cn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ao = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	if l3 == G {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 22614
	cE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aM = t + 6360
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 1 {
		goto V
	}
	aN = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if l2 < 1 {
		goto X
	}
	aO = t + 30796
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, t+124823, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	aT = m.G1
	Fn11358(m, aT+22585, 863, aT+2301)
	a = m.M
	F = 0
c:
	m.G0 = b + 144
	return F
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		F = E
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		F = E
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		F = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = E
	goto c
a:
	cc = m.G1
	Fn11358(m, cc+22585, j, cc+2301)
	a = m.M
	E = 0
	R = h
	S = i
	goto t
l:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[71])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ah, cM)
	a = m.M
	if y == 0 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		k = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	k = y
w:
	cQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[74])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a1 == 0 {
		goto aa
	}
	cS = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	u = cS
ab:
	if u != 0 {
		goto ac
	}
	p = k
	w = g
	q = 0
	r = 865
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if p == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		h = c
		i = d
		j = r
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		h = c
		i = d
		j = r
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		h = c
		i = d
		j = r
		goto a
	}
	ca = q
	cb = r
ad:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	h = c
	i = d
	j = cb
	goto a
ae:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto y
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aU, cJ)
	a = m.M
	if cK != 0 {
		goto af
	}
	h = c
	i = d
	j = 864
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ah:
	aK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if x == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	g = x
	goto l
p:
	switch l2 + -1 {
	case 0:
		ac = 0
		ad = G
		goto z
	case 1:
		aB = G
		goto A
	case 2:
		goto ai
	default:
		goto S
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
q:
	co = m.G1
	cp = Fn11429(m, l3, l1+l2<<2, b+128, b+112, l2, W, co+22614)
	a = m.M
	if cp < 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as != 0 {
		aa = as
		goto aj
	}
	cq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < at {
		goto ak
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	aa = au
aj:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av != 0 {
		ab = av
		goto al
	}
	cs = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aw {
		goto am
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aw + 1
am:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ab = ax
al:
	if l2 != 0 {
		c = aa
		d = ab
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 0 {
		c = aa
		d = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 22614
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 125401
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+124823, b+80)
	a = m.M
	goto g
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto q
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto r
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto s
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		af = ac
		goto ar
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto as
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
as:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	af = aF
ar:
	if ad != 0 {
		c = af
		d = ad
		goto d
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto at
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
at:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	c = af
	d = aH
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ac = K
	ad = aB
	goto z
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	aB = J
	goto A
T:
	aM = t + 7330
	goto U
V:
	aN = 1
	goto W
X:
	aO = t + 125401
	goto Y
y:
	aV = Fn11374(m, ag)
	a = m.M
	if aV != 0 {
		g = aV
		goto l
	}
	h = c
	i = d
	j = 864
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
B:
	b3 = 0
	p = b3
	w = g
	q = b3
	r = 865
	goto m
Z:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aw
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aY, cO)
	a = m.M
	if cP == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aZ = Fn11374(m, ah)
	a = m.M
	if aZ == 0 {
		goto B
	}
	k = aZ
	goto w
aa:
	cT = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	u = cT
	goto ab
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G43
	if cU == cV {
		goto ax
	}
	v = 0
	z = g
	a8 = b + 128 | 4
	a9 = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	e = Fn11369(m, z, a8, a9)
	a = m.M
	if v == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	bg = 864
	if e == 0 {
		h = c
		i = d
		j = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G21
	if bh == cW {
		goto az
	}
	cX = m.G20
	if bh != cX {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi != 2 {
		A = bi
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		bl = bj
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = cY
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bm <= 1073741823 {
		bs = bm
		bt = O
		am = ak
		goto G
	}
	B = O
	C = ak
H:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		n = B
		o = C
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		bA = B
		bB = e
		bC = C
		goto I
	}
	n = B
	o = C
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[75])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if bI == 0 {
		goto aC
	}
	db = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, s, bH, n)
	a = m.M
	bJ = db
aD:
	if 0 <= bJ {
		goto aE
	}
	bS = 866
aF:
	h = n
	i = o
	j = bS
	goto a
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	v = aj
	z = ai
	a8 = b + 128
	a9 = 4
	goto ay
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		h = c
		i = d
		j = bg
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	b2 = 864
	if b1 == 0 {
		ca = e
		cb = b2
		goto ad
	}
	h = c
	i = d
	j = b2
	goto a
M:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dh = Fn11546(m)
	a = m.M
	if dh != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bW = m.G1
	if l != 0 {
		goto aJ
	}
	bX = 30796
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW + bX
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bW+60307, b+64)
	a = m.M
aI:
	bY = 864
	if l == 0 {
		h = c
		i = d
		j = bY
		goto a
	}
	bZ = 0
	p = bZ
	w = l
	q = bZ
	r = bY
	goto m
O:
	E = bR
	R = n
	S = o
	goto t
aL:
	if 1073741823 < Q {
		goto P
	}
	bQ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	p = by
	w = l
	q = D
	r = 864
	goto m
I:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	n = bA
	o = bC
	goto e
aA:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	l = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto aM
	}
	bT = 0
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
	B = bt
	C = am
	goto H
aN:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
aO:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= br {
		B = P
		C = al
		goto H
	}
	bs = br
	bt = P
	am = al
	goto G
F:
	if A < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+124907, b+32)
	a = m.M
	goto f
az:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == 2 {
		goto aN
	}
	A = bn
	goto F
aP:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bo = m.G1
	if A != 0 {
		goto aQ
	}
	bp = 30796
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + bp
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+60307, b+48)
	a = m.M
	goto f
aQ:
	bp = 125401
	goto aR
aM:
	D = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		bT = 1
		goto M
	}
	by = 0
	c7 = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c8 = Fn11545(m, c7)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 < by {
		goto aL
	}
	if 1073741823 < Q {
		n = l
		o = D
		goto e
	}
	bz = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		n = l
		o = D
		goto e
	}
	bA = l
	bB = f
	bC = D
	goto I
aC:
	dc = m.Env.PyObject_SetAttr(m, s, bH, n)
	a = m.M
	bJ = dc
	goto aD
aE:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[76])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bL == 0 {
		goto aS
	}
	df = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, s, bK, o)
	a = m.M
	bM = df
aT:
	if 0 <= bM {
		goto aU
	}
	bS = 867
	goto aF
aS:
	dg = m.Env.PyObject_SetAttr(m, s, bK, o)
	a = m.M
	bM = dg
	goto aT
aU:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		bR = bN
		goto O
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	bR = bP
	goto O
aJ:
	bX = 125401
	goto aK
}
func Fn11551(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, cn, b, ao, W, X, ap, Y, aq, Z, ar, co, cp, as, cq, at int32
	var cr, au, aa, av, cs, aw, ct, ax, ab, cu, H, cv, cw, cx, I, ay int32
	var az, J, aA, aB, K, aC, ac, ad, ae, aD, cy, aE, cz, aF, af, cA int32
	var aG, cB, aH, c, d, s, aI, aJ, aK, cC, ag, cD, x, aL, t, cE int32
	var aM, aN, aO, cF, cG, cH, L, aP, aQ, N, aR, aS, aT, aU, cI, cJ int32
	var cK, aV, g, aW, cL, ah, cM, y, aX, aY, cN, cO, cP, aZ, k, cQ int32
	var a0, cR, a1, cS, cT, u, a2, a3, cU, cV, ai, aj, a4, a5, a6, a7 int32
	var v, z, a8, a9, e, ba, bb, bc, bd, be, bf, bg, bh, cW, cX, bi int32
	var bj, O, bk, cY, bl, ak, bm, bn, A, cZ, c0, c1, c2, bo, bp, c3 int32
	var c4, c5, P, bq, al, br, bs, bt, am, B, C, bu, bv, f, bw, bx int32
	var c6, an, l, D, by, c7, c8, Q, bz, bA, bB, bC, n, o, bD, bE int32
	var bF, bG, c9, bH, da, bI, db, dc, bJ, dd, bK, de, bL, df, dg, bM int32
	var bN, bO, bP, bQ, bR, bS, bT, bU, bV, dh, bW, bX, di, dj, dk, bY int32
	var bZ, b0, b1, b2, b3, p, w, q, r, b4, b5, b6, b7, b8, b9, ca int32
	var cb, h, i, j, cc, E, R, S, cd, ce, cf, cg, T, ch, ci, U int32
	var cj, ck, V, cl, cm, F int32
	var dl, dm int64
	_, _, _, _, _, _ = cx, cE, cH, c2, c5, dk
	G = 0
	cn = m.G0
	b = cn - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	ao = m.G1
	dl = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = dl
	dm = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dm
	if l3 == G {
		goto p
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto g
	}
	if W == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 23032
	cE = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto T
	}
	aM = t + 6360
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aM
	if l2 < 1 {
		goto V
	}
	aN = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aN
	if l2 < 1 {
		goto X
	}
	aO = t + 30796
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aO
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, t+124823, b)
	a = m.M
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	aT = m.G1
	Fn11358(m, aT+23003, 898, aT+2301)
	a = m.M
	F = 0
c:
	m.G0 = b + 144
	return F
t:
	cd = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < cd {
		goto u
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ce
	if ce != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
u:
	cf = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cf {
		goto v
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cg
	if cg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto j
	}
	ch = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ch {
		goto j
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ci
	if ci != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cj {
		goto k
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ck
	if ck != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
k:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		F = E
		goto c
	}
	cl = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cl {
		F = E
		goto c
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cm
	if cm != 0 {
		F = E
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	F = E
	goto c
a:
	cc = m.G1
	Fn11358(m, cc+23003, j, cc+2301)
	a = m.M
	E = 0
	R = h
	S = i
	goto t
l:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[71])))
	ah = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[73])))
	cM = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ah, cM)
	a = m.M
	if y == 0 {
		goto Z
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		k = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aX + 1
	k = y
w:
	cQ = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[77])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a1 == 0 {
		goto aa
	}
	cS = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, k, a0)
	a = m.M
	u = cS
ab:
	if u != 0 {
		goto ac
	}
	p = k
	w = g
	q = 0
	r = 900
m:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < b4 {
		goto x
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = b5
	if b5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if p == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	if q == 0 {
		h = c
		i = d
		j = r
		goto a
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b8 {
		h = c
		i = d
		j = r
		goto a
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b9
	if b9 != 0 {
		h = c
		i = d
		j = r
		goto a
	}
	ca = q
	cb = r
ad:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	h = c
	i = d
	j = cb
	goto a
ae:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto y
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aU, cJ)
	a = m.M
	if cK != 0 {
		goto af
	}
	h = c
	i = d
	j = 899
	goto a
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
ag:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
ah:
	aK = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[71])))
	ag = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	cD = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cC, ag, cD)
	a = m.M
	if x == 0 {
		goto ae
	}
	aL = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aL {
		g = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aL + 1
	g = x
	goto l
p:
	switch l2 + -1 {
	case 0:
		ac = 0
		ad = G
		goto z
	case 1:
		aB = G
		goto A
	case 2:
		goto ai
	default:
		goto S
	}
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto b
q:
	co = m.G1
	cp = Fn11429(m, l3, l1+l2<<2, b+128, b+112, l2, W, co+23032)
	a = m.M
	if cp < 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if as != 0 {
		aa = as
		goto aj
	}
	cq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < at {
		goto ak
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = at + 1
ak:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = au
	aa = au
aj:
	av = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if av != 0 {
		ab = av
		goto al
	}
	cs = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aw {
		goto am
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aw + 1
am:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ax
	ab = ax
al:
	if l2 != 0 {
		c = aa
		d = ab
		goto d
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cu != 0 {
		c = aa
		d = ab
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 23032
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 125401
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, H+124823, b+80)
	a = m.M
	goto g
r:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	goto q
s:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Y
	goto r
R:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	goto s
z:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ae
	if ac != 0 {
		af = ac
		goto ar
	}
	cy = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aE {
		goto as
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aE + 1
as:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aF
	af = aF
ar:
	if ad != 0 {
		c = af
		d = ad
		goto d
	}
	cA = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aG {
		goto at
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aG + 1
at:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aH
	c = af
	d = aH
	goto d
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	ac = K
	ad = aB
	goto z
ai:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	aB = J
	goto A
T:
	aM = t + 7330
	goto U
V:
	aN = 1
	goto W
X:
	aO = t + 125401
	goto Y
y:
	aV = Fn11374(m, ag)
	a = m.M
	if aV != 0 {
		g = aV
		goto l
	}
	h = c
	i = d
	j = 899
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
B:
	b3 = 0
	p = b3
	w = g
	q = b3
	r = 900
	goto m
Z:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto aw
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aY, cO)
	a = m.M
	if cP == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aZ = Fn11374(m, ah)
	a = m.M
	if aZ == 0 {
		goto B
	}
	k = aZ
	goto w
aa:
	cT = m.Env.PyObject_GetAttr(m, k, a0)
	a = m.M
	u = cT
	goto ab
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	cU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cV = m.G43
	if cU == cV {
		goto ax
	}
	v = 0
	z = g
	a8 = b + 128 | 4
	a9 = -2147483645
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = v
	e = Fn11369(m, z, a8, a9)
	a = m.M
	if v == 0 {
		goto o
	}
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		goto o
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		goto E
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bf
	if bf != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	bg = 899
	if e == 0 {
		h = c
		i = d
		j = bg
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cW = m.G21
	if bh == cW {
		goto az
	}
	cX = m.G20
	if bh != cX {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi != 2 {
		A = bi
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		bl = bj
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = bk + 1
	cY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bl = cY
aB:
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bm <= 1073741823 {
		bs = bm
		bt = O
		am = ak
		goto G
	}
	B = O
	C = ak
H:
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		n = B
		o = C
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bv
	if bv == 0 {
		bA = B
		bB = e
		bC = C
		goto I
	}
	n = B
	o = C
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto J
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto K
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bG
	if bG != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	c9 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[78])))
	da = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(da)+76))
	if bI == 0 {
		goto aC
	}
	db = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, s, bH, n)
	a = m.M
	bJ = db
aD:
	if 0 <= bJ {
		goto aE
	}
	bS = 901
aF:
	h = n
	i = o
	j = bS
	goto a
ax:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aG:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aH:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	v = aj
	z = ai
	a8 = b + 128
	a9 = 4
	goto ay
f:
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		h = c
		i = d
		j = bg
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	b2 = 899
	if b1 == 0 {
		ca = e
		cb = b2
		goto ad
	}
	h = c
	i = d
	j = b2
	goto a
M:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto N
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bV
	if bV != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	dh = Fn11546(m)
	a = m.M
	if dh != 0 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bT
	bW = m.G1
	if l != 0 {
		goto aJ
	}
	bX = 30796
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW + bX
	di = m.G25
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	dk = m.Env.PyErr_Format(m, dj, bW+60307, b+64)
	a = m.M
aI:
	bY = 899
	if l == 0 {
		h = c
		i = d
		j = bY
		goto a
	}
	bZ = 0
	p = bZ
	w = l
	q = bZ
	r = bY
	goto m
O:
	E = bR
	R = n
	S = o
	goto t
aL:
	if 1073741823 < Q {
		goto P
	}
	bQ = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bQ
	if bQ != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	p = by
	w = l
	q = D
	r = 899
	goto m
I:
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
	n = bA
	o = bC
	goto e
aA:
	f = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if f == 0 {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	c6 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(c6)+112))
	l = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if l != 0 {
		goto aM
	}
	bT = 0
	goto M
G:
	*(*int32)(unsafe.Add(a, uint32(am))) = bs + 1
	B = bt
	C = am
	goto H
aN:
	P = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = bq + 1
aO:
	al = *(*int32)(unsafe.Add(a, uint32(e)+20))
	br = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741824 <= br {
		B = P
		C = al
		goto H
	}
	bs = br
	bt = P
	am = al
	goto G
F:
	if A < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 2
	cZ = m.G1
	c0 = m.G25
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_Format(m, c1, cZ+124907, b+32)
	a = m.M
	goto f
az:
	bn = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bn == 2 {
		goto aN
	}
	A = bn
	goto F
aP:
	if A < 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A
	bo = m.G1
	if A != 0 {
		goto aQ
	}
	bp = 30796
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bo + bp
	c3 = m.G25
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_Format(m, c4, bo+60307, b+48)
	a = m.M
	goto f
aQ:
	bp = 125401
	goto aR
aM:
	D = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if D == 0 {
		bT = 1
		goto M
	}
	by = 0
	c7 = m.T0[an].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	c8 = Fn11545(m, c7)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	if c8 < by {
		goto aL
	}
	if 1073741823 < Q {
		n = l
		o = D
		goto e
	}
	bz = Q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		n = l
		o = D
		goto e
	}
	bA = l
	bB = f
	bC = D
	goto I
aC:
	dc = m.Env.PyObject_SetAttr(m, s, bH, n)
	a = m.M
	bJ = dc
	goto aD
aE:
	dd = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[79])))
	de = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(de)+76))
	if bL == 0 {
		goto aS
	}
	df = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, s, bK, o)
	a = m.M
	bM = df
aT:
	if 0 <= bM {
		goto aU
	}
	bS = 902
	goto aF
aS:
	dg = m.Env.PyObject_SetAttr(m, s, bK, o)
	a = m.M
	bM = dg
	goto aT
aU:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		bR = bN
		goto O
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	bR = bP
	goto O
aJ:
	bX = 125401
	goto aK
}
func Fn12914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ad, bZ, v, ae, N, af, O, ag, P, b0, b1, Q, ah, R int32
	var ai, w, b2, b3, b4, S, b5, b6, aj, T, U, ak, b7, al, am, V int32
	var l, n, b8, b9, ca, cb, an, r, c, x, cc, ao, cd, ap, ce, cf int32
	var e, aq, cg, ch, y, ar, W, as, at, au, av, aw, ci, ax, cj, ay int32
	var ck, cl, f, az, aA, aB, cm, cn, z, aC, X, aD, aE, aF, aG, aH int32
	var co, aI, cp, aJ, cq, cr, cs, ct, aK, cu, aL, cv, aM, cw, cx, cy int32
	var cz, aN, cA, aO, cB, aP, cC, cD, cE, cF, aQ, o, aR, h, Y, cG int32
	var aS, aT, Z, aU, s, aV, aa, aW, aX, aY, aZ, i, j, ab, cH, a0 int32
	var cI, a1, cJ, cK, g, a2, a3, a4, cL, cM, A, a5, ac, a6, a7, a8 int32
	var a9, ba, cN, bb, cO, bc, cP, cQ, cR, cS, bd, cT, be, cU, bf, cV int32
	var cW, cX, cY, bg, cZ, bh, c0, bi, c1, c2, c3, c4, bj, bk, B, bl int32
	var bm, bn, bo, bp, bq, p, C, D, c5, c6, E, br, bs, bt, bu, bv int32
	var bw, bx, by, k, bz, F, bA, bB, bC, bD, bE, bF, G, bG, bH, H int32
	var bI, bJ, I, bK, bL, bM, bN, d, bO, q, bP, bQ, bR, bS, t, J int32
	var c7, c8, c9, K, bT, bU, L, bV, bW, bX, u int32
	var da int64
	_, _, _ = b4, c6, c9
	bY = m.G0
	b = bY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	if l3 == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto w
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto x
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30796
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, w+124823, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bX = m.G1
	Fn12702(m, bX+6640, 619, bX+903)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 6683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30796
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+124823, b+32)
	a = m.M
	goto c
L:
	t = l + 2
	goto b
M:
	t = l + 3
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	cc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[82])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if ap == x {
		goto N
	}
	ce = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = ce
O:
	if e == 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, ch, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto j
	}
	W = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		at = W
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	at = as
Q:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if y == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ci = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ay == 0 {
		goto R
	}
	ck = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = ck
S:
	az = 623
	if f == 0 {
		d = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	z = m.Env.PyObject_VectorcallMethod(m, cn, b+56, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto k
	}
	X = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		aE = X
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
U:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if z == 0 {
		d = az
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	co = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[84])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aJ == 0 {
		goto V
	}
	cq = m.G5
	cr = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, cq)
	a = m.M
	aK = cr
W:
	if 0 <= aK {
		goto X
	}
	d = 624
a:
	bO = m.G1
	Fn12702(m, bO+6640, d, bO+903)
	a = m.M
	q = 0
B:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if r == 0 {
		u = q
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		u = q
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		u = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = q
	goto e
D:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b7 == 0 {
		t = T
		goto b
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto Z
	}
	V = al
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = V
	n = b + 72 + V<<2
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b8 == 0 {
		t = l
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b9 != 0 {
		goto ab
	}
	t = l + 1
	goto b
I:
	S = 0
	b5 = m.G1
	b6 = Fn12822(m, l3, ae, b+56, S, b+72, l2, v, b5+6683, S)
	a = m.M
	if b6 < S {
		goto c
	}
	goto D
w:
	if l2 != 2 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto f
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	b0 = m.G1
	b1 = Fn12822(m, l3, ae, b+56, P, b+72, l2, v, b0+6683, P)
	a = m.M
	if b1 < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto x
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ca == 0 {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cb == 0 {
		goto M
	}
	an = l + 4
	if an != 2 {
		l = an
		n = n + 16
		goto aa
	}
	goto f
N:
	cf = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = cf
	goto O
E:
	Fn12840(m, o, b+92, b+88, b+84)
	a = m.M
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[84])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto ag
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	g = cJ
ah:
	a2 = 623
	if g == 0 {
		k = a2
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
ai:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto l
	}
	ac = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		a7 = ac
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
aj:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if A == 0 {
		k = a2
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cN = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[84])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bc == 0 {
		goto ak
	}
	cP = m.G5
	cQ = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, cP)
	a = m.M
	bd = cQ
al:
	if 0 <= bd {
		goto am
	}
	k = 624
g:
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ab
	if F == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		d = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		d = k
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		d = k
		goto a
	}
	bM = I
	bN = k
an:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	d = bN
	goto a
h:
	aZ = 0
	i = aZ
	j = aZ
	ab = Y
	goto E
ao:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		q = aW
		goto B
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	q = aY
	goto B
y:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	if h == Y {
		goto ap
	}
	cG = m.G5
	if h != cG {
		goto aq
	}
ap:
	if h == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
R:
	cl = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	f = cl
	goto S
V:
	cs = m.G5
	ct = m.Env.PyObject_SetAttr(m, c, aI, cs)
	a = m.M
	aK = ct
	goto W
X:
	cu = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[82])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if aM == 0 {
		goto ar
	}
	cw = m.G5
	cx = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, cw)
	a = m.M
	aN = cx
as:
	if 0 <= aN {
		goto at
	}
	d = 625
	goto a
ar:
	cy = m.G5
	cz = m.Env.PyObject_SetAttr(m, c, aL, cy)
	a = m.M
	aN = cz
	goto as
at:
	cA = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[86])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aP == 0 {
		goto au
	}
	cC = m.G5
	cD = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, cC)
	a = m.M
	aQ = cD
av:
	if 0 <= aQ {
		goto ao
	}
	d = 626
	goto a
au:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, aO, cE)
	a = m.M
	aQ = cF
	goto av
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aw:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != 0 {
		goto ax
	}
	aa = 0
G:
	i = aa
	j = Z
	ab = h
	goto E
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		aa = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	aa = s
	goto G
ag:
	cK = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	g = cK
	goto ah
ak:
	cR = m.G5
	cS = m.Env.PyObject_SetAttr(m, c, bb, cR)
	a = m.M
	bd = cS
	goto al
am:
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[82])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bf == 0 {
		goto ay
	}
	cV = m.G5
	cW = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, cV)
	a = m.M
	bg = cW
az:
	if 0 <= bg {
		goto aA
	}
	k = 625
	goto g
ay:
	cX = m.G5
	cY = m.Env.PyObject_SetAttr(m, c, be, cX)
	a = m.M
	bg = cY
	goto az
aA:
	cZ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bi == 0 {
		goto aB
	}
	c1 = m.G5
	c2 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, c1)
	a = m.M
	bj = c2
aC:
	if 0 <= bj {
		goto aD
	}
	k = 626
	goto g
aB:
	c3 = m.G5
	c4 = m.Env.PyObject_SetAttr(m, c, bh, c3)
	a = m.M
	bj = c4
	goto aC
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	if B == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if c5 == p {
		goto H
	}
	c6 = m.Env.PyException_SetTraceback(m, D, p)
	a = m.M
H:
	E = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = D
	if E == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	bv = 621
	if p == 0 {
		d = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		d = bv
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	by = 621
	if bx != 0 {
		d = by
		goto a
	}
	bM = p
	bN = by
	goto an
}
func Fn12938(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ad, bZ, v, ae, N, af, O, ag, P, b0, b1, Q, ah, R int32
	var ai, w, b2, b3, b4, S, b5, b6, aj, T, U, ak, b7, al, am, V int32
	var l, n, b8, b9, ca, cb, an, r, c, x, cc, ao, cd, ap, ce, cf int32
	var e, aq, cg, ch, y, ar, W, as, at, au, av, aw, ci, ax, cj, ay int32
	var ck, cl, f, az, aA, aB, cm, cn, z, aC, X, aD, aE, aF, aG, aH int32
	var co, aI, cp, aJ, cq, cr, cs, ct, aK, cu, aL, cv, aM, cw, cx, cy int32
	var cz, aN, cA, aO, cB, aP, cC, cD, cE, cF, aQ, o, aR, h, Y, cG int32
	var aS, aT, Z, aU, s, aV, aa, aW, aX, aY, aZ, i, j, ab, cH, a0 int32
	var cI, a1, cJ, cK, g, a2, a3, a4, cL, cM, A, a5, ac, a6, a7, a8 int32
	var a9, ba, cN, bb, cO, bc, cP, cQ, cR, cS, bd, cT, be, cU, bf, cV int32
	var cW, cX, cY, bg, cZ, bh, c0, bi, c1, c2, c3, c4, bj, bk, B, bl int32
	var bm, bn, bo, bp, bq, p, C, D, c5, c6, E, br, bs, bt, bu, bv int32
	var bw, bx, by, k, bz, F, bA, bB, bC, bD, bE, bF, G, bG, bH, H int32
	var bI, bJ, I, bK, bL, bM, bN, d, bO, q, bP, bQ, bR, bS, t, J int32
	var c7, c8, c9, K, bT, bU, L, bV, bW, bX, u int32
	var da int64
	_, _, _ = b4, c6, c9
	bY = m.G0
	b = bY - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = da
	if l3 == 0 {
		goto w
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto w
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto x
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6683
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30796
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, w+124823, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bX = m.G1
	Fn12702(m, bX+6574, 837, bX+903)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bT {
		goto d
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bU
	if bU != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 6683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 30796
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+124823, b+32)
	a = m.M
	goto c
L:
	t = l + 2
	goto b
M:
	t = l + 3
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	cc = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[82])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if ap == x {
		goto N
	}
	ce = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	e = ce
O:
	if e == 0 {
		goto y
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	y = m.Env.PyObject_VectorcallMethod(m, ch, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto j
	}
	W = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W != 0 {
		at = W
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto j
	}
	at = as
Q:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if y == 0 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	ci = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ay == 0 {
		goto R
	}
	ck = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	f = ck
S:
	az = 841
	if f == 0 {
		d = az
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aB
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	z = m.Env.PyObject_VectorcallMethod(m, cn, b+56, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto k
	}
	X = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X != 0 {
		aE = X
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD
U:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if z == 0 {
		d = az
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	co = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[84])))
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cp)+76))
	if aJ == 0 {
		goto V
	}
	cq = m.G5
	cr = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, c, aI, cq)
	a = m.M
	aK = cr
W:
	if 0 <= aK {
		goto X
	}
	d = 842
a:
	bO = m.G1
	Fn12702(m, bO+6574, d, bO+903)
	a = m.M
	q = 0
B:
	bP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bP {
		goto C
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	if bQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if r == 0 {
		u = q
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bR {
		u = q
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bS
	if bS != 0 {
		u = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	u = q
	goto e
D:
	aj = (2 - l2) & 3
	if aj == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 72 + l2<<2
	ak = aj
Z:
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if b7 == 0 {
		t = T
		goto b
	}
	al = T + 1
	am = ak + -1
	if am != 0 {
		T = al
		U = U + 4
		ak = am
		goto Z
	}
	V = al
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = V
	n = b + 72 + V<<2
aa:
	b8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if b8 == 0 {
		t = l
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if b9 != 0 {
		goto ab
	}
	t = l + 1
	goto b
I:
	S = 0
	b5 = m.G1
	b6 = Fn12822(m, l3, ae, b+56, S, b+72, l2, v, b5+6683, S)
	a = m.M
	if b6 < S {
		goto c
	}
	goto D
w:
	if l2 != 2 {
		goto K
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto f
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	b0 = m.G1
	b1 = Fn12822(m, l3, ae, b+56, P, b+72, l2, v, b0+6683, P)
	a = m.M
	if b1 < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto D
J:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto x
ab:
	ca = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ca == 0 {
		goto L
	}
	cb = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cb == 0 {
		goto M
	}
	an = l + 4
	if an != 2 {
		l = an
		n = n + 16
		goto aa
	}
	goto f
N:
	cf = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	e = cf
	goto O
E:
	Fn12840(m, o, b+92, b+88, b+84)
	a = m.M
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[84])))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a1 == 0 {
		goto ag
	}
	cJ = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	g = cJ
ah:
	a2 = 841
	if g == 0 {
		k = a2
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a3 + 1
ai:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a4
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	A = m.Env.PyObject_VectorcallMethod(m, cM, b+56, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto l
	}
	ac = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		a7 = ac
		goto aj
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6
aj:
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if A == 0 {
		k = a2
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	cN = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[84])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bc == 0 {
		goto ak
	}
	cP = m.G5
	cQ = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, c, bb, cP)
	a = m.M
	bd = cQ
al:
	if 0 <= bd {
		goto am
	}
	k = 842
g:
	bz = *(*int32)(unsafe.Add(a, uint32(o)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bz)))
	*(*int32)(unsafe.Add(a, uint32(bz))) = ab
	if F == 0 {
		goto m
	}
	bA = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bA {
		goto m
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bB
	if bB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if j == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bC {
		goto n
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		d = k
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		d = k
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		d = k
		goto a
	}
	bM = I
	bN = k
an:
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
	d = bN
	goto a
h:
	aZ = 0
	i = aZ
	j = aZ
	ab = Y
	goto E
ao:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		q = aW
		goto B
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	q = aY
	goto B
y:
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(o)+92))
	h = *(*int32)(unsafe.Add(a, uint32(aR)))
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(aR))) = Y
	if h == Y {
		goto ap
	}
	cG = m.G5
	if h != cG {
		goto aq
	}
ap:
	if h == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto h
R:
	cl = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	f = cl
	goto S
V:
	cs = m.G5
	ct = m.Env.PyObject_SetAttr(m, c, aI, cs)
	a = m.M
	aK = ct
	goto W
X:
	cu = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[82])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if aM == 0 {
		goto ar
	}
	cw = m.G5
	cx = m.T0[aM].(func(*base.Module, int32, int32, int32) int32)(m, c, aL, cw)
	a = m.M
	aN = cx
as:
	if 0 <= aN {
		goto at
	}
	d = 843
	goto a
ar:
	cy = m.G5
	cz = m.Env.PyObject_SetAttr(m, c, aL, cy)
	a = m.M
	aN = cz
	goto as
at:
	cA = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[86])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aP == 0 {
		goto au
	}
	cC = m.G5
	cD = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, cC)
	a = m.M
	aQ = cD
av:
	if 0 <= aQ {
		goto ao
	}
	d = 844
	goto a
au:
	cE = m.G5
	cF = m.Env.PyObject_SetAttr(m, c, aO, cE)
	a = m.M
	aQ = cF
	goto av
aq:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
aw:
	s = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if s != 0 {
		goto ax
	}
	aa = 0
G:
	i = aa
	j = Z
	ab = h
	goto E
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		aa = s
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aV + 1
	aa = s
	goto G
ag:
	cK = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	g = cK
	goto ah
ak:
	cR = m.G5
	cS = m.Env.PyObject_SetAttr(m, c, bb, cR)
	a = m.M
	bd = cS
	goto al
am:
	cT = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[82])))
	cU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bf == 0 {
		goto ay
	}
	cV = m.G5
	cW = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, cV)
	a = m.M
	bg = cW
az:
	if 0 <= bg {
		goto aA
	}
	k = 843
	goto g
ay:
	cX = m.G5
	cY = m.Env.PyObject_SetAttr(m, c, be, cX)
	a = m.M
	bg = cY
	goto az
aA:
	cZ = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[86])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bi == 0 {
		goto aB
	}
	c1 = m.G5
	c2 = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, bh, c1)
	a = m.M
	bj = c2
aC:
	if 0 <= bj {
		goto aD
	}
	k = 844
	goto g
aB:
	c3 = m.G5
	c4 = m.Env.PyObject_SetAttr(m, c, bh, c3)
	a = m.M
	bj = c4
	goto aC
aD:
	bk = *(*int32)(unsafe.Add(a, uint32(o)+92))
	B = *(*int32)(unsafe.Add(a, uint32(bk)))
	*(*int32)(unsafe.Add(a, uint32(bk))) = ab
	if B == 0 {
		goto r
	}
	bl = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if j == 0 {
		goto s
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto s
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if i == 0 {
		goto t
	}
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto t
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	C = *(*int32)(unsafe.Add(a, uint32(b)+92))
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto H
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if c5 == p {
		goto H
	}
	c6 = m.Env.PyException_SetTraceback(m, D, p)
	a = m.M
H:
	E = *(*int32)(unsafe.Add(a, uint32(o)+88))
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = D
	if E == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	if C == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	bv = 839
	if p == 0 {
		d = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bw {
		d = bv
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bx
	by = 839
	if bx != 0 {
		d = by
		goto a
	}
	bM = p
	bN = by
	goto an
}
func Fn13679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, aa, b, u, o, p, v, q, w, ab, x, ac, y, ad, z, ae int32
	var A, r, af, ag, B, ah, ai, aj, f, ak, al, am, g, C, D, h int32
	var E, s, t, F, an, G, ao, H, I, ap, J, aq, ar, d, as, K int32
	var at, i, L, N, O, P, au, j, Q, av, R, aw, ax, c, ay, S int32
	var T, U, az, aA, aB, k, V, W, l, X, Y, Z, e int32
	var aC, aD int64
	_, _, _ = am, ay, aB
	n = 0
	aa = m.G0
	b = aa - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	u = m.G1
	aC = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(u)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	if l3 == n {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 49368
	ay = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto o
	}
	S = c + 6360
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S
	if l2 < 1 {
		goto q
	}
	T = 2
r:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = T
	if l2 < 1 {
		goto s
	}
	U = c + 30796
t:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U
	az = m.G10
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	aB = m.Env.PyErr_Format(m, aA, c+124823, b)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if k == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if l == 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto e
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = Y
	if Y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	Z = m.G1
	Fn13461(m, Z+49304, 680, Z+2597)
	a = m.M
	e = 0
b:
	m.G0 = b + 96
	return e
f:
	as = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < K {
		goto u
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = K + 1
u:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if i == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto k
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	au = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if j == 0 {
		e = au
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	av = m.G5
	if 1073741823 < Q {
		e = av
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = R
	aw = m.G5
	if R != 0 {
		e = aw
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	ax = m.G5
	e = ax
	goto b
h:
	switch l2 + -1 {
	case 0:
		s = n
		goto l
	case 1:
		goto v
	default:
		goto n
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if g == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
i:
	ab = m.G1
	x = 0
	ac = Fn13583(m, l3, l1+l2<<2, b+64, b+80, l2, o, ab+49368, x)
	a = m.M
	if ac < x {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y != 0 {
		r = y
		goto w
	}
	ad = m.G31
	z = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < z {
		goto x
	}
	ae = m.G31
	*(*int32)(unsafe.Add(a, uint32(ae))) = z + 1
x:
	A = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	r = A
w:
	af = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if af != 0 {
		goto y
	}
	ag = m.G30
	B = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < B {
		goto z
	}
	ah = m.G30
	*(*int32)(unsafe.Add(a, uint32(ah))) = B + 1
z:
	ai = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ai
y:
	if l2 != 0 {
		d = r
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aj != 0 {
		d = r
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 49368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 125401
	ak = m.G10
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	am = m.Env.PyErr_Format(m, al, f+124823, b+32)
	a = m.M
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < w {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	goto i
m:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < v {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = v + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	goto j
l:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < F {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = F + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	if s != 0 {
		I = s
		goto D
	}
	an = m.G31
	G = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < G {
		goto E
	}
	ao = m.G31
	*(*int32)(unsafe.Add(a, uint32(ao))) = G + 1
E:
	H = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = H
D:
	ap = m.G30
	J = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < J {
		goto F
	}
	aq = m.G30
	*(*int32)(unsafe.Add(a, uint32(aq))) = J + 1
F:
	ar = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	d = I
	goto f
v:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < E {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = E + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	s = h
	goto l
o:
	S = c + 7330
	goto p
q:
	T = 1
	goto r
s:
	U = c + 125401
	goto t
}
func Fn13872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, ae, bX, af, ag, av, ah, aw, ai, ax, aj, ay, bY, bZ, az int32
	var b0, J, aA, y, b1, ak, b2, al, b3, K, aB, am, an, aC, ao, aD int32
	var ap, aE, b4, L, aF, z, b5, aG, aH, b6, b7, b8, u, b9, aI, ca int32
	var A, v, cb, aJ, cc, cd, c, aK, ce, cf, cg, ch, aL, aM, aN, aO int32
	var aP, ci, cj, aQ, f, aR, aS, aT, aU, ck, cl, aV, N, aW, aq, aX int32
	var aY, aZ, a0, a1, w, cm, a2, cn, a3, co, cp, l, a4, a5, d, a6 int32
	var a7, ar, cq, a8, a9, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB int32
	var O, cC, P, as, ba, g, bb, cD, cE, cF, bc, h, bd, be, i, bf int32
	var Q, e, cG, cH, cI, cJ, cK, cL, cM, cN, cO, bg, cP, cQ, cR, at int32
	var cS, cT, bh, cU, bi, cV, cW, cX, cY, B, bj, bk, bl, bm, bn, bo int32
	var cZ, x, bp, c0, c1, bq, br, bs, j, n, o, p, bt, bu, C, D int32
	var E, bv, bw, q, r, F, bx, by, s, t, R, S, T, bz, U, G int32
	var H, bA, bB, bC, bD, k, V, bE, bF, W, bG, bH, X, bI, bJ, Y int32
	var bK, bL, au, Z, c2, c3, c4, aa, bM, bN, ab, bO, bP, ac, bQ, bR int32
	var ad, bS, bT, bU, I int32
	var bV, c5, c6 int64
	_, _, _ = b5, b8, c4
	bW = m.G0
	b = bW - 128
	m.G0 = b
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	ae = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	c5 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c6
	if l3 == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto g
	}
	if af == 0 {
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
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49627
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30796
	b5 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto P
	}
	aG = z + 6360
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 3 {
		goto R
	}
	aH = 4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, z+124823, b)
	a = m.M
d:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ab == 0 {
		goto h
	}
	bO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bO {
		goto h
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bP
	if bP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac == 0 {
		goto i
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto i
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ad == 0 {
		goto j
	}
	bS = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bS {
		goto j
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bT
	if bT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
j:
	bU = m.G1
	Fn13821(m, bU+49578, 41, bU+2173)
	a = m.M
	I = 0
e:
	m.G0 = b + 128
	return I
g:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aa == 0 {
		goto d
	}
	bM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bM {
		goto d
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bN
	if bN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = au
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 49627
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 7330
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30796
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+124823, b+32)
	a = m.M
	goto g
a:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[93])))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+104))
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cb = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aJ == 0 {
		goto T
	}
	cc = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, v, aI)
	a = m.M
	c = cc
U:
	if c != 0 {
		goto V
	}
	aK = m.G1
	Fn13821(m, aK+49578, 43, aK+2173)
	a = m.M
	k = 0
f:
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if V == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
l:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
m:
	X = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if X == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Y == 0 {
		I = k
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		I = k
		goto e
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = k
	goto e
t:
	switch l2 + -3 {
	case 0:
		am = 0
		goto y
	case 1:
		goto W
	default:
		goto O
	}
u:
	bY = m.G1
	bZ = Fn13864(m, l3, l1+l2<<2, b+64, b+96, l2, af, bY+49627)
	a = m.M
	if bZ < 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		y = az
		goto X
	}
	b0 = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[92])))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	y = J
X:
	if 2 < uint32(l2) {
		u = y
		goto a
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if b1 != 0 {
		goto Z
	}
	au = l2
	goto k
v:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aj
	goto u
w:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = ax + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	goto v
x:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aw + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ah
	goto w
N:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < av {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = av + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	goto x
Z:
	ak = l2 + 1
	if ak == 3 {
		u = y
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b+96+ak<<2)))
	if b2 == 0 {
		au = ak
		goto k
	}
	al = l2 + 2
	if al == 3 {
		u = y
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b+96+al<<2)))
	if b3 == 0 {
		au = al
		goto k
	}
	u = y
	goto a
y:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ap
	if am != 0 {
		u = am
		goto a
	}
	b4 = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	aF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aF + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	u = L
	goto a
W:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aB + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	am = K
	goto y
P:
	aG = z + 7330
	goto Q
R:
	aH = 3
	goto S
T:
	cd = m.Env.PyObject_GetAttr(m, v, aI)
	a = m.M
	c = cd
	goto U
V:
	ce = m.G31
	if c == ce {
		goto z
	}
	cf = m.G30
	if c == cf {
		goto z
	}
	cg = m.G5
	if c != cg {
		goto aj
	}
z:
	ch = m.G31
	aN = base.B2i32(c == ch)
ak:
	if aN != 0 {
		goto al
	}
	w = c
o:
	cm = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[97])))
	cn = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a3 == 0 {
		goto am
	}
	co = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, A, a2)
	a = m.M
	l = co
an:
	if l != 0 {
		goto ao
	}
	s = 0
	t = 51
b:
	R = w
	S = s
	T = t
p:
	bz = m.G1
	Fn13821(m, bz+49578, T, bz+2173)
	a = m.M
	U = R
	G = 0
	H = S
ap:
	bA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bA {
		goto A
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bB
	if bB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if H == 0 {
		k = G
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		k = G
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		k = G
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = G
	goto f
aj:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aL <= aM {
		aN = aM
		goto ak
	}
	R = c
	S = aL
	T = 44
	goto p
al:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aP = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aQ = 0
	f = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483645), aQ)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	if f == 0 {
		R = c
		S = aQ
		T = 45
		goto p
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aU = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aV = 0
	N = m.Env.PyObject_VectorcallMethod(m, cl, b+64, int32(-2147483645), aV)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto q
	}
	aq = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		aY = aq
		goto as
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX
as:
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if N == 0 {
		R = c
		S = aV
		T = 47
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		w = N
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		w = N
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = N
	goto o
am:
	cp = m.Env.PyObject_GetAttr(m, A, a2)
	a = m.M
	l = cp
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	a4 = 51
	a5 = 0
	d = Fn13817(m, l, b+64|4, -2147483648)
	a = m.M
	if d != 0 {
		goto at
	}
	j = l
	n = 0
	o = a5
	p = a4
c:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto C
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	if n == 0 {
		q = o
		r = p
		goto r
	}
	C = n
	D = o
	E = p
D:
	bv = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bv {
		q = D
		r = E
		goto r
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	if bw != 0 {
		q = D
		r = E
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = D
	r = E
r:
	F = 0
	if q == F {
		s = F
		t = r
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		s = F
		t = r
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		s = F
		t = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	s = F
	t = r
	goto b
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G17
	if ar != cq {
		goto au
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a8 <= 1073741823 {
		goto av
	}
	g = d
s:
	bb = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = Fn13873(m, b+116, 3, cF+11, bc<<25>>31+int32(uint32(bc)>>2)&7)
	a = m.M
	if h != 0 {
		goto aw
	}
	j = g
	n = 0
	o = a5
	p = a4
	goto c
F:
	if 1073741823 < as {
		g = P
		goto s
	}
	ba = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		g = P
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = P
	goto s
au:
	cr = m.G36
	if ar != cr {
		goto ax
	}
	cs = m.G36
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
	cu = m.T0[ct].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	O = cu
G:
	if O != 0 {
		goto ay
	}
	C = d
	D = 0
	E = 51
	goto D
av:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	P = d
	as = a9
	goto F
ax:
	cv = m.G35
	if ar == cv {
		cw = m.G35
		cx = *(*int32)(unsafe.Add(a, uint32(cw)+44))
		cy = m.T0[cx].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		O = cy
		goto G
	}
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[100])))
	cB = m.Env.PyObject_Format(m, d, cA)
	a = m.M
	O = cB
	goto G
ay:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	P = O
	as = cC
	goto F
aw:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		C = h
		D = 0
		E = 52
		goto D
	}
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bf + 1
az:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = v
	Q = 54
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		j = i
		n = h
		o = 0
		p = Q
		goto c
	}
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[101])))
	cI = m.Env.PyDict_SetItem(m, e, cH, ca)
	a = m.M
	if cI < 0 {
		j = i
		n = h
		o = e
		p = Q
		goto c
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[102])))
	cL = m.Env.PyDict_SetItem(m, e, cK, u)
	a = m.M
	if cL < 0 {
		j = i
		n = h
		o = e
		p = Q
		goto c
	}
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[93])))
	cO = m.Env.PyDict_SetItem(m, e, cN, w)
	a = m.M
	if cO < 0 {
		j = i
		n = h
		o = e
		p = Q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bg = b + 64 | 4
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[103])))
	cR = m.G8
	at = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cQ != at {
		goto aA
	}
	bh = 24
aB:
	cU = m.G8
	bi = *(*int32)(unsafe.Add(a, uint32(cU+bh)))
	if bi == 0 {
		goto I
	}
	cV = m.G8
	cW = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, cV, bg, -2147483645, 0)
	a = m.M
	B = cW
aC:
	bj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bj {
		goto J
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
K:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto L
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	if B != 0 {
		goto aD
	}
	s = 0
	t = 50
	goto b
I:
	cX = m.G8
	cY = m.Env.PyObject_VectorcallDict(m, cX, bg, int32(-2147483645), int32(0))
	a = m.M
	B = cY
	goto aC
aA:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(at)+85)))
	if cS&8 == 0 {
		goto I
	}
	cT = *(*int32)(unsafe.Add(a, uint32(at)+28))
	bh = cT
	goto aB
aD:
	cZ = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[104])))
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	bq = m.Env.PyObject_VectorcallMethod(m, c1, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < br {
		goto M
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bs
	if bs != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
M:
	if bq != 0 {
		U = w
		G = bq
		H = B
		goto ap
	}
	s = B
	t = 59
	goto b
}
func Fn13968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ce, b, aq, cf, ar, Y, Z, as, cg, ch, o, ci, K, at, L, au int32
	var N, av, aa, aw, cj, ab, ax, ay, ac, x, O, az, p, ck, aA, aB int32
	var cl, cm, cn, aC, aD, P, aE, aF, aG, y, Q, ad, aH, aI, co, ae int32
	var cp, z, aJ, aK, cq, cr, cs, aL, h, ct, cu, af, ag, aM, aN, aO int32
	var aP, q, A, aQ, aR, f, aS, aT, aU, aV, aW, cv, cw, aX, cx, R int32
	var aY, aZ, ah, cy, cz, cA, cB, a0, a1, a2, a3, cC, cD, cE, S, a4 int32
	var d, cF, a5, l, cG, cH, a6, a7, c, a8, cI, ai, cJ, B, a9, ba int32
	var bb, cK, bc, cL, cM, cN, bd, cO, cP, cQ, be, g, cR, bf, cS, bg int32
	var cT, cU, i, T, bh, cV, cW, aj, ak, bi, bj, bk, bl, C, r, bm int32
	var bn, cX, cY, n, bo, bp, bq, br, U, bs, cZ, al, c0, D, bt, bu int32
	var c1, c2, c3, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, j, c4 int32
	var c5, am, an, bG, bH, bI, bJ, E, bK, s, bL, e, bM, bN, bO, bP int32
	var bQ, c6, c7, V, bR, bS, bT, bU, bV, bW, ao, ap, bX, t, u, v int32
	var w, bY, bZ, b0, b1, F, G, H, I, b2, b3, b4, b5, b6, b7, b8 int32
	var b9, k, W, ca, cb, X, cc, cd, J int32
	var c8 int64
	_, _, _, _ = cn, cB, cE, cN
	ce = m.G0
	b = ce - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cf
	c8 = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c8
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y <= -1 {
		goto c
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 72420
	ck = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	if -1 < l2 {
		goto S
	}
	aA = p + 7330
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if -1 < l2 {
		goto U
	}
	aB = p + 30796
V:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aB
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, p+124823, b)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	aG = m.G1
	Fn13916(m, aG+72388, 65, aG+1791)
	a = m.M
	J = 0
e:
	m.G0 = b + 96
	return J
t:
	aI = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[109])))
	ae = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[110])))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, co, ae, cp)
	a = m.M
	if z == 0 {
		goto W
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		h = z
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ + 1
	h = z
u:
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cu = m.G43
	if ct == cu {
		goto X
	}
	q = 0
	A = h
	aQ = b + 84
	aR = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	f = Fn13911(m, A, aQ, aR)
	a = m.M
	if q == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto v
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if f == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cv = m.G21
	if aW == cv {
		goto Z
	}
	cw = m.G20
	if aW != cw {
		goto aa
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aX != 1 {
		ah = aX
		goto w
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	R = *(*int32)(unsafe.Add(a, uint32(cx)))
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		c = R
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
	c = R
a:
	a8 = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[109])))
	ai = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[111])))
	cJ = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cI, ai, cJ)
	a = m.M
	if B == 0 {
		goto ab
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		g = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a9 + 1
	g = B
x:
	cR = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[112])))
	cS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bg == 0 {
		goto ac
	}
	cT = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	i = cT
ad:
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto ae
	}
	if 1073741823 < T {
		goto y
	}
	bh = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	cV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cW = m.G43
	if cV == cW {
		goto af
	}
	C = i
	r = 0
	bm = b + 80 | 4
	bn = -2147483645
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cY
	n = Fn13911(m, C, bm, bn)
	a = m.M
	if r == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	bq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
z:
	U = 0
	if n == U {
		bW = U
		goto A
	}
	bs = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[109])))
	al = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[114])))
	c0 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cZ, al, c0)
	a = m.M
	if D == 0 {
		goto ah
	}
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		j = D
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bt + 1
	j = D
B:
	c4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c5 = m.G43
	if c4 == c5 {
		goto ai
	}
	E = j
	bK = b + 84
	s = 0
	bL = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	e = Fn13911(m, E, bK, bL)
	a = m.M
	if s == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bO {
		goto C
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bP
	if bP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if e != 0 {
		goto ak
	}
	t = 77
	u = 0
	v = n
	w = c
d:
	bY = m.G1
	Fn13916(m, bY+72388, t, bY+1791)
	a = m.M
	bZ = u
	b0 = v
	b1 = w
al:
	F = 0
	G = bZ
	H = b0
	I = b1
am:
	b2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b2 {
		goto D
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b3
	if b3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if I == 0 {
		goto m
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b4 {
		goto m
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b5
	if b5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if H == 0 {
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b6 {
		goto n
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b7
	if b7 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if G == 0 {
		k = F
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b8 {
		k = F
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b9
	if b9 != 0 {
		k = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	k = F
f:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto o
	}
	ca = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ca {
		goto o
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cb
	if cb != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		J = k
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cc {
		J = k
		goto e
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cd
	if cd != 0 {
		J = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	J = k
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	ad = y
	aH = Q
	goto t
an:
	if o == 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto c
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
r:
	switch l2 {
	case 0:
		goto ao
	case 1:
		goto ap
	default:
		goto R
	}
s:
	cg = m.G1
	ch = Fn13962(m, l3, l1+l2<<2, b+80, b+72, l2, Y, cg+72420)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ch < 0 {
		goto an
	}
	if o != 0 {
		L = o
		goto aq
	}
	ci = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[108])))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = K
aq:
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au != 0 {
		ad = au
		aH = L
		goto t
	}
	N = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	av = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < av {
		y = N
		Q = L
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = av + 1
	y = N
	Q = L
	goto g
Q:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	goto s
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	O = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	az = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < az {
		y = O
		Q = x
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	y = O
	Q = x
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	x = ac
	goto p
ao:
	cj = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[108])))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		x = ab
		goto p
	}
	ay = ax
	ac = ab
	goto E
ap:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if aw < 1073741824 {
		ay = aw
		ac = aa
		goto E
	}
	x = aa
	goto p
S:
	aA = p + 6360
	goto T
U:
	aB = p + 125401
	goto V
q:
	bX = 0
	t = ao
	u = ap
	v = bX
	w = bX
	goto d
A:
	t = 76
	u = bW
	v = 0
	w = c
	goto d
F:
	bW = 0
	goto A
j:
	bF = m.G1
	Fn13916(m, bF+72388, 74, bF+1791)
	a = m.M
	k = 0
	goto f
W:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto at
	}
	cq = m.G11
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aK, cr)
	a = m.M
	if cs == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aL = Fn13918(m, ae)
	a = m.M
	if aL == 0 {
		goto j
	}
	h = aL
	goto u
X:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aM + 1
au:
	aN = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aN {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aN + 1
av:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto G
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	q = ag
	A = af
	aQ = b + 80
	aR = 2
	goto Y
H:
	bE = 0
	bZ = bE
	b0 = bE
	b1 = bD
	goto al
ae:
	if 1073741823 < T {
		goto I
	}
	bB = T + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	if bB != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
I:
	bC = m.G1
	Fn13916(m, bC+72388, 76, bC+1791)
	a = m.M
	bD = c
	goto H
b:
	bA = m.G1
	Fn13916(m, bA+72388, 75, bA+1791)
	a = m.M
	bD = 0
	goto H
aw:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bz
	if bz != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto b
ab:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto ax
	}
	cO = m.G11
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_GivenExceptionMatches(m, bd, cP)
	a = m.M
	if cQ == 0 {
		goto F
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ax:
	be = Fn13918(m, ai)
	a = m.M
	if be == 0 {
		goto F
	}
	g = be
	goto x
ay:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto K
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	cK = Fn13970(m)
	a = m.M
	if cK != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bc = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bc + 30796
	cL = m.G25
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, bc+60307, b+64)
	a = m.M
	goto b
aa:
	d = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if d == 0 {
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cF)+112))
	l = m.T0[a5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l == 0 {
		goto ay
	}
	cG = m.T0[a5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	cH = Fn13969(m, cG, 1)
	a = m.M
	if cH < 0 {
		goto aw
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		c = l
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		c = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = l
	goto a
az:
	S = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a4 {
		c = S
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a4 + 1
	c = S
	goto a
w:
	if ah < 2 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
	cy = m.G1
	cz = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, cy+124907, b+32)
	a = m.M
	ao = 75
	ap = 0
	goto q
Z:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aZ == 1 {
		goto az
	}
	ah = aZ
	goto w
aA:
	a0 = 0
	a1 = 75
	if ah < a0 {
		ao = a1
		ap = a0
		goto q
	}
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = a2
	a3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a3 + 30796
	cC = m.G25
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, a3+60307, b+48)
	a = m.M
	ao = a1
	ap = a2
	goto q
ac:
	cU = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	i = cU
	goto ad
af:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bi {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bi + 1
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bj {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bj + 1
aC:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto L
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	C = aj
	r = ak
	bm = b + 80
	bn = 4
	goto ag
ah:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto M
	}
	c1 = m.G11
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bu, c2)
	a = m.M
	if c3 != 0 {
		goto aD
	}
	t = 77
	u = U
	v = n
	w = c
	goto d
M:
	bv = Fn13918(m, al)
	a = m.M
	if bv != 0 {
		j = bv
		goto B
	}
	t = 77
	u = U
	v = n
	w = c
	goto d
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
ai:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bG = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bG {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bG + 1
aE:
	bH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bH {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bH + 1
aF:
	bI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bI {
		goto N
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bJ
	if bJ != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	E = am
	bK = b + 80
	s = an
	bL = 2
	goto aj
ak:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	V = m.Env.PyObject_VectorcallMethod(m, c7, b+80, int32(-2147483645), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		goto O
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if V == 0 {
		t = 78
		u = e
		v = n
		w = c
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto P
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
P:
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bV + 1
aH:
	F = e
	G = e
	H = n
	I = c
	goto am
}
func Fn13987(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cm, b, aH, aI, aJ, cn, co, cp, aK, aL, cq, cr, T, aM, cs, K int32
	var aN, ct, cu, cv, ag, aO, aP, w, aQ, c, L, ah, U, cw, cx, cy int32
	var aR, ai, aS, aT, V, aj, aU, cz, cA, aV, ak, cB, al, W, aW, d int32
	var N, cC, am, x, cD, aX, an, aY, ao, aZ, cE, y, z, A, a0, cF int32
	var ap, cG, O, a1, a2, cH, cI, cJ, a3, a4, cK, X, cL, cM, cN, a5 int32
	var F, cO, cP, G, aq, a6, a7, a8, ar, cQ, cR, H, a9, ba, bb, bc int32
	var bd, be, Y, Z, bf, e, bg, bh, bi, bj, cS, cT, cU, cV, B, bk int32
	var bl, as, bm, bn, bo, bp, bq, br, bs, P, cW, cX, cY, bt, C, cZ int32
	var c0, c1, bu, bv, c2, c3, f, bw, bx, by, at, au, bz, bA, c4, c5 int32
	var bB, g, bC, av, bD, bE, bF, aw, c6, bG, c7, bH, c8, c9, bI, ax int32
	var bJ, da, db, I, bK, dc, bL, bM, bN, ay, dd, de, t, df, bO, dg int32
	var bP, dh, di, h, bQ, bR, dj, dk, az, aA, bS, bT, bU, bV, Q, bW int32
	var bX, aB, aa, bY, bZ, b0, b1, dl, aC, dm, dn, i, b2, b3, aD, aE int32
	var j, k, l, n, ab, b4, b5, o, p, q, r, s, ac, b6, b7, b8 int32
	var b9, D, J, R, u, ad, ca, cb, cc, cd, ce, do, ae, aF, aG, af int32
	var cf, v, E, cg, ch, ci, cj, ck, cl, S int32
	_, _ = cv, cy
	cm = m.G0
	b = cm - 64
	m.G0 = b
	if l3 == 0 {
		goto s
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aH < 0 {
		goto a
	}
	if aH == 0 {
		goto s
	}
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+87)))
	if cn&4 == aI {
		goto N
	}
	co = *(*int32)(unsafe.Add(a, uint32(aJ)+52))
	cp = *(*int32)(unsafe.Add(a, uint32(co)+12))
	aK = m.T0[cp].(func(*base.Module, int32, int32) int32)(m, l3, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aK
	K = aK
i:
	if K == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 95816
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aN+125357, b+32)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	aO = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = aP
	if aP != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
a:
	aR = m.G1
	Fn13916(m, aR+95671, 100, aR+1791)
	a = m.M
	S = 0
e:
	m.G0 = b + 64
	return S
j:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+87)))
	if cz&1 == 0 {
		goto O
	}
	cA = m.G36
	if aU != cA {
		goto P
	}
	if 1073741823 < V {
		d = c
		goto k
	}
	aV = V + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	al = aV
	W = c
Q:
	if 1073741823 < al {
		d = W
		goto k
	}
	aW = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		d = W
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = W
k:
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cC = *(*int32)(unsafe.Add(a, uint32(N)+92))
	am = cC
R:
	x = *(*int32)(unsafe.Add(a, uint32(am)))
	if x == 0 {
		goto S
	}
	cD = m.G5
	if x != cD {
		goto T
	}
S:
	aX = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if aX != 0 {
		am = aX
		goto R
	}
	an = 0
	y = an
	z = an
	A = an
U:
	a0 = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[109])))
	ap = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[116])))
	cG = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cF, ap, cG)
	a = m.M
	if O == 0 {
		goto V
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		e = O
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
	e = O
t:
	bg = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+52))
	bi = *(*int32)(unsafe.Add(a, uint32(bg)+56))
	if bi == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bj == 0 {
		goto u
	}
	cS = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, e, d)
	a = m.M
	B = cS
v:
	if B == 0 {
		bs = e
		goto w
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto x
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	if z == as {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if A == 0 {
		i = B
		goto f
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		i = B
		goto f
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		i = B
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = B
f:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if b2 <= 1073741823 {
		goto W
	}
	v = i
	E = d
g:
	cg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cg {
		goto y
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ch
	if ch != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
y:
	ci = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ci {
		goto z
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = cj
	if cj != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if c == 0 {
		S = v
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		S = v
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		S = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	S = v
	goto e
X:
	*(*int32)(unsafe.Add(a, uint32(c))) = L + 1
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	aS = b + 44
	if L != 1073741823 {
		goto Y
	}
	V = 1073741824
	aj = aS
	goto j
s:
	if l2 != 2 {
		goto Z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ + 1
aa:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if L < 1073741824 {
		goto X
	}
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	V = L
	aj = b + 44
	goto j
N:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	cq = m.Env.PyArg_ValidateKeywordArguments(m, l3)
	a = m.M
	if cq == aL {
		goto a
	}
	cr = m.Env.PyDict_Next(m, l3, b+60, b+40, int32(0))
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if cr != 1 {
		K = T
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aM {
		K = T
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aM + 1
	cs = *(*int32)(unsafe.Add(a, uint32(b)+40))
	K = cs
	goto i
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 95816
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 3254
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 30796
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, U+124823, b)
	a = m.M
	goto a
Y:
	aT = L + 2
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	V = aT
	aj = aS
	goto j
A:
	if 1073741823 < aF {
		v = ae
		E = af
		goto g
	}
	cf = aF + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = cf
	if cf != 0 {
		v = ae
		E = af
		goto g
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	v = ae
	E = af
	goto g
d:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ad == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ce = m.G1
	Fn13916(m, ce+95671, R, ce+1791)
	a = m.M
	if D != 0 {
		goto ab
	}
	v = 0
	E = J
	goto g
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac == 0 {
		goto p
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b6 {
		goto p
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b7
	if b7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	if p == 0 {
		D = o
		J = q
		R = r
		u = s
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		D = o
		J = q
		R = r
		u = s
		goto d
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		D = o
		J = q
		R = r
		u = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	D = o
	J = q
	R = r
	u = s
	goto d
c:
	Fn13993(m, N, z, y, A)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ab == 0 {
		o = j
		p = k
		q = d
		r = l
		s = n
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b4 {
		o = j
		p = k
		q = d
		r = l
		s = n
		goto b
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b5
	if b5 != 0 {
		o = j
		p = k
		q = d
		r = l
		s = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	o = j
	p = k
	q = d
	r = l
	s = n
	goto b
q:
	j = g
	k = 0
	l = aD
	n = aE
	goto c
w:
	Fn13893(m, bs)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	cW = m.G54
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn13991(m, N, cX)
	a = m.M
	if cY != 0 {
		goto ac
	}
	at = 107
	au = P
B:
	bz = 0
	j = bz
	k = bz
	l = at
	n = au
	goto c
C:
	bs = 0
	goto w
h:
	bf = 0
	o = Y
	p = bf
	q = c
	r = Z
	s = bf
	goto b
O:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	cK = m.G1
	X = m.Env.PyObject_Repr(m, c)
	a = m.M
	if X != 0 {
		goto ad
	}
	D = a4
	J = c
	R = 105
	u = 0
	goto d
P:
	ak = m.Env.PyNumber_Long(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	if ak == 0 {
		Y = 0
		Z = 103
		goto h
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)))
	al = cB
	W = ak
	goto Q
T:
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aZ {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aZ + 1
af:
	cE = m.Env.PyException_GetTraceback(m, x)
	a = m.M
	y = x
	z = ao
	A = cE
	goto U
V:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto ag
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, a2, cI)
	a = m.M
	if cJ == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	a3 = Fn13918(m, ap)
	a = m.M
	if a3 != 0 {
		e = a3
		goto t
	}
	goto C
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[117])))
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cN = m.G17
	if cM == cN {
		F = X
		goto D
	}
	a5 = Fn13988(m, X, cL)
	a = m.M
	if a5 != 0 {
		F = a5
		goto D
	}
	Y = 0
	Z = 105
	goto h
D:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[118])))
	G = m.Env.PyUnicode_Concat(m, cP, F)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	aq = 105
	if G == 0 {
		a6 = 0
		o = a6
		p = F
		q = c
		r = aq
		s = a6
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	H = Fn13911(m, cR, b+44, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bb
	if H == bb {
		Y = ar
		Z = aq
		goto h
	}
	bc = 0
	Fn13978(m, H, bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	Y = bc
	Z = aq
	goto h
u:
	if bh == 0 {
		goto ah
	}
	cT = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if cT != 0 {
		cU = Fn13989(m, e, d)
		a = m.M
		B = cU
		goto v
	}
ah:
	cV = Fn13990(m, e, d)
	a = m.M
	B = cV
	goto v
ai:
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bA + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	bB = 0
	g = m.Env.PyObject_VectorcallMethod(m, c5, b+40, int32(-2147483646), bB)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto r
	}
	av = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		bE = av
		goto ak
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto r
	}
	bE = bD
ak:
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bF
	if bF != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aw = 0
	if g == aw {
		j = aw
		k = aw
		l = by
		n = bB
		goto c
	}
	c6 = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[120])))
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(c7)+76))
	if bH == 0 {
		goto al
	}
	c8 = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, g, bG, d)
	a = m.M
	bI = c8
am:
	ax = 0
	if ax <= bI {
		goto an
	}
	aD = 110
	aE = ax
	goto q
ac:
	bt = m.G1
	Fn13916(m, bt+95671, 107, bt+1791)
	a = m.M
	Fn13992(m, N, b+52, b+60, b+56)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		cZ = m.G1
		c0 = m.G6
		c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
		m.Env.PyErr_SetString(m, c1, cZ+55529)
		a = m.M
		at = 109
		au = P
		goto B
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bv
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	f = Fn13911(m, c3, b+44, -2147483646)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	by = 109
	if f != 0 {
		goto ai
	}
	at = by
	au = bv
	goto B
al:
	c9 = m.Env.PyObject_SetAttr(m, g, bG, d)
	a = m.M
	bI = c9
	goto am
an:
	bJ = 111
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[116])))
	I = Fn13904(m, db)
	a = m.M
	if I == 0 {
		aD = bJ
		aE = ax
		goto q
	}
	bK = 0
	dc = m.Env.PyObject_SetItem(m, I, d, g)
	a = m.M
	if !(bK <= dc) {
		j = g
		k = I
		l = bJ
		n = bK
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bL {
		goto I
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bM
	if bM != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
I:
	bN = 0
	ay = 112
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[111])))
	t = Fn13904(m, de)
	a = m.M
	if t == 0 {
		j = g
		k = bN
		l = ay
		n = 0
		goto c
	}
	df = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[122])))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bP == 0 {
		goto ap
	}
	dh = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, t, bO)
	a = m.M
	h = dh
aq:
	if h != 0 {
		goto ar
	}
	j = g
	k = bN
	l = ay
	n = t
	goto c
ap:
	di = m.Env.PyObject_GetAttr(m, t, bO)
	a = m.M
	h = di
	goto aq
ar:
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto J
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
J:
	dj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dk = m.G43
	if dj == dk {
		goto as
	}
	Q = h
	bW = -2147483647
	bX = aj
	aB = 0
at:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aB
	aa = Fn13911(m, Q, bX, bW)
	a = m.M
	Fn13893(m, aB)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto K
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
K:
	if aa != 0 {
		goto au
	}
	aD = ay
	aE = 0
	goto q
as:
	az = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bS + 1
av:
	bT = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bT + 1
aw:
	bU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bU {
		goto L
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bV
	if bV != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	Q = az
	bW = 2
	bX = b + 40
	aB = aA
	goto at
au:
	b0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b0 {
		goto M
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1
	if b1 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
M:
	dl = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn13893(m, dl)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn13893(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn13893(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn13993(m, N, z, y, A)
	a = m.M
	i = g
	goto f
W:
	b3 = b2 + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = b3
	ae = i
	aF = b3
	aG = i
	af = d
	goto A
ab:
	do = *(*int32)(unsafe.Add(a, uint32(D)))
	ae = 0
	aF = do
	aG = D
	af = J
	goto A
}
