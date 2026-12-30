//go:build !arm64 && !amd64

package p82

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p81"
	"unsafe"
)

func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn347(m, a+41, l0, l1, l2)
	return b
}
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 76558
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 30434
	cq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto X
	}
	aJ = t + 6331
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
	ct = m.Env.PyErr_Format(m, cs, t+123345, b)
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
	Fn388(m, cg+76490, 970, cg+2422)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 76558
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 30434
	df = m.G10
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_Format(m, dg, U+123345, b+32)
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
	Fn388(m, bZ+76490, g, bZ+2422)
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
	cj = Fn524(m, l3, l1+l2<<2, b+64, ad, b+80, l2, Z, ci+76558, ad)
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
	aJ = t + 7301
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 92832
	cd = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	aB = u + 6331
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
	aD = u + 30434
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, u+123345, b)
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
	Fn388(m, aG+92813, 3388, aG+2422)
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
	Fn388(m, bO+92813, h, bO+2422)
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
	Fn388(m, bM+92813, ae, bM+2422)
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
	Fn388(m, aA+92813, 3397, aA+2422)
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
	b1 = Fn524(m, l3, l1+l2<<2, b+64, S, b+56, l2, P, b0+92832, S)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 92832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 123923
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, E+123345, b+32)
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
	aB = u + 7301
	goto V
W:
	aC = 1
	goto X
Y:
	aD = u + 123923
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
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[15])))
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[12])))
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
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[16])))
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
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[17])))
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
	Fn388(m, bi+92813, 3405, bi+2422)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[20])))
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
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[13])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[14])))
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
func Fn1324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1236(m, l0)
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
	Fn1326(m)
	a = m.M
	Fn1219(m, b5+110470, b, b5+2913)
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
	bW = Fn1207(m, D, bU, bV)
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
	bM = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[21])))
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
	bt = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[22])))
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
	bB = Fn1207(m, C, bz, bA)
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
	ba = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[23])))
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
	bi = Fn1207(m, B, bg, bh)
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
	aT = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[24])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[24])))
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
	aA = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[23])))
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
	as = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[22])))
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
	m.Env.PyErr_SetString(m, cb, b9+34336)
	a = m.M
	b = aj
	goto a
ax:
	cc = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[21])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[25])))
	N = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[27])))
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
	ar = Fn1224(m, N)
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
	cr = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[25])))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[28])))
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
	az = Fn1224(m, P)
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
	cB = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[25])))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[29])))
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
	aH = Fn1224(m, R)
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
	cL = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[25])))
	T = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[26])))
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
	aP = Fn1224(m, T)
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
	a1 = Fn1207(m, A, aZ, a0)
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
func Fn3926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, bn, h, i, w, x, Z, bo, bp, bq, br, aa, bs, bt, bu int32
	var bv, ab, bw, bx, by, y, ac, bz, z, ad, bA, bB, ae, bC, bD, bE int32
	var bF, af, bG, bH, bI, bJ, ag, bK, bL, bM, bN, ah, bO, bP, bQ, bR int32
	var A, ai, bS, bT, aj, bU, bV, bW, bX, B, ak, bY, bZ, al, b0, b1 int32
	var b2, b3, am, b4, b5, b6, b7, an, b8, b9, ao, ca, j, ap, C, cb int32
	var k, cc, cd, ce, l, aq, cf, cg, ar, ch, ci, cj, ck, as, cl, cm int32
	var cn, D, at, co, E, au, cp, cq, av, cr, cs, ct, cu, aw, cv, cw int32
	var cx, cy, ax, cz, cA, cB, cC, ay, cD, cE, cF, cG, F, az, cH, cI int32
	var aA, cJ, cK, cL, cM, G, aB, cN, cO, aC, cP, cQ, cR, cS, aD, cT int32
	var cU, cV, cW, aE, cX, cY, aF, cZ, n, aG, e, aH, o, H, I, J int32
	var K, L, N, O, P, Q, R, S, T, U, V, W, aI, c0, aJ, aK int32
	var p, c1, q, c2, c3, c4, r, X, s, aL, aM, aN, aO, c5, aP, aQ int32
	var aR, aS, c, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5 int32
	var a6, a7, a8, c6, t, c7, c8, a9, c9, u, ba, bb, f, bc, bd, be int32
	var bf, bg, bh, g, Y, v, bi, bj, bk, bl int32
	var d int64
	_, _, _ = ce, c1, c4
	bm = m.G0
	b = bm - 208
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	bn = m.G1
	base.MemoryCopy(m, b+64, bn+712784, int32(68))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto g
	}
	i = 0
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < i {
		r = i
		goto c
	}
	if w == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 23270
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 123923
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, q+123345, b)
	a = m.M
	r = 0
c:
	X = r
o:
	s = *(*int32)(unsafe.Add(a, uint32(b+144+X)))
	if s == 0 {
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
d:
	aN = X + 4
	if aN != 64 {
		X = aN
		goto o
	}
	aO = m.G1
	Fn3808(m, aO+23244, 16, aO+1829)
	a = m.M
	bl = 0
p:
	m.G0 = b + 208
	return bl
a:
	Y = 0
q:
	v = *(*int32)(unsafe.Add(a, uint32(b+144+Y)))
	if v == 0 {
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bi {
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bj
	if bj != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	bk = Y + 4
	if bk != 64 {
		Y = bk
		goto q
	}
	bl = g
	goto p
i:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	g = bh
	goto a
f:
	bc = m.G1
	Fn3808(m, bc+23244, 16, bc+1829)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		g = 0
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	bf = 0
	if be != 0 {
		g = bf
		goto a
	}
	bg = f
	bh = bf
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = W
	aT = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aT {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aT + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = V
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aU + 1
s:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = U
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aV {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aV + 1
t:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = T
	aW = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aW {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aW + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = S
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	aY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aY {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aY + 1
w:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = Q
	aZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aZ {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aZ + 1
x:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = P
	a0 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = a0 + 1
y:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = O
	a1 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < a1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = a1 + 1
z:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	a2 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a2 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a2 + 1
A:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	a3 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a3 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = a3 + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = K
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a4 + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = J
	a5 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a5 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = a5 + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = I
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a6 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a6 + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = H
	a7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a7 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a7 + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = e
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a8 + 1
G:
	c6 = m.G2
	t = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[30])))
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[31])))
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[32])))
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[33])))
	u = Fn3929(m, c7, c6+2308, c8, c, a9, a9, c9)
	a = m.M
	if u == 0 {
		f = c
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		g = u
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb == 0 {
		bg = c
		bh = u
		goto i
	}
	g = u
	goto a
k:
	c5 = *(*int32)(unsafe.Add(a, uint32(o)+152))
	aP = m.T0[c5].(func(*base.Module, int32, int32) int32)(m, o, 0)
	a = m.M
	if aP != 0 {
		c = aP
		goto j
	}
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		f = aQ
		goto f
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	f = aS
	goto f
b:
	aH = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[34])))
	H = *(*int32)(unsafe.Add(a, uint32(b)+200))
	I = *(*int32)(unsafe.Add(a, uint32(b)+196))
	J = *(*int32)(unsafe.Add(a, uint32(b)+192))
	K = *(*int32)(unsafe.Add(a, uint32(b)+188))
	L = *(*int32)(unsafe.Add(a, uint32(b)+184))
	N = *(*int32)(unsafe.Add(a, uint32(b)+180))
	O = *(*int32)(unsafe.Add(a, uint32(b)+176))
	P = *(*int32)(unsafe.Add(a, uint32(b)+172))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+168))
	R = *(*int32)(unsafe.Add(a, uint32(b)+164))
	S = *(*int32)(unsafe.Add(a, uint32(b)+160))
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	U = *(*int32)(unsafe.Add(a, uint32(b)+152))
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	W = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[35])))
	if aI < 1 {
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if c0 != 144 {
		goto k
	}
	aJ = m.G1
	aK = aI + -1
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[35]))) = aK
	p = *(*int32)(unsafe.Add(a, uint32(aJ+928996+aK<<2)+628))
	base.MemoryFill(m, p, int32(0), int32(144))
	c1 = m.Env.PyObject_Init(m, p, o)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
	goto j
g:
	if l2 != 1 {
		goto n
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if aq < 1073741824 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
l:
	cg = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < ar {
		goto I
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = ar + 1
I:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ci
J:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cj != 0 {
		goto K
	}
	ck = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < as {
		goto L
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = as + 1
L:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = cm
K:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cn != 0 {
		goto M
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	at = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
M:
	co = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if co != 0 {
		goto O
	}
	E = *(*int32)(unsafe.Add(a, uint32(h)+12))
	au = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < au {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = au + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = E
O:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if cp != 0 {
		goto Q
	}
	cq = m.G31
	av = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < av {
		goto R
	}
	cr = m.G31
	*(*int32)(unsafe.Add(a, uint32(cr))) = av + 1
R:
	cs = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = cs
Q:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ct != 0 {
		goto S
	}
	cu = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < aw {
		goto T
	}
	cv = m.G5
	*(*int32)(unsafe.Add(a, uint32(cv))) = aw + 1
T:
	cw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cw
S:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cx != 0 {
		goto U
	}
	cy = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ax {
		goto V
	}
	cz = m.G5
	*(*int32)(unsafe.Add(a, uint32(cz))) = ax + 1
V:
	cA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cA
U:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if cB != 0 {
		goto W
	}
	cC = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < ay {
		goto X
	}
	cD = m.G5
	*(*int32)(unsafe.Add(a, uint32(cD))) = ay + 1
X:
	cE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cE
W:
	cF = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if cF != 0 {
		goto Y
	}
	cG = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[36])))
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = F
Y:
	cH = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if cH != 0 {
		goto aa
	}
	cI = m.G30
	aA = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < aA {
		goto ab
	}
	cJ = m.G30
	*(*int32)(unsafe.Add(a, uint32(cJ))) = aA + 1
ab:
	cK = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = cK
aa:
	cL = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if cL != 0 {
		goto ac
	}
	cM = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[37])))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = G
ac:
	cN = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if cN != 0 {
		goto ae
	}
	cO = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < aC {
		goto af
	}
	cP = m.G5
	*(*int32)(unsafe.Add(a, uint32(cP))) = aC + 1
af:
	cQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = cQ
ae:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if cR != 0 {
		goto ag
	}
	cS = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < aD {
		goto ah
	}
	cT = m.G5
	*(*int32)(unsafe.Add(a, uint32(cT))) = aD + 1
ah:
	cU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = cU
ag:
	cV = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if cV != 0 {
		goto ai
	}
	cW = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aE {
		goto aj
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aE + 1
aj:
	cY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = cY
ai:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if aF != 0 {
		e = aF
		goto b
	}
	cZ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[38])))
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = n
	e = n
	goto b
h:
	bo = m.G1
	bp = Fn3927(m, l3, l1+l2<<2, b+64, b+144, l2, w, bo+23270)
	a = m.M
	if bp < 0 {
		r = i
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bq != 0 {
		goto al
	}
	br = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < aa {
		goto am
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = aa + 1
am:
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = bt
al:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bu != 0 {
		goto an
	}
	bv = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ab {
		goto ao
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = ab + 1
ao:
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
an:
	by = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if by != 0 {
		goto ap
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
ap:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bz != 0 {
		goto ar
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = z
ar:
	bA = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if bA != 0 {
		goto at
	}
	bB = m.G31
	ae = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ae {
		goto au
	}
	bC = m.G31
	*(*int32)(unsafe.Add(a, uint32(bC))) = ae + 1
au:
	bD = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bD
at:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if bE != 0 {
		goto av
	}
	bF = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < af {
		goto aw
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = af + 1
aw:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bH
av:
	bI = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if bI != 0 {
		goto ax
	}
	bJ = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ag {
		goto ay
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag + 1
ay:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = bL
ax:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if bM != 0 {
		goto az
	}
	bN = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ah {
		goto aA
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = ah + 1
aA:
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bP
az:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if bQ != 0 {
		goto aB
	}
	bR = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ai {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ai + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = A
aB:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if bS != 0 {
		goto aD
	}
	bT = m.G30
	aj = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aj {
		goto aE
	}
	bU = m.G30
	*(*int32)(unsafe.Add(a, uint32(bU))) = aj + 1
aE:
	bV = m.G30
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = bV
aD:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if bW != 0 {
		goto aF
	}
	bX = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[37])))
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ak + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = B
aF:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if bY != 0 {
		goto aH
	}
	bZ = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < al {
		goto aI
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = al + 1
aI:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = b1
aH:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if b2 != 0 {
		goto aJ
	}
	b3 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < am {
		goto aK
	}
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b4))) = am + 1
aK:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = b5
aJ:
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if b6 != 0 {
		goto aL
	}
	b7 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < an {
		goto aM
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = an + 1
aM:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = b9
aL:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ao != 0 {
		C = ao
		goto aN
	}
	ca = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[38])))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
aO:
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = j
	C = j
aN:
	if l2 != 0 {
		e = C
		goto b
	}
	cb = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cb != 0 {
		e = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 23270
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 123923
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, k+123345, b+32)
	a = m.M
	r = i
	goto c
m:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
aP:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
	goto h
H:
	*(*int32)(unsafe.Add(a, uint32(l))) = aq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = l
	cf = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cf != 0 {
		goto J
	}
	goto l
	goto l
}
func Fn4271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cv, b, ay, cw, ab, ac, az, ad, aA, cx, cy, aB, cz, J, aC, ae int32
	var cA, K, cB, cC, cD, L, aD, aE, N, aF, af, ag, aG, cE, O, aH int32
	var P, j, aI, aJ, aK, cF, cG, C, aL, aM, aN, t, cH, aO, aP, aQ int32
	var cI, cJ, cK, Q, aR, aS, aT, aU, aV, aW, cL, k, c, cM, ah, aX int32
	var aY, ai, aZ, a0, f, aj, g, ak, D, al, a1, a2, E, cN, am, q int32
	var cO, a3, an, a4, ao, a5, cP, r, d, e, cQ, a6, cR, a7, cS, cT int32
	var h, a8, a9, cU, cV, i, ba, ap, bb, bc, bd, be, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn, bo, cW, cX, F, bp, bq, br, R, bs, bt, aq int32
	var bu, cY, s, l, cZ, bv, c0, c1, c2, c3, c4, ar, bw, bx, as, c5 int32
	var by, at, bz, c6, c7, au, bA, av, bB, bC, aw, bD, bE, bF, S, bG int32
	var bH, bI, T, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, U, bS, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, ax, b3, b4, b5, b6, b7, V, b8 int32
	var b9, ca, cb, n, o, p, G, H, cc, c8, c9, da, cd, ce, cf, cg int32
	var u, v, ch, ci, cj, W, X, Y, ck, cl, w, x, y, cm, z, A int32
	var B, cn, co, cp, cq, Z, cr, cs, aa, ct, cu, I int32
	var db int64
	_, _, _ = cD, cH, cK
	cv = m.G0
	b = cv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ay = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cw
	db = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = db
	if l3 == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ab < 0 {
		goto j
	}
	if ab == 0 {
		goto C
	}
	switch l2 {
	case 0:
		goto D
	case 1:
		goto E
	case 2:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 3588
	cH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto U
	}
	aO = t + 6331
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto W
	}
	aP = 2
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto Y
	}
	aQ = t + 30434
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	cI = m.G10
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, t+123345, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Q == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	aT = m.G1
	Fn3995(m, aT+3549, 322, aT+2329)
	a = m.M
	I = 0
