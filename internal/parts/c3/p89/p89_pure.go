//go:build !arm64 && !amd64

package p89

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p88"
	"unsafe"
)

func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 45321
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 20997
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, F+99579, b+32)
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
	Fn589(m, b2+45302, 818, b2+2522)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N + 45321
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N + 20997
	dr = m.G15
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = m.Env.PyErr_Format(m, ds, N+99579, b+64)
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
	Fn589(m, bL+45302, an, bL+2522)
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
	ce = Fn729(m, l3, aq, b+96, b+128, l2, E, cd+45321)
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
	b9 = Fn729(m, l3, aq, b+96, b+128, l2, E, b8+45321)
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
	Fn589(m, bJ+45302, bE, bJ+2522)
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
	co = m.G34
	if aI != co {
		goto at
	}
	G = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G34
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
	cW = m.G35
	a7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cW != a7 {
		g = a7
		goto a
	}
	cX = m.G35
	a8 = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < a8 {
		goto n
	}
	cY = m.G35
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = a9
	if a9 != 0 {
		goto n
	}
	cZ = m.G35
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
	c5 = m.G15
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)))
	c7 = m.Env.PyErr_Format(m, c6, c4+99970, b+16)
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
	cK = m.G12
	if aI != cK {
		goto aw
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cL = m.G12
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
	cr = m.G12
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
	cw = m.G34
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
	cy = m.G35
	aQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, d)
	a = m.M
	if cy != aQ {
		g = aQ
		goto a
	}
	cz = m.G35
	aR = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < aR {
		goto o
	}
	cA = m.G35
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = aS
	if aS != 0 {
		goto o
	}
	cB = m.G35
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
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, cG+99970, b)
	a = m.M
	goto f
az:
	cS = m.G34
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
	cQ = m.G12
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
	Fn589(m, by+45302, 823, by+2522)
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
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cq, b, aP, cr, aQ, al, am, aR, an, cs, ct, aS, P, aT, ao, cu int32
	var Q, cv, cw, cx, R, aU, aV, ap, aW, S, aX, s, G, aq, e, aY int32
	var T, cy, cz, cA, U, aZ, a0, a1, g, a2, cB, cC, a3, a4, V, cD int32
	var a5, ar, a6, f, as, at, a7, r, q, k, cE, cF, a8, cG, au, a9 int32
	var av, ba, aw, bb, ax, bc, bd, cH, cI, cJ, be, bf, bg, bh, x, c int32
	var bi, bj, bk, cK, cL, H, I, bl, bm, ay, az, bn, bo, v, W, y int32
	var X, bp, d, bq, br, bs, bt, bu, bv, u, bw, bx, Y, by, cM, cN int32
	var cO, Z, cP, aa, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, aA, z int32
	var bz, bA, bB, c0, c1, c2, ab, bC, bD, bE, ac, aB, c3, c4, c5, bF int32
	var bG, c6, c7, c8, h, A, c9, da, bH, bI, bJ, bK, db, J, aC, bL int32
	var bM, E, dc, l, bN, bO, F, dd, bP, aD, bQ, de, bR, aE, bS, bT int32
	var df, dg, dh, di, K, aF, bU, bV, dj, bW, bX, bY, L, aG, bZ, b0 int32
	var ad, dk, b1, b2, dl, dm, dn, ae, do, dp, b3, b4, dq, N, aH, b5 int32
	var b6, t, b7, b8, af, b9, dr, ds, n, o, j, p, i, ca, cb, cc int32
	var cd, aI, aJ, aK, ce, dt, aL, aM, aN, aO, cf, ag, ah, ai, cg, ch int32
	var B, C, D, ci, cj, ck, cl, w, aj, cm, cn, ak, co, cp, O int32
	var du int64
	_, _ = cx, cA
	cq = m.G0
	b = cq - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	aP = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	du = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = du
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto A
	}
	al = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if al < 0 {
		goto k
	}
	if al == 0 {
		goto A
	}
	switch l2 {
	case 0:
		goto B
	case 1:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 5510
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 100125
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, T+99579, b)
	a = m.M
f:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if U == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	a1 = m.G1
	Fn1535(m, a1+5492, 328, a1+1545)
	a = m.M
	O = 0
g:
	m.G0 = b + 96
	return O
e:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aj == 0 {
		goto m
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cm {
		goto m
	}
	cn = cm + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cn
	if cn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak == 0 {
		O = w
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < co {
		O = w
		goto g
	}
	cp = co + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = cp
	if cp != 0 {
		O = w
		goto g
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	O = w
	goto g
S:
	g = m.Env.PyList_New(m, int32(0))
	a = m.M
	if g != 0 {
		goto T
	}
	aI = aq
	aJ = 339
	aK = 0
C:
	ce = m.G1
	Fn1535(m, ce+5492, aJ, ce+1545)
	a = m.M
	dt = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = aI
	aM = dt
	aN = 0
	aO = aK
U:
	if 1073741823 < aM {
		goto D
	}
	cf = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = cf
	if cf != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if g == 0 {
		B = aL
		C = aN
		D = aO
		goto n
	}
	ag = aL
	ah = aN
	ai = aO
V:
	cg = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < cg {
		B = ag
		C = ah
		D = ai
		goto n
	}
	ch = cg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ch
	if ch != 0 {
		B = ag
		C = ah
		D = ai
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	B = ag
	C = ah
	D = ai
n:
	if B == 0 {
		goto o
	}
	ci = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ci {
		goto o
	}
	cj = ci + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = cj
	if cj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if D == 0 {
		w = C
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ck {
		w = C
		goto e
	}
	cl = ck + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = cl
	if cl != 0 {
		w = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	w = C
	goto e
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aq = 0
	e = m.Env.PyList_New(m, aq)
	a = m.M
	if e != 0 {
		goto S
	}
	aY = m.G1
	Fn1535(m, aY+5492, 338, aY+1545)
	a = m.M
	w = 0
	goto e
A:
	if l2 != 1 {
		goto R
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aW + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap
	S = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aX + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	s = S
	goto p
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aU {
		goto f
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = aV
	if aV != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
B:
	an = 0
	cs = m.G1
	ct = Fn1673(m, l3, l1+l2<<2, b+80, an, b+64, l2, al, cs+5510, an)
	a = m.M
	if ct < an {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aS != 0 {
		ao = aS
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aT + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	ao = P
Y:
	if l2 != 0 {
		s = ao
		goto p
	}
	cu = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if cu != 0 {
		s = ao
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 5510
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 100125
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, Q+99579, b+32)
	a = m.M
	goto k
Q:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aR = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aR + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	goto B
T:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cB = m.G31
	if a2 == cB {
		goto ab
	}
	cC = m.G32
	if a2 != cC {
		goto ac
	}
ab:
	a3 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a3 {
		a4 = 0
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a3 + 1
	a4 = 0
ad:
	a6 = 0
	f = G
	as = a4
ae:
	at = b + 84
	a7 = 0
	r = a6
	q = a7
	k = a7
d:
	if as != 0 {
		goto af
	}
	cE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cF = m.G31
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cE != cF {
		goto ag
	}
	if a8 <= r {
		goto h
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	au = *(*int32)(unsafe.Add(a, uint32(cG+r<<2)))
	a9 = *(*int32)(unsafe.Add(a, uint32(au)))
	if a9 < 1073741824 {
		aw = au
		bb = a9
		goto E
	}
	ax = au
F:
	x = r + 1
	c = ax
ah:
	if q == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = bk + 1
ai:
	cK = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cL = m.G23
	if cK == cL {
		goto aj
	}
	v = 0
	W = -2147483647
	y = s
	X = at
r:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = v
	bp = 0
	d = Fn1528(m, y, X, W, bp)
	a = m.M
	if v == bp {
		goto s
	}
	bq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bq {
		goto s
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = br
	if br != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	bs = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bs {
		goto G
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bt
	if bt != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	if d != 0 {
		goto ak
	}
	n = c
	o = k
	j = f
	p = 341
	i = 0
a:
	ca = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ca {
		goto H
	}
	cb = ca + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = cb
	if cb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
H:
	if i == 0 {
		goto t
	}
	cc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < cc {
		goto t
	}
	cd = cc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = cd
	if cd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aI = n
	aJ = p
	aK = o
	goto C
ac:
	V = m.Env.PyObject_GetIter(m, G)
	a = m.M
	if V == 0 {
		aI = aq
		aJ = 340
		aK = 0
		goto C
	}
	cD = *(*int32)(unsafe.Add(a, uint32(V)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cD)+112))
	if a5 != 0 {
		a6 = -1
		f = V
		as = a5
		goto ae
	}
	ar = 0
	n = ar
	o = ar
	j = V
	p = 340
	i = ar
	goto a
I:
	n = c
	o = d
	j = f
	p = 344
	i = u
	goto a
h:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
J:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if bg <= 1073741823 {
		goto al
	}
	ag = q
	ah = e
	ai = k
	goto V
af:
	bc = m.T0[as].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if bc != 0 {
		x = r
		c = bc
		goto ah
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto h
	}
	cH = m.G27
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = Fn1560(m, bd, cI)
	a = m.M
	if cJ != 0 {
		goto am
	}
	n = q
	o = k
	j = f
	p = 340
	i = 0
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(aw))) = bb + 1
	ax = aw
	goto F
ag:
	if a8 <= r {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(f+16+r<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < ba {
		ax = av
		goto F
	}
	aw = av
	bb = ba
	goto E
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
al:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	aL = q
	aM = bh
	aN = e
	aO = k
	goto U
aj:
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	I = *(*int32)(unsafe.Add(a, uint32(s)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
an:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = bm + 1
ao:
	ay = 2
	az = b + 80
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		v = I
		W = ay
		y = H
		X = az
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	v = I
	W = ay
	y = H
	X = az
	goto r
ak:
	if k == 0 {
		goto u
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		goto u
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	u = 0
	bw = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(u <= bw) {
		n = c
		o = d
		j = f
		p = 342
		i = u
		goto a
	}
	if bw != 0 {
		goto ap
	}
	bx = *(*int32)(unsafe.Add(a, uint32(g)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bx <= Y {
		goto K
	}
	if Y <= bx>>1 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < by {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = by + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Y + 1
	cM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cM+Y<<2))) = d
ar:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 <= af {
		goto L
	}
	if af <= b8>>1 {
		goto L
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < b9 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = b9 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af + 1
	dr = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(dr+af<<2))) = c
	r = x
	q = c
	k = d
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	cO = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[9])))
	if Z == 0 {
		goto at
	}
	cP = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[10])))
	switch aa + -128 {
	case 0:
		goto au
	case 1:
		aA = aa
		goto v
	case 2:
		goto av
	default:
	}
	if aa != 8 {
		aA = aa
		goto v
	}
	cQ = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, g, d)
	a = m.M
	h = cQ
c:
	A = 346
	if h == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	da = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+87)))
	if da&1 == 0 {
		goto aw
	}
	bH = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bI = int32(uint32(bH) >> 3)
	switch bI {
	case 0:
		l = bI
		goto w
	case 1:
		goto ax
	default:
	}
	db = m.Env.PyLong_AsSsize_t(m, h)
	a = m.M
	E = db
i:
	if E != -1 {
		l = E
		goto w
	}
ay:
	dc = m.Env.PyErr_Occurred(m)
	a = m.M
	if dc == 0 {
		l = -1
		goto w
	}
	n = c
	o = d
	j = f
	p = A
	i = h
	goto a
K:
	cN = m.Env.PyList_Append(m, g, d)
	a = m.M
	if cN != -1 {
		goto ar
	}
	n = c
	o = d
	j = f
	p = 343
	i = u
	goto a
M:
	n = c
	o = d
	j = f
	p = 346
	i = u
	goto a
au:
	c8 = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, g, b+76, 1)
	a = m.M
	h = c8
	goto c
x:
	bE = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	c3 = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[12])))
	if aB != c3 {
		goto az
	}
	bF = 24
aA:
	bG = *(*int32)(unsafe.Add(a, uint32(ac+bF)))
	if bG == 0 {
		goto N
	}
	c6 = m.T0[bG].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, at, -2147483646, 0)
	a = m.M
	h = c6
	goto c
v:
	if aA&1 == 0 {
		goto x
	}
	z = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if z == 0 {
		goto M
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bz {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bz + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = d
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[9])))
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(bA)+uint32(_consts[10]))))
	if c0&2 == 0 {
		goto aC
	}
	c1 = m.T0[bB].(func(*base.Module, int32, int32, int32) int32)(m, g, z, 0)
	a = m.M
	ab = c1
aD:
	bC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bC {
		h = ab
		goto c
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bD
	if bD != 0 {
		h = ab
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	h = ab
	goto c
at:
	cS = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[11])))
	if cT != 0 {
		goto x
	}
	cU = m.G1
	cV = Fn1713(m, cU+846612)
	a = m.M
	if cV < 0 {
		goto M
	}
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[9])))
	if cX == 0 {
		goto x
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[10])))
	aA = cZ
	goto v
av:
	cR = m.T0[Z].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, b+76, 1, 0)
	a = m.M
	h = cR
	goto c
aC:
	c2 = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	ab = c2
	goto aD
N:
	c7 = m.Env.PyObject_VectorcallDict(m, ac, at, int32(-2147483646), int32(0))
	a = m.M
	h = c7
	goto c
az:
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+85)))
	if c4&8 == 0 {
		goto N
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aB)+28))
	bF = c5
	goto aA
