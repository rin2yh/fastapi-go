//go:build !arm64 && !amd64

package p95

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p94"
	"unsafe"
)

func Fn1057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, S, b7, E, aq, T, ar, U, as, V, at, W, au, b8, b9 int32
	var X, av, Y, aw, Z, ax, aa, ay, F, ca, cb, cc, cd, ce, az, aA int32
	var ab, aB, ac, cf, aC, aD, ad, n, o, cg, ch, ci, cj, aE, aF, ck int32
	var s, i, d, c, cl, cm, cn, aG, aH, e, aI, co, G, cp, cq, cr int32
	var aJ, cs, aK, aL, ct, cu, cv, cw, aM, aN, cx, aO, aP, cy, aQ, cz int32
	var aR, cA, aS, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK, ae, cL, aT int32
	var cM, aU, aV, aW, cN, aX, aY, cO, cP, aZ, cQ, a0, a1, cR, cS, a2 int32
	var cT, a3, a4, p, t, cU, cV, a5, a6, cW, a7, cX, a8, cY, a9, cZ int32
	var c0, c1, c2, c3, c4, c5, c6, c7, c8, g, f, ba, c9, da, db, bb int32
	var bc, bd, dc, j, be, dd, de, q, bf, bg, bh, bi, bj, bk, df, dg int32
	var dh, bl, bm, bn, di, dj, dk, dl, bo, bp, k, bq, l, br, bs, dm int32
	var bt, dn, do, dp, bu, bv, bw, bx, by, bz, u, v, w, bA, bB, x int32
	var y, af, ag, ah, ai, bC, bD, z, A, aj, bE, bF, bG, bH, bI, bJ int32
	var ak, B, r, dq, H, al, am, bK, an, bL, h, I, bM, bN, J, bO int32
	var bP, K, bQ, bR, L, bS, bT, C, N, dr, ds, dt, O, bU, bV, P int32
	var bW, bX, Q, bY, bZ, R, b0, b1, b2, D int32
	var b3, du, dv int64
	var dw, dx, b4, ao, dy, b5, ap, dz float64
	_, _, _, _ = cc, cJ, c7, dt
	b6 = m.G0
	b = b6 - 144
	m.G0 = b
	b3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = b3
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = b3
	S = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b7
	du = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = du
	dv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dv
	if l3 == 0 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto i
	}
	if E == 0 {
		goto C
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto D
	case 2:
		goto E
	case 3:
		goto F
	case 4:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	ca = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+104287, b+32)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if P == 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bW {
		goto p
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bX
	if bX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if Q == 0 {
		goto q
	}
	bY = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bY {
		goto q
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bZ
	if bZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	R = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if R == 0 {
		goto r
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < b0 {
		goto r
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = b1
	if b1 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
r:
	b2 = m.G1
	Fn868(m, b2+47915, 818, b2+2649)
	a = m.M
	D = 0
k:
	m.G0 = b + 144
	return D
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if O == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		goto j
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N + 47934
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N + 21920
	dr = m.G12
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, N+104287, b+64)
	a = m.M
	goto i
W:
	C = o + 2
	goto c
X:
	C = o + 3
	goto c
l:
	ck = m.G9
	s = *(*int32)(unsafe.Add(a, uint32(b)+140))
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	d = *(*int32)(unsafe.Add(a, uint32(b)+128))
	c = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ck == c {
		goto G
	}
	cl = m.G10
	if c == cl {
		goto G
	}
	cm = m.G5
	if c != cm {
		goto Y
	}
G:
	cn = m.G9
	aH = base.B2i32(c == cn)
Z:
	e = m.Env.PyDict_New(m)
	a = m.M
	if aH == 0 {
		goto aa
	}
	if e != 0 {
		goto ab
	}
	an = 820
H:
	bL = m.G1
	Fn868(m, bL+47915, an, bL+2649)
	a = m.M
	h = 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if I == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bM {
		goto s
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bN
	if bN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
s:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto t
	}
	bO = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bO {
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bP
	if bP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
t:
	K = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if K == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto u
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bR
	if bR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if L == 0 {
		D = h
		goto k
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		D = h
		goto k
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bT
	if bT != 0 {
		D = h
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	D = h
	goto k
I:
	az = 0
	aA = (az - l2) & 3
	if aA == az {
		ad = l2
		goto ac
	}
	ab = b + 128 + l2<<2
	aB = aA
	ac = l2
ad:
	cf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if cf == 0 {
		C = ac
		goto c
	}
	aC = ac + 1
	aD = aB + -1
	if aD != 0 {
		ab = ab + 4
		aB = aD
		ac = aC
		goto ad
	}
	ad = aC
ac:
	if uint32(l2+-1) < 3 {
		goto l
	}
	n = b + 128 + ad<<2
	o = ad
ae:
	cg = *(*int32)(unsafe.Add(a, uint32(n)))
	if cg == 0 {
		C = o
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if ch != 0 {
		goto af
	}
	C = o + 1
	goto c
T:
	cd = m.G1
	ce = Fn1009(m, l3, aq, b+96, b+128, l2, E, cd+47934)
	a = m.M
	if ce < 0 {
		goto i
	}
	goto I
C:
	if l2 != 4 {
		goto V
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ay {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ay + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aa
	goto l
D:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	b8 = m.G1
	b9 = Fn1009(m, l3, aq, b+96, b+128, l2, E, b8+47934)
	a = m.M
	if b9 < 0 {
		goto i
	}
	if 3 < uint32(l2) {
		goto l
	}
	goto I
E:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = V
	goto D
F:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = U
	goto E
U:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = T
	goto F
af:
	ci = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if ci == 0 {
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if cj == 0 {
		goto X
	}
	aE = 4
	aF = o + aE
	if aF != aE {
		n = n + 16
		o = aF
		goto ae
	}
	goto l
Y:
	aG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aG {
		aH = aG
		goto Z
	}
	an = 819
	goto H
J:
	if 1073741823 < al {
		h = H
		goto d
	}
	bK = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bK
	if bK != 0 {
		h = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	h = H
	goto d
e:
	dq = *(*int32)(unsafe.Add(a, uint32(r)))
	H = B
	al = dq
	am = r
	goto J
K:
	if A == 0 {
		goto v
	}
	bF = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bF {
		goto v
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bG
	if bG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if z == 0 {
		goto w
	}
	bH = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bH {
		goto w
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bI
	if bI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	bJ = m.G1
	Fn868(m, bJ+47915, bE, bJ+2649)
	a = m.M
	ak = 0
	if aj == ak {
		h = ak
		goto d
	}
	B = ak
	r = aj
	goto e
x:
	bC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bC {
		goto L
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bD
	if bD != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
L:
	z = af
	A = ag
	aj = ai
	bE = ah
	goto K
m:
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	x = 0
	if u == x {
		z = x
		A = v
		aj = x
		bE = w
		goto K
	}
	y = u
	af = x
	ag = v
	ah = w
	ai = x
	goto x
f:
	bz = 0
	u = bz
	v = bz
	w = 820
	goto m
g:
	di = m.G9
	if s == di {
		goto N
	}
	dj = m.G10
	if s == dj {
		goto N
	}
	dk = m.G5
	if s != dk {
		goto ao
	}
N:
	dl = m.G9
	bp = base.B2i32(s == dl)
ap:
	if bp == 0 {
		goto aq
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k == 0 {
		goto O
	}
	bq = 823
	l = m.Env.PyList_New(m, int32(1))
	a = m.M
	if l != 0 {
		goto ar
	}
	br = 0
	y = k
	af = br
	ag = br
	ah = bq
	ai = e
	goto x
P:
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
	goto g
aa:
	if e != 0 {
		goto as
	}
	an = 822
	goto H
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G29
	if aI != co {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G29
	if G != cp {
		goto au
	}
	dw = *(*float64)(unsafe.Add(a, uint32(d)+8))
	dx = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cq = m.Env.PyFloat_FromDouble(m, base.F64_add(dw, dx))
	a = m.M
	g = cq
a:
	if g == 0 {
		goto f
	}
	f = g
b:
	ba = 0
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[3])))
	db = m.Env.PyDict_SetItem(m, e, da, f)
	a = m.M
	if ba <= db {
		goto av
	}
	u = f
	v = ba
	w = 820
	goto m
aw:
	c8 = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	g = c8
	goto a
y:
	a5 = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if a5 == 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if a6 == 0 {
		goto n
	}
	cW = m.G37
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cW != a7 {
		g = a7
		goto a
	}
	cX = m.G37
	a8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < a8 {
		goto n
	}
	cY = m.G37
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = a9
	if a9 != 0 {
		goto n
	}
	cZ = m.G37
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c3
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c1
	c4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 96
	c5 = m.G12
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+104678, b+16)
	a = m.M
	goto f
z:
	dz = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cV = m.Env.PyFloat_FromDouble(m, base.F64_add(ap, dz))
	a = m.M
	g = cV
	goto a
ax:
	ap = base.F64_convert_i32_s(a3)
	goto z
ay:
	b5 = m.Env.PyLong_AsDouble(m, c)
	a = m.M
	if base.F64_ne(b5, float64(-1)) != 0 {
		ap = b5
		goto z
	}
	cU = m.Env.PyErr_Occurred(m)
	a = m.M
	if cU != 0 {
		goto f
	}
	ap = float64(-1)
	goto z
h:
	*(*int32)(unsafe.Add(a, uint32(p))) = t + 1
	f = p
	goto b
at:
	cK = m.G28
	if aI != cK {
		goto aw
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G28
	if ae != cL {
		goto az
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(aT) {
		goto aA
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = cM * (1 - aT&3)
	if aU != 0 {
		goto aB
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if aV < 1073741824 {
		p = d
		t = aV
		goto h
	}
	f = d
	goto b
au:
	cr = m.G28
	if G != cr {
		goto aC
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aJ) {
		goto aD
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aK = cs * (1 - aJ&3)
	if aK != 0 {
		goto aE
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if aL < 1073741824 {
		p = c
		t = aL
		goto h
	}
	f = c
	goto b
aC:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(G)+87)))
	if cv&1 == 0 {
		goto A
	}
	cw = m.G29
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+48))
	if aM == 0 {
		goto A
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == 0 {
		goto A
	}
	cx = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = cx
	goto a
B:
	dy = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cu = m.Env.PyFloat_FromDouble(m, base.F64_add(ao, dy))
	a = m.M
	g = cu
	goto a
aE:
	ao = base.F64_convert_i32_s(aK)
	goto B
aD:
	b4 = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(b4, float64(-1)) != 0 {
		ao = b4
		goto B
	}
	ct = m.Env.PyErr_Occurred(m)
	a = m.M
	if ct == 0 {
		ao = float64(-1)
		goto B
	}
	goto f
A:
	aO = *(*int32)(unsafe.Add(a, uint32(G)+48))
	if aO == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 0 {
		goto o
	}
	cy = m.G37
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cy != aQ {
		g = aQ
		goto a
	}
	cz = m.G37
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aR {
		goto o
	}
	cA = m.G37
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS
	if aS != 0 {
		goto o
	}
	cB = m.G37
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 43
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	cG = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 96
	cH = m.G12
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+104678, b)
	a = m.M
	goto f
az:
	cS = m.G29
	if ae != cS {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(a2) {
		goto ay
	}
	cT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = cT * (1 - a2&3)
	if a3 != 0 {
		goto ax
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a4 {
		f = d
		goto b
	}
	p = d
	t = a4
	goto h
Q:
	cQ = m.G28
	a0 = *(*int32)(unsafe.Add(a, uint32(cQ)+48))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 == 0 {
		goto y
	}
	cR = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	g = cR
	goto a
aA:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cP&1 == 0 {
		goto Q
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aZ < 1073741824 {
		p = c
		t = aZ
		goto h
	}
	f = c
	goto b
aB:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aW) {
		goto Q
	}
	cN = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aX = cN * (1 - aW&3)
	if aX != 0 {
		goto aF
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY < 1073741824 {
		p = c
		t = aY
		goto h
	}
	f = c
	goto b
aF:
	cO = m.Env.PyLong_FromSsize_t(m, aX+aU)
	a = m.M
	g = cO
	goto a
av:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc == 0 {
		bn = f
		goto P
	}
	goto g
as:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bd + 1
aG:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	dc = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[4])))
	if j == 0 {
		bj = i
		goto aH
	}
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = be + 1
aI:
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[5])))
	q = m.Env.PyObject_VectorcallMethod(m, de, b+96, int32(-2147483647), j)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto R
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	bh = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bh {
		goto S
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bi
	if bi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
S:
	if q != 0 {
		goto aJ
	}
	bj = 0
aH:
	u = 0
	v = bj
	w = 822
	goto m
aJ:
	bk = 0
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[3])))
	dh = m.Env.PyDict_SetItem(m, e, dg, q)
	a = m.M
	if !(bk <= dh) {
		u = q
		v = bk
		w = 822
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bm
	if bm != 0 {
		goto g
	}
	bn = q
	goto P
O:
	by = m.G1
	Fn868(m, by+47915, 823, by+2649)
	a = m.M
	B = 0
	r = e
	goto e
ao:
	bo = m.Env.PyObject_IsTrue(m, s)
	a = m.M
	if bo < 0 {
		goto O
	}
	bp = bo
	goto ap
aq:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if bw <= 1073741823 {
		goto aK
	}
	h = e
	goto d
ar:
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bs {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bs + 1
aL:
	dm = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(dm))) = e
	bt = 0
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[6])))
	dp = m.Env.PyDict_SetItem(m, k, do, l)
	a = m.M
	if !(bt <= dp) {
		y = k
		af = l
		ag = bt
		ah = bq
		ai = e
		goto x
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bu {
		B = k
		r = e
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		B = k
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	B = k
	r = e
	goto e
aK:
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	H = e
	al = bx
	am = e
	goto J
}
func Fn1572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cm, b, cn, aq, ar, aR, co, cp, v, aa, cq, cr, cs, ab, aS int32
	var w, aT, f, e, ct, aU, ac, cu, cv, cw, aV, aW, as, cx, cy, cz int32
	var cA, C, at, aX, aY, cB, aZ, cC, cD, cE, cF, cG, a0, cH, a1, cI int32
	var D, a2, cJ, a3, x, a4, a5, a6, cK, au, cL, E, a7, a8, cM, cN int32
	var cO, a9, o, cP, ba, cQ, bb, cR, cS, F, bc, bd, be, av, bf, bg int32
	var ad, cT, cU, h, cV, cW, bh, bi, bj, cX, ae, aw, bk, d, cY, cZ int32
	var y, c0, G, ax, bl, ay, bm, bn, bo, bp, H, bq, az, aA, aB, c1 int32
	var c2, aC, br, bs, c3, bt, c4, c5, I, bu, af, bv, c6, c7, z, c8 int32
	var bw, J, aD, bx, aE, by, bz, bA, bB, K, bC, aF, aG, aH, c9, da int32
	var aI, bD, bE, db, bF, dc, dd, L, bG, ag, A, bH, bI, bJ, de, aJ int32
	var df, N, bK, bL, dg, dh, di, bM, p, dj, bN, dk, bO, dl, dm, O int32
	var bP, bQ, bR, aK, bS, bT, P, dn, do, c, dp, Q, dq, dr, aL, ds int32
	var dt, du, dv, ah, ai, dw, dx, dy, dz, dA, q, dB, dC, dD, dE, dF int32
	var aM, bU, bV, bW, bX, dG, R, dH, dI, aN, dJ, dK, dL, r, dM, dN int32
	var dO, dP, dQ, aO, bY, bZ, b0, dR, S, b1, b2, b3, dS, dT, t, dU int32
	var b4, dV, b5, dW, dX, T, b6, b7, b8, b9, ca, dY, aP, dZ, U, cb int32
	var cc, d0, d1, d2, cd, s, d3, ce, d4, cf, d5, d6, V, cg, ch, aj int32
	var ak, g, W, u, al, am, an, ao, i, j, k, l, n, ci, B, X int32
	var ap, cj, ck, cl, Y, Z int32
	var d7 int64
	_, _, _ = cs, cw, dA
	aQ = 0
	cm = m.G0
	b = cm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aQ
	cn = m.G1
	d7 = *(*int64)(unsafe.Add(a, uint32(cn)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d7
	if l3 == aQ {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq < 0 {
		goto d
	}
	if aq == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac + 65861
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ac + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ac + 104833
	cu = m.G12
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_Format(m, cv, ac+104287, b+16)
	a = m.M
d:
	cl = m.G1
	Fn1222(m, cl+65825, 1066, cl+1806)
	a = m.M
	Y = b
	Z = 0
g:
	m.G0 = Y + 96
	return Z
y:
	ap = *(*int32)(unsafe.Add(a, uint32(B)+92))
	if ap == 0 {
		Y = B
		Z = X
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cj {
		Y = B
		Z = X
		goto g
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = ck
	if ck != 0 {
		Y = B
		Z = X
		goto g
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	Y = B
	Z = X
	goto g
a:
	Fn1174(m, i)
	a = m.M
	Fn1174(m, j)
	a = m.M
	ci = m.G1
	Fn1222(m, ci+65825, n, ci+1806)
	a = m.M
	B = k
	X = l
	goto y
h:
	i = al
	j = 0
	k = am
	l = an
	n = ao
	goto a
c:
	al = 0
	am = b
	an = f
	ao = u
	goto h
e:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if x == 0 {
		goto U
	}
	a6 = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[9])))
	cL = *(*int32)(unsafe.Add(a, uint32(au)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cK, au, cL)
	a = m.M
	if E == 0 {
		goto V
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		o = E
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a7 + 1
	o = E
A:
	cP = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[10])))
	cQ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cQ)+72))
	if bb == 0 {
		goto W
	}
	cR = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, o, ba)
	a = m.M
	F = cR
X:
	if F != 0 {
		goto Y
	}
	al = o
	am = b
	an = f
	ao = 1069
	goto h
Z:
	as = 0
	cx = m.G5
	if e == cx {
		x = as
		goto e
	}
	cy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cz = m.G27
	if cy != cz {
		goto aa
	}
	cA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cA != 1 {
		x = as
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	at = C & 32
	aX = int32(uint32(C)>>2) & 7
	if aX == 1 {
		goto ab
	}
	if aX != 2 {
		goto ac
	}
	if at == 0 {
		goto ad
	}
	if C&64 != 0 {
		goto ae
	}
	aY = 28
af:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(e+aY))))
	D = cB
i:
	if D != 52 {
		x = as
		goto e
	}
	x = 1
	goto e
ag:
	if v == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
s:
	aT = 1068
	f = 0
	e = Fn1221(m, w, f, f)
	a = m.M
	if e == f {
		u = aT
		goto c
	}
	ct = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[11])))
	if e != aU {
		goto Z
	}
	x = 1
	goto e
w:
	if l2 != 1 {
		goto T
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ab
	w = ab
	goto s
x:
	co = m.G1
	cp = Fn1434(m, l3, l1+l2<<2, b+80, b+92, l2, aq, co+65861)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cp < 0 {
		goto ag
	}
	if l2 != 0 {
		w = v
		goto s
	}
	if v != 0 {
		w = v
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 65861
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa + 104833
	cq = m.G12
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, aa+104287, b+48)
	a = m.M
	goto d
S:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	goto x
aa:
	a2 = 0
	cJ = m.Env.PyObject_RichCompare(m, e, aU, int32(2))
	a = m.M
	a3 = Fn1459(m, cJ)
	a = m.M
	if a3 < a2 {
		i = e
		j = a2
		k = b
		l = f
		n = aT
		goto a
	}
	x = a3
	goto e
ac:
	if at == 0 {
		goto aj
	}
	if C&64 != 0 {
		goto ak
	}
	a0 = 28
al:
	a1 = e + a0
am:
	cI = *(*int32)(unsafe.Add(a, uint32(a1)))
	D = cI
	goto i
ad:
	cF = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cF))))
	D = cG
	goto i
ab:
	if at == 0 {
		goto an
	}
	if C&64 != 0 {
		goto ao
	}
	aZ = 28
ap:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(e+aZ))))
	D = cC
	goto i
ae:
	aY = 20
	goto af
an:
	cD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	D = cE
	goto i
ao:
	aZ = 20
	goto ap
aj:
	cH = *(*int32)(unsafe.Add(a, uint32(e)+28))
	a1 = cH
	goto am
ak:
	a0 = 20
	goto al
B:
	u = 1069
	goto c
C:
	u = 1071
	goto c
D:
	u = 1073
	goto c
b:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= W {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
	if W == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	B = b
	X = g
	goto y
j:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	g = aj
	goto b
U:
	be = 1070
	av = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(av)+56))
	if bf == 0 {
		ah = av
		ai = be
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		ah = av
		ai = be
		goto k
	}
	ad = 1070
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[12])))
	h = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, w, cU)
	a = m.M
	if h == 0 {
		u = ad
		goto c
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cW = m.G28
	if cV != cW {
		goto aq
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if bh <= 1073741823 {
		goto ar
	}
	d = h
u:
	cY = m.G5
	cZ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[13])))
	if d == cY {
		goto E
	}
	c0 = m.G5
	if y == c0 {
		goto E
	}
	if y == d {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ax = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if G != ax {
		goto as
	}
	H = int32(uint32(G) >> 3)
at:
	if H == 0 {
		goto l
	}
	if H == 1 {
		goto au
	}
	bq = H<<2 + 8
	az = H
	aA = y + bq
	aB = d + bq
av:
	c1 = *(*int32)(unsafe.Add(a, uint32(aA)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aB)))
	aC = c1 - c2
	if uint32(az) < 2 {
		I = aC
		goto F
	}
	br = -4
	if aC == 0 {
		az = az + -1
		aA = aA + br
		aB = aB + br
		goto av
	}
	I = aC
F:
	if I == 0 {
		goto l
	}
	if G&2 != 0 {
		goto aw
	}
	bu = I
ax:
	af = bu
v:
	bv = base.B2i32(af < 1)
ay:
	if bv != 0 {
		goto l
	}
	A = 0
f:
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		goto G
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	if A == 0 {
		goto az
	}
	bJ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[9])))
	df = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	N = m.Env.X_PyDict_GetItem_KnownHash(m, de, aJ, df)
	a = m.M
	if N == 0 {
		goto aA
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		p = N
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bK + 1
	p = N
H:
	dj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[14])))
	dk = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(dk)+72))
	if bO == 0 {
		goto aB
	}
	dl = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, p, bN)
	a = m.M
	O = dl
aC:
	if O != 0 {
		goto aD
	}
	al = p
	am = b
	an = f
	ao = 1071
	goto h
V:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto aE
	}
	cM = m.G16
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	cO = m.Env.PyErr_GivenExceptionMatches(m, a8, cN)
	a = m.M
	if cO == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aE:
	a9 = Fn1225(m, au)
	a = m.M
	if a9 == 0 {
		goto B
	}
	o = a9
	goto A
W:
	cS = m.Env.PyObject_GetAttr(m, o, ba)
	a = m.M
	F = cS
	goto X
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		g = F
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd == 0 {
		aj = F
		ak = o
		goto j
	}
	g = F
	goto b
m:
	ca = m.G1
	dY = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[8])))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[9])))
	dZ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	U = m.Env.X_PyDict_GetItem_KnownHash(m, dY, aP, dZ)
	a = m.M
	if U == 0 {
		goto aF
	}
	cb = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < cb {
		s = U
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = cb + 1
	s = U
I:
	d3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[15])))
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(d4)+72))
	if cf == 0 {
		goto aG
	}
	d5 = m.T0[cf].(func(*base.Module, int32, int32) int32)(m, s, ce)
	a = m.M
	V = d5
aH:
	if V != 0 {
		goto aI
	}
	i = 0
	j = s
	k = b
	l = f
	n = 1073
	goto a
n:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b8 {
		goto m
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b9
	if b9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto m
J:
	if bX != 0 {
		goto n
	}
	dG = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[16])))
	dH = m.G5
	if R != dH {
		goto aJ
	}
	dI = m.G5
	if c != dI {
		goto o
	}
	S = 1
p:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b1 {
		goto K
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = b2
	if b2 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if S != 0 {
		goto m
	}
	b3 = 1075
	dS = m.G1
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+uint32(_consts[9])))
	t = Fn1209(m, dT)
	a = m.M
	if t == 0 {
		u = b3
		goto c
	}
	dU = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[17])))
	dV = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b5 = *(*int32)(unsafe.Add(a, uint32(dV)+72))
	if b5 == 0 {
		goto aK
	}
	dW = m.T0[b5].(func(*base.Module, int32, int32) int32)(m, t, b4)
	a = m.M
	T = dW
aL:
	if T != 0 {
		goto aM
	}
	al = t
	am = b
	an = f
	ao = b3
	goto h
q:
	q = m.Env.PyObject_RichCompare(m, c, Q, int32(2))
	a = m.M
	if q != 0 {
		goto aN
	}
	i = 0
	j = c
	k = b
	l = f
	n = P
	goto a
k:
	dw = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = dw
	dx = m.G1
	dy = m.G12
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_Format(m, dz, dx+61493, b)
	a = m.M
	u = ai
	goto c
L:
	if 1073741823 < aw {
		d = ae
		goto u
	}
	bk = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bk
	if bk != 0 {
		d = ae
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = ae
	goto u
aq:
	bj = m.Env.PyNumber_Long(m, h)
	a = m.M
	if bj != 0 {
		goto aO
	}
	i = 0
	j = h
	k = b
	l = f
	n = ad
	goto a
ar:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	ae = h
	aw = bi
	goto L
aO:
	cX = *(*int32)(unsafe.Add(a, uint32(h)))
	ae = bj
	aw = cX
	goto L
l:
	c6 = m.G5
	c7 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[18])))
	if d == c6 {
		goto M
	}
	c8 = m.G5
	if z == c8 {
		goto M
	}
	bw = 1
	if d == z {
		A = bw
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if J != aD {
		goto aP
	}
	K = int32(uint32(J) >> 3)
aQ:
	if K == 0 {
		A = bw
		goto f
	}
	if K == 1 {
		goto aR
	}
	bC = K<<2 + 8
	aF = K
	aG = d + bC
	aH = z + bC
aS:
	c9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	da = *(*int32)(unsafe.Add(a, uint32(aH)))
	aI = c9 - da
	if uint32(aF) < 2 {
		L = aI
		goto N
	}
	bD = -4
	if aI == 0 {
		aF = aF + -1
		aG = aG + bD
		aH = aH + bD
		goto aS
	}
	L = aI
N:
	if L != 0 {
		goto aT
	}
	A = 1
	goto f
au:
	c4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = c4 - c5
	goto F
E:
	bs = 0
	c3 = m.Env.PyObject_RichCompare(m, y, d, int32(1))
	a = m.M
	bt = Fn1459(m, c3)
	a = m.M
	if bt < bs {
		i = d
		j = bs
		k = b
		l = f
		n = ad
		goto a
	}
	bv = bt
	goto ay
as:
	bl = 3
	ay = G & bl
	bm = ax & bl
	if !(uint32(ay) <= uint32(bm)) {
		af = -1
		goto v
	}
	if !(uint32(bm) <= uint32(ay)) {
		af = 1
		goto v
	}
	bn = 3
	bo = int32(uint32(G) >> (uint(bn) % 32))
	bp = (bo - int32(uint32(ax)>>(uint(bn)%32))) * (1 - ay)
	if bp != 0 {
		af = bp
		goto v
	}
	H = bo
	goto at
aw:
	bu = 0 - I
	goto ax
r:
	A = base.B2i32(ag < 1)
	goto f
aR:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+12))
	L = dc - dd
	goto N
M:
	bE = 0
	db = m.Env.PyObject_RichCompare(m, d, z, int32(1))
	a = m.M
	bF = Fn1459(m, db)
	a = m.M
	if bF < bE {
		i = d
		j = bE
		k = b
		l = f
		n = ad
		goto a
	}
	A = bF
	goto f
aP:
	bx = 3
	aE = J & bx
	by = aD & bx
	if !(uint32(aE) <= uint32(by)) {
		ag = -1
		goto r
	}
	if !(uint32(by) <= uint32(aE)) {
		ag = 1
		goto r
	}
	bz = 3
	bA = int32(uint32(J) >> (uint(bz) % 32))
	bB = (bA - int32(uint32(aD)>>(uint(bz)%32))) * (1 - aE)
	if bB != 0 {
		ag = bB
		goto r
	}
	K = bA
	goto aQ
aT:
	if J&2 != 0 {
		goto aU
	}
	bG = L
aV:
	ag = bG
	goto r
aU:
	bG = 0 - L
	goto aV
az:
	bR = 1072
	aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if bS == 0 {
		ah = aK
		ai = bR
		goto k
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if bT == 0 {
		ah = aK
		ai = bR
		goto k
	}
	P = 1072
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[12])))
	c = m.T0[bT].(func(*base.Module, int32, int32) int32)(m, w, do)
	a = m.M
	if c == 0 {
		u = P
		goto c
	}
	dp = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(dp)+uint32(_consts[19])))
	dq = m.G5
	if Q != dq {
		goto aW
	}
	dr = m.G5
	if c != dr {
		goto q
	}
	goto n
