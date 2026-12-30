//go:build !arm64 && !amd64

package p80

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p79"
	"unsafe"
)

func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, ch, b, ax, Z, aa, ay, ab, az, ac, aA, ad, ci, cj, aB, ck int32
	var aC, cl, aD, E, cm, ae, cn, F, aE, af, ag, aF, ah, aG, co, aH int32
	var cp, aI, t, cq, aJ, aK, cr, cs, ct, u, l, aL, d, aM, cu, ai int32
	var cv, v, aN, aO, cw, cx, cy, aP, n, cz, cA, G, p, aQ, aR, aS int32
	var aT, cB, cC, aU, cD, aj, cE, aV, aW, q, w, x, aX, aY, c, aZ int32
	var a0, a1, a2, a3, a4, H, a5, a6, cF, a7, cG, a8, cH, cI, j, I int32
	var cJ, cK, cL, cM, a9, ba, bb, bc, cN, cO, cP, cQ, bd, be, bf, J int32
	var bg, bh, ak, bi, bj, cR, bk, cS, bl, cT, cU, k, cV, cW, cX, cY int32
	var bm, bn, bo, bp, bq, cZ, c0, br, h, bs, bt, c1, c2, c3, c4, bu int32
	var K, bv, bw, al, bx, by, bz, bA, o, bB, c5, am, c6, y, bC, bD int32
	var c7, c8, c9, bE, i, bF, da, db, z, bG, bH, dc, dd, an, ao, bI int32
	var bJ, bK, bL, bM, A, s, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var bX, ap, aq, ar, as, bY, e, f, g, bZ, at, au, L, de, N, av int32
	var O, aw, b0, B, C, P, Q, b1, b2, r, R, b3, b4, S, b5, b6 int32
	var T, b7, b8, b9, U, df, dg, dh, V, ca, cb, W, cc, cd, X, ce int32
	var cf, cg, D int32
	var di, dj int64
	_, _, _ = cq, ct, dh
	Y = 0
	ch = m.G0
	b = ch - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ax = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dj
	if l3 == Y {
		goto p
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto e
	}
	if Z == 0 {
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
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 76106
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30144
	cq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aJ = t + 6181
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 2 {
		goto Z
	}
	aK = 3
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, t+122397, b)
	a = m.M
c:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if W == 0 {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cc {
		goto f
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cd
	if cd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
f:
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X == 0 {
		goto g
	}
	ce = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ce {
		goto g
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = cf
	if cf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
g:
	cg = m.G1
	Fn388(m, cg+76038, 970, cg+2351)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if V == 0 {
		goto c
	}
	ca = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ca {
		goto c
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cb
	if cb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 76106
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 30144
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, U+122397, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aL + 1
ab:
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aM = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[2])))
	ai = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[3])))
	cv = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cu, ai, cv)
	a = m.M
	if v == 0 {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		n = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aN + 1
	n = v
u:
	cz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cA = m.G43
	if cz != cA {
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = *(*int32)(unsafe.Add(a, uint32(n)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ + 1
ae:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
af:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	cB = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cB
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	cC = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[4])))
	if aU == 0 {
		goto ag
	}
	aW = b + 64
	q = aU
	w = G
	x = p
	aX = 2
ah:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aY + 1
ai:
	c = m.Env.PyObject_Vectorcall(m, w, aW, aX, q)
	a = m.M
	if x == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto w
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	H = 0
	if c == H {
		bY = H
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	cF = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[5])))
	cG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a8 == 0 {
		goto aj
	}
	cH = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, d, a7)
	a = m.M
	j = cH
ak:
	I = 981
	if j == 0 {
		e = c
		f = H
		g = I
		goto a
	}
	cJ = m.G31
	if j == cJ {
		goto A
	}
	cK = m.G30
	if j == cK {
		goto A
	}
	cL = m.G5
	if j != cL {
		goto al
	}
A:
	cM = m.G31
	ba = base.B2i32(j == cM)
am:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if ba != 0 {
		goto C
	}
	cN = m.G31
	if c == cN {
		goto D
	}
	cO = m.G30
	if c == cO {
		goto D
	}
	cP = m.G5
	if c != cP {
		goto an
	}
D:
	cQ = m.G31
	bj = base.B2i32(c == cQ)
ao:
	if bj == 0 {
		goto E
	}
	cR = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[5])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if bl == 0 {
		goto ap
	}
	cT = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, c, bk)
	a = m.M
	k = cT
aq:
	if k != 0 {
		goto ar
	}
	e = c
	f = 0
	g = I
a:
	bZ = m.G1
	Fn388(m, bZ+76038, g, bZ+2351)
	a = m.M
	at = 0
	au = e
	L = f
as:
	if L == 0 {
		B = at
		C = au
		goto i
	}
	de = *(*int32)(unsafe.Add(a, uint32(L)))
	N = at
	av = L
	O = au
	aw = de
at:
	if 1073741823 < aw {
		B = N
		C = O
		goto i
	}
	b0 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = b0
	if b0 != 0 {
		B = N
		C = O
		goto i
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
	B = N
	C = O
i:
	if C == 0 {
		r = B
		goto j
	}
	P = B
	Q = C
au:
	b1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < b1 {
		r = P
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b2
	if b2 != 0 {
		r = P
		goto j
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	r = P
j:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b5 {
		goto l
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b6
	if b6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
l:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		D = r
		goto d
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b7 {
		D = r
		goto d
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b8
	if b8 != 0 {
		D = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	D = r
	goto d
p:
	switch l2 + -2 {
	case 0:
		af = Y
		goto F
	case 1:
		goto av
	default:
		goto W
	}
q:
	ad = 0
	ci = m.G1
	cj = Fn524(m, l3, l1+l2<<2, b+64, ad, b+80, l2, Z, ci+76106, ad)
	a = m.M
	if cj < ad {
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aB != 0 {
		E = aB
		goto aw
	}
	ck = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < aC {
		goto ax
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = aC + 1
ax:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	E = aD
aw:
	if 1 < uint32(l2) {
		u = E
		goto b
	}
	cm = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if cm == 0 {
		b9 = l2
		goto t
	}
	ae = l2 + 1
	if ae == 2 {
		u = E
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+80+ae<<2)))
	if cn == 0 {
		b9 = ae
		goto t
	}
	u = E
	goto b
r:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	goto q
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	goto r
V:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	goto s
F:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aF {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aF + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aG {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aG + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	if af != 0 {
		u = af
		goto b
	}
	co = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aH {
		goto aD
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH + 1
aD:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	u = aI
	goto b
av:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aE {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aE + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	af = F
	goto F
X:
	aJ = t + 7131
	goto Y
Z:
	aK = 2
	goto aa
y:
	e = l
	f = bY
	g = 978
	goto a
m:
	bY = 0
	goto y
ac:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto aF
	}
	cw = m.G11
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aO, cx)
	a = m.M
	if cy == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	aP = Fn410(m, ai)
	a = m.M
	if aP == 0 {
		goto m
	}
	n = aP
	goto u
n:
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	e = aq
	f = ar
	g = as
	goto a
G:
	bB = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	am = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[6])))
	c6 = *(*int32)(unsafe.Add(a, uint32(am)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, c5, am, c6)
	a = m.M
	if y == 0 {
		goto aG
	}
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		i = y
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bC + 1
	i = y
H:
	bF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bF {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bF + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	z = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), int32(0))
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto I
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	if z == 0 {
		goto aI
	}
	dc = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dd = m.G43
	if dc == dd {
		goto aJ
	}
	bM = b + 68
	A = i
	s = 0
	bN = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	bO = Fn399(m, A, bM, bN)
	a = m.M
	if s == 0 {
		goto o
	}
	bP = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bP {
		goto o
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bQ
	if bQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	bR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bR {
		goto J
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bS
	if bS != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	bT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bT {
		goto K
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bU
	if bU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
K:
	if bO != 0 {
		at = bO
		au = c
		L = o
		goto as
	}
	e = c
	f = o
	g = 986
	goto a
E:
	o = 0
	goto G
L:
	if by != 0 {
		goto aL
	}
	o = h
	goto G
M:
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		e = c
		f = H
		g = I
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	al = 0
	bx = 981
	if bw == al {
		ap = K
		aq = c
		ar = al
		as = bx
		goto n
	}
	e = c
	f = al
	g = bx
	goto a
C:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bq + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	br = 0
	h = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483645), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto N
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bt
	if bt != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
N:
	if h != 0 {
		goto aN
	}
	e = c
	f = br
	g = 982
	goto a
O:
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	ak = 0
	bi = 978
	if bh == ak {
		ap = J
		aq = l
		ar = ak
		as = bi
		goto n
	}
	e = l
	f = ak
	g = bi
	goto a
ag:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < be {
		goto P
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bf
	if bf != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
P:
	J = G
	goto O
ad:
	cD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aj
	cE = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[4])))
	if aV == aj {
		J = n
		goto O
	}
	aW = b + 68
	q = aV
	w = n
	x = aj
	aX = -2147483647
	goto ah
aj:
	cI = m.Env.PyObject_GetAttr(m, d, a7)
	a = m.M
	j = cI
	goto ak
al:
	a9 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if a9 < 0 {
		K = j
		goto M
	}
	ba = a9
	goto am
an:
	bd = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bd {
		bj = bd
		goto ao
	}
	e = c
	f = 0
	g = I
	goto a
ap:
	cU = m.Env.PyObject_GetAttr(m, c, bk)
	a = m.M
	k = cU
	goto aq
ar:
	cV = m.G31
	if k == cV {
		goto Q
	}
	cW = m.G30
	if k == cW {
		goto Q
	}
	cX = m.G5
	if k != cX {
		goto aO
	}
Q:
	cY = m.G31
	bn = base.B2i32(k == cY)
aP:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto R
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	if bn == 0 {
		goto E
	}
	goto C
aO:
	bm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if bm < 0 {
		K = k
		goto M
	}
	bn = bm
	goto aP
aN:
	c1 = m.G31
	if h == c1 {
		goto S
	}
	c2 = m.G30
	if h == c2 {
		goto S
	}
	c3 = m.G5
	if h != c3 {
		goto aQ
	}
S:
	c4 = m.G31
	by = base.B2i32(h == c4)
	goto L
aQ:
	bu = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= bu {
		by = bu
		goto L
	}
	e = c
	f = h
	g = 983
	goto a
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(bz <= 1073741823) {
		P = h
		Q = c
		goto au
	}
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	N = h
	av = h
	O = c
	aw = bA
	goto at
aG:
	bD = m.Env.PyErr_Occurred(m)
	a = m.M
	if bD == 0 {
		goto T
	}
	c7 = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bD, c8)
	a = m.M
	if c9 != 0 {
		goto aR
	}
	e = c
	f = o
	g = 986
	goto a
T:
	bE = Fn410(m, am)
	a = m.M
	if bE != 0 {
		i = bE
		goto H
	}
	e = c
	f = o
	g = 986
	goto a
aR:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto T
aI:
	bV = *(*int32)(unsafe.Add(a, uint32(i)))
	if bV <= 1073741823 {
		goto aS
	}
	e = c
	f = o
	g = 986
	goto a
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bI {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bI + 1
aT:
	bJ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bJ {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bJ + 1
aU:
	bK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bK {
		goto U
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bL
	if bL != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	bM = b + 64
	A = an
	s = ao
	bN = 2
	goto aK
aS:
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bW
	bX = 986
	if bW != 0 {
		e = c
		f = o
		g = bX
		goto a
	}
	ap = i
	aq = c
	ar = o
	as = bX
	goto n
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cj, b, ar, ck, Y, Z, as, aa, at, ab, cl, cm, au, cn, av, co int32
	var aw, ac, cp, J, cq, cr, cs, K, ax, ay, L, az, ad, ae, aA, ct int32
	var aB, cu, aC, f, c, aD, cv, aE, cw, aF, cx, y, cy, aG, aH, aI int32
	var cz, cA, cB, N, aJ, aK, aL, cC, l, aM, cD, cE, cF, cG, aN, aO int32
	var aP, aQ, aR, aS, cH, s, aT, cI, cJ, j, aU, aV, aW, aX, aY, cK int32
	var cL, cM, cN, aZ, a0, a1, a2, d, cO, a3, cP, af, cQ, B, a4, a5 int32
	var cR, cS, cT, cU, cV, a6, n, cW, cX, ag, ah, a7, a8, a9, ba, C int32
	var z, bb, bc, bd, be, bf, bg, bh, bi, cY, cZ, bj, c0, bk, c1, e int32
	var c2, c3, c4, c5, bl, bm, c6, bn, c7, bo, c8, c9, q, bp, da, ai int32
	var db, D, bq, br, dc, dd, de, bs, t, bt, bu, bv, bw, bx, by, bz int32
	var df, dg, E, bA, bB, bC, bD, bE, dh, aj, di, F, bF, bG, dj, dk int32
	var dl, bH, o, dm, dn, ak, al, bI, bJ, bK, bL, bM, G, A, bN, H int32
	var bO, bP, bQ, bR, bS, bT, bU, g, bV, do, dp, bW, bX, bY, bZ, b0 int32
	var b1, b2, b3, b4, b5, b6, O, P, Q, R, S, b7, b8, u, v, w int32
	var x, b9, ca, k, h, i, cb, am, an, ao, T, dq, ap, U, V, aq int32
	var cc, p, r, cd, ce, W, cf, cg, X, ch, ci, I int32
	var dr int64
	_, _, _ = cs, cy, cB
	cj = m.G0
	b = cj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ar = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	dr = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	if l3 == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto h
	}
	if Y == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 104019
	cy = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto W
	}
	aG = y + 6181
X:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	if l2 < 1 {
		goto Y
	}
	aH = 2
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aH
	if l2 < 1 {
		goto aa
	}
	aI = y + 30144
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aI
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, y+122397, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	aL = m.G1
	Fn388(m, aL+104000, 1159, aL+2351)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
p:
	if l != 0 {
		goto ac
	}
	aM = m.G1
	Fn388(m, aM+104000, 1164, aM+2351)
	a = m.M
	p = 0
	r = f
c:
	cd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cd {
		goto q
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ce
	if ce != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if W == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
j:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X == 0 {
		I = p
		goto e
	}
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		I = p
		goto e
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		I = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	I = p
	goto e
ad:
	cC = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	l = cC
	goto p
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
ae:
	cv = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[5])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aF == 0 {
		goto ad
	}
	cx = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	l = cx
	goto p
m:
	switch l2 + -1 {
	case 0:
		ad = 0
		goto r
	case 1:
		goto af
	default:
		goto V
	}
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
n:
	ab = 0
	cl = m.G1
	cm = Fn524(m, l3, l1+l2<<2, b+56, ab, b+72, l2, Y, cl+104019, ab)
	a = m.M
	if cm < ab {
		goto h
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if au != 0 {
		ac = au
		goto ag
	}
	cn = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < av {
		goto ah
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = av + 1
ah:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	ac = aw
ag:
	if l2 != 0 {
		f = ac
		goto f
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cp != 0 {
		f = ac
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 104019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 122975
	cq = m.G10
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, J+122397, b+32)
	a = m.M
	goto h
o:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	goto n
U:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto o
r:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	if ad != 0 {
		f = ad
		goto f
	}
	ct = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < aB {
		goto al
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = aB + 1
al:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aC
	f = aC
	goto f
af:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ad = L
	goto r
W:
	aG = y + 7131
	goto X
Y:
	aH = 1
	goto Z
aa:
	aI = y + 122975
	goto ab
ac:
	cD = m.G31
	if l == cD {
		goto s
	}
	cE = m.G30
	if l == cE {
		goto s
	}
	cF = m.G5
	if l != cF {
		goto an
	}
s:
	cG = m.G31
	aP = base.B2i32(l == cG)
ao:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	if aP != 0 {
		goto ap
	}
	d = 0
aq:
	cO = m.G5
	if f != cO {
		e = f
		goto u
	}
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	af = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[13])))
	cQ = *(*int32)(unsafe.Add(a, uint32(af)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cP, af, cQ)
	a = m.M
	if B == 0 {
		goto ar
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		n = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a4 + 1
	n = B
v:
	cW = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cX = m.G43
	if cW == cX {
		goto as
	}
	C = n
	z = 0
	bb = b + 60
	bc = -2147483648
at:
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = z
	be = Fn399(m, C, bb, bc)
	a = m.M
	if z == bd {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto w
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	cY = m.G5
	if be != 0 {
		goto au
	}
	k = 1170
	h = cY
	i = d
a:
	cb = m.G1
	Fn388(m, cb+104000, k, cb+2351)
	a = m.M
	am = 0
	if i == am {
		p = am
		r = h
		goto c
	}
	an = am
	ao = h
	T = i
x:
	dq = *(*int32)(unsafe.Add(a, uint32(T)))
	ap = dq
	U = an
	V = ao
	aq = T
av:
	if 1073741823 < ap {
		p = U
		r = V
		goto c
	}
	cc = ap + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cc
	if cc != 0 {
		p = U
		r = V
		goto c
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
	p = U
	r = V
	goto c
g:
	if x == 0 {
		k = u
		h = v
		i = w
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b9 {
		k = u
		h = v
		i = w
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ca
	if ca != 0 {
		k = u
		h = v
		i = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	k = u
	h = v
	i = w
	goto a
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b7 {
		u = P
		v = Q
		w = R
		x = S
		goto g
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b8
	if b8 != 0 {
		u = P
		v = Q
		w = R
		x = S
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	u = P
	v = Q
	w = R
	x = S
	goto g
z:
	O = b3
	P = b4
	Q = b5
	R = b6
	S = 0
	goto y
an:
	aN = 0
	aO = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if aN <= aO {
		aP = aO
		goto ao
	}
	b3 = l
	b4 = 1164
	b5 = f
	b6 = aN
	goto z
A:
	b3 = q
	b4 = 1172
	b5 = e
	b6 = d
	goto z
B:
	b2 = m.G1
	Fn388(m, b2+104000, bZ, b2+2351)
	a = m.M
	an = 0
	ao = b0
	T = b1
	goto x
ap:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	cH = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[11])))
	if s != 0 {
		goto ax
	}
	aY = c
ay:
	u = 1165
	v = f
	w = 0
	x = aY
	goto g
az:
	cK = m.G31
	if j == cK {
		goto C
	}
	cL = m.G30
	if j == cL {
		goto C
	}
	cM = m.G5
	if j != cM {
		goto aA
	}
C:
	cN = m.G31
	a0 = base.B2i32(j == cN)
aB:
	if a0 == 0 {
		d = j
		goto aq
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 <= 1073741823 {
		goto aC
	}
	p = j
	r = f
	goto c
ax:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aT + 1
aD:
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[8])))
	j = m.Env.PyObject_VectorcallMethod(m, cJ, b+56, int32(-2147483647), s)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
E:
	if j != 0 {
		goto az
	}
	aY = 0
	goto ay
aA:
	aZ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= aZ {
		a0 = aZ
		goto aB
	}
	bZ = 1166
	b0 = f
	b1 = j
	goto B
aC:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	ap = a2
	U = j
	V = f
	aq = j
	goto av
u:
	c2 = m.G31
	if c == c2 {
		goto F
	}
	c3 = m.G30
	if c == c3 {
		goto F
	}
	c4 = m.G5
	if c != c4 {
		goto aE
	}
F:
	c5 = m.G31
	bm = base.B2i32(c == c5)
aF:
	if bm != 0 {
		goto G
	}
	c6 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[14])))
	c7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bo == 0 {
		goto aG
	}
	c8 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, e, bn)
	a = m.M
	q = c8
aH:
	if q != 0 {
		goto aI
	}
	k = 1172
	h = e
	i = d
	goto a
ar:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto H
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.G5
	cU = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cU != 0 {
		goto aJ
	}
	k = 1170
	h = cT
	i = d
	goto a
H:
	cV = m.G5
	a6 = Fn410(m, af)
	a = m.M
	if a6 != 0 {
		n = a6
		goto v
	}
	k = 1170
	h = cV
	i = d
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
as:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a7 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a7 + 1
aK:
	a8 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a8 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a8 + 1
aL:
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	C = ag
	z = ah
	bb = b + 56
	bc = 1
	goto at
au:
	cZ = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < bj {
		goto J
	}
	c0 = m.G5
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = bk
	if bk != 0 {
		goto J
	}
	c1 = m.G5
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
J:
	e = be
	goto u
aE:
	bl = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bl {
		bm = bl
		goto aF
	}
	k = 1172
	h = e
	i = d
	goto a
b:
	bV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bV {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bV + 1
aM:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	do = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	bW = m.Env.PyObject_VectorcallMethod(m, dp, b+56, int32(-2147483646), int32(0))
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		goto K
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	if bW == 0 {
		goto aN
	}
	an = bW
	ao = e
	T = g
	goto x
L:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bU
	goto b
G:
	bE = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[2])))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	di = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, dh, aj, di)
	a = m.M
	if F == 0 {
		goto aO
	}
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bF {
		o = F
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bF + 1
	o = F
M:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dn = m.G43
	if dm == dn {
		goto aP
	}
	bM = b + 60
	G = o
	A = 0
	bN = -2147483647
aQ:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	H = Fn399(m, G, bM, bN)
	a = m.M
	if A == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	bQ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bQ {
		goto N
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bR
	if bR != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
N:
	if H != 0 {
		goto aR
	}
	k = 1176
	h = e
	i = d
	goto a
aG:
	c9 = m.Env.PyObject_GetAttr(m, e, bn)
	a = m.M
	q = c9
	goto aH
aI:
	bp = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[2])))
	ai = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[15])))
	db = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, da, ai, db)
	a = m.M
	if D == 0 {
		goto aS
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		t = D
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bq + 1
	t = D
O:
	bt = Fn630(m, q, t)
	a = m.M
	if 0 <= bt {
		goto aT
	}
	O = q
	P = 1172
	Q = e
	R = d
	S = t
	goto y
aS:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aU
	}
	dc = m.G11
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_GivenExceptionMatches(m, br, dd)
	a = m.M
	if de == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aU:
	bs = Fn410(m, ai)
	a = m.M
	if bs == 0 {
		goto A
	}
	t = bs
	goto O
aT:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto P
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bw = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bw {
		goto Q
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bx
	if bx != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	if bt == 0 {
		goto G
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = by + 1
aV:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bz
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	E = m.Env.PyObject_VectorcallMethod(m, dg, b+56, int32(-2147483647), bz)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	if E == 0 {
		k = 1174
		h = e
		i = d
		goto a
	}
	if d == 0 {
		g = E
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		g = E
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD == 0 {
		bU = E
		goto L
	}
	g = E
	goto b
aO:
	bG = m.Env.PyErr_Occurred(m)
	a = m.M
	if bG == 0 {
		goto S
	}
	dj = m.G11
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	dl = m.Env.PyErr_GivenExceptionMatches(m, bG, dk)
	a = m.M
	if dl != 0 {
		goto aW
	}
	k = 1176
	h = e
	i = d
	goto a
S:
	bH = Fn410(m, aj)
	a = m.M
	if bH != 0 {
		o = bH
		goto M
	}
	k = 1176
	h = e
	i = d
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto S
aP:
	ak = *(*int32)(unsafe.Add(a, uint32(o)+8))
	al = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bI {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bI + 1
aX:
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bJ {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bJ + 1
aY:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
T:
	bM = b + 56
	G = ak
	A = al
	bN = 2
	goto aQ
aR:
	if d == 0 {
		g = H
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		g = H
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		g = H
		goto b
	}
	bU = H
	goto L
aN:
	bZ = 1178
	b0 = e
	b1 = g
	goto B
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bY, b, ah, bZ, P, Q, ai, R, aj, S, b0, b1, ak, b2, al, b3 int32
	var am, T, b4, E, b5, b6, b7, F, an, ao, G, ap, U, V, aq, b8 int32
	var ar, b9, as, f, e, at, au, ca, r, av, cb, cc, c, aw, ax, ay int32
	var az, aA, u, cd, aB, aC, aD, ce, cf, cg, H, aE, aF, aG, ch, ci int32
	var cj, ck, aH, aI, aJ, aK, cl, aL, cm, W, cn, w, aM, aN, co, cp int32
	var cq, cr, cs, aO, k, ct, cu, X, Y, aP, aQ, aR, aS, v, x, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, cv, cw, a1, cx, a2, cy, d, a3, a4 int32
	var cz, cA, g, a5, a6, cB, cC, cD, cE, a7, a8, a9, ba, bb, cF, Z int32
	var cG, y, bc, bd, cH, cI, cJ, be, cK, cL, cM, cN, bf, bg, bh, bi int32
	var bj, bk, cO, cP, z, aa, cQ, cR, cS, bl, bm, bn, bo, bp, cT, cU int32
	var l, bq, br, cV, cW, A, bs, bt, cX, cY, ab, ac, bu, bv, bw, bx int32
	var ad, B, by, bz, n, bA, bB, bC, bD, bE, bF, bG, cZ, c0, bH, bI int32
	var bJ, I, J, C, ae, bK, bL, bM, bN, h, i, j, bO, bP, bQ, s int32
	var p, t, c1, K, af, L, ag, bR, o, q, bS, bT, N, bU, bV, O int32
	var bW, bX, D int32
	var c2 int64
	_, _, _ = b7, cd, cg
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bZ
	c2 = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c2
	if l3 == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto g
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 92265
	cd = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	aB = u + 6181
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto W
	}
	aC = 2
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto Y
	}
	aD = u + 30144
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, u+122397, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aF
	if aF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aG = m.G1
	Fn388(m, aG+92246, 3388, aG+2351)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
c:
	bS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bU {
		goto i
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bV
	if bV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		D = o
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bW {
		D = o
		goto e
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bX
	if bX != 0 {
		D = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	D = o
	goto e
p:
	if 1073741823 < ag {
		o = K
		q = L
		goto c
	}
	bR = ag + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bR
	if bR != 0 {
		o = K
		q = L
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	o = K
	q = L
	goto c
b:
	c1 = *(*int32)(unsafe.Add(a, uint32(p)))
	K = s
	af = p
	L = t
	ag = c1
	goto p
q:
	s = 0
	p = bP
	t = bQ
	goto b
a:
	bO = m.G1
	Fn388(m, bO+92246, h, bO+2351)
	a = m.M
	bP = i
	bQ = j
	goto q
aa:
	h = 3416
	i = n
	j = d
	goto a
j:
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto r
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	bM = m.G1
	Fn388(m, bM+92246, ae, bM+2351)
	a = m.M
	bN = 0
	if I != 0 {
		s = bN
		p = I
		t = J
		goto b
	}
	o = bN
	q = J
	goto c
s:
	if aI == 0 {
		goto ab
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ <= 1073741823 {
		goto ac
	}
	o = c
	q = f
	goto c
ad:
	I = 0
	J = f
	C = e
	ae = 3397
	goto j
ae:
	ch = m.G31
	if c == ch {
		goto t
	}
	ci = m.G30
	if c == ci {
		goto t
	}
	cj = m.G5
	if c != cj {
		goto af
	}
t:
	ck = m.G31
	aI = base.B2i32(c == ck)
	goto s
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ag:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	ca = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[11])))
	if r == 0 {
		goto ad
	}
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
ai:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[8])))
	c = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483647), r)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if c != 0 {
		goto ae
	}
	aA = m.G1
	Fn388(m, aA+92246, 3397, aA+2351)
	a = m.M
	o = 0
	q = f
	goto c