w:
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bN {
		goto O
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bO
	if bO != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
O:
	F = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = m.G31
	if F != dd {
		goto aE
	}
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if -1 < l {
		aD = l
		goto aF
	}
	aD = bP + l
aF:
	if uint32(bP) <= uint32(aD) {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bQ {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ + 1
aG:
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bR = de + aD<<2
	aE = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = c
	bS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bS {
		r = x
		q = c
		k = d
		goto d
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = bT
	if bT != 0 {
		r = x
		q = c
		k = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	r = x
	q = c
	k = d
	goto d
aw:
	J = m.Env.PyNumber_Index(m, h)
	a = m.M
	if J == 0 {
		goto ay
	}
	aC = Fn1667(m, J)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		E = aC
		goto i
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		E = aC
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	E = aC
	goto i
ax:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bH&2 != 0 {
		goto aH
	}
	bK = bJ
aI:
	E = bK
	goto i
aH:
	bK = 0 - bJ
	goto aI
b:
	b7 = 0
	if b7 <= t {
		r = x
		q = c
		k = d
		goto d
	}
	n = c
	o = d
	j = f
	p = A
	i = b7
	goto a
j:
	N = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if N == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aH = m.Env.PyObject_SetItem(m, e, N, c)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < b5 {
		t = aH
		goto b
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b6
	if b6 != 0 {
		t = aH
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	t = aH
	goto b
aE:
	df = m.G11
	if F != df {
		goto aJ
	}
	dg = m.G11
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+56))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	K = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if K == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aF = m.T0[di].(func(*base.Module, int32, int32, int32) int32)(m, e, K, c)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		t = aF
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		t = aF
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	t = aF
	goto b
aJ:
	dj = *(*int32)(unsafe.Add(a, uint32(F)+84))
	bW = dj & 96
	if bW == 32 {
		goto y
	}
	bX = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if bX == 0 {
		goto y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if bY == 0 {
		goto y
	}
	L = m.Env.PyLong_FromSsize_t(m, l)
	a = m.M
	if L == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	aG = m.T0[bY].(func(*base.Module, int32, int32, int32) int32)(m, e, L, c)
	a = m.M
	bZ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bZ {
		t = aG
		goto b
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = b0
	if b0 != 0 {
		t = aG
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	t = aG
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if ad == 0 {
		goto P
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if dk == 0 {
		goto P
	}
	if -1 < l {
		ae = l
		goto z
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b1 == 0 {
		ae = l
		goto z
	}
	b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if b2 < 0 {
		goto aK
	}
	ae = b2 + l
z:
	do = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	dp = m.T0[do].(func(*base.Module, int32, int32, int32) int32)(m, e, ae, c)
	a = m.M
	t = dp
	goto b
P:
	if bW != 32 {
		goto j
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(F)+56))
	if b3 == 0 {
		goto j
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if b4 == 0 {
		goto j
	}
	dq = Fn1723(m, e, b4, l, c)
	a = m.M
	t = dq
	goto b
aK:
	dl = m.G24
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_ExceptionMatches(m, dm)
	a = m.M
	if dn == 0 {
		n = c
		o = d
		j = f
		p = A
		i = u
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	ae = l
	goto z
L:
	ds = m.Env.PyList_Append(m, e, c)
	a = m.M
	if ds != -1 {
		r = x
		q = c
		k = d
		goto d
	}
	goto I
	goto I
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1548(m, l0)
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
	Fn1719(m)
	a = m.M
	Fn1535(m, c7+70099, g, c7+1545)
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
	eb = Fn1680(m)
	a = m.M
	if eb != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cM
	cP = m.G1
	if n != 0 {
		goto af
	}
	cQ = 20997
ag:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cP + cQ
	ec = m.G26
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	ee = m.Env.PyErr_Format(m, ed, cP+42843, c+32)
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
	d9 = m.G23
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
	cE = Fn1528(m, J, cB, cC, cD)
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
	Fn1559(m, l0+16)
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
	dR = m.G32
	if bY == dR {
		goto am
	}
	dS = m.G31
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
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[15])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(dO)+uint32(_consts[16])))
	bU = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < bU {
		bV = aM
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = bU + 1
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[16])))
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
	dL = m.G27
	dM = *(*int32)(unsafe.Add(a, uint32(dL)))
	dN = Fn1560(m, bR, dM)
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
	dJ = m.G31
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
	dc = m.G15
	dd = *(*int32)(unsafe.Add(a, uint32(dc)))
	m.Env.PyErr_SetString(m, dd, db+25810)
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[13])))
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
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[14])))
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
	az = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[17])))
	ba = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < ba {
		bb = az
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = ba + 1
	dj = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[17])))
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
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+uint32(_consts[18])))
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
	dn = m.G31
	if bi == dn {
		goto aF
	}
	do = m.G32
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
	aE = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[19])))
	bu = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < bu {
		bv = aE
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = bu + 1
	dw = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+uint32(_consts[19])))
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
	aF = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[20])))
	bA = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bA {
		bB = aF
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bA + 1
	dB = m.G1
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[20])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[21])))
	bF = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bF {
		bG = aH
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = bF + 1
	dG = m.G1
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[21])))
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
	dV = m.G26
	dW = *(*int32)(unsafe.Add(a, uint32(dV)))
	dX = m.Env.PyErr_Format(m, dW, dU+99663, c)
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
	b7 = 20997
aR:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b6 + b7
	dY = m.G26
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	d0 = m.Env.PyErr_Format(m, dZ, b6+42843, c+16)
	a = m.M
	af = b5
	ag = aQ
	goto g
aQ:
	b7 = 100125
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
	d3 = Fn1674(m, d2)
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
	cQ = 100125
	goto ag
}
func Fn1941(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dm = *(*int64)(unsafe.Add(a, uint32(ct)+uint32(_consts[22])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 27383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 100125
	cB = m.G15
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, W+99579, b)
	a = m.M
a:
	cr = m.G1
	Fn1806(m, cr+27360, 107, cr+1136)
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[23])))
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
	Fn1806(m, cn+27360, D, cn+1136)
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
	cv = Fn1933(m, l3, l1+l2<<2, b+56, b+52, l2, an, cu+27383)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 27383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 100125
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, U+99579, b+32)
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[24])))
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
	cO = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[25])))
	ax = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[26])))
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
	Fn1782(m, aK)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	da = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Fn1782(m, da)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	db = m.G15
	dc = *(*int32)(unsafe.Add(a, uint32(db)))
	dd = Fn1942(m, w, dc)
	a = m.M
	if dd == L {
		A = L
		B = af
		goto c
	}
	aL = m.G1
	Fn1806(m, aL+27360, af, aL+1136)
	a = m.M
	Fn1943(m, w, b+76, b+72, b+68)
	a = m.M
	z = 120
	de = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[27])))
	p = Fn1799(m, de)
	a = m.M
	if p == 0 {
		A = L
		B = z
		goto c
	}
	df = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[28])))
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
	Fn1944(m, w, f, o, g)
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
	cQ = m.G18
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, be, cR)
	a = m.M
	if cS == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	ay = Fn1809(m, ax)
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
	cY = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[25])))
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[27])))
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
	bE = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[28])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[25])))
	aA = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[29])))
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
	cV = m.G18
	cW = *(*int32)(unsafe.Add(a, uint32(cV)))
	cX = m.Env.PyErr_GivenExceptionMatches(m, bm, cW)
	a = m.M
	if cX == 0 {
		goto H
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aC:
	aB = Fn1809(m, aA)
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
	c0 = m.G18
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
	aF = Fn1809(m, aE)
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
	c8 = m.G23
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
	c9 = Fn1802(m, t, ac, ab)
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
	Fn1843(m, K, aJ, aJ)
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
	Fn1944(m, w, f, o, g)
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
	dk = m.G23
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
	Q = Fn1802(m, u, ag, ah)
	a = m.M
	Fn1782(m, P)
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
	Fn1843(m, Q, cc, cc)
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
func Fn2609(m *base.Module, l0 int32) int32 {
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
	aE = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[30])))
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
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[30]))) = l0
	J = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[31]))) = J
	X = 0
	if J != 0 {
		goto E
	}
	e = X
	c = 1
a:
	c8 = m.G1
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+uint32(_consts[30])))
	if c9 == 0 {
		goto F
	}
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[31])))
	if e^1|base.B2i32(db == 0) != 0 {
		goto c
	}
	dc = m.G1
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[32])))
	if F == 0 {
		goto f
	}
	dd = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[33])))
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
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[31])))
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
	W = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[30])))
	if W == 0 {
		goto d
	}
	dC = m.G1
	*(*int32)(unsafe.Add(a, uint32(dC)+uint32(_consts[30]))) = 0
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
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+uint32(_consts[30])))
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
	m.Env.PyErr_SetString(m, ci, cg+94220)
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
	aJ = m.Env.PyImport_AddModuleRef(m, aI+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[34]))) = aJ
	if aJ == 0 {
		e = X
		c = 1
		goto a
	}
	aK = m.G1
	aL = m.Env.PyImport_AddModuleRef(m, aK+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[35]))) = aL
	if aL == 0 {
		e = X
		c = 1
		goto a
	}
	aM = 0
	Y = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[30])))
	ck = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	cl = m.Env.PyObject_SetAttrString(m, cj, Y+80526, ck)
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aa + 6392
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aa + 43845
	aO = b + 32
	cn = m.Env.PyOS_snprintf(m, aO, int32(200), aa+65154, b)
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
	*(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[36]))) = aR
	if aR == 0 {
		e = aQ
		c = 1
		goto a
	}
	aS = 0
	aT = m.G1
	aU = m.Env.PyBytes_FromStringAndSize(m, aT+100125, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[37]))) = aU
	if aU == 0 {
		e = aS
		c = 1
		goto a
	}
	ac = 0
	aV = m.G1
	aW = m.Env.PyUnicode_FromStringAndSize(m, aV+100125, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[38]))) = aW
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
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aX+269760+K))))
	aY = cq & 31
	aZ = 0
	L = m.Env.PyUnicode_DecodeUTF8(m, aX+269856+ae, aY, aZ)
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
	*(*int32)(unsafe.Add(a, uint32(cs+859172+K+28))) = N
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct+859172+ag)))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[39])))
	if cx == 0 {
		goto S
	}
	ah = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[30])))
	cz = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[40])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[41])))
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
	cD = m.Env.PyDict_GetItemString(m, ai, cC+6392)
	a = m.M
	if cD != 0 {
		goto T
	}
	a2 = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[30])))
	cF = m.Env.PyDict_SetItemString(m, ai, a2+6392, cE)
	a = m.M
	if cF < 0 {
		goto e
	}
T:
	v = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cG
	dF = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dF
	dG = *(*int64)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dG
	cH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cI
	a3 = m.Env.PyTuple_FromArray(m, b+32, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47]))) = a3
	if a3 == 0 {
		goto e
	}
	aj = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cJ
	i = 1
	cK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[49])))
	cL = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[50])))
	l = Fn2610(m, cK, b+32, i, cL)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[48])))
	w = Fn2611(m, l, a5)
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
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[31])))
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
	cQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cQ
	dH = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dH
	dI = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dI
	cR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51])))
	cU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52])))
	x = Fn2610(m, cT, b+32, 7, cU)
	a = m.M
	if x == 0 {
		e = i
		c = 16
		goto a
	}
	D = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cV
	dJ = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = dJ
	dK = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = dK
	cW = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cX
	ak = 0
W:
	ba = *(*int32)(unsafe.Add(a, uint32(b+32+ak)))
	y = Fn2611(m, x, ba)
	a = m.M
	if y == 0 {
		goto u
	}
	cY = m.G1
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[31])))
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
	c1 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[31])))
	c2 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[53])))
	c3 = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[47])))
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
	c5 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[31])))
	c6 = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[54])))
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
	as = m.Env.PyCode_NewEmpty(m, bw+2551, bw+6387, c)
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
	m.Env.PyErr_SetString(m, di, dg+6387)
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
	r = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[32])))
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
	*(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[32]))) = S
	*(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[33]))) = 274877906945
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
	bF = m.Env.PyCode_NewEmpty(m, bE+2551, bE+6387, c)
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
	j = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[33])))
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
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[55])))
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
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[55]))) = bU
	*(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[32]))) = az
	du = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[33])))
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
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[33])))
	b2 = dw
ai:
	dx = m.G1
	*(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[33]))) = b2 + 1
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
func Fn3014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	dp = *(*int64)(unsafe.Add(a, uint32(cl)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = R + 100125
	ct = m.G15
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_Format(m, cu, R+99579, b)
	a = m.M
b:
	cj = m.G1
	Fn2794(m, cj+45841, 1028, cj+779)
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
	Fn2794(m, ca+45841, b7, ca+779)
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
	Fn2794(m, b6+45841, t, b6+779)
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
	da = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = da
	db = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[62])))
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
	c9 = m.G23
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
	W = Fn2784(m, o, U, V, ap)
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
	Fn2794(m, bp+45841, 1035, bp+779)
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
	cV = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[62])))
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
	ba = Fn2976(m, f, n)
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
	a1 = Fn2976(m, f, l)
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
	cQ = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[57])))
	aj = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[64])))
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
	Fn2794(m, a0+45841, 1033, a0+779)
	a = m.M
	z = 0
	goto i
s:
	cz = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[59])))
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
	cw = m.G18
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_GivenExceptionMatches(m, aD, cx)
	a = m.M
	if cy == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aE = Fn2797(m, af)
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
	cr = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[57])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[58])))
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
	cn = Fn2901(m, l3, l1+l2<<2, b+64, b+60, l2, ad, cm+46123)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 46123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 100125
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, P+99579, b+32)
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
	cE = m.G23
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
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	aN = 0
	c = Fn2784(m, B, aL, aM, aN)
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
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[65])))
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
	cL = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[57])))
	ai = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[66])))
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
	cN = m.G18
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_GivenExceptionMatches(m, aY, cO)
	a = m.M
	if cP == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aZ = Fn2797(m, ai)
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
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, a6, cT)
	a = m.M
	if cU == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a7 = Fn2797(m, aj)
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
	cY = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[57])))
	al = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[67])))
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
	c0 = m.G18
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
	bo = Fn2797(m, al)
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
	dd = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[57])))
	ar = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[67])))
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
	do = m.G23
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
	Z = Fn2784(m, q, X, Y, au)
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
	df = m.G18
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
	bL = Fn2797(m, ar)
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
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, e, bH, i, s, t, X, bI, bJ, bK, bL, u, Y, bM, bN int32
	var v, Z, bO, bP, w, aa, bQ, bR, x, ab, bS, bT, y, ac, bU, bV int32
	var z, ad, bW, bX, A, ae, bY, bZ, B, af, b0, b1, C, ag, b2, b3 int32
	var D, ah, b4, b5, E, ai, aj, b6, j, ak, F, al, b7, am, b8, an int32
	var G, b9, k, ca, cb, cc, l, ao, cd, ce, H, ap, cf, cg, I, aq int32
	var ch, ci, J, ar, cj, ck, K, as, cl, cm, L, at, cn, co, N, au int32
	var cp, cq, O, av, cr, cs, P, aw, ct, cu, Q, ax, cv, cw, R, ay int32
	var cx, cy, S, az, aA, cz, n, aB, T, aC, cA, aD, cB, aE, g, h int32
	var cC, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, c, cD, aR int32
	var cE, o, cF, cG, cH, p, U, q, aS, aT, aU, aV, cI, aW, aX, cJ int32
	var aY, cK, aZ, cL, cM, a0, cN, a1, cO, a2, cP, cQ, a3, cR, a4, cS int32
	var a5, cT, cU, a6, cV, a7, cW, a8, cX, cY, a9, cZ, ba, c0, bb, c1 int32
	var c2, bc, c3, bd, c4, be, c5, c6, bf, c7, bg, c8, bh, c9, da, bi int32
	var db, bj, dc, bk, dd, de, bl, df, bm, dg, bn, dh, di, bo, dj, bp int32
	var dk, bq, dl, dm, br, dn, bs, do, bt, dp, dq, bu, dr, bv, ds, bw int32
	var dt, du, bx, by, bz, bA, d, bB, V, W, r, bC, bD, bE, bF int32
	var f, dv, dw, dx, dy, dz, dA, dB int64
	_, _ = cc, cH
	bG = m.G0
	b = bG - 192
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	e = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bH
	dv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dv
	dw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = dw
	dx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = dx
	dy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = dy
	dz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = dz
	dA = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dA
	dB = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dB
	if l3 == 0 {
		goto f
	}
	i = 0
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < i {
		p = i
		goto c
	}
	if s == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto j
	default:
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 100125
	cF = m.G15
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, o+99579, b)
	a = m.M
	p = 0
c:
	U = p
l:
	q = *(*int32)(unsafe.Add(a, uint32(b+128+U)))
	if q == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
d:
	aU = U + 4
	if aU != 56 {
		U = aU
		goto l
	}
	aV = m.G1
	Fn3569(m, aV+72204, 51, aV+2468)
	a = m.M
	bF = 0
m:
	m.G0 = b + 192
	return bF
h:
	aX = 0
	if aX <= aW {
		goto n
	}
	d = 56
a:
	bB = m.G1
	Fn3569(m, bB+72204, d, bB+2468)
	a = m.M
	V = aX
i:
	W = 0
o:
	r = *(*int32)(unsafe.Add(a, uint32(b+128+W)))
	if r == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	bE = W + 4
	if bE != 56 {
		W = bE
		goto o
	}
	bF = V
	goto m
p:
	cI = m.Env.PyObject_SetAttr(m, c, aF, aQ)
	a = m.M
	aW = cI
	goto h
