//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p101"
	"unsafe"
)

func Fn397(m *base.Module, l0 int32, l1 int32) int32 {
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
	G = Fn252(m, u, au, av)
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
	cn = m.Env.Py_EnterRecursiveCall(m, cm+12755)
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
	m.Env.PyErr_SetString(m, cr, cp+51292)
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
	Fn248(m, bY+7179, r, bY+3496)
	a = m.M
T:
	L = 0
f:
	m.G0 = b + 16
	return L
g:
	bZ = m.G1
	Fn248(m, bZ+7179, ah, bZ+3496)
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
	al = Fn268(m, N)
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
	ap = Fn268(m, O)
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
	aH = Fn268(m, R)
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
	y = Fn252(m, x, aZ, a0)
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
	k = Fn252(m, B, bl, bm)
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
	Fn248(m, bT+7179, i, bT+3496)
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
	aU = Fn268(m, T)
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
	bg = Fn268(m, Y)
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
	E = Fn252(m, D, bB, bC)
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
	bw = Fn268(m, ab)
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
func Fn424(m *base.Module) int32 {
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
	G = Fn446(m, b+92, b+96, ap, aq, ar, c)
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
	H = Fn446(m, b+88, b+96, av, aw, ax, c)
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
	I = Fn446(m, b+84, b+96, aC, aD, aE, c)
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
	J = Fn446(m, b+80, b+96, aM, aN, aO, c)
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
	K = Fn446(m, b+76, b+96, aW, aX, aY, c)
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
	L = Fn446(m, b+72, b+96, bb, bc, bd, c)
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
	N = Fn446(m, b+68, b+96, bj, bk, bl, c)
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
	O = Fn446(m, b+64, b+96, bw, bx, by, c)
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
	P = Fn446(m, b+60, b+96, bF, bG, bH, c)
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
	Q = Fn446(m, b+56, b+96, bN, bO, bP, c)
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
	R = Fn446(m, b+52, b+96, bV, bW, bX, c)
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
	S = Fn446(m, b+48, b+96, b8, b9, ca, c)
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
	T = Fn446(m, b+44, b+96, cf, cg, ch, c)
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
	V = Fn446(m, b+40, b+96, cp, cq, cr, c)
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
	W = Fn446(m, b+36, b+96, cw, cx, cy, c)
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
	X = Fn446(m, b+32, b+96, cC, cD, cE, c)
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
	Y = Fn446(m, b+28, b+96, cI, cJ, cK, c)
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
	Z = Fn446(m, b+24, b+96, cO, cP, cQ, c)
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
	aa = Fn446(m, b+20, b+96, cV, cW, cX, c)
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
	ab = Fn446(m, b+16, b+96, c3, c4, c5, c)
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
	ac = Fn446(m, b+12, b+96, da, db, dc, c)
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
	ae = Fn446(m, b+8, b+96, de, df, dg, c)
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
	af = Fn446(m, b+4, b+96, dl, dm, dn, c)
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
	ag = Fn446(m, b, b+96, dt, du, dv, c)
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
func Fn963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bz, b, bA, L, N, ab, bB, bC, p, D, bD, bE, bF, E, ac int32
	var e, O, ad, P, bG, bH, F, bI, bJ, bK, ae, af, ag, q, bL, bM int32
	var l, ah, ai, aj, bN, ak, bO, bP, bQ, bR, i, al, am, bS, bT, d int32
	var f, an, ao, ap, aq, ar, bU, Q, bV, x, as, at, au, R, av, aw int32
	var bW, bX, bY, G, ax, ay, az, aA, bZ, b0, b1, aB, b2, b3, b4, aC int32
	var n, b5, aD, b6, aE, b7, b8, g, aF, aG, aH, aI, b9, ca, y, aJ int32
	var aK, cb, cc, S, T, aL, aM, aN, aO, z, aP, t, aQ, c, aR, aS int32
	var aT, aU, aV, aW, cd, ce, cf, cg, aX, aY, r, aZ, a0, ch, U, ci int32
	var A, a1, a2, cj, ck, cl, a3, a4, a5, a6, a7, a8, u, a9, ba, H int32
	var V, cm, cn, co, bb, bc, cp, cq, v, bd, be, cr, cs, o, bf, bg int32
	var B, bh, bi, bj, bk, I, W, bl, bm, bn, X, J, bo, Y, bp, bq int32
	var br, Z, j, k, h, bs, bt, w, s, bu, bv, K, bw, bx, by, C int32
	var ct int64
	_, _, _, _ = bF, bK, bR, b1
	aa = 0
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aa
	bA = m.G1
	ct = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ct
	if l3 == aa {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto c
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 59067
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 124857
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+124398, b+32)
	a = m.M
c:
	by = m.G1
	Fn907(m, by+59045, 110, by+4337)
	a = m.M
	C = 0
e:
	m.G0 = b + 112
	return C
f:
	bu = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		C = s
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		C = s
		goto e
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		C = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = s
	goto e
a:
	bs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bs {
		goto n
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bt
	if bt != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	w = j
	s = k
	goto f
o:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto p
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	br = m.G1
	Fn907(m, br+59045, bo, br+4337)
	a = m.M
	Z = 0
	if Y == Z {
		w = X
		s = Z
		goto f
	}
	j = X
	k = Z
	h = Y
	goto a
g:
	bn = m.G1
	Fn907(m, bn+59045, 111, bn+4337)
	a = m.M
	w = e
	s = 0
	goto f
h:
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[155])))
	l = m.Env.PyUnicode_Split(m, q, bM, int32(-1))
	a = m.M
	if l != 0 {
		goto N
	}
	I = q
	W = 0
O:
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if W == 0 {
		goto g
	}
	X = e
	J = W
	bo = 111
	Y = 0
	goto o
P:
	ag = m.Env.PyObject_Str(m, e)
	a = m.M
	if ag == 0 {
		goto g
	}
	q = ag
	goto h
Q:
	if p == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
i:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		P = O
		goto R
	}
	ad = O + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	P = ad
R:
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bH = m.G27
	if bG != bH {
		goto P
	}
	if 1073741823 < P {
		q = e
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = P + 1
	q = e
	goto h
k:
	if l2 != 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	e = E
	goto i
l:
	bB = m.G1
	bC = Fn946(m, l3, l1+l2<<2, b+96, b+92, l2, L, bB+59067)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bC < 0 {
		goto Q
	}
	if l2 != 0 {
		e = p
		goto i
	}
	if p != 0 {
		e = p
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D + 59067
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D + 124857
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+124398, b+64)
	a = m.M
	goto c
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	goto l
N:
	ah = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ah {
		goto r
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ai
	if ai != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bN = m.G14
	if aj == bN {
		goto U
	}
	ak = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak + 7174
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bO
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, ak+27439, b+16)
	a = m.M
V:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto s
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bk = m.G1
	Fn907(m, bk+59045, 111, bk+4337)
	a = m.M
	w = e
	s = 0
	goto f
U:
	i = m.Env.PyObject_GetIter(m, l)
	a = m.M
	if i == 0 {
		goto V
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+112))
	d = m.T0[bT].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	if d == 0 {
		goto W
	}
	f = m.Env.PySequence_List(m, i)
	a = m.M
	if f == 0 {
		I = d
		W = i
		goto O
	}
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	ar = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[156])))
	Q = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[157])))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Q, bV)
	a = m.M
	if x == 0 {
		goto X
	}
	as = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < as {
		n = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = as + 1
	n = x
w:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[158])))
	b6 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Y
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, n, aD)
	a = m.M
	g = b7
Z:
	if g != 0 {
		goto aa
	}
	X = d
	J = n
	bo = 113
	Y = f
	goto o
x:
	j = d
	k = 0
	h = f
	goto a
b:
	bh = m.G1
	Fn907(m, bh+59045, 113, bh+4337)
	a = m.M
	goto x
X:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto ab
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aC = Fn904(m, Q)
	a = m.M
	if aC == 0 {
		goto b
	}
	n = aC
	goto w
W:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	R = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(R)+88))
	if av == 0 {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto d
	}
	bW = m.G25
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn960(m, aw, bX)
	a = m.M
	if bY == 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(R)+88))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(R)+88)) = ax
	if G == ax {
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ay {
		goto d
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = az
	if az != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA + 27538
	bZ = m.G9
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aA+52812, b)
	a = m.M
	goto g
Y:
	b8 = m.Env.PyObject_GetAttr(m, n, aD)
	a = m.M
	g = b8
	goto Z
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
ac:
	aI = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	y = m.Env.PyObject_VectorcallMethod(m, ca, b+96, int32(-2147483646), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if y == 0 {
		goto ad
	}
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = m.G12
	if cb == cc {
		goto ae
	}
	z = g
	aP = b + 100
	t = 0
	aQ = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	c = Fn902(m, z, aP, aQ)
	a = m.M
	if t == 0 {
		goto j
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aS
	if aS != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aT = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto C
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
C:
	if c == 0 {
		goto b
	}
	cd = m.G18
	if c == cd {
		goto D
	}
	ce = m.G17
	if c == ce {
		goto D
	}
	cf = m.G5
	if c != cf {
		goto ag
	}
D:
	cg = m.G18
	aY = base.B2i32(c == cg)
ah:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aY == 0 {
		goto ai
	}
	if 1073741823 < r {
		goto E
	}
	aZ = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	a0 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[156])))
	U = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[161])))
	ci = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ch, U, ci)
	a = m.M
	if A == 0 {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		u = A
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a1 + 1
	u = A
F:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	a9 = b + 100
	ba = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[162])))
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[163])))
	if V != cm {
		goto ak
	}
	bb = 24
al:
	bc = *(*int32)(unsafe.Add(a, uint32(H+bb)))
	if bc == 0 {
		goto G
	}
	cp = m.T0[bc].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a9, -2147483646, 0)
	a = m.M
	v = cp
am:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto H
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
H:
	if v == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = v
	o = Fn902(m, cs, b+100, -2147483647)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bf {
		goto I
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bg
	if bg != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
I:
	if o == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		j = d
		k = o
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	if B == 1073741823 {
		j = d
		k = o
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		j = d
		k = o
		h = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = d
	k = o
	h = f
	goto a
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a8 = m.G1
	Fn907(m, a8+59045, 113, a8+4337)
	a = m.M
	goto x
ae:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
an:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aM {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + 1
ao:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto K
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	z = S
	aP = b + 96
	t = T
	aQ = 2
	goto af
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ag:
	aX = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aX < 0 {
		goto ap
	}
	aY = aX
	goto ah
ai:
	if 1073741823 < r {
		j = d
		k = c
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		j = d
		k = c
		h = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		j = d
		k = c
		h = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = d
	k = c
	h = f
	goto a
aj:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto aq
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a2, ck)
	a = m.M
	if cl == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	a3 = Fn904(m, U)
	a = m.M
	if a3 != 0 {
		u = a3
		goto F
	}
	goto b
G:
	cq = m.Env.PyObject_VectorcallDict(m, H, a9, int32(-2147483646), int32(0))
	a = m.M
	v = cq
	goto am
ak:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if cn&8 == 0 {
		goto G
	}
	co = *(*int32)(unsafe.Add(a, uint32(V)+28))
	bb = co
	goto al
}
func Fn1452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[166])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 43958
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+124398, b)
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
	Fn1382(m, bS+43929, 477, bS+4195)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 43958
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27538
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124398, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[167])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[168])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[168]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+957428+aE<<2)+1092))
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
	Fn1382(m, aL+43929, ae, aL+4195)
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
	b1 = Fn1428(m, l3, ap, b+56, b+72, l2, J, b0+43958, av)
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
	bW = Fn1428(m, l3, ap, b+56, b+72, l2, J, bV+43958, as)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[169])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[170])))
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
	Fn1382(m, bj+43929, al, bj+4195)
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
	Fn1382(m, bC+43929, u, bC+4195)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn1375(m, G, br, bs)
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
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[173])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[174])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[175])))
	k = Fn1380(m, A+786132, cd, i, ce, cf, cg)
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
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[174])))
	ah = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[176])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[177])))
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
	c = Fn1375(m, D, aZ, a0)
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
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[174])))
	ak = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[178])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[179])))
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
	aR = Fn1384(m, ah)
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
	Fn1382(m, a7+43929, 482, a7+4195)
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
	be = Fn1384(m, ak)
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
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27538
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+124398, b)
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
	Fn1610(m, bY+8179, 275, bY+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+124398, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[182])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[183])))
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
	Fn1610(m, bP+8179, ao, bP+1428)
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
	b7 = Fn1695(m, l3, aq, b+64, b+56, l2, D, b6+8762)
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
	b2 = Fn1695(m, l3, aq, b+64, b+56, l2, D, b1+8762)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[184])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[185])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[187])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[188])))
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
	aM = Fn1613(m, ab)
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
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[189])))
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
		m.Env.PyErr_SetString(m, cI, cG+62359)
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
	I = Fn1600(m, cN, b+68, -2147483647, af)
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
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27538
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+124398, b)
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
	Fn1610(m, bY+8260, 338, bY+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+124398, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[190])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[183])))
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
	Fn1610(m, bP+8260, ao, bP+1428)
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
	b7 = Fn1695(m, l3, aq, b+64, b+56, l2, D, b6+8762)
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
	b2 = Fn1695(m, l3, aq, b+64, b+56, l2, D, b1+8762)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[184])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[185])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[187])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[188])))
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
	aM = Fn1613(m, ab)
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
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[189])))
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
		m.Env.PyErr_SetString(m, cI, cG+62359)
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
	I = Fn1600(m, cN, b+68, -2147483647, af)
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
func Fn1746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	cT = *(*int64)(unsafe.Add(a, uint32(ap)+uint32(_consts[181])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 8762
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27538
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, E+124398, b)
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
	Fn1610(m, bY+8618, 616, bY+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 8762
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cQ = m.G15
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = m.Env.PyErr_Format(m, cR, Q+124398, b+32)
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
	aA = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[191])))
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
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[183])))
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
	Fn1610(m, bP+8618, ao, bP+1428)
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
	b7 = Fn1695(m, l3, aq, b+64, b+56, l2, D, b6+8762)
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
	b2 = Fn1695(m, l3, aq, b+64, b+56, l2, D, b1+8762)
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
	aF = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[184])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[185])))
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
	ab = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[187])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[188])))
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
	aM = Fn1613(m, ab)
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
	n = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[189])))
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
		m.Env.PyErr_SetString(m, cI, cG+62359)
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
	I = Fn1600(m, cN, b+68, -2147483647, af)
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
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bU = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bU
	cQ = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 44159
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27538
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, K+124398, b)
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
	Fn2087(m, bS+44139, 576, bS+4378)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 44159
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27538
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124398, b+32)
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
	L = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[194])))
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[195])))
	if aC < 1 {
		goto s
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if b7 != 12 {
		goto s
	}
	aD = m.G1
	aE = aC + -1
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[195]))) = aE
	z = *(*int32)(unsafe.Add(a, uint32(aD+963700+aE<<2)+1300))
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
	Fn2087(m, aL+44139, ag, aL+4378)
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
	b1 = Fn2189(m, l3, ar, b+56, ab, b+72, l2, J, b0+44159, ab)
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
	bW = Fn2189(m, l3, ar, b+56, Y, b+72, l2, J, bV+44159, Y)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[196])))
	cb = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[197])))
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
	Fn2087(m, bj+44139, an, bj+4378)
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
	Fn2087(m, bC+44139, u, bC+4378)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cM
	Q = Fn2073(m, G, br, bs)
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
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[199])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[200])))
	cf = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[201])))
	cg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[202])))
	k = Fn2077(m, A+798084, cd, i, ce, cf, cg)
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
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[201])))
	aj = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[203])))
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
	aS = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[204])))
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
	c = Fn2073(m, D, aZ, a0)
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
	cA = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[201])))
	am = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[205])))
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
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[206])))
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
	aR = Fn2090(m, aj)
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
	Fn2087(m, a7+44139, 581, a7+4378)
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
	be = Fn2090(m, am)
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
func Fn4229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b4
	cG = *(*int64)(unsafe.Add(a, uint32(ax)+uint32(_consts[208])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = S + 72344
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = S + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S + 27538
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, S+124398, b)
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
	Fn4106(m, b2+72327, 310, b2+3479)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aa + 72344
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aa + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aa + 27538
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, aa+124398, b+32)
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
	ch = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[209])))
	ak = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[210])))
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
	aO = Fn4230(m, k, e)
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
	Fn4106(m, bN+72327, E, bN+3479)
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
	cb = Fn4198(m, l3, ay, b+56, b+72, l2, R, ca+72344)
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
	b6 = Fn4198(m, l3, ay, b+56, b+72, l2, R, b5+72344)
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
	aL = Fn4119(m, ak)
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
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[211])))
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
	a0 = Fn4230(m, h, e)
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
	l = Fn4232(m, e, c)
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
	cx = Fn4208(m, cw)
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
	cv = Fn4231(m, i, c)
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
	bg = Fn4230(m, l, c)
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
	cC = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[211])))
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
	aw = Fn4217(m, d, w, 1)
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
	X = Fn4217(m, c, f, 1)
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
	bz = Fn4230(m, X, e)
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
func Fn4291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	cQ = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[213])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 13453
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 27538
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+124398, b+16)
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
	Fn4106(m, bW+13437, 853, bW+3479)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 13453
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 27538
	cN = m.G15
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	cP = m.Env.PyErr_Format(m, cO, T+124398, b+48)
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
	at = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[214])))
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
	cj = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[209])))
	ad = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[215])))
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
	co = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[209])))
	ae = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[216])))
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
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cw
	o = Fn4115(m, v, aN, aO)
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
	w = Fn4217(m, g, o, aU)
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
	Fn4106(m, bN+13437, f, bN+3479)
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
	b5 = Fn4198(m, l3, aj, b+80, b+72, l2, G, b4+13453)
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
	b0 = Fn4198(m, l3, aj, b+80, b+72, l2, G, bZ+13453)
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
	cz = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[209])))
	ah = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[218])))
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
	aE = Fn4119(m, ad)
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
	aI = Fn4119(m, ae)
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
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[219])))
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
	a8 = Fn4119(m, ah)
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
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[220])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = ba + 66912
	cF = m.G4
	cG = *(*int32)(unsafe.Add(a, uint32(cF)))
	cH = m.Env.PyErr_Format(m, cG, ba+124562, b)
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
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[219])))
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
func Fn4331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bJ, b, bK, R, S, ai, bL, bM, n, C, bN, bO, bP, D, aj int32
	var c, ak, E, bQ, T, o, bR, al, U, F, bS, bT, bU, am, an, ao int32
	var V, ap, bV, t, g, h, aq, ar, bW, bX, i, as, at, au, av, aw int32
	var bY, bZ, b0, b1, b2, b3, b4, e, ax, ay, az, aA, b5, b6, p, aB int32
	var W, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, b7, b8, f, aN int32
	var aO, aP, X, b9, ca, aQ, G, aR, cb, aS, cc, cd, ce, aT, H, aU int32
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, cf, I, q, k, cg int32
	var a6, ch, ci, cj, ck, cl, Y, a7, a8, Z, cm, a9, aa, ba, cn, co int32
	var ab, J, cp, ac, cq, v, bb, bc, cr, cs, ct, bd, j, cu, cv, ad int32
	var ae, be, bf, bg, bh, u, w, bi, bj, cw, cx, x, bk, bl, bm, bn int32
	var K, af, bo, bp, d, bq, L, br, bs, bt, bu, y, bv, bw, l, r int32
	var N, bx, by, O, bz, bA, P, bB, bC, bD, ag, z, A, bE, bF, s int32
	var Q, bG, bH, bI, B int32
	var cy int64
	_, _, _ = bP, bU, b2
	ah = 0
	bJ = m.G0
	b = bJ - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	bK = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bK)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cy
	if l3 == ah {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto u
	}
	switch l2 {
	case 0:
		goto v
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 70446
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 124857
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, F+124398, b+16)
	a = m.M
b:
	bI = m.G1
	Fn4106(m, bI+70428, 1376, bI+3479)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
L:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ar
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[222])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bX, b+88, int32(-2147483647), ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if i == 0 {
		goto y
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if av == 0 {
		goto M
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw != 0 {
		goto N
	}
M:
	bY = *(*int32)(unsafe.Add(a, uint32(au)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = m.G1
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+65605, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
O:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+88))
	cf = m.G60
	I = 1378
	if a5 == a4 {
		d = I
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cf)))
	if q == k {
		goto h
	}
	cg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cg)+84))
	if a6&67108864 == 0 {
		goto P
	}
	ch = Fn4120(m, q, k)
	a = m.M
	ab = ch
z:
	if ab == 0 {
		d = I
		goto a
	}
