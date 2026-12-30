//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p88"
	"unsafe"
)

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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 77213
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 5792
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
	cA = m.Env.PyErr_Format(m, cz, z+98279, b)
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
	Fn393(m, cn+77194, 934, cn+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 77213
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 24710
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+98279, b+80)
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
	d = Fn404(m, C, aS, aT)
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
	cq = Fn529(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+77213, ae)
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
	aG = z + 6863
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
	Fn393(m, b0+77194, n, b0+1936)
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
	aN = Fn415(m, aj)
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
	c7 = Fn558(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 24710
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+49421, b+64)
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
	cO = m.Env.PyErr_Format(m, cN, cL+98363, b+32)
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
	a7 = 24710
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+49421, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 98896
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
	cU = Fn561(m, cT)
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
	R = Fn618(m, s, c6)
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
	bK = 98896
	goto aB
}
func Fn620(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 81964
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 5792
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
	cA = m.Env.PyErr_Format(m, cz, z+98279, b)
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
	Fn393(m, cn+81945, 952, cn+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 81964
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 24710
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+98279, b+80)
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
	d = Fn404(m, C, aS, aT)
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
	cq = Fn529(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+81964, ae)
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
	aG = z + 6863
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
	Fn393(m, b0+81945, n, b0+1936)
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
	aN = Fn415(m, aj)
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
	c7 = Fn558(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 24710
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+49421, b+64)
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
	cO = m.Env.PyErr_Format(m, cN, cL+98363, b+32)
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
	a7 = 24710
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+49421, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 98896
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
	cU = Fn561(m, cT)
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
	R = Fn621(m, s, c6)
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
	bK = 98896
	goto aB
}
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 90011
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	cx = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aG = z + 5792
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
	cA = m.Env.PyErr_Format(m, cz, z+98279, b)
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
	Fn393(m, cn+89958, 961, cn+1936)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V + 90011
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = V + 24710
	db = m.G10
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_Format(m, dc, V+98279, b+80)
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
	d = Fn404(m, C, aS, aT)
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
	cq = Fn529(m, l3, l1+l2<<2, b+112, ae, b+128, l2, aa, cp+90011, ae)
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
	aG = z + 6863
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
	Fn393(m, b0+89958, n, b0+1936)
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
	aN = Fn415(m, aj)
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
	c7 = Fn558(m)
	a = m.M
	if c7 != 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bJ = m.G1
	if k != 0 {
		goto aA
	}
	bK = 24710
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ + bK
	c8 = m.G25
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = m.Env.PyErr_Format(m, c9, bJ+49421, b+64)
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
	cO = m.Env.PyErr_Format(m, cN, cL+98363, b+32)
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
	a7 = 24710
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cP = m.G25
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_Format(m, cQ, a6+49421, b+48)
	a = m.M
	t = d
	u = f
	v = a5
	w = g
	x = an
	goto f
aJ:
	a7 = 98896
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
	cU = Fn561(m, cT)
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
	R = Fn594(m, s, c6)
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
	bK = 98896
	goto aB
}
func Fn1329(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b6, c, h, b7, b8, aj, b9, ca, cb, cc, ak, L, cd, al, ce, cf int32
	var i, am, an, cg, ao, ch, N, ci, w, ap, aq, cj, ck, cl, ar, cm int32
	var as, O, cn, at, co, cp, j, au, av, cq, aw, cr, P, cs, x, ax int32
	var ay, ct, cu, cv, az, cw, aA, Q, cx, aB, cy, cz, k, aC, aD, cA int32
	var aE, cB, R, cC, y, aF, aG, cD, cE, cF, aH, cG, aI, S, cH, aJ int32
	var cI, cJ, l, aK, aL, cK, aM, cL, T, cM, z, aN, aO, cN, cO, cP int32
	var aP, aQ, aR, aS, f, cQ, aT, U, cR, aU, cS, cT, n, cU, cV, V int32
	var W, aV, aW, aX, aY, A, aZ, o, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var E, a8, a9, d, cW, ba, X, cX, bb, cY, cZ, p, c0, c1, Y, Z int32
	var bc, bd, be, bf, B, bg, q, bh, bi, bj, bk, bl, bm, bn, bo, F int32
	var bp, bq, aa, br, bs, e, c2, bt, ab, c3, bu, c4, c5, r, c6, c7 int32
	var ac, ad, bv, bw, bx, by, C, bz, s, bA, bB, bC, bD, bE, bF, bG int32
	var bH, G, bI, bJ, ae, bK, bL, g, c8, bM, af, c9, bN, da, db, t int32
	var H, I, bO, bP, dc, dd, ag, ah, bQ, bR, bS, bT, D, bU, u, bV int32
	var bW, bX, bY, bZ, b0, b1, b2, J, b3, b4, b, ai, de, b5, K, v int32
	b6 = m.G0
	c = b6 - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch b7 {
	case 0:
		goto O
	case 1:
		goto P
	case 2:
		goto Q
	case 3:
		goto R
	case 4:
		goto S
	default:
		v = 0
	}
b:
	m.G0 = c + 16
	return v
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1241(m, l0)
	a = m.M
	v = K
	goto b
a:
	ai = 0
	de = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if de == ai {
		K = ai
		goto c
	}
	b5 = m.G1
	Fn1331(m)
	a = m.M
	Fn1224(m, b5+87610, b, b5+2295)
	a = m.M
	K = ai
	goto c
T:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dd = m.G43
	if dc == dd {
		goto U
	}
	D = g
	bU = c + 12
	u = 0
	bV = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	bW = Fn1212(m, D, bU, bV)
	a = m.M
	if u == 0 {
		goto d
	}
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
d:
	bZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	if bW != 0 {
		goto W
	}
	b = 204
	goto a
r:
	bO = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bO {
		b = I
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bP
	if bP != 0 {
		b = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	b = I
	goto a
e:
	c8 = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bN == 0 {
		goto X
	}
	da = m.T0[bN].(func(*base.Module, int32, int32) int32)(m, af, bM)
	a = m.M
	t = da
Y:
	if t != 0 {
		goto T
	}
	H = g
	I = 204
	goto r
f:
	c2 = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	c3 = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bu == 0 {
		goto Z
	}
	c4 = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, ab, bt)
	a = m.M
	r = c4
aa:
	if r == 0 {
		goto ab
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c7 = m.G43
	if c6 == c7 {
		goto ac
	}
	C = e
	bz = c + 12
	s = 0
	bA = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	bB = Fn1212(m, C, bz, bA)
	a = m.M
	if s == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto s
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	bG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bG {
		goto t
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bH
	if bH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	if bB != 0 {
		goto ae
	}
	b = 206
	goto a
h:
	cW = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[10])))
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bb == 0 {
		goto af
	}
	cY = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, X, ba)
	a = m.M
	p = cY
ag:
	if p == 0 {
		goto ah
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = m.G43
	if c0 == c1 {
		goto ai
	}
	B = d
	bg = c + 12
	q = 0
	bh = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	bi = Fn1212(m, B, bg, bh)
	a = m.M
	if q == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto u
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	bn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bn {
		goto v
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bo
	if bo != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	if bi != 0 {
		goto ak
	}
	b = 208
	goto a
j:
	cQ = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[11])))
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cR = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if aU == 0 {
		goto al
	}
	cS = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, U, aT)
	a = m.M
	n = cS
am:
	if n != 0 {
		goto an
	}
	H = f
	I = 210
	goto r
w:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		K = aQ
		goto c
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	K = aS
	goto c
S:
	if l2 != 0 {
		goto w
	}
	b = 210
	goto a
x:
	cG = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[11])))
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if aJ == 0 {
		goto ao
	}
	cI = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, S, aI)
	a = m.M
	l = cI
ap:
	if l != 0 {
		goto aq
	}
	b = 209
	goto a
R:
	if l2 != 0 {
		goto x
	}
	b = 208
	goto a
y:
	cw = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[10])))
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cx = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cx)+72))
	if aB == 0 {
		goto ar
	}
	cy = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, Q, aA)
	a = m.M
	k = cy
as:
	if k != 0 {
		goto at
	}
	b = 207
	goto a
Q:
	if l2 != 0 {
		goto y
	}
	b = 206
	goto a
z:
	cm = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[9])))
	O = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(O)+4))
	at = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if at == 0 {
		goto au
	}
	co = m.T0[at].(func(*base.Module, int32, int32) int32)(m, O, as)
	a = m.M
	j = co
av:
	if j != 0 {
		goto aw
	}
	b = 205
	goto a
P:
	if l2 != 0 {
		goto z
	}
	b = 204
	goto a
O:
	b8 = m.G5
	if l2 == b8 {
		goto ax
	}
	aj = 201
	if l2 == 0 {
		b = aj
		goto a
	}
	b9 = m.G1
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	m.Env.PyErr_SetString(m, cb, b9+30419)
	a = m.M
	b = aj
	goto a
ax:
	cc = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[8])))
	L = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cd = *(*int32)(unsafe.Add(a, uint32(L)+4))
	al = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if al == 0 {
		goto ay
	}
	ce = m.T0[al].(func(*base.Module, int32, int32) int32)(m, L, ak)
	a = m.M
	i = ce
az:
	if i != 0 {
		goto aA
	}
	b = 203
	goto a
ay:
	cf = m.Env.PyObject_GetAttr(m, L, ak)
	a = m.M
	i = cf
	goto az
aA:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto A
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cg = m.G5
	if i == cg {
		goto z
	}
	ao = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[12])))
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[14])))
	ci = *(*int32)(unsafe.Add(a, uint32(N)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, ch, N, ci)
	a = m.M
	if w == 0 {
		goto aB
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		g = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ap + 1
	g = w
	goto e
aB:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto B
	}
	cj = m.G11
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aq, ck)
	a = m.M
	if cl != 0 {
		goto aC
	}
	b = 204
	goto a
B:
	ar = Fn1229(m, N)
	a = m.M
	if ar != 0 {
		g = ar
		goto e
	}
	b = 204
	goto a
aC:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
au:
	cp = m.Env.PyObject_GetAttr(m, O, as)
	a = m.M
	j = cp
	goto av