b:
	cC = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[77])))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+172))
	aH = *(*int32)(unsafe.Add(a, uint32(b)+168))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	aL = *(*int32)(unsafe.Add(a, uint32(b)+152))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+148))
	aN = *(*int32)(unsafe.Add(a, uint32(b)+144))
	aO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+132))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cD)+76))
	if aR == 0 {
		goto p
	}
	cE = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aF, aQ)
	a = m.M
	aW = cE
	goto h
f:
	if l2 != 1 {
		goto k
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if ao < 1073741824 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
r:
	ce = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[76])))
	ap = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ap {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ap + 1
s:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
t:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if cf != 0 {
		goto u
	}
	cg = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[76])))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aq {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aq + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = I
u:
	ch = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if ch != 0 {
		goto w
	}
	ci = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[76])))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
x:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
w:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if cj != 0 {
		goto y
	}
	ck = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[78])))
	as = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < as {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = as + 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = K
y:
	cl = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if cl != 0 {
		goto A
	}
	cm = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[79])))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = L
A:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if cn != 0 {
		goto C
	}
	co = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[76])))
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < au {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = au + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = N
C:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if cp != 0 {
		goto E
	}
	cq = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[76])))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < av {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = av + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = O
E:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if cr != 0 {
		goto G
	}
	cs = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[76])))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aw + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = P
G:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if ct != 0 {
		goto I
	}
	cu = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[80])))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ax {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = Q
I:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if cv != 0 {
		goto K
	}
	cw = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[81])))
	ay = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ay {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ay + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = R
K:
	cx = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if cx != 0 {
		goto M
	}
	cy = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[80])))
	az = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < az {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = az + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = S
M:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aA != 0 {
		T = aA
		goto O
	}
	cz = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[82])))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = n
	T = n
O:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if aC != 0 {
		g = T
		h = aC
		goto b
	}
	cA = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < aD {
		goto Q
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = aD + 1
Q:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = aE
	g = T
	h = aE
	goto b
g:
	bI = m.G1
	bJ = Fn3624(m, l3, l1+l2<<2, b+64, b+128, l2, s, bI+76841)
	a = m.M
	if bJ < 0 {
		p = i
		goto c
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if bK != 0 {
		goto R
	}
	bL = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[76])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = u
R:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bM != 0 {
		goto T
	}
	bN = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[76])))
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = v
T:
	bO = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bO != 0 {
		goto V
	}
	bP = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[76])))
	aa = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = w
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bQ != 0 {
		goto X
	}
	bR = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[78])))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = x
X:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if bS != 0 {
		goto Z
	}
	bT = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[79])))
	ac = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = y
Z:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if bU != 0 {
		goto ab
	}
	bV = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[76])))
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = z
ab:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bW != 0 {
		goto ad
	}
	bX = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = A
ad:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bY != 0 {
		goto af
	}
	bZ = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[76])))
	af = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < af {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = af + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = B
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	if b0 != 0 {
		goto ah
	}
	b1 = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[80])))
	ag = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ag {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ag + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = C
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if b2 != 0 {
		goto aj
	}
	b3 = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[81])))
	ah = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ah {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ah + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = D
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if b4 != 0 {
		goto al
	}
	b5 = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[80])))
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ai {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = E
al:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if aj != 0 {
		F = aj
		goto an
	}
	b6 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[82])))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = j
	F = j
an:
	al = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if al != 0 {
		G = al
		goto ap
	}
	b7 = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < am {
		goto aq
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = am + 1
aq:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = an
	G = an
ap:
	if l2 != 0 {
		g = F
		h = G
		goto b
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if b9 != 0 {
		g = F
		h = G
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 76841
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k + 100125
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, k+99579, b+32)
	a = m.M
	p = i
	goto c
j:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < X {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = X + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = t
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = l
	cd = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if cd != 0 {
		goto t
	}
	goto r
n:
	cJ = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[83])))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cK)+76))
	if aZ == 0 {
		goto as
	}
	cL = m.T0[aZ].(func(*base.Module, int32, int32, int32) int32)(m, c, aY, aP)
	a = m.M
	a0 = cL
at:
	if 0 <= a0 {
		goto au
	}
	d = 57
	goto a
as:
	cM = m.Env.PyObject_SetAttr(m, c, aY, aP)
	a = m.M
	a0 = cM
	goto at
au:
	cN = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[84])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if a2 == 0 {
		goto av
	}
	cP = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, c, a1, aO)
	a = m.M
	a3 = cP
aw:
	if 0 <= a3 {
		goto ax
	}
	d = 58
	goto a
av:
	cQ = m.Env.PyObject_SetAttr(m, c, a1, aO)
	a = m.M
	a3 = cQ
	goto aw
ax:
	cR = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[85])))
	cS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cS)+76))
	if a5 == 0 {
		goto ay
	}
	cT = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, aN)
	a = m.M
	a6 = cT
az:
	if 0 <= a6 {
		goto aA
	}
	d = 59
	goto a
ay:
	cU = m.Env.PyObject_SetAttr(m, c, a4, aN)
	a = m.M
	a6 = cU
	goto az
aA:
	cV = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[86])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cW)+76))
	if a8 == 0 {
		goto aB
	}
	cX = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a7, aM)
	a = m.M
	a9 = cX
aC:
	if 0 <= a9 {
		goto aD
	}
	d = 60
	goto a
aB:
	cY = m.Env.PyObject_SetAttr(m, c, a7, aM)
	a = m.M
	a9 = cY
	goto aC
aD:
	cZ = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[87])))
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c0)+76))
	if bb == 0 {
		goto aE
	}
	c1 = m.T0[bb].(func(*base.Module, int32, int32, int32) int32)(m, c, ba, aL)
	a = m.M
	bc = c1
aF:
	if 0 <= bc {
		goto aG
	}
	d = 61
	goto a
aE:
	c2 = m.Env.PyObject_SetAttr(m, c, ba, aL)
	a = m.M
	bc = c2
	goto aF
aG:
	c3 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[88])))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c4)+76))
	if be == 0 {
		goto aH
	}
	c5 = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, aK)
	a = m.M
	bf = c5
aI:
	if 0 <= bf {
		goto aJ
	}
	d = 62
	goto a
aH:
	c6 = m.Env.PyObject_SetAttr(m, c, bd, aK)
	a = m.M
	bf = c6
	goto aI
aJ:
	c7 = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[89])))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(c8)+76))
	if bh == 0 {
		goto aK
	}
	c9 = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, c, bg, aJ)
	a = m.M
	bi = c9
aL:
	if 0 <= bi {
		goto aM
	}
	d = 63
	goto a
aK:
	da = m.Env.PyObject_SetAttr(m, c, bg, aJ)
	a = m.M
	bi = da
	goto aL
aM:
	db = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[90])))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bk == 0 {
		goto aN
	}
	dd = m.T0[bk].(func(*base.Module, int32, int32, int32) int32)(m, c, bj, aI)
	a = m.M
	bl = dd
aO:
	if 0 <= bl {
		goto aP
	}
	d = 64
	goto a
aN:
	de = m.Env.PyObject_SetAttr(m, c, bj, aI)
	a = m.M
	bl = de
	goto aO
aP:
	df = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[91])))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dg)+76))
	if bn == 0 {
		goto aQ
	}
	dh = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, c, bm, aH)
	a = m.M
	bo = dh
aR:
	if 0 <= bo {
		goto aS
	}
	d = 65
	goto a
aQ:
	di = m.Env.PyObject_SetAttr(m, c, bm, aH)
	a = m.M
	bo = di
	goto aR
aS:
	dj = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[92])))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(dk)+76))
	if bq == 0 {
		goto aT
	}
	dl = m.T0[bq].(func(*base.Module, int32, int32, int32) int32)(m, c, bp, aG)
	a = m.M
	br = dl
aU:
	if 0 <= br {
		goto aV
	}
	d = 66
	goto a
aT:
	dm = m.Env.PyObject_SetAttr(m, c, bp, aG)
	a = m.M
	br = dm
	goto aU
aV:
	dn = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[93])))
	do = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(do)+76))
	if bt == 0 {
		goto aW
	}
	dp = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, c, bs, g)
	a = m.M
	bu = dp
aX:
	if 0 <= bu {
		goto aY
	}
	d = 67
	goto a
aW:
	dq = m.Env.PyObject_SetAttr(m, c, bs, g)
	a = m.M
	bu = dq
	goto aX
aY:
	dr = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dr)+uint32(_consts[94])))
	ds = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(ds)+76))
	if bw == 0 {
		goto aZ
	}
	dt = m.T0[bw].(func(*base.Module, int32, int32, int32) int32)(m, c, bv, h)
	a = m.M
	bx = dt
a0:
	if 0 <= bx {
		goto a1
	}
	d = 68
	goto a
aZ:
	du = m.Env.PyObject_SetAttr(m, c, bv, h)
	a = m.M
	bx = du
	goto a0
a1:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		V = by
		goto i
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	V = bA
	goto i
}
func Fn3856(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b6, b, U, b7, V, W, an, X, ao, Y, ap, Z, aq, b8, b9, ar int32
	var ca, as, cb, at, w, cc, aa, cd, ab, ce, C, au, ac, ad, av, ae int32
	var aw, af, ax, cf, ay, cg, az, x, ch, aA, aB, ci, cj, ck, r, k int32
	var cl, cm, cn, l, aC, ag, co, aD, aE, D, ah, cp, cq, cr, aF, aG int32
	var cs, ct, g, aH, aI, aJ, cu, cv, d, aK, ai, aL, aM, aN, aO, cw int32
	var aj, cx, y, aP, aQ, cy, cz, cA, aR, n, h, aS, aT, cB, cC, cD int32
	var cE, aU, aV, aW, aX, aY, cF, aZ, cG, a0, cH, cI, e, a1, cJ, a2 int32
	var cK, a3, cL, cM, s, cN, cO, E, a4, a5, a6, a7, a8, a9, ba, bb int32
	var bc, cP, ak, cQ, z, bd, be, cR, cS, cT, bf, o, i, bg, bh, cU int32
	var cV, cW, cX, bi, bj, bk, bl, cY, bm, cZ, bn, c0, c1, f, bo, c2 int32
	var bp, c3, bq, c4, c5, t, c6, c7, F, br, bs, bt, bu, bv, bw, bx int32
	var by, bz, bA, u, A, v, bB, bC, bD, bE, G, H, I, bF, bG, p int32
	var q, bH, bI, bJ, bK, c, bL, c8, J, al, bM, bN, j, K, bO, bP int32
	var L, bQ, bR, N, bS, bT, O, bU, bV, am, P, c9, da, db, Q, bW int32
	var bX, R, bY, bZ, S, b0, b1, T, b2, b3, b4, B int32
	var b5, dc, dd int64
	_, _, _ = ch, ck, db
	b6 = m.G0
	b = b6 - 112
	m.G0 = b
	b5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = b5
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = b5
	U = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b7
	dc = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = dc
	dd = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dd
	if l3 == 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if V < 0 {
		goto h
	}
	if V == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto S
	default:
	}
T:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 30247
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 20997
	ch = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto U
	}
	aA = x + 4790
V:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 3 {
		goto W
	}
	aB = 4
X:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, x+99579, b)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		goto i
	}
	bY = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bY {
		goto i
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bZ
	if bZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S == 0 {
		goto j
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < b0 {
		goto j
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = b1
	if b1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if T == 0 {
		goto k
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < b2 {
		goto k
	}
	b3 = b2 + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = b3
	if b3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	b4 = m.G1
	Fn3764(m, b4+30082, 289, b4+1116)
	a = m.M
	B = 0
d:
	m.G0 = b + 112
	return B
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Q == 0 {
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = am
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P + 30247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = P + 5543
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P + 20997
	c9 = m.G15
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = m.Env.PyErr_Format(m, da, P+99579, b+32)
	a = m.M
	goto h
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if k != 0 {
		goto Y
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+41105)
	a = m.M
x:
	bN = m.G1
	Fn3764(m, bN+30082, 290, bN+1116)
	a = m.M
	j = 0
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if K == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if L == 0 {
		goto n
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bQ {
		goto n
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bR
	if bR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
n:
	N = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if N == 0 {
		goto o
	}
	bS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bS {
		goto o
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bT
	if bT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if O == 0 {
		B = j
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bU {
		B = j
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bV
	if bV != 0 {
		B = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = j
	goto d
s:
	switch l2 + -3 {
	case 0:
		ac = 0
		goto y
	case 1:
		goto Z
	default:
		goto T
	}
t:
	b8 = m.G1
	b9 = Fn3804(m, l3, l1+l2<<2, b+64, b+96, l2, V, b8+30247)
	a = m.M
	if b9 < 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		w = ar
		goto aa
	}
	ca = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < as {
		goto ab
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = as + 1
ab:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = at
	w = at
aa:
	if 2 < uint32(l2) {
		r = w
		goto b
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if cc != 0 {
		goto ac
	}
	am = l2
	goto l
u:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aq + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	goto t
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	goto u
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	goto v
S:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	goto w
ac:
	aa = l2 + 1
	if aa == 3 {
		r = w
		goto b
	}
	cd = *(*int32)(unsafe.Add(a, uint32(b+96+aa<<2)))
	if cd == 0 {
		am = aa
		goto l
	}
	ab = l2 + 2
	if ab == 3 {
		r = w
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(b+96+ab<<2)))
	if ce == 0 {
		am = ab
		goto l
	}
	r = w
	goto b
y:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aw {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aw + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ax {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = ax + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = af
	if ac != 0 {
		r = ac
		goto b
	}
	cf = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(cf)))
	if 1073741823 < ay {
		goto ak
	}
	cg = m.G5
	*(*int32)(unsafe.Add(a, uint32(cg))) = ay + 1
ak:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = az
	r = az
	goto b
Z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	ac = C
	goto y
U:
	aA = x + 5543
	goto V
W:
	aB = 3
	goto X
Y:
	l = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aC + 1
am:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	co = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aD = b + 68
	aE = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[98])))
	ah = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cp = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[99])))
	if ah != cp {
		goto an
	}
	aF = 24
ao:
	aG = *(*int32)(unsafe.Add(a, uint32(D+aF)))
	if aG == 0 {
		goto z
	}
	cs = m.T0[aG].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aD, -2147483646, 0)
	a = m.M
	g = cs
ap:
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	if g == 0 {
		goto x
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	d = m.Env.PyObject_VectorcallMethod(m, cv, b+64, int32(-2147483644), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto p
	}
	ai = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ai
	if ai != 0 {
		aM = ai
		goto ar
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL
ar:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto x
	}
	aO = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[101])))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[102])))
	cx = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cw, aj, cx)
	a = m.M
	if y == 0 {
		goto as
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		n = y
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aP + 1
	n = y
B:
	h = Fn3844(m, ag, n)
	a = m.M
	if h != 0 {
		goto at
	}
	G = 0
	H = 291
	I = n
au:
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		p = G
		q = H
		goto q
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		p = G
		q = H
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	p = G
	q = H
q:
	if p == 0 {
		c = q
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		c = q
		goto a
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		c = q
		goto a
	}
	bJ = p
	bK = q
av:
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
	c = bK
a:
	bL = m.G1
	Fn3764(m, bL+30082, c, bL+1116)
	a = m.M
	c8 = *(*int32)(unsafe.Add(a, uint32(d)))
	J = 0
	al = c8
aw:
	if 1073741823 < al {
		j = J
		goto e
	}
	bM = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bM
	if bM != 0 {
		j = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = J
	goto e
z:
	ct = m.Env.PyObject_VectorcallDict(m, D, aD, int32(-2147483646), int32(0))
	a = m.M
	g = ct
	goto ap
an:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+85)))
	if cq&8 == 0 {
		goto z
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ah)+28))
	aF = cr
	goto ao
as:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto C
	}
	cy = m.G18
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aQ, cz)
	a = m.M
	if cA != 0 {
		goto ax
	}
	c = 291
	goto a
C:
	aR = Fn3770(m, aj)
	a = m.M
	if aR != 0 {
		n = aR
		goto B
	}
	c = 291
	goto a
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
at:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	cB = m.G9
	if h == cB {
		goto E
	}
	cC = m.G10
	if h == cC {
		goto E
	}
	cD = m.G5
	if h != cD {
		goto ay
	}
E:
	cE = m.G9
	aW = base.B2i32(h == cE)
az:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	if aW == 0 {
		goto f
	}
	cF = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[103])))
	cG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if a0 == 0 {
		goto aA
	}
	cH = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, l, aZ)
	a = m.M
	e = cH
aB:
	if e != 0 {
		goto aC
	}
	c = 292
	goto a
r:
	bB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bB {
		goto G
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bC
	if bC != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
G:
	if u == 0 {
		c = v
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bD {
		c = v
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bE
	if bE != 0 {
		c = v
		goto a
	}
	bJ = u
	bK = v
	goto av
ay:
	aU = 0
	aV = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aU <= aV {
		aW = aV
		goto az
	}
	u = aU
	A = h
	v = 291
	goto r
f:
	bc = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[101])))
	ak = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[104])))
	cQ = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cP, ak, cQ)
	a = m.M
	if z == 0 {
		goto aD
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		o = z
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bd + 1
	o = z
H:
	i = Fn3844(m, ag, o)
	a = m.M
	if i != 0 {
		goto aE
	}
	u = 0
	A = o
	v = 293
	goto r
aA:
	cI = m.Env.PyObject_GetAttr(m, l, aZ)
	a = m.M
	e = cI
	goto aB
aC:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aF:
	cJ = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[105])))
	cK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if a3 == 0 {
		goto aG
	}
	cL = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, d, a2)
	a = m.M
	s = cL
aH:
	if s != 0 {
		goto aI
	}
	G = e
	H = 292
	I = e
	goto au
aG:
	cM = m.Env.PyObject_GetAttr(m, d, a2)
	a = m.M
	s = cM
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	E = m.Env.PyObject_VectorcallMethod(m, cO, b+64, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto K
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
K:
	if E == 0 {
		c = 292
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto f
aD:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto L
	}
	cR = m.G18
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_GivenExceptionMatches(m, be, cS)
	a = m.M
	if cT != 0 {
		goto aJ
	}
	c = 293
	goto a
L:
	bf = Fn3770(m, ak)
	a = m.M
	if bf != 0 {
		o = bf
		goto H
	}
	c = 293
	goto a
aJ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
aE:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto M
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
M:
	cU = m.G9
	if i == cU {
		goto N
	}
	cV = m.G10
	if i == cV {
		goto N
	}
	cW = m.G5
	if i != cW {
		goto aK
	}
N:
	cX = m.G9
	bj = base.B2i32(i == cX)
aL:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto O
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
O:
	if bj == 0 {
		goto g
	}
	cY = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[107])))
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cZ)+72))
	if bn == 0 {
		goto aM
	}
	c0 = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, l, bm)
	a = m.M
	f = c0
aN:
	if f != 0 {
		goto aO
	}
	c = 294
	goto a
aK:
	bi = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= bi {
		bj = bi
		goto aL
	}
	p = i
	q = 293
	goto q
g:
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	if bz <= 1073741823 {
		goto aP
	}
	j = d
	goto e
aM:
	c1 = m.Env.PyObject_GetAttr(m, l, bm)
	a = m.M
	f = c1
	goto aN
aO:
	bo = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bo {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bo + 1
aQ:
	c2 = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[105])))
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(c3)+72))
	if bq == 0 {
		goto aR
	}
	c4 = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, d, bp)
	a = m.M
	t = c4
aS:
	if t != 0 {
		goto aT
	}
	u = f
	A = f
	v = 294
	goto r
aR:
	c5 = m.Env.PyObject_GetAttr(m, d, bp)
	a = m.M
	t = c5
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	F = m.Env.PyObject_VectorcallMethod(m, c7, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < br {
		goto P
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bs
	if bs != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
P:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bt {
		goto Q
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bu
	if bu != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
Q:
	bv = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bv {
		goto R
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bw
	if bw != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
R:
	if F == 0 {
		c = 294
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto g
aP:
	bA = bz + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = bA
	J = d
	al = bA
	goto aw
}
func Fn4713(m *base.Module, l0 int32) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[108])))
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
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108]))) = l0
	H = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[109]))) = H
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
	aK = m.Env.PyImport_AddModuleRef(m, aJ+15224)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[110]))) = aK
	if aK == 0 {
		b = I
		goto a
	}
	aL = m.G1
	aM = m.Env.PyImport_AddModuleRef(m, aL+54893)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[111]))) = aM
	if aM == 0 {
		b = I
		goto a
	}
	aN = 0
	Y = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[108])))
	cq = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[110])))
	cr = m.Env.PyObject_SetAttrString(m, cp, Y+80526, cq)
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
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aa + 47624
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa + 43845
	aP = e + 32
	ct = m.Env.PyOS_snprintf(m, aP, int32(200), aa+65154, e)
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
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[112]))) = aQ
	if aQ == ac {
		b = ac
		goto a
	}
	ad = 0
	aR = m.G1
	aS = m.Env.PyBytes_FromStringAndSize(m, aR+100125, ad)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[113]))) = aS
	if aS == ad {
		b = ad
		goto a
	}
	ae = 0
	aT = m.G1
	aU = m.Env.PyUnicode_FromStringAndSize(m, aT+100125, ae)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[114]))) = aU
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
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(aV+396528+J))))
	aW = cw & 31
	aX = 0
	K = m.Env.PyUnicode_DecodeUTF8(m, aV+396576+ag, aW, aX)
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
	*(*int32)(unsafe.Add(a, uint32(cy+878852+J+24))) = L
	aY = ah + 1
	if aY != 11 {
		J = J + 4
		ag = ag + aW
		ah = aY
		goto G
	}
	g = 0
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[115])))
	cB = m.Env.PyObject_Hash(m, cA)
	a = m.M
	if cB == -1 {
		b = g
		goto a
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[116])))
	cE = m.Env.PyObject_Hash(m, cD)
	a = m.M
	if cE == -1 {
		b = g
		goto a
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[117])))
	cH = m.Env.PyObject_Hash(m, cG)
	a = m.M
	if cH == -1 {
		b = g
		goto a
	}
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[118])))
	cK = m.Env.PyObject_Hash(m, cJ)
	a = m.M
	if cK == -1 {
		b = g
		goto a
	}
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[119])))
	cN = m.Env.PyObject_Hash(m, cM)
	a = m.M
	if cN == -1 {
		b = g
		goto a
	}
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[120])))
	cQ = m.Env.PyObject_Hash(m, cP)
	a = m.M
	if cQ == -1 {
		b = g
		goto a
	}
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[121])))
	cT = m.Env.PyObject_Hash(m, cS)
	a = m.M
	if cT == -1 {
		b = g
		goto a
	}
	cU = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+uint32(_consts[122])))
	cW = m.Env.PyObject_Hash(m, cV)
	a = m.M
	if cW == -1 {
		b = g
		goto a
	}
	cX = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+uint32(_consts[123])))
	cZ = m.Env.PyObject_Hash(m, cY)
	a = m.M
	if cZ == -1 {
		b = g
		goto a
	}
	c0 = m.G1
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[124])))
	c2 = m.Env.PyObject_Hash(m, c1)
	a = m.M
	if c2 == -1 {
		b = g
		goto a
	}
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[125])))
	c5 = m.Env.PyObject_Hash(m, c4)
	a = m.M
	if c5 == -1 {
		b = g
		goto a
	}
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[126])))
	if c7 == 0 {
		goto q
	}
	ai = m.G1
	c8 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[108])))
	c9 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[119])))
	da = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[117])))
	db = m.Env.PyObject_SetAttr(m, c8, c9, da)
	a = m.M
	if 0 <= db {
		goto q
	}
	b = 1
a:
	dq = m.G1
	dr = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[108])))
	if dr == 0 {
		goto I
	}
	ds = m.G1
	dt = *(*int32)(unsafe.Add(a, uint32(ds)+uint32(_consts[109])))
	if b^1|base.B2i32(dt == 0) != 0 {
		goto c
	}
	du = m.G1
	C = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(du)+uint32(_consts[127])))
	if D == 0 {
		goto e
	}
	dv = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(dv)+uint32(_consts[128])))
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
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+uint32(_consts[109])))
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
	X = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[108])))
	if X == 0 {
		goto d
	}
	dU = m.G1
	*(*int32)(unsafe.Add(a, uint32(dU)+uint32(_consts[108]))) = 0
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
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[108])))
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
	m.Env.PyErr_SetString(m, co, cm+98521)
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
	dd = m.Env.PyDict_GetItemString(m, aj, dc+47624)
	a = m.M
	if dd != 0 {
		goto R
	}
	aZ = m.G1
	de = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[108])))
	df = m.Env.PyDict_SetItemString(m, aj, aZ+47624, de)
	a = m.M
	if df < 0 {
		b = f
		goto a
	}
R:
	ak = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[109])))
	N = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[122])))
	a0 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[125])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(dj)+uint32(_consts[122])))
	v = Fn4714(m, n, bf)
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
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+uint32(_consts[109])))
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
	dn = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[109])))
	do = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[121])))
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
	at = m.Env.PyCode_NewEmpty(m, bA+2703, bA+47619, int32(1))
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
	m.Env.PyErr_SetString(m, dA, dy+47619)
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
	p = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[127])))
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
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[127]))) = T
	*(*int64)(unsafe.Add(a, uint32(bQ)+uint32(_consts[128]))) = 274877906945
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
	bJ = m.Env.PyCode_NewEmpty(m, bI+2703, bI+47619, int32(1))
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
	k = *(*int32)(unsafe.Add(a, uint32(dG)+uint32(_consts[128])))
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
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[129])))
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
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[129]))) = bZ
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[127]))) = aA
	dM = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[128])))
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
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[128])))
	b7 = dO
an:
	dP = m.G1
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[128]))) = b7 + b8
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
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto c
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g == 0 {
		goto d
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
e:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto f
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if n == 0 {
		goto g
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
g:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	b = 0
a:
	return b
}
func Fn5671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cL = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cL
	dF = *(*int64)(unsafe.Add(a, uint32(aQ)+uint32(_consts[131])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Q + 5156
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q + 20997
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, Q+99579, b+48)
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
	Fn5423(m, cJ+5123, 561, cJ+1681)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ag + 5156
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag + 20997
	dC = m.G15
	dD = *(*int32)(unsafe.Add(a, uint32(dC)))
	dE = m.Env.PyErr_Format(m, dD, ag+99579, b+80)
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
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+uint32(_consts[132])))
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
	c0 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[134])))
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
	Fn5423(m, bb+5123, 562, bb+1681)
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
	cS = Fn5541(m, l3, aR, b+104, ao, b+120, l2, P, cR+5156, ao)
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
	cN = Fn5541(m, l3, aR, b+104, al, b+120, l2, P, cM+5156, al)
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
	Fn5423(m, bd+5123, 563, bd+1681)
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
	be = *(*int32)(unsafe.Add(a, uint32(c2)+uint32(_consts[135])))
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
	Fn5423(m, cy+5123, 563, cy+1681)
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
	db = m.G31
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
	dg = m.G32
	if bB == dg {
		goto ax
	}
	dh = m.G31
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
	b2 = Fn5549(m, l, z)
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
	dt = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[136])))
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
	c6 = m.G31
	if bh == c6 {
		goto aD
	}
	c7 = m.G32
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
	dy = Fn5550(m)
	a = m.M
	if dy != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b9
	cc = m.G1
	if t != 0 {
		goto aI
	}
	cd = 20997
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc + cd
	dz = m.G26
	dA = *(*int32)(unsafe.Add(a, uint32(dz)))
	dB = m.Env.PyErr_Format(m, dA, cc+42843, b+32)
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
	dd = m.G27
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = Fn5458(m, bu, de)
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
	dk = m.G26
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_Format(m, dl, dj+99663, b)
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
	bJ = 20997
aR:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bI + bJ
	dn = m.G26
	do = *(*int32)(unsafe.Add(a, uint32(dn)))
	dp = m.Env.PyErr_Format(m, do, bI+42843, b+16)
	a = m.M
	Z = aD
	goto j