aA:
	bL = m.Env.PyErr_Occurred(m)
	a = m.M
	if bL == 0 {
		goto aX
	}
	dg = m.G16
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = m.Env.PyErr_GivenExceptionMatches(m, bL, dh)
	a = m.M
	if di == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aX:
	bM = Fn1225(m, aJ)
	a = m.M
	if bM == 0 {
		goto C
	}
	p = bM
	goto H
aB:
	dm = m.Env.PyObject_GetAttr(m, p, bN)
	a = m.M
	O = dm
	goto aC
aD:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bP {
		g = O
		goto b
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bQ
	if bQ == 0 {
		aj = O
		ak = p
		goto j
	}
	g = O
	goto b
aW:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ds = m.G29
	if aL == ds {
		goto q
	}
	dt = m.G28
	if aL != dt {
		goto aY
	}
	if c == Q {
		goto n
	}
	goto q
aY:
	du = m.G27
	if aL != du {
		goto q
	}
	if c == Q {
		goto n
	}
	dv = m.Env.PyUnicode_Equal(m, c, Q)
	a = m.M
	bX = base.B2i32(dv != 0)
	goto J
aN:
	dB = m.G9
	if q == dB {
		goto O
	}
	dC = m.G10
	if q == dC {
		goto O
	}
	dD = m.G5
	if q != dD {
		goto aZ
	}
O:
	dE = m.G9
	aM = base.B2i32(q == dE)
a0:
	bU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bU {
		goto P
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bV
	if bV != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
P:
	bW = 0
	if aM < bW {
		i = bW
		j = c
		k = b
		l = f
		n = P
		goto a
	}
	bX = aM
	goto J
aZ:
	dF = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	aM = dF
	goto a0
a1:
	dR = m.Env.PyUnicode_Equal(m, c, R)
	a = m.M
	S = base.B2i32(dR != 0)
	goto p
o:
	r = m.Env.PyObject_RichCompare(m, c, R, int32(2))
	a = m.M
	if r != 0 {
		goto a2
	}
	i = 0
	j = c
	k = b
	l = f
	n = P
	goto a
aJ:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dJ = m.G29
	if aN == dJ {
		goto o
	}
	dK = m.G28
	if aN != dK {
		goto a3
	}
	if c != R {
		goto o
	}
	S = 1
	goto p
a3:
	dL = m.G27
	if aN != dL {
		goto o
	}
	if c != R {
		goto a1
	}
	S = 1
	goto p
a2:
	dM = m.G9
	if r == dM {
		goto Q
	}
	dN = m.G10
	if r == dN {
		goto Q
	}
	dO = m.G5
	if r != dO {
		goto a4
	}
Q:
	dP = m.G9
	aO = base.B2i32(r == dP)
a5:
	bY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bY {
		goto R
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bZ
	if bZ != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
R:
	b0 = 0
	if b0 <= aO {
		S = aO
		goto p
	}
	i = b0
	j = c
	k = b
	l = f
	n = P
	goto a
a4:
	dQ = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	aO = dQ
	goto a5
aK:
	dX = m.Env.PyObject_GetAttr(m, t, b4)
	a = m.M
	T = dX
	goto aL
aM:
	b6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < b6 {
		g = T
		goto b
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = b7
	if b7 != 0 {
		g = T
		goto b
	}
	aj = T
	ak = t
	goto j
aF:
	cc = m.Env.PyErr_Occurred(m)
	a = m.M
	if cc == 0 {
		goto a6
	}
	d0 = m.G16
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_GivenExceptionMatches(m, cc, d1)
	a = m.M
	if d2 == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
a6:
	cd = Fn1225(m, aP)
	a = m.M
	if cd == 0 {
		goto D
	}
	s = cd
	goto I
aG:
	d6 = m.Env.PyObject_GetAttr(m, s, ce)
	a = m.M
	V = d6
	goto aH
aI:
	cg = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cg {
		g = V
		goto b
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ch
	if ch != 0 {
		g = V
		goto b
	}
	aj = V
	ak = s
	goto j
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, dm, b, dn, aC, aD, be, aE, do, dp, y, ah, dq, dr, ds, ai int32
	var bf, J, bg, aj, bh, dt, bi, bj, L, du, ak, dv, dw, dx, bk, bl int32
	var aF, dy, bm, bn, bo, bp, bq, br, e, bs, dz, al, dA, bt, dB, bu int32
	var dC, dD, o, bv, am, bw, dE, bx, by, z, dF, dG, bz, bA, bB, bC int32
	var r, bD, bE, dH, N, dI, dJ, dK, dL, dM, d, bF, bG, bH, bI, f int32
	var O, bJ, bK, bL, aG, bM, bN, h, bO, dN, dO, bP, bQ, bR, an, ao int32
	var dP, bS, aH, g, ap, bT, i, p, j, dQ, dR, bU, dS, aI, bV, aJ int32
	var bW, bX, aK, aL, bY, bZ, dT, dU, dV, b0, b1, b2, b3, b4, b5, b6 int32
	var c, aq, b7, dW, dX, b8, b9, ar, ca, dY, cb, aM, cc, cd, P, dZ int32
	var d0, d1, d2, aN, ce, cf, d3, d4, d5, as, cg, aO, ch, ci, aP, cj int32
	var Q, R, ck, cl, l, cm, cn, d6, aQ, s, S, co, d7, d8, cp, cq int32
	var cr, cs, ct, n, k, cu, cv, cw, cx, d9, cy, q, aR, cz, cA, ea int32
	var aS, eb, ec, cB, cC, aT, cD, cE, cF, aU, ed, cG, cH, ee, ef, eg int32
	var A, B, cI, aV, aW, aX, aY, T, aZ, a0, a1, a2, a3, cJ, cK, U int32
	var V, W, X, Y, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW int32
	var cX, a4, a5, a6, a7, a8, a9, ba, bb, cY, cZ, c0, c1, c2, bc, Z int32
	var aa, ab, ac, ad, ae, K, af, c3, c4, at, au, av, aw, ax, ay, az int32
	var c5, c6, C, D, E, F, G, H, c7, c8, c9, da, db, dc, dd, de int32
	var t, u, v, df, I, w, x, dg, dh, di, dj, aA, dk, dl, ag int32
	var eh, aB int64
	_, _, _, _, _, _, _ = ds, du, dx, dF, d2, d5, eg
	bd = 0
	dm = m.G0
	b = dm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bd
	dn = m.G1
	eh = *(*int64)(unsafe.Add(a, uint32(dn)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = eh
	if l3 == bd {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aC < 0 {
		goto c
	}
	if aC == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 84632
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak + 104833
	dv = m.G12
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = m.Env.PyErr_Format(m, dw, ak+104287, b+48)
	a = m.M
c:
	br = m.G1
	Fn1817(m, br+84558, 371, br+1609)
	a = m.M
	ag = 0
e:
	m.G0 = b + 128
	return ag
d:
	if w == 0 {
		goto j
	}
	dg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < dg {
		goto j
	}
	dh = dg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = dh
	if dh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	di = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < di {
		goto w
	}
	dj = di + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = dj
	if dj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aA == 0 {
		ag = x
		goto e
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < dk {
		ag = x
		goto e
	}
	dl = dk + -1
	*(*int32)(unsafe.Add(a, uint32(aA))) = dl
	if dl != 0 {
		ag = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
	ag = x
	goto e
a:
	df = m.G1
	Fn1817(m, df+84558, v, df+1609)
	a = m.M
	I = t
	w = u
	x = 0
	goto d
x:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		al = J
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bs + 1
	dz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = dz
X:
	dA = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(dA)+uint32(_consts[21])))
	dB = *(*int32)(unsafe.Add(a, uint32(al)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(dB)+72))
	if bu == 0 {
		goto Y
	}
	dC = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, al, bt)
	a = m.M
	o = dC
Z:
	if o != 0 {
		goto aa
	}
	t = e
	u = 0
	v = 379
	goto a
y:
	aF = 0
	dy = *(*int32)(unsafe.Add(a, uint32(aj)+152))
	bm = m.T0[dy].(func(*base.Module, int32, int32) int32)(m, aj, aF)
	a = m.M
	if bm != 0 {
		e = bm
		goto x
	}
	bn = 371
	bo = m.G5
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		t = bo
		u = aF
		v = bn
		goto a
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp + 1
	t = bq
	u = aF
	v = bn
	goto a
ab:
	if y == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bk {
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bl
	if bl != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
k:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[22])))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[23])))
	if bh < 1 {
		goto y
	}
	dt = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if dt != 12 {
		goto y
	}
	bi = m.G1
	bj = bh + -1
	*(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[23]))) = bj
	L = *(*int32)(unsafe.Add(a, uint32(bi+887492+bj<<2)+2688))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(L))) = 0
	du = m.Env.PyObject_Init(m, L, aj)
	a = m.M
	m.Env.PyObject_GC_Track(m, L)
	a = m.M
	e = L
	goto x
u:
	if l2 != 1 {
		goto W
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	bf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bf {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bf + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ai
	J = ai
	goto k
v:
	aE = 0
	do = m.G1
	dp = Fn1956(m, l3, l1+l2<<2, b+112, aE, b+124, l2, aC, do+84632, aE)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if dp < aE {
		goto ab
	}
	if l2 != 0 {
		J = y
		goto k
	}
	if y != 0 {
		J = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah + 84632
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah + 104833
	dq = m.G12
	dr = *(*int32)(unsafe.Add(a, uint32(dq)))
	ds = m.Env.PyErr_Format(m, dr, ah+104287, b+80)
	a = m.M
	goto c
V:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	be = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < be {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = be + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aD
	goto v
Y:
	dD = m.Env.PyObject_GetAttr(m, al, bt)
	a = m.M
	o = dD
	goto Z
aa:
	bv = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[24])))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[25])))
	if bw < 1 {
		goto z
	}
	dE = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if dE != 32 {
		goto z
	}
	bx = m.G1
	by = bw + -1
	*(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[25]))) = by
	z = *(*int32)(unsafe.Add(a, uint32(bx+887492+by<<2)+2724))
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(z)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(z))) = aB
	dF = m.Env.PyObject_Init(m, z, am)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	r = z
ae:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = e
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = o
	bE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = bE + 1
ag:
	dH = m.G2
	N = m.G1
	dI = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[26])))
	dJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[27])))
	dK = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[28])))
	dL = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[29])))
	dM = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[30])))
	d = Fn2001(m, dI, dH+956, dJ, r, dK, dL, dM)
	a = m.M
	if d == 0 {
		O = r
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto A
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bH {
		goto B
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bI
	if bI != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	f = m.Env.PyList_New(m, int32(0))
	a = m.M
	if f != 0 {
		goto ah
	}
	t = e
	u = d
	v = 380
	goto a
f:
	if F == 0 {
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < c7 {
		goto m
	}
	c8 = c7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = c8
	if c8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < c9 {
		goto n
	}
	da = c9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = da
	if da != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if C == 0 {
		goto o
	}
	db = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < db {
		goto o
	}
	dc = db + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = dc
	if dc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	if D == 0 {
		t = e
		u = G
		v = H
		goto a
	}
	dd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < dd {
		t = e
		u = G
		v = H
		goto a
	}
	de = dd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = de
	if de != 0 {
		t = e
		u = G
		v = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = e
	u = G
	v = H
	goto a
C:
	c5 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < c5 {
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto f
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = c6
	if c6 != 0 {
		C = at
		D = au
		E = av
		F = aw
		G = ax
		H = ay
		goto f
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	C = at
	D = au
	E = av
	F = aw
	G = ax
	H = ay
	goto f
g:
	c3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < c3 {
		goto D
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = c4
	if c4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
D:
	if af == 0 {
		C = Z
		D = aa
		E = ab
		F = ac
		G = ad
		H = ae
		goto f
	}
	at = Z
	au = aa
	av = ab
	aw = ac
	ax = ad
	ay = ae
	az = af
	goto C
E:
	bc = 0
	Z = bc
	aa = cY
	ab = bc
	ac = bc
	ad = cZ
	ae = c0
	K = c1
	af = c2
	goto g
p:
	Z = ba
	aa = a9
	ab = bb
	ac = a4
	ad = a5
	ae = a6
	K = a8
	af = a7
	goto g
F:
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
	a4 = cP
	a5 = cR
	a6 = cS
	a7 = cT
	a8 = cU
	a9 = cV
	ba = cW
	bb = cX
	goto p
ah:
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dN = m.G32
	if bO == dN {
		goto ai
	}
	dO = m.G31
	if bO != dO {
		goto aj
	}
ai:
	bP = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bQ {
		aH = bP
		g = d
		ap = bP
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bQ + 1
	bR = 0
	aH = bR
	g = d
	ap = bR
G:
	bT = 0
	i = bT
	p = aH
	j = bT
q:
	if ap != 0 {
		goto ak
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	dR = m.G32
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if dQ != dR {
		goto al
	}
	if bU <= p {
		goto h
	}
	dS = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dS+p<<2)))
	bV = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bV < 1073741824 {
		bX = bV
		aK = aI
		goto H
	}
	aL = aI
I:
	c = aL
	aq = p + 1
am:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dW = m.G31
	if b7 == dW {
		goto an
	}
	dX = m.G32
	if b7 != dX {
		goto ao
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b8 != 2 {
		P = b8
		goto J
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(b9)))
	ca = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < ca {
		cb = b9
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = ca + 1
	dY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cb = dY
ap:
	aM = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(aM)))
	if cc <= 1073741823 {
		ci = ar
		aP = aM
		cj = cc
		goto K
	}
	Q = ar
	R = aM
L:
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ck {
		n = Q
		k = R
		goto i
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cl
	if cl == 0 {
		cr = Q
		cs = R
		ct = c
		goto M
	}
	n = Q
	k = R
i:
	if j == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if i == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	d9 = m.G5
	if k == d9 {
		i = k
		p = aq
		j = n
		goto q
	}
	cy = 0
	q = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if q != 0 {
		goto aq
	}
	aR = 0
	T = n
	aZ = k
	a0 = aR
	a1 = cy
	a2 = aR
	a3 = aR
N:
	cJ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < cJ {
		goto O
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = cK
	if cK != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
O:
	U = a0
	V = aZ
	W = a1
	X = a2
	Y = a3
ar:
	cL = 380
	if V == 0 {
		a4 = U
		a5 = d
		a6 = cL
		a7 = f
		a8 = g
		a9 = W
		ba = X
		bb = Y
		goto p
	}
	cM = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cM {
		a4 = U
		a5 = d
		a6 = cL
		a7 = f
		a8 = g
		a9 = W
		ba = X
		bb = Y
		goto p
	}
	cN = cM + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cN
	cO = 380
	if cN != 0 {
		Z = X
		aa = W
		ab = Y
		ac = U
		ad = d
		ae = cO
		K = g
		af = f
		goto g
	}
	cP = U
	cQ = V
	cR = d
	cS = cO
	cT = f
	cU = g
	cV = W
	cW = X
	cX = Y
	goto F
l:
	bJ = 379
	bK = m.G1
	Fn1817(m, bK+26301, bJ, bK+1609)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(O)))
	if bL <= 1073741823 {
		goto as
	}
	aG = 0
	cY = aG
	cZ = aG
	c0 = bJ
	c1 = o
	c2 = aG
	goto E
z:
	dG = *(*int32)(unsafe.Add(a, uint32(am)+152))
	bz = m.T0[dG].(func(*base.Module, int32, int32) int32)(m, am, 0)
	a = m.M
	if bz != 0 {
		r = bz
		goto ae
	}
	bA = m.G5
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < bB {
		O = bA
		goto l
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = bB + 1
	O = bC
	goto l
as:
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bM
	bN = 379
	h = 0
	if bM == h {
		cP = h
		cQ = O
		cR = h
		cS = bN
		cT = h
		cU = o
		cV = h
		cW = h
		cX = h
		goto F
	}
	Z = h
	aa = h
	ab = h
	ac = h
	ad = h
	ae = bN
	K = o
	af = h
	goto g
aj:
	an = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if an == 0 {
		ao = 0
		at = ao
		au = ao
		av = ao
		aw = ao
		ax = d
		ay = 380
		az = f
		goto C
	}
	dP = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(dP)+112))
	if bS != 0 {
		aH = -1
		g = an
		ap = bS
		goto G
	}
	cY = 0
	cZ = d
	c0 = 380
	c1 = an
	c2 = f
	goto E
P:
	if j == 0 {
		U = aV
		V = i
		W = aW
		X = aX
		Y = aY
		goto ar
	}
	T = j
	aZ = i
	a0 = aV
	a1 = aW
	a2 = aX
	a3 = aY
	goto N
b:
	cI = 0
	aV = A
	aW = cI
	aX = cI
	aY = B
	goto P
at:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cE {
		goto Q
	}
	cF = cE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	if cF != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
Q:
	aU = 0
	ed = Fn1963(m)
	a = m.M
	if ed == aU {
		goto au
	}
	A = aU
	B = s
	goto b
h:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b1 {
		goto R
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b2
	if b2 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
R:
	if j == 0 {
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < b3 {
		goto t
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = b4
	if b4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if i == 0 {
		I = e
		w = d
		x = f
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < b5 {
		I = e
		w = d
		x = f
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = b6
	if b6 != 0 {
		I = e
		w = d
		x = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	I = e
	w = d
	x = f
	goto d
ak:
	bY = m.T0[ap].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if bY != 0 {
		c = bY
		aq = p
		goto am
	}
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ == 0 {
		goto h
	}
	dT = m.G23
	dU = *(*int32)(unsafe.Add(a, uint32(dT)))
	dV = Fn1842(m, bZ, dU)
	a = m.M
	if dV != 0 {
		goto av
	}
	b0 = 0
	A = b0
	B = b0
	goto b
H:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bX + 1
	aL = aK
	goto I
al:
	if bU <= p {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g+16+p<<2)))
	bW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bW {
		aL = aJ
		goto I
	}
	bX = bW
	aK = aJ
	goto H
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
S:
	goto at
M:
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
	n = cr
	k = cs
	goto i
ao:
	l = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if l != 0 {
		goto aw
	}
	A = c
	B = 0
	goto b
K:
	*(*int32)(unsafe.Add(a, uint32(aP))) = cj + 1
	Q = ci
	R = aP
	goto L
ax:
	as = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < cg {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = cg + 1
ay:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741824 <= ch {
		Q = as
		R = aO
		goto L
	}
	ci = as
	aP = aO
	cj = ch
	goto K
J:
	if P < 3 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dZ = m.G1
	d0 = m.G22
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)))
	d2 = m.Env.PyErr_Format(m, d1, dZ+104371, b)
	a = m.M
	A = c
	B = 0
	goto b
an:
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cd == 2 {
		goto ax
	}
	P = cd
	goto J
az:
	aN = 0
	if P < aN {
		A = c
		B = aN
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	ce = m.G1
	if P == 1 {
		goto aA
	}
	cf = 21920
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ce + cf
	d3 = m.G22
	d4 = *(*int32)(unsafe.Add(a, uint32(d3)))
	d5 = m.Env.PyErr_Format(m, d4, ce+45284, b+16)
	a = m.M
	A = c
	B = aN
	goto b
aA:
	cf = 104833
	goto aB
aw:
	cm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < cm {
		goto T
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = cn
	if cn != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(d6)+112))
	s = m.T0[aQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if s == 0 {
		cD = 0
		goto S
	}
	S = m.T0[aQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	if S == 0 {
		cD = 1
		goto S
	}
	co = 0
	d7 = m.T0[aQ].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	d8 = Fn1957(m, d7)
	a = m.M
	if !(co <= d8) {
		aV = co
		aW = l
		aX = S
		aY = s
		goto P
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < cp {
		n = s
		k = S
		goto i
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = cq
	if cq != 0 {
		n = s
		k = S
		goto i
	}
	cr = s
	cs = S
	ct = l
	goto M
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cz {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = cz + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = n
	cA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cA {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = cA + 1
aD:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = k
	ea = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(ea <= aS) {
		*(*int32)(unsafe.Add(a, uint32(f)+8)) = aS + 1
		eb = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(eb+aS<<2))) = q
		i = k
		p = aq
		j = n
		goto q
	}
	ec = m.Env.PyList_Append(m, f, q)
	a = m.M
	cB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cB {
		goto U
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = cC
	if cC != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
U:
	aT = 0
	if ec == aT {
		i = k
		p = aq
		j = n
		goto q
	}
	T = n
	aZ = k
	a0 = q
	a1 = cy
	a2 = aT
	a3 = aT
	goto N
au:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cD
	cG = m.G1
	if s != 0 {
		goto aE
	}
	cH = 21920
aF:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cG + cH
	ee = m.G22
	ef = *(*int32)(unsafe.Add(a, uint32(ee)))
	eg = m.Env.PyErr_Format(m, ef, cG+45284, b+32)
	a = m.M
	A = aU
	B = s
	goto b
aE:
	cH = 104833
	goto aF
}
func Fn2015(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c8, c, b, c9, da, a0, db, dc, dd, s, a1, a2, de, df, t, a3 int32
	var a4, dg, dh, a5, a6, a7, Q, a8, a9, di, az, ba, dj, dk, bb, R int32
	var bc, bd, u, be, bf, dl, dm, e, bg, bh, bi, dn, do, bj, bk, bl int32
	var S, aA, dp, bm, bn, bo, bp, aB, dq, T, U, aC, V, bq, br, aD int32
	var dr, ds, bs, bt, dt, du, dv, aE, bu, dw, dx, bv, W, bw, bx, by int32
	var bz, dy, dz, dA, aF, bA, dB, dC, bB, X, bC, bD, bE, aG, dD, dE int32
	var dF, aH, bF, dG, dH, bG, Y, bH, bI, bJ, bK, bL, C, i, v, w int32
	var j, dI, dJ, bM, dK, aI, bN, aJ, bO, aK, bP, aL, bQ, bR, dL, dM int32
	var dN, x, bS, bT, dO, aM, bU, dP, dQ, bV, Z, bW, bX, aN, d, l int32
	var aO, bY, dR, dS, bZ, b0, aa, b1, dT, b2, aP, b3, b4, D, dU, dV int32
	var dW, dX, aQ, b5, b6, b7, dY, dZ, d0, ab, b8, aR, b9, ca, aS, cb int32
	var E, F, cc, cd, aT, f, ce, cf, d1, aU, n, G, cg, d2, d3, ch int32
	var ci, cj, ck, cl, H, I, ac, cm, cn, ad, co, cp, cq, d4, d5, d6 int32
	var cr, cs, ct, cu, aV, cv, aW, cw, d7, k, d8, d9, aX, aY, cx, cy int32
	var cz, cA, cB, J, y, cC, ea, cD, cE, cF, cG, cH, cI, ae, cJ, cK int32
	var z, A, B, cL, cM, cN, cO, eb, cP, cQ, ec, ed, ee, cR, cS, cT int32
	var cU, cV, af, ag, cW, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, cX, cY, K, L, N, O, P, at, au, av, aw, ax, cZ, c0, o int32
	var p, q, r, c1, c2, c3, c4, c5, c6, g, aZ, ef, c7, ay, h int32
	_, _, _ = dX, d0, ee
	c8 = m.G0
	c = c8 - 48
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch c9 {
	case 0:
		goto V
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	case 4:
		goto Z
	case 5:
		goto aa
	case 6:
		goto ab
	case 7:
		goto ac
	case 8:
		goto ad
	default:
		h = 0
	}
b:
	m.G0 = c + 48
	return h
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1830(m, l0)
	a = m.M
	h = ay
	goto b
a:
	aZ = 0
	ef = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if ef == aZ {
		ay = aZ
		goto d
	}
	c7 = m.G1
	Fn2002(m)
	a = m.M
	Fn1817(m, c7+73330, g, c7+1609)
	a = m.M
	ay = aZ
	goto d
e:
	if r == 0 {
		goto k
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < c1 {
		goto k
	}
	c2 = c1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = c2
	if c2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if q == 0 {
		goto l
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < c3 {
		goto l
	}
	c4 = c3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = c4
	if c4 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	if p == 0 {
		g = o
		goto a
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < c5 {
		g = o
		goto a
	}
	c6 = c5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = c6
	if c6 != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = o
	goto a
x:
	cZ = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < cZ {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	c0 = cZ + -1
	*(*int32)(unsafe.Add(a, uint32(at))) = c0
	if c0 != 0 {
		o = au
		p = av
		q = aw
		r = ax
		goto e
	}
	m.Env.X_Py_Dealloc(m, at)
	a = m.M
	o = au
	p = av
	q = aw
	r = ax
	goto e
f:
	if K == 0 {
		o = L
		p = N
		q = O
		r = P
		goto e
	}
	at = K
	au = L
	av = N
	aw = O
	ax = P
	goto x
y:
	cX = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < cX {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	cY = cX + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = cY
	if cY != 0 {
		K = an
		L = ao
		N = aq
		O = ar
		P = as
		goto f
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
	K = an
	L = ao
	N = aq
	O = ar
	P = as
	goto f
m:
	if aj == 0 {
		K = ah
		L = ai
		N = ak
		O = al
		P = am
		goto f
	}
	an = ah
	ao = ai
	ap = aj
	aq = ak
	ar = al
	as = am
	goto y
g:
	cW = 0
	ah = d
	ai = af
	aj = l
	ak = ag
	al = cW
	am = cW
	goto m
z:
	ah = 0
	ai = cR
	aj = cS
	ak = cT
	al = cU
	am = cV
	goto m
A:
	cN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < cN {
		goto B
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cO
	if cO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	eb = Fn1963(m)
	a = m.M
	if eb != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cM
	cP = m.G1
	if n != 0 {
		goto af
	}
	cQ = 21920
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cP + cQ
	ec = m.G22
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cP+45284, c+32)
	a = m.M
ae:
	cR = aT
	cS = l
	cT = 0
	cU = 0
	cV = n
	goto z
c:
	cL = 0
	cR = z
	cS = A
	cT = B
	cU = cL
	cV = cL
	goto z
C:
	aW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cw = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < cw {
		k = aW
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = cw + 1
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = d7
ah:
	d8 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	d9 = m.G21
	if d8 == d9 {
		goto ai
	}
	cB = c + 44
	J = k
	y = 0
	cC = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = y
	ea = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ea
	cD = 0
	cE = Fn1810(m, J, cB, cC, cD)
	a = m.M
	if y == cD {
		goto n
	}
	cF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cF {
		goto n
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cG
	if cG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	cH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < cH {
		goto D
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = cI
	if cI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
D:
	if cE != 0 {
		goto ak
	}
	z = 400
	A = aV
	B = 0
	goto c
al:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
	Fn1841(m, l0+16)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 3
	h = cr
	goto b
E:
	z = 399
	A = cs
	B = ct
	goto c
F:
	bY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dR = m.G31
	if bY == dR {
		goto am
	}
	dS = m.G32
	if bY != dS {
		goto an
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bZ != 2 {
		D = bZ
		goto G
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(b0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b1 {
		b2 = b0
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = b1 + 1
	dT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = dT
ao:
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if b3 <= 1073741823 {
		ca = b3
		aS = aP
		cb = aa
		goto H
	}
	E = aP
	F = aa
I:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		H = E
		I = F
		goto h
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd == 0 {
		cj = d
		ck = E
		cl = F
		goto J
	}
	H = E
	I = F
h:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = I
	if ac == 0 {
		goto o
	}
	cm = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cm {
		goto o
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = cn
	if cn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
o:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	if ad == 0 {
		goto p
	}
	co = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < co {
		goto p
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cp
	if cp != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
p:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d4 = m.G5
	if cq == d4 {
		cu = aN
		aV = l
		cv = aO
		goto C
	}
	d5 = m.G1
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[33])))
	cr = m.Env.PyNumber_Add(m, cq, d6)
	a = m.M
	if cr != 0 {
		goto al
	}
	cs = l
	ct = 0
	goto E
i:
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto K
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
K:
	dO = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[34])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		bV = aM
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[34])))
	bV = dQ
ap:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Z == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		goto q
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 7
	h = bV
	goto b
aq:
	bQ = m.T0[v].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if bQ != 0 {
		aN = C
		d = bQ
		l = i
		aO = v
		goto F
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		x = i
		goto i
	}
	dL = m.G23
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn1842(m, bR, dM)
	a = m.M
	if dN != 0 {
		goto ar
	}
	z = 397
	A = i
	B = 0
	goto c
L:
	dI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dJ = m.G32
	bM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if dI != dJ {
		goto as
	}
	if bM <= w {
		x = j
		goto i
	}
	dK = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dK+w<<2)))
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bN < 1073741824 {
		aK = aI
		bP = bN
		goto M
	}
	aL = aI
N:
	aN = w + 1
	d = aL
	l = j
	aO = 0
	goto F
j:
	if v != 0 {
		goto aq
	}
	w = C
	j = i
	goto L
ad:
	if l2 != 0 {
		goto at
	}
	g = 404
	goto a
ac:
	if l2 != 0 {
		goto au
	}
	g = 403
	goto a
ab:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aG
	if l2 == aG {
		goto av
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+36))
	dE = *(*int32)(unsafe.Add(a, uint32(b)+32))
	C = dE
	i = bE
	v = dD
	goto j
aa:
	by = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bz
	if l2 != 0 {
		goto aw
	}
	z = 401
	A = by
	B = bz
	goto c
Z:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bt
	if l2 != 0 {
		goto ax
	}
	z = 400
	A = bs
	B = bt
	goto c
Y:
	br = *(*int32)(unsafe.Add(a, uint32(b)+28))
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aD
	if l2 == aD {
		cs = br
		ct = aD
		goto E
	}
	dr = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ds = *(*int32)(unsafe.Add(a, uint32(b)+32))
	cu = ds
	aV = br
	cv = dr
	goto C
O:
	if 1073741823 < aC {
		C = T
		i = U
		v = V
		goto j
	}
	bq = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		C = T
		i = U
		v = V
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	C = T
	i = U
	v = V
	goto j
ay:
	dq = *(*int32)(unsafe.Add(a, uint32(e)))
	T = -1
	U = S
	aC = dq
	V = bm
	goto O
P:
	aB = 0
	an = bn
	ao = bo
	ap = bp
	aq = aB
	ar = aB
	as = aB
	goto y
X:
	if l2 != 0 {
		goto az
	}
	g = 396
	goto a
W:
	if l2 != 0 {
		goto aA
	}
	g = 395
	goto a
V:
	da = m.G5
	if l2 == da {
		goto aB
	}
	a0 = 391
	if l2 == 0 {
		g = a0
		goto a
	}
	db = m.G1
	dc = m.G12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+27013)
	a = m.M
	g = a0
	goto a
aB:
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a1 + 1
aC:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = s
	t = m.Env.PyObject_VectorcallMethod(m, df, c+40, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto Q
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
Q:
	if t == 0 {
		g = 395
		goto a
	}
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[32])))
	a5 = m.Env.PyNumber_Add(m, t, dh)
	a = m.M
	if a5 == 0 {
		bn = 0
		bo = 395
		bp = t
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a6 {
		goto R
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a7
	if a7 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
R:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	h = a5
	goto b
aA:
	di = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[35])))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		bb = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[35])))
	bb = dk
aD:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if R == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bc {
		goto s
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bd
	if bd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	h = bb
	goto b
az:
	u = *(*int32)(unsafe.Add(a, uint32(b)+20))
	be = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = be + 1
aE:
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bf
	dl = m.G1
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = u
	e = m.Env.PyObject_VectorcallMethod(m, dm, c+40, int32(-2147483647), bf)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bg {
		goto S
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bh
	if bh != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
S:
	if e == 0 {
		g = 397
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dn = m.G32
	if bi == dn {
		goto aF
	}
	do = m.G31
	if bi != do {
		goto aG
	}
aF:
	bj = *(*int32)(unsafe.Add(a, uint32(e)))
	if bj <= 1073741823 {
		goto aH
	}
	w = 0
	j = e
	goto L
aG:
	S = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if S != 0 {
		goto aI
	}
	aA = 0
	at = e
	au = 397
	av = aA
	aw = aA
	ax = aA
	goto x
aH:
	bk = bj + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bk
	bl = 0
	T = bl
	U = e
	aC = bk
	V = bl
	goto O
aI:
	dp = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(dp)+112))
	if bm != 0 {
		goto ay
	}
	bn = e
	bo = 397
	bp = S
	goto P
ax:
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dv = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[37])))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		bv = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[37])))
	bv = dx
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = du
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bw {
		goto t
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bx
	if bx != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 5
	h = bv
	goto b
aw:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(b)+32))
	dA = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aF = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[38])))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		bB = aF
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[38])))
	bB = dC
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = dA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = dz
	X = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if X == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bC {
		goto u
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bD
	if bD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 6
	h = bB
	goto b
av:
	z = 402
	A = bE
	B = aG
	goto c
au:
	dF = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[39])))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bF {
		bG = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF + 1
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[39])))
	bG = dH