h:
	J = m.G1
	Fn4106(m, J+70428, 1378, J+3479)
	a = m.M
	Fn4107(m, E, b+84, b+76, b+80)
	a = m.M
	cp = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[209])))
	ac = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[223])))
	cq = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ac, cq)
	a = m.M
	if v == 0 {
		goto Q
	}
	bb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bb {
		j = v
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = bb + 1
	j = v
A:
	cu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cv = m.G12
	if cu == cv {
		goto R
	}
	u = 0
	w = j
	bi = -2147483647
	bj = b + 92
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	x = Fn4115(m, w, bj, bi)
	a = m.M
	if u == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	K = 1380
	if x == 0 {
		d = K
		goto a
	}
	af = 0
	Fn4154(m, x, af, af, af)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bo {
		d = K
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bp
	if bp != 0 {
		d = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	d = K
a:
	bq = *(*int32)(unsafe.Add(a, uint32(E)+92))
	L = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = t
	if L == 0 {
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto j
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	if g == 0 {
		goto k
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bt {
		goto k
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bu
	if bu != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	y = 0
	if h == y {
		l = y
		r = d
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bv {
		l = y
		r = d
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bw
	if bw != 0 {
		l = y
		r = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = y
	r = d
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto l
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		goto l
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if O == 0 {
		goto m
	}
	bz = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bz {
		goto m
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bA
	if bA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if P == 0 {
		goto n
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		goto n
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
n:
	bD = m.G1
	Fn4106(m, bD+70428, r, bD+3479)
	a = m.M
	ag = 0
	if l == ag {
		s = ag
		goto o
	}
	z = ag
	A = l
C:
	bE = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bE {
		s = z
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bF
	if bF != 0 {
		s = z
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = z
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Q == 0 {
		B = s
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bG {
		B = s
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bH
	if bH != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	B = s
	goto e
T:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ao + 1
U:
	V = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
V:
	bV = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	t = o
	g = V
	h = bV
	goto w
W:
	if n == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
p:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	E = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(E)+92))
	T = bQ
X:
	o = *(*int32)(unsafe.Add(a, uint32(T)))
	if o == 0 {
		goto Y
	}
	bR = m.G5
	if o != bR {
		goto T
	}
Y:
	al = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if al != 0 {
		T = al
		goto X
	}
	U = 0
	t = U
	g = U
	h = U
	goto w
u:
	if l2 != 1 {
		goto K
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	c = D
	goto p
v:
	bL = m.G1
	bM = Fn4198(m, l3, l1+l2<<2, b+88, b+72, l2, R, bL+70446)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bM < 0 {
		goto W
	}
	if l2 != 0 {
		c = n
		goto p
	}
	if n != 0 {
		c = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 70446
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 124857
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, C+124398, b+48)
	a = m.M
	goto b
J:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	goto v
d:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		z = aY
		A = p
		goto C
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	z = a0
	A = p
	goto C
ab:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	aT = 0
	H = m.Env.PyObject_VectorcallMethod(m, ce, b+88, int32(-2147483646), aT)
	a = m.M
	if H == aT {
		l = p
		r = X
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aU {
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aV
	if aV != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
E:
	cc = m.Env.PyList_Append(m, c, f)
	a = m.M
	if cc < 0 {
		l = p
		r = X
		goto c
	}
	goto d
y:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	goto g
N:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[226])))
	e = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, i, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	if e == 0 {
		goto O
	}
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto F
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
ac:
	aA = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	p = m.Env.PyObject_VectorcallMethod(m, b6, b+88, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if aB < 1073741824 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
q:
	if p == 0 {
		goto y
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aF
	if g == aF {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if t == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if h == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	f = m.Env.PyObject_VectorcallMethod(m, b8, b+88, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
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
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aP
	X = 1382
	if f == aP {
		l = p
		r = X
		goto c
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G14
	if b9 != ca {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aQ <= G {
		goto E
	}
	if G <= aQ>>1 {
		goto E
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aR + 1
af:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G + 1
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cb+G<<2))) = f
	goto d
ad:
	W = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if W == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aD = W
ah:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto q
ag:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC
	goto ah
P:
	ci = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+84))
	if -1 < cj {
		goto f
	}
	if -1 < a6 {
		goto f
	}
	ck = *(*int32)(unsafe.Add(a, uint32(q)+84))
	if ck&1073741824 == 0 {
		goto f
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if cl&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(q)+172))
	if Y == 0 {
		goto ai
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if a7 < 1 {
		d = I
		goto a
	}
	a8 = a7
	Z = Y + 16
aj:
	cm = *(*int32)(unsafe.Add(a, uint32(Z)))
	if cm == k {
		goto h
	}
	a9 = a8 + -1
	if a9 == 0 {
		d = I
		goto a
	}
	a8 = a9
	Z = Z + 4
	goto aj
f:
	co = m.Env.PyErr_GivenExceptionMatches(m, q, k)
	a = m.M
	ab = co
	goto z
ai:
	aa = q
ak:
	if aa == 0 {
		goto al
	}
	ba = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if ba != k {
		aa = ba
		goto ak
	}
	goto h
al:
	cn = m.G24
	ab = base.B2i32(k == cn)
	goto z
Q:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto H
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, bc, cs)
	a = m.M
	if ct != 0 {
		goto am
	}
	d = 1380
	goto a
H:
	bd = Fn4119(m, ac)
	a = m.M
	if bd != 0 {
		j = bd
		goto A
	}
	d = 1380
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
R:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(j)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bf + 1
ao:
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
	u = ae
	w = ad
	bi = 2
	bj = b + 88
	goto S
}
func Fn4352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cI = *(*int64)(unsafe.Add(a, uint32(bP)+uint32(_consts[221])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J + 54786
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J + 124857
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, J+124398, b+48)
	a = m.M
b:
	bN = m.G1
	Fn4106(m, bN+54768, 1474, bN+3479)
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
	Fn4106(m, bG+54768, j, bG+3479)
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
	Fn4106(m, bE+54768, ae, bE+3479)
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
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[233])))
	a9 = Fn4223(m, h, cr)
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
	Fn4106(m, a7+54768, 1476, a7+3479)
	a = m.M
	goto s
e:
	a2 = m.G1
	Fn4106(m, a2+54768, 1476, a2+3479)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[232])))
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
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b8
	d = Fn4115(m, t, ax, ay)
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
	an = Fn4119(m, T)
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
	bV = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[209])))
	T = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[230])))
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
	bR = Fn4198(m, l3, l1+l2<<2, b+112, b+108, l2, R, bQ+54786)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 54786
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 124857
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, H+124398, b+80)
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
	cm = Fn4247(m)
	a = m.M
	if cm != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	a1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a1 + 27538
	cn = m.G9
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, a1+52812, b+32)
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
	cl = Fn4252(m, ck, 1)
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
	cf = m.Env.PyErr_Format(m, ce, cc+124482, b)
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
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aL + 27538
	cg = m.G9
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, aL+52812, b+16)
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
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[223])))
	i = Fn4103(m, ct)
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
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[232])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	z = Fn4115(m, y, be, bf)
	a = m.M
	Fn4091(m, ac)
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
	Fn4154(m, z, ad, ad, ad)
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
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[236])))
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
	cH = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[225])))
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
func Fn6106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bQ, b, N, O, P, al, Q, am, R, an, S, ao, T, ap, bR int32
	var bS, aq, bT, ar, bU, as, j, bV, U, bW, V, bX, W, bY, v, at int32
	var X, Y, au, Z, av, aa, aw, ab, ax, bZ, ay, b0, az, o, b1, aA int32
	var aB, b2, b3, b4, e, aC, w, ac, ad, ae, af, aD, b5, aE, aF, h int32
	var b6, b7, aG, aH, aI, aJ, aK, c, aL, aM, aN, aO, aP, f, aQ, b8 int32
	var b9, ca, cb, aR, cc, cd, aS, aT, aU, aV, d, aW, ce, cf, cg, aX int32
	var ch, ci, cj, p, aY, ck, cl, cm, cn, k, q, aZ, co, ag, cp, r int32
	var a0, a1, cq, cr, cs, a2, g, ct, cu, ah, ai, a3, a4, a5, a6, s int32
	var l, a7, a8, cv, a9, ba, bb, bc, bd, be, x, bf, bg, bh, bi, bj int32
	var bk, bl, bm, bn, bo, t, bp, aj, ak, bq, br, n, i, bs, bt, y int32
	var bu, bv, z, bw, bx, A, by, bz, B, bA, bB, C, bC, bD, D, E int32
	var cw, cx, cy, F, bE, bF, G, bG, bH, H, bI, bJ, I, bK, bL, J int32
	var bM, bN, bO, u int32
	var bP, cz, cA, cB, K int64
	_, _, _, _ = b1, b4, b6, cy
	L = 0
	bQ = m.G0
	b = bQ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	bP = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bP
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bP
	N = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[237])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[238])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cB
	if l3 == L {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto f
	}
	if O == 0 {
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
		goto x
	case 5:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 78612
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	b1 = base.B2i32(l2 < 4)
	if l2 < 4 {
		goto K
	}
	aA = o + 6718
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aA
	if l2 < 4 {
		goto M
	}
	aB = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aB
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, o+124398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto g
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bO = m.G1
	Fn5680(m, bO+78561, 2522, bO+3791)
	a = m.M
	u = 0
d:
	m.G0 = b + 128
	return u
f:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 78612
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	cw = m.G15
	cx = *(*int32)(unsafe.Add(a, uint32(cw)))
	cy = m.Env.PyErr_Format(m, cx, E+124398, b+32)
	a = m.M
	goto f
a:
	aC = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[240])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[241])))
	if aD < 1 {
		goto y
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if b5 != 32 {
		goto y
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[241]))) = aF
	h = *(*int32)(unsafe.Add(a, uint32(aE+995412+aF<<2)+uint32(_consts[245])))
	K = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(h))) = K
	b6 = m.Env.PyObject_Init(m, h, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	c = h
O:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = af
	aL = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aL + 1
P:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aM {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aM + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	aN = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aN {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aN + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ac
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aO + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aP + 1
T:
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
U:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[242])))
	ca = m.Env.PyObject_GetOptionalAttr(m, f, b9, b+64)
	a = m.M
	if ca != 0 {
		goto V
	}
	cb = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < aR {
		goto W
	}
	cc = m.G5
	*(*int32)(unsafe.Add(a, uint32(cc))) = aR + 1
W:
	cd = m.G5
	aT = cd
X:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aT
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	aj = c
	ak = 2531
A:
	bq = m.G1
	Fn5680(m, bq+78561, ak, bq+3791)
	a = m.M
	br = aj
Z:
	n = br
	i = 0
k:
	bs = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bs {
		goto B
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bt
	if bt != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bA {
		goto o
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bB
	if bB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		u = i
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bC {
		u = i
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bD
	if bD != 0 {
		u = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	u = i
	goto d
s:
	switch l2 + -4 {
	case 0:
		X = L
		goto C
	case 1:
		goto aa
	default:
		goto J
	}
t:
	bR = m.G1
	bS = Fn5882(m, l3, l1+l2<<2, b+64, b+96, l2, O, bR+78612)
	a = m.M
	if bS < 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		j = aq
		goto ab
	}
	bT = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < ar {
		goto ac
	}
	bU = m.G17
	*(*int32)(unsafe.Add(a, uint32(bU))) = ar + 1
ac:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	j = as
ab:
	if 3 < uint32(l2) {
		e = j
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bV != 0 {
		goto ad
	}
	D = l2
	goto e
u:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto t
v:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto u
w:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto v
x:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto w
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto x
ad:
	U = l2 + 1
	if U == 4 {
		e = j
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bW == 0 {
		D = U
		goto e
	}
	V = l2 + 2
	if V == 4 {
		e = j
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(b+96+V<<2)))
	if bX == 0 {
		D = V
		goto e
	}
	W = l2 + 3
	if W == 4 {
		e = j
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(b+96+W<<2)))
	if bY == 0 {
		D = W
		goto e
	}
	e = j
	goto a
C:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aw {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aw + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ax {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ax + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ab
	if X != 0 {
		e = X
		goto a
	}
	bZ = m.G17
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < ay {
		goto an
	}
	b0 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b0))) = ay + 1
an:
	az = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = az
	e = az
	goto a
aa:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < at {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = at + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = v
	X = v
	goto C
K:
	aA = o + 7192
	goto L
M:
	aB = 4
	goto N
y:
	b7 = *(*int32)(unsafe.Add(a, uint32(w)+152))
	aG = m.T0[b7].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if aG != 0 {
		c = aG
		goto O
	}
	aH = 2522
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		aj = aI
		ak = aH
		goto A
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	aj = aK
	ak = aH
	goto A
b:
	bp = m.G1
	Fn5680(m, bp+78561, t, bp+3791)
	a = m.M
	br = c
	goto Z
D:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	t = bn
	goto b
p:
	bk = *(*int32)(unsafe.Add(a, uint32(d)))
	if bk <= 1073741823 {
		goto ap
	}
	t = 2531
	goto b
aq:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto ar
	}
	t = 2529
	goto b
V:
	aS = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aS == 0 {
		goto aq
	}
	aT = aS
	goto X
Y:
	aW = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[243])))
	cf = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[244])))
	cg = m.Env.PyDict_SetItem(m, d, ce, cf)
	a = m.M
	if cg < 0 {
		goto p
	}
	aX = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[246])))
	ci = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[247])))
	cj = m.Env.PyDict_SetItem(m, d, ch, ci)
	a = m.M
	if cj < 0 {
		goto p
	}
	p = m.G1
	aY = 0
	ck = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[248])))
	cl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[249])))
	cm = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[250])))
	cn = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[251])))
	k = Fn5668(m, p+855352, aY, ck, c, cl, cm, cn)
	a = m.M
	if k == aY {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	aZ = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[250])))
	ag = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[252])))
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, co, ag, cp)
	a = m.M
	if r == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		g = r
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = a0 + 1
	g = r