e:
	m.G0 = b + 96
	return I
l:
	if B == 0 {
		goto m
	}
	cn = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cn {
		goto m
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = co
	if co != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	if z == 0 {
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cp {
		goto n
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cq
	if cq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z == 0 {
		goto o
	}
	cr = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < cr {
		goto o
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cs
	if cs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
o:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aa == 0 {
		I = A
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ct {
		I = A
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = cu
	if cu != 0 {
		I = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	I = A
	goto e
b:
	cm = m.G1
	Fn3995(m, cm+3549, w, cm+2329)
	a = m.M
	z = x
	A = 0
	B = y
	goto l
aa:
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aW
	cL = m.G53
	k = Fn3987(m, cL, b+60, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = k
	if k != 0 {
		goto ab
	}
	w = 325
	x = aW
	y = 0
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ + 1
ac:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aK
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	C = m.Env.PyObject_VectorcallMethod(m, cG, b+56, int32(-2147483647), aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto G
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if C != 0 {
		goto aa
	}
	aN = 0
	w = 324
	x = aN
	y = aN
	goto b
C:
	switch l2 + -1 {
	case 0:
		af = 0
		goto H
	case 1:
		goto ad
	default:
		goto T
	}
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto d
	}
	aD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aD {
		goto d
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aE
	if aE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
D:
	cx = m.G1
	cy = Fn4207(m, l3, l1+l2<<2, b+56, b+72, l2, ab, cx+3588)
	a = m.M
	if cy < 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aB != 0 {
		ae = aB
		goto ae
	}
	cz = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[42])))
	aC = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	ae = J
ae:
	if l2 != 0 {
		P = ae
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if cA != 0 {
		P = ae
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 3588
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 123923
	cB = m.G10
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, K+123345, b+32)
	a = m.M
	goto j
E:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	goto D
S:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ac
	goto E
H:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aG + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	if af != 0 {
		P = af
		goto f
	}
	cE = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[42])))
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aH {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aH + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	P = O
	goto f
ad:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	af = N
	goto H
U:
	aO = t + 7301
	goto V
W:
	aP = 1
	goto X
Y:
	aQ = t + 123923
	goto Z
ab:
	c = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if c == 0 {
		goto I
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(cM)+112))
	if ah == 0 {
		goto I
	}
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		goto J
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	if aY != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
J:
	ai = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	if ai != 0 {
		goto al
	}
	aZ = 0
	G = aZ
	H = aZ
am:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto K
	}
	c8 = m.G22
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	da = Fn4029(m, cc, c9)
	a = m.M
	if da != 0 {
		goto an
	}
	W = 325
	X = G
	Y = H
ao:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		w = W
		x = X
		y = Y
		goto b
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl != 0 {
		w = W
		x = X
		y = Y
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = W
	x = X
	y = Y
	goto b
c:
	ch = m.G5
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	if ci <= 1073741823 {
		goto ap
	}
	z = u
	A = ch
	B = v
	goto l
L:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = cf
	v = cg
	goto c
a:
	if c == 0 {
		w = n
		x = o
		y = p
		goto b
	}
	W = n
	X = o
	Y = p
	goto ao
M:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
	n = b8
	o = b9
	p = cb
	goto a
I:
	b4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if b4 <= 1073741823 {
		goto aq
	}
	b5 = 0
	n = 325
	o = b5
	p = b5
	goto a
al:
	a0 = 0
	aj = a0
	ak = ai
	al = a0
	f = aj
	g = ak
	D = al
ar:
	if D == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
p:
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cN = *(*int32)(unsafe.Add(a, uint32(E)+92))
	am = cN
as:
	q = *(*int32)(unsafe.Add(a, uint32(am)))
	if q == 0 {
		goto at
	}
	cO = m.G5
	if q != cO {
		goto au
	}
at:
	a3 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if a3 != 0 {
		am = a3
		goto as
	}
	an = 0
	r = an
	d = an
	e = an
av:
	cQ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[43])))
	cR = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a7 == 0 {
		goto aw
	}
	cS = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, j, a6)
	a = m.M
	h = cS
ax:
	if h == 0 {
		goto ay
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a8 + 1
az:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a9
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = m.Env.PyObject_VectorcallMethod(m, cV, b+56, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if ba < 1073741824 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
q:
	if i != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
g:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	bu = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cY = m.G45
	if bu == aq {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	l = *(*int32)(unsafe.Add(a, uint32(cY)))
	if s == l {
		goto r
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(cZ)+84))
	if bv&67108864 == 0 {
		goto aC
	}
	c0 = Fn4272(m, s, l)
	a = m.M
	au = c0
N:
	if au == 0 {
		goto h
	}
r:
	bA = m.G1
	Fn3995(m, bA+3549, 327, bA+2329)
	a = m.M
	Fn4208(m, E, b+92, b+84, b+88)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bB = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bB {
		goto O
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = bC
	if bC != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
O:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aw = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bD = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bD {
		goto P
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(aw))) = bE
	if bE != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
P:
	bF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	S = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if S == bF {
		goto s
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto s
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = r
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bJ
	if T == bJ {
		goto t
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto t
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
t:
	if e == 0 {
		goto u
	}
	bM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bM {
		goto u
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bN
	if bN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bO {
		goto v
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bP
	if bP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bQ <= 1073741823) {
		u = f
		v = g
		goto c
	}
	b3 = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b3
	if b3 != 0 {
		u = f
		v = g
		goto c
	}
	cf = f
	cg = g
	goto L
au:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a4 + 1
aD:
	ao = *(*int32)(unsafe.Add(a, uint32(q)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
aE:
	cP = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	r = q
	d = cP
	e = ao
	goto av
aw:
	cT = m.Env.PyObject_GetAttr(m, j, a6)
	a = m.M
	h = cT
	goto ax
aF:
	b0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b0 {
		goto Q
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b1
	if b1 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
Q:
	b2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b2
	ax = m.T0[ah].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	if ax == b2 {
		G = i
		H = g
		goto am
	}
	aj = i
	ak = ax
	al = g
	f = aj
	g = ak
	D = al
	goto ar
ay:
	br = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = br
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == br {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto g
aA:
	ap = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ap
	if ap == 0 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bc = ap
aH:
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto q
aG:
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		goto q
	}
	bc = bb
	goto aH
aB:
	if f == 0 {
		goto w
	}
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bg
	if e == bg {
		goto x
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if r == 0 {
		goto y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if d == 0 {
		goto z
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bn + 1
aI:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bo
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	F = m.Env.PyObject_VectorcallMethod(m, cX, b+56, int32(-2147483647), bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	bp = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bp {
		goto R
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bq
	if bq != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if F != 0 {
		goto aF
	}
	n = 331
	o = i
	p = g
	goto a
h:
	bR = *(*int32)(unsafe.Add(a, uint32(E)+92))
	U = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = r
	if U == 0 {
		goto A
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto A
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
A:
	if e == 0 {
		goto B
	}
	bU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bU {
		goto B
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bV
	if bV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	bW = 327
	if d == 0 {
		n = bW
		o = f
		p = g
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bX {
		n = bW
		o = f
		p = g
		goto a
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	bZ = 327
	if bY == 0 {
		b8 = bZ
		b9 = f
		ca = d
		cb = g
		goto M
	}
	n = bZ
	o = f
	p = g
	goto a
aC:
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+84))
	if -1 < c2 {
		goto i
	}
	if -1 < bv {
		goto i
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(s)+84))
	if c3&1073741824 == 0 {
		goto i
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+87)))
	if c4&64 == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(s)+172))
	if ar == 0 {
		goto aJ
	}
	bw = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if bw < 1 {
		goto h
	}
	bx = bw
	as = ar + 16
aK:
	c5 = *(*int32)(unsafe.Add(a, uint32(as)))
	if c5 == l {
		goto r
	}
	by = bx + -1
	if by == 0 {
		goto h
	}
	bx = by
	as = as + 4
	goto aK
i:
	c7 = m.Env.PyErr_GivenExceptionMatches(m, s, l)
	a = m.M
	au = c7
	goto N
aJ:
	at = s
aL:
	if at == 0 {
		goto aM
	}
	bz = *(*int32)(unsafe.Add(a, uint32(at)+128))
	if bz != l {
		at = bz
		goto aL
	}
	goto r
aM:
	c6 = m.G14
	au = base.B2i32(l == c6)
	goto N
aq:
	b6 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b6
	b7 = 325
	V = 0
	if b6 != 0 {
		n = b7
		o = V
		p = V
		goto a
	}
	b8 = b7
	b9 = V
	ca = k
	cb = V
	goto M
K:
	cd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cd {
		u = G
		v = H
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ce
	if ce != 0 {
		u = G
		v = H
		goto c
	}
	cf = G
	cg = H
	goto L
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
ap:
	cj = m.G5
	*(*int32)(unsafe.Add(a, uint32(cj))) = ci + 1
	z = u
	A = cj
	B = v
	goto l
}
func Fn7104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b2, b, af, b3, G, ag, O, ah, P, ai, b4, b5, Q, aj, R, ak int32
	var H, b6, b7, b8, b9, ca, al, S, T, am, cb, an, ao, U, q, r int32
	var cc, cd, ce, cf, ap, aq, h, d, cg, V, ch, w, ar, as, ci, cj int32
	var ck, at, k, au, av, aw, cl, ax, cm, ay, cn, co, i, cp, az, cq int32
	var aA, cr, cs, aB, aC, aD, ct, aE, cu, aF, cv, cw, j, cx, aG, cy int32
	var aH, cz, cA, aI, aJ, aK, aL, cB, W, cC, x, aM, aN, cD, cE, cF int32
	var aO, e, aP, cG, X, cH, y, aQ, aR, cI, cJ, cK, aS, f, cL, cM int32
	var Y, Z, aT, aU, aV, aW, z, s, aX, aY, A, aZ, a0, a1, a2, cN int32
	var cO, aa, ab, a3, a4, a5, a6, t, B, a7, a8, l, a9, ba, bb, bc int32
	var bd, be, cP, bf, cQ, bg, cR, cS, bh, bi, bj, bk, cT, ac, cU, C int32
	var bl, bm, cV, cW, cX, bn, bo, bp, bq, g, cY, cZ, ad, ae, br, bs int32
	var bt, bu, D, u, bv, bw, bx, n, by, bz, bA, bB, c0, bC, c1, bD int32
	var c2, c3, bE, bF, bG, bH, c4, bI, c5, bJ, c6, c7, c8, c9, bK, bL int32
	var bM, bN, o, p, bO, bP, bQ, bR, c, bS, v, I, bT, bU, J, bV int32
	var bW, E, K, da, db, dc, L, bX, bY, N, bZ, b0, b1, F int32
	var dd int64
	_, _ = b8, dc
	b2 = m.G0
	b = b2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b3
	dd = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dd
	if l3 == 0 {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto p
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto q
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 30434
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+123345, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto i
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	b1 = m.G1
	Fn6832(m, b1+99911, 112, b1+1506)
	a = m.M
	F = 0
f:
	m.G0 = b + 80
	return F
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bX {
		goto e
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bY
	if bY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 30434
	da = m.G10
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_Format(m, db, K+123345, b+32)
	a = m.M
	goto d
N:
	E = q + 2
	goto b
O:
	E = q + 3
	goto b
g:
	aq = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cg = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[48])))
	V = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[49])))
	ch = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cg, V, ch)
	a = m.M
	if w == 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		k = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	k = w
r:
	au = m.Env.PyObject_IsInstance(m, h, k)
	a = m.M
	if au != -1 {
		goto Q
	}
	o = 115
	p = k
h:
	bO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bO {
		c = o
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bP
	if bP != 0 {
		c = o
		goto a
	}
	bQ = o
	bR = p
R:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	c = bQ
a:
	bS = m.G1
	Fn6832(m, bS+99911, c, bS+1506)
	a = m.M
	v = 0
s:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		F = v
		goto f
	}
	bV = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bV {
		F = v
		goto f
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bW
	if bW != 0 {
		F = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	F = v
	goto f
t:
	al = (2 - l2) & 3
	if al == 0 {
		U = l2
		goto S
	}
	S = l2
	T = b + 72 + l2<<2
	am = al
T:
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	if cb == 0 {
		E = S
		goto b
	}
	an = S + 1
	ao = am + -1
	if ao != 0 {
		S = an
		T = T + 4
		am = ao
		goto T
	}
	U = an
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	q = U
	r = b + 72 + U<<2
U:
	cc = *(*int32)(unsafe.Add(a, uint32(r)))
	if cc == 0 {
		E = q
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cd != 0 {
		goto V
	}
	E = q + 1
	goto b
K:
	b9 = m.G1
	ca = Fn7084(m, l3, ag, b+56, b+72, l2, G, b9+103078)
	a = m.M
	if ca < 0 {
		goto d
	}
	goto t
p:
	if l2 != 2 {
		goto M
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	b4 = m.G1
	b5 = Fn7084(m, l3, ag, b+56, b+72, l2, G, b4+103078)
	a = m.M
	if b5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
L:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto q
V:
	ce = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if ce == 0 {
		goto N
	}
	cf = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cf == 0 {
		goto O
	}
	ap = q + 4
	if ap != 2 {
		q = ap
		r = r + 16
		goto U
	}
	goto g
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto u
	}
	ci = m.G11
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, as, cj)
	a = m.M
	if ck != 0 {
		goto aa
	}
	c = 115
	goto a
u:
	at = Fn6835(m, V)
	a = m.M
	if at != 0 {
		k = at
		goto r
	}
	c = 115
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
Q:
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if au == 0 {
		goto ab
	}
	cl = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[50])))
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if ay == 0 {
		goto ac
	}
	cn = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, h, ax)
	a = m.M
	i = cn
ad:
	if i != 0 {
		goto ae
	}
	c = 116
	goto a
c:
	c4 = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[51])))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(c5)+76))
	if bJ == 0 {
		goto af
	}
	c6 = m.G30
	c7 = m.T0[bJ].(func(*base.Module, int32, int32, int32) int32)(m, d, bI, c6)
	a = m.M
	bK = c7