aL:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Y == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bH = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bH {
		goto v
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bI
	if bI != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 8
	h = bG
	goto b
at:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < bK {
		ay = bJ
		goto d
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK + 1
	ay = bL
	goto d
M:
	*(*int32)(unsafe.Add(a, uint32(aK))) = bP + 1
	aL = aK
	goto N
as:
	if bM <= w {
		x = j
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j+w<<2+16)))
	bO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bO {
		aL = aJ
		goto N
	}
	aK = aJ
	bP = bO
	goto M
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	x = i
	goto i
J:
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	H = ck
	I = cl
	goto h
an:
	aT = 397
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto aM
	}
	af = aT
	ag = 0
	goto g
H:
	*(*int32)(unsafe.Add(a, uint32(aS))) = ca + 1
	E = aS
	F = cb
	goto I
aN:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b8 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < b8 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = b8 + 1
aO:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b9 = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741824 <= b9 {
		E = aR
		F = ab
		goto I
	}
	ca = b9
	aS = aR
	cb = ab
	goto H
G:
	if D < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	dU = m.G1
	dV = m.G22
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+104371, c)
	a = m.M
	af = 397
	ag = 0
	goto g
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b4 == 2 {
		goto aN
	}
	D = b4
	goto G
aP:
	aQ = 0
	b5 = 397
	if D < aQ {
		af = b5
		ag = aQ
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = D
	b6 = m.G1
	if D == 1 {
		goto aQ
	}
	b7 = 21920
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6 + b7
	dY = m.G22
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, b6+45284, c+16)
	a = m.M
	af = b5
	ag = aQ
	goto g
aQ:
	b7 = 104833
	goto aR
aM:
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ce {
		goto T
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cf
	if cf != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
T:
	d1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(d1)+112))
	n = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		cM = 0
		goto A
	}
	G = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if G == 0 {
		cM = 1
		goto A
	}
	cg = 0
	d2 = m.T0[aU].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	d3 = Fn1957(m, d2)
	a = m.M
	if d3 < cg {
		ah = cg
		ai = aT
		aj = l
		ak = f
		al = G
		am = n
		goto m
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ch {
		H = G
		I = n
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ci
	if ci != 0 {
		H = G
		I = n
		goto h
	}
	cj = f
	ck = G
	cl = n
	goto J
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(k)+12))
	cx = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < cx {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(aY))) = cx + 1
aS:
	cy = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < cy {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(aX))) = cy + 1
aT:
	cz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cz {
		goto U
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cA
	if cA != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
U:
	cB = c + 40
	J = aX
	y = aY
	cC = 2
	goto aj
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ae == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cJ {
		goto w
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cK
	if cK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 4
	h = cE
	goto b
af:
	cQ = 104833
	goto ag
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aQ, cs, b, ct, an, ao, aR, cu, cv, q, U, cw, cx, cy, V, aS int32
	var c, ap, aq, aT, F, cz, cA, aU, W, cB, cC, cD, aV, aW, cE, aX int32
	var ar, cF, cG, X, aY, aZ, a0, a1, cH, cI, e, a2, a3, as, cJ, cK int32
	var at, a4, a5, a6, a7, d, a8, w, cL, au, r, cM, a9, av, ba, aw int32
	var bb, cN, o, f, g, bc, cO, ax, cP, G, bd, be, cQ, cR, cS, ay int32
	var bf, bg, Y, bh, bi, az, bj, bk, cT, aA, cU, H, bl, bm, cV, cW int32
	var cX, aB, bn, bo, Z, bp, bq, aC, br, aD, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, cY, aE, cZ, I, bB, bC, c0, c1, c2, bD, aF, s, c3 int32
	var bE, c4, bF, c5, c6, k, aG, bG, bH, c7, c8, x, J, bI, bJ, aH int32
	var aI, bK, bL, t, aa, ab, ac, bM, c9, ad, bN, bO, bP, bQ, bR, K int32
	var aJ, bS, bT, y, bU, ae, bV, bW, bX, bY, bZ, b0, b1, aK, af, L int32
	var da, db, dc, dd, aL, z, de, p, df, b2, dg, b3, dh, di, l, b4 int32
	var b5, dj, dk, N, O, b6, b7, aM, aN, b8, b9, u, ag, ah, P, Q int32
	var ca, cb, R, cc, cd, ce, A, B, h, i, j, ai, cf, cg, C, n int32
	var D, aj, ch, ci, ak, cj, ck, cl, cm, cn, E, S, dl, aO, aP, al int32
	var co, v, am, cp, cq, cr, T int32
	var dm int64
	_, _ = cy, cD
	aQ = 0
	cs = m.G0
	b = cs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aQ
	ct = m.G1
	dm = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = dm
	if l3 == aQ {
		goto t
	}
	an = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if an < 0 {
		goto a
	}
	if an == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto P
	default:
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 28586
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 104833
	cB = m.G12
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, W+104287, b)
	a = m.M
a:
	cr = m.G1
	Fn2089(m, cr+28563, 107, cr+1200)
	a = m.M
	T = 0
e:
	m.G0 = b + 80
	return T
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if am == 0 {
		T = v
		goto e
	}
	cp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cp {
		T = v
		goto e
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cq
	if cq != 0 {
		T = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	T = v
	goto e
v:
	if 1073741823 < aP {
		v = al
		goto f
	}
	co = aP + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = co
	if co != 0 {
		v = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
	v = al
	goto f
R:
	cE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cE)+84))
	if aX&134217728 != 0 {
		goto S
	}
	e = c
	a2 = aX
T:
	if a2&268435456 == 0 {
		d = e
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a3 + 1
U:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = as
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	at = m.Env.PyObject_VectorcallMethod(m, cK, b+56, int32(-2147483647), as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = at
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if at != 0 {
		goto V
	}
	h = e
	i = as
	j = 113
b:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai == 0 {
		C = h
		n = i
		D = j
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cf {
		C = h
		n = i
		D = j
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cg
	if cg != 0 {
		C = h
		n = i
		D = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	C = h
	n = i
	D = j
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aj == 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ch {
		goto h
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ci
	if ci != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		goto i
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < cj {
		goto i
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = ck
	if ck != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	cl = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cl {
		goto j
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cm
	if cm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	cn = m.G1
	Fn2089(m, cn+28563, D, cn+1200)
	a = m.M
	E = C
	S = 0
g:
	dl = *(*int32)(unsafe.Add(a, uint32(E)))
	aO = E
	aP = dl
	al = S
	goto v
W:
	if q == 0 {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
k:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		F = aq
		goto X
	}
	aT = aq + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	F = aT
X:
	cz = m.G9
	if c == cz {
		goto Y
	}
	cA = m.G10
	if c != cA {
		goto R
	}
Y:
	if 1073741823 < F {
		v = c
		goto f
	}
	aU = F + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aO = c
	aP = aU
	al = c
	goto v
t:
	if l2 != 1 {
		goto Q
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aS {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aS + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	c = V
	goto k
u:
	cu = m.G1
	cv = Fn2217(m, l3, l1+l2<<2, b+56, b+52, l2, an, cu+28586)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if cv < 0 {
		goto W
	}
	if l2 != 0 {
		c = q
		goto k
	}
	if q != 0 {
		c = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 28586
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 104833
	cw = m.G12
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, U+104287, b+32)
	a = m.M
	goto a
P:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	goto u
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	if 1073741823 < F {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
ab:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	X = m.Env.PyObject_VectorcallMethod(m, cG, b+56, int32(-2147483647), ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	if X == 0 {
		h = c
		i = ar
		j = 111
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	cH = *(*int32)(unsafe.Add(a, uint32(X)+4))
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+84))
	e = X
	a2 = cI
	goto T
w:
	a8 = b + 60
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cL = *(*int32)(unsafe.Add(a, uint32(w)+92))
	au = cL
ac:
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	if r == 0 {
		goto ad
	}
	cM = m.G5
	if r != cM {
		goto ae
	}
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if a9 != 0 {
		au = a9
		goto ac
	}
	av = 0
	o = av
	f = av
	g = av
af:
	bc = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[43])))
	ax = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[44])))
	cP = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ax, cP)
	a = m.M
	if G == 0 {
		goto ag
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bd + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	bf = G
ai:
	bg = m.Env.PySequence_Contains(m, bf, d)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 <= bg {
		goto aj
	}
	aK = Y
	af = 115
A:
	Fn2065(m, aK)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	da = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn2065(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	db = m.G12
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = Fn2226(m, w, dc)
	a = m.M
	if dd == L {
		A = L
		B = af
		goto c
	}
	aL = m.G1
	Fn2089(m, aL+28563, af, aL+1200)
	a = m.M
	Fn2227(m, w, b+76, b+72, b+68)
	a = m.M
	z = 120
	de = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[45])))
	p = Fn2082(m, de)
	a = m.M
	if p == 0 {
		A = L
		B = z
		goto c
	}
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[46])))
	dg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(dg)+72))
	if b3 == 0 {
		goto ak
	}
	dh = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, p, b2)
	a = m.M
	l = dh
al:
	if l != 0 {
		goto am
	}
	Fn2228(m, w, f, o, g)
	a = m.M
	h = d
	i = p
	j = z
	goto b
V:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	d = at
	goto w
ae:
	ba = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ba + 1
an:
	aw = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
ao:
	cN = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	o = r
	f = aw
	g = cN
	goto af
C:
	aK = 0
	af = b1
	goto A
D:
	b1 = 115
	goto C
ag:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto ap
	}
	cQ = m.G16
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, be, cR)
	a = m.M
	if cS == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	ay = Fn2092(m, ax)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ay
	if ay == 0 {
		goto D
	}
	bf = ay
	goto ai
aj:
	bh = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bh {
		goto E
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bi
	if bi != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bg != 1 {
		goto aq
	}
	az = m.G9
	bj = *(*int32)(unsafe.Add(a, uint32(az)))
	if bj < 1073741824 {
		aD = az
		bs = bj
		goto F
	}
	y = az
G:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+92))
	ae = *(*int32)(unsafe.Add(a, uint32(bU)))
	*(*int32)(unsafe.Add(a, uint32(bU))) = o
	if ae == 0 {
		goto l
	}
	bV = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bV {
		goto l
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bW
	if bW != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bX {
		goto m
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bY
	if bY != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if g == 0 {
		E = d
		S = y
		goto g
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bZ {
		E = d
		S = y
		goto g
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b0
	if b0 != 0 {
		E = d
		S = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	E = d
	S = y
	goto g
H:
	b1 = 117
	goto C
ar:
	if f == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if o == 0 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bv {
		goto o
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bw
	if bw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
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
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	bA = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[43])))
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[45])))
	cZ = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, cY, aE, cZ)
	a = m.M
	if I == bz {
		goto as
	}
	bB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bB {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bB + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	s = I
au:
	c3 = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[46])))
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(c4)+72))
	if bF == 0 {
		goto av
	}
	c5 = m.T0[bF].(func(*base.Module, int32, int32) int32)(m, s, bE)
	a = m.M
	k = c5
aw:
	aG = 121
	if k != 0 {
		goto ax
	}
	h = d
	i = 0
	j = aG
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = bs + 1
	y = aD
	goto G
aq:
	bk = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[43])))
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[47])))
	cU = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cT, aA, cU)
	a = m.M
	if H == 0 {
		goto ay
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bl + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	bn = H
aA:
	bo = m.Env.PySequence_Contains(m, bn, d)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if 0 <= bo {
		goto aB
	}
	aK = Z
	af = 117
	goto A
ay:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aC
	}
	cV = m.G16
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bm, cW)
	a = m.M
	if cX == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	aB = Fn2092(m, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aB
	if aB == 0 {
		goto H
	}
	bn = aB
	goto aA
aB:
	bp = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bp {
		goto I
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bq
	if bq != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if bo != 1 {
		goto ar
	}
	aC = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741824 <= br {
		y = aC
		goto G
	}
	aD = aC
	bs = br
	goto F
as:
	bC = m.Env.PyErr_Occurred(m)
	a = m.M
	if bC == 0 {
		goto J
	}
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.Env.PyErr_GivenExceptionMatches(m, bC, c1)
	a = m.M
	if c2 != 0 {
		goto aD
	}
	bD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
	C = d
	n = bD
	D = 121
	goto d
J:
	aF = Fn2092(m, aE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	if aF != 0 {
		s = aF
		goto au
	}
	C = d
	n = 0
	D = 121
	goto d
aD:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
av:
	c6 = m.Env.PyObject_GetAttr(m, s, bE)
	a = m.M
	k = c6
	goto aw
ax:
	bG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bG {
		goto K
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bH
	if bH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	c7 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c8 = m.G21
	if c7 == c8 {
		goto aE
	}
	t = k
	aa = 0
	ab = -2147483648
	ac = a8
q:
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	c9 = Fn2085(m, t, ac, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ad == bM {
		goto r
	}
	bN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bN {
		goto r
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bO
	if bO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
r:
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bQ {
		goto L
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bR
	if bR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
L:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		h = d
		i = bP
		j = aG
		goto b
	}
	aJ = 0
	Fn2126(m, K, aJ, aJ)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bS {
		goto M
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bT
	if bT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = d
	i = aJ
	j = aG
	goto b
aE:
	x = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	J = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bI {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = bI + 1
aF:
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
aG:
	aH = 1
	aI = b + 56
	bK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bK {
		t = J
		aa = x
		ab = aH
		ac = aI
		goto q
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bL
	if bL != 0 {
		t = J
		aa = x
		ab = aH
		ac = aI
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	t = J
	aa = x
	ab = aH
	ac = aI
	goto q
c:
	Fn2228(m, w, f, o, g)
	a = m.M
	h = d
	i = A
	j = B
	goto b
ak:
	di = m.Env.PyObject_GetAttr(m, p, b2)
	a = m.M
	l = di
	goto al
am:
	b4 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < b4 {
		goto N
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = b5
	if b5 != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
N:
	dj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	dk = m.G21
	if dj == dk {
		goto aH
	}
	u = l
	ag = a8
	ah = -2147483648
	P = 0
s:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = Fn2085(m, u, ag, ah)
	a = m.M
	Fn2065(m, P)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ca {
		goto O
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cb
	if cb != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
O:
	R = 0
	if Q == R {
		A = R
		B = z
		goto c
	}
	cc = 0
	Fn2126(m, Q, cc, cc)
	a = m.M
	cd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cd {
		A = R
		B = z
		goto c
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ce
	if ce != 0 {
		A = R
		B = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	A = R
	B = z
	goto c
aH:
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(l)+12))
	b6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b6 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = b6 + 1
aI:
	b7 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b7 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = b7 + 1
aJ:
	aM = 1
	aN = b + 56
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		u = N
		ag = aN
		ah = aM
		P = O
		goto s
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		u = N
		ag = aN
		ah = aM
		P = O
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	u = N
	ag = aN
	ah = aM
	P = O
	goto s
}
func Fn2896(m *base.Module, l0 int32) int32 {
	a := m.M
	var ce, b, cf, aE, cg, ch, ci, aF, aG, J, X, aH, aI, aJ, aK, aL int32
	var aM, Y, cj, ck, cl, cm, Z, aN, aa, aO, cn, aP, ab, co, aQ, cp int32
	var aR, aS, aT, aU, ac, aV, aW, ad, K, ae, af, aX, cq, aY, aZ, L int32
	var cr, N, cs, a0, ag, ct, cu, cv, a1, cw, cx, ah, cy, cz, cA, cB int32
	var ai, cC, cD, a2, cE, cF, v, cG, cH, cI, a3, aj, cJ, i, cK, cL int32
	var l, a4, cM, a5, w, cN, cO, cP, a6, a7, a8, a9, n, cQ, cR, cS int32
	var cT, cU, x, D, cV, cW, cX, ak, ba, y, cY, cZ, c0, bb, bc, bd int32
	var be, bf, al, c1, c2, c3, c4, z, bg, bh, c5, c6, c7, bi, bj, o int32
	var p, A, bk, bl, bm, bn, bo, e, c, c8, c9, da, db, dc, E, F int32
	var dd, O, bp, de, P, am, G, an, ao, ap, df, dg, dh, di, dj, bq int32
	var br, aq, bs, dk, Q, bt, h, ar, q, bu, g, bv, bw, as, bx, by int32
	var bz, bA, bB, bC, dl, dm, bD, bE, bF, B, d, C, R, bG, bH, bI int32
	var bJ, bK, bL, dn, r, S, bM, bN, do, j, bO, dp, T, at, H, au int32
	var av, aw, dq, bP, bQ, I, ax, dr, ay, bR, bS, bT, s, ds, dt, bU int32
	var az, aA, du, k, U, aB, V, bV, bW, aC, t, bX, bY, bZ, b0, b1 int32
	var dv, dw, b2, dx, b3, b4, f, dy, dz, b5, u, dA, b6, b7, b8, b9 int32
	var ca, dB, W, dC, cb, cc, dD, dE, cd, aD int32
	var dF, dG, dH, dI, dJ, dK, dL, dM, dN, dO, dP int64
	_, _, _ = cn, dm, dA
	ce = m.G0
	b = ce - 240
	m.G0 = b
	cf = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[48])))
	if aE == 0 {
		goto B
	}
	if aE != l0 {
		goto C
	}
	aD = 0
m:
	m.G0 = b + 240
	return aD
B:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aF {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aF + 1
D:
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[48]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[49]))) = J
	X = 0
	if J != 0 {
		goto E
	}
	e = X
	c = 1
a:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[48])))
	if c9 == 0 {
		goto F
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[49])))
	if e^1|base.B2i32(db == 0) != 0 {
		goto c
	}
	dc = m.G1
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[50])))
	if F == 0 {
		goto f
	}
	dd = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[51])))
	if O < 1 {
		goto n
	}
	bp = O + -1
	de = *(*int32)(unsafe.Add(a, uint32(F+bp<<3)+4))
	if de < c {
		goto f
	}
	if O == 1 {
		goto n
	}
	P = 0
	am = bp
G:
	G = int32(uint32(am-P)>>1) + P
	an = *(*int32)(unsafe.Add(a, uint32(F+G<<3)+4))
	if c < an {
		ao = P
		ap = G
		goto H
	}
	if c <= an {
		aq = G
		goto I
	}
	ao = G + 1
	ap = am
H:
	if ao < ap {
		P = ao
		am = ap
		goto G
	}
	bq = G
	br = an
J:
	aq = bq + base.B2i32(br < c)
I:
	if O <= aq {
		goto f
	}
	bs = F + aq<<3
	dk = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if dk != c {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bs)))
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		f = Q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt + 1
	f = Q
b:
	dy = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[49])))
	b5 = 0
	u = m.Env.PyFrame_New(m, E, f, dz, b5)
	a = m.M
	if u == b5 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = c
	dA = m.Env.PyTraceBack_Here(m, u)
	a = m.M
K:
	b6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < b6 {
		goto o
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = b7
	if b7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if u == 0 {
		goto c
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b8 {
		goto c
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b9
	if b9 != 0 {
		goto c
	}
	ca = u
L:
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
c:
	dB = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[48])))
	if W == 0 {
		goto d
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[48]))) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cb {
		goto d
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = cc
	if cc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
d:
	dD = m.G1
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[48])))
	if dE != 0 {
		goto M
	}
	cd = -1
N:
	aD = cd
	goto m
C:
	cg = m.G1
	ch = m.G6
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+98774)
	a = m.M
	aD = -1
	goto m
E:
	aH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aH {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aH + 1
O:
	aI = m.G1
	aJ = m.Env.PyImport_AddModuleRef(m, aI+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[52]))) = aJ
	if aJ == 0 {
		e = X
		c = 1
		goto a
	}
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[53]))) = aL
	if aL == 0 {
		e = X
		c = 1
		goto a
	}
	aM = 0
	Y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[48])))
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[52])))
	cl = m.Env.PyObject_SetAttrString(m, cj, Y+84169, ck)
	a = m.M
	if !(aM <= cl) {
		e = aM
		c = 1
		goto a
	}
	cm = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cm)))
	if Z&-65536 == 51314688 {
		goto P
	}
	aN = 16
	*(*int32)(unsafe.Add(a, uint32(b+aN))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+20))) = int32(uint32(Z)>>(uint(aN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa + 6732
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 46433
	aO = b + 32
	cn = m.Env.PyOS_snprintf(m, aO, int32(200), aa+68343, b)
	a = m.M
	aP = 1
	ab = 0
	co = m.Env.PyErr_WarnEx(m, ab, aO, aP)
	a = m.M
	if co < ab {
		e = ab
		c = aP
		goto a
	}
P:
	aQ = 0
	cp = m.G1
	aR = m.Env.PyTuple_New(m, aQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[54]))) = aR
	if aR == 0 {
		e = aQ
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+104833, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[55]))) = aU
	if aU == 0 {
		e = aS
		c = 1
		goto a
	}
	ac = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+104833, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[56]))) = aW
	if aW == ac {
		e = ac
		c = 1
		goto a
	}
	ad = 0
	K = ad
	ae = ad
	af = ad
Q:
	aX = m.G1
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aX+289232+K))))
	aY = cq & 31
	aZ = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aX+289328+ae, aY, aZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L
	if L == aZ {
		N = L
		goto p
	}
	if uint32(af) < 4 {
		N = L
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, b+32)
	a = m.M
	cr = *(*int32)(unsafe.Add(a, uint32(b)+32))
	N = cr
p:
	if N == 0 {
		goto q
	}
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(cs+900244+K+28))) = N
	a0 = af + 1
	if a0 != 22 {
		K = K + 4
		ae = ae + aY
		af = a0
		goto Q
	}
	ag = 28
R:
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct+900244+ag)))
	cv = m.Env.PyObject_Hash(m, cu)
	a = m.M
	if cv == -1 {
		goto q
	}
	a1 = ag + 4
	if a1 != 116 {
		ag = a1
		goto R
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[57])))
	if cx == 0 {
		goto S
	}
	ah = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[58])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[59])))
	cB = m.Env.PyObject_SetAttr(m, cy, cz, cA)
	a = m.M
	if cB < 0 {
		goto e
	}
S:
	ai = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ai == 0 {
		goto e
	}
	cC = m.G1
	cD = m.Env.PyDict_GetItemString(m, ai, cC+6732)
	a = m.M
	if cD != 0 {
		goto T
	}
	a2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[48])))
	cF = m.Env.PyDict_SetItemString(m, ai, a2+6732, cE)
	a = m.M
	if cF < 0 {
		goto e
	}
T:
	v = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	dF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	a3 = m.Env.PyTuple_FromArray(m, b+32, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[65]))) = a3
	if a3 == 0 {
		goto e
	}
	aj = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	i = 1
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[67])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[68])))
	l = Fn2897(m, cK, b+32, i, cL)
	a = m.M
	if l != 0 {
		goto U
	}
	e = i
	c = 15
	goto a
q:
	e = 0
	c = 1
	goto a
e:
	bo = 1
	e = bo
	c = bo
	goto a
U:
	a4 = 15
	cM = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[66])))
	w = Fn2898(m, l, a5)
	a = m.M
	if w != 0 {
		goto V
	}
	o = a4
	p = 0
	A = l
g:
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
r:
	if p == 0 {
		e = i
		c = o
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		e = i
		c = o
		goto a
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		e = i
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = i
	c = o
	goto a
V:
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[49])))
	cP = m.Env.PyDict_SetItem(m, cO, a5, w)
	a = m.M
	if cP < 0 {
		o = a4
		p = w
		A = l
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto s
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto t
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	n = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	dH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dI
	cR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70])))
	x = Fn2897(m, cT, b+32, 7, cU)
	a = m.M
	if x == 0 {
		e = i
		c = 16
		goto a
	}
	D = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	dJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dK
	cW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	ak = 0
W:
	ba = *(*int32)(unsafe.Add(a, uint32(b+32+ak)))
	y = Fn2898(m, x, ba)
	a = m.M
	if y == 0 {
		goto u
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[49])))
	c0 = m.Env.PyDict_SetItem(m, cZ, ba, y)
	a = m.M
	if c0 < 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
v:
	bd = ak + 4
	if bd != 28 {
		ak = bd
		goto W
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	al = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[49])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	c3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[65])))
	c4 = m.Env.PyDict_SetItem(m, c1, c2, c3)
	a = m.M
	if 0 <= c4 {
		goto X
	}
	e = i
	c = 26
	goto a
u:
	o = 16
	p = y
	A = x
	goto g
