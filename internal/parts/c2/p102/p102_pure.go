//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p101"
	"unsafe"
)

func Fn399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b0, b, ai, b1, N, b2, s, aj, ak, b3, b4, b5, al, c, am, b6 int32
	var O, b7, t, an, ao, b8, b9, ca, ap, l, cb, cc, P, Q, aq, ar int32
	var as, at, u, n, au, av, cd, ce, G, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, cf, R, cg, v, aF, aG, ch, ci, cj, aH, S, aI, aJ, e int32
	var ck, aK, cl, aL, cm, cn, aM, co, cp, cq, cr, aN, aO, d, aP, aQ int32
	var aR, cs, T, ct, w, aS, aT, cu, cv, cw, aU, f, cx, cy, U, V int32
	var aV, aW, aX, aY, x, o, aZ, a0, y, a1, a2, a3, a4, a5, W, cz int32
	var a6, H, X, cA, cB, cC, a7, a8, cD, cE, z, a9, ba, bb, bc, bd int32
	var cF, Y, cG, A, be, bf, cH, cI, cJ, bg, g, cK, cL, Z, aa, bh int32
	var bi, bj, bk, B, p, bl, bm, cM, cN, k, bn, bo, bp, bq, br, bs int32
	var bt, cO, ab, cP, C, bu, bv, cQ, cR, cS, bw, h, cT, cU, ac, ad int32
	var bx, by, bz, bA, D, q, bB, bC, E, bD, bE, bF, bG, bH, ae, cV int32
	var bI, I, af, cW, cX, cY, bJ, bK, cZ, c0, F, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, i, j, bT, J, K, bU, bV, ag, bW, bX, r, bY, ah int32
	var bZ, L int32
	b0 = m.G0
	b = b0 - 16
	m.G0 = b
	ai = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[0])))
	N = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[1])))
	b2 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b1, N, b2)
	a = m.M
	if s == 0 {
		goto N
	}
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		c = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
	c = s
k:
	am = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[0])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[2])))
	b7 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, O, b7)
	a = m.M
	if t == 0 {
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		l = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	l = t
l:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G12
	if cb == cc {
		goto P
	}
	u = c
	n = 0
	au = b + 4
	av = -2147483646
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	G = Fn253(m, u, au, av)
	a = m.M
	if n == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
c:
	ay = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ay {
		goto m
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if G == 0 {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	aE = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[0])))
	R = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[4])))
	cg = *(*int32)(unsafe.Add(a, uint32(R)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cf, R, cg)
	a = m.M
	if v == 0 {
		goto R
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aF {
		e = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aF + 1
	e = v
p:
	ck = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[5])))
	cl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cl)+64))
	if aL == 0 {
		goto S
	}
	cm = m.G1
	cn = m.Env.Py_EnterRecursiveCall(m, cm+12782)
	a = m.M
	if cn != 0 {
		goto e
	}
	aM = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, e, aK, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aM != 0 {
		d = aM
		goto q
	}
	co = m.Env.PyErr_Occurred(m)
	a = m.M
	if co != 0 {
		goto e
	}
	cp = m.G1
	cq = m.G20
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	m.Env.PyErr_SetString(m, cr, cp+51519)
	a = m.M
e:
	ag = 337
	bW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bW {
		r = ag
		goto b
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bX
	if bX != 0 {
		r = ag
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = ag
b:
	bY = m.G1
	Fn249(m, bY+7206, r, bY+3523)
	a = m.M
T:
	L = 0
f:
	m.G0 = b + 16
	return L
g:
	bZ = m.G1
	Fn249(m, bZ+7206, ah, bZ+3523)
	a = m.M
	goto T
d:
	ah = 335
	goto g
N:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto U
	}
	b3 = m.G22
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ak, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	al = Fn269(m, N)
	a = m.M
	if al == 0 {
		goto d
	}
	c = al
	goto k
r:
	S = 335
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		r = S
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		r = S
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = S
	goto b
O:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto V
	}
	b8 = m.G22
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, ao, b9)
	a = m.M
	if ca == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	ap = Fn269(m, O)
	a = m.M
	if ap == 0 {
		goto r
	}
	l = ap
	goto l
P:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
W:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
X:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	u = P
	n = Q
	au = b
	av = 3
	goto Q
R:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto t
	}
	ch = m.G22
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, aG, ci)
	a = m.M
	if cj != 0 {
		goto Y
	}
	ah = 337
	goto g
t:
	aH = Fn269(m, R)
	a = m.M
	if aH != 0 {
		e = aH
		goto p
	}
	ah = 337
	goto g
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
q:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	aR = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[0])))
	T = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[6])))
	ct = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, cs, T, ct)
	a = m.M
	if w == 0 {
		goto Z
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		f = w
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aS + 1
	f = w
v:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cy = m.G12
	if cx == cy {
		goto aa
	}
	x = f
	o = 0
	aZ = b + 4
	a0 = -2147483647
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = Fn253(m, x, aZ, a0)
	a = m.M
	if o == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	a5 = 338
	if y == 0 {
		i = a5
		j = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	W = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cz
	a6 = b | 4
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cA = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	if X != cA {
		goto ac
	}
	a7 = 24
ad:
	a8 = *(*int32)(unsafe.Add(a, uint32(H+a7)))
	if a8 == 0 {
		goto x
	}
	cD = m.T0[a8].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a6, -2147483645, 0)
	a = m.M
	z = cD
ae:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if z == 0 {
		i = a5
		j = d
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto z
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bd = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[0])))
	Y = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	cG = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cF, Y, cG)
	a = m.M
	if A == 0 {
		goto af
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		g = A
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = be + 1
	g = A
A:
	cK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cL = m.G12
	if cK == cL {
		goto ag
	}
	B = g
	p = 0
	bl = b + 4
	bm = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[11])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cN
	k = Fn253(m, B, bl, bm)
	a = m.M
	if p == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	if k != 0 {
		goto ai
	}
	i = 340
	j = d
a:
	bT = m.G1
	Fn249(m, bT+7206, i, bT+3523)
	a = m.M
	J = 0
	K = j
aj:
	bU = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bU {
		L = J
		goto f
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bV
	if bV != 0 {
		L = J
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	L = J
	goto f
S:
	aN = 0
	aO = m.Env.PyObject_Call(m, e, aK, aN)
	a = m.M
	if aO == aN {
		goto e
	}
	d = aO
	goto q
Z:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto ak
	}
	cu = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, aT, cv)
	a = m.M
	if cw == 0 {
		goto al
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aU = Fn269(m, T)
	a = m.M
	if aU != 0 {
		f = aU
		goto v
	}
al:
	i = 338
	j = d
	goto a
aa:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aV {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aV + 1
am:
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aW + 1
an:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	x = U
	o = V
	aZ = b
	a0 = 2
	goto ab
x:
	cE = m.Env.PyObject_VectorcallDict(m, H, a6, int32(-2147483645), int32(0))
	a = m.M
	z = cE
	goto ae
ac:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if cB&8 == 0 {
		goto x
	}
	cC = *(*int32)(unsafe.Add(a, uint32(X)+28))
	a7 = cC
	goto ad
af:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto D
	}
	cH = m.G22
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_GivenExceptionMatches(m, bf, cI)
	a = m.M
	if cJ != 0 {
		goto ao
	}
	i = 340
	j = d
	goto a
D:
	bg = Fn269(m, Y)
	a = m.M
	if bg != 0 {
		g = bg
		goto A
	}
	i = 340
	j = d
	goto a
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ag:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bh {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bh + 1
ap:
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
aq:
	bj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	B = Z
	p = aa
	bl = b
	bm = 2
	goto ah
ai:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < br {
		goto F
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	if bs != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	bt = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[0])))
	ab = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[12])))
	cP = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cO, ab, cP)
	a = m.M
	if C == 0 {
		goto ar
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		h = C
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bu + 1
	h = C
G:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cU = m.G12
	if cT == cU {
		goto as
	}
	D = h
	q = 0
	bB = b + 4
	bC = -2147483647
at:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	E = Fn253(m, D, bB, bC)
	a = m.M
	if q == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bF = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bF {
		goto H
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bG
	if bG != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
H:
	bH = 341
	if E != 0 {
		goto au
	}
	i = bH
	j = k
	goto a
I:
	i = 341
	j = k
	goto a
ar:
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv == 0 {
		goto av
	}
	cQ = m.G22
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_GivenExceptionMatches(m, bv, cR)
	a = m.M
	if cS == 0 {
		goto I
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	bw = Fn269(m, ab)
	a = m.M
	if bw == 0 {
		goto I
	}
	h = bw
	goto G
as:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bx {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bx + 1
aw:
	by = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < by {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = by + 1
ax:
	bz = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bz {
		goto J
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bA
	if bA != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	D = ac
	q = ad
	bB = b
	bC = 2
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	ae = m.G1
	cV = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cV
	bI = b | 4
	I = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[8])))
	af = *(*int32)(unsafe.Add(a, uint32(I)+4))
	cW = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[9])))
	if af != cW {
		goto ay
	}
	bJ = 24
az:
	bK = *(*int32)(unsafe.Add(a, uint32(I+bJ)))
	if bK == 0 {
		goto K
	}
	cZ = m.T0[bK].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, bI, -2147483645, 0)
	a = m.M
	F = cZ
aA:
	bL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bL {
		goto L
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bM
	if bM != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
L:
	if F != 0 {
		goto aB
	}
	i = bH
	j = k
	goto a
K:
	c0 = m.Env.PyObject_VectorcallDict(m, I, bI, int32(-2147483645), int32(0))
	a = m.M
	F = c0
	goto aA
ay:
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if cX&8 == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(af)+28))
	bJ = cY
	goto az
aB:
	bN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bN {
		goto M
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bO
	if bO != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
M:
	bP = m.G5
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < bQ {
		bS = bP
		goto aC
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ + 1
	bS = bR
aC:
	J = bS
	K = k
	goto aj
}
func Fn426(m *base.Module) int32 {
	a := m.M
	var am, b, F, c, A, an, ao, ap, aq, ar, G, v, as, at, au, av int32
	var aw, ax, H, q, ay, az, aA, aB, aC, aD, aE, I, h, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, J, i, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, aY, K, d, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, L, l, be, bf, bg, bh, bi, bj, bk, bl, N, e int32
	var bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, O, j, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, P, n, bI, bJ, bK, bL, bM, bN int32
	var bO, bP, Q, o, bQ, bR, bS, bT, bU, bV, bW, bX, R, f, bY, bZ int32
	var b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, S, r, cb, cc, cd int32
	var ce, cf, cg, ch, T, g, ci, cj, U, ck, cl, cm, cn, co, cp, cq int32
	var cr, cs, V, w, ct, cu, cv, cw, cx, cy, W, x, cz, cA, cB, cC int32
	var cD, cE, X, y, cF, cG, cH, cI, cJ, cK, Y, z, cL, cM, cN, cO int32
	var cP, cQ, Z, s, cR, cS, cT, cU, cV, cW, cX, aa, p, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, ab, t, c6, c7, c8, c9, da, db, dc, ac, ad int32
	var C, dd, de, df, dg, ae, u, dh, di, dj, dk, dl, dm, dn, af, k int32
	var do, dp, dq, dr, ds, dt, du, dv, ag, ah, ai, D, aj, E, ak, al int32
	var B int32
	var dw int64
	am = m.G0
	b = am - 144
	m.G0 = b
	F = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		B = F
		goto b
	}
	A = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	aq = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	ar = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	G = Fn448(m, b+92, b+96, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[18]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = at
	au = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	aw = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	ax = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	H = Fn448(m, b+88, b+96, av, aw, ax, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24]))) = H
	if H == 0 {
		goto a
	}
	q = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	aD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	aE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	I = Fn448(m, b+84, b+96, aC, aD, aE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[31]))) = I
	if I == 0 {
		goto a
	}
	h = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	J = Fn448(m, b+80, b+96, aM, aN, aO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	aX = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[44])))
	K = Fn448(m, b+76, b+96, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45]))) = K
	if K == 0 {
		goto a
	}
	d = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	L = Fn448(m, b+72, b+96, bb, bc, bd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = L
	if L == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	bk = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	N = Fn448(m, b+68, b+96, bj, bk, bl, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62]))) = N
	if N == 0 {
		goto a
	}
	e = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	O = Fn448(m, b+64, b+96, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = O
	if O == 0 {
		goto a
	}
	j = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	bG = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	bH = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	P = Fn448(m, b+60, b+96, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[76]))) = P
	if P == 0 {
		goto a
	}
	n = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	bO = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	bP = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79])))
	Q = Fn448(m, b+56, b+96, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[80]))) = Q
	if Q == 0 {
		goto a
	}
	o = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	bW = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	bX = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[85])))
	R = Fn448(m, b+52, b+96, bV, bW, bX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[86]))) = R
	if R == 0 {
		goto a
	}
	f = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	b9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[92])))
	ca = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93])))
	S = Fn448(m, b+48, b+96, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94]))) = S
	if S == 0 {
		goto a
	}
	r = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	cg = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[96])))
	ch = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[97])))
	T = Fn448(m, b+44, b+96, cf, cg, ch, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[98]))) = T
	if T == 0 {
		goto a
	}
	g = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cj
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	ck = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	cr = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cs
	V = Fn448(m, b+40, b+96, cp, cq, cr, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[108]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[15])))
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[55])))
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110])))
	W = Fn448(m, b+36, b+96, cw, cx, cy, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[111]))) = W
	if W == 0 {
		goto a
	}
	x = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[60])))
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[113])))
	X = Fn448(m, b+32, b+96, cC, cD, cE, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[114]))) = X
	if X == 0 {
		goto a
	}
	y = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[116])))
	Y = Fn448(m, b+28, b+96, cI, cJ, cK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117]))) = Y
	if Y == 0 {
		goto a
	}
	z = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[78])))
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[119])))
	Z = Fn448(m, b+24, b+96, cO, cP, cQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[120]))) = Z
	if Z == 0 {
		goto a
	}
	s = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cR
	cS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cS
	cT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	cW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[43])))
	cX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[122])))
	aa = Fn448(m, b+20, b+96, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[123]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	cY = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cZ
	c0 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	c4 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[128])))
	c5 = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[129])))
	ab = Fn448(m, b+16, b+96, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[130]))) = ab
	if ab == 0 {
		goto a
	}
	t = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c9
	da = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[15])))
	db = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[133])))
	dc = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[134])))
	ac = Fn448(m, b+12, b+96, da, db, dc, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))) = ac
	if ac == 0 {
		goto a
	}
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	C = m.G1
	dd = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[15])))
	df = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	dg = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	ae = Fn448(m, b+8, b+96, de, df, dg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139]))) = ae
	if ae == ad {
		goto a
	}
	u = m.G1
	dh = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = di
	dj = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dj
	dk = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	dm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144])))
	dn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[145])))
	af = Fn448(m, b+4, b+96, dl, dm, dn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[146]))) = af
	if af == 0 {
		goto a
	}
	k = m.G1
	do = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = do
	dp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = dq
	dw = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = dw
	dr = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[15])))
	du = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[151])))
	dv = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[152])))
	ag = Fn448(m, b, b+96, dt, du, dv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[153]))) = ag
	if ag == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		B = 0
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	D = 0
	if ai == D {
		al = D
		goto c
	}
	B = D
b:
	m.G0 = b + 144
	return B
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	B = al
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		B = F
		goto b
	}
	E = -1
	ak = aj + E
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		B = E
		goto b
	}
	al = E
	goto c
}
func Fn1457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, ao, bU, J, ap, W, aq, X, ar, bV, as, bW, Y, at, Z int32
	var au, K, bX, bY, bZ, b0, av, b1, aw, aa, ab, ax, b2, ay, az, ac int32
	var p, q, b3, b4, b5, b6, aA, aB, L, y, ad, aC, b7, aD, aE, z int32
	var b8, b9, aF, aG, aH, aI, aJ, i, aK, e, ae, af, aL, ag, aM, aN int32
	var ca, cb, cc, A, cd, ce, cf, cg, k, B, aO, ch, ah, ci, C, aP int32
	var aQ, cj, ck, cl, aR, d, cm, aS, cn, aT, co, cp, f, N, aU, cq int32
	var cr, ai, aj, aV, aW, aX, aY, aZ, D, r, a0, c, a1, a2, a3, a4 int32
	var cs, ct, cu, cv, a5, a6, a7, a8, cw, cx, cy, cz, a9, ba, bb, cA int32
	var ak, cB, E, bc, bd, cC, cD, cE, be, g, cF, bf, cG, bg, cH, cI int32
	var h, O, P, F, al, bh, bi, bj, bk, bl, bm, cJ, cK, am, an, bn int32
	var bo, bp, bq, s, G, br, bs, cL, cM, Q, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, t, u, bC, bD, v, w, x, bE, bF, l, n, bG, bH int32
	var o, j, bI, bJ, R, bK, bL, S, bM, bN, H, T, cN, cO, cP, U int32
	var bO, bP, V, bQ, bR, bS, I int32
	var cQ int64
	_, _, _ = bZ, b8, cP
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[155])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 44163
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+124861, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bS = m.G1
	Fn1387(m, bS+44134, 477, bS+4222)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 44163
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124861, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[156])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[157])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[157]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+962068+aE<<2)+1092))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	b8 = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aK + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 478
	af = i
t:
	aL = m.G1
	Fn1387(m, aL+44134, ae, aL+4222)
	a = m.M
	o = af
	j = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		I = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	ax = aw
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b2 == 0 {
		H = aa
		goto b
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto U
	}
	ac = ay
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b3 == 0 {
		H = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b4 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b0 = m.G1
	av = 0
	b1 = Fn1433(m, l3, ap, b+56, b+72, l2, J, b0+44163, av)
	a = m.M
	if b1 < av {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bV = m.G1
	as = 0
	bW = Fn1433(m, l3, ap, b+56, b+72, l2, J, bV+44163, as)
	a = m.M
	if bW < as {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b5 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b6 == 0 {
		goto P
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto V
	}
	goto g
S:
	ag = 0
	aM = 478
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[158])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[159])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if ag <= cc {
		goto ab
	}
	O = ag
	P = 0
	F = e
	al = aM
w:
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bj = m.G1
	Fn1387(m, bj+44134, al, bj+4222)
	a = m.M
	bk = 0
	if P != 0 {
		v = O
		w = P
		x = bk
		goto i
	}
	l = O
	n = bk
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		o = i
		j = n
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		i = aF
		goto Q
	}
	aG = 477
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		ae = aG
		af = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	ae = aG
	af = aJ
	goto t
i:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		l = v
		n = x
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bD
	w = k
	x = 0
	goto i
a:
	bC = m.G1
	Fn1387(m, bC+44134, u, bC+4222)
	a = m.M
	bD = t
	goto y
m:
	t = 0
	u = 482
	goto a
c:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		v = c
		w = k
		x = bz
		goto i
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	v = c
	w = k
	x = bB
	goto i
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G12
	if cJ == cK {
		goto ad
	}
	s = 0
	G = h
	br = b + 60
	bs = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn1380(m, G, br, bs)
	a = m.M
	if s == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 485
	goto a
ab:
	A = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[161])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[162])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[163])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[164])))
	k = Fn1385(m, A+789124, cd, i, ce, cf, cg)
	a = m.M
	if k == 0 {
		O = ag
		P = 0
		F = e
		al = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[163])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[165])))
	ci = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ah, ci)
	a = m.M
	if C == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	d = C
B:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[166])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto ah
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	f = co
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aU = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G12
	if cq == cr {
		goto ak
	}
	aZ = b + 60
	D = f
	r = 0
	a0 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn1380(m, D, aZ, a0)
	a = m.M
	if r == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cs = m.G18
	if y == cs {
		goto E
	}
	ct = m.G17
	if y == ct {
		goto E
	}
	cu = m.G5
	if y != cu {
		goto am
	}
E:
	cv = m.G18
	a8 = base.B2i32(y == cv)
an:
	if a8 == 0 {
		goto c
	}
	cw = m.G18
	if c == cw {
		goto F
	}
	cx = m.G17
	if c == cx {
		goto F
	}
	cy = m.G5
	if c != cy {
		goto ao
	}
F:
	cz = m.G18
	ba = base.B2i32(c == cz)