l:
	switch l2 + -1 {
	case 0:
		U = 0
		goto w
	case 1:
		goto aj
	default:
		goto T
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < an {
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ao
	if ao != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
m:
	S = 0
	b0 = m.G1
	b1 = Fn524(m, l3, l1+l2<<2, b+64, S, b+56, l2, P, b0+92265, S)
	a = m.M
	if b1 < S {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ak != 0 {
		T = ak
		goto ak
	}
	b2 = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < al {
		goto al
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = al + 1
al:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	T = am
ak:
	if l2 != 0 {
		f = T
		goto f
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b4 != 0 {
		f = T
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 92265
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 122975
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, E+122397, b+32)
	a = m.M
	goto g
n:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	goto m
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto n
w:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	if U != 0 {
		f = U
		goto f
	}
	b8 = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ar {
		goto ap
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ar + 1
ap:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	f = as
	goto f
aj:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	U = G
	goto w
U:
	aB = u + 7131
	goto V
W:
	aC = 1
	goto X
Y:
	aD = u + 122975
	goto Z
af:
	aH = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto s
	}
	h = 3398
	i = c
	j = f
	goto a
ab:
	cl = m.G5
	if f != cl {
		d = f
		goto x
	}
	aL = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	cn = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cm, W, cn)
	a = m.M
	if w == 0 {
		goto ar
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		k = w
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	k = w
y:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G43
	if ct == cu {
		goto as
	}
	v = 0
	x = k
	aT = b + 68
	aU = -2147483648
at:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	aW = Fn399(m, x, aT, aU)
	a = m.M
	if v == aV {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	cv = m.G5
	if aW != 0 {
		goto au
	}
	h = 3402
	i = c
	j = cv
	goto a
ac:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	K = c
	af = c
	L = f
	ag = aK
	goto p
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
av:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, cA, b+64, int32(-2147483647), a4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if g != 0 {
		goto aw
	}
	h = 3405
	i = c
	j = d
	goto a
ar:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto B
	}
	co = m.G11
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.G5
	cr = m.Env.PyErr_GivenExceptionMatches(m, aN, cp)
	a = m.M
	if cr != 0 {
		goto ax
	}
	h = 3402
	i = c
	j = cq
	goto a
B:
	cs = m.G5
	aO = Fn410(m, W)
	a = m.M
	if aO != 0 {
		k = aO
		goto y
	}
	h = 3402
	i = c
	j = cs
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
as:
	X = *(*int32)(unsafe.Add(a, uint32(k)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ay:
	aQ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aQ {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aQ + 1
az:
	aR = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	v = Y
	x = X
	aT = b + 64
	aU = 1
	goto at
au:
	cw = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a1 {
		goto D
	}
	cx = m.G5
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = a2
	if a2 != 0 {
		goto D
	}
	cy = m.G5
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
D:
	d = aW
	goto x
aw:
	cB = m.G31
	if g == cB {
		goto E
	}
	cC = m.G30
	if g == cC {
		goto E
	}
	cD = m.G5
	if g != cD {
		goto aA
	}
E:
	cE = m.G31
	a8 = base.B2i32(g == cE)
aB:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	if a8 == 0 {
		goto aC
	}
	bb = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[19])))
	cG = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cF, Z, cG)
	a = m.M
	if y == 0 {
		goto aD
	}
	bc = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bc {
		s = y
		p = c
		t = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bc + 1
	s = y
	p = c
	t = d
	goto b
G:
	if bj != 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bk {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bk + 1
aF:
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[20])))
	z = Fn382(m, cP)
	a = m.M
	if z != 0 {
		goto aG
	}
	I = c
	J = d
	C = d
	ae = 3410
	goto j
aH:
	bg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bi = m.G1
	Fn388(m, bi+92246, 3405, bi+2351)
	a = m.M
	bP = c
	bQ = d
	goto q
aA:
	a7 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if a7 < 0 {
		goto aH
	}
	a8 = a7
	goto aB
aC:
	cK = m.G31
	if e == cK {
		goto I
	}
	cL = m.G30
	if e == cL {
		goto I
	}
	cM = m.G5
	if e != cM {
		goto aI
	}
I:
	cN = m.G31
	bj = base.B2i32(e == cN)
	goto G
aD:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bd, cI)
	a = m.M
	if cJ != 0 {
		goto aJ
	}
	h = 3406
	i = c
	j = d
	goto a
J:
	be = Fn410(m, Z)
	a = m.M
	if be != 0 {
		s = be
		p = c
		t = d
		goto b
	}
	h = 3406
	i = c
	j = d
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aI:
	bf = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bf {
		bj = bf
		goto G
	}
	h = 3409
	i = c
	j = d
	goto a
aE:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[6])))
	l = Fn382(m, cU)
	a = m.M
	if l != 0 {
		goto aK
	}
	h = 3415
	i = c
	j = d
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	aa = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bl = m.Env.PyObject_VectorcallMethod(m, cS, b+64, int32(-2147483644), int32(0))
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto K
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto L
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
L:
	if bl != 0 {
		s = bl
		p = c
		t = d
		goto b
	}
	h = 3410
	i = c
	j = d
	goto a
aK:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bq + 1
aL:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), br)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto M
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bt
	if bt != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	if A == 0 {
		I = c
		J = d
		C = l
		ae = 3415
		goto j
	}
	cX = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cY = m.G43
	if cX == cY {
		goto aM
	}
	ad = 0
	B = l
	by = b + 68
	bz = -2147483647
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	n = Fn399(m, B, by, bz)
	a = m.M
	Fn368(m, ad)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
N:
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bC {
		goto O
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bD
	if bD != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
O:
	if n != 0 {
		goto aO
	}
	h = 3415
	i = c
	j = d
	goto a
aM:
	ab = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(l)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bu {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bu + 1
aP:
	bv = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bv {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bv + 1
aQ:
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		goto P
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	ad = ac
	B = ab
	by = b + 64
	bz = 2
	goto aN
aO:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bE {
		goto Q
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bF
	if bF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bG {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bG + 1
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bH = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bI {
		goto R
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	if bJ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
R:
	if bH == 0 {
		goto aa
	}
	s = bH
	p = n
	t = d
	goto b
}
func Fn1546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, q, bM, E, F, Q, G, R, H, S, I, T, J, U, K int32
	var V, L, bN, bO, W, bP, X, bQ, Y, h, Z, bR, aa, bS, ab, i int32
	var ac, bT, ad, bU, ae, j, af, bV, ag, bW, ah, k, ai, bX, aj, bY int32
	var ak, l, bZ, N, b0, O, b1, b2, b3, b4, r, b5, al, am, b6, b7 int32
	var b8, an, s, b9, ca, cb, n, ao, cc, cd, ce, cf, cg, t, ap, aq int32
	var u, ar, as, v, at, au, w, av, aw, x, ax, ay, y, az, aA, z int32
	var aB, aC, A, aD, aE, aF, ch, g, c, ci, cj, ck, e, cl, aG, cm int32
	var aH, cn, co, f, B, aI, cp, cq, cr, aJ, aK, cs, ct, aL, aM, aN int32
	var cu, aO, cv, aP, cw, cx, cy, cz, aQ, aR, cA, aS, cB, aT, cC, cD int32
	var cE, cF, aU, cG, aV, cH, aW, cI, cJ, aX, cK, aY, cL, aZ, cM, cN int32
	var cO, cP, a0, cQ, a1, cR, a2, cS, cT, cU, cV, a3, cW, a4, cX, a5 int32
	var cY, cZ, a6, c0, a7, c1, a8, c2, c3, a9, c4, ba, c5, bb, c6, c7 int32
	var bc, c8, bd, c9, be, da, db, bf, dc, bg, dd, bh, de, df, bi, dg int32
	var bj, dh, bk, di, dj, bl, dk, bm, dl, bn, dm, dn, do, dp, bo, bp int32
	var bq, br, bs, bt, P, d, bu, o, bv, bw, p, bx, by, bz, bA, bB int32
	var bC, bD, bE, bF, bG, bH, bI, bJ, bK, C int32
	var D, dq, dr, ds, dt int64
	_, _, _, _, _ = b4, b5, b8, cb, cg
	bL = m.G0
	b = bL - 176
	m.G0 = b
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	q = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bM
	dq = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dt
	if l3 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	case 3:
		goto v
	case 4:
		goto w
	case 5:
		goto x
	case 6:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 30144
	b5 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	al = r + 6181
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	if l2 < 2 {
		goto K
	}
	am = 6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = am
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, r+122397, b)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if u == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if v == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if w == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if x == 0 {
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if y == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if z == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if A == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aF = m.G1
	Fn1370(m, aF+100348, 370, aF+2711)
	a = m.M
	C = 0
m:
	m.G0 = b + 176
	return C
M:
	ch = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+148))
	c = *(*int32)(unsafe.Add(a, uint32(b)+144))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[30])))
	if ci == 0 {
		goto c
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[31])))
	e = Fn1357(m, ck)
	a = m.M
	if e == 0 {
		goto e
	}
	cl = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[32])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aH == 0 {
		goto N
	}
	cn = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	f = cn
O:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto P
	}
	if 1073741823 < B {
		goto y
	}
	aI = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cp = m.Env.PyObject_IsInstance(m, g, f)
	a = m.M
	if cp != 0 {
		goto Q
	}
	cq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+84))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if cr&268435456 != 0 {
		goto c
	}
	cs = m.G23
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	aL = 0
	Fn1403(m, ct, aL, aL)
	a = m.M
e:
	bt = m.G1
	Fn1370(m, bt+100348, 383, bt+2711)
	a = m.M
	P = 0
	if c == P {
		p = P
		goto n
	}
	o = P
o:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		p = o
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		p = o
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = o
n:
	if g == 0 {
		goto p
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bx {
		goto p
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = by
	if by != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto A
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	bB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bB {
		goto B
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bC
	if bC != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto C
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	bF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bF {
		goto D
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bG
	if bG != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	bH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bH {
		goto E
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bI
	if bI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		C = p
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		C = p
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	C = p
	goto m
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if t == 0 {
		goto d
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto d
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
q:
	n = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if n != 0 {
		goto M
	}
	ao = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+120))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cd
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, ao+113406, b+48)
	a = m.M
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 30144
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, s+122397, b+64)
	a = m.M
	goto b
r:
	if uint32(l2+-7) < 4294967291 {
		goto H
	}
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 102489
	b1 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, O+113406, b+32)
	a = m.M
	goto b
s:
	L = 0
	bN = m.G1
	bO = Fn1495(m, l3, l1+l2<<2, b+96, L, b+144, l2, E, bN+102489, L)
	a = m.M
	if bO < L {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if W != 0 {
		h = W
		goto R
	}
	bP = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < X {
		goto S
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = X + 1
S:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = Y
	h = Y
R:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Z != 0 {
		i = Z
		goto T
	}
	bR = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aa {
		goto U
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aa + 1
U:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = ab
	i = ab
T:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ac != 0 {
		j = ac
		goto V
	}
	bT = m.G30
	ad = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ad {
		goto W
	}
	bU = m.G30
	*(*int32)(unsafe.Add(a, uint32(bU))) = ad + 1
W:
	ae = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = ae
	j = ae
V:
	af = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if af != 0 {
		k = af
		goto X
	}
	bV = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < ag {
		goto Y
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = ag + 1
Y:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = ah
	k = ah
X:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if ai != 0 {
		l = ai
		goto Z
	}
	bX = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aj {
		goto aa
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aj + 1
aa:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = ak
	l = ak
Z:
	if 2 <= uint32(l2) {
		goto q
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(b+144+l2<<2)))
	if bZ == 0 {
		an = l2
		goto F
	}
	N = l2 + 1
	if N == 2 {
		goto q
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b+144+N<<2)))
	if b0 != 0 {
		goto q
	}
	an = N
	goto F
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < V {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = V + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = U + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = J
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < T {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = T + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = I
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = H
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	R = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < R {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = R + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = G
	goto w
G:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = F
	goto x
I:
	al = r + 7131
	goto J
K:
	am = 2
	goto L
a:
	bu = m.G1
	Fn1370(m, bu+100348, d, bu+2711)
	a = m.M
	o = aR
	goto o
P:
	if 1073741823 < B {
		goto e
	}
	bs = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
c:
	cu = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[33])))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cv)+76))
	if aP == 0 {
		goto ah
	}
	cw = m.G5
	cx = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, cw)
	a = m.M
	aQ = cx
ai:
	aR = 0
	if aR <= aQ {
		goto aj
	}
	d = 384
	goto a
N:
	co = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	f = co
	goto O
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
ah:
	cy = m.G5
	cz = m.Env.PyObject_SetAttr(m, c, aO, cy)
	a = m.M
	aQ = cz
	goto ai
aj:
	cA = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[34])))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cB)+76))
	if aT == 0 {
		goto ak
	}
	cC = m.G30
	cD = m.T0[aT].(func(*base.Module, int32, int32, int32) int32)(m, c, aS, cC)
	a = m.M
	aU = cD
al:
	if 0 <= aU {
		goto am
	}
	d = 385
	goto a
ak:
	cE = m.G30
	cF = m.Env.PyObject_SetAttr(m, c, aS, cE)
	a = m.M
	aU = cF
	goto al
am:
	cG = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[35])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cH)+76))
	if aW == 0 {
		goto an
	}
	cI = m.T0[aW].(func(*base.Module, int32, int32, int32) int32)(m, c, aV, j)
	a = m.M
	aX = cI
ao:
	if 0 <= aX {
		goto ap
	}
	d = 386
	goto a
an:
	cJ = m.Env.PyObject_SetAttr(m, c, aV, j)
	a = m.M
	aX = cJ
	goto ao
ap:
	cK = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[36])))
	cL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+76))
	if aZ == 0 {
		goto aq
	}
	cM = m.G5
	cN = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, cM)
	a = m.M
	a0 = cN
ar:
	if 0 <= a0 {
		goto as
	}
	d = 387
	goto a
aq:
	cO = m.G5
	cP = m.Env.PyObject_SetAttr(m, c, aY, cO)
	a = m.M
	a0 = cP
	goto ar
as:
	cQ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[37])))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if a2 == 0 {
		goto at
	}
	cS = m.G5
	cT = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, cS)
	a = m.M
	a3 = cT
au:
	if 0 <= a3 {
		goto av
	}
	d = 388
	goto a
at:
	cU = m.G5
	cV = m.Env.PyObject_SetAttr(m, c, a1, cU)
	a = m.M
	a3 = cV
	goto au
av:
	cW = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[38])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cX)+76))
	if a5 == 0 {
		goto aw
	}
	cY = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, g)
	a = m.M
	a6 = cY
ax:
	if 0 <= a6 {
		goto ay
	}
	d = 389
	goto a
aw:
	cZ = m.Env.PyObject_SetAttr(m, c, a4, g)
	a = m.M
	a6 = cZ
	goto ax
ay:
	c0 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[39])))
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if a8 == 0 {
		goto az
	}
	c2 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, h)
	a = m.M
	a9 = c2
aA:
	if 0 <= a9 {
		goto aB
	}
	d = 390
	goto a
az:
	c3 = m.Env.PyObject_SetAttr(m, c, a7, h)
	a = m.M
	a9 = c3
	goto aA
aB:
	c4 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[40])))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bb == 0 {
		goto aC
	}
	c6 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, l)
	a = m.M
	bc = c6
aD:
	if 0 <= bc {
		goto aE
	}
	d = 391
	goto a
aC:
	c7 = m.Env.PyObject_SetAttr(m, c, ba, l)
	a = m.M
	bc = c7
	goto aD
aE:
	c8 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[41])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if be == 0 {
		goto aF
	}
	da = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = da
aG:
	if 0 <= bf {
		goto aH
	}
	d = 392
	goto a
aF:
	db = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = db
	goto aG
aH:
	dc = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[42])))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(dd)+76))
	if bh == 0 {
		goto aI
	}
	de = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, i)
	a = m.M
	bi = de
aJ:
	if 0 <= bi {
		goto aK
	}
	d = 393
	goto a
aI:
	df = m.Env.PyObject_SetAttr(m, c, bg, i)
	a = m.M
	bi = df
	goto aJ
aK:
	dg = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[43])))
	dh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dh)+76))
	if bk == 0 {
		goto aL
	}
	di = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, n)
	a = m.M
	bl = di
aM:
	if 0 <= bl {
		goto aN
	}
	d = 394
	goto a
aL:
	dj = m.Env.PyObject_SetAttr(m, c, bj, n)
	a = m.M
	bl = dj
	goto aM
aN:
	dk = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[44])))
	dl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if bn == 0 {
		goto aO
	}
	dm = m.G5
	dn = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, dm)
	a = m.M
	bo = dn
aP:
	if 0 <= bo {
		goto aQ
	}
	d = 395
	goto a
aO:
	do = m.G5
	dp = m.Env.PyObject_SetAttr(m, c, bm, do)
	a = m.M
	bo = dp
	goto aP
aQ:
	bp = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < bq {
		o = bp
		goto o
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = bq + 1
	o = br
	goto o
}
func Fn1605(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cB, b, aF, cC, U, aG, am, aH, an, aI, ao, cD, cE, ap, aJ, aq int32
	var aK, V, cF, cG, cH, ar, cI, cJ, aL, as, at, aM, cK, aN, aO, au int32
	var p, q, cL, cM, cN, cO, aP, av, e, aQ, cP, aR, cQ, aS, cR, cS int32
	var d, aT, cT, aU, cU, aV, cV, cW, g, aW, cX, aw, cY, F, aX, aY int32
	var cZ, c0, c1, aZ, r, c2, c3, c, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, a9, c4, ax, c5, G, ba, bb, c6, c7, c8, bc, s, bd, be, bf int32
	var bg, bh, c9, ay, da, H, bi, bj, db, dc, dd, bk, h, de, bl, df int32
	var bm, dg, dh, f, bn, bo, bp, di, az, dj, I, bq, br, dk, dl, dm int32
	var bs, i, dn, do, aA, aB, bt, bu, bv, bw, J, bx, t, by, k, bz int32
	var bA, bB, bC, bD, dp, dq, W, K, bE, bF, bG, bH, dr, bI, aC, ds int32
	var bJ, L, n, N, bK, bL, bM, X, bN, bO, bP, bQ, bR, bS, bT, bU int32
	var bV, bW, j, bX, bY, bZ, b0, aD, b1, b2, b3, b4, Y, b5, b6, b7 int32
	var Z, aa, ab, ac, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, u int32
	var v, w, x, y, z, A, B, cj, ck, O, P, Q, ad, ae, af, cl int32
	var cm, R, ag, cn, aE, C, D, E, co, cp, o, l, cq, cr, ah, cs int32
	var ct, ai, cu, cv, S, aj, dt, du, dv, ak, cw, cx, al, cy, cz, cA int32
	var T int32
	var dw int64
	_, _ = cH, dv
	cB = m.G0
	b = cB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aF = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	dw = *(*int64)(unsafe.Add(a, uint32(aF)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	if l3 == 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto c
	}
	if U == 0 {
		goto s
	}
	aG = l1 + l2<<2
	switch l2 {
	case 0:
		goto V
	case 1:
		goto t
	case 2:
		goto W
	default:
	}
X:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 79058
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = V + 30144
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, V+122397, b)
	a = m.M
d:
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al == 0 {
		goto k
	}
	cy = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cy {
		goto k
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cz
	if cz != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
k:
	cA = m.G1
	Fn1370(m, cA+79028, 1217, cA+2711)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
c:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak == 0 {
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cw {
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cx
	if cx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aj + 79058
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aj + 30144
	dt = m.G10
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, aj+122397, b+32)
	a = m.M
	goto c
Y:
	S = p + 2
	goto a
Z:
	S = p + 3
	goto a
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ + 1
aa:
	cP = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[47])))
	cQ = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if aS == 0 {
		goto ab
	}
	cR = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, av, aR)
	a = m.M
	d = cR
ac:
	if d == 0 {
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
ad:
	cT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[48])))
	cU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cU)+72))
	if aV == 0 {
		goto ae
	}
	cV = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, e, aU)
	a = m.M
	g = cV