X:
	z = m.Env.PyDict_New(m)
	a = m.M
	if z == 0 {
		goto e
	}
	bg = 0
	bh = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[49])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[72])))
	c7 = m.Env.PyDict_SetItem(m, c5, c6, z)
	a = m.M
	if !(bg <= c7) {
		o = 1
		p = bg
		A = z
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
f:
	h = *(*int32)(unsafe.Add(a, uint32(E)+88))
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = ar
	if h == ar {
		goto Y
	}
	q = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bu + 1
Z:
	g = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if g == 0 {
		goto x
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bv {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bv + 1
x:
	bw = m.G1
	as = m.Env.PyCode_NewEmpty(m, bw+2678, bw+6727, c)
	a = m.M
	if as != 0 {
		goto aa
	}
	bx = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if g == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bC
	if bC == 0 {
		ca = g
		goto L
	}
	goto c
n:
	dj = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bq = 0
	br = dj
	goto J
F:
	df = m.Env.PyErr_Occurred(m)
	a = m.M
	if df != 0 {
		goto d
	}
	dg = m.G1
	dh = m.G3
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	m.Env.PyErr_SetString(m, di, dg+6727)
	a = m.M
	goto d
h:
	R = *(*int32)(unsafe.Add(a, uint32(E)+88))
	*(*int32)(unsafe.Add(a, uint32(E)+88)) = h
	if R == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	if C == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	dn = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[50])))
	if r != 0 {
		goto ab
	}
	S = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if S == 0 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = d
	bM = m.G1
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[50]))) = S
	*(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[51]))) = 274877906945
	bN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bN {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bN + 1
	f = d
	goto b
Y:
	bD = 0
	bE = m.G1
	bF = m.Env.PyCode_NewEmpty(m, bE+2678, bE+6727, c)
	a = m.M
	if bF == bD {
		goto c
	}
	B = bD
	d = bF
	C = ar
	goto h
aa:
	dl = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if dl == g {
		B = g
		d = as
		C = q
		goto h
	}
	dm = m.Env.PyException_SetTraceback(m, h, g)
	a = m.M
	B = g
	d = as
	C = q
	goto h
ab:
	do = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[51])))
	if j < 1 {
		goto A
	}
	bO = j + -1
	dp = *(*int32)(unsafe.Add(a, uint32(r+bO<<3)+4))
	if dp < c {
		s = j
		goto l
	}
	if j == 1 {
		goto A
	}
	T = 0
	at = bO
ac:
	H = int32(uint32(at-T)>>1) + T
	au = *(*int32)(unsafe.Add(a, uint32(r+H<<3)+4))
	if c < au {
		av = T
		aw = H
		goto ad
	}
	if c <= au {
		I = H
		goto ae
	}
	av = H + 1
	aw = at
ad:
	if av < aw {
		T = av
		at = aw
		goto ac
	}
	bP = H
	bQ = au
af:
	I = bP + base.B2i32(bQ < c)
ae:
	if j <= I {
		s = I
		goto l
	}
	ax = r + I<<3
	dr = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if dr != c {
		s = I
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = d
	bR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bR {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bR + 1
ag:
	bS = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bS {
		f = d
		goto b
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(ay))) = bT
	if bT != 0 {
		f = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
	f = d
	goto b
l:
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[73])))
	if j != dt {
		k = j
		U = r
		goto ah
	}
	bU = j + 64
	az = m.Env.PyMem_Realloc(m, r, bU<<3)
	a = m.M
	if az == 0 {
		f = d
		goto b
	}
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[73]))) = bU
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[50]))) = az
	du = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[51])))
	k = du
	U = az
ah:
	if k <= s {
		b2 = k
		goto ai
	}
	aB = (k - s) & 3
	if aB == 0 {
		aC = k
		goto aj
	}
	V = k<<3 + U + -8
	bV = aB
ak:
	dL = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(V+8))) = dL
	bW = bV + -1
	if bW != 0 {
		V = V + -8
		bV = bW
		goto ak
	}
	aC = k - aB
aj:
	if 4294967292 < uint32(s-k) {
		goto al
	}
	t = aC<<3 + U + -32
	bX = aC
am:
	bY = t + 24
	dM = *(*int64)(unsafe.Add(a, uint32(bY)))
	*(*int64)(unsafe.Add(a, uint32(t+32))) = dM
	bZ = t + 16
	dN = *(*int64)(unsafe.Add(a, uint32(bZ)))
	b0 = t + 8
	dO = *(*int64)(unsafe.Add(a, uint32(b0)))
	*(*int64)(unsafe.Add(a, uint32(bZ))) = dO
	*(*int64)(unsafe.Add(a, uint32(bY))) = dN
	dP = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(b0))) = dP
	b1 = bX + -4
	if s < b1 {
		t = t + -32
		bX = b1
		goto am
	}
al:
	dv = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[51])))
	b2 = dw
ai:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[51]))) = b2 + 1
	b3 = U + s<<3
	*(*int32)(unsafe.Add(a, uint32(b3))) = d
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = c
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < b4 {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = b4 + 1
	f = d
	goto b
A:
	dq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bP = 0
	bQ = dq
	goto af
M:
	cd = 0
	goto N
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aw, ck, b, cl, ad, ae, ax, cm, cn, k, P, co, cp, cq, Q, ay int32
	var h, az, cr, af, cs, A, aA, R, ct, cu, cv, aB, aC, aD, cw, cx int32
	var cy, aE, g, cz, aF, cA, aG, cB, cC, w, cD, cE, ag, ah, aH, aI int32
	var aJ, aK, aL, B, x, aM, cF, cG, aN, c, aO, aP, aQ, aR, aS, aT int32
	var cH, aU, cI, aV, cJ, cK, f, aW, cL, ai, cM, C, aX, aY, cN, cO int32
	var cP, aZ, a0, l, a1, a2, a3, a4, cQ, aj, cR, D, a5, a6, cS, cT int32
	var cU, a7, a8, a9, n, ba, bb, bc, bd, be, S, bf, bg, bh, bi, cV int32
	var cW, T, ak, bj, bk, cX, bl, cY, al, cZ, E, bm, bn, c0, c1, c2 int32
	var c3, c4, bo, bp, am, F, c5, bq, c6, br, c7, d, bs, c8, c9, G int32
	var H, bt, bu, an, ao, bv, bw, i, o, U, V, ap, W, bx, by, bz int32
	var bA, bB, bC, p, bD, bE, da, db, bF, aq, bG, bH, dc, bI, dd, ar int32
	var de, I, bJ, bK, df, dg, dh, di, dj, bL, J, dk, bM, dl, bN, dm int32
	var e, bO, dn, do, K, L, bP, bQ, as, at, bR, bS, j, q, X, Y int32
	var au, Z, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, r int32
	var s, t, b6, b7, av, aa, b8, b9, ca, N, y, u, v, ab, cb, cc int32
	var cd, ce, cf, cg, z, ac, ch, ci, cj, O int32
	var dp int64
	_, _ = cq, cv
	aw = 0
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	cl = m.G1
	dp = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dp
	if l3 == aw {
		goto y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto b
	}
	if ad == 0 {
		goto y
	}
	switch l2 {
	case 0:
		goto z
	case 1:
		goto T
	default:
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 48736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 104833
	ct = m.G12
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, R+104287, b)
	a = m.M
b:
	cj = m.G1
	Fn3081(m, cj+48454, 1028, cj+843)
	a = m.M
	O = 0
c:
	m.G0 = b + 80
	return O
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		O = z
		goto c
	}
	ch = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ch {
		O = z
		goto c
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ci
	if ci != 0 {
		O = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	O = z
	goto c
d:
	cb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < cb {
		goto A
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = cc
	if cc != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
A:
	if u == 0 {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < cd {
		goto j
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ce
	if ce != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cf {
		goto k
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cg
	if cg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	z = ab
	goto i
B:
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < b8 {
		goto C
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = b9
	if b9 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
C:
	ca = m.G1
	Fn3081(m, ca+48454, b7, ca+843)
	a = m.M
	N = 0
	if av == N {
		z = N
		goto i
	}
	y = av
	u = N
	v = N
	ab = N
	goto d
a:
	b6 = m.G1
	Fn3081(m, b6+48454, t, b6+843)
	a = m.M
	y = c
	u = r
	v = s
	ab = 0
	goto d
D:
	r = 0
	s = b4
	t = b5
	goto a
e:
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bD + 1
V:
	bE = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	db = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bF = 0
	aq = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), bF)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bG {
		goto E
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bH
	if bH != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if aq != 0 {
		goto W
	}
	r = p
	s = bF
	t = 1040
	goto a
f:
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bs {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bs + 1
X:
	c8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c9 = m.G21
	if c8 == c9 {
		goto Y
	}
	i = 0
	o = d
	U = b + 68
	V = -2147483648
l:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	W = Fn3071(m, o, U, V, ap)
	a = m.M
	if i == ap {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		goto F
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	if W != 0 {
		goto Z
	}
	r = d
	s = 0
	t = 1039
	goto a
n:
	c5 = m.G5
	bq = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < bq {
		d = F
		goto f
	}
	c6 = m.G5
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = br
	if br != 0 {
		d = F
		goto f
	}
	c7 = m.G5
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
	d = F
	goto f
aa:
	bp = m.G1
	Fn3081(m, bp+48454, 1035, bp+843)
	a = m.M
	am = 0
	y = c
	u = am
	v = am
	ab = am
	goto d
g:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bh + 1
ab:
	bi = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	T = 0
	ak = m.Env.PyObject_VectorcallMethod(m, cW, b+64, int32(-2147483646), T)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if ak != 0 {
		goto ac
	}
	b4 = T
	b5 = 1036
	goto D
o:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	if S == 0 {
		goto aa
	}
	b7 = 1035
	av = c
	aa = S
	goto B
p:
	ba = Fn3264(m, f, n)
	a = m.M
	if ba < 0 {
		S = n
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto I
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
I:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		goto J
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if ba != 0 {
		goto g
	}
	p = 0
	goto e
h:
	S = 0
	goto o
q:
	a1 = Fn3264(m, f, l)
	a = m.M
	if a1 < 0 {
		S = l
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto K
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
K:
	if a1 != 0 {
		goto ad
	}
	a4 = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[75])))
	aj = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[82])))
	cR = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, aj, cR)
	a = m.M
	if D == 0 {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		n = D
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a5 + 1
	n = D
	goto p
r:
	a0 = m.G1
	Fn3081(m, a0+48454, 1033, a0+843)
	a = m.M
	z = 0
	goto i
s:
	cz = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[77])))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aG == 0 {
		goto af
	}
	cB = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, h, aF)
	a = m.M
	w = cB
ag:
	if w != 0 {
		goto ah
	}
	b7 = 1033
	av = 0
	aa = g
	goto B
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto aj
	}
	cw = m.G16
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aD, cx)
	a = m.M
	if cy == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aE = Fn3084(m, af)
	a = m.M
	if aE == 0 {
		goto r
	}
	g = aE
	goto s
ak:
	if k == 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto b
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
t:
	az = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[75])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[76])))
	cs = *(*int32)(unsafe.Add(a, uint32(af)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cr, af, cs)
	a = m.M
	if A == 0 {
		goto ai
	}
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		g = A
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aA + 1
	g = A
	goto s
y:
	if l2 != 1 {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ay + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	h = Q
	goto t
z:
	cm = m.G1
	cn = Fn3189(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cm+48736)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if cn < 0 {
		goto ak
	}
	if l2 != 0 {
		h = k
		goto t
	}
	if k != 0 {
		h = k
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 48736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 104833
	co = m.G12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, P+104287, b+32)
	a = m.M
	goto b
T:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto z
af:
	cC = m.Env.PyObject_GetAttr(m, h, aF)
	a = m.M
	w = cC
	goto ag
ah:
	cD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cE = m.G21
	if cD == cE {
		goto an
	}
	aL = b + 68
	B = g
	x = 0
	aM = -2147483646
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	aN = 0
	c = Fn3071(m, B, aL, aM, aN)
	a = m.M
	if x == aN {
		goto u
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto L
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
L:
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto M
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
M:
	if c == 0 {
		goto r
	}
	cH = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[83])))
	cI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if aV == 0 {
		goto ap
	}
	cJ = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, h, aU)
	a = m.M
	f = cJ
aq:
	if f != 0 {
		goto ar
	}
	b4 = 0
	b5 = 1035
	goto D
an:
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH + 1
as:
	aI = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aI + 1
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto N
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	aL = b + 64
	B = ag
	x = ah
	aM = 3
	goto ao
ap:
	cK = m.Env.PyObject_GetAttr(m, h, aU)
	a = m.M
	f = cK
	goto aq
ar:
	aW = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[75])))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[84])))
	cM = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cL, ai, cM)
	a = m.M
	if C == 0 {
		goto au
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		l = C
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aX + 1
	l = C
	goto q
au:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto av
	}
	cN = m.G16
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aY, cO)
	a = m.M
	if cP == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn3084(m, ai)
	a = m.M
	if aZ != 0 {
		l = aZ
		goto q
	}
	goto h
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto g
ae:
	a6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a6 == 0 {
		goto aw
	}
	cS = m.G16
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, a6, cT)
	a = m.M
	if cU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a7 = Fn3084(m, aj)
	a = m.M
	if a7 != 0 {
		n = a7
		goto p
	}
	goto h