ap:
	if ba != 0 {
		goto c
	}
	bb = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[163])))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[167])))
	cB = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cA, ak, cB)
	a = m.M
	if E == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	g = E
G:
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[168])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bg == 0 {
		goto ar
	}
	cH = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	h = cH
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	al = 485
	goto w
ag:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto at
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aR = Fn1389(m, ah)
	a = m.M
	if aR == 0 {
		goto m
	}
	d = aR
	goto B
ah:
	cp = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	f = cp
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a7 = m.G1
	Fn1387(m, a7+44134, 482, a7+4222)
	a = m.M
	bD = 0
	goto y
ak:
	ai = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aZ = b + 56
	D = ai
	r = aj
	a0 = 2
	goto al
am:
	a5 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a5 {
		a8 = a5
		goto an
	}
	t = c
	u = 484
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto ap
	}
	t = c
	u = 484
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bd, cD)
	a = m.M
	if cE != 0 {
		goto aw
	}
	t = c
	u = 485
	goto a
J:
	be = Fn1389(m, ak)
	a = m.M
	if be != 0 {
		g = be
		goto G
	}
	t = c
	u = 485
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cI = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	h = cI
	goto as
ad:
	am = *(*int32)(unsafe.Add(a, uint32(h)+8))
	an = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = bn + 1
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = an
	G = am
	br = b + 56
	bs = 2
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bW, b, an, bX, J, ao, W, ap, X, aq, bY, ar, bZ, Y, as, Z int32
	var at, K, b0, b1, b2, b3, au, b4, av, aa, ab, aw, b5, ax, ay, ac int32
	var p, q, b6, b7, b8, b9, az, aA, L, y, ad, aB, ca, aC, aD, z int32
	var cb, cc, aE, aF, aG, aH, aI, i, aJ, e, ae, af, aK, aL, aM, aN int32
	var cd, ce, cf, aO, A, cg, ch, ci, cj, k, B, aP, ck, ag, cl, C int32
	var aQ, aR, cm, cn, co, aS, d, cp, aT, cq, aU, cr, cs, f, N, aV int32
	var ct, cu, ah, ai, aW, aX, aY, aZ, a0, D, r, a1, a2, c, a3, a4 int32
	var a5, a6, cv, cw, cx, cy, a7, a8, a9, ba, cz, cA, cB, cC, bb, bc int32
	var bd, cD, aj, cE, E, be, bf, cF, cG, cH, bg, g, cI, bh, cJ, bi int32
	var cK, cL, h, O, P, F, ak, bj, bk, bl, bm, bn, bo, cM, cN, al int32
	var am, bp, bq, br, bs, s, G, bt, bu, cO, cP, bv, Q, bw, bx, by int32
	var bz, bA, bB, bC, bD, bE, t, u, bF, bG, v, w, x, bH, bI, l int32
	var n, bJ, bK, o, j, bL, bM, R, bN, bO, S, bP, bQ, H, T, cQ int32
	var cR, cS, U, bR, bS, V, bT, bU, bV, I int32
	var cT int64
	_, _, _ = b2, cb, cS
	bW = m.G0
	b = bW - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	an = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bX
	cT = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[170])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cT
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43942
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, K+124861, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bT {
		goto j
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bU
	if bU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bV = m.G1
	Fn1491(m, bV+43910, 1002, bV+4270)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bR {
		goto e
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bS
	if bS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 43942
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, T+124861, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aA = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[171])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[172])))
	if aB < 1 {
		goto s
	}
	ca = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ca != 12 {
		goto s
	}
	aC = m.G1
	aD = aB + -1
	*(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[172]))) = aD
	z = *(*int32)(unsafe.Add(a, uint32(aC+963492+aD<<2)+1312))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	cb = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ad
	aJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aJ {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aJ + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ae = 1003
	af = i
t:
	aK = m.G1
	Fn1491(m, aK+43910, ae, aK+4270)
	a = m.M
	o = af
	j = 0
h:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto u
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bN {
		goto k
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bO
	if bO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bP {
		I = j
		goto f
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bQ
	if bQ != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	av = (2 - l2) & 3
	if av == 0 {
		ac = l2
		goto T
	}
	aa = l2
	ab = b + 72 + l2<<2
	aw = av
U:
	b5 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b5 == 0 {
		H = aa
		goto b
	}
	ax = aa + 1
	ay = aw + -1
	if ay != 0 {
		aa = ax
		ab = ab + 4
		aw = ay
		goto U
	}
	ac = ax
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ac
	q = b + 72 + ac<<2
V:
	b6 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b6 == 0 {
		H = p
		goto b
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b7 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	b3 = m.G1
	au = 0
	b4 = Fn1540(m, l3, ao, b+56, b+72, l2, J, b3+43942, au)
	a = m.M
	if b4 < au {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = as + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < at {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = at + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bY = m.G1
	ar = 0
	bZ = Fn1540(m, l3, ao, b+56, b+72, l2, J, bY+43942, ar)
	a = m.M
	if bZ < ar {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b8 == 0 {
		goto O
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b9 == 0 {
		goto P
	}
	az = p + 4
	if az != 2 {
		p = az
		q = q + 16
		goto V
	}
	goto g
S:
	aL = 0
	aM = 1003
	aN = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[173])))
	ce = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[174])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if aL <= cf {
		goto ab
	}
	O = aL
	P = 0
	F = e
	ak = aM
w:
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bl = m.G1
	Fn1491(m, bl+43910, ak, bl+4270)
	a = m.M
	bm = 0
	if P != 0 {
		v = O
		w = P
		x = bm
		goto i
	}
	l = O
	n = bm
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bJ {
		o = i
		j = n
		goto h
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bK
	if bK != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	cc = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aE = m.T0[cc].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aE != 0 {
		i = aE
		goto Q
	}
	aF = 1002
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		ae = aF
		af = aG
		goto t
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	ae = aF
	af = aI
	goto t
i:
	bH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bH {
		l = v
		n = x
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bI
	if bI != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bG
	w = k
	x = 0
	goto i
a:
	bF = m.G1
	Fn1491(m, bF+43910, u, bF+4270)
	a = m.M
	bG = t
	goto y
m:
	t = 0
	u = 1010
	goto a
c:
	bC = m.G5
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < bD {
		v = c
		w = k
		x = bC
		goto i
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = bD + 1
	v = c
	w = k
	x = bE
	goto i
ac:
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cM = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cN = m.G12
	if cM == cN {
		goto ad
	}
	s = 0
	G = h
	bt = b + 60
	bu = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cO = m.G1
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	bv = 0
	Q = Fn1483(m, G, bt, bu, bv)
	a = m.M
	if s == bv {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 1013
	goto a
ab:
	aO = 0
	A = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	ch = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[177])))
	ci = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[178])))
	cj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[179])))
	k = Fn1488(m, A+791172, aO, cg, i, ch, ci, cj)
	a = m.M
	if k == 0 {
		O = aO
		P = 0
		F = e
		ak = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aP = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[178])))
	ag = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[180])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if C == 0 {
		goto ag
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ + 1
	d = C
B:
	cp = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[181])))
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aU == 0 {
		goto ah
	}
	cr = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, d, aT)
	a = m.M
	f = cr
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aV = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	ct = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cu = m.G12
	if ct == cu {
		goto ak
	}
	a0 = b + 60
	D = f
	r = 0
	a1 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	a2 = 0
	c = Fn1483(m, D, a0, a1, a2)
	a = m.M
	if r == a2 {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cv = m.G18
	if y == cv {
		goto E
	}
	cw = m.G17
	if y == cw {
		goto E
	}
	cx = m.G5
	if y != cx {
		goto am
	}
E:
	cy = m.G18
	ba = base.B2i32(y == cy)
an:
	if ba == 0 {
		goto c
	}
	cz = m.G18
	if c == cz {
		goto F
	}
	cA = m.G17
	if c == cA {
		goto F
	}
	cB = m.G5
	if c != cB {
		goto ao
	}
F:
	cC = m.G18
	bc = base.B2i32(c == cC)
ap:
	if bc != 0 {
		goto c
	}
	bd = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[178])))
	aj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[182])))
	cE = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cD, aj, cE)
	a = m.M
	if E == 0 {
		goto aq
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = be + 1
	g = E
G:
	cI = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[183])))
	cJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cJ)+72))
	if bi == 0 {
		goto ar
	}
	cK = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, g, bh)
	a = m.M
	h = cK
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	ak = 1013
	goto w
ag:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto at
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aR, cn)
	a = m.M
	if co == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aS = Fn1493(m, ag)
	a = m.M
	if aS == 0 {
		goto m
	}
	d = aS
	goto B
ah:
	cs = m.Env.PyObject_GetAttr(m, d, aT)
	a = m.M
	f = cs
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a8 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a9 = m.G1
	Fn1491(m, a9+43910, 1010, a9+4270)
	a = m.M
	bG = 0
	goto y
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aW + 1
au:
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aX + 1
av:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	a0 = b + 56
	D = ah
	r = ai
	a1 = 2
	goto al
am:
	a7 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a7 {
		ba = a7
		goto an
	}
	t = c
	u = 1012
	goto a
ao:
	bb = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= bb {
		bc = bb
		goto ap
	}
	t = c
	u = 1012
	goto a
aq:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto J
	}
	cF = m.G22
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_GivenExceptionMatches(m, bf, cG)
	a = m.M
	if cH != 0 {
		goto aw
	}
	t = c
	u = 1013
	goto a
J:
	bg = Fn1493(m, aj)
	a = m.M
	if bg != 0 {
		g = bg
		goto G
	}
	t = c
	u = 1013
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cL = m.Env.PyObject_GetAttr(m, g, bh)
	a = m.M
	h = cL
	goto as
ad:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bp = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bp {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bp + 1
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bq {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bq + 1
ay:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = am
	G = al
	bt = b + 56
	bu = 2
	goto ae
af:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bA {
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bB
	if bB != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn1719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bK, b, al, B, am, S, an, T, ao, U, ap, bL, bM, V, aq int32
	var W, ar, X, as, C, bN, bO, bP, bQ, bR, at, au, Y, Z, bS, aa int32
	var ab, n, o, bT, bU, bV, bW, av, g, aw, ax, ay, f, az, bX, ac int32
	var bY, r, aA, aB, bZ, b0, b1, aC, aD, h, b2, aE, b3, aF, b4, b5 int32
	var j, D, aG, b6, b7, ad, ae, aH, aI, aJ, aK, p, s, aL, aM, aN int32
	var t, aO, aP, aQ, aR, aS, aT, b8, b9, aU, ca, cb, cc, cd, ce, af int32
	var aV, cf, cg, E, ch, aW, ci, aX, cj, c, aY, ck, ag, cl, u, aZ int32
	var a0, cm, cn, co, a1, a2, a3, i, cp, a4, cq, a5, cr, cs, k, F int32
	var a6, ct, cu, ah, ai, a7, a8, a9, ba, q, v, bb, bc, bd, w, be int32
	var bf, bg, bh, bi, bj, cv, cw, bk, cx, cy, cz, cA, cB, bl, cC, cD int32
	var cE, cF, bm, bn, bo, bp, bq, br, bs, d, e, bt, cG, G, H, aj int32
	var bu, x, y, I, J, bv, bw, l, K, bx, by, L, bz, bA, N, bB int32
	var bC, z, O, cH, cI, cJ, P, bD, bE, Q, bF, bG, R, bH, bI, bJ int32
	var A int32
	var cK, cL int64
	_, _ = bP, cJ
	ak = 0
	bK = m.G0
	b = bK - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[184])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cK
	cL = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cL
	if l3 == ak {
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto c
	}
	if B == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 47492
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+124861, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto g
	}
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bF {
		goto g
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bG
	if bG != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto h
	}
	bH = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bH {
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bI
	if bI != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bJ = m.G1
	Fn1615(m, bJ+47438, 131, bJ+1428)
	a = m.M
	A = 0
e:
	m.G0 = b + 96
	return A
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 47492
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 27635
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, O+124861, b+32)
	a = m.M
	goto c
K:
	z = o + 2
	goto b
L:
	z = o + 3
	goto b
M:
	z = l2 + Z
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
N:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto O
	}
	az = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[186])))
	ac = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[187])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if r == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aA {
		h = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aA + 1
	h = r
t:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[188])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aF == 0 {
		goto Q
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	j = b4
R:
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto S
	}
	if 1073741823 < D {
		goto u
	}
	aG = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G12
	if b6 == b7 {
		goto T
	}
	p = 0
	s = j
	aL = b + 68
	aM = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aN = 0
	t = Fn1605(m, s, aL, aM, aN)
	a = m.M
	if p == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if t != 0 {
		goto V
	}
	d = g
	e = 145
a:
	bt = m.G1
	Fn1615(m, bt+47438, e, bt+1428)
	a = m.M
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	G = 0
	H = d
	aj = cG
W:
	if 1073741823 < aj {
		x = G
		y = H
		goto j
	}
	bu = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bu
	if bu != 0 {
		x = G
		y = H
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	x = G
	y = H
j:
	if y == 0 {
		l = x
		goto k
	}
	I = x
	J = y
X:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		l = I
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		l = I
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	l = I
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		A = l
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		A = l
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		A = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = l
	goto e
w:
	at = 3
	au = l2 & at
	if au == at {
		ab = l2
		goto Y
	}
	Y = b + 80 + l2<<2
	Z = 0
Z:
	bS = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bS == 0 {
		goto M
	}
	aa = Z + 1
	if au^aa != 3 {
		Y = Y + 4
		Z = aa
		goto Z
	}
	ab = l2 + aa
Y:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 80 + ab<<2
	o = ab
aa:
	bT = *(*int32)(unsafe.Add(a, uint32(n)))
	if bT == 0 {
		z = o
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bU != 0 {
		goto ab
	}
	z = o + 1
	goto b
H:
	bQ = m.G1
	bR = Fn1701(m, l3, am, b+64, b+80, l2, B, bQ+47492)
	a = m.M
	if bR < 0 {
		goto c
	}
	goto w
q:
	if l2 != 3 {
		goto J
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto f
r:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bL = m.G1
	bM = Fn1701(m, l3, am, b+64, b+80, l2, B, bL+47492)
	a = m.M
	if bM < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
s:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto r
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto s
ab:
	bV = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bV == 0 {
		goto K
	}
	bW = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bW == 0 {
		goto L
	}
	av = o + 4
	if av != 3 {
		n = n + 16
		o = av
		goto aa
	}
	goto f
O:
	aD = m.G1
	Fn1615(m, aD+47438, 143, aD+1428)
	a = m.M
	I = 0
	J = g
	goto X
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto x
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aB, b0)
	a = m.M
	if b1 != 0 {
		goto ai
	}
	d = g
	e = 145
	goto a
x:
	aC = Fn1618(m, ac)
	a = m.M
	if aC != 0 {
		h = aC
		goto t
	}
	d = g
	e = 145
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
Q:
	b5 = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	j = b5
	goto R
y:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
	goto a
n:
	cp = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[188])))
	cq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if a5 == 0 {
		goto aj
	}
	cr = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, i, a4)
	a = m.M
	k = cr
ak:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto al
	}
	if 1073741823 < F {
		goto z
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cu = m.G12
	if ct == cu {
		goto am
	}
	q = 0
	v = k
	bb = b + 68
	bc = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	bd = 0
	w = Fn1605(m, v, bb, bc, bd)
	a = m.M
	if q == bd {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	bg = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if w != 0 {
		goto ao
	}
	d = c
	e = 152
	goto a
S:
	if D <= 1073741823 {
		goto ap
	}
	d = g
	e = 145
	goto a
T:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aH + 1
aq:
	aI = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aI {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aI + 1
ar:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	p = ae
	s = ad
	aL = b + 64
	aM = 2
	goto U
V:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	b8 = m.G5
	b9 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[189])))
	if t == b8 {
		goto as
	}
	ca = m.Env.PyDict_SetItem(m, f, aU, ay)
	a = m.M
	if !(0 <= ca) {
		d = g
		e = 146
		goto a
	}
at:
	cd = m.G5
	if g != cd {
		c = g
		goto p
	}
	ce = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[190])))
	aV = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aV {
		E = af
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aV + 1
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[190])))
	E = cg
au:
	ch = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < aW {
		c = E
		goto p
	}
	ci = m.G5
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = aX
	if aX != 0 {
		c = E
		goto p
	}
	cj = m.G5
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
	c = E
p:
	aY = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[186])))
	ag = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[191])))
	cl = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ag, cl)
	a = m.M
	if u == 0 {
		goto av
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		i = u
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ + 1
	i = u
	goto n
as:
	cb = m.G5
	cc = m.Env.PyDict_SetItem(m, f, aU, cb)
	a = m.M
	if 0 <= cc {
		goto at
	}
	d = g
	e = 148
	goto a
av:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto D
	}
	cm = m.G22
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, a0, cn)
	a = m.M
	if co != 0 {
		goto aw
	}
	d = c
	e = 152
	goto a
D:
	a1 = Fn1618(m, ag)
	a = m.M
	if a1 != 0 {
		i = a1
		goto n
	}
	d = c
	e = 152
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto D
ap:
	a2 = D + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 145
	if a2 == 0 {
		bq = h
		br = g
		bs = a3
		goto y
	}
	d = g
	e = a3
	goto a
aj:
	cs = m.Env.PyObject_GetAttr(m, i, a4)
	a = m.M
	k = cs
	goto ak
al:
	if F <= 1073741823 {
		goto ax
	}
	d = c
	e = 152
	goto a
am:
	ah = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(k)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a7 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a7 + 1
ay:
	a8 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a8 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a8 + 1
az:
	a9 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	q = ai
	v = ah
	bb = b + 64
	bc = 2
	goto an
ao:
	bi = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bi {
		goto F
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bj
	if bj != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	cv = m.G5
	cw = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[192])))
	if w == cv {
		goto aA
	}
	cx = m.Env.PyDict_SetItem(m, f, bk, c)
	a = m.M
	if !(0 <= cx) {
		d = c
		e = 153
		goto a
	}
aB:
	cA = m.G5
	cB = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[193])))
	if ax != cA {
		goto aC
	}
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[190])))
	cE = m.Env.PyDict_SetItem(m, f, bl, cD)
	a = m.M
	if 0 <= cE {
		goto G
	}
	d = c
	e = 158
	goto a
aA:
	cy = m.G5
	cz = m.Env.PyDict_SetItem(m, f, bk, cy)
	a = m.M
	if 0 <= cz {
		goto aB
	}
	d = c
	e = 155
	goto a
G:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if bm <= 1073741823 {
		goto aD
	}
	x = f
	y = c
	goto j
aC:
	cF = m.Env.PyDict_SetItem(m, f, bl, ax)
	a = m.M
	if 0 <= cF {
		goto G
	}
	d = c
	e = 160
	goto a
aD:
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	G = f
	H = c
	aj = bn
	goto W