af:
	if g == 0 {
		goto l
	}
	aW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	aw = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[50])))
	cY = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cX, aw, cY)
	a = m.M
	if F == 0 {
		goto ag
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		r = F
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aX + 1
	r = F
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, c3, b+64, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto z
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto u
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ah:
	a9 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[49])))
	ax = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[50])))
	c5 = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, c4, ax, c5)
	a = m.M
	if G == 0 {
		goto ai
	}
	ba = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ba {
		s = G
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ba + 1
	s = G
A:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bf = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	if c != s {
		goto aj
	}
	j = e
m:
	bX = *(*int32)(unsafe.Add(a, uint32(j)))
	if bX <= 1073741823 {
		goto ak
	}
	C = j
	D = c
	E = j
n:
	co = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < co {
		o = C
		l = E
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cp
	if cp != 0 {
		o = C
		l = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = C
	l = E
g:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto D
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ah == 0 {
		goto o
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cs {
		goto o
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ct
	if ct != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ai == 0 {
		T = l
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cu {
		T = l
		goto e
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cv
	if cv != 0 {
		T = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	T = l
	goto e
E:
	aL = (2 - l2) & 3
	if aL == 0 {
		au = l2
		goto al
	}
	as = l2
	at = b + 56 + l2<<2
	aM = aL
am:
	cK = *(*int32)(unsafe.Add(a, uint32(at)))
	if cK == 0 {
		S = as
		goto a
	}
	aN = as + 1
	aO = aM + -1
	if aO != 0 {
		as = aN
		at = at + 4
		aM = aO
		goto am
	}
	au = aN
al:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = au
	q = b + 56 + au<<2
an:
	cL = *(*int32)(unsafe.Add(a, uint32(q)))
	if cL == 0 {
		S = p
		goto a
	}
	cM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cM != 0 {
		goto ao
	}
	S = p + 1
	goto a
V:
	ar = 0
	cI = m.G1
	cJ = Fn1495(m, l3, aG, b+64, ar, b+56, l2, U, cI+79058, ar)
	a = m.M
	if cJ < ar {
		goto c
	}
	goto E
s:
	if l2 != 2 {
		goto X
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aq
	goto f
t:
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aI + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = an
	ao = 0
	cD = m.G1
	cE = Fn1495(m, l3, aG, b+64, ao, b+56, l2, U, cD+79058, ao)
	a = m.M
	if cE < ao {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto E
W:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = am
	goto t
ao:
	cN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cN == 0 {
		goto Y
	}
	cO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cO == 0 {
		goto Z
	}
	aP = p + 4
	if aP != 2 {
		p = aP
		q = q + 16
		goto an
	}
	goto f
ab:
	cS = m.Env.PyObject_GetAttr(m, av, aR)
	a = m.M
	d = cS
	goto ac
h:
	cn = m.G1
	Fn1370(m, cn+79028, ag, cn+2711)
	a = m.M
	aE = 0
	if R == aE {
		o = e
		l = aE
		goto g
	}
	C = e
	D = R
	E = aE
	goto n
F:
	cl = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cl {
		R = ad
		ag = af
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cm
	if cm != 0 {
		R = ad
		ag = af
		goto h
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	R = ad
	ag = af
	goto h
i:
	if P == 0 {
		R = O
		ag = Q
		goto h
	}
	ad = O
	ae = P
	af = Q
	goto F
j:
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		O = y
		P = A
		Q = B
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		O = y
		P = A
		Q = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	O = y
	P = A
	Q = B
	goto i
b:
	if v == 0 {
		O = u
		P = w
		Q = x
		goto i
	}
	y = u
	z = v
	A = w
	B = x
	goto j
G:
	u = cf
	v = cg
	w = ch
	x = ci
	goto b
H:
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
	cf = ca
	cg = cc
	ch = cd
	ci = ce
	goto G
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b8 {
		cf = c
		cg = aa
		ch = ab
		ci = ac
		goto G
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = b9
	if b9 != 0 {
		u = c
		v = aa
		w = ab
		x = ac
		goto b
	}
	ca = c
	cb = Z
	cc = aa
	cd = ab
	ce = ac
	goto H
J:
	b7 = 0
	Z = c
	aa = b7
	ab = b7
	ac = 1218
	goto I
K:
	y = c
	z = f
	A = 0
	B = 1219
	goto j
u:
	b6 = m.G1
	Fn1370(m, b6+79028, 1218, b6+2711)
	a = m.M
	o = e
	l = 0
	goto g
ae:
	cW = m.Env.PyObject_GetAttr(m, e, aU)
	a = m.M
	g = cW
	goto af
p:
	b5 = m.G1
	Fn1370(m, b5+79028, 1219, b5+2711)
	a = m.M
	C = e
	D = c
	E = 0
	goto n
l:
	bY = 1218
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b0 <= 1073741823 {
		goto at
	}
	u = bZ
	v = g
	w = 0
	x = bY
	goto b
ag:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto au
	}
	cZ = m.G11
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	c1 = m.Env.PyErr_GivenExceptionMatches(m, aY, c0)
	a = m.M
	if c1 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aZ = Fn1373(m, aw)
	a = m.M
	if aZ == 0 {
		goto l
	}
	r = aZ
	goto v
ai:
	bb = m.Env.PyErr_Occurred(m)
	a = m.M
	if bb == 0 {
		goto av
	}
	c6 = m.G11
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	c8 = m.Env.PyErr_GivenExceptionMatches(m, bb, c7)
	a = m.M
	if c8 == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bc = Fn1373(m, ax)
	a = m.M
	if bc == 0 {
		goto J
	}
	s = bc
	goto A
aw:
	Z = K
	aa = W
	ab = k
	ac = 1219
	goto I
aj:
	bh = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	ay = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	da = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c9, ay, da)
	a = m.M
	if H == 0 {
		goto ax
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		h = H
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bi + 1
	h = H
L:
	de = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[52])))
	df = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(df)+72))
	if bm == 0 {
		goto ay
	}
	dg = m.T0[bm].(func(*base.Module, int32, int32) int32)(m, h, bl)
	a = m.M
	f = dg
az:
	if f != 0 {
		goto aA
	}
	ad = c
	ae = h
	af = 1219
	goto F
ax:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto aB
	}
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bj, dc)
	a = m.M
	if dd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aB:
	bk = Fn1373(m, ay)
	a = m.M
	if bk == 0 {
		goto p
	}
	h = bk
	goto L
ay:
	dh = m.Env.PyObject_GetAttr(m, h, bl)
	a = m.M
	f = dh
	goto az
aA:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto M
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	bp = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[49])))
	az = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[53])))
	dj = *(*int32)(unsafe.Add(a, uint32(az)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, di, az, dj)
	a = m.M
	if I == 0 {
		goto aC
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		i = I
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bq + 1
	i = I
N:
	dn = *(*int32)(unsafe.Add(a, uint32(i)+4))
	do = m.G43
	if dn == do {
		goto aD
	}
	J = i
	bx = b + 68
	t = 0
	by = -2147483647
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	k = Fn1362(m, J, bx, by)
	a = m.M
	if t == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
O:
	bD = 1219
	if k != 0 {
		goto aF
	}
	y = c
	z = f
	A = 0
	B = bD
	goto j
aC:
	br = m.Env.PyErr_Occurred(m)
	a = m.M
	if br == 0 {
		goto aG
	}
	dk = m.G11
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, br, dl)
	a = m.M
	if dm == 0 {
		goto K
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bs = Fn1373(m, az)
	a = m.M
	if bs == 0 {
		goto K
	}
	i = bs
	goto N
aD:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < bt {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = bt + 1
aH:
	bu = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = bu + 1
aI:
	bv = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bv {
		goto P
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bw
	if bw != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
P:
	J = aA
	bx = b + 64
	t = aB
	by = 2
	goto aE
aF:
	dp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dq = m.G43
	if dp != dq {
		goto aJ
	}
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bE = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bE {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bE + 1
aK:
	bF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bF {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bF + 1
aL:
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bG {
		goto Q
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bH
	if bH != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	dr = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[54])))
	if bI == 0 {
		goto aw
	}
	L = K
	n = bI
	N = W
	bK = b + 64
	bL = 1
aM:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aN:
	X = m.Env.PyObject_Vectorcall(m, N, bK, bL, n)
	a = m.M
	if L == 0 {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto R
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bQ
	if bQ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
R:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bR {
		goto S
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bS
	if bS != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
S:
	bT = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bT {
		goto T
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bU
	if bU != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
T:
	if X == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bV {
		j = X
		goto m
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bW
	if bW != 0 {
		j = X
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = X
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	ds = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[54])))
	if bJ == aC {
		y = c
		z = f
		A = k
		B = bD
		goto j
	}
	L = aC
	n = bJ
	N = f
	bK = b + 68
	bL = -2147483648
	goto aM
ak:
	*(*int32)(unsafe.Add(a, uint32(j))) = bX + 1
	C = j
	D = c
	E = j
	goto n
at:
	aD = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		b2 = aD
		goto U
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b1 <= 1073741823 {
		b2 = b1
		goto U
	}
	u = bZ
	v = g
	w = 0
	x = bY
	goto b
U:
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b3
	b4 = 1218
	Y = 0
	if b3 != 0 {
		u = Y
		v = g
		w = Y
		x = b4
		goto b
	}
	ca = Y
	cb = d
	cc = g
	cd = Y
	ce = b4
	goto H
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aC, cv, b, cw, ak, al, aD, cx, cy, x, W, cz, cA, cB, X, aE int32
	var d, aF, cC, am, cD, O, aG, Y, cE, cF, cG, aH, aI, aJ, cH, cI int32
	var cJ, aK, aL, i, cK, aM, cL, aN, cM, cN, j, an, aO, aP, cO, cP int32
	var ao, ap, aQ, aR, aS, aT, P, aU, J, aV, aW, y, aX, aY, aZ, a0 int32
	var cQ, a1, cR, a2, cS, cT, a3, a4, a5, a6, a7, cU, aq, cV, Q, a8 int32
	var a9, cW, cX, cY, ba, k, cZ, bb, c0, bc, c1, c2, c, K, bd, be int32
	var bf, c3, ar, c4, R, bg, bh, c5, c6, c7, bi, f, c8, c9, bj, bk int32
	var bl, da, Z, as, bm, r, db, dc, h, bn, bo, dd, bp, de, df, bq int32
	var dg, dh, di, dj, br, bs, z, bt, bu, bv, bw, dk, bx, dl, by, dm int32
	var dn, bz, bA, bB, bC, bD, do, at, dp, S, bE, bF, dq, dr, ds, bG int32
	var l, dt, bH, du, bI, dv, dw, e, bJ, bK, dx, bL, dy, bM, dz, dA int32
	var n, aa, au, bN, s, dB, bO, dC, bP, dD, dE, A, dF, dG, dH, bQ int32
	var bR, dI, dJ, av, aw, bS, bT, bU, bV, L, T, bW, bX, ab, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, o, p, q, cb, cc int32
	var U, ac, ad, cd, ce, cf, ae, cg, ch, ci, cj, B, C, D, E, F int32
	var ck, cl, ax, ay, az, aA, aB, t, u, v, w, af, ag, ah, ai, cm int32
	var cn, G, H, I, co, cp, cq, cr, g, cs, N, aj, ct, cu, V int32
	var dK int64
	_, _ = cB, cG
	aC = 0
	cv = m.G0
	b = cv - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aC
	cw = m.G1
	dK = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dK
	if l3 == aC {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto b
	}
	if ak == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 122975
	cE = m.G10
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, Y+122397, b)
	a = m.M
b:
	aL = m.G1
	Fn8197(m, aL+100279, 103, aL+2042)
	a = m.M
	V = 0
e:
	m.G0 = b + 80
	return V
g:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		V = N
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ct {
		V = N
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cu
	if cu != 0 {
		V = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	V = N
	goto e
a:
	cs = m.G1
	Fn8197(m, cs+100279, g, cs+2042)
	a = m.M
	N = 0
	goto g
h:
	cK = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[58])))
	cL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cL)+72))
	if aN == 0 {
		goto U
	}
	cM = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, i, aM)
	a = m.M
	j = cM
V:
	if j != 0 {
		goto W
	}
	an = 0
	B = an
	C = i
	D = 104
	E = an
	F = an
f:
	ck = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ck {
		t = B
		u = D
		v = E
		w = F
		goto c
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cl
	if cl != 0 {
		t = B
		u = D
		v = E
		w = F
		goto c
	}
	ax = B
	ay = C
	az = D
	aA = E
	aB = F
q:
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	t = ax
	u = az
	v = aA
	w = aB
c:
	if t == 0 {
		G = u
		H = v
		I = w
		goto i
	}
	af = t
	ag = u
	ah = v
	ai = w
X:
	cm = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cm {
		G = ag
		H = ah
		I = ai
		goto i
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cn
	if cn != 0 {
		G = ag
		H = ah
		I = ai
		goto i
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	G = ag
	H = ah
	I = ai
i:
	if H == 0 {
		goto j
	}
	co = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < co {
		goto j
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cp
	if cp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	if I == 0 {
		g = G
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < cq {
		g = G
		goto a
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = cr
	if cr != 0 {
		g = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	g = G
	goto a
Y:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto r
	}
	cH = m.G11
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, aJ, cI)
	a = m.M
	if cJ != 0 {
		goto Z
	}
	g = 104
	goto a
aa:
	if x == 0 {
		goto b
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto b
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
k:
	aF = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[56])))
	am = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[57])))
	cD = *(*int32)(unsafe.Add(a, uint32(am)+12))
	O = m.Env.X_PyDict_GetItem_KnownHash(m, cC, am, cD)
	a = m.M
	if O == 0 {
		goto Y
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aG {
		i = O
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aG + 1
	i = O
	goto h
o:
	if l2 != 1 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aE {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aE + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	d = X
	goto k
p:
	cx = m.G1
	cy = Fn8286(m, l3, l1+l2<<2, b+64, b+60, l2, ak, cx+102489)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cy < 0 {
		goto aa
	}
	if l2 != 0 {
		d = x
		goto k
	}
	if x != 0 {
		d = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 122975
	cz = m.G10
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, W+122397, b+32)
	a = m.M
	goto b
S:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aD {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aD + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto p
r:
	aK = Fn8199(m, am)
	a = m.M
	if aK != 0 {
		i = aK
		goto h
	}
	g = 104
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
U:
	cN = m.Env.PyObject_GetAttr(m, i, aM)
	a = m.M
	j = cN
	goto V
W:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	cO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cP = m.G43
	if cO == cP {
		goto ad
	}
	P = j
	aU = b + 68
	J = 0
	aV = -2147483648
ae:
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	y = Fn8195(m, P, aU, aV)
	a = m.M
	if J == aW {
		goto l
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
t:
	if y != 0 {
		goto af
	}
	g = 104
	goto a
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aQ + 1
ag:
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ah:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	P = ao
	aU = b + 64
	J = ap
	aV = 1
	goto ae
af:
	cQ = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[59])))
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cR)+76))
	if a2 == 0 {
		goto ai
	}
	cS = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, a1, y)
	a = m.M
	a3 = cS
aj:
	a4 = 0
	if a4 <= a3 {
		goto ak
	}
	o = 0
	p = y
	q = 104
d:
	cb = *(*int32)(unsafe.Add(a, uint32(p)))
	if cb <= 1073741823 {
		goto al
	}
	t = o
	u = q
	v = 0
	w = a4
	goto c
ai:
	cT = m.Env.PyObject_SetAttr(m, d, a1, y)
	a = m.M
	a3 = cT
	goto aj
v:
	cj = 0
	af = ch
	ag = ci
	ah = cj
	ai = cj
	goto X
w:
	ch = c
	ci = 105
	goto v
x:
	cd = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cd <= 1073741823 {
		goto am
	}
	ce = 0
	t = ac
	u = 105
	v = ce
	w = ce
	goto c
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[56])))
	aq = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[60])))
	cV = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	Q = m.Env.X_PyDict_GetItem_KnownHash(m, cU, aq, cV)
	a = m.M
	if Q == 0 {
		goto an
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		k = Q
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = a8 + 1
	k = Q
z:
	cZ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[58])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bc == 0 {
		goto ao
	}
	c1 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, k, bb)
	a = m.M
	c = c1
ap:
	K = 105
	if c != 0 {
		goto aq
	}
	o = 0
	p = k
	q = K
	goto d
an:
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 == 0 {
		goto A
	}
	cW = m.G11
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_GivenExceptionMatches(m, a9, cX)
	a = m.M
	if cY != 0 {
		goto ar
	}
	g = 105
	goto a
A:
	ba = Fn8199(m, aq)
	a = m.M
	if ba != 0 {
		k = ba
		goto z
	}
	g = 105
	goto a
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ao:
	c2 = m.Env.PyObject_GetAttr(m, k, bb)
	a = m.M
	c = c2
	goto ap
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	bf = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[56])))
	ar = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[61])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	R = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ar, c4)
	a = m.M
	if R == 0 {
		goto as
	}
	bg = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bg {
		f = R
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bg + 1
	f = R
C:
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c9 = m.G21
	if c8 != c9 {
		goto at
	}
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if bj <= 1073741823 {
		goto au
	}
	r = f
m:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[62])))
	h = m.Env.PyNumber_Add(m, dc, r)
	a = m.M
	if h != 0 {
		goto av
	}
	ac = c
	ad = r
	goto x
as:
	bh = m.Env.PyErr_Occurred(m)
	a = m.M
	if bh == 0 {
		goto aw
	}
	c5 = m.G11
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bh, c6)
	a = m.M
	if c7 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	bi = Fn8199(m, ar)
	a = m.M
	if bi == 0 {
		goto w
	}
	f = bi
	goto C
D:
	if 1073741823 < as {
		r = Z
		goto m
	}
	bm = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		r = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = Z
	goto m
at:
	bl = m.Env.PySequence_Tuple(m, f)
	a = m.M
	if bl == 0 {
		o = c
		p = f
		q = K
		goto d
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = bl
	as = da
	goto D
au:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	Z = f
	as = bk
	goto D
av:
	bn = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(dd)+64))
	if bp == 0 {
		goto ax
	}
	de = m.G1
	df = m.Env.Py_EnterRecursiveCall(m, de+19140)
	a = m.M
	if df != 0 {
		o = c
		p = h
		q = K
		goto d
	}
	bq = m.T0[bp].(func(*base.Module, int32, int32, int32) int32)(m, c, h, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bq != 0 {
		z = bq
		goto F
	}
	dg = m.Env.PyErr_Occurred(m)
	a = m.M
	if dg != 0 {
		o = c
		p = h
		q = K
		goto d
	}
	dh = m.G1
	di = m.G12
	dj = *(*int32)(unsafe.Add(a, uint32(di)))
	m.Env.PyErr_SetString(m, dj, dh+55227)
	a = m.M
	o = c
	p = h
	q = K
	goto d
F:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto G
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		goto H
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	dk = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[63])))
	dl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = *(*int32)(unsafe.Add(a, uint32(dl)+76))
	if by == 0 {
		goto ay
	}
	dm = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, d, bx, z)
	a = m.M
	bz = dm
az:
	bA = 0
	if bA <= bz {
		goto aA
	}
	ac = bA
	ad = z
	goto x
ax:
	br = 0
	bs = m.Env.PyObject_Call(m, c, h, br)
	a = m.M
	if bs == br {
		o = c
		p = h
		q = K
		goto d
	}
	z = bs
	goto F
ay:
	dn = m.Env.PyObject_SetAttr(m, d, bx, z)
	a = m.M
	bz = dn
	goto az
aA:
	bB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bB {
		goto I
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bC
	if bC != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
I:
	bD = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[56])))
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[57])))
	dp = *(*int32)(unsafe.Add(a, uint32(at)+12))
	S = m.Env.X_PyDict_GetItem_KnownHash(m, do, at, dp)
	a = m.M
	if S == 0 {
		goto aB
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		l = S
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = bE + 1
	l = S
J:
	dt = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[64])))
	du = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(du)+72))
	if bI == 0 {
		goto aC
	}
	dv = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	e = dv
aD:
	if e != 0 {
		goto aE
	}
	ch = l
	ci = 106
	goto v
aB:
	bF = m.Env.PyErr_Occurred(m)
	a = m.M
	if bF == 0 {
		goto K
	}
	dq = m.G11
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_GivenExceptionMatches(m, bF, dr)
	a = m.M
	if ds != 0 {
		goto aF
	}
	g = 106
	goto a
K:
	bG = Fn8199(m, at)
	a = m.M
	if bG != 0 {
		l = bG
		goto J
	}
	g = 106
	goto a
aF:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
aC:
	dw = m.Env.PyObject_GetAttr(m, l, bH)
	a = m.M
	e = dw
	goto aD
aE:
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		goto L
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	dx = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[59])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bM == 0 {
		goto aG
	}
	dz = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, d, bL)
	a = m.M
	n = dz
aH:
	aa = 107
	au = 0
	if n != 0 {
		goto aI
	}
	bN = 0
	B = bN
	C = e
	D = aa
	E = bN
	F = au
	goto f
aG:
	dA = m.Env.PyObject_GetAttr(m, d, bL)
	a = m.M
	n = dA
	goto aH
aI:
	s = m.Env.PyDict_New(m)
	a = m.M
	if s == 0 {
		B = n
		C = e
		D = aa
		E = 0
		F = au
		goto f
	}
	dB = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[63])))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if bP == 0 {
		goto aJ
	}
	dD = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, d, bO)
	a = m.M
	A = dD
aK:
	if A == 0 {
		B = n
		C = e
		D = aa
		E = s
		F = au
		goto f
	}
	dF = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[65])))
	dH = m.Env.PyDict_SetItem(m, s, dG, A)
	a = m.M
	if 0 <= dH {
		goto aL
	}
	B = n
	C = e
	D = aa
	E = s
	F = A
	goto f
aJ:
	dE = m.Env.PyObject_GetAttr(m, d, bO)
	a = m.M
	A = dE
	goto aK
aL:
	bQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bQ {
		goto M
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bR
	if bR != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
M:
	dI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dJ = m.G43
	if dI == dJ {
		goto aM
	}
	L = 0
	T = e
	bW = b + 68
	bX = -2147483646
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	ab = Fn8195(m, T, bW, bX)
	a = m.M
	if L == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	b0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b0 {
		goto N
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b1
	if b1 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
N:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		goto O
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	b4 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b4 {
		goto P
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b5
	if b5 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
P:
	if ab != 0 {
		goto aO
	}
	g = 106
	goto a
aM:
	av = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bS = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bS {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bS + 1
aP:
	bT = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bT {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bT + 1
aQ:
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
Q:
	L = aw
	T = av
	bW = b + 64
	bX = 3
	goto aN
aO:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b6 {
		goto R
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = b7
	if b7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
R:
	b8 = m.G5
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < b9 {
		N = b8
		goto g
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9 + 1
	N = ca
	goto g
al:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cc
	U = 0
	if cc == U {
		ax = o
		ay = p
		az = q
		aA = U
		aB = U
		goto q
	}
	t = o
	u = q
	v = U
	w = U
	goto c
am:
	cf = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cf
	ae = 0
	cg = 105
	if cf != 0 {
		t = ac
		u = cg
		v = ae
		w = ae
		goto c
	}
	ax = ac
	ay = ad
	az = cg
	aA = ae
	aB = ae
	goto q
}
func Fn8799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, c5, d, b, c6, c7, aX, c8, c9, da, aY, db, as, dc, C, aZ int32
	var a0, dd, de, df, a1, a2, at, dg, dh, a3, S, a4, di, dj, dk, dl int32
	var o, dm, dn, au, av, a5, a6, a7, a8, A, D, a9, ba, do, bb, f int32
	var bc, bd, be, bf, bg, dp, dq, bh, bi, bj, bk, bl, T, dr, bm, ds int32
	var U, aw, V, W, bn, X, Y, Z, aa, ax, ay, az, c, B, aA, aB int32
	var aC, ab, g, ac, E, w, dt, du, bo, dv, aD, bp, aE, bq, br, aF int32
	var aG, bs, bt, dw, dx, dy, bu, bv, bw, bx, by, ad, e, bz, dz, dA int32
	var bA, bB, ae, bC, dB, bD, aH, bE, bF, F, dC, dD, dE, dF, bG, bH int32
	var bI, dG, dH, dI, af, bJ, aI, bK, aJ, bL, bM, G, H, bN, bO, l int32
	var bP, bQ, dJ, aK, p, I, dK, dL, bR, bS, bT, bU, bV, J, K, ag int32
	var bW, bX, ah, bY, bZ, b0, dM, aL, dN, L, b1, b2, dO, dP, dQ, b3 int32
	var x, dR, b4, b5, b6, r, b7, dS, b8, ai, b9, ca, aM, dT, dU, dV int32
	var cb, cc, aj, cd, dW, ce, cf, cg, ch, n, dX, dY, ci, dZ, aN, cj int32
	var aO, ck, cl, aP, aQ, cm, cn, d0, d1, d2, co, cp, cq, aR, ak, cr int32
	var cs, ct, d3, aS, d4, N, cu, cv, d5, d6, d7, cw, y, d8, cx, cy int32
	var cz, aT, cA, d9, cB, al, cC, cD, cE, cF, cG, cH, cI, cJ, ea, cK int32
	var cL, eb, ec, ed, aU, am, an, cM, cN, cO, cP, aV, O, P, Q, R int32
	var s, t, u, v, cQ, cR, cS, cT, cU, cV, cW, cX, h, i, j, k int32
	var cY, cZ, c0, c1, c2, c3, q, aW, ee, c4, ao, ap, aq, ar int32
	_, _, _ = dF, dI, ed
	z = 0
	c5 = m.G0
	d = c5 - 48
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c6 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
		aq = d
		ar = z
	}
j:
	m.G0 = aq + 48
	return ar
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8639(m, l0)
	a = m.M
	aq = ao
	ar = ap
	goto j
b:
	aW = 0
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ee == aW {
		ao = d
		ap = aW
		goto d
	}
	c4 = m.G1
	Fn8789(m)
	a = m.M
	Fn8628(m, c4+28663, q, c4+726)
	a = m.M
	ao = d
	ap = aW
	goto d
a:
	if j == 0 {
		goto k
	}
	cY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cY {
		goto k
	}
	cZ = cY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cZ
	if cZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if h == 0 {
		goto l
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < c0 {
		goto l
	}
	c1 = c0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = c1
	if c1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if k == 0 {
		q = i
		goto b
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < c2 {
		q = i
		goto b
	}
	c3 = c2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = c3
	if c3 != 0 {
		q = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	q = i
	goto b
w:
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
	h = cT
	i = cU
	j = cW
	k = cX
	goto a
c:
	cQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cQ <= 1073741823 {
		goto aa
	}
	h = s
	i = t
	j = v
	k = 0
	goto a
e:
	if Q != 0 {
		s = O
		t = P
		u = Q
		v = R
		goto c
	}
	h = O
	i = P
	j = R
	k = 0
	goto a
m:
	aC = ax
	ab = ay
	g = az
	ac = aA
	E = aB
n:
	switch ab {
	case 0:
		goto ab
	case 1:
		goto ac
	default:
	}
	n = E
ad:
	if ac != 0 {
		goto ae
	}
	dX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dY = m.G20
	ci = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dX != dY {
		goto af
	}
	if ci <= n {
		goto f
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(dZ+n<<2)))
	cj = *(*int32)(unsafe.Add(a, uint32(aN)))
	if cj < 1073741824 {
		cl = cj
		aP = aN
		goto x
	}
	aQ = aN
y:
	cq = aQ
	aR = n + 1
ag:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cq
	if ak == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
o:
	ct = m.G1
	d3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[66])))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[67])))
	d4 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, d3, aS, d4)
	a = m.M
	if N == 0 {
		goto ah
	}
	cu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cu {
		y = N
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = cu + 1
	y = N
z:
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cx = m.Env.PyObject_IsInstance(m, d8, y)
	a = m.M
	if cx != -1 {
		goto ai
	}
	O = y
	P = 326
	Q = g
	R = c
	goto e
g:
	ax = X
	ay = 1
	az = Y
	c = Z
	B = aa
	aA = z
	aB = z
	goto m
p:
	dm = *(*int32)(unsafe.Add(a, uint32(o)+4))
	dn = m.G43
	if dm == dn {
		goto aj
	}
	A = 0
	D = o
	a9 = d + 44
	ba = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = A
	do = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = do
	bb = 0
	f = Fn8626(m, D, a9, ba, bb)
	a = m.M
	if A == bb {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
A:
	if f != 0 {
		goto al
	}
	q = 321
	goto b
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = S
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S
	if l2 == S {
		goto am
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = dl
	ay = 2
	az = a3
	c = a4
	B = dk
	aA = di
	aB = dj
	goto m
Y:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = at
	if l2 == at {
		goto an
	}
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dh = *(*int32)(unsafe.Add(a, uint32(b)+28))
	X = dh
	Y = z
	Z = a2
	aa = dg
	goto g
X:
	c7 = m.G5
	if l2 == c7 {
		goto ao
	}
	aX = 316
	if l2 == 0 {
		q = aX
		goto b
	}
	c8 = m.G1
	c9 = m.G10
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	m.Env.PyErr_SetString(m, da, c8+34003)
	a = m.M
	q = aX
	goto b
ao:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[66])))
	as = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	dc = *(*int32)(unsafe.Add(a, uint32(as)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, db, as, dc)
	a = m.M
	if C == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		o = C
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aZ + 1
	o = C
	goto p
ap:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto B
	}
	dd = m.G11
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_GivenExceptionMatches(m, a0, de)
	a = m.M
	if df != 0 {
		goto aq
	}
	q = 321
	goto b