aQ:
	bJ = 100125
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
	ds = Fn5547(m, dr, 2)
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
	cd = 100125
	goto aJ
}
func Fn7068(m *base.Module) int32 {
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
	aF = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[138])))
	aH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[139])))
	aI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[140])))
	Q = Fn7100(m, b+124, b+128, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[141]))) = Q
	if Q == P {
		goto a
	}
	u = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[138])))
	aM = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	R = Fn7100(m, b+120, b+128, aL, aM, aN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[138])))
	aT = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
	aU = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
	S = Fn7100(m, b+116, b+128, aS, aT, aU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152]))) = S
	if S == 0 {
		goto a
	}
	i = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[148])))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	T = Fn7100(m, b+112, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157]))) = T
	if T == 0 {
		goto a
	}
	r = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[138])))
	a7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[159])))
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	U = Fn7100(m, b+108, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[160]))) = U
	if U == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[138])))
	bm = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	V = Fn7100(m, b+104, b+128, bl, bm, bn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173]))) = V
	if V == 0 {
		goto a
	}
	v = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	br = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	bs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[176])))
	W = Fn7100(m, b+100, b+128, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[177]))) = W
	if W == 0 {
		goto a
	}
	o = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[138])))
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	X = Fn7100(m, b+96, b+128, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[182]))) = X
	if X == 0 {
		goto a
	}
	e = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
	Y = Fn7100(m, b+92, b+128, bG, bH, bI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = Y
	if Y == 0 {
		goto a
	}
	f = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
	bR = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[196])))
	Z = Fn7100(m, b+88, b+128, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[197]))) = Z
	if Z == 0 {
		goto a
	}
	g = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[138])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	b0 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	aa = Fn7100(m, b+84, b+128, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	b6 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	b7 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	ab = Fn7100(m, b+80, b+128, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211]))) = ab
	if ab == 0 {
		goto a
	}
	s = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	ac = Fn7100(m, b+76, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215]))) = ac
	if ac == 0 {
		goto a
	}
	w = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[138])))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[217])))
	ci = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	ad = Fn7100(m, b+72, b+128, cg, ch, ci, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219]))) = ad
	if ad == 0 {
		goto a
	}
	x = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[138])))
	cm = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[221])))
	cn = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[222])))
	ae = Fn7100(m, b+68, b+128, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[223]))) = ae
	if ae == 0 {
		goto a
	}
	y = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[138])))
	cr = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[225])))
	cs = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[226])))
	af = Fn7100(m, b+64, b+128, cq, cr, cs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[227]))) = af
	if af == 0 {
		goto a
	}
	z = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[138])))
	cw = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[229])))
	cx = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[230])))
	ag = Fn7100(m, b+60, b+128, cv, cw, cx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[231]))) = ag
	if ag == 0 {
		goto a
	}
	j = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138])))
	cE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	cF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[236])))
	ah = Fn7100(m, b+56, b+128, cD, cE, cF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237]))) = ah
	if ah == 0 {
		goto a
	}
	A = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[138])))
	cJ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[239])))
	cK = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[240])))
	ai = Fn7100(m, b+52, b+128, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[241]))) = ai
	if ai == 0 {
		goto a
	}
	B = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[138])))
	cO = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[243])))
	cP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[244])))
	aj = Fn7100(m, b+48, b+128, cN, cO, cP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[245]))) = aj
	if aj == 0 {
		goto a
	}
	C = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cQ
	ak = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ak
	cR = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	cT = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[248])))
	al = Fn7100(m, b+44, b+128, cS, ak, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[249]))) = al
	if al == 0 {
		goto a
	}
	q = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	am = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	cV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[252])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cX
	cY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[138])))
	cZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[254])))
	an = Fn7100(m, b+40, b+128, cY, am, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[255]))) = an
	if an == 0 {
		goto a
	}
	t = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[257])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	c4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[258])))
	c5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[259])))
	ao = Fn7100(m, b+36, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[260]))) = ao
	if ao == 0 {
		goto a
	}
	D = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	ap = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ap
	c7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[138])))
	c9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[263])))
	aq = Fn7100(m, b+32, b+128, c8, ap, c9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[264]))) = aq
	if aq == 0 {
		goto a
	}
	E = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = da
	db = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = db
	dc = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[138])))
	dd = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[266])))
	de = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[267])))
	ar = Fn7100(m, b+28, b+128, dc, dd, de, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[268]))) = ar
	if ar == 0 {
		goto a
	}
	F = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[138])))
	di = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[270])))
	dj = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[267])))
	as = Fn7100(m, b+24, b+128, dh, di, dj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[271]))) = as
	if as == 0 {
		goto a
	}
	G = m.G1
	dk = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[138])))
	dn = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[273])))
	do = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[274])))
	at = Fn7100(m, b+20, b+128, dm, dn, do, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[275]))) = at
	if at == 0 {
		goto a
	}
	h = m.G1
	dp = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dq
	dr = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = dt
	du = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[278])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = du
	dv = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[138])))
	dw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[279])))
	dx = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	au = Fn7100(m, b+16, b+128, dv, dw, dx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281]))) = au
	if au == 0 {
		goto a
	}
	k = m.G1
	dy = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dB
	dC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[138])))
	dE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[209])))
	dF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[284])))
	av = Fn7100(m, b+12, b+128, dD, dE, dF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[285]))) = av
	if av == 0 {
		goto a
	}
	H = m.G1
	dG = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[286])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dH
	dI = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[138])))
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[287])))
	dK = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[288])))
	aw = Fn7100(m, b+8, b+128, dI, dJ, dK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[289]))) = aw
	if aw == 0 {
		goto a
	}
	I = m.G1
	dL = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dM
	dN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[138])))
	dO = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[207])))
	dP = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[291])))
	ax = Fn7100(m, b+4, b+128, dN, dO, dP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[292]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dQ
	dR = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = dS
	dT = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dT
	dU = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	dW = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[294])))
	dX = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[295])))
	ay = Fn7100(m, b, b+128, dV, dW, dX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[296]))) = ay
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
func Fn8584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ao, cd, b, e, ce, cf, ap, cg, ch, ci, S, aq, cj, d, ck, w int32
	var cl, cm, T, cn, co, cp, cq, ar, g, cr, cs, ct, cu, cv, U, as int32
	var at, au, cw, x, cx, cy, V, cz, cA, cB, cC, h, cD, cE, cF, cG int32
	var cH, W, av, aw, y, ax, ay, az, cI, cJ, I, cK, cL, z, aA, aB int32
	var aC, aD, aE, aF, cM, aG, X, cN, aH, cO, cP, i, aI, cQ, Y, cR int32
	var A, aJ, aK, cS, cT, cU, aL, j, cV, aM, cW, aN, cX, cY, p, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, B, cZ, c0, o, c1, c2, Z, aa int32
	var aX, aY, aZ, a0, C, a1, ab, a2, c3, c4, D, a3, a4, a5, a6, a7 int32
	var s, a8, a9, c5, c6, E, ba, bb, bc, bd, be, bf, c7, J, bg, bh int32
	var K, t, bi, c8, bj, c9, da, L, bk, bl, bm, bn, db, F, dc, u int32
	var dd, ac, de, df, dg, dh, bo, k, di, dj, dk, dl, dm, ad, bp, bq int32
	var br, ae, bs, dn, do, bt, dp, dq, dr, af, ag, bu, ds, dt, bv, du int32
	var dv, dw, f, bw, bx, by, dx, dy, bz, bA, ah, bB, bC, bD, bE, bF int32
	var dz, ai, dA, G, bG, bH, dB, dC, dD, bI, l, dE, bJ, dF, bK, dG int32
	var dH, n, bL, bM, dI, dJ, aj, ak, bN, bO, bP, bQ, H, v, bR, bS int32
	var dK, bT, bU, bV, bW, bX, N, bY, bZ, b0, b1, b2, b3, b4, O, al int32
	var am, an, b5, b6, P, Q, R, b7, b8, q, r, b9, ca, c, dL, cb int32
	var dM, cc int32
	ao = 0
	cd = m.G0
	b = cd - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch ce {
	case 0:
		goto V
	case 1:
		goto W
	default:
		cc = ao
	}
X:
	m.G0 = b + 16
	return cc
p:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cc = dM
	goto X
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8365(m, l0)
	a = m.M
	goto p
a:
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if dL == 0 {
		goto b
	}
	Fn8559(m, 0)
	a = m.M
	cb = m.G1
	Fn8351(m, cb+35450, c, cb+1011)
	a = m.M
	goto b
c:
	if r == 0 {
		c = q
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b9 {
		c = q
		goto a
	}
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ca
	if ca != 0 {
		c = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = q
	goto a
q:
	b7 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < b7 {
		q = Q
		r = R
		goto c
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = b8
	if b8 != 0 {
		q = Q
		r = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	q = Q
	r = R
	goto c
r:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		goto s
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if al == 0 {
		q = am
		r = an
		goto c
	}
	P = al
	Q = am
	R = an
	goto q
t:
	O = b2
	al = b3
	am = b4
	an = 0
	goto r
u:
	b2 = b0
	b3 = 0
	b4 = b1
	goto t
v:
	b0 = i
	b1 = 139
	goto u
k:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = K
	t = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		bj = K
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = bi + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bj = c8
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bj
	c9 = m.G1
	da = *(*int32)(unsafe.Add(a, uint32(c9)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	L = m.Env.PyObject_VectorcallMethod(m, da, b+4, int32(-2147483646), int32(0))
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bk {
		goto w
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bl
	if bl != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if L != 0 {
		goto Z
	}
	c = 142
	goto a
d:
	cM = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[299])))
	X = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aH == 0 {
		goto aa
	}
	cO = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, X, aG)
	a = m.M
	i = cO
ab:
	if i != 0 {
		goto ac
	}
	c = 139
	goto a
e:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
f:
	aD = 137
	if d == 0 {
		c = aD
		goto a
	}
	b0 = d
	b1 = aD
	goto u
x:
	if au == 0 {
		goto e
	}
	cw = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[300])))
	cx = m.G5
	if x != cx {
		goto ad
	}
	cy = m.G5
	if d != cy {
		goto g
	}
	y = 0
h:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto y
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if y == 0 {
		goto d
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	cI = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cJ
	I = 138
	cK = m.G6
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	z = Fn8355(m, cL, b+8, -2147483647)
	a = m.M
	if z == az {
		c = I
		goto a
	}
	aA = 0
	Fn8388(m, z, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		c = I
		goto a
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	c = I
	goto a
i:
	g = m.Env.PyObject_RichCompare(m, d, w, int32(3))
	a = m.M
	if g == 0 {
		goto f
	}
	cr = m.G9
	if g == cr {
		goto z
	}
	cs = m.G10
	if g == cs {
		goto z
	}
	ct = m.G5
	if g != ct {
		goto ae
	}
z:
	cu = m.G9
	U = base.B2i32(g == cu)
af:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto A
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if U < 0 {
		goto f
	}
	au = U
	goto x
W:
	if l2 != 0 {
		goto ag
	}
	c = 141
	goto a
V:
	cf = m.G5
	if l2 == cf {
		goto ah
	}
	ap = 136
	if l2 == 0 {
		c = ap
		goto a
	}
	cg = m.G1
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	m.Env.PyErr_SetString(m, ci, cg+54604)
	a = m.M
	c = ap
	goto a
ah:
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		d = S
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
	cj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = cj
ai:
	ck = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[297])))
	cl = m.G5
	if w != cl {
		goto aj
	}
	cm = m.G5
	if d != cm {
		goto i
	}
	goto e
aj:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G34
	if T == cn {
		goto i
	}
	co = m.G12
	if T != co {
		goto ak
	}
	if d == w {
		goto e
	}
	goto i
ak:
	cp = m.G14
	if T != cp {
		goto i
	}
	if d == w {
		goto e
	}
	cq = m.Env.PyUnicode_Equal(m, d, w)
	a = m.M
	au = base.B2i32(cq == 0)
	goto x
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < ar {
		K = l2
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ar + 1
	K = l2
	goto k
ae:
	cv = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	U = cv
	goto af
g:
	h = m.Env.PyObject_RichCompare(m, d, x, int32(3))
	a = m.M
	if h == 0 {
		goto f
	}
	cD = m.G9
	if h == cD {
		goto B
	}
	cE = m.G10
	if h == cE {
		goto B
	}
	cF = m.G5
	if h != cF {
		goto al
	}
B:
	cG = m.G9
	W = base.B2i32(h == cG)
am:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
C:
	if W < 0 {
		goto f
	}
	y = W
	goto h
ad:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G34
	if V == cz {
		goto g
	}
	cA = m.G12
	if V != cA {
		goto an
	}
	if d != x {
		goto g
	}
	y = 0
	goto h
an:
	cB = m.G14
	if V != cB {
		goto g
	}
	if d == x {
		y = 0
		goto h
	}
	cC = m.Env.PyUnicode_Equal(m, d, x)
	a = m.M
	y = base.B2i32(cC == 0)
	goto h
al:
	cH = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	W = cH
	goto am
aa:
	cP = m.Env.PyObject_GetAttr(m, X, aG)
	a = m.M
	i = cP
	goto ab
ac:
	aI = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[302])))
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[303])))
	cR = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cQ, Y, cR)
	a = m.M
	if A == 0 {
		goto ao
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		j = A
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ + 1
	j = A
D:
	cV = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[304])))
	cW = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if aN == 0 {
		goto ap
	}
	cX = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, j, aM)
	a = m.M
	p = cX
aq:
	aO = 139
	if p == 0 {
		b2 = i
		b3 = j
		b4 = aO
		goto t
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	aR = 0
	aS = Fn8576(m, i, p)
	a = m.M
	if aS < aR {
		O = i
		al = aR
		am = aO
		an = p
		goto r
	}
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	aV = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
G:
	if aS == 0 {
		goto ar
	}
	B = 140
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[305])))
	o = Fn8343(m, c0)
	a = m.M
	if o == 0 {
		c = B
		goto a
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	c2 = m.G23
	if c1 == c2 {
		goto as
	}
	C = o
	a1 = b + 8
	ab = 0
	a2 = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	D = Fn8355(m, C, a1, a2)
	a = m.M
	Fn8319(m, ab)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
H:
	if D == 0 {
		c = B
		goto a
	}
	a5 = 0
	Fn8388(m, D, a5, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		c = B
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		c = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = B
	goto a
ao:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto au
	}
	cS = m.G18
	cT = *(*int32)(unsafe.Add(a, uint32(cS)))
	cU = m.Env.PyErr_GivenExceptionMatches(m, aK, cT)
	a = m.M
	if cU == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aL = Fn8354(m, Y)
	a = m.M
	if aL == 0 {
		goto v
	}
	j = aL
	goto D
ap:
	cY = m.Env.PyObject_GetAttr(m, j, aM)
	a = m.M
	p = cY
	goto aq
ar:
	s = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a8 + 1
av:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a9
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	E = m.Env.PyObject_VectorcallMethod(m, c6, b+4, int32(-2147483647), a9)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto I
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	bc = 141
	if E == 0 {
		c = bc
		goto a
	}
	bd = Fn8557(m, l0, E, b+12)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
J:
	if bd == 1 {
		goto aw
	}
	if bd != 0 {
		c = bc
		goto a
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	K = c7
	goto k
as:
	Z = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(o)+12))
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aX {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + 1
ax:
	aY = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aY {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aY + 1
ay:
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto K
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a0
	if a0 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
K:
	C = Z
	a1 = b + 4
	ab = aa
	a2 = 2
	goto at
aw:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto p
Z:
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto L
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
L:
	db = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[297])))
	dc = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F != dc {
		goto az
	}
	dd = m.G5
	if u != dd {
		goto j
	}
m:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bs = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	dn = m.G11
	do = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(do)+uint32(_consts[297])))
	if bs == dn {
		goto aA
	}
	dp = m.G33
	if bs != dp {
		goto aB
	}
aA:
	dq = Fn8551(m, ae, bt)
	a = m.M
	af = dq
aC:
	if af != 0 {
		bE = af
		goto M
	}
	c = 145
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bE
	bF = m.G1
	dz = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[302])))
	ai = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[308])))
	dA = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, dz, ai, dA)
	a = m.M
	if G == 0 {
		goto aD
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		l = G
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bG + 1
	l = G
N:
	dE = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(dE)+uint32(_consts[309])))
	dF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(dF)+72))
	if bK == 0 {
		goto aE
	}
	dG = m.T0[bK].(func(*base.Module, int32, int32) int32)(m, l, bJ)
	a = m.M
	n = dG
aF:
	if n != 0 {
		goto aG
	}
	P = l
	Q = 148
	R = 0
	goto q
aH:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bu = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ds = m.G11
	dt = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dt)+uint32(_consts[310])))
	if bu == ds {
		goto aI
	}
	du = m.G33
	if bu != du {
		goto aJ
	}
aI:
	dv = Fn8551(m, ag, bv)
	a = m.M
	f = dv
aK:
	bw = 147
	if f == 0 {
		c = bw
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bx {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bx + 1
aL:
	by = m.G1
	dx = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dx
	dy = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[312])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	bz = m.Env.PyObject_VectorcallMethod(m, dy, b+4, int32(-2147483646), int32(0))
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto n
	}
	ah = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		bC = ah
		goto aM
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB
aM:
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bD
	if bD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if bz == 0 {
		c = bw
		goto a
	}
	bE = bz
	goto M
O:
	if br == 0 {
		goto aH
	}
	goto m
j:
	bo = 144
	k = m.Env.PyObject_RichCompare(m, u, F, int32(2))
	a = m.M
	if k == 0 {
		c = bo
		goto a
	}
	di = m.G9
	if k == di {
		goto P
	}
	dj = m.G10
	if k == dj {
		goto P
	}
	dk = m.G5
	if k != dk {
		goto aN
	}
P:
	dl = m.G9
	ad = base.B2i32(k == dl)