ax:
	bo = F + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	bp = 152
	if bo != 0 {
		d = c
		e = bp
		goto a
	}
	bq = i
	br = c
	bs = bp
	goto y
}
func Fn1729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn1615(m, bY+8206, 275, bY+1428)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+124861, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[196])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 276
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[197])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 277
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn1615(m, bP+8206, ao, bP+1428)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn1701(m, l3, aq, b+64, b+56, l2, D, b6+8789)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn1701(m, l3, aq, b+64, b+56, l2, D, b1+8789)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[198])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 278
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[199])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 279
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[186])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[200])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[201])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 280
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 280
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn1618(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G12
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[202])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G15
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+62604)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G16
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G16
	I = Fn1605(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 276
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn1615(m, bY+8287, 338, bY+1428)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+124861, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[203])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 339
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[197])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 340
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn1615(m, bP+8287, ao, bP+1428)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn1701(m, l3, aq, b+64, b+56, l2, D, b6+8789)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn1701(m, l3, aq, b+64, b+56, l2, D, b1+8789)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[198])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 341
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[199])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 342
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[186])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[200])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[201])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 343
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 343
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn1618(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G12
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[202])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G15
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+62604)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G16
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G16
	I = Fn1605(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 339
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn1752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bZ, b, ap, b0, D, aq, T, ar, U, as, b1, b2, V, at, W, au int32
	var E, b3, b4, b5, b6, b7, av, X, Y, aw, b8, ax, ay, Z, o, p int32
	var b9, ca, cb, cc, az, cd, aA, e, aa, ce, aB, cf, cg, f, aC, ch int32
	var aD, ci, aE, cj, ck, h, F, cl, aF, cm, aG, cn, co, d, cp, aH int32
	var cq, aI, cr, cs, g, aJ, ct, ab, cu, y, aK, aL, cv, cw, cx, aM int32
	var i, cy, aN, cz, aO, cA, cB, k, G, aP, cC, cD, ac, ad, aQ, aR int32
	var aS, aT, q, aU, l, aV, cE, n, aW, c, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, ae, a5, a6, a7, cF, cG, cH, cI, cJ, cK, cL, cM, H, a8 int32
	var a9, af, cN, I, ba, bb, bc, j, cO, cP, ag, ah, bd, be, bf, bg int32
	var r, z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, J, K, L, N, ai, aj, ak, al, am, by, s, t, u int32
	var v, an, w, x, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, bO, ao, bP, A, O, bQ, bR, P, bS, bT, B, Q, cQ int32
	var cR, cS, R, bU, bV, S, bW, bX, bY, C int32
	var cT int64
	_, _ = b5, cS
	bZ = m.G0
	b = bZ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ap = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[195])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cT
	if l3 == 0 {
		goto s
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto s
	}
	aq = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto t
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+124861, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bW {
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bX
	if bX != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
g:
	bY = m.G1
	Fn1615(m, bY+8645, 616, bY+1428)
	a = m.M
	C = 0
e:
	m.G0 = b + 80
	return C
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bU {
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bV
	if bV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8789
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+124861, b+32)
	a = m.M
	goto c
P:
	B = o + 2
	goto a
Q:
	B = o + 3
	goto a
f:
	cd = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[204])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ce = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aB == 0 {
		goto R
	}
	cf = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, aa, aA)
	a = m.M
	f = cf
S:
	aC = 617
	if f == 0 {
		ao = aC
		goto u
	}
	ch = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[197])))
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aE == 0 {
		goto T
	}
	cj = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	h = cj
U:
	F = 0
	if h != 0 {
		goto V
	}
	bw = 618
W:
	bx = 0
	J = F
	K = bx
	L = bw
	N = bx
h:
	ai = J
	aj = K
	ak = L
	al = N
	am = 0
v:
	by = 0
	s = by
	t = ai
	u = by
	v = aj
	an = ak
	w = al
	x = am
w:
	bz = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if h == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if v == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if w == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	if t == 0 {
		goto l
	}
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bH {
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bI
	if bI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	if x == 0 {
		goto m
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bJ {
		goto m
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bK
	if bK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if s == 0 {
		goto n
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bL {
		goto n
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bM
	if bM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bN {
		goto o
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bO
	if bO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = an
u:
	bP = m.G1
	Fn1615(m, bP+8645, ao, bP+1428)
	a = m.M
	A = 0
X:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto p
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bQ {
		goto p
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	if bR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		C = A
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bS {
		C = A
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bT
	if bT != 0 {
		C = A
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	C = A
	goto e
y:
	av = (2 - l2) & 3
	if av == 0 {
		Z = l2
		goto Y
	}
	X = l2
	Y = b + 56 + l2<<2
	aw = av
Z:
	b8 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if b8 == 0 {
		B = X
		goto a
	}
	ax = X + 1
	ay = aw + -1
	if ay != 0 {
		X = ax
		Y = Y + 4
		aw = ay
		goto Z
	}
	Z = ax
Y:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
aa:
	b9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b9 == 0 {
		B = o
		goto a
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if ca != 0 {
		goto ab
	}
	B = o + 1
	goto a
M:
	b6 = m.G1
	b7 = Fn1701(m, l3, aq, b+64, b+56, l2, D, b6+8789)
	a = m.M
	if b7 < 0 {
		goto c
	}
	goto y
s:
	if l2 != 2 {
		goto O
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
t:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	b1 = m.G1
	b2 = Fn1701(m, l3, aq, b+64, b+56, l2, D, b1+8789)
	a = m.M
	if b2 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
N:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto t
ab:
	cb = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if cb == 0 {
		goto P
	}
	cc = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if cc == 0 {
		goto Q
	}
	az = o + 4
	if az != 2 {
		o = az
		p = p + 16
		goto aa
	}
	goto f
R:
	cg = m.Env.PyObject_GetAttr(m, aa, aA)
	a = m.M
	f = cg
	goto S
T:
	ck = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	h = ck
	goto U
V:
	cl = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[198])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aG == 0 {
		goto ag
	}
	cn = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	d = cn
ah:
	if d != 0 {
		goto ai
	}
	bw = 619
	goto W
ag:
	co = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	d = co
	goto ah
ai:
	cp = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[199])))
	cq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aI == 0 {
		goto aj
	}
	cr = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, e, aH)
	a = m.M
	g = cr
ak:
	if g != 0 {
		goto al
	}
	J = F
	K = d
	L = 620
	N = 0
	goto h
aj:
	cs = m.Env.PyObject_GetAttr(m, e, aH)
	a = m.M
	g = cs
	goto ak
al:
	aJ = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[186])))
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[200])))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ab, cu)
	a = m.M
	if y == 0 {
		goto am
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
z:
	cy = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[201])))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if aO == 0 {
		goto an
	}
	cA = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, e, aN)
	a = m.M
	k = cA
ao:
	G = 621
	if k != 0 {
		goto ap
	}
	aP = 0
	s = i
	t = F
	u = aP
	v = d
	an = G
	w = g
	x = aP
	goto w
A:
	J = F
	K = d
	L = 621
	N = g
	goto h
am:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto aq
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, aL, cw)
	a = m.M
	if cx == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aM = Fn1618(m, ab)
	a = m.M
	if aM == 0 {
		goto A
	}
	i = aM
	goto z
an:
	cB = m.Env.PyObject_GetAttr(m, e, aN)
	a = m.M
	k = cB
	goto ao
ap:
	cC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cD = m.G12
	if cC == cD {
		goto ar
	}
	q = i
	aU = b + 68
	l = 0
	aV = -2147483648
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cE = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[202])))
	if n == 0 {
		a5 = q
		a6 = k
		a7 = l
		goto at
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
au:
	c = m.Env.PyObject_Vectorcall(m, q, aU, aV, n)
	a = m.M
	if l == 0 {
		goto q
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	if c != 0 {
		goto av
	}
	ae = 0
	a5 = ae
	a6 = ae
	a7 = ae
at:
	s = a5
	t = 0
	u = a6
	v = d
	an = G
	w = g
	x = a7
	goto w
ar:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aQ + 1
aw:
	aR = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aR {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aR + 1
ax:
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	q = ac
	aU = b + 64
	l = ad
	aV = 1
	goto as
av:
	cF = m.G5
	if c == cF {
		cG = m.G1
		cH = m.G15
		cI = *(*int32)(unsafe.Add(a, uint32(cH)))
		m.Env.PyErr_SetString(m, cI, cG+62604)
		a = m.M
		cJ = m.G5
		ai = cJ
		aj = d
		ak = G
		al = g
		am = 0
		goto v
	}
	cK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cL = m.G16
	if cK != cL {
		goto ay
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)))
	if cM != 1 {
		goto az
	}
	j = c
b:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto aA
	}
	r = 0
	z = f
	bh = b + 64 | 4
	bi = -2147483645
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bj = m.Env.PyObject_VectorcallDict(m, z, bh, bi, j)
	a = m.M
	if r == 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bk {
		goto r
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bl
	if bl != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto F
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		goto G
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto H
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	bs = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bs {
		goto I
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bt
	if bt != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	bu = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bu {
		goto J
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bv
	if bv != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
J:
	if bj != 0 {
		A = bj
		goto X
	}
	ao = aC
	goto u
K:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = bc
	goto b
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = af
	cN = m.G16
	I = Fn1605(m, cN, b+68, -2147483647, af)
	a = m.M
	if I != 0 {
		goto aC
	}
	ai = c
	aj = d
	ak = 617
	al = g
	am = af
	goto v
az:
	H = m.Env.PyDict_Copy(m, c)
	a = m.M
	if H == 0 {
		J = c
		K = d
		L = G
		N = g
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		j = H
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 == 0 {
		bc = H
		goto K
	}
	j = H
	goto b
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		j = I
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		j = I
		goto b
	}
	bc = I
	goto K
aA:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bd {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bd + 1
aD:
	be = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < be {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = be + 1
aE:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto L
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
L:
	r = ah
	z = ag
	bh = b + 64
	bi = 4
	goto aB
}
func Fn2228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bT, b, aq, bU, J, ar, W, as, X, at, Y, bV, bW, Z, au, aa int32
	var av, K, bX, bY, bZ, ab, b0, b1, aw, ac, ad, ax, b2, ay, az, ae int32
	var p, q, b3, b4, b5, b6, aA, aB, L, y, af, aC, b7, aD, aE, z int32
	var b8, b9, aF, aG, aH, aI, aJ, i, aK, e, ag, ah, aL, ai, aM, aN int32
	var ca, cb, cc, A, cd, ce, cf, cg, k, B, aO, ch, aj, ci, C, aP int32
	var aQ, cj, ck, cl, aR, d, cm, aS, cn, aT, co, cp, f, N, aU, cq int32
	var cr, ak, al, aV, aW, aX, aY, aZ, D, r, a0, c, a1, a2, a3, a4 int32
	var cs, ct, cu, cv, a5, a6, a7, a8, cw, cx, cy, cz, a9, ba, bb, cA int32
	var am, cB, E, bc, bd, cC, cD, cE, be, g, cF, bf, cG, bg, cH, cI int32
	var h, O, P, F, an, bh, bi, bj, bk, bl, bm, cJ, cK, ao, ap, bn int32
	var bo, bp, bq, s, G, br, bs, cL, cM, Q, bt, bu, bv, bw, bx, by int32
	var bz, bA, bB, t, u, bC, bD, v, w, x, bE, bF, l, n, bG, bH int32
	var o, j, bI, bJ, R, bK, bL, S, bM, bN, H, T, cN, cO, cP, U int32
	var bO, bP, V, bQ, bR, bS, I int32
	var cQ int64
	_, _, _ = bZ, b8, cP
	bT = m.G0
	b = bT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cQ
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto d
	}
	if J == 0 {
		goto q
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 44364
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+124861, b)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bQ {
		goto j
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bR
	if bR != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bS = m.G1
	Fn2093(m, bS+44344, 576, bS+4405)
	a = m.M
	I = 0
f:
	m.G0 = b + 80
	return I
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bO {
		goto e
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bP
	if bP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 44364
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124861, b+32)
	a = m.M
	goto d
O:
	H = p + 2
	goto b
P:
	H = p + 3
	goto b
g:
	aB = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[207])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[208])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[208]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+968340+aE<<2)+1300))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	b8 = m.Env.PyObject_Init(m, z, L)
	a = m.M
	m.Env.PyObject_GC_Track(m, z)
	a = m.M
	i = z
Q:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = af
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
R:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto S
	}
	ag = 577
	ah = i
t:
	aL = m.G1
	Fn2093(m, aL+44344, ag, aL+4405)
	a = m.M
	o = ah
	j = 0
h:
	bI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bI {
		goto u
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bJ
	if bJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto k
	}
	bK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bK {
		goto k
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bL
	if bL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		I = j
		goto f
	}
	bM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bM {
		I = j
		goto f
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bN
	if bN != 0 {
		I = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = j
	goto f
v:
	aw = (2 - l2) & 3
	if aw == 0 {
		ae = l2
		goto T
	}
	ac = l2
	ad = b + 72 + l2<<2
	ax = aw
U:
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if b2 == 0 {
		H = ac
		goto b
	}
	ay = ac + 1
	az = ax + -1
	if az != 0 {
		ac = ay
		ad = ad + 4
		ax = az
		goto U
	}
	ae = ay
T:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = ae
	q = b + 72 + ae<<2
V:
	b3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if b3 == 0 {
		H = p
		goto b
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if b4 != 0 {
		goto W
	}
	H = p + 1
	goto b
L:
	ab = 0
	b0 = m.G1
	b1 = Fn2196(m, l3, ar, b+56, ab, b+72, l2, J, b0+44364, ab)
	a = m.M
	if b1 < ab {
		goto d
	}
	goto v
q:
	if l2 != 2 {
		goto N
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto g
r:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	Y = 0
	bV = m.G1
	bW = Fn2196(m, l3, ar, b+56, Y, b+72, l2, J, bV+44364, Y)
	a = m.M
	if bW < Y {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
M:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto r
W:
	b5 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if b5 == 0 {
		goto O
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if b6 == 0 {
		goto P
	}
	aA = p + 4
	if aA != 2 {
		p = aA
		q = q + 16
		goto V
	}
	goto g
S:
	ai = 0
	aM = 577
	aN = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[209])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[210])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if ai <= cc {
		goto ab
	}
	O = ai
	P = 0
	F = e
	an = aM
w:
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
x:
	bj = m.G1
	Fn2093(m, bj+44344, an, bj+4405)
	a = m.M
	bk = 0
	if P != 0 {
		v = O
		w = P
		x = bk
		goto i
	}
	l = O
	n = bk
l:
	if l == 0 {
		o = i
		j = n
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bG {
		o = i
		j = n
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bH
	if bH != 0 {
		o = i
		j = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	o = i
	j = n
	goto h
s:
	b9 = *(*int32)(unsafe.Add(a, uint32(L)+152))
	aF = m.T0[b9].(func(*base.Module, int32, int32) int32)(m, L, 0)
	a = m.M
	if aF != 0 {
		i = aF
		goto Q
	}
	aG = 576
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		ag = aG
		ah = aH
		goto t
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	ag = aG
	ah = aJ
	goto t
i:
	bE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bE {
		l = v
		n = x
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bF
	if bF != 0 {
		l = v
		n = x
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = v
	n = x
	goto l
y:
	v = bD
	w = k
	x = 0
	goto i
a:
	bC = m.G1
	Fn2093(m, bC+44344, u, bC+4405)
	a = m.M
	bD = t
	goto y
m:
	t = 0
	u = 581
	goto a
c:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < bA {
		v = c
		w = k
		x = bz
		goto i
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = bA + 1
	v = c
	w = k
	x = bB
	goto i
ac:
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cK = m.G12
	if cJ == cK {
		goto ad
	}
	s = 0
	G = h
	br = b + 60
	bs = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn2079(m, G, br, bs)
	a = m.M
	if s == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto A
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
A:
	if Q != 0 {
		goto af
	}
	t = c
	u = 584
	goto a
ab:
	A = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[212])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[213])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[214])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[215])))
	k = Fn2083(m, A+801124, cd, i, ce, cf, cg)
	a = m.M
	if k == 0 {
		O = ai
		P = 0
		F = e
		an = aM
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = e
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B + 1
	if B == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aO = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[214])))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[216])))
	ci = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aj, ci)
	a = m.M
	if C == 0 {
		goto ag
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		d = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aP + 1
	d = C
B:
	cm = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[217])))
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aT == 0 {
		goto ah
	}
	co = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, d, aS)
	a = m.M
	f = co
ai:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto aj
	}
	if 1073741823 < N {
		goto C
	}
	aU = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G12
	if cq == cr {
		goto ak
	}
	aZ = b + 60
	D = f
	r = 0
	a0 = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	c = Fn2079(m, D, aZ, a0)
	a = m.M
	if r == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	if c == 0 {
		goto m
	}
	cs = m.G18
	if y == cs {
		goto E
	}
	ct = m.G17
	if y == ct {
		goto E
	}
	cu = m.G5
	if y != cu {
		goto am
	}
E:
	cv = m.G18
	a8 = base.B2i32(y == cv)
an:
	if a8 == 0 {
		goto c
	}
	cw = m.G18
	if c == cw {
		goto F
	}
	cx = m.G17
	if c == cx {
		goto F
	}
	cy = m.G5
	if c != cy {
		goto ao
	}
F:
	cz = m.G18
	ba = base.B2i32(c == cz)
ap:
	if ba != 0 {
		goto c
	}
	bb = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[214])))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[218])))
	cB = *(*int32)(unsafe.Add(a, uint32(am)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, cA, am, cB)
	a = m.M
	if E == 0 {
		goto aq
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		g = E
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bc + 1
	g = E
G:
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[219])))
	cG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cG)+72))
	if bg == 0 {
		goto ar
	}
	cH = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, g, bf)
	a = m.M
	h = cH
as:
	if h != 0 {
		goto ac
	}
	O = c
	P = k
	F = g
	an = 584
	goto w
ag:
	aQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aQ == 0 {
		goto at
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aQ, ck)
	a = m.M
	if cl == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
at:
	aR = Fn2096(m, aj)
	a = m.M
	if aR == 0 {
		goto m
	}
	d = aR
	goto B
ah:
	cp = m.Env.PyObject_GetAttr(m, d, aS)
	a = m.M
	f = cp
	goto ai
aj:
	if 1073741823 < N {
		goto H
	}
	a6 = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	a7 = m.G1
	Fn2093(m, a7+44344, 581, a7+4405)
	a = m.M
	bD = 0
	goto y
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+8))
	al = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aV {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aV + 1
au:
	aW = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aW {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aW + 1
av:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto I
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
I:
	aZ = b + 56
	D = ak
	r = al
	a0 = 2
	goto al
am:
	a5 = m.Env.PyObject_IsTrue(m, y)
	a = m.M
	if 0 <= a5 {
		a8 = a5
		goto an
	}
	t = c
	u = 583
	goto a
ao:
	a9 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= a9 {
		ba = a9
		goto ap
	}
	t = c
	u = 583
	goto a
aq:
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto J
	}
	cC = m.G22
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_GivenExceptionMatches(m, bd, cD)
	a = m.M
	if cE != 0 {
		goto aw
	}
	t = c
	u = 584
	goto a
J:
	be = Fn2096(m, am)
	a = m.M
	if be != 0 {
		g = be
		goto G
	}
	t = c
	u = 584
	goto a
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto J
ar:
	cI = m.Env.PyObject_GetAttr(m, g, bf)
	a = m.M
	h = cI
	goto as
ad:
	ao = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < bn {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = bn + 1
ax:
	bo = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = bo + 1
ay:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto K
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	s = ap
	G = ao
	br = b + 56
	bs = 2
	goto ae
af:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
}
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, ai, bJ, D, aj, O, ak, P, al, bK, bL, Q, am, R, an int32
	var E, bM, bN, bO, bP, bQ, ao, S, T, ap, bR, aq, ar, U, r, s int32
	var bS, bT, bU, bV, as, bW, at, k, d, bX, au, bY, bZ, g, b0, b1 int32
	var b2, b3, av, aw, ax, ay, az, b4, aA, b5, aB, b6, b7, h, aC, aD int32
	var b8, b9, c, aE, V, aF, aG, aH, ca, aI, aJ, cb, cc, cd, ce, aK int32
	var aL, aM, l, aN, cf, cg, n, aO, aP, aQ, W, aR, aS, ch, ci, cj int32
	var aT, aU, aV, X, ck, cl, aW, cm, aX, cn, co, cp, cq, aY, aZ, a0 int32
	var j, a1, a2, a3, cr, cs, p, a4, a5, a6, a7, a8, ct, cu, cv, a9 int32
	var ba, bb, bc, bd, be, t, bf, bg, bh, v, cw, cx, o, cy, cz, Y int32
	var Z, bi, bj, bk, bl, aa, w, bm, bn, cA, cB, x, bo, bp, ab, bq int32
	var br, e, f, bs, bt, F, ac, ad, ae, af, ag, cC, cD, cE, cF, cG int32
	var u, q, y, bu, bv, bw, ah, cH, G, H, z, bx, A, by, i, I int32
	var bz, bA, J, bB, bC, B, K, cI, cJ, cK, L, bD, bE, N, bF, bG int32
	var bH, C int32
	var cL int64
	var cM float64
	_, _, _ = bO, cG, cK
	bI = m.G0
	b = bI - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ai = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	cL = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cL
	if l3 == 0 {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto e
	}
	if D == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = E + 45787
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E + 27635
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, E+124861, b+16)
	a = m.M
f:
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if N == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	bH = m.G1
	Fn4121(m, bH+45770, 267, bH+3506)
	a = m.M
	C = 0
g:
	m.G0 = b + 96
	return C
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 45787
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 27635
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, K+124861, b+48)
	a = m.M
	goto e
J:
	B = r + 2
	goto c
