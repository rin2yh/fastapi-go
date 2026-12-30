//go:build !arm64 && !amd64

package p102

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p101"
	"unsafe"
)

func Fn331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bP, b, au, av, aa, ab, aw, ac, ax, ad, ay, ae, bQ, bR, az int32
	var E, aA, F, bS, af, bT, G, aB, ag, ah, aC, ai, aD, H, aE, w int32
	var bU, aF, aG, bV, bW, bX, d, aH, u, aI, c, aJ, aK, bY, bZ, v int32
	var aL, b0, aM, aN, b1, aO, b2, aP, b3, b4, k, aQ, aR, b5, b6, aS int32
	var aT, I, b7, aU, aV, e, aj, g, f, b8, b9, aW, ca, ak, aX, al int32
	var aY, am, aZ, an, a0, a1, cb, cc, cd, a2, a3, a4, a5, J, l, a6 int32
	var a7, a8, ce, cf, x, y, a9, ba, ao, ap, bb, bc, K, i, n, L int32
	var bd, h, be, bf, bg, bh, bi, bj, N, bk, cg, ch, bl, bm, aq, ar int32
	var as, bn, bo, bp, bq, O, z, A, B, C, br, bs, bt, bu, o, p int32
	var q, bv, ci, at, P, Q, R, bw, r, s, t, bx, by, bz, bA, j int32
	var S, bB, bC, T, bD, bE, U, bF, bG, bH, V, cj, ck, cl, W, bI int32
	var bJ, X, bK, bL, Y, bM, bN, bO, D int32
	var cm, cn int64
	_, _, _ = bU, bX, cl
	Z = 0
	bP = m.G0
	b = bP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	au = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(au)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	av = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == Z {
		goto r
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto g
	}
	if aa == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 7198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 26280
	bU = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	aF = w + 7019
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto J
	}
	aG = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bV = m.G26
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, w+98397, b)
	a = m.M
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if X == 0 {
		goto h
	}
	bK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bK {
		goto h
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bL
	if bL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
h:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Y == 0 {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bM {
		goto i
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bN
	if bN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bO = m.G1
	Fn268(m, bO+7193, 171, bO+874)
	a = m.M
	D = 0
d:
	m.G0 = b + 96
	return D
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if W == 0 {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bI {
		goto c
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bJ
	if bJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	goto c
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V + 7198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = V + 26280
	cj = m.G26
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, V+98397, b+32)
	a = m.M
	goto g
b:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aI = 0
	c = m.Env.PyList_New(m, aI)
	a = m.M
	if c != 0 {
		goto L
	}
	aJ = m.G1
	Fn268(m, aJ+7193, 172, aJ+874)
	a = m.M
	j = 0
e:
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if S == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	T = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if T == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
k:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		D = j
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bF {
		D = j
		goto d
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	if bG != 0 {
		D = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	D = j
	goto d
r:
	switch l2 + -2 {
	case 0:
		ag = Z
		goto w
	case 1:
		goto M
	default:
		goto G
	}
s:
	ae = 0
	bQ = m.G1
	bR = Fn316(m, l3, l1+l2<<2, b+64, ae, b+80, l2, aa, bQ+7198, ae)
	a = m.M
	if bR < ae {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if az != 0 {
		F = az
		goto N
	}
	E = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aA + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	F = E
N:
	if 1 < uint32(l2) {
		d = F
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bS == 0 {
		bH = l2
		goto v
	}
	af = l2 + 1
	if af == 2 {
		d = F
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+80+af<<2)))
	if bT == 0 {
		bH = af
		goto v
	}
	d = F
	goto b
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	goto s
u:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	goto t
F:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	goto u
w:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aC {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aC + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aD {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aD + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ai
	if ag != 0 {
		d = ag
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(av)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	d = H
	goto b
M:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aB + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	ag = G
	goto w
H:
	aF = w + 7679
	goto I
J:
	aG = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[2])))
	v = Fn270(m, bZ, b+68, -2147483647, aK)
	a = m.M
	if v != 0 {
		goto W
	}
	o = 0
	p = aI
	q = 173
a:
	bv = m.G1
	Fn268(m, bv+7193, q, bv+874)
	a = m.M
	ci = *(*int32)(unsafe.Add(a, uint32(c)))
	at = ci
	P = 0
	Q = o
	R = p
X:
	if 1073741823 < at {
		r = P
		s = Q
		t = R
		goto l
	}
	bw = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		r = P
		s = Q
		t = R
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	r = P
	s = Q
	t = R
l:
	if t == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto m
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if s == 0 {
		j = r
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bz {
		j = r
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bA
	if bA != 0 {
		j = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = r
	goto e
W:
	aL = 0
	b0 = m.Env.PyObject_SetItem(m, aH, v, c)
	a = m.M
	if aL <= b0 {
		goto Y
	}
	bn = v
	bo = aL
	bp = 173
Z:
	bq = 0
	O = bn
	z = bq
	A = bq
	B = bo
	C = bp
aa:
	br = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
x:
	if z == 0 {
		o = A
		p = B
		q = C
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		o = A
		p = B
		q = C
		goto a
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		o = A
		p = B
		q = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	o = A
	p = B
	q = C
	goto a
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
y:
	b1 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[3])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aP == 0 {
		goto ab
	}
	b3 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, c, aO)
	a = m.M
	k = b3
ac:
	aQ = 0
	if k != 0 {
		goto ad
	}
	o = aQ
	p = 0
	q = 174
	goto a
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, aO)
	a = m.M
	k = b4
	goto ac
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(u)+4))
	b5 = m.G22
	if aR == b5 {
		goto ae
	}
	b6 = m.G16
	if aR != b6 {
		goto af
	}
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		aT = 0
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aS + 1
	aT = 0
ag:
	aV = 0
	e = u
	aj = aT
ah:
	g = aV
	f = 0
n:
	if aj != 0 {
		goto ai
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b9 = m.G22
	aW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b8 != b9 {
		goto aj
	}
	if aW <= g {
		goto f
	}
	ca = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(ca+g<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aX < 1073741824 {
		am = ak
		aZ = aX
		goto z
	}
	an = ak
A:
	J = g + 1
	l = an
ak:
	if f == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a8 + 1
al:
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G32
	if ce == cf {
		goto am
	}
	K = -2147483646
	i = 0
	n = d
	L = b + 68
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	bd = 0
	h = Fn270(m, n, L, K, bd)
	a = m.M
	if i == bd {
		goto q
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto q
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto B
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	bi = 176
	if h != 0 {
		goto an
	}
	aq = 0
	ar = l
	as = bi
C:
	O = e
	z = aq
	A = ar
	B = k
	C = as
	goto aa
ao:
	bn = I
	bo = k
	bp = 175
	goto Z
af:
	I = m.Env.PyObject_GetIter(m, u)
	a = m.M
	if I == 0 {
		o = aQ
		p = k
		q = 175
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	if aU == 0 {
		goto ao
	}
	aV = -1
	e = I
	aj = aU
	goto ah
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto ap
	}
	r = c
	s = f
	t = k
	goto l
ai:
	a0 = m.T0[aj].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if a0 != 0 {
		J = g
		l = a0
		goto ak
	}
	a1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a1 == 0 {
		goto f
	}
	cb = m.G37
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = Fn332(m, a1, cc)
	a = m.M
	if cd != 0 {
		goto aq
	}
	aq = 0
	ar = f
	as = 175
	goto C
z:
	*(*int32)(unsafe.Add(a, uint32(am))) = aZ + 1
	an = am
	goto A
aj:
	if aW <= g {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(e+16+g<<2)))
	aY = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aY {
		an = al
		goto A
	}
	am = al
	aZ = aY
	goto z
aq:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
ap:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	at = a5
	P = c
	Q = f
	R = k
	goto X
am:
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a9 + 1
ar:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ba + 1
as:
	ao = 3
	ap = b + 64
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		K = ao
		i = y
		n = x
		L = ap
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		K = ao
		i = y
		n = x
		L = ap
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = ao
	i = y
	n = x
	L = ap
	goto p
an:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bj <= N {
		goto E
	}
	if N <= bj>>1 {
		goto E
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = bk + 1
at:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = N + 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg+N<<2))) = h
au:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bl {
		g = J
		f = l
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		g = J
		f = l
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	g = J
	f = l
	goto n
E:
	ch = m.Env.PyList_Append(m, c, h)
	a = m.M
	if ch != -1 {
		goto au
	}
	aq = h
	ar = l
	as = bi
	goto C
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, K, bx, L, N, Y, O, Z, P, by, bz, aa, bA, ab, bB int32
	var ac, u, ad, bC, ae, bD, af, v, bE, Q, bF, R, ag, S, ah, bG int32
	var w, bH, ai, bI, T, x, bJ, bK, bL, y, z, U, aj, e, c, bM int32
	var ak, bN, al, bO, bP, d, am, bQ, bR, bS, bT, an, ao, ap, aq, bU int32
	var ar, bV, as, bW, bX, r, at, au, av, bY, aw, bZ, ax, b0, b1, l int32
	var V, ay, b2, az, b3, aA, b4, b5, f, aB, aC, b6, aD, b7, aE, b8 int32
	var b9, g, ca, cb, W, X, aF, aG, aH, aI, n, h, aJ, aK, cc, q int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, A int32
	var a0, a1, i, j, k, o, a2, a3, a4, a5, a6, a7, a8, a9, p, ba int32
	var s, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, E, bj, bk, bl int32
	var F, cd, ce, cf, G, bm, bn, H, bo, bp, I, bq, br, J, bs, bt int32
	var bu, t int32
	var bv, cg, ch int64
	_, _ = bL, cf
	bw = m.G0
	b = bw - 112
	m.G0 = b
	bv = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bv
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	K = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bx
	cg = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ch
	if l3 == 0 {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 49631
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 26280
	bJ = m.G26
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, x+98397, b)
	a = m.M
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bu = m.G1
	Fn508(m, bu+49618, 1093, bu+2099)
	a = m.M
	t = 0
d:
	m.G0 = b + 112
	return t
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bl
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 49631
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 26280
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, F+98397, b+32)
	a = m.M
	goto f
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
H:
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	c = U
j:
	bM = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[7])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if al == 0 {
		goto I
	}
	bO = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	d = bO
J:
	am = 1096
	if d == 0 {
		p = am
		goto a
	}
	bQ = m.G33
	if d == bQ {
		goto t
	}
	bR = m.G34
	if d == bR {
		goto t
	}
	bS = m.G5
	if d != bS {
		goto K
	}
t:
	bT = m.G33
	ao = base.B2i32(d == bT)
L:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if ao == 0 {
		goto M
	}
	bU = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[7])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if as == 0 {
		goto N
	}
	bW = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	r = bW
O:
	if r != 0 {
		goto P
	}
	p = 1097
a:
	ba = m.G1
	Fn508(m, ba+49618, p, ba+2099)
	a = m.M
	s = 0
Q:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto v
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		t = s
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		t = s
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		t = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = s
	goto d
p:
	if l2 != 2 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	bG = m.G34
	w = *(*int32)(unsafe.Add(a, uint32(bG)))
	if w < 1073741824 {
		goto T
	}
	bH = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
w:
	T = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	y = T
	z = T
	goto e
q:
	P = 0
	by = m.G1
	bz = Fn641(m, l3, l1+l2<<2, b+80, P, b+64, l2, L, by+49631, P)
	a = m.M
	if bz < P {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		u = aa
		goto U
	}
	bA = m.G34
	ab = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ab {
		goto V
	}
	bB = m.G34
	*(*int32)(unsafe.Add(a, uint32(bB))) = ab + 1
V:
	ac = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	u = ac
U:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ad != 0 {
		v = ad
		goto W
	}
	bC = m.G34
	ae = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ae {
		goto X
	}
	bD = m.G34
	*(*int32)(unsafe.Add(a, uint32(bD))) = ae + 1
X:
	af = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = af
	v = af
W:
	if 1 < uint32(l2) {
		y = u
		z = v
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bE == 0 {
		bl = l2
		goto s
	}
	Q = l2 + 1
	if Q == 2 {
		y = u
		z = v
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+Q<<2)))
	if bF == 0 {
		bl = Q
		goto s
	}
	y = u
	z = v
	goto e
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto q
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	goto r
T:
	ai = m.G34
	*(*int32)(unsafe.Add(a, uint32(ai))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	if w == 1073741823 {
		goto w
	}
	bI = m.G34
	*(*int32)(unsafe.Add(a, uint32(bI))) = w + 2
	goto w
x:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	p = a8
	goto a
b:
	a2 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if k == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if j == 0 {
		p = i
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		p = i
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		p = i
		goto a
	}
	a8 = i
	a9 = j
	goto x
aa:
	A = 1098
	if h == 0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		i = A
		j = f
		k = g
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = A
	j = f
	k = g
	o = n
	goto b
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		p = am
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	aZ = 1096
	if aY == 0 {
		a8 = aZ
		a9 = d
		goto x
	}
	p = aZ
	goto a
M:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ac:
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[8])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ax == 0 {
		goto ad
	}
	b0 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	l = b0
ae:
	V = 1099
	if l != 0 {
		goto af
	}
	ay = 0
	i = V
	j = ay
	k = ay
	o = e
	goto b
I:
	bP = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	d = bP
	goto J
K:
	an = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if an < 0 {
		goto ab
	}
	ao = an
	goto L
N:
	bX = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	r = bX
	goto O
P:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		c = r
		goto j
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		c = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = r
	goto j
ad:
	b1 = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	l = b1
	goto ae
af:
	b2 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aA == 0 {
		goto ag
	}
	b4 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, l, az)
	a = m.M
	f = b4
ah:
	if f != 0 {
		goto ai
	}
	i = V
	j = 0
	k = l
	o = e
	goto b
ag:
	b5 = m.Env.PyObject_GetAttr(m, l, az)
	a = m.M
	f = b5
	goto ah
ai:
	aB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	b6 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[10])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aE == 0 {
		goto aj
	}
	b8 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	g = b8
ak:
	if g != 0 {
		goto al
	}
	i = V
	j = f
	k = 0
	o = e
	goto b
aj:
	b9 = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	g = b9
	goto ak
al:
	ca = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cb = m.G32
	if ca == cb {
		goto am
	}
	n = e
	h = 0
	aJ = b + 80 | 4
	aK = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	cc = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[11])))
	if q == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ao:
	aM = m.Env.PyObject_Vectorcall(m, n, aJ, aK, q)
	a = m.M
	if h == 0 {
		goto o
	}
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto o
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto A
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto B
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
D:
	if aM != 0 {
		s = aM
		goto Q
	}
	p = 1098
	goto a
am:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aG {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aG + 1
aq:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	n = W
	h = X
	aJ = b + 80
	aK = 2
	goto an
}
func Fn772(m *base.Module, l0 int32) int32 {
	a := m.M
	var a5, b, a6, T, a7, a8, a9, U, V, x, D, W, X, Y, Z, aa int32
	var ab, E, ba, bb, bc, bd, F, ac, G, ad, be, ae, H, bf, af, bg int32
	var ag, ah, ai, aj, I, ak, al, J, y, K, L, am, bh, an, ao, z int32
	var bi, A, bj, ap, aq, ar, B, as, r, o, bk, at, au, bl, av, bm int32
	var aw, N, bn, bo, bp, ax, bq, ay, s, az, aA, aB, aC, br, bs, aD int32
	var bt, bu, bv, bw, O, bx, by, bz, bA, P, bB, bC, aE, bD, bE, f int32
	var Q, bF, bG, e, bH, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, g int32
	var p, aF, bS, bT, bU, aG, aH, t, bV, bW, bX, bY, j, bZ, aI, b0 int32
	var b1, b2, aJ, aK, u, b3, b4, b5, b6, k, b7, aL, b8, b9, ca, aM int32
	var aN, v, cb, cc, cd, ce, l, cf, aO, cg, ch, ci, aP, aQ, w, cj int32
	var ck, cl, cm, n, cn, aR, co, cp, cq, aS, aT, q, aU, cr, cs, ct int32
	var aV, aW, h, i, aX, aY, aZ, c, d, cu, a0, cv, cw, R, a1, C int32
	var cx, a2, a3, cy, cz, cA, cB, cC, cD, a4, S int32
	var cE, cF, cG int64
	_, _, _, _, _ = be, bZ, b7, cf, cn
	a5 = m.G0
	b = a5 - 256
	m.G0 = b
	a6 = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[12])))
	if T == 0 {
		goto m
	}
	if T != l0 {
		goto n
	}
	S = 0
e:
	m.G0 = b + 256
	return S
m:
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < U {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = U + 1
o:
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[12]))) = l0
	x = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[13]))) = x
	D = 0
	if x != 0 {
		goto p
	}
	c = D
	d = 1
a:
	cu = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[12])))
	if a0 == 0 {
		goto q
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[13])))
	if c^1|base.B2i32(cw == 0) != 0 {
		C = a0
		goto r
	}
	R = m.G1
	Fn778(m, R+47171, d, R+3501)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[12])))
	if a1 == 0 {
		goto b
	}
	C = a1
r:
	cx = m.G1
	*(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[12]))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
b:
	cC = m.G1
	cD = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[12])))
	if cD != 0 {
		goto s
	}
	a4 = -1
t:
	S = a4
	goto e
n:
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+95843)
	a = m.M
	S = -1
	goto e
p:
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
u:
	X = m.G1
	Y = m.Env.PyImport_AddModuleRef(m, X+18938)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[14]))) = Y
	if Y == 0 {
		c = D
		d = 1
		goto a
	}
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+60428)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))) = aa
	if aa == 0 {
		c = D
		d = 1
		goto a
	}
	ab = 0
	E = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[12])))
	bb = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[14])))
	bc = m.Env.PyObject_SetAttrString(m, ba, E+79331, bb)
	a = m.M
	if !(ab <= bc) {
		c = ab
		d = 1
		goto a
	}
	bd = m.G7
	F = *(*int32)(unsafe.Add(a, uint32(bd)))
	if F&-65536 == 51314688 {
		goto v
	}
	ac = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(F) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(F)>>(uint(ac)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G + 47176
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 50919
	ad = b + 48
	be = m.Env.PyOS_snprintf(m, ad, int32(200), G+70480, b+ac)
	a = m.M
	ae = 1
	H = 0
	bf = m.Env.PyErr_WarnEx(m, H, ad, ae)
	a = m.M
	if bf < H {
		c = H
		d = ae
		goto a
	}
v:
	af = 0
	bg = m.G1
	ag = m.Env.PyTuple_New(m, af)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[16]))) = ag
	if ag == 0 {
		c = af
		d = 1
		goto a
	}
	ah = 0
	ai = m.G1
	aj = m.Env.PyBytes_FromStringAndSize(m, ai+99017, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[17]))) = aj
	if aj == 0 {
		c = ah
		d = 1
		goto a
	}
	I = 0
	ak = m.G1
	al = m.Env.PyUnicode_FromStringAndSize(m, ak+99017, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[18]))) = al
	if al == I {
		c = I
		d = 1
		goto a
	}
	J = 0
	y = J
	K = J
	L = J
w:
	am = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(am+123680+y))))
	an = bh & 31
	ao = 0
	z = m.Env.PyUnicode_DecodeUTF8(m, am+123872+K, an, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z
	if z == ao {
		A = z
		goto f
	}
	if uint32(L) < 3 {
		A = z
		goto f
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+48))
	A = bi
f:
	if A != 0 {
		goto x
	}
	c = 0
	d = 1
	goto a
y:
	ar = m.G1
	B = ar + 123872 + ap
	as = m.Env.PyBytes_FromStringAndSize(m, B, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[19]))) = as
	r = 1
	o = 0
	if as == o {
		c = o
		d = r
		goto a
	}
	bk = m.G1
	at = 29
	au = m.Env.PyBytes_FromStringAndSize(m, B+at, at)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[20]))) = au
	if au == 0 {
		c = o
		d = r
		goto a
	}
	bl = m.G1
	av = m.Env.PyBytes_FromStringAndSize(m, B+58, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[21]))) = av
	if av == 0 {
		c = o
		d = r
		goto a
	}
	bm = m.G1
	aw = m.Env.PyBytes_FromStringAndSize(m, B+87, int32(29))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[22]))) = aw
	if aw == 0 {
		c = o
		d = r
		goto a
	}
	N = 100
z:
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn+882452+N)))
	bp = m.Env.PyObject_Hash(m, bo)
	a = m.M
	if bp == -1 {
		c = o
		d = r
		goto a
	}
	ax = N + 4
	if ax != 304 {
		N = ax
		goto z
	}
	bq = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	ay = 1
	s = m.Env.PyTuple_Pack(m, ay, b)
	a = m.M
	if s == 0 {
		goto A
	}
	az = m.G1
	aA = Fn773(m, 0, az+699360, s)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[23]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		aD = aA
		goto B
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[23])))
	aD = bs
B:
	if aD != 0 {
		goto g
	}
A:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == 0 {
		goto g
	}
	c = ay
	d = 1
	goto a
x:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+882452+y+100))) = A
	ap = K + an
	aq = L + 1
	if aq != 47 {
		y = y + 4
		K = ap
		L = aq
		goto w
	}
	goto y
g:
	bu = m.Env.PyErr_Occurred(m)
	a = m.M
	if bu != 0 {
		goto c
	}
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[24])))
	if bw == 0 {
		goto D
	}
	O = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[12])))
	by = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[25])))
	bz = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	bA = m.Env.PyObject_SetAttr(m, bx, by, bz)
	a = m.M
	if bA < 0 {
		goto c
	}
D:
	P = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if P == 0 {
		goto c
	}
	bB = m.G1
	bC = m.Env.PyDict_GetItemString(m, P, bB+47176)
	a = m.M
	if bC != 0 {
		goto E
	}
	aE = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[12])))
	bE = m.Env.PyDict_SetItemString(m, P, aE+47176, bD)
	a = m.M
	if bE < 0 {
		goto c
	}
E:
	f = m.G1
	Q = m.G23
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[27]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = Q
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[30]))) = f + 882736
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[31]))) = f + 882716
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = f + 882664
	bF = Fn774(m)
	a = m.M
	if bF < 0 {
		goto c
	}
	bG = Fn775(m)
	a = m.M
	if bG < 0 {
		goto c
	}
	e = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cE
	bH = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bH
	cF = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = cG
	bI = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bR
	g = 1
	p = Fn776(m, b+48, 17)
	a = m.M
	if p != 0 {
		goto F
	}
	c = g
	d = 7
	goto a
c:
	aZ = 1
	c = aZ
	d = aZ
	goto a
F:
	aF = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[13])))
	bT = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[47])))
	bU = m.Env.PyDict_SetItem(m, bS, bT, p)
	a = m.M
	if 0 <= bU {
		goto G
	}
	h = p
	i = 7
d:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		c = g
		d = i
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		c = g
		d = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = g
	d = i
	goto a