aO:
	bp = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bp {
		goto Q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bq
	if bq != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
Q:
	if ad < 0 {
		c = bo
		goto a
	}
	br = ad
	goto O
az:
	ac = *(*int32)(unsafe.Add(a, uint32(u)+4))
	de = m.G34
	if ac == de {
		goto j
	}
	df = m.G12
	if ac != df {
		goto aP
	}
	if u == F {
		goto m
	}
	goto j
aP:
	dg = m.G14
	if ac != dg {
		goto j
	}
	if u == F {
		goto m
	}
	dh = m.Env.PyUnicode_Equal(m, u, F)
	a = m.M
	br = base.B2i32(dh != 0)
	goto O
aN:
	dm = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	ad = dm
	goto aO
aB:
	dr = m.Env.PyObject_GetItem(m, ae, bt)
	a = m.M
	af = dr
	goto aC
aJ:
	dw = m.Env.PyObject_GetItem(m, ag, bv)
	a = m.M
	f = dw
	goto aK
aD:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto R
	}
	dB = m.G18
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	dD = m.Env.PyErr_GivenExceptionMatches(m, bH, dC)
	a = m.M
	if dD != 0 {
		goto aQ
	}
	c = 148
	goto a
R:
	bI = Fn8354(m, ai)
	a = m.M
	if bI != 0 {
		l = bI
		goto N
	}
	c = 148
	goto a
aQ:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto R
aE:
	dH = m.Env.PyObject_GetAttr(m, l, bJ)
	a = m.M
	n = dH
	goto aF
aG:
	bL = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bL {
		goto S
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bM
	if bM != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
S:
	dI = *(*int32)(unsafe.Add(a, uint32(n)+4))
	dJ = m.G23
	if dI == dJ {
		goto aR
	}
	H = n
	v = 0
	bR = -2147483647
	bS = b + 8
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	dK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dK
	bT = Fn8355(m, H, bS, bR)
	a = m.M
	if v == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bW {
		goto T
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bX
	if bX != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
T:
	if bT != 0 {
		goto aT
	}
	c = 148
	goto a
aR:
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bN = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bN {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bN + 1
aU:
	bO = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bO {
		goto aV
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bO + 1
aV:
	bP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bP {
		goto U
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bQ
	if bQ != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
U:
	H = aj
	v = ak
	bR = 2
	bS = b + 4
	goto aS
aT:
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bT
	if N == 0 {
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bY {
		goto b
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bZ
	if bZ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
}
func Fn8714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bO, b, bP, S, T, an, U, bQ, bR, p, E, bS, bT, bU, F int32
	var ao, c, V, ap, aq, bV, bW, d, ar, as, W, X, bX, bY, bZ, b0 int32
	var G, b1, b2, b3, at, au, av, aw, ax, q, ay, az, aA, b4, b5, aB int32
	var i, aC, aD, aE, z, Y, e, aF, b6, r, b7, Z, s, b8, aG, aa int32
	var aH, ab, aI, b9, A, l, n, B, aJ, ca, cb, cc, aK, aL, aM, aN int32
	var cd, ce, cf, cg, f, ch, ci, aO, aP, ac, cj, ad, H, aQ, t, aR int32
	var I, ae, aS, aT, aU, aV, aW, aX, aY, aZ, ck, cl, w, a0, a1, cm int32
	var a2, a3, cn, J, a4, co, cp, cq, cr, cs, a5, ct, a6, cu, cv, K int32
	var cw, a7, a8, cx, cy, x, a9, ba, cz, bb, bc, cA, bd, be, cB, cC int32
	var af, bf, bg, cD, L, bh, cE, cF, cG, cH, cI, bi, cJ, bj, cK, cL int32
	var u, cM, bk, cN, cO, cP, cQ, y, bl, bm, cR, bn, bo, cS, bp, cT int32
	var bq, ag, cU, cV, cW, cX, cY, br, bs, bt, cZ, c0, ah, bu, bv, v int32
	var bw, bx, ai, by, bz, aj, bA, bB, N, bC, bD, C, g, h, O, bE int32
	var bF, P, ak, Q, bG, bH, bI, al, j, k, bJ, bK, o, R, bL, bM int32
	var bN, D int32
	var c1 int64
	_, _, _, _, _ = bU, b3, cc, cq, cG
	am = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = am
	bP = m.G1
	c1 = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[313])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c1
	if l3 == am {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 100125
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+99579, b+48)
	a = m.M
c:
	bN = m.G1
	Fn8629(m, bN+6123, 155, bN+2648)
	a = m.M
	D = 0
f:
	m.G0 = b + 128
	return D
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if R == 0 {
		D = o
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bL {
		D = o
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	if bM != 0 {
		D = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	D = o
	goto f
b:
	bJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bJ {
		o = k
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bK
	if bK != 0 {
		o = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	o = k
	goto e
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if Q == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	bI = m.G1
	Fn8629(m, bI+6123, ak, bI+2648)
	a = m.M
	al = 0
	if P == al {
		o = al
		goto e
	}
	j = P
	k = al
	goto b
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = g
	ak = h
	goto h
q:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if ax != 0 {
		goto N
	}
	if 1073741823 < q {
		goto r
	}
	ay = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
O:
	aA = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	aB = 0
	i = m.Env.PyObject_VectorcallMethod(m, b5, b+104, int32(-2147483646), aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	if i == aE {
		g = aB
		h = X
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 1
	if z == 1073741823 {
		e = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z == 0 {
		Y = i
		goto t
	}
	e = i
d:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aF
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aF
	b6 = m.G5
	if e == b6 {
		goto P
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+92))
	Z = b7
Q:
	s = *(*int32)(unsafe.Add(a, uint32(Z)))
	if s == 0 {
		goto R
	}
	b8 = m.G5
	if s != b8 {
		goto S
	}
R:
	aG = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aG != 0 {
		Z = aG
		goto Q
	}
	aa = 0
	A = aa
	l = aa
	n = aa
T:
	B = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if B != 0 {
		goto U
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aJ + 44610
	ca = m.G16
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aJ+54049, b+32)
	a = m.M
V:
	bq = 0
W:
	Fn8607(m, bq)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	cU = *(*int32)(unsafe.Add(a, uint32(b)+120))
	Fn8607(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ag
	cV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Fn8607(m, cV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ag
	cW = m.G38
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn8715(m, r, cX)
	a = m.M
	if cY != 0 {
		goto X
	}
	Fn8716(m, r, l, A, n)
	a = m.M
	C = 159
g:
	g = e
	h = C
	goto a
Y:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aw < av {
		g = av
		h = X
		goto a
	}
	ax = aw
	goto q
Z:
	if p == 0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto c
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
aa:
	aq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bW, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = W
	X = 156
	if d == W {
		g = W
		h = X
		goto a
	}
	bX = m.G9
	if d == bX {
		goto v
	}
	bY = m.G10
	if d == bY {
		goto v
	}
	bZ = m.G5
	if d != bZ {
		goto Y
	}
v:
	b0 = m.G9
	ax = base.B2i32(d == b0)
	goto q
o:
	if l2 != 1 {
		goto M
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	c = F
	goto k
p:
	U = 0
	bQ = m.G1
	bR = Fn8691(m, l3, l1+l2<<2, b+104, U, b+100, l2, S, bQ+6190, U)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bR < U {
		goto Z
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E + 6190
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E + 100125
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, E+99579, b+80)
	a = m.M
	goto c
L:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	goto p
t:
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	e = Y
	goto d
N:
	if !(q < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		e = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = d
		goto d
	}
	Y = d
	goto t
P:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
ad:
	aZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	w = m.Env.PyObject_VectorcallMethod(m, cl, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cm = m.G5
	if w != 0 {
		goto ae
	}
	g = cm
	h = 162
	goto a
S:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
af:
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
ag:
	b9 = m.Env.PyException_GetTraceback(m, s)
	a = m.M
	A = s
	l = ab
	n = b9
	goto T
U:
	aK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	aM = *(*int32)(unsafe.Add(a, uint32(aK)+56))
	if aM == 0 {
		goto x
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto x
	}
	cd = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, B, e)
	a = m.M
	f = cd
y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	if f == 0 {
		goto V
	}
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G14
	if ch != ci {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if aO <= 1073741823 {
		goto ai
	}
	t = f
l:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = A
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ae
	if I == ae {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if n == 0 {
		j = e
		k = t
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		j = e
		k = t
		goto b
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		j = e
		k = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = e
	k = t
	goto b
x:
	if aL == 0 {
		goto aj
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if ce != 0 {
		cf = Fn8708(m, B, e)
		a = m.M
		f = cf
		goto y
	}
aj:
	cg = Fn8709(m, B, e)
	a = m.M
	f = cg
	goto y
z:
	if 1073741823 < ad {
		t = H
		goto l
	}
	aQ = ad + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		t = H
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	t = H
	goto l
ah:
	ac = m.Env.PyObject_Str(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ac
	if ac == 0 {
		bq = f
		goto W
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)))
	ad = cj
	H = ac
	goto z
ai:
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	ad = aP
	H = f
	goto z
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto A
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cn = m.G5
	if w == cn {
		goto ak
	}
	J = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if J != 0 {
		goto al
	}
	a4 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = a4 + 45245
	co = m.G16
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, a4+54049, b+16)
	a = m.M
	cr = m.G5
	g = cr
	h = 163
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cT = m.G5
	j = cT
	k = bp
	goto b
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = c
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
am:
	a8 = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	x = m.Env.PyObject_VectorcallMethod(m, cy, b+104, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = x
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cz = m.G5
	if x != 0 {
		goto an
	}
	g = cz
	h = 164
	goto a
al:
	cs = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[319])))
	ct = *(*int32)(unsafe.Add(a, uint32(J)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ct)+72))
	if a6 == 0 {
		goto ao
	}
	cu = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, J, a5)
	a = m.M
	K = cu
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = K
	cw = m.G5
	if K != 0 {
		bp = K
		goto B
	}
	g = cw
	h = 163
	goto a
ao:
	cv = m.Env.PyObject_GetAttr(m, J, a5)
	a = m.M
	K = cv
	goto ap
an:
	bb = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bb {
		goto D
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bc
	if bc != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cA = m.G5
	if x == cA {
		goto aq
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
ar:
	be = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = be
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	af = m.Env.PyObject_VectorcallMethod(m, cC, b+104, int32(-2147483647), be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = af
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto E
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	cD = m.G5
	if af != 0 {
		bp = af
		goto B
	}
	g = cD
	h = 165
	goto a
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	L = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if L == 0 {
		bh = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = bh + 45245
		cE = m.G16
		cF = *(*int32)(unsafe.Add(a, uint32(cE)))
		cG = m.Env.PyErr_Format(m, cF, bh+54049, b)
		a = m.M
		cH = m.G5
		g = cH
		h = 167
		goto a
	}
	cI = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[320])))
	cJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bj == 0 {
		goto as
	}
	cK = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, L, bi)
	a = m.M
	u = cK
at:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = u
	cM = m.G5
	if u != 0 {
		goto au
	}
	P = cM
	ak = 167
	goto h
as:
	cL = m.Env.PyObject_GetAttr(m, L, bi)
	a = m.M
	u = cL
	goto at
au:
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bk
	cN = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	cP = m.G26
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)))
	y = Fn8624(m, cQ, b+108, -2147483646)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = y
	bl = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	cR = m.G5
	if y == 0 {
		P = cR
		ak = 166
		goto h
	}
	Fn8704(m, y)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	cS = m.G5
	g = cS
	h = 166
	goto a
X:
	br = m.G1
	Fn8629(m, br+6123, 159, br+2648)
	a = m.M
	Fn8717(m, r, b+120, b+124, b+116)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bs {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bs + 1
av:
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bt
	cZ = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	ah = m.Env.PyObject_VectorcallMethod(m, c0, b+104, int32(-2147483647), bt)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto H
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah == 0 {
		goto aw
	}
	bw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bw {
		goto I
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bx
	if bx != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	by = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < by {
		goto J
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bz
	if bz != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	bA = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bA {
		goto K
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bB
	if bB != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
K:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = 0
	Fn8716(m, r, l, A, n)
	a = m.M
	if e != 0 {
		j = e
		k = ah
		goto b
	}
	o = ah
	goto e
aw:
	Fn8716(m, r, l, A, n)
	a = m.M
	N = 161
	if v == 0 {
		C = N
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		C = N
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		C = N
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	C = N
	goto g
}
func Fn8860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var cu, b, aH, cv, aa, aI, ak, aJ, al, aK, cw, cx, am, aL, an, aM int32
	var ab, cy, cz, cA, cB, cC, aN, ao, ap, aO, cD, aP, aQ, aq, B, C int32
	var cE, cF, cG, cH, aR, aS, D, ar, cI, as, cJ, G, aT, aU, cK, cL int32
	var cM, aV, s, cN, aW, cO, aX, cP, cQ, v, aY, aZ, a0, a1, a2, a3 int32
	var a4, a5, at, au, cR, cS, H, I, cT, cU, c, a6, a7, cV, a8, cW int32
	var a9, cX, cY, n, ba, cZ, bb, c0, bc, c1, c2, i, ac, bd, be, E int32
	var bf, c3, c4, c5, h, bg, bh, bi, bj, bk, bl, bm, c6, bn, c7, bo int32
	var c8, c9, k, bp, bq, da, db, j, br, av, bs, bt, bu, dc, bv, dd int32
	var bw, de, df, l, bx, by, dg, dh, ad, bz, aw, bA, bB, bC, bD, bE int32
	var bF, di, ax, dj, J, bG, bH, dk, dl, dm, bI, bJ, bK, K, t, dn int32
	var bL, do, bM, dp, dq, w, bN, bO, dr, bP, bQ, o, p, q, bR, ds int32
	var ay, dt, L, bS, bT, du, dv, dw, bU, u, dx, bV, dy, bW, dz, dA int32
	var r, bX, bY, bZ, b0, b1, b2, dB, dC, dD, dE, F, b3, b4, N, O int32
	var P, Q, R, b5, b6, ae, az, aA, aB, b7, b8, S, T, U, V, W int32
	var X, b9, ca, aC, aD, aE, aF, aG, cb, cc, cd, d, e, f, g, ce int32
	var x, y, z, A, cf, cg, ch, ci, cj, ck, af, cl, cm, ag, cn, co int32
	var Y, ah, dF, dG, dH, ai, cp, cq, aj, cr, cs, ct, Z int32
	var dI int64
	_, _ = cA, dH
	cu = m.G0
	b = cu - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aH = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	dI = *(*int64)(unsafe.Add(a, uint32(aH)+uint32(_consts[323])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dI
	if l3 == 0 {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto c
	}
	if aa == 0 {
		goto r
	}
	aI = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ab = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ab + 243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ab + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ab + 20997
	cy = m.G15
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_Format(m, cz, ab+99579, b)
	a = m.M
d:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		goto h
	}
	cr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < cr {
		goto h
	}
	cs = cr + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = cs
	if cs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
h:
	ct = m.G1
	Fn8768(m, ct+233, 336, ct+2674)
	a = m.M
	Z = 0
e:
	m.G0 = b + 80
	return Z
c:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto d
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < cp {
		goto d
	}
	cq = cp + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = cq
	if cq != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = Y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ah + 243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ah + 20997
	dF = m.G15
	dG = *(*int32)(unsafe.Add(a, uint32(dF)))
	dH = m.Env.PyErr_Format(m, dG, ah+99579, b+32)
	a = m.M
	goto c
S:
	Y = B + 2
	goto b
T:
	Y = B + 3
	goto b
f:
	aS = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cI = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[324])))
	as = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[325])))
	cJ = *(*int32)(unsafe.Add(a, uint32(as)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cI, as, cJ)
	a = m.M
	if G == 0 {
		goto U
	}
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		s = G
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aT + 1
	s = G
t:
	cN = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[326])))
	cO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cO)+72))
	if aX == 0 {
		goto V
	}
	cP = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, s, aW)
	a = m.M
	v = cP
W:
	if v != 0 {
		goto X
	}
	aY = 0
	ae = s
	az = aY
	aA = aY
	aB = 337
Y:
	b7 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b7 {
		goto u
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b8
	if b8 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
u:
	S = 0
	if aA == S {
		d = az
		e = S
		f = S
		g = aB
		goto a
	}
	T = S
	U = az
	V = aA
	W = S
	X = aB
v:
	b9 = *(*int32)(unsafe.Add(a, uint32(V)))
	if b9 <= 1073741823 {
		goto Z
	}
	d = U
	e = W
	f = T
	g = X
a:
	ce = m.G1
	Fn8768(m, ce+233, g, ce+2674)
	a = m.M
	x = d
	y = 0
	z = e
	A = f
i:
	if x == 0 {
		goto j
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < cf {
		goto j
	}
	cg = cf + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = cg
	if cg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if A == 0 {
		goto k
	}
	ch = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ch {
		goto k
	}
	ci = ch + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ci
	if ci != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	if z == 0 {
		goto l
	}
	cj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < cj {
		goto l
	}
	ck = cj + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ck
	if ck != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	af = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if af == 0 {
		goto m
	}
	cl = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < cl {
		goto m
	}
	cm = cl + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = cm
	if cm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == 0 {
		Z = y
		goto e
	}
	cn = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < cn {
		Z = y
		goto e
	}
	co = cn + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = co
	if co != 0 {
		Z = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	Z = y
	goto e
w:
	aN = (2 - l2) & 3
	if aN == 0 {
		aq = l2
		goto aa
	}
	ao = l2
	ap = b + 56 + l2<<2
	aO = aN
ab:
	cD = *(*int32)(unsafe.Add(a, uint32(ap)))
	if cD == 0 {
		Y = ao
		goto b
	}
	aP = ao + 1
	aQ = aO + -1
	if aQ != 0 {
		ao = aP
		ap = ap + 4
		aO = aQ
		goto ab
	}
	aq = aP
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	B = aq
	C = b + 56 + aq<<2
ac:
	cE = *(*int32)(unsafe.Add(a, uint32(C)))
	if cE == 0 {
		Y = B
		goto b
	}
	cF = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if cF != 0 {
		goto ad
	}
	Y = B + 1
	goto b
P:
	cB = m.G1
	cC = Fn8824(m, l3, aI, b+64, b+56, l2, aa, cB+243)
	a = m.M
	if cC < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto R
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aL {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aL + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aM {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aM + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	goto f
s:
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	aK = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = al
	cw = m.G1
	cx = Fn8824(m, l3, aI, b+64, b+56, l2, aa, cw+243)
	a = m.M
	if cx < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
Q:
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto s
ad:
	cG = *(*int32)(unsafe.Add(a, uint32(C+8)))
	if cG == 0 {
		goto S
	}
	cH = *(*int32)(unsafe.Add(a, uint32(C+12)))
	if cH == 0 {
		goto T
	}
	aR = B + 4
	if aR != 2 {
		B = aR
		C = C + 16
		goto ac
	}
	goto f
x:
	cd = 0
	d = cd
	e = cb
	f = cd
	g = cc
	goto a
y:
	cb = 0
	cc = 337
	goto x
U:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ai
	}
	cK = m.G18
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = m.Env.PyErr_GivenExceptionMatches(m, aU, cL)
	a = m.M
	if cM == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aV = Fn8770(m, as)
	a = m.M
	if aV == 0 {
		goto y
	}
	s = aV
	goto t
V:
	cQ = m.Env.PyObject_GetAttr(m, s, aW)
	a = m.M
	v = cQ
	goto W
n:
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
	d = aC
	e = aE
	f = aF
	g = aG
	goto a
X:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	a1 = 0
	a2 = m.Env.PySequence_Contains(m, v, D)
	a = m.M
	if a1 <= a2 {
		goto aj
	}
	a3 = 0
	N = a3
	O = v
	P = a1
	Q = a3
	R = 337
A:
	b5 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < b5 {
		d = N
		e = P
		f = Q
		g = R
		goto a
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = b6
	if b6 == 0 {
		aC = N
		aD = O
		aE = P
		aF = Q
		aG = R
		goto n
	}
	d = N
	e = P
	f = Q
	g = R
	goto a
aj:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	at = 0
	if a2 != 0 {
		o = at
		p = at
		q = at
		goto g
	}
	au = 0
	cR = m.G1
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[327])))
	H = Fn8753(m, cS, au, au)
	a = m.M
	if H != 0 {
		goto ak
	}
	cb = au
	cc = 338
	goto x
g:
	bR = m.G1
	ds = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[324])))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[325])))
	dt = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	L = m.Env.X_PyDict_GetItem_KnownHash(m, ds, ay, dt)
	a = m.M
	if L == 0 {
		goto al
	}
	bS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bS {
		u = L
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = bS + 1
	u = L
C:
	dx = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[326])))
	dy = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bW = *(*int32)(unsafe.Add(a, uint32(dy)+72))
	if bW == 0 {
		goto am
	}
	dz = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, u, bV)
	a = m.M
	r = dz