ac:
	cX = m.G5
	if ak != cX {
		d = ak
		goto f
	}
	bl = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[75])))
	al = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[85])))
	cZ = *(*int32)(unsafe.Add(a, uint32(al)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cY, al, cZ)
	a = m.M
	if E == 0 {
		goto ax
	}
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		F = E
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bm + 1
	F = E
	goto n
ax:
	bn = m.Env.PyErr_Occurred(m)
	a = m.M
	if bn == 0 {
		goto O
	}
	c0 = m.G16
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = m.G5
	c3 = m.Env.PyErr_GivenExceptionMatches(m, bn, c1)
	a = m.M
	if c3 != 0 {
		goto ay
	}
	r = c2
	s = T
	t = 1038
	goto a
O:
	c4 = m.G5
	bo = Fn3084(m, al)
	a = m.M
	if bo != 0 {
		F = bo
		goto n
	}
	r = c4
	s = T
	t = 1038
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto O
Y:
	G = *(*int32)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bt + 1
az:
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bu + 1
aA:
	an = 1
	ao = b + 64
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		i = H
		o = G
		U = ao
		V = an
		goto l
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		i = H
		o = G
		U = ao
		V = an
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = H
	o = G
	U = ao
	V = an
	goto l
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bB {
		p = d
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bC
	if bC != 0 {
		p = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	p = d
	goto e
W:
	dc = m.G5
	if aq != dc {
		e = aq
		goto v
	}
	bI = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[75])))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[85])))
	de = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	I = m.Env.X_PyDict_GetItem_KnownHash(m, dd, ar, de)
	a = m.M
	if I == 0 {
		goto aB
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		J = I
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ + 1
	J = I
P:
	dk = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < bM {
		e = J
		goto v
	}
	dl = m.G5
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = bN
	if bN != 0 {
		e = J
		goto v
	}
	dm = m.G5
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
	e = J
v:
	bO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bO {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bO + 1
aC:
	dn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	do = m.G21
	if dn == do {
		goto aD
	}
	j = 0
	q = e
	X = b + 68
	Y = -2147483648
w:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	Z = Fn3071(m, q, X, Y, au)
	a = m.M
	if j == au {
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bT {
		goto x
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bU
	if bU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bV {
		goto Q
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bW
	if bW != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
Q:
	if Z != 0 {
		goto aE
	}
	r = p
	s = e
	t = 1043
	goto a
R:
	r = p
	s = b3
	t = 1042
	goto a
aB:
	bK = m.Env.PyErr_Occurred(m)
	a = m.M
	if bK == 0 {
		goto aF
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.G5
	di = m.Env.PyErr_GivenExceptionMatches(m, bK, dg)
	a = m.M
	if di == 0 {
		b3 = dh
		goto R
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aF:
	dj = m.G5
	bL = Fn3084(m, ar)
	a = m.M
	if bL == 0 {
		b3 = dj
		goto R
	}
	J = bL
	goto P
aD:
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bP {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bP + 1
aG:
	bQ = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bQ {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bQ + 1
aH:
	as = 1
	at = b + 64
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bR {
		j = L
		q = K
		X = at
		Y = as
		goto w
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bS
	if bS != 0 {
		j = L
		q = K
		X = at
		Y = as
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = L
	q = K
	X = at
	Y = as
	goto w
aE:
	bX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bX {
		goto S
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bY
	if bY != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
S:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		b2 = bZ
		goto aI
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	b2 = b1
aI:
	y = c
	u = p
	v = e
	ab = b2
	goto d
}
func Fn3434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, b5, b, b6, V, W, ag, b7, b8, o, F, b9, ca, cb, G, ah int32
	var g, X, cc, ai, cd, aj, ce, H, cf, cg, ch, ak, al, ci, k, cj int32
	var am, an, p, ck, ao, ap, aq, c, cl, ar, as, q, at, au, av, I int32
	var cm, r, aw, cn, J, Y, ax, ay, az, aA, C, v, aB, aC, aD, D int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, K, co, Z, s, cp, aN, aa int32
	var aO, ab, aP, cq, t, d, e, cr, aQ, cs, aR, ct, cu, f, L, cv int32
	var cw, cx, cy, aS, aT, aU, aV, cz, aW, cA, aX, cB, cC, h, aY, aZ int32
	var a0, cD, cE, N, a1, ac, a2, a3, a4, a5, a6, O, a7, a8, a9, ba int32
	var bb, bc, cF, bd, cG, be, cH, bf, bg, w, bh, x, l, y, z, cI int32
	var bi, cJ, cK, cL, bj, cM, cN, cO, cP, i, bk, bl, bm, bn, cQ, cR int32
	var cS, cT, cU, ad, bo, bp, cV, P, u, bq, Q, br, bs, bt, bu, bv int32
	var bw, bx, by, bz, bA, bB, bC, bD, R, bE, bF, bG, bH, bI, bJ, cW int32
	var cX, bK, cY, cZ, c0, c1, A, bL, bM, bN, bO, bP, c2, c3, ae, bQ int32
	var bR, c4, c5, j, S, bS, bT, n, T, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, B, U, b2, b3, b4, E int32
	var c6 int64
	_, _ = cb, ch
	af = 0
	b5 = m.G0
	b = b5 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = af
	b6 = m.G1
	c6 = *(*int64)(unsafe.Add(a, uint32(b6)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c6
	if l3 == af {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto b
	}
	if V == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 40778
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104833
	cf = m.G12
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, H+104287, b)
	a = m.M
b:
	b4 = m.G1
	Fn3370(m, b4+40716, 94, b4+2398)
	a = m.M
	E = 0
e:
	m.G0 = b + 80
	return E
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	if k != 0 {
		goto W
	}
	n = 0
f:
	T = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if T == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bW {
		goto i
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bX
	if bX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	bY = m.G1
	Fn3370(m, bY+40716, 103, bY+2398)
	a = m.M
	B = 0
D:
	U = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if U == 0 {
		E = B
		goto e
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		E = B
		goto e
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b3
	if b3 != 0 {
		E = B
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	E = B
	goto e
X:
	ci = m.Env.PyObject_GetAttr(m, g, ai)
	a = m.M
	k = ci
	goto C
Y:
	if o == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	cc = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[87])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aj == X {
		goto X
	}
	ce = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, g, ai)
	a = m.M
	k = ce
	goto C
A:
	if l2 != 1 {
		goto V
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto j
B:
	b7 = m.G1
	b8 = Fn3425(m, l3, l1+l2<<2, b+56, b+52, l2, V, b7+40778)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b8 < 0 {
		goto Y
	}
	if l2 != 0 {
		g = o
		goto j
	}
	if o != 0 {
		g = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 40778
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 104833
	b9 = m.G12
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+104287, b+32)
	a = m.M
	goto b
U:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = W
	goto B
c:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < b0 {
		B = bZ
		goto D
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 + 1
	B = b1
	goto D
W:
	cj = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+4))
	an = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[88])))
	p = m.Env.X_PyType_Lookup(m, am, an)
	a = m.M
	if p == 0 {
		goto ab
	}
	ck = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(ck)+136))
	if ao != 0 {
		goto ac
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		c = p
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ap + 1
	c = p
E:
	cl = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(k)+4))
	as = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[89])))
	q = m.Env.X_PyType_Lookup(m, ar, as)
	a = m.M
	if q == 0 {
		goto ad
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+136))
	if au != 0 {
		goto ae
	}
	av = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	r = q
	aw = at
ag:
	cn = m.G21
	if aw == cn {
		goto ah
	}
	C = r
	v = 0
	aB = b + 60
	aC = -2147483648
ai:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	D = Fn3384(m, C, aB, aC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	if v == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto F
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
F:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aI
	if D == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aJ {
		goto G
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aK
	if aK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aL {
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aM
	if aM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	K = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	co = *(*int32)(unsafe.Add(a, uint32(K)+92))
	Z = co
aj:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if s == 0 {
		goto ak
	}
	cp = m.G5
	if s != cp {
		goto al
	}
ak:
	aN = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aN != 0 {
		Z = aN
		goto aj
	}
	aa = 0
	t = aa
	d = aa
	e = aa
g:
	cr = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[90])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if aR == 0 {
		goto am
	}
	ct = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	f = ct
an:
	L = 104
	if f == 0 {
		w = L
		goto d
	}
	cv = m.G9
	if f == cv {
		goto I
	}
	cw = m.G10
	if f == cw {
		goto I
	}
	cx = m.G5
	if f != cx {
		goto ao
	}
I:
	cy = m.G9
	aT = base.B2i32(f == cy)
ap:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto J
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	if aT == 0 {
		goto aq
	}
	cz = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[87])))
	cA = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if aX == 0 {
		goto ar
	}
	cB = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	h = cB
as:
	aY = 105
	if h == 0 {
		w = aY
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + 1
at:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	N = m.Env.PyObject_VectorcallMethod(m, cE, b+56, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto m
	}
	ac = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	if ac != 0 {
		a3 = ac
		goto au
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2
au:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if N == 0 {
		w = aY
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a5 {
		goto g
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a6
	if a6 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto g
a:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		n = j
		goto f
	}
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		n = j
		goto f
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		n = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	n = j
	goto f
n:
	j = 0
	goto a
ab:
	c4 = m.G4
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.Env.PyErr_SetObject(m, c5, an)
	a = m.M
	goto n
ac:
	aq = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, p, k, am)
	a = m.M
	if aq == 0 {
		goto n
	}
	c = aq
	goto E
l:
	ae = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		j = ae
		goto a
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		j = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = ae
	goto a
ad:
	c2 = m.G4
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	m.Env.PyErr_SetObject(m, c3, as)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto l
ae:
	I = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, q, k, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	if I == 0 {
		goto l
	}
	cm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	r = I
	aw = cm
	goto ag
ah:
	J = *(*int32)(unsafe.Add(a, uint32(r)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
av:
	ay = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ay {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ay + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto K
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	C = J
	v = Y
	aB = b + 56
	aC = 1
	goto ai
al:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
ax:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aP {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aP + 1
ay:
	cq = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	t = s
	d = cq
	e = ab
	goto g
L:
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
	goto c
o:
	bL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bL {
		goto M
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bM
	if bM != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	if A == 0 {
		goto n
	}
	bN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bN {
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bO
	if bO != 0 {
		goto c
	}
	bP = A
	goto L
az:
	cW = m.G1
	cX = m.Env.Py_EnterRecursiveCall(m, cW+11065)
	a = m.M
	if cX != 0 {
		goto N
	}
	bK = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bK != 0 {
		A = bK
		goto o
	}
	cY = m.Env.PyErr_Occurred(m)
	a = m.M
	if cY != 0 {
		goto N
	}
	cZ = m.G1
	c0 = m.G19
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	m.Env.PyErr_SetString(m, c1, cZ+43629)
	a = m.M
N:
	A = 0
	goto o
d:
	bh = m.G1
	Fn3370(m, bh+40716, w, bh+2398)
	a = m.M
	Fn3371(m, K, b+76, b+68, b+72)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = y
	z = m.Env.PyTuple_FromArray(m, b+56, int32(3))
	a = m.M
	if z == 0 {
		u = l
		goto p
	}
	cI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+64))
	if bi != 0 {
		goto aA
	}
	cJ = m.Env.PyObject_Call(m, c, z, int32(0))
	a = m.M
	i = cJ
O:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto P
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto Q
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
Q:
	if i == 0 {
		u = l
		goto p
	}
	cQ = m.G9
	if i == cQ {
		goto R
	}
	cR = m.G10
	if i == cR {
		goto R
	}
	cS = m.G5
	if i != cS {
		goto aB
	}
R:
	cT = m.G9
	ad = base.B2i32(i == cT)
aC:
	bo = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bo {
		goto S
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bp
	if bp != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
S:
	if ad < 0 {
		u = l
		goto p
	}
	if ad != 0 {
		goto aD
	}
	cV = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn3423(m, cV, x, l, y)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	u = P
p:
	bq = *(*int32)(unsafe.Add(a, uint32(K)+92))
	Q = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	if Q == 0 {
		goto q
	}
	br = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if e == 0 {
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bt {
		goto r
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	if bu != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if d == 0 {
		j = u
		goto a
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		j = u
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		j = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = u
	goto a
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		w = L
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		w = L
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	w = L
	goto d
aq:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if e == O {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if t == 0 {
		goto t
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto t
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if d == 0 {
		goto u
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	cF = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[92])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if be != 0 {
		goto az
	}
	cH = m.Env.PyObject_Call(m, c, bd, int32(0))
	a = m.M
	A = cH
	goto o
am:
	cu = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	f = cu
	goto an
ao:
	aS = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aS < 0 {
		goto aE
	}
	aT = aS
	goto ap
ar:
	cC = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	h = cC
	goto as
aD:
	if x == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		goto v
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	if l == 0 {
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto w
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bA
	if bA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if y == 0 {
		goto x
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto x
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	bD = *(*int32)(unsafe.Add(a, uint32(K)+92))
	R = *(*int32)(unsafe.Add(a, uint32(bD)))
	*(*int32)(unsafe.Add(a, uint32(bD))) = t
	if R == 0 {
		goto y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto y
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
y:
	if e == 0 {
		goto z
	}
	bG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bG {
		goto z
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bH
	if bH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if d == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bJ
	if bJ == 0 {
		bP = d
		goto L
	}
	goto c
aA:
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+11065)
	a = m.M
	if cL != 0 {
		goto T
	}
	bj = m.T0[bi].(func(*base.Module, int32, int32, int32) int32)(m, c, z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bj != 0 {
		i = bj
		goto O
	}
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM != 0 {
		goto T
	}
	cN = m.G1
	cO = m.G19
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+43629)
	a = m.M
T:
	i = 0
	goto O
aB:
	cU = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ad = cU
	goto aC
}
func Fn3774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cC, b, aP, cD, Y, aQ, aw, aR, ax, aS, cE, aT, cF, ay, aU, az int32
	var aV, Z, cG, cH, cI, cJ, aW, cK, aX, aA, aB, aY, cL, aZ, a0, aC int32
	var x, y, cM, cN, cO, cP, a1, cQ, a2, h, aD, cR, a3, cS, cT, e int32
	var a4, a5, a6, G, a7, cU, a8, cV, cW, aE, cX, cY, a9, cZ, ba, c0 int32
	var c1, c2, c3, z, bb, bc, c4, c5, f, bd, be, bf, c6, c7, bg, bh int32
	var bi, bj, bk, aa, aF, c8, bl, bm, c9, aG, ab, ac, ad, bn, H, d int32
	var ae, aH, i, g, k, da, db, bo, dc, aI, bp, aJ, bq, aK, br, af int32
	var aL, bs, dd, de, df, bt, bu, bv, bw, bx, ag, ah, by, dg, dh, bz int32
	var di, dj, c, bA, bB, bC, bD, dk, dl, A, aM, bE, bF, bG, dm, dn int32
	var do, dp, dq, dr, ds, dt, bH, bI, du, B, C, dv, dw, I, J, bJ int32
	var bK, aN, aO, bL, bM, q, n, ai, aj, dx, bN, bO, bP, bQ, bR, bS int32
	var bT, j, bU, bV, bW, bX, bY, bZ, dy, dz, dA, dB, o, b0, b1, b2 int32
	var b3, dC, dD, dE, dF, l, dG, b4, b5, b6, b7, dH, b8, b9, ca, ak int32
	var al, am, an, cb, K, L, N, O, P, Q, cc, cd, R, S, T, U int32
	var V, r, s, t, u, v, ce, cf, w, ao, ap, aq, cg, ch, ci, cj int32
	var ck, D, E, F, cl, cm, cn, co, cp, cq, p, ar, cr, cs, as, ct int32
	var cu, W, at, dI, dJ, dK, au, cv, cw, av, cx, cy, cz, X int32
	var dL, dM, dN, cA, cB int64
	var dO float64
	_, _ = cI, dK
	cC = m.G0
	b = cC - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aP = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cD
	dL = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dL
	if l3 == 0 {
		goto x
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto c
	}
	if Y == 0 {
		goto x
	}
	aQ = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto y
	case 2:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z + 60636
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Z + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z + 21920
	cG = m.G12
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, Z+104287, b)
	a = m.M
d:
	av = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if av == 0 {
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < cx {
		goto k
	}
	cy = cx + -1
	*(*int32)(unsafe.Add(a, uint32(av))) = cy
	if cy != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
k:
	cz = m.G1
	Fn3622(m, cz+60622, 356, cz+2194)
	a = m.M
	X = 0
e:
	m.G0 = b + 80
	return X
c:
	au = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if au == 0 {
		goto d
	}
	cv = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < cv {
		goto d
	}
	cw = cv + -1
	*(*int32)(unsafe.Add(a, uint32(au))) = cw
	if cw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = W
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	at = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = at + 60636
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = at + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = at + 21920
	dI = m.G12
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	dK = m.Env.PyErr_Format(m, dJ, at+104287, b+32)
	a = m.M
	goto c
W:
	W = x + 2
	goto a
X:
	W = x + 3
	goto a
f:
	cQ = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[95])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cR)+72))
	if a3 == 0 {
		goto Y
	}
	cS = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, aD, a2)
	a = m.M
	e = cS
Z:
	if e != 0 {
		goto aa
	}
	a4 = m.G1
	Fn3622(m, a4+60622, 359, a4+2194)
	a = m.M
	p = 0
g:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ar == 0 {
		goto l
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < cr {
		goto l
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = cs
	if cs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
l:
	as = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if as == 0 {
		X = p
		goto e
	}
	ct = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < ct {
		X = p
		goto e
	}
	cu = ct + -1
	*(*int32)(unsafe.Add(a, uint32(as))) = cu
	if cu != 0 {
		X = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, as)
	a = m.M
	X = p
	goto e
z:
	aX = (2 - l2) & 3
	if aX == 0 {
		aC = l2
		goto ab
	}
	aA = l2
	aB = b + 56 + l2<<2
	aY = aX
ac:
	cL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cL == 0 {
		W = aA
		goto a
	}
	aZ = aA + 1
	a0 = aY + -1
	if a0 != 0 {
		aA = aZ
		aB = aB + 4
		aY = a0
		goto ac
	}
	aC = aZ
ab:
	if uint32(l2+1) < 3 {
		goto f
	}
	x = aC
	y = b + 56 + aC<<2
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(y)))
	if cM == 0 {
		W = x
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(y+4)))
	if cN != 0 {
		goto ae
	}
	W = x + 1
	goto a
T:
	cJ = m.G1
	aW = 0
	cK = Fn3708(m, l3, aQ, b+64, b+56, l2, Y, cJ+60636, aW)
	a = m.M
	if cK < aW {
		goto c
	}
	goto z
x:
	if l2 != 2 {
		goto V
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < aU {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = aU + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = aV + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	goto f
y:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = aS + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ax
	cE = m.G1
	aT = 0
	cF = Fn3708(m, l3, aQ, b+64, b+56, l2, Y, cE+60636, aT)
	a = m.M
	if cF < aT {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
U:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < aR {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = aR + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aw
	goto y
ae:
	cO = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if cO == 0 {
		goto W
	}
	cP = *(*int32)(unsafe.Add(a, uint32(y+12)))
	if cP == 0 {
		goto X
	}
	a1 = x + 4
	if a1 != 2 {
		x = a1
		y = y + 16
		goto ad
	}
	goto f
Y:
	cT = m.Env.PyObject_GetAttr(m, aD, a2)
	a = m.M
	e = cT
	goto Z
aa:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a5
	a6 = m.Env.PyObject_Size(m, h)
	a = m.M
	if a6 == -1 {
		goto h
	}
	G = m.Env.PyLong_FromSsize_t(m, a6)
	a = m.M
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a7 = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	a8 = b + 68
	cV = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[97])))
	cW = m.G50
	aE = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if cV != aE {
		goto aj
	}
	a9 = 24
ak:
	cZ = m.G50
	ba = *(*int32)(unsafe.Add(a, uint32(cZ+a9)))
	if ba == 0 {
		goto A
	}
	c0 = m.G50
	c1 = m.T0[ba].(func(*base.Module, int32, int32, int32, int32) int32)(m, c0, a8, -2147483646, 0)
	a = m.M
	z = c1
al:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto B
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
B:
	if z == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z
	f = Fn3608(m, c5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto C
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if f == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G32
	if bf == c6 {
		goto am
	}
	c7 = m.G31
	if bf != c7 {
		goto an
	}
am:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg <= 1073741823 {
		goto ao
	}
	H = 0
	d = f
	ae = 0
m:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aH
	i = aH
	g = aH
	k = ae
n:
	if H != 0 {
		goto ap
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G32
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da != db {
		goto aq
	}
	if bo <= k {
		goto i
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(dc+k<<2)))
	bp = *(*int32)(unsafe.Add(a, uint32(aI)))
	if bp < 1073741824 {
		aK = aI
		br = bp
		goto D
	}
	af = aI
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	ag = af
	ah = k + 1
ar:
	by = m.G5
	if ag == by {
		c = by
		goto o
	}
	dg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	dh = m.G28
	if dg == dh {
		c = ag
		goto o
	}
	bz = 0
	di = Fn3775(m, b+76)
	a = m.M
	if bz <= di {
		goto as
	}
	ak = bz
	al = i
	am = g
	an = 360
F:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if cb == 0 {
		r = ak
		s = al
		t = am
		u = d
		v = an
		goto j
	}
	K = ak
	L = cb
	N = al
	O = am
	P = d
	Q = an
G:
	cc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cc {
		R = K
		S = N
		T = O
		U = P
		V = Q
		goto p
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cd
	if cd != 0 {
		R = K
		S = N
		T = O
		U = P
		V = Q
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	R = K
	S = N
	T = O
	U = P
	V = Q
p:
	if U == 0 {
		w = R
		ao = S
		ap = T
		aq = V
		goto q
	}
	r = R
	s = S
	t = T
	u = U
	v = V
j:
	ce = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ce {
		w = r
		ao = s
		ap = t
		aq = v
		goto q
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = cf
	if cf != 0 {
		w = r
		ao = s
		ap = t
		aq = v
		goto q
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	w = r
	ao = s
	ap = t
	aq = v
q:
	if w == 0 {
		goto r
	}
	cg = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < cg {
		goto r
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ch
	if ch != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	ci = m.G1
	Fn3622(m, ci+60622, aq, ci+2194)
	a = m.M
	cj = ao
	ck = ap
at:
	D = 0
	E = cj
	F = ck
H:
	cl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < cl {
		goto I
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cm
	if cm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	if E == 0 {
		goto s
	}
	cn = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < cn {
		goto s
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = co
	if co != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
s:
	if F == 0 {
		p = D
		goto g
	}
	cp = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < cp {
		p = D
		goto g
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cq
	if cq != 0 {
		p = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	p = D
	goto g
h:
	ca = m.G1
	Fn3622(m, ca+60622, 360, ca+2194)
	a = m.M
	cj = a5
	ck = 0
	goto at
A:
	c2 = m.G50
	c3 = m.Env.PyObject_VectorcallDict(m, c2, a8, int32(-2147483646), int32(0))
	a = m.M
	z = c3
	goto al
aj:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+85)))
	if cX&8 == 0 {
		goto A
	}
	cY = *(*int32)(unsafe.Add(a, uint32(aE)+28))
	a9 = cY
	goto ak
J:
	if 1073741823 < aG {
		H = ab
		d = ac
		ae = ad
		goto m
	}
	bn = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		H = ab
		d = ac
		ae = ad
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	H = ab
	d = ac
	ae = ad
	goto m
an:
	bj = 360
	bk = 0
	aa = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if aa != 0 {
		goto au
	}
	aF = 0
	K = aF
	L = f
	N = bk
	O = aF
	P = aF
	Q = bj
	goto G
ao:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	bi = 0
	aG = bh
	ab = bi
	ac = f
	ad = bi
	goto J
au:
	c8 = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if bl == 0 {
		bm = 0
		K = bm
		L = f
		N = bk
		O = bm
		P = aa
		Q = bj
		goto G
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aG = c9
	ab = bl
	ac = aa
	ad = -1
	goto J
i:
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
K:
	bv = m.G5
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < bw {
		D = bv
		E = i
		F = g
		goto H
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw + 1
	D = bx
	E = i
	F = g
	goto H
ap:
	aL = m.T0[H].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aL
	if aL != 0 {
		ag = aL
		ah = k
		goto ar
	}
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto i
	}
	dd = m.G23
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn3644(m, bs, de)
	a = m.M
	if df != 0 {
		goto av
	}
	r = 0
	s = i
	t = g
	u = d
	v = 360
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(aK))) = br + 1
	af = aK
	goto E
aq:
	if bo <= k {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d+16+k<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < bq {
		af = aJ
		goto E
	}
	aK = aJ
	br = bq
	goto D
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
o:
	if i == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bA {
		goto t
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bB
	if bB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bC {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bC + 1
aw:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dk = m.G28
	dl = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[96])))
	if bD != dk {
		goto ax
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aM&1 == 0 {
		goto ay
	}
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		C = A
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bE + 1
	C = A
L:
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dw = m.G21
	if dv == dw {
		goto az
	}
	q = e
	n = 0
	ai = -2147483647
	aj = b + 68
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	dx = Fn3608(m, q, aj, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dx
	if n == 0 {
		goto v
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bN {
		goto v
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bO
	if bO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		goto M
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
M:
	bR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bR {
		goto N
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bS
	if bS != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
N:
	bT = 0
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j != 0 {
		goto aA
	}
	r = bT
	s = c
	t = g
	u = d
	v = 362
	goto j
as:
	dj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = dj
	goto o
b:
	if B != 0 {
		C = B
		goto L
	}
	ak = e
	al = c
	am = g
	an = 362
	goto F
aB:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bF != 0 {
		goto aC
	}
	bI = bH
aD:
	du = m.Env.PyLong_FromLong(m, bI+1)
	a = m.M
	B = du
	goto b
ax:
	dr = m.G29
	if bD != dr {
		goto aE
	}
	dO = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ds = m.Env.PyFloat_FromDouble(m, base.F64_add(dO, float64(1)))
	a = m.M
	B = ds
	goto b
ay:
	bF = aM & 2
	bG = int32(uint32(aM) >> 3)
	if bG == 1 {
		goto aB
	}
	if bG != 2 {
		goto aF
	}
	dM = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	dN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	cA = dM<<30 | dN
	if bF != 0 {
		goto aG
	}
	cB = cA
aH:
	dm = m.Env.PyLong_FromLongLong(m, cB+1)
	a = m.M
	B = dm
	goto b
aF:
	dn = m.G28
	do = *(*int32)(unsafe.Add(a, uint32(dn)+48))
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.T0[dp].(func(*base.Module, int32, int32) int32)(m, c, A)
	a = m.M
	B = dq
	goto b
aG:
	cB = 0 - cA
	goto aH
aE:
	dt = m.Env.PyNumber_Add(m, c, A)
	a = m.M
	B = dt
	goto b
aC:
	bI = 0 - bH
	goto aD
az:
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bJ {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ + 1
aI:
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bK + 1
aJ:
	aN = 2
	aO = b + 64
	bL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bL {
		q = I
		n = J
		ai = aN
		aj = aO
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bM
	if bM != 0 {
		q = I
		n = J
		ai = aN
		aj = aO
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	q = I
	n = J
	ai = aN
	aj = aO
	goto u
aA:
	if g == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bU {
		goto w
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bV
	if bV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+52))
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+56))
	if bY == 0 {
		goto O
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if bZ == 0 {
		goto O
	}
	dy = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, h, j)
	a = m.M
	o = dy
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	if o != 0 {
		goto aK
	}
	r = bT
	s = c
	t = j
	u = d
	v = 363
	goto j
O:
	if bX == 0 {
		goto aL
	}
	dz = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	if dz != 0 {
		dA = Fn3770(m, h, j)
		a = m.M
		o = dA
		goto P
	}
aL:
	dB = Fn3771(m, h, j)
	a = m.M
	o = dB
	goto P
aK:
	b0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+52))
	b2 = *(*int32)(unsafe.Add(a, uint32(b0)+56))
	if b2 == 0 {
		goto Q
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto Q
	}
	dC = m.T0[b3].(func(*base.Module, int32, int32) int32)(m, h, c)
	a = m.M
	l = dC
R:
	if l != 0 {
		goto aM
	}
	b4 = 0
aN:
	ak = b4
	al = c
	am = j
	an = 363
	goto F
Q:
	if b1 == 0 {
		goto aO
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if dD != 0 {
		dE = Fn3770(m, h, c)
		a = m.M
		l = dE
		goto R
	}
aO:
	dF = Fn3771(m, h, c)
	a = m.M
	l = dF
	goto R
aP:
	b5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < b5 {
		goto S
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = b6
	if b6 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
S:
	b7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b7
	dH = m.Env.PyObject_SetItem(m, h, j, l)
	a = m.M
	if b7 <= dH {
		goto aQ
	}
	R = l
	S = c
	T = j
	U = d
	V = 363
	goto p
aM:
	dG = m.Env.PyObject_SetItem(m, h, c, o)
	a = m.M
	if 0 <= dG {
		goto aP
	}
	b4 = l
	goto aN
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < b8 {
		i = c
		g = j
		k = ah
		goto n
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = b9
	if b9 != 0 {
		i = c
		g = j
		k = ah
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = c
	g = j
	k = ah
	goto n
}
func Fn4030(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var z, aj, b, ak, p, q, A, al, am, e, r, B, s, C, f, an int32
	var D, E, ao, ap, aq, F, G, t, H, u, n, h, I, J, ar, v int32
	var as, i, K, L, at, au, av, N, d, aw, ax, w, x, O, P, Q int32
	var R, g, j, S, T, c, U, V, W, X, Y, Z, ay, az, aa, ab int32
	var y, ac, ad, ae, af, k, o, ag, ah, ai, l int32
	var aA int64
	_ = aq
	z = 0
	aj = m.G0
	b = aj - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	ak = m.G1
	aA = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	if l3 == z {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p <= -1 {
		goto a
	}
	if p == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 3688
	an = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if -1 < l2 {
		goto p
	}
	D = f + 5883
q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if -1 < l2 {
		goto r
	}
	E = f + 21920
s:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	ao = m.G12
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = m.Env.PyErr_Format(m, ap, f+104287, b)
	a = m.M
a:
	ai = m.G1
	Fn3983(m, ai+3680, 47, ai+1057)
	a = m.M
	l = 0
b:
	m.G0 = b + 32
	return l
j:
	J = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[100])))
	v = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[101])))
	as = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ar, v, as)
	a = m.M
	if i == 0 {
		goto t
	}
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < K {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = K + 1
	d = i
k:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = m.G21
	if aw == ax {
		goto u
	}
	g = 0
	j = d
	S = b + 28
	T = -2147483647
v:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	c = Fn3981(m, j, S, T)
	a = m.M
	if g == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto l
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if c == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
w:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
	ay = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	aa = m.Env.PyObject_VectorcallMethod(m, az, b+24, int32(-2147483647), Z)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto f
	}
	y = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		ad = y
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto f
	}
	ad = ac
x:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	if ae != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if aa != 0 {
		k = aa
		goto y
	}
e:
	af = m.G1
	Fn3983(m, af+3680, 58, af+1057)
	a = m.M
	k = 0
y:
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if o == 0 {
		l = k
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		l = k
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		l = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	l = k
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	I = h
	goto j
g:
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
	h = n
	goto c
z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= H {
		h = t
		goto c
	}
	u = H
	n = t
	goto g
A:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
h:
	switch l2 {
	case 0:
		goto B
	case 1:
		goto z
	default:
		goto o
	}
i:
	al = m.G1
	am = Fn4023(m, l3, l1+l2<<2, b+24, b+20, l2, p, al+3688)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if am < 0 {
		goto A
	}
	if e != 0 {
		I = e
		goto j
	}
	r = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	if B < 1073741824 {
		u = B
		n = r
		goto g
	}
	h = r
	goto c
n:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < A {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = A + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	goto i
B:
	s = m.G5
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	if C < 1073741824 {
		u = C
		n = s
		goto g
	}
	h = s
	goto c
p:
	D = f + 5130
	goto q
r:
	E = f + 104833
	goto s
t:
	L = m.Env.PyErr_Occurred(m)
	a = m.M
	if L == 0 {
		goto D
	}
	at = m.G16
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	av = m.Env.PyErr_GivenExceptionMatches(m, L, au)
	a = m.M
	if av == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	N = Fn3985(m, v)
	a = m.M
	if N == 0 {
		goto e
	}
	d = N
	goto k
u:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < O {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = O + 1
E:
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < P {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = P + 1
F:
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto m
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	if R != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	g = x
	j = w
	S = b + 24
	T = 2
	goto v
}
func Fn5005(m *base.Module, l0 int32) int32 {
	a := m.M
	var ck, e, cl, aF, cm, cn, co, aG, aH, H, I, aI, aJ, aK, aL, aM int32
	var aN, Y, cp, cq, cr, cs, Z, aO, aa, aP, ct, ab, cu, ac, cv, aQ int32
	var ad, aR, aS, ae, aT, aU, af, J, ag, ah, aV, cw, aW, aX, K, cx int32
	var L, cy, aY, g, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int32
	var cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, c7, ai, c8, c9, da, db, f, aj, dc, dd int32
	var aZ, de, df, ak, dg, N, a0, i, a1, a2, a3, a4, a5, a6, a7, dh int32
	var al, A, t, di, a8, am, a9, ba, u, bb, bc, bd, be, O, n, dj int32
	var bf, v, dk, dl, dm, bg, bh, bi, bj, w, bk, bl, dn, do, dp, bm int32
	var bn, B, x, bo, bp, bq, br, b, dq, dr, ds, dt, du, C, D, dv int32
	var P, bs, dw, Q, an, bt, E, ao, ap, aq, dx, dy, dz, dA, dB, bu int32
	var bv, ar, bw, dC, R, bx, j, as, o, by, h, bz, bA, at, bB, bC int32
	var bD, bE, bF, bG, dD, dE, bH, bI, bJ, y, c, z, S, bK, bL, bM int32
	var bN, bO, bP, dF, p, T, bQ, bR, dG, k, bS, dH, U, au, bT, F int32
	var av, aw, ax, dI, bU, bV, G, ay, dJ, az, bW, bX, bY, q, dK, dL int32
	var bZ, aA, aB, dM, l, V, aC, W, b0, b1, aD, r, b2, b3, b4, b5 int32
	var b6, dN, dO, b7, dP, b8, b9, ca, d, dQ, dR, cb, s, dS, cc, cd int32
	var ce, cf, cg, dT, X, dU, ch, ci, dV, dW, cj, aE int32
	var dX, dY, dZ, d0, d1 int64
	_, _, _ = ct, dE, dS
	ck = m.G0
	e = ck - 240
	m.G0 = e
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[103])))
	if aF == 0 {
		goto B
	}
	if aF != l0 {
		goto C
	}
	aE = 0
o:
	m.G0 = e + 240
	return aE
B:
	aG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < aG {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = aG + 1
D:
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[103]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[104]))) = H
	I = 0
	if H == I {
		b = I
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
E:
	aJ = m.G1
	aK = m.Env.PyImport_AddModuleRef(m, aJ+15978)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[105]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+57963)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[106]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[103])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+84169, cq)
	a = m.M
	if cr < aN {
		b = aN
		goto a
	}
	cs = m.G7
	Z = *(*int32)(unsafe.Add(a, uint32(cs)))
	if Z&-65536 == 51314688 {
		goto F
	}
	aO = 16
	*(*int32)(unsafe.Add(a, uint32(e+aO))) = int32(uint32(Z) >> 24)
	*(*int32)(unsafe.Add(a, uint32(e+20))) = int32(uint32(Z)>>(uint(aO)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(e))) = 64424509443
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 50443
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 46433
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+68343, e)
	a = m.M
	ab = 0
	cu = m.Env.PyErr_WarnEx(m, ab, aP, int32(1))
	a = m.M
	if cu < ab {
		b = ab
		goto a
	}
F:
	ac = 0
	cv = m.G1
	aQ = m.Env.PyTuple_New(m, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[107]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+104833, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[108]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+104833, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[109]))) = aU
	if aU == ae {
		b = ae
		goto a
	}
	af = 0
	J = af
	ag = af
	ah = af
G:
	aV = m.G1
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+416000+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+416048+ag, aW, aX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = K
	if K == aX {
		L = K
		goto p
	}
	if uint32(ah) < 2 {
		L = K
		goto p
	}
	m.Env.PyUnicode_InternInPlace(m, e+32)
	a = m.M
	cx = *(*int32)(unsafe.Add(a, uint32(e)+32))
	L = cx
p:
	if L == 0 {
		goto H
	}
	cy = m.G1
	*(*int32)(unsafe.Add(a, uint32(cy+919924+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[110])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[111])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[112])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[113])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[114])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[115])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[116])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[117])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[118])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[119])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[120])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[121])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[103])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[114])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[112])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[103])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[104])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[122])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[123])))
	if P < 1 {
		goto r
	}
	bs = P + -1
	dw = *(*int32)(unsafe.Add(a, uint32(D+bs<<3)+4))
	if dw < 1 {
		goto e
	}
	if P == 1 {
		goto r
	}
	Q = 0
	an = bs
J:
	bt = 1
	E = int32(uint32(an-Q)>>(uint(bt)%32)) + Q
	ao = *(*int32)(unsafe.Add(a, uint32(D+E<<3)+4))
	if bt < ao {
		ap = Q
		aq = E
		goto K
	}
	if ao == 1 {
		ar = E
		goto L
	}
	ap = E + 1
	aq = an
K:
	if ap < aq {
		Q = ap
		an = aq
		goto J
	}
	bu = E
	bv = ao
M:
	ar = bu + base.B2i32(bv < 1)
L:
	if P <= ar {
		goto e
	}
	bw = D + ar<<3
	dC = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	if dC != 1 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(bw)))
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		d = R
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = bx + 1
	d = R
b:
	dQ = m.G1
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[104])))
	cb = 0
	s = m.Env.PyFrame_New(m, C, d, dR, cb)
	a = m.M
	if s == cb {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = 1
	dS = m.Env.PyTraceBack_Here(m, s)
	a = m.M
N:
	cc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < cc {
		goto s
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = cd
	if cd != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	if s == 0 {
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ce {
		goto c
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cf
	if cf != 0 {
		goto c
	}
	cg = s
O:
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
c:
	dT = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[103])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[103]))) = 0
	ch = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ch {
		goto d
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = ci
	if ci != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
d:
	dV = m.G1
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[103])))
	if dW != 0 {
		goto P
	}
	cj = -1
Q:
	aE = cj
	goto o
C:
	cm = m.G1
	cn = m.G6
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	m.Env.PyErr_SetString(m, co, cm+103152)
	a = m.M
	aE = -1
	goto o
g:
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bo {
		goto t
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bp
	if bp != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if x == 0 {
		b = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		b = f
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		b = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	b = f
	goto a
H:
	b = 0
	goto a
q:
	f = 1
	aj = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if aj == 0 {
		b = f
		goto a
	}
	dc = m.G1
	dd = m.Env.PyDict_GetItemString(m, aj, dc+50443)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[103])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+50443, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[117])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[120])))
	i = m.Env.PyImport_GetModule(m, a0)
	a = m.M
	if i == 0 {
		goto S
	}
	a1 = m.Env.PyObject_HasAttrWithError(m, i, N)
	a = m.M
	if a1 != 0 {
		goto T
	}
	a2 = 6
U:
	if a1 == -1 {
		goto V
	}
	a3 = a2
W:
	switch a3 {
	default:
		n = i
	case 1, 2, 3, 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	}
aa:
	dj = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[117])))
	v = Fn5006(m, n, bf)
	a = m.M
	if v != 0 {
		goto ab
	}
	B = n
	x = 0
	goto g
h:
	if O == 0 {
		b = f
		goto a
	}
	n = O
	goto aa
u:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	O = bd
	goto h
f:
	al = 0
	A = m.Env.PyFrozenDict_New(m, al)
	a = m.M
	if A == al {
		b = f
		goto a
	}
	t = m.Env.PyList_New(m, int32(1))
	a = m.M
	if t == 0 {
		u = al
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(di))) = N
	a8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a8 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = a8 + 1
ac:
	am = m.Env.PyImport_ImportModuleLevelObject(m, a0, dg, A, t, int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		u = am
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		u = am
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = am
i:
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		O = u
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		O = u
		goto h
	}
	bd = u
	be = A
	goto u
S:
	dh = m.Env.PyErr_Occurred(m)
	a = m.M
	if dh != 0 {
		b = f
		goto a
	}
	goto f
X:
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a4 {
		b = f
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a5
	if a5 != 0 {
		b = f
		goto a
	}
	bd = 0
	be = i
	goto u
T:
	a2 = 0
	goto U
V:
	a3 = 5
	goto W
ab:
	dk = m.G1
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[104])))
	dm = m.Env.PyDict_SetItem(m, dl, bf, v)
	a = m.M
	if dm < 0 {
		B = n
		x = v
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto w
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	w = m.Env.PyDict_New(m)
	a = m.M
	if w == 0 {
		b = f
		goto a
	}
	bk = 0
	bl = m.G1
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[104])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[116])))
	dp = m.Env.PyDict_SetItem(m, dn, do, w)
	a = m.M
	if dp < bk {
		B = w
		x = bk
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto d
e:
	j = *(*int32)(unsafe.Add(a, uint32(C)+88))
	as = 0
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = as
	if j == as {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = by + 1
ae:
	h = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if h == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bz + 1
x:
	bA = m.G1
	at = m.Env.PyCode_NewEmpty(m, bA+2830, bA+50438, int32(1))
	a = m.M
	if at != 0 {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto y
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bD {
		goto z
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bE
	if bE != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if h == 0 {
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bF {
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bG
	if bG == 0 {
		cg = h
		goto O
	}
	goto c
r:
	dB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bu = 0
	bv = dB
	goto M
I:
	dx = m.Env.PyErr_Occurred(m)
	a = m.M
	if dx != 0 {
		goto d
	}
	dy = m.G1
	dz = m.G3
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	m.Env.PyErr_SetString(m, dA, dy+50438)
	a = m.M
	goto d
j:
	S = *(*int32)(unsafe.Add(a, uint32(C)+88))
	*(*int32)(unsafe.Add(a, uint32(C)+88)) = j
	if S == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bM {
		goto l
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bN
	if bN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if y == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	dF = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[122])))
	if p != 0 {
		goto ag
	}
	T = m.Env.PyMem_Malloc(m, int32(512))
	a = m.M
	if T == 0 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(T))) = c
	bQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[122]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[123]))) = 274877906945
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bR {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bR + 1
	d = c
	goto b
ad:
	bH = 0
	bI = m.G1
	bJ = m.Env.PyCode_NewEmpty(m, bI+2830, bI+50438, int32(1))
	a = m.M
	if bJ == bH {
		goto c
	}
	y = bH
	c = bJ
	z = as
	goto j
af:
	dD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if dD == h {
		y = h
		c = at
		z = o
		goto j
	}
	dE = m.Env.PyException_SetTraceback(m, j, h)
	a = m.M
	y = h
	c = at
	z = o
	goto j
ag:
	dG = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[123])))
	if k < 1 {
		goto A
	}
	bS = k + -1
	dH = *(*int32)(unsafe.Add(a, uint32(p+bS<<3)+4))
	if dH < 1 {
		q = k
		goto n
	}
	if k == 1 {
		goto A
	}
	U = 0
	au = bS
ah:
	bT = 1
	F = int32(uint32(au-U)>>(uint(bT)%32)) + U
	av = *(*int32)(unsafe.Add(a, uint32(p+F<<3)+4))
	if bT < av {
		aw = U
		ax = F
		goto ai
	}
	if av == 1 {
		G = F
		goto aj
	}
	aw = F + 1
	ax = au
ai:
	if aw < ax {
		U = aw
		au = ax
		goto ah
	}
	bU = F
	bV = av
ak:
	G = bU + base.B2i32(bV < 1)
aj:
	if k <= G {
		q = G
		goto n
	}
	ay = p + G<<3
	dJ = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if dJ != 1 {
		q = G
		goto n
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = c
	bW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bW + 1
al:
	bX = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bX {
		d = c
		goto b
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = bY
	if bY != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
	d = c
	goto b
n:
	dK = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[124])))
	if k != dL {
		l = k
		V = p
		goto am
	}
	bZ = k + 64
	aA = m.Env.PyMem_Realloc(m, p, bZ<<3)
	a = m.M
	if aA == 0 {
		d = c
		goto b
	}
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[124]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[122]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[123])))
	l = dM
	V = aA
am:
	if l <= q {
		b7 = l
		goto an
	}
	aC = (l - q) & 3
	if aC == 0 {
		aD = l
		goto ao
	}
	W = l<<3 + V + -8
	b0 = aC
ap:
	dX = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W+8))) = dX
	b1 = b0 + -1
	if b1 != 0 {
		W = W + -8
		b0 = b1
		goto ap
	}
	aD = l - aC
ao:
	if 4294967292 < uint32(q-l) {
		goto aq
	}
	r = aD<<3 + V + -32
	b2 = aD