E:
	ct = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cu = m.G12
	if ct == cu {
		goto at
	}
	s = g
	l = 0
	a7 = b + 68
	a8 = -2147483646
au:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	cv = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cv
	a9 = Fn5667(m, s, a7, a8)
	a = m.M
	if l == 0 {
		goto r
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto r
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
r:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
F:
	if a9 != 0 {
		x = a9
		goto av
	}
G:
	be = m.G1
	Fn5680(m, be+78561, 2548, be+3791)
	a = m.M
	x = 0
av:
	bf = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bf {
		n = c
		i = x
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bg
	if bg != 0 {
		n = c
		i = x
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	n = c
	i = x
	goto k
as:
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto aw
	}
	cq = m.G22
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_GivenExceptionMatches(m, a1, cr)
	a = m.M
	if cs == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aw:
	a2 = Fn5683(m, ag)
	a = m.M
	if a2 == 0 {
		goto G
	}
	g = a2
	goto E
at:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a3 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a3 + 1
ax:
	a4 = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < a4 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = a4 + 1
ay:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto H
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	s = ah
	l = ai
	a7 = b + 64
	a8 = 3
	goto au
ar:
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	bj = 2529
	if bi == 0 {
		bn = bj
		bo = f
		goto D
	}
	t = bj
	goto b
ap:
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bl
	bm = 2531
	if bl != 0 {
		t = bm
		goto b
	}
	bn = bm
	bo = d
	goto D
}
func Fn7607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bY = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	cR = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[254])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 38293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27538
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, H+124398, b)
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
	Fn7462(m, bW+38262, 303, bW+1676)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = U + 38293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = U + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = U + 27538
	cO = m.G15
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	cQ = m.Env.PyErr_Format(m, cP, U+124398, b+32)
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
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[255])))
	d = Fn7458(m, cj)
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
	Fn7445(m, br)
	a = m.M
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = L
	Fn7445(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	Fn7445(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	Fn7445(m, bs)
	a = m.M
	cv = m.G15
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = Fn7562(m, y, cw)
	a = m.M
	if cx == L {
		l = ap
		f = aj
		goto a
	}
	bv = m.G1
	Fn7462(m, bv+38262, ap, bv+1676)
	a = m.M
	Fn7560(m, y, b+92, b+88, b+84)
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
	cL = *(*int32)(unsafe.Add(a, uint32(cK)+uint32(_consts[256])))
	C = m.Env.PyUnicode_Concat(m, cL, k)
	a = m.M
	if C != 0 {
		goto X
	}
	l = B
	f = k
a:
	Fn7564(m, y, q, ai, r)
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
	Fn7462(m, bM+38262, l, bM+1676)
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
	b5 = Fn7553(m, l3, at, b+72, b+64, l2, G, b4+38293)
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
	b0 = Fn7553(m, l3, at, b+72, b+64, l2, G, bZ+38293)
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[257])))
	h = Fn7458(m, cl)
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
	s = Fn7459(m, z, aS, aT)
	a = m.M
	Fn7445(m, am)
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[258])))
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
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cu
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	t = Fn7459(m, A, a4, a3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = t
	Fn7445(m, ao)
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
	Fn7495(m, t, J, J, J)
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
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[259])))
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
	D = Fn7459(m, cN, b+76, -2147483647)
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
	Fn7495(m, D, x, x, x)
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
func Fn7770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ca, b, aL, cb, X, aM, ao, aN, ap, aO, cc, cd, aq, aP, ar, aQ int32
	var Y, ce, cf, cg, ch, ci, aR, as, at, aS, cj, aT, aU, au, s, t int32
	var ck, cl, cm, cn, aV, av, u, aW, aX, co, aY, cp, aZ, cq, cr, f int32
	var a0, cs, ct, a1, a2, a3, a4, a5, Z, cu, a6, cv, aw, aa, ab, ac int32
	var a7, ad, d, E, a8, g, c, h, cw, cx, a9, cy, ax, ba, ay, bb int32
	var az, bc, ae, aA, bd, cz, cA, cB, be, bf, bg, bh, e, F, bi, bj int32
	var cC, cD, bk, cE, aB, cF, G, bl, bm, cG, cH, cI, aC, j, cJ, aD int32
	var p, cK, bn, aE, bo, aF, bp, cL, k, l, n, bq, br, bs, bt, cM int32
	var cN, cO, cP, o, cQ, cR, cS, cT, cU, cV, cW, cX, cY, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, aG, cZ, bD, H, bE, bF, bG, bH, aH, bI int32
	var bJ, aI, bK, bL, bM, I, J, K, L, N, bN, bO, v, w, x, y int32
	var z, A, B, C, bP, bQ, O, P, Q, af, bR, bS, ag, bT, bU, bV int32
	var R, bW, bX, S, D, T, c0, ah, aJ, aK, ai, bY, q, i, r, bZ int32
	var b0, aj, b1, b2, ak, b3, b4, U, al, c1, c2, c3, am, b5, b6, an int32
	var b7, b8, b9, V, W int32
	var c4 int64
	_, _ = cg, c3
	ca = m.G0
	b = ca - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	aL = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cb
	c4 = *(*int64)(unsafe.Add(a, uint32(aL)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c4
	if l3 == 0 {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if X < 0 {
		goto c
	}
	if X == 0 {
		goto y
	}
	aM = l1 + l2<<2
	switch l2 {
	case 0:
		goto N
	case 1:
		goto z
	case 2:
		goto O
	default:
	}
P:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y + 53218
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = Y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Y + 27538
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, Y+124398, b)
	a = m.M
d:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an == 0 {
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < b7 {
		goto l
	}
	b8 = b7 + -1
	*(*int32)(unsafe.Add(a, uint32(an))) = b8
	if b8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
l:
	b9 = m.G1
	Fn7724(m, b9+53191, 38, b9+2309)
	a = m.M
	V = b
	W = 0
e:
	m.G0 = V + 96
	return W
c:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am == 0 {
		goto d
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < b5 {
		goto d
	}
	b6 = b5 + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = b6
	if b6 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al + 53218
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = al + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = al + 27538
	c1 = m.G15
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = m.Env.PyErr_Format(m, c2, al+124398, b+32)
	a = m.M
	goto c
Q:
	U = s + 2
	goto a
R:
	U = s + 3
	goto a
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+80))
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
S:
	co = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[262])))
	cp = *(*int32)(unsafe.Add(a, uint32(av)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aZ == 0 {
		goto T
	}
	cq = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, av, aY)
	a = m.M
	f = cq
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	if f != 0 {
		goto V
	}
	O = 0
	P = u
	Q = 45
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if af == 0 {
		goto m
	}
	bR = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bR {
		goto m
	}
	bS = bR + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bS
	if bS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
m:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag == 0 {
		goto n
	}
	bT = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bT {
		goto n
	}
	bU = bT + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bU
	if bU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
n:
	bV = m.G1
	Fn7724(m, bV+53191, Q, bV+2309)
	a = m.M
	S = O
	D = P
	T = 0
h:
	c0 = *(*int32)(unsafe.Add(a, uint32(D)))
	ah = S
	aJ = c0
	aK = D
	ai = T
W:
	if 1073741823 < aJ {
		q = ah
		i = b
		r = ai
		goto o
	}
	bY = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = bY
	if bY != 0 {
		q = ah
		i = b
		r = ai
		goto o
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
	q = ah
	i = b
	r = ai
o:
	if q == 0 {
		goto p
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bZ {
		goto p
	}
	b0 = bZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = b0
	if b0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+80))
	if aj == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < b1 {
		goto q
	}
	b2 = b1 + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = b2
	if b2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if ak == 0 {
		V = i
		W = r
		goto e
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < b3 {
		V = i
		W = r
		goto e
	}
	b4 = b3 + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = b4
	if b4 != 0 {
		V = i
		W = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	V = i
	W = r
	goto e
A:
	aR = (2 - l2) & 3
	if aR == 0 {
		au = l2
		goto X
	}
	as = l2
	at = b + 80 + l2<<2
	aS = aR
Y:
	cj = *(*int32)(unsafe.Add(a, uint32(at)))
	if cj == 0 {
		U = as
		goto a
	}
	aT = as + 1
	aU = aS + -1
	if aU != 0 {
		as = aT
		at = at + 4
		aS = aU
		goto Y
	}
	au = aT
X:
	if uint32(l2+1) < 3 {
		goto f
	}
	s = au
	t = b + 80 + au<<2
Z:
	ck = *(*int32)(unsafe.Add(a, uint32(t)))
	if ck == 0 {
		U = s
		goto a
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if cl != 0 {
		goto aa
	}
	U = s + 1
	goto a
N:
	ch = m.G1
	ci = Fn7764(m, l3, aM, b+64, b+80, l2, X, ch+53218)
	a = m.M
	if ci < 0 {
		goto c
	}
	goto A
y:
	if l2 != 2 {
		goto P
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	aP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = aP + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ar))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	goto f
z:
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aO {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = aO + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ap
	cc = m.G1
	cd = Fn7764(m, l3, aM, b+64, b+80, l2, X, cc+53218)
	a = m.M
	if cd < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
O:
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = aN + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ao
	goto z
aa:
	cm = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if cm == 0 {
		goto Q
	}
	cn = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if cn == 0 {
		goto R
	}
	aV = s + 4
	if aV != 2 {
		s = aV
		t = t + 16
		goto Z
	}
	goto f
T:
	cr = m.Env.PyObject_GetAttr(m, av, aY)
	a = m.M
	f = cr
	goto U
r:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bW {
		S = e
		D = c
		T = R
		goto h
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bX
	if bX != 0 {
		S = e
		D = c
		T = R
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	S = e
	D = c
	T = R
	goto h
V:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cs = m.G14
	if a0 == cs {
		goto af
	}
	ct = m.G13
	if a0 != ct {
		goto ag
	}
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a1 <= 1073741823 {
		goto ah
	}
	ad = 0
	d = f
	E = 0
s:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	g = a8
	c = u
	h = ad
i:
	if E != 0 {
		goto ai
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cx = m.G14
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cw != cx {
		goto aj
	}
	if a9 <= h {
		goto j
	}
	cy = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(cy+h<<2)))
	ba = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ba < 1073741824 {
		az = ax
		bc = ba
		goto B
	}
	ae = ax
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	e = ae
	F = h + 1
ak:
	if g == 0 {
		goto t
	}
	bi = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bi {
		goto t
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bj
	if bj != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(cC)+87)))
	if cD&16 == 0 {
		goto al
	}
	bk = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[263])))
	aB = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[264])))
	cF = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	G = m.Env.X_PyDict_GetItem_KnownHash(m, cE, aB, cF)
	a = m.M
	if G == 0 {
		goto am
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		R = G
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = bl + 1
	R = G
	goto r
k:
	bP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bP {
		O = z
		P = A
		Q = B
		goto g
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bQ
	if bQ != 0 {
		O = z
		P = A
		Q = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	O = z
	P = A
	Q = B
	goto g
b:
	if y == 0 {
		O = v
		P = w
		Q = x
		goto g
	}
	z = v
	A = w
	B = x
	C = y
	goto k
u:
	bN = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bN {
		v = I
		w = K
		x = L
		y = N
		goto b
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bO
	if bO != 0 {
		v = I
		w = K
		x = L
		y = N
		goto b
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	v = I
	w = K
	x = L
	y = N
	goto b
D:
	if 1073741823 < aw {
		ad = aa
		d = ab
		E = ac
		goto s
	}
	a7 = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		ad = aa
		d = ab
		E = ac
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ad = aa
	d = ab
	E = ac
	goto s
ag:
	a4 = 45
	a5 = 0
	Z = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if Z != 0 {
		goto an
	}
	I = a5
	J = f
	K = u
	L = a4
	N = 0
	goto u
ah:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	a3 = 0
	aw = a2
	aa = a3
	ab = f
	ac = a3
	goto D
an:
	cu = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(cu)+112))
	if a6 == 0 {
		I = a5
		J = f
		K = u
		L = a4
		N = Z
		goto u
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)))
	aw = cv
	aa = -1
	ab = Z
	ac = a6
	goto D
ao:
	aG = m.G1
	Fn7724(m, aG+53191, 50, aG+2309)
	a = m.M
	Fn7776(m, j, b+64, b+92, b+88)
	a = m.M
	cZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[264])))
	bD = Fn7722(m, cZ)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == 0 {
		goto ap
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto E
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bG {
		goto F
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	if bH != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < bI {
		goto G
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = bJ
	if bJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bK = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < bK {
		goto H
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(aI))) = bL
	if bL != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	Fn7775(m, j, l, k, n)
	a = m.M
	S = e
	D = c
	T = bD
	goto h
j:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto I
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if bg <= 1073741823 {
		goto aq
	}
	q = g
	i = b
	r = c
	goto o
ai:
	aA = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aA
	if aA != 0 {
		e = aA
		F = h
		goto ak
	}
	bd = m.Env.PyErr_Occurred(m)
	a = m.M
	if bd == 0 {
		goto j
	}
	cz = m.G25
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = Fn7771(m, bd, cA)
	a = m.M
	if cB != 0 {
		goto ar
	}
	z = g
	A = c
	B = 45
	C = d
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(az))) = bc + 1
	ae = az
	goto C