aw:
	au = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cq = m.G5
	if j == cq {
		goto y
	}
	aw = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[12])))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[15])))
	cs = *(*int32)(unsafe.Add(a, uint32(P)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cr, P, cs)
	a = m.M
	if x == 0 {
		goto aD
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		e = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	e = x
	goto f
aD:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto D
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ay, cu)
	a = m.M
	if cv != 0 {
		goto aE
	}
	b = 206
	goto a
D:
	az = Fn1229(m, P)
	a = m.M
	if az != 0 {
		e = az
		goto f
	}
	b = 206
	goto a
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ar:
	cz = m.Env.PyObject_GetAttr(m, Q, aA)
	a = m.M
	k = cz
	goto as
at:
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto E
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cA = m.G5
	if k == cA {
		goto x
	}
	aE = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[12])))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[16])))
	cC = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cB, R, cC)
	a = m.M
	if y == 0 {
		goto aF
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aF {
		d = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aF + 1
	d = y
	goto h
aF:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto F
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aG, cE)
	a = m.M
	if cF != 0 {
		goto aG
	}
	b = 208
	goto a
F:
	aH = Fn1229(m, R)
	a = m.M
	if aH != 0 {
		d = aH
		goto h
	}
	b = 208
	goto a
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ao:
	cJ = m.Env.PyObject_GetAttr(m, S, aI)
	a = m.M
	l = cJ
	goto ap
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto G
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
G:
	cK = m.G5
	if l == cK {
		goto w
	}
	aM = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[12])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[13])))
	cM = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cL, T, cM)
	a = m.M
	if z == 0 {
		goto aH
	}
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		f = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aN + 1
	f = z
	goto j
aH:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto H
	}
	cN = m.G11
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aO, cO)
	a = m.M
	if cP != 0 {
		goto aI
	}
	b = 210
	goto a
H:
	aP = Fn1229(m, T)
	a = m.M
	if aP != 0 {
		f = aP
		goto j
	}
	b = 210
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
al:
	cT = m.Env.PyObject_GetAttr(m, U, aT)
	a = m.M
	n = cT
	goto am
an:
	cU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cV = m.G43
	if cU == cV {
		goto aJ
	}
	A = f
	aZ = c + 12
	o = 0
	a0 = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	a1 = Fn1212(m, A, aZ, a0)
	a = m.M
	if o == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
J:
	if a1 != 0 {
		goto aL
	}
	b = 210
	goto a
aJ:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aV + 1
aM:
	aW = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aW {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aW + 1
aN:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto K
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	A = V
	aZ = c + 8
	o = W
	a0 = 2
	goto aK
aL:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if E == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	v = a1
	goto b
af:
	cZ = m.Env.PyObject_GetAttr(m, X, ba)
	a = m.M
	p = cZ
	goto ag
ah:
	aa = 208
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		b = aa
		goto a
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		b = aa
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = aa
	goto a
ai:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bc {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bc + 1
aO:
	bd = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bd {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bd + 1
aP:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto L
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	B = Y
	bg = c + 8
	q = Z
	bh = 2
	goto aj
ak:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	v = bi
	goto b
Z:
	c5 = m.Env.PyObject_GetAttr(m, ab, bt)
	a = m.M
	r = c5
	goto aa
ab:
	ae = 206
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bK {
		b = ae
		goto a
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		b = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	b = ae
	goto a
ac:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bv + 1
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bw {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bw + 1
aR:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	C = ac
	bz = c + 8
	s = ad
	bA = 2
	goto ad
ae:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	v = bB
	goto b
X:
	db = m.Env.PyObject_GetAttr(m, af, bM)
	a = m.M
	t = db
	goto Y
U:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bQ {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bQ + 1
aS:
	bR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bR {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bR + 1
aT:
	bS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bS {
		goto N
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bT
	if bT != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	D = ag
	bU = c + 8
	u = ah
	bV = 2
	goto V
W:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto o
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	v = bW
	goto b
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
	ci = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(aw)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O + 37744
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O + 24710
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, O+98279, b+64)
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
	Fn1375(m, cg+37705, 538, cg+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y + 37744
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y + 24710
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, Y+98279, b+96)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[20])))
	ao = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[21])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[22])))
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
	Fn1375(m, b0+37705, bT, b0+2201)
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
	cp = Fn1500(m, l3, ax, b+128, ag, b+120, l2, N, co+37744, ag)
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
	ck = Fn1500(m, l3, ax, b+128, ad, b+120, l2, N, cj+37744, ad)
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
	Fn1375(m, b7+37705, 539, b7+2201)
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
	bL = 24710
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + bL
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bK+49421, b+48)
	a = m.M
an:
	bM = 0
	if i != 0 {
		ar = bM
		as = bM
		goto B
	}
	bN = m.G1
	Fn1375(m, bN+37705, 539, bN+2201)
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
	cE = m.Env.PyErr_Format(m, cD, cB+98363, b+16)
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
	aT = 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aS + aT
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aS+49421, b+32)
	a = m.M
	goto j
au:
	aT = 98896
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
	bb = Fn1378(m, ao)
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
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[23])))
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bk + 37902
		cX = m.G15
		cY = *(*int32)(unsafe.Add(a, uint32(cX)))
		cZ = m.Env.PyErr_Format(m, cY, bk+63452, b)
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
	A = Fn1367(m, z, bp, bq)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[24])))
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
	Fn1375(m, bC+37705, 540, bC+2201)
	a = m.M
	bD = 0
aD:
	T = h
	U = bD
	V = g
	goto ae
ao:
	bL = 98896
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
	ci = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ci
	dc = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H + 37612
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H + 24710
	cl = m.G10
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, H+98279, b+64)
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
	Fn1375(m, cg+37572, 563, cg+2201)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X + 37612
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X + 24710
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, X+98279, b+96)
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[19])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[20])))
	an = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[21])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[22])))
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
	Fn1375(m, b0+37572, bT, b0+2201)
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
	cp = Fn1500(m, l3, az, b+128, af, b+120, l2, G, co+37612, af)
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
	ck = Fn1500(m, l3, az, b+128, ac, b+120, l2, G, cj+37612, ac)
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
	Fn1375(m, b7+37572, 564, b7+2201)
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
	bL = 24710
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bK + bL
	c6 = m.G25
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_Format(m, c7, bK+49421, b+48)
	a = m.M
an:
	bM = 0
	if g != 0 {
		at = bM
		au = bM
		goto C
	}
	bN = m.G1
	Fn1375(m, bN+37572, 564, bN+2201)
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
	cE = m.Env.PyErr_Format(m, cD, cB+98363, b+16)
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
	aV = 24710
av:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aU + aV
	cF = m.G25
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, aU+49421, b+32)
	a = m.M
	goto i
au:
	aV = 98896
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
	bd = Fn1378(m, an)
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
		*(*int32)(unsafe.Add(a, uint32(b))) = bj + 37902
		cV = m.G15
		cW = *(*int32)(unsafe.Add(a, uint32(cV)))
		cX = m.Env.PyErr_Format(m, cW, bj+63452, b)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[23])))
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
	A = Fn1367(m, z, br, bs)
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
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[24])))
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
	Fn1375(m, bE+37572, 565, bE+2201)
	a = m.M
	bF = 0
aD:
	S = i
	T = bF
	U = h
	goto ae
ao:
	bL = 98896
	goto ap
}
func Fn2333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bT
	cT = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 48614
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24710
	bW = m.G10
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, D+98279, b)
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
	Fn1958(m, bR+48580, 465, bR+1003)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 48614
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24710
	cQ = m.G10
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, O+98279, b+32)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[27])))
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
	Fn1958(m, bE+48580, o, bE+1003)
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
	b0 = Fn2256(m, l3, ag, b+64, e, b+56, l2, C, bZ+48614, 1)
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
	bV = Fn2256(m, l3, ag, b+64, e, b+56, l2, C, bU+48614, 1)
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
	ax = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[28])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[28])))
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
	aY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[29])))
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
	Fn1958(m, bD+48580, 474, bD+1003)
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
	Fn1958(m, aX+48580, 472, aX+1003)
	a = m.M
	goto c
ag:
	aR = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[30])))
	ab = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[31])))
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
	aU = Fn1978(m, ab)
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[32])))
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
	cz = Fn2334(m, i, e)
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
	cA = Fn2335(m, i, e)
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
	bi = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[33])))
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
	Fn1958(m, bu+48580, z, bu+1003)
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
	bo = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[33])))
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
	cP = Fn2336(m, l)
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
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dg = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(az)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 24710
	ci = m.G10
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, C+98279, b)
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
	Fn2946(m, ce+79817, 36, ce+1275)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 81865
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 24710
	dd = m.G10
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, U+98279, b+32)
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
	aj = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[36])))
	aK = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aK {
		d = aj
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aK + 1
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[36])))
	d = cv
s:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if l != 0 {
		goto P
	}
	cw = m.G1
	cx = m.G6
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.Env.PyErr_SetString(m, cy, cw+46286)
	a = m.M
	h = d
	i = 38
a:
	bZ = m.G1
	Fn2946(m, bZ+79817, i, bZ+1275)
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
	cm = Fn2987(m, l3, aA, b+80, b+56, l2, B, cl+81865)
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
	ch = Fn2987(m, l3, aA, b+80, b+56, l2, B, cg+81865)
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
	E = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[37])))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+4))
	cz = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[38])))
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
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(cE+301968+G<<1))))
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
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[39])))
	g = cR
ar:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = be + 1
as:
	at = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[41])))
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
	cU = *(*int32)(unsafe.Add(a, uint32(at+302176+au<<2)))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[42])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[43])))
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
	m.Env.PyErr_SetString(m, c7, c5+52967)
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
	bL = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[44])))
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
func Fn3219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dE = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 98896
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, I+98279, b+16)
	a = m.M
a:
	cb = m.G1
	Fn3033(m, cb+85276, 79, cb+1449)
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
	Fn3033(m, cc+85276, 80, cc+1449)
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
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[47])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[49])))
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
	Fn3033(m, bX+85276, as, bX+1449)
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
	m.Env.PyErr_SetString(m, co, cm+46286)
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
	ci = Fn3205(m, l3, l1+l2<<2, b+80, b+76, l2, aa, ch+85637)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, G+98279, b+48)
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
	Fn3033(m, b6+85276, C, b6+1449)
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
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[50])))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aU {
		f = ae
		goto v
	}
	aX = aT + 798548
	aY = aU
	aZ = ae
Z:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	cH = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = cH
v:
	cI = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[51])))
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
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[52])))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		f = af
		goto v
	}
	aX = aV + 798648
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	c = cS
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ag:
	cT = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[51])))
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
	dg = m.Env.PyErr_Format(m, df, dd+67404, b)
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
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+306912+L<<1))))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = Fn3220(m, b+100, 3, da+db+10, bt<<25>>31+int32(uint32(bt)>>2)&7)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[55])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
	n = dy
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bI + 1
aH:
	ar = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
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
	W = Fn3220(m, b+80, bK, dC+dD+bK, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bJ<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bJ)>>(uint(bO)%32))&bP))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[59])))
	du = m.Env.PyObject_Format(m, d, dt)
	a = m.M
	U = du
	goto G
}
func Fn3233(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dE = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I + 98896
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, I+98279, b+16)
	a = m.M