G:
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	t = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[41])))
	bW = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	bX = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[13])))
	bY = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[49])))
	j = Fn777(m, t+699296, bV, bW, bX, bY)
	a = m.M
	if j == 0 {
		c = g
		d = 31
		goto a
	}
	bZ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, j)
	a = m.M
	aI = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[13])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[41])))
	b2 = m.Env.PyDict_SetItem(m, b0, b1, j)
	a = m.M
	if !(0 <= b2) {
		h = j
		i = 31
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	u = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[42])))
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[48])))
	b5 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	b6 = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[50])))
	k = Fn777(m, u+699312, b3, b4, b5, b6)
	a = m.M
	if k == 0 {
		c = g
		d = 39
		goto a
	}
	b7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, k)
	a = m.M
	aL = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[13])))
	b9 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[42])))
	ca = m.Env.PyDict_SetItem(m, b8, b9, k)
	a = m.M
	if !(0 <= ca) {
		h = k
		i = 39
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	v = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[39])))
	cc = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	cd = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	ce = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	l = Fn777(m, v+699328, cb, cc, cd, ce)
	a = m.M
	if l == 0 {
		c = g
		d = 47
		goto a
	}
	cf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, l)
	a = m.M
	aO = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[13])))
	ch = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[39])))
	ci = m.Env.PyDict_SetItem(m, cg, ch, l)
	a = m.M
	if !(0 <= ci) {
		h = l
		i = 47
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	w = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[40])))
	ck = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[48])))
	cl = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[13])))
	cm = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	n = Fn777(m, w+699344, cj, ck, cl, cm)
	a = m.M
	if n == 0 {
		c = g
		d = 55
		goto a
	}
	cn = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, n)
	a = m.M
	aR = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[13])))
	cp = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[40])))
	cq = m.Env.PyDict_SetItem(m, co, cp, n)
	a = m.M
	if !(0 <= cq) {
		h = n
		i = 55
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto l
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto c
	}
	aU = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[13])))
	cs = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[53])))
	ct = m.Env.PyDict_SetItem(m, cr, cs, q)
	a = m.M
	if !(0 <= ct) {
		h = q
		i = 1
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
q:
	cy = m.Env.PyErr_Occurred(m)
	a = m.M
	if cy != 0 {
		goto b
	}
	cz = m.G1
	cA = m.G3
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	m.Env.PyErr_SetString(m, cB, cz+47171)
	a = m.M
	goto b
s:
	a4 = 0
	goto t
}
func Fn979(m *base.Module) int32 {
	a := m.M
	var a4, b, L, a5, N, O, a6, P, Q, a7, R, S, T, a8, U, V int32
	var d, a9, ba, bb, W, c, bc, bd, be, X, Y, bf, Z, aa, bg, ab int32
	var ac, e, bh, bi, ad, ae, bj, af, bk, ag, ah, ai, aj, bl, ak, al int32
	var f, bm, bn, am, an, bo, ao, ap, aq, bp, ar, as, g, bq, br, at int32
	var h, bs, bt, au, bu, i, av, j, bv, bw, aw, k, bx, by, ax, l int32
	var bz, bA, ay, n, bB, bC, az, o, bD, bE, aA, p, bF, bG, aB, q int32
	var bH, bI, aC, r, bJ, bK, aD, s, bL, bM, aE, t, bN, bO, aF, u int32
	var bP, bQ, aG, v, bR, bS, aH, w, bT, bU, aI, x, bV, bW, aJ, y int32
	var bX, bY, aK, z, bZ, b0, aL, A, b1, b2, aM, B, b3, b4, aN, C int32
	var b5, b6, aO, D, b7, b8, aP, E, b9, ca, aQ, F, cb, cc, aR, G int32
	var cd, ce, aS, aT, cf, aU, H, cg, ch, aV, aW, ci, aX, I, cj, ck int32
	var aY, J, cl, cm, aZ, K, cn, co, a0, a1, cp, a2, a3 int32
	a4 = m.G0
	b = a4 - 16
	m.G0 = b
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	N = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[55]))) = N
	if N == 0 {
		goto a
	}
	O = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	P = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57]))) = P
	if P == 0 {
		goto a
	}
	Q = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	R = m.G5
	S = m.Env.PySlice_New(m, a7, R, R)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[59]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[60])))
	U = m.G5
	V = m.Env.PySlice_New(m, U, a8, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[61]))) = V
	if V == 0 {
		goto a
	}
	d = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	ba = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	bb = m.G5
	W = m.Env.PySlice_New(m, a9, ba, bb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = W
	if W == 0 {
		goto a
	}
	c = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = be
	X = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = X
	if X == 0 {
		goto a
	}
	Y = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	Z = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[68]))) = Z
	if Z == 0 {
		goto a
	}
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[58])))
	ab = m.G5
	ac = m.Env.PySlice_New(m, ab, bg, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[69]))) = ac
	if ac == 0 {
		goto a
	}
	e = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bi
	ad = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = ad
	if ad == 0 {
		goto a
	}
	ae = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	af = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[74]))) = af
	if af == 0 {
		goto a
	}
	bk = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bk
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	ai = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[76]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[77])))
	ak = m.G5
	al = m.Env.PySlice_New(m, bl, ak, ak)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[78]))) = al
	if al == 0 {
		goto a
	}
	f = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	am = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[80]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[77])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, ao, bo, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[81]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[82])))
	ar = m.G5
	as = m.Env.PySlice_New(m, ar, bp, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[83]))) = as
	if as == 0 {
		goto a
	}
	g = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = br
	at = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[86]))) = at
	if at == 0 {
		goto a
	}
	h = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bt
	au = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89]))) = au
	if au == 0 {
		goto a
	}
	bu = m.G1
	i = m.G5
	av = m.Env.PySlice_New(m, i, i, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[90]))) = av
	if av == 0 {
		goto a
	}
	j = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bw
	aw = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = aw
	if aw == 0 {
		goto a
	}
	k = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ax = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[96]))) = ax
	if ax == 0 {
		goto a
	}
	l = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bA
	ay = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[99]))) = ay
	if ay == 0 {
		goto a
	}
	n = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	az = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = az
	if az == 0 {
		goto a
	}
	o = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bE
	aA = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[104]))) = aA
	if aA == 0 {
		goto a
	}
	p = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bG
	aB = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[107]))) = aB
	if aB == 0 {
		goto a
	}
	q = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bI
	aC = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))) = aC
	if aC == 0 {
		goto a
	}
	r = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bK
	aD = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111]))) = aD
	if aD == 0 {
		goto a
	}
	s = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bM
	aE = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[113]))) = aE
	if aE == 0 {
		goto a
	}
	t = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bO
	aF = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[115]))) = aF
	if aF == 0 {
		goto a
	}
	u = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bQ
	aG = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118]))) = aG
	if aG == 0 {
		goto a
	}
	v = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bS
	aH = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121]))) = aH
	if aH == 0 {
		goto a
	}
	w = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bU
	aI = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[124]))) = aI
	if aI == 0 {
		goto a
	}
	x = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bW
	aJ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[126]))) = aJ
	if aJ == 0 {
		goto a
	}
	y = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bY
	aK = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[129]))) = aK
	if aK == 0 {
		goto a
	}
	z = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b0
	aL = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[132]))) = aL
	if aL == 0 {
		goto a
	}
	A = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b2
	aM = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135]))) = aM
	if aM == 0 {
		goto a
	}
	B = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b4
	aN = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[136]))) = aN
	if aN == 0 {
		goto a
	}
	C = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b6
	aO = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[139]))) = aO
	if aO == 0 {
		goto a
	}
	D = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b8
	aP = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[141]))) = aP
	if aP == 0 {
		goto a
	}
	E = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ca
	aQ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[143]))) = aQ
	if aQ == 0 {
		goto a
	}
	F = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cc
	aR = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[145]))) = aR
	if aR == 0 {
		goto a
	}
	G = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ce
	aS = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[147]))) = aS
	if aS == 0 {
		goto a
	}
	aT = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cf
	aU = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[149]))) = aU
	if aU == 0 {
		goto a
	}
	H = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ch
	aV = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[152]))) = aV
	if aV == 0 {
		goto a
	}
	aW = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ci
	aX = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[153]))) = aX
	if aX == 0 {
		goto a
	}
	I = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cj
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ck
	aY = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[155]))) = aY
	if aY == 0 {
		goto a
	}
	J = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cm
	aZ = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[158]))) = aZ
	if aZ == 0 {
		goto a
	}
	K = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = co
	a0 = m.Env.PyTuple_FromArray(m, b+4, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[160]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	a2 = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[162]))) = a2
	if a2 != 0 {
		a3 = 0
		goto b
	}
a:
	a3 = -1
b:
	m.G0 = b + 16
	return a3
}
func Fn1642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bx, b, c, by, U, V, ad, bz, bA, k, G, bB, bC, bD, H int32
	var ae, l, af, ag, ah, bE, ai, aj, q, r, bF, W, ak, bG, d, X int32
	var al, bH, e, am, an, ao, ap, h, bI, aq, bJ, Y, bK, z, ar, as int32
	var bL, bM, bN, at, s, au, I, Z, bO, bP, bQ, av, aw, bR, bS, f int32
	var ax, ay, az, aA, bT, bU, J, aB, aa, aC, aD, aE, aF, aG, bV, aH int32
	var aI, bW, bX, bY, aJ, bZ, i, aK, b0, aL, b1, aM, b2, b3, g, aN int32
	var b4, aO, b5, aP, b6, b7, t, aQ, aR, b8, b9, j, aS, aT, aU, aV int32
	var aW, ab, aX, ca, cb, aY, cc, cd, ce, cf, ac, cg, ch, A, aZ, a0 int32
	var K, B, a1, a2, a3, a4, a5, a6, a7, a8, L, N, a9, ba, u, v int32
	var w, x, y, n, O, P, o, p, Q, bb, bc, bd, be, bf, bg, bh int32
	var bi, bj, C, D, R, bk, bl, bm, bn, S, bo, bp, bq, br, bs, bt int32
	var T, ci, cj, ck, bu, bv, bw, E int32
	var cl int64
	_, _, _ = bD, cf, ck
	F = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == F {
		E = F
		goto c
	}
	by = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if U < 0 {
		goto a
	}
	if U == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = T + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = T + 99017
	ci = m.G26
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, T+98397, b+16)
	a = m.M
a:
	bu = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bu {
		goto r
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bv
	if bv != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	bw = m.G1
	Fn1560(m, bw+76845, 50, bw+2901)
	a = m.M
	E = F
c:
	m.G0 = b + 96
	return E
H:
	if k == 0 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = m.Env.PyDict_Size(m, c)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
I:
	bE = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag != bE {
		aH = af
		aI = 0
		goto J
	}
	ai = b + 76
	aj = 0
	q = aj
	r = aj
K:
	bF = m.Env.PyDict_Next(m, c, b+88, b+72, b+92)
	a = m.M
	if bF == 0 {
		goto L
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		d = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = bG
M:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		e = X
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = bH
N:
	if r == 0 {
		goto f
	}
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto f
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = an
	if an != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	if q == 0 {
		goto g
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto g
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	h = 0
	bI = m.Env.PyObject_HasAttrWithError(m, l, d)
	a = m.M
	switch bI + 1 {
	case 0:
		n = h
		O = e
		P = d
		o = h
		p = h
		Q = 57
		goto h
	case 1:
		goto O
	default:
	}
	aq = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[164])))
	Y = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[165])))
	bK = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Y, bK)
	a = m.M
	if z == 0 {
		goto P
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		s = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	s = z
s:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	au = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[166])))
	Z = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[167])))
	if Z != bO {
		goto Q
	}
	av = 24
R:
	aw = *(*int32)(unsafe.Add(a, uint32(I+av)))
	if aw == 0 {
		goto t
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32, int32, int32) int32)(m, I, ai, -2147483646, 0)
	a = m.M
	f = bR
S:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	az = 58
	if f == 0 {
		L = h
		N = az
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	J = m.Env.PyObject_VectorcallMethod(m, bU, b+72, int32(-2147483645), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto i
	}
	aa = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aa
	if aa != 0 {
		aD = aa
		goto U
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
U:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if J == 0 {
		L = h
		N = az
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
v:
	bV = m.Env.PyDict_Size(m, c)
	a = m.M
	if ag == bV {
		q = e
		r = d
		goto K
	}
	aH = e
	aI = d
J:
	bW = m.G1
	bX = m.G6
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	m.Env.PyErr_SetString(m, bY, bW+43941)
	a = m.M
	aJ = 0
	u = aJ
	v = aH
	w = aI
	x = aJ
	y = 56
b:
	n = u
	O = v
	P = w
	o = x
	p = 0
	Q = y
h:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		goto w
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if o == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto k
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bj = m.G1
	Fn1560(m, bj+76845, Q, bj+2901)
	a = m.M
	C = O
	D = P
	R = 0
V:
	if D == 0 {
		goto m
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto m
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	if C == 0 {
		goto n
	}
	bm = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bm {
		goto n
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bn
	if bn != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if S == 0 {
		goto o
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto o
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
o:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		E = R
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = br
	if br != 0 {
		E = R
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	E = R
	goto c
p:
	if l2 != 1 {
		goto G
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	l = H
	goto e
q:
	bz = m.G1
	bA = Fn1635(m, l3, l1+l2<<2, b+72, c, b+68, l2, U, bz+77850, 1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bA < 0 {
		goto H
	}
	if l2 != 0 {
		l = k
		goto e
	}
	if k != 0 {
		l = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 99017
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+98397, b+48)
	a = m.M
	goto a
F:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto q
x:
	u = 0
	v = e
	w = d
	x = h
	y = 58
	goto b
y:
	u = a9
	v = e
	w = d
	x = 0
	y = ba
	goto b
d:
	u = 0
	v = e
	w = d
	x = L
	y = N
	goto b
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	a5 = m.G5
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < a6 {
		a8 = a5
		goto Y
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = a6 + 1
	a8 = a7
Y:
	C = q
	D = r
	R = a8
	goto V
O:
	bZ = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[169])))
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aK + 1
Z:
	b0 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[170])))
	b1 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aM == 0 {
		goto aa
	}
	b2 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, l, aL)
	a = m.M
	g = b2
ab:
	aN = 62
	if g != 0 {
		goto ac
	}
	n = 0
	O = e
	P = d
	o = h
	p = i
	Q = aN
	goto h
P:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ad
	}
	bL = m.G8
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, as, bM)
	a = m.M
	if bN == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	at = Fn1562(m, Y)
	a = m.M
	if at == 0 {
		goto x
	}
	s = at
	goto s
t:
	bS = m.Env.PyObject_VectorcallDict(m, I, ai, int32(-2147483646), int32(0))
	a = m.M
	f = bS
	goto S
Q:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if bP&8 == 0 {
		goto t
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	av = bQ
	goto R
aa:
	b3 = m.Env.PyObject_GetAttr(m, l, aL)
	a = m.M
	g = b3
	goto ab
ac:
	b4 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[171])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aP == 0 {
		goto ae
	}
	b6 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	t = b6
af:
	if t == 0 {
		n = g
		O = e
		P = d
		o = h
		p = i
		Q = aN
		goto h
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	j = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aW = 61
	ab = 0
	if j == ab {
		a9 = ab
		ba = aW
		goto y
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G15
	if aX == ca {
		goto D
	}
	cb = m.G5
	if j == cb {
		goto D
	}
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY + 26609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cc
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, aY+26051, b)
	a = m.M
	u = ab
	v = e
	w = d
	x = j
	y = aW
	goto b
ae:
	b7 = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	t = b7
	goto af
D:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cg = m.G26
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	A = Fn1554(m, ch, b+76, -2147483647, ac)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	K = 60
	if A == 0 {
		a9 = ac
		ba = K
		goto y
	}
	B = 0
	Fn1592(m, A, B, B)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		L = B
		N = K
		goto d
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		L = B
		N = K
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = 0
	v = e
	w = d
	x = B
	y = K
	goto b
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bg, e, s, bh, bi, Q, D, bj, bk, bl, bm, R, E, bn, S int32
	var bo, bp, c, l, o, T, bq, U, F, br, V, bs, bt, p, W, X int32
	var Y, f, Z, bu, bv, aa, bw, ab, ac, bx, by, bz, bA, ad, ae, bB int32
	var bC, af, bD, ag, bE, ah, bF, bG, ai, aj, bH, bI, ak, al, bJ, am int32
	var an, bK, bL, bM, ao, bN, ap, aq, bO, bP, ar, as, bQ, at, bR, au int32
	var bS, av, bT, bU, bV, bW, bX, bY, bZ, b0, b1, b2, q, b3, aw, b4 int32
	var ax, G, b5, ay, b6, b7, b, r, n, b8, az, H, b9, aA, ca, cb int32
	var d, aB, cc, t, cd, ce, cf, aC, cg, aD, aE, ch, ci, cj, ck, aF int32
	var aG, cl, aH, aI, cm, aJ, cn, aK, co, aL, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, cy, I, cz, aM, aN, cA, aO, aP, cB, cC, cD, aQ, cE int32
	var aR, aS, cF, cG, aT, cH, cI, cJ, aU, aV, cK, aW, cL, aX, cM, aY int32
	var cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, k, cX, u, v, aZ, g int32
	var h, i, j, cY, a0, w, J, a1, a2, x, a3, a4, y, a5, a6, z int32
	var K, a7, a8, A, a9, ba, B, bb, bc, C int32
	var bd, L, cZ, c0, c1, be, N, c2, bf, O, c3 float64
	_, _, _ = b1, cx, cV
	P = 0
	bg = m.G0
	e = bg - 48
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bh {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		C = P
	}
k:
	m.G0 = e + 48
	return C
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto u
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if B == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	C = A
	goto k
v:
	if 1073741823 < K {
		goto w
	}
	a8 = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	A = a7
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	K = z
	a7 = c
	goto v
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	C = x
	goto k
y:
	if 1073741823 < J {
		goto z
	}
	a2 = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
z:
	x = a1
	goto e
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	J = w
	a1 = b
	goto y
a:
	Fn2275(m, j)
	a = m.M
	Fn2275(m, h)
	a = m.M
	Fn2275(m, g)
	a = m.M
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cY == 0 {
		goto J
	}
	a0 = m.G1
	Fn2451(m)
	a = m.M
	Fn2297(m, a0+20676, i, a0+2516)
	a = m.M
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2308(m, l0)
	a = m.M
	C = P
	goto k
f:
	aZ = 0
	g = aZ
	h = aZ
	i = u
	j = v
	goto a
A:
	b4 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[173])))
	G = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b5 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if ay == 0 {
		goto K
	}
	b6 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, G, ax)
	a = m.M
	b = b6
L:
	r = 488
	n = 0
	if b == n {
		u = r
		v = n
		goto f
	}
	b8 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[175])))
	H = *(*int32)(unsafe.Add(a, uint32(s)+8))
	b9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aA == 0 {
		goto M
	}
	ca = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, H, az)
	a = m.M
	d = ca
N:
	if d != 0 {
		goto O
	}
	g = b
	h = 0
	i = r
	j = n
	goto a
B:
	u = aw
	v = 0
	goto f
I:
	if l2 != 0 {
		goto A
	}
	aw = 488
	goto B
H:
	if l2 != 0 {
		goto A
	}
	aw = 486
	goto B
G:
	bi = m.G5
	if l2 == bi {
		goto P
	}
	Q = 484
	D = 0
	if l2 == D {
		u = Q
		v = D
		goto f
	}
	bj = m.G1
	bk = m.G26
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	m.Env.PyErr_SetString(m, bl, bj+35711)
	a = m.M
	u = Q
	v = D
	goto f
P:
	bm = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[173])))
	E = *(*int32)(unsafe.Add(a, uint32(s)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(E)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if S == 0 {
		goto Q
	}
	bo = m.T0[S].(func(*base.Module, int32, int32) int32)(m, E, R)
	a = m.M
	c = bo
R:
	l = 486
	o = 0
	if c != 0 {
		goto S
	}
	T = 0
	g = o
	h = T
	i = l
	j = T
	goto a
Q:
	bp = m.Env.PyObject_GetAttr(m, E, R)
	a = m.M
	c = bp
	goto R
S:
	bq = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[174])))
	F = *(*int32)(unsafe.Add(a, uint32(s)+8))
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	V = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if V == 0 {
		goto T
	}
	bs = m.T0[V].(func(*base.Module, int32, int32) int32)(m, F, U)
	a = m.M
	p = bs
U:
	if p != 0 {
		goto V
	}
	g = o
	h = 0
	i = l
	j = c
	goto a
T:
	bt = m.Env.PyObject_GetAttr(m, F, U)
	a = m.M
	p = bt
	goto U
V:
	W = m.Env.PyObject_Size(m, p)
	a = m.M
	if W == -1 {
		g = o
		h = p
		i = l
		j = c
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < X {
		goto C
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = Y
	if Y != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	f = m.Env.PyLong_FromSsize_t(m, W)
	a = m.M
	if f == 0 {
		g = o
		h = 0
		i = l
		j = c
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G12
	if Z != bu {
		goto W
	}
	bv = m.G5
	if f == bv {
		goto X
	}
	aa = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(aa) {
		goto Y
	}
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ab = bw * (1 - aa&3)
	if ab != 0 {
		goto Z
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if ac <= 1073741823 {
		goto aa
	}
	A = c
	goto d
c:
	if q == 0 {
		g = o
		h = f
		i = l
		j = c
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)))
	K = b3
	a7 = q
	goto v
W:
	bH = m.G11
	if Z != bH {
		goto ab
	}
	bI = m.G5
	if f == bI {
		goto p
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(ak) {
		goto ac
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(al) {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	am = bJ * (1 - al&3)
	if am != 0 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an <= 1073741823 {
		goto ae
	}
	A = c
	goto d
X:
	bz = m.G5
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bA)+48))
	if ad == 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if ae == 0 {
		goto g
	}
	bB = m.G43
	bC = m.G5
	af = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, bC)
	a = m.M
	if bB != af {
		q = af
		goto c
	}
	bD = m.G43
	ag = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ag {
		goto g
	}
	bE = m.G43
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ah
	if ah != 0 {
		goto g
	}
	bF = m.G43
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
g:
	bG = m.G1
	ai = 0
	aj = m.G5
	Fn2384(m, c, aj, bG+98309, ai)
	a = m.M
	g = ai
	h = aj
	i = l
	j = c
	goto a
q:
	cZ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	by = m.Env.PyFloat_FromDouble(m, base.F64_sub(cZ, L))
	a = m.M
	q = by
	goto c
Z:
	L = base.F64_convert_i32_s(ab)
	goto q
Y:
	bd = m.Env.PyLong_AsDouble(m, f)
	a = m.M
	if base.F64_ne(bd, float64(-1)) != 0 {
		L = bd
		goto q
	}
	bx = m.Env.PyErr_Occurred(m)
	a = m.M
	if bx == 0 {
		L = float64(-1)
		goto q
	}
	g = o
	h = f
	i = l
	j = c
	goto a
aa:
	z = ac + 1
	goto m
ab:
	b2 = m.Env.PyNumber_Subtract(m, c, f)
	a = m.M
	q = b2
	goto c
p:
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bP)+48))
	if ar == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	if as == 0 {
		goto h
	}
	bQ = m.G43
	at = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	if bQ != at {
		q = at
		goto c
	}
	bR = m.G43
	au = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < au {
		goto h
	}
	bS = m.G43
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = av
	if av != 0 {
		goto h
	}
	bT = m.G43
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	bU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bV
	bY = m.G1
	*(*int32)(unsafe.Add(a, uint32(e))) = e + 44
	bZ = m.G26
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, bY+98797, e)
	a = m.M
	g = o
	h = f
	i = l
	j = c
	goto a