aj:
	if a9 <= h {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d+16+h<<2)))
	bb = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < bb {
		ae = ay
		goto C
	}
	az = ay
	bc = bb
	goto B
ar:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
aq:
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	ah = g
	aJ = bh
	aK = c
	ai = c
	goto W
al:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+92))
	aD = cJ
as:
	p = *(*int32)(unsafe.Add(a, uint32(aD)))
	if p == 0 {
		goto at
	}
	cK = m.G5
	if p != cK {
		goto au
	}
at:
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if bn != 0 {
		aD = bn
		goto as
	}
	aE = 0
	k = aE
	l = aE
	n = aE
av:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto J
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto J
	}
	cM = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	o = cM
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	if o != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	cQ = m.G36
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = Fn7774(m, j, cR)
	a = m.M
	if cS != 0 {
		goto v
	}
	cT = m.G21
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = Fn7774(m, j, cU)
	a = m.M
	if cV != 0 {
		goto v
	}
	cW = m.G15
	cX = *(*int32)(unsafe.Add(a, uint32(cW)))
	cY = Fn7774(m, j, cX)
	a = m.M
	if cY != 0 {
		goto v
	}
	Fn7775(m, j, l, k, n)
	a = m.M
	v = e
	w = c
	x = 50
	y = d
	goto b
am:
	bm = m.Env.PyErr_Occurred(m)
	a = m.M
	if bm == 0 {
		goto L
	}
	cG = m.G22
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_GivenExceptionMatches(m, bm, cH)
	a = m.M
	if cI != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	z = e
	A = c
	B = 48
	C = d
	goto k
L:
	aC = Fn7730(m, aB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aC
	if aC != 0 {
		R = aC
		goto r
	}
	z = e
	A = c
	B = 48
	C = d
	goto k
ax:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto L
au:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bo + 1
ay:
	aF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < bp {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aF))) = bp + 1
az:
	cL = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	k = p
	l = aF
	n = cL
	goto av
J:
	if br == 0 {
		goto aA
	}
	cN = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cN != 0 {
		cO = Fn7772(m, c, e)
		a = m.M
		o = cO
		goto K
	}
aA:
	cP = Fn7773(m, c, e)
	a = m.M
	o = cP
	goto K
v:
	goto ao
aw:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto M
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
M:
	bw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bw
	if l == bw {
		goto w
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		goto w
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if k == 0 {
		goto x
	}
	bz = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bz {
		goto x
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bA
	if bA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if n == 0 {
		g = e
		c = o
		h = F
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bB {
		g = e
		c = o
		h = F
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bC
	if bC != 0 {
		g = e
		c = o
		h = F
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	g = e
	c = o
	h = F
	goto i
ap:
	Fn7775(m, j, l, k, n)
	a = m.M
	bM = 52
	if H == 0 {
		v = e
		w = c
		x = bM
		y = d
		goto b
	}
	I = e
	J = H
	K = c
	L = bM
	N = d
	goto u
}
func Fn8295(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, u, v, w, x int32
	var d, h, i, j, k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[265])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto b
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[266])))
	w = m.G17
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
a:
	l = m.G1
	Fn8298(m, l+94800, 1687, l+2515)
	a = m.M
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn9244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 51068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+124398, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn9125(m, bw+51041, 344, bw+2093)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 51068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27538
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+124398, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 346
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[269])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 350
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[270])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G27
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn9182(m, l3, av, b+80, b+56, l2, F, bD+51068)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn9182(m, l3, av, b+80, b+56, l2, F, by+51068)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn9103(m, t)
	a = m.M
	Fn9103(m, q)
	a = m.M
	Fn9103(m, u)
	a = m.M
	Fn9103(m, p)
	a = m.M
	Fn9103(m, s)
	a = m.M
	bj = m.G1
	Fn9125(m, bj+51041, r, bj+2093)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G27
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G27
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn9193(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 348
	s = k
	t = h
	u = g
	goto a
O:
	aF = 347
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[275])))
	f = Fn9114(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G27
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G26
	if ag != bO {
		goto ak
	}
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 348
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G10
	if ag == bS {
		bT = m.G10
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[276])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G10
	if ai == b6 {
		goto h
	}
	b7 = m.G26
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G27
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G18
	if i == b9 {
		goto y
	}
	ca = m.G17
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G18
	aj = base.B2i32(i == cc)
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 351
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 348
	goto A
ae:
	cj = m.G26
	if al != cj {
		goto as
	}
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G10
	if al == cn {
		co = m.G10
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[276])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G26
	if I != cw {
		goto at
	}
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 348
	goto A
at:
	cA = m.G10
	if I == cA {
		cB = m.G10
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[276])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn9118(m, B, ba, bb)
	a = m.M
	Fn9103(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn9194(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, au, F, av, V, aw, W, ax, X, ay, by, bz, Y, az int32
	var Z, aA, aa, aB, G, bA, bB, bC, bD, bE, aC, aD, ab, ac, bF, ad int32
	var ae, v, w, bG, bH, bI, bJ, aE, af, h, c, d, bK, aF, bL, bM int32
	var f, ag, bN, aG, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, H int32
	var ah, bZ, aH, b0, aI, b1, b2, e, aJ, b3, x, b4, b5, ai, b6, b7 int32
	var b8, i, b9, ca, cb, cc, cd, aj, aK, aL, aM, aN, ak, ce, y, aO int32
	var aP, cf, cg, aQ, aR, aS, g, o, al, ch, aT, ci, cj, ck, cl, cm int32
	var cn, co, cp, cq, cr, cs, ct, z, cu, j, I, cv, aU, cw, cx, cy int32
	var cz, cA, cB, cC, cD, cE, cF, cG, J, aV, aW, k, K, cH, cI, cJ int32
	var cK, aX, L, cL, cM, cN, aY, am, an, ao, aZ, A, a0, a1, a2, a3 int32
	var a4, a5, cO, cP, ap, aq, a6, a7, a8, a9, ba, bb, ar, B, C, bc int32
	var bd, be, bf, bg, bh, bi, N, as, O, p, q, r, s, t, u, bj int32
	var cQ, l, n, bk, bl, P, bm, bn, Q, bo, bp, D, R, cR, cS, cT int32
	var S, bq, br, T, bs, bt, U, bu, bv, bw, E int32
	var cU, cV int64
	_, _ = bC, cT
	at = 0
	bx = m.G0
	b = bx - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	au = m.G1
	cU = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[267])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cU
	cV = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[268])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cV
	if l3 == at {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto r
	}
	av = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 51068
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, G+124398, b)
	a = m.M
e:
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if U == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
l:
	bw = m.G1
	Fn9125(m, bw+50991, 562, bw+2093)
	a = m.M
	E = 0
f:
	m.G0 = b + 112
	return E
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if S == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 51068
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 27538
	cR = m.G15
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	cT = m.Env.PyErr_Format(m, cS, R+124398, b+32)
	a = m.M
	goto d
L:
	D = w + 2
	goto b
M:
	D = w + 3
	goto b
N:
	D = l2 + ac
	goto b
g:
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = 0
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = m.Env.PyObject_IsInstance(m, c, d)
	a = m.M
	switch bK + 1 {
	case 0:
		p = h
		q = h
		r = 564
		s = h
		t = h
		u = h
		goto a
	case 1:
		goto O
	default:
	}
	bZ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[269])))
	b0 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if aI == 0 {
		goto P
	}
	b1 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	e = b1