a:
	cb = m.G1
	Fn3033(m, cb+84454, 171, cb+1449)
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
	Fn3033(m, cc+84454, 172, cc+1449)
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
	J = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[46])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[47])))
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[48])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[60])))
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
	Fn3033(m, bX+84454, as, bX+1449)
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
	m.Env.PyErr_SetString(m, co, cm+46286)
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
	ci = Fn3205(m, l3, l1+l2<<2, b+80, b+76, l2, aa, ch+85637)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 85637
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 98896
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, G+98279, b+48)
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
	Fn3033(m, b6+84454, C, b6+1449)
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
	ae = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[61])))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741824 <= aU {
		f = ae
		goto v
	}
	aX = aT + 798624
	aY = aU
	aZ = ae
Z:
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	cH = *(*int32)(unsafe.Add(a, uint32(aX)))
	f = cH
v:
	cI = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[51])))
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
	af = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[62])))
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aW {
		f = af
		goto v
	}
	aX = aV + 798652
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
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[53])))
	c = cS
af:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
ag:
	cT = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[51])))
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
	dg = m.Env.PyErr_Format(m, df, dd+67404, b)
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
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(cX+306912+L<<1))))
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
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	da = *(*int32)(unsafe.Add(a, uint32(c)+8))
	db = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bu = Fn3220(m, b+100, 3, da+db+10, bt<<25>>31+int32(uint32(bt)>>2)&7)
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
	di = *(*int32)(unsafe.Add(a, uint32(dh)+uint32(_consts[55])))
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
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[53])))
	n = dy
aG:
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bI + 1
aH:
	ar = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[58])))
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
	W = Fn3220(m, b+80, bK, dC+dD+bK, bL<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bL)>>(uint(bO)%32))&bP|(bJ<<(uint(bM)%32)>>(uint(bN)%32)+int32(uint32(bJ)>>(uint(bO)%32))&bP))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[59])))
	du = m.Env.PyObject_Format(m, d, dt)
	a = m.M
	U = du
	goto G
}
func Fn5667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bZ = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	da = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24710
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, w+98279, b)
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
	Fn5456(m, bX+6072, 619, bX+939)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 6115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24710
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, J+98279, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[65])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[66])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[67])))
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
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[68])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[67])))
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
	Fn5456(m, bO+6072, d, bO+939)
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
	b6 = Fn5575(m, l3, ae, b+56, S, b+72, l2, v, b5+6115, S)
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
	b1 = Fn5575(m, l3, ae, b+56, P, b+72, l2, v, b0+6115, P)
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
	Fn5593(m, o, b+92, b+88, b+84)
	a = m.M
	cH = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[67])))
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[68])))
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
	bb = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[67])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[65])))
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
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[69])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[65])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[69])))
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
func Fn5801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, b, ar, ck, Y, Z, as, cl, cm, at, cn, E, au, aa, co, F int32
	var cp, cq, cr, G, av, aw, ab, ax, cs, H, ay, c, az, aA, ct, cu int32
	var cv, cw, I, cx, cy, cz, J, aB, aC, aD, aE, aF, aG, cA, ac, cB int32
	var y, aH, aI, cC, cD, cE, aJ, cF, cG, aK, aL, cH, cI, aM, cJ, cK int32
	var z, aN, aO, aP, cL, cM, aQ, cN, ad, aR, cO, cP, aS, aT, aU, d int32
	var aV, cQ, ae, cR, A, aW, aX, cS, cT, cU, aY, j, cV, aZ, cW, a0 int32
	var cX, cY, g, a1, a2, cZ, c0, c1, a3, af, a4, a5, a6, c2, c3, c4 int32
	var c5, c6, c7, a7, ag, a8, c8, B, n, v, a9, ba, c9, da, ah, ai int32
	var bb, bc, bd, be, w, o, bf, bg, bh, db, p, bi, h, bj, bk, bl int32
	var bm, bn, bo, bp, bq, aj, br, bs, dc, dd, bt, bu, ak, bv, bw, bx int32
	var K, by, bz, L, N, O, bA, k, de, bB, df, bC, dg, dh, l, bD int32
	var bE, bF, bG, bH, bI, di, dj, al, am, bJ, bK, bL, bM, x, C, bN int32
	var bO, i, bP, bQ, bR, bS, bT, bU, bV, dk, dl, bW, bX, an, bY, bZ int32
	var b0, P, Q, R, S, T, b1, b2, q, r, s, t, b3, b4, b5, b6 int32
	var b7, b8, b9, e, f, ca, ao, ap, U, V, cb, cc, u, W, cd, ce int32
	var X, cf, cg, D int32
	var dm, dn, do, ch, aq, ci int64
	_, _ = cr, cz
	cj = m.G0
	b = cj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ar = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	dm = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dm
	if l3 == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto f
	}
	if Y == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 68507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 98896
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, I+98279, b)
	a = m.M
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto g
	}
	aB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aB {
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aC
	if aC != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	aD = m.G1
	Fn5725(m, aD+68500, 272, aD+2436)
	a = m.M
	D = 0
c:
	m.G0 = b + 80
	return D
d:
	W = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if W == 0 {
		goto h
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		goto h
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		D = u
		goto c
	}
	cf = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < cf {
		D = u
		goto c
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cg
	if cg != 0 {
		D = u
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	D = u
	goto c
r:
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		u = U
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		u = U
		goto d
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	u = U
	goto d
s:
	if ap == 0 {
		u = ao
		goto d
	}
	U = ao
	V = ap
	goto r
a:
	ca = m.G1
	Fn5725(m, ca+68500, e, ca+2436)
	a = m.M
	ao = 0
	ap = f
	goto s
t:
	if aF != 0 {
		goto P
	}
	aG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[74])))
	ac = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[75])))
	cB = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ac, cB)
	a = m.M
	if y == 0 {
		goto Q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		k = y
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
	k = y
u:
	de = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[76])))
	df = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bC == 0 {
		goto R
	}
	dg = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, k, bB)
	a = m.M
	l = dg
S:
	if l != 0 {
		goto T
	}
	bD = k
	bE = 279
	bF = c
U:
	bG = 0
	P = bD
	Q = bE
	R = bF
	S = bG
	T = bG
V:
	b1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b1 {
		q = Q
		r = R
		s = S
		t = T
		goto i
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b2
	if b2 != 0 {
		q = Q
		r = R
		s = S
		t = T
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	q = Q
	r = R
	s = S
	t = T
i:
	if s == 0 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b3 {
		goto j
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b4
	if b4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
j:
	if t == 0 {
		e = q
		f = r
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b5 {
		e = q
		f = r
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b6
	if b6 != 0 {
		e = q
		f = r
		goto a
	}
	b7 = q
	b8 = r
	b9 = t
W:
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	e = b7
	f = b8
	goto a
X:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto t
	}
	e = 278
	f = c
	goto a
k:
	az = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
Y:
	ct = m.G31
	if c == ct {
		goto v
	}
	cu = m.G30
	if c == cu {
		goto v
	}
	cv = m.G5
	if c != cv {
		goto X
	}
v:
	cw = m.G31
	aF = base.B2i32(c == cw)
	goto t
p:
	if l2 != 1 {
		goto O
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cs = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[72])))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	c = H
	goto k
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
q:
	cl = m.G1
	cm = Fn5771(m, l3, l1+l2<<2, b+64, b+56, l2, Y, cl+68507)
	a = m.M
	if cm < 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if at != 0 {
		aa = at
		goto ab
	}
	cn = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[72])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	aa = E
ab:
	if l2 != 0 {
		c = aa
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if co != 0 {
		c = aa
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 68507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, F+98279, b+32)
	a = m.M
	goto f
N:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	goto q
T:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	di = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dj = m.G43
	if di == dj {
		goto ae
	}
	x = 0
	C = l
	bN = b + 68
	bO = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	i = Fn5724(m, C, bN, bO)
	a = m.M
	if x == 0 {
		goto l
	}
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		goto l
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto x
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	bT = 279
	if i == 0 {
		e = bT
		f = c
		goto a
	}
	bU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bU + 1
ag:
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bW = m.Env.PyObject_VectorcallMethod(m, dl, b+64, int32(-2147483647), bV)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bX {
		goto m
	}
	an = bX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		bZ = an
		goto ah
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bY {
		goto m
	}
	bZ = bY
ah:
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b0
	if b0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if bW == 0 {
		e = bT
		f = c
		goto a
	}
	ao = bW
	ap = c
	goto s
P:
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[72])))
	aK = Fn5802(m, c, cG)
	a = m.M
	if 0 <= aK {
		goto ai
	}
	e = 280
	f = c
	goto a
Q:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto y
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aI, cD)
	a = m.M
	if cE != 0 {
		goto aj
	}
	e = 279
	f = c
	goto a
y:
	aJ = Fn5731(m, ac)
	a = m.M
	if aJ != 0 {
		k = aJ
		goto u
	}
	e = 279
	f = c
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	if aK == 0 {
		goto ak
	}
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	aM = 281
	cJ = m.G25
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	z = Fn5724(m, cK, b+68, -2147483647)
	a = m.M
	if z == aL {
		e = aM
		f = c
		goto a
	}
	Fn5774(m, z, 0)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		e = aM
		f = c
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	aP = 281
	if aO == 0 {
		b7 = aP
		b8 = c
		b9 = z
		goto W
	}
	e = aP
	f = c
	goto a
ak:
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[73])))
	aQ = Fn5802(m, c, cM)
	a = m.M
	if !(0 <= aQ) {
		e = 282
		f = c
		goto a
	}
	if aQ == 0 {
		d = c
		goto al
	}
	cN = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[73])))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		aS = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[73])))
	aS = cP
am:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	d = aS
al:
	aV = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[74])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[75])))
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ae, cR)
	a = m.M
	if A == 0 {
		goto an
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		j = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	j = A
A:
	cV = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[76])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a0 == 0 {
		goto ao
	}
	cX = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, j, aZ)
	a = m.M
	g = cX