D:
	bN = m.G11
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+48))
	if ap == 0 {
		goto p
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq == 0 {
		goto p
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	q = bO
	goto c
ac:
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if bM&1 == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if ao <= 1073741823 {
		goto af
	}
	A = c
	goto d
ad:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bL = m.Env.PyLong_FromSsize_t(m, bK*(1-ak&3)-am)
	a = m.M
	q = bL
	goto c
ae:
	z = an + 1
	goto m
af:
	z = ao + 1
	goto m
K:
	b7 = m.Env.PyObject_GetAttr(m, G, ax)
	a = m.M
	b = b7
	goto L
M:
	cb = m.Env.PyObject_GetAttr(m, H, az)
	a = m.M
	d = cb
	goto N
O:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cc = m.G12
	if aB != cc {
		goto ag
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G12
	if t != cd {
		goto ah
	}
	c0 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	c1 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	ce = m.Env.PyFloat_FromDouble(m, base.F64_sub(c0, c1))
	a = m.M
	k = ce
b:
	if k == 0 {
		g = b
		h = d
		i = r
		j = n
		goto a
	}
	cX = *(*int32)(unsafe.Add(a, uint32(b)))
	J = cX
	a1 = k
	goto y
ag:
	cy = m.G11
	if aB != cy {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cz = m.G11
	if I != cz {
		goto aj
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aM) {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aN) {
		goto E
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = cA * (1 - aN&3)
	if aO != 0 {
		goto al
	}
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	if aP <= 1073741823 {
		goto am
	}
	x = b
	goto e
ah:
	cf = m.G11
	if t != cf {
		goto an
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(aC) {
		goto ao
	}
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = cg * (1 - aC&3)
	if aD != 0 {
		goto ap
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)))
	if aE <= 1073741823 {
		goto aq
	}
	x = b
	goto e
an:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+87)))
	if cj&1 == 0 {
		goto r
	}
	ck = m.G12
	aF = *(*int32)(unsafe.Add(a, uint32(ck)+48))
	if aF == 0 {
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto r
	}
	cl = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	k = cl
	goto b
s:
	c2 = *(*float64)(unsafe.Add(a, uint32(b)+8))
	ci = m.Env.PyFloat_FromDouble(m, base.F64_sub(c2, N))
	a = m.M
	k = ci
	goto b
ap:
	N = base.F64_convert_i32_s(aD)
	goto s
ao:
	be = m.Env.PyLong_AsDouble(m, d)
	a = m.M
	if base.F64_ne(be, float64(-1)) != 0 {
		N = be
		goto s
	}
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		N = float64(-1)
		goto s
	}
	g = b
	h = d
	i = r
	j = n
	goto a
aq:
	w = aE + 1
	goto o
r:
	aH = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if aH == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto i
	}
	cm = m.G43
	aJ = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	if cm != aJ {
		k = aJ
		goto b
	}
	cn = m.G43
	aK = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < aK {
		goto i
	}
	co = m.G43
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = aL
	if aL != 0 {
		goto i
	}
	cp = m.G43
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	cq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ct
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cr
	cu = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 44
	cv = m.G26
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, cu+98797, e+16)
	a = m.M
	g = b
	h = d
	i = r
	j = n
	goto a
ai:
	cW = m.Env.PyNumber_Subtract(m, b, d)
	a = m.M
	k = cW
	goto b
t:
	aU = *(*int32)(unsafe.Add(a, uint32(I)+48))
	if aU == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto j
	}
	cK = m.G43
	aW = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	if cK != aW {
		k = aW
		goto b
	}
	cL = m.G43
	aX = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < aX {
		goto j
	}
	cM = m.G43
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = aY
	if aY != 0 {
		goto j
	}
	cN = m.G43
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 45
	cO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = cR
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = cP
	cS = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = e + 44
	cT = m.G26
	cU = *(*int32)(unsafe.Add(a, uint32(cT)))
	cV = m.Env.PyErr_Format(m, cU, cS+98797, e+32)
	a = m.M
	g = b
	h = d
	i = r
	j = n
	goto a
aj:
	cG = m.G12
	if I != cG {
		goto t
	}
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aT) {
		goto ar
	}
	cH = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = base.F64_convert_i32_s(cH * (1 - aT&3))
F:
	c3 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	cJ = m.Env.PyFloat_FromDouble(m, base.F64_sub(O, c3))
	a = m.M
	k = cJ
	goto b
E:
	cE = m.G11
	aR = *(*int32)(unsafe.Add(a, uint32(cE)+48))
	if aR == 0 {
		goto t
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if aS == 0 {
		goto t
	}
	cF = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, b, d)
	a = m.M
	k = cF
	goto b
ak:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if cD&1 == 0 {
		goto E
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(b)))
	if aQ <= 1073741823 {
		goto as
	}
	x = b
	goto e
al:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = m.Env.PyLong_FromSsize_t(m, cB*(1-aM&3)-aO)
	a = m.M
	k = cC
	goto b
am:
	w = aP + 1
	goto o
as:
	w = aQ + 1
	goto o
ar:
	bf = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(bf, float64(-1)) != 0 {
		O = bf
		goto F
	}
	cI = m.Env.PyErr_Occurred(m)
	a = m.M
	if cI != 0 {
		g = b
		h = d
		i = r
		j = n
		goto a
	}
	O = float64(-1)
	goto F
}
func Fn3901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, Q, R, X, bt, bu, l, H, bv, bw, bx, I, Y int32
	var i, by, Z, bz, aa, bA, J, bB, bC, bD, ab, ac, bE, g, ad, bF int32
	var ae, bG, af, bH, bI, c, S, ag, ah, ai, v, aj, bJ, bK, d, ak int32
	var al, am, an, ao, ap, w, aq, bL, bM, e, ar, as, at, au, av, aw int32
	var K, bN, bO, bP, bQ, ax, ay, az, aA, aB, aC, aD, aE, bR, T, bS int32
	var x, aF, aG, bT, bU, bV, aH, aI, aJ, n, aK, f, bW, aL, bX, aM int32
	var bY, bZ, h, b0, aN, b1, aO, b2, b3, j, aP, aQ, aR, aS, s, b4 int32
	var b5, U, V, aT, aU, aV, aW, aX, t, o, aY, b6, p, aZ, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, y, u, z, A, q, bc int32
	var bd, be, bf, B, C, D, bg, bh, E, F, L, N, bi, bj, O, bk int32
	var bl, r, bm, bn, k, P, bo, bp, bq, G int32
	var b7 int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == W {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 25407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 99017
	bB = m.G26
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, J+98397, b)
	a = m.M
a:
	bq = m.G1
	Fn3770(m, bq+25388, 271, bq+3699)
	a = m.M
	G = 0
d:
	m.G0 = b + 80
	return G
o:
	if g != 0 {
		goto J
	}
	ad = m.G1
	Fn3770(m, ad+25388, 272, ad+3699)
	a = m.M
	k = 0
e:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		G = k
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bo {
		G = k
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bp
	if bp != 0 {
		G = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	G = k
	goto d
K:
	bE = m.Env.PyObject_GetAttr(m, i, Z)
	a = m.M
	g = bE
	goto o
L:
	if l == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
f:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[177])))
	bz = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto K
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, i, Z)
	a = m.M
	g = bA
	goto o
m:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	i = I
	goto f
n:
	bt = m.G1
	bu = Fn3867(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bt+25407)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < 0 {
		goto L
	}
	if l2 != 0 {
		i = l
		goto f
	}
	if l != 0 {
		i = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 25407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 99017
	bv = m.G26
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, H+98397, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
J:
	bF = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[178])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if af == 0 {
		goto O
	}
	bH = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	c = bH
P:
	if c != 0 {
		goto Q
	}
	S = 0
	y = 272
	u = g
	z = S
	A = S
	q = S
g:
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	if q == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	if A == 0 {
		E = y
		F = z
		goto i
	}
	B = y
	C = z
	D = A
q:
	bg = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bg {
		E = B
		F = C
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bh
	if bh != 0 {
		E = B
		F = C
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	E = B
	F = C
i:
	if F == 0 {
		O = E
		goto j
	}
	L = E
	N = F
R:
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		O = L
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		O = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	O = L
j:
	bk = m.G1
	Fn3770(m, bk+25388, O, bk+3699)
	a = m.M
	bl = 0
	if c != 0 {
		r = bl
		goto c
	}
	k = bl
	goto e
O:
	bI = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	c = bI
	goto P
c:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		k = r
		goto e
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		k = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = r
	goto e
r:
	r = 0
	goto c
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto s
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
S:
	v = m.Env.PyDict_New(m)
	a = m.M
	if v == 0 {
		B = 274
		C = 0
		D = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	aj = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, bK, b+64, int32(-2147483645), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto t
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	am = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < am {
		goto u
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = an
	if an != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	if d != 0 {
		goto T
	}
	n = 274
b:
	aK = m.G1
	Fn3770(m, aK+25388, n, aK+3699)
	a = m.M
	goto r
k:
	bW = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[184])))
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aM == 0 {
		goto U
	}
	bY = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, i, aL)
	a = m.M
	h = bY
V:
	if h != 0 {
		goto W
	}
	L = 277
	N = f
	goto R
T:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
X:
	ap = 0
	w = m.Env.PyList_New(m, ap)
	a = m.M
	if w == 0 {
		y = 274
		u = d
		z = ap
		A = 0
		q = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	aq = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483645), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	K = 274
	if e == 0 {
		n = K
		goto b
	}
	bN = m.G33
	if e == bN {
		goto y
	}
	bO = m.G34
	if e == bO {
		goto y
	}
	bP = m.G5
	if e != bP {
		goto Y
	}
y:
	bQ = m.G33
	ay = base.B2i32(e == bQ)
Z:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if ay == 0 {
		goto aa
	}
	aB = m.G33
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		r = aB
		goto c
	}
	aD = m.G33
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	r = aD
	goto c
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		n = K
		goto b
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		n = K
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = K
	goto b
Y:
	ax = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if ax < 0 {
		goto ab
	}
	ay = ax
	goto Z
aa:
	aE = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[182])))
	T = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[183])))
	bS = *(*int32)(unsafe.Add(a, uint32(T)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bR, T, bS)
	a = m.M
	if x == 0 {
		goto ac
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		f = x
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aF + 1
	f = x
	goto k
ac:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	bT = m.G8
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aG, bU)
	a = m.M
	if bV != 0 {
		goto ad
	}
	n = 276
	goto b
A:
	aH = Fn3773(m, T)
	a = m.M
	if aH != 0 {
		f = aH
		goto k
	}
	n = 276
	goto b
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	bZ = m.Env.PyObject_GetAttr(m, i, aL)
	a = m.M
	h = bZ
	goto V
W:
	b0 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[185])))
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aO == 0 {
		goto ae
	}
	b2 = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, h, aN)
	a = m.M
	j = b2
af:
	if j != 0 {
		goto ag
	}
	aP = 0
	y = 277
	u = h
	z = f
	A = aP
	q = aP
	goto g
ae:
	b3 = m.Env.PyObject_GetAttr(m, h, aN)
	a = m.M
	j = b3
	goto af
ag:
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
	aS = 0
	s = m.Env.PySet_New(m, aS)
	a = m.M
	if s == 0 {
		B = 277
		C = f
		D = j
		goto q
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G32
	if b4 == b5 {
		goto ah
	}
	aX = b + 68
	t = f
	o = aS
	aY = -2147483647
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	b6 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[186])))
	if p == 0 {
		goto aj
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ + 1
ak:
	a0 = m.Env.PyObject_Vectorcall(m, t, aX, aY, p)
	a = m.M
	if o == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		goto F
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
F:
	if a0 != 0 {
		r = a0
		goto c
	}
	bb = m.G1
	Fn3770(m, bb+25388, 276, bb+3699)
	a = m.M
	goto r
ah:
	U = *(*int32)(unsafe.Add(a, uint32(f)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aT {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aT + 1
al:
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	aX = b + 64
	t = U
	o = V
	aY = 2
	goto ai
aj:
	y = 276
	u = s
	z = t
	A = j
	q = o
	goto g
}
func Fn3918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bE, b, bF, Q, R, ae, bG, bH, s, G, bI, bJ, bK, H, af int32
	var t, c, ag, I, bL, bM, bN, ah, ai, aj, bO, bP, ak, al, J, am int32
	var bQ, an, K, e, S, ao, f, d, bR, bS, ap, v, bT, T, aq, U int32
	var ar, as, V, bU, W, X, at, au, bV, bW, bX, av, aw, ax, u, ay int32
	var bY, az, g, h, bZ, b0, Y, aA, b1, L, Z, aB, b2, N, aC, aD int32
	var aE, aF, b3, aG, aH, aI, aJ, aK, aL, b4, b5, b6, B, C, aM, aN int32
	var aO, aP, aQ, j, aR, aS, aT, b7, aa, b8, D, aU, aV, b9, ca, cb int32
	var aW, i, cc, aX, cd, aY, ce, cf, w, aZ, cg, ch, ab, ac, a0, a1 int32
	var a2, a3, E, a4, x, a5, a6, O, a7, a8, a9, ba, bb, bc, bd, be int32
	var bf, ci, bg, bh, k, l, n, y, z, A, bi, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, o, p, q, bv, bw, bx, by, bz, bA int32
	var r, P, bB, bC, bD, F int32
	var cj int64
	_, _ = bK, bN
	ad = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bF = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cj
	if l3 == ad {
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 41592
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 99017
	bL = m.G26
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+98397, b)
	a = m.M
a:
	bD = m.G1
	Fn3770(m, bD+41573, 492, bD+3699)
	a = m.M
	F = 0
d:
	m.G0 = b + 80
	return F
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		F = r
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bB {
		F = r
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bC
	if bC != 0 {
		F = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = r
	goto d
J:
	aj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bO = m.G22
	if aj == bO {
		goto K
	}
	bP = m.G16
	if aj != bP {
		goto L
	}
K:
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ak {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ak + 1
M:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	e = t
	S = al
N:
	ao = 0
	f = ao
	d = ao
O:
	if S != 0 {
		goto P
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bS = m.G22
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bR != bS {
		goto Q
	}
	if ap <= v {
		goto e
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bT+v<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if aq < 1073741824 {
		as = aq
		V = T
		goto u
	}
	W = v
	X = T
v:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W + 1
	j = X
R:
	if f == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[182])))
	aa = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[188])))
	b8 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b7, aa, b8)
	a = m.M
	if D == 0 {
		goto S
	}
	aU = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aU {
		i = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aU + 1
	i = D
w:
	cc = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[189])))
	cd = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aY == 0 {
		goto T
	}
	ce = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, j, aX)
	a = m.M
	w = ce
U:
	aZ = 495
	if w != 0 {
		goto V
	}
	k = 0
	l = i
	n = e
	y = j
	z = d
	A = aZ
c:
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	if k == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bo = m.G1
	Fn3770(m, bo+41573, A, bo+3699)
	a = m.M
	bt = y
	bu = z
W:
	o = 0
	p = bt
	q = bu
f:
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bv {
		goto y
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bw
	if bw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if p == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		r = o
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bz {
		r = o
		goto b
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bA
	if bA != 0 {
		r = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = o
	goto b
X:
	if s == 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ah {
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ai
	if ai != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
k:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto J
	}
	ag = m.G1
	Fn3770(m, ag+41573, 493, ag+3699)
	a = m.M
	r = 0
	goto b
s:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	t = H
	goto k
t:
	bG = m.G1
	bH = Fn3867(m, l3, l1+l2<<2, b+64, b+60, l2, Q, bG+41592)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto X
	}
	if l2 != 0 {
		t = s
		goto k
	}
	if s != 0 {
		t = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 41592
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 99017
	bI = m.G26
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, G+98397, b+32)
	a = m.M
	goto a
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ae {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ae + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto t
z:
	bs = m.G1
	Fn3770(m, bs+41573, bp, bs+3699)
	a = m.M
	bt = bq
	bu = br
	goto W
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = -1
	J = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if J == 0 {
		am = 0
		bp = 494
		bq = am
		br = am
		goto z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(J)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	if an != 0 {
		e = J
		S = an
		goto N
	}
	K = 0
	k = K
	l = K
	n = J
	y = K
	z = K
	A = 494
	goto c
A:
	bh = 0
	k = bh
	l = bh
	n = e
	y = j
	z = d
	A = bg
	goto c
B:
	bg = 495
	goto A
aa:
	k = 0
	l = bf
	n = e
	y = j
	z = O
	A = 496
	goto c
e:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	u = m.Env.PyDict_New(m)
	a = m.M
	if u != 0 {
		goto ab
	}
	bp = 497
	bq = f
	br = d
	goto z
P:
	at = m.T0[S].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if at != 0 {
		j = at
		goto R
	}
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto e
	}
	bV = m.G37
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = Fn3794(m, au, bW)
	a = m.M
	if bX != 0 {
		goto ac
	}
	av = 0
	k = av
	l = av
	n = e
	y = f
	z = d
	A = 494
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(V))) = as + 1
	bU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	W = bU
	X = V
	goto v
Q:
	if ap <= v {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(e+16+v<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ar {
		W = v
		X = U
		goto v
	}
	as = ar
	V = U
	goto u
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
ab:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	bY = m.Env.PyDict_Size(m, c)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
ad:
	g = 0
	h = ay
ae:
	bZ = m.Env.PyDict_Size(m, c)
	a = m.M
	if bY != bZ {
		goto af
	}
	b0 = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aA {
		L = Y
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aA + 1
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	L = b1
ah:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aB = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aB {
		N = Z
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = b2
ai:
	if g == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto m
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	b3 = m.Env.PyDict_SetItem(m, u, N, L)
	a = m.M
	if b3 == 0 {
		g = L
		h = N
		goto ae
	}
	B = L
	C = N
aj:
	if B == 0 {
		goto n
	}
	aM = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aM {
		goto n
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aN
	if aN != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	aO = 0
	if C == aO {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
o:
	k = c
	l = aO
	n = u
	y = f
	z = d
	A = 497
	goto c
af:
	b4 = m.G1
	b5 = m.G6
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	m.Env.PyErr_SetString(m, b6, b4+43941)
	a = m.M
	B = g
	C = h
	goto aj
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto D
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if g == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if h == 0 {
		o = u
		p = f
		q = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		o = u
		p = f
		q = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		o = u
		p = f
		q = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = u
	p = f
	q = d
	goto f
S:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ak
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aW = Fn3773(m, aa)
	a = m.M
	if aW == 0 {
		goto B
	}
	i = aW
	goto w
T:
	cf = m.Env.PyObject_GetAttr(m, j, aX)
	a = m.M
	w = cf
	goto U
V:
	cg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ch = m.G32
	if cg == ch {
		goto al
	}
	E = i
	a4 = -2147483647
	x = 0
	a5 = b + 68
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	a6 = 0
	O = Fn3766(m, E, a5, a4, a6)
	a = m.M
	if x == a6 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	if O == 0 {
		bg = aZ
		goto A
	}
	if d == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	bf = 0
	ci = m.Env.PyDict_SetItem(m, c, O, j)
	a = m.M
	if bf <= ci {
		f = j
		d = O
		goto O
	}
	goto aa
al:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < a0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = a0 + 1
an:
	a1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a1 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a1 + 1
ao:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	E = ab
	a4 = 2
	x = ac
	a5 = b + 64
	goto am
}
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b4, b, b5, i, b6, au, b7, b8, b9, ca, cb, cc, cd, ce, av, cf int32
	var cg, aw, ax, ay, ch, aa, ci, v, az, aA, cj, ck, cl, aB, f, cm int32
	var aC, ab, cn, aD, co, cp, r, aE, cq, cr, ac, ad, aF, aG, aH, aI int32
	var w, aJ, aK, s, d, aL, aM, aN, aO, aP, aQ, O, cs, ct, cu, cv int32
	var aR, aS, aT, aU, cw, aV, cx, ae, cy, x, aW, aX, cz, cA, cB, aY int32
	var cC, af, cD, y, aZ, a0, cE, cF, cG, a1, a2, a3, e, h, cH, a4 int32
	var ag, cI, a5, cJ, cK, j, a6, a7, cL, cM, cN, a8, a9, cO, ba, ah int32
	var cP, bb, cQ, cR, k, cS, cT, ai, aj, bc, bd, be, bf, l, t, bg int32
	var bh, cU, cV, n, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var P, bu, bv, bw, bx, by, g, cW, bz, ak, cX, bA, cY, cZ, o, c0 int32
	var c1, al, am, bB, bC, bD, bE, p, bF, u, bG, c2, c3, q, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, an, bR, bS, bT, ao, ap, aq, ar int32
	var as, z, A, B, C, D, bU, bV, E, F, G, H, Q, R, S, T int32
	var bW, bX, I, J, K, U, V, W, bY, bZ, L, N, X, Y, b0, b1 int32
	var c, at, c4, b2, Z, b3 int32
	b4 = m.G0
	b = b4 - 16
	m.G0 = b
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b5 != 0 {
		b3 = 0
		goto G
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b6 = m.G5
	if l2 == b6 {
		goto H
	}
	au = 11
	if l2 == 0 {
		c = au
		goto a
	}
	b7 = m.G1
	b8 = m.G26
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+60006)
	a = m.M
	c = au
a:
	at = 0
	c4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if c4 == at {
		Z = at
		goto c
	}
	b2 = m.G1
	Fn5226(m)
	a = m.M
	Fn5119(m, b2+38722, c, b2+1501)
	a = m.M
	Z = at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5129(m, l0)
	a = m.M
	b3 = Z
G:
	m.G0 = b + 16
	return b3
H:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[190])))
	cd = m.Env.PyObject_GetOptionalAttr(m, cb, cc, b)
	a = m.M
	if cd != 0 {
		goto I
	}
	ce = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(ce)))
	if 1073741823 < av {
		goto J
	}
	cf = m.G5
	*(*int32)(unsafe.Add(a, uint32(cf))) = av + 1
J:
	cg = m.G5
	ax = cg
K:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ax
	ay = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[191])))
	aa = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[192])))
	ci = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, ch, aa, ci)
	a = m.M
	if v == 0 {
		goto L
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		f = v
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = az + 1
	f = v
k:
	cm = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[193])))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cn = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if aD == 0 {
		goto M
	}
	co = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, ab, aC)
	a = m.M
	r = co
N:
	if r != 0 {
		goto O
	}
	aE = 0
	Q = f
	R = 13
	S = aE
	T = aE
P:
	bW = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bW {
		I = R
		J = S
		K = T
		goto d
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bX
	if bX != 0 {
		I = R
		J = S
		K = T
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	I = R
	J = S
	K = T
d:
	if J == 0 {
		L = I
		N = K
		goto e
	}
	U = I
	V = J
	W = K
Q:
	bY = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bY {
		L = U
		N = W
		goto e
	}
	bZ = bY + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bZ
	if bZ != 0 {
		L = U
		N = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	L = U
	N = W
e:
	if N == 0 {
		c = L
		goto a
	}
	X = L
	Y = N
R:
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < b0 {
		c = X
		goto a
	}
	b1 = b0 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = b1
	if b1 != 0 {
		c = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	c = X
	goto a
I:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if aw != 0 {
		ax = aw
		goto K
	}
	c = 12
	goto a
L:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto l
	}
	cj = m.G8
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aA, ck)
	a = m.M
	if cl != 0 {
		goto S
	}
	c = 13
	goto a
l:
	aB = Fn5160(m, aa)
	a = m.M
	if aB != 0 {
		f = aB
		goto k
	}
	c = 13
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	cp = m.Env.PyObject_GetAttr(m, ab, aC)
	a = m.M
	r = cp
	goto N
O:
	cq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cr = m.G32
	if cq == cr {
		goto T
	}
	w = f
	aJ = -2147483647
	aK = b + 4
	s = 0
U:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	d = Fn5145(m, w, aK, aJ)
	a = m.M
	if s == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	aN = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aN {
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aO
	if aO != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	O = 13
	if d == 0 {
		c = O
		goto a
	}
	cs = m.G33
	if d == cs {
		goto o
	}
	ct = m.G34
	if d == ct {
		goto o
	}
	cu = m.G5
	if d != cu {
		goto V
	}
o:
	cv = m.G33
	aS = base.B2i32(d == cv)
W:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto p
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	cw = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[191])))
	if aS != 0 {
		goto X
	}
	cx = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[196])))
	cy = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aV, ae, cy)
	a = m.M
	if x == 0 {
		goto Y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aW {
		g = x
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aW + 1
	g = x
q:
	cW = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[193])))
	ak = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(cX)+72))
	if bA == 0 {
		goto Z
	}
	cY = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, ak, bz)
	a = m.M
	o = cY
aa:
	if o != 0 {
		goto ab
	}
	U = 14
	V = g
	W = 0
	goto Q
T:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aG + 1
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	w = ac
	aJ = 2
	aK = b
	s = ad
	goto U