K:
	B = r + 3
	goto c
h:
	bW = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[222])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if au == 0 {
		goto L
	}
	bY = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	g = bY
M:
	if g != 0 {
		goto N
	}
	A = 268
i:
	by = m.G1
	Fn4121(m, by+45770, A, by+3506)
	a = m.M
	i = 0
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto k
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		C = i
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		C = i
		goto g
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		C = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = i
	goto g
p:
	ao = (2 - l2) & 3
	if ao == 0 {
		U = l2
		goto O
	}
	S = l2
	T = b + 88 + l2<<2
	ap = ao
P:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if bR == 0 {
		B = S
		goto c
	}
	aq = S + 1
	ar = ap + -1
	if ar != 0 {
		S = aq
		T = T + 4
		ap = ar
		goto P
	}
	U = aq
O:
	if uint32(l2+1) < 3 {
		goto h
	}
	r = U
	s = b + 88 + U<<2
Q:
	bS = *(*int32)(unsafe.Add(a, uint32(s)))
	if bS == 0 {
		B = r
		goto c
	}
	bT = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bT != 0 {
		goto R
	}
	B = r + 1
	goto c
G:
	bP = m.G1
	bQ = Fn4214(m, l3, aj, b+72, b+88, l2, D, bP+45787)
	a = m.M
	if bQ < 0 {
		goto e
	}
	goto p
n:
	if l2 != 2 {
		goto I
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	goto h
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	bK = m.G1
	bL = Fn4214(m, l3, aj, b+72, b+88, l2, D, bK+45787)
	a = m.M
	if bL < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
H:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	goto o
R:
	bU = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bU == 0 {
		goto J
	}
	bV = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bV == 0 {
		goto K
	}
	as = r + 4
	if as != 2 {
		r = as
		s = s + 16
		goto Q
	}
	goto h
L:
	bZ = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	g = bZ
	goto M
N:
	b0 = m.G18
	if g == b0 {
		goto q
	}
	b1 = m.G17
	if g == b1 {
		goto q
	}
	b2 = m.G5
	if g != b2 {
		goto W
	}
q:
	b3 = m.G18
	ax = base.B2i32(g == b3)
X:
	ay = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if ax == 0 {
		goto Y
	}
	b4 = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[222])))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aB == 0 {
		goto Z
	}
	b6 = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	h = b6
aa:
	aC = 269
	if h == 0 {
		A = aC
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	c = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto l
	}
	V = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	if V != 0 {
		aG = V
		goto ac
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto l
	}
	aG = aF
ac:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if c == 0 {
		A = aC
		goto i
	}
	ca = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[224])))
	if c == aI {
		goto ad
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G26
	if aJ != cb {
		goto ae
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+8))
	X = cc & 1
s:
	if X == 0 {
		goto t
	}
ad:
	ck = m.Env.PyObject_Size(m, k)
	a = m.M
	switch ck + 1 {
	case 0:
		e = c
		f = 270
		goto a
	case 1:
		goto t
	default:
	}
	cl = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[222])))
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aX == 0 {
		goto af
	}
	cn = m.G5
	co = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, d, aW, cn)
	a = m.M
	aY = co
ag:
	if 0 <= aY {
		goto ah
	}
	e = c
	f = 271
a:
	bs = m.G1
	Fn4121(m, bs+45770, f, bs+3506)
	a = m.M
	ah = e
ai:
	cH = *(*int32)(unsafe.Add(a, uint32(ah)))
	G = ah
	H = cH
	z = 0
u:
	if 1073741823 < H {
		i = z
		goto b
	}
	bx = H + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bx
	if bx != 0 {
		i = z
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	i = z
	goto b
d:
	bu = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	bw = m.G1
	Fn4121(m, bw+45770, y, bw+3506)
	a = m.M
	if u != 0 {
		ah = u
		goto ai
	}
	i = 0
	goto b
W:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if av <= aw {
		ax = aw
		goto X
	}
	u = av
	q = g
	y = 268
	goto d
m:
	cC = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = cC
	cD = m.G1
	cE = m.G15
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_Format(m, cF, cD+9087, b)
	a = m.M
	u = ad
	q = ae
	y = af
	goto d
w:
	ad = j
	ae = p
	af = 273
	ag = a6
	goto m
x:
	*(*int32)(unsafe.Add(a, uint32(F))) = ac
	G = F
	H = ac
	z = F
	goto u
aj:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if bt <= 1073741823 {
		goto ak
	}
	i = c
	goto b
t:
	bd = 275
	be = m.Env.PyObject_Size(m, k)
	a = m.M
	if be == -1 {
		e = c
		f = bd
		goto a
	}
	t = m.Env.PyLong_FromSsize_t(m, be)
	a = m.M
	if t == 0 {
		e = c
		f = bd
		goto a
	}
	bf = Fn4239(m, c, t)
	a = m.M
	if 0 <= bf {
		goto al
	}
	u = c
	q = t
	y = 275
	goto d
Y:
	aL = 280
	aM = m.Env.PyObject_Size(m, k)
	a = m.M
	if aM == -1 {
		A = aL
		goto i
	}
	l = m.Env.PyLong_FromSsize_t(m, aM)
	a = m.M
	if l == 0 {
		A = aL
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aN + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	n = m.Env.PyObject_VectorcallMethod(m, cg, b+72, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if n != 0 {
		goto an
	}
	e = l
	f = 281
	goto a
Z:
	b7 = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	h = b7
	goto aa
ae:
	cd = m.G10
	if aJ == cd {
		cM = *(*float64)(unsafe.Add(a, uint32(c)+8))
		X = base.F64_eq(cM, float64(0))
		goto s
	}
	ce = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	aK = Fn4224(m, ce)
	a = m.M
	if 0 <= aK {
		X = aK
		goto s
	}
	e = c
	f = 270
	goto a
an:
	aQ = 281
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(W)+56))
	if aR == 0 {
		ad = l
		ae = n
		af = aQ
		ag = W
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if aS == 0 {
		ad = l
		ae = n
		af = aQ
		ag = W
		goto m
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[226])))
	cj = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, k, ci, n)
	a = m.M
	if !(0 <= cj) {
		u = l
		q = n
		y = 281
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(l)))
	if !(aV <= 1073741823) {
		i = l
		goto b
	}
	F = l
	ac = aV + 1
	goto x
af:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, d, aW, cp)
	a = m.M
	aY = cq
	goto ag
ah:
	aZ = 272
	a0 = m.Env.PyObject_Size(m, k)
	a = m.M
	if a0 == -1 {
		e = c
		f = aZ
		goto a
	}
	j = m.Env.PyLong_FromSsize_t(m, a0)
	a = m.M
	if j == 0 {
		e = c
		f = aZ
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	p = m.Env.PyObject_VectorcallMethod(m, cs, b+72, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if p == 0 {
		e = j
		f = 273
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+56))
	if a7 == 0 {
		goto w
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if a8 == 0 {
		goto w
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[226])))
	cv = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, k, cu, p)
	a = m.M
	if !(0 <= cv) {
		u = j
		q = p
		y = 273
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		i = j
		goto b
	}
	bc = bb + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	G = j
	H = bc
	z = j
	goto u
al:
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bf == 0 {
		goto aj
	}
	v = 276
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[227])))
	o = Fn4118(m, cx)
	a = m.M
	if o == 0 {
		e = c
		f = v
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cz = m.G12
	if cy == cz {
		goto ap
	}
	aa = 0
	w = o
	bm = b + 76
	bn = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aa
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cB
	x = Fn4130(m, w, bm, bn)
	a = m.M
	Fn4106(m, aa)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto E
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	if x == 0 {
		e = c
		f = v
		goto a
	}
	ab = 0
	Fn4169(m, x, ab, ab, ab)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		e = c
		f = v
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		e = c
		f = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	e = c
	f = v
	goto a
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(o)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bi {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bi + 1
ar:
	bj = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bj {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bj + 1
as:
	bk = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bk {
		goto F
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bl
	if bl != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
F:
	aa = Z
	w = Y
	bm = b + 72
	bn = 2
	goto aq
ak:
	F = c
	ac = bt + 1
	goto x
}
func Fn4245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b3, b, ax, b4, R, ay, ad, az, ae, aA, b5, b6, af, aB, ag, aC int32
	var S, b7, b8, b9, ca, cb, aD, ah, ai, aE, cc, aF, aG, aj, u, v int32
	var cd, ce, cf, cg, aH, aI, e, g, ch, ak, ci, G, aJ, aK, cj, ck int32
	var cl, aL, k, aM, aN, aO, al, aP, cm, aQ, aR, am, T, aS, h, aT int32
	var aU, H, aV, cn, co, aW, an, aX, aY, aZ, U, a0, j, c, a1, d int32
	var a2, i, cp, cq, a3, cr, V, ao, a4, a5, a6, a7, a8, I, a9, ba int32
	var ap, aq, ar, cs, ct, as, bb, cu, cv, cw, cx, at, bc, cy, cz, au int32
	var n, bd, be, l, bf, bg, bh, cA, bi, bj, W, av, bk, f, bl, bm int32
	var J, bn, bo, bp, cB, cC, w, bq, br, aw, bs, bt, bu, bv, bw, X int32
	var bx, by, bz, bA, bB, bC, x, o, p, q, r, s, t, bD, bE, bF int32
	var bG, bH, bI, y, z, A, B, bJ, bK, bL, bM, C, D, E, F, bN int32
	var K, L, N, O, bO, bP, bQ, bR, bS, bT, Y, bU, bV, Z, bW, bX int32
	var P, aa, cD, cE, cF, ab, bY, bZ, ac, b0, b1, b2, Q int32
	var cG int64
	_, _ = b9, cF
	b3 = m.G0
	b = b3 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ax = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	cG = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == 0 {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto e
	}
	if R == 0 {
		goto v
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto w
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 72589
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27635
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, S+124861, b)
	a = m.M
f:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ac == 0 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < b0 {
		goto i
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = b1
	if b1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
i:
	b2 = m.G1
	Fn4121(m, b2+72572, 310, b2+3506)
	a = m.M
	Q = 0
g:
	m.G0 = b + 80
	return Q
e:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ab == 0 {
		goto f
	}
	bY = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bY {
		goto f
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bZ
	if bZ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = P
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 72589
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27635
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aa+124861, b+32)
	a = m.M
	goto e
Q:
	P = u + 2
	goto b
R:
	P = u + 3
	goto b
h:
	aI = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[231])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[232])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ak, ci)
	a = m.M
	if G == 0 {
		goto S
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aJ {
		k = G
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aJ + 1
	k = G
x:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
T:
	aN = 0
	aO = Fn4246(m, k, e)
	a = m.M
	if aN <= aO {
		goto U
	}
	al = 0
	x = k
	o = aN
	p = al
	q = al
	r = e
	s = 311
	t = al
j:
	bD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bD {
		goto y
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bE
	if bE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if r == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	if p == 0 {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bH {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bI
	if bI != 0 {
		y = o
		z = q
		A = s
		B = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	y = o
	z = q
	A = s
	B = t
c:
	C = y
	D = z
	E = A
	F = B
d:
	bN = m.G1
	Fn4121(m, bN+72572, E, bN+3506)
	a = m.M
	K = C
	L = 0
	N = D
	O = F
V:
	if K == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bO {
		goto l
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bP
	if bP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	if N == 0 {
		goto m
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto m
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
m:
	if O == 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bS {
		goto n
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bT
	if bT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto o
	}
	bU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bU {
		goto o
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bV
	if bV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
o:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		Q = L
		goto g
	}
	bW = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bW {
		Q = L
		goto g
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bX
	if bX != 0 {
		Q = L
		goto g
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	Q = L
	goto g
z:
	aD = (2 - l2) & 3
	if aD == 0 {
		aj = l2
		goto W
	}
	ah = l2
	ai = b + 72 + l2<<2
	aE = aD
X:
	cc = *(*int32)(unsafe.Add(a, uint32(ai)))
	if cc == 0 {
		P = ah
		goto b
	}
	aF = ah + 1
	aG = aE + -1
	if aG != 0 {
		ah = aF
		ai = ai + 4
		aE = aG
		goto X
	}
	aj = aF
W:
	if uint32(l2+1) < 3 {
		goto h
	}
	u = aj
	v = b + 72 + aj<<2
Y:
	cd = *(*int32)(unsafe.Add(a, uint32(v)))
	if cd == 0 {
		P = u
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if ce != 0 {
		goto Z
	}
	P = u + 1
	goto b
N:
	ca = m.G1
	cb = Fn4214(m, l3, ay, b+56, b+72, l2, R, ca+72589)
	a = m.M
	if cb < 0 {
		goto e
	}
	goto z
v:
	if l2 != 2 {
		goto P
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aC + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	goto h
w:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	b5 = m.G1
	b6 = Fn4214(m, l3, ay, b+56, b+72, l2, R, b5+72589)
	a = m.M
	if b6 < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
O:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = az + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto w
Z:
	cf = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if cf == 0 {
		goto Q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if cg == 0 {
		goto R
	}
	aH = u + 4
	if aH != 2 {
		u = aH
		v = v + 16
		goto Y
	}
	goto h
A:
	C = bK
	D = bL
	E = bM
	F = 0
	goto d
B:
	bJ = 0
	bK = bJ
	bL = bJ
	bM = 311
	goto A
S:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ae
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aK, ck)
	a = m.M
	if cl == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aL = Fn4134(m, ak)
	a = m.M
	if aL == 0 {
		goto B
	}
	k = aL
	goto x
U:
	if aO == 0 {
		goto af
	}
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aP + 1
ag:
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	am = cm
	T = k
ah:
	if 1073741823 < am {
		h = T
		goto p
	}
	aS = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		h = T
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = T
p:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H + 1
	if H == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aV + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	aW = 0
	an = m.Env.PyObject_VectorcallMethod(m, co, b+56, int32(-2147483646), aW)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto D
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if an != 0 {
		goto aj
	}
	bK = h
	bL = aW
	bM = 312
	goto A
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		h = e
		goto p
	}
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	am = aR
	T = e
	goto ah
aj:
	aZ = 0
	U = 313
	a0 = Fn4246(m, h, e)
	a = m.M
	if !(aZ <= a0) {
		C = h
		D = an
		E = U
		F = aZ
		goto d
	}
	j = 0
	c = h
	a1 = a0
	d = an
ak:
	if a1 == 0 {
		goto E
	}
	a2 = m.Env.PyObject_Size(m, d)
	a = m.M
	if a2 == -1 {
		y = c
		z = d
		A = U
		B = j
		goto c
	}
	i = m.Env.PyLong_FromSsize_t(m, a2)
	a = m.M
	if i == 0 {
		y = c
		z = d
		A = U
		B = j
		goto c
	}
	cp = m.G5
	if i != cp {
		goto al
	}
	cq = m.G5
	if c != cq {
		goto F
	}
	n = 1
a:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	if n == 0 {
		goto E
	}
	l = Fn4248(m, e, c)
	a = m.M
	if l != 0 {
		goto am
	}
	C = c
	D = d
	E = 314
	F = j
	goto d
E:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bC {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bC + 1
an:
	K = c
	L = d
	N = d
	O = j
	goto V
ao:
	C = bA
	D = aw
	E = bB
	F = f
	goto d
r:
	n = base.B2i32(au == 0)
	goto a
ap:
	cy = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	au = cy - cz
	goto r
H:
	bc = 0
	if bc <= at {
		n = at
		goto a
	}
	x = i
	o = c
	p = bc
	q = d
	r = 0
	s = 313
	t = j
	goto j
F:
	cw = m.Env.PyObject_RichCompare(m, i, c, int32(2))
	a = m.M
	cx = Fn4224(m, cw)
	a = m.M
	at = cx
	goto H
al:
	if i == c {
		n = 1
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cr = m.G26
	if a3 != cr {
		goto aq
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V != ao {
		goto ar
	}
	I = int32(uint32(V) >> 3)
as:
	if I == 0 {
		n = 1
		goto a
	}
	if I == 1 {
		goto ap
	}
	a9 = I << 2
	ba = 8
	ap = I
	aq = i + a9 + ba
	ar = c + a9 + ba
at:
	cs = *(*int32)(unsafe.Add(a, uint32(aq)))
	ct = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = cs - ct
	if uint32(ap) < 2 {
		au = as
		goto r
	}
	bb = -4
	if as == 0 {
		ap = ap + -1
		aq = aq + bb
		ar = ar + bb
		goto at
	}
	au = as
	goto r
aq:
	cu = m.G10
	if a3 != cu {
		goto F
	}
	cv = Fn4247(m, i, c)
	a = m.M
	at = cv
	goto H
ar:
	a4 = 3
	a5 = V & a4
	if a5 != ao&a4 {
		n = 0
		goto a
	}
	a6 = 0
	a7 = 3
	a8 = int32(uint32(V) >> (uint(a7) % 32))
	if base.B2i32(a8-int32(uint32(ao)>>(uint(a7)%32)) != a6)&base.B2i32(a5 != 1) != 0 {
		n = a6
		goto a
	}
	I = a8
	goto as
am:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bf + 1
au:
	bg = Fn4246(m, l, c)
	a = m.M
	if !(0 <= bg) {
		x = l
		o = c
		p = c
		q = d
		r = 0
		s = 314
		t = j
		goto j
	}
	if bg == 0 {
		goto av
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bh + 1
aw:
	cA = *(*int32)(unsafe.Add(a, uint32(c)))
	W = l
	av = cA
ax:
	if 1073741823 < av {
		f = W
		goto s
	}
	bk = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		f = W
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = W
s:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto I
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if j == 0 {
		goto u
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto u
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	bp = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bp {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bp + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	cB = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	w = m.Env.PyObject_VectorcallMethod(m, cC, b+56, int32(-2147483646), int32(0))
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	if w != 0 {
		goto az
	}
	C = c
	D = d
	E = 315
	F = f
	goto d
av:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		f = c
		goto s
	}
	bj = bi + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	W = c
	av = bj
	goto ax
az:
	aw = Fn4233(m, d, w, 1)
	a = m.M
	if aw == 0 {
		bs = 0
		x = w
		o = c
		p = bs
		q = d
		r = bs
		s = 315
		t = f
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto K
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
K:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto L
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	X = Fn4233(m, c, f, 1)
	a = m.M
	if X != 0 {
		goto aA
	}
	bA = c
	bB = 316
aB:
	goto ao
aA:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		goto M
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bz = Fn4246(m, X, e)
	a = m.M
	if 0 <= bz {
		j = f
		c = X
		a1 = bz
		d = aw
		goto ak
	}
	bA = X
	bB = U
	goto aB
}
func Fn4307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, ai, bY, G, aj, W, ak, X, al, bZ, b0, Y, am, Z, an int32
	var H, b1, b2, b3, b4, b5, ao, aa, ab, ap, b6, aq, ar, ac, k, l int32
	var b7, b8, b9, ca, as, cb, at, au, c, cc, av, cd, ce, d, aw, cf int32
	var cg, ch, ci, ax, ay, az, aA, I, aB, cj, ad, ck, t, aC, aD, cl int32
	var cm, cn, aE, g, aF, co, ae, cp, u, aG, aH, cq, cr, cs, aI, e int32
	var ct, cu, af, ag, aJ, aK, aL, aM, aN, v, n, aO, cv, cw, o, aP int32
	var aQ, aR, aS, aT, aU, w, aV, aW, aX, aY, cx, cy, J, aZ, a0, a1 int32
	var a2, a3, a4, a5, cz, ah, cA, x, a6, a7, cB, cC, cD, a8, h, a9 int32
	var i, cE, ba, cF, cG, cH, cI, p, bb, bc, bd, q, be, bf, bg, bh int32
	var bi, cJ, cK, y, bj, bk, cL, cM, K, bl, bm, bn, bo, bp, bq, br int32
	var bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC, z, j, A, B, r int32
	var bD, bE, bF, bG, L, N, O, bH, bI, C, D, P, Q, bJ, bK, bL int32
	var bM, f, bN, s, R, bO, bP, S, bQ, bR, E, T, cN, cO, cP, U int32
	var bS, bT, V, bU, bV, bW, F int32
	var cQ int64
	_, _, _ = b3, cH, cP
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cQ
	if l3 == 0 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto n
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto P
	case 1:
		goto o
	case 2:
		goto Q
	default:
	}
R:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 13480
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 27635
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+124861, b+16)
	a = m.M
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
h:
	bW = m.G1
	Fn4121(m, bW+13464, 853, bW+3506)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 13480
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 27635
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124861, b+48)
	a = m.M
	goto d
S:
	E = k + 2
	goto b
T:
	E = k + 3
	goto b
g:
	cb = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[235])))
	au = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if av == 0 {
		goto U
	}
	cd = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	d = cd
V:
	aw = 854
	if d == 0 {
		f = aw
		goto a
	}
	cf = m.G18
	if d == cf {
		goto p
	}
	cg = m.G17
	if d == cg {
		goto p
	}
	ch = m.G5
	if d != ch {
		goto W
	}
p:
	ci = m.G18
	ay = base.B2i32(d == ci)
X:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if ay == 0 {
		goto Y
	}
	if 1073741823 < I {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
Z:
	aB = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[231])))
	ad = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[236])))
	ck = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ad, ck)
	a = m.M
	if t == 0 {
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		g = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aC + 1
	g = t
r:
	aF = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[231])))
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[237])))
	cp = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, co, ae, cp)
	a = m.M
	if u == 0 {
		goto ab
	}
	aG = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aG {
		e = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aG + 1
	e = u
s:
	ct = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cu = m.G12
	if ct == cu {
		goto ac
	}
	aN = b + 84
	v = e
	n = 0
	aO = -2147483646
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	o = Fn4130(m, v, aN, aO)
	a = m.M
	if n == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto t
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	aT = 855
	if o == 0 {
		by = aT
		goto u
	}
	aU = 0
	w = Fn4233(m, g, o, aU)
	a = m.M
	if w != 0 {
		goto ae
	}
	z = o
	j = g
	A = aU
	B = aT
	r = c
j:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		goto v
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if j == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bF {
		goto k
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bG
	if bG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
k:
	if z == 0 {
		C = A
		D = B
		goto l
	}
	L = z
	N = A
	O = B
af:
	bH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bH {
		C = N
		D = O
		goto l
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bI
	if bI != 0 {
		C = N
		D = O
		goto l
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	C = N
	D = O
l:
	if C == 0 {
		f = D
		goto a
	}
	P = C
	Q = D
ag:
	bJ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bJ {
		f = Q
		goto a
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bK
	if bK != 0 {
		f = Q
		goto a
	}
	bL = P
	bM = Q
ah:
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
	f = bM
a:
	bN = m.G1
	Fn4121(m, bN+13464, f, bN+3506)
	a = m.M
	s = 0
w:
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if R == 0 {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
m:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		F = s
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bQ {
		F = s
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bR
	if bR != 0 {
		F = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	F = s
	goto f
x:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto ai
	}
	aa = l2
	ab = b + 72 + l2<<2
	ap = ao
aj:
	b6 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if b6 == 0 {
		E = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto aj
	}
	ac = aq
ai:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = ac
	l = b + 72 + ac<<2
ak:
	b7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if b7 == 0 {
		E = k
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if b8 != 0 {
		goto al
	}
	E = k + 1
	goto b
P:
	b4 = m.G1
	b5 = Fn4214(m, l3, aj, b+80, b+72, l2, G, b4+13480)
	a = m.M
	if b5 < 0 {
		goto d
	}
	goto x
n:
	if l2 != 2 {
		goto R
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto g
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bZ = m.G1
	b0 = Fn4214(m, l3, aj, b+80, b+72, l2, G, bZ+13480)
	a = m.M
	if b0 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto x
Q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto o
al:
	b9 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if b9 == 0 {
		goto S
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if ca == 0 {
		goto T
	}
	as = k + 4
	if as != 2 {
		k = as
		l = l + 16
		goto ak
	}
	goto g
U:
	ce = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	d = ce
	goto V
y:
	z = bA
	j = bB
	A = 0
	B = bC
	r = c
	goto j
z:
	bz = 0
	bA = bz
	bB = bz
	bC = 855
	goto y
u:
	bA = 0
	bB = g
	bC = by
	goto y
A:
	by = 855
	goto u
B:
	P = c
	Q = 857
	goto ag
aq:
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		f = aw
		goto a
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	bx = 854
	if bw != 0 {
		f = bx
		goto a
	}
	bL = d
	bM = bx
	goto ah
W:
	ax = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ax < 0 {
		goto aq
	}
	ay = ax
	goto X
c:
	bs = m.G5
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < bt {
		s = bs
		goto w
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = bt + 1
	s = bu
	goto w
C:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	goto c
Y:
	if 1073741823 < I {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = I + 1
ar:
	a5 = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[231])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[239])))
	cA = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, cz, ah, cA)
	a = m.M
	if x == 0 {
		goto as
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		h = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a6 + 1
	h = x
D:
	a9 = 857
	i = m.Env.PyObject_Repr(m, au)
	a = m.M
	if i != 0 {
		goto at
	}
	be = 0
au:
	z = 0
	j = be
	A = c
	B = a9
	r = h
	goto j
aa:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto av
	}
	cl = m.G22
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aD, cm)
	a = m.M
	if cn == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
av:
	aE = Fn4134(m, ad)
	a = m.M
	if aE == 0 {
		goto z
	}
	g = aE
	goto r
ab:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto aw
	}
	cq = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, aH, cr)
	a = m.M
	if cs == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	aI = Fn4134(m, ae)
	a = m.M
	if aI == 0 {
		goto A
	}
	e = aI
	goto s
ac:
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aJ {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aJ + 1
ax:
	aK = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aK {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aK + 1
ay:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	aN = b + 80
	v = af
	n = ag
	aO = 3
	goto ad
ae:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		goto G
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = w
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	J = m.Env.PyObject_VectorcallMethod(m, cy, b+80, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto H
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto I
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if J == 0 {
		f = 855
		goto a
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a4
	if a4 == 0 {
		br = J
		goto C
	}
	goto c
as:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto az
	}
	cB = m.G22
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_GivenExceptionMatches(m, a7, cC)
	a = m.M
	if cD == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	a8 = Fn4134(m, ah)
	a = m.M
	if a8 == 0 {
		goto B
	}
	h = a8
	goto D
aA:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto K
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
K:
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[241])))
	y = m.Env.PyNumber_Add(m, q, cK)
	a = m.M
	if y != 0 {
		goto aB
	}
	L = q
	N = c
	O = 857
	goto af
at:
	cE = m.G5
	if i != cE {
		goto aC
	}
	ba = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 67157
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, ba+125025, b)
	a = m.M
	cI = m.G5
	bb = cI
aD:
	z = bb
	j = 0
	A = c
	B = a9
	r = h
	goto j
aE:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto L
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
L:
	q = m.Env.PyNumber_Add(m, h, p)
	a = m.M
	if q != 0 {
		goto aA
	}
	be = p
	goto au
aC:
	p = m.Env.PyUnicode_AsASCIIString(m, i)
	a = m.M
	if p != 0 {
		goto aE
	}
	bb = i
	goto aD
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto M
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	K = m.Env.PyObject_VectorcallMethod(m, cM, b+80, int32(-2147483646), int32(0))
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		goto N
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	if bm != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto O
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
O:
	if K == 0 {
		f = 857
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto c
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto c
	}
	br = K
	goto C
}
func Fn4368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bO, b, bP, R, S, ag, bQ, bR, n, H, bS, bT, bU, I, ah int32
	var c, ai, bV, T, bW, r, aj, J, bX, bY, bZ, ak, al, am, b0, b1 int32
	var b2, an, f, ao, ap, b3, b4, aq, s, ar, as, b5, b6, U, V, at int32
	var au, av, aw, ax, t, q, ay, b7, b8, d, az, aA, aB, aC, aD, aE int32
	var aF, b9, ca, aG, cb, W, aH, aI, X, cc, cd, ce, cf, aJ, aK, aL int32
	var cg, ch, ci, aM, Y, aN, Z, aO, u, aP, aQ, e, aR, aS, aT, cj int32
	var aU, v, ck, cl, aV, aW, aX, aY, aZ, a0, cm, a1, cn, co, cp, a2 int32
	var K, w, a3, a4, a5, a6, a7, h, a8, cq, cr, a9, x, cs, ct, i int32
	var cu, cv, aa, ab, ba, bb, bc, bd, y, ac, be, bf, cw, cx, z, bg int32
	var bh, A, ad, bi, bj, bk, cy, cz, bl, B, bm, bn, bo, cA, cB, g int32
	var bp, bq, cC, cD, br, L, bs, cE, cF, cG, cH, bt, N, bu, bv, bw int32
	var bx, by, bz, bA, bB, C, O, ae, P, bC, bD, bE, bF, j, k, bG int32
	var D, E, F, bH, bI, o, p, bJ, bK, l, Q, bL, bM, bN, G int32
	var cI int64
	_, _, _, _, _ = bU, bZ, cf, ci, cp
	af = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = af
	bP = m.G1
	cI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cI
	if l3 == af {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 55013
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 125320
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, J+124861, b+48)
	a = m.M
b:
	bN = m.G1
	Fn4121(m, bN+54995, 1474, bN+3506)
	a = m.M
	G = 0
f:
	m.G0 = b + 128
	return G
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		G = l
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bL {
		G = l
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bM
	if bM != 0 {
		G = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = l
	goto f
g:
	if p == 0 {
		l = o
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		l = o
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		l = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	l = o
	goto c
i:
	bH = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bH {
		o = E
		p = F
		goto g
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bI
	if bI != 0 {
		o = E
		p = F
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	o = E
	p = F
	goto g
a:
	bG = m.G1
	Fn4121(m, bG+54995, j, bG+3506)
	a = m.M
	D = h
	E = a8
	F = k
	goto i
j:
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		goto r
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
r:
	bE = m.G1
	Fn4121(m, bE+54995, ae, bE+3506)
	a = m.M
	bF = 0
	if O != 0 {
		D = O
		E = bF
		F = P
		goto i
	}
	o = bF
	p = P
	goto g
d:
	a8 = 0
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[224])))
	a9 = Fn4239(m, h, cr)
	a = m.M
	if a8 <= a9 {
		goto O
	}
	j = 1477
	k = 0
	goto a
s:
	l = 0
	goto c
t:
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		goto u
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a4
	if a4 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	if w == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	a7 = m.G1
	Fn4121(m, a7+54995, 1476, a7+3506)
	a = m.M
	goto s
e:
	a2 = m.G1
	Fn4121(m, a2+54995, 1476, a2+3506)
	a = m.M
	goto s
l:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
P:
	ap = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	aq = 0
	s = m.Env.PyObject_VectorcallMethod(m, b4, b+112, int32(-2147483646), aq)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if s == 0 {
		K = f
		w = aq
		goto t
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b6 = m.G12
	if b5 == b6 {
		goto Q
	}
	ax = b + 116
	t = f
	q = 0
	ay = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = s
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	d = Fn4130(m, t, ax, ay)
	a = m.M
	if q == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if d == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = m.G13
	if aF == b9 {
		goto S
	}
	ca = m.G14
	if aF != ca {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG != 1 {
		X = aG
		goto y
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(cb)))
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if aH <= 1073741823 {
		Z = W
		aO = aH
		goto z
	}
	u = W
A:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		h = u
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ == 0 {
		aX = d
		aY = u
		goto B
	}
	h = u
	goto d
U:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto V
	}
	b0 = m.G22
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, am, b1)
	a = m.M
	if b2 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	an = Fn4134(m, T)
	a = m.M
	if an == 0 {
		goto e
	}
	f = an
	goto l
W:
	if n == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	ai = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[231])))
	T = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[243])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if r == 0 {
		goto U
	}
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aj {
		f = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aj + 1
	f = r
	goto l
p:
	if l2 != 1 {
		goto N
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	c = I
	goto n
q:
	bQ = m.G1
	bR = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, R, bQ+55013)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bR < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto n
	}
	if n != 0 {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 55013
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 125320
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+124861, b+80)
	a = m.M
	goto b
M:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	goto q
Q:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
Z:
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
aa:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	ax = b + 112
	t = U
	q = V
	ay = 3
	goto R
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto D
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a0
	if a0 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	cm = Fn4263(m)
	a = m.M
	if cm != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 27635
	cn = m.G9
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, a1+53039, b+32)
	a = m.M
	goto e
B:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	h = aY
	goto d
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cj)+112))
	v = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if v == 0 {
		goto ab
	}
	ck = m.T0[aU].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	cl = Fn4268(m, ck, 1)
	a = m.M
	if cl < 0 {
		K = v
		w = e
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		h = v
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		h = v
		goto d
	}
	aX = e
	aY = v
	goto B
F:
	aR = 0
	C = d
	O = aR
	ae = 1476
	P = aR
	goto j
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	goto F
z:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
	u = Z
	goto A
ad:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aN {
		u = Y
		goto A
	}
	Z = Y
	aO = aN
	goto z
y:
	if X < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	cc = m.G1
	cd = m.G9
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, cc+124945, b)
	a = m.M
	goto F
S:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aI == 1 {
		goto ad
	}
	X = aI
	goto y
ae:
	aJ = 0
	if X < aJ {
		aM = aJ
		goto af
	}
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aK
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 27635
	cg = m.G9
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aL+53039, b+16)
	a = m.M
	aM = aK
af:
	C = d
	O = aM
	ae = 1476
	P = 0
	goto j
O:
	if a9 == 0 {
		goto ag
	}
	x = 1478
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[227])))
	i = Fn4118(m, ct)
	a = m.M
	if i != 0 {
		goto ah
	}
	j = x
	k = 0
	goto a
ag:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bk + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bl = 0
	B = m.Env.PyObject_VectorcallMethod(m, cz, b+112, int32(-2147483646), bl)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto G
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if B != 0 {
		goto aj
	}
	j = 1479
	k = bl
	goto a
ah:
	cu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cv = m.G12
	if cu == cv {
		goto ak
	}
	y = i
	ac = 0
	be = b + 116
	bf = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ac
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	z = Fn4130(m, y, be, bf)
	a = m.M
	Fn4106(m, ac)
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto H
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
H:
	A = 0
	if z == A {
		j = x
		k = A
		goto a
	}
	ad = 0
	Fn4169(m, z, ad, ad, ad)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		j = x
		k = A
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		j = x
		k = A
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = x
	k = A
	goto a
ak:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ba {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ba + 1
am:
	bb = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bb {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bb + 1
an:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	y = aa
	ac = ab
	be = b + 112
	bf = 2
	goto al
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bo + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = B
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	g = m.Env.PyObject_VectorcallMethod(m, cB, b+112, int32(-2147483646), int32(0))
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if g == 0 {
		j = 1480
		k = B
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = m.G14
	if cC != cD {
		goto ap
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if br <= L {
		goto K
	}
	if L <= br>>1 {
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bs {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bs + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L + 1
	cE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cE+L<<2))) = g
h:
	bw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bw {
		goto L
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bx
	if bx != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
L:
	by = m.G5
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < bz {
		bB = by
		goto ar
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz + 1
	bB = bA
ar:
	D = h
	E = bB
	F = B
	goto i
o:
	C = g
	O = h
	ae = 1480
	P = B
	goto j
ap:
	cG = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bt = 0
	N = m.Env.PyObject_VectorcallMethod(m, cH, b+112, int32(-2147483646), bt)
	a = m.M
	if N == bt {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto h
K:
	cF = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= cF {
		goto h
	}
	goto o
	goto o
}
func Fn6005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ay, bK, F, az, aa, aA, ab, aB, bL, bM, ac, aC, ad, aD int32
	var G, bN, bO, bP, bQ, bR, aE, ae, af, aF, bS, aG, aH, ag, s, t int32
	var bT, bU, bV, bW, aI, H, I, aJ, bX, bY, bZ, c, aK, b0, j, ah int32
	var b1, b2, b3, aL, aM, v, ai, b4, b5, e, k, aN, b6, b7, b8, aj int32
	var b9, aO, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, aP int32
	var f, l, ak, cm, aQ, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, x, cz, J, g, cA, aR, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, K, al, am, an, aS, aT, cM, aU, cN, aV, cO, cP, d, ao int32
	var L, cQ, y, cR, cS, ap, cT, cU, cV, h, aW, aX, aY, cW, cX, cY int32
	var cZ, c0, aq, aZ, a0, a1, c1, z, a2, a3, a4, c2, c3, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, i, N, c4, c5, c6, c7, bd, O, c8, c9, da int32
	var be, ar, as, at, bf, A, bg, bh, bi, bj, bk, bl, db, dc, au, av int32
	var bm, bn, bo, bp, aw, bq, br, B, C, bs, bt, bu, bv, u, bw, bx int32
	var n, o, P, Q, R, S, T, U, V, by, ax, bz, p, q, bA, bB int32
	var r, W, bC, bD, D, X, dd, de, df, Y, bE, bF, Z, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _, _ = bP, bZ, b8, df
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	dg = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 45427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+124861, b+32)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	bI = m.G1
	Fn5700(m, bI+45365, 650, bI+3818)
	a = m.M
	E = 0
f:
	m.G0 = b + 144
	return E
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 45427
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 27635
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, X+124861, b+64)
	a = m.M
	goto d
J:
	D = s + 2
	goto b
K:
	D = s + 3
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if I != 0 {
		goto L
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 45115
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aJ+62705, b)
	a = m.M
	n = 0
	o = 651
a:
	P = 0
	Q = n
	R = P
	S = P
	T = P
	U = o
	V = P
m:
	Fn5650(m, R)
	a = m.M
	Fn5650(m, V)
	a = m.M
	Fn5650(m, Q)
	a = m.M
	Fn5650(m, T)
	a = m.M
	Fn5650(m, S)
	a = m.M
	by = m.G1
	Fn5700(m, by+45365, U, by+3818)
	a = m.M
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == ax {
		r = ax
		goto n
	}
	p = ax
	q = bz
h:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		r = p
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		r = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		E = r
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		E = r
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		E = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = r
	goto f
s:
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto M
	}
	ae = l2
	af = b + 96 + l2<<2
	aF = aE
N:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if bS == 0 {
		D = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto N
	}
	ag = aG
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ag
	t = b + 96 + ag<<2
O:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if bT == 0 {
		D = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bU != 0 {
		goto P
	}
	D = s + 1
	goto b
G:
	bQ = m.G1
	bR = Fn5903(m, l3, az, b+112, b+96, l2, F, bQ+45427)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto s
q:
	if l2 != 2 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bL = m.G1
	bM = Fn5903(m, l3, az, b+112, b+96, l2, F, bL+45427)
	a = m.M
	if bM < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bV == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bW == 0 {
		goto K
	}
	aI = s + 4
	if aI != 2 {
		s = aI
		t = t + 16
		goto O
	}
	goto g
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		j = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	j = b0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if b3&268435456 != 0 {
		goto i
	}
	v = 652
	ai = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[252])))
	e = Fn5681(m, b5)
	a = m.M
	if e != 0 {
		goto W
	}
	aW = 0
	aX = ai
	aY = v
X:
	a8 = aW
	a9 = aX
	ba = 0
	bb = aY
Y:
	bc = 0
	Q = a8
	R = a9
	S = bc
	T = ba
	U = bb
	V = bc
	goto m
o:
	N = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	O = 7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 25
	as = 31
	at = 2
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn5912(m, b+112, O, c8+c9+da+81, be<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(be)>>(uint(at)%32))&O|(bd<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bd)>>(uint(at)%32))&O)|(bf<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bf)>>(uint(at)%32))&O))
	a = m.M
	if A != 0 {
		goto Z
	}
	Q = f
	R = ai
	S = i
	T = g
	U = 653
	V = e
	goto m
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if z == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a4 {
		p = c
		q = c
		goto h
	}
	a7 = a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
	p = c
	q = c
	goto h
ac:
	c1 = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(c1 != 0)
	goto c
ad:
	cW = m.G18
	if h == cW {
		goto v
	}
	cX = m.G17
	if h == cX {
		goto v
	}
	cY = m.G5
	if h != cY {
		goto ae
	}
v:
	cZ = m.G18
	aq = base.B2i32(h == cZ)
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a1 = 0
	if a1 <= aq {
		z = aq
		goto c
	}
	a8 = 0
	a9 = d
	ba = a1
	bb = ao
	goto Y
i:
	cM = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[257])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aV == 0 {
		goto ag
	}
	cO = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ah, aU)
	a = m.M
	d = cO