ap:
	if g == 0 {
		K = j
		goto B
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	cZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c0 = m.G36
	c1 = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[73])))
	if cZ != c0 {
		goto aq
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if af&1 == 0 {
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		n = d
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	n = d
D:
	v = m.Env.PyNumber_Negative(m, n)
	a = m.M
	if v == 0 {
		K = n
		goto B
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	da = m.G43
	if c9 == da {
		goto as
	}
	w = g
	o = 0
	bf = b + 64 | 4
	bg = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bh = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	p = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[80])))
	if p == 0 {
		L = w
		N = o
		O = v
		goto F
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bi + 1
au:
	h = m.Env.PyObject_Vectorcall(m, w, bf, bg, p)
	a = m.M
	if o == 0 {
		goto n
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto n
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
G:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto H
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
H:
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if h != 0 {
		goto av
	}
	aj = 0
	L = aj
	N = aj
	O = aj
F:
	bA = 284
	if L == 0 {
		q = bA
		r = d
		s = N
		t = O
		goto i
	}
	P = L
	Q = bA
	R = d
	S = N
	T = O
	goto V
an:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto J
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aX, cT)
	a = m.M
	if cU != 0 {
		goto aw
	}
	e = 284
	f = d
	goto a
J:
	aY = Fn5731(m, ae)
	a = m.M
	if aY != 0 {
		j = aY
		goto A
	}
	e = 284
	f = d
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ao:
	cY = m.Env.PyObject_GetAttr(m, j, aZ)
	a = m.M
	g = cY
	goto ap
B:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		goto K
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
K:
	L = g
	N = 0
	O = 0
	goto F
e:
	if B != 0 {
		n = B
		goto D
	}
	bD = g
	bE = 284
	bF = d
	goto U
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a5 != 0 {
		goto ay
	}
	ag = a7
az:
	a8 = base.I32_div_s(ag, int32(2))
	c8 = m.Env.PyLong_FromLong(m, a8-base.B2i32(ag < a8<<1))
	a = m.M
	B = c8
	goto e
aq:
	c7 = m.Env.PyNumber_FloorDivide(m, d, a3)
	a = m.M
	B = c7
	goto e
ar:
	a5 = af & 2
	a6 = int32(uint32(af) >> 3)
	if a6 == 1 {
		goto ax
	}
	if a6 != 2 {
		goto aA
	}
	dn = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	do = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	ch = dn<<30 | do
	if a5 != 0 {
		goto aB
	}
	aq = ch
aC:
	ci = base.I64_div_s(aq, int64(2))
	c2 = m.Env.PyLong_FromLongLong(m, ci-base.I64_extend_i32_u(base.B2i32(aq < ci<<1)))
	a = m.M
	B = c2
	goto e
aA:
	c3 = m.G36
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+48))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+116))
	c6 = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, d, a3)
	a = m.M
	B = c6
	goto e
aB:
	aq = 0 - ch
	goto aC
ay:
	ag = 0 - a7
	goto az
as:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aD:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bc {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bc + 1
aE:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	w = ah
	o = ai
	bf = b + 64
	bg = 2
	goto at
av:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = br + 1
aF:
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bs
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	bt = m.Env.PyObject_VectorcallMethod(m, dd, b+64, int32(-2147483647), bs)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto o
	}
	ak = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		bw = ak
		goto aG
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv
aG:
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	if bt != 0 {
		U = bt
		V = d
		goto r
	}
	e = 284
	f = d
	goto a
R:
	dh = m.Env.PyObject_GetAttr(m, k, bB)
	a = m.M
	l = dh
	goto S
ae:
	al = *(*int32)(unsafe.Add(a, uint32(l)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bJ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bJ + 1
aH:
	bK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bK {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bK + 1
aI:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
M:
	x = am
	C = al
	bN = b + 64
	bO = 2
	goto af
}
func Fn6510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, b8, b, b9, U, V, aw, W, ca, cb, q, F, cc, cd, ce, G int32
	var ax, r, ay, B, cf, X, s, cg, az, Y, H, ch, ci, cj, aA, aB int32
	var aC, Z, aD, ck, aa, f, g, cl, aE, cm, aF, cn, co, h, cp, aG int32
	var cq, aH, cr, cs, l, aI, aJ, aK, aL, ct, ab, cu, C, aM, aN, cv int32
	var cw, cx, aO, i, cy, aP, cz, aQ, cA, cB, d, ac, aR, aS, t, cC int32
	var cD, cE, aT, aU, aV, I, ad, cF, cG, cH, aW, aX, cI, cJ, c, aY int32
	var aZ, a0, ae, cK, cL, y, a1, af, a2, a3, a4, cM, cN, J, ag, a5 int32
	var a6, a7, a8, u, D, a9, ba, cO, n, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, bk, bl, ah, cP, ai, cQ, cR, cS, bm, v, cT, cU, cV, bn int32
	var aj, cW, cX, e, bo, bp, bq, ak, al, br, bs, am, cY, cZ, K, bt int32
	var an, bu, bv, bw, ao, ap, bx, by, L, aq, bz, bA, ar, as, bB, bC int32
	var w, N, x, bD, bE, O, bF, bG, bH, bI, bJ, bK, at, au, j, k int32
	var z, A, bL, P, bM, bN, bO, bP, bQ, bR, bS, bT, Q, bU, bV, bW int32
	var bX, R, bY, bZ, S, b0, b1, b2, o, p, b3, b4, T, b5, b6, b7 int32
	var E int32
	var c0 int64
	_, _ = ce, cj
	av = 0
	b8 = m.G0
	b = b8 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = av
	b9 = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[81])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c0
	if l3 == av {
		goto u
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 98896
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, H+98279, b)
	a = m.M
a:
	b7 = m.G1
	Fn6457(m, b7+84084, 51, b7+2252)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
w:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[82])))
	cm = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aF == 0 {
		goto P
	}
	cn = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, r, aE)
	a = m.M
	h = cn
Q:
	if h == 0 {
		goto x
	}
	cp = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[83])))
	cq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aH == 0 {
		goto R
	}
	cr = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	l = cr
S:
	if l == 0 {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto y
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aK
	aL = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[84])))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[85])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if C == aK {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aM {
		i = C
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aM + 1
	i = C
z:
	cy = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[86])))
	cz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aQ == 0 {
		goto U
	}
	cA = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, i, aP)
	a = m.M
	d = cA
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ac = 57
	if d == 0 {
		at = i
		au = ac
		goto A
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if t != 0 {
		goto W
	}
	cC = m.G1
	cD = m.G6
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	m.Env.PyErr_SetString(m, cE, cC+46286)
	a = m.M
X:
	at = 0
	au = 58
A:
	j = 0
	k = at
	z = l
	A = au
b:
	bL = *(*int32)(unsafe.Add(a, uint32(B)+92))
	P = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = aa
	if P == 0 {
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bM {
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bN
	if bN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bO {
		goto g
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bP
	if bP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bQ {
		goto h
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bR
	if bR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bS {
		goto i
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bT
	if bT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
j:
	if k == 0 {
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bW {
		goto k
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bX
	if bX != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto l
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto l
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto m
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto m
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	b2 = m.G1
	Fn6457(m, b2+84084, A, b2+2252)
	a = m.M
	o = 0
	p = z
d:
	if p == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	T = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if T == 0 {
		E = o
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b5 {
		E = o
		goto c
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b6
	if b6 != 0 {
		E = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	E = o
	goto c
Y:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aC + 1
Z:
	Z = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
aa:
	ck = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	aa = s
	f = Z
	g = ck
	goto w
ab:
	if q == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
o:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	B = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cf = *(*int32)(unsafe.Add(a, uint32(B)+92))
	X = cf
ac:
	s = *(*int32)(unsafe.Add(a, uint32(X)))
	if s == 0 {
		goto ad
	}
	cg = m.G5
	if s != cg {
		goto Y
	}
ad:
	az = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if az != 0 {
		X = az
		goto ac
	}
	Y = 0
	aa = Y
	f = Y
	g = Y
	goto w
u:
	if l2 != 1 {
		goto O
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	r = G
	goto o
v:
	W = 0
	ca = m.G1
	cb = Fn6503(m, l3, l1+l2<<2, b+56, W, b+52, l2, U, ca+84124, W)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cb < W {
		goto ab
	}
	if l2 != 0 {
		r = q
		goto o
	}
	if q != 0 {
		r = q
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 98896
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, F+98279, b+32)
	a = m.M
	goto a
N:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	goto v
P:
	co = m.Env.PyObject_GetAttr(m, r, aE)
	a = m.M
	h = co
	goto Q
C:
	at = 0
	au = 57
	goto A
e:
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(B)+92))
	O = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = aa
	if O == bD {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	if f == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		o = w
		p = x
		goto d
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		o = w
		p = x
		goto d
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		o = w
		p = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	o = w
	p = x
	goto d
x:
	Fn6436(m, h)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = Fn6511(m, B, cR)
	a = m.M
	if cS != 0 {
		goto ag
	}
	ak = ai
	al = 53
D:
	br = 0
	j = br
	k = ak
	z = br
	A = al
	goto b
R:
	cs = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	l = cs
	goto S
T:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto ah
	}
	cv = m.G11
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aN, cw)
	a = m.M
	if cx == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aO = Fn6459(m, ab)
	a = m.M
	if aO == 0 {
		goto C
	}
	i = aO
	goto z
U:
	cB = m.Env.PyObject_GetAttr(m, i, aP)
	a = m.M
	d = cB
	goto V
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
aj:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483647), ae)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto r
	}
	af = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		a3 = af
		goto ak
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto r
	}
	a3 = a2
ak:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if y != 0 {
		goto al
	}
	j = ae
	k = 0
	z = l
	A = 58
	goto b
W:
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aT + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aU = b + 60
	aV = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[88])))
	ad = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[89])))
	if ad != cF {
		goto an
	}
	aW = 24
ao:
	aX = *(*int32)(unsafe.Add(a, uint32(I+aW)))
	if aX == 0 {
		goto E
	}
	cI = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, aU, -2147483646, 0)
	a = m.M
	c = cI
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if c != 0 {
		goto ai
	}
	goto X
E:
	cJ = m.Env.PyObject_VectorcallDict(m, I, aU, int32(-2147483646), int32(0))
	a = m.M
	c = cJ
	goto ap