Q:
	aJ = 568
	if e == 0 {
		as = aJ
		goto m
	}
	b3 = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[270])))
	b4 = m.G5
	if x != b4 {
		goto R
	}
	b5 = m.G5
	if e != b5 {
		goto h
	}
	y = 1
i:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto u
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if y == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cg = m.G27
	if cf != cg {
		goto T
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
	l = c
	n = d
c:
	if n == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		goto o
	}
	bm = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bm {
		goto o
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bn
	if bn != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
o:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		E = l
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		E = l
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = l
	goto f
v:
	aC = 3
	aD = l2 & aC
	if aD == aC {
		ae = l2
		goto U
	}
	ab = b + 56 + l2<<2
	ac = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bF == 0 {
		goto N
	}
	ad = ac + 1
	if aD^ad != 3 {
		ab = ab + 4
		ac = ad
		goto V
	}
	ae = l2 + ad
U:
	if uint32(l2) < 3 {
		goto g
	}
	v = b + 56 + ae<<2
	w = ae
W:
	bG = *(*int32)(unsafe.Add(a, uint32(v)))
	if bG == 0 {
		D = w
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if bH != 0 {
		goto X
	}
	D = w + 1
	goto b
I:
	bD = m.G1
	bE = Fn9182(m, l3, av, b+80, b+56, l2, F, bD+51068)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto v
r:
	if l2 != 3 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	goto g
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = X
	by = m.G1
	bz = Fn9182(m, l3, av, b+80, b+56, l2, F, by+51068)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto v
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ax + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	goto t
X:
	bI = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(v+12)))
	if bJ == 0 {
		goto M
	}
	aE = w + 4
	if aE != 3 {
		v = v + 16
		w = aE
		goto W
	}
	goto g
a:
	Fn9103(m, t)
	a = m.M
	Fn9103(m, q)
	a = m.M
	Fn9103(m, u)
	a = m.M
	Fn9103(m, p)
	a = m.M
	Fn9103(m, s)
	a = m.M
	bj = m.G1
	Fn9125(m, bj+50991, r, bj+2093)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	l = 0
	n = cQ
	goto c
m:
	O = 0
	p = O
	q = O
	r = as
	s = O
	t = h
	u = O
	goto a
p:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	ch = m.G27
	if al != ch {
		goto ae
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if aT <= 1073741823 {
		goto af
	}
	j = o
	I = o
ag:
	cv = m.G27
	if I != cv {
		goto ah
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		k = c
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
	k = c
w:
	K = m.G1
	cH = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cH
	cI = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[272])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[274])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	aX = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = j
	L = 7
	cL = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cM = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	am = 25
	an = 31
	ao = 2
	aZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	A = Fn9193(m, b+80, L, cL+cM+cN+81, aY<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aY)>>(uint(ao)%32))&L|(aX<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aX)>>(uint(ao)%32))&L)|(aZ<<(uint(am)%32)>>(uint(an)%32)+int32(uint32(aZ)>>(uint(ao)%32))&L))
	a = m.M
	if A != 0 {
		goto ai
	}
	p = j
	q = f
	r = 566
	s = k
	t = h
	u = g
	goto a
O:
	aF = 565
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[275])))
	f = Fn9114(m, bM)
	a = m.M
	if f == 0 {
		as = aF
		goto m
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G27
	if ag != bN {
		goto aj
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		g = d
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aG + 1
	g = d
	goto p
aj:
	bO = m.G26
	if ag != bO {
		goto ak
	}
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
	bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	H = bR
x:
	if H != 0 {
		g = H
		goto p
	}
	ah = 0
	p = ah
	q = f
	r = 566
	s = ah
	t = h
	u = ah
	goto a
ak:
	bS = m.G10
	if ag == bS {
		bT = m.G10
		bU = *(*int32)(unsafe.Add(a, uint32(bT)+44))
		bV = m.T0[bU].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		H = bV
		goto x
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[276])))
	bY = m.Env.PyObject_Format(m, d, bX)
	a = m.M
	H = bY
	goto x
P:
	b2 = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	e = b2
	goto Q
al:
	ce = m.Env.PyUnicode_Equal(m, e, x)
	a = m.M
	y = base.B2i32(ce != 0)
	goto i
h:
	i = m.Env.PyObject_RichCompare(m, e, x, int32(2))
	a = m.M
	if i != 0 {
		goto am
	}
	aN = 0
an:
	ak = 0
	p = aN
	q = ak
	r = aJ
	s = ak
	t = e
	u = ak
	goto a
R:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G10
	if ai == b6 {
		goto h
	}
	b7 = m.G26
	if ai != b7 {
		goto ao
	}
	if e != x {
		goto h
	}
	y = 1
	goto i
ao:
	b8 = m.G27
	if ai != b8 {
		goto h
	}
	if e != x {
		goto al
	}
	y = 1
	goto i
am:
	b9 = m.G18
	if i == b9 {
		goto y
	}
	ca = m.G17
	if i == ca {
		goto y
	}
	cb = m.G5
	if i != cb {
		goto ap
	}
y:
	cc = m.G18
	aj = base.B2i32(i == cc)
aq:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto z
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aM = 0
	if aM <= aj {
		y = aj
		goto i
	}
	aN = aM
	goto an
ap:
	cd = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	aj = cd
	goto aq
S:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		l = c
		n = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
	l = c
	n = d
	goto c
T:
	aR = m.Env.PyObject_Str(m, c)
	a = m.M
	if aR != 0 {
		l = aR
		n = d
		goto c
	}
	as = 569
	goto m
A:
	p = aV
	q = f
	r = aW
	s = 0
	t = h
	u = g
	goto a
j:
	if z != 0 {
		goto ar
	}
	aV = 0
	aW = 566
	goto A
ae:
	cj = m.G26
	if al != cj {
		goto as
	}
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+44))
	cm = m.T0[cl].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	z = cm
	goto j
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = aT + 1
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = ci
	goto j
as:
	cn = m.G10
	if al == cn {
		co = m.G10
		cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
		cq = m.T0[cp].(func(*base.Module, int32) int32)(m, o)
		a = m.M
		z = cq
		goto j
	}
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[276])))
	ct = m.Env.PyObject_Format(m, o, cs)
	a = m.M
	z = ct
	goto j
ar:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = z
	I = cu
	goto ag
ah:
	cw = m.G26
	if I != cw {
		goto at
	}
	cx = m.G26
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+44))
	cz = m.T0[cy].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	J = cz
B:
	if J != 0 {
		k = J
		goto w
	}
	aV = j
	aW = 566
	goto A
at:
	cA = m.G10
	if I == cA {
		cB = m.G10
		cC = *(*int32)(unsafe.Add(a, uint32(cB)+44))
		cD = m.T0[cC].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		J = cD
		goto B
	}
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[276])))
	cG = m.Env.PyObject_Format(m, c, cF)
	a = m.M
	J = cG
	goto B
ai:
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cP = m.G12
	if cO == cP {
		goto au
	}
	ba = b + 76
	bb = -2147483647
	ar = 0
	B = f
av:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	C = Fn9118(m, B, ba, bb)
	a = m.M
	Fn9103(m, ar)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	be = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
G:
	bg = 0
	if C == bg {
		goto q
	}
	Fn9194(m, C, 0)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto q
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	N = 0
	p = bg
	q = N
	r = aF
	s = N
	t = N
	u = N
	goto a
au:
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < a6 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = a6 + 1
aw:
	a7 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a7 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a7 + 1
ax:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
H:
	ba = b + 72
	bb = 2
	ar = aq
	B = ap
	goto av
}
func Fn9283(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bP, b, al, A, am, P, an, Q, ao, R, ap, bQ, bR, S, aq int32
	var T, ar, U, as, B, bS, bT, bU, bV, bW, at, au, V, W, bX, X int32
	var Y, k, l, bY, bZ, b0, b1, av, aw, Z, b2, aa, b3, q, ax, ay int32
	var b4, b5, b6, az, e, b7, b8, ab, ac, aA, aB, aC, aD, r, aE, n int32
	var aF, aG, C, aH, aI, aJ, aK, aL, aM, aN, b9, ad, ca, s, aO, aP int32
	var cb, cc, cd, aQ, f, ce, aR, cf, aS, cg, ch, c, aT, aU, ci, aV int32
	var cj, aW, ck, cl, d, aX, cm, ae, cn, t, aY, aZ, co, cp, cq, a0 int32
	var g, cr, a1, cs, a2, ct, cu, h, a3, a4, cv, cw, af, ag, a5, a6 int32
	var a7, a8, u, o, a9, ba, bb, v, bc, bd, be, bf, cx, cy, ah, ai int32
	var bg, bh, bi, bj, p, bk, w, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, D, E, aj, bv, bw, F, bx, by, j, G, bz, bA, i, bB, x int32
	var H, bC, bD, I, bE, bF, J, bG, bH, y, K, cz, cA, cB, L, bI int32
	var bJ, N, bK, bL, O, bM, bN, bO, z int32
	var cC, cD int64
	_, _ = bU, cB
	ak = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	al = m.G1
	cC = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[277])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cC
	cD = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[278])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ak {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	bS = m.G15
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+124398, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bO = m.G1
	Fn9125(m, bO+107793, 1074, bO+2093)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if L == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	cz = m.G15
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_Format(m, cA, K+124398, b+32)
	a = m.M
	goto c
O:
	y = l + 2
	goto b
P:
	y = l + 3
	goto b
Q:
	y = l2 + W
	goto b
f:
	aw = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b2 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[279])))
	aa = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[280])))
	b3 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b2, aa, b3)
	a = m.M
	if q == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		e = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ax + 1
	e = q
t:
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b8 = m.G12
	if b7 == b8 {
		goto S
	}
	r = e
	aE = b + 68
	n = 0
	aF = -2147483648
T:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	C = Fn9118(m, r, aE, aF)
	a = m.M
	if n == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if C != 0 {
		goto U
	}
	i = 1080
a:
	bB = m.G1
	Fn9125(m, bB+107793, i, bB+2093)
	a = m.M
	x = 0
V:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		z = x
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		z = x
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		z = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = x
	goto e
v:
	at = 3
	au = l2 & at
	if au == at {
		Y = l2
		goto W
	}
	V = b + 80 + l2<<2
	W = 0
X:
	bX = *(*int32)(unsafe.Add(a, uint32(V)))
	if bX == 0 {
		goto Q
	}
	X = W + 1
	if au^X != 3 {
		V = V + 4
		W = X
		goto X
	}
	Y = l2 + X
W:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + Y<<2
	l = Y
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(k)))
	if bY == 0 {
		y = l
		goto b
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bZ != 0 {
		goto Z
	}
	y = l + 1
	goto b
L:
	bV = m.G1
	bW = Fn9182(m, l3, am, b+64, b+80, l2, A, bV+109564)
	a = m.M
	if bW < 0 {
		goto c
	}
	goto v
q:
	if l2 != 3 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ap {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ap + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	bQ = m.G1
	bR = Fn9182(m, l3, am, b+64, b+80, l2, A, bQ+109564)
	a = m.M
	if bR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Q
	goto r
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto s
Z:
	b0 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if b0 == 0 {
		goto O
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b1 == 0 {
		goto P
	}
	av = l + 4
	if av != 3 {
		k = k + 16
		l = av
		goto Y
	}
	goto f
R:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, ay, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	i = 1080
	goto a
w:
	az = Fn9128(m, aa)
	a = m.M
	if az != 0 {
		e = az
		goto t
	}
	i = 1080
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aB {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
ai:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	r = ab
	aE = b + 64
	n = ac
	aF = 1
	goto T
U:
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto y
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	aN = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[279])))
	ad = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[281])))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, b9, ad, ca)
	a = m.M
	if s == 0 {
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		f = s
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aO + 1
	f = s
z:
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[282])))
	cf = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if aS == 0 {
		goto ak
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, f, aR)
	a = m.M
	c = cg
al:
	if c == 0 {
		D = f
		goto g
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	ci = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[283])))
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aW == 0 {
		goto am
	}
	ck = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, Z, aV)
	a = m.M
	d = ck
an:
	if d != 0 {
		goto ao
	}
	F = 0
ap:
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bx {
		j = F
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = by
	if by != 0 {
		j = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = F
m:
	G = 1081
	if j == 0 {
		i = G
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bz {
		i = G
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bA
	if bA != 0 {
		i = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	i = G
	goto a
B:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		goto C
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	if bw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	if c == 0 {
		j = aj
		goto m
	}
	F = aj
	goto ap
g:
	E = D
	aj = 0
	goto B
n:
	i = 1081
	goto a
aj:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	cb = m.G22
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aP, cc)
	a = m.M
	if cd == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn9128(m, ad)
	a = m.M
	if aQ == 0 {
		goto n
	}
	f = aQ
	goto z
ak:
	ch = m.Env.PyObject_GetAttr(m, f, aR)
	a = m.M
	c = ch
	goto al
am:
	cl = m.Env.PyObject_GetAttr(m, Z, aV)
	a = m.M
	d = cl
	goto an
ao:
	aX = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[279])))
	ae = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[281])))
	cn = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, cm, ae, cn)
	a = m.M
	if t == 0 {
		goto ar
	}
	aY = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aY {
		g = t
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aY + 1
	g = t
D:
	cr = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[284])))
	cs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a2 == 0 {
		goto as
	}
	ct = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, g, a1)
	a = m.M
	h = ct
at:
	if h == 0 {
		E = d
		aj = g
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	cv = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cw = m.G12
	if cv == cw {
		goto au
	}
	u = h
	o = 0
	a9 = b + 68
	ba = -2147483648
av:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	v = Fn9118(m, u, a9, ba)
	a = m.M
	if o == bb {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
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
	if v == 0 {
		D = d
		goto g
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cy = m.G12
	if cx == cy {
		goto aw
	}
	p = 0
	bk = b + 68
	w = c
	bl = -2147483646
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	bm = Fn9118(m, w, bk, bl)
	a = m.M
	if p == 0 {
		goto p
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto p
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto G
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto H
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
H:
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto I
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
I:
	if bm != 0 {
		x = bm
		goto V
	}
	goto n
ar:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ay
	}
	co = m.G22
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_GivenExceptionMatches(m, aZ, cp)
	a = m.M
	if cq == 0 {
		D = d
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a0 = Fn9128(m, ae)
	a = m.M
	if a0 == 0 {
		D = d
		goto g
	}
	g = a0
	goto D
as:
	cu = m.Env.PyObject_GetAttr(m, g, a1)
	a = m.M
	h = cu
	goto at
au:
	af = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < a5 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = a5 + 1
az:
	a6 = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < a6 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = a6 + 1
aA:
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto J
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	u = af
	o = ag
	a9 = b + 64
	ba = 1
	goto av
aw:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aB:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aC:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto K
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	p = ai
	bk = b + 64
	w = ah
	bl = 3
	goto ax
}
func Fn9750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, br, c, bs, N, O, ad, bt, bu, s, C, bv, bw, bx, D, ae int32
	var b, af, by, P, bz, v, ag, E, bA, bB, bC, ah, ai, aj, bD, bE int32
	var bF, ak, t, al, am, an, bG, ao, bH, ap, bI, bJ, Q, r, aq, bK int32
	var bL, bM, ar, bN, bO, bP, bQ, as, bR, at, bS, bT, e, w, R, bU int32
	var au, av, bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, F, aw, b6 int32
	var S, G, ax, g, b7, ay, b8, az, b9, ca, f, T, cb, aA, aB, cc int32
	var cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, H, cn, I, U, aC, o int32
	var co, cp, aD, cq, cr, aE, aF, aG, aH, aI, J, aJ, aK, aL, aM, aN int32
	var cs, ct, cu, cv, aO, cw, aP, cx, cy, h, aQ, cz, x, cA, cB, V int32
	var cC, cD, cE, p, cF, cG, cH, cI, cJ, W, aR, aS, aT, aU, cK, y int32
	var aV, aW, cL, X, aX, cM, cN, cO, aY, cP, aZ, cQ, cR, i, a0, cS int32
	var z, cT, cU, Y, cV, cW, cX, q, cY, cZ, c0, c1, c2, Z, a1, a2 int32
	var a3, a4, c3, A, a5, a6, c4, aa, a7, c5, c6, c7, a8, c8, a9, c9 int32
	var da, u, ba, bb, db, dc, bc, bd, be, dd, ab, bf, de, df, bg, K int32
	var bh, bi, bj, bk, bl, bm, j, k, l, n, bn, d, L, bo, bp, bq int32
	var B int32
	var dg int64
	_, _ = bx, bC
	ac = 0
	br = m.G0
	c = br - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ac
	bs = m.G1
	dg = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[285])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = dg
	if l3 == ac {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto c
	}
	if N == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 58039
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = E + 124857
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, E+124398, c)
	a = m.M
c:
	bq = m.G1
	Fn9626(m, bq+58011, 1029, bq+2429)
	a = m.M
	B = 0
d:
	m.G0 = c + 80
	return B
a:
	L = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if L == 0 {
		B = d
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		B = d
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		B = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	B = d
	goto d
b:
	Fn9598(m, k)
	a = m.M
	Fn9598(m, l)
	a = m.M
	Fn9598(m, j)
	a = m.M
	bn = m.G1
	Fn9626(m, bn+58011, n, bn+2429)
	a = m.M
	d = 0
	goto a
p:
	bm = 0
	j = bk
	k = bm
	l = bm
	n = bl
	goto b
q:
	bk = 0
	bl = 1031
	goto p
j:
	al = m.Env.PyObject_IsInstance(m, b, t)
	a = m.M
	if al != -1 {
		goto I
	}
	bh = 0
	bi = t
	bj = 1031
J:
	j = bh
	k = bi
	l = 0
	n = bj
	goto b
K:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto L
	}
	bD = m.G22
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aj, bE)
	a = m.M
	if bF == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ak = Fn9629(m, P)
	a = m.M
	if ak == 0 {
		goto q
	}
	t = ak
	goto j
M:
	if s == 0 {
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto c
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto c
k:
	af = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[286])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[287])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if v == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		t = v
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
	t = v
	goto j
n:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = D
	b = D
	goto k
o:
	bt = m.G1
	bu = Fn9730(m, l3, l1+l2<<2, c+64, c+60, l2, N, bt+58039)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		b = s
		goto k
	}
	if s != 0 {
		b = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = C + 58039
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = C + 124857
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, C+124398, c+32)
	a = m.M
	goto c
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = O
	goto o
I:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto r
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	if al == 0 {
		goto P
	}
	bG = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[289])))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ap == 0 {
		goto Q
	}
	bI = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, b, ao)
	a = m.M
	Q = bI
R:
	if Q != 0 {
		d = Q
		goto a
	}
	bk = 0
	bl = 1032
	goto p
P:
	r = 0
	aq = 1033
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[288])))
	bM = m.Env.PyObject_HasAttrWithError(m, b, bL)
	a = m.M
	switch bM + 1 {
	case 0:
		j = r
		k = r
		l = r
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	ar = 0
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[289])))
	bP = m.Env.PyObject_HasAttrWithError(m, b, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		j = ar
		k = r
		l = ar
		n = aq
		goto b
	case 1:
		goto s
	default:
	}
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[288])))
	bR = *(*int32)(unsafe.Add(a, uint32(b)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto S
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, b, as)
	a = m.M
	e = bS
T:
	w = 1034
	if e == 0 {
		K = w
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bU = m.G27
	if R != bU {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if au <= 1073741823 {
		goto V
	}
	g = e
l:
	b7 = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[289])))
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if az == 0 {
		goto W
	}
	b9 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, b, ay)
	a = m.M
	f = b9
X:
	if f != 0 {
		goto Y
	}
	j = 0
	k = r
	l = g
	n = w
	goto b
Q:
	bJ = m.Env.PyObject_GetAttr(m, b, ao)
	a = m.M
	Q = bJ
	goto R
e:
	bh = 0
	bi = r
	bj = K
	goto J
s:
	aN = 0
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[290])))
	cu = m.Env.PyObject_HasAttrWithError(m, b, ct)
	a = m.M
	switch cu + 1 {
	case 0:
		j = aN
		k = r
		l = aN
		n = 1037
		goto b
	case 1:
		goto t
	default:
	}
	cv = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[290])))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if aP == 0 {
		goto Z
	}
	cx = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	h = cx
aa:
	aQ = 1038
	if h == 0 {
		K = aQ
		goto e
	}
	cz = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[291])))
	cA = m.G5
	if x != cA {
		goto ab
	}
	cB = m.G5
	if h != cB {
		goto f
	}
	y = 1
g:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto u
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if y == 0 {
		goto ac
	}
	cL = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[292])))
	aX = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aX {
		d = X
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aX + 1
	cM = m.G1
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+uint32(_consts[292])))
	d = cN
	goto a
S:
	bT = m.Env.PyObject_GetAttr(m, b, as)
	a = m.M
	e = bT
	goto T
v:
	if 1073741823 < S {
		g = G
		goto l
	}
	ax = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		g = G
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto l
U:
	bV = m.G26
	if R != bV {
		goto ad
	}
	bW = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bY
w:
	if F != 0 {
		goto ae
	}
	aw = 0
	j = aw
	k = e
	l = aw
	n = w
	goto b
V:
	av = au + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	S = av
	G = e
	goto v
ad:
	bZ = m.G10
	if R == bZ {
		b0 = m.G10
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = b2
		goto w
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[293])))
	b5 = m.Env.PyObject_Format(m, e, b4)
	a = m.M
	F = b5
	goto w
ae:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)))
	S = b6
	G = F
	goto v
W:
	ca = m.Env.PyObject_GetAttr(m, b, ay)
	a = m.M
	f = ca
	goto X