ah:
	ao = 655
	L = 0
	if d == L {
		n = L
		o = ao
		goto a
	}
	cQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[258])))
	cR = m.G5
	if y != cR {
		goto ai
	}
	cS = m.G5
	if d != cS {
		goto j
	}
	z = 1
	goto c
V:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
W:
	k = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if k != 0 {
		goto aj
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 45115
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aN+62705, b+16)
	a = m.M
ak:
	aP = 0
	al = aP
	am = aP
	an = 653
x:
	Q = al
	R = ai
	S = 0
	T = am
	U = an
	V = e
	goto m
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G27
	if ak != cm {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ <= 1073741823 {
		goto am
	}
	J = l
	g = l
an:
	cA = m.G27
	if J != cA {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		i = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	i = c
	goto o
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = m.G27
	if aj != b9 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+12))
	w = ca
p:
	if w != 0 {
		f = w
		goto y
	}
	goto ak
ap:
	cb = m.G26
	if aj == cb {
		cc = m.G26
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ce
		goto p
	}
	cf = m.G10
	if aj == cf {
		cg = m.G10
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ci
		goto p
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[259])))
	cl = m.Env.PyObject_Format(m, k, ck)
	a = m.M
	w = cl
	goto p
k:
	if x != 0 {
		goto aq
	}
	al = f
	am = 0
	an = 653
	goto x
al:
	co = m.G26
	if ak != co {
		goto ar
	}
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	x = cr
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = cn
	goto k
ar:
	cs = m.G10
	if ak == cs {
		ct = m.G10
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		x = cv
		goto k
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[259])))
	cy = m.Env.PyObject_Format(m, l, cx)
	a = m.M
	x = cy
	goto k
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = cz
	g = x
	goto an
ao:
	cB = m.G26
	if J != cB {
		goto as
	}
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = cE
z:
	if K != 0 {
		i = K
		goto o
	}
	al = f
	am = g
	an = 653
	goto x
as:
	cF = m.G10
	if J == cF {
		cG = m.G10
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = cI
		goto z
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[259])))
	cL = m.Env.PyObject_Format(m, c, cK)
	a = m.M
	K = cL
	goto z
ag:
	cP = m.Env.PyObject_GetAttr(m, ah, aU)
	a = m.M
	d = cP
	goto ah
j:
	h = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if h != 0 {
		goto ad
	}
	aW = L
	aX = d
	aY = ao
	goto X
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G10
	if ap == cT {
		goto j
	}
	cU = m.G26
	if ap != cU {
		goto at
	}
	if d != y {
		goto j
	}
	z = 1
	goto c
at:
	cV = m.G27
	if ap != cV {
		goto j
	}
	if d != y {
		goto ac
	}
	z = 1
	goto c
ae:
	c0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aq = c0
	goto af
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G27
	if c2 != c3 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a5 {
		p = c
		q = c
		goto h
	}
	a7 = a5
	goto ab
au:
	a6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if a6 != 0 {
		p = a6
		q = c
		goto h
	}
	n = L
	o = 657
	goto a
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G12
	if db == dc {
		goto av
	}
	aw = 0
	bq = b + 108
	br = -2147483647
	B = e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	C = Fn5687(m, B, bq, br)
	a = m.M
	Fn5650(m, aw)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C != 0 {
		goto ax
	}
	n = 0
	o = v
	goto a
av:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aw = av
	bq = b + 104
	br = 2
	B = au
	goto aw
ax:
	u = 0
	Fn5735(m, C, u, u, u)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		n = u
		o = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		n = u
		o = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = u
	o = v
	goto a
}
func Fn6016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, ay, bK, F, az, aa, aA, ab, aB, bL, bM, ac, aC, ad, aD int32
	var G, bN, bO, bP, bQ, bR, aE, ae, af, aF, bS, aG, aH, ag, s, t int32
	var bT, bU, bV, bW, aI, H, I, aJ, bX, bY, bZ, c, aK, b0, j, ah int32
	var b1, b2, b3, aL, aM, v, ai, b4, b5, e, k, aN, b6, b7, b8, aj int32
	var b9, aO, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, w, aP int32
	var f, l, ak, cm, aQ, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, x, cz, J, g, cA, aR, cB, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK, cL, K, al, am, an, aS, aT, cM, aU, cN, aV, cO, cP, d, ao int32
	var L, cQ, y, cR, cS, ap, cT, cU, cV, h, aW, aX, aY, cW, cX, cY int32
	var cZ, c0, aq, aZ, a0, a1, c1, z, a2, a3, a4, c2, c3, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, i, N, c4, c5, c6, c7, bd, O, c8, c9, da int32
	var be, ar, as, at, bf, A, bg, bh, bi, bj, bk, bl, db, dc, au, av int32
	var bm, bn, bo, bp, aw, bq, br, B, C, bs, bt, bu, bv, u, bw, bx int32
	var n, o, P, Q, R, S, T, U, V, by, ax, bz, p, q, bA, bB int32
	var r, W, bC, bD, D, X, dd, de, df, Y, bE, bF, Z, bG, bH, bI int32
	var E int32
	var dg int64
	_, _, _, _ = bP, bZ, b8, df
	bJ = m.G0
	b = bJ - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	ay = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bK
	dg = *(*int64)(unsafe.Add(a, uint32(ay)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = dg
	if l3 == 0 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto q
	}
	az = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto r
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 53530
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, G+124861, b+32)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bG {
		goto l
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bH
	if bH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
l:
	bI = m.G1
	Fn5700(m, bI+53466, 700, bI+3818)
	a = m.M
	E = 0
f:
	m.G0 = b + 144
	return E
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if Y == 0 {
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bE {
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bF
	if bF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X + 53530
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X + 27635
	dd = m.G15
	de = *(*int32)(unsafe.Add(a, uint32(dd)))
	df = m.Env.PyErr_Format(m, de, X+124861, b+64)
	a = m.M
	goto d
J:
	D = s + 2
	goto b
K:
	D = s + 3
	goto b
g:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if I != 0 {
		goto L
	}
	aJ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aJ + 45115
	bX = m.G11
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, aJ+62705, b)
	a = m.M
	n = 0
	o = 701
a:
	P = 0
	Q = n
	R = P
	S = P
	T = P
	U = o
	V = P
m:
	Fn5650(m, R)
	a = m.M
	Fn5650(m, V)
	a = m.M
	Fn5650(m, Q)
	a = m.M
	Fn5650(m, T)
	a = m.M
	Fn5650(m, S)
	a = m.M
	by = m.G1
	Fn5700(m, by+53466, U, by+3818)
	a = m.M
	ax = 0
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bz == ax {
		r = ax
		goto n
	}
	p = ax
	q = bz
h:
	bA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bA {
		r = p
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bB
	if bB != 0 {
		r = p
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = p
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if W == 0 {
		E = r
		goto f
	}
	bC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bC {
		E = r
		goto f
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bD
	if bD != 0 {
		E = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = r
	goto f
s:
	aE = (2 - l2) & 3
	if aE == 0 {
		ag = l2
		goto M
	}
	ae = l2
	af = b + 96 + l2<<2
	aF = aE
N:
	bS = *(*int32)(unsafe.Add(a, uint32(af)))
	if bS == 0 {
		D = ae
		goto b
	}
	aG = ae + 1
	aH = aF + -1
	if aH != 0 {
		ae = aG
		af = af + 4
		aF = aH
		goto N
	}
	ag = aG
M:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ag
	t = b + 96 + ag<<2
O:
	bT = *(*int32)(unsafe.Add(a, uint32(t)))
	if bT == 0 {
		D = s
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bU != 0 {
		goto P
	}
	D = s + 1
	goto b
G:
	bQ = m.G1
	bR = Fn5903(m, l3, az, b+112, b+96, l2, F, bQ+53530)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto s
q:
	if l2 != 2 {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aD {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aD + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	goto g
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	bL = m.G1
	bM = Fn5903(m, l3, az, b+112, b+96, l2, F, bL+53530)
	a = m.M
	if bM < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
H:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	goto r
P:
	bV = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bV == 0 {
		goto J
	}
	bW = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bW == 0 {
		goto K
	}
	aI = s + 4
	if aI != 2 {
		s = aI
		t = t + 16
		goto O
	}
	goto g
L:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		j = I
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aK + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(H)+16))
	j = b0
U:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	b1 = m.Env.PyObject_IsInstance(m, c, j)
	a = m.M
	if b1 != 0 {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+84))
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if b3&268435456 != 0 {
		goto i
	}
	v = 702
	ai = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[252])))
	e = Fn5681(m, b5)
	a = m.M
	if e != 0 {
		goto W
	}
	aW = 0
	aX = ai
	aY = v
X:
	a8 = aW
	a9 = aX
	ba = 0
	bb = aY
Y:
	bc = 0
	Q = a8
	R = a9
	S = bc
	T = ba
	U = bb
	V = bc
	goto m
o:
	N = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c4
	c5 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = c5
	c6 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[256])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = c7
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bd = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	O = 7
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	da = *(*int32)(unsafe.Add(a, uint32(i)+8))
	be = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ar = 25
	as = 31
	at = 2
	bf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	A = Fn5912(m, b+112, O, c8+c9+da+81, be<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(be)>>(uint(at)%32))&O|(bd<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bd)>>(uint(at)%32))&O)|(bf<<(uint(ar)%32)>>(uint(as)%32)+int32(uint32(bf)>>(uint(at)%32))&O))
	a = m.M
	if A != 0 {
		goto Z
	}
	Q = f
	R = ai
	S = i
	T = g
	U = 703
	V = e
	goto m
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto u
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if z == 0 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a4 {
		p = c
		q = c
		goto h
	}
	a7 = a4
ab:
	*(*int32)(unsafe.Add(a, uint32(c))) = a7 + 1
	p = c
	q = c
	goto h
ac:
	c1 = m.Env.PyUnicode_Equal(m, d, y)
	a = m.M
	z = base.B2i32(c1 != 0)
	goto c
ad:
	cW = m.G18
	if h == cW {
		goto v
	}
	cX = m.G17
	if h == cX {
		goto v
	}
	cY = m.G5
	if h != cY {
		goto ae
	}
v:
	cZ = m.G18
	aq = base.B2i32(h == cZ)
af:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto w
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	a1 = 0
	if a1 <= aq {
		z = aq
		goto c
	}
	a8 = 0
	a9 = d
	ba = a1
	bb = ao
	goto Y
i:
	cM = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[257])))
	cN = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cN)+72))
	if aV == 0 {
		goto ag
	}
	cO = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, ah, aU)
	a = m.M
	d = cO
ah:
	ao = 705
	L = 0
	if d == L {
		n = L
		o = ao
		goto a
	}
	cQ = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(cQ)+uint32(_consts[258])))
	cR = m.G5
	if y != cR {
		goto ai
	}
	cS = m.G5
	if d != cS {
		goto j
	}
	z = 1
	goto c
V:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto i
W:
	k = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if k != 0 {
		goto aj
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aN + 45115
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aN+62705, b+16)
	a = m.M
ak:
	aP = 0
	al = aP
	am = aP
	an = 703
x:
	Q = al
	R = ai
	S = 0
	T = am
	U = an
	V = e
	goto m
y:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cm = m.G27
	if ak != cm {
		goto al
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if aQ <= 1073741823 {
		goto am
	}
	J = l
	g = l
an:
	cA = m.G27
	if J != cA {
		goto ao
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		i = c
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	i = c
	goto o
aj:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b9 = m.G27
	if aj != b9 {
		goto ap
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		f = k
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aO + 1
	ca = *(*int32)(unsafe.Add(a, uint32(H)+16))
	w = ca
p:
	if w != 0 {
		f = w
		goto y
	}
	goto ak
ap:
	cb = m.G26
	if aj == cb {
		cc = m.G26
		cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
		ce = m.T0[cd].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ce
		goto p
	}
	cf = m.G10
	if aj == cf {
		cg = m.G10
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, k)
		a = m.M
		w = ci
		goto p
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[259])))
	cl = m.Env.PyObject_Format(m, k, ck)
	a = m.M
	w = cl
	goto p
k:
	if x != 0 {
		goto aq
	}
	al = f
	am = 0
	an = 703
	goto x
al:
	co = m.G26
	if ak != co {
		goto ar
	}
	cp = m.G26
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
	cr = m.T0[cq].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	x = cr
	goto k
am:
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = cn
	goto k
ar:
	cs = m.G10
	if ak == cs {
		ct = m.G10
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, l)
		a = m.M
		x = cv
		goto k
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[259])))
	cy = m.Env.PyObject_Format(m, l, cx)
	a = m.M
	x = cy
	goto k
aq:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = cz
	g = x
	goto an
ao:
	cB = m.G26
	if J != cB {
		goto as
	}
	cC = m.G26
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
	cE = m.T0[cD].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	K = cE
z:
	if K != 0 {
		i = K
		goto o
	}
	al = f
	am = g
	an = 703
	goto x
as:
	cF = m.G10
	if J == cF {
		cG = m.G10
		cH = *(*int32)(unsafe.Add(a, uint32(cG)+44))
		cI = m.T0[cH].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		K = cI
		goto z
	}
	cJ = m.G1
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[259])))
	cL = m.Env.PyObject_Format(m, c, cK)
	a = m.M
	K = cL
	goto z
ag:
	cP = m.Env.PyObject_GetAttr(m, ah, aU)
	a = m.M
	d = cP
	goto ah
j:
	h = m.Env.PyObject_RichCompare(m, d, y, int32(2))
	a = m.M
	if h != 0 {
		goto ad
	}
	aW = L
	aX = d
	aY = ao
	goto X
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cT = m.G10
	if ap == cT {
		goto j
	}
	cU = m.G26
	if ap != cU {
		goto at
	}
	if d != y {
		goto j
	}
	z = 1
	goto c
at:
	cV = m.G27
	if ap != cV {
		goto j
	}
	if d != y {
		goto ac
	}
	z = 1
	goto c
ae:
	c0 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aq = c0
	goto af
aa:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c3 = m.G27
	if c2 != c3 {
		goto au
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= a5 {
		p = c
		q = c
		goto h
	}
	a7 = a5
	goto ab
au:
	a6 = m.Env.PyObject_Str(m, c)
	a = m.M
	if a6 != 0 {
		p = a6
		q = c
		goto h
	}
	n = L
	o = 707
	goto a
Z:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto B
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	bk = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bk {
		goto C
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bl
	if bl != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	db = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dc = m.G12
	if db == dc {
		goto av
	}
	aw = 0
	bq = b + 108
	br = -2147483647
	B = e
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aw
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	C = Fn5687(m, B, bq, br)
	a = m.M
	Fn5650(m, aw)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto D
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto E
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
E:
	if C != 0 {
		goto ax
	}
	n = 0
	o = v
	goto a
av:
	au = *(*int32)(unsafe.Add(a, uint32(e)+8))
	av = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < bm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = bm + 1
ay:
	bn = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < bn {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = bn + 1
az:
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bo {
		goto F
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bp
	if bp != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	aw = av
	bq = b + 104
	br = 2
	B = au
	goto aw
ax:
	u = 0
	Fn5735(m, C, u, u, u)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		n = u
		o = v
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		n = u
		o = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	n = u
	o = v
	goto a
}
func Fn6690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, b4, b, b5, af, ag, au, ah, b6, b7, s, U, b8, b9, ca, V int32
	var av, t, aw, cb, ai, cc, H, ax, W, cd, ce, cf, ay, az, aA, cg int32
	var ch, ci, aB, k, cj, ck, aj, ak, aC, aD, aE, aF, aG, C, I, aH int32
	var al, h, aI, aJ, aK, aL, aM, f, am, X, i, aN, l, aO, cl, cm int32
	var aP, aQ, Y, cn, aR, aS, aT, d, an, e, g, co, cp, aU, cq, ao int32
	var aV, ap, aW, aq, aX, ar, aY, aZ, cr, cs, ct, a0, a1, J, a2, a3 int32
	var a4, D, c, a5, a6, K, cu, Z, q, cv, cw, cx, a7, a8, j, a9 int32
	var ba, bb, bc, cy, cz, E, bd, as, be, bf, bg, cA, aa, bh, bi, bj int32
	var bk, bl, cB, bm, cC, bn, cD, cE, u, bo, cF, ab, bp, bq, br, bs int32
	var cG, bt, cH, bu, cI, cJ, v, bv, cK, ac, bw, bx, by, bz, bA, ad int32
	var bB, bC, bD, bE, bF, bG, bH, F, r, n, o, G, p, bI, bJ, bK int32
	var bL, bM, bN, bO, bP, L, w, x, y, z, A, B, bQ, N, O, P int32
	var Q, R, S, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0, ae, b1, b2 int32
	var b3, T int32
	var cL int64
	_, _ = ca, cf
	at = 0
	b4 = m.G0
	b = b4 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	b5 = m.G1
	cL = *(*int64)(unsafe.Add(a, uint32(b5)+uint32(_consts[262])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cL
	if l3 == at {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af < 0 {
		goto b
	}
	if af == 0 {
		goto v
	}
	switch l2 {
	case 0:
		goto w
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = W + 75088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W + 125320
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, W+124861, b)
	a = m.M
b:
	b3 = m.G1
	Fn6546(m, b3+75034, 308, b3+2985)
	a = m.M
	T = 0
e:
	m.G0 = b + 64
	return T
x:
	if P == 0 {
		goto h
	}
	bR = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bR {
		goto h
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bS
	if bS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
h:
	if Q == 0 {
		goto i
	}
	bT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bT {
		goto i
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bU
	if bU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	if S == 0 {
		goto j
	}
	bV = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bV {
		goto j
	}
	bW = bV + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bW
	if bW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	if R == 0 {
		goto k
	}
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bX {
		goto k
	}
	bY = bX + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bY
	if bY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
k:
	if N == 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bZ {
		goto l
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = b0
	if b0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ae == 0 {
		T = O
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < b1 {
		T = O
		goto e
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = b2
	if b2 != 0 {
		T = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	T = O
	goto e
a:
	bQ = m.G1
	Fn6546(m, bQ+75034, x, bQ+2985)
	a = m.M
	N = w
	O = 0
	P = y
	Q = z
	R = A
	S = B
	goto x
m:
	L = 0
	w = L
	x = 310
	y = L
	z = L
	A = L
	B = L
	goto a
n:
	cj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ck = m.G12
	if cj == ck {
		goto O
	}
	aG = b + 60
	C = 0
	I = k
	aH = -2147483648
P:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	h = Fn6537(m, I, aG, aH, al)
	a = m.M
	if C == al {
		goto o
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
y:
	if h == 0 {
		goto m
	}
	aM = 0
	f = m.Env.PySet_New(m, aM)
	a = m.M
	if f != 0 {
		goto Q
	}
	am = 0
	w = aM
	x = 312
	y = h
	z = am
	A = am
	B = am
	goto a
R:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto S
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aA, ch)
	a = m.M
	if ci == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	aB = Fn6549(m, ai)
	a = m.M
	if aB == 0 {
		goto m
	}
	k = aB
	goto n
T:
	if s == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
p:
	aw = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[263])))
	ai = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[264])))
	cc = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, cb, ai, cc)
	a = m.M
	if H == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ax {
		k = H
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ax + 1
	k = H
	goto n
v:
	if l2 != 1 {
		goto N
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = V
	t = V
	goto p
w:
	ah = 0
	b6 = m.G1
	b7 = Fn6648(m, l3, l1+l2<<2, b+56, ah, b+52, l2, af, b6+75088, ah)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b7 < ah {
		goto T
	}
	if l2 != 0 {
		t = s
		goto p
	}
	if s != 0 {
		t = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 75088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 125320
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, U+124861, b+32)
	a = m.M
	goto b
M:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ag
	goto w
O:
	aj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aD {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aD + 1
X:
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	aG = b + 56
	C = ak
	I = aj
	aH = 1
	goto P
Q:
	X = 0
	i = m.Env.PySet_New(m, X)
	a = m.M
	if i == 0 {
		aN = 0
		w = X
		x = 313
		y = h
		z = f
		A = aN
		B = aN
		goto a
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l == 0 {
		w = X
		x = 314
		y = h
		z = f
		A = 0
		B = i
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cl = m.G14
	if aO == cl {
		goto Y
	}
	cm = m.G13
	if aO != cm {
		goto Z
	}
Y:
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		aQ = 0
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aP + 1
	aQ = 0
aa:
	aT = aQ
	d = t
	an = 0
ab:
	e = 0
	g = aT
c:
	if an != 0 {
		goto ac
	}
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G14
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if co != cp {
		goto ad
	}
	if aU <= g {
		goto f
	}
	cq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(cq+g<<2)))
	aV = *(*int32)(unsafe.Add(a, uint32(ao)))
	if aV < 1073741824 {
		aq = ao
		aX = aV
		goto A
	}
	ar = ao
B:
	D = g + 1
	c = ar
ae:
	if e == 0 {
		goto q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto q
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	K = 0
	cu = m.Env.PyObject_IsSubclass(m, c, h)
	a = m.M
	switch cu + 1 {
	case 0:
		F = c
		r = d
		n = K
		o = K
		G = 316
		p = K
		goto d
	case 1:
		e = c
		g = D
		goto c
	default:
	}
	if c == h {
		e = c
		g = D
		goto c
	}
	Z = 318
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		ad = Z
		goto g
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[265])))
	cx = m.Env.PyObject_GetOptionalAttr(m, c, cw, b+56)
	a = m.M
	if cx != 0 {
		goto af
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a7 + 1
ag:
	j = q
ah:
	a9 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
ai:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[266])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	E = m.Env.PyObject_VectorcallMethod(m, cz, b+56, int32(-2147483647), bc)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto r
	}
	as = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		bf = as
		goto aj
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		goto r
	}
	bf = be
aj:
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	if E == 0 {
		ad = Z
		goto g
	}
	cA = m.G1
	aa = Fn6691(m, cA+1011272, f, E)
	a = m.M
	if aa != 0 {
		goto ak
	}
	bh = 0
	F = c
	r = d
	n = bh
	o = bh
	G = Z
	p = E
d:
	bI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bI {
		goto D
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bJ
	if bJ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
D:
	if p == 0 {
		goto s
	}
	bK = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bK {
		goto s
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bL
	if bL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if o == 0 {
		goto t
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bM {
		goto t
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bN
	if bN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if n == 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bO {
		goto u
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bP
	if bP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	w = F
	x = G
	y = h
	z = f
	A = l
	B = i
	goto a
E:
	bH = 0
	F = bD
	r = bE
	n = bF
	o = bH
	G = bG
	p = bH
	goto d
Z:
	Y = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if Y == 0 {
		w = X
		x = 315
		y = h
		z = f
		A = l
		B = i
		goto a
	}
	cn = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cn)+112))
	if aR != 0 {
		aT = -1
		d = Y
		an = aR
		goto ab
	}
	aS = 0
	bD = aS
	bE = Y
	bF = aS
	bG = 315
	goto E
F:
	F = c
	r = d
	n = bB
	o = 0
	G = bC
	p = K
	goto d
al:
	bB = 0
	bC = ad
	goto F
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		goto G
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	J = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if J != 0 {
		goto am
	}
	w = e
	x = 321
	y = h
	z = f
	A = l
	B = i
	goto a
ac:
	aY = m.T0[an].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aY != 0 {
		D = g
		c = aY
		goto ae
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = Fn6568(m, aZ, cs)
	a = m.M
	if ct != 0 {
		goto an
	}
	bD = e
	bE = d
	bF = 0
	bG = 315
	goto E
A:
	*(*int32)(unsafe.Add(a, uint32(aq))) = aX + 1
	ar = aq
	goto B
ad:
	if aU <= g {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aW {
		ar = ap
		goto B
	}
	aq = ap
	aX = aW
	goto A
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
am:
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a2 + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = f
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = i
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a4 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(J)+24)) = l
	N = e
	O = J
	P = h
	Q = f
	R = l
	S = i
	goto x
g:
	goto al
af:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a8 != 0 {
		j = a8
		goto ah
	}
	F = c
	r = d
	n = 0
	o = q
	G = Z
	p = K
	goto d
ak:
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
H:
	bk = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bk {
		goto I
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bl
	if bl != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
I:
	cB = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[267])))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bn == 0 {
		goto ar
	}
	cD = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, bm)
	a = m.M
	u = cD
as:
	bo = 319
	if u == 0 {
		ad = bo
		goto g
	}
	cF = m.G1
	ab = Fn6691(m, cF+1011272, i, u)
	a = m.M
	if ab == 0 {
		bB = u
		bC = bo
		goto F
	}
	bp = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bp {
		goto J
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bq
	if bq != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
J:
	br = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < br {
		goto K
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = bs
	if bs != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
K:
	cG = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[268])))
	cH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(cH)+72))
	if bu == 0 {
		goto at
	}
	cI = m.T0[bu].(func(*base.Module, int32, int32) int32)(m, c, bt)
	a = m.M
	v = cI