b:
	if E == 0 {
		I = F
		J = G
		K = H
		goto d
	}
	Q = E
	R = F
	S = G
	T = H
	goto P
g:
	bU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bU {
		E = z
		F = A
		G = B
		H = D
		goto b
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bV
	if bV != 0 {
		E = z
		F = A
		G = B
		H = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	E = z
	F = A
	G = B
	H = D
	goto b
s:
	if ar == 0 {
		E = ao
		F = ap
		G = aq
		H = as
		goto b
	}
	z = ao
	A = ap
	B = aq
	C = ar
	D = as
	goto g
h:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h != 0 {
		goto ae
	}
	X = 16
	Y = e
	goto R
af:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		c = O
		goto a
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		c = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = O
	goto a
V:
	aR = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aR < 0 {
		goto af
	}
	aS = aR
	goto W
X:
	cC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[194])))
	cD = *(*int32)(unsafe.Add(a, uint32(af)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aV, af, cD)
	a = m.M
	if y == 0 {
		goto ag
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		e = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ + 1
	e = y
	goto h
Y:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto t
	}
	cz = m.G8
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = m.Env.PyErr_GivenExceptionMatches(m, aX, cA)
	a = m.M
	if cB != 0 {
		goto ah
	}
	c = 14
	goto a
t:
	aY = Fn5160(m, ae)
	a = m.M
	if aY != 0 {
		g = aY
		goto q
	}
	c = 14
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
ag:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto u
	}
	cE = m.G8
	cF = *(*int32)(unsafe.Add(a, uint32(cE)))
	cG = m.Env.PyErr_GivenExceptionMatches(m, a0, cF)
	a = m.M
	if cG != 0 {
		goto ai
	}
	c = 15
	goto a
u:
	a1 = Fn5160(m, af)
	a = m.M
	if a1 != 0 {
		e = a1
		goto h
	}
	c = 15
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
ae:
	cH = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[195])))
	ag = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if a5 == 0 {
		goto aj
	}
	cJ = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, ag, a4)
	a = m.M
	j = cJ
ak:
	a6 = 16
	if j == 0 {
		goto v
	}
	a7 = 0
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[195])))
	cN = m.Env.PyDict_SetItem(m, h, cM, j)
	a = m.M
	if cN < a7 {
		z = j
		A = a6
		B = a7
		C = h
		D = e
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto w
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	cO = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cO)+uint32(_consts[193])))
	ah = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cP)+72))
	if bb == 0 {
		goto al
	}
	cQ = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ah, ba)
	a = m.M
	k = cQ
am:
	if k == 0 {
		goto v
	}
	cS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cT = m.G32
	if cS == cT {
		goto an
	}
	l = 0
	t = e
	bg = b | 4
	bh = -2147483647
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	cU = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cU
	cV = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(cV)+uint32(_consts[197])))
	if n == 0 {
		bu = k
		bv = l
		bw = h
		bx = t
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bi {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bi + 1
aq:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, n)
	a = m.M
	if l == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	bm = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bm {
		goto x
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bn
	if bn != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	bq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bq {
		goto z
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = br
	if br != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		goto A
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bj != 0 {
		Z = bj
		goto c
	}
	P = 0
	bu = P
	bv = P
	bw = P
	bx = P
ap:
	ao = bu
	ap = 15
	aq = bv
	ar = bw
	as = bx
	goto s
aj:
	cK = m.Env.PyObject_GetAttr(m, ag, a4)
	a = m.M
	j = cK
	goto ak
v:
	by = 0
	z = by
	A = a6
	B = by
	C = h
	D = e
	goto g
al:
	cR = m.Env.PyObject_GetAttr(m, ah, ba)
	a = m.M
	k = cR
	goto am
an:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bc {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = bc + 1
ar:
	bd = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bd {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bd + 1
as:
	be = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	l = aj
	t = ai
	bg = b
	bh = 2
	goto ao
Z:
	cZ = m.Env.PyObject_GetAttr(m, ak, bz)
	a = m.M
	o = cZ
	goto aa
ab:
	c0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c1 = m.G32
	if c0 == c1 {
		goto at
	}
	p = 0
	bF = b + 4
	u = g
	bG = -2147483648
au:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	c2 = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c2
	c3 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c3)+uint32(_consts[197])))
	if q == 0 {
		bR = p
		bS = u
		bT = o
		goto av
	}
	bH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bH {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bH + 1
aw:
	bI = m.Env.PyObject_Vectorcall(m, u, bF, bG, q)
	a = m.M
	if p == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	bL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bL {
		goto C
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bM
	if bM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	bN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bN {
		goto D
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bO
	if bO != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	bP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bP {
		goto E
	}
	bQ = bP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bQ
	if bQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
E:
	if bI != 0 {
		Z = bI
		goto c
	}
	an = 0
	bR = an
	bS = an
	bT = an
av:
	ao = bR
	ap = 14
	aq = bS
	ar = bT
	as = 0
	goto s
at:
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	am = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bB = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bB + 1
ax:
	bC = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bC {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bC + 1
ay:
	bD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bD {
		goto F
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bE
	if bE != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	p = am
	bF = b
	u = al
	bG = 1
	goto au
}
func Fn5231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, bi, b, Q, bj, bk, R, bl, bm, bn, i, S, T, bo, D, bp int32
	var t, U, V, bq, br, bs, W, g, X, bt, E, bu, u, Y, Z, bv int32
	var bw, bx, aa, h, q, ab, F, by, bz, v, ac, ad, ae, bA, bB, G int32
	var H, af, ag, ah, ai, aj, w, r, ak, s, al, am, an, ao, ap, aq int32
	var ar, bC, p, as, bD, bE, c, at, au, av, aw, ax, ay, az, aA, aB int32
	var bF, I, bG, bH, bI, bJ, bK, bL, aC, aD, bM, aE, aF, aG, aH, bN int32
	var bO, bP, bQ, aI, bR, bS, y, bT, bU, bV, bW, bX, bY, bZ, b0, b1 int32
	var b2, b3, b4, b5, f, b6, J, b7, b8, b9, ca, cb, K, aJ, aK, cc int32
	var cd, ce, cf, cg, ch, L, aL, aM, d, ci, aN, cj, ck, cl, cm, cn int32
	var co, aO, aP, cp, aQ, aR, x, aS, aT, cq, aU, cr, aV, aW, cs, ct int32
	var z, aX, aY, A, B, e, aZ, a0, N, a1, a2, a3, a4, cu, C, a5 int32
	var a6, a7, O, k, l, n, o, a8, a9, ba, bb, bc, bd, be, bf, j int32
	var cv, bg, cw, bh int32
	_, _ = b5, cb
	P = 0
	bi = m.G0
	b = bi - 48
	m.G0 = b
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bj {
	case 0:
		goto H
	case 1:
		goto I
	default:
		bh = P
	}
J:
	m.G0 = b + 48
	return bh
m:
	cw = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bh = cw
	goto J
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5129(m, l0)
	a = m.M
	goto m
b:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cv == 0 {
		goto d
	}
	bg = m.G1
	Fn5226(m)
	a = m.M
	Fn5119(m, bg+38867, j, bg+1501)
	a = m.M
	goto d
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	if k == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if n == 0 {
		j = o
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		j = o
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		j = o
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	j = o
	goto b
o:
	O = 0
	k = O
	l = O
	n = O
	o = 33
	goto c
p:
	a7 = 0
	k = g
	l = a7
	n = a7
	o = 33
	goto c
K:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
e:
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < a4 {
		goto d
	}
	cu = m.G5
	*(*int32)(unsafe.Add(a, uint32(cu))) = a4 + 1
	goto d
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto q
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if e == 1 {
		goto K
	}
	if e != 0 {
		j = aB
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a1 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
f:
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	goto a
k:
	ci = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[200])))
	if aN != cj {
		goto L
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ck == 0 {
		goto M
	}
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+4693)
	a = m.M
	x = -1
r:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		e = x
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT == 0 {
		A = d
		B = x
		goto f
	}
	e = x
	goto a
g:
	if f != 0 {
		goto N
	}
	Fn5232(m, c)
	a = m.M
	e = -1
	goto a
O:
	k = g
	l = s
	n = ar
	o = 32
	goto c
I:
	if l2 != 0 {
		goto e
	}
	j = 32
	goto b
H:
	bk = m.G5
	if l2 == bk {
		goto P
	}
	R = 29
	if l2 == 0 {
		j = R
		goto b
	}
	bl = m.G1
	bm = m.G26
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	m.Env.PyErr_SetString(m, bn, bl+60006)
	a = m.M
	j = R
	goto b
P:
	i = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
Q:
	T = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[191])))
	D = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[198])))
	bp = *(*int32)(unsafe.Add(a, uint32(D)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bo, D, bp)
	a = m.M
	if t == 0 {
		goto R
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		g = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
	g = t
s:
	X = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[191])))
	E = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[199])))
	bu = *(*int32)(unsafe.Add(a, uint32(E)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bt, E, bu)
	a = m.M
	if u == 0 {
		goto S
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < Y {
		h = u
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = Y + 1
	h = u
t:
	q = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ab + 1
T:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	v = m.Env.PyObject_VectorcallMethod(m, bz, b+32, int32(-2147483647), F)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto u
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ad
	if ad != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	ae = 33
	if v == 0 {
		k = g
		l = F
		n = h
		o = ae
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bB = m.G32
	if bA == bB {
		goto U
	}
	aj = b + 36
	w = h
	r = 0
	ak = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	s = Fn5145(m, w, aj, ak)
	a = m.M
	if r == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
v:
	ap = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	ar = 0
	if s != 0 {
		goto W
	}
	k = g
	l = 0
	n = ar
	o = ae
	goto c
R:
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V == 0 {
		goto X
	}
	bq = m.G8
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, V, br)
	a = m.M
	if bs == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	W = Fn5160(m, D)
	a = m.M
	if W == 0 {
		goto o
	}
	g = W
	goto s
S:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto Y
	}
	bv = m.G8
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_GivenExceptionMatches(m, Z, bw)
	a = m.M
	if bx == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aa = Fn5160(m, E)
	a = m.M
	if aa == 0 {
		goto p
	}
	h = aa
	goto t
U:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
Z:
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto x
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aj = b + 32
	w = G
	r = H
	ak = 2
	goto V
W:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	bC = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[202])))
	if p == 0 {
		goto O
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
ab:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[203])))
	c = m.Env.PyObject_VectorcallMethod(m, bE, b+32, int32(-2147483647), p)
	a = m.M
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
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	aB = 32
	if c == 0 {
		j = aB
		goto b
	}
	bF = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[200])))
	if I != bG {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if bH == 0 {
		goto ad
	}
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+4693)
	a = m.M
	e = -1
	goto a
ac:
	aG = *(*int32)(unsafe.Add(a, uint32(I)+40))
	if aG == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aH == 0 {
		goto C
	}
	bN = m.T0[aH].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	f = bN
	goto g
ad:
	bL = m.G5
	aC = Fn5134(m, c, bL, b+44)
	a = m.M
	if aC != 1 {
		e = aC
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aD + 1
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+40))
	if aE == 0 {
		goto D
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if aF == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aF
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	e = 1
	goto a
C:
	bO = m.G61
	if I != bO {
		goto E
	}
	bP = m.Env.PyGen_GetCode(m, c)
	a = m.M
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+25)))
	if bQ&1 == 0 {
		goto E
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741824 <= aI {
		d = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aI + 1
	d = c
	goto k
E:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[204])))
	y = m.Env.PyObject_VectorcallMethod(m, bS, b+32, int32(-2147483647), int32(0))
	a = m.M
	if y != 0 {
		f = y
		goto g
	}
	bT = m.G4
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_ExceptionMatches(m, bU)
	a = m.M
	if bV == 0 {
		f = y
		goto g
	}
	bW = m.G1
	bX = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[204])))
	bZ = m.Env.PyObject_HasAttr(m, c, bY)
	a = m.M
	m.Env.PyErr_SetRaisedException(m, bX)
	a = m.M
	if bZ != 0 {
		f = y
		goto g
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b1
	b2 = m.G1
	b3 = m.G26
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, b2+44266, b+16)
	a = m.M
	e = -1
	goto a
N:
	b6 = m.Env.PyIter_Check(m, f)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if b6 != 0 {
		goto af
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b7
	b8 = m.G1
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, b8+98746, b)
	a = m.M
	K = -1
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		e = K
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK == 0 {
		A = f
		B = K
		goto f
	}
	e = K
	goto a
af:
	cc = m.G62
	cd = m.G1
	if J == cc {
		goto ag
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[200])))
	if J != ce {
		d = f
		goto k
	}
ag:
	cf = m.G1
	cg = m.G26
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	m.Env.PyErr_SetString(m, ch, cf+60133)
	a = m.M
	L = -1
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		e = L
		goto a
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM == 0 {
		A = f
		B = L
		goto f
	}
	e = L
	goto a
L:
	cq = *(*int32)(unsafe.Add(a, uint32(aN)+112))
	aU = m.T0[cq].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aU
	if aU == 0 {
		goto ah
	}
	cr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cr)+40))
	if aV == 0 {
		goto F
	}
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if aW == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aW
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	e = 1
	goto a
M:
	co = m.G5
	aO = Fn5134(m, d, co, b+44)
	a = m.M
	if aO != 1 {
		x = aO
		goto r
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cp)+40))
	if aQ == 0 {
		goto G
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if aR == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aR
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	x = 1
	goto r
ah:
	cs = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ct = Fn5150(m, cs, b+44)
	a = m.M
	if ct != 0 {
		goto aj
	}
	z = 0
ak:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		e = z
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		e = z
		goto a
	}
	A = d
	B = z
	goto f
aj:
	z = -1
	goto ak
}
func Fn5299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, bi, b, N, C, D, O, E, P, bj, bk, Q, bl, R, bm, S int32
	var q, bn, F, bo, G, T, H, U, bp, V, bq, W, r, br, bs, bt int32
	var e, bu, X, Y, d, bv, Z, bw, bx, aa, ab, by, ac, bz, ad, bA int32
	var bB, ae, bC, bD, bE, bF, af, ag, ah, ai, f, o, aj, bG, I, J int32
	var K, ak, c, al, bH, bI, g, am, an, bJ, ao, bK, ap, bL, bM, aq int32
	var ar, as, at, au, bN, bO, h, av, aw, bP, ax, bQ, ay, bR, bS, az int32
	var aA, aB, aC, aD, bT, bU, i, aE, aF, bV, aG, bW, aH, bX, bY, aI int32
	var aJ, aK, aL, aM, bZ, b0, j, aN, aO, b1, aP, b2, aQ, b3, b4, aR int32
	var aS, aT, aU, aV, aW, l, s, aX, aY, aZ, t, a0, n, a1, a2, u int32
	var a3, k, v, a4, a5, w, a6, a7, x, a8, a9, ba, y, b5, b6, b7 int32
	var z, bb, bc, A, bd, be, B, bf, bg, bh, p int32
	var b8, b9 int64
	_, _ = bt, b7
	L = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	N = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == L {
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 26280
	br = m.G26
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, r+98397, b)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto f
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	bh = m.G1
	Fn5253(m, bh+76221, 175, bh+1630)
	a = m.M
	p = 0
b:
	m.G0 = b + 96
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 26280
	b5 = m.G26
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, y+98397, b+32)
	a = m.M
	goto e
c:
	bu = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[207])))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if Z == 0 {
		goto E
	}
	bw = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, d, X, Y)
	a = m.M
	aa = bw
F:
	ab = 0
	if ab <= aa {
		goto G
	}
	u = 181
h:
	a3 = m.G1
	Fn5253(m, a3+76221, u, a3+1630)
	a = m.M
	k = ab
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		p = k
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		p = k
		goto b
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		p = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = k
	goto b
o:
	if l2 != 2 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	bp = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < V {
		goto J
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = V + 1
J:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	e = W
	goto c
p:
	bj = m.G1
	bk = Fn5293(m, l3, l1+l2<<2, b+64, b+80, l2, C, bj+77850)
	a = m.M
	if bk < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if Q != 0 {
		q = Q
		goto K
	}
	bl = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < R {
		goto L
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = R + 1
L:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	q = S
K:
	if 1 < uint32(l2) {
		e = q
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bn == 0 {
		ba = l2
		goto r
	}
	F = l2 + 1
	if F == 2 {
		e = q
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+80+F<<2)))
	if bo == 0 {
		ba = F
		goto r
	}
	e = q
	goto c
q:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	goto p
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto q
E:
	bx = m.Env.PyObject_SetAttr(m, d, X, Y)
	a = m.M
	aa = bx
	goto F
G:
	by = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[208])))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bz)+76))
	if ad == 0 {
		goto O
	}
	bA = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, d, ac, e)
	a = m.M
	ae = bA
P:
	if 0 <= ae {
		goto Q
	}
	u = 182
	goto h
O:
	bB = m.Env.PyObject_SetAttr(m, d, ac, e)
	a = m.M
	ae = bB
	goto P
Q:
	bC = m.G33
	if e == bC {
		goto s
	}
	bD = m.G34
	if e == bD {
		goto s
	}
	bE = m.G5
	if e != bE {
		goto R
	}
s:
	bF = m.G33
	ag = base.B2i32(e == bF)
S:
	if ag == 0 {
		goto T
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		c = e
		goto d
	}
	ai = ah + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	I = ai
	J = e
U:
	if 1073741823 < I {
		c = J
		goto d
	}
	K = J
	ak = I + 1
V:
	*(*int32)(unsafe.Add(a, uint32(K))) = ak
	c = K
d:
	al = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483646), int32(0))
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if g != 0 {
		goto W
	}
	t = 185
l:
	a0 = m.G1
	Fn5253(m, a0+76221, t, a0+1630)
	a = m.M
	n = 0
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		k = n
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		k = n
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = n
	goto i
R:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ag = af
		goto S
	}
	u = 184
	goto h
T:
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		u = 184
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto d
	}
	aj = o + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if o == 1073741823 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		K = f
		ak = aj
		goto V
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(f)))
	I = bG
	J = f
	goto U
W:
	bJ = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[211])))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+76))
	if ap == 0 {
		goto X
	}
	bL = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, d, ao, g)
	a = m.M
	aq = bL
Y:
	if 0 <= aq {
		goto Z
	}
	l = g
	s = 185
n:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	aZ = m.G1
	Fn5253(m, aZ+76221, s, aZ+1630)
	a = m.M
	n = 0
	goto m
X:
	bM = m.Env.PyObject_SetAttr(m, d, ao, g)
	a = m.M
	aq = bM
	goto Y
Z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
aa:
	au = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if h == 0 {
		t = 186
		goto l
	}
	bP = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[213])))
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bQ)+76))
	if ay == 0 {
		goto ab
	}
	bR = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, d, ax, h)
	a = m.M
	az = bR
ac:
	if 0 <= az {
		goto ad
	}
	l = h
	s = 186
	goto n
ab:
	bS = m.Env.PyObject_SetAttr(m, d, ax, h)
	a = m.M
	az = bS
	goto ac
ad:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ae:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if i == 0 {
		t = 187
		goto l
	}
	bV = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[215])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bW)+76))
	if aH == 0 {
		goto af
	}
	bX = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, d, aG, i)
	a = m.M
	aI = bX
ag:
	if 0 <= aI {
		goto ah
	}
	l = i
	s = 187
	goto n
af:
	bY = m.Env.PyObject_SetAttr(m, d, aG, i)
	a = m.M
	aI = bY
	goto ag
ah:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
ai:
	aM = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if j == 0 {
		t = 188
		goto l
	}
	b1 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[217])))
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+76))
	if aQ == 0 {
		goto aj
	}
	b3 = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, d, aP, j)
	a = m.M
	aR = b3
ak:
	if 0 <= aR {
		goto al
	}
	l = j
	s = 188
	goto n
aj:
	b4 = m.Env.PyObject_SetAttr(m, d, aP, j)
	a = m.M
	aR = b4
	goto ak
al:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		n = aU
		goto m
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	n = aW
	goto m
}
func Fn6403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, I, bs, J, K, U, bt, bu, V, bv, W, bw, X, L, Y int32
	var bx, Z, by, aa, N, ab, bz, ac, bA, ad, O, bB, s, bC, bD, bE int32
	var t, ae, af, P, ag, bF, u, bG, ah, bH, bI, bJ, ai, bK, aj, ak int32
	var d, Q, v, al, c, bL, R, bM, p, am, w, bN, bO, bP, x, an int32
	var ao, y, ap, aq, z, ar, as, at, au, bQ, bR, bS, av, i, bT, bU int32
	var S, T, aw, ax, ay, az, n, g, aA, aB, aC, bV, k, aD, l, aE int32
	var aF, aG, aH, aI, aJ, bW, aK, bX, aL, bY, bZ, aM, aN, aO, b0, b1 int32
	var b2, b3, aP, aQ, aR, aS, aT, b4, aU, b5, aV, b6, b7, j, b8, aW int32
	var b9, aX, ca, cb, h, aY, aZ, q, e, cc, a0, cd, a1, ce, cf, a2 int32
	var a3, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9, ba, A, B, bb, bc int32
	var C, D, bd, be, bf, bg, f, bh, o, E, bi, bj, F, bk, bl, G int32
	var bm, bn, H, bo, bp, r int32
	var bq, ck, cl int64
	_, _ = bE, bP
	br = m.G0
	b = br - 112
	m.G0 = b
	bq = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bq
	I = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	ck = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[219])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == 0 {
		goto q
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto e
	}
	if J == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 99017
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, w+98397, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto h
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto h
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	at = m.G1
	Fn6274(m, at+74309, 361, at+2582)
	a = m.M
	r = 0
d:
	m.G0 = b + 112
	return r
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		r = o
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bo {
		r = o
		goto d
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bp
	if bp != 0 {
		r = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	r = o
	goto d
a:
	bh = m.G1
	Fn6274(m, bh+74309, f, bh+2582)
	a = m.M
	o = 0
	goto i
m:
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G32
	if bT == bU {
		goto H
	}
	n = i
	g = 0
	aA = b + 68
	aB = -2147483648
I:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	aC = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	k = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[224])))
	if k == 0 {
		goto J
	}
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aD + 1
K:
	l = m.Env.PyObject_Vectorcall(m, n, aA, aB, k)
	a = m.M
	if g == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto s
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if l != 0 {
		goto L
	}
	f = 404
	goto a
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto u
	}
	bQ = m.G8
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, au, bR)
	a = m.M
	if bS != 0 {
		goto N
	}
	f = 404
	goto a
o:
	al = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[221])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[222])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if p == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		i = p
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
	i = p
	goto m
q:
	if l2 != 1 {
		goto G
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	bF = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(bF)))
	if u < 1073741824 {
		goto P
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bG
v:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bI
	bJ = m.G33
	ai = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ai {
		goto Q
	}
	bK = m.G33
	*(*int32)(unsafe.Add(a, uint32(bK))) = ai + 1
Q:
	aj = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aj
	ak = m.G5
	d = ak
	Q = ak
	v = aj
	goto o
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
r:
	bt = m.G1
	bu = Fn6379(m, l3, l1+l2<<2, b+64, b+96, l2, J, bt+77850)
	a = m.M
	if bu < 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if V != 0 {
		L = V
		goto R
	}
	bv = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < W {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = W + 1
S:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	L = X
R:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Y != 0 {
		N = Y
		goto T
	}
	bx = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < Z {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = Z + 1
U:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
	N = aa
T:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ab != 0 {
		O = ab
		goto V
	}
	bz = m.G33
	ac = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ac {
		goto W
	}
	bA = m.G33
	*(*int32)(unsafe.Add(a, uint32(bA))) = ac + 1
W:
	ad = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ad
	O = ad
V:
	if l2 != 0 {
		d = L
		Q = N
		v = O
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bB != 0 {
		d = L
		Q = N
		v = O
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 99017
	bC = m.G26
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, s+98397, b+32)
	a = m.M
	goto e
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto r
P:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ah
	if u == 1073741823 {
		goto v
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = u + 2
	goto v
u:
	av = Fn6277(m, R)
	a = m.M
	if av != 0 {
		i = av
		goto m
	}
	f = 404
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
H:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aw + 1
Y:
	ax = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ax + 1
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	n = S
	g = T
	aA = b + 64
	aB = 1
	goto I
x:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	f = bf
	goto a
y:
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		f = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		f = C
		goto a
	}
	bf = C
	bg = D
	goto x
z:
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		f = A
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		f = A
		goto a
	}
	bf = A
	bg = B
	goto x
A:
	if aS == 0 {
		goto aa
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
	e = d
b:
	cc = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[228])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a1 == 0 {
		goto ab
	}
	ce = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, c, a0, e)
	a = m.M
	a2 = ce
ac:
	if 0 <= a2 {
		goto ad
	}
	C = 405
	D = e
	goto y
J:
	if g == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	A = 404
	B = n
	goto z
L:
	bW = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[225])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aL == 0 {
		goto ae
	}
	bY = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, l)
	a = m.M
	aM = bY