ag:
	if 0 <= bK {
		goto ah
	}
	c = 122
	goto a
w:
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
	goto c
ab:
	aL = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[48])))
	W = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[52])))
	cC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cB, W, cC)
	a = m.M
	if x == 0 {
		goto ai
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		e = x
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aM + 1
	e = x
x:
	aP = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[48])))
	X = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[53])))
	cH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cG, X, cH)
	a = m.M
	if y == 0 {
		goto aj
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		f = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
	f = y
y:
	cL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cM = m.G43
	if cL == cM {
		goto ak
	}
	z = f
	s = 0
	aX = b + 60
	aY = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	A = Fn6824(m, z, aX, aY)
	a = m.M
	if s == 0 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if A == 0 {
		goto l
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cO = m.G43
	if cN == cO {
		goto am
	}
	t = 0
	B = e
	a7 = b + 60
	a8 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	l = Fn6824(m, B, a7, a8)
	a = m.M
	if t == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto A
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto B
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if l != 0 {
		goto ao
	}
	c = 119
	goto a
ac:
	co = m.Env.PyObject_GetAttr(m, h, ax)
	a = m.M
	i = co
	goto ad
ae:
	cp = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[50])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if aA == 0 {
		goto ap
	}
	cr = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, d, az, i)
	a = m.M
	aB = cr
aq:
	if 0 <= aB {
		goto ar
	}
	o = 116
	p = i
	goto h
ap:
	cs = m.Env.PyObject_SetAttr(m, d, az, i)
	a = m.M
	aB = cs
	goto aq
ar:
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto C
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aD
	if aD != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	ct = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[54])))
	cu = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aF == 0 {
		goto as
	}
	cv = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	j = cv
at:
	if j != 0 {
		goto au
	}
	c = 117
	goto a
as:
	cw = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	j = cw
	goto at
au:
	cx = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[54])))
	cy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if aH == 0 {
		goto av
	}
	cz = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, j)
	a = m.M
	aI = cz
aw:
	if 0 <= aI {
		goto ax
	}
	o = 117
	p = j
	goto h
av:
	cA = m.Env.PyObject_SetAttr(m, d, aG, j)
	a = m.M
	aI = cA
	goto aw
ax:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK == 0 {
		bH = j
		goto w
	}
	goto c
ai:
	aN = m.Env.PyErr_Occurred(m)
	a = m.M
	if aN == 0 {
		goto D
	}
	cD = m.G11
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_GivenExceptionMatches(m, aN, cE)
	a = m.M
	if cF != 0 {
		goto ay
	}
	c = 119
	goto a
D:
	aO = Fn6835(m, W)
	a = m.M
	if aO != 0 {
		e = aO
		goto x
	}
	c = 119
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
n:
	cY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cZ = m.G43
	if cY == cZ {
		goto az
	}
	D = g
	u = 0
	bv = b + 60
	bw = -2147483648
aA:
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	n = Fn6824(m, D, bv, bw)
	a = m.M
	if u == bx {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		goto E
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	if n != 0 {
		goto aB
	}
	c = 120
	goto a
l:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if bo <= 1073741823 {
		goto aC
	}
	c = 119
	goto a
aj:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto aD
	}
	cI = m.G11
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_GivenExceptionMatches(m, aR, cJ)
	a = m.M
	if cK == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	aS = Fn6835(m, X)
	a = m.M
	if aS == 0 {
		goto l
	}
	f = aS
	goto y
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aE:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
aF:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	z = Y
	s = Z
	aX = b + 56
	aY = 2
	goto al
am:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a3 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a3 + 1
aG:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a4 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a4 + 1
aH:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto G
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	t = ab
	B = aa
	a7 = b + 56
	a8 = 2
	goto an
ao:
	cP = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[50])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if bg == 0 {
		goto aI
	}
	cR = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, d, bf, l)
	a = m.M
	bh = cR
aJ:
	if 0 <= bh {
		goto aK
	}
	o = 119
	p = l
	goto h
aI:
	cS = m.Env.PyObject_SetAttr(m, d, bf, l)
	a = m.M
	bh = cS
	goto aJ
aK:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bk = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[48])))
	ac = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[55])))
	cU = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cT, ac, cU)
	a = m.M
	if C == 0 {
		goto aL
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		g = C
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bl + 1
	g = C
	goto n
aL:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto I
	}
	cV = m.G11
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bm, cW)
	a = m.M
	if cX != 0 {
		goto aM
	}
	c = 120
	goto a
I:
	bn = Fn6835(m, ac)
	a = m.M
	if bn != 0 {
		g = bn
		goto n
	}
	c = 120
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
aC:
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	bq = 119
	if bp != 0 {
		c = bq
		goto a
	}
	bQ = bq
	bR = e
	goto R
az:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(g)+12))
	br = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < br {
		goto aN
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = br + 1
aN:
	bs = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bs {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bs + 1
aO:
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto J
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	D = ad
	u = ae
	bv = b + 56
	bw = 1
	goto aA
aB:
	c0 = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[54])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if bD == 0 {
		goto aP
	}
	c2 = m.T0[bD].(func(*base.Module, int32, int32, int32) int32)(m, d, bC, n)
	a = m.M
	bE = c2
aQ:
	if 0 <= bE {
		goto aR
	}
	o = 120
	p = n
	goto h
aP:
	c3 = m.Env.PyObject_SetAttr(m, d, bC, n)
	a = m.M
	bE = c3
	goto aQ
aR:
	bF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bG
	if bG != 0 {
		goto c
	}
	bH = n
	goto w
af:
	c8 = m.G30
	c9 = m.Env.PyObject_SetAttr(m, d, bI, c8)
	a = m.M
	bK = c9
	goto ag
ah:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		v = bL
		goto s
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	v = bN
	goto s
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
	Fn8628(m, c4+28953, q, c4+775)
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
	d3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[56])))
	aS = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[57])))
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
	m.Env.PyErr_SetString(m, da, c8+34336)
	a = m.M
	q = aX
	goto b
ao:
	aY = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[56])))
	as = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[58])))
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
	cL = 30434
aA:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = cK + cL
	eb = m.G25
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	ed = m.Env.PyErr_Format(m, ec, cK+59554, d+32)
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
	dM = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[56])))
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[57])))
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
	dF = m.Env.PyErr_Format(m, dE, dC+123429, d)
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
	bI = 30434
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bH + bI
	dG = m.G25
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	dI = m.Env.PyErr_Format(m, dH, bH+59554, d+16)
	a = m.M
aV:
	s = bG
	t = 321
	u = e
	v = c
	goto c
aW:
	bI = 123923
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
	cL = 123923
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
func Fn10229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, ck, b, cl, ac, ad, ay, cm, cn, v, I, co, cp, cq, J, az int32
	var c, w, cr, cs, ct, K, cu, cv, cw, aA, aB, aC, aD, aE, L, ae int32
	var cx, cy, cz, aF, aG, cA, cB, g, aH, aI, aJ, aK, cC, cD, B, aL int32
	var af, aM, aN, aO, aP, ag, cE, cF, i, aQ, aR, cG, cH, cI, cJ, aS int32
	var aT, aU, aV, aW, aX, ah, aY, aZ, ai, a0, a1, a2, a3, cK, f, cL int32
	var a4, cM, a5, cN, cO, h, cP, cQ, cR, cS, a6, a7, a8, a9, ba, cT int32
	var cU, cV, d, bb, cW, bc, cX, bd, cY, cZ, x, aj, E, ak, be, bf int32
	var F, N, c0, bg, bh, bi, bj, O, c1, bk, bl, c2, al, bm, am, c3 int32
	var j, P, an, Q, y, R, bn, bo, c4, S, bp, T, U, V, c5, bq int32
	var c6, br, c7, bs, c8, ao, ap, aq, ar, bt, c9, bu, bv, da, bw, o int32
	var db, dc, bx, dd, de, by, bz, bA, bB, bC, bD, bE, k, bF, bG, bH int32
	var df, dg, dh, di, dj, dk, dl, e, as, dm, bI, bJ, dn, do, dp, dq int32
	var dr, ds, dt, du, dv, dw, dx, W, bK, dy, X, at, bL, l, dz, dA int32
	var dB, n, bM, au, dC, dD, dE, bN, bO, dF, dG, bP, bQ, bR, bS, bT int32
	var Y, Z, aa, bU, bV, bW, bX, bY, bZ, b0, av, aw, b1, r, s, t int32
	var b2, b3, b4, b5, b6, b7, p, C, D, b8, b9, ca, cb, z, A, cc int32
	var cd, ce, cf, cg, ch, u, q, ab, ci, cj, G, H int32
	var dH int64
	_, _, _, _ = cq, cw, c2, dj
	ax = 0
	ck = m.G0
	b = ck - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	cl = m.G1
	dH = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dH
	if l3 == ax {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ac < 0 {
		goto a
	}
	if ac == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = K + 123923
	cu = m.G10
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, K+123345, b+16)
	a = m.M
a:
	cg = m.G1
	Fn10022(m, cg+106058, 241, cg+1738)
	a = m.M
	G = 0
	H = b
e:
	m.G0 = H + 112
	return G
d:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if ab == 0 {
		G = u
		H = q
		goto e
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ci {
		G = u
		H = q
		goto e
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cj
	if cj != 0 {
		G = u
		H = q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	G = u
	H = q
	goto e
f:
	ch = m.G1
	Fn10022(m, ch+106058, 242, ch+1738)
	a = m.M
	u = 0
	q = b
	goto d
K:
	aC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aC {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aC + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = b + 84
	aE = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[60])))
	ae = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[61])))
	if ae != cx {
		goto M
	}
	aF = 24
N:
	aG = *(*int32)(unsafe.Add(a, uint32(L+aF)))
	if aG == 0 {
		goto o
	}
	cA = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, L, aD, -2147483646, 0)
	a = m.M
	g = cA
O:
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	if g == 0 {
		goto f
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
P:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	B = m.Env.PyObject_VectorcallMethod(m, cD, b+80, int32(-2147483647), aK)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto g
	}
	af = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		aN = af
		goto Q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM
Q:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if B == 0 {
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aP + 1
R:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	i = m.Env.PyObject_VectorcallMethod(m, cF, b+80, int32(-2147483647), ag)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i != 0 {
		goto S
	}
	av = 243
	aw = ag
r:
	b1 = m.G1
	Fn10022(m, b1+106058, av, b1+1738)
	a = m.M
	cb = aw
T:
	z = 0
	A = cb
h:
	cc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	if A == 0 {
		u = z
		q = b
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ce {
		u = z
		q = b
		goto d
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cf
	if cf != 0 {
		u = z
		q = b
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = z
	q = b
	goto d
U:
	if v == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto a
i:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if w != 0 {
		goto K
	}
	cr = m.G1
	cs = m.G6
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	m.Env.PyErr_SetString(m, ct, cr+54851)
	a = m.M
	goto f
m:
	if l2 != 1 {
		goto J
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	c = J
	goto i
n:
	cm = m.G1
	cn = Fn10194(m, l3, l1+l2<<2, b+80, b+76, l2, ac, cm+106629)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cn < 0 {
		goto U
	}
	if l2 != 0 {
		c = v
		goto i
	}
	if v != 0 {
		c = v
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 106629
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 123923
	co = m.G10
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, I+123345, b+48)
	a = m.M
	goto a
I:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto n
o:
	cB = m.Env.PyObject_VectorcallDict(m, L, aD, int32(-2147483646), int32(0))
	a = m.M
	g = cB
	goto O
M:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if cy&8 == 0 {
		goto o
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aF = cz
	goto N
b:
	if p == 0 {
		goto j
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b8 {
		goto j
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b9
	if b9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	ca = m.G1
	Fn10022(m, ca+106058, D, ca+1738)
	a = m.M
	cb = C
	goto T
t:
	m.Env.X_Py_Dealloc(m, b5)
	a = m.M
	p = b4
	C = b6
	D = b7
	goto b
c:
	b2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b2 {
		p = r
		C = f
		D = t
		goto b
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = b3
	if b3 != 0 {
		p = r
		C = f
		D = t
		goto b
	}
	b4 = r
	b5 = s
	b6 = f
	b7 = t
	goto t
S:
	cG = m.G31
	if i == cG {
		goto u
	}
	cH = m.G30
	if i == cH {
		goto u
	}
	cI = m.G5
	if i != cI {
		goto X
	}
u:
	cJ = m.G31
	aU = base.B2i32(i == cJ)
Y:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	if aU == 0 {
		goto Z
	}
	aX = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[63])))
	aY = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741824 <= aY {
		f = ah
		goto w
	}
	a1 = aX + 974484
	a2 = aY
	a3 = ah
aa:
	*(*int32)(unsafe.Add(a, uint32(a3))) = a2 + 1
	cK = *(*int32)(unsafe.Add(a, uint32(a1)))
	f = cK
w:
	cL = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[64])))
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a5 == 0 {
		goto ab
	}
	cN = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, c, a4)
	a = m.M
	h = cN
ac:
	if h != 0 {
		goto ad
	}
	av = 244
	aw = f
	goto r
X:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if aS <= aT {
		aU = aT
		goto Y
	}
	p = i
	C = aS
	D = 243
	goto b
Z:
	aZ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a0 {
		f = ai
		goto w
	}
	a1 = aZ + 974584
	a2 = a0
	a3 = ai
	goto aa
ab:
	cO = m.Env.PyObject_GetAttr(m, c, a4)
	a = m.M
	h = cO
	goto ac
ad:
	cP = m.G31
	if h == cP {
		goto x
	}
	cQ = m.G30
	if h == cQ {
		goto x
	}
	cR = m.G5
	if h != cR {
		goto ae
	}
x:
	cS = m.G31
	a8 = base.B2i32(h == cS)
af:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if a8 == 0 {
		k = f
		goto z
	}
	cT = m.G5
	if f != cT {
		d = f
		goto ag
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[66])))
	d = cV
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bb + 1
ah:
	cW = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[64])))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bd == 0 {
		goto ai
	}
	cY = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, c, bc)
	a = m.M
	x = cY
aj:
	aj = 0
	E = 245
	if x == aj {
		r = aj
		s = d
		t = E
		goto c
	}
	ak = m.Env.PyObject_Size(m, x)
	a = m.M
	if ak != -1 {
		goto ak
	}
	r = x
	s = d
	t = E
	goto c
ae:
	a6 = 0
	a7 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a6 <= a7 {
		a8 = a7
		goto af
	}
	r = a6
	s = h
	t = 244
	goto c
z:
	bF = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+56))
	if bG == 0 {
		goto al
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if bH != 0 {
		goto am
	}
al:
	df = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = df
	dg = m.G1
	dh = m.G10
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, dg+81690, b)
	a = m.M
an:
	av = 246
	aw = k
	goto r
ai:
	cZ = m.Env.PyObject_GetAttr(m, c, bc)
	a = m.M
	x = cZ
	goto aj
ak:
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto A
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
A:
	F = b + 95
	N = ak
ao:
	c0 = m.G1
	bg = 100
	bh = base.I32_div_s(N, bg)
	bi = N - bh*bg
	bj = bi >> 31
	O = bi ^ bj - bj
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(c0+484064+O<<1))))
	*(*uint16)(unsafe.Add(a, uint32(F+-3))) = uint16(c1)
	bk = F + -2
	if 198 < uint32(N+99) {
		F = bk
		N = bh
		goto ao
	}
	bl = F + -3
	c2 = base.B2i32(uint32(O) < 10)
	if uint32(O) < 10 {
		goto ap
	}
	al = bl
aq:
	bm = b + 94 - al
	if -1 < ak {
		j = bm
		P = al
		goto ar
	}
	if uint32(O) < 10 {
		goto as
	}
	am = F + -4
at:
	c3 = 45
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(c3)
	j = bm + 1
	P = am
ar:
	if j == 1 {
		goto au
	}
	an = 0
	if an < j {
		goto av
	}
	Q = an
aw:
	y = m.Env.PyUnicode_New(m, Q, int32(127))
	a = m.M
	if y == 0 {
		r = an
		s = d
		t = E
		goto c
	}
	R = Q - j
	bn = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bn&32 == 0 {
		goto ax
	}
	if bn&64 != 0 {
		goto ay
	}
	bo = 28
az:
	S = y + bo
aA:
	if R < 1 {
		goto B
	}
	if R == 0 {
		goto B
	}
	base.MemoryFill(m, S, int32(32), R)
B:
	if j < 1 {
		o = y
		goto k
	}
	bp = j & 3
	if uint32(j) < 4 {
		ap = 0
		goto aB
	}
	T = 0
aC:
	U = S + R + T
	V = P + T
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(c5)
	bq = 1
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(V+bq))))
	*(*uint8)(unsafe.Add(a, uint32(U+bq))) = uint8(c6)
	br = 2
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(V+br))))
	*(*uint8)(unsafe.Add(a, uint32(U+br))) = uint8(c7)
	bs = 3
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(V+bs))))
	*(*uint8)(unsafe.Add(a, uint32(U+bs))) = uint8(c8)
	ao = T + 4
	if j&2147483644 != ao {
		T = ao
		goto aC
	}
	if bp == 0 {
		o = y
		goto k
	}
	ap = ao
aB:
	aq = S + (ap + Q - j)
	ar = P + ap
	bt = bp
aD:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(c9)
	bu = 1
	bv = bt + -1
	if bv != 0 {
		aq = aq + bu
		ar = ar + bu
		bt = bv
		goto aD
	}
	o = y
k:
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	bx = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	dd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	de = *(*int32)(unsafe.Add(a, uint32(o)+8))
	by = Fn10209(m, b+100, 3, dd+de+10, bx<<25>>31+int32(uint32(bx)>>2)&7)
	a = m.M
	if by != 0 {
		goto aE
	}
	r = o
	s = d
	t = E
	goto c
ap:
	al = bk
	goto aq
as:
	am = bl
	goto at
au:
	da = int32(*(*int8)(unsafe.Add(a, uint32(P))))
	bw = m.Env.PyUnicode_FromOrdinal(m, da)
	a = m.M
	if bw == 0 {
		r = aj
		s = d
		t = E
		goto c
	}
	o = bw
	goto k
av:
	Q = j
	goto aw
ax:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+28))
	S = c4
	goto aA
ay:
	bo = 20
	goto az
aE:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto C
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	if bA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto D
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
D:
	bD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bD {
		goto E
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bE
	if bE != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	k = by
	goto z
am:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[68])))
	e = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, B, dl)
	a = m.M
	if e == 0 {
		goto an
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dm = m.G17
	if as != dm {
		goto aF
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI <= 1073741823 {
		goto aG
	}
	l = e
l:
	dz = m.G5
	if k != dz {
		n = k
		goto aH
	}
	dA = m.G1
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[66])))
	n = dB
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bM {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bM + 1
aI:
	au = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dD
	dE = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = dE
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = l
	bN = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	bO = 5
	dF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(n)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bQ = 25
	bR = 31
	bS = 2
	bT = 7
	Y = Fn10209(m, b+80, bO, dF+dG+bO, bP<<(uint(bQ)%32)>>(uint(bR)%32)+int32(uint32(bP)>>(uint(bS)%32))&bT|(bN<<(uint(bQ)%32)>>(uint(bR)%32)+int32(uint32(bN)>>(uint(bS)%32))&bT))
	a = m.M
	if Y != 0 {
		goto aJ
	}
	Z = l
	aa = n
aK:
	bU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if !(bU <= 1073741823) {
		p = Z
		C = k
		D = 246
		goto b
	}
	bZ = bU + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bZ
	b0 = 246
	if bZ != 0 {
		p = Z
		C = k
		D = b0
		goto b
	}
	b4 = Z
	b5 = aa
	b6 = k
	b7 = b0
	goto t
aJ:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto F
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bW
	if bW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	bX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bX {
		z = Y
		A = k
		goto h
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bY
	if bY != 0 {
		z = Y
		A = k
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	z = Y
	A = k
	goto h
G:
	if 1073741823 < at {
		l = X
		goto l
	}
	bL = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	if bL != 0 {
		l = X
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	l = X
	goto l
aF:
	dn = m.G36
	if as != dn {
		goto aL
	}
	do = m.G36
	dp = *(*int32)(unsafe.Add(a, uint32(do)+44))
	dq = m.T0[dp].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	W = dq
H:
	bK = 0
	if W == bK {
		Z = bK
		aa = e
		goto aK
	}
	dy = *(*int32)(unsafe.Add(a, uint32(e)))
	X = W
	at = dy
	goto G
aG:
	bJ = bI + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bJ
	X = e
	at = bJ
	goto G
aL:
	dr = m.G35
	if as == dr {
		ds = m.G35
		dt = *(*int32)(unsafe.Add(a, uint32(ds)+44))
		du = m.T0[dt].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		W = du
		goto H
	}
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[72])))
	dx = m.Env.PyObject_Format(m, e, dw)
	a = m.M
	W = dx
	goto H
}
func Fn11044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, cf, b, ao, V, W, ap, X, aq, Y, ar, cg, ch, as, ci, E int32
	var at, F, cj, Z, ck, G, au, aa, ab, av, ac, aw, cl, H, ax, w int32
	var cm, ay, az, cn, co, cp, p, d, ad, cq, ae, I, af, aA, aB, ag int32
	var cr, aC, ah, aD, cs, ct, aE, cu, aF, cv, cw, h, ai, aG, aH, cx int32
	var cy, g, aI, aj, aJ, aK, aL, cz, cA, cB, cC, aM, aN, aO, aP, aQ int32
	var cD, ak, cE, x, aR, aS, cF, cG, cH, aT, cI, aU, cJ, aV, cK, cL int32
	var c, aW, aX, y, e, aY, cM, cN, cO, aZ, cP, cQ, cR, al, cS, cT int32
	var cU, cV, a0, cW, a1, cX, cY, l, cZ, c0, c1, a2, a3, c2, c3, J int32
	var a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, i, c4, bf, c5, bg int32
	var c6, c7, j, bh, bi, bj, bk, bl, k, q, r, s, t, bm, bn, bo int32
	var bp, c8, c9, am, an, bq, br, bs, bt, bu, n, bv, u, da, bw, db int32
	var o, bx, K, by, bz, bA, bB, bC, bD, bE, bF, bG, z, A, B, C int32
	var bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, dc, dd, L, bR, bS, bT int32
	var bU, bV, bW, bX, bY, bZ, f, b0, v, N, b1, b2, O, b3, b4, P int32
	var b5, b6, b7, Q, de, df, dg, R, b8, b9, S, ca, cb, T, cc, cd int32
	var ce, D int32
	var dh, di int64
	_, _, _ = cm, cp, dg
	U = 0
	cf = m.G0
	b = cf - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ao = m.G1
	dh = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dh
	di = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = di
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 34767
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 30434
	cm = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto T
	}
	ay = w + 6331
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ay
	if l2 < 2 {
		goto V
	}
	az = 3
W:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = az
	cn = m.G10
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, w+123345, b)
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
	Fn10781(m, ce+34569, 884, ce+933)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 34767
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 30434
	de = m.G10
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	dg = m.Env.PyErr_Format(m, df, Q+123345, b+32)
	a = m.M
	goto h
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cq = m.G67
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	I = *(*int32)(unsafe.Add(a, uint32(cq)))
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
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if cr == I {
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
	cg = m.G1
	ch = Fn10947(m, l3, l1+l2<<2, b+80, b+64, l2, V, cg+34767)
	a = m.M
	if ch < 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if as != 0 {
		F = as
		goto aa
	}
	ci = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[75])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if cj == 0 {
		b7 = l2
		goto x
	}
	Z = l2 + 1
	if Z == 2 {
		p = F
		goto d
	}
	ck = *(*int32)(unsafe.Add(a, uint32(b+64+Z<<2)))
	if ck == 0 {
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
	cl = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[75])))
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
	ay = w + 7301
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
	Fn10781(m, b0+34569, f, b0+933)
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
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	L = m.Env.PyObject_VectorcallMethod(m, dd, b+80, int32(-2147483646), int32(0))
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
	c8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c9 = m.G43
	if c8 == c9 {
		goto an
	}
	bu = b + 80 | 4
	n = 0
	bv = -2147483645
	u = j
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	da = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bw = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	o = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[78])))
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
	c4 = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[79])))
	c5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(c5)+72))
	if bg == 0 {
		goto ar
	}
	c6 = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, i, bf)
	a = m.M
	j = c6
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
	cI = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[80])))
	cJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if aV == 0 {
		goto au
	}
	cK = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, d, aU)
	a = m.M
	c = cK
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
	ct = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[80])))
	cu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if aF == 0 {
		goto ay
	}
	cv = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	h = cv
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
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	g = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483647), aH)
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
	cz = m.G31
	if g == cz {
		goto I
	}
	cA = m.G30
	if g == cA {
		goto I
	}
	cB = m.G5
	if g != cB {
		goto aC
	}
I:
	cC = m.G31
	aN = base.B2i32(g == cC)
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
	cD = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[82])))
	ak = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[83])))
	cE = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cD, ak, cE)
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
	cs = m.G14
	if I != cs {
		goto k
	}
	goto g