au:
	bv = 320
	if v == 0 {
		ad = bv
		goto g
	}
	cK = m.G1
	ac = Fn6691(m, cK+1011232, l, v)
	a = m.M
	if ac != 0 {
		goto av
	}
	bw = 0
	F = c
	r = d
	n = bw
	o = bw
	G = bv
	p = v
	goto d
ar:
	cE = m.Env.PyObject_GetAttr(m, c, bm)
	a = m.M
	u = cE
	goto as
at:
	cJ = m.Env.PyObject_GetAttr(m, c, bt)
	a = m.M
	v = cJ
	goto au
av:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		goto L
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
L:
	bz = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bz {
		e = c
		g = D
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bA
	if bA != 0 {
		e = c
		g = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	e = c
	g = D
	goto c
}
func Fn7633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bX, b, as, bY, G, at, X, au, Y, av, bZ, b0, Z, aw, aa, ax int32
	var H, b1, b2, b3, b4, b5, ay, ab, ac, az, b6, aA, aB, ad, o, p int32
	var b7, b8, b9, ca, aC, aD, c, ae, aE, y, cb, af, i, cc, aF, ag int32
	var aG, ah, aH, cd, ai, q, r, aI, aj, e, ce, cf, cg, ch, aJ, aK int32
	var aL, aM, aN, j, ci, cj, d, g, ck, cl, h, cm, cn, ak, al, aO int32
	var aP, aQ, aR, z, aS, am, aT, s, aU, aV, aW, co, cp, cq, aX, aY int32
	var cr, cs, I, an, aZ, a0, a1, a2, a3, ao, a4, A, ct, cu, t, a5 int32
	var a6, a7, a8, a9, J, ba, bb, bc, bd, be, K, bf, bg, bh, bi, bj int32
	var bk, bl, bm, u, v, w, bn, bo, bp, bq, br, bs, ap, bt, bu, L int32
	var cv, cw, cx, bv, aq, cy, bw, cz, cA, cB, cC, cD, cE, cF, cG, cH int32
	var cI, cJ, N, k, B, cK, cL, C, bx, by, bz, cM, cN, D, bA, bB int32
	var x, bC, bD, l, f, O, bE, bF, P, bG, bH, Q, bI, bJ, bK, bL int32
	var bM, ar, bN, R, S, bO, bP, n, T, bQ, bR, E, U, cO, cP, cQ int32
	var V, bS, bT, W, bU, bV, bW, F int32
	var cR int64
	_, _ = b3, cQ
	bX = m.G0
	b = bX - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	cR = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[270])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cR
	if l3 == 0 {
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto q
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto r
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 38390
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+124861, b)
	a = m.M
e:
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W == 0 {
		goto h
	}
	bU = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bU {
		goto h
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bV
	if bV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
h:
	bW = m.G1
	Fn7487(m, bW+38359, 303, bW+1676)
	a = m.M
	F = 0
f:
	m.G0 = b + 96
	return F
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if V == 0 {
		goto e
	}
	bS = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bS {
		goto e
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bT
	if bT != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	U = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 38390
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27635
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, U+124861, b+32)
	a = m.M
	goto d
K:
	E = o + 2
	goto b
L:
	E = o + 3
	goto b
g:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	aE = b + 76
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cb = *(*int32)(unsafe.Add(a, uint32(y)+92))
	af = cb
M:
	i = *(*int32)(unsafe.Add(a, uint32(af)))
	if i == 0 {
		goto N
	}
	cc = m.G5
	if i != cc {
		goto O
	}
N:
	aF = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if aF != 0 {
		af = aF
		goto M
	}
	ag = 0
	ai = ag
	q = ag
	r = ag
P:
	aI = 305
	aj = 0
	e = m.Env.PyNumber_Remainder(m, c, aD)
	a = m.M
	if e == aj {
		bl = aI
		goto s
	}
	ce = m.G18
	if e == ce {
		goto t
	}
	cf = m.G17
	if e == cf {
		goto t
	}
	cg = m.G5
	if e != cg {
		goto Q
	}
t:
	ch = m.G18
	aL = base.B2i32(e == ch)
R:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto u
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if aL == 0 {
		goto S
	}
	j = 306
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[271])))
	d = Fn7483(m, cj)
	a = m.M
	if d == 0 {
		bl = j
		goto s
	}
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto T
	}
	u = j
	v = d
	w = 0
c:
	bn = 0
	bo = u
	bp = v
	bq = w
U:
	br = bn
	bs = 0
	ap = bo
	bt = bp
	bu = bq
V:
	Fn7470(m, br)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn7470(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	Fn7470(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	Fn7470(m, bs)
	a = m.M
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = Fn7588(m, y, cw)
	a = m.M
	if cx == L {
		l = ap
		f = aj
		goto a
	}
	bv = m.G1
	Fn7487(m, bv+38359, ap, bv+1676)
	a = m.M
	Fn7586(m, y, b+92, b+88, b+84)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G27
	if aq != cy {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		k = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bw + 1
	k = c
v:
	B = 309
	cK = m.G1
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[272])))
	C = m.Env.PyUnicode_Concat(m, cL, k)
	a = m.M
	if C != 0 {
		goto X
	}
	l = B
	f = k
a:
	Fn7590(m, y, q, ai, r)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if O == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	bM = m.G1
	Fn7487(m, bM+38359, l, bM+1676)
	a = m.M
	ar = 0
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bN == ar {
		n = ar
		goto m
	}
	R = bN
	S = ar
Y:
	bO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bO {
		n = S
		goto m
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bP
	if bP != 0 {
		n = S
		goto m
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	n = S
m:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		F = n
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bQ {
		F = n
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bR
	if bR != 0 {
		F = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	F = n
	goto f
w:
	ay = (2 - l2) & 3
	if ay == 0 {
		ad = l2
		goto Z
	}
	ab = l2
	ac = b + 64 + l2<<2
	az = ay
aa:
	b6 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if b6 == 0 {
		E = ab
		goto b
	}
	aA = ab + 1
	aB = az + -1
	if aB != 0 {
		ab = aA
		ac = ac + 4
		az = aB
		goto aa
	}
	ad = aA
Z:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = ad
	p = b + 64 + ad<<2
ab:
	b7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b7 == 0 {
		E = o
		goto b
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if b8 != 0 {
		goto ac
	}
	E = o + 1
	goto b
H:
	b4 = m.G1
	b5 = Fn7579(m, l3, at, b+72, b+64, l2, G, b4+38390)
	a = m.M
	if b5 < 0 {
		goto d
	}
	goto w
q:
	if l2 != 2 {
		goto J
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	goto g
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	bZ = m.G1
	b0 = Fn7579(m, l3, at, b+72, b+64, l2, G, bZ+38390)
	a = m.M
	if b0 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
I:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto r
ac:
	b9 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if b9 == 0 {
		goto K
	}
	ca = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if ca == 0 {
		goto L
	}
	aC = o + 4
	if aC != 2 {
		o = aC
		p = p + 16
		goto ab
	}
	goto g
O:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ah:
	ah = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aH + 1
ai:
	cd = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	ai = i
	q = ah
	r = cd
	goto P
s:
	bm = 0
	u = bl
	v = bm
	w = bm
	goto c
Q:
	aJ = 0
	aK = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aJ <= aK {
		aL = aK
		goto R
	}
	bn = e
	bo = aI
	bp = 0
	bq = aJ
	goto U
S:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bd + 1
aj:
	be = *(*int32)(unsafe.Add(a, uint32(y)+92))
	K = *(*int32)(unsafe.Add(a, uint32(be)))
	*(*int32)(unsafe.Add(a, uint32(be))) = ai
	if K == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	if q == 0 {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if r == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	R = c
	S = c
	goto Y
T:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[273])))
	h = Fn7483(m, cl)
	a = m.M
	if h == 0 {
		u = j
		v = d
		w = g
		goto c
	}
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G12
	if cm == cn {
		goto ak
	}
	z = h
	aS = aE
	am = 0
	aT = -2147483647
al:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	s = Fn7484(m, z, aS, aT)
	a = m.M
	Fn7470(m, am)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if s == 0 {
		u = j
		v = d
		w = g
		goto c
	}
	aW = 0
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[274])))
	cq = m.Env.PyDict_SetItem(m, g, cp, s)
	a = m.M
	if cq < aW {
		br = aW
		bs = s
		ap = j
		bt = d
		bu = g
		goto V
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cs = m.G12
	if cr == cs {
		goto am
	}
	a3 = -2147483646
	ao = 0
	a4 = aE
	A = d
an:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	t = Fn7484(m, A, a4, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	Fn7470(m, ao)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto A
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if t != 0 {
		goto ao
	}
	u = j
	v = 0
	w = a7
	goto c
ak:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+8))
	al = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aP + 1
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	z = ak
	aS = b + 72
	am = al
	aT = 2
	goto al
am:
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aZ {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aZ + 1
ar:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = a0 + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	a3 = 3
	ao = an
	a4 = b + 72
	A = I
	goto an
ao:
	J = 0
	Fn7520(m, t, J, J, J)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto D
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bc
	u = j
	v = bc
	w = J
	goto c
W:
	cz = m.G26
	if aq != cz {
		goto at
	}
	cA = m.G26
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+44))
	cC = m.T0[cB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	N = cC
E:
	if N == 0 {
		l = 309
		f = aj
		goto a
	}
	k = N
	goto v
at:
	cD = m.G10
	if aq == cD {
		cE = m.G10
		cF = *(*int32)(unsafe.Add(a, uint32(cE)+44))
		cG = m.T0[cF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		N = cG
		goto E
	}
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[275])))
	cJ = m.Env.PyObject_Format(m, c, cI)
	a = m.M
	N = cJ
	goto E
X:
	bx = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
F:
	bz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	cM = m.G15
	cN = *(*int32)(unsafe.Add(a, uint32(cM)))
	D = Fn7484(m, cN, b+76, -2147483647)
	a = m.M
	bA = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bA {
		goto G
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bB
	if bB != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
G:
	if D == 0 {
		l = B
		f = bz
		goto a
	}
	x = 0
	Fn7520(m, D, x, x, x)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bC {
		l = B
		f = x
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bD
	if bD != 0 {
		l = B
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	l = B
	f = x
	goto a
}
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, aA, bO, ak, al, aB, am, aC, bP, bQ, aD, bR, S, aE, an int32
	var bS, T, bT, bU, bV, U, aF, aG, V, aH, ao, ap, aI, bW, W, aJ int32
	var h, X, aq, Y, bX, ar, n, bY, aK, as, t, bZ, aL, aM, aN, b0 int32
	var b1, b2, Z, aO, aP, aQ, aR, at, aS, b3, u, v, w, aT, b4, b5 int32
	var b6, aU, b7, b8, b9, aV, aW, aX, aY, aZ, a0, c, aa, a1, au, E int32
	var ca, x, cb, cc, F, a2, a3, y, a4, a5, o, p, a6, cd, ce, z int32
	var cf, av, cg, a7, i, ch, ci, cj, ck, cl, ab, a8, a9, cm, cn, G int32
	var ba, co, bb, cp, cq, cr, cs, ct, aw, ax, j, bc, bd, A, be, H int32
	var bf, bg, bh, cu, cv, g, bi, q, bj, bk, cw, cx, cy, cz, cA, B int32
	var I, bl, bm, ay, az, bn, bo, ac, r, J, ad, bp, cB, cC, C, bq int32
	var br, bs, bt, ae, af, bu, bv, bw, bx, K, L, N, O, by, bz, d int32
	var e, f, ag, bA, bB, k, P, l, ah, bC, bD, bE, bF, bG, bH, bI int32
	var s, ai, bJ, bK, aj, bL, bM, Q int32
	var cD int64
	var cE, cF, cG, R, D, cH, cI float64
	_, _, _ = bV, bZ, b2
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[276])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bO
	cD = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ak < 0 {
		goto j
	}
	if ak == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 58934
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto O
	}
	aL = t + 6745
P:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 1 {
		goto Q
	}
	aM = 2
R:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	if l2 < 1 {
		goto S
	}
	aN = t + 27635
T:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aN
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, t+124861, b)
	a = m.M
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
k:
	aQ = m.G1
	Fn7921(m, aQ+58883, 355, aQ+2740)
	a = m.M
	Q = 0
f:
	m.G0 = b + 96
	return Q
x:
	aT = *(*int32)(unsafe.Add(a, uint32(X)+4))
	b4 = m.G10
	if aT != b4 {
		goto U
	}
	cE = *(*float64)(unsafe.Add(a, uint32(X)+8))
	R = cE