af:
	if 0 <= aM {
		goto ag
	}
	C = 404
	D = l
	goto y
ae:
	bZ = m.Env.PyObject_SetAttr(m, c, aK, l)
	a = m.M
	aM = bZ
	goto af
ag:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	b0 = m.G33
	if d == b0 {
		goto C
	}
	b1 = m.G34
	if d == b1 {
		goto C
	}
	b2 = m.G5
	if d != b2 {
		goto ah
	}
C:
	b3 = m.G33
	aS = base.B2i32(d == b3)
	goto A
ah:
	aP = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= aP {
		aS = aP
		goto A
	}
	f = 405
	goto a
aa:
	b4 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[226])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aV == 0 {
		goto ai
	}
	b6 = m.T0[aV].(func(*base.Module, int32, int32) int32)(m, c, aU)
	a = m.M
	j = b6
aj:
	if j != 0 {
		goto ak
	}
	f = 405
	goto a
ai:
	b7 = m.Env.PyObject_GetAttr(m, c, aU)
	a = m.M
	j = b7
	goto aj
ak:
	b8 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[227])))
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aX == 0 {
		goto al
	}
	ca = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	h = ca
am:
	if h != 0 {
		goto an
	}
	A = 405
	B = j
	goto z
al:
	cb = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	h = cb
	goto am
an:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	if q == 1073741823 {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	if q != 0 {
		e = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	e = h
	goto b
ab:
	cf = m.Env.PyObject_SetAttr(m, c, a0, e)
	a = m.M
	a2 = cf
	goto ac
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[229])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto ao
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, v)
	a = m.M
	a7 = ci
ap:
	if 0 <= a7 {
		goto aq
	}
	f = 406
	goto a
ao:
	cj = m.Env.PyObject_SetAttr(m, c, a5, v)
	a = m.M
	a7 = cj
	goto ap
aq:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		o = a8
		goto i
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	o = ba
	goto i
}
func Fn6550(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, bD, g, bE, ab, bF, bG, bH, bI, ac, L, bJ, ad, bK, bL int32
	var h, ae, af, ag, bM, bN, ah, ai, N, aj, ak, al, am, bO, O, bP int32
	var s, an, ao, bQ, bR, bS, ap, j, bT, bU, P, Q, aq, ar, as, at int32
	var t, au, p, av, bV, d, aw, ax, ay, az, aA, bW, bX, aB, aC, G int32
	var aD, bY, aE, R, aF, aG, u, bZ, b0, b1, b2, aH, aI, aJ, b3, b4 int32
	var b5, H, aK, S, aL, T, aM, aN, v, w, aO, aP, e, aQ, aR, b6 int32
	var U, k, x, b7, b8, aS, aT, aU, aV, aW, y, z, A, b9, ca, cb int32
	var cc, aX, aY, q, aZ, a0, cd, ce, f, a1, a2, cf, B, cg, ch, V int32
	var ci, cj, ck, a3, l, cl, cm, cn, co, cp, W, a4, a5, cq, C, a6 int32
	var a7, cr, a8, X, cs, a9, ct, cu, i, cv, cw, cx, cy, ba, Y, bb int32
	var cz, bc, bd, be, I, bf, Z, cA, cB, D, J, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cC, bp, bq, cD, cE, cF, br, E, F, bs, bt, bu int32
	var bv, K, bw, bx, n, o, by, bz, c, aa, cG, bA, r, bB int32
	_, _, _ = b2, b5, cF
	bC = m.G0
	b = bC - 48
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bD != 0 {
		bB = 0
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = m.G5
	if l2 == bE {
		goto G
	}
	ab = 536
	if l2 == 0 {
		c = ab
		goto a
	}
	bF = m.G1
	bG = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+60006)
	a = m.M
	c = ab
a:
	aa = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == aa {
		r = aa
		goto c
	}
	bA = m.G1
	Fn6546(m)
	a = m.M
	Fn6430(m, bA+85870, c, bA+3728)
	a = m.M
	r = aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6441(m, l0)
	a = m.M
	bB = r
F:
	m.G0 = b + 48
	return bB
G:
	bI = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[230])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ad == 0 {
		goto H
	}
	bK = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	h = bK
I:
	ae = 537
	if h == 0 {
		c = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
J:
	ag = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, bN, b+40, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	N = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		ak = N
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if ah == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[233])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[234])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	j = s
j:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G32
	if bT == bU {
		goto M
	}
	t = j
	au = b + 44
	p = 0
	av = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	d = Fn6428(m, t, au, av)
	a = m.M
	if p == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if d != 0 {
		goto O
	}
	c = 538
	goto a
H:
	bL = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	h = bL
	goto I
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bQ = m.G8
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ao, bR)
	a = m.M
	if bS != 0 {
		goto P
	}
	c = 538
	goto a
l:
	ap = Fn6437(m, O)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	c = 538
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
R:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	t = P
	au = b + 40
	p = Q
	av = 2
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G16
	if aA == bW {
		goto S
	}
	bX = m.G22
	if aA != bX {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 2 {
		u = aB
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		aE = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bY
U:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= 1073741823 {
		T = R
		aM = G
		aN = aF
		goto o
	}
	v = R
	w = G
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		y = v
		z = w
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aU = v
		aV = d
		aW = w
		goto q
	}
	y = v
	z = w
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = m.G33
	if A == b9 {
		goto r
	}
	ca = m.G34
	if A == ca {
		goto r
	}
	cb = m.G5
	if A != cb {
		goto V
	}
r:
	cc = m.G33
	aY = base.B2i32(A == cc)
W:
	if aY == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
X:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = m.Env.PyObject_VectorcallMethod(m, ce, b+40, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if f != 0 {
		goto Y
	}
	c = 539
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		c = o
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
u:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if E == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	K = 538
	if F == 0 {
		c = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		c = K
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = K
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cC = Fn6552(m)
	a = m.M
	if cC != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bp = m.G1
	if k != 0 {
		goto aa
	}
	bq = 26280
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G39
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+49410, b+32)
	a = m.M
Z:
	br = 0
	if k != 0 {
		E = br
		F = br
		goto u
	}
	c = 538
	goto a
q:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	y = aU
	z = aW
	goto d
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	n = d
	o = 538
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	v = T
	w = aM
	goto p
ad:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ae:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aL {
		v = S
		w = H
		goto p
	}
	T = S
	aM = H
	aN = aL
	goto o
n:
	if u < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bZ = m.G1
	b0 = m.G39
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+98481, b)
	a = m.M
	n = d
	o = 538
	goto b
S:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 2 {
		goto ad
	}
	u = aG
	goto n
af:
	aH = 538
	if u < 0 {
		n = d
		o = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aI = m.G1
	if u != 0 {
		goto ag
	}
	aJ = 26280
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G39
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+49410, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 99017
	goto ah
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bm = 0
		goto w
	}
	x = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bm = 1
		goto w
	}
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b8 = Fn6551(m, b7)
	a = m.M
	if b8 < 0 {
		E = x
		F = e
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		y = x
		z = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		y = x
		z = k
		goto d
	}
	aU = x
	aV = e
	aW = k
	goto q
V:
	aX = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto W
	}
	c = 539
	goto a
z:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bc == 0 {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
aj:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[236])))
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+40, int32(-2147483647), Z)
	a = m.M
	Fn6408(m, I)
	a = m.M
	J = 541
	if D == Z {
		c = J
		goto a
	}
	bg = 0
	Fn6461(m, D, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		c = J
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = J
	goto a
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		r = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = cz
	goto c
s:
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[237])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a9 == 0 {
		goto al
	}
	ct = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	i = ct
am:
	if i != 0 {
		goto an
	}
	c = 540
	goto a
Y:
	cf = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[238])))
	cg = m.G5
	if B != cg {
		goto ao
	}
	ch = m.G5
	if f != ch {
		goto e
	}
	C = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if C == 0 {
		goto ak
	}
	goto s
ap:
	cq = m.Env.PyUnicode_Equal(m, f, B)
	a = m.M
	C = base.B2i32(cq == 0)
	goto f
e:
	a3 = 539
	l = m.Env.PyObject_RichCompare(m, f, B, int32(3))
	a = m.M
	if l == 0 {
		n = f
		o = a3
		goto b
	}
	cl = m.G33
	if l == cl {
		goto C
	}
	cm = m.G34
	if l == cm {
		goto C
	}
	cn = m.G5
	if l != cn {
		goto aq
	}
C:
	co = m.G33
	W = base.B2i32(l == co)
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if W < 0 {
		n = f
		o = a3
		goto b
	}
	C = W
	goto f
ao:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G12
	if V == ci {
		goto e
	}
	cj = m.G11
	if V != cj {
		goto as
	}
	if f != B {
		goto e
	}
	C = 0
	goto f
as:
	ck = m.G15
	if V != ck {
		goto e
	}
	if f != B {
		goto ap
	}
	C = 0
	goto f
aq:
	cp = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	W = cp
	goto ar
al:
	cu = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	i = cu
	goto am
an:
	cv = m.G33
	if i == cv {
		goto E
	}
	cw = m.G34
	if i == cw {
		goto E
	}
	cx = m.G5
	if i != cx {
		goto at
	}
E:
	cy = m.G33
	bc = base.B2i32(i == cy)
	goto z
at:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ba {
		bc = ba
		goto z
	}
	n = i
	o = 540
	goto b
ai:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		r = bj
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	r = bl
	goto c
aa:
	bq = 99017
	goto ab
}
func Fn6555(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bC, b, bD, g, bE, ab, bF, bG, bH, bI, ac, L, bJ, ad, bK, bL int32
	var h, ae, af, ag, bM, bN, ah, ai, N, aj, ak, al, am, bO, O, bP int32
	var s, an, ao, bQ, bR, bS, ap, j, bT, bU, P, Q, aq, ar, as, at int32
	var t, au, p, av, bV, d, aw, ax, ay, az, aA, bW, bX, aB, aC, G int32
	var aD, bY, aE, R, aF, aG, u, bZ, b0, b1, b2, aH, aI, aJ, b3, b4 int32
	var b5, H, aK, S, aL, T, aM, aN, v, w, aO, aP, e, aQ, aR, b6 int32
	var U, k, x, b7, b8, aS, aT, aU, aV, aW, y, z, A, b9, ca, cb int32
	var cc, aX, aY, q, aZ, a0, cd, ce, f, a1, a2, cf, B, cg, ch, V int32
	var ci, cj, ck, a3, l, cl, cm, cn, co, cp, W, a4, a5, cq, C, a6 int32
	var a7, cr, a8, X, cs, a9, ct, cu, i, cv, cw, cx, cy, ba, Y, bb int32
	var cz, bc, bd, be, I, bf, Z, cA, cB, D, J, bg, bh, bi, bj, bk int32
	var bl, bm, bn, bo, cC, bp, bq, cD, cE, cF, br, E, F, bs, bt, bu int32
	var bv, K, bw, bx, n, o, by, bz, c, aa, cG, bA, r, bB int32
	_, _, _ = b2, b5, cF
	bC = m.G0
	b = bC - 48
	m.G0 = b
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bD != 0 {
		bB = 0
		goto F
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bE = m.G5
	if l2 == bE {
		goto G
	}
	ab = 642
	if l2 == 0 {
		c = ab
		goto a
	}
	bF = m.G1
	bG = m.G26
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	m.Env.PyErr_SetString(m, bH, bF+60006)
	a = m.M
	c = ab
a:
	aa = 0
	cG = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cG == aa {
		r = aa
		goto c
	}
	bA = m.G1
	Fn6546(m)
	a = m.M
	Fn6430(m, bA+85870, c, bA+3728)
	a = m.M
	r = aa
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6441(m, l0)
	a = m.M
	bB = r
F:
	m.G0 = b + 48
	return bB
G:
	bI = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[230])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bJ = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ad == 0 {
		goto H
	}
	bK = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	h = bK
I:
	ae = 643
	if h == 0 {
		c = ae
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = af + 1
J:
	ag = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h
	ah = m.Env.PyObject_VectorcallMethod(m, bN, b+40, int32(-2147483646), int32(0))
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ai {
		goto g
	}
	N = ai + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		ak = N
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj
K:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if ah == 0 {
		c = ae
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[233])))
	O = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[234])))
	bP = *(*int32)(unsafe.Add(a, uint32(O)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, O, bP)
	a = m.M
	if s == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		j = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = an + 1
	j = s
j:
	bT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bU = m.G32
	if bT == bU {
		goto M
	}
	t = j
	au = b + 44
	p = 0
	av = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = p
	bV = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bV
	d = Fn6428(m, t, au, av)
	a = m.M
	if p == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto k
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	if d != 0 {
		goto O
	}
	c = 644
	goto a
H:
	bL = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	h = bL
	goto I
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto l
	}
	bQ = m.G8
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, ao, bR)
	a = m.M
	if bS != 0 {
		goto P
	}
	c = 644
	goto a
l:
	ap = Fn6437(m, O)
	a = m.M
	if ap != 0 {
		j = ap
		goto j
	}
	c = 644
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto l
M:
	P = *(*int32)(unsafe.Add(a, uint32(j)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
R:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	t = P
	au = b + 40
	p = Q
	av = 2
	goto N
O:
	aA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G16
	if aA == bW {
		goto S
	}
	bX = m.G22
	if aA != bX {
		goto T
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aB != 2 {
		u = aB
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(aC)))
	aD = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aD {
		aE = aC
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aD + 1
	bY = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = bY
U:
	R = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	if aF <= 1073741823 {
		T = R
		aM = G
		aN = aF
		goto o
	}
	v = R
	w = G
p:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		y = v
		z = w
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP == 0 {
		aU = v
		aV = d
		aW = w
		goto q
	}
	y = v
	z = w
d:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b9 = m.G33
	if A == b9 {
		goto r
	}
	ca = m.G34
	if A == ca {
		goto r
	}
	cb = m.G5
	if A != cb {
		goto V
	}
r:
	cc = m.G33
	aY = base.B2i32(A == cc)
W:
	if aY == 0 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ + 1
X:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	f = m.Env.PyObject_VectorcallMethod(m, ce, b+40, int32(-2147483647), a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto t
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if f != 0 {
		goto Y
	}
	c = 645
	goto a
b:
	by = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < by {
		c = o
		goto a
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bz
	if bz != 0 {
		c = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	c = o
	goto a
u:
	bs = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bs {
		goto v
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bt
	if bt != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if E == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	K = 644
	if F == 0 {
		c = K
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		c = K
		goto a
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		c = K
		goto a
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	c = K
	goto a
w:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		goto x
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	cC = Fn6552(m)
	a = m.M
	if cC != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bm
	bp = m.G1
	if k != 0 {
		goto aa
	}
	bq = 26280
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp + bq
	cD = m.G39
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, bp+49410, b+32)
	a = m.M
Z:
	br = 0
	if k != 0 {
		E = br
		F = br
		goto u
	}
	c = 644
	goto a
q:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	y = aU
	z = aW
	goto d
T:
	e = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if e != 0 {
		goto ac
	}
	n = d
	o = 644
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
	v = T
	w = aM
	goto p
ad:
	H = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aK + 1
ae:
	S = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aL {
		v = S
		w = H
		goto p
	}
	T = S
	aM = H
	aN = aL
	goto o
n:
	if u < 3 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bZ = m.G1
	b0 = m.G39
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, bZ+98481, b)
	a = m.M
	n = d
	o = 644
	goto b
S:
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aG == 2 {
		goto ad
	}
	u = aG
	goto n
af:
	aH = 644
	if u < 0 {
		n = d
		o = aH
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	aI = m.G1
	if u != 0 {
		goto ag
	}
	aJ = 26280
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + aJ
	b3 = m.G39
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, aI+49410, b+16)
	a = m.M
	n = d
	o = aH
	goto b
ag:
	aJ = 99017
	goto ah
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b6)+112))
	k = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if k == 0 {
		bm = 0
		goto w
	}
	x = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if x == 0 {
		bm = 1
		goto w
	}
	b7 = m.T0[U].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	b8 = Fn6551(m, b7)
	a = m.M
	if b8 < 0 {
		E = x
		F = e
		goto u
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		y = x
		z = k
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		y = x
		z = k
		goto d
	}
	aU = x
	aV = e
	aW = k
	goto q
V:
	aX = m.Env.PyObject_IsTrue(m, A)
	a = m.M
	if 0 <= aX {
		aY = aX
		goto W
	}
	c = 645
	goto a
z:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bc == 0 {
		goto ai
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bf + 1
aj:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = I
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[236])))
	D = m.Env.PyObject_VectorcallMethod(m, cB, b+40, int32(-2147483647), Z)
	a = m.M
	Fn6408(m, I)
	a = m.M
	J = 647
	if D == Z {
		c = J
		goto a
	}
	bg = 0
	Fn6461(m, D, bg, bg)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		c = J
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	c = J
	goto a
ak:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bb {
		r = Y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bb + 1
	cz = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = cz
	goto c
s:
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[237])))
	X = *(*int32)(unsafe.Add(a, uint32(g)+24))
	cs = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if a9 == 0 {
		goto al
	}
	ct = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, X, a8)
	a = m.M
	i = ct
am:
	if i != 0 {
		goto an
	}
	c = 646
	goto a
Y:
	cf = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[238])))
	cg = m.G5
	if B != cg {
		goto ao
	}
	ch = m.G5
	if f != ch {
		goto e
	}
	C = 0
f:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if C == 0 {
		goto ak
	}
	goto s
ap:
	cq = m.Env.PyUnicode_Equal(m, f, B)
	a = m.M
	C = base.B2i32(cq == 0)
	goto f
e:
	a3 = 645
	l = m.Env.PyObject_RichCompare(m, f, B, int32(3))
	a = m.M
	if l == 0 {
		n = f
		o = a3
		goto b
	}
	cl = m.G33
	if l == cl {
		goto C
	}
	cm = m.G34
	if l == cm {
		goto C
	}
	cn = m.G5
	if l != cn {
		goto aq
	}
C:
	co = m.G33
	W = base.B2i32(l == co)
ar:
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	if W < 0 {
		n = f
		o = a3
		goto b
	}
	C = W
	goto f
ao:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = m.G12
	if V == ci {
		goto e
	}
	cj = m.G11
	if V != cj {
		goto as
	}
	if f != B {
		goto e
	}
	C = 0
	goto f
as:
	ck = m.G15
	if V != ck {
		goto e
	}
	if f != B {
		goto ap
	}
	C = 0
	goto f
aq:
	cp = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	W = cp
	goto ar
al:
	cu = m.Env.PyObject_GetAttr(m, X, a8)
	a = m.M
	i = cu
	goto am
an:
	cv = m.G33
	if i == cv {
		goto E
	}
	cw = m.G34
	if i == cw {
		goto E
	}
	cx = m.G5
	if i != cx {
		goto at
	}
E:
	cy = m.G33
	bc = base.B2i32(i == cy)
	goto z
at:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ba {
		bc = ba
		goto z
	}
	n = i
	o = 646
	goto b
ai:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		r = bj
		goto c
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	r = bl
	goto c
aa:
	bq = 99017
	goto ab
}
func Fn7602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bz, b, bA, P, Q, ai, bB, bC, p, H, bD, bE, bF, I, aj int32
	var y, bG, bH, ak, bI, al, bJ, bK, R, J, bL, bM, bN, am, an, bO int32
	var bP, ao, bQ, ap, bR, bS, bT, bU, u, S, aq, bV, T, bW, z, ar int32
	var as, bX, bY, bZ, at, k, b0, b1, U, V, au, av, aw, ax, A, v int32
	var ay, az, K, aA, aB, aC, aD, aE, b2, aF, b3, b4, W, b5, b6, aG int32
	var b7, aH, b8, b9, ca, cb, X, aI, cc, Y, cd, B, aJ, aK, ce, cf int32
	var cg, aL, l, ch, ci, Z, aa, aM, aN, aO, aP, w, C, aQ, aR, aS int32
	var aT, aU, aV, aW, ab, d, c, e, aX, cj, ac, ck, D, aY, aZ, cl int32
	var cm, cn, a0, f, co, a1, cp, a2, cq, cr, n, L, a3, cs, ct, ad int32
	var ae, a4, a5, a6, a7, a8, E, x, a9, o, ba, bb, bc, bd, af, cu int32
	var be, cv, bf, cw, cx, F, N, bg, bh, bi, bj, bk, bl, ag, bm, bn int32
	var bo, g, h, i, j, bp, q, r, s, t, bq, br, bs, bt, bu, bv int32
	var O, bw, bx, by, G int32
	var cy int64
	_, _ = bF, bN
	ah = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	bA = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[239])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cy
	if l3 == ah {
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 42453
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 99017
	bL = m.G26
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+98397, b)
	a = m.M
b:
	by = m.G1
	Fn7522(m, by+42423, 42, by+2806)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
d:
	if q == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	if s == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if r == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		G = t
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bw {
		G = t
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bx
	if bx != 0 {
		G = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	G = t
	goto c
a:
	bp = m.G1
	Fn7522(m, bp+42423, j, bp+2806)
	a = m.M
	q = g
	r = h
	s = i
	t = 0
	goto d
p:
	bo = 0
	g = bo
	h = bm
	i = bo
	j = bn
	goto a
h:
	g = u
	h = ag
	i = 0
	j = 46
	goto a
q:
	bm = 0
	bn = 49
	goto p
J:
	bl = 0
	g = bl
	h = bl
	i = ab
	j = 49
	goto a
r:
	aX = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[240])))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[242])))
	ck = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ac, ck)
	a = m.M
	if D == 0 {
		goto K
	}
	aY = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aY {
		f = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aY + 1
	f = D
s:
	co = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[243])))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if a2 == 0 {
		goto L
	}
	cq = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, f, a1)
	a = m.M
	n = cq
M:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if n == 0 {
		goto N
	}
	if 1073741823 < L {
		goto t
	}
	a3 = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ct = m.G32
	if cs == ct {
		goto O
	}
	a8 = b + 68
	E = n
	x = 0
	a9 = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn7521(m, E, a8, a9)
	a = m.M
	if x == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
u:
	af = 50
	if o == 0 {
		g = d
		h = c
		i = e
		j = af
		goto a
	}
	cu = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[244])))
	cv = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if bf == 0 {
		goto Q
	}
	cw = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, o, be)
	a = m.M
	F = cw