B:
	a1 = Fn8635(m, as)
	a = m.M
	if a1 != 0 {
		o = a1
		goto p
	}
	q = 321
	goto b
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
an:
	h = 0
	i = 323
	j = a2
	k = at
	goto a
am:
	O = S
	P = 327
	Q = a3
	R = a4
	goto e
aj:
	au = *(*int32)(unsafe.Add(a, uint32(o)+8))
	av = *(*int32)(unsafe.Add(a, uint32(o)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = a5 + 1
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < a6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = a6 + 1
as:
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	A = av
	D = au
	a9 = d + 40
	ba = 2
	goto ak
al:
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dp = m.G20
	if bg == dp {
		goto at
	}
	dq = m.G21
	if bg != dq {
		goto au
	}
at:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto av
	}
	X = 0
	Y = f
	Z = f
	aa = 0
	goto g
D:
	if 1073741823 < aw {
		X = U
		Y = f
		Z = V
		aa = W
		goto g
	}
	bn = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		X = U
		Y = f
		Z = V
		aa = W
		goto g
	}
	ax = U
	ay = 0
	az = f
	c = V
	B = W
	aA = z
	aB = z
	goto m
au:
	bk = 321
	bl = 0
	T = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if T != 0 {
		goto aw
	}
	s = bl
	t = bk
	u = f
	v = 0
	goto c
av:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	bj = 0
	U = bj
	aw = bi
	V = f
	W = bj
	goto D
aw:
	dr = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dr)+112))
	if bm == 0 {
		s = bl
		t = bk
		u = f
		v = T
		goto c
	}
	ds = *(*int32)(unsafe.Add(a, uint32(f)))
	U = -1
	aw = ds
	V = T
	W = bm
	goto D
r:
	ab = 1
	E = aV
	goto n
E:
	h = 0
	i = 321
	j = c
	k = cP
	goto a
F:
	cM = *(*int32)(unsafe.Add(a, uint32(p)))
	if cM <= 1073741823 {
		goto ax
	}
	h = am
	i = 321
	j = c
	k = an
	goto a
G:
	cI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cI {
		goto H
	}
	cJ = cI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cJ
	if cJ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	ea = Fn8751(m)
	a = m.M
	if ea != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cH
	cK = m.G1
	if p != 0 {
		goto az
	}
	cL = 30144
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cK + cL
	eb = m.G25
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, cK+59132, d+32)
	a = m.M
ay:
	aU = 0
	if p == aU {
		cP = aU
		goto E
	}
	am = 0
	an = aU
	goto F
I:
	cG = 0
	h = cG
	i = 322
	j = c
	k = cG
	goto a
J:
	s = 0
	t = cE
	u = cF
	v = c
	goto c
ac:
	w = aC
aB:
	if B != 0 {
		goto aC
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	du = m.G20
	bo = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dt != du {
		goto aD
	}
	if bo <= w {
		goto h
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(dv+w<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bp < 1073741824 {
		br = bp
		aF = aD
		goto K
	}
	aG = aD
L:
	ad = w + 1
	e = aG
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dz = m.G21
	if bz == dz {
		goto aF
	}
	dA = m.G20
	if bz != dA {
		goto aG
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bA != 2 {
		F = bA
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(bB)))
	bC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bC {
		bD = bB
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bC + 1
	dB = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bD = dB
aH:
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(aH)))
	if bE <= 1073741823 {
		aJ = aH
		bL = ae
		bM = bE
		goto N
	}
	G = aH
	H = ae
O:
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bN {
		J = G
		K = H
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bO
	if bO == 0 {
		bT = G
		bU = H
		bV = e
		goto P
	}
	J = G
	K = H
i:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	if ag == 0 {
		goto s
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bW {
		goto s
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bX
	if bX != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
s:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = J
	if ah == 0 {
		goto t
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bY {
		goto t
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bZ
	if bZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
t:
	b0 = m.G1
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[66])))
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[67])))
	dN = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, dM, aL, dN)
	a = m.M
	if L == 0 {
		goto aI
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		x = L
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = b1 + 1
	x = L
Q:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b4 = m.Env.PyObject_IsInstance(m, dR, x)
	a = m.M
	if b4 != -1 {
		goto aJ
	}
	cE = 322
	cF = x
	goto J
ab:
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aV = E
	goto r
aK:
	dU = m.G20
	if aM == dU {
		goto aL
	}
	dV = m.G21
	if aM != dV {
		goto aM
	}
aL:
	cb = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cb {
		cc = 0
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = cb + 1
	cc = 0
aN:
	cf = r
	cg = cc
	ch = 0
aO:
	aC = ad
	ab = 2
	g = cf
	ac = cg
	E = ch
	goto n
h:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto R
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
R:
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		ao = d
		ap = bw
		goto d
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	ao = d
	ap = by
	goto d
aC:
	bs = m.T0[B].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if bs != 0 {
		ad = w
		e = bs
		goto aE
	}
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto h
	}
	dw = m.G22
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = Fn8650(m, bt, dx)
	a = m.M
	if dy != 0 {
		goto aP
	}
	cP = 0
	goto E
K:
	*(*int32)(unsafe.Add(a, uint32(aF))) = br + 1
	aG = aF
	goto L
aD:
	if bo <= w {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+16+w<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bq {
		aG = aE
		goto L
	}
	br = bq
	aF = aE
	goto K
aP:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
P:
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
	J = bT
	K = bU
	goto i
aQ:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bP {
		goto S
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bQ
	if bQ != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
S:
	dJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(dJ)+112))
	p = m.T0[aK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if p != 0 {
		goto aR
	}
	cH = 0
	goto G
T:
	s = 0
	t = 321
	u = e
	v = c
	goto c
aG:
	l = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if l != 0 {
		goto aQ
	}
	goto T
N:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = bM + 1
	G = aJ
	H = bL
	goto O
aS:
	af = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bJ {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bJ + 1
aT:
	aI = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741824 <= bK {
		G = aI
		H = af
		goto O
	}
	aJ = aI
	bL = af
	bM = bK
	goto N
M:
	if F < 3 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	dC = m.G1
	dD = m.G25
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = m.Env.PyErr_Format(m, dE, dC+122481, d)
	a = m.M
	goto T
aF:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bF == 2 {
		goto aS
	}
	F = bF
	goto M
aU:
	bG = 0
	if F < bG {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	bH = m.G1
	if F != 0 {
		goto aW
	}
	bI = 30144
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + bI
	dG = m.G25
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bH+59132, d+16)
	a = m.M
aV:
	s = bG
	t = 321
	u = e
	v = c
	goto c
aW:
	bI = 122975
	goto aX
aR:
	I = m.T0[aK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if I == 0 {
		cH = 1
		goto G
	}
	dK = m.T0[aK].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	dL = Fn8750(m, dK)
	a = m.M
	if dL < 0 {
		am = I
		an = l
		goto F
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bR {
		J = I
		K = p
		goto i
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bS
	if bS != 0 {
		J = I
		K = p
		goto i
	}
	bT = I
	bU = p
	bV = l
	goto P
aI:
	b2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b2 == 0 {
		goto aY
	}
	dO = m.G11
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	dQ = m.Env.PyErr_GivenExceptionMatches(m, b2, dP)
	a = m.M
	if dQ == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aY:
	b3 = Fn8635(m, aL)
	a = m.M
	if b3 == 0 {
		goto I
	}
	x = b3
	goto Q
aJ:
	b5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < b5 {
		goto U
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = b6
	if b6 != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
U:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if b4 == 0 {
		goto aZ
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if b7 <= 1073741823 {
		goto a0
	}
	b8 = r
a1:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ad
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ai == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < b9 {
		goto u
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = ca
	if ca != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	aq = d
	ar = b8
	goto j
aZ:
	aM = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+87)))
	if dT&2 == 0 {
		w = ad
		goto aB
	}
	goto aK
a0:
	*(*int32)(unsafe.Add(a, uint32(r))) = b7 + 1
	dS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	b8 = dS
	goto a1
a2:
	cE = 325
	cF = aj
	goto J
aM:
	aj = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if aj == 0 {
		cd = 0
		h = cd
		i = 325
		j = c
		k = cd
		goto a
	}
	dW = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(dW)+112))
	if ce == 0 {
		goto a2
	}
	cf = aj
	cg = ce
	ch = -1
	goto aO
V:
	O = 0
	P = 326
	Q = g
	R = c
	goto e
a3:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < cA {
		cB = aT
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cA + 1
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cB = d9
a4:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aR
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aC
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if al == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cC {
		goto v
	}
	cD = cC + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cD
	if cD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	aq = d
	ar = cB
	goto j
f:
	co = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < co {
		aV = n
		goto r
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = cp
	if cp != 0 {
		aV = n
		goto r
	}
	ab = 0
	E = n
	goto n
ae:
	cm = m.T0[ac].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if cm != 0 {
		cq = cm
		aR = n
		goto ag
	}
	cn = m.Env.PyErr_Occurred(m)
	a = m.M
	if cn == 0 {
		goto f
	}
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = Fn8650(m, cn, d1)
	a = m.M
	if d2 != 0 {
		goto a5
	}
	O = 0
	P = 325
	Q = g
	R = c
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(aP))) = cl + 1
	aQ = aP
	goto y
af:
	if ci <= n {
		goto f
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g+16+n<<2)))
	ck = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < ck {
		aQ = aO
		goto y
	}
	cl = ck
	aP = aO
	goto x
a5:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ah:
	cv = m.Env.PyErr_Occurred(m)
	a = m.M
	if cv == 0 {
		goto a6
	}
	d5 = m.G11
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)))
	d7 = m.Env.PyErr_GivenExceptionMatches(m, cv, d6)
	a = m.M
	if d7 == 0 {
		goto V
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cw = Fn8635(m, aS)
	a = m.M
	if cw == 0 {
		goto V
	}
	y = cw
	goto z
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cy {
		goto W
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cz
	if cz != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
W:
	if cx == 0 {
		n = aR
		goto ad
	}
	goto a3
az:
	cL = 122975
	goto aA
ax:
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cN
	cO = 321
	if cN != 0 {
		h = am
		i = cO
		j = c
		k = an
		goto a
	}
	cT = am
	cU = cO
	cV = p
	cW = c
	cX = an
	goto w
aa:
	cR = cQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cR
	cS = 0
	if cR != 0 {
		h = s
		i = t
		j = v
		k = cS
		goto a
	}
	cT = s
	cU = t
	cV = u
	cW = v
	cX = cS
	goto w
}
func Fn9340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aA, ch, b, j, q, P, aB, Q, aC, R, aD, S, aE, T, aF, U int32
	var aG, V, aH, W, aI, X, aJ, ci, cj, Y, aK, Z, aa, ab, aL, aM int32
	var aN, ac, ad, ck, aO, aP, cl, cm, ae, aQ, af, aR, cn, aS, co, cp int32
	var aT, cq, aU, cr, aV, r, aW, aX, ag, aY, ah, cs, aZ, a0, ai, g int32
	var h, ct, cu, cv, cw, a1, aj, a2, ak, a3, al, a4, am, a5, an, a6 int32
	var ao, a7, ap, a8, aq, a9, ar, ba, bb, cx, bc, cy, bd, f, be, s int32
	var as, at, au, av, aw, ax, ay, az, bf, cz, bg, bh, d, cA, k, cB int32
	var bi, bj, cC, cD, cE, cF, bk, bl, bm, bn, c, bo, bp, bq, br, bs int32
	var bt, bu, bv, bw, bx, cG, l, cH, cI, cJ, cK, cL, t, by, bz, n int32
	var bA, bB, bC, bD, bE, bF, e, u, bG, bH, v, bI, bJ, w, bK, bL int32
	var x, bM, bN, y, bO, bP, z, bQ, bR, A, bS, bT, B, bU, bV, C int32
	var bW, bX, o, D, cM, cN, cO, E, bY, bZ, F, b0, b1, G, b2, b3 int32
	var H, b4, b5, I, b6, b7, J, b8, b9, K, ca, cb, L, cc, cd, N int32
	var ce, cf, cg, p int32
	var O, cP, cQ, cR, cS, cT, i int64
	_, _, _, _ = cA, cB, cE, cO
	aA = 0
	ch = m.G0
	b = ch - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aA
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	j = m.G1
	cP = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cP
	cQ = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cQ
	cR = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cR
	cS = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cS
	cT = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == aA {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto d
	}
	if q == 0 {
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
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 7674
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 30144
	cB = base.B2i32(l2 < 8)
	if l2 < 8 {
		goto O
	}
	bi = k + 6181
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi
	if l2 < 8 {
		goto Q
	}
	bj = 9
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	cC = m.G10
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, k+122397, b)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if F == 0 {
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto g
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if G == 0 {
		goto h
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b2 {
		goto h
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b3
	if b3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if H == 0 {
		goto i
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < b4 {
		goto i
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b5
	if b5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b6 {
		goto j
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b7
	if b7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto k
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b8 {
		goto k
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b9
	if b9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ca {
		goto l
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cb
	if cb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		goto m
	}
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		goto m
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if N == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ce {
		goto n
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = cf
	if cf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	cg = m.G1
	Fn8947(m, cg+7640, 534, cg+918)
	a = m.M
	p = 0
f:
	m.G0 = b + 160
	return p
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if E == 0 {
		goto e
	}
	bY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bY {
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bZ
	if bZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 8
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 7674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 30144
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, D+122397, b+32)
	a = m.M
	goto d
S:
	o = h + 2
	goto a
T:
	o = h + 3
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto o
	}
	bG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bG {
		goto o
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bH
	if bH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto p
	}
	bI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
p:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto q
	}
	bK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bK {
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bL
	if bL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto r
	}
	bM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bM {
		goto r
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bN
	if bN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto s
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto s
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bQ {
		goto t
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bR
	if bR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
t:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto u
	}
	bS = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bS {
		goto u
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bT
	if bT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if B == 0 {
		goto v
	}
	bU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bU {
		goto v
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bV
	if bV != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
v:
	C = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if C == 0 {
		p = e
		goto f
	}
	bW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bW {
		p = e
		goto f
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bX
	if bX != 0 {
		p = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = e
	goto f
H:
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
	e = bF
	goto b
w:
	bA = m.G1
	Fn8947(m, bA+7640, 534, bA+918)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		e = 0
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	bD = 0
	if bC != 0 {
		e = bD
		goto b
	}
	bE = n
	bF = bD
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = az
	bo = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bo {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bo + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ay
	bp = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = bp + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ax
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aw
	br = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < br {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = br + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = av
	bs = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bs {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bs + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = au
	bt = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bt + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	bu = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bu + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = as
	bv = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bv {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bv + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
ac:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bx
	cG = m.G2
	l = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	cI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	cJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	cK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	cL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	t = Fn9271(m, cH, cG+5611, cI, c, cJ, cK, cL)
	a = m.M
	if t == bx {
		n = c
		goto w
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		e = t
		goto b
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz == 0 {
		bE = c
		bF = t
		goto H
	}
	e = t
	goto b
J:
	cF = *(*int32)(unsafe.Add(a, uint32(s)+152))
	bk = m.T0[cF].(func(*base.Module, int32, int32) int32)(m, s, 0)
	a = m.M
	if bk != 0 {
		c = bk
		goto I
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		n = bl
		goto w
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	n = bn
	goto w
c:
	be = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[79])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+140))
	at = *(*int32)(unsafe.Add(a, uint32(b)+136))
	au = *(*int32)(unsafe.Add(a, uint32(b)+132))
	av = *(*int32)(unsafe.Add(a, uint32(b)+128))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+124))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+116))
	az = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[80])))
	if bf < 1 {
		goto J
	}
	cz = *(*int32)(unsafe.Add(a, uint32(s)+16))
	if cz != 48 {
		goto J
	}
	bg = m.G1
	bh = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[80]))) = bh
	d = *(*int32)(unsafe.Add(a, uint32(bg+952004+bh<<2)+uint32(_consts[81])))
	i = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(d))) = i
	cA = m.Env.PyObject_Init(m, d, s)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
	goto I
x:
	switch l2 + -8 {
	case 0:
		goto K
	case 1:
		goto ad
	default:
		goto N
	}
y:
	ci = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+87)))
	if cj&4 == 0 {
		goto ae
	}
	Y = l2 << 2
	aK = l1 + Y
	Z = b + 64 + Y
	aa = 0
af:
	ab = aa << 2
	aL = *(*int32)(unsafe.Add(a, uint32(l3+16+ab)))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aM == 0 {
		goto ag
	}
	aN = aM
	ac = b + 112 + Y
	ad = Z + 4
ah:
	ck = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ck == aL {
		goto ai
	}
	aO = 4
	aP = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aP != 0 {
		aN = aP
		ac = ac + aO
		ad = ad + aO
		goto ah
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	cl = m.G1
	cm = Fn9246(m, aL, b+64, Z, b+156, cl+7674)
	a = m.M
	switch cm + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aj
	}
L:
	aS = aa + 1
	if aS != q {
		aa = aS
		goto af
	}
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aT != 0 {
		r = aT
		goto al
	}
	cq = m.G5
	aU = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aU {
		goto am
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aU + 1
am:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	r = aV
al:
	if 7 < l2 {
		f = r
		goto c
	}
	aW = 0
	aX = (aW - l2) & 3
	if aX == aW {
		ai = l2
		goto an
	}
	ag = b + 112 + l2<<2
	aY = aX
	ah = l2
ao:
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cs == 0 {
		o = ah
		goto a
	}
	aZ = ah + 1
	a0 = aY + -1
	if a0 != 0 {
		ag = ag + 4
		aY = a0
		ah = aZ
		goto ao
	}
	ai = aZ
an:
	if uint32(l2+-5) < 3 {
		f = r
		goto c
	}
	g = b + 112 + ai<<2
	h = ai
ap:
	ct = *(*int32)(unsafe.Add(a, uint32(g)))
	if ct == 0 {
		o = h
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if cu != 0 {
		goto aq
	}
	o = h + 1
	goto a
z:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aJ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aJ + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = X
	goto y
A:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	goto z
B:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	goto A
C:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto B
D:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aF + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = T
	goto C
E:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = S
	goto D
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = R
	goto E
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = Q
	goto F
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aB {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aB + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = P
	goto G
ae:
	co = m.G1
	cp = Fn9248(m, l3, b+64, b+112, l2, q, co+7674, 1)
	a = m.M
	if cp < 0 {
		goto d
	}
	goto ak
aj:
	af = *(*int32)(unsafe.Add(a, uint32(aK+ab)))
	aR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aR + 1
aA:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b+112+cn<<2))) = af
	goto L
ai:
	ae = *(*int32)(unsafe.Add(a, uint32(aK+ab)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aQ {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aQ + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ae
	goto L
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if cv == 0 {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if cw == 0 {
		goto T
	}
	a1 = h + 4
	if a1 != 8 {
		g = g + 16
		h = a1
		goto ap
	}
	f = r
	goto c
K:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	a3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < a3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = a3 + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	a4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = a4 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	a5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a5 + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	a6 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a6 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a6 + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a7 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a7 + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a8 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a8 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a9 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a9 + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	ba = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ba {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ba + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ar
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		f = bb
		goto c
	}
	cx = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bc {
		goto aK
	}
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(cy))) = bc + 1
aK:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	f = bd
	goto c
ad:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	a2 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a2 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a2 + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aj
	goto K
O:
	bi = k + 7131
	goto P
Q:
	bj = 8
	goto R
}
func Fn9361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bY, b, bZ, R, S, ah, T, b0, b1, q, B, b2, b3, b4, C int32
	var ai, c, aj, n, b5, b6, k, ak, al, D, b7, b8, b9, am, an, ca int32
	var cb, cc, cd, ao, ap, aq, ar, E, ce, cf, as, cg, ch, v, F, at int32
	var au, av, U, ci, aw, cj, ax, ck, cl, g, cm, cn, co, cp, ay, az int32
	var aA, aB, aC, aD, aE, cq, aF, cr, aG, cs, ct, h, cu, cv, cw, cx int32
	var aH, aI, aJ, aK, aL, cy, V, cz, w, aM, aN, cA, cB, cC, aO, l int32
	var cD, aP, cE, aQ, cF, cG, o, G, aR, cH, cI, W, X, aS, aT, aU int32
	var aV, aW, s, x, aX, cJ, cK, aY, H, aZ, a0, a1, a2, a3, a4, cL int32
	var a5, cM, a6, cN, cO, cP, cQ, a7, Y, cR, a8, cS, a9, cT, cU, i int32
	var ba, bb, I, cV, cW, J, bc, Z, bd, be, bf, bg, bh, cX, bi, cY int32
	var bj, cZ, c0, j, bk, bl, aa, c1, c2, K, bm, ab, bn, bo, bp, bq int32
	var br, c3, bs, c4, bt, c5, c6, c7, c8, bu, ac, c9, bv, da, bw, db int32
	var dc, f, dd, de, bx, df, by, dg, dh, di, dj, bz, ad, bA, ae, dk int32
	var dl, r, bB, dm, dn, L, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, af, bN, bO, y, z, bP, bQ, bR, N, O, P, d, e, bS, t int32
	var u, bT, bU, p, Q, bV, bW, bX, A int32
	var do int64
	_, _ = b4, b9
	ag = 0
	bY = m.G0
	b = bY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ag
	bZ = m.G1
	do = *(*int64)(unsafe.Add(a, uint32(bZ)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = do
	if l3 == ag {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122975
	b7 = m.G10
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, D+122397, b)
	a = m.M
b:
	bX = m.G1
	Fn8947(m, bX+73490, 734, bX+918)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		A = p
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bV {
		A = p
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bW
	if bW != 0 {
		A = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = p
	goto d
h:
	if u == 0 {
		p = t
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		p = t
		goto c
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bU
	if bU != 0 {
		p = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	p = t
	goto c
a:
	bS = m.G1
	Fn8947(m, bS+73490, e, bS+918)
	a = m.M
	t = 0
	u = d
	goto h
I:
	ca = m.G31
	if k == ca {
		goto p
	}
	cb = m.G30
	if k == cb {
		goto p
	}
	cc = m.G5
	if k != cc {
		goto J
	}
p:
	cd = m.G31
	ap = base.B2i32(k == cd)
K:
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if ap == 0 {
		goto L
	}
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	as = 743
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	v = Fn8957(m, ch, b+68, -2147483647, E)
	a = m.M
	if v == E {
		d = E
		e = as
		goto a
	}
	F = 0
	Fn8996(m, v, F, F, F)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		d = F
		e = as
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = au
	av = 743
	U = 0
	if au == U {
		N = U
		O = v
		P = av
		goto e
	}
	d = U
	e = av
	goto a
M:
	if q == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
i:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
N:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	k = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483647), n)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	if k != 0 {
		goto I
	}
	d = n
	e = 742
	goto a
n:
	if l2 != 1 {
		goto H
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	c = C
	goto i
o:
	T = 0
	b0 = m.G1
	b1 = Fn9245(m, l3, l1+l2<<2, b+64, T, b+60, l2, R, b0+73654, T)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b1 < T {
		goto M
	}
	if l2 != 0 {
		c = q
		goto i
	}
	if q != 0 {
		c = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 73654
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122975
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, B+122397, b+32)
	a = m.M
	goto b
G:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto o
e:
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	d = N
	e = P
	goto a
j:
	bP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bP {
		d = n
		e = z
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bQ
	bR = 0
	if bQ != 0 {
		d = bR
		e = z
		goto a
	}
	N = bR
	O = y
	P = z
	goto e
J:
	ao = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto K
	}
	y = k
	z = 742
	goto j
L:
	ci = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[84])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if ax == 0 {
		goto Q
	}
	ck = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	g = ck
R:
	if g != 0 {
		goto S
	}
	d = n
	e = 744
	goto a
Q:
	cl = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	g = cl
	goto R
S:
	cm = m.G31
	if g == cm {
		goto s
	}
	cn = m.G30
	if g == cn {
		goto s
	}
	co = m.G5
	if g != co {
		goto T
	}
s:
	cp = m.G31
	az = base.B2i32(g == cp)
U:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if az == 0 {
		goto V
	}
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		p = aC
		goto c
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	p = aE
	goto c
T:
	ay = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= ay {
		az = ay
		goto U
	}
	y = g
	z = 744
	goto j
V:
	cq = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[85])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cr)+72))
	if aG == 0 {
		goto W
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	h = cs
X:
	if h != 0 {
		goto Y
	}
	d = n
	e = 746
	goto a
W:
	ct = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	h = ct
	goto X
Y:
	cu = m.G31
	if h == cu {
		goto u
	}
	cv = m.G30
	if h == cv {
		goto u
	}
	cw = m.G5
	if h != cw {
		goto Z
	}
u:
	cx = m.G31
	aI = base.B2i32(h == cx)
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aI == 0 {
		goto f
	}
	aL = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[89])))
	V = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[90])))
	cz = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cy, V, cz)
	a = m.M
	if w == 0 {
		goto ab
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		l = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aM + 1
	l = w
w:
	cD = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[91])))
	cE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aQ == 0 {
		goto ac
	}
	cF = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, l, aP)
	a = m.M
	o = cF