ar:
	b3 = r + 24
	dY = *(*int64)(unsafe.Add(a, uint32(b3)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = dY
	b4 = r + 16
	dZ = *(*int64)(unsafe.Add(a, uint32(b4)))
	b5 = r + 8
	d0 = *(*int64)(unsafe.Add(a, uint32(b5)))
	*(*int64)(unsafe.Add(a, uint32(b4))) = d0
	*(*int64)(unsafe.Add(a, uint32(b3))) = dZ
	d1 = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = d1
	b6 = b2 + -4
	if q < b6 {
		r = r + -32
		b2 = b6
		goto ar
	}
aq:
	dN = m.G1
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[123])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[123]))) = b7 + b8
	b9 = V + q<<3
	*(*int32)(unsafe.Add(a, uint32(b9))) = c
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = b8
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ca {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ca + 1
	d = c
	goto b
A:
	dI = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bU = 0
	bV = dI
	goto ak
P:
	cj = 0
	goto Q
}
func Fn6147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cK, b, aQ, cL, P, aR, aj, aS, ak, aT, al, cM, cN, am, aU, an int32
	var aV, Q, cO, cP, cQ, ao, cR, cS, aW, ap, aq, aX, cT, aY, aZ, ar int32
	var w, x, cU, cV, cW, cX, a0, y, a1, as, a2, cY, cZ, j, a3, a4 int32
	var a5, a6, c0, c1, z, a7, at, a8, a9, ba, bb, bc, k, bd, c2, be int32
	var c3, bf, c4, c5, f, bg, bh, c6, c7, bi, bj, bk, R, c8, bl, au int32
	var av, bm, c9, aw, S, T, U, bn, V, d, A, bo, n, g, h, da int32
	var db, bp, dc, ax, bq, ay, br, bs, az, aA, bt, bu, dd, de, df, aB int32
	var bv, bw, bx, by, bz, bA, W, c, bB, dg, dh, bC, bD, X, bE, di int32
	var bF, aC, bG, bH, B, dj, dk, dl, dm, aD, bI, bJ, dn, do, dp, Y int32
	var bK, aE, bL, aF, bM, bN, C, D, bO, bP, i, bQ, bR, dq, aG, t int32
	var E, bS, dr, ds, bT, bU, bV, bW, bX, e, l, bY, bZ, b0, b1, aH int32
	var b2, b3, b4, dt, du, u, b5, b6, dv, aI, dw, dx, b7, b8, aJ, aK int32
	var b9, ca, cb, dy, cc, cd, dz, dA, dB, Z, ce, cf, cg, ch, aa, ab int32
	var ac, ad, aL, aM, F, aN, aO, aP, ci, cj, G, H, I, J, K, ck int32
	var cl, o, p, q, r, s, cm, cn, co, cp, cq, cr, cs, ct, cu, cv int32
	var cw, cx, cy, L, cz, cA, v, ae, cB, cC, af, cD, cE, N, ag, dC int32
	var dD, dE, ah, cF, cG, ai, cH, cI, cJ, O int32
	var dF int64
	_, _, _, _, _ = cQ, dm, dp, dB, dE
	cK = m.G0
	b = cK - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aQ = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	dF = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[126])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dF
	if l3 == 0 {
		goto A
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto A
	}
	aR = l1 + l2<<2
	switch l2 {
	case 0:
		goto Y
	case 1:
		goto B
	case 2:
		goto Z
	default:
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 5496
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 21920
	cO = m.G12
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, Q+104287, b+48)
	a = m.M
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ai == 0 {
		goto k
	}
	cH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cH {
		goto k
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cI
	if cI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
k:
	cJ = m.G1
	Fn5898(m, cJ+5463, 561, cJ+1745)
	a = m.M
	O = 0
d:
	m.G0 = b + 128
	return O
b:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ah == 0 {
		goto c
	}
	cF = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cF {
		goto c
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cG
	if cG != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = N
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	ag = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 5496
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 21920
	dC = m.G12
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ag+104287, b+80)
	a = m.M
	goto b
ab:
	N = w + 2
	goto a
ac:
	N = w + 3
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+124))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a1 + 1
ad:
	as = *(*int32)(unsafe.Add(a, uint32(b)+120))
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	j = m.Env.PyObject_VectorcallMethod(m, cZ, b+104, int32(-2147483647), a2)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
C:
	if j == 0 {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a5 + 1
af:
	a6 = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = j
	z = m.Env.PyObject_VectorcallMethod(m, c1, b+104, int32(-2147483646), int32(0))
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		goto l
	}
	at = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		a9 = at
		goto ag
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8
ag:
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if z != 0 {
		goto ah
	}
ae:
	bb = m.G1
	Fn5898(m, bb+5463, 562, bb+1745)
	a = m.M
	v = 0
m:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ae == 0 {
		goto n
	}
	cB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < cB {
		goto n
	}
	cC = cB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = cC
	if cC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
n:
	af = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if af == 0 {
		O = v
		goto d
	}
	cD = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cD {
		O = v
		goto d
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cE
	if cE != 0 {
		O = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	O = v
	goto d
D:
	aW = (2 - l2) & 3
	if aW == 0 {
		ar = l2
		goto ai
	}
	ap = l2
	aq = b + 120 + l2<<2
	aX = aW
aj:
	cT = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cT == 0 {
		N = ap
		goto a
	}
	aY = ap + 1
	aZ = aX + -1
	if aZ != 0 {
		ap = aY
		aq = aq + 4
		aX = aZ
		goto aj
	}
	ar = aY
ai:
	if uint32(l2+1) < 3 {
		goto e
	}
	w = ar
	x = b + 120 + ar<<2
ak:
	cU = *(*int32)(unsafe.Add(a, uint32(x)))
	if cU == 0 {
		N = w
		goto a
	}
	cV = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if cV != 0 {
		goto al
	}
	N = w + 1
	goto a
Y:
	ao = 0
	cR = m.G1
	cS = Fn6017(m, l3, aR, b+104, ao, b+120, l2, P, cR+5496, ao)
	a = m.M
	if cS < ao {
		goto b
	}
	goto D
A:
	if l2 != 2 {
		goto aa
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aU = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aU + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aV + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = an
	goto e
B:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aT + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ak
	al = 0
	cM = m.G1
	cN = Fn6017(m, l3, aR, b+104, al, b+120, l2, P, cM+5496, al)
	a = m.M
	if cN < al {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto D
Z:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aS {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aj
	goto B
al:
	cW = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if cW == 0 {
		goto ab
	}
	cX = *(*int32)(unsafe.Add(a, uint32(x+12)))
	if cX == 0 {
		goto ac
	}
	a0 = w + 4
	if a0 != 2 {
		w = a0
		x = x + 16
		goto ak
	}
	goto e
ah:
	bc = 0
	k = m.Env.PyList_New(m, bc)
	a = m.M
	if k != 0 {
		goto aq
	}
	bd = m.G1
	Fn5898(m, bd+5463, 563, bd+1745)
	a = m.M
	L = bc
E:
	cz = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cz {
		v = L
		goto m
	}
	cA = cz + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = cA
	if cA != 0 {
		v = L
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	v = L
	goto m
aq:
	c2 = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[130])))
	c3 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bf == 0 {
		goto ar
	}
	c4 = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, as, be)
	a = m.M
	f = c4
as:
	if f != 0 {
		goto at
	}
	bg = 0
	au = bg
	av = bg
F:
	bm = 0
	o = au
	p = av
	q = 0
	r = bm
	s = bm
f:
	cm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cm {
		goto G
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cn
	if cn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	if p == 0 {
		goto o
	}
	co = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < co {
		goto o
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = cp
	if cp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	if o == 0 {
		goto p
	}
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cq {
		goto p
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cr
	if cr != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if q == 0 {
		goto q
	}
	cs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < cs {
		goto q
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ct
	if ct != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if s == 0 {
		goto r
	}
	cu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < cu {
		goto r
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = cv
	if cv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if r == 0 {
		goto s
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < cw {
		goto s
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = cx
	if cx != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	cy = m.G1
	Fn5898(m, cy+5463, 563, cy+1745)
	a = m.M
	L = 0
	goto E
ar:
	c5 = m.Env.PyObject_GetAttr(m, as, be)
	a = m.M
	f = c5
	goto as
g:
	bo = 0
	n = V
	g = bo
	h = bo
t:
	if A != 0 {
		goto au
	}
	da = *(*int32)(unsafe.Add(a, uint32(d)+4))
	db = m.G32
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if da != db {
		goto av
	}
	if bp <= n {
		goto h
	}
	dc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(dc+n<<2)))
	bq = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bq < 1073741824 {
		bs = bq
		az = ax
		goto H
	}
	aA = ax
I:
	W = n + 1
	c = aA
aw:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dg = m.G31
	if bB == dg {
		goto ax
	}
	dh = m.G32
	if bB != dh {
		goto ay
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bC != 2 {
		B = bC
		goto J
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	X = *(*int32)(unsafe.Add(a, uint32(bD)))
	bE = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bE {
		bF = bD
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bE + 1
	di = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = di
az:
	aC = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(aC)))
	if bG <= 1073741823 {
		aF = aC
		bM = X
		bN = bG
		goto K
	}
	C = aC
	D = X
L:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		e = C
		l = D
		goto i
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP == 0 {
		bV = C
		bW = c
		bX = D
		goto M
	}
	e = C
	l = D
i:
	if h == 0 {
		goto u
	}
	bY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bY {
		goto u
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bZ
	if bZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if g == 0 {
		goto v
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto v
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aH = 0
	b2 = Fn6025(m, l, z)
	a = m.M
	if b2 < aH {
		goto N
	}
	if b2 == 0 {
		n = W
		g = e
		h = l
		goto t
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b3 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = b3 + 1
aA:
	b4 = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = e
	u = m.Env.PyObject_VectorcallMethod(m, du, b+104, int32(-2147483646), int32(0))
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b5 {
		goto O
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b6
	if b6 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
O:
	if u == 0 {
		goto N
	}
	dv = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if dv <= aI {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI + 1
	dw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(dw+aI<<2))) = u
	n = W
	g = e
	h = l
	goto t
P:
	if 1073741823 < aw {
		V = S
		d = T
		A = U
		goto g
	}
	bn = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	if bn != 0 {
		V = S
		d = T
		A = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	V = S
	d = T
	A = U
	goto g
aC:
	c9 = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = c9
	S = -1
	T = R
	U = bl
	goto P
at:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c6 = m.G32
	if bh == c6 {
		goto aD
	}
	c7 = m.G31
	if bh != c7 {
		goto aE
	}
aD:
	bi = *(*int32)(unsafe.Add(a, uint32(f)))
	if bi <= 1073741823 {
		goto aF
	}
	V = 0
	d = f
	A = 0
	goto g
aE:
	R = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if R != 0 {
		goto aG
	}
	au = f
	av = 0
	goto F
aF:
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	bk = 0
	aw = bj
	S = bk
	T = f
	U = bk
	goto P
aG:
	c8 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(c8)+112))
	if bl != 0 {
		goto aC
	}
	au = f
	av = R
	goto F
Q:
	if H == 0 {
		o = G
		p = d
		q = I
		r = J
		s = K
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ck {
		o = G
		p = d
		q = I
		r = J
		s = K
		goto f
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = cl
	if cl != 0 {
		o = G
		p = d
		q = I
		r = J
		s = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	o = G
	p = d
	q = I
	r = J
	s = K
	goto f
w:
	ci = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ci {
		goto R
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = cj
	if cj != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
R:
	G = aM
	H = aL
	I = aN
	J = aO
	K = aP
	goto Q
x:
	if h == 0 {
		G = aa
		H = g
		I = ab
		J = ac
		K = ad
		goto Q
	}
	aL = g
	aM = aa
	F = h
	aN = ab
	aO = ac
	aP = ad
	goto w
S:
	aa = 0
	ab = cf
	ac = cg
	ad = ch
	goto x
j:
	ce = 0
	aa = c
	ab = ce
	ac = ce
	ad = Z
	goto x
T:
	ca = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ca {
		goto U
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cb
	if cb != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
U:
	dy = Fn6026(m)
	a = m.M
	if dy != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	cc = m.G1
	if t != 0 {
		goto aI
	}
	cd = 21920
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc + cd
	dz = m.G22
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, cc+45284, b+32)
	a = m.M
aH:
	cf = t
	cg = 0
	ch = 0
	goto S
aK:
	aK = 0
	aL = e
	aM = aK
	F = l
	aN = aH
	aO = aK
	aP = aK
	goto w
h:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto V
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
V:
	if h == 0 {
		goto y
	}
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto y
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if g == 0 {
		goto z
	}
	bz = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bz {
		goto z
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bA
	if bA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	L = k
	goto E
au:
	bt = m.T0[A].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if bt != 0 {
		W = n
		c = bt
		goto aw
	}
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto h
	}
	dd = m.G23
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn5933(m, bu, de)
	a = m.M
	if df != 0 {
		goto aL
	}
	aB = 0
	cf = aB
	cg = aB
	ch = aB
	goto S
H:
	*(*int32)(unsafe.Add(a, uint32(az))) = bs + 1
	aA = az
	goto I
av:
	if bp <= n {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16+n<<2)))
	br = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < br {
		aA = ay
		goto I
	}
	bs = br
	az = ay
	goto H
aL:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
M:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	e = bV
	l = bX
	goto i
ay:
	i = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if i != 0 {
		goto aM
	}
	Z = 0
	goto j
K:
	*(*int32)(unsafe.Add(a, uint32(aF))) = bN + 1
	C = aF
	D = bM
	goto L
aN:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bK + 1
aO:
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741824 <= bL {
		C = aE
		D = Y
		goto L
	}
	aF = aE
	bM = Y
	bN = bL
	goto K
J:
	if B < 3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	dj = m.G1
	dk = m.G22
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, dj+104371, b)
	a = m.M
	Z = 0
	goto j
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bH == 2 {
		goto aN
	}
	B = bH
	goto J
aP:
	aD = 0
	if B < aD {
		Z = aD
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	bI = m.G1
	if B == 1 {
		goto aQ
	}
	bJ = 21920
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bI + bJ
	dn = m.G22
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bI+45284, b+16)
	a = m.M
	Z = aD
	goto j
aQ:
	bJ = 104833
	goto aR
aM:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto W
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bR
	if bR != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
W:
	dq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	t = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if t == 0 {
		b9 = 0
		goto T
	}
	E = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if E == 0 {
		b9 = 1
		goto T
	}
	bS = 0
	dr = m.T0[aG].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	ds = Fn6023(m, dr, 2)
	a = m.M
	if !(bS <= ds) {
		aa = bS
		ab = t
		ac = i
		ad = E
		goto x
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		e = E
		l = t
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		e = E
		l = t
		goto i
	}
	bV = E
	bW = i
	bX = t
	goto M
N:
	goto aK
aB:
	dx = m.Env.PyList_Append(m, k, u)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < b7 {
		goto X
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = b8
	if b8 != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
X:
	aJ = 0
	if dx == aJ {
		n = W
		g = e
		h = l
		goto t
	}
	aL = e
	aM = u
	F = l
	aN = aH
	aO = aJ
	aP = aJ
	goto w
aI:
	cd = 104833
	goto aJ
}
func Fn7798(m *base.Module) int32 {
	a := m.M
	var aE, b, O, c, P, K, aF, aG, aH, aI, Q, u, aJ, aK, aL, aM int32
	var aN, R, n, aO, aP, aQ, aR, aS, aT, aU, S, i, aV, aW, aX, aY int32
	var aZ, a0, a1, a2, T, r, a3, a4, a5, a6, a7, a8, U, d, a9, ba int32
	var bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, V, v, bo int32
	var bp, bq, br, bs, W, o, bt, bu, bv, bw, bx, by, bz, X, e, bA int32
	var bB, bC, bD, bE, bF, bG, bH, bI, Y, f, bJ, bK, bL, bM, bN, bO int32
	var bP, bQ, bR, Z, g, bS, bT, bU, bV, bW, bX, bY, bZ, b0, aa, p int32
	var b1, b2, b3, b4, b5, b6, b7, ab, s, b8, b9, ca, cb, cc, cd, ac int32
	var w, ce, cf, cg, ch, ci, ad, x, cj, ck, cl, cm, cn, ae, y, co int32
	var cp, cq, cr, cs, af, z, ct, cu, cv, cw, cx, ag, j, cy, cz, cA int32
	var cB, cC, cD, cE, cF, ah, A, cG, cH, cI, cJ, cK, ai, B, cL, cM int32
	var cN, cO, cP, aj, C, cQ, ak, cR, cS, cT, al, q, cU, am, cV, cW int32
	var cX, cY, cZ, an, t, c0, c1, c2, c3, c4, c5, ao, D, c6, ap, c7 int32
	var c8, c9, aq, E, da, db, dc, dd, de, ar, F, df, dg, dh, di, dj int32
	var as, G, dk, dl, dm, dn, do, at, h, dp, dq, dr, ds, dt, du, dv int32
	var dw, dx, au, k, dy, dz, dA, dB, dC, dD, dE, dF, av, H, dG, dH int32
	var dI, dJ, dK, aw, I, dL, dM, dN, dO, dP, ax, l, dQ, dR, dS, dT int32
	var dU, dV, dW, dX, ay, az, aA, L, aB, N, aC, aD, J int32
	aE = m.G0
	b = aE - 176
	m.G0 = b
	O = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		J = O
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = P
	K = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[133])))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[134])))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[135])))
	Q = Fn7830(m, b+124, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[136]))) = Q
	if Q == P {
		goto a
	}
	u = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[133])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[139])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	R = Fn7830(m, b+120, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[145])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[146])))
	S = Fn7830(m, b+116, b+128, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147]))) = S
	if S == 0 {
		goto a
	}
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[143])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	T = Fn7830(m, b+112, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[133])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[154])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[151])))
	U = Fn7830(m, b+108, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155]))) = U
	if U == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	V = Fn7830(m, b+104, b+128, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168]))) = V
	if V == 0 {
		goto a
	}
	v = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[133])))
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[170])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[171])))
	W = Fn7830(m, b+100, b+128, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[172]))) = W
	if W == 0 {
		goto a
	}
	o = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[176])))
	X = Fn7830(m, b+96, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	Y = Fn7830(m, b+92, b+128, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	Z = Fn7830(m, b+88, b+128, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	aa = Fn7830(m, b+84, b+128, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	ab = Fn7830(m, b+80, b+128, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[209])))
	ac = Fn7830(m, b+76, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[210]))) = ac
	if ac == 0 {
		goto a
	}
	w = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[133])))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[212])))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[213])))
	ad = Fn7830(m, b+72, b+128, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[214]))) = ad
	if ad == 0 {
		goto a
	}
	x = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[133])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[216])))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[217])))
	ae = Fn7830(m, b+68, b+128, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[218]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[133])))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[220])))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[221])))
	af = Fn7830(m, b+64, b+128, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[222]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[133])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[224])))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[225])))
	ag = Fn7830(m, b+60, b+128, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[226]))) = ag
	if ag == 0 {
		goto a
	}
	j = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133])))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[230])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[231])))
	ah = Fn7830(m, b+56, b+128, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232]))) = ah
	if ah == 0 {
		goto a
	}
	A = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[234])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[235])))
	ai = Fn7830(m, b+52, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[236]))) = ai
	if ai == 0 {
		goto a
	}
	B = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[133])))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[238])))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[239])))
	aj = Fn7830(m, b+48, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[240]))) = aj
	if aj == 0 {
		goto a
	}
	C = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	ak = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	cR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[133])))
	cT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[243])))
	al = Fn7830(m, b+44, b+128, cS, ak, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[244]))) = al
	if al == 0 {
		goto a
	}
	q = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[133])))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[249])))
	an = Fn7830(m, b+40, b+128, cY, am, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250]))) = an
	if an == 0 {
		goto a
	}
	t = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[253])))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[254])))
	ao = Fn7830(m, b+36, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[255]))) = ao
	if ao == 0 {
		goto a
	}
	D = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	ap = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[133])))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[258])))
	aq = Fn7830(m, b+32, b+128, c8, ap, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[259]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[261])))
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[262])))
	ar = Fn7830(m, b+28, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[263]))) = ar
	if ar == 0 {
		goto a
	}
	F = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[133])))
	di = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[265])))
	dj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[262])))
	as = Fn7830(m, b+24, b+128, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[266]))) = as
	if as == 0 {
		goto a
	}
	G = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[133])))
	dn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[268])))
	do = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[269])))
	at = Fn7830(m, b+20, b+128, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[270]))) = at
	if at == 0 {
		goto a
	}
	h = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[274])))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[275])))
	au = Fn7830(m, b+16, b+128, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276]))) = au
	if au == 0 {
		goto a
	}
	k = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[204])))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[279])))
	av = Fn7830(m, b+12, b+128, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[280]))) = av
	if av == 0 {
		goto a
	}
	H = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[133])))
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[282])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[283])))
	aw = Fn7830(m, b+8, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[284]))) = aw
	if aw == 0 {
		goto a
	}
	I = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[133])))
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[202])))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[286])))
	ax = Fn7830(m, b+4, b+128, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[287]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[133])))
	dW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[289])))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[290])))
	ay = Fn7830(m, b, b+128, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[291]))) = ay
	if ay == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		J = 0
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	L = 0
	if aA == L {
		aD = L
		goto c
	}
	J = L
b:
	m.G0 = b + 176
	return J
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	J = aD
	goto b
a:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		J = O
		goto b
	}
	N = -1
	aC = aB + N
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		J = N
		goto b
	}
	aD = N
	goto c
}
func Fn10325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, cg, b, R, S, T, ao, U, ap, V, aq, W, ar, X, as, Y int32
	var ch, ci, at, cj, au, ck, av, q, aw, cl, ax, cm, ay, r, cn, Z int32
	var co, aa, cp, B, az, aA, C, aB, ab, ac, ad, aC, ae, aD, af, aE int32
	var cq, aF, cr, aG, ag, cs, aH, ct, aI, s, cu, aJ, aK, cv, cw, cx int32
	var e, f, aL, aM, aN, c, cy, ah, cz, t, aO, aP, cA, cB, cC, aQ int32
	var g, cD, aR, cE, aS, cF, cG, h, D, aT, cH, cI, ai, aj, aU, aV int32
	var aW, aX, n, u, aY, aZ, E, a0, a1, a2, a3, a4, a5, cJ, a6, cK int32
	var a7, cL, cM, a8, cN, a9, cO, ba, cP, cQ, bb, cR, bc, bd, be, bf int32
	var j, cS, bg, cT, bh, cU, cV, bi, bj, bk, cW, bl, bm, k, cX, bn int32
	var cY, bo, cZ, c0, bp, bq, br, bs, c1, ak, c2, v, bt, bu, c3, c4 int32
	var c5, bv, i, c6, c7, al, am, bw, bx, by, bz, bA, w, o, bB, bC int32
	var l, bD, bE, bF, bG, c8, bH, c9, bI, da, db, bJ, bK, bL, bM, bN int32
	var bO, x, y, bP, bQ, bR, bS, d, bT, p, F, bU, bV, G, bW, bX int32
	var H, bY, bZ, I, b0, b1, J, b2, b3, an, K, dc, dd, de, L, b4 int32
	var b5, N, b6, b7, O, b8, b9, P, ca, cb, Q, cc, cd, ce, z int32
	var cf, df, dg, dh int64
	_, _, _ = cu, cx, de
	A = 0
	cg = m.G0
	b = cg - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	cf = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cf
	R = m.G1
	df = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[292])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = df
	dg = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[293])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dg
	dh = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[294])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dh
	if l3 == A {
		goto r
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto e
	}
	if S == 0 {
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
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	cu = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto S
	}
	aJ = s + 5130
T:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if l2 < 3 {
		goto U
	}
	aK = 5
V:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aK
	cv = m.G12
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, s+104287, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto f
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b6 {
		goto f
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b7
	if b7 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
f:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b8 {
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b9
	if b9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
g:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto h
	}
	ca = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ca {
		goto h
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = cb
	if cb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto i
	}
	cc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cc {
		goto i
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = cd
	if cd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	ce = m.G1
	Fn10080(m, ce+76463, 1507, ce+2360)
	a = m.M
	z = 0
d:
	m.G0 = b + 128
	return z
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < b4 {
		goto c
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b5
	if b5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = an
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 80351
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21920
	dc = m.G12
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	de = m.Env.PyErr_Format(m, dd, K+104287, b+32)
	a = m.M
	goto e
b:
	aL = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b)+104))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	cy = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[295])))
	ah = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[296])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cy, ah, cz)
	a = m.M
	if t == 0 {
		goto W
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		g = t
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aO + 1
	g = t
x:
	cD = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[297])))
	cE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aS == 0 {
		goto X
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	h = cF
Y:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto Z
	}
	if 1073741823 < D {
		goto y
	}
	aT = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	cH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cI = m.G21
	if cH == cI {
		goto aa
	}
	n = 0
	u = h
	aY = b + 68
	aZ = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	E = Fn10092(m, u, aY, aZ)
	a = m.M
	if n == 0 {
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto k
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
z:
	if E != 0 {
		goto ac
	}
	d = 1508
a:
	bT = m.G1
	Fn10080(m, bT+76463, d, bT+2360)
	a = m.M
	p = 0
A:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bU {
		goto l
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bV
	if bV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bW {
		goto m
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bX
	if bX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto n
	}
	bY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bY {
		goto n
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bZ
	if bZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto o
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < b0 {
		goto o
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = b1
	if b1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
o:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		z = p
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < b2 {
		z = p
		goto d
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = b3
	if b3 != 0 {
		z = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto d
r:
	switch l2 + -3 {
	case 0:
		ab = 0
		ac = A
		goto B
	case 1:
		aA = A
		goto C
	case 2:
		goto ad
	default:
		goto R
	}
s:
	Y = 0
	ch = m.G1
	ci = Fn10172(m, l3, l1+l2<<2, b+64, Y, b+96, l2, S, ch+80351, Y)
	a = m.M
	if ci < Y {
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if at != 0 {
		q = at
		goto ae
	}
	cj = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < au {
		goto af
	}
	ck = m.G5
	*(*int32)(unsafe.Add(a, uint32(ck))) = au + 1
af:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = av
	q = av
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aw != 0 {
		r = aw
		goto ag
	}
	cl = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < ax {
		goto ah
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = ax + 1
ah:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	r = ay
ag:
	if 2 < uint32(l2) {
		e = q
		f = r
		goto b
	}
	cn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cn != 0 {
		goto ai
	}
	an = l2
	goto j
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto s
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto t
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto u
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto v
Q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	goto w
ai:
	Z = l2 + 1
	if Z == 3 {
		e = q
		f = r
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if co == 0 {
		an = Z
		goto j
	}
	aa = l2 + 2
	if aa == 3 {
		e = q
		f = r
		goto b
	}
	cp = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if cp == 0 {
		an = aa
		goto j
	}
	e = q
	f = r
	goto b
B:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aD {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aD + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aE {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aE + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if ab != 0 {
		ag = ab
		goto ar
	}
	cq = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < aF {
		goto as
	}
	cr = m.G5
	*(*int32)(unsafe.Add(a, uint32(cr))) = aF + 1
as:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	ag = aG
ar:
	if ac != 0 {
		e = ag
		f = ac
		goto b
	}
	cs = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < aH {
		goto at
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = aH + 1
at:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aI
	e = ag
	f = aI
	goto b
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aB {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aB + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	ab = C
	ac = aA
	goto B
ad:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < az {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = B
	aA = B
	goto C
S:
	aJ = s + 5883
	goto T
U:
	aK = 3
	goto V
W:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto D
	}
	cA = m.G16
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_GivenExceptionMatches(m, aP, cB)
	a = m.M
	if cC != 0 {
		goto aw
	}
	d = 1508
	goto a
D:
	aQ = Fn10099(m, ah)
	a = m.M
	if aQ != 0 {
		g = aQ
		goto x
	}
	d = 1508
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
X:
	cG = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	h = cG
	goto Y
E:
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	d = bS
	goto a
p:
	cS = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[300])))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cT)+76))
	if bh == 0 {
		goto ax
	}
	cU = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, j)
	a = m.M
	bi = cU
ay:
	if 0 <= bi {
		goto az
	}
	x = j
	y = 1511
F:
	bP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bP {
		d = y
		goto a
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bQ
	if bQ != 0 {
		d = y
		goto a
	}
	bR = x
	bS = y
	goto E
Z:
	if D <= 1073741823 {
		goto aA
	}
	d = 1508
	goto a
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aU {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aU + 1
aB:
	aV = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aV {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV + 1
aC:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	n = aj
	u = ai
	aY = b + 64
	aZ = 2
	goto ab
ac:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	cJ = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[298])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if a7 == 0 {
		goto aD
	}
	cL = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, aN)
	a = m.M
	a8 = cL
aE:
	if 0 <= a8 {
		goto aF
	}
	d = 1509
	goto a
aD:
	cM = m.Env.PyObject_SetAttr(m, c, a6, aN)
	a = m.M
	a8 = cM
	goto aE
aF:
	cN = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[299])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if ba == 0 {
		goto aG
	}
	cP = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, c, a9, aM)
	a = m.M
	bb = cP
aH:
	if 0 <= bb {
		goto aI
	}
	d = 1510
	goto a
aG:
	cQ = m.Env.PyObject_SetAttr(m, c, a9, aM)
	a = m.M
	bb = cQ
	goto aH
aI:
	cR = m.G5
	if e == cR {
		goto aJ
	}
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		j = e
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
	j = e
	goto p
aJ:
	bd = m.Env.PyList_New(m, int32(0))
	a = m.M
	if bd != 0 {
		j = bd
		goto p
	}
	d = 1511
	goto a
aA:
	be = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	bf = 1508
	if be != 0 {
		d = bf
		goto a
	}
	bR = g
	bS = bf
	goto E
ax:
	cV = m.Env.PyObject_SetAttr(m, c, bg, j)
	a = m.M
	bi = cV
	goto ay
az:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	cW = m.G5
	if f == cW {
		goto aK
	}
	bl = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bl {
		k = f
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bl + 1
	k = f
J:
	cX = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[301])))
	cY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(cY)+76))
	if bo == 0 {
		goto aL
	}
	cZ = m.T0[bo].(func(*base.Module, int32, int32, int32) int32)(m, c, bn, k)
	a = m.M
	bp = cZ
aM:
	if 0 <= bp {
		goto aN
	}
	x = k
	y = 1512
	goto F
aK:
	bm = m.Env.PyDict_New(m)
	a = m.M
	if bm != 0 {
		k = bm
		goto J
	}
	d = 1512
	goto a
aL:
	c0 = m.Env.PyObject_SetAttr(m, c, bn, k)
	a = m.M
	bp = c0
	goto aM
aN:
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto K
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	bs = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[295])))
	ak = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[302])))
	c2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, c1, ak, c2)
	a = m.M
	if v == 0 {
		goto aO
	}
	bt = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bt {
		i = v
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bt + 1
	i = v
L:
	c6 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c7 = m.G21
	if c6 == c7 {
		goto aP
	}
	bA = b + 68
	w = i
	o = 0
	bB = -2147483648
aQ:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	l = Fn10092(m, w, bA, bB)
	a = m.M
	if o == bC {
		goto q
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bD {
		goto q
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bE
	if bE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
q:
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto M
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
M:
	if l != 0 {
		goto aR
	}
	d = 1513
	goto a
aO:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto N
	}
	c3 = m.G16
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)))
	c5 = m.Env.PyErr_GivenExceptionMatches(m, bu, c4)
	a = m.M
	if c5 != 0 {
		goto aS
	}
	d = 1513
	goto a