R:
	N = *(*int32)(unsafe.Add(a, uint32(o)))
	if F == 0 {
		goto S
	}
	if 1073741823 < N {
		q = d
		r = c
		s = e
		t = F
		goto d
	}
	bg = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bg
	if bg != 0 {
		q = d
		r = c
		s = e
		t = F
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	q = d
	r = c
	s = e
	t = F
	goto d
T:
	aI = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[240])))
	Y = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[241])))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, cc, Y, cd)
	a = m.M
	if B == 0 {
		goto U
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		l = B
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aJ + 1
	l = B
v:
	ch = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ci = m.G32
	if ch == ci {
		goto V
	}
	w = 0
	C = l
	aQ = b + 68
	aR = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	aS = Fn7521(m, C, aQ, aR)
	a = m.M
	if w == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto j
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	ab = 0
	if aS == ab {
		goto J
	}
	d = 0
	c = aS
	e = ab
	goto r
x:
	S = 0
	if u != 0 {
		goto X
	}
	bm = S
	bn = 45
	goto p
y:
	bT = m.G15
	bU = m.Env.PyObject_VectorcallDict(m, bT, al, int32(-2147483646), int32(0))
	a = m.M
	u = bU
	goto x
z:
	bQ = m.G15
	ap = *(*int32)(unsafe.Add(a, uint32(bQ+ao)))
	if ap == 0 {
		goto y
	}
	bR = m.G15
	bS = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, bR, al, -2147483646, 0)
	a = m.M
	u = bS
	goto x
Y:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(R)+85)))
	if bO&8 == 0 {
		goto y
	}
	bP = *(*int32)(unsafe.Add(a, uint32(R)+28))
	ao = bP
	goto z
Z:
	if p == 0 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto b
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
k:
	bG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+87)))
	if bH&8 == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
	al = b + 68
	bJ = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[246])))
	bK = m.G15
	R = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if bJ != R {
		goto Y
	}
	ao = 24
	goto z
n:
	if l2 != 1 {
		goto I
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	y = I
	goto k
o:
	bB = m.G1
	bC = Fn7597(m, l3, l1+l2<<2, b+64, b+60, l2, P, bB+42453)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bC < 0 {
		goto Z
	}
	if l2 != 0 {
		y = p
		goto k
	}
	if p != 0 {
		y = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 42453
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 99017
	bD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, H+98397, b+32)
	a = m.M
	goto b
H:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto o
X:
	aq = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[240])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[241])))
	bW = *(*int32)(unsafe.Add(a, uint32(T)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bV, T, bW)
	a = m.M
	if z == 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		k = z
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
	k = z
A:
	b0 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b1 = m.G32
	if b0 == b1 {
		goto ad
	}
	A = k
	v = 0
	ay = b + 68
	az = -2147483647
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	K = Fn7521(m, A, ay, az)
	a = m.M
	if v == 0 {
		goto l
	}
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
B:
	if K != 0 {
		goto af
	}
	ag = 0
	goto h
ac:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto ag
	}
	bX = m.G8
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, as, bY)
	a = m.M
	if bZ == 0 {
		ag = S
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	at = Fn7528(m, T)
	a = m.M
	if at == 0 {
		ag = S
		goto h
	}
	k = at
	goto A
ad:
	U = *(*int32)(unsafe.Add(a, uint32(k)+8))
	V = *(*int32)(unsafe.Add(a, uint32(k)+12))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
ah:
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ai:
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		goto C
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ax
	if ax != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	A = U
	v = V
	ay = b + 64
	az = 2
	goto ae
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aE = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b2
	aF = b + 68
	b3 = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[246])))
	b4 = m.G17
	W = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b3 != W {
		goto aj
	}
	aG = 24
ak:
	b7 = m.G17
	aH = *(*int32)(unsafe.Add(a, uint32(b7+aG)))
	if aH == 0 {
		goto D
	}
	b8 = m.G17
	b9 = m.T0[aH].(func(*base.Module, int32, int32, int32, int32) int32)(m, b8, aF, -2147483646, 0)
	a = m.M
	X = b9
al:
	if X != 0 {
		d = u
		c = X
		e = K
		goto r
	}
	g = u
	h = 0
	i = K
	j = 47
	goto a
D:
	ca = m.G17
	cb = m.Env.PyObject_VectorcallDict(m, ca, aF, int32(-2147483646), int32(0))
	a = m.M
	X = cb
	goto al
aj:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(W)+85)))
	if b5&8 == 0 {
		goto D
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(W)+28))
	aG = b6
	goto ak
U:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto am
	}
	ce = m.G8
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aK, cf)
	a = m.M
	if cg == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aL = Fn7528(m, Y)
	a = m.M
	if aL == 0 {
		goto q
	}
	l = aL
	goto v
V:
	Z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto E
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
E:
	w = aa
	C = Z
	aQ = b + 64
	aR = 2
	goto W
m:
	g = d
	h = c
	i = e
	j = 50
	goto a
K:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto ap
	}
	cl = m.G8
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, aZ, cm)
	a = m.M
	if cn == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	a0 = Fn7528(m, ac)
	a = m.M
	if a0 == 0 {
		goto m
	}
	f = a0
	goto s
L:
	cr = m.Env.PyObject_GetAttr(m, f, a1)
	a = m.M
	n = cr
	goto M
F:
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
	goto m
N:
	bi = 50
	if 1073741823 < L {
		g = d
		h = c
		i = e
		j = bi
		goto a
	}
	bj = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bj
	if bj != 0 {
		g = d
		h = c
		i = e
		j = bi
		goto a
	}
	bk = f
	goto F
O:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(n)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
ar:
	a6 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a6 {
		goto G
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a7
	if a7 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	a8 = b + 64
	E = ad
	x = ae
	a9 = 2
	goto P
Q:
	cx = m.Env.PyObject_GetAttr(m, o, be)
	a = m.M
	F = cx
	goto R
S:
	if 1073741823 < N {
		g = d
		h = c
		i = e
		j = af
		goto a
	}
	bh = N + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh == 0 {
		bk = o
		goto F
	}
	g = d
	h = c
	i = e
	j = af
	goto a
}
func Fn8728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 42413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	bE = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+98397, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn8617(m, bx+42407, 221, bx+2566)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 42413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 26280
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+98397, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 225
	aA = Fn8731(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn8617(m, a9+42407, ae, a9+2566)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn8695(m, l3, ai, b+64, b+80, l2, u, bH+42413)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn8695(m, l3, ai, b+64, b+80, l2, u, bC+42413)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn8729(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn8730(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 233
	goto z
Q:
	aC = m.G1
	Fn8617(m, aC+42407, 222, aC+2566)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn8617(m, a8+42407, a7, a8+2566)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 226
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G11
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[249])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G11
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[249])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 227
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G12
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn8729(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn8730(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn8714(m, h, i)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 228
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 229
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn8731(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn8739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ag, bB, b, ah, u, ai, J, aj, K, ak, L, al, bC, bD, N, am int32
	var O, an, P, ao, v, bE, bF, bG, bH, bI, ap, aq, Q, R, bJ, S int32
	var T, o, p, bK, bL, bM, bN, ar, f, g, as, at, au, av, aw, ax int32
	var bO, bP, bQ, bR, h, ay, az, aA, aB, aC, aD, d, j, k, aE, aF int32
	var bS, bT, aG, U, bU, aH, aI, bV, bW, bX, bY, bZ, b0, b1, b2, aJ int32
	var aK, b3, c, b4, b5, b6, aL, V, aM, aN, aO, aP, b7, b8, b9, ca int32
	var cb, aQ, W, cc, cd, q, X, w, Y, aR, e, aS, aT, aU, aV, aW int32
	var aX, ce, cf, cg, ch, i, aY, aZ, a0, ci, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, Z, aa, x, y, cj, ab, ac, ad, ae, a9, ba, bb, bc, l int32
	var z, n, A, bd, be, bf, bg, bh, bi, B, r, bj, bk, C, bl, bm int32
	var D, bn, bo, E, bp, bq, s, F, ck, cl, cm, G, br, bs, H, bt int32
	var bu, I, bv, bw, bx, t int32
	var cn, co, cp, cq, by, bz, cr, cs, bA, af int64
	var ct float64
	_, _ = bG, cm
	ag = 0
	bB = m.G0
	b = bB - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ah = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = co
	if l3 == ag {
		goto u
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto u
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 5362
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 26280
	bE = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, v+98397, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bx = m.G1
	Fn8617(m, bx+5356, 294, bx+2566)
	a = m.M
	t = 0
e:
	m.G0 = b + 96
	return t
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < br {
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bs
	if bs != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 5362
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 26280
	ck = m.G26
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, F+98397, b+32)
	a = m.M
	goto c
M:
	s = p + 2
	goto a
N:
	s = p + 3
	goto a
O:
	s = l2 + R
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+80))
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = as + 1
P:
	at = *(*int32)(unsafe.Add(a, uint32(b)+84))
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	av = *(*int32)(unsafe.Add(a, uint32(au)+52))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+56))
	if aw == 0 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto x
	}
	bO = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, g)
	a = m.M
	h = bO
y:
	if h == 0 {
		goto Q
	}
	ay = 0
	az = 299
	aA = Fn8731(m, g, at)
	a = m.M
	if ay <= aA {
		goto R
	}
	aB = 0
	ab = aB
	ac = g
	ad = aB
	ae = az
z:
	a9 = m.G1
	Fn8617(m, a9+5356, ae, a9+2566)
	a = m.M
	l = ab
	z = ac
	n = ad
	A = ay
k:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if l == 0 {
		goto l
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto l
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	B = z
	r = A
S:
	bj = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bj {
		goto B
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bk
	if bk != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
B:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto n
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto n
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		t = r
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		t = r
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		t = r
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	t = r
	goto e
C:
	ap = 3
	aq = l2 & ap
	if aq == ap {
		T = l2
		goto T
	}
	Q = b + 80 + l2<<2
	R = 0
U:
	bJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bJ == 0 {
		goto O
	}
	S = R + 1
	if aq^S != 3 {
		Q = Q + 4
		R = S
		goto U
	}
	T = l2 + S
T:
	if uint32(l2) < 3 {
		goto f
	}
	o = b + 80 + T<<2
	p = T
V:
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if bK == 0 {
		s = p
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bL != 0 {
		goto W
	}
	s = p + 1
	goto a
J:
	bH = m.G1
	bI = Fn8695(m, l3, ai, b+64, b+80, l2, u, bH+5362)
	a = m.M
	if bI < 0 {
		goto c
	}
	goto C
u:
	if l2 != 3 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
v:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bC = m.G1
	bD = Fn8695(m, l3, ai, b+64, b+80, l2, u, bC+5362)
	a = m.M
	if bD < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto C
w:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto v
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto w
W:
	bM = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bM == 0 {
		goto M
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bN == 0 {
		goto N
	}
	ar = p + 4
	if ar != 3 {
		o = o + 16
		p = ar
		goto V
	}
	goto f
x:
	if av == 0 {
		goto ad
	}
	bP = *(*int32)(unsafe.Add(a, uint32(av)+12))
	if bP != 0 {
		bQ = Fn8729(m, f, g)
		a = m.M
		h = bQ
		goto y
	}
ad:
	bR = Fn8730(m, f, g)
	a = m.M
	h = bR
	goto y
ae:
	ba = m.G5
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < bb {
		l = x
		z = d
		n = y
		A = ba
		goto k
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb + 1
	l = x
	z = d
	n = y
	A = bc
	goto k
R:
	aD = 0
	d = g
	j = aD
	k = aD
	aE = aA
af:
	if aE != 0 {
		goto ag
	}
	x = k
	y = j
ah:
	cj = m.Env.PyObject_SetItem(m, f, d, h)
	a = m.M
	if 0 <= cj {
		goto ae
	}
	ab = x
	ac = d
	ad = y
	ae = 307
	goto z
Q:
	aC = m.G1
	Fn8617(m, aC+5356, 296, aC+2566)
	a = m.M
	B = g
	r = 0
	goto S
p:
	ab = e
	ac = Z
	ad = i
	ae = aa
	goto z
D:
	a8 = m.G1
	Fn8617(m, a8+5356, a7, a8+2566)
	a = m.M
	l = a6
	z = d
	n = j
	A = 0
	goto k
g:
	a6 = k
	a7 = 300
	goto D
ai:
	if 1073741823 < X {
		goto g
	}
	a5 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto g
E:
	Z = e
	aa = az
	goto p
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bS = m.G11
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[249])))
	if aF != bS {
		goto aj
	}
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if U&1 == 0 {
		goto ak
	}
	bU = m.Env.PyLong_FromLong(m, int32(-1))
	a = m.M
	c = bU
b:
	if c == 0 {
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G11
	b6 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[249])))
	if b4 != b5 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if V&1 == 0 {
		goto al
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto am
	}
	e = c
r:
	if k == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+52))
	aW = *(*int32)(unsafe.Add(a, uint32(aU)+56))
	if aW == 0 {
		goto F
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto F
	}
	ce = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, f, e)
	a = m.M
	i = ce
G:
	if i != 0 {
		goto an
	}
	a6 = e
	a7 = 301
	goto D
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aH != 0 {
		goto ap
	}
	aK = aJ
aq:
	b3 = m.Env.PyLong_FromLong(m, aK+-1)
	a = m.M
	c = b3
	goto b
aj:
	b0 = m.G12
	if aF != b0 {
		goto ar
	}
	ct = *(*float64)(unsafe.Add(a, uint32(d)+8))
	b1 = m.Env.PyFloat_FromDouble(m, base.F64_add(ct, float64(-1)))
	a = m.M
	c = b1
	goto b
ak:
	aH = U & 2
	aI = int32(uint32(U) >> 3)
	if aI == 1 {
		goto ao
	}
	if aI != 2 {
		goto as
	}
	cp = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cq = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	by = cp<<30 | cq
	if aH != 0 {
		goto at
	}
	bz = by
au:
	bV = m.Env.PyLong_FromLongLong(m, bz+-1)
	a = m.M
	c = bV
	goto b
as:
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+48))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	bZ = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	c = bZ
	goto b
at:
	bz = 0 - by
	goto au
ar:
	b2 = m.Env.PyNumber_Subtract(m, d, aG)
	a = m.M
	c = b2
	goto b
ap:
	aK = 0 - aJ
	goto aq
H:
	if 1073741823 < Y {
		e = w
		goto r
	}
	aR = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		e = w
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = w
	goto r
h:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 0 {
		goto ai
	}
	w = q
	Y = X
	goto H
av:
	cd = m.Env.PyLong_FromLong(m, int32(uint32(W)>>1))
	a = m.M
	q = cd
	goto h
q:
	cc = m.Env.PyNumber_Rshift(m, c, aL)
	a = m.M
	q = cc
	goto h
al:
	aO = V & 2
	aP = int32(uint32(V) >> 3)
	if aP == 1 {
		goto aw
	}
	if aP != 2 {
		goto ax
	}
	cr = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	cs = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	bA = cr<<30 | cs
	if aO != 0 {
		goto ay
	}
	af = bA
az:
	if af < 0 {
		goto q
	}
	b7 = m.Env.PyLong_FromLongLong(m, int64(uint64(af)>>1))
	a = m.M
	q = b7
	goto h
am:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	w = c
	Y = aN
	goto H
aw:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		goto aA
	}
	W = aQ
aB:
	if 0 <= W {
		goto av
	}
	goto q
ax:
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+48))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+48))
	cb = m.T0[ca].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	q = cb
	goto h
ay:
	af = 0 - bA
	goto az
aA:
	W = 0 - aQ
	goto aB
F:
	if aV == 0 {
		goto aC
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	if cf != 0 {
		cg = Fn8729(m, f, e)
		a = m.M
		i = cg
		goto G
	}
aC:
	ch = Fn8730(m, f, e)
	a = m.M
	i = ch
	goto G
an:
	if j == 0 {
		goto t
	}
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto t
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	a0 = Fn8714(m, i, h)
	a = m.M
	if !(0 <= a0) {
		Z = d
		aa = 302
		goto p
	}
	if a0 == 0 {
		x = e
		y = i
		goto ah
	}
	ci = m.Env.PyObject_SetItem(m, f, d, i)
	a = m.M
	if !(0 <= ci) {
		Z = d
		aa = 303
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a1 + 1
aD:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto I
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	a4 = Fn8731(m, e, at)
	a = m.M
	if 0 <= a4 {
		d = e
		j = i
		k = e
		aE = a4
		goto af
	}
	goto E
	goto E
}
func Fn8954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bK, b, ah, bL, I, J, ai, K, aj, bM, bN, ak, bO, al, bP, am int32
	var L, bQ, A, bR, bS, bT, B, an, ao, C, ap, N, O, aq, bU, ar int32
	var bV, as, r, g, at, bW, au, bX, av, bY, u, bZ, aw, ax, ay, b0 int32
	var b1, b2, D, az, aA, aB, b3, h, aC, P, b4, aD, b5, aE, b6, b7 int32
	var Q, aF, aG, b8, R, aH, q, aI, aJ, aK, aL, b9, aM, ca, aN, cb int32
	var cc, i, aO, cd, aP, ce, aQ, cf, cg, aR, S, aS, aT, ch, aU, aV int32
	var j, aW, aX, aY, aZ, ci, a0, cj, a1, ck, cl, k, T, cm, a2, cn int32
	var a3, co, cp, U, a4, a5, cq, V, a6, l, a7, a8, a9, ba, cr, cs int32
	var ct, cu, bb, bc, bd, cv, be, cw, bf, cx, cy, n, W, cz, bg, cA int32
	var bh, cB, cC, X, Y, Z, bi, bj, cD, bk, bl, o, bm, bn, bo, bp int32
	var cE, bq, cF, br, cG, cH, p, aa, cI, bs, cJ, bt, cK, cL, ab, bu int32
	var bv, cM, ac, bw, E, bx, by, bz, bA, s, bB, bC, v, w, x, y int32
	var cN, cO, cP, ad, ae, bD, d, e, c, f, bE, cQ, af, ag, F, bF int32
	var t, G, bG, bH, H, bI, bJ, z int32
	var cR int64
	_, _, _ = bT, bZ, b2
	bK = m.G0
	b = bK - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bL
	cR = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[251])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cR
	if l3 == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto g
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 59555
	bZ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto I
	}
	aw = u + 7019
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto K
	}
	ax = 2
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto M
	}
	ay = u + 26280
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	b0 = m.G26
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, u+98397, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aB = m.G1
	Fn8915(m, aB+59538, 12, aB+3477)
	a = m.M
	z = 0
d:
	m.G0 = b + 80
	return z
o:
	aC = 0
	P = 19
	if h == aC {
		ad = g
		ae = P
		goto i
	}
	b4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[253])))
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b5)+64))
	if aE == 0 {
		goto O
	}
	b6 = m.G1
	b7 = m.Env.Py_EnterRecursiveCall(m, b6+12836)
	a = m.M
	if b7 == 0 {
		goto P
	}
	d = 0
	e = h
	c = g
	f = P
a:
	Fn8903(m, e)
	a = m.M
	Fn8903(m, d)
	a = m.M
	bE = m.G1
	Fn8915(m, bE+59538, f, bE+3477)
	a = m.M
	cQ = *(*int32)(unsafe.Add(a, uint32(c)))
	af = cQ
	ag = c
	F = aC
Q:
	if 1073741823 < af {
		t = F
		goto j
	}
	bF = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bF
	if bF != 0 {
		t = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	t = F
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if G == 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bG {
		goto k
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bH
	if bH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = t
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bI {
		z = t
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bJ
	if bJ != 0 {
		z = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = t
	goto d
R:
	b3 = m.Env.PyObject_GetAttr(m, g, au)
	a = m.M
	h = b3
	goto o
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
S:
	bW = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[252])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if av == 0 {
		goto R
	}
	bY = m.T0[av].(func(*base.Module, int32, int32) int32)(m, g, au)
	a = m.M
	h = bY
	goto o
l:
	switch l2 + -1 {
	case 0:
		N = 0
		goto p
	case 1:
		goto T
	default:
		goto H
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < an {
		goto c
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ao
	if ao != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
m:
	bM = m.G1
	bN = Fn8955(m, l3, l1+l2<<2, b+56, b+72, l2, I, bM+59555)
	a = m.M
	if bN < 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ak != 0 {
		L = ak
		goto U
	}
	bO = m.G33
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto V
	}
	bP = m.G33
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
V:
	am = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	L = am
U:
	if l2 != 0 {
		r = L
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bQ != 0 {
		r = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 59555
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 7679
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 99017
	bR = m.G26
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, A+98397, b+32)
	a = m.M
	goto g
n:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	goto m
G:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto n
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if N != 0 {
		r = N
		goto e
	}
	bU = m.G33
	ar = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ar {
		goto Z
	}
	bV = m.G33
	*(*int32)(unsafe.Add(a, uint32(bV))) = ar + 1
Z:
	as = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	r = as
	goto e
T:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	N = C
	goto p
I:
	aw = u + 7679
	goto J
K:
	ax = 1
	goto L
M:
	ay = u + 99017
	goto N
i:
	bD = 0
	d = bD
	e = bD
	c = ad
	f = ae
	goto a
b:
	cN = m.G1
	cO = m.G28
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	m.Env.PyErr_SetString(m, cP, cN+47128)
	a = m.M
	d = v
	e = w
	c = x
	f = y
	goto a
q:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	b9 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[252])))
	ca = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aN == 0 {
		goto ab
	}
	cb = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, q, aM)
	a = m.M
	i = cb
ac:
	aO = 20
	if i != 0 {
		goto ad
	}
	aR = 0
ae:
	d = aR
	e = 0
	c = q
	f = aO
	goto a
O:
	R = 0
	aH = m.Env.PyObject_Call(m, h, aD, R)
	a = m.M
	if aH == R {
		d = R
		e = h
		c = g
		f = P
		goto a
	}
	q = aH
	goto q
P:
	Q = 0
	aF = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, h, aD, Q)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aF != 0 {
		q = aF
		goto q
	}
	aG = 19
	b8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b8 != 0 {
		d = Q
		e = h
		c = g
		f = aG
		goto a
	}
	v = Q
	w = h
	x = g
	y = aG
	goto b
ab:
	cc = m.Env.PyObject_GetAttr(m, q, aM)
	a = m.M
	i = cc
	goto ac
t:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto u
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	aY = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	ci = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[252])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if a1 == 0 {
		goto af
	}
	ck = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, j, a0)
	a = m.M
	k = ck
ag:
	T = 21
	if k == 0 {
		ad = j
		ae = T
		goto i
	}
	cm = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[254])))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cn)+64))
	if a3 == 0 {
		goto ah
	}
	co = m.G1
	cp = m.Env.Py_EnterRecursiveCall(m, co+12836)
	a = m.M
	if cp == 0 {
		goto ai
	}
	d = 0
	e = k
	c = j
	f = T
	goto a
aj:
	aU = 0
	aV = m.Env.PyObject_Call(m, i, aP, aU)
	a = m.M
	if aV != 0 {
		j = aV
		goto t
	}
	d = i
	e = aU
	c = q
	f = aO
	goto a
ak:
	S = 0
	aS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, i, aP, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aS != 0 {
		j = aS
		goto t
	}
	aT = 20
	ch = m.Env.PyErr_Occurred(m)
	a = m.M
	if ch == 0 {
		v = i
		w = S
		x = q
		y = aT
		goto b
	}
	d = i
	e = S
	c = q
	f = aT
	goto a
ad:
	cd = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[255])))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ce)+64))
	if aQ == 0 {
		goto aj
	}
	cf = m.G1
	cg = m.Env.Py_EnterRecursiveCall(m, cf+12836)
	a = m.M
	if cg == 0 {
		goto ak
	}
	aR = i
	goto ae
af:
	cl = m.Env.PyObject_GetAttr(m, j, a0)
	a = m.M
	k = cl
	goto ag
w:
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto x
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cr = m.G33
	if r == cr {
		goto z
	}
	cs = m.G34
	if r == cs {
		goto z
	}
	ct = m.G5
	if r != ct {
		goto al
	}
z:
	cu = m.G33
	bd = base.B2i32(r == cu)
am:
	if bd == 0 {
		s = l
		goto f
	}
	cv = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[252])))
	cw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bf == 0 {
		goto an
	}
	cx = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, l, be)
	a = m.M
	n = cx