ay:
	cw = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	h = cw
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
	cF = m.G11
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, aS, cG)
	a = m.M
	if cH != 0 {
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
	cL = m.Env.PyObject_GetAttr(m, d, aU)
	a = m.M
	c = cL
	goto av
ax:
	aY = 0
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[84])))
	cO = m.Env.PyDict_SetItem(m, e, cN, p)
	a = m.M
	if !(aY <= cO) {
		k = c
		q = aY
		r = e
		s = y
		t = c
		goto c
	}
	aZ = 0
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[85])))
	cR = m.Env.PyDict_SetItem(m, e, cQ, ad)
	a = m.M
	if !(aZ <= cR) {
		k = c
		q = aZ
		r = e
		s = y
		t = c
		goto c
	}
	al = 0
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[86])))
	cU = m.Env.PyDict_SetItem(m, e, cT, d)
	a = m.M
	if !(al <= cU) {
		k = c
		q = al
		r = e
		s = y
		t = c
		goto c
	}
	cV = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[87])))
	cW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a1 == 0 {
		goto aI
	}
	cX = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, d, a0)
	a = m.M
	l = cX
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
	cY = m.Env.PyObject_GetAttr(m, d, a0)
	a = m.M
	l = cY
	goto aJ
aK:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[88])))
	c1 = m.Env.PyDict_SetItem(m, e, c0, l)
	a = m.M
	if !(0 <= c1) {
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
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, c3, b+80, int32(-2147483646), int32(0))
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
	c7 = m.Env.PyObject_GetAttr(m, i, bf)
	a = m.M
	j = c7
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
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b4
	c9 = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[91])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 103078
	ci = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	au = r + 6331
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
	aw = r + 30434
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	cj = m.G10
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, r+123345, b)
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
	Fn12445(m, az+101240, 61, az+903)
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
	Fn12445(m, bY+101240, c, bY+903)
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
	I = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[92])))
	U = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[93])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[94])))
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
	m.Env.PyErr_SetString(m, ch, cf+54851)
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
	b6 = Fn12564(m, l3, l1+l2<<2, b+64, Q, b+56, l2, N, b5+103078, Q)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 103078
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 123923
	ca = m.G10
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, D+123345, b+32)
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
	au = r + 7301
	goto P
Q:
	av = 1
	goto R
S:
	aw = r + 123923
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
	aP = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[95])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[96])))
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
	cB = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[97])))
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[98])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[97])))
	if be == 0 {
		goto az
	}
	cN = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[99])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[100])))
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
	by = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[101])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[101])))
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
func Fn12691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, cD, b, al, J, aO, am, aP, an, aQ, ao, aR, ap, aS, aq, aT int32
	var ar, cE, cF, as, aU, at, aV, au, aW, av, aX, aw, aY, K, cG, cH int32
	var cI, ax, cJ, cK, aZ, ay, a0, az, cL, a1, a2, aA, q, r, cM, cN int32
	var cO, cP, a3, cQ, cR, s, a4, t, aB, cS, cT, c, a5, a6, a7, cU int32
	var cV, a8, a9, L, ba, cW, bb, aC, bc, bd, w, cX, cY, cZ, c0, aD int32
	var be, bf, bg, c1, c2, c3, N, bh, aE, bi, aF, bj, bk, x, y, bl int32
	var bm, d, bn, bo, c4, aG, g, z, bp, c5, c6, bq, br, bs, bt, bu int32
	var e, f, h, bv, bw, bx, c7, c8, by, bz, l, n, bA, bB, bC, bD int32
	var c9, bE, aH, da, db, bF, aI, bG, dc, dd, de, df, bH, bI, O, bJ int32
	var bK, bL, bM, bN, bO, bP, aJ, P, Q, bQ, bR, bS, dg, bT, bU, dh int32
	var di, dj, R, A, B, C, D, E, F, bV, bW, aK, aL, bX, S, T int32
	var U, V, W, bY, bZ, b0, b1, b2, b3, b4, b5, b6, u, i, v, G int32
	var j, b7, b8, b9, ca, cb, aM, X, Y, Z, cc, cd, o, p, ce, cf int32
	var cg, k, aa, ch, ci, ab, cj, ck, ac, cl, cm, ad, cn, co, ae, cp int32
	var cq, H, af, dk, dl, dm, ag, cr, cs, ah, ct, cu, ai, cv, cw, aj int32
	var cx, cy, ak, cz, cA, cB, I int32
	var cC, dn, do, dp int64
	_, _, _, _, _ = cI, c0, c3, dj, dm
	aN = 0
	cD = m.G0
	b = cD - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aN
	cC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cC
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = cC
	al = m.G1
	dn = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = dn
	do = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = do
	dp = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[104])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dp
	if l3 == aN {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto w
	}
	aO = l1 + l2<<2
	switch l2 {
	case 0:
		goto W
	case 1:
		goto x
	case 2:
		goto y
	case 3:
		goto z
	case 4:
		goto A
	case 5:
		goto X
	default:
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 3469
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 30434
	cG = m.G10
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, K+123345, b+48)
	a = m.M
d:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ah == 0 {
		goto j
	}
	ct = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < ct {
		goto j
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cu
	if cu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cv {
		goto k
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cw
	if cw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aj == 0 {
		goto l
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cx {
		goto l
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cy
	if cy != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
l:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ak == 0 {
		goto m
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cz {
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cA
	if cA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
m:
	cB = m.G1
	Fn12445(m, cB+3427, 990, cB+903)
	a = m.M
	I = 0
e:
	m.G0 = b + 176
	return I
c:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if ag == 0 {
		goto d
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cr {
		goto d
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cs
	if cs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 5
	af = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af + 3469
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af + 30434
	dk = m.G10
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, af+123345, b+80)
	a = m.M
	goto c
Z:
	H = r + 2
	goto a
aa:
	H = r + 3
	goto a
f:
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+148))
	s = *(*int32)(unsafe.Add(a, uint32(b)+144))
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
ab:
	t = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cR
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	c = m.Env.PyObject_VectorcallMethod(m, cT, b+112, int32(-2147483645), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	if c == 0 {
		goto C
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cU = m.G21
	if a7 == cU {
		goto ac
	}
	cV = m.G20
	if a7 != cV {
		goto ad
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 != 2 {
		w = a8
		goto D
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = *(*int32)(unsafe.Add(a, uint32(a9)))
	ba = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ba {
		bb = a9
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ba + 1
	cW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bb = cW
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bc <= 1073741823 {
		aF = aC
		bj = L
		bk = bc
		goto E
	}
	x = aC
	y = L
F:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		e = x
		f = y
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm == 0 {
		bs = c
		bt = x
		bu = y
		goto G
	}
	e = x
	f = y
g:
	h = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if h != 0 {
		goto af
	}
	bv = m.G1
	Fn12445(m, bv+3427, 992, bv+903)
	a = m.M
	aJ = 0
H:
	X = aJ
	Y = f
	Z = e
ag:
	cc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cc {
		o = X
		p = Z
		goto n
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cd
	if cd != 0 {
		o = X
		p = Z
		goto n
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	o = X
	p = Z
n:
	if p == 0 {
		k = o
		goto h
	}
	ce = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ce {
		k = o
		goto h
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cf
	if cf != 0 {
		k = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = o
h:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+144))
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
	ab = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if ab == 0 {
		goto p
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cj {
		goto p
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ck
	if ck != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
p:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ac == 0 {
		goto q
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cl {
		goto q
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cm
	if cm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if ad == 0 {
		goto r
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < cn {
		goto r
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = co
	if co != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if ae == 0 {
		I = k
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cp {
		I = k
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cq
	if cq != 0 {
		I = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	I = k
	goto e
I:
	aZ = (1 - l2) & 3
	if aZ == 0 {
		aA = l2
		goto ah
	}
	ay = b + 144 + l2<<2
	a0 = aZ
	az = l2
ai:
	cL = *(*int32)(unsafe.Add(a, uint32(ay)))
	if cL == 0 {
		H = az
		goto a
	}
	a1 = az + 1
	a2 = a0 + -1
	if a2 != 0 {
		ay = ay + 4
		a0 = a2
		az = a1
		goto ai
	}
	aA = a1
ah:
	if uint32(l2+-2) < 3 {
		goto f
	}
	q = b + 144 + aA<<2
	r = aA
aj:
	cM = *(*int32)(unsafe.Add(a, uint32(q)))
	if cM == 0 {
		H = r
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if cN != 0 {
		goto ak
	}
	H = r + 1
	goto a
W:
	ax = 0
	cJ = m.G1
	cK = Fn12564(m, l3, aO, b+112, ax, b+144, l2, J, cJ+3469, ax)
	a = m.M
	if cK < ax {
		goto c
	}
	goto I
w:
	if l2 != 5 {
		goto Y
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aV + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = at
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aW + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aX {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aX + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aY = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aY {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aY + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = aw
	goto f
x:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aT + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aq
	ar = 0
	cE = m.G1
	cF = Fn12564(m, l3, aO, b+112, ar, b+144, l2, J, cE+3469, ar)
	a = m.M
	if cF < ar {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto I
y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = ap
	goto x
z:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = ao
	goto y
A:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = an
	goto z
X:
	am = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = am
	goto A
ak:
	cO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if cO == 0 {
		goto Z
	}
	cP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if cP == 0 {
		goto aa
	}
	a3 = r + 4
	if a3 != 5 {
		q = q + 16
		r = a3
		goto aj
	}
	goto f
C:
	cg = m.G1
	Fn12445(m, cg+3427, 991, cg+903)
	a = m.M
	k = 0
	goto h
b:
	if i == 0 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b7 {
		goto s
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b8
	if b8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if j == 0 {
		goto t
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b9 {
		goto t
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ca
	if ca != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	cb = m.G1
	Fn12445(m, cb+3427, G, cb+903)
	a = m.M
	aM = 0
	if u == aM {
		o = aM
		p = v
		goto n
	}
	X = aM
	Y = u
	Z = v
	goto ag
J:
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
	u = b2
	i = b3
	v = b4
	G = b5
	j = b6
	goto b
K:
	bY = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bY {
		u = T
		i = U
		v = V
		G = W
		j = 0
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bZ
	b0 = 0
	if bZ != 0 {
		u = T
		i = U
		v = V
		G = W
		j = b0
		goto b
	}
	b1 = S
	b2 = T
	b3 = U
	b4 = V
	b5 = W
	b6 = b0
	goto J
u:
	bX = 0
	S = c
	T = aK
	U = bX
	V = bX
	W = aL
	goto K
v:
	bV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bV {
		u = B
		i = C
		v = D
		G = E
		j = F
		goto b
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bW
	if bW != 0 {
		u = B
		i = C
		v = D
		G = E
		j = F
		goto b
	}
	b1 = A
	b2 = B
	b3 = C
	b4 = D
	b5 = E
	b6 = F
	goto J
L:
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
	dg = Fn12603(m)
	a = m.M
	if dg != 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	bT = m.G1
	if g != 0 {
		goto aw
	}
	bU = 30434
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bT + bU
	dh = m.G25
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	dj = m.Env.PyErr_Format(m, di, bT+59554, b+32)
	a = m.M
av:
	if g == 0 {
		goto C
	}
	R = 0
	A = g
	B = R
	C = R
	D = R
	E = 991
	F = R
	goto v
G:
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
	e = bt
	f = bu
	goto g
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto N
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	c4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(c4)+112))
	g = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if g != 0 {
		goto az
	}
	bQ = 0
	goto L
O:
	aK = 0
	aL = 991
	goto u
ad:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d != 0 {
		goto ay
	}
	goto O
E:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bk + 1
	x = aF
	y = bj
	goto F
aA:
	N = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bh = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bh + 1
aB:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bi = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bi {
		x = aE
		y = N
		goto F
	}
	aF = aE
	bj = N
	bk = bi
	goto E
D:
	if w < 3 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cX = m.G1
	cY = m.G25
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	c0 = m.Env.PyErr_Format(m, cZ, cX+123429, b)
	a = m.M
	goto O
ac:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bd == 2 {
		goto aA
	}
	w = bd
	goto D
aC:
	aD = 0
	be = 991
	if w < aD {
		aK = aD
		aL = be
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	bf = m.G1
	if w == 1 {
		goto aD
	}
	bg = 30434
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bf + bg
	c1 = m.G25
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, bf+59554, b+16)
	a = m.M
	aK = aD
	aL = be
	goto u
aD:
	bg = 123923
	goto aE
az:
	z = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if z == 0 {
		bQ = 1
		goto L
	}
	bp = 0
	c5 = m.T0[aG].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	c6 = Fn12606(m, c5)
	a = m.M
	if !(bp <= c6) {
		A = g
		B = 0
		C = z
		D = bp
		E = 991
		F = d
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		e = z
		f = g
		goto g
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		e = z
		f = g
		goto g
	}
	bs = d
	bt = z
	bu = g
	goto G
i:
	A = n
	B = f
	C = P
	D = e
	E = Q
	F = 0
	goto v
af:
	bw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bw {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bw + 1
aF:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bx {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bx + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = e
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	c8 = m.G21
	if c7 != c8 {
		goto aH
	}
	by = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < by {
		l = t
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = by + 1
	l = t
P:
	n = m.Env.PyNumber_Add(m, h, l)
	a = m.M
	if n == 0 {
		bF = l
		goto Q
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bA {
		goto R
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bB
	if bB != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
R:
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto S
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	c9 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bE = *(*int32)(unsafe.Add(a, uint32(c9)+64))
	if bE == 0 {
		goto aI
	}
	aH = 992
	da = m.G1
	db = m.Env.Py_EnterRecursiveCall(m, da+19374)
	a = m.M
	if db == 0 {
		goto aJ
	}
	P = 0
	Q = aH
	goto i
T:
	bJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bJ {
		goto U
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bK
	if bK != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bL {
		goto V
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	if bM != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
V:
	bN = m.G5
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < bO {
		aJ = bN
		goto H
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = bO + 1
	aJ = bP
	goto H
aI:
	bH = 0
	bI = m.Env.PyObject_Call(m, aB, n, bH)
	a = m.M
	if bI != 0 {
		O = bI
		goto T
	}
	P = bH
	Q = 992
	goto i
aJ:
	aI = 0
	bG = m.T0[bE].(func(*base.Module, int32, int32, int32) int32)(m, aB, n, aI)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bG != 0 {
		O = bG
		goto T
	}
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc != 0 {
		P = aI
		Q = aH
		goto i
	}
	dd = m.G1
	de = m.G12
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	m.Env.PyErr_SetString(m, df, dd+55649)
	a = m.M
	P = aI
	Q = aH
	goto i
Q:
	S = h
	T = f
	U = bF
	V = e
	W = 992
	goto K
aH:
	bz = m.Env.PySequence_Tuple(m, t)
	a = m.M
	if bz != 0 {
		l = bz
		goto P
	}
	bF = 0
	goto Q
aw:
	bU = 123923
	goto ax
}
func Fn12790(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ck = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ck
	dm = *(*int64)(unsafe.Add(a, uint32(ar)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 82765
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 123923
	cx = m.G10
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, I+123345, b)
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
	Fn12714(m, aD+82758, 272, aD+3029)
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
	Fn12714(m, ca+82758, e, ca+3029)
	a = m.M
	ao = 0
	ap = f
	goto s
t:
	if aF != 0 {
		goto P
	}
	aG = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[110])))
	ac = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[111])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[112])))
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
	H = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[108])))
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
	cm = Fn12760(m, l3, l1+l2<<2, b+64, b+56, l2, Y, cl+82765)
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
	E = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 82765
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 123923
	cp = m.G10
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, F+123345, b+32)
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
	i = Fn12713(m, C, bN, bO)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[113])))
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[108])))
	aK = Fn12791(m, c, cG)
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
	aJ = Fn12720(m, ac)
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	aM = 281
	cJ = m.G25
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	z = Fn12713(m, cK, b+68, -2147483647)
	a = m.M
	if z == aL {
		e = aM
		f = c
		goto a
	}
	Fn12763(m, z, 0)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[109])))
	aQ = Fn12791(m, c, cM)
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
	ad = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[109])))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		aS = ad
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[109])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[110])))
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[111])))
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
	aZ = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[112])))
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
	a3 = *(*int32)(unsafe.Add(a, uint32(c1)+uint32(_consts[109])))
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
	db = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = db
	p = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[116])))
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
	aY = Fn12720(m, ae)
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
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[113])))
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
func Fn13404(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, b1, b, b2, V, W, an, b3, ao, b4, l, I, b5, b6, b7, J int32
	var ap, h, X, b8, aq, b9, ar, ca, K, cb, cc, cd, as, at, ce, d int32
	var cf, au, av, n, cg, aw, ax, ay, c, ch, az, aA, o, aB, aC, aD int32
	var L, ci, p, aE, cj, N, Y, aF, aG, aH, aI, A, u, aJ, aK, aL int32
	var B, aM, aN, aO, aP, aQ, aR, aS, aT, aU, C, ck, Z, q, cl, aV int32
	var aa, aW, ab, aX, cm, O, r, s, cn, aY, co, aZ, cp, cq, e, a0 int32
	var a1, cr, ac, cs, D, a2, a3, ct, cu, cv, ad, a4, v, a5, a6, a7 int32
	var cw, a8, cx, ae, cy, E, a9, ba, cz, cA, cB, af, cC, cD, ag, bb int32
	var bc, cE, cF, w, bd, be, bf, cG, bg, cH, ah, cI, F, bh, bi, cJ int32
	var cK, cL, ai, bj, x, bk, bl, bm, cM, cN, bn, i, bo, cO, bp, aj int32
	var ak, y, G, f, bq, br, bs, bt, cP, cQ, cR, cS, cT, al, bu, bv int32
	var cU, P, Q, bw, bx, by, t, bz, bA, bB, bC, R, bD, bE, bF, bG int32
	var bH, bI, bJ, cV, bK, cW, bL, cX, cY, cZ, bM, c0, c1, c2, c3, z int32
	var bN, bO, bP, bQ, j, S, bR, bS, k, T, bT, bU, bV, bW, bX, g int32
	var U, bY, bZ, b0, H int32
	var c4 int64
	_, _ = b7, cd
	am = 0
	b1 = m.G0
	b = b1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	b2 = m.G1
	c4 = *(*int64)(unsafe.Add(a, uint32(b2)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c4
	if l3 == am {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 77793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 123923
	cb = m.G10
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, K+123345, b)
	a = m.M
b:
	b0 = m.G1
	Fn13203(m, b0+77761, 388, b0+2568)
	a = m.M
	H = 0
d:
	m.G0 = b + 80
	return H
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	if d != 0 {
		goto P
	}
	k = 0
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bT {
		goto g
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bU
	if bU != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
g:
	if k == 0 {
		goto h
	}
	bV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bV {
		goto h
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bW
	if bW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	bX = m.G1
	Fn13203(m, bX+77761, 390, bX+2568)
	a = m.M
	g = 0
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		H = g
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bY {
		H = g
		goto d
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bZ
	if bZ != 0 {
		H = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	H = g
	goto d
Q:
	ce = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	d = ce
	goto u
R:
	if l == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto b
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	b8 = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[118])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if ar == X {
		goto Q
	}
	ca = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	d = ca
	goto u
s:
	if l2 != 1 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	h = J
	goto i
t:
	b3 = m.G1
	ao = 0
	b4 = Fn13324(m, l3, l1+l2<<2, b+56, b+52, l2, V, b3+77793, ao)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b4 < ao {
		goto R
	}
	if l2 != 0 {
		h = l
		goto i
	}
	if l != 0 {
		h = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 77793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 123923
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, I+123345, b+32)
	a = m.M
	goto b
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto t
P:
	cf = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[119])))
	n = m.Env.X_PyType_Lookup(m, au, av)
	a = m.M
	if n == 0 {
		goto U
	}
	cg = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(cg)+136))
	if aw != 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		c = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ax + 1
	c = n
v:
	ch = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[120])))
	o = m.Env.X_PyType_Lookup(m, az, aA)
	a = m.M
	if o == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+136))
	if aC != 0 {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	p = o
	aE = aB
Z:
	cj = m.G43
	if aE == cj {
		goto aa
	}
	A = p
	u = 0
	aJ = b + 60
	aK = -2147483648
ab:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	B = Fn13193(m, A, aJ, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	if u == aL {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aQ
	if B == aQ {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(C)+92))
	Z = ck
ac:
	q = *(*int32)(unsafe.Add(a, uint32(Z)))
	if q == 0 {
		goto ad
	}
	cl = m.G5
	if q != cl {
		goto ae
	}
ad:
	aV = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aV != 0 {
		Z = aV
		goto ac
	}
	aa = 0
	O = aa
	r = aa
	s = aa
af:
	cn = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[121])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aZ == 0 {
		goto ag
	}
	cp = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, h, aY)
	a = m.M
	e = cp