ad:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if o == 0 {
		goto ae
	}
	if 1073741823 < G {
		goto x
	}
	aR = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	cH = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cI = m.G43
	if cH == cI {
		goto af
	}
	aW = b + 68
	s = 0
	x = o
	aX = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	aY = 0
	H = Fn8957(m, x, aW, aX, aY)
	a = m.M
	if s == aY {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if H != 0 {
		goto ah
	}
	d = 0
	e = 747
	goto a
Z:
	aH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= aH {
		aI = aH
		goto aa
	}
	y = h
	z = 746
	goto j
z:
	d = f
	e = 755
	goto a
ai:
	if 1073741823 < ae {
		goto z
	}
	bN = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bN
	bO = 755
	if bN != 0 {
		d = f
		e = bO
		goto a
	}
	N = f
	O = f
	P = bO
	goto e
ae:
	if G <= 1073741823 {
		goto aj
	}
	d = n
	e = 747
	goto a
f:
	cL = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[84])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if a6 == 0 {
		goto ak
	}
	cN = m.G31
	cO = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, cN)
	a = m.M
	a7 = cO
al:
	Y = 0
	if Y <= a7 {
		goto am
	}
	d = Y
	e = 748
	goto a
ab:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto A
	}
	cA = m.G11
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aN, cB)
	a = m.M
	if cC != 0 {
		goto an
	}
	d = n
	e = 747
	goto a
A:
	aO = Fn8967(m, V)
	a = m.M
	if aO != 0 {
		l = aO
		goto w
	}
	d = n
	e = 747
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	cG = m.Env.PyObject_GetAttr(m, l, aP)
	a = m.M
	o = cG
	goto ad
af:
	W = *(*int32)(unsafe.Add(a, uint32(o)+8))
	X = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aS {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aS + 1
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	aW = b + 64
	s = X
	x = W
	aX = 3
	goto ag
ah:
	a3 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto f
ak:
	cP = m.G31
	cQ = m.Env.PyObject_SetAttr(m, c, a5, cP)
	a = m.M
	a7 = cQ
	goto al
am:
	cR = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[86])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cS)+72))
	if a9 == 0 {
		goto aq
	}
	cT = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	i = cT
ar:
	ba = 749
	if i == 0 {
		d = Y
		e = ba
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bb + 1
as:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	cV = m.G1
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	J = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483647), I)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto l
	}
	Z = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	if Z != 0 {
		be = Z
		goto at
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto l
	}
	be = bd
at:
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if J == 0 {
		d = I
		e = ba
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
C:
	cX = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[93])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cY)+72))
	if bj == 0 {
		goto au
	}
	cZ = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, bi)
	a = m.M
	j = cZ
av:
	bk = 750
	if j == 0 {
		d = I
		e = bk
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bl {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bl + 1
aw:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	c1 = m.G1
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	K = m.Env.PyObject_VectorcallMethod(m, c2, b+64, int32(-2147483647), aa)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bm {
		goto m
	}
	ab = bm + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	if ab != 0 {
		bo = ab
		goto ax
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn
ax:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bp
	if bp != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if K == 0 {
		d = aa
		e = bk
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	c3 = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[94])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if bt == 0 {
		goto ay
	}
	c5 = m.G31
	c6 = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, c5)
	a = m.M
	bu = c6
az:
	ac = 0
	if ac <= bu {
		goto aA
	}
	d = ac
	e = 751
	goto a
aq:
	cU = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	i = cU
	goto ar
au:
	c0 = m.Env.PyObject_GetAttr(m, c, bi)
	a = m.M
	j = c0
	goto av
ay:
	c7 = m.G31
	c8 = m.Env.PyObject_SetAttr(m, c, bs, c7)
	a = m.M
	bu = c8
	goto az
aA:
	c9 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[95])))
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(da)+72))
	if bw == 0 {
		goto aB
	}
	db = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, c, bv)
	a = m.M
	f = db
aC:
	if f != 0 {
		goto aD
	}
	d = ac
	e = 752
	goto a
aB:
	dc = m.Env.PyObject_GetAttr(m, c, bv)
	a = m.M
	f = dc
	goto aC
aD:
	dd = m.G5
	if f == dd {
		goto g
	}
	de = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[95])))
	df = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = *(*int32)(unsafe.Add(a, uint32(df)+76))
	if by == 0 {
		goto aE
	}
	dg = m.G5
	dh = m.T0[by].(func(*base.Module, int32, int32, int32) int32)(m, c, bx, dg)
	a = m.M
	bz = dh
aF:
	if 0 <= bz {
		goto aG
	}
	d = f
	e = 754
	goto a
g:
	bI = m.G5
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ <= 1073741823 {
		goto aH
	}
	t = bI
	u = f
	goto h
aE:
	di = m.G5
	dj = m.Env.PyObject_SetAttr(m, c, bx, di)
	a = m.M
	bz = dj
	goto aF
aG:
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		ae = ad
		goto aI
	}
	bA = ad + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	ae = bA
aI:
	dk = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dk
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	dl = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[96])))
	if r == 0 {
		goto ai
	}
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bB {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bB + 1
aJ:
	dm = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[97])))
	L = m.Env.PyObject_VectorcallMethod(m, dn, b+64, int32(-2147483647), r)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bC {
		goto E
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bE {
		goto F
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bF
	if bF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	if L == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto g
aH:
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = bJ + 1
	t = bK
	u = f
	goto h
aj:
	bL = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	bM = 747
	af = 0
	if bL == af {
		N = af
		O = l
		P = bM
		goto e
	}
	d = af
	e = bM
	goto a
}
func Fn9421(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cg, b, n, R, S, ay, T, az, U, aA, V, aB, W, aC, X int32
	var aD, Y, aE, Z, aF, aa, aG, ab, ch, ci, aH, cj, aI, ck, aJ, i int32
	var aK, cl, aL, cm, aM, j, aN, cn, aO, co, aP, k, aQ, cp, aR, cq int32
	var aS, l, cr, ac, cs, ad, ct, ae, cu, af, cv, ag, aT, ah, aU, ai int32
	var aV, aj, aW, ak, aX, al, aY, am, aZ, an, a0, ao, a1, a2, cw, a3 int32
	var cx, a4, ap, a5, cy, a6, cz, a7, aq, a8, cA, a9, cB, ba, ar, bb int32
	var cC, bc, cD, bd, o, cE, be, bf, cF, cG, cH, d, e, f, g, bg int32
	var t, as, at, au, av, aw, bh, cI, bi, bj, u, cJ, cK, bk, bl, bm int32
	var bn, c, bo, bp, bq, br, bs, bt, bu, bv, bw, cL, p, cM, cN, cO int32
	var cP, cQ, v, bx, by, q, bz, bA, bB, bC, bD, bE, h, w, bF, bG int32
	var x, bH, bI, y, bJ, bK, z, bL, bM, A, bN, bO, B, bP, bQ, C int32
	var bR, bS, D, bT, bU, E, bV, bW, r, F, cR, cS, cT, G, bX, bY int32
	var H, bZ, b0, I, b1, b2, J, b3, b4, K, b5, b6, L, b7, b8, N int32
	var b9, ca, O, cb, cc, P, cd, ce, cf, s int32
	var Q, cU, cV, cW, cX, cY int64
	_, _, _, _ = cE, cH, cJ, cT
	ax = 0
	cg = m.G0
	b = cg - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ax
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	n = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[98])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cV
	cW = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cW
	cX = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cX
	cY = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cY
	if l3 == ax {
		goto x
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto f
	}
	if R == 0 {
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
		goto B
	case 4:
		goto C
	case 5:
		goto D
	case 6:
		goto E
	case 7:
		goto F
	case 8:
		goto G
	case 9:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 7924
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	cE = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto P
	}
	be = o + 6181
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be
	if l2 < 5 {
		goto R
	}
	bf = 9
S:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bf
	cF = m.G10
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, o+122397, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bZ {
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = b0
	if b0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto h
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b1 {
		goto h
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b2
	if b2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b3 {
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b4
	if b4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto j
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < b5 {
		goto j
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b6
	if b6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto k
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b7 {
		goto k
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b8
	if b8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto l
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b9 {
		goto l
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ca
	if ca != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto m
	}
	cb = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < cb {
		goto m
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cc
	if cc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if P == 0 {
		goto n
	}
	cd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < cd {
		goto n
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ce
	if ce != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	cf = m.G1
	Fn8947(m, cf+7890, 1215, cf+918)
	a = m.M
	s = 0
d:
	m.G0 = b + 160
	return s
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto c
	}
	bX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bX {
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bY
	if bY != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 7924
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 30144
	cR = m.G10
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, F+122397, b+32)
	a = m.M
	goto f
a:
	bg = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[103])))
	as = *(*int32)(unsafe.Add(a, uint32(b)+128))
	at = *(*int32)(unsafe.Add(a, uint32(b)+124))
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[104])))
	if bh < 1 {
		goto H
	}
	cI = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if cI != 72 {
		goto H
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[104]))) = bj
	u = *(*int32)(unsafe.Add(a, uint32(bi+952004+bj<<2)+uint32(_consts[108])))
	base.MemoryFill(m, u, int32(0), int32(72))
	cJ = m.Env.PyObject_Init(m, u, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
T:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	bo = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bo {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bo + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = av
	bp = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bp {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bp + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = au
	bq = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = at
	br = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < br {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = br + 1
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	bs = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < bs {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = bs + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bt + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	bu = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bu {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bu + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = f
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bv + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bw + 1
ac:
	cL = m.G2
	p = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	cN = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	cO = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	cP = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107])))
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	v = Fn9271(m, cM, cL+5625, cN, c, cO, cP, cQ)
	a = m.M
	if v == 0 {
		q = c
		goto o
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		h = v
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by == 0 {
		bD = c
		bE = v
		goto I
	}
	h = v
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto p
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto p
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if x == 0 {
		goto q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bH {
		goto q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bI
	if bI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if y == 0 {
		goto r
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bJ {
		goto r
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bK
	if bK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if z == 0 {
		goto s
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		goto s
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if A == 0 {
		goto t
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if B == 0 {
		goto u
	}
	bP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bP {
		goto u
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bQ
	if bQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	C = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if C == 0 {
		goto v
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto v
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	D = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if D == 0 {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	E = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if E == 0 {
		s = h
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bV {
		s = h
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bW
	if bW != 0 {
		s = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = h
	goto d
x:
	switch l2 + -5 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto ad
	default:
		goto O
	}
y:
	ab = 0
	ch = m.G1
	ci = Fn9245(m, l3, l1+l2<<2, b+64, ab, b+112, l2, R, ch+7924, ab)
	a = m.M
	if ci < ab {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if aH != 0 {
		i = aH
		goto ae
	}
	cj = m.G30
	aI = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < aI {
		goto af
	}
	ck = m.G30
	*(*int32)(unsafe.Add(a, uint32(ck))) = aI + 1
af:
	aJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aJ
	i = aJ
ae:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aK != 0 {
		j = aK
		goto ag
	}
	cl = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < aL {
		goto ah
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = aL + 1
ah:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aM
	j = aM
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aN != 0 {
		k = aN
		goto ai
	}
	cn = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aO {
		goto aj
	}
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(co))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aP
	k = aP
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if aQ != 0 {
		l = aQ
		goto ak
	}
	cp = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < aR {
		goto al
	}
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(cq))) = aR + 1
al:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aS
	l = aS
ak:
	if 4 < uint32(l2) {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cr = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if cr != 0 {
		goto am
	}
	r = l2
	goto b
z:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aG + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	goto y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aF {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aF + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Z
	goto z
B:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = Y
	goto A
C:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = X
	goto B
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	goto C
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aB = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aB {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aB + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	az = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < az {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = az + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto F
N:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = S
	goto G
am:
	ac = l2 + 1
	if ac == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(b+112+ac<<2)))
	if cs == 0 {
		r = ac
		goto b
	}
	ad = l2 + 2
	if ad == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+112+ad<<2)))
	if ct == 0 {
		r = ad
		goto b
	}
	ae = l2 + 3
	if ae == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+112+ae<<2)))
	if cu == 0 {
		r = ae
		goto b
	}
	af = l2 + 4
	if af == 5 {
		d = j
		e = i
		f = k
		g = l
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(b+112+af<<2)))
	if cv == 0 {
		r = af
		goto b
	}
	d = j
	e = i
	f = k
	g = l
	goto a
J:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aX + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aY + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a1 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a1 + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a2 != 0 {
		ap = a2
		goto aB
	}
	cw = m.G30
	a3 = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < a3 {
		goto aC
	}
	cx = m.G30
	*(*int32)(unsafe.Add(a, uint32(cx))) = a3 + 1
aC:
	a4 = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	ap = a4
aB:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if a5 != 0 {
		aq = a5
		goto aD
	}
	cy = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < a6 {
		goto aE
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = a6 + 1
aE:
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a7
	aq = a7
aD:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a8 != 0 {
		ar = a8
		goto aF
	}
	cA = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < a9 {
		goto aG
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = a9 + 1
aG:
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ba
	ar = ba
aF:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bb != 0 {
		d = aq
		e = ap
		f = ar
		g = bb
		goto a
	}
	cC = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < bc {
		goto aH
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = bc + 1
aH:
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	d = aq
	e = ap
	f = ar
	g = bd
	goto a
K:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aW + 1
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aj
	goto J
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ai
	goto K
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aU {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ah
	goto L
ad:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aT {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aT + 1
aL:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ag
	goto M
P:
	be = o + 7131
	goto Q
R:
	bf = 5
	goto S
I:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	h = bE
	goto e
o:
	bz = m.G1
	Fn8947(m, bz+7890, 1215, bz+918)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		h = 0
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	bC = 0
	if bB != 0 {
		h = bC
		goto e
	}
	bD = q
	bE = bC
	goto I
H:
	cK = *(*int32)(unsafe.Add(a, uint32(t)+152))
	bk = m.T0[cK].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if bk != 0 {
		c = bk
		goto T
	}
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		q = bl
		goto o
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	q = bn
	goto o
}
func Fn9444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ap, b8, b, d, s, J, K, aq, L, ar, N, as, O, at, P, b9 int32
	var ca, cb, cc, au, cd, ce, cf, cg, av, ch, ci, cj, Q, aw, ck, R int32
	var ax, cl, cm, ay, cn, co, az, cp, t, aA, u, aB, cq, aC, cr, aD int32
	var v, aE, cs, aF, ct, aG, w, aH, cu, aI, cv, aJ, x, aK, cw, aL int32
	var cx, aM, y, aN, cy, aO, cz, aP, z, aQ, cA, aR, cB, aS, A, aT int32
	var cC, aU, cD, aV, B, cE, S, cF, T, aW, U, aX, V, aY, W, aZ int32
	var cG, cH, a0, cI, cJ, cK, cL, a1, cM, cN, cO, X, a2, cP, Y, a3 int32
	var cQ, cR, a4, cS, cT, a5, cU, C, a6, Z, a7, cV, a8, cW, a9, aa int32
	var ba, cX, bb, cY, bc, ab, bd, cZ, be, c0, bf, ac, bg, c1, bh, c2 int32
	var bi, ad, bj, c3, bk, c4, bl, ae, bm, c5, bn, c6, bo, af, bp, c7 int32
	var bq, c8, br, o, c9, bs, bt, da, db, dc, e, f, g, h, i, j int32
	var k, l, bu, D, ag, ah, ai, aj, ak, al, am, bv, dd, bw, bx, E int32
	var de, df, by, bz, bA, bB, c, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, bQ, dg, p, dh, di, dj, dk, dl, F, bR, bS int32
	var q, bT, bU, bV, bW, bX, bY, r, an, G, bZ, b0, b1, b2, H, dm int32
	var dn, do, ao, I, b3, b4, b5, b6, b7 int32
	var n, dp, dq, dr, ds, dt, du, dv, dw int64
	_, _, _, _ = c9, dc, de, do
	ap = 0
	b8 = m.G0
	b = b8 - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = ap
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	d = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = dp
	dq = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dq
	dr = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dr
	ds = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ds
	dt = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dt
	du = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dw
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ap {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	case 4:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 35735
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 30144
	c9 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto s
	}
	bs = o + 6181
t:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	if l2 < 2 {
		goto u
	}
	bt = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, o+122397, b)
	a = m.M
c:
	ao = 0
w:
	I = *(*int32)(unsafe.Add(a, uint32(b+128+ao)))
	if I == 0 {
		goto d
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b3 {
		goto d
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b4
	if b4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
d:
	b5 = ao + 4
	if b5 != 60 {
		ao = b5
		goto w
	}
	b6 = m.G1
	Fn8947(m, b6+35701, 1540, b6+918)
	a = m.M
	b7 = 0
x:
	m.G0 = b + 192
	return b7
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 35735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 30144
	dm = m.G10
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	do = m.Env.PyErr_Format(m, dn, H+122397, b+32)
	a = m.M
	goto c
a:
	bu = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[118])))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+152))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	ai = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[119])))
	if bv < 1 {
		goto m
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if dd != 132 {
		goto m
	}
	bw = m.G1
	bx = bv + -1
	*(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[119]))) = bx
	E = *(*int32)(unsafe.Add(a, uint32(bw+952004+bx<<2)+uint32(_consts[123])))
	base.MemoryFill(m, E, int32(0), int32(132))
	de = m.Env.PyObject_Init(m, E, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, E)
	a = m.M
	c = E
y:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = am
	bC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bC {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bC + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = al
	bD = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bD {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bD + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ak
	bE = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bE {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aj
	bF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bF {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bF + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ai
	bG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bG + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ah
	bH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bH {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bH + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ag
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bI {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bI + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	bJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bJ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bJ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = g
	bK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bK {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bK + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bL + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = h
	bM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bM {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bM + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = i
	bN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bN {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bN + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = j
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bO + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = k
	bP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bP {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bP + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l
	bQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bQ {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bQ + 1
N:
	dg = m.G2
	p = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
	di = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	dj = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[122])))
	dl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[78])))
	F = Fn9271(m, dh, dg+5634, di, c, dj, dk, dl)
	a = m.M
	if F == 0 {
		q = c
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		r = F
		goto b
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bS
	if bS == 0 {
		bX = F
		bY = c
		goto n
	}
	r = F
b:
	an = 0
O:
	G = *(*int32)(unsafe.Add(a, uint32(b+128+an)))
	if G == 0 {
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bZ {
		goto f
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b0
	if b0 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	b1 = an + 4
	if b1 != 60 {
		an = b1
		goto O
	}
	b7 = r
	goto x
g:
	switch l2 + -2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto P
	default:
		goto r
	}
h:
	P = 0
	b9 = m.G1
	ca = Fn9245(m, l3, l1+l2<<2, b+64, P, b+128, l2, J, b9+35735, P)
	a = m.M
	if ca < P {
		goto c
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cb != 0 {
		goto Q
	}
	cc = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < au {
		goto R
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = au + 1
R:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ce
Q:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cf != 0 {
		goto S
	}
	cg = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < av {
		goto T
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = av + 1
T:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ci
S:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = Q
U:
	ck = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ck != 0 {
		goto W
	}
	R = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = R
W:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cl != 0 {
		goto Y
	}
	cm = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ay {
		goto Z
	}
	cn = m.G5
	*(*int32)(unsafe.Add(a, uint32(cn))) = ay + 1
Z:
	co = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = co
Y:
	az = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if az != 0 {
		u = az
		goto aa
	}
	cp = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[117])))
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aA + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = t
	u = t
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if aB != 0 {
		v = aB
		goto ac
	}
	cq = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aC {
		goto ad
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aC + 1
ad:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aD
	v = aD
ac:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if aE != 0 {
		w = aE
		goto ae
	}
	cs = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aF {
		goto af
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = aG
	w = aG
ae:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aH != 0 {
		x = aH
		goto ag
	}
	cu = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aI {
		goto ah
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aI + 1
ah:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = aJ
	x = aJ
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if aK != 0 {
		y = aK
		goto ai
	}
	cw = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < aL {
		goto aj
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = aL + 1
aj:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = aM
	y = aM
ai:
	aN = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aN != 0 {
		z = aN
		goto ak
	}
	cy = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < aO {
		goto al
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = aO + 1
al:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = aP
	z = aP
ak:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aQ != 0 {
		A = aQ
		goto am
	}
	cA = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aR {
		goto an
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aR + 1
an:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aS
	A = aS
am:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if aT != 0 {
		B = aT
		goto ao
	}
	cC = m.G31
	aU = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < aU {
		goto ap
	}
	cD = m.G31
	*(*int32)(unsafe.Add(a, uint32(cD))) = aU + 1
ap:
	aV = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = aV
	B = aV
ao:
	if 1 < uint32(l2) {
		e = w
		f = u
		g = v
		h = x
		i = y
		j = z
		k = A
		l = B
		goto a
	}
	cE = *(*int32)(unsafe.Add(a, uint32(b+128+l2<<2)))
	if cE == 0 {
		b2 = l2
		goto l
	}
	S = l2 + 1
	if S == 2 {
		e = w
		f = u
		g = v
		h = x
		i = y
		j = z
		k = A
		l = B
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(b+128+S<<2)))
	if cF == 0 {
		b2 = S
		goto l
	}
	e = w
	f = u
	g = v
	h = x
	i = y
	j = z
	k = A
	l = B
	goto a
i:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = O
	goto h
j:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = N
	goto i
k:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ar {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ar + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = L
	goto j
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aq {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = K
	goto k
o:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aY {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aY + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aZ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aZ {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aZ + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	cG = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cG != 0 {
		goto aw
	}
	cH = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < a0 {
		goto ax
	}
	cI = m.G5
	*(*int32)(unsafe.Add(a, uint32(cI))) = a0 + 1
ax:
	cJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cJ
aw:
	cK = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if cK != 0 {
		goto ay
	}
	cL = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < a1 {
		goto az
	}
	cM = m.G5
	*(*int32)(unsafe.Add(a, uint32(cM))) = a1 + 1
az:
	cN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cN
ay:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cO != 0 {
		goto aA
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
aA:
	cP = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cP != 0 {
		goto aC
	}
	Y = *(*int32)(unsafe.Add(a, uint32(s)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Y
aC:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cQ != 0 {
		goto aE
	}
	cR = m.G5
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < a4 {
		goto aF
	}
	cS = m.G5
	*(*int32)(unsafe.Add(a, uint32(cS))) = a4 + 1
aF:
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cT
aE:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if a5 != 0 {
		Z = a5
		goto aG
	}
	cU = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[117])))
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a6 + 1
aH:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = C
	Z = C
aG:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if a7 != 0 {
		aa = a7
		goto aI
	}
	cV = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < a8 {
		goto aJ
	}
	cW = m.G5
	*(*int32)(unsafe.Add(a, uint32(cW))) = a8 + 1
aJ:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = a9
	aa = a9
aI:
	ba = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ba != 0 {
		ab = ba
		goto aK
	}
	cX = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < bb {
		goto aL
	}
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(cY))) = bb + 1
aL:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bc
	ab = bc
aK:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bd != 0 {
		ac = bd
		goto aM
	}
	cZ = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < be {
		goto aN
	}
	c0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c0))) = be + 1
aN:
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bf
	ac = bf
aM:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bg != 0 {
		ad = bg
		goto aO
	}
	c1 = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < bh {
		goto aP
	}
	c2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c2))) = bh + 1
aP:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bi
	ad = bi
aO:
	bj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bj != 0 {
		ae = bj
		goto aQ
	}
	c3 = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < bk {
		goto aR
	}
	c4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c4))) = bk + 1
aR:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bl
	ae = bl
aQ:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bm != 0 {
		af = bm
		goto aS
	}
	c5 = m.G5
	bn = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bn {
		goto aT
	}
	c6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(c6))) = bn + 1
aT:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = bo
	af = bo
aS:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bp != 0 {
		e = ab
		f = Z
		g = aa
		h = ac
		i = ad
		j = ae
		k = af
		l = bp
		goto a
	}
	c7 = m.G31
	bq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < bq {
		goto aU
	}
	c8 = m.G31
	*(*int32)(unsafe.Add(a, uint32(c8))) = bq + 1
aU:
	br = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = br
	e = ab
	f = Z
	g = aa
	h = ac
	i = ad
	j = ae
	k = af
	l = br
	goto a
p:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aX {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aX + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto o
P:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto p
s:
	bs = o + 7131
	goto t
u:
	bt = 2
	goto v
n:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	r = bX
	goto b
e:
	bT = m.G1
	Fn8947(m, bT+35701, 1540, bT+918)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		r = 0
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	bW = 0
	if bV != 0 {
		r = bW
		goto b
	}
	bX = bW
	bY = q
	goto n
m:
	df = *(*int32)(unsafe.Add(a, uint32(D)+152))
	by = m.T0[df].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if by != 0 {
		c = by
		goto y
	}
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		q = bz
		goto e
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	q = bB
	goto e
}
func Fn10255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, S, bh, t, T, D, U, E, V, bi, bj, F, W, G, X int32
	var u, bk, bl, bm, bn, bo, Y, H, I, Z, bp, aa, ab, J, i, j int32
	var bq, br, bs, bt, ac, bu, d, ad, K, bv, ae, af, bw, bx, ag, by int32
	var bz, n, ah, ai, aj, ak, al, bA, L, bB, o, am, an, bC, bD, bE int32
	var ao, e, bF, bG, N, O, ap, aq, ar, as, at, p, k, au, av, h int32
	var aw, ax, ay, az, bH, aA, bI, aB, bJ, bK, aC, aD, aE, bL, aF, bM int32
	var aG, bN, bO, aH, aI, bP, P, bQ, q, aJ, aK, bR, bS, bT, aL, f int32
	var bU, aM, bV, aN, bW, bX, g, aO, aP, bY, aQ, bZ, aR, b0, b1, aS int32
	var v, aT, aU, aV, aW, b2, aX, b3, b4, aY, aZ, a0, a1, a2, a3, w int32
	var x, a4, a5, Q, R, c, a6, l, y, a7, a8, z, a9, ba, r, A int32
	var b5, b6, b7, B, bb, bc, C, bd, be, bf, s int32
	var b8 int64
	_, _ = bm, b7
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bh
	b8 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b8
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 30144
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, u+122397, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto g
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		goto g
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	bf = m.G1
	Fn10022(m, bf+100317, 485, bf+1667)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 30144
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, A+122397, b+32)
	a = m.M
	goto c
A:
	r = i + 2
	goto b
B:
	r = i + 3
	goto b
f:
	bu = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ad = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[126])))
	ae = Fn10241(m, K, bv)
	a = m.M
	if ad <= ae {
		goto C
	}
	c = 487
a:
	a6 = m.G1
	Fn10022(m, a6+100317, c, a6+1667)
	a = m.M
	l = ad
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		s = l
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		s = l
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		s = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	s = l
	goto e
n:
	Y = (2 - l2) & 3
	if Y == 0 {
		J = l2
		goto D
	}
	H = l2
	I = b + 72 + l2<<2
	Z = Y
E:
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if bp == 0 {
		r = H
		goto b
	}
	aa = H + 1
	ab = Z + -1
	if ab != 0 {
		H = aa
		I = I + 4
		Z = ab
		goto E
	}
	J = aa
D:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 72 + J<<2
F:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		r = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto G
	}
	r = i + 1
	goto b
x:
	bn = m.G1
	bo = Fn10194(m, l3, T, b+56, b+72, l2, t, bn+102489)
	a = m.M
	if bo < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto z
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bi = m.G1
	bj = Fn10194(m, l3, T, b+56, b+72, l2, t, bi+102489)
	a = m.M
	if bj < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto l
G:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto A
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto B
	}
	ac = i + 4
	if ac != 2 {
		i = ac
		j = j + 16
		goto F
	}
	goto f
C:
	if ae == 0 {
		goto L
	}
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = af
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	ag = 488
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	n = Fn10021(m, bz, b+60, -2147483647)
	a = m.M
	if n == af {
		c = ag
		goto a
	}
	ah = 0
	Fn10055(m, n, ah, ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ai {
		c = ag
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aj
	ak = 488
	if aj == 0 {
		Q = n
		R = ak
		goto i
	}
	c = ak
	goto a
i:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	c = R
	goto a
L:
	al = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[128])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[129])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bA, L, bB)
	a = m.M
	if o == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		e = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = am + 1
	e = o
o:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G43
	if bF == bG {
		goto N
	}
	at = b + 60
	p = e
	k = 0
	au = -2147483648
O:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	h = Fn10021(m, p, at, au)
	a = m.M
	if k == av {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto j
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	if h != 0 {
		goto P
	}
	c = 490
	goto a
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto q
	}
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, an, bD)
	a = m.M
	if bE != 0 {
		goto Q
	}
	c = 490
	goto a
q:
	ao = Fn10029(m, L)
	a = m.M
	if ao != 0 {
		e = ao
		goto o
	}
	c = 490
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
N:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
R:
	aq = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aq + 1
S:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	at = b + 56
	p = N
	k = O
	au = 1
	goto O
P:
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[130])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if aB == 0 {
		goto T
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32, int32) int32)(m, d, aA, h)
	a = m.M
	aC = bJ
U:
	if 0 <= aC {
		goto V
	}
	w = h
	x = 490
W:
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		c = x
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		c = x
		goto a
	}
	Q = w
	R = x
	goto i
T:
	bK = m.Env.PyObject_SetAttr(m, d, aA, h)
	a = m.M
	aC = bK
	goto U
V:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	bL = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[131])))
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bM)+76))
	if aG == 0 {
		goto X
	}
	bN = m.T0[aG].(func(*base.Module, int32, int32, int32) int32)(m, d, aF, K)
	a = m.M
	aH = bN
Y:
	if 0 <= aH {
		goto Z
	}
	c = 492
	goto a
X:
	bO = m.Env.PyObject_SetAttr(m, d, aF, K)
	a = m.M
	aH = bO
	goto Y
Z:
	aI = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[128])))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[132])))
	bQ = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bP, P, bQ)
	a = m.M
	if q == 0 {
		goto aa
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		f = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ + 1
	f = q
t:
	bU = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[133])))
	bV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aN == 0 {
		goto ab
	}
	bW = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, f, aM)
	a = m.M
	g = bW
ac:
	if g != 0 {
		goto ad
	}
	w = f
	x = 493
	goto W
aa:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto u
	}
	bR = m.G11
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aK, bS)
	a = m.M
	if bT != 0 {
		goto ae
	}
	c = 493
	goto a
u:
	aL = Fn10029(m, P)
	a = m.M
	if aL != 0 {
		f = aL
		goto t
	}
	c = 493
	goto a
ae:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ab:
	bX = m.Env.PyObject_GetAttr(m, f, aM)
	a = m.M
	g = bX
	goto ac
ad:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bY = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[134])))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aR == 0 {
		goto af
	}
	b0 = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, d, aQ, g)
	a = m.M
	aS = b0
ag:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if aS < 0 {
		goto ah
	}
	if 1073741823 < v {
		goto w
	}
	aT = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aU = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[135])))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[136])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aX == 0 {
		goto ai
	}
	b3 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, aV)
	a = m.M
	aY = b3
aj:
	if 0 <= aY {
		goto ak
	}
	c = 494
	goto a
af:
	b1 = m.Env.PyObject_SetAttr(m, d, aQ, g)
	a = m.M
	aS = b1
	goto ag
ah:
	if v <= 1073741823 {
		goto al
	}
	c = 493
	goto a
ai:
	b4 = m.Env.PyObject_SetAttr(m, d, aW, aV)
	a = m.M
	aY = b4
	goto aj
ak:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		l = aZ
		goto m
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	l = a1
	goto m
al:
	a2 = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	a3 = 493
	if a2 != 0 {
		c = a3
		goto a
	}
	Q = g
	R = a3
	goto i
}
func Fn10966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, cr, b, cs, ag, ah, ay, ct, cu, r, P, cv, cw, cx, Q, az int32
	var j, ai, cy, aA, cz, aB, cA, R, cB, cC, cD, aC, aD, cE, c, cF int32
	var S, cG, aE, aF, aG, aH, F, cH, aj, s, cI, aI, ak, aJ, al, aK int32
	var cJ, t, d, e, aL, aM, cK, cL, D, aN, aO, cM, aP, aQ, aR, aS int32
	var aT, aU, aV, aW, aX, G, cN, aY, cO, am, an, u, k, cP, aZ, cQ int32
	var cR, cS, cT, cU, ao, cV, a0, ap, a1, cW, a2, aq, a3, cX, cY, ar int32
	var a4, a5, cZ, a6, c0, c1, f, c2, a7, c3, c4, c5, c6, c7, a8, a9 int32
	var ba, bb, bc, bd, c8, as, c9, H, be, bf, da, db, dc, dd, de, bg int32
	var g, df, bh, dg, bi, dh, di, h, dj, bj, bk, bl, bm, dk, dl, at int32
	var au, bn, bo, bp, bq, E, v, br, bs, dm, bt, dn, w, bu, T, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, do, bE, bF, bG, U, bH, bI, V int32
	var bJ, bK, W, bL, bM, bN, X, bO, bP, bQ, bR, bS, bT, bU, bV, bW int32
	var av, I, J, bX, bY, bZ, b0, b1, x, y, z, A, B, C, b2, Y int32
	var b3, b4, b5, b6, b7, b8, Z, b9, ca, l, n, o, K, L, p, aa int32
	var cb, cc, ab, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, dp, ac, dq int32
	var aw, ad, ae, cn, q, i, af, co, cp, cq, N, O int32
	var dr int64
	_, _ = cx, cD
	ax = 0
	cr = m.G0
	b = cr - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ax
	cs = m.G1
	dr = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dr
	if l3 == ax {
		goto C
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto a
	}
	if ag == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 66082
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 122975
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, R+122397, b)
	a = m.M
a:
	cq = m.G1
	Fn10781(m, cq+65987, 142, cq+884)
	a = m.M
	N = 0
	O = b
d:
	m.G0 = O + 80
	return N
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	cF = m.G1
	if c != 0 {
		goto W
	}
	S = 0
	l = S
	n = S
	o = S
	K = cF + 884
	L = 148
	p = S
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa == 0 {
		goto j
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < cb {
		goto j
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cc
	if cc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
j:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ab == 0 {
		goto k
	}
	cd = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cd {
		goto k
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ce
	if ce != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	cf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < cf {
		goto l
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cg
	if cg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if o == 0 {
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ch {
		goto m
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ci
	if ci != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cj {
		goto n
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ck
	if ck != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		goto o
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto o
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	dp = m.G1
	Fn10781(m, dp+65987, L, K)
	a = m.M
	ac = 0
F:
	if c == 0 {
		q = ac
		i = b
		goto f
	}
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	aw = dq
	ad = ac
	ae = b
X:
	if 1073741823 < aw {
		q = ad
		i = ae
		goto f
	}
	cn = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		q = ad
		i = ae
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = ad
	i = ae
f:
	af = *(*int32)(unsafe.Add(a, uint32(i)+52))
	if af == 0 {
		N = q
		O = i
		goto d
	}
	co = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < co {
		N = q
		O = i
		goto d
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cp
	if cp != 0 {
		N = q
		O = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	N = q
	O = i
	goto d
Y:
	cE = m.Env.PyObject_GetAttr(m, j, aA)
	a = m.M
	c = cE
	goto E
Z:
	if r == 0 {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aC {
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
p:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	cy = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[138])))
	cz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aB == ai {
		goto Y
	}
	cA = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, j, aA)
	a = m.M
	c = cA
	goto E
C:
	if l2 != 1 {
		goto V
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = az + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	j = Q
	goto p
D:
	ct = m.G1
	cu = Fn10947(m, l3, l1+l2<<2, b+56, b+52, l2, ag, ct+66082)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cu < 0 {
		goto Z
	}
	if l2 != 0 {
		j = r
		goto p
	}
	if r != 0 {
		j = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 66082
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 122975
	cv = m.G10
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, P+122397, b+32)
	a = m.M
	goto a
U:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto D
W:
	cG = m.G5
	if c != cG {
		goto ac
	}
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		q = aE
		i = b
		goto f
	}
	aG = m.G5
	aH = aF + 1
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aw = aH
	ad = aG
	ae = b
	goto X
ac:
	F = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cH = *(*int32)(unsafe.Add(a, uint32(F)+92))
	aj = cH
ad:
	s = *(*int32)(unsafe.Add(a, uint32(aj)))
	if s == 0 {
		goto ae
	}
	cI = m.G5
	if s != cI {
		goto af
	}
ae:
	aI = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aI != 0 {
		aj = aI
		goto ad
	}
	ak = 0
	t = ak
	d = ak
	e = ak
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ah:
	aM = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cL, b+56, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto G
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	cM = m.G1
	if D == 0 {
		goto ai
	}
	aP = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aP {
		goto H
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aQ
	if aQ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	if d == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if t == 0 {
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto r
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if e == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW == 0 {
		goto I
	}
b:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < bV {
		ac = bU
		goto F
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = bV + 1
	ac = bW
	goto F
af:
	aJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aJ + 1
aj:
	al = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
ak:
	cJ = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	d = al
	e = cJ
	goto ag
g:
	b2 = *(*int32)(unsafe.Add(a, uint32(F)+92))
	Y = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = t
	if Y == 0 {
		goto s
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b3 {
		goto s
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b4
	if b4 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
s:
	if d == 0 {
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b5 {
		goto t
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b6
	if b6 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		l = x
		n = y
		o = z
		K = A
		L = B
		p = C
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < b9 {
		l = x
		n = y
		o = z
		K = A
		L = B
		p = C
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ca
	if ca != 0 {
		l = x
		n = y
		o = z
		K = A
		L = B
		p = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	l = x
	n = y
	o = z
	K = A
	L = B
	p = C
	goto e
J:
	b1 = 0
	x = b1
	y = b1
	z = bX
	A = bY
	B = bZ
	C = b0
	goto g
c:
	bX = 0
	bY = I
	bZ = J
	b0 = G
	goto J
K:
	av = 0
	x = av
	y = av
	z = av
	A = an
	B = am
	C = G
	goto g
I:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
ai:
	aX = 153
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	cN = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(F)+88))
	cO = m.G67
	if aY == 0 {
		I = cN + 884
		J = aX
		goto c
	}
	if D != 0 {
		goto al
	}
	am = 153
am:
	if D != 0 {
		goto an
	}
	an = cM + 884
ao:
	u = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cO)))
	if u == k {
		goto v
	}
	cP = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+84))
	if aZ&67108864 == 0 {
		goto ap
	}
	cQ = Fn10800(m, u, k)
	a = m.M
	ar = cQ
L:
	if ar == 0 {
		goto K
	}
v:
	a4 = m.G1
	Fn10781(m, a4+65987, am, an)
	a = m.M
	Fn10782(m, F, b+76, b+72, b+68)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[141])))
	cZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if a6 == 0 {
		goto aq
	}
	c0 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, j, a5)
	a = m.M
	f = c0
ar:
	c2 = m.G1
	a7 = 155
	if f != 0 {
		goto as
	}
	I = c2 + 884
	J = a7
	goto c
al:
	am = 0
	goto am
an:
	an = 0
	goto ao
ap:
	cR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+84))
	if -1 < cS {
		goto h
	}
	if -1 < aZ {
		goto h
	}
	cT = *(*int32)(unsafe.Add(a, uint32(u)+84))
	if cT&1073741824 == 0 {
		goto h
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cU&64 == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(u)+172))
	if ao == 0 {
		goto at
	}
	cV = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if 1 <= a0 {
		goto au
	}
	I = cV + 884
	J = aX
	goto c
h:
	cY = m.Env.PyErr_GivenExceptionMatches(m, u, k)
	a = m.M
	ar = cY
	goto L
at:
	aq = u
av:
	if aq == 0 {
		goto aw
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(aq)+128))
	if a3 != k {
		aq = a3
		goto av
	}
	goto v
au:
	ap = ao + 16
	a1 = a0
ax:
	cW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cW == k {
		goto v
	}
	a2 = a1 + -1
	if a2 != 0 {
		ap = ap + 4
		a1 = a2
		goto ax
	}
	goto K
aw:
	cX = m.G14
	ar = base.B2i32(k == cX)
	goto L
aq:
	c1 = m.Env.PyObject_GetAttr(m, j, a5)
	a = m.M
	f = c1
	goto ar
as:
	c3 = m.G31
	if f == c3 {
		goto M
	}
	c4 = m.G30
	if f == c4 {
		goto M
	}
	c5 = m.G5
	if f != c5 {
		goto ay
	}
M:
	c6 = m.G31
	ba = base.B2i32(f == c6)
az:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto N
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
N:
	if ba == 0 {
		goto i
	}
	bd = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[142])))
	as = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[143])))
	c9 = *(*int32)(unsafe.Add(a, uint32(as)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c8, as, c9)
	a = m.M
	if H == 0 {
		goto aA
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		g = H
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = be + 1
	g = H
O:
	df = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[144])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if bi == 0 {
		goto aB
	}
	dh = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	h = dh
aC:
	dj = m.G1
	bj = 156
	if h != 0 {
		goto aD
	}
	bk = 0
	x = g
	y = bk
	z = bk
	A = dj + 884
	B = bj
	C = G
	goto g
ay:
	c7 = m.G1
	a8 = 0
	a9 = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if a8 <= a9 {
		ba = a9
		goto az
	}
	bX = a8
	bY = c7 + 884
	bZ = a7
	b0 = f
	goto J
i:
	U = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if U == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto x
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		goto x
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
x:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bL {
		goto y
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bM
	if bM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(F)+92))
	X = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = t
	if X == 0 {
		goto z
	}
	bO = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bO {
		goto z
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bP
	if bP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
z:
	if d == 0 {
		goto A
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto A
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bR
	if bR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if e == 0 {
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bS {
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bT
	if bT != 0 {
		goto b
	}
	goto I
aA:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto P
	}
	da = m.G1
	db = m.G11
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = m.Env.PyErr_GivenExceptionMatches(m, bf, dc)
	a = m.M
	if dd != 0 {
		goto aE
	}
	I = da + 884
	J = 156
	goto c
P:
	de = m.G1
	bg = Fn10802(m, as)
	a = m.M
	if bg != 0 {
		g = bg
		goto O
	}
	I = de + 884
	J = 156
	goto c
aE:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto P
aB:
	di = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	h = di
	goto aC
aD:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto Q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
Q:
	dk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dl = m.G43
	if dk == dl {
		goto aF
	}
	E = h
	v = 0
	br = b + 60
	bs = -2147483647
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	dm = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	bt = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dn
	w = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[146])))
	if w == 0 {
		bC = E
		bD = v
		goto aH
	}
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bu + 1
aI:
	T = m.Env.PyObject_Vectorcall(m, E, br, bs, w)
	a = m.M
	if v == 0 {
		goto B
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		goto B
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	bx = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bx {
		goto R
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = by
	if by != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto S
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
S:
	if T != 0 {
		goto aJ
	}
	bB = 0
	bC = bB
	bD = bB
aH:
	do = m.G1
	bE = 0
	x = bE
	y = bC
	z = bD
	A = do + 884
	B = bj
	C = bE
	goto g
aF:
	at = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
aK:
	bo = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < bo {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = bo + 1
aL:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto T
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
T:
	E = at
	v = au
	br = b + 56
	bs = 2
	goto aG
aJ:
	bF = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bF {
		goto i
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bG
	if bG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto i
}
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cg, b, ao, V, W, ap, X, aq, Y, ar, ch, ci, as, cj, E int32
	var at, F, ck, Z, cl, G, au, aa, ab, av, ac, aw, cm, H, ax, w int32
	var cn, ay, az, co, cp, cq, p, d, ad, cr, ae, I, af, aA, aB, ag int32
	var cs, aC, ah, aD, ct, cu, aE, cv, aF, cw, cx, h, ai, aG, aH, cy int32
	var cz, g, aI, aj, aJ, aK, aL, cA, cB, cC, cD, aM, aN, aO, aP, aQ int32
	var cE, ak, cF, x, aR, aS, cG, cH, cI, aT, cJ, aU, cK, aV, cL, cM int32
	var c, aW, aX, y, e, aY, cN, cO, cP, aZ, cQ, cR, cS, al, cT, cU int32
	var cV, cW, a0, cX, a1, cY, cZ, l, c0, c1, c2, a2, a3, c3, c4, J int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, i, c5, bf, c6, bg int32
	var c7, c8, j, bh, bi, bj, bk, bl, k, q, r, s, t, bm, bn, bo int32
	var bp, c9, da, am, an, bq, br, bs, bt, bu, n, bv, u, db, bw, dc int32
	var o, bx, K, by, bz, bA, bB, bC, bD, bE, bF, bG, z, A, B, C int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dd, de, L, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, f, b0, v, N, b1, b2, O, b3, b4, P int32
	var b5, b6, b7, Q, df, dg, dh, R, b8, b9, S, ca, cb, T, cc, cd int32
	var ce, cf, D int32
	var di, dj int64
	_, _, _ = cn, cq, dh
	U = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	if l3 == U {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 34434
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	cn = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	ay = w + 6181
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto V
	}
	az = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, w+122397, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	ca = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ca {
		goto i
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cb
	if cb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto j
	}
	cc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cc {
		goto j
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cd
	if cd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	ce = m.G1
	cf = 884
	Fn10781(m, ce+34236, cf, ce+cf)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto e
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b8 {
		goto e
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b9
	if b9 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 34434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30144
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+122397, b+32)
	a = m.M
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = m.G67
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	if ae == I {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if af == 0 {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if aA < 1 {
		goto k
	}
	aB = aA
	ag = af + 16
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cs == I {
		goto g
	}
	aC = aB + -1
	if aC == 0 {
		goto k
	}
	aB = aC
	ag = ag + 4
	goto Y
t:
	switch l2 + -2 {
	case 0:
		aa = U
		goto y
	case 1:
		goto Z
	default:
		goto S
	}
u:
	ch = m.G1
	ci = Fn10947(m, l3, l1+l2<<2, b+80, b+64, l2, V, ch+34434)
	a = m.M
	if ci < 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as != 0 {
		F = as
		goto aa
	}
	cj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[149])))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
aa:
	if 1 < uint32(l2) {
		p = F
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ck == 0 {
		b7 = l2
		goto x
	}
	Z = l2 + 1
	if Z == 2 {
		p = F
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if cl == 0 {
		b7 = Z
		goto x
	}
	p = F
	goto d
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto v
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto w
y:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	if aa != 0 {
		p = aa
		goto d
	}
	cm = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[149])))
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	p = H
	goto d
Z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = au + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	aa = G
	goto y
T:
	ay = w + 7131
	goto U
V:
	az = 2
	goto W
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto m
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b1 {
		goto m
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b2
	if b2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto n
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto n
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b4
	if b4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		D = v
		goto f
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b5 {
		D = v
		goto f
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b6
	if b6 != 0 {
		D = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = v
	goto f
a:
	b0 = m.G1
	Fn10781(m, b0+34236, f, b0+884)
	a = m.M
	v = 0
	goto l
z:
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
	f = bZ
	goto a
b:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ad
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	L = m.Env.PyObject_VectorcallMethod(m, de, b+80, int32(-2147483646), int32(0))
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto A
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bS
	if bS != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if L != 0 {
		goto ak
	}
	f = 896
	goto a
B:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto b
al:
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		goto b
	}
	bP = K
	goto B
C:
	if A == 0 {
		goto o
	}
	bH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bH {
		goto o
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bI
	if bI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if z == 0 {
		f = B
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bL {
		f = B
		goto a
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bM
	if bM == 0 {
		bY = z
		bZ = B
		goto z
	}
	f = B
	goto a
am:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	da = m.G43
	if c9 == da {
		goto an
	}
	bu = b + 80 | 4
	n = 0
	bv = -2147483645
	u = j
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	db = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bw = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	o = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
	if o == 0 {
		bF = n
		bG = u
		goto ap
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bx + 1
aq:
	K = m.Env.PyObject_Vectorcall(m, u, bu, bv, o)
	a = m.M
	if n == 0 {
		goto q
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		goto q
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bC {
		goto F
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bD
	if bD != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if K != 0 {
		goto al
	}
	bE = 0
	bF = bE
	bG = bE
ap:
	z = 0
	A = bF
	B = 888
	C = bG
	goto C
c:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	z = q
	A = r
	B = s
	C = t
	goto C
H:
	k = bi
	q = 0
	r = bj
	s = bk
	t = bl
	goto c
r:
	c5 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[144])))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bg == 0 {
		goto ar
	}
	c7 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, i, bf)
	a = m.M
	j = c7
as:
	if j != 0 {
		goto am
	}
	bh = 0
	bi = i
	bj = bh
	bk = 888
	bl = bh
	goto H
at:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		f = ai
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	be = 887
	if bd != 0 {
		f = be
		goto a
	}
	bY = g
	bZ = be
	goto z
k:
	cJ = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[152])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aV == 0 {
		goto au
	}
	cL = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	c = cL
av:
	aW = 890
	if c == 0 {
		f = aW
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aX + 1
aw:
	y = 891
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ax
	}
	bi = c
	bj = 0
	bk = y
	bl = c
	goto H
g:
	cu = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[152])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aF == 0 {
		goto ay
	}
	cw = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	h = cw
az:
	ai = 887
	if h == 0 {
		f = ai
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aG + 1
aA:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483647), aH)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto s
	}
	aj = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	if aj != 0 {
		aK = aj
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto s
	}
	aK = aJ
aB:
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		f = ai
		goto a
	}
	cA = m.G31
	if g == cA {
		goto I
	}
	cB = m.G30
	if g == cB {
		goto I
	}
	cC = m.G5
	if g != cC {
		goto aC
	}
I:
	cD = m.G31
	aN = base.B2i32(g == cD)
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto J
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if aN == 0 {
		goto b
	}
	aQ = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[142])))
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[143])))
	cF = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cE, ak, cF)
	a = m.M
	if x == 0 {
		goto aE
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
	i = x
	goto r
X:
	ah = ae
aF:
	if ah == 0 {
		goto aG
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ah)+128))
	if aD != I {
		ah = aD
		goto aF
	}
	goto g