an:
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if cG&8 == 0 {
		goto E
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	aW = cH
	goto ao
al:
	cM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cN = m.G43
	if cM == cN {
		goto aq
	}
	u = 0
	D = d
	a9 = b + 60
	ba = -2147483648
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	cO = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	if n == 0 {
		j = u
		k = y
		z = l
		A = ac
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bb + 1
as:
	bc = m.Env.PyObject_Vectorcall(m, D, a9, ba, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bc
	if u == 0 {
		goto s
	}
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto s
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bf = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
I:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	if bc == ah {
		j = ah
		k = bj
		z = l
		A = ac
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(b)+76))
	w = cP
	N = b + 76
	x = l
	goto e
aq:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
at:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a6 + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	u = ag
	D = J
	a9 = b + 56
	ba = 1
	goto ar
av:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
aw:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	K = m.Env.PyObject_VectorcallMethod(m, cZ, b+56, int32(-2147483647), am)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto t
	}
	an = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = an
	if an != 0 {
		bv = an
		goto ax
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bu {
		goto t
	}
	bv = bu
ax:
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bw
	if bw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	ao = 0
	if K == ao {
		j = ao
		k = am
		z = ao
		A = bq
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bx = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bx {
		goto K
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = by
	if by != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
K:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < bz {
		goto L
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = bA
	if bA != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ar = b + 68
	as = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bB {
		w = K
		N = ar
		x = L
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = bC
	if bC != 0 {
		w = K
		N = ar
		x = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	w = K
	N = ar
	x = L
	goto e
ag:
	bm = m.G1
	Fn6457(m, bm+84084, 53, bm+2252)
	a = m.M
	Fn6512(m, B, b+76, b+72, b+68)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		cT = m.G1
		cU = m.G6
		cV = *(*int32)(unsafe.Add(a, uint32(cU)))
		m.Env.PyErr_SetString(m, cV, cT+46286)
		a = m.M
		ak = ai
		al = 55
		goto D
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bn + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = Fn6454(m, cX, b+60, -2147483646, aj)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bo {
		goto M
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bp
	if bp != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
M:
	bq = 55
	if e != 0 {
		goto av
	}
	ak = aj
	al = bq
	goto D
}
func Fn6624(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	c5 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[93])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 40461
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24710
	b5 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto P
	}
	aG = z + 5792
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
	b8 = m.Env.PyErr_Format(m, b7, z+98279, b)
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
	Fn6573(m, bU+40412, 41, bU+1816)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 40461
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 24710
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+98279, b+32)
	a = m.M
	goto g
a:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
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
	Fn6573(m, aK+40412, 43, aK+1816)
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
	bZ = Fn6616(m, l3, l1+l2<<2, b+64, b+96, l2, af, bY+40461)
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
	J = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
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
	L = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[94])))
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
	aG = z + 6863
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[99])))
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
	Fn6573(m, bz+40412, T, bz+1816)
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
	ci = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[97])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[97])))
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
	d = Fn6569(m, l, b+64|4, -2147483648)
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
	cD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = Fn6625(m, b+116, 3, cF+11, bc<<25>>31+int32(uint32(bc)>>2)&7)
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[102])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[103])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[104])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[95])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[105])))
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
	x = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[106])))
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[107])))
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
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN + 76758
	ct = m.G10
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, aN+98852, b+32)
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
	Fn6668(m, aR+76699, 100, aR+1487)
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
	cF = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[108])))
	ap = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[109])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = U + 76758
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = U + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = U + 24710
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, U+98279, b)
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
	Fn6668(m, ce+76699, R, ce+1487)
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
	Fn6745(m, N, z, y, A)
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
	Fn6645(m, bs)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	cW = m.G54
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn6743(m, N, cX)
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
	a3 = Fn6670(m, ap)
	a = m.M
	if a3 != 0 {
		e = a3
		goto t
	}
	goto C
ad:
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[110])))
	cM = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cN = m.G17
	if cM == cN {
		F = X
		goto D
	}
	a5 = Fn6740(m, X, cL)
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[111])))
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
	H = Fn6663(m, cR, b+44, -2147483647)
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
	Fn6730(m, H, bc)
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
		cU = Fn6741(m, e, d)
		a = m.M
		B = cU
		goto v
	}
ah:
	cV = Fn6742(m, e, d)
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
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[112])))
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
	bG = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[113])))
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
	Fn6668(m, bt+76699, 107, bt+1487)
	a = m.M
	Fn6744(m, N, b+52, b+60, b+56)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if C == 0 {
		cZ = m.G1
		c0 = m.G6
		c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
		m.Env.PyErr_SetString(m, c1, cZ+46286)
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
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C
	f = Fn6663(m, c3, b+44, -2147483646)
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
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[109])))
	I = Fn6656(m, db)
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
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[115])))
	t = Fn6656(m, de)
	a = m.M
	if t == 0 {
		j = g
		k = bN
		l = ay
		n = 0
		goto c
	}
	df = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[116])))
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
	aa = Fn6663(m, Q, bX, bW)
	a = m.M
	Fn6645(m, aB)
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
	Fn6645(m, dl)
	a = m.M
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aC
	dm = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn6645(m, dm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	dn = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn6645(m, dn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn6745(m, N, z, y, A)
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
func Fn7171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, Q, b, q, R, S, r, h, T, U, V, i, W, s, X, Y int32
	var Z, t, u, aa, ab, ac, ad, ae, af, ag, j, v, ah, ai, aj, ak int32
	var al, am, an, k, l, c, w, x, n, ao, y, ap, aq, z, ar, as int32
	var at, au, A, f, B, C, D, E, F, o, G, H, g, I, J, K int32
	var L, av, d, e, N, aw, O, ax, P int32
	_, _, _ = Z, ac, aj
	p = 0
	Q = m.G0
	b = Q - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	R = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch R {
	case 0:
		goto k
	case 1:
		goto l
	default:
		P = p
	}
m:
	m.G0 = b + 48
	return P
g:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+44))
	P = ax
	goto m
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6828(m, l0)
	a = m.M
	goto g
a:
	Fn6772(m, e)
	a = m.M
	N = 0
	Fn6772(m, N)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if aw == N {
		goto c
	}
	Fn7084(m, 0)
	a = m.M
	O = m.G1
	Fn6817(m, O+32680, d, O+2180)
	a = m.M
	goto c
d:
	d = k
	e = c
	goto a
e:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < L {
		goto c
	}
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = L + 1
	goto c
b:
	d = 706
	e = 0
	goto a
l:
	if l2 != 0 {
		goto e
	}
	goto b
k:
	S = m.G5
	if l2 == S {
		goto n
	}
	r = 705
	h = 0
	if l2 == h {
		d = r
		e = h
		goto a
	}
	T = m.G1
	U = m.G10
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	m.Env.PyErr_SetString(m, V, T+64609)
	a = m.M
	d = r
	e = h
	goto a
n:
	i = *(*int32)(unsafe.Add(a, uint32(q)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if W == 0 {
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = s + 50395
		X = m.G15
		Y = *(*int32)(unsafe.Add(a, uint32(X)))
		Z = m.Env.PyErr_Format(m, Y, s+63452, b)
		a = m.M
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if t == 0 {
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 22016
		aa = m.G15
		ab = *(*int32)(unsafe.Add(a, uint32(aa)))
		ac = m.Env.PyErr_Format(m, ab, u+63452, b+16)
		a = m.M
		goto b
	}
	ad = m.G5
	if t == ad {
		ae = m.G1
		af = m.G10
		ag = *(*int32)(unsafe.Add(a, uint32(af)))
		m.Env.PyErr_SetString(m, ag, ae+67271)
		a = m.M
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if j == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 24105
		ah = m.G15
		ai = *(*int32)(unsafe.Add(a, uint32(ah)))
		aj = m.Env.PyErr_Format(m, ai, v+63452, b+32)
		a = m.M
		goto b
	}
	ak = m.G5
	if j == ak {
		al = m.G1
		am = m.G10
		an = *(*int32)(unsafe.Add(a, uint32(am)))
		m.Env.PyErr_SetString(m, an, al+63402)
		a = m.M
		goto b
	}
	k = 706
	l = 0
	c = m.Env.PyDict_Copy(m, j)
	a = m.M
	if c == l {
		d = k
		e = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(q)+8))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	n = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(n)+4))
	y = *(*int32)(unsafe.Add(a, uint32(ao)+64))
	if y == 0 {
		goto o
	}
	ap = m.G1
	aq = m.Env.Py_EnterRecursiveCall(m, ap+15237)
	a = m.M
	if aq != 0 {
		goto d
	}
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, n, x, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if z != 0 {
		f = z
		goto h
	}
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar != 0 {
		goto d
	}
	as = m.G1
	at = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	m.Env.PyErr_SetString(m, au, as+46857)
	a = m.M
	goto d
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	D = Fn7094(m, l0, f, b+44)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto j
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if D == 1 {
		goto p
	}
	if D != 0 {
		d = k
		e = l
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto e
o:
	A = m.Env.PyObject_Call(m, n, x, c)
	a = m.M
	if A == 0 {
		goto d
	}
	f = A
	goto h
p:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto g
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cd, b, ap, ce, J, aq, Y, ar, Z, as, aa, cf, cg, ab, at, ac int32
	var au, K, ch, ci, cj, ad, ck, cl, av, ae, af, aw, cm, ax, ay, ag int32
	var A, B, cn, co, cp, cq, az, r, n, o, cr, ah, s, cs, aA, ai int32
	var aB, aj, aC, ct, t, d, f, E, cu, cv, k, aD, aE, aF, aG, cw int32
	var cx, cy, cz, c, L, aH, cA, cB, aI, N, aJ, cC, cD, cE, aK, O int32
	var aL, aM, aN, cF, aO, aP, aQ, aR, cG, aS, u, p, cH, aT, cI, cJ int32
	var cK, cL, cM, ak, aU, al, aV, cN, aW, am, aX, cO, cP, an, F, aY int32
	var e, aZ, a0, cQ, a1, g, a2, j, a3, a4, a5, a6, G, a7, a8, a9 int32
	var ba, h, i, l, bb, bc, ao, q, bd, cR, P, cS, cT, C, cU, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, Q, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, v, w, x, y, R, z, bB, S, bC int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS int32
	var bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, D, T, b4, b5, U int32
	var b6, b7, H, V, cV, cW, cX, W, b8, b9, X, ca, cb, cc, I int32
	var cY int64
	_, _ = cj, cX
	cd = m.G0
	b = cd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ap = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cY = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cY
	if l3 == 0 {
		goto F
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto F
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto X
	case 1:
		goto G
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 57104
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 24710
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, K+98279, b)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		goto k
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ca {
		goto k
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cb
	if cb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
k:
	cc = m.G1
	Fn7225(m, cc+57099, 226, cc+772)
	a = m.M
	I = 0
g:
	m.G0 = b + 80
	return I
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto f
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b8 {
		goto f
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b9
	if b9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 57104
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 24710
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, V+98279, b+32)
	a = m.M
	goto e
aa:
	H = A + 2
	goto c
ab:
	H = A + 3
	goto c
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(o)+92))
	ah = cr
ac:
	s = *(*int32)(unsafe.Add(a, uint32(ah)))
	if s == 0 {
		goto ad
	}
	cs = m.G5
	if s != cs {
		goto ae
	}
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aA != 0 {
		ah = aA
		goto ac
	}
	ai = 0
	t = ai
	d = ai
	f = ai
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[119])))
	k = Fn7227(m, cv, b+60, -2147483647, E)
	a = m.M
	if k == E {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+52))
	aF = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aF == 0 {
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto H
	}
	cw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, r, k)
	a = m.M
	c = cw
I:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto ag
	}
	if 1073741823 < L {
		goto J
	}
	aH = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G20
	if cA != cB {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aI <= N {
		goto K
	}
	if N <= aI>>1 {
		goto K
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cC+N<<2))) = n
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bT {
		goto L
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bU
	if bU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
L:
	if d == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if f == 0 {
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bZ {
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b0
	if b0 != 0 {
		goto b
	}
M:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
b:
	b1 = m.G5
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < b2 {
		D = b1
		goto N
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = b2 + 1
	D = b3
N:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
n:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		I = D
		goto g
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b6 {
		I = D
		goto g
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b7
	if b7 != 0 {
		I = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	I = D
	goto g
O:
	av = (2 - l2) & 3
	if av == 0 {
		ag = l2
		goto aj
	}
	ae = l2
	af = b + 72 + l2<<2
	aw = av
ak:
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if cm == 0 {
		H = ae
		goto c
	}
	ax = ae + 1
	ay = aw + -1
	if ay != 0 {
		ae = ax
		af = af + 4
		aw = ay
		goto ak
	}
	ag = ax
aj:
	if uint32(l2+1) < 3 {
		goto h
	}
	A = ag
	B = b + 72 + ag<<2
al:
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if cn == 0 {
		H = A
		goto c
	}
	co = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if co != 0 {
		goto am
	}
	H = A + 1
	goto c
X:
	ad = 0
	ck = m.G1
	cl = Fn7273(m, l3, aq, b+56, ad, b+72, l2, J, ck+57104, ad)
	a = m.M
	if cl < ad {
		goto e
	}
	goto O
F:
	if l2 != 2 {
		goto Z
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto h
G:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = 0
	cf = m.G1
	cg = Fn7273(m, l3, aq, b+56, aa, b+72, l2, J, cf+57104, aa)
	a = m.M
	if cg < aa {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto O
Y:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	goto G
am:
	cp = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if cp == 0 {
		goto aa
	}
	cq = *(*int32)(unsafe.Add(a, uint32(B+12)))
	if cq == 0 {
		goto ab
	}
	az = A + 4
	if az != 2 {
		A = az
		B = B + 16
		goto al
	}
	goto h
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
ar:
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aC {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aC + 1
as:
	ct = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	d = aj
	f = ct
	goto af
a:
	aR = *(*int32)(unsafe.Add(a, uint32(o)+88))
	cG = m.G54
	aS = 237
	if aR == 0 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	p = *(*int32)(unsafe.Add(a, uint32(cG)))
	if u == p {
		goto p
	}
	cH = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cH)+84))
	if aT&67108864 == 0 {
		goto at
	}
	cI = Fn7293(m, u, p)
	a = m.M
	an = cI
P:
	F = 0
	if an == F {
		v = F
		w = F
		x = F
		y = E
		R = aS
		z = F
		goto q
	}
p:
	aY = m.G1
	Fn7225(m, aY+57099, 237, aY+772)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(o)+88))
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = aZ
	if e != 0 {
		goto au
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	cQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	h = aZ
	i = a1
	l = cQ
d:
	if l == 0 {
		goto r
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto r
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	ao = 240
	q = m.Env.PyList_New(m, int32(1))
	a = m.M
	if q == 0 {
		bw = h
		bx = i
		by = e
		bz = ao
		goto Q
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bd + 1
av:
	cR = *(*int32)(unsafe.Add(a, uint32(q)+12))
	*(*int32)(unsafe.Add(a, uint32(cR))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[119])))
	C = Fn7227(m, cT, b+60, -2147483647, P)
	a = m.M
	if C == P {
		v = h
		w = i
		x = q
		y = e
		R = ao
		z = P
		goto q
	}
	cU = m.Env.PyObject_SetItem(m, r, C, q)
	a = m.M
	if 0 <= cU {
		goto aw
	}
	v = h
	w = i
	x = q
	y = e
	R = ao
	z = C
q:
	bB = *(*int32)(unsafe.Add(a, uint32(o)+92))
	S = *(*int32)(unsafe.Add(a, uint32(bB)))
	*(*int32)(unsafe.Add(a, uint32(bB))) = t
	if S == 0 {
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bC {
		goto s
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bD
	if bD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto t
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bF
	if bF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if f == 0 {
		goto u
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto u
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if y == 0 {
		goto v
	}
	bI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	if v == 0 {
		goto w
	}
	bK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
w:
	if w == 0 {
		goto x
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto x
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		goto y
	}
	bO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bO {
		goto y
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bP
	if bP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if z == 0 {
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto z
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bS = m.G1
	Fn7225(m, bS+57099, R, bS+772)
	a = m.M
	D = 0
	goto N
H:
	if aE == 0 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cx != 0 {
		cy = Fn7282(m, r, k)
		a = m.M
		c = cy
		goto I
	}
ax:
	cz = Fn7283(m, r, k)
	a = m.M
	c = cz
	goto I
R:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	goto a
S:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto a
	}
	aQ = c
	goto R
K:
	cF = m.Env.PyList_Append(m, c, n)
	a = m.M
	if 0 <= cF {
		goto i
	}
	goto S
ag:
	if 1073741823 < L {
		goto a
	}
	aN = L + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN == 0 {
		aQ = k
		goto R
	}
	goto a
ah:
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aK = 0
	O = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483646), aK)
	a = m.M
	if O == aK {
		goto S
	}
	aL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto i
Q:
	bA = 0
	v = bw
	w = bx
	x = bA
	y = by
	R = bz
	z = bA
	goto q
o:
	bv = 0
	bw = bv
	bx = bv
	by = E
	bz = aS
	goto Q
at:
	cJ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+84))
	if -1 < cK {
		goto j
	}
	if -1 < aT {
		goto j
	}
	cL = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cL&1073741824 == 0 {
		goto j
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if cM&64 == 0 {
		goto j
	}
	ak = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ak == 0 {
		goto ay
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if aU < 1 {
		goto o
	}
	al = ak + 16
	aV = aU
az:
	cN = *(*int32)(unsafe.Add(a, uint32(al)))
	if cN == p {
		goto p
	}
	aW = aV + -1
	if aW == 0 {
		goto o
	}
	al = al + 4
	aV = aW
	goto az
j:
	cP = m.Env.PyErr_GivenExceptionMatches(m, u, p)
	a = m.M
	an = cP
	goto P
ay:
	am = u
aA:
	if am == 0 {
		goto aB
	}
	aX = *(*int32)(unsafe.Add(a, uint32(am)+128))
	if aX != p {
		am = aX
		goto aA
	}
	goto p
aB:
	cO = m.G14
	an = base.B2i32(p == cO)
	goto P
au:
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
aC:
	j = m.Env.PyException_GetTraceback(m, e)
	a = m.M
	if j == 0 {
		goto T
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a3 + 1
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
aD:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a5 + 1
aE:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a6)))
	*(*int32)(unsafe.Add(a, uint32(a6))) = e
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto U
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	if j == 0 {
		h = g
		i = 0
		l = G
		goto d
	}
aF:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		h = g
		i = j
		l = G
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		h = g
		i = j
		l = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = g
	i = j
	l = G
	goto d
U:
	if j != 0 {
		goto aF
	}
	h = g
	i = 0
	l = G
	goto d
aw:
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto V
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
V:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto W
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
W:
	if h == 0 {
		goto A
	}
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto B
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if i == 0 {
		goto C
	}
	bm = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bo)))
	*(*int32)(unsafe.Add(a, uint32(bo))) = t
	if Q == 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
D:
	if d == 0 {
		goto E
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto E
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if f == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto b
	}
	goto M
	goto M
}
func Fn9923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, b0, b, ak, R, S, al, T, am, U, an, V, b1, b2, ao, b3 int32
	var ap, b4, aq, E, b5, W, b6, F, ar, X, Y, as, Z, at, b7, au int32
	var b8, av, v, b9, aw, ax, ca, cb, cc, d, c, ay, i, az, cd, ce int32
	var cf, cg, ch, aA, ci, aB, cj, ck, aC, cl, aa, aD, ab, aE, cm, ac int32
	var cn, w, aF, aG, co, cp, cq, aH, q, aI, aJ, aK, aL, cr, ad, cs int32
	var x, aM, aN, ct, cu, cv, aO, l, cw, cx, ae, af, aP, aQ, aR, aS int32
	var y, t, aT, aU, aV, aW, aX, aY, aZ, a0, a1, n, a2, cy, a3, cz int32
	var a4, cA, cB, u, a5, cC, cD, a6, a7, a8, a9, ba, bb, bc, h, j int32
	var cE, cF, cG, cH, bd, cI, be, cJ, cK, k, cL, bf, cM, bg, cN, cO int32
	var bh, cP, cQ, cR, cS, bi, o, bj, bk, cT, bl, cU, bm, cV, cW, bn int32
	var G, bo, cX, bp, cY, bq, cZ, c0, br, bs, bt, bu, bv, bw, c1, bx int32
	var c2, c3, H, by, bz, bA, bB, bC, bD, bE, z, A, B, C, bF, bG int32
	var ag, ah, ai, aj, e, f, g, bH, p, r, s, bI, bJ, bK, bL, I int32
	var bM, bN, J, bO, bP, K, bQ, bR, bS, L, c4, c5, c6, N, bT, bU int32
	var O, bV, bW, P, bX, bY, bZ, D int32
	var c7, c8 int64
	_, _, _ = b9, cc, c6
	Q = 0
	b0 = m.G0
	b = b0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ak = m.G1
	c7 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[121])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c7
	c8 = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c8
	if l3 == Q {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto h
	}
	if R == 0 {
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
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 74075
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 24710
	b9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto Q
	}
	aw = v + 5792
R:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 2 {
		goto S
	}
	ax = 3
T:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, v+98279, b)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto i
	}
	bV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bV {
		goto i
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bW
	if bW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bX = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bX {
		goto j
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bY
	if bY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	bZ = m.G1
	Fn9771(m, bZ+74053, 343, bZ+2156)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
h:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 74075
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 6863
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 24710
	c4 = m.G10
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	c6 = m.Env.PyErr_Format(m, c5, L+98279, b+32)
	a = m.M
	goto h
b:
	c = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
U:
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
V:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[123])))
	cf = m.Env.PyObject_HasAttrWithError(m, c, ce)
	a = m.M
	switch cf + 1 {
	case 0:
		e = c
		f = 349
		g = d
		goto a
	case 1:
		h = c
		j = d
		goto u
	default:
	}
	cg = m.G5
	if d != cg {
		goto W
	}
	ch = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[125])))
	ci = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aB == 0 {
		goto X
	}
	cj = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, i, aA, c)
	a = m.M
	aC = cj