ah:
	a0 = 0
	if e == a0 {
		i = a0
		goto a
	}
	a1 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[122])))
	ac = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[123])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if D == 0 {
		goto ai
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	v = D
ak:
	a5 = Fn13350(m, e, v)
	a = m.M
	if 0 <= a5 {
		goto al
	}
	i = v
a:
	Fn13174(m, e)
	a = m.M
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bo
	Fn13174(m, i)
	a = m.M
	cO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Fn13174(m, cO)
	a = m.M
	bp = m.G1
	Fn13203(m, bp+77761, 391, bp+2568)
	a = m.M
	Fn13334(m, C, b+76, b+72, b+68)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	G = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if G == bo {
		Q = y
		goto l
	}
	f = Fn13200(m, c, G)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if f == 0 {
		Q = y
		goto l
	}
	cP = m.G31
	if f == cP {
		goto B
	}
	cQ = m.G30
	if f == cQ {
		goto B
	}
	cR = m.G5
	if f != cR {
		goto am
	}
B:
	cS = m.G31
	al = base.B2i32(f == cS)
an:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	if al < 0 {
		Q = y
		goto l
	}
	if al != 0 {
		goto ao
	}
	cU = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn13227(m, cU, aj, ak, y)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	Q = P
l:
	Fn13335(m, C, r, O, s)
	a = m.M
	j = Q
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		k = j
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bR {
		k = j
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bS
	if bS != 0 {
		k = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	k = j
	goto e
m:
	j = 0
	goto f
n:
	bz = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bz {
		goto D
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bA
	if bA != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	bB = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bB + 1
ap:
	bC = *(*int32)(unsafe.Add(a, uint32(C)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bC)))
	*(*int32)(unsafe.Add(a, uint32(bC))) = O
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	if R == bD {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	bG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bG {
		goto p
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bH
	if bH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto q
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	cV = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[124])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(cW)+64))
	if bL != 0 {
		goto aq
	}
	cX = m.Env.PyObject_Call(m, c, bK, int32(0))
	a = m.M
	z = cX
E:
	bN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bN {
		goto F
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bO
	if bO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	if z == 0 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bP {
		g = t
		goto c
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bQ
	if bQ != 0 {
		g = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = t
	goto c
G:
	bk = Fn13350(m, e, x)
	a = m.M
	if bk < 0 {
		i = x
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto H
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cM = m.G30
	cN = m.G31
	if bk != 0 {
		goto ar
	}
	bn = cM
as:
	t = bn
	goto n
r:
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bj
	i = bj
	goto a
I:
	bd = Fn13350(m, e, w)
	a = m.M
	if bd < 0 {
		i = w
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cG = m.G31
	if bd != 0 {
		t = cG
		goto n
	}
	bg = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[122])))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[125])))
	cI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cH, ah, cI)
	a = m.M
	if F == 0 {
		goto at
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bh + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	x = F
	goto G
U:
	cE = m.G4
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	m.Env.PyErr_SetObject(m, cF, av)
	a = m.M
	goto m
V:
	ay = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, n, d, au)
	a = m.M
	if ay == 0 {
		goto m
	}
	c = ay
	goto v
k:
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		j = ag
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		j = ag
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = ag
	goto f
W:
	cC = m.G4
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	m.Env.PyErr_SetObject(m, cD, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto k
X:
	L = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, o, d, az)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	if L == 0 {
		goto k
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)+4))
	p = L
	aE = ci
	goto Z
aa:
	N = *(*int32)(unsafe.Add(a, uint32(p)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(p)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
av:
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aG {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aG + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto K
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aI
	if aI != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	A = N
	u = Y
	aJ = b + 56
	aK = 1
	goto ab
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aX {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aX + 1
ay:
	cm = m.Env.PyException_GetTraceback(m, q)
	a = m.M
	O = q
	r = ab
	s = cm
	goto af
ag:
	cq = m.Env.PyObject_GetAttr(m, h, aY)
	a = m.M
	e = cq
	goto ah
ai:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto az
	}
	ct = m.G11
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a3, cu)
	a = m.M
	if cv == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	ad = Fn13206(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	a4 = 0
	if ad == a4 {
		i = a4
		goto a
	}
	v = ad
	goto ak
al:
	a6 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a6 {
		goto L
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a7
	if a7 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cw = m.G31
	if a5 != 0 {
		t = cw
		goto n
	}
	a8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[122])))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[126])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cx, ae, cy)
	a = m.M
	if E == 0 {
		goto aA
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a9 + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	w = E
	goto I
aA:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto aC
	}
	cz = m.G11
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, ba, cA)
	a = m.M
	if cB == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	af = Fn13206(m, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	if af != 0 {
		w = af
		goto I
	}
	i = 0
	goto a
at:
	bi = m.Env.PyErr_Occurred(m)
	a = m.M
	if bi == 0 {
		goto aD
	}
	cJ = m.G11
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_GivenExceptionMatches(m, bi, cK)
	a = m.M
	if cL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aD:
	ai = Fn13206(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if ai != 0 {
		x = ai
		goto G
	}
	i = 0
	goto a
ar:
	bn = cN
	goto as
ao:
	Fn13174(m, aj)
	a = m.M
	Fn13174(m, ak)
	a = m.M
	Fn13174(m, y)
	a = m.M
	Fn13335(m, C, r, O, s)
	a = m.M
	bw = m.G5
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < bx {
		g = bw
		goto c
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = bx + 1
	g = by
	goto c
am:
	cT = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	al = cT
	goto an
aq:
	cY = m.G1
	cZ = m.Env.Py_EnterRecursiveCall(m, cY+19374)
	a = m.M
	if cZ != 0 {
		goto M
	}
	bM = m.T0[bL].(func(*base.Module, int32, int32, int32) int32)(m, c, bK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bM != 0 {
		z = bM
		goto E
	}
	c0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if c0 != 0 {
		goto M
	}
	c1 = m.G1
	c2 = m.G12
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetString(m, c3, c1+55649)
	a = m.M
M:
	z = 0
	goto E
}
func Fn13499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	c0 = *(*int64)(unsafe.Add(a, uint32(b9)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 105198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 123923
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, H+123345, b)
	a = m.M
a:
	b7 = m.G1
	Fn13446(m, b7+105158, 51, b7+2870)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
w:
	cl = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[128])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[129])))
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
	ct = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[130])))
	ab = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[131])))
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
	aP = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[132])))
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
	m.Env.PyErr_SetString(m, cE, cC+54851)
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
	Fn13446(m, b2+105158, A, b2+2870)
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
	cb = Fn13492(m, l3, l1+l2<<2, b+56, W, b+52, l2, U, ca+105198, W)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 105198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 123923
	cc = m.G10
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, F+123345, b+32)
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
	Fn13425(m, h)
	a = m.M
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	cQ = m.G11
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = Fn13500(m, B, cR)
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
	aO = Fn13448(m, ab)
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[133])))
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
	I = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[134])))
	ad = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[135])))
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
	n = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[136])))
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[133])))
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
	Fn13446(m, bm+105158, 53, bm+2870)
	a = m.M
	Fn13501(m, B, b+76, b+72, b+68)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if v == 0 {
		cT = m.G1
		cU = m.G6
		cV = *(*int32)(unsafe.Add(a, uint32(cU)))
		m.Env.PyErr_SetString(m, cV, cT+54851)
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
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = Fn13443(m, cX, b+60, -2147483646, aj)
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
func Fn13613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bX = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bX
	c5 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c5
	c6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[139])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 48989
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 30434
	b5 = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto P
	}
	aG = z + 6331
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
	b8 = m.Env.PyErr_Format(m, b7, z+123345, b)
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
	Fn13562(m, bU+48940, 41, bU+2144)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z + 48989
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Z + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z + 30434
	c2 = m.G10
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	c4 = m.Env.PyErr_Format(m, c3, Z+123345, b+32)
	a = m.M
	goto g