aG:
	ct = m.G14
	if I != ct {
		goto k
	}
	goto g
ay:
	cx = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	h = cx
	goto az
aC:
	aM = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aM < 0 {
		goto at
	}
	aN = aM
	goto aD
aE:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto K
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aS, cH)
	a = m.M
	if cI != 0 {
		goto aH
	}
	f = 888
	goto a
K:
	aT = Fn10802(m, ak)
	a = m.M
	if aT != 0 {
		i = aT
		goto r
	}
	f = 888
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
au:
	cM = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	c = cM
	goto av
ax:
	aY = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[154])))
	cP = m.Env.PyDict_SetItem(m, e, cO, p)
	a = m.M
	if !(aY <= cP) {
		k = c
		q = aY
		r = e
		s = y
		t = c
		goto c
	}
	aZ = 0
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[155])))
	cS = m.Env.PyDict_SetItem(m, e, cR, ad)
	a = m.M
	if !(aZ <= cS) {
		k = c
		q = aZ
		r = e
		s = y
		t = c
		goto c
	}
	al = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[156])))
	cV = m.Env.PyDict_SetItem(m, e, cU, d)
	a = m.M
	if !(al <= cV) {
		k = c
		q = al
		r = e
		s = y
		t = c
		goto c
	}
	cW = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[157])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a1 == 0 {
		goto aI
	}
	cY = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	l = cY
aJ:
	if l != 0 {
		goto aK
	}
	k = c
	q = al
	r = e
	s = 894
	t = c
	goto c
aI:
	cZ = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	l = cZ
	goto aJ
aK:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[158])))
	c2 = m.Env.PyDict_SetItem(m, e, c1, l)
	a = m.M
	if !(0 <= c2) {
		k = c
		q = l
		r = e
		s = y
		t = c
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto L
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c4, b+80, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto M
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto N
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto O
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if J == 0 {
		f = aW
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto b
	}
	bP = J
	goto B
ar:
	c8 = m.Env.PyObject_GetAttr(m, i, bf)
	a = m.M
	j = c8
	goto as
an:
	am = *(*int32)(unsafe.Add(a, uint32(j)+8))
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bq {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bq + 1
aL:
	br = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < br {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = br + 1
aM:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto P
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bu = b + 80
	n = an
	bv = 4
	u = am
	goto ao
ak:
	bT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bT {
		goto Q
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bU
	if bU != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < bW {
		v = bV
		goto l
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = bW + 1
	v = bX
	goto l
}
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b8, c, b9, d, ca, al, cb, cc, cd, ce, am, U, cf, an, cg, ch int32
	var e, ci, cj, ck, cl, ao, ap, aq, ar, G, cm, x, H, cn, co, cp int32
	var as, h, at, cq, cr, cs, au, y, I, av, aw, ct, cu, z, ax, ay int32
	var J, V, az, aA, cv, aB, cw, aC, cx, cy, p, aD, aE, cz, aF, cA int32
	var W, cB, A, aG, aH, cC, cD, cE, aI, aJ, i, cF, aK, cG, aL, cH int32
	var cI, j, aM, aN, cJ, cK, X, Y, aO, aP, aQ, aR, q, aS, B, aT int32
	var Z, n, aU, aV, aW, aX, cL, aY, aa, cM, aZ, cN, cO, a0, a1, a2 int32
	var a3, cP, ab, cQ, C, a4, a5, cR, cS, cT, a6, k, cU, a7, cV, a8 int32
	var cW, cX, g, a9, ba, cY, bb, ac, cZ, bc, c0, c1, r, c2, c3, ad int32
	var ae, bd, be, bf, bg, D, bh, s, bi, bj, o, bk, bl, bm, bn, bo int32
	var bp, c4, bq, af, c5, br, c6, c7, bs, bt, bu, c8, bv, ag, c9, bw int32
	var da, db, t, bx, by, dc, K, dd, bz, L, de, df, dg, bA, l, bB int32
	var dh, di, dj, bC, E, bD, bE, bF, dk, dl, F, bG, bH, N, ah, bI int32
	var bJ, dm, bK, dn, bL, do, dp, dq, dr, bM, ds, bN, ai, dt, bO, du int32
	var dv, f, dw, dx, dy, dz, bP, bQ, bR, bS, u, bT, bU, dA, dB, O int32
	var bV, bW, bX, bY, aj, bZ, dC, P, Q, b0, b1, R, S, b2, b3, v int32
	var w, b4, b5, b, ak, dD, b6, T, b7 int32
	b8 = m.G0
	c = b8 - 32
	m.G0 = c
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b9 != 0 {
		b7 = 0
		goto F
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ca = m.G5
	if l2 == ca {
		goto G
	}
	al = 56
	if l2 == 0 {
		b = al
		goto a
	}
	cb = m.G1
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	m.Env.PyErr_SetString(m, cd, cb+77816)
	a = m.M
	b = al
a:
	ak = 0
	dD = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dD == ak {
		T = ak
		goto e
	}
	b6 = m.G1
	Fn11640(m)
	a = m.M
	Fn11527(m, b6+108381, b, b6+1191)
	a = m.M
	T = ak
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11537(m, l0)
	a = m.M
	b7 = T
F:
	m.G0 = c + 32
	return b7
G:
	ce = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[160])))
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if an == 0 {
		goto H
	}
	cg = m.T0[an].(func(*base.Module, int32, int32) int32)(m, U, am)
	a = m.M
	e = cg
I:
	if e != 0 {
		goto J
	}
	b = 57
	goto a
H:
	ch = m.Env.PyObject_GetAttr(m, U, am)
	a = m.M
	e = ch
	goto I
J:
	ci = m.G31
	if e == ci {
		goto i
	}
	cj = m.G30
	if e == cj {
		goto i
	}
	ck = m.G5
	if e != ck {
		goto K
	}
i:
	cl = m.G31
	ap = base.B2i32(e == cl)
L:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ap == 0 {
		goto M
	}
	cm = m.G1
	x = 59
	H = m.Env.PyObject_Repr(m, G)
	a = m.M
	if H == 0 {
		b = x
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[168])))
	co = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cp = m.G17
	if co == cp {
		h = H
		goto N
	}
	as = Fn11639(m, H, cn)
	a = m.M
	if as == 0 {
		b = x
		goto a
	}
	h = as
N:
	at = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	cs = *(*int32)(unsafe.Add(a, uint32(h)+8))
	au = *(*int32)(unsafe.Add(a, uint32(h)+16))
	y = Fn11635(m, c+20, 3, cs+35, au<<25>>31+int32(uint32(au)>>2)&7)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if y == 0 {
		goto O
	}
	if 1073741823 < I {
		goto k
	}
	av = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	ct = m.G6
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	z = Fn11553(m, cu, c+16, -2147483647, aw)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	J = 58
	if z == 0 {
		b = J
		goto a
	}
	V = 0
	Fn11559(m, z, V, V, V)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		b = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		b = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	b = J
	goto a
b:
	b4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b4 {
		b = w
		goto a
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b5
	if b5 != 0 {
		b = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	b = w
	goto a
K:
	ao = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto L
	}
	v = e
	w = 57
	goto b
m:
	b2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b2 {
		b = S
		goto a
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	if b3 != 0 {
		b = S
		goto a
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	b = S
	goto a
c:
	a3 = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[162])))
	ab = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[163])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ab, cQ)
	a = m.M
	if C == 0 {
		goto P
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		k = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a4 + 1
	k = C
n:
	cU = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[164])))
	cV = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)+72))
	if a8 == 0 {
		goto Q
	}
	cW = m.T0[a8].(func(*base.Module, int32, int32) int32)(m, k, a7)
	a = m.M
	g = cW
R:
	if g != 0 {
		goto S
	}
	P = k
	Q = 62
T:
	b0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b0 {
		b = Q
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b1
	if b1 != 0 {
		b = Q
		goto a
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	b = Q
	goto a
f:
	cF = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[171])))
	cG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if aL == 0 {
		goto U
	}
	cH = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	j = cH
V:
	if j != 0 {
		goto W
	}
	R = i
	S = 61
	goto m
O:
	if 1073741823 < I {
		b = x
		goto a
	}
	aJ = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		b = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = x
	goto a
M:
	cv = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[161])))
	cw = *(*int32)(unsafe.Add(a, uint32(G)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aC == 0 {
		goto X
	}
	cx = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, G, aB)
	a = m.M
	p = cx
Y:
	if p != 0 {
		goto Z
	}
	b = 60
	goto a
X:
	cy = m.Env.PyObject_GetAttr(m, G, aB)
	a = m.M
	p = cy
	goto Y
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	cz = m.G5
	if p != cz {
		goto c
	}
	aF = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[162])))
	W = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[172])))
	cB = *(*int32)(unsafe.Add(a, uint32(W)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cA, W, cB)
	a = m.M
	if A == 0 {
		goto aa
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		i = A
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	i = A
	goto f
aa:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto p
	}
	cC = m.G11
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, aH, cD)
	a = m.M
	if cE != 0 {
		goto ab
	}
	b = 61
	goto a
p:
	aI = Fn11569(m, W)
	a = m.M
	if aI != 0 {
		i = aI
		goto f
	}
	b = 61
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
U:
	cI = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	j = cI
	goto V
W:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cK = m.G43
	if cJ == cK {
		goto ac
	}
	q = 0
	aS = c + 24
	B = j
	aT = -2147483648
ad:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = q
	n = Fn11553(m, B, aS, aT, Z)
	a = m.M
	if q == Z {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	if n != 0 {
		goto ae
	}
	b = 61
	goto a
ac:
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
af:
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto s
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	q = Y
	aS = c + 20
	B = X
	aT = 1
	goto ad
ae:
	cL = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[161])))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cM)+76))
	if aZ == 0 {
		goto ah
	}
	cN = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, aa, aY, n)
	a = m.M
	a0 = cN
ai:
	if 0 <= a0 {
		goto aj
	}
	v = n
	w = 61
	goto b
ah:
	cO = m.Env.PyObject_SetAttr(m, aa, aY, n)
	a = m.M
	a0 = cO
	goto ai
aj:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
P:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto t
	}
	cR = m.G11
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, a5, cS)
	a = m.M
	if cT != 0 {
		goto ak
	}
	b = 62
	goto a
t:
	a6 = Fn11569(m, ab)
	a = m.M
	if a6 != 0 {
		k = a6
		goto n
	}
	b = 62
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
Q:
	cX = m.Env.PyObject_GetAttr(m, k, a7)
	a = m.M
	g = cX
	goto R
S:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	cY = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[161])))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bc == 0 {
		goto al
	}
	c0 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	r = c0
am:
	if r != 0 {
		goto an
	}
	R = g
	S = 62
	goto m
al:
	c1 = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	r = c1
	goto am
an:
	c2 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c3 = m.G43
	if c2 == c3 {
		goto ao
	}
	D = g
	bh = c + 24
	s = 0
	bi = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	bj = 0
	o = Fn11553(m, D, bh, bi, bj)
	a = m.M
	if s == bj {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
h:
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	bo = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bo {
		goto w
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bp
	if bp != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
w:
	if o != 0 {
		goto aq
	}
	b = 62
	goto a
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd + 1
ar:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
as:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto x
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	D = ad
	bh = c + 20
	s = ae
	bi = 2
	goto ap
aq:
	c4 = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[165])))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	br = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if br == 0 {
		goto at
	}
	c6 = m.T0[br].(func(*base.Module, int32, int32, int32) int32)(m, af, bq, o)
	a = m.M
	bs = c6
au:
	if 0 <= bs {
		goto av
	}
	v = o
	w = 62
	goto b
at:
	c7 = m.Env.PyObject_SetAttr(m, af, bq, o)
	a = m.M
	bs = c7
	goto au
av:
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto y
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	c8 = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[165])))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(c9)+72))
	if bw == 0 {
		goto aw
	}
	da = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, ag, bv)
	a = m.M
	t = da
ax:
	if t != 0 {
		goto ay
	}
	b = 63
	goto a
aw:
	db = m.Env.PyObject_GetAttr(m, ag, bv)
	a = m.M
	t = db
	goto ax
ay:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto z
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	dc = m.G5
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if t != dc {
		goto az
	}
	dd = m.G1
	bz = 65
	L = m.Env.PyObject_Repr(m, K)
	a = m.M
	if L == 0 {
		b = bz
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[168])))
	df = *(*int32)(unsafe.Add(a, uint32(L)+4))
	dg = m.G17
	if df == dg {
		l = L
		goto aA
	}
	bA = Fn11639(m, L, de)
	a = m.M
	if bA == 0 {
		b = bz
		goto a
	}
	l = bA
aA:
	bB = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = di
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	dj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+16))
	E = Fn11635(m, c+20, 3, dj+43, bC<<25>>31+int32(uint32(bC)>>2)&7)
	a = m.M
	if E != 0 {
		goto aB
	}
	P = l
	Q = 65
	goto T
az:
	dm = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[160])))
	dn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bL == 0 {
		goto aC
	}
	do = m.G31
	dp = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, K, bK, do)
	a = m.M
	bM = dp
aD:
	if 0 <= bM {
		goto aE
	}
	b = 66
	goto a
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bD {
		goto A
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bE
	if bE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	dk = m.G6
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	F = Fn11553(m, dl, c+16, -2147483647, bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bG {
		goto B
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bH
	if bH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	N = 64
	if F == 0 {
		b = N
		goto a
	}
	ah = 0
	Fn11559(m, F, ah, ah, ah)
	a = m.M
	bI = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bI {
		b = N
		goto a
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bJ
	if bJ != 0 {
		b = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	b = N
	goto a
aC:
	dq = m.G31
	dr = m.Env.PyObject_SetAttr(m, K, bK, dq)
	a = m.M
	bM = dr
	goto aD
aE:
	ds = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[166])))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dt)+72))
	if bO == 0 {
		goto aF
	}
	du = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, ai, bN)
	a = m.M
	f = du
aG:
	if f != 0 {
		goto aH
	}
	b = 67
	goto a
aF:
	dv = m.Env.PyObject_GetAttr(m, ai, bN)
	a = m.M
	f = dv
	goto aG
aH:
	dw = m.G31
	if f == dw {
		goto C
	}
	dx = m.G30
	if f == dx {
		goto C
	}
	dy = m.G5
	if f != dy {
		goto aI
	}
C:
	dz = m.G31
	bQ = base.B2i32(f == dz)
aJ:
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto D
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if bQ == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bT = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = bT + 1
aK:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bU
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = u
	O = m.Env.PyObject_VectorcallMethod(m, dB, c+20, int32(-2147483647), bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bV {
		goto E
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bW
	if bW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if O != 0 {
		goto aL
	}
	b = 68
	goto a
aI:
	bP = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bP {
		bQ = bP
		goto aJ
	}
	v = f
	w = 67
	goto b
d:
	aj = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		T = aj
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bZ + 1
	dC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = dC
	goto e
aL:
	bX = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bX {
		goto d
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	if bY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto d
}
func Fn12575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ai, b4, N, O, aj, P, ak, Q, b5, b6, al, b7, am, b8 int32
	var an, R, b9, D, ca, cb, cc, E, ao, ap, F, aq, S, T, ar, cd int32
	var as, ce, at, G, j, cf, cg, ch, r, ci, au, av, aw, cj, ck, cl int32
	var H, ax, ay, az, d, aA, aB, aC, I, U, cm, cn, co, aD, aE, cp int32
	var cq, e, aF, aG, aH, aI, cr, cs, J, aJ, V, aK, aL, aM, aN, aO int32
	var k, ct, aP, cu, aQ, cv, cw, aR, aS, aT, l, cx, aU, cy, aV, cz int32
	var cA, aW, aX, aY, aZ, cB, W, cC, w, a0, a1, cD, cE, cF, a2, g int32
	var cG, cH, X, Y, a3, a4, a5, a6, a7, s, x, a8, Z, f, a9, ba int32
	var bb, bc, cI, cJ, cK, cL, bd, be, bf, bg, cM, bh, cN, aa, cO, y int32
	var bi, bj, cP, cQ, cR, bk, cS, ab, cT, z, bl, bm, cU, cV, cW, bn int32
	var h, cX, cY, ac, ad, bo, bp, bq, br, bs, t, A, bt, ae, n, bu int32
	var bv, bw, bx, cZ, by, c0, bz, c1, c2, bA, bB, bC, i, c3, c4, af int32
	var ag, bD, bE, bF, bG, bH, u, B, bI, ah, o, bJ, bK, bL, bM, c5 int32
	var bN, c6, bO, c7, c8, bP, bQ, bR, bS, bT, bU, bV, p, q, bW, bX int32
	var c, bY, v, K, bZ, b0, L, b1, b2, C int32
	var c9 int64
	_, _, _ = cc, ci, cl
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	c9 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[175])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c9
	if l3 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto g
	}
	if N == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 102489
	ci = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	au = r + 6181
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	if l2 < 1 {
		goto Q
	}
	av = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = av
	if l2 < 1 {
		goto S
	}
	aw = r + 30144
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, r+122397, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto h
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		goto h
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ay
	if ay != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	az = m.G1
	Fn12445(m, az+100651, 61, az+854)
	a = m.M
	C = 0
d:
	m.G0 = b + 80
	return C
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bZ {
		goto j
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = b0
	if b0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		C = v
		goto d
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b1 {
		C = v
		goto d
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b2
	if b2 != 0 {
		C = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = v
	goto d
a:
	bY = m.G1
	Fn12445(m, bY+100651, c, bY+854)
	a = m.M
	v = 0
	goto i
U:
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aA {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aA + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aB = b + 68
	aC = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[176])))
	U = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[177])))
	if U != cm {
		goto W
	}
	aD = 24
X:
	aE = *(*int32)(unsafe.Add(a, uint32(I+aD)))
	if aE == 0 {
		goto r
	}
	cp = m.T0[aE].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, aB, -2147483646, 0)
	a = m.M
	e = cp
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aH = 62
	if e == 0 {
		c = aH
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	J = m.Env.PyObject_VectorcallMethod(m, cs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto k
	}
	V = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aL = V
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK
aa:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if J == 0 {
		c = aH
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto ab
	}
	c = 63
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != 0 {
		goto U
	}
	cf = m.G1
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+54429)
	a = m.M
	c = 62
	goto a
o:
	switch l2 + -1 {
	case 0:
		S = 0
		goto u
	case 1:
		goto ac
	default:
		goto N
	}
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
p:
	Q = 0
	b5 = m.G1
	b6 = Fn12564(m, l3, l1+l2<<2, b+64, Q, b+56, l2, N, b5+102489, Q)
	a = m.M
	if b6 < Q {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if al != 0 {
		R = al
		goto ad
	}
	b7 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < am {
		goto ae
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	R = an
ad:
	if l2 != 0 {
		G = R
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if b9 != 0 {
		G = R
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 122975
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, D+122397, b+32)
	a = m.M
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	goto p
M:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = T
	if S != 0 {
		G = S
		goto e
	}
	cd = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < as {
		goto ai
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = as + 1
ai:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = at
	G = at
	goto e
ac:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	S = F
	goto u
O:
	au = r + 7131
	goto P
Q:
	av = 1
	goto R
S:
	aw = r + 122975
	goto T
r:
	cq = m.Env.PyObject_VectorcallDict(m, I, aB, int32(-2147483646), int32(0))
	a = m.M
	e = cq
	goto Y
W:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if cn&8 == 0 {
		goto r
	}
	co = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aD = co
	goto X
ab:
	ct = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[179])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if aQ == 0 {
		goto ak
	}
	cv = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, k)
	a = m.M
	aR = cv
al:
	if 0 <= aR {
		goto am
	}
	p = 63
	q = k
f:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bW {
		c = p
		goto a
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bX
	if bX != 0 {
		c = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = p
	goto a
ak:
	cw = m.Env.PyObject_SetAttr(m, d, aP, k)
	a = m.M
	aR = cw
	goto al
am:
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		c = 64
		goto a
	}
	cx = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[180])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aV == 0 {
		goto an
	}
	cz = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, l)
	a = m.M
	aW = cz
ao:
	if 0 <= aW {
		goto ap
	}
	p = 64
	q = l
	goto f
an:
	cA = m.Env.PyObject_SetAttr(m, d, aU, l)
	a = m.M
	aW = cA
	goto ao
ap:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto w
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	aZ = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[181])))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[182])))
	cC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cB, W, cC)
	a = m.M
	if w == 0 {
		goto aq
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		g = w
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = a0 + 1
	g = w
x:
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cH = m.G43
	if cG == cH {
		goto ar
	}
	a7 = -2147483648
	s = 0
	x = g
	a8 = b + 68
as:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	f = Fn12434(m, x, a8, a7, Z)
	a = m.M
	if s == Z {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto y
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if f != 0 {
		goto at
	}
	c = 65
	goto a
aq:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto z
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, a1, cE)
	a = m.M
	if cF != 0 {
		goto au
	}
	c = 65
	goto a
z:
	a2 = Fn12448(m, W)
	a = m.M
	if a2 != 0 {
		g = a2
		goto x
	}
	c = 65
	goto a
au:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ar:
	X = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a3 + 1
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a4 + 1
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	a7 = 1
	s = Y
	x = X
	a8 = b + 64
	goto as
at:
	cI = m.G31
	if f == cI {
		goto B
	}
	cJ = m.G30
	if f == cJ {
		goto B
	}
	cK = m.G5
	if f != cK {
		goto ax
	}
B:
	cL = m.G31
	be = base.B2i32(f == cL)
ay:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	cM = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[181])))
	if be == 0 {
		goto az
	}
	cN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[183])))
	cO = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bh, aa, cO)
	a = m.M
	if y == 0 {
		goto aA
	}
	bi = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bi {
		i = y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bi + 1
	i = y
D:
	c3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c4 = m.G43
	if c3 == c4 {
		goto aB
	}
	bH = -2147483648
	u = 0
	B = i
	bI = b + 68
aC:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	o = Fn12434(m, B, bI, bH, ah)
	a = m.M
	if u == ah {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	bL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bL {
		goto E
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bM
	if bM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if o != 0 {
		goto aD
	}
	c = 66
	goto a
ax:
	bd = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= bd {
		be = bd
		goto ay
	}
	p = 65
	q = f
	goto f
b:
	bT = m.G5
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < bU {
		v = bT
		goto i
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = bU + 1
	v = bV
	goto i
F:
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
	goto b
az:
	cS = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[184])))
	cT = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bh, ab, cT)
	a = m.M
	if z == 0 {
		goto aE
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		h = z
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bl + 1
	h = z
G:
	cX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cY = m.G43
	if cX == cY {
		goto aF
	}
	bs = -2147483648
	t = 0
	A = h
	bt = b + 68
aG:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn12434(m, A, bt, bs, ae)
	a = m.M
	if t == ae {
		goto n
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto n
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	bw = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bw {
		goto H
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bx
	if bx != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
H:
	if n != 0 {
		goto aH
	}
	c = 68
	goto a
aA:
	bj = m.Env.PyErr_Occurred(m)
	a = m.M
	if bj == 0 {
		goto I
	}
	cP = m.G11
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	cR = m.Env.PyErr_GivenExceptionMatches(m, bj, cQ)
	a = m.M
	if cR != 0 {
		goto aI
	}
	c = 66
	goto a
I:
	bk = Fn12448(m, aa)
	a = m.M
	if bk != 0 {
		i = bk
		goto D
	}
	c = 66
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aE:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto J
	}
	cU = m.G11
	cV = *(*int32)(unsafe.Add(a, uint32(cU)))
	cW = m.Env.PyErr_GivenExceptionMatches(m, bm, cV)
	a = m.M
	if cW != 0 {
		goto aJ
	}
	c = 68
	goto a
J:
	bn = Fn12448(m, ab)
	a = m.M
	if bn != 0 {
		h = bn
		goto G
	}
	c = 68
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aF:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bo {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bo + 1
aK:
	bp = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bp {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bp + 1
aL:
	bq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bs = 1
	t = ad
	A = ac
	bt = b + 64
	goto aG
aH:
	cZ = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[185])))
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bz == 0 {
		goto aM
	}
	c1 = m.T0[bz].(func(*base.Module, int32, int32, int32) int32)(m, d, by, n)
	a = m.M
	bA = c1
aN:
	if 0 <= bA {
		goto aO
	}
	p = 68
	q = n
	goto f
aM:
	c2 = m.Env.PyObject_SetAttr(m, d, by, n)
	a = m.M
	bA = c2
	goto aN
aO:
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		goto b
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		goto b
	}
	bS = n
	goto F