N:
	bv = Fn10099(m, ak)
	a = m.M
	if bv != 0 {
		i = bv
		goto L
	}
	d = 1513
	goto a
aS:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto N
aP:
	al = *(*int32)(unsafe.Add(a, uint32(i)+8))
	am = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bw = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bw {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bw + 1
aT:
	bx = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bx {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bx + 1
aU:
	by = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < by {
		goto O
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bz
	if bz != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	bA = b + 64
	w = al
	o = am
	bB = 1
	goto aQ
aR:
	c8 = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[303])))
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bI = *(*int32)(unsafe.Add(a, uint32(c9)+76))
	if bI == 0 {
		goto aV
	}
	da = m.T0[bI].(func(*base.Module, int32, int32, int32) int32)(m, c, bH, l)
	a = m.M
	bJ = da
aW:
	if 0 <= bJ {
		goto aX
	}
	x = l
	y = 1513
	goto F
aV:
	db = m.Env.PyObject_SetAttr(m, c, bH, l)
	a = m.M
	bJ = db
	goto aW
aX:
	bK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bK {
		goto P
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bL
	if bL != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
P:
	bM = m.G5
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < bN {
		p = bM
		goto A
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = bN + 1
	p = bO
	goto A
}
func Fn10920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aH, cm, b, ae, I, aI, af, aJ, ag, aK, ah, aL, ai, aM, aj, aN int32
	var ak, cn, co, al, aO, am, aP, an, aQ, ao, aR, ap, aS, J, cp, cq int32
	var cr, aq, cs, ct, aT, ar, aU, as, cu, aV, aW, at, r, s, cv, cw int32
	var cx, cy, aX, aY, c, aZ, a0, a1, t, cz, cA, cB, cC, cD, a2, a3 int32
	var a4, au, a5, a6, av, aw, cE, cF, g, cG, y, cH, cI, ax, cJ, cK int32
	var cL, n, cM, cN, cO, cP, cQ, ay, a7, a8, cR, z, a9, ba, cS, cT int32
	var K, bb, bc, bd, be, az, bf, bg, aA, cU, cV, d, bh, cW, bi, cX int32
	var cY, cZ, c0, A, aB, bj, bk, c1, bl, c2, c3, c4, c5, c6, bm, c7 int32
	var bn, c8, B, bo, c9, bp, C, bq, br, da, db, bs, bt, bu, o, aC int32
	var bv, dc, dd, u, L, bw, bx, by, bz, bA, bB, e, de, df, dg, dh int32
	var bC, bD, N, O, di, dj, dk, dl, dm, aD, bE, bF, bG, dn, do, v int32
	var P, bH, bI, bJ, bK, k, dp, aE, bL, dq, dr, w, Q, bM, bN, bO int32
	var bP, l, ds, bQ, bR, dt, du, x, R, bS, bT, bU, bV, p, bW, bX int32
	var D, E, F, f, h, i, j, bY, dv, aF, aG, S, bZ, q, T, b0 int32
	var b1, U, b2, b3, V, b4, b5, W, b6, b7, X, b8, b9, G, Y, dw int32
	var dx, dy, Z, ca, cb, aa, cc, cd, ab, ce, cf, ac, cg, ch, ad, ci int32
	var cj, ck, H int32
	var cl, dz, dA, dB int64
	_, _, _ = cr, dm, dy
	aH = 0
	cm = m.G0
	b = cm - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	cl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cl
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cl
	ae = m.G1
	dz = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[304])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[305])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[306])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dB
	if l3 == aH {
		goto A
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto A
	}
	aI = l1 + l2<<2
	switch l2 {
	case 0:
		goto T
	case 1:
		goto B
	case 2:
		goto C
	case 3:
		goto D
	case 4:
		goto E
	case 5:
		goto U
	default:
	}
V:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 5
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J + 8940
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J + 21920
	cp = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, J+104287, b+16)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+116))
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
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab == 0 {
		goto o
	}
	ce = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ce {
		goto o
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = cf
	if cf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
o:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ac == 0 {
		goto p
	}
	cg = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < cg {
		goto p
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = ch
	if ch != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
p:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ad == 0 {
		goto q
	}
	ci = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ci {
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = cj
	if cj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
q:
	ck = m.G1
	Fn10711(m, ck+8927, 683, ck+2414)
	a = m.M
	H = 0
g:
	m.G0 = b + 144
	return H
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Z == 0 {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ca {
		goto f
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = cb
	if cb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 5
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Y + 8940
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y + 21920
	dw = m.G12
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = m.Env.PyErr_Format(m, dx, Y+104287, b+48)
	a = m.M
	goto e
W:
	G = s + 2
	goto b
X:
	G = s + 3
	goto b
h:
	aY = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
Y:
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cz = m.G5
	if aY == cz {
		goto Z
	}
	cA = m.G9
	if c == cA {
		goto F
	}
	cB = m.G10
	if c == cB {
		goto F
	}
	cC = m.G5
	if c != cC {
		goto aa
	}
F:
	cD = m.G9
	bd = base.B2i32(c == cD)
ab:
	if bd == 0 {
		o = c
		goto G
	}
	be = 685
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(az)+56))
	if bf == 0 {
		N = az
		O = be
		goto i
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		N = az
		O = be
		goto i
	}
	aA = 685
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[307])))
	d = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, c, cV)
	a = m.M
	if d == 0 {
		aD = aA
		goto r
	}
	bh = 0
	cW = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[308])))
	if d == bi {
		C = bh
		goto j
	}
	cX = m.G5
	if d != cX {
		goto ac
	}
	C = 1
j:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	if C == 0 {
		o = c
		goto G
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[308])))
	bs = m.Env.PyNumber_Add(m, db, c)
	a = m.M
	if bs == 0 {
		aD = aA
		goto r
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	o = bs
G:
	aC = 0
	bv = 686
	dc = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[309])))
	u = m.Env.PyNumber_Add(m, dd, aY)
	a = m.M
	if u == aC {
		D = o
		E = aC
		F = bv
		goto c
	}
	L = Fn10873(m, u, o)
	a = m.M
	if L == 0 {
		f = o
		h = u
		i = aC
		j = bv
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto J
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	by = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < by {
		e = L
		goto d
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bz
	if bz != 0 {
		e = L
		goto d
	}
	bA = o
	bB = L
ad:
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
	e = bB
d:
	de = m.G9
	if t == de {
		goto K
	}
	df = m.G10
	if t == df {
		goto K
	}
	dg = m.G5
	if t != dg {
		goto ae
	}
K:
	dh = m.G9
	bE = base.B2i32(t == dh)
af:
	if bE != 0 {
		goto ag
	}
	k = e
s:
	dp = m.G5
	if a1 != dp {
		goto ah
	}
	l = k
t:
	ds = m.G5
	if a0 != ds {
		goto ai
	}
	p = l
u:
	bW = *(*int32)(unsafe.Add(a, uint32(p)))
	if bW <= 1073741823 {
		goto aj
	}
	q = p
v:
	T = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if T == 0 {
		goto w
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
w:
	U = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if U == 0 {
		goto x
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b2 {
		goto x
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = b3
	if b3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if V == 0 {
		goto y
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < b4 {
		goto y
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = b5
	if b5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if W == 0 {
		goto z
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < b6 {
		goto z
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = b7
	if b7 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if X == 0 {
		H = q
		goto g
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b8 {
		H = q
		goto g
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = b9
	if b9 != 0 {
		H = q
		goto g
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	H = q
	goto g
L:
	aT = (1 - l2) & 3
	if aT == 0 {
		at = l2
		goto ak
	}
	ar = b + 112 + l2<<2
	aU = aT
	as = l2
al:
	cu = *(*int32)(unsafe.Add(a, uint32(ar)))
	if cu == 0 {
		G = as
		goto b
	}
	aV = as + 1
	aW = aU + -1
	if aW != 0 {
		ar = ar + 4
		aU = aW
		as = aV
		goto al
	}
	at = aV
ak:
	if uint32(l2+-2) < 3 {
		goto h
	}
	r = b + 112 + at<<2
	s = at
am:
	cv = *(*int32)(unsafe.Add(a, uint32(r)))
	if cv == 0 {
		G = s
		goto b
	}
	cw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if cw != 0 {
		goto an
	}
	G = s + 1
	goto b
T:
	aq = 0
	cs = m.G1
	ct = Fn10842(m, l3, aI, b+80, aq, b+112, l2, I, cs+8940, aq)
	a = m.M
	if ct < aq {
		goto e
	}
	goto L
A:
	if l2 != 5 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aP + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aQ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aR {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aR + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aS {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aS + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	goto h
B:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aN {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aN + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aj
	ak = 0
	cn = m.G1
	co = Fn10842(m, l3, aI, b+80, ak, b+112, l2, I, cn+8940, ak)
	a = m.M
	if co < ak {
		goto e
	}
	if 4 < uint32(l2) {
		goto h
	}
	goto L
C:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aM {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aM + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ai
	goto B
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ah
	goto C
E:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	goto D
U:
	af = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aJ + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = af
	goto E
an:
	cx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if cx == 0 {
		goto W
	}
	cy = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if cy == 0 {
		goto X
	}
	aX = s + 4
	if aX != 5 {
		r = r + 16
		s = aX
		goto am
	}
	goto h
M:
	if 1073741823 < aG {
		q = S
		goto v
	}
	bZ = aG + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = bZ
	if bZ != 0 {
		q = S
		goto v
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
	q = S
	goto v
a:
	Fn10673(m, h)
	a = m.M
	Fn10673(m, i)
	a = m.M
	bY = m.G1
	Fn10711(m, bY+8927, j, bY+2414)
	a = m.M
	dv = *(*int32)(unsafe.Add(a, uint32(f)))
	aF = f
	aG = dv
	S = 0
	goto M
c:
	f = D
	h = 0
	i = E
	j = F
	goto a
r:
	D = c
	E = 0
	F = aD
	goto c
i:
	di = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	dj = m.G1
	dk = m.G12
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, dj+61493, b)
	a = m.M
	aD = O
	goto r
Z:
	a4 = 687
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if a5 == 0 {
		N = au
		O = a4
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		N = au
		O = a4
		goto i
	}
	av = 0
	aw = 687
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[310])))
	g = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, cF)
	a = m.M
	if g != 0 {
		goto ay
	}
	f = c
	h = av
	i = 0
	j = aw
	goto a
aa:
	a2 = 0
	a3 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a2 <= a3 {
		bd = a3
		goto ab
	}
	D = c
	E = a2
	F = 685
	goto c
ay:
	cG = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[309])))
	cH = m.G5
	if y != cH {
		goto az
	}
	cI = m.G5
	if g != cI {
		goto k
	}
	z = 1
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto N
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
N:
	if z != 0 {
		goto aA
	}
	e = c
	goto d
aB:
	cR = m.Env.PyUnicode_Equal(m, g, y)
	a = m.M
	z = base.B2i32(cR != 0)
	goto l
k:
	n = m.Env.PyObject_RichCompare(m, g, y, int32(2))
	a = m.M
	if n == 0 {
		f = c
		h = av
		i = g
		j = aw
		goto a
	}
	cM = m.G9
	if n == cM {
		goto O
	}
	cN = m.G10
	if n == cN {
		goto O
	}
	cO = m.G5
	if n != cO {
		goto aC
	}
O:
	cP = m.G9
	ay = base.B2i32(n == cP)
aD:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto P
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
P:
	if 0 <= ay {
		z = ay
		goto l
	}
	D = c
	E = g
	F = aw
	goto c
az:
	ax = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = m.G29
	if ax == cJ {
		goto k
	}
	cK = m.G28
	if ax != cK {
		goto aE
	}
	if g != y {
		goto k
	}
	z = 1
	goto l
aE:
	cL = m.G27
	if ax != cL {
		goto k
	}
	if g != y {
		goto aB
	}
	z = 1
	goto l
aC:
	cQ = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	ay = cQ
	goto aD
aA:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[309])))
	K = m.Env.PyNumber_Add(m, cT, c)
	a = m.M
	if K == 0 {
		f = c
		h = av
		i = 0
		j = 688
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		e = K
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		e = K
		goto d
	}
	bA = c
	bB = K
	goto ad
ac:
	cY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cZ = m.G27
	if cY != cZ {
		goto aF
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c0 != 1 {
		goto aG
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aB = A & 32
	bj = int32(uint32(A)>>2) & 7
	if bj == 1 {
		goto aH
	}
	if bj != 2 {
		goto aI
	}
	if aB == 0 {
		goto aJ
	}
	if A&64 != 0 {
		goto aK
	}
	bk = 28
aL:
	c1 = int32(*(*uint16)(unsafe.Add(a, uint32(d+bk))))
	B = c1
m:
	if B == 47 {
		C = bh
		goto j
	}
aG:
	C = 1
	goto j
aF:
	bo = 0
	c9 = m.Env.PyObject_RichCompare(m, d, bi, int32(3))
	a = m.M
	bp = Fn10856(m, c9)
	a = m.M
	if bp < bo {
		f = c
		h = d
		i = bo
		j = aA
		goto a
	}
	C = bp
	goto j
aI:
	if aB == 0 {
		goto aM
	}
	if A&64 != 0 {
		goto aN
	}
	bm = 28
aO:
	bn = d + bm
aP:
	c8 = *(*int32)(unsafe.Add(a, uint32(bn)))
	B = c8
	goto m
aJ:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(c5))))
	B = c6
	goto m
aH:
	if aB == 0 {
		goto aQ
	}
	if A&64 != 0 {
		goto aR
	}
	bl = 28
aS:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(d+bl))))
	B = c2
	goto m
aK:
	bk = 20
	goto aL
aQ:
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	B = c4
	goto m
aR:
	bl = 20
	goto aS
aM:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bn = c7
	goto aP
aN:
	bm = 20
	goto aO
ae:
	bC = 0
	bD = m.Env.PyObject_IsTrue(m, t)
	a = m.M
	if bC <= bD {
		bE = bD
		goto af
	}
	f = e
	h = 0
	i = bC
	j = 689
	goto a
ag:
	bF = 0
	bG = 690
	dn = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[311])))
	v = m.Env.PyNumber_Add(m, t, do)
	a = m.M
	if v == 0 {
		f = e
		h = bF
		i = 0
		j = bG
		goto a
	}
	P = Fn10873(m, v, e)
	a = m.M
	if P == 0 {
		f = e
		h = bF
		i = v
		j = bG
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bH {
		goto Q
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bI
	if bI != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bJ {
		k = P
		goto s
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bK
	if bK != 0 {
		k = P
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = P
	goto s
ah:
	aE = 0
	bL = 692
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[312])))
	w = m.Env.PyNumber_Add(m, k, dr)
	a = m.M
	if w == aE {
		D = k
		E = aE
		F = bL
		goto c
	}
	Q = Fn10873(m, w, a1)
	a = m.M
	if Q == 0 {
		f = k
		h = w
		i = aE
		j = bL
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bM {
		goto R
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bN
	if bN != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
R:
	bO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bO {
		l = Q
		goto t
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bP
	if bP != 0 {
		l = Q
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = Q
	goto t
ai:
	bQ = 0
	bR = 694
	dt = m.G1
	du = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[313])))
	x = m.Env.PyNumber_Add(m, l, du)
	a = m.M
	if x == 0 {
		f = l
		h = bQ
		i = 0
		j = bR
		goto a
	}
	R = Fn10873(m, x, a0)
	a = m.M
	if R == 0 {
		f = l
		h = bQ
		i = x
		j = bR
		goto a
	}
	bS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bS {
		goto S
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bT
	if bT != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
S:
	bU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bU {
		p = R
		goto u
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bV
	if bV != 0 {
		p = R
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = R
	goto u
aj:
	bX = bW + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = bX
	aF = p
	aG = bX
	S = p
	goto M
}
func Fn10981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cy, b, aD, cz, ao, ap, aE, aq, aF, ar, cA, cB, aG, cC, S, aH int32
	var as, cD, T, cE, cF, cG, U, aI, aJ, V, aK, at, au, aL, cH, W int32
	var aM, s, g, X, aN, cI, cJ, Y, d, aO, aP, aQ, t, cK, aR, aS int32
	var aT, cL, cM, cN, Z, aU, aV, aW, aX, cO, cP, aY, aZ, aa, a0, cQ int32
	var av, ab, a1, cR, a2, aw, a3, a4, E, cS, cT, cU, cV, a5, a6, a7 int32
	var cW, cX, cY, ac, a8, ad, a9, ax, ba, ay, bb, bc, bd, F, G, H int32
	var be, bf, h, bg, bh, bi, cZ, c0, ae, k, bj, c1, u, c2, I, c3 int32
	var c4, bk, bl, bm, bn, bo, bp, c, e, f, bq, br, c5, c6, c7, c8 int32
	var bs, bt, bu, bv, bw, c9, da, db, dc, bx, by, bz, bA, dd, de, i int32
	var bB, bC, bD, df, dg, dh, di, bE, bF, bG, bH, bI, bJ, dj, dk, j int32
	var bK, bL, dl, dm, dn, do, bM, bN, bO, bP, dp, dq, bQ, bR, az, bS int32
	var bT, aA, l, af, bU, bV, bW, ag, J, ah, ai, aj, bX, bY, n, ak int32
	var bZ, b0, aB, al, aC, b1, b2, dr, ds, dt, du, dv, K, b3, b4, b5 int32
	var b6, b7, L, N, O, b8, b9, ca, cb, cc, cd, ce, cf, P, cg, ch int32
	var ci, cj, ck, o, p, q, r, v, w, x, y, z, cl, A, B, C int32
	var Q, D, cm, cn, co, cp, cq, cr, cs, ct, am, cu, cv, an, cw, cx int32
	var R int32
	var dw int64
	_, _, _, _, _, _ = cG, cK, cN, cV, cY, dv
	cy = m.G0
	b = cy - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aD = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cz
	dw = *(*int64)(unsafe.Add(a, uint32(aD)+uint32(_consts[315])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	if l3 == 0 {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ao < 0 {
		goto g
	}
	if ao == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto Y
	default:
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 5952
	cK = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto aa
	}
	aR = t + 5130
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 1 {
		goto ac
	}
	aS = 2
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	if l2 < 1 {
		goto ae
	}
	aT = t + 21920
af:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aT
	cL = m.G12
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = m.Env.PyErr_Format(m, cM, t+104287, b)
	a = m.M
c:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Z == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
h:
	aW = m.G1
	Fn10711(m, aW+5939, 1336, aW+2414)
	a = m.M
	R = 0
d:
	m.G0 = b + 128
	return R
i:
	if C == 0 {
		goto j
	}
	cm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < cm {
		goto j
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = cn
	if cn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if B == 0 {
		goto k
	}
	co = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < co {
		goto k
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cp
	if cp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	if D == 0 {
		goto l
	}
	cq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cq {
		goto l
	}
	cr = cq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cr
	if cr != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	cs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < cs {
		goto w
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ct
	if ct != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
w:
	am = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if am == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cu {
		goto m
	}
	cv = cu + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cv
	if cv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
m:
	an = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if an == 0 {
		R = A
		goto d
	}
	cw = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cw {
		R = A
		goto d
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cx
	if cx != 0 {
		R = A
		goto d
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
	R = A
	goto d
b:
	cl = m.G1
	Fn10711(m, cl+5939, x, cl+2414)
	a = m.M
	A = 0
	B = v
	C = w
	Q = y
	D = z
	goto i
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cO = m.G31
	if aX == cO {
		goto ah
	}
	cP = m.G32
	if aX != cP {
		goto ai
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aY != 3 {
		E = aY
		goto x
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a0 {
		av = aZ
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a0 + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = cQ
aj:
	ab = *(*int32)(unsafe.Add(a, uint32(av)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		a2 = av
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
	cR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a2 = cR
ak:
	aw = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(aw)))
	if a3 <= 1073741823 {
		ay = aw
		bb = ab
		bc = aa
		bd = a3
		goto y
	}
	F = aw
	G = ab
	H = aa
z:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		c = F
		e = G
		f = H
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf == 0 {
		bm = d
		bn = F
		bo = G
		bp = H
		goto A
	}
	c = F
	e = G
	f = H
e:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto B
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	c5 = m.G9
	if e == c5 {
		goto C
	}
	c6 = m.G10
	if e == c6 {
		goto C
	}
	c7 = m.G5
	if e != c7 {
		goto al
	}
C:
	c8 = m.G9
	bt = base.B2i32(e == c8)
am:
	if bt != 0 {
		goto an
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bu + 1
ao:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		n = c
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		n = c
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	n = c
n:
	ak = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if ak != 0 {
		goto ap
	}
	v = c
	w = e
	x = 1350
	y = n
	z = Y
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+120))
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 1
	if X == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = X + 2
D:
	aN = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = g
	Y = 0
	d = m.Env.PyObject_VectorcallMethod(m, cJ, b+104, int32(-2147483646), Y)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	if d != 0 {
		goto ag
	}
	aQ = 0
	v = aQ
	w = aQ
	x = 1341
	y = g
	z = Y
	goto b
t:
	switch l2 + -1 {
	case 0:
		at = 0
		goto F
	case 1:
		goto aq
	default:
		goto Z
	}
g:
	U = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if U == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
u:
	ar = 0
	cA = m.G1
	cB = Fn10842(m, l3, l1+l2<<2, b+104, ar, b+120, l2, ao, cA+5952, ar)
	a = m.M
	if cB < ar {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aG != 0 {
		as = aG
		goto ar
	}
	cC = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[316])))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aH {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aH + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	as = S
ar:
	if l2 != 0 {
		s = as
		goto f
	}
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD != 0 {
		s = as
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T + 5952
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = T + 104833
	cE = m.G12
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, T+104287, b+80)
	a = m.M
	goto g
v:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aF {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aF + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aq
	goto u
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aE {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aE + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ap
	goto v
F:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aL {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aL + 1
av:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = au
	if at != 0 {
		s = at
		goto f
	}
	cH = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[316])))
	aM = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aM {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aM + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	s = W
	goto f
aq:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aK {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	at = V
	goto F
aa:
	aR = t + 5883
	goto ab
ac:
	aS = 1
	goto ad
ae:
	aT = t + 104833
	goto af
a:
	v = o
	w = p
	x = q
	y = r
	z = 0
	goto b
G:
	o = 0
	p = cc
	q = 1341
	r = g
	goto a
H:
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
	o = ck
	p = ci
	q = cj
	r = cg
	goto a
I:
	if N == 0 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b8 {
		goto o
	}
	b9 = b8 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b9
	if b9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if O == 0 {
		goto p
	}
	ca = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ca {
		goto p
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = cb
	if cb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	cc = 0
	if L == cc {
		goto G
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < cd {
		goto G
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ce
	cf = 1341
	P = 0
	if ce != 0 {
		v = P
		w = P
		x = cf
		y = g
		z = P
		goto b
	}
	cg = g
	ch = L
	ci = P
	cj = cf
	ck = P
	goto H
J:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < b6 {
		goto K
	}
	b7 = b6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = b7
	if b7 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
K:
	L = b5
	N = b4
	O = b3
	goto I
q:
	b1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < b1 {
		goto L
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = b2
	if b2 != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
L:
	dr = Fn10874(m)
	a = m.M
	if dr != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aB
	ds = m.G1
	dt = m.G22
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	dv = m.Env.PyErr_Format(m, du, ds+45284, b+64)
	a = m.M
ay:
	K = 0
	if k == K {
		L = K
		N = al
		O = K
		goto I
	}
	b3 = K
	b4 = al
	b5 = K
	goto J
r:
	bX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bX {
		goto az
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bY
	if bY == 0 {
		cg = ag
		ch = J
		ci = ah
		cj = ai
		ck = aj
		goto H
	}
az:
	v = aj
	w = ah
	x = ai
	y = ag
	z = Y
	goto b
A:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	c = bn
	e = bo
	f = bp
	goto e
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bh {
		goto M
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bi
	if bi != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
M:
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(c0)+112))
	k = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if k != 0 {
		goto aB
	}
	bj = 0
	aB = cZ + 21920
	al = bj
	aC = bj
	goto q
N:
	bg = 0
	ag = g
	J = d
	ah = bg
	ai = 1341
	aj = bg
	goto r
ai:
	h = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if h != 0 {
		goto aA
	}
	goto N
y:
	*(*int32)(unsafe.Add(a, uint32(ay))) = bd + 1
	F = ay
	G = bb
	H = bc
	goto z
aC:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a8 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a8 + 1
aD:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a9 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a9 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a9 + 1
aE:
	ax = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741824 <= ba {
		F = ax
		G = ad
		H = ac
		goto z
	}
	ay = ax
	bb = ad
	bc = ac
	bd = ba
	goto y
x:
	if E < 4 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 3
	cS = m.G1
	cT = m.G22
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+104371, b+32)
	a = m.M
	goto N
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a4 == 3 {
		goto aC
	}
	E = a4
	goto x
aF:
	a5 = 0
	if E < a5 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	a6 = m.G1
	if E == 1 {
		goto aH
	}
	a7 = 21920
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6 + a7
	cW = m.G22
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = m.Env.PyErr_Format(m, cX, a6+45284, b+48)
	a = m.M
aG:
	ag = g
	J = d
	ah = a5
	ai = 1341
	aj = 0
	goto r
aH:
	a7 = 104833
	goto aI
aB:
	c1 = m.G1
	u = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if u == 0 {
		aB = c1 + 104833
		al = 0
		aC = 1
		goto q
	}
	c2 = m.G1
	I = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if I == 0 {
		aB = c2 + 21920
		al = u
		aC = 2
		goto q
	}
	c3 = m.T0[ae].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	c4 = Fn10872(m, c3, 3)
	a = m.M
	if c4 < 0 {
		b3 = I
		b4 = u
		b5 = h
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		c = I
		e = u
		f = k
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		c = I
		e = u
		f = k
		goto e
	}
	bm = h
	bn = I
	bo = u
	bp = k
	goto A
al:
	bs = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= bs {
		bt = bs
		goto am
	}
	o = c
	p = e
	q = 1342
	r = f
	goto a
an:
	c9 = m.G9
	if c == c9 {
		goto O
	}
	da = m.G10
	if c == da {
		goto O
	}
	db = m.G5
	if c != db {
		goto aJ
	}
O:
	dc = m.G9
	by = base.B2i32(c == dc)
aK:
	if by != 0 {
		goto aL
	}
	n = f
	goto n
aJ:
	bx = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bx {
		by = bx
		goto aK
	}
	o = c
	p = e
	q = 1344
	r = f
	goto a
aL:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bz + 1
aM:
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	dd = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	i = m.Env.PyObject_VectorcallMethod(m, de, b+104, int32(-2147483647), bA)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bB {
		goto P
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bC
	if bC != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
P:
	bD = 1345
	if i == 0 {
		o = c
		p = e
		q = bD
		r = f
		goto a
	}
	df = m.G9
	if i == df {
		goto Q
	}
	dg = m.G10
	if i == dg {
		goto Q
	}
	dh = m.G5
	if i != dh {
		goto aN
	}
Q:
	di = m.G9
	bF = base.B2i32(i == di)
aO:
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		goto R
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
R:
	if bF == 0 {
		goto S
	}
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bI {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bI + 1
aP:
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bJ
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	j = m.Env.PyObject_VectorcallMethod(m, dk, b+104, int32(-2147483647), bJ)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bK {
		goto T
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bL
	if bL != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
T:
	if j == 0 {
		o = c
		p = e
		q = bD
		r = f
		goto a
	}
	dl = m.G9
	if j == dl {
		goto U
	}
	dm = m.G10
	if j == dm {
		goto U
	}
	dn = m.G5
	if j != dn {
		goto aQ
	}
U:
	do = m.G9
	bN = base.B2i32(j == do)
aR:
	bO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bO {
		goto V
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bP
	if bP != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
V:
	if bN == 0 {
		goto S
	}
	dp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dq = m.G28
	if dp != dq {
		goto aS
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if bQ < 1073741824 {
		bT = bQ
		aA = c
		goto W
	}
	l = c
s:
	af = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if af != 0 {
		goto aT
	}
	v = c
	w = e
	x = 1349
	y = f
	z = l
	goto b
X:
	ag = f
	J = bW
	ah = e
	ai = 1345
	aj = c
	goto r
aN:
	bE = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if bE < 0 {
		bW = i
		goto X
	}
	bF = bE
	goto aO
W:
	*(*int32)(unsafe.Add(a, uint32(aA))) = bT + 1
	l = aA
	goto s
S:
	az = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < bS {
		l = az
		goto s
	}
	bT = bS
	aA = az
	goto W
aQ:
	bM = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if bM < 0 {
		bW = j
		goto X
	}
	bN = bM
	goto aR
aS:
	bR = m.Env.PyNumber_Long(m, c)
	a = m.M
	if bR != 0 {
		l = bR
		goto s
	}
	o = c
	p = e
	q = 1346
	r = f
	goto a
aT:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bU {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bU + 1
aU:
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = f
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bV {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bV + 1
aV:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = l
	A = af
	B = c
	C = e
	Q = f
	D = l
	goto i
ap:
	bZ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bZ {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bZ + 1
aW:
	*(*int32)(unsafe.Add(a, uint32(ak)+16)) = n
	b0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < b0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = b0 + 1
aX:
	*(*int32)(unsafe.Add(a, uint32(ak)+20)) = s
	A = ak
	B = c
	C = e
	Q = n
	D = 0
	goto i
}
func Fn11239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ck, b, ax, cl, K, ay, aa, az, ab, aA, cm, cn, ac, aB, ad, aC int32
	var L, co, cp, cq, cr, cs, aD, ae, af, aE, ct, aF, aG, ag, s, t int32
	var cu, cv, cw, cx, aH, i, aI, ah, cy, cz, aJ, cA, aK, cB, cC, ai int32
	var cD, cE, aL, cF, aM, cG, cH, cI, cJ, x, aN, aO, u, cK, cL, aP int32
	var g, aQ, cM, aR, cN, aS, cO, cP, n, aT, v, aU, aV, cQ, cR, o int32
	var aW, cS, cT, c, aX, aY, aZ, a0, a1, a2, a3, cU, a4, cV, a5, aj int32
	var cW, cX, y, a6, a7, cY, cZ, c0, a8, h, a9, c1, ba, c2, bb, bc int32
	var bd, c3, ak, c4, z, be, bf, c5, c6, c7, bg, l, p, N, bh, bi int32
	var bj, bk, c8, al, c9, A, bl, bm, da, db, dc, bn, q, r, bo, bp int32
	var bq, br, bs, dd, am, de, B, bt, bu, df, dg, dh, bv, bw, bx, j int32
	var di, by, dj, bz, dk, dl, k, bA, bB, dm, dn, an, ao, bC, bD, bE int32
	var bF, C, bG, w, bH, bI, bJ, bK, bL, bM, O, P, bN, bO, bP, D int32
	var ap, aq, E, ar, as, bQ, bR, at, au, av, aw, Q, R, S, T, bS int32
	var bT, bU, bV, bW, bX, d, e, f, bY, F, G, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, U, H, b9, ca, V, cb, cc, W, cd, ce, I int32
	var X, do, dp, dq, Y, cf, cg, Z, ch, ci, cj, J int32
	var dr int64
	_, _ = cq, dq
	ck = m.G0
	b = ck - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ax = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dr = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[321])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dr
	if l3 == 0 {
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto c
	}
	if K == 0 {
		goto n
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto Q
	case 1:
		goto o
	case 2:
		goto R
	default:
	}
S:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 96640
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 21920
	co = m.G12
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, L+104287, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto g
	}
	ch = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ch {
		goto g
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = ci
	if ci != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
g:
	cj = m.G1
	Fn11017(m, cj+96635, 764, cj+2551)
	a = m.M
	J = 0
e:
	m.G0 = b + 80
	return J
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < cf {
		goto d
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cg
	if cg != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 96640
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 21920
	do = m.G12
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, X+104287, b+32)
	a = m.M
	goto c
T:
	I = s + 2
	goto b
U:
	I = s + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aI + 1
V:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cy = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+87)))
	if cz&16 != 0 {
		goto W
	}
	u = i
h:
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[322])))
	aP = 0
	g = Fn11003(m, cL, aP, aP)
	a = m.M
	if g != 0 {
		goto X
	}
	b6 = 768
	b7 = u
Y:
	b8 = m.G1
	Fn11017(m, b8+96635, b6, b8+2551)
	a = m.M
	U = b7
	H = 0
Z:
	b9 = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < b9 {
		goto p
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = ca
	if ca != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
p:
	V = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if V == 0 {
		goto i
	}
	cb = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < cb {
		goto i
	}
	cc = cb + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = cc
	if cc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W == 0 {
		J = H
		goto e
	}
	cd = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < cd {
		J = H
		goto e
	}
	ce = cd + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = ce
	if ce != 0 {
		J = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	J = H
	goto e
q:
	aD = (2 - l2) & 3
	if aD == 0 {
		ag = l2
		goto aa
	}
	ae = l2
	af = b + 56 + l2<<2
	aE = aD
ab:
	ct = *(*int32)(unsafe.Add(a, uint32(af)))
	if ct == 0 {
		I = ae
		goto b
	}
	aF = ae + 1
	aG = aE + -1
	if aG != 0 {
		ae = aF
		af = af + 4
		aE = aG
		goto ab
	}
	ag = aF
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	s = ag
	t = b + 56 + ag<<2
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(t)))
	if cu == 0 {
		I = s
		goto b
	}
	cv = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cv != 0 {
		goto ad
	}
	I = s + 1
	goto b
Q:
	cr = m.G1
	cs = Fn11118(m, l3, ay, b+64, b+56, l2, K, cr+96640)
	a = m.M
	if cs < 0 {
		goto c
	}
	goto q
n:
	if l2 != 2 {
		goto S
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aB {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aB + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto f
o:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aA {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aA + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ab
	cm = m.G1
	cn = Fn11118(m, l3, ay, b+64, b+56, l2, K, cm+96640)
	a = m.M
	if cn < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
R:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	goto o
ad:
	cw = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cw == 0 {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cx == 0 {
		goto U
	}
	aH = s + 4
	if aH != 2 {
		s = aH
		t = t + 16
		goto ac
	}
	goto f
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aJ = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	aK = b + 68
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[324])))
	cC = m.G35
	ai = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cB != ai {
		goto ai
	}
	aL = 24
aj:
	cF = m.G35
	aM = *(*int32)(unsafe.Add(a, uint32(cF+aL)))
	if aM == 0 {
		goto r
	}
	cG = m.G35
	cH = m.T0[aM].(func(*base.Module, int32, int32, int32, int32) int32)(m, cG, aK, -2147483646, 0)
	a = m.M
	x = cH
ak:
	if x != 0 {
		goto al
	}
	b6 = 767
	b7 = i
	goto Y
r:
	cI = m.G35
	cJ = m.Env.PyObject_VectorcallDict(m, cI, aK, int32(-2147483646), int32(0))
	a = m.M
	x = cJ
	goto ak
ai:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+85)))
	if cD&8 == 0 {
		goto r
	}
	cE = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	aL = cE
	goto aj
al:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		u = x
		goto h
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		u = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	u = x
	goto h
X:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ + 1
am:
	cM = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[325])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aS == 0 {
		goto an
	}
	cO = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, ah, aR)
	a = m.M
	n = cO
ao:
	aT = 0
	if n != 0 {
		goto ap
	}
	O = 0
	P = aT
s:
	bN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bN {
		goto t
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bO
	if bO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	bP = 769
	D = 0
	if P == D {
		at = D
		au = D
		av = O
		aw = bP
		goto aq
	}
	ap = D
	aq = O
	E = P
	ar = bP
	as = D
u:
	bQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bQ {
		goto v
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bR
	if bR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	at = ap
	au = as
	av = aq
	aw = ar
aq:
	if av == 0 {
		d = at
		e = au
		f = aw
		goto a
	}
	Q = at
	R = au
	S = av
	T = aw
ar:
	bS = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bS {
		d = Q
		e = R
		f = T
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bT
	if bT != 0 {
		d = Q
		e = R
		f = T
		goto a
	}
	bU = Q
	bV = R
	bW = S
	bX = T
as:
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
	d = bU
	e = bV
	f = bX
a:
	bY = m.G1
	Fn11017(m, bY+96635, f, bY+2551)
	a = m.M
	F = d
	G = e
	bZ = 0
at:
	b0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < b0 {
		goto w
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = b1
	if b1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	if F == 0 {
		goto j
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < b2 {
		goto j
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = b3
	if b3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	if G == 0 {
		goto k
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < b4 {
		goto k
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = b5
	if b5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	U = u
	H = bZ
	goto Z
an:
	cP = m.Env.PyObject_GetAttr(m, ah, aR)
	a = m.M
	n = cP
	goto ao
ap:
	v = Fn11125(m, n, u)
	a = m.M
	if v == 0 {
		O = 0
		P = n
		goto s
	}
	aU = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	cQ = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	cR = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[326])))
	if o == 0 {
		O = v
		P = aT
		goto s
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aW + 1
au:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[327])))
	c = m.Env.PyObject_VectorcallMethod(m, cT, b+64, int32(-2147483646), o)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if c == 0 {
		a3 = 0
		d = a3
		e = a3
		f = 769
		goto a
	}
	cU = m.G28
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a4 {
		goto av
	}
	cV = m.G28
	*(*int32)(unsafe.Add(a, uint32(cV))) = a4 + 1
av:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aw:
	aj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, cX, b+64, int32(-2147483647), aj)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	cY = m.G28
	if y == 0 {
		ap = c
		aq = 0
		E = cY
		ar = 770
		as = aj
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[329])))
	a8 = m.G28
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	h = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		goto C
	}
	c1 = m.G28
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ba
	if ba != 0 {
		goto C
	}
	c2 = m.G28
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
D:
	if h == 0 {
		d = c
		e = 0
		f = 770
		goto a
	}
	bd = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[330])))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[331])))
	c4 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, c3, ak, c4)
	a = m.M
	if z == 0 {
		goto ax
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		l = z
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
	l = z
E:
	p = Fn11135(m, h, l, 1)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if p == 0 {
		goto ay
	}
	if 1073741823 < N {
		goto F
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	bk = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[330])))
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[332])))
	c9 = *(*int32)(unsafe.Add(a, uint32(al)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, c8, al, c9)
	a = m.M
	if A == 0 {
		goto az
	}
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		q = A
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bl + 1
	q = A
H:
	r = Fn11132(m, p, q, 1)
	a = m.M
	if r != 0 {
		goto aA
	}
	Q = c
	R = p
	S = q
	T = 772
	goto ar
ax:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto I
	}
	c5 = m.G16
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_GivenExceptionMatches(m, bf, c6)
	a = m.M
	if c7 != 0 {
		goto aB
	}
	d = c
	e = h
	f = 771
	goto a
I:
	bg = Fn11023(m, ak)
	a = m.M
	if bg != 0 {
		l = bg
		goto E
	}
	d = c
	e = h
	f = 771
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	d = c
	e = p
	f = 772
	goto a
l:
	di = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[333])))
	dj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bz == 0 {
		goto aC
	}
	dk = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, j, by)
	a = m.M
	k = dk