a:
	b9 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[141])))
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
	Fn13562(m, aK+48940, 43, aK+2144)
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
	bZ = Fn13605(m, l3, l1+l2<<2, b+64, b+96, l2, af, bY+48989)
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
	J = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[140])))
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
	L = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[140])))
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
	aG = z + 7301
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
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[145])))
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
	Fn13562(m, bz+48940, T, bz+2144)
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
	ci = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[143])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[143])))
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
	d = Fn13558(m, l, b+64|4, -2147483648)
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
	cD = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cE
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = g
	cF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	h = Fn13614(m, b+116, 3, cF+11, bc<<25>>31+int32(uint32(bc)>>2)&7)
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
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[148])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[149])))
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[150])))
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
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[141])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[151])))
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
	x = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[152])))
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bp + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[153])))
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
func Fn13737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aB, cD, b, cE, ad, ae, aC, cF, cG, o, Q, cH, cI, cJ, R, aD int32
	var k, j, cK, af, p, cL, aE, ag, S, cM, cN, cO, aF, aG, aH, ah int32
	var aI, cP, q, e, f, aJ, cQ, ai, cR, B, aK, aL, cS, cT, cU, aM int32
	var h, cV, aN, cW, aO, cX, cY, g, T, aP, cZ, aQ, c0, aR, c1, c2 int32
	var w, c3, c4, aj, ak, aS, aT, aU, aV, C, x, aW, aX, U, aY, aZ int32
	var a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf int32
	var l, bg, D, bh, E, bi, i, c, bj, c5, al, c6, F, bk, bl, c7 int32
	var c8, c9, bm, d, da, db, dc, dd, bn, de, bo, am, bp, bq, an, br int32
	var df, bs, ao, bt, dg, G, bu, ap, aq, bv, dh, bw, ar, y, di, dj int32
	var dk, V, as, bx, at, by, dl, bz, au, bA, dm, bB, H, av, dn, W int32
	var bC, bD, do, dp, X, bE, bF, bG, bH, bI, bJ, aw, Y, bK, bL, bM int32
	var bN, Z, bO, bP, bQ, bR, bS, bT, z, dq, ax, r, dr, bU, ay, bV int32
	var az, bW, ds, s, t, u, bX, dt, aA, du, I, bY, bZ, dv, dw, dx int32
	var b0, n, dy, b1, dz, b2, dA, dB, v, dC, b3, b4, b5, b6, b7, b8 int32
	var b9, ca, cb, cc, cd, ce, cf, dD, dE, dF, aa, cg, ch, ci, cj, ck int32
	var cl, J, K, L, N, cm, ab, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, O, cz, A, ac, cA, cB, cC, P int32
	var dG int64
	_, _, _ = cJ, cO, dp
	aB = 0
	cD = m.G0
	b = cD - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aB
	cE = m.G1
	dG = *(*int64)(unsafe.Add(a, uint32(cE)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dG
	if l3 == aB {
		goto E
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto E
	}
	switch l2 {
	case 0:
		goto F
	case 1:
		goto ad
	default:
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 123923
	cM = m.G10
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_Format(m, cN, S+123345, b)
	a = m.M
b:
	cC = m.G1
	Fn13657(m, cC+112242, 115, cC+1762)
	a = m.M
	P = 0
h:
	m.G0 = b + 64
	return P
G:
	aJ = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[155])))
	ai = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[156])))
	cR = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, ai, cR)
	a = m.M
	if B == 0 {
		goto af
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		h = B
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aK + 1
	h = B
H:
	cV = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[157])))
	cW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aO == 0 {
		goto ag
	}
	cX = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	g = cX
ah:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if g == 0 {
		goto ai
	}
	if 1073741823 < T {
		goto I
	}
	aP = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
I:
	cZ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[158])))
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if aR == 0 {
		goto aj
	}
	c1 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, k, aQ)
	a = m.M
	w = c1
ak:
	if w == 0 {
		goto al
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = m.G43
	if c3 == c4 {
		goto am
	}
	C = g
	x = 0
	aW = b + 60
	aX = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	U = Fn13652(m, C, aW, aX)
	a = m.M
	if x == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a0 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a0 {
		goto J
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a1
	if a1 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
J:
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
K:
	if U == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a4 {
		goto L
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a5
	if a5 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
L:
	if e == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	if q == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	if f == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb == 0 {
		goto M
	}
c:
	z = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	dq = *(*int32)(unsafe.Add(a, uint32(z)+92))
	ax = dq
ao:
	r = *(*int32)(unsafe.Add(a, uint32(ax)))
	if r == 0 {
		goto ap
	}
	dr = m.G5
	if r != dr {
		goto aq
	}
ap:
	bU = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if bU != 0 {
		ax = bU
		goto ao
	}
	ay = 0
	s = ay
	t = ay
	u = ay
ar:
	bX = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[155])))
	aA = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[159])))
	du = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dt, aA, du)
	a = m.M
	if I == 0 {
		goto as
	}
	bY = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bY {
		n = I
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bY + 1
	n = I
N:
	dy = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[158])))
	dz = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(dz)+72))
	if b2 == 0 {
		goto at
	}
	dA = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, k, b1)
	a = m.M
	v = dA