Y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G27
	if T != cb {
		goto af
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA <= 1073741823 {
		goto ag
	}
	o = f
m:
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = g
	aD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = o
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(o)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	J = Fn9751(m, c+64, 3, cq+cr+1, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aD<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aD)>>(uint(aH)%32))&aI))
	a = m.M
	if J == 0 {
		j = o
		k = r
		l = g
		n = w
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		d = J
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		d = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	d = J
	goto a
y:
	if 1073741823 < U {
		o = I
		goto m
	}
	aC = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		o = I
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = I
	goto m
af:
	cc = m.G26
	if T != cc {
		goto ah
	}
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = cf
z:
	if H != 0 {
		goto ai
	}
	j = 0
	k = f
	l = g
	n = w
	goto b
ag:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	I = f
	U = aB
	goto y
ah:
	cg = m.G10
	if T == cg {
		ch = m.G10
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cj
		goto z
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[293])))
	cm = m.Env.PyObject_Format(m, f, cl)
	a = m.M
	H = cm
	goto z
ai:
	cn = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	U = cn
	goto y
t:
	bg = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bg {
		d = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bg + 1
	d = b
	goto a
Z:
	cy = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	h = cy
	goto aa
aj:
	cK = m.Env.PyUnicode_Equal(m, h, x)
	a = m.M
	y = base.B2i32(cK != 0)
	goto g
f:
	p = m.Env.PyObject_RichCompare(m, h, x, int32(2))
	a = m.M
	if p != 0 {
		goto ak
	}
	aU = 0
al:
	j = aU
	k = h
	l = 0
	n = aQ
	goto b
ab:
	V = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cC = m.G10
	if V == cC {
		goto f
	}
	cD = m.G26
	if V != cD {
		goto am
	}
	if h != x {
		goto f
	}
	y = 1
	goto g
am:
	cE = m.G27
	if V != cE {
		goto f
	}
	if h != x {
		goto aj
	}
	y = 1
	goto g
ak:
	cF = m.G18
	if p == cF {
		goto A
	}
	cG = m.G17
	if p == cG {
		goto A
	}
	cH = m.G5
	if p != cH {
		goto an
	}
A:
	cI = m.G18
	W = base.B2i32(p == cI)
ao:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aT = 0
	if aT <= W {
		y = W
		goto g
	}
	aU = aT
	goto al
an:
	cJ = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	W = cJ
	goto ao
ac:
	cO = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[290])))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if aZ == 0 {
		goto ap
	}
	cQ = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, b, aY)
	a = m.M
	i = cQ
aq:
	a0 = 1040
	if i == 0 {
		K = a0
		goto e
	}
	cS = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[295])))
	cT = m.G5
	if z != cT {
		goto ar
	}
	cU = m.G5
	if i != cU {
		goto h
	}
	A = 1
i:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	if A == 0 {
		goto as
	}
	c4 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(c4)+uint32(_consts[296])))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a7 {
		d = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a7 + 1
	c5 = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[296])))
	d = c6
	goto a
ap:
	cR = m.Env.PyObject_GetAttr(m, b, aY)
	a = m.M
	i = cR
	goto aq
at:
	c3 = m.Env.PyUnicode_Equal(m, i, z)
	a = m.M
	A = base.B2i32(c3 != 0)
	goto i
h:
	q = m.Env.PyObject_RichCompare(m, i, z, int32(2))
	a = m.M
	if q != 0 {
		goto au
	}
	a4 = 0
av:
	j = a4
	k = i
	l = 0
	n = a0
	goto b
ar:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cV = m.G10
	if Y == cV {
		goto h
	}
	cW = m.G26
	if Y != cW {
		goto aw
	}
	if i != z {
		goto h
	}
	A = 1
	goto i
aw:
	cX = m.G27
	if Y != cX {
		goto h
	}
	if i != z {
		goto at
	}
	A = 1
	goto i
au:
	cY = m.G18
	if q == cY {
		goto D
	}
	cZ = m.G17
	if q == cZ {
		goto D
	}
	c0 = m.G5
	if q != c0 {
		goto ax
	}
D:
	c1 = m.G18
	Z = base.B2i32(q == c1)
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto E
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
E:
	a3 = 0
	if a3 <= Z {
		A = Z
		goto i
	}
	a4 = a3
	goto av
ax:
	c2 = m.Env.PyObject_IsTrue(m, q)
	a = m.M
	Z = c2
	goto ay
as:
	c7 = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(c7)+uint32(_consts[290])))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(c8)+72))
	if a9 == 0 {
		goto az
	}
	c9 = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, b, a8)
	a = m.M
	u = c9
aA:
	ba = 1042
	if u == 0 {
		K = ba
		goto e
	}
	bb = 0
	db = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(db)+uint32(_consts[297])))
	bc = Fn9752(m, u, dc)
	a = m.M
	if bb <= bc {
		goto aB
	}
	j = bb
	k = u
	l = 0
	n = ba
	goto b
az:
	da = m.Env.PyObject_GetAttr(m, b, a8)
	a = m.M
	u = da
	goto aA
aB:
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if bc == 0 {
		goto t
	}
	dd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(dd)+uint32(_consts[298])))
	bf = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < bf {
		d = ab
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = bf + 1
	de = m.G1
	df = *(*int32)(unsafe.Add(a, uint32(de)+uint32(_consts[298])))
	d = df
	goto a
}
func Fn11341(m *base.Module) int32 {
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
	ax = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[300])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[301])))
	aA = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[302])))
	aB = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[303])))
	L = Fn11355(m, b+124, b+128, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[304]))) = L
	if L == 0 {
		goto a
	}
	E = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[299])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[301])))
	aF = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[302])))
	aG = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[303])))
	N = Fn11355(m, b+120, b+128, aE, aF, aG, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[306]))) = N
	if N == 0 {
		goto a
	}
	h = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[301])))
	aL = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[310])))
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	O = Fn11355(m, b+116, b+128, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[308])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[301])))
	aR = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[315])))
	aS = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[316])))
	P = Fn11355(m, b+112, b+128, aQ, aR, aS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[317]))) = P
	if P == 0 {
		goto a
	}
	F = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[301])))
	aW = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[319])))
	aX = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[320])))
	Q = Fn11355(m, b+108, b+128, aV, aW, aX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[321]))) = Q
	if Q == 0 {
		goto a
	}
	G = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[322])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[301])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[323])))
	a2 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[324])))
	R = Fn11355(m, b+104, b+128, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[325]))) = R
	if R == 0 {
		goto a
	}
	d = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = a4
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = S
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[327])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[301])))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[328])))
	T = Fn11355(m, b+100, b+128, a6, a7, a8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[329]))) = T
	if T == 0 {
		goto a
	}
	j = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
	bd = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	be = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	U = Fn11355(m, b+96, b+128, bc, bd, be, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333]))) = U
	if U == 0 {
		goto a
	}
	e = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bg
	V = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
	W = Fn11355(m, b+92, b+128, bi, bj, bk, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336]))) = W
	if W == 0 {
		goto a
	}
	k = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[301])))
	bp = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[315])))
	bq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[339])))
	X = Fn11355(m, b+88, b+128, bo, bp, bq, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[340]))) = X
	if X == 0 {
		goto a
	}
	f = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[342])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[301])))
	bw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[344])))
	Y = Fn11355(m, b+84, b+128, bv, bw, bx, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345]))) = Y
	if Y == 0 {
		goto a
	}
	l = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[347])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[301])))
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[315])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[348])))
	Z = Fn11355(m, b+80, b+128, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349]))) = Z
	if Z == 0 {
		goto a
	}
	n = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[350])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[301])))
	bI = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[315])))
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[348])))
	aa = Fn11355(m, b+76, b+128, bH, bI, bJ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[351]))) = aa
	if aa == 0 {
		goto a
	}
	o = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[352])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	bO = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[315])))
	bP = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[348])))
	ab = Fn11355(m, b+72, b+128, bN, bO, bP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[353]))) = ab
	if ab == 0 {
		goto a
	}
	p = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[301])))
	bU = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[315])))
	bV = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[348])))
	ac = Fn11355(m, b+68, b+128, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[355]))) = ac
	if ac == 0 {
		goto a
	}
	q = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[356])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[301])))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[315])))
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[348])))
	ad = Fn11355(m, b+64, b+128, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[357]))) = ad
	if ad == 0 {
		goto a
	}
	r = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[301])))
	b6 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[315])))
	b7 = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[348])))
	ae = Fn11355(m, b+60, b+128, b5, b6, b7, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[359]))) = ae
	if ae == 0 {
		goto a
	}
	s = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[301])))
	cc = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[315])))
	cd = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[348])))
	af = Fn11355(m, b+56, b+128, cb, cc, cd, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[361]))) = af
	if af == 0 {
		goto a
	}
	t = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[301])))
	ci = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[315])))
	cj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[348])))
	ag = Fn11355(m, b+52, b+128, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[363]))) = ag
	if ag == 0 {
		goto a
	}
	u = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[364])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[301])))
	co = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[315])))
	cp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[366])))
	ah = Fn11355(m, b+48, b+128, cn, co, cp, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[367]))) = ah
	if ah == 0 {
		goto a
	}
	v = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[301])))
	cu = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[315])))
	cv = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[369])))
	ai = Fn11355(m, b+44, b+128, ct, cu, cv, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[370]))) = ai
	if ai == 0 {
		goto a
	}
	w = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[372])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[301])))
	cA = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[315])))
	cB = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[369])))
	aj = Fn11355(m, b+40, b+128, cz, cA, cB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[373]))) = aj
	if aj == 0 {
		goto a
	}
	x = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[375])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[301])))
	cG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[315])))
	cH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[376])))
	ak = Fn11355(m, b+36, b+128, cF, cG, cH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[377]))) = ak
	if ak == 0 {
		goto a
	}
	y = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[378])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301])))
	cM = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[315])))
	cN = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[380])))
	al = Fn11355(m, b+32, b+128, cL, cM, cN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[381]))) = al
	if al == 0 {
		goto a
	}
	z = m.G1
	cO = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[383])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[301])))
	cS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[315])))
	cT = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[384])))
	am = Fn11355(m, b+28, b+128, cR, cS, cT, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[385]))) = am
	if am == 0 {
		goto a
	}
	A = m.G1
	cU = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[387])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = cW
	cX = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[301])))
	cY = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[315])))
	cZ = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[388])))
	an = Fn11355(m, b+24, b+128, cX, cY, cZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[389]))) = an
	if an == 0 {
		goto a
	}
	B = m.G1
	c0 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c0
	c1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[390])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c1
	c2 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c2
	c3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[301])))
	c4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[315])))
	c5 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[392])))
	ao = Fn11355(m, b+20, b+128, c3, c4, c5, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[393]))) = ao
	if ao == 0 {
		goto a
	}
	C = m.G1
	c6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[301])))
	da = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[315])))
	db = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[396])))
	ap = Fn11355(m, b+16, b+128, c9, da, db, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[397]))) = ap
	if ap == 0 {
		goto a
	}
	g = m.G1
	dc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = dc
	di = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[398])))
	*(*int64)(unsafe.Add(a, uint32(b)+132)) = di
	dd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[399])))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dd
	de = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = de
	df = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[301])))
	dg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[315])))
	dh = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[401])))
	aq = Fn11355(m, b+12, b+128, df, dg, dh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[402]))) = aq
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