aD:
	if k != 0 {
		goto aE
	}
	ap = c
	aq = 0
	E = j
	ar = 773
	as = r
	goto u
ay:
	if N <= 1073741823 {
		goto aF
	}
	d = c
	e = h
	f = 771
	goto a
az:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto aG
	}
	da = m.G16
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bm, db)
	a = m.M
	if dc == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bn = Fn11023(m, al)
	a = m.M
	if bn == 0 {
		goto J
	}
	q = bn
	goto H
aA:
	bo = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bo {
		goto K
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bp
	if bp != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	bq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bq {
		goto L
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = br
	if br != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
L:
	bs = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[330])))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[334])))
	de = *(*int32)(unsafe.Add(a, uint32(am)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, dd, am, de)
	a = m.M
	if B == 0 {
		goto aH
	}
	bt = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bt {
		j = B
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bt + 1
	j = B
	goto l
aH:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu == 0 {
		goto M
	}
	df = m.G16
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = m.Env.PyErr_GivenExceptionMatches(m, bu, dg)
	a = m.M
	if dh != 0 {
		goto aI
	}
	d = c
	e = r
	f = 773
	goto a
M:
	bv = Fn11023(m, am)
	a = m.M
	if bv != 0 {
		j = bv
		goto l
	}
	d = c
	e = r
	f = 773
	goto a
aI:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto M
aF:
	bw = N + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bw
	bx = 771
	if bw != 0 {
		d = c
		e = h
		f = bx
		goto a
	}
	bU = c
	bV = h
	bW = l
	bX = bx
	goto as
aC:
	dl = m.Env.PyObject_GetAttr(m, j, by)
	a = m.M
	k = dl
	goto aD
aE:
	bA = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bA {
		goto N
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bB
	if bB != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
N:
	dm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	dn = m.G21
	if dm == dn {
		goto aJ
	}
	C = k
	bG = b + 68
	w = 0
	bH = -2147483647
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	bI = Fn11007(m, C, bG, bH)
	a = m.M
	if w == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	bL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bL {
		goto O
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bM
	if bM != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
O:
	if bI != 0 {
		F = c
		G = r
		bZ = bI
		goto at
	}
	d = c
	e = r
	f = 773
	goto a
aJ:
	an = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bC {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bC + 1
aL:
	bD = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bD {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bD + 1
aM:
	bE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bE {
		goto P
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bF
	if bF != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
P:
	C = an
	bG = b + 64
	w = ao
	bH = 2
	goto aK
}
func Fn11581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cT, b, f, ap, aq, ar, aR, as, aS, aT, cU, cV, aU, cW, aV, cX int32
	var P, aW, at, au, aX, cY, aY, cZ, p, c0, aZ, a0, a1, c1, c2, c3 int32
	var Q, a2, a3, R, a4, a5, a6, a7, a8, a9, c, q, ba, bb, c4, c5 int32
	var av, bc, c6, c7, r, E, c8, c9, F, S, s, bd, be, da, bf, db int32
	var bg, dc, dd, g, bh, bi, bj, G, de, df, dg, aw, t, ax, bk, dh int32
	var h, bl, bm, di, dj, T, U, bn, bo, bp, bq, br, H, u, bs, bt int32
	var ay, bu, bv, bw, bx, by, bz, bA, bB, bC, dk, bD, dl, dm, dn, do int32
	var d, bE, dp, dq, bF, dr, bG, bH, bI, bJ, l, bK, bL, ds, dt, az int32
	var aA, bM, bN, du, V, W, I, aB, aC, bO, k, bP, bQ, J, i, j int32
	var dv, aD, bR, bS, aE, bT, bU, aF, bV, dw, aG, dx, K, bW, bX, dy int32
	var dz, dA, bY, e, dB, bZ, dC, b0, dD, dE, v, b1, dF, dG, X, aH int32
	var b2, b3, b4, b5, L, b6, b7, b8, b9, dH, Y, ca, cb, cc, cd, ce int32
	var cf, N, dI, cg, ch, ci, cj, Z, aa, ab, ck, cl, cm, cn, aI, aJ int32
	var co, cp, cq, cr, cs, ct, cu, w, x, y, z, aK, aL, aM, aN, aO int32
	var cv, ac, ad, ae, af, A, aP, B, ag, cw, cx, cy, cz, ah, cA, cB int32
	var cC, cD, cE, aQ, ai, aj, ak, al, am, cF, cG, n, o, C, D, cH int32
	var cI, cJ, cK, cL, cM, an, cN, cO, ao, cP, cQ, cR, cS, O int32
	_, _, _ = c0, c3, dn
	cT = m.G0
	b = cT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto U
	}
	O = 0
c:
	m.G0 = b + 80
	return O
U:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	if l3 == ap {
		goto w
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aq <= -1 {
		goto a
	}
	if aq == 0 {
		goto w
	}
	switch l2 + -1 {
	case 0:
		goto x
	case 1:
		goto V
	default:
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 52247
	c0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aZ = p + 5130
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aZ
	if l2 < 1 {
		goto Z
	}
	a0 = 2
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	if l2 < 1 {
		goto ab
	}
	a1 = p + 21920
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	c1 = m.G12
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, p+104287, b)
	a = m.M
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a6 {
		goto y
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	a8 = m.G1
	Fn11364(m, a8+52097, 410, a8+2380)
	a = m.M
	O = 0
	goto c
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bb + 1
ad:
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if c4 == 0 {
		goto ae
	}
	c5 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[335])))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		r = av
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[335])))
	r = c7
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	c8 = m.G12
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	F = Fn11362(m, c9, b+60, -2147483647, E)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	S = 414
	if F == E {
		w = c
		x = E
		y = r
		z = S
		goto b
	}
	s = 0
	Fn11398(m, F, s, s, s)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		w = c
		x = s
		y = r
		z = S
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		w = c
		x = s
		y = r
		z = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = c
	x = s
	y = r
	z = S
b:
	aK = 0
	aL = w
	aM = x
	aN = y
	aO = z
z:
	cv = 0
	ac = cv
	ad = aK
	ae = aL
	af = aM
	A = aN
	aP = aO
	B = cv
A:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ag == 0 {
		goto h
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cw {
		goto h
	}
	cx = cw + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = cx
	if cx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
h:
	if B == 0 {
		goto i
	}
	cy = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < cy {
		goto i
	}
	cz = cy + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cz
	if cz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ah == 0 {
		goto j
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < cA {
		goto j
	}
	cB = cA + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = cB
	if cB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
j:
	cC = m.G1
	Fn11364(m, cC+52097, aP, cC+2380)
	a = m.M
	if A == 0 {
		goto k
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < cD {
		goto k
	}
	cE = cD + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = cE
	if cE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	aQ = 0
	if af == aQ {
		n = ac
		o = ad
		C = aQ
		D = ae
		goto l
	}
	ai = ac
	aj = ad
	ak = aQ
	al = ae
	am = af
ag:
	cF = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < cF {
		n = ai
		o = aj
		C = ak
		D = al
		goto l
	}
	cG = cF + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = cG
	if cG != 0 {
		n = ai
		o = aj
		C = ak
		D = al
		goto l
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	n = ai
	o = aj
	C = ak
	D = al
l:
	if o == 0 {
		goto m
	}
	cH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < cH {
		goto m
	}
	cI = cH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = cI
	if cI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	if n == 0 {
		goto n
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < cJ {
		goto n
	}
	cK = cJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = cK
	if cK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	cL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < cL {
		goto B
	}
	cM = cL + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cM
	if cM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
B:
	an = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if an == 0 {
		goto o
	}
	cN = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < cN {
		goto o
	}
	cO = cN + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = cO
	if cO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ao == 0 {
		goto p
	}
	cP = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < cP {
		goto p
	}
	cQ = cP + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = cQ
	if cQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
p:
	cR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= cR {
		O = C
		goto c
	}
	cS = cR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = cS
	if cS != 0 {
		O = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	O = C
	goto c
d:
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a9
	c = a9
	goto g
ah:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if Q == 0 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < a2 {
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto a
w:
	switch l2 + -1 {
	case 0:
		at = ap
		goto C
	case 1:
		goto ai
	default:
		goto W
	}
x:
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < aS {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = aS + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = as
	aT = 0
	cU = m.G1
	cV = Fn11492(m, l3, l1+l2<<2, b+56, f, b+48, aT, aq, cU+52247, 1)
	a = m.M
	if cV < aT {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aU != 0 {
		c = aU
		goto g
	}
	cW = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < aV {
		goto d
	}
	cX = m.G5
	*(*int32)(unsafe.Add(a, uint32(cX))) = aV + 1
	goto d
V:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aR {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aR + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ar
	goto x
C:
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	aX = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < aX {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = aX + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = au
	if at != 0 {
		c = at
		goto g
	}
	cY = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < aY {
		goto d
	}
	cZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(cZ))) = aY + 1
	goto d
ai:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aW {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aW + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	at = P
	goto C
X:
	aZ = p + 5883
	goto Y
Z:
	a0 = 1
	goto aa
ab:
	a1 = p + 104833
	goto ac
ae:
	da = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[336])))
	db = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(db)+72))
	if bg == 0 {
		goto an
	}
	dc = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, q, bf)
	a = m.M
	g = dc
ao:
	if g != 0 {
		goto ap
	}
	bh = 0
	w = c
	x = bh
	y = bh
	z = 415
	goto b
an:
	dd = m.Env.PyObject_GetAttr(m, q, bf)
	a = m.M
	g = dd
	goto ao
ap:
	bi = m.G5
	if c != bi {
		goto aq
	}
	bj = 0
	Z = bi
	aa = bj
	ab = bj
q:
	ck = m.G5
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < cl {
		cn = ck
		goto ar
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = cl + 1
	cn = cm
ar:
	ai = aa
	aj = ab
	ak = cn
	al = Z
	am = g
	goto ag
D:
	aK = cu
	aL = c
	aM = g
	aN = 0
	aO = 418
	goto z
E:
	cs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < cs {
		goto F
	}
	ct = cs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ct
	if ct != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	ac = co
	ad = cp
	ae = d
	af = g
	A = 0
	aP = cq
	B = cr
	goto A
r:
	co = aE
	cp = aD
	cq = aI
	cr = aJ
	goto E
G:
	aI = 420
	aJ = J
	goto r
H:
	aI = b1
	aJ = 0
	goto r
aq:
	G = 0
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[337])))
	dg = m.Env.PyObject_HasAttrWithError(m, c, df)
	a = m.M
	switch dg + 1 {
	case 0:
		ac = G
		ad = G
		ae = c
		af = g
		A = G
		aP = 417
		B = G
		goto A
	case 1:
		goto as
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	d = c
at:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	dp = m.G11
	dq = m.G1
	if bE == dp {
		goto au
	}
	bF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[337])))
	dr = m.G33
	if bE != dr {
		goto av
	}
au:
	bG = m.Env.PyDict_Size(m, d)
	a = m.M
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if bH <= 1073741823 {
		goto aw
	}
	I = d
	aB = 1
	aC = bG
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	if I != 0 {
		k = I
		bP = aB
		bQ = aC
		goto J
	}
	bO = G
ax:
	w = d
	x = g
	y = bO
	z = 419
	goto b
as:
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	t = m.Env.PyDict_New(m)
	a = m.M
	if t == aw {
		cu = aw
		goto D
	}
	ax = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < bk {
		h = ax
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = bk + 1
	dh = *(*int32)(unsafe.Add(a, uint32(t)+4))
	h = dh
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bl = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bl {
		goto K
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bm
	if bm != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	di = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dj = m.G21
	if di == dj {
		goto az
	}
	br = b + 60
	H = h
	u = 0
	bs = -2147483647
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	bt = 0
	ay = Fn11362(m, H, br, bs, bt)
	a = m.M
	if u == bt {
		goto s
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bu {
		goto s
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bv
	if bv != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
L:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	if ay == bz {
		cu = bw
		goto D
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bA {
		goto M
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bB
	if bB != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bC
	dk = m.G5
	if ay != dk {
		d = ay
		goto at
	}
	bD = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 16426
	dl = m.G4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, bD+104538, b+32)
	a = m.M
	do = m.G5
	aK = bC
	aL = do
	aM = g
	aN = 0
	aO = 419
	goto z
az:
	T = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bn {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = bn + 1
aB:
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bo {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = bo + 1
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto N
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
N:
	br = b + 56
	H = U
	u = T
	bs = 2
	goto aA
J:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	i = J
	j = J
aD:
	dv = Fn11531(m, k, bQ, b+68, b+72, b+76, bP)
	a = m.M
	switch dv + 1 {
	case 0:
		co = i
		cp = j
		cq = 419
		cr = J
		goto E
	case 1:
		goto aE
	default:
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if j == 0 {
		goto t
	}
	bR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bR {
		goto t
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bS
	if bS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if i == 0 {
		goto u
	}
	bT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bT {
		goto u
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bU
	if bU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aF
	bV = m.G1
	dw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[338])))
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[339])))
	dx = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	K = m.Env.X_PyDict_GetItem_KnownHash(m, dw, aG, dx)
	a = m.M
	if K == aF {
		goto aF
	}
	bW = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bW {
		e = K
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = bW + 1
	e = K
O:
	dB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[340])))
	dC = *(*int32)(unsafe.Add(a, uint32(q)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(dC)+72))
	if b0 == 0 {
		goto aG
	}
	dD = m.T0[b0].(func(*base.Module, int32, int32) int32)(m, q, bZ)
	a = m.M
	v = dD
aH:
	b1 = 420
	if v != 0 {
		goto aI
	}
	aI = b1
	aJ = e
	goto r
P:
	k = l
	bP = bJ
	bQ = 0
	goto J
av:
	if bF == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	bJ = 0
	l = m.Env.PyObject_VectorcallMethod(m, bF, b+56, int32(-2147483647), bJ)
	a = m.M
	if l != 0 {
		goto aK
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bO = bK
	goto ax
aw:
	bI = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH + bI
	I = d
	aB = bI
	aC = bG
	goto I
e:
	I = V
	aB = 0
	aC = W
	goto I
aJ:
	du = m.Env.PyObject_GetIter(m, d)
	a = m.M
	V = du
	W = 0
	goto e
aK:
	bL = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ds = m.G31
	if bL == ds {
		goto P
	}
	dt = m.G32
	if bL == dt {
		goto P
	}
	az = m.Env.PyObject_GetIter(m, l)
	a = m.M
	aA = 0
	bM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bM {
		V = az
		W = aA
		goto e
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bN
	if bN != 0 {
		V = az
		W = aA
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	V = az
	W = aA
	goto e
aE:
	ci = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ci {
		Z = d
		aa = i
		ab = j
		goto q
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = cj
	if cj != 0 {
		Z = d
		aa = i
		ab = j
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Z = d
	aa = i
	ab = j
	goto q
aF:
	bX = m.Env.PyErr_Occurred(m)
	a = m.M
	if bX == 0 {
		goto aL
	}
	dy = m.G16
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bX, dz)
	a = m.M
	if dA == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bY = Fn11367(m, aG)
	a = m.M
	if bY == 0 {
		goto G
	}
	e = bY
	goto O
aG:
	dE = m.Env.PyObject_GetAttr(m, q, bZ)
	a = m.M
	v = dE
	goto aH
aI:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dG = m.G21
	if dF == dG {
		goto aM
	}
	L = e
	b6 = -2147483646
	b7 = 0
	b8 = b + 60
aN:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b7
	b9 = 0
	dH = Fn11362(m, L, b8, b6, b9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = dH
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == b9 {
		goto v
	}
	ca = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ca {
		goto v
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = cb
	if cb != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	cc = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < cc {
		goto Q
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = cd
	if cd != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
Q:
	ce = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ce {
		goto R
	}
	cf = ce + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = cf
	if cf != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
R:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto H
	}
	dI = m.Env.PyObject_SetItem(m, g, N, aE)
	a = m.M
	if dI < 0 {
		goto H
	}
	cg = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < cg {
		goto S
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ch
	if ch != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	i = aE
	j = aD
	goto aD
aM:
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < b2 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = b2 + 1
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < b3 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = b3 + 1
aP:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < b4 {
		goto T
	}
	b5 = b4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = b5
	if b5 != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
T:
	L = aH
	b6 = 3
	b7 = X
	b8 = b + 56
	goto aN
}