au:
	if v == 0 {
		cd = n
		goto O
	}
	dC = m.Env.PyObject_DelItem(m, n, v)
	a = m.M
	if dC < 0 {
		ce = v
		cf = n
		goto P
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < b3 {
		goto Q
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = b4
	if b4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
Q:
	b5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b5 {
		goto R
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b6
	if b6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
R:
	if t == 0 {
		goto n
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b7 {
		goto n
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b8
	if b8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b9 {
		goto o
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ca
	if ca != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	cj = m.G5
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < ck {
		A = cj
		goto S
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ck + 1
	A = cl
S:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ac == 0 {
		P = A
		goto h
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cA {
		P = A
		goto h
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cB
	if cB != 0 {
		P = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	P = A
	goto h
av:
	aH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aH + 1
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aI {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aI + 1
ax:
	cP = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	q = p
	e = ah
	f = cP
	goto G
ay:
	if o == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
p:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cK = *(*int32)(unsafe.Add(a, uint32(j)+92))
	af = cK
az:
	p = *(*int32)(unsafe.Add(a, uint32(af)))
	if p == 0 {
		goto aA
	}
	cL = m.G5
	if p != cL {
		goto av
	}
aA:
	aE = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aE != 0 {
		af = aE
		goto az
	}
	ag = 0
	q = ag
	e = ag
	f = ag
	goto G
E:
	if l2 != 1 {
		goto ae
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	k = R
	goto p
F:
	cF = m.G1
	cG = Fn13703(m, l3, l1+l2<<2, b+56, b+52, l2, ad, cF+112280)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cG < 0 {
		goto ay
	}
	if l2 != 0 {
		k = o
		goto p
	}
	if o != 0 {
		k = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 112280
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 123923
	cH = m.G10
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, Q+123345, b+32)
	a = m.M
	goto b
ad:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aC {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aC + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	goto F
d:
	cz = m.G1
	Fn13657(m, cz+112242, O, cz+1762)
	a = m.M
	A = 0
	goto S
T:
	cm = *(*int32)(unsafe.Add(a, uint32(j)+92))
	ab = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = q
	if ab == 0 {
		goto q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < cn {
		goto q
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = co
	if co != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cp {
		goto r
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cq
	if cq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if f == 0 {
		goto s
	}
	cr = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cr {
		goto s
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cs
	if cs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if L == 0 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ct {
		goto t
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cu
	if cu != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	if K == 0 {
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < cv {
		goto u
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = cw
	if cw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if J == 0 {
		O = N
		goto d
	}
	cx = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cx {
		O = N
		goto d
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cy
	if cy != 0 {
		O = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	O = N
	goto d
M:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto c
a:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	if l != 0 {
		goto aD
	}
	bg = 0
	i = bg
	c = bg
v:
	bj = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[155])))
	al = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[160])))
	c6 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, c5, al, c6)
	a = m.M
	if F == 0 {
		goto aE
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		d = F
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = bk + 1
	d = F
U:
	if c == d {
		W = 1
		goto j
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+4))
	db = *(*int32)(unsafe.Add(a, uint32(da)+84))
	if -1 < db {
		goto w
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if dc&64 == 0 {
		goto w
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dd)+84))
	if -1 < bn {
		goto V
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if de&64 == 0 {
		goto V
	}
	bo = 1
	if c == d {
		G = bo
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if am == 0 {
		goto aF
	}
	bp = 0
	bq = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if bq < 1 {
		G = bp
		goto e
	}
	an = am + 16
	br = bq
aG:
	df = *(*int32)(unsafe.Add(a, uint32(an)))
	if df == d {
		goto aH
	}
	bs = br + -1
	if bs == 0 {
		G = bp
		goto e
	}
	an = an + 4
	br = bs
	goto aG
af:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aI
	}
	cS = m.G11
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aL, cT)
	a = m.M
	if cU == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aI:
	aM = Fn13659(m, ai)
	a = m.M
	if aM == 0 {
		goto a
	}
	h = aM
	goto H
ag:
	cY = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	g = cY
	goto ah
W:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto a
al:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto a
	}
	bf = g
	goto W
ai:
	if 1073741823 < T {
		goto a
	}
	bc = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc == 0 {
		bf = h
		goto W
	}
	goto a
aj:
	c2 = m.Env.PyObject_GetAttr(m, k, aQ)
	a = m.M
	w = c2
	goto ak
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
aJ:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aK:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto X
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
X:
	C = aj
	x = ak
	aW = b + 56
	aX = 2
	goto an
aD:
	D = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = bh + 1
aL:
	E = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if E == 0 {
		i = 0
		c = D
		goto v
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		i = E
		c = D
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bi + 1
	i = E
	c = D
	goto v
aE:
	bl = m.Env.PyErr_Occurred(m)
	a = m.M
	if bl == 0 {
		goto aM
	}
	c7 = m.G11
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_GivenExceptionMatches(m, bl, c8)
	a = m.M
	if c9 == 0 {
		goto aN
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aM:
	bm = Fn13659(m, al)
	a = m.M
	if bm != 0 {
		d = bm
		goto U
	}
aN:
	J = l
	K = i
	L = c
	N = 118
	goto T
j:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto Y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bD
	if bD != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
Y:
	if l == 0 {
		goto Z
	}
	do = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if do == i {
		goto Z
	}
	dp = m.Env.PyException_SetTraceback(m, l, i)
	a = m.M
Z:
	X = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = l
	if X == 0 {
		goto x
	}
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		goto x
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bF
	if bF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	if c == 0 {
		goto y
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto y
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i == 0 {
		goto z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bI {
		goto z
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	if bJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if W != 0 {
		goto aO
	}
	aw = 0
	J = aw
	K = aw
	L = aw
	N = 117
	goto T
w:
	dn = m.Env.PyErr_GivenExceptionMatches(m, c, d)
	a = m.M
	W = dn
	goto j
V:
	if bn&67108864 == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= ap {
		goto aP
	}
	av = 0
aa:
	W = av
	goto j
ab:
	W = bu
	goto j
e:
	bu = G
	goto ab
aF:
	ao = c
aQ:
	if ao == 0 {
		goto aR
	}
	bt = *(*int32)(unsafe.Add(a, uint32(ao)+128))
	if bt != d {
		ao = bt
		goto aQ
	}
	G = bo
	goto e
aH:
	bu = 1
	goto ab
aR:
	dg = m.G14
	G = base.B2i32(d == dg)
	goto e
aP:
	aq = d + 16
	bv = ap
aS:
	dh = *(*int32)(unsafe.Add(a, uint32(aq)))
	if c == dh {
		goto aT
	}
	bw = bv + -1
	if bw != 0 {
		aq = aq + 4
		bv = bw
		goto aS
	}
	ar = 0
aU:
	y = *(*int32)(unsafe.Add(a, uint32(d+16+ar<<2)))
	di = *(*int32)(unsafe.Add(a, uint32(y)+4))
	dj = *(*int32)(unsafe.Add(a, uint32(di)+84))
	if -1 < dj {
		goto f
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if dk&64 == 0 {
		goto f
	}
	V = 1
	if c == y {
		H = V
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if as == 0 {
		goto aV
	}
	bx = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if bx < 1 {
		goto f
	}
	at = as + 16
	by = bx
aW:
	dl = *(*int32)(unsafe.Add(a, uint32(at)))
	if dl == y {
		H = V
		goto g
	}
	bz = by + -1
	if bz == 0 {
		goto f
	}
	at = at + 4
	by = bz
	goto aW
aT:
	av = 1
	goto aa
g:
	av = H
	goto aa
aX:
	H = 0
	goto g
f:
	bB = ar + 1
	if bB != ap {
		ar = bB
		goto aU
	}
	goto aX
aV:
	au = c
aY:
	if au == 0 {
		goto aZ
	}
	bA = *(*int32)(unsafe.Add(a, uint32(au)+128))
	if bA != y {
		au = bA
		goto aY
	}
	H = V
	goto g
aZ:
	dm = m.G14
	if y == dm {
		H = V
		goto g
	}
	goto f
aO:
	Y = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = bK
	if Y == bK {
		goto A
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto A
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
A:
	bN = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Z = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = q
	if Z == 0 {
		goto B
	}
	bO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bO {
		goto B
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bP
	if bP != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
B:
	if e == 0 {
		goto C
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bQ {
		goto C
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bR
	if bR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	if f == 0 {
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bS {
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bT
	if bT != 0 {
		goto c
	}
	goto M
aq:
	bV = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bV {
		goto a0
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = bV + 1
a0:
	az = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bW {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = bW + 1
a1:
	ds = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	s = r
	t = az
	u = ds
	goto ar
a2:
	Fn13734(m, z, t, s, u)
	a = m.M
	O = 121
	goto d
P:
	Fn13634(m, cf)
	a = m.M
	Fn13634(m, ce)
	a = m.M
	dD = m.G54
	dE = *(*int32)(unsafe.Add(a, uint32(dD)))
	dF = Fn13732(m, z, dE)
	a = m.M
	if dF == 0 {
		goto a2
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)+88))
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(z)+88)) = cg
	if aa == cg {
		goto D
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ch {
		goto D
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = ci
	if ci != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
D:
	Fn13734(m, z, t, s, u)
	a = m.M
	goto i
O:
	ce = 0
	cf = cd
	goto P
ac:
	cd = 0
	goto O
as:
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto a3
	}
	dv = m.G11
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_GivenExceptionMatches(m, bZ, dw)
	a = m.M
	if dx == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a3:
	b0 = Fn13659(m, aA)
	a = m.M
	if b0 == 0 {
		goto ac
	}
	n = b0
	goto N
at:
	dB = m.Env.PyObject_GetAttr(m, k, b1)
	a = m.M
	v = dB
	goto au
}
func Fn14292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var as, cq, b, aS, aT, at, au, aU, av, aV, aw, aW, ax, cr, cs, aX int32
	var P, aY, Q, ct, ay, cu, R, aZ, az, S, a0, T, a1, U, a2, F int32
	var cv, a3, a4, cw, cx, cy, V, cz, cA, d, c, W, x, p, a5, cB int32
	var a6, cC, cD, cE, a7, cF, cG, a8, cH, a9, ba, bb, bc, q, bd, be int32
	var cI, cJ, aA, aB, bf, bg, cK, X, Y, G, aC, aD, bh, bi, g, bj int32
	var bk, bl, Z, e, f, cL, aE, bm, bn, aF, bo, bp, bq, cM, cN, y int32
	var H, br, bs, aG, aH, bt, bu, h, aa, r, ab, bv, z, bw, bx, by int32
	var bz, bA, cO, cP, A, I, bB, bC, aI, aJ, bD, bE, ac, i, s, ad int32
	var bF, B, bG, bH, bI, bJ, cQ, bK, bL, bM, bN, bO, bP, t, aK, cR int32
	var cS, C, bQ, bR, bS, cT, cU, cV, cW, aL, cX, cY, cZ, ae, aM, bT int32
	var bU, c0, c1, c2, bV, c3, aN, c4, c5, c6, aO, aP, aQ, bW, af, ag int32
	var ah, ai, bX, bY, j, k, l, n, aj, bZ, b0, D, E, J, o, ak int32
	var b1, b2, b3, b4, b5, aR, K, L, N, b6, b7, u, v, w, b8, b9 int32
	var ca, cb, al, cc, cd, am, ce, cf, an, cg, ch, ci, ao, c7, c8, c9 int32
	var ap, cj, ck, aq, cl, cm, ar, cn, co, cp, O int32
	var da, db int64
	_, _, _, _ = cv, cy, cE, c9
	as = 0
	cq = m.G0
	b = cq - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	aS = m.G1
	da = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = da
	db = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[162])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = db
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == as {
		goto x
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at < 0 {
		goto g
	}
	if at == 0 {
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
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 18298
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 30434
	cv = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto V
	}
	a3 = F + 6331
W:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a3
	if l2 < 2 {
		goto X
	}
	a4 = 3
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a4
	cw = m.G10
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, F+123345, b)
	a = m.M
a:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aq == 0 {
		goto h
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < cl {
		goto h
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(aq))) = cm
	if cm != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aq)
	a = m.M
h:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar == 0 {
		goto i
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cn {
		goto i
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = co
	if co != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
i:
	cp = m.G1
	Fn14214(m, cp+18293, 205, cp+760)
	a = m.M
	O = 0
b:
	m.G0 = b + 144
	return O
g:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap == 0 {
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		goto a
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	ao = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ao + 18298
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao + 7301
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ao + 30434
	c7 = m.G10
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)))
	c9 = m.Env.PyErr_Format(m, c8, ao+123345, b+48)
	a = m.M
	goto g
C:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	p = m.Env.PyDict_New(m)
	a = m.M
	if p != 0 {
		goto Z
	}
	aO = 0
	aP = x
	aQ = 206
D:
	j = aO
	k = aP
	l = aQ
	n = 0
c:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if aj == 0 {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bZ {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b0
	if b0 != 0 {
		D = j
		E = k
		J = l
		o = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	D = j
	E = k
	J = l
	o = n
d:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak == 0 {
		goto j
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b1 {
		goto j
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b2
	if b2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b3 {
		goto k
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b4
	if b4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	b5 = m.G1
	Fn14214(m, b5+18293, J, b5+760)
	a = m.M
	aR = 0
	if p == aR {
		u = D
		v = E
		w = aR
		goto l
	}
	K = D
	L = E
	N = aR
E:
	b6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b6 {
		u = K
		v = L
		w = N
		goto l
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b7
	if b7 != 0 {
		u = K
		v = L
		w = N
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	u = K
	v = L
	w = N
l:
	if v == 0 {
		goto m
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto n
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al == 0 {
		goto o
	}
	cc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < cc {
		goto o
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = cd
	if cd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
o:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am == 0 {
		goto p
	}
	ce = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < ce {
		goto p
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cf
	if cf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if an == 0 {
		O = w
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cg {
		O = w
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = ch
	if ch != 0 {
		O = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	O = w
	goto b
e:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+104))
	d = cA
	c = V
	W = cz
	goto C
x:
	switch l2 + -2 {
	case 0:
		az = as
		goto F
	case 1:
		goto aa
	default:
		goto U
	}
y:
	ax = 0
	cr = m.G1
	cs = Fn14262(m, l3, l1+l2<<2, b+80, ax, b+104, l2, at, cr+18298, ax)
	a = m.M
	if cs < ax {
		goto g
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aX != 0 {
		Q = aX
		goto ab
	}
	P = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aY {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aY + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	Q = P
ab:
	if 1 < uint32(l2) {
		V = Q
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(b+104+l2<<2)))
	if ct == 0 {
		ci = l2
		goto B
	}
	ay = l2 + 1
	if ay == 2 {
		V = Q
		goto e
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b+104+ay<<2)))
	if cu == 0 {
		ci = ay
		goto B
	}
	V = Q
	goto e
z:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	goto y
A:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	goto z
T:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	goto A
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = a0 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	a1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = a1 + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if az != 0 {
		d = T
		c = az
		W = S
		goto C
	}
	U = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = U
	goto e
aa:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aZ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	az = R
	goto F
V:
	a3 = F + 7301
	goto W
X:
	a4 = 2
	goto Y
G:
	bX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bX {
		j = af
		k = ag
		l = ah
		n = ai
		goto c
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	if bY != 0 {
		j = af
		k = ag
		l = ah
		n = ai
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = af
	k = ag
	l = ah
	n = ai
	goto c
H:
	af = aF
	ag = aE
	ah = 208
	ai = bW
	goto G
I:
	bW = 0
	goto H
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	K = e
	L = f
	N = aN
	goto E
Z:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = a5
	cB = m.G5
	if d == cB {
		a6 = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6 + 25335
		cC = m.G4
		cD = *(*int32)(unsafe.Add(a, uint32(cC)))
		cE = m.Env.PyErr_Format(m, cD, a6+123566, b+32)
		a = m.M
		aO = 0
		aP = a5
		aQ = 207
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cF = m.G9
	cG = m.G1
	if a7 == cF {
		goto al
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[163])))
	cH = m.G28
	if a7 != cH {
		goto am
	}
al:
	a9 = m.Env.PyDict_Size(m, d)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if ba <= 1073741823 {
		goto an
	}
	G = d
	aC = a9
	aD = 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = G
	if G != 0 {
		g = G
		bj = aC
		bk = aD
		goto K
	}
	bh = 0
ao:
	bi = 0
	D = bi
	E = bi
	J = 207
	o = bh
	goto d
K:
	bl = b + 84
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	e = Z
	f = Z
ap:
	cL = Fn14289(m, g, bj, b+140, b+136, b+132, bk)
	a = m.M
	switch cL + 1 {
	case 0:
		af = e
		ag = f
		ah = 207
		ai = Z
		goto G
	case 1:
		goto aq
	default:
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if f == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		goto q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if e == 0 {
		goto r
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto r
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
ar:
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cN = m.G43
	if cM == cN {
		goto as
	}
	h = 0
	aa = -2147483646
	r = c
	ab = bl
s:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	bv = 0
	z = Fn14216(m, r, ab, aa, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = z
	if h == bv {
		goto t
	}
	bw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	by = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < by {
		goto L
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bz
	if bz != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
L:
	if z == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bA + 1
at:
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cP = m.G43
	if cO == cP {
		goto au
	}
	ac = -2147483646
	i = 0
	s = c
	ad = bl
u:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bF = 0
	B = Fn14216(m, s, ad, ac, bF)
	a = m.M
	if i == bF {
		goto v
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto v
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 0
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bI {
		goto M
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bJ
	if bJ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
M:
	if B == 0 {
		goto I
	}
	cQ = m.Env.PyDict_SetItem(m, p, B, z)
	a = m.M
	if 0 <= cQ {
		goto av
	}
	bW = B
	goto H
N:
	g = q
	bj = 0
	bk = bc
	goto K
am:
	if a8 == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	bc = 0
	q = m.Env.PyObject_VectorcallMethod(m, a8, b+80, int32(-2147483647), bc)
	a = m.M
	if q != 0 {
		goto ax
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bd
	bh = bd
	goto ao
an:
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + bb
	G = d
	aC = a9
	aD = bb
	goto J
f:
	G = X
	aC = Y
	aD = 0
	goto J
aw:
	cK = m.Env.PyObject_GetIter(m, d)
	a = m.M
	X = cK
	Y = 0
	goto f
ax:
	be = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cI = m.G21
	if be == cI {
		goto N
	}
	cJ = m.G20
	if be == cJ {
		goto N
	}
	aA = m.Env.PyObject_GetIter(m, q)
	a = m.M
	aB = 0
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		X = aA
		Y = aB
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		X = aA
		Y = aB
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	X = aA
	Y = aB
	goto f
aq:
	bO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bO {
		goto O
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bP
	if bP != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
O:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn14285(m, t, b+128, b+124, b+120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aK
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[164])))
	C = Fn14216(m, cS, b+84, -2147483647, aK)
	a = m.M
	if C == aK {
		goto P
	}
	bQ = Fn14273(m, W, C)
	a = m.M
	if bQ == 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bR {
		goto Q
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bS
	if bS != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	cT = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn14287(m, t, cT, cU, cV)
	a = m.M
	K = e
	L = f
	N = bQ
	goto E
as:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = y
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = br + 1
ay:
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bs + 1
az:
	aG = 3
	aH = b + 80
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		h = y
		aa = aG
		r = H
		ab = aH
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		h = y
		aa = aG
		r = H
		ab = aH
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = y
	aa = aG
	r = H
	ab = aH
	goto s
au:
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bB + 1
aA:
	bC = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bC {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bC + 1
aB:
	aI = 3
	aJ = b + 80
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		ac = aI
		i = A
		s = I
		ad = aJ
		goto u
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bE
	if bE != 0 {
		ac = aI
		i = A
		s = I
		ad = aJ
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = aI
	i = A
	s = I
	ad = aJ
	goto u
av:
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto R
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
R:
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto S
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	e = aF
	f = aE
	goto ap
P:
	Fn14192(m, C)
	a = m.M
	cW = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Fn14192(m, cW)
	a = m.M
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aL
	cX = m.G54
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = Fn14286(m, t, cY)
	a = m.M
	if cZ == aL {
		goto aC
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)+88))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(t)+88)) = aM
	if ae == aM {
		goto w
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bT {
		goto w
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bU
	if bU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn14287(m, t, c0, c1, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	bV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	c3 = m.G28
	aN = Fn14216(m, c3, b+84, -2147483647, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aN
	if aN != 0 {
		goto ak
	}
	j = e
	k = f
	l = 217
	n = aM
	goto c
aC:
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn14287(m, t, c4, c5, c6)
	a = m.M
	aO = e
	aP = f
	aQ = 214
	goto D
}
func Fn14294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ce = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ce
	cY = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 68633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 30434
	ch = m.G10
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, K+123345, b)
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
	Fn14214(m, cc+68628, 226, cc+760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 68633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 3225
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 30434
	cV = m.G10
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_Format(m, cW, V+123345, b+32)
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
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[164])))
	k = Fn14216(m, cv, b+60, -2147483647, E)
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
	cl = Fn14262(m, l3, aq, b+56, ad, b+72, l2, J, ck+68633, ad)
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
	cg = Fn14262(m, l3, aq, b+56, aa, b+72, l2, J, cf+68633, aa)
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
	cI = Fn14282(m, u, p)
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
	Fn14214(m, aY+68628, 237, aY+760)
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[164])))
	C = Fn14216(m, cT, b+60, -2147483647, P)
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
	Fn14214(m, bS+68628, R, bS+760)
	a = m.M
	D = 0
	goto N
H:
	if aE == 0 {
		goto ax
	}
	cx = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if cx != 0 {
		cy = Fn14271(m, r, k)
		a = m.M
		c = cy
		goto I
	}
ax:
	cz = Fn14272(m, r, k)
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
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[167])))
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