ao:
	W = 23
	if n != 0 {
		goto ap
	}
	X = 0
	Y = W
A:
	d = X
	e = 0
	c = l
	f = Y
	goto a
ah:
	V = 0
	a6 = m.Env.PyObject_Call(m, k, a2, V)
	a = m.M
	if a6 == V {
		d = V
		e = k
		c = j
		f = T
		goto a
	}
	l = a6
	goto w
ai:
	U = 0
	a4 = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, k, a2, U)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a4 != 0 {
		l = a4
		goto w
	}
	a5 = 21
	cq = m.Env.PyErr_Occurred(m)
	a = m.M
	if cq == 0 {
		v = U
		w = k
		x = j
		y = a5
		goto b
	}
	d = U
	e = k
	c = j
	f = a5
	goto a
f:
	bB = *(*int32)(unsafe.Add(a, uint32(s)))
	if bB <= 1073741823 {
		goto aq
	}
	t = s
	goto j
B:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto C
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[252])))
	cF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	br = *(*int32)(unsafe.Add(a, uint32(cF)+72))
	if br == 0 {
		goto ar
	}
	cG = m.T0[br].(func(*base.Module, int32, int32) int32)(m, o, bq)
	a = m.M
	p = cG
as:
	aa = 24
	if p == 0 {
		ad = o
		ae = aa
		goto i
	}
	cI = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(cI)+uint32(_consts[256])))
	cJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cJ)+64))
	if bt == 0 {
		goto at
	}
	cK = m.G1
	cL = m.Env.Py_EnterRecursiveCall(m, cK+12836)
	a = m.M
	if cL == 0 {
		goto au
	}
	d = 0
	e = p
	c = o
	f = aa
	goto a
av:
	bk = 0
	bl = m.Env.PyObject_Call(m, n, bg, bk)
	a = m.M
	if bl != 0 {
		o = bl
		goto B
	}
	d = n
	e = bk
	c = l
	f = W
	goto a
aw:
	Z = 0
	bi = m.T0[bh].(func(*base.Module, int32, int32, int32) int32)(m, n, bg, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bi != 0 {
		o = bi
		goto B
	}
	bj = 23
	cD = m.Env.PyErr_Occurred(m)
	a = m.M
	if cD == 0 {
		v = n
		w = Z
		x = l
		y = bj
		goto b
	}
	d = n
	e = Z
	c = l
	f = bj
	goto a
al:
	bb = 0
	bc = m.Env.PyObject_IsTrue(m, r)
	a = m.M
	if bb <= bc {
		bd = bc
		goto am
	}
	X = bb
	Y = 22
	goto A
an:
	cy = m.Env.PyObject_GetAttr(m, l, be)
	a = m.M
	n = cy
	goto ao
ap:
	cz = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[257])))
	cA = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(cA)+64))
	if bh == 0 {
		goto av
	}
	cB = m.G1
	cC = m.Env.Py_EnterRecursiveCall(m, cB+12836)
	a = m.M
	if cC == 0 {
		goto aw
	}
	X = n
	Y = W
	goto A
ar:
	cH = m.Env.PyObject_GetAttr(m, o, bq)
	a = m.M
	p = cH
	goto as
E:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bx {
		goto F
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = by
	if by != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bz {
		s = E
		goto f
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bA
	if bA != 0 {
		s = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	s = E
	goto f
at:
	ac = 0
	bw = m.Env.PyObject_Call(m, p, bs, ac)
	a = m.M
	if bw == ac {
		d = ac
		e = p
		c = o
		f = aa
		goto a
	}
	E = bw
	goto E
au:
	ab = 0
	bu = m.T0[bt].(func(*base.Module, int32, int32, int32) int32)(m, p, bs, ab)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bu != 0 {
		E = bu
		goto E
	}
	bv = 24
	cM = m.Env.PyErr_Occurred(m)
	a = m.M
	if cM == 0 {
		v = ab
		w = p
		x = o
		y = bv
		goto b
	}
	d = ab
	e = p
	c = o
	f = bv
	goto a
aq:
	bC = bB + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = bC
	af = bC
	ag = s
	F = s
	goto Q
}
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var av, bQ, b, bR, aa, ab, aw, ac, bS, bT, q, H, bU, bV, bW, I int32
	var ax, f, J, ay, bX, bY, az, e, aA, aB, K, bZ, b0, b1, aC, aD int32
	var aE, b2, b3, aF, aG, L, aH, b4, ad, N, aI, b5, aJ, ae, aK, aL int32
	var v, b6, b7, b8, b9, af, aM, aN, aO, ca, cb, cc, O, aP, P, aQ int32
	var ag, aR, aS, aT, ah, aU, w, x, y, aV, aW, h, aX, aY, cd, ce int32
	var Q, p, aZ, cf, r, cg, z, ch, ci, a0, a1, a2, a3, a4, a5, d int32
	var c, g, a6, a7, cj, ck, cl, cm, a8, a9, cn, co, ba, bb, cp, cq int32
	var n, bc, bd, ai, cr, cs, ct, cu, be, bf, bg, bh, A, cv, cw, bi int32
	var bj, bk, bl, cx, cy, R, bm, bn, o, bo, S, aj, ak, bp, bq, cz int32
	var cA, cB, cC, cD, B, br, bs, bt, bu, bv, C, D, E, bw, bx, by int32
	var bz, bA, al, bB, bC, bD, T, am, an, ao, ap, U, V, W, X, Y int32
	var bE, bF, aq, ar, as, at, au, i, j, k, l, bG, s, t, F, u int32
	var bH, bI, bJ, bK, bL, bM, Z, bN, bO, bP, G int32
	var cE int64
	_, _, _, _, _ = bW, b1, b9, cc, cD
	av = 0
	bQ = m.G0
	b = bQ - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = av
	bR = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[258])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cE
	if l3 == av {
		goto p
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 65776
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K + 99017
	bZ = m.G26
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, K+98397, b+48)
	a = m.M
b:
	bP = m.G1
	Fn9099(m, bP+65764, 187, bP+1117)
	a = m.M
	G = 0
c:
	m.G0 = b + 112
	return G
e:
	if s == 0 {
		goto f
	}
	bH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bH {
		goto f
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bI
	if bI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bJ {
		goto g
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bK
	if bK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	bL = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bL {
		goto r
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bM
	if bM != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z == 0 {
		G = t
		goto c
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		G = t
		goto c
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		G = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = t
	goto c
a:
	bG = m.G1
	Fn9099(m, bG+65764, l, bG+1117)
	a = m.M
	s = i
	t = 0
	F = j
	u = k
	goto e
h:
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	i = aq
	j = as
	k = at
	l = au
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		i = U
		j = W
		k = X
		l = Y
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		i = U
		j = W
		k = X
		l = Y
		goto a
	}
	aq = U
	ar = V
	as = W
	at = X
	au = Y
	goto h
i:
	U = ao
	V = e
	W = f
	X = 0
	Y = ap
	goto s
j:
	i = am
	j = f
	k = 0
	l = an
	goto a
N:
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G16
	if aE == b2 {
		goto O
	}
	b3 = m.G22
	if aE != b3 {
		goto P
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aF != 3 {
		v = aF
		goto t
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	L = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aH {
		ad = aG
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aH + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ad = b4
Q:
	N = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aI {
		aJ = ad
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aI + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aJ = b5
R:
	ae = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aK <= 1073741823 {
		aS = N
		aT = L
		ah = ae
		aU = aK
		goto u
	}
	w = N
	x = L
	y = ae
v:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		d = w
		c = x
		g = y
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW == 0 {
		a2 = w
		a3 = e
		a4 = x
		a5 = y
		goto w
	}
	d = w
	c = x
	g = y
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto x
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cj = m.G33
	if d == cj {
		goto y
	}
	ck = m.G34
	if d == ck {
		goto y
	}
	cl = m.G5
	if d != cl {
		goto S
	}
y:
	cm = m.G33
	a9 = base.B2i32(d == cm)
T:
	if a9 != 0 {
		goto U
	}
	o = c
k:
	bo = *(*int32)(unsafe.Add(a, uint32(o)))
	if bo <= 1073741823 {
		goto V
	}
	s = d
	t = o
	F = o
	u = g
	goto e
W:
	if q == 0 {
		goto b
	}
	aC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aD
	if aD != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
l:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < J {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 1
	if J == 1073741823 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = J + 2
z:
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	az = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+104, int32(-2147483646), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if e != 0 {
		goto N
	}
	am = az
	an = 189
	goto j
p:
	if l2 != 1 {
		goto M
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	f = I
	goto l
q:
	ac = 0
	bS = m.G1
	bT = Fn9199(m, l3, l1+l2<<2, b+104, ac, b+100, l2, aa, bS+65776, ac)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if bT < ac {
		goto W
	}
	if l2 != 0 {
		f = q
		goto l
	}
	if q != 0 {
		f = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H + 65776
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H + 99017
	bU = m.G26
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, H+98397, b+80)
	a = m.M
	goto b
L:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	goto q
B:
	if C == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	if E == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	bA = 189
	al = 0
	if D == al {
		am = al
		an = bA
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bB {
		am = al
		an = bA
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bC
	bD = 189
	T = 0
	if bC != 0 {
		i = T
		j = f
		k = T
		l = bD
		goto a
	}
	aq = T
	ar = D
	as = f
	at = T
	au = bD
	goto h
C:
	bu = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bu {
		goto D
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bv
	if bv != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	C = br
	D = bt
	E = bs
	goto B
o:
	bp = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	cz = Fn9103(m)
	a = m.M
	if cz != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ak
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aj
	cA = m.G1
	cB = m.G39
	cC = *(*int32)(unsafe.Add(a, uint32(cB)))
	cD = m.Env.PyErr_Format(m, cC, cA+49410, b+32)
	a = m.M
Z:
	B = 0
	if p == B {
		C = S
		D = B
		E = B
		goto B
	}
	br = S
	bs = B
	bt = B
	goto C
w:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	d = a2
	c = a4
	g = a5
	goto d
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(ce)+112))
	p = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if p != 0 {
		goto ab
	}
	aZ = 0
	S = aZ
	aj = cd + 26280
	ak = aZ
	goto o
G:
	ao = 0
	ap = 189
	goto i
P:
	h = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if h != 0 {
		goto aa
	}
	goto G
u:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aU + 1
	w = aS
	x = aT
	y = ah
	goto v
ac:
	O = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aP + 1
ad:
	P = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aQ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aQ + 1
ae:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741824 <= aR {
		w = P
		x = O
		y = ag
		goto v
	}
	aS = P
	aT = O
	ah = ag
	aU = aR
	goto u
t:
	if v < 4 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b6 = m.G1
	b7 = m.G39
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, b6+98481, b)
	a = m.M
	goto G
O:
	aL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aL == 3 {
		goto ac
	}
	v = aL
	goto t
af:
	af = 0
	aM = 189
	if v < af {
		ao = af
		ap = aM
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = v
	aN = m.G1
	if v == 1 {
		goto ag
	}
	aO = 26280
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aN + aO
	ca = m.G39
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, aN+49410, b+16)
	a = m.M
	ao = af
	ap = aM
	goto i
ag:
	aO = 99017
	goto ah
ab:
	cf = m.G1
	r = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if r == 0 {
		S = 0
		aj = cf + 99017
		ak = 1
		goto o
	}
	cg = m.G1
	z = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if z == 0 {
		S = r
		aj = cg + 26280
		ak = 2
		goto o
	}
	ch = m.T0[Q].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	ci = Fn9197(m, ch, 3)
	a = m.M
	if ci < 0 {
		br = r
		bs = z
		bt = h
		goto C
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		d = r
		c = p
		g = z
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		d = r
		c = p
		g = z
		goto d
	}
	a2 = r
	a3 = h
	a4 = p
	a5 = z
	goto w
S:
	a8 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= a8 {
		a9 = a8
		goto T
	}
	i = d
	j = c
	k = g
	l = 190
	goto a
U:
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[261])))
	if co == 0 {
		goto H
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ba + 1
ai:
	bb = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[264])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	n = m.Env.PyObject_VectorcallMethod(m, cq, b+104, int32(-2147483646), int32(0))
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto I
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ai = 191
	if n == 0 {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	cr = m.G33
	if n == cr {
		goto J
	}
	cs = m.G34
	if n == cs {
		goto J
	}
	ct = m.G5
	if n != ct {
		goto aj
	}
J:
	cu = m.G33
	bf = base.B2i32(n == cu)
ak:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto K
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
K:
	if bf != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	A = m.Env.PyTuple_FromArray(m, b+104, int32(1))
	a = m.M
	if A == 0 {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	cv = m.G42
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	bi = 0
	Fn9136(m, cw, A, bi, bi)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bj {
		i = d
		j = c
		k = g
		l = ai
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bk
	bl = 191
	if bk == 0 {
		aq = d
		ar = A
		as = c
		at = g
		au = bl
		goto h
	}
	i = d
	j = c
	k = g
	l = bl
	goto a
H:
	cx = m.G1
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[262])))
	R = m.Env.PyNumber_InPlaceAdd(m, c, cy)
	a = m.M
	if R != 0 {
		goto al
	}
	i = d
	j = c
	k = g
	l = 192
	goto a
aj:
	be = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= be {
		bf = be
		goto ak
	}
	U = d
	V = n
	W = c
	X = g
	Y = 191
	goto s
al:
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		o = R
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		o = R
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = R
	goto k
V:
	*(*int32)(unsafe.Add(a, uint32(o))) = bo + 1
	s = d
	t = o
	F = o
	u = g
	goto e
}
func Fn10059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bL, b, aq, bM, D, ar, U, as, V, at, W, bN, bO, X, au, Y int32
	var av, E, bP, bQ, bR, Z, bS, bT, aw, aa, ab, ax, bU, ay, az, ac int32
	var k, l, bV, bW, bX, bY, aA, n, aB, o, aC, bZ, b0, c, aD, aE int32
	var aF, aG, b1, b2, aH, aI, F, aJ, b3, ad, G, aK, b4, aL, ae, aM int32
	var aN, q, b5, b6, b7, b8, aO, aP, b9, ca, cb, H, aQ, I, aR, af int32
	var aS, aT, aU, ag, aV, r, s, t, aW, aX, d, aY, aZ, cc, cd, J int32
	var i, a0, ce, p, cf, u, cg, ch, a1, a2, a3, a4, a5, a6, h, f int32
	var e, ci, a7, cj, a8, ck, cl, a9, ba, bb, bc, cm, bd, cn, be, co int32
	var cp, bf, bg, bh, bi, bj, bk, bl, K, ah, ai, bm, bn, cq, cr, cs int32
	var ct, cu, v, aj, w, ak, al, bo, bp, x, am, an, bq, br, ao, L int32
	var N, O, bs, bt, y, j, bu, bv, bw, ap, z, A, bx, by, bz, bA int32
	var bB, g, P, bC, bD, Q, bE, bF, B, R, cv, cw, cx, S, bG, bH int32
	var T, bI, bJ, bK, C int32
	var cy int64
	_, _, _, _, _ = bR, b8, cb, cu, cx
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bM
	cy = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto p
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto q
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 26280
	bP = m.G26
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+98397, b+48)
	a = m.M
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	bI = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bI {
		goto j
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bJ
	if bJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bK = m.G1
	Fn9809(m, bK+76696, 392, bK+3661)
	a = m.M
	C = 0
e:
	m.G0 = b + 128
	return C
c:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R + 77850
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R + 26280
	cv = m.G26
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_Format(m, cw, R+98397, b+80)
	a = m.M
	goto c
J:
	B = k + 2
	goto a
K:
	B = k + 3
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
L:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = n
	c = m.Env.PyObject_VectorcallMethod(m, b0, b+104, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if c != 0 {
		goto M
	}
	aF = m.G1
	Fn9809(m, aF+76696, 393, aF+3661)
	a = m.M
	g = 0
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if P == 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		goto k
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if Q == 0 {
		C = g
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bE {
		C = g
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bF
	if bF != 0 {
		C = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = g
	goto e
s:
	aw = (2 - l2) & 3
	if aw == 0 {
		ac = l2
		goto N
	}
	aa = l2
	ab = b + 120 + l2<<2
	ax = aw
O:
	bU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bU == 0 {
		B = aa
		goto a
	}
	ay = aa + 1
	az = ax + -1
	if az != 0 {
		aa = ay
		ab = ab + 4
		ax = az
		goto O
	}
	ac = ay
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ac
	l = b + 120 + ac<<2
P:
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	if bV == 0 {
		B = k
		goto a
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bW != 0 {
		goto Q
	}
	B = k + 1
	goto a
G:
	Z = 0
	bS = m.G1
	bT = Fn9997(m, l3, ar, b+104, Z, b+120, l2, D, bS+77850, Z)
	a = m.M
	if bT < Z {
		goto c
	}
	goto s
p:
	if l2 != 2 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = au + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Y
	goto f
q:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	W = 0
	bN = m.G1
	bO = Fn9997(m, l3, ar, b+104, W, b+120, l2, D, bN+77850, W)
	a = m.M
	if bO < W {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = U
	goto q
Q:
	bX = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bX == 0 {
		goto J
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bY == 0 {
		goto K
	}
	aA = k + 4
	if aA != 2 {
		k = aA
		l = l + 16
		goto P
	}
	goto f
M:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b1 = m.G16
	if aG == b1 {
		goto V
	}
	b2 = m.G22
	if aG != b2 {
		goto W
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 3 {
		q = aH
		goto t
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	F = *(*int32)(unsafe.Add(a, uint32(aI)))
	aJ = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aJ {
		ad = aI
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aJ + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ad = b3
X:
	G = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aK {
		aL = ad
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aK + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = b4
Y:
	ae = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aM = *(*int32)(unsafe.Add(a, uint32(ae)))
	if aM <= 1073741823 {
		aT = G
		aU = F
		ag = ae
		aV = aM
		goto u
	}
	r = G
	s = F
	t = ae
v:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		h = r
		f = s
		e = t
		goto g
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX == 0 {
		a3 = r
		a4 = s
		a5 = c
		a6 = t
		goto w
	}
	h = r
	f = s
	e = t
g:
	ci = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[269])))
	cj = *(*int32)(unsafe.Add(a, uint32(o)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a8 == 0 {
		goto Z
	}
	ck = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, o, a7, f)
	a = m.M
	a9 = ck
aa:
	ba = 0
	if a9 < ba {
		aj = h
		w = f
		ak = e
		al = ba
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cm = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[270])))
	cn = *(*int32)(unsafe.Add(a, uint32(o)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if be == 0 {
		goto ab
	}
	co = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, o, bd, e)
	a = m.M
	bf = co
ac:
	bg = 0
	if bf < bg {
		L = h
		N = bg
		O = e
		goto y
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bh {
		goto z
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bi
	if bi != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		z = h
		A = bj
		goto A
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	z = h
	A = bl
A:
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		g = A
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		g = A
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	g = A
	goto b
h:
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bz {
		goto B
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	bB = m.G1
	Fn9809(m, bB+76696, 393, bB+3661)
	a = m.M
	g = 0
	goto b
i:
	if j == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	bw = m.G1
	Fn9809(m, bw+76696, 393, bw+3661)
	a = m.M
	ap = 0
	if y == ap {
		g = ap
		goto b
	}
	z = y
	A = ap
	goto A
y:
	bs = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bs {
		y = L
		j = N
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bt
	if bt != 0 {
		y = L
		j = N
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = L
	j = N
	goto i
C:
	if x == 0 {
		goto n
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bq {
		goto n
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = br
	if br != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	ao = 0
	if an == ao {
		y = ao
		j = am
		goto i
	}
	L = ao
	N = am
	O = an
	goto y
l:
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto D
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	x = aj
	am = al
	an = ak
	goto C
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto E
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	cq = Fn10005(m)
	a = m.M
	if cq != 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ah
	cr = m.G1
	cs = m.G39
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, cr+49410, b+32)
	a = m.M
ad:
	v = 0
	if i == v {
		x = K
		am = v
		an = v
		goto C
	}
	aj = K
	w = i
	ak = v
	al = v
	goto l
w:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	h = a3
	f = a4
	e = a6
	goto g
W:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto h
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	J = *(*int32)(unsafe.Add(a, uint32(cd)+112))
	i = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if i != 0 {
		goto ae
	}
	a0 = 0
	K = a0
	ah = cc + 26280
	ai = a0
	goto o
u:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
	r = aT
	s = aU
	t = ag
	goto v
af:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ag:
	I = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
ah:
	af = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aS = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741824 <= aS {
		r = I
		s = H
		t = af
		goto v
	}
	aT = I
	aU = H
	ag = af
	aV = aS
	goto u
t:
	if q < 4 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	b5 = m.G1
	b6 = m.G39
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, b5+98481, b)
	a = m.M
	goto h
V:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aN == 3 {
		goto af
	}
	q = aN
	goto t
ai:
	if q < 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	aO = m.G1
	if q == 1 {
		goto aj
	}
	aP = 26280
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aO + aP
	b9 = m.G39
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aO+49410, b+16)
	a = m.M
	goto h
aj:
	aP = 99017
	goto ak
ae:
	ce = m.G1
	p = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if p == 0 {
		K = 0
		ah = ce + 99017
		ai = 1
		goto o
	}
	cf = m.G1
	u = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if u == 0 {
		K = p
		ah = cf + 26280
		ai = 2
		goto o
	}
	cg = m.T0[J].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ch = Fn10004(m, cg, 3)
	a = m.M
	if ch < 0 {
		aj = p
		w = i
		ak = u
		al = d
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		h = p
		f = i
		e = u
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		h = p
		f = i
		e = u
		goto g
	}
	a3 = p
	a4 = i
	a5 = d
	a6 = u
	goto w
Z:
	cl = m.Env.PyObject_SetAttr(m, o, a7, f)
	a = m.M
	a9 = cl
	goto aa
ab:
	cp = m.Env.PyObject_SetAttr(m, o, bd, e)
	a = m.M
	bf = cp
	goto ac
}
func Fn10105(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, af, bw, C, ag, R, ah, S, ai, T, bx, by, U, aj, V int32
	var ak, D, bz, bA, bB, W, bC, bD, al, X, Y, am, bE, an, ao, Z int32
	var o, p, bF, bG, bH, bI, ap, bJ, bK, q, r, bL, g, aq, bM, aa int32
	var bN, u, ar, as, bO, bP, bQ, at, au, d, bR, av, bS, aw, bT, bU int32
	var s, bV, bW, ab, ac, ax, ay, az, aA, t, v, aB, aC, aD, c, aE int32
	var aF, aG, aH, aI, aJ, aK, aL, bX, bY, aM, e, aN, aO, ad, w, bZ int32
	var b0, b1, b2, h, b3, b4, E, i, aP, aQ, aR, aS, b5, aT, ae, b6 int32
	var aU, j, aV, x, y, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, F, z, G, bd, be, H, I, J, bf, bg int32
	var k, l, bh, bi, f, bj, K, bk, bl, n, L, bm, bn, N, bo, bp int32
	var A, O, b7, b8, b9, P, bq, br, Q, bs, bt, bu, B int32
	var ca int64
	_, _ = bB, b9
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[271])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	ca = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[272])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == 0 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto m
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto n
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 42584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 26280
	bz = m.G26
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, D+98397, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Q == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bu = m.G1
	Fn9809(m, bu+42552, 732, bu+3661)
	a = m.M
	B = 0
e:
	m.G0 = b + 80
	return B
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if P == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 42584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 3762
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 26280
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, O+98397, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(b)+60))
	q = *(*int32)(unsafe.Add(a, uint32(b)+56))
	r = 0
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[273])))
	g = Fn9794(m, bL, r, r, r, r)
	a = m.M
	if g == r {
		goto J
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[274])))
	aa = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[275])))
	bN = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bM, aa, bN)
	a = m.M
	if u == 0 {
		goto K
	}
	ar = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ar {
		d = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ar + 1
	d = u
o:
	bR = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[276])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aw == 0 {
		goto L
	}
	bT = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	s = bT
M:
	if s != 0 {
		goto N
	}
	H = 0
	I = d
	J = 736
O:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		k = H
		l = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		k = H
		l = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	k = H
	l = J
h:
	if k == 0 {
		f = l
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		f = l
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
a:
	bj = m.G1
	Fn9809(m, bj+42552, f, bj+3661)
	a = m.M
	K = 0
P:
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		n = K
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		n = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto j
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto j
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		B = n
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		B = n
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		B = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = n
	goto e
p:
	al = (2 - l2) & 3
	if al == 0 {
		Z = l2
		goto Q
	}
	X = l2
	Y = b + 56 + l2<<2
	am = al
R:
	bE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bE == 0 {
		A = X
		goto b
	}
	an = X + 1
	ao = am + -1
	if ao != 0 {
		X = an
		Y = Y + 4
		am = ao
		goto R
	}
	Z = an
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 56 + Z<<2
S:
	bF = *(*int32)(unsafe.Add(a, uint32(p)))
	if bF == 0 {
		A = o
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bG != 0 {
		goto T
	}
	A = o + 1
	goto b
E:
	W = 0
	bC = m.G1
	bD = Fn9997(m, l3, ag, b+64, W, b+56, l2, C, bC+42584, W)
	a = m.M
	if bD < W {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto G
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ak {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ak + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = 0
	bx = m.G1
	by = Fn9997(m, l3, ag, b+64, T, b+56, l2, C, bx+42584, T)
	a = m.M
	if by < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
F:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto n
T:
	bH = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bH == 0 {
		goto H
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bI == 0 {
		goto I
	}
	ap = o + 4
	if ap != 2 {
		o = ap
		p = p + 16
		goto S
	}
	goto f
J:
	au = m.G1
	Fn9809(m, au+42552, 734, au+3661)
	a = m.M
	n = r
	goto i
K:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bO = m.G8
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, as, bP)
	a = m.M
	if bQ != 0 {
		goto Y
	}
	f = 736
	goto a
q:
	at = Fn9816(m, aa)
	a = m.M
	if at != 0 {
		d = at
		goto o
	}
	f = 736
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
L:
	bU = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	s = bU
	goto M
N:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bW = m.G32
	if bV == bW {
		goto Z
	}
	t = 0
	v = d
	aB = b + 68
	aC = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aD = 0
	c = Fn9801(m, v, aB, aC, aD)
	a = m.M
	if t == aD {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto r
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto s
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	aK = 736
	if c == 0 {
		f = aK
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	aM = 0
	e = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto t
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if e != 0 {
		goto ac
	}
	F = aM
	z = c
	G = 737
u:
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	if e == 0 {
		k = F
		l = G
		goto h
	}
	H = F
	I = e
	J = G
	goto O
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < ay {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = ay + 1
ae:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	t = ac
	v = ab
	aB = b + 64
	aC = 2
	goto aa
ac:
	ad = 0
	w = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[278])))
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[279])))
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[274])))
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[280])))
	h = Fn9800(m, w+845056, ad, bZ, ad, b0, b1, b2)
	a = m.M
	if h == 0 {
		F = ad
		z = c
		G = 738
		goto u
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G32
	if b3 != b4 {
		goto af
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
ag:
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ + 1
ah:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	b5 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[281])))
	if aT == 0 {
		goto ai
	}
	j = aT
	aV = b + 64
	x = E
	y = i
	aW = 2
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aX + 1
ak:
	aY = m.Env.PyObject_Vectorcall(m, x, aV, aW, j)
	a = m.M
	if y == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto y
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	a5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
B:
	if aY == 0 {
		f = aK
		goto a
	}
	K = aY
	goto P