Y:
	cl = m.G5
	if 0 <= aC {
		goto Z
	}
	e = c
	f = 351
	g = cl
a:
	bH = m.G1
	Fn9771(m, bH+74053, f, bH+2156)
	a = m.M
	p = 0
	r = e
	s = g
e:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto v
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bK {
		goto w
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bL
	if bL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	I = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if I == 0 {
		goto k
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto k
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if J == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		D = p
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		D = p
		goto d
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		D = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = p
	goto d
p:
	switch l2 + -2 {
	case 0:
		X = Q
		goto x
	case 1:
		goto aa
	default:
		goto P
	}
q:
	V = 0
	b1 = m.G1
	b2 = Fn9873(m, l3, l1+l2<<2, b+64, V, b+80, l2, R, b1+74075, V)
	a = m.M
	if b2 < V {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		E = ao
		goto ab
	}
	b3 = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < ap {
		goto ac
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = ap + 1
ac:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	E = aq
ab:
	if 1 < uint32(l2) {
		d = E
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if b5 == 0 {
		bS = l2
		goto t
	}
	W = l2 + 1
	if W == 2 {
		d = E
		goto b
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b+80+W<<2)))
	if b6 == 0 {
		bS = W
		goto t
	}
	d = E
	goto b
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	goto q
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
O:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
x:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Z
	if X != 0 {
		d = X
		goto b
	}
	b7 = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < au {
		goto ai
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = au + 1
ai:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = av
	d = av
	goto b
aa:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	X = F
	goto x
Q:
	aw = v + 6863
	goto R
S:
	ax = 2
	goto T
m:
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	e = ag
	f = ah
	g = ai
	goto a
n:
	bF = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bF {
		e = z
		f = A
		g = B
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bG
	if bG != 0 {
		e = z
		f = A
		g = B
		goto a
	}
	ag = z
	ah = A
	ai = B
	aj = C
	goto m
f:
	c1 = m.G5
	if j == c1 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bx + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	H = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483646), int32(0))
	a = m.M
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if H != 0 {
		goto al
	}
	e = h
	f = 361
	g = j
	goto a
am:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if bu <= 1073741823 {
		goto an
	}
	e = c
	f = 355
	g = n
	goto a
u:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[124])))
	cG = m.Env.PyObject_HasAttrWithError(m, h, cF)
	a = m.M
	switch cG + 1 {
	case 0:
		e = h
		f = 356
		g = j
		goto a
	case 1:
		goto ao
	default:
	}
	cH = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[124])))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if be == 0 {
		goto ap
	}
	cJ = m.T0[be].(func(*base.Module, int32, int32) int32)(m, h, bd)
	a = m.M
	k = cJ
aq:
	if k != 0 {
		goto ar
	}
	e = h
	f = 357
	g = j
	goto a
W:
	aE = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[127])))
	ac = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[128])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ac, cn)
	a = m.M
	if w == 0 {
		goto as
	}
	aF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aF {
		q = w
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aF + 1
	q = w
z:
	aI = m.Env.PyObject_IsInstance(m, d, q)
	a = m.M
	if aI != -1 {
		goto at
	}
	z = c
	A = 353
	B = d
	C = q
	goto n
X:
	ck = m.Env.PyObject_SetAttr(m, i, aA, c)
	a = m.M
	aC = ck
	goto Y
Z:
	aa = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(aD <= 1073741823) {
		p = aa
		r = c
		s = aa
		goto e
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
	p = ab
	r = c
	s = ab
	goto e
as:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aG, cp)
	a = m.M
	if cq != 0 {
		goto au
	}
	e = c
	f = 353
	g = d
	goto a
A:
	aH = Fn9774(m, ac)
	a = m.M
	if aH != 0 {
		q = aH
		goto z
	}
	e = c
	f = 353
	g = d
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	if aI != 0 {
		n = d
		goto C
	}
	aL = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[127])))
	ad = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[128])))
	cs = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ad, cs)
	a = m.M
	if x == 0 {
		goto av
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		l = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	l = x
D:
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cx = m.G43
	if cw == cx {
		goto aw
	}
	y = l
	t = 0
	aT = b + 68
	aU = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aV = Fn9763(m, y, aT, aU)
	a = m.M
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if aV != 0 {
		goto ay
	}
	e = c
	f = 354
	g = d
	goto a
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a2 + 1
az:
	cy = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[129])))
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a4 == 0 {
		goto aA
	}
	cA = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, n, a3)
	a = m.M
	u = cA
aB:
	if u == 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	a5 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	a6 = m.Env.PyObject_VectorcallMethod(m, cD, b+64, int32(-2147483645), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a9 {
		goto G
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ba
	if ba != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
G:
	if a6 != 0 {
		goto aC
	}
	e = c
	f = 355
	g = n
	goto a
av:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto H
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, aN, cu)
	a = m.M
	if cv != 0 {
		goto aD
	}
	e = c
	f = 354
	g = d
	goto a
H:
	aO = Fn9774(m, ad)
	a = m.M
	if aO != 0 {
		l = aO
		goto D
	}
	e = c
	f = 354
	g = d
	goto a
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
aw:
	ae = *(*int32)(unsafe.Add(a, uint32(l)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aP {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aP + 1
aE:
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aF:
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aR {
		goto I
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aS
	if aS != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	y = ae
	t = af
	aT = b + 64
	aU = 2
	goto ax
ay:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
J:
	n = aV
	goto C
aA:
	cB = m.Env.PyObject_GetAttr(m, n, a3)
	a = m.M
	u = cB
	goto aB
aC:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	h = a6
	j = n
	goto u
aG:
	if G <= 1073741823 {
		goto aH
	}
	e = h
	f = 357
	g = j
	goto a
ao:
	cX = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[125])))
	cY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bq == 0 {
		goto aI
	}
	cZ = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, i, bp, h)
	a = m.M
	br = cZ
aJ:
	if 0 <= br {
		goto f
	}
	e = h
	f = 359
	g = j
	goto a
ap:
	cK = m.Env.PyObject_GetAttr(m, h, bd)
	a = m.M
	k = cK
	goto aq
ar:
	cL = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[131])))
	cM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	if bg == 0 {
		goto aK
	}
	cN = m.G1
	cO = m.Env.Py_EnterRecursiveCall(m, cN+15237)
	a = m.M
	if cO != 0 {
		goto L
	}
	bh = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, k, bf, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bh != 0 {
		o = bh
		goto M
	}
	cP = m.Env.PyErr_Occurred(m)
	a = m.M
	if cP != 0 {
		goto L
	}
	cQ = m.G1
	cR = m.G12
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	m.Env.PyErr_SetString(m, cS, cQ+46857)
	a = m.M
L:
	z = h
	A = 357
	B = j
	C = k
	goto n
M:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bj {
		goto N
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bk
	if bk != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
N:
	cT = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[125])))
	cU = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(cU)+76))
	if bm == 0 {
		goto aL
	}
	cV = m.T0[bm].(func(*base.Module, int32, int32, int32) int32)(m, i, bl, o)
	a = m.M
	bn = cV
aM:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if bn < 0 {
		goto aG
	}
	if 1073741823 < G {
		goto f
	}
	bo = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
aK:
	bi = m.Env.PyObject_Call(m, k, bf, int32(0))
	a = m.M
	if bi != 0 {
		o = bi
		goto M
	}
	z = h
	A = 357
	B = j
	C = k
	goto n
aL:
	cW = m.Env.PyObject_SetAttr(m, i, bl, o)
	a = m.M
	bn = cW
	goto aM
aI:
	c0 = m.Env.PyObject_SetAttr(m, i, bp, h)
	a = m.M
	br = c0
	goto aJ
aH:
	bs = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bs
	bt = 357
	if bs == 0 {
		ag = h
		ah = bt
		ai = j
		aj = o
		goto m
	}
	e = h
	f = bt
	g = j
	goto a
an:
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	bw = 355
	if bv != 0 {
		e = c
		f = bw
		g = n
		goto a
	}
	ag = c
	ah = bw
	ai = n
	aj = c
	goto m
g:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		p = bC
		r = h
		s = j
		goto e
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	p = bE
	r = h
	s = j
	goto e