y:
	if base.F64_ne(R, float64(-1)) != 0 {
		goto z
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 == 0 {
		goto z
	}
	aU = 0
	b7 = m.G9
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = Fn8060(m, Y, b8)
	a = m.M
	if b9 != 0 {
		goto V
	}
	o = 369
	p = 0
d:
	Fn8062(m, Y, v, w, u)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if a6 == 0 {
		d = aU
		e = o
		f = p
		goto a
	}
	K = a6
	L = aU
	N = o
	O = p
A:
	by = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < by {
		d = L
		e = N
		f = O
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bz
	if bz != 0 {
		d = L
		e = N
		f = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	d = L
	e = N
	f = O
a:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		k = d
		P = e
		l = f
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bA {
		k = d
		P = e
		l = f
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bB
	if bB != 0 {
		k = d
		P = e
		l = f
		goto g
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = d
	P = e
	l = f
g:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ah == 0 {
		goto l
	}
	bC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bC {
		goto l
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = bD
	if bD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bE {
		goto m
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bF
	if bF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bG {
		goto n
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bH
	if bH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bI = m.G1
	Fn7921(m, bI+58883, P, bI+2740)
	a = m.M
	s = 0
o:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ai == 0 {
		goto p
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bJ {
		goto p
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bK
	if bK != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aj == 0 {
		Q = s
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bL {
		Q = s
		goto f
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bM
	if bM != 0 {
		Q = s
		goto f
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	Q = s
	goto f
W:
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(at)))
	if 1073741823 < aS {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(at))) = aS + 1
Y:
	b3 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	u = b3
	v = at
	w = n
	goto x
h:
	X = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	Y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	ar = bX
Z:
	n = *(*int32)(unsafe.Add(a, uint32(ar)))
	if n == 0 {
		goto aa
	}
	bY = m.G5
	if n != bY {
		goto W
	}
aa:
	aK = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if aK != 0 {
		ar = aK
		goto Z
	}
	as = 0
	u = as
	v = as
	w = as
	goto x
u:
	switch l2 + -1 {
	case 0:
		ao = 0
		goto B
	case 1:
		goto ab
	default:
		goto N
	}
j:
	U = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if U == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto e
v:
	bP = m.G1
	bQ = Fn8050(m, l3, l1+l2<<2, b+64, b+56, l2, ak, bP+58934)
	a = m.M
	if bQ < 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aD != 0 {
		an = aD
		goto ac
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[278])))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	an = S
ac:
	if l2 != 0 {
		h = an
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bS != 0 {
		h = an
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58934
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 125320
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, T+124861, b+32)
	a = m.M
	goto j
w:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aC + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	goto v
M:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aB + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	goto w
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aI = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aI {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aI + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ap
	if ao != 0 {
		h = ao
		goto h
	}
	bW = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[278])))
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	h = W
	goto h
ab:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	ao = V
	goto B
O:
	aL = t + 7219
	goto P
Q:
	aM = 1
	goto R
S:
	aN = t + 125320
	goto T
U:
	b5 = m.G26
	if aT == b5 {
		cF = m.Env.PyLong_AsDouble(m, X)
		a = m.M
		R = cF
		goto y
	}
	cG = Fn8099(m, X)
	a = m.M
	R = cG
	goto y
aj:
	cd = m.G5
	ce = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[279])))
	if c == cd {
		goto C
	}
	cf = m.G5
	if z == cf {
		goto C
	}
	if z == c {
		goto c
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if 15 < uint32(av) {
		goto ak
	}
	cg = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if base.F64_ge(D, base.F64_convert_i32_s(cg*(1-av&3))) != 0 {
		goto c
	}
	j = 0
b:
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto D
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if j == 0 {
		goto al
	}
	A = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = A
	if A != 0 {
		goto am
	}
	be = 0
	d = be
	e = 373
	f = be
	goto a
V:
	au = m.G1
	Fn7921(m, au+58883, 369, au+2740)
	a = m.M
	Fn8061(m, Y, b+92, b+88, b+84)
	a = m.M
	E = 371
	ca = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[280])))
	x = Fn7908(m, ca)
	a = m.M
	if x != 0 {
		goto an
	}
	o = E
	p = 0
	goto d
z:
	if v == 0 {
		goto q
	}
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		goto q
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	if aW != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if w == 0 {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	if u == 0 {
		goto s
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	c = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	aa = 372
	a1 = 0
	if c != 0 {
		goto aj
	}
	d = a1
	e = aa
	f = 0
	goto a
an:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[281])))
	F = Fn7960(m, x, cc)
	a = m.M
	if F == 0 {
		o = E
		p = x
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	y = 0
	Fn7959(m, F, y, y, y)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		o = E
		p = y
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		o = E
		p = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	o = E
	p = y
	goto d
F:
	ax = 0
	if aw < ax {
		d = ax
		e = aa
		f = ax
		goto a
	}
	j = aw
	goto b
G:
	cs = m.Env.PyObject_RichCompare(m, c, h, int32(1))
	a = m.M
	ct = Fn8100(m, cs)
	a = m.M
	aw = ct
	goto F
c:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cp = m.G10
	if bb != cp {
		goto ao
	}
	cH = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cI = *(*float64)(unsafe.Add(a, uint32(h)+8))
	if base.F64_le(cH, cI) == 0 {
		goto ap
	}
	j = 1
	goto b
i:
	ba = 0
	if ba <= G {
		goto aq
	}
	d = ba
	e = aa
	f = 0
	goto a
C:
	cm = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	cn = Fn8100(m, cm)
	a = m.M
	G = cn
	goto i
ak:
	if uint64(base.I64_reinterpret_f64(D)<<1) < 18437736874454810624 {
		goto ar
	}
	if base.F64_ge(D, float64(0)) != 0 {
		goto c
	}
	j = 0
	goto b
ar:
	a7 = av & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto as
	}
	if 1 < uint32(a7) {
		goto c
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		j = 0
		goto b
	}
at:
	i = m.Env.PyObject_RichCompare(m, z, c, int32(1))
	a = m.M
	if i != 0 {
		goto au
	}
	d = a1
	e = aa
	f = 0
	goto a
as:
	if a7 == 0 {
		j = 0
		goto b
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto at
au:
	ch = m.G18
	if i == ch {
		goto H
	}
	ci = m.G17
	if i == ci {
		goto H
	}
	cj = m.G5
	if i != cj {
		goto av
	}
H:
	ck = m.G18
	ab = base.B2i32(i == ck)
aw:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		G = ab
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		G = ab
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	G = ab
	goto i
av:
	cl = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	ab = cl
	goto aw
aq:
	if G == 0 {
		j = 0
		goto b
	}
	co = m.G5
	if c == co {
		goto G
	}
	goto c
ap:
	j = 0
	goto b
ao:
	cq = m.G26
	if bb != cq {
		goto G
	}
	cr = Fn8101(m, c, h)
	a = m.M
	aw = cr
	goto F
I:
	k = 0
	P = bw
	l = bx
	goto g
al:
	bh = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	cu = m.G1
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[280])))
	g = Fn7908(m, cv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	bi = 375
	if g != 0 {
		goto ax
	}
	d = bh
	e = bi
	f = 0
	goto a
am:
	H = m.Env.PyNumber_TrueDivide(m, A, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	if H == 0 {
		bw = 373
		bx = 0
		goto I
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bf {
		s = H
		goto o
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bg
	if bg != 0 {
		s = H
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = H
	goto o
ax:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		bj = 0
		K = g
		L = bj
		N = 378
		O = bj
		goto A
	}
	bk = 0
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[282])))
	cy = m.Env.PyDict_SetItem(m, q, cx, h)
	a = m.M
	if !(bk <= cy) {
		K = g
		L = q
		N = 378
		O = bk
		goto A
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cA = m.G12
	if cz == cA {
		goto ay
	}
	ac = -2147483645
	r = g
	J = 0
	ad = b + 64 | 4
t:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bp = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[283])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[284])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cC
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	C = Fn7914(m, r, ad, ac)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	Fn7887(m, J)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
J:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		goto K
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
K:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	if C == ae {
		d = ae
		e = bi
		f = ae
		goto a
	}
	af = 0
	Fn7959(m, C, af, af, af)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto L
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	bw = 375
	bx = af
	goto I
ay:
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	I = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bl + 1
az:
	bm = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bm {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bm + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	ay = 4
	az = b + 64
	bn = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bn {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bo
	if bo != 0 {
		ac = ay
		r = B
		J = I
		ad = az
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	ac = ay
	r = B
	J = I
	ad = az
	goto t
}
func Fn8541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, h, U, z, A, B, V, r, bj, bk, bl, bm, W, bn, bo int32
	var bp, bq, X, br, bs, bt, bu, Y, bv, bw, bx, by, Z, bz, bA, bB int32
	var bC, aa, bD, bE, bF, bG, ab, bH, bI, bJ, bK, ac, bL, bM, bN, bO int32
	var ad, bP, bQ, bR, bS, ae, bT, bU, bV, bW, af, bX, bY, bZ, b0, ag int32
	var b1, b2, ah, s, ai, t, aj, b3, ak, al, am, C, b4, an, b5, b6 int32
	var b7, b8, ao, b9, ca, cb, cc, ap, cd, ce, cf, cg, aq, ch, ci, cj int32
	var ck, ar, cl, cm, cn, co, as, cp, cq, cr, cs, at, ct, cu, cv, cw int32
	var au, cx, cy, cz, cA, av, cB, cC, cD, cE, aw, cF, cG, ax, u, ay int32
	var i, cH, az, aA, cI, cJ, cK, D, E, v, aB, aC, aD, aE, n, o int32
	var aF, w, F, G, H, I, J, K, L, N, O, P, aG, aH, cL, aI int32
	var aJ, e, cM, cN, aK, aL, aM, aN, aO, c, aP, aQ, aR, aS, aT, aU int32
	var aV, aW, aX, aY, aZ, d, Q, R, a0, a1, cO, cP, cQ, a2, cR, cS int32
	var cT, p, a3, cU, cV, cW, cX, f, q, cY, a4, a5, a6, a7, a8, a9 int32
	var ba, cZ, x, S, bb, j, g, bc, bd, T, y, be, bf, bg, bh int32
	var k, c0, c1, c2, c3, c4, c5, l int64
	_, _ = cK, cM
	bi = m.G0
	b = bi - 128
	m.G0 = b
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	h = m.G1
	c0 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c0
	c1 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c1
	c2 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[287])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c2
	c3 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[288])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c3
	c4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c4
	c5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[290])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c5
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < z {
		D = z
		goto j
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 70475
	cH = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cH
	if -1 < l2 {
		goto u
	}
	az = i + 7219
v:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = az
	if -1 < l2 {
		goto w
	}
	aA = i + 27635
x:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aA
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, i+124861, b)
	a = m.M
	D = 0
j:
	E = D
y:
	v = *(*int32)(unsafe.Add(a, uint32(b+80+E)))
	if v == 0 {
		goto c
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aC
	if aC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aD = E + 4
	if aD != 48 {
		E = aD
		goto y
	}
	aE = m.G1
	Fn8325(m, aE+70459, 1865, aE+2515)
	a = m.M
	bh = 0
z:
	m.G0 = b + 128
	return bh
d:
	aF = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[291])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+120))
	G = *(*int32)(unsafe.Add(a, uint32(b)+116))
	H = *(*int32)(unsafe.Add(a, uint32(b)+112))
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	K = *(*int32)(unsafe.Add(a, uint32(b)+100))
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	N = *(*int32)(unsafe.Add(a, uint32(b)+92))
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aH = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[292])))
	if aH < 1 {
		goto l
	}
	cL = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if cL != 52 {
		goto l
	}
	aI = m.G1
	aJ = aH + -1
	*(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[292]))) = aJ
	e = *(*int32)(unsafe.Add(a, uint32(aI+1028580+aJ<<2)+2544))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = 0
	l = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(e))) = l
	cM = m.Env.PyObject_Init(m, e, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, e)
	a = m.M
	c = e
A:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = P
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
B:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	aQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aQ {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aQ + 1
C:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	aR = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aR {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aR + 1
D:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = L
	aS = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aS {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aS + 1
E:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = K
	aT = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aT {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aT + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	aU = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aU {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aU + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aV + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = H
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aW + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = G
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aX + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = F
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aY + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = o
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
L:
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto M
	}
	Q = 2027
	R = c
m:
	a0 = m.G1
	Fn8325(m, a0+70459, Q, a0+2515)
	a = m.M
	j = 0
	g = R
a:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	T = 0
N:
	y = *(*int32)(unsafe.Add(a, uint32(b+80+T)))
	if y == 0 {
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	bg = T + 4
	if bg != 48 {
		T = bg
		goto N
	}
	bh = j
	goto z
b:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = n
	o = n
	goto d
i:
	switch l2 {
	case 0:
		goto O
	case 1:
		goto P
	default:
		goto t
	}
k:
	r = 0
	bj = m.G1
	bk = Fn8451(m, l3, l1+l2<<2, b+32, r, b+80|4, r, A, bj+70475, r)
	a = m.M
	if bk < r {
		D = z
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bl != 0 {
		goto Q
	}
	bm = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < W {
		goto R
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = W + 1
R:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bo
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bp != 0 {
		goto S
	}
	bq = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < X {
		goto T
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = X + 1
T:
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bs
S:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bt != 0 {
		goto U
	}
	bu = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < Y {
		goto V
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = Y + 1
V:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
U:
	bx = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bx != 0 {
		goto W
	}
	by = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < Z {
		goto X
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = Z + 1
X:
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bA
W:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		goto Y
	}
	bC = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aa {
		goto Z
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aa + 1
Z:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bE
Y:
	bF = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bF != 0 {
		goto aa
	}
	bG = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < ab {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = ab + 1
ab:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bI
aa:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bJ != 0 {
		goto ac
	}
	bK = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ac {
		goto ad
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ac + 1
ad:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bM
ac:
	bN = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bN != 0 {
		goto ae
	}
	bO = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < ad {
		goto af
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = ad + 1
af:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
ae:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bR != 0 {
		goto ag
	}
	bS = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ae {
		goto ah
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ae + 1
ah:
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bU
ag:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bV != 0 {
		goto ai
	}
	bW = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < af {
		goto aj
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = af + 1
aj:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bY
ai:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if bZ != 0 {
		goto ak
	}
	b0 = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < ag {
		goto al
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = ag + 1
al:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b2
ak:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ah != 0 {
		o = ah
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		n = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ai + 1
	n = s
	goto b
s:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < V {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = V + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	goto k
o:
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if b7 != 0 {
		goto an
	}
	b8 = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < ao {
		goto ao
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = ao + 1
ao:
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
an:
	cb = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if cb != 0 {
		goto ap
	}
	cc = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < ap {
		goto aq
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = ap + 1
aq:
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ce
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if cf != 0 {
		goto ar
	}
	cg = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < aq {
		goto as
	}
	ch = m.G5
	*(*int32)(unsafe.Add(a, uint32(ch))) = aq + 1
as:
	ci = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ci
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if cj != 0 {
		goto at
	}
	ck = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ar {
		goto au
	}
	cl = m.G5
	*(*int32)(unsafe.Add(a, uint32(cl))) = ar + 1
au:
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cm
at:
	cn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if cn != 0 {
		goto av
	}
	co = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < as {
		goto aw
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = as + 1
aw:
	cq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cq
av:
	cr = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if cr != 0 {
		goto ax
	}
	cs = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < at {
		goto ay
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = at + 1
ay:
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cu
ax:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if cv != 0 {
		goto az
	}
	cw = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < au {
		goto aA
	}
	cx = m.G5
	*(*int32)(unsafe.Add(a, uint32(cx))) = au + 1
aA:
	cy = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cy
az:
	cz = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if cz != 0 {
		goto aB
	}
	cA = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < av {
		goto aC
	}
	cB = m.G5
	*(*int32)(unsafe.Add(a, uint32(cB))) = av + 1
aC:
	cC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cC
aB:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if cD != 0 {
		goto aD
	}
	cE = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < aw {
		goto aE
	}
	cF = m.G5
	*(*int32)(unsafe.Add(a, uint32(cF))) = aw + 1
aE:
	cG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cG
aD:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ax != 0 {
		o = ax
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		n = u
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ay + 1
	n = u
	goto b
p:
	b4 = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < an {
		goto aF
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = an + 1
aF:
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	goto o
f:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto p
O:
	ak = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		C = ak
		goto f
	}
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	C = am
	goto f
P:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741824 <= aj {
		C = t
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if b3 == 0 {
		goto p
	}
	goto o
u:
	az = i + 6745
	goto v
w:
	aA = i + 125320
	goto x
M:
	a1 = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[293])))
	cP = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[294])))
	cQ = m.Env.PyDict_SetItem(m, d, cO, cP)
	a = m.M
	if cQ < 0 {
		goto g
	}
	a2 = m.G1
	cR = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[295])))
	cS = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[294])))
	cT = m.Env.PyDict_SetItem(m, d, cR, cS)
	a = m.M
	if cT < 0 {
		goto g
	}
	p = m.G1
	a3 = 0
	cU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[296])))
	cV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[297])))
	cW = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[298])))
	cX = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[299])))
	f = Fn8307(m, p+894160, a3, cU, c, cV, cW, cX)
	a = m.M
	if f == a3 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	cY = m.G5
	if aG != cY {
		goto aG
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a4 <= 1073741823 {
		goto aH
	}
	j = f
	g = c
	goto a
l:
	cN = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aK = m.T0[cN].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aK != 0 {
		c = aK
		goto A
	}
	aL = 1865
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		Q = aL
		R = aM
		goto m
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	Q = aL
	R = aO
	goto m
q:
	if 1073741823 < S {
		j = x
		g = c
		goto a
	}
	bb = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		j = x
		g = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = x
	g = c
	goto a
aG:
	a9 = Fn8542(m, f, aG)
	a = m.M
	if a9 != 0 {
		goto aI
	}
	ba = m.G1
	Fn8325(m, ba+70459, 2065, ba+2515)
	a = m.M
aI:
	cZ = *(*int32)(unsafe.Add(a, uint32(f)))
	x = a9
	S = cZ
	goto q
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto r
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	a8 = m.G1
	Fn8325(m, a8+70459, 2027, a8+2515)
	a = m.M
	j = 0
	g = c
	goto a
aH:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	x = f
	S = a5
	goto q
}
func Fn11379(m *base.Module) int32 {
	a := m.M
	var aw, b, K, c, D, ax, ay, az, aA, aB, L, E, aC, aD, aE, aF int32
	var aG, N, h, aH, aI, aJ, aK, aL, aM, O, i, aN, aO, aP, aQ, aR int32
	var aS, P, F, aT, aU, aV, aW, aX, Q, G, aY, aZ, a0, a1, a2, R int32
	var d, a3, a4, S, a5, a6, a7, a8, T, j, a9, ba, bb, bc, bd, be int32
	var U, e, bf, bg, V, bh, bi, bj, bk, W, k, bl, bm, bn, bo, bp int32
	var bq, X, f, br, bs, bt, bu, bv, bw, bx, Y, l, by, bz, bA, bB int32
	var bC, bD, Z, n, bE, bF, bG, bH, bI, bJ, aa, o, bK, bL, bM, bN int32
	var bO, bP, ab, p, bQ, bR, bS, bT, bU, bV, ac, q, bW, bX, bY, bZ int32
	var b0, b1, ad, r, b2, b3, b4, b5, b6, b7, ae, s, b8, b9, ca, cb int32
	var cc, cd, af, t, ce, cf, cg, ch, ci, cj, ag, u, ck, cl, cm, cn int32
	var co, cp, ah, v, cq, cr, cs, ct, cu, cv, ai, w, cw, cx, cy, cz int32
	var cA, cB, aj, x, cC, cD, cE, cF, cG, cH, ak, y, cI, cJ, cK, cL int32
	var cM, cN, al, z, cO, cP, cQ, cR, cS, cT, am, A, cU, cV, cW, cX int32
	var cY, cZ, an, B, c0, c1, c2, c3, c4, c5, ao, C, c6, c7, c8, c9 int32
	var da, db, ap, g, dc, dd, de, df, dg, dh, aq, ar, as, I, at, J int32
	var au, av, H int32
	var di int64
	aw = m.G0
	b = aw - 144
	m.G0 = b
	K = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		H = K
		goto b
	}
	D = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[302])))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[303])))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[304])))
	L = Fn11393(m, b+124, b+128, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[305]))) = L
	if L == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[302])))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[303])))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[304])))
	N = Fn11393(m, b+120, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[307]))) = N
	if N == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[302])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312])))
	O = Fn11393(m, b+116, b+128, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[313]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[302])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317])))
	P = Fn11393(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[318]))) = P
	if P == 0 {
		goto a
	}
	F = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[319])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[302])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[320])))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[321])))
	Q = Fn11393(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[322]))) = Q
	if Q == 0 {
		goto a
	}
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[302])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[324])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[325])))
	R = Fn11393(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[326]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329])))
	T = Fn11393(m, b+100, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[330]))) = T
	if T == 0 {
		goto a
	}
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[302])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333])))
	U = Fn11393(m, b+96, b+128, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
	W = Fn11393(m, b+92, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[302])))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[316])))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340])))
	X = Fn11393(m, b+88, b+128, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[341]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316])))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345])))
	Y = Fn11393(m, b+84, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[346]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[302])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[316])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	Z = Fn11393(m, b+80, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[350]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[302])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[316])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[349])))
	aa = Fn11393(m, b+76, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[352]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[349])))
	ab = Fn11393(m, b+72, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[354]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[302])))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[316])))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[349])))
	ac = Fn11393(m, b+68, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[356]))) = ac
	if ac == 0 {
		goto a
	}
	q = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[357])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[302])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[316])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[349])))
	ad = Fn11393(m, b+64, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[358]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[302])))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[316])))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[349])))
	ae = Fn11393(m, b+60, b+128, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[360]))) = ae
	if ae == 0 {
		goto a
	}
	s = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[302])))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[316])))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[349])))
	af = Fn11393(m, b+56, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[362]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[302])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[316])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[349])))
	ag = Fn11393(m, b+52, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[364]))) = ag
	if ag == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[366])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[302])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[316])))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[367])))
	ah = Fn11393(m, b+48, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[368]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[369])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[302])))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[316])))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[370])))
	ai = Fn11393(m, b+44, b+128, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[371]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[373])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[302])))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[316])))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370])))
	aj = Fn11393(m, b+40, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[374]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[302])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[316])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[377])))
	ak = Fn11393(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[378]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[302])))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[316])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381])))
	al = Fn11393(m, b+32, b+128, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[382]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[384])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[302])))
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[316])))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[385])))
	am = Fn11393(m, b+28, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[386]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[388])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[302])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[316])))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[389])))
	an = Fn11393(m, b+24, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[390]))) = an
	if an == 0 {
		goto a
	}
	B = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[392])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[302])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[316])))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[393])))
	ao = Fn11393(m, b+20, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[394]))) = ao
	if ao == 0 {
		goto a
	}
	C = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[302])))
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[316])))
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[397])))
	ap = Fn11393(m, b+16, b+128, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[398]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	di = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[399])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = di
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[401])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[302])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[316])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[402])))
	aq = Fn11393(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[403]))) = aq
	if aq == 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		H = 0
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	I = 0
	if as == I {
		av = I
		goto c
	}
	H = I
b:
	m.G0 = b + 144
	return H
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	H = av
	goto b
a:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		H = K
		goto b
	}
	J = -1
	au = at + J
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		H = J
		goto b
	}
	av = J
	goto c
}