C:
	F = h
	z = bb
	G = bc
	goto u
al:
	bb = c
	bc = 736
	goto C
ai:
	a9 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a9 {
		goto D
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ba
	if ba != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	bb = E
	bc = 736
	goto C
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	b6 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[281])))
	if aU == ae {
		goto al
	}
	j = aU
	aV = b + 68
	x = c
	y = ae
	aW = -2147483647
	goto aj
}
func Fn10619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bV, h, b, bW, bX, ao, bY, bZ, b0, v, b1, ap, b2, aq, b3, b4 int32
	var Q, b5, b6, ar, b7, R, b8, w, as, at, b9, ca, cb, au, av, aw int32
	var cc, cd, x, ax, ce, cf, ay, az, E, cg, aA, aB, aC, ch, ci, S int32
	var c, y, n, cj, ck, aD, cl, T, aE, U, aF, aG, V, W, aH, aI int32
	var cm, cn, co, aJ, aK, X, aL, F, aM, aN, Y, aO, cp, k, cq, cr int32
	var Z, aa, aP, aQ, aR, aS, z, o, aT, aU, cs, aV, aW, aX, aY, aZ int32
	var G, a0, a1, a2, a3, a4, a5, a6, ct, cu, cv, ab, a7, cw, a8, H int32
	var a9, ba, i, cx, bb, ac, cy, bc, cz, cA, p, cB, cC, ad, ae, bd int32
	var be, bf, bg, q, bh, A, bi, cD, d, bj, bk, bl, bm, bn, bo, bp int32
	var cE, cF, bq, br, bs, r, cG, bt, cH, I, af, J, K, bu, B, s int32
	var j, t, l, cI, cJ, bv, cK, ag, bw, ah, bx, by, ai, aj, bz, bA int32
	var cL, cM, cN, u, bB, bC, bD, bE, bF, bG, ak, bH, bI, bJ, bK, al int32
	var bL, L, bM, bN, cO, cP, cQ, am, bO, cR, bP, N, bQ, bR, e, f int32
	var C, D, bS, bT, g, an, cS, bU, O, P int32
	bV = m.G0
	h = bV - 16
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bW {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
		P = 0
	}
h:
	m.G0 = h + 16
	return P
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn10533(m, l0)
	a = m.M
	P = O
	goto h
a:
	an = 0
	cS = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cS == an {
		O = an
		goto d
	}
	bU = m.G1
	Fn10626(m)
	a = m.M
	Fn10523(m, bU+45751, g, bU+1780)
	a = m.M
	O = an
	goto d
i:
	bS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bS {
		g = C
		goto a
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bT
	if bT != 0 {
		g = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	g = C
	goto a
b:
	if f == 0 {
		g = e
		goto a
	}
	C = e
	D = f
	goto i
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bL
	if L == 0 {
		goto j
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		goto j
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	cO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cQ = m.Env.PySet_Add(m, cO, cP)
	a = m.M
	if cQ != -1 {
		goto L
	}
	e = 13
	f = al
	goto b
t:
	ak = 12
	bH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bH {
		e = ak
		f = r
		goto b
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bI
	if bI != 0 {
		e = ak
		f = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = ak
	f = r
	goto b
c:
	bE = m.G5
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < bF {
		O = bE
		goto d
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = bF + 1
	O = bG
	goto d
u:
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
	goto c
e:
	bB = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bC
	if bC != 0 {
		goto c
	}
	bD = u
	goto u
M:
	bz = m.T0[s].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	if bz != 0 {
		bJ = B
		bK = s
		al = j
		bL = bz
		goto s
	}
	bA = m.Env.PyErr_Occurred(m)
	a = m.M
	if bA == 0 {
		u = j
		goto e
	}
	cL = m.G37
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	cN = Fn10547(m, bA, cM)
	a = m.M
	if cN != 0 {
		goto N
	}
	e = 12
	f = j
	goto b
v:
	cI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cJ = m.G22
	bv = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cI != cJ {
		goto O
	}
	if bv <= t {
		u = l
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cK+t<<2)))
	bw = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bw < 1073741824 {
		by = bw
		ai = ag
		goto w
	}
	aj = ag
x:
	bJ = t + 1
	bK = 0
	al = l
	bL = aj
	goto s
f:
	if s != 0 {
		goto M
	}
	t = B
	l = j
	goto v
k:
	cx = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[282])))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cy)+72))
	if bc == 0 {
		goto P
	}
	cz = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, ac, bb)
	a = m.M
	p = cz
Q:
	if p != 0 {
		goto R
	}
	C = 12
	D = i
	goto i
l:
	n = S
S:
	if y != 0 {
		goto T
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G22
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if cj != ck {
		goto U
	}
	if aD <= n {
		goto g
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(cl+n<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE < 1073741824 {
		aG = aE
		V = T
		goto y
	}
	W = T
z:
	X = n + 1
	aL = W
V:
	F = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aL
	if F == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aO {
		k = Y
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO + 1
	cp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	k = cp
W:
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cr = m.G32
	if cq == cr {
		goto X
	}
	z = k
	o = 0
	aT = -2147483647
	aU = h + 8
Y:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = o
	cs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cs
	aV = Fn10545(m, z, aU, aT)
	a = m.M
	if o == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if aV != 0 {
		goto Z
	}
	e = 17
	f = c
	goto b
K:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aC
	if l2 == aC {
		goto aa
	}
	ch = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ci = *(*int32)(unsafe.Add(a, uint32(b)+36))
	S = ci
	c = aB
	y = ch
	goto l
ab:
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(x)+4))
	ce = m.G22
	if ax == ce {
		goto ac
	}
	cf = m.G16
	if ax != cf {
		goto ad
	}
ac:
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ay {
		az = 0
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ay + 1
	az = 0
ae:
	S = 0
	c = x
	y = az
	goto l
J:
	av = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aw
	if l2 == aw {
		goto af
	}
	cc = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = cd
	s = cc
	j = av
	goto f
I:
	bX = m.G5
	if l2 == bX {
		goto ag
	}
	ao = 5
	if l2 == 0 {
		g = ao
		goto a
	}
	bY = m.G1
	bZ = m.G26
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	m.Env.PyErr_SetString(m, b0, bY+35711)
	a = m.M
	g = ao
	goto a
ag:
	v = m.Env.PySet_New(m, int32(0))
	a = m.M
	if v == 0 {
		g = 9
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	b1 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[283])))
	b2 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aq == 0 {
		goto ah
	}
	b3 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, v, ap)
	a = m.M
	Q = b3
ai:
	if Q != 0 {
		goto aj
	}
	g = 10
	goto a
ah:
	b4 = m.Env.PyObject_GetAttr(m, v, ap)
	a = m.M
	Q = b4
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	b6 = m.G5
	if b5 != b6 {
		goto ab
	}
	ar = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[284])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[285])))
	b8 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, b7, R, b8)
	a = m.M
	if w == 0 {
		goto ak
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		i = w
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	i = w
	goto k
ak:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto B
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, at, ca)
	a = m.M
	if cb != 0 {
		goto al
	}
	g = 12
	goto a
B:
	au = Fn10546(m, R)
	a = m.M
	if au != 0 {
		i = au
		goto k
	}
	g = 12
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	e = 14
	f = av
	goto b
ad:
	E = m.Env.PyObject_GetIter(m, x)
	a = m.M
	if E == 0 {
		g = 16
		goto a
	}
	cg = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(cg)+112))
	if aA != 0 {
		S = -1
		c = E
		y = aA
		goto l
	}
	C = 16
	D = E
	goto i
aa:
	e = 20
	f = aB
	goto b
am:
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cv = m.Env.PySet_Add(m, ct, cu)
	a = m.M
	if cv != -1 {
		goto an
	}
	e = 19
	f = c
	goto b
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto c
	}
	bD = c
	goto u
T:
	aH = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aH != 0 {
		X = n
		aL = aH
		goto V
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	cm = m.G37
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = Fn10547(m, aI, cn)
	a = m.M
	if co != 0 {
		goto ao
	}
	e = 16
	f = c
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
	W = V
	goto z
U:
	if aD <= n {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aF {
		W = U
		goto z
	}
	aG = aF
	V = U
	goto y
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aP {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aP + 1
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aQ {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ + 1
aq:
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
	z = Z
	o = aa
	aT = 2
	aU = h + 4
	goto Y
Z:
	G = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	if G == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	a4 = m.Env.PySet_Contains(m, a2, a3)
	a = m.M
	if -1 < a4 {
		a6 = a4
		goto D
	}
	a5 = Fn10625(m, a2, a3)
	a = m.M
	if 0 <= a5 {
		a6 = a5
		goto D
	}
	e = 18
	f = c
	goto b
D:
	if a6 != 0 {
		n = X
		goto S
	}
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a7 {
		a8 = ab
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a7 + 1
	cw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a8 = cw
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if H == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto p
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	P = a8
	goto h
P:
	cA = m.Env.PyObject_GetAttr(m, ac, bb)
	a = m.M
	p = cA
	goto Q
R:
	cB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cC = m.G32
	if cB == cC {
		goto as
	}
	q = 0
	bh = h + 8
	A = i
	bi = -2147483646
at:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = q
	cD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cD
	d = Fn10545(m, A, bh, bi)
	a = m.M
	if q == 0 {
		goto q
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		goto q
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bl = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bl {
		goto E
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bm
	if bm != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
E:
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto F
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if d != 0 {
		goto au
	}
	g = 12
	goto a
as:
	ad = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < bd {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = bd + 1
av:
	be = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < be {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = be + 1
aw:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	q = ae
	bh = h + 4
	A = ad
	bi = 3
	goto at
au:
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = m.G22
	if bp == cE {
		goto ax
	}
	cF = m.G16
	if bp != cF {
		goto ay
	}
ax:
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	if bq <= 1073741823 {
		goto az
	}
	t = 0
	l = d
	goto v
H:
	if 1073741823 < af {
		B = I
		s = J
		j = K
		goto f
	}
	bu = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bu
	if bu != 0 {
		B = I
		s = J
		j = K
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	B = I
	s = J
	j = K
	goto f
ay:
	r = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if r == 0 {
		goto t
	}
	cG = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bt = *(*int32)(unsafe.Add(a, uint32(cG)+112))
	if bt == 0 {
		goto t
	}
	cH = *(*int32)(unsafe.Add(a, uint32(d)))
	I = -1
	af = cH
	J = bt
	K = r
	goto H
az:
	br = bq + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = br
	bs = 0
	I = bs
	af = br
	J = bs
	K = d
	goto H
w:
	*(*int32)(unsafe.Add(a, uint32(ai))) = by + 1
	aj = ai
	goto x
O:
	if bv <= t {
		u = l
		goto e
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l+t<<2+16)))
	bx = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bx {
		aj = ah
		goto x
	}
	by = bx
	ai = ah
	goto w
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	u = j
	goto e
L:
	am = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < bO {
		bP = am
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = bO + 1
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bP = cR
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bJ
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bQ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bQ {
		goto r
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bR
	if bR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	P = bP
	goto h
}
func Fn11801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, by, b, bz, L, N, af, bA, bB, w, O, ag, P, ah, q, bC int32
	var ai, aj, bD, bE, bF, ak, al, Q, am, D, R, E, an, bG, S, bH int32
	var x, ao, ap, bI, bJ, bK, aq, j, bL, ar, bM, as, bN, bO, k, at int32
	var au, bP, av, bQ, aw, bR, bS, f, ax, ay, bT, bU, bV, bW, az, aA int32
	var aB, aC, aD, T, bX, bY, g, aE, aF, bZ, U, b0, y, aG, aH, b1 int32
	var b2, b3, aI, r, V, b4, b5, b6, F, aJ, aK, aL, aM, aN, aO, e int32
	var aP, b7, W, b8, z, aQ, aR, b9, ca, cb, aS, l, cc, aT, cd, aU int32
	var ce, cf, i, aV, aW, aX, cg, aY, ch, aZ, ci, cj, h, G, a0, ck int32
	var cl, cm, cn, a1, a2, a3, a4, a5, a6, co, X, a7, cp, cq, a8, cr int32
	var Y, cs, A, a9, ba, ct, cu, cv, bb, n, cw, cx, Z, aa, bc, bd int32
	var be, bf, bg, B, s, bh, bi, bj, bk, bl, bm, bn, H, I, J, bo int32
	var bp, t, u, v, bq, br, ab, ac, ad, c, d, bs, o, p, bt, bu int32
	var K, bv, bw, bx, C int32
	var cy int64
	_ = bF
	ae = 0
	by = m.G0
	b = by - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	bz = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[286])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cy
	if l3 == ae {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto b
	}
	if L == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 52172
	bC = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	if -1 < l2 {
		goto K
	}
	ai = q + 7679
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if -1 < l2 {
		goto M
	}
	aj = q + 26280
N:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bD = m.G26
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, q+98397, b)
	a = m.M
b:
	bx = m.G1
	Fn11639(m, bx+52165, 639, bx+3007)
	a = m.M
	C = 0
c:
	m.G0 = b + 48
	return C
l:
	an = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[287])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[288])))
	bH = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bG, S, bH)
	a = m.M
	if x == 0 {
		goto O
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		j = x
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	j = x
m:
	bL = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[289])))
	bM = *(*int32)(unsafe.Add(a, uint32(j)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if as == 0 {
		goto P
	}
	bN = m.T0[as].(func(*base.Module, int32, int32) int32)(m, j, ar)
	a = m.M
	k = bN
Q:
	if k != 0 {
		goto R
	}
	t = 0
	u = j
	v = 641
e:
	bq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bq {
		c = t
		d = v
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = br
	if br != 0 {
		c = t
		d = v
		goto a
	}
	ab = t
	ac = u
	ad = v
n:
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	c = ab
	d = ad
a:
	bs = m.G1
	Fn11639(m, bs+52165, d, bs+3007)
	a = m.M
	o = c
	p = 0
f:
	if o == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		C = p
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bv {
		C = p
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bw
	if bw != 0 {
		C = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = p
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
	E = D
	goto d
S:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= am {
		E = Q
		goto d
	}
	D = Q
	R = am
	goto h
T:
	if w == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto b
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto b
j:
	switch l2 {
	case 0:
		goto U
	case 1:
		goto S
	default:
		goto J
	}
k:
	bA = m.G1
	bB = Fn11735(m, l3, l1+l2<<2, b+32, b+28, l2, L, bA+52172)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if bB < 0 {
		goto T
	}
	if w != 0 {
		goto l
	}
	O = m.G33
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if ag < 1073741824 {
		D = O
		R = ag
		goto h
	}
	E = O
	goto d
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = N
	goto k
U:
	P = m.G33
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if ah < 1073741824 {
		D = P
		R = ah
		goto h
	}
	E = P
	goto d
K:
	ai = q + 7019
	goto L
M:
	aj = q + 99017
	goto N
o:
	c = 0
	d = 641
	goto a
O:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	bI = m.G8
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ap, bJ)
	a = m.M
	if bK == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn11659(m, S)
	a = m.M
	if aq == 0 {
		goto o
	}
	j = aq
	goto m
P:
	bO = m.Env.PyObject_GetAttr(m, j, ar)
	a = m.M
	k = bO
	goto Q
R:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	bP = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[290])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aw == 0 {
		goto X
	}
	bR = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	f = bR
Y:
	if f != 0 {
		goto Z
	}
	H = 0
	I = k
	J = 641
aa:
	bo = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bo {
		c = H
		d = J
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bp
	if bp == 0 {
		ab = H
		ac = I
		ad = J
		goto n
	}
	c = H
	d = J
	goto a
X:
	bS = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	f = bS
	goto Y
Z:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	bT = m.G33
	if f == bT {
		goto r
	}
	bU = m.G34
	if f == bU {
		goto r
	}
	bV = m.G5
	if f != bV {
		goto ab
	}
r:
	bW = m.G33
	aB = base.B2i32(f == bW)
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aC {
		goto s
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if aB != 0 {
		goto ad
	}
	e = 0
ae:
	aP = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[287])))
	W = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[288])))
	b8 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, W, b8)
	a = m.M
	if z == 0 {
		goto af
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		l = z
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aQ + 1
	l = z
t:
	cc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[289])))
	cd = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aU == 0 {
		goto ag
	}
	ce = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, l, aT)
	a = m.M
	i = ce
ah:
	aV = 646
	if i != 0 {
		goto ai
	}
	t = e
	u = l
	v = aV
	goto e
ab:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aB = aA
		goto ac
	}
	t = az
	u = f
	v = 641
	goto e
u:
	H = g
	I = g
	J = 645
	goto aa
ad:
	T = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[291])))
	g = Fn11632(m, bY, T, T)
	a = m.M
	if g == 0 {
		c = T
		d = 642
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
aj:
	aF = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[287])))
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[292])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, U, b0)
	a = m.M
	if y == 0 {
		goto ak
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		r = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	r = y
v:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = r
	V = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[295])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	F = m.Env.PyObject_VectorcallMethod(m, b6, b+32, int32(-2147483644), int32(0))
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if F != 0 {
		goto al
	}
	c = g
	d = 643
	goto a
ak:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto am
	}
	b1 = m.G8
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aH, b2)
	a = m.M
	if b3 == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aI = Fn11659(m, U)
	a = m.M
	if aI == 0 {
		goto u
	}
	r = aI
	goto v
al:
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
y:
	e = g
	goto ae
af:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto z
	}
	b9 = m.G8
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aR, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	c = e
	d = 646
	goto a
z:
	aS = Fn11659(m, W)
	a = m.M
	if aS != 0 {
		l = aS
		goto t
	}
	c = e
	d = 646
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ag:
	cf = m.Env.PyObject_GetAttr(m, l, aT)
	a = m.M
	i = cf
	goto ah
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	cg = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[296])))
	ch = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aZ == 0 {
		goto ao
	}
	ci = m.T0[aZ].(func(*base.Module, int32, int32) int32)(m, i, aY)
	a = m.M
	h = ci
ap:
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if h == 0 {
		goto aq
	}
	if 1073741823 < G {
		goto B
	}
	a0 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	ck = m.G33
	if h == ck {
		goto C
	}
	cl = m.G34
	if h == cl {
		goto C
	}
	cm = m.G5
	if h != cm {
		goto ar
	}
C:
	cn = m.G33
	a4 = base.B2i32(h == cn)
as:
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	if a4 == 0 {
		goto at
	}
	co = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[297])))
	a7 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a7 {
		o = e
		p = X
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a7 + 1
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[297])))
	o = e
	p = cq
	goto f
ao:
	cj = m.Env.PyObject_GetAttr(m, i, aY)
	a = m.M
	h = cj
	goto ap
aq:
	if G <= 1073741823 {
		goto au
	}
	c = e
	d = 646
	goto a
ar:
	a1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= a1 {
		a4 = a1
		goto as
	}
	t = e
	u = h
	v = aV
	goto e
au:
	a2 = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	a3 = 646
	if a2 != 0 {
		c = e
		d = a3
		goto a
	}
	ab = e
	ac = i
	ad = a3
	goto n
at:
	a8 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[287])))
	Y = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[298])))
	cs = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cr, Y, cs)
	a = m.M
	if A == 0 {
		goto av
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		n = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a9 + 1
	n = A
E:
	cw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cx = m.G32
	if cw == cx {
		goto aw
	}
	bg = b + 36
	B = n
	s = 0
	bh = -2147483648
ax:
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	bj = Fn11643(m, B, bg, bh)
	a = m.M
	if s == bi {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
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
	if bj != 0 {
		o = e
		p = bj
		goto f
	}
	c = e
	d = 648
	goto a
av:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto G
	}
	ct = m.G8
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, ba, cu)
	a = m.M
	if cv != 0 {
		goto ay
	}
	c = e
	d = 648
	goto a
G:
	bb = Fn11659(m, Y)
	a = m.M
	if bb != 0 {
		n = bb
		goto E
	}
	c = e
	d = 648
	goto a
ay:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
aw:
	Z = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bc {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bc + 1
az:
	bd = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bd {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = bd + 1
aA:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bg = b + 32
	B = Z
	s = aa
	bh = 1
	goto ax
}