aB:
	af = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bD {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bD + 1
aP:
	bE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bE {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bE + 1
aQ:
	bF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bF {
		goto L
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bG
	if bG != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	bH = 1
	u = ag
	B = af
	bI = b + 64
	goto aC
aD:
	c5 = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[185])))
	c6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(c6)+76))
	if bO == 0 {
		goto aR
	}
	c7 = m.T0[bO].(func(*base.Module, int32, int32, int32) int32)(m, d, bN, o)
	a = m.M
	bP = c7
aS:
	if 0 <= bP {
		goto aT
	}
	p = 66
	q = o
	goto f
aR:
	c8 = m.Env.PyObject_SetAttr(m, d, bN, o)
	a = m.M
	bP = c8
	goto aS
aT:
	bQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bQ {
		goto b
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bR
	if bR != 0 {
		goto b
	}
	bS = o
	goto F
}
func Fn12678(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cg, b, ap, V, W, aq, X, ar, Y, as, Z, ch, ci, at, cj int32
	var E, au, F, ck, aa, cl, G, av, ab, ac, aw, ad, ax, cm, H, ay int32
	var w, cn, az, aA, co, cp, cq, p, d, ae, cr, af, I, ag, aB, aC int32
	var ah, cs, aD, ai, aE, ct, cu, aF, cv, aG, cw, cx, h, aj, aH, aI int32
	var cy, cz, g, aJ, ak, aK, aL, aM, cA, cB, cC, cD, aN, aO, aP, aQ int32
	var aR, cE, al, cF, x, aS, aT, cG, cH, cI, aU, cJ, aV, cK, aW, cL int32
	var cM, c, aX, aY, y, e, aZ, cN, cO, cP, a0, cQ, cR, cS, am, cT int32
	var cU, cV, cW, a1, cX, a2, cY, cZ, l, c0, c1, c2, a3, a4, c3, c4 int32
	var J, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, i, c5, bg, c6 int32
	var bh, c7, c8, j, bi, bj, bk, bl, bm, k, q, r, s, t, bn, bo int32
	var bp, bq, c9, da, an, ao, br, bs, bt, bu, bv, n, bw, u, db, bx int32
	var dc, o, by, K, bz, bA, bB, bC, bD, bE, bF, bG, bH, z, A, B int32
	var C, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, dd, de, L, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, b0, f, b1, v, N, b2, b3, O, b4, b5 int32
	var P, b6, b7, b8, Q, df, dg, dh, R, b9, ca, S, cb, cc, T, cd int32
	var ce, cf, D int32
	var di, dj int64
	_, _, _ = cn, cq, dh
	U = 0
	cg = m.G0
	b = cg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ap = m.G1
	di = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = di
	dj = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dj
	if l3 == U {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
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
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 34434
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30144
	cn = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	az = w + 6181
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if l2 < 2 {
		goto V
	}
	aA = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aA
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, w+122397, b)
	a = m.M
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cd {
		goto j
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ce
	if ce != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	cf = m.G1
	Fn12445(m, cf+34292, 815, cf+854)
	a = m.M
	D = 0
f:
	m.G0 = b + 112
	return D
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto e
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b9 {
		goto e
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = ca
	if ca != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto e
x:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 34434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7131
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30144
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, Q+122397, b+32)
	a = m.M
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cr = m.G67
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	I = *(*int32)(unsafe.Add(a, uint32(cr)))
	if af == I {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+172))
	if ag == 0 {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if aB < 1 {
		goto k
	}
	aC = aB
	ah = ag + 16
Y:
	cs = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cs == I {
		goto g
	}
	aD = aC + -1
	if aD == 0 {
		goto k
	}
	aC = aD
	ah = ah + 4
	goto Y
t:
	switch l2 + -2 {
	case 0:
		ab = U
		goto y
	case 1:
		goto Z
	default:
		goto S
	}
u:
	Z = 0
	ch = m.G1
	ci = Fn12564(m, l3, l1+l2<<2, b+80, Z, b+64, l2, V, ch+34434, Z)
	a = m.M
	if ci < Z {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if at != 0 {
		F = at
		goto aa
	}
	cj = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[188])))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = E
aa:
	if 1 < uint32(l2) {
		p = F
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if ck == 0 {
		b8 = l2
		goto x
	}
	aa = l2 + 1
	if aa == 2 {
		p = F
		goto d
	}
	cl = *(*int32)(unsafe.Add(a, uint32(b+64+aa<<2)))
	if cl == 0 {
		b8 = aa
		goto x
	}
	p = F
	goto d
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto v
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	goto w
y:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aw {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aw + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ax {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ax + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	if ab != 0 {
		p = ab
		goto d
	}
	cm = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[188])))
	ay = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ay {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ay + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	p = H
	goto d
Z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	ab = G
	goto y
T:
	az = w + 7131
	goto U
V:
	aA = 2
	goto W
l:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto m
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b2 {
		goto m
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b3
	if b3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto n
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b4 {
		goto n
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b5
	if b5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if P == 0 {
		D = v
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b6 {
		D = v
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b7
	if b7 != 0 {
		D = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	D = v
	goto f
a:
	b1 = m.G1
	Fn12445(m, b1+34292, f, b1+854)
	a = m.M
	v = 0
	goto l
z:
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
	f = b0
	goto a
b:
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	L = m.Env.PyObject_VectorcallMethod(m, de, b+80, int32(-2147483646), int32(0))
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if L != 0 {
		goto ak
	}
	f = 827
	goto a
B:
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
	goto b
al:
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto b
	}
	bQ = K
	goto B
C:
	if A == 0 {
		goto o
	}
	bI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bI {
		goto o
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bJ
	if bJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	if C == 0 {
		goto p
	}
	bK = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bK {
		goto p
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bL
	if bL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if z == 0 {
		f = B
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		f = B
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN == 0 {
		bZ = z
		b0 = B
		goto z
	}
	f = B
	goto a
am:
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto D
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	da = m.G43
	if c9 == da {
		goto an
	}
	bv = b + 80 | 4
	n = 0
	bw = -2147483645
	u = j
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	db = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = db
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bx = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dc
	o = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[191])))
	if o == 0 {
		bG = n
		bH = u
		goto ap
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
aq:
	K = m.Env.PyObject_Vectorcall(m, u, bv, bw, o)
	a = m.M
	if n == 0 {
		goto q
	}
	bz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bz {
		goto q
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bA
	if bA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto E
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if K != 0 {
		goto al
	}
	bF = 0
	bG = bF
	bH = bF
ap:
	z = 0
	A = bG
	B = 819
	C = bH
	goto C
c:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	z = q
	A = r
	B = s
	C = t
	goto C
H:
	k = bj
	q = 0
	r = bk
	s = bl
	t = bm
	goto c
r:
	c5 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[192])))
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c6)+72))
	if bh == 0 {
		goto ar
	}
	c7 = m.T0[bh].(func(*base.Module, int32, int32) int32)(m, i, bg)
	a = m.M
	j = c7
as:
	if j != 0 {
		goto am
	}
	bi = 0
	bj = i
	bk = bi
	bl = 819
	bm = bi
	goto H
at:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		f = aj
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 818
	if be != 0 {
		f = bf
		goto a
	}
	bZ = g
	b0 = bf
	goto z
k:
	cJ = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[193])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if aW == 0 {
		goto au
	}
	cL = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, d, aV)
	a = m.M
	c = cL
av:
	aX = 821
	if c == 0 {
		f = aX
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
aw:
	y = 822
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto ax
	}
	bj = c
	bk = 0
	bl = y
	bm = c
	goto H
g:
	cu = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[193])))
	cv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aG == 0 {
		goto ay
	}
	cw = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, d, aF)
	a = m.M
	h = cw
az:
	aj = 818
	if h == 0 {
		f = aj
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
aA:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cz, b+80, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto s
	}
	ak = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		aL = ak
		goto aB
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK
aB:
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	if g == 0 {
		f = aj
		goto a
	}
	cA = m.G31
	if g == cA {
		goto I
	}
	cB = m.G30
	if g == cB {
		goto I
	}
	cC = m.G5
	if g != cC {
		goto aC
	}
I:
	cD = m.G31
	aO = base.B2i32(g == cD)
aD:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto J
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if aO == 0 {
		goto b
	}
	aR = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[181])))
	al = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[195])))
	cF = *(*int32)(unsafe.Add(a, uint32(al)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cE, al, cF)
	a = m.M
	if x == 0 {
		goto aE
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		i = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aS + 1
	i = x
	goto r
X:
	ai = af
aF:
	if ai == 0 {
		goto aG
	}
	aE = *(*int32)(unsafe.Add(a, uint32(ai)+128))
	if aE != I {
		ai = aE
		goto aF
	}
	goto g
aG:
	ct = m.G14
	if I != ct {
		goto k
	}
	goto g
ay:
	cx = m.Env.PyObject_GetAttr(m, d, aF)
	a = m.M
	h = cx
	goto az
aC:
	aN = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if aN < 0 {
		goto at
	}
	aO = aN
	goto aD
aE:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto K
	}
	cG = m.G11
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, aT, cH)
	a = m.M
	if cI != 0 {
		goto aH
	}
	f = 819
	goto a
K:
	aU = Fn12448(m, al)
	a = m.M
	if aU != 0 {
		i = aU
		goto r
	}
	f = 819
	goto a
aH:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
au:
	cM = m.Env.PyObject_GetAttr(m, d, aV)
	a = m.M
	c = cM
	goto av
ax:
	aZ = 0
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[196])))
	cP = m.Env.PyDict_SetItem(m, e, cO, p)
	a = m.M
	if !(aZ <= cP) {
		k = c
		q = aZ
		r = e
		s = y
		t = c
		goto c
	}
	a0 = 0
	cQ = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[197])))
	cS = m.Env.PyDict_SetItem(m, e, cR, ae)
	a = m.M
	if !(a0 <= cS) {
		k = c
		q = a0
		r = e
		s = y
		t = c
		goto c
	}
	am = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[198])))
	cV = m.Env.PyDict_SetItem(m, e, cU, d)
	a = m.M
	if !(am <= cV) {
		k = c
		q = am
		r = e
		s = y
		t = c
		goto c
	}
	cW = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[199])))
	cX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a2 == 0 {
		goto aI
	}
	cY = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, d, a1)
	a = m.M
	l = cY
aJ:
	if l != 0 {
		goto aK
	}
	k = c
	q = am
	r = e
	s = 825
	t = c
	goto c
aI:
	cZ = m.Env.PyObject_GetAttr(m, d, a1)
	a = m.M
	l = cZ
	goto aJ
aK:
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[200])))
	c2 = m.Env.PyDict_SetItem(m, e, c1, l)
	a = m.M
	if !(0 <= c2) {
		k = c
		q = l
		r = e
		s = y
		t = c
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto L
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c4, b+80, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto M
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto N
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
N:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto O
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
O:
	if J == 0 {
		f = aX
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bb {
		goto b
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bc
	if bc != 0 {
		goto b
	}
	bQ = J
	goto B
ar:
	c8 = m.Env.PyObject_GetAttr(m, i, bg)
	a = m.M
	j = c8
	goto as
an:
	an = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(j)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < br {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = br + 1
aL:
	bs = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bs {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bs + 1
aM:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		goto P
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
P:
	bv = b + 80
	n = ao
	bw = 4
	u = an
	goto ao
ak:
	bU = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bU {
		goto Q
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bV
	if bV != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
Q:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < bX {
		v = bW
		goto l
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = bX + 1
	v = bY
	goto l
}
func Fn14142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, cK, b, a3, Z, a4, az, a5, aA, a6, aB, a7, aC, cL, cM, aD int32
	var a8, aE, a9, aF, ba, aa, cN, cO, cP, aG, cQ, cR, bb, bc, aH, aI int32
	var cS, aJ, aK, x, y, cT, cU, cV, cW, bd, ab, z, cX, aL, cY, cZ int32
	var be, c0, h, bf, bg, c1, c2, c, G, d, H, bh, bi, aM, bj, c3 int32
	var g, bk, bl, n, c4, aN, o, c5, bm, aO, bn, aP, bo, c6, e, p int32
	var f, bp, c7, c8, I, J, bq, br, aQ, aR, bs, bt, j, ac, ad, q int32
	var A, bu, bv, bw, bx, c9, by, bz, bA, bB, bC, bD, bE, da, db, K int32
	var dc, r, k, dd, bF, de, df, dg, dh, di, aS, bG, aT, bH, dj, bI int32
	var aU, bJ, dk, dl, aV, dm, ae, bK, af, bL, bM, bN, bO, ag, bP, bQ int32
	var bR, bS, ah, bT, bU, bV, ai, bW, bX, bY, bZ, L, N, aj, b0, b1 int32
	var O, P, b2, b3, aW, aX, b4, b5, l, s, ak, al, b6, b7, b8, b9 int32
	var ca, dn, do, cb, cc, dp, cd, ce, am, aY, aZ, a0, a1, cf, cg, ch int32
	var ci, cj, ck, cl, cm, cn, co, Q, R, S, T, U, V, dq, B, C int32
	var D, E, F, an, ao, ap, aq, ar, cp, cq, i, t, u, v, w, cr int32
	var cs, ct, cu, cv, cw, as, cx, cy, at, cz, cA, au, cB, cC, W, av int32
	var dr, ds, dt, aw, cD, cE, ax, cF, cG, ay, cH, cI, cJ, X, Y int32
	var du, dv int64
	_, _ = cP, dt
	a2 = 0
	cK = m.G0
	b = cK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	a3 = m.G1
	du = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[202])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[203])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dv
	if l3 == a2 {
		goto F
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto b
	}
	if Z == 0 {
		goto F
	}
	a4 = l1 + l2<<2
	switch l2 {
	case 0:
		goto R
	case 1:
		goto G
	case 2:
		goto H
	case 3:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 56863
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aa + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 30144
	cN = m.G10
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, aa+122397, b)
	a = m.M
c:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ax == 0 {
		goto j
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < cF {
		goto j
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ax))) = cG
	if cG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
j:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ay == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
k:
	cJ = m.G1
	Fn13806(m, cJ+56852, 534, cJ+2690)
	a = m.M
	X = b
	Y = 0
d:
	m.G0 = X + 96
	return Y
b:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aw == 0 {
		goto c
	}
	cD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < cD {
		goto c
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = cE
	if cE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	av = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = av + 56863
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = av + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = av + 30144
	dr = m.G10
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, av+122397, b+32)
	a = m.M
	goto b
U:
	W = y + 2
	goto a
V:
	W = y + 3
	goto a
W:
	W = l2 + aI
	goto a
e:
	ab = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+80))
	cY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cZ
	be = 536
	c0 = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[206])))
	h = Fn13795(m, c0, b+64, 2)
	a = m.M
	if h != 0 {
		goto X
	}
	bf = 0
	aY = bf
	aZ = ab + 2690
	a0 = bf
	a1 = be
I:
	ck = aY
	cl = aZ
	cm = a0
	cn = a1
	co = 0
Y:
	Q = ck
	R = cl
	S = cm
	T = 0
	U = cn
	V = co
f:
	dq = m.G1
	Fn13806(m, dq+56852, U, R)
	a = m.M
	B = Q
	C = S
	D = T
	E = V
	F = 0
g:
	if B == 0 {
		i = b
		t = C
		u = D
		v = E
		w = F
		goto l
	}
	an = B
	ao = C
	ap = D
	aq = E
	ar = F
Z:
	cp = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cp {
		i = b
		t = ao
		u = ap
		v = aq
		w = ar
		goto l
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cq
	if cq != 0 {
		i = b
		t = ao
		u = ap
		v = aq
		w = ar
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	i = b
	t = ao
	u = ap
	v = aq
	w = ar
l:
	if t == 0 {
		goto m
	}
	cr = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < cr {
		goto m
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = cs
	if cs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if v == 0 {
		goto n
	}
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ct {
		goto n
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cu
	if cu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	cv = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cv {
		goto o
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cw
	if cw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	as = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if as == 0 {
		goto p
	}
	cx = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cx {
		goto p
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cy
	if cy != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
p:
	at = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if at == 0 {
		goto q
	}
	cz = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cz {
		goto q
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = cA
	if cA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
q:
	au = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if au == 0 {
		X = i
		Y = w
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cB {
		X = i
		Y = w
		goto d
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cC
	if cC != 0 {
		X = i
		Y = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	X = i
	Y = w
	goto d
J:
	bb = 3
	bc = l2 & bb
	if bc == bb {
		aK = l2
		goto aa
	}
	aH = b + 80 + l2<<2
	aI = 0
ab:
	cS = *(*int32)(unsafe.Add(a, uint32(aH)))
	if cS == 0 {
		goto W
	}
	aJ = aI + 1
	if bc^aJ != 3 {
		aH = aH + 4
		aI = aJ
		goto ab
	}
	aK = l2 + aJ
aa:
	if uint32(l2) < 3 {
		goto e
	}
	x = b + 80 + aK<<2
	y = aK
ac:
	cT = *(*int32)(unsafe.Add(a, uint32(x)))
	if cT == 0 {
		W = y
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cU != 0 {
		goto ad
	}
	W = y + 1
	goto a
R:
	aG = 0
	cQ = m.G1
	cR = Fn14062(m, l3, a4, b+64, aG, b+80, l2, Z, cQ+56863, aG)
	a = m.M
	if cR < aG {
		goto b
	}
	goto J
F:
	if l2 != 3 {
		goto T
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	a8 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < a8 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = a8 + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < a9 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = a9 + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < ba {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = ba + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aF
	goto e
G:
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < a7 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = a7 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = 0
	cL = m.G1
	cM = Fn14062(m, l3, a4, b+64, aC, b+80, l2, Z, cL+56863, aC)
	a = m.M
	if cM < aC {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto J
H:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < a6 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = a6 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aA
	goto G
S:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < a5 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = a5 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = az
	goto H
ad:
	cV = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cV == 0 {
		goto U
	}
	cW = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cW == 0 {
		goto V
	}
	bd = y + 4
	if bd != 3 {
		x = x + 16
		y = bd
		goto ac
	}
	goto e
K:
	m.Env.X_Py_Dealloc(m, cf)
	a = m.M
	ck = c
	cl = cg
	cm = ch
	cn = ci
	co = cj
	goto Y
X:
	bg = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[205])))
	c2 = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[204])))
	c = Fn13796(m, h, c2)
	a = m.M
	if c == 0 {
		goto L
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	d = Fn13796(m, h, c1)
	a = m.M
	if d == 0 {
		goto L
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
	if H == 1073741823 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
M:
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bj {
		g = aM
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bj + 1
	c3 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	g = c3
ak:
	if h != 0 {
		goto al
	}
	bk = 536
am:
	bl = b + 68
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	c4 = *(*int32)(unsafe.Add(a, uint32(n)+92))
	aN = c4
an:
	o = *(*int32)(unsafe.Add(a, uint32(aN)))
	if o == 0 {
		goto ao
	}
	c5 = m.G5
	if o != c5 {
		goto ap
	}
ao:
	bm = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if bm != 0 {
		aN = bm
		goto an
	}
	aO = 0
	e = aO
	p = aO
	f = aO
aq:
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bp + 1
ar:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c8 = m.G43
	if c7 == c8 {
		goto as
	}
	j = 0
	ac = bl
	ad = -2147483646
	q = c
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cX
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	A = Fn13804(m, q, ac, ad)
	a = m.M
	if j == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bw {
		goto N
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bx
	if bx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	c9 = m.G1
	if A == 0 {
		goto at
	}
	if f == 0 {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if p == 0 {
		goto w
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bA {
		goto w
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bB
	if bB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if e == 0 {
		goto x
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto x
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bD
	if bD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bE + 1
au:
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G43
	if da == db {
		goto av
	}
	l = 0
	s = d
	ak = -2147483646
	al = bl
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	b6 = Fn13804(m, s, al, ak)
	a = m.M
	if l == 0 {
		goto z
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b7 {
		goto z
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b8
	if b8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto O
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
O:
	dn = m.G1
	if b6 == 0 {
		goto aw
	}
	an = c
	ao = d
	ap = A
	aq = g
	ar = b6
	goto Z
L:
	do = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(h)))
	if cb <= 1073741823 {
		goto ax
	}
	aY = c
	aZ = do + 2690
	a0 = 0
	a1 = be
	goto I
al:
	bk = 0
	goto am
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bn {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bn + 1
ay:
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < bo {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = bo + 1
az:
	c6 = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	e = c6
	p = o
	f = aP
	goto aq
as:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bq = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bq {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bq + 1
aA:
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = br + 1
aB:
	aQ = 3
	aR = b + 64
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		j = J
		ac = aR
		ad = aQ
		q = I
		goto t
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	if bt != 0 {
		j = J
		ac = aR
		ad = aQ
		q = I
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = J
	ac = aR
	ad = aQ
	q = I
	goto t
av:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	P = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b2 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = b2 + 1
aC:
	b3 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b3 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b3 + 1
aD:
	aW = 3
	aX = b + 64
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		l = P
		s = O
		ak = aW
		al = aX
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b5
	if b5 != 0 {
		l = P
		s = O
		ak = aW
		al = aX
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = P
	s = O
	ak = aW
	al = aX
	goto y
at:
	K = *(*int32)(unsafe.Add(a, uint32(n)+88))
	dc = m.G4
	if K == 0 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(K)+4))
	k = *(*int32)(unsafe.Add(a, uint32(dc)))
	if r != k {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = 0
	af = K
aF:
	bL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bN {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bN + 1
aG:
	bO = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ag = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = p
	if ag == 0 {
		goto B
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bP {
		goto B
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bQ
	if bQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
B:
	if f == 0 {
		goto C
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bR {
		goto C
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bS
	if bS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ah = 0
	if e != 0 {
		goto aH
	}
	B = c
	C = d
	D = ah
	E = g
	F = z
	goto g
h:
	bV = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ai = *(*int32)(unsafe.Add(a, uint32(bV)))
	*(*int32)(unsafe.Add(a, uint32(bV))) = p
	if ai == 0 {
		goto D
	}
	bW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bW {
		goto D
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bX
	if bX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
D:
	if f == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bY {
		goto E
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bZ
	if bZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if A != 0 {
		goto aI
	}
	L = 539
aJ:
	if A != 0 {
		goto aK
	}
	N = c9 + 2690
aL:
	aj = 0
	if e == aj {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b0 {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b1
	if b1 != 0 {
		Q = c
		R = N
		S = d
		T = aj
		U = L
		V = g
		goto f
	}
	cf = e
	cg = N
	ch = d
	ci = L
	cj = g
	goto K
aE:
	dd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if bF&67108864 == 0 {
		goto aM
	}
	de = Fn14108(m, r, k)
	a = m.M
	aV = de
P:
	if aV == 0 {
		goto h
	}
	dm = *(*int32)(unsafe.Add(a, uint32(n)+88))
	ae = dm
Q:
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = bK
	if ae == bK {
		goto A
	}
	af = ae
	goto aF
aM:
	df = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(df)+84))
	if -1 < dg {
		goto i
	}
	if -1 < bF {
		goto i
	}
	dh = *(*int32)(unsafe.Add(a, uint32(r)+84))
	if dh&1073741824 == 0 {
		goto i
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if di&64 == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)+172))
	if aS == 0 {
		goto aN
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if bG < 1 {
		goto h
	}
	aT = aS + 16
	bH = bG
aO:
	dj = *(*int32)(unsafe.Add(a, uint32(aT)))
	if dj == k {
		ae = K
		goto Q
	}
	bI = bH + -1
	if bI == 0 {
		goto h
	}
	aT = aT + 4
	bH = bI
	goto aO
i:
	dl = m.Env.PyErr_GivenExceptionMatches(m, r, k)
	a = m.M
	aV = dl
	goto P
aN:
	aU = r
aP:
	if aU == 0 {
		goto aQ
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aU)+128))
	if bJ != k {
		aU = bJ
		goto aP
	}
	ae = K
	goto Q
aQ:
	dk = m.G14
	aV = base.B2i32(k == dk)
	goto P
aH:
	bT = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bT <= 1073741823) {
		B = c
		C = d
		D = ah
		E = g
		F = z
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bU
	if bU != 0 {
		B = c
		C = d
		D = ah
		E = g
		F = z
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	B = c
	C = d
	D = ah
	E = g
	F = z
	goto g
aI:
	L = bk
	goto aJ
aK:
	N = 0
	goto aL
aw:
	Q = c
	R = dn + 2690
	S = d
	T = A
	U = 542
	V = g
	goto f
ax:
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = cc
	dp = m.G1
	cd = dp + 2690
	ce = 536
	am = 0
	if cc == am {
		cf = h
		cg = cd
		ch = am
		ci = ce
		cj = am
		goto K
	}
	aY = c
	aZ = cd
	a0 = am
	a1 = ce
	goto I
}