an:
	if r != 0 {
		goto ao
	}
	T = q
	U = o
	V = u
	W = p
	X = 345
	goto v
ak:
	I = 0
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[328])))
	c = Fn8753(m, cU, I, I)
	a = m.M
	if c == 0 {
		d = H
		e = I
		f = 0
		g = 339
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
D:
	cV = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[329])))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cW)+72))
	if a9 == 0 {
		goto ap
	}
	cX = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, c, a8)
	a = m.M
	n = cX
aq:
	ba = 341
	if n != 0 {
		goto ar
	}
	d = c
	e = I
	f = 0
	g = ba
	goto a
ap:
	cY = m.Env.PyObject_GetAttr(m, c, a8)
	a = m.M
	n = cY
	goto aq
ar:
	cZ = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[330])))
	c0 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	if bc == 0 {
		goto as
	}
	c1 = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, n, bb)
	a = m.M
	i = c1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if i == 0 {
		goto au
	}
	if 1073741823 < ac {
		goto E
	}
	bd = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = be + 1
av:
	E = m.Env.PyList_New(m, int32(1))
	a = m.M
	if E != 0 {
		goto aw
	}
	ae = i
	az = c
	aA = i
	aB = 341
	goto Y
as:
	c2 = m.Env.PyObject_GetAttr(m, n, bb)
	a = m.M
	i = c2
	goto at
o:
	dn = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(dn)+uint32(_consts[326])))
	do = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bM = *(*int32)(unsafe.Add(a, uint32(do)+72))
	if bM == 0 {
		goto ax
	}
	dp = m.T0[bM].(func(*base.Module, int32, int32) int32)(m, t, bL)
	a = m.M
	w = dp
ay:
	if w != 0 {
		goto az
	}
	N = c
	O = t
	P = j
	Q = h
	R = 344
	goto A
au:
	if ac <= 1073741823 {
		goto aA
	}
	d = c
	e = I
	f = 0
	g = ba
	goto a
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < bf {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = bf + 1
aB:
	c3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(c3))) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	h = m.Env.PyObject_VectorcallMethod(m, c5, b+64, int32(-2147483645), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		goto F
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bh
	if bh != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto G
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
G:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto H
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	bm = 0
	if h == 0 {
		d = c
		e = bm
		f = 0
		g = 341
		goto a
	}
	c6 = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[332])))
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(c7)+72))
	if bo == 0 {
		goto aC
	}
	c8 = m.T0[bo].(func(*base.Module, int32, int32) int32)(m, c, bn)
	a = m.M
	k = c8
aD:
	bp = 342
	if k == 0 {
		d = c
		e = bm
		f = h
		g = bp
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = bq + 1
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	da = m.G1
	db = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[333])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	j = m.Env.PyObject_VectorcallMethod(m, db, b+64, int32(-2147483646), int32(0))
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto p
	}
	av = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		bt = av
		goto aF
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs
aF:
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if j != 0 {
		goto aG
	}
	d = c
	e = 0
	f = h
	g = bp
	goto a
aC:
	c9 = m.Env.PyObject_GetAttr(m, c, bn)
	a = m.M
	k = c9
	goto aD
aG:
	dc = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[334])))
	dd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bw = *(*int32)(unsafe.Add(a, uint32(dd)+72))
	if bw == 0 {
		goto aH
	}
	de = m.T0[bw].(func(*base.Module, int32, int32) int32)(m, h, bv)
	a = m.M
	l = de
aI:
	bx = 343
	if l == 0 {
		d = c
		e = j
		f = h
		g = bx
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < by {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = by + 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	dg = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	ad = m.Env.PyObject_VectorcallMethod(m, dh, b+64, int32(-2147483646), int32(0))
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bz {
		goto q
	}
	aw = bz + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		bB = aw
		goto aK
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bA {
		goto q
	}
	bB = bA
aK:
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if ad == 0 {
		d = c
		e = j
		f = h
		g = bx
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bD {
		goto I
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = bE
	if bE != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
I:
	bF = m.G1
	di = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[324])))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[325])))
	dj = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	J = m.Env.X_PyDict_GetItem_KnownHash(m, di, ax, dj)
	a = m.M
	if J == 0 {
		goto aL
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		t = J
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = bG + 1
	t = J
	goto o
aH:
	df = m.Env.PyObject_GetAttr(m, h, bv)
	a = m.M
	l = df
	goto aI
aL:
	bH = m.Env.PyErr_Occurred(m)
	a = m.M
	if bH == 0 {
		goto J
	}
	dk = m.G18
	dl = *(*int32)(unsafe.Add(a, uint32(dk)))
	dm = m.Env.PyErr_GivenExceptionMatches(m, bH, dl)
	a = m.M
	if dm != 0 {
		goto aM
	}
	d = c
	e = j
	f = h
	g = 344
	goto a
J:
	bI = Fn8770(m, ax)
	a = m.M
	if bI != 0 {
		t = bI
		goto o
	}
	d = c
	e = j
	f = h
	g = 344
	goto a
aM:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
aA:
	bJ = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bJ
	bK = 341
	K = 0
	if bJ == K {
		aC = c
		aD = n
		aE = K
		aF = K
		aG = bK
		goto n
	}
	d = c
	e = K
	f = K
	g = bK
	goto a
ax:
	dq = m.Env.PyObject_GetAttr(m, t, bL)
	a = m.M
	w = dq
	goto ay
az:
	bN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bN {
		goto K
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bO
	if bO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	dr = m.Env.PyObject_SetItem(m, w, D, j)
	a = m.M
	if !(0 <= dr) {
		T = h
		U = c
		V = w
		W = j
		X = 344
		goto v
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bP {
		o = c
		p = j
		q = h
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bQ
	if bQ != 0 {
		o = c
		p = j
		q = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = c
	p = j
	q = h
	goto g
al:
	bT = m.Env.PyErr_Occurred(m)
	a = m.M
	if bT == 0 {
		goto L
	}
	du = m.G18
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	dw = m.Env.PyErr_GivenExceptionMatches(m, bT, dv)
	a = m.M
	if dw != 0 {
		goto aN
	}
	d = o
	e = p
	f = q
	g = 345
	goto a
L:
	bU = Fn8770(m, ay)
	a = m.M
	if bU != 0 {
		u = bU
		goto C
	}
	d = o
	e = p
	f = q
	g = 345
	goto a
aN:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
am:
	dA = m.Env.PyObject_GetAttr(m, u, bV)
	a = m.M
	r = dA
	goto an
ao:
	bX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bX {
		goto M
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bY
	if bY != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
M:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+52))
	b1 = *(*int32)(unsafe.Add(a, uint32(bZ)+56))
	if b1 == 0 {
		goto N
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if b2 == 0 {
		goto N
	}
	dB = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, r, D)
	a = m.M
	F = dB
O:
	if F != 0 {
		goto aO
	}
	N = o
	O = r
	P = p
	Q = q
	R = 345
	goto A
N:
	if b0 == 0 {
		goto aP
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	if dC != 0 {
		dD = Fn8778(m, r, D)
		a = m.M
		F = dD
		goto O
	}
aP:
	dE = Fn8779(m, r, D)
	a = m.M
	F = dE
	goto O
aO:
	b3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < b3 {
		x = o
		y = F
		z = p
		A = q
		goto i
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = b4
	if b4 != 0 {
		x = o
		y = F
		z = p
		A = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	x = o
	y = F
	z = p
	A = q
	goto i
Z:
	ca = b9 + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = ca
	if ca != 0 {
		d = U
		e = W
		f = T
		g = X
		goto a
	}
	aC = U
	aD = V
	aE = W
	aF = T
	aG = X
	goto n
}
func Fn9487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, c, X, bY, J, K, Y, L, Z, N, bZ, b0, aa, b1, ab, b2 int32
	var ac, O, b3, D, b4, b5, b6, E, ad, ae, F, af, P, Q, ag, b7 int32
	var ah, b8, ai, r, d, aj, b9, ak, ca, R, cb, x, al, t, cc, am int32
	var an, ao, cd, ce, cf, G, ap, aq, ar, as, cg, ch, ci, cj, ck, at int32
	var g, cl, cm, S, T, au, av, aw, ax, y, u, ay, az, aA, aB, aC int32
	var aD, aE, aF, cn, co, aG, cp, aH, cq, b, cr, aI, cs, aJ, ct, cu int32
	var aK, cv, aL, cw, aM, cx, cy, k, cz, aN, cA, aO, cB, cC, aP, aQ int32
	var aR, cD, aS, cE, aT, cF, cG, l, cH, aU, cI, aV, cJ, cK, aW, aX int32
	var aY, cL, aZ, cM, a0, cN, cO, n, cP, a1, cQ, a2, cR, cS, a3, a4 int32
	var a5, cT, cU, cV, cW, a6, cX, a7, cY, cZ, o, c0, a8, c1, a9, c2 int32
	var c3, ba, bb, bc, c4, c5, c6, c7, bd, c8, be, c9, da, p, db, bf int32
	var dc, bg, dd, de, bh, bi, bj, df, dg, dh, di, bk, dj, bl, dk, dl int32
	var q, dm, bm, dn, bn, do, dp, bo, bp, bq, br, dq, U, dr, z, bs int32
	var bt, ds, dt, du, bu, h, dv, dw, V, W, bv, bw, bx, by, bz, A int32
	var v, bA, bB, s, bC, bD, bE, bF, dx, bG, dy, bH, dz, dA, bI, bJ int32
	var bK, bL, bM, bN, i, j, bO, bP, e, f, bQ, w, B, bR, bS, H int32
	var bT, bU, I, bV, bW, C int32
	var dB int64
	_, _, _ = b6, cc, cf
	bX = m.G0
	c = bX - 80
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = 0
	X = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bY
	dB = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[337])))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dB
	if l3 == 0 {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto i
	}
	if J == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 76841
	cc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	am = t + 4790
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	if l2 < 1 {
		goto L
	}
	an = 2
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = an
	if l2 < 1 {
		goto N
	}
	ao = t + 20997
O:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, t+99579, c)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G == 0 {
		goto j
	}
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto j
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	ar = m.G1
	Fn9343(m, ar+73881, 284, ar+2269)
	a = m.M
	C = 0
d:
	m.G0 = c + 80
	return C
k:
	bR = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bR {
		goto s
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bS
	if bS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	H = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if H == 0 {
		goto l
	}
	bT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bT {
		goto l
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bU
	if bU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I == 0 {
		C = w
		goto d
	}
	bV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bV {
		C = w
		goto d
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bW
	if bW != 0 {
		C = w
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = w
	goto d
a:
	bQ = m.G1
	Fn9343(m, bQ+73881, f, bQ+2269)
	a = m.M
	w = 0
	B = e
	goto k
t:
	cr = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[338])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if aJ == 0 {
		goto P
	}
	ct = m.T0[aJ].(func(*base.Module, int32, int32, int32) int32)(m, d, aI, b)
	a = m.M
	aK = ct
Q:
	if 0 <= aK {
		goto R
	}
	e = b
	f = 287
	goto a
m:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G23
	if cl == cm {
		goto S
	}
	y = g
	u = 0
	ay = c + 60
	az = -2147483648
T:
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = u
	aB = Fn9355(m, y, ay, az)
	a = m.M
	if u == aA {
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
u:
	cn = m.G5
	if aB != 0 {
		goto U
	}
	e = cn
	f = 286
	goto a
V:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto v
	}
	cg = m.G18
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.G5
	cj = m.Env.PyErr_GivenExceptionMatches(m, as, ch)
	a = m.M
	if cj != 0 {
		goto W
	}
	e = ci
	f = 286
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
X:
	b9 = m.G5
	if r != b9 {
		b = r
		goto t
	}
	ak = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[344])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[345])))
	cb = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ca, R, cb)
	a = m.M
	if x == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		g = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	g = x
	goto m