al:
	bA = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto g
}
func Fn9999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aF, cF, b, cG, ai, aj, aG, ak, cH, cI, r, K, cJ, cK, cL, L int32
	var aH, l, aI, e, N, cM, cN, cO, aJ, aK, cP, aL, cQ, aM, cR, cS int32
	var f, aN, aO, aP, cT, cU, aQ, aR, aS, O, cV, aT, al, am, aU, cW int32
	var an, P, Q, R, aV, S, j, D, aW, g, p, h, cX, cY, aX, cZ int32
	var ao, aY, ap, aZ, a0, aq, ar, a1, a2, c0, c1, c2, as, a3, a4, a5 int32
	var a6, a7, a8, c3, a9, c4, ba, c5, c6, bb, t, bc, bd, c7, be, c8 int32
	var bf, c9, da, db, dc, bg, bh, bi, bj, d, T, bk, dd, de, bl, bm int32
	var U, bn, df, bo, at, bp, bq, E, dg, dh, di, dj, au, br, bs, dk int32
	var dl, dm, V, bt, av, bu, bv, aw, bw, F, G, bx, by, k, bz, bA int32
	var dn, ax, s, H, bB, do, dp, bC, bD, bE, bF, bG, c, i, bH, bI int32
	var bJ, bK, bL, bM, dq, dr, n, bN, bO, ay, az, bP, bQ, ds, dt, o int32
	var bR, aA, bS, bT, bU, du, dv, dw, dx, bV, bW, bX, bY, bZ, b0, b1 int32
	var q, b2, b3, dy, aB, dz, dA, b4, b5, aC, aD, aE, b6, b7, b8, dB int32
	var b9, ca, dC, dD, dE, W, cb, cc, cd, ce, X, Y, Z, aa, cf, u int32
	var ab, ac, ad, ae, af, ag, cg, ch, I, ci, cj, ck, cl, cm, cn, co int32
	var v, w, x, y, z, A, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, B, cB, C, ah, cC, cD, cE, J int32
	var dF int64
	_, _, _, _, _ = cL, cO, dj, dm, dE
	aF = 0
	cF = m.G0
	b = cF - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aF
	cG = m.G1
	dF = *(*int64)(unsafe.Add(a, uint32(cG)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == aF {
		goto x
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai < 0 {
		goto a
	}
	if ai == 0 {
		goto x
	}
	switch l2 {
	case 0:
		goto y
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = N + 10623
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N + 98896
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, N+98279, b+48)
	a = m.M
a:
	cE = m.G1
	Fn9771(m, cE+10600, 1206, cE+2156)
	a = m.M
	J = 0
c:
	m.G0 = b + 112
	return J
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if ah == 0 {
		J = C
		goto c
	}
	cC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cC {
		J = C
		goto c
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cD
	if cD != 0 {
		J = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	J = C
	goto c
b:
	cB = m.G1
	Fn9771(m, cB+10600, B, cB+2156)
	a = m.M
	C = aI
	goto i
X:
	cP = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[133])))
	cQ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aM == 0 {
		goto Y
	}
	cR = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	f = cR
Z:
	aN = 1207
	if f != 0 {
		goto aa
	}
	aO = 0
	al = aO
	am = aO
z:
	aU = 0
	v = al
	w = aN
	x = 0
	y = am
	z = aU
	A = aU
A:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto B
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	if v == 0 {
		goto j
	}
	cr = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cr {
		goto j
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cs
	if cs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if y == 0 {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ct {
		goto k
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cu
	if cu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if x == 0 {
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cv {
		goto l
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cw
	if cw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	if A == 0 {
		goto m
	}
	cx = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cx {
		goto m
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cy
	if cy != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	if z == 0 {
		B = w
		goto b
	}
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		B = w
		goto b
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		B = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	B = w
	goto b
ab:
	if r == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
n:
	aI = 0
	e = m.Env.PyList_New(m, aI)
	a = m.M
	if e != 0 {
		goto X
	}
	B = 1207
	goto b
x:
	if l2 != 1 {
		goto W
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	l = L
	goto n
y:
	ak = 0
	cH = m.G1
	cI = Fn9873(m, l3, l1+l2<<2, b+104, ak, b+100, l2, ai, cH+10623, ak)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cI < ak {
		goto ab
	}
	if l2 != 0 {
		l = r
		goto n
	}
	if r != 0 {
		l = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = K + 10623
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = K + 98896
	cJ = m.G10
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, K+98279, b+80)
	a = m.M
	goto a
V:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aj
	goto y
Y:
	cS = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	f = cS
	goto Z
d:
	aW = 0
	g = aW
	p = S
	h = aW
o:
	if D != 0 {
		goto ae
	}
	cX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cY = m.G20
	aX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if cX != cY {
		goto af
	}
	if aX <= p {
		goto e
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cZ+p<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aY < 1073741824 {
		a0 = aY
		aq = ao
		goto C
	}
	ar = ao
D:
	d = ar
	T = p + 1
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dd = m.G21
	if bk == dd {
		goto ah
	}
	de = m.G20
	if bk != de {
		goto ai
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bl != 2 {
		E = bl
		goto E
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bn {
		bo = bm
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bn + 1
	df = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bo = df
aj:
	at = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(at)))
	if bp <= 1073741823 {
		bv = U
		aw = at
		bw = bp
		goto F
	}
	F = U
	G = at
G:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bx {
		c = F
		i = G
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = by
	if by == 0 {
		bE = F
		bF = d
		bG = G
		goto H
	}
	c = F
	i = G
f:
	if h == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	if g == 0 {
		goto q
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bJ {
		goto q
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bK
	if bK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bL + 1
ak:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bM
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, dr, b+104, int32(-2147483647), bM)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto I
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ay = 1208
	az = 0
	if n == az {
		aD = ay
		goto r
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bP + 1
al:
	bQ = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	o = m.Env.PyObject_VectorcallMethod(m, dt, b+104, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto s
	}
	aA = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		bT = aA
		goto am
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bS {
		goto s
	}
	bT = bS
am:
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bU
	if bU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if o == 0 {
		aD = ay
		goto r
	}
	du = m.G31
	if o == du {
		goto J
	}
	dv = m.G30
	if o == dv {
		goto J
	}
	dw = m.G5
	if o != dw {
		goto an
	}
J:
	dx = m.G31
	bY = base.B2i32(o == dx)
ao:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bZ {
		goto K
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b0
	if b0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	if bY != 0 {
		g = i
		p = T
		h = c
		goto o
	}
	b1 = 1207
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q == 0 {
		aD = b1
		goto r
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = c
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b3 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = b3 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = i
	dy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if dy <= aB {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dz+aB<<2))) = q
	g = i
	p = T
	h = c
	goto o
L:
	if 1073741823 < an {
		S = P
		j = Q
		D = R
		goto d
	}
	aV = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		S = P
		j = Q
		D = R
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	S = P
	j = Q
	D = R
	goto d
as:
	cW = *(*int32)(unsafe.Add(a, uint32(f)))
	an = cW
	P = -1
	Q = O
	R = aT
	goto L
aa:
	aP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cT = m.G20
	if aP == cT {
		goto at
	}
	cU = m.G21
	if aP != cU {
		goto au
	}
at:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aQ <= 1073741823 {
		goto av
	}
	S = 0
	j = f
	D = 0
	goto d
au:
	O = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if O != 0 {
		goto aw
	}
	al = f
	am = 0
	goto z
av:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	aS = 0
	an = aR
	P = aS
	Q = f
	R = aS
	goto L
aw:
	cV = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cV)+112))
	if aT != 0 {
		goto as
	}
	al = f
	am = O
	goto z
M:
	if I == 0 {
		goto t
	}
	cn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cn {
		goto t
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = co
	if co != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
t:
	v = ci
	w = cm
	x = cj
	y = j
	z = ck
	A = cl
	goto A
g:
	cg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cg {
		goto N
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ch
	if ch != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
N:
	I = ac
	ci = ab
	cj = ad
	ck = ae
	cl = af
	cm = ag
	goto M
u:
	cf = 1207
	if h == 0 {
		I = g
		ci = X
		cj = Y
		ck = Z
		cl = aa
		cm = cf
		goto M
	}
	u = h
	ab = X
	ac = g
	ad = Y
	ae = Z
	af = aa
	ag = cf
	goto g
O:
	X = 0
	Y = cc
	Z = cd
	aa = ce
	goto u
h:
	cb = 0
	X = d
	Y = cb
	Z = cb
	aa = W
	goto u
P:
	b7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b7 {
		goto Q
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b8
	if b8 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	dB = Fn9908(m)
	a = m.M
	if dB != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b6
	b9 = m.G1
	if s != 0 {
		goto ay
	}
	ca = 24710
az:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b9 + ca
	dC = m.G25
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, b9+49421, b+32)
	a = m.M
ax:
	cc = s
	cd = 0
	ce = 0
	goto O
aA:
	aE = 0
	u = c
	ab = aE
	ac = i
	ad = az
	ae = aE
	af = aE
	ag = aD
	goto g
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto R
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
R:
	if h == 0 {
		goto v
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if g == 0 {
		goto w
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	c3 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[133])))
	c4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if ba == 0 {
		goto aB
	}
	c5 = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, l, a9, e)
	a = m.M
	bb = c5
aC:
	t = 0
	if bb < t {
		v = t
		w = aN
		x = t
		y = t
		z = t
		A = t
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto S
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	c7 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[125])))
	c8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bf == 0 {
		goto aD
	}
	c9 = m.G5
	da = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, l, be, c9)
	a = m.M
	bg = da
aE:
	if 0 <= bg {
		goto aF
	}
	B = 1209
	goto b
ae:
	a1 = m.T0[D].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if a1 != 0 {
		d = a1
		T = p
		goto ag
	}
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto e
	}
	c0 = m.G22
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = Fn9795(m, a2, c1)
	a = m.M
	if c2 != 0 {
		goto aG
	}
	as = 0
	cc = as
	cd = as
	ce = as
	goto O
C:
	*(*int32)(unsafe.Add(a, uint32(aq))) = a0 + 1
	ar = aq
	goto D
af:
	if aX <= p {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j+16+p<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aZ {
		ar = ap
		goto D
	}
	a0 = aZ
	aq = ap
	goto C
aG:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aB:
	c6 = m.Env.PyObject_SetAttr(m, l, a9, e)
	a = m.M
	bb = c6
	goto aC
aD:
	db = m.G5
	dc = m.Env.PyObject_SetAttr(m, l, be, db)
	a = m.M
	bg = dc
	goto aE
aF:
	bh = m.G5
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < bi {
		C = bh
		goto i
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = bi + 1
	C = bj
	goto i
H:
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
	c = bE
	i = bG
	goto f
ai:
	k = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if k != 0 {
		goto aH
	}
	W = 0
	goto h
F:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bw + 1
	F = bv
	G = aw
	goto G
aI:
	V = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bt = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bt {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bt + 1
aJ:
	av = *(*int32)(unsafe.Add(a, uint32(d)+20))
	bu = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741824 <= bu {
		F = V
		G = av
		goto G
	}
	bv = V
	aw = av
	bw = bu
	goto F
E:
	if E < 3 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dg = m.G1
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+98363, b)
	a = m.M
	W = 0
	goto h
ah:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bq == 2 {
		goto aI
	}
	E = bq
	goto E
aK:
	au = 0
	if E < au {
		W = au
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
	br = m.G1
	if E == 1 {
		goto aL
	}
	bs = 24710
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = br + bs
	dk = m.G25
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, br+49421, b+16)
	a = m.M
	W = au
	goto h
aL:
	bs = 98896
	goto aM
aH:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto T
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	dn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(dn)+112))
	s = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if s == 0 {
		b6 = 0
		goto P
	}
	H = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	if H == 0 {
		b6 = 1
		goto P
	}
	bB = 0
	do = m.T0[ax].(func(*base.Module, int32) int32)(m, k)
	a = m.M
	dp = Fn9907(m, do, 2)
	a = m.M
	if !(bB <= dp) {
		X = bB
		Y = s
		Z = k
		aa = H
		goto u
	}
	bC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bC {
		c = s
		i = H
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bD
	if bD != 0 {
		c = s
		i = H
		goto f
	}
	bE = s
	bF = k
	bG = H
	goto H
r:
	goto aA
an:
	bV = 0
	bW = m.Env.PyObject_IsTrue(m, o)
	a = m.M
	if bV <= bW {
		bY = bW
		goto ao
	}
	bX = 0
	u = c
	ab = o
	ac = i
	ad = bX
	ae = bV
	af = bX
	ag = ay
	goto g
ar:
	dA = m.Env.PyList_Append(m, e, q)
	a = m.M
	b4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < b4 {
		goto U
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b5
	if b5 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aC = 0
	if dA == aC {
		g = i
		p = T
		h = c
		goto o
	}
	u = c
	ab = q
	ac = i
	ad = az
	ae = aC
	af = aC
	ag = b1
	goto g
ay:
	ca = 98896
	goto az
}