p:
	switch l2 + -1 {
	case 0:
		P = 0
		goto w
	case 1:
		goto Y
	default:
		goto I
	}
i:
	E = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if E == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
q:
	N = 0
	bZ = m.G1
	b0 = Fn9435(m, l3, l1+l2<<2, c+56, N, c+72, l2, J, bZ+76841, N)
	a = m.M
	if b0 < N {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa != 0 {
		O = aa
		goto Z
	}
	b1 = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < ab {
		goto aa
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = ab + 1
aa:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ac
	O = ac
Z:
	if l2 != 0 {
		r = O
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if b3 != 0 {
		r = O
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = D + 76841
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = D + 5543
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = D + 100125
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, D+99579, c+32)
	a = m.M
	goto i
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = L
	goto q
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = K
	goto r
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Q
	if P != 0 {
		r = P
		goto e
	}
	b7 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < ah {
		goto ae
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = ah + 1
ae:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ai
	r = ai
	goto e
Y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = F
	P = F
	goto w
J:
	am = t + 5543
	goto K
L:
	an = 1
	goto M
N:
	ao = t + 100125
	goto O
v:
	ck = m.G5
	at = Fn9362(m, R)
	a = m.M
	if at != 0 {
		g = at
		goto m
	}
	e = ck
	f = 286
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
S:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ag:
	av = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = av + 1
ah:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	y = S
	u = T
	ay = c + 56
	az = 1
	goto T
U:
	co = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < aG {
		goto y
	}
	cp = m.G5
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = aH
	if aH != 0 {
		goto y
	}
	cq = m.G5
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
y:
	b = aB
	goto t
P:
	cu = m.Env.PyObject_SetAttr(m, d, aI, b)
	a = m.M
	aK = cu
	goto Q
R:
	cv = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[339])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aM == 0 {
		goto ai
	}
	cx = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, b, aL)
	a = m.M
	k = cx
aj:
	if k != 0 {
		goto ak
	}
	e = b
	f = 289
	goto a
ai:
	cy = m.Env.PyObject_GetAttr(m, b, aL)
	a = m.M
	k = cy
	goto aj
ak:
	cz = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[339])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if aO == 0 {
		goto al
	}
	cB = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, d, aN, k)
	a = m.M
	aP = cB
am:
	if 0 <= aP {
		goto an
	}
	i = k
	j = 289
b:
	bO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bO {
		e = b
		f = j
		goto a
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bP
	if bP != 0 {
		e = b
		f = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	e = b
	f = j
	goto a
al:
	cC = m.Env.PyObject_SetAttr(m, d, aN, k)
	a = m.M
	aP = cC
	goto am
an:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	cD = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[340])))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cE)+72))
	if aT == 0 {
		goto ao
	}
	cF = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, b, aS)
	a = m.M
	l = cF
ap:
	if l != 0 {
		goto aq
	}
	e = b
	f = 290
	goto a
ao:
	cG = m.Env.PyObject_GetAttr(m, b, aS)
	a = m.M
	l = cG
	goto ap
aq:
	cH = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[340])))
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cI)+76))
	if aV == 0 {
		goto ar
	}
	cJ = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, d, aU, l)
	a = m.M
	aW = cJ
as:
	if 0 <= aW {
		goto at
	}
	i = l
	j = 290
	goto b
ar:
	cK = m.Env.PyObject_SetAttr(m, d, aU, l)
	a = m.M
	aW = cK
	goto as
at:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cL = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[341])))
	cM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if a0 == 0 {
		goto au
	}
	cN = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, b, aZ)
	a = m.M
	n = cN
av:
	if n != 0 {
		goto aw
	}
	e = b
	f = 291
	goto a
au:
	cO = m.Env.PyObject_GetAttr(m, b, aZ)
	a = m.M
	n = cO
	goto av
aw:
	cP = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[341])))
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cQ)+76))
	if a2 == 0 {
		goto ax
	}
	cR = m.T0[a2].(func(*base.Module, int32, int32, int32) int32)(m, d, a1, n)
	a = m.M
	a3 = cR
ay:
	if 0 <= a3 {
		goto az
	}
	i = n
	j = 291
	goto b
ax:
	cS = m.Env.PyObject_SetAttr(m, d, a1, n)
	a = m.M
	a3 = cS
	goto ay
az:
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	cT = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+uint32(_consts[342])))
	cV = m.Env.PyObject_HasAttrWithError(m, b, cU)
	a = m.M
	switch cV + 1 {
	case 0:
		e = b
		f = 295
		goto a
	case 1:
		goto f
	default:
	}
	cW = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[342])))
	cX = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if a7 == 0 {
		goto aA
	}
	cY = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, b, a6)
	a = m.M
	o = cY
aB:
	if o != 0 {
		goto aC
	}
	e = b
	f = 296
	goto a
f:
	c4 = m.G1
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[343])))
	c6 = m.Env.PyObject_HasAttrWithError(m, b, c5)
	a = m.M
	switch c6 + 1 {
	case 0:
		e = b
		f = 297
		goto a
	case 1:
		goto g
	default:
	}
	c7 = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[343])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	be = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if be == 0 {
		goto aD
	}
	c9 = m.T0[be].(func(*base.Module, int32, int32) int32)(m, b, bd)
	a = m.M
	p = c9
aE:
	if p != 0 {
		goto aF
	}
	e = b
	f = 298
	goto a
aA:
	cZ = m.Env.PyObject_GetAttr(m, b, a6)
	a = m.M
	o = cZ
	goto aB
aC:
	c0 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c0)+uint32(_consts[342])))
	c1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c1)+76))
	if a9 == 0 {
		goto aG
	}
	c2 = m.T0[a9].(func(*base.Module, int32, int32, int32) int32)(m, d, a8, o)
	a = m.M
	ba = c2
aH:
	if 0 <= ba {
		goto aI
	}
	i = o
	j = 296
	goto b
aG:
	c3 = m.Env.PyObject_SetAttr(m, d, a8, o)
	a = m.M
	ba = c3
	goto aH
aI:
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto f
g:
	df = m.G1
	dg = *(*int32)(unsafe.Add(a, uint32(df)+uint32(_consts[346])))
	dh = m.Env.PyObject_HasAttrWithError(m, b, dg)
	a = m.M
	switch dh + 1 {
	case 0:
		e = b
		f = 299
		goto a
	case 1:
		goto h
	default:
	}
	di = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[346])))
	dj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(dj)+72))
	if bl == 0 {
		goto aJ
	}
	dk = m.T0[bl].(func(*base.Module, int32, int32) int32)(m, b, bk)
	a = m.M
	q = dk
aK:
	if q != 0 {
		goto aL
	}
	e = b
	f = 300
	goto a
aD:
	da = m.Env.PyObject_GetAttr(m, b, bd)
	a = m.M
	p = da
	goto aE
aF:
	db = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[343])))
	dc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(dc)+76))
	if bg == 0 {
		goto aM
	}
	dd = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, d, bf, p)
	a = m.M
	bh = dd
aN:
	if 0 <= bh {
		goto aO
	}
	i = p
	j = 298
	goto b
aM:
	de = m.Env.PyObject_SetAttr(m, d, bf, p)
	a = m.M
	bh = de
	goto aN
aO:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto g
h:
	br = m.G1
	dq = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[344])))
	U = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[347])))
	dr = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, dq, U, dr)
	a = m.M
	if z == 0 {
		goto aP
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		h = z
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = bs + 1
	h = z
C:
	dv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dw = m.G23
	if dv == dw {
		goto aQ
	}
	bz = c + 60
	A = h
	v = 0
	bA = -2147483648
aR:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bB
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = v
	s = Fn9355(m, A, bz, bA)
	a = m.M
	if v == bB {
		goto o
	}
	bC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bC {
		goto o
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bD
	if bD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		goto D
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	if s != 0 {
		goto aS
	}
	e = b
	f = 301
	goto a
aJ:
	dl = m.Env.PyObject_GetAttr(m, b, bk)
	a = m.M
	q = dl
	goto aK
aL:
	dm = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(dm)+uint32(_consts[346])))
	dn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(dn)+76))
	if bn == 0 {
		goto aT
	}
	do = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, d, bm, q)
	a = m.M
	bo = do
aU:
	if 0 <= bo {
		goto aV
	}
	i = q
	j = 300
	goto b
aT:
	dp = m.Env.PyObject_SetAttr(m, d, bm, q)
	a = m.M
	bo = dp
	goto aU
aV:
	bp = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto h
aP:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto E
	}
	ds = m.G18
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = m.Env.PyErr_GivenExceptionMatches(m, bt, dt)
	a = m.M
	if du != 0 {
		goto aW
	}
	e = b
	f = 301
	goto a
E:
	bu = Fn9362(m, U)
	a = m.M
	if bu != 0 {
		h = bu
		goto C
	}
	e = b
	f = 301
	goto a
aW:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
aQ:
	V = *(*int32)(unsafe.Add(a, uint32(h)+8))
	W = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bv {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bv + 1
aX:
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = bw + 1
aY:
	bx = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bz = c + 56
	A = V
	v = W
	bA = 1
	goto aR
aS:
	dx = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(dx)+uint32(_consts[348])))
	dy = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(dy)+76))
	if bH == 0 {
		goto aZ
	}
	dz = m.T0[bH].(func(*base.Module, int32, int32, int32) int32)(m, d, bG, s)
	a = m.M
	bI = dz
a0:
	if 0 <= bI {
		goto a1
	}
	i = s
	j = 301
	goto b
aZ:
	dA = m.Env.PyObject_SetAttr(m, d, bG, s)
	a = m.M
	bI = dA
	goto a0
a1:
	bJ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bJ {
		goto G
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bK
	if bK != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
G:
	bL = m.G5
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < bM {
		w = bL
		B = b
		goto k
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = bM + 1
	w = bN
	B = b
	goto k
}
func Fn10499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[349])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cl
	dr = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[350])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 92301
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 20997
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, L+99579, b)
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
	Fn10278(m, cj+92296, 764, cj+2424)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 92301
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 2893
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 20997
	do = m.G15
	dp = *(*int32)(unsafe.Add(a, uint32(do)))
	dq = m.Env.PyErr_Format(m, dp, X+99579, b+32)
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[351])))
	aP = 0
	g = Fn10264(m, cL, aP, aP)
	a = m.M
	if g != 0 {
		goto X
	}
	b6 = 768
	b7 = u
Y:
	b8 = m.G1
	Fn10278(m, b8+92296, b6, b8+2424)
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
	cs = Fn10378(m, l3, ay, b+64, b+56, l2, K, cr+92301)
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
	cn = Fn10378(m, l3, ay, b+64, b+56, l2, K, cm+92301)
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
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cA
	aK = b + 68
	cB = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[353])))
	cC = m.G13
	ai = *(*int32)(unsafe.Add(a, uint32(cC)+4))
	if cB != ai {
		goto ai
	}
	aL = 24
aj:
	cF = m.G13
	aM = *(*int32)(unsafe.Add(a, uint32(cF+aL)))
	if aM == 0 {
		goto r
	}
	cG = m.G13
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
	cI = m.G13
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
	aR = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[354])))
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
	Fn10278(m, bY+92296, f, bY+2424)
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
	v = Fn10385(m, n, u)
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
	o = *(*int32)(unsafe.Add(a, uint32(cR)+uint32(_consts[355])))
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
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[356])))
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
	cU = m.G12
	a4 = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < a4 {
		goto av
	}
	cV = m.G12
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
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[357])))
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
	cY = m.G12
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
	c0 = *(*int32)(unsafe.Add(a, uint32(cZ)+uint32(_consts[358])))
	a8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	h = m.Env.PyObject_VectorcallMethod(m, c0, b+64, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		goto C
	}
	c1 = m.G12
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = ba
	if ba != 0 {
		goto C
	}
	c2 = m.G12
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
	c3 = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[359])))
	ak = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[360])))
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
	p = Fn10395(m, h, l, 1)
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
	c8 = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[359])))
	al = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[361])))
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
	r = Fn10392(m, p, q, 1)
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
	c5 = m.G18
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
	bg = Fn10284(m, ak)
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
	by = *(*int32)(unsafe.Add(a, uint32(di)+uint32(_consts[362])))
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
	da = m.G18
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	dc = m.Env.PyErr_GivenExceptionMatches(m, bm, db)
	a = m.M
	if dc == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aG:
	bn = Fn10284(m, al)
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
	dd = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[359])))
	am = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[363])))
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
	df = m.G18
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
	bv = Fn10284(m, am)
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
	dn = m.G23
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
	bI = Fn10268(m, C, bG, bH)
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
func Fn10840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 49287
	c0 = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto X
	}
	aZ = p + 4790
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
	a1 = p + 20997
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a1
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, p+99579, b)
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
	Fn10624(m, a8+49137, 410, a8+2289)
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
	av = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[364])))
	bc = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bc {
		r = av
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bc + 1
	c6 = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+uint32(_consts[364])))
	r = c7
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	c8 = m.G15
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	F = Fn10622(m, c9, b+60, -2147483647, E)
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
	Fn10658(m, F, s, s, s)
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
	Fn10624(m, cC+49137, aP, cC+2289)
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
	cV = Fn10751(m, l3, l1+l2<<2, b+56, f, b+48, aT, aq, cU+49287, 1)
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
	aZ = p + 5543
	goto Y
Z:
	a0 = 1
	goto aa
ab:
	a1 = p + 100125
	goto ac
ae:
	da = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(da)+uint32(_consts[365])))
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
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[366])))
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
	bF = *(*int32)(unsafe.Add(a, uint32(dq)+uint32(_consts[366])))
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
	dj = m.G23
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
	ay = Fn10622(m, H, br, bs, bt)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bD + 15672
	dl = m.G4
	dm = *(*int32)(unsafe.Add(a, uint32(dl)))
	dn = m.Env.PyErr_Format(m, dm, bD+99830, b+32)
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
	dv = Fn10790(m, k, bQ, b+68, b+72, b+76, bP)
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
	dw = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[367])))
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[368])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[369])))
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
	ds = m.G32
	if bL == ds {
		goto P
	}
	dt = m.G31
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
	dy = m.G18
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	dA = m.Env.PyErr_GivenExceptionMatches(m, bX, dz)
	a = m.M
	if dA == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aL:
	bY = Fn10627(m, aG)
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
	dG = m.G23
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
	dH = Fn10622(m, L, b8, b6, b9)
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
