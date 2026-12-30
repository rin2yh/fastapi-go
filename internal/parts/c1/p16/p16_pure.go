//go:build !arm64 && !amd64

package p16

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p15"
	"unsafe"
)

func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, bF, b, ag, P, Q, ah, R, ai, S, aj, bG, bH, ak, bI, al int32
	var bJ, am, T, an, bK, ao, bL, ap, U, bM, z, bN, bO, bP, A, aq int32
	var ar, B, as, at, C, au, V, W, X, av, bQ, aw, bR, ax, Y, bS int32
	var ay, bT, az, n, o, aA, aB, bU, Z, bV, p, aC, k, bW, aD, aE int32
	var aF, bX, bY, bZ, D, aG, aH, E, aI, aJ, aK, aL, b0, b1, b2, aM int32
	var h, b3, b4, b5, b6, aN, b7, b8, aO, aP, c, aQ, aR, b9, aS, ca int32
	var cb, q, r, aT, aU, aa, ab, aV, aW, i, f, F, G, aX, j, aY int32
	var aZ, a0, a1, ac, H, I, a2, a3, cc, ad, cd, s, a4, a5, ce, cf int32
	var cg, a6, a7, a8, d, ch, a9, ci, ba, cj, ck, e, cl, bb, bc, cm int32
	var cn, ae, af, bd, be, bf, bg, l, bh, t, bi, bj, bk, bl, bm, bn int32
	var bo, co, J, bp, u, bq, K, br, bs, bt, bu, bv, bw, v, w, bx int32
	var by, g, L, bz, bA, N, bB, bC, O, bD, bE, x int32
	var cp, cq int64
	_, _, _ = bP, bW, bZ
	y = 0
	bF = m.G0
	b = bF - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ag = m.G1
	cp = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cq
	if l3 == y {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 51079
	bW = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	aD = k + 7248
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 1 {
		goto M
	}
	aE = 3
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	if l2 < 1 {
		goto O
	}
	aF = k + 24961
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aF
	bX = m.G10
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, k+94797, b)
	a = m.M
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aK = m.G1
	Fn969(m, aK+51060, 43, aK+4316)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
a:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		goto j
	}
	bB = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bB {
		goto j
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bC
	if bC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		x = g
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bD {
		x = g
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bE
	if bE != 0 {
		x = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	x = g
	goto c
k:
	bx = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bx {
		g = w
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = by
	if by != 0 {
		g = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	g = w
	goto a
v:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto w
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
w:
	bv = m.G1
	Fn969(m, bv+51060, bs, bv+4316)
	a = m.M
	bw = 0
	if br != 0 {
		g = bw
		goto a
	}
	v = bq
	w = bw
	goto k
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	b9 = m.G5
	if c == b9 {
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aS + 1
R:
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G21
	if ca == cb {
		goto S
	}
	i = c
	f = 0
	F = b + 80 | 4
	G = -2147483645
l:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aX = 0
	j = Fn965(m, i, F, G, aX)
	a = m.M
	if f == aX {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if j != 0 {
		goto T
	}
	J = 51
n:
	bp = m.G1
	Fn969(m, bp+51060, J, bp+4316)
	a = m.M
	u = 0
d:
	v = c
	w = u
	goto k
A:
	aP = m.G1
	Fn969(m, aP+51060, 49, aP+4316)
	a = m.M
	g = 0
	goto a
o:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[4])))
	b5 = m.Env.PyObject_GetOptionalAttr(m, h, b4, b+80)
	a = m.M
	if b5 != 0 {
		goto U
	}
	b6 = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aN {
		goto V
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aN + 1
V:
	b8 = m.G5
	c = b8
	goto x
W:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto X
	}
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aL, b1)
	a = m.M
	if b2 == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aM = Fn972(m, Z)
	a = m.M
	if aM == 0 {
		goto A
	}
	h = aM
	goto o
e:
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	Z = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Z, bV)
	a = m.M
	if p == 0 {
		goto W
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		h = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aC + 1
	h = p
	goto o
r:
	switch l2 + -1 {
	case 0:
		V = y
		W = 0
		goto B
	case 1:
		at = y
		goto C
	case 2:
		goto Y
	default:
		goto J
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aq {
		goto b
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ar
	if ar != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
s:
	bG = m.G1
	bH = Fn1066(m, l3, l1+l2<<2, b+80, b+64, l2, P, bG+51079)
	a = m.M
	if bH < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ak != 0 {
		T = ak
		goto Z
	}
	bI = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < al {
		goto aa
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = al + 1
aa:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	T = am
Z:
	an = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if an != 0 {
		U = an
		goto ab
	}
	bK = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ao {
		goto ac
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ao + 1
ac:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	U = ap
ab:
	if l2 != 0 {
		n = U
		o = T
		goto e
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bM != 0 {
		n = U
		o = T
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 51079
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 95378
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+94797, b+32)
	a = m.M
	goto f
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto s
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto t
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	goto u
B:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = X
	if W != 0 {
		Y = W
		goto ah
	}
	bQ = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < aw {
		goto ai
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = aw + 1
ai:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ax
	Y = ax
ah:
	if V != 0 {
		n = V
		o = Y
		goto e
	}
	bS = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ay {
		goto aj
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ay + 1
aj:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	n = az
	o = Y
	goto e
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < au {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = au + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	V = at
	W = C
	goto B
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	as = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < as {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = as + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	at = B
	goto C
K:
	aD = k + 7675
	goto L
M:
	aE = 1
	goto N
O:
	aF = k + 95378
	goto P
U:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if aO != 0 {
		c = aO
		goto x
	}
	bq = 0
	K = h
	br = 1
	bs = 49
	goto v
p:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[5])))
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if ba == 0 {
		goto am
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, d, a9)
	a = m.M
	e = cj
an:
	cl = m.G5
	if e != 0 {
		goto ao
	}
	bq = cl
	K = d
	br = 0
	bs = 52
	goto v
ap:
	if 1073741823 < I {
		goto D
	}
	a7 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a8 = m.G1
	Fn969(m, a8+51060, 51, a8+4316)
	a = m.M
	u = 0
	goto d
Q:
	a3 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[2])))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[3])))
	cd = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, cc, ad, cd)
	a = m.M
	if s == 0 {
		goto aq
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a4 {
		d = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = a4 + 1
	d = s
	goto p
S:
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aU {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aU + 1
as:
	aa = 4
	ab = b + 80
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		i = q
		f = r
		F = ab
		G = aa
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = q
	f = r
	F = ab
	G = aa
	goto l
T:
	ac = 0
	H = Fn1067(m, j, ac, ac)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if H == ac {
		goto ap
	}
	if 1073741823 < I {
		u = H
		goto d
	}
	a2 = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		u = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	u = H
	goto d
aq:
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto E
	}
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, a5, cf)
	a = m.M
	if cg != 0 {
		goto at
	}
	J = 52
	goto n
E:
	a6 = Fn972(m, ad)
	a = m.M
	if a6 != 0 {
		d = a6
		goto p
	}
	J = 52
	goto n
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
am:
	ck = m.Env.PyObject_GetAttr(m, d, a9)
	a = m.M
	e = ck
	goto an
ao:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto F
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = m.G21
	if cm == cn {
		goto au
	}
	l = 0
	bh = b + 80 | 4
	t = e
	bi = -2147483645
av:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	bj = 0
	bk = Fn965(m, t, bh, bi, bj)
	a = m.M
	if l == bj {
		goto q
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto q
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bn = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bn {
		goto G
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bo
	if bo != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	co = m.G5
	if bk != 0 {
		v = co
		w = bk
		goto k
	}
	J = 52
	goto n
au:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+8))
	af = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
aw:
	be = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < be {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = be + 1
ax:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto H
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	l = af
	bh = b + 80
	t = ae
	bi = 4
	goto av
}
func Fn1764(m *base.Module, l0 int32) int32 {
	a := m.M
	var v8, b, v9, iE, wa, wb, wc, iF, iG, fQ, gW, iH, iI, iJ, iK, iL int32
	var iM, gX, wd, we, wf, wg, gY, iN, gZ, iO, wh, iP, g0, wi, iQ, wj int32
	var iR, iS, iT, iU, iV, iW, iX, g1, aa, dA, iY, iZ, g2, wk, wl, cA int32
	var fR, ce, wm, wn, i0, i1, wo, i2, i3, g3, dB, wp, wq, g4, fS, g5 int32
	var g6, fT, fU, g7, g8, fV, g9, wr, i4, i5, fW, ws, fX, i6, i7, wt int32
	var i8, i9, ha, fY, ja, wu, jb, jc, hb, hc, jd, je, jf, jg, jh, hd int32
	var ji, wv, ww, wx, jj, cf, wy, jk, dC, wz, jl, wA, jm, wB, jn, wC int32
	var jo, jp, wD, dD, dE, jq, jr, js, jt, ju, wE, jv, wF, wG, wH, wI int32
	var jw, dF, jx, jy, jz, jA, wJ, wK, jB, wL, wM, he, wN, jC, jD, jE int32
	var jF, jG, wO, wP, hf, wQ, jH, wR, hg, wS, jI, jJ, jK, hh, jL, jM int32
	var hi, jN, jO, jP, jQ, wT, wU, wV, hj, wW, wX, wY, wZ, hk, w0, w1 int32
	var jR, w2, w3, w4, w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg int32
	var xh, xi, xj, xk, xl, xm, xn, xo, xp, xq, xr, xs, xt, xu, xv, xw int32
	var xx, xy, xz, fZ, xA, xB, cB, jS, xC, xD, xE, jT, jU, dG, hl, xF int32
	var xG, cC, jV, xH, xI, xJ, jW, jX, hm, xK, xL, cD, jY, xM, xN, xO int32
	var jZ, j0, bj, xP, xQ, xR, xS, xT, xU, cE, cg, xV, xW, xX, xY, xZ int32
	var hn, j1, cF, x0, x1, x2, j2, j3, j4, j5, j6, f0, x3, x4, x5, L int32
	var f1, j7, j8, j9, bk, ka, cG, kb, x6, x7, x8, kc, kd, cH, ke, x9 int32
	var ya, yb, kf, kg, cI, kh, yc, yd, ye, ki, kj, cJ, kk, yf, yg, yh int32
	var kl, km, kn, ko, kp, kq, yi, aX, kr, ks, f2, kt, cK, ku, yj, yk int32
	var yl, kv, kw, cL, kx, ym, yn, yo, ky, kz, kA, kB, kC, yp, kD, yq int32
	var ch, kE, yr, kF, cM, kG, ys, yt, yu, kH, kI, kJ, kK, kL, yv, ho int32
	var yw, ci, kM, yx, kN, cN, kO, yy, yz, yA, kP, kQ, kR, kS, bl, yB int32
	var yC, yD, yE, yF, yG, yH, cO, cj, yI, yJ, yK, yL, yM, yN, hp, kT int32
	var cP, yO, yP, yQ, kU, kV, kW, kX, kY, kZ, yR, k0, yS, ck, k1, yT int32
	var k2, cQ, k3, yU, yV, yW, k4, k5, k6, k7, k8, yX, k9, yY, cl, la int32
	var yZ, lb, cR, lc, y0, y1, y2, ld, le, lf, lg, lh, y3, hq, y4, cm int32
	var li, y5, lj, cS, lk, y6, y7, y8, ll, lm, ln, lo, D, y9, za, zb int32
	var zc, zd, ze, zf, zg, zh, zi, zj, zk, zl, zm, zn, cT, E, zo, zp int32
	var zq, zr, zs, zt, zu, zv, zw, zx, zy, zz, zA, zB, hr, lp, cU, zC int32
	var zD, zE, lq, lr, ls, lt, lu, lv, zF, f3, zG, cn, lw, zH, lx, cV int32
	var ly, zI, zJ, zK, lz, lA, lB, lC, cW, zL, zM, zN, zO, zP, zQ, B int32
	var dH, lD, lE, lF, lG, aY, lH, cX, lI, zR, zS, zT, lJ, lK, cY, lL int32
	var zU, zV, zW, lM, lN, cZ, lO, zX, zY, zZ, lP, lQ, c0, lR, z0, z1 int32
	var z2, lS, lT, c1, lU, z3, z4, z5, lV, lW, lX, lY, bm, z6, z7, z8 int32
	var z9, Aa, Ab, Ac, c2, co, Ad, Ae, Af, Ag, Ah, Ai, hs, lZ, c3, Aj int32
	var Ak, Al, l1, l2, l3, l4, l5, l6, Am, l7, An, cp, l8, Ao, l9, c4 int32
	var ma, Ap, Aq, Ar, mb, mc, md, me, mf, As, mg, At, cq, mh, Au, mi int32
	var c5, mj, Av, Aw, Ax, mk, ml, mm, mn, mo, Ay, dI, Az, cr, mp, AA int32
	var mq, c6, mr, AB, AC, AD, ms, mt, mu, mv, ht, AE, AF, AG, aZ, mw int32
	var mx, f4, my, c7, mz, AH, AI, AJ, mA, mB, c8, mC, AK, AL, AM, mD int32
	var mE, mF, mG, hu, AN, AO, AP, a0, mH, mI, f5, mJ, c9, mK, AQ, AR int32
	var AS, mL, mM, da, mN, AT, AU, AV, mO, mP, mQ, mR, cs, AW, AX, AY int32
	var AZ, db, dc, A0, A1, A2, hv, mS, dd, A3, A4, A5, mT, mU, mV, mW int32
	var mX, mY, A6, mZ, A7, ct, m0, A8, m1, de, m2, A9, Ba, Bb, m3, m4 int32
	var m5, m6, m7, Bc, m8, Bd, cu, m9, Be, na, df, nb, Bf, Bg, Bh, nc int32
	var nd, ne, nf, ng, Bi, nh, Bj, cv, ni, Bk, Bl, dg, nj, nk, Bm, Bn int32
	var Bo, nl, nm, nn, no, np, Bp, f6, Bq, cw, nq, Br, nr, dh, ns, Bs int32
	var Bt, Bu, nt, nu, nv, nw, dJ, Bv, Bw, Bx, By, C, dK, nx, ny, nz int32
	var nA, a1, nB, di, nC, Bz, BA, BB, nD, nE, dj, nF, BC, BD, BE, nG int32
	var nH, dk, nI, BF, BG, BH, nJ, nK, dl, nL, BI, BJ, BK, nM, nN, dm int32
	var nO, BL, BM, BN, nP, nQ, nR, nS, hw, BO, BP, BQ, a2, nT, nU, f7 int32
	var nV, dn, nW, BR, BS, BT, nX, nY, do, nZ, BU, BV, BW, n0, n1, n2 int32
	var n3, n4, BX, n5, BY, cx, n6, BZ, n7, dp, n8, B0, B1, B2, n9, oa int32
	var ob, oc, od, B3, oe, B4, cy, of, B5, og, dq, oh, B6, B7, B8, oi int32
	var oj, ok, ol, om, B9, k, Ca, cz, on, Cb, oo, dr, op, Cc, Cd, Ce int32
	var oq, or, os, ot, hx, Cf, Cg, Ch, Ci, hy, Cj, Ck, Cl, Cm, hz, Cn int32
	var Co, Cp, Cq, hA, Cr, Cs, Ct, Cu, a4, ou, ov, ow, Cv, Cw, Cx, f8 int32
	var dL, Cy, Cz, CA, CB, bn, CC, dM, ox, oy, CD, CE, CF, oz, oA, au int32
	var oB, hB, oC, CG, CH, CI, oD, oE, CJ, CK, CL, f9, dN, CM, CN, CO int32
	var CP, bo, CQ, dO, oF, oG, CR, CS, CT, oH, oI, ab, oJ, ga, oK, CU int32
	var CV, CW, oL, oM, CX, CY, CZ, oN, oO, C0, C1, C2, gb, dP, C3, C4 int32
	var C5, C6, bp, C7, dQ, oP, oQ, C8, C9, Da, oR, oS, ac, oT, gc, oU int32
	var Db, Dc, Dd, oV, oW, De, Df, Dg, oX, oY, Dh, Di, Dj, gd, dR, Dk int32
	var Dl, Dm, Dn, bq, Do, dS, oZ, o0, Dp, Dq, Dr, o1, o2, av, o3, hC int32
	var o4, Ds, Dt, Du, o5, o6, Dv, Dw, Dx, ge, dT, Dy, Dz, DA, DB, br int32
	var DC, dU, o7, o8, DD, DE, DF, o9, pa, aw, pb, hD, pc, DG, DH, DI int32
	var pd, pe, DJ, DK, DL, gf, dV, DM, DN, DO, DP, bs, DQ, dW, pf, pg int32
	var DR, DS, DT, ph, pi, ax, pj, hE, pk, DU, DV, DW, pl, pm, DX, DY int32
	var DZ, gg, dX, D0, D1, D2, D3, bt, D4, dY, pn, po, D5, D6, D7, pp int32
	var pq, ay, pr, hF, ps, D8, D9, Ea, pt, pu, Eb, Ec, Ed, gh, dZ, Ee int32
	var Ef, Eg, Eh, bu, Ei, d0, pv, pw, Ej, Ek, El, px, py, az, pz, hG int32
	var pA, Em, En, Eo, pB, pC, Ep, Eq, Er, gi, d1, Es, Et, Eu, Ev, bv int32
	var Ew, d2, pD, pE, Ex, Ey, Ez, pF, pG, aA, pH, hH, pI, EA, EB, EC int32
	var pJ, pK, ED, EE, EF, gj, d3, EG, EH, EI, EJ, bw, EK, d4, pL, pM int32
	var EL, EM, EN, pN, pO, aB, pP, hI, pQ, EO, EP, EQ, pR, pS, ER, ES int32
	var ET, gk, d5, EU, EV, EW, EX, bx, EY, d6, pT, pU, EZ, E0, E1, pV int32
	var pW, ad, pX, gl, pY, E2, E3, E4, pZ, p0, E5, E6, E7, p1, p2, E8 int32
	var E9, Fa, hJ, d7, Fb, Fc, Fd, Fe, by, p3, Ff, d8, p4, p5, Fg, Fh int32
	var Fi, p6, p7, aC, p8, hK, p9, Fj, Fk, Fl, qa, qb, Fm, Fn, Fo, gm int32
	var d9, Fp, Fq, Fr, Fs, bz, Ft, ea, hL, qc, Fu, Fv, Fw, qd, qe, Fx int32
	var Fy, ao, Fz, FA, aD, gn, FB, FC, aE, FD, FE, aF, hM, FF, FG, aG int32
	var qf, FH, FI, aH, qg, F, FJ, qh, qi, qj, FK, qk, ql, FL, qm, qn int32
	var FM, qo, qp, FN, qq, qr, FO, qs, qt, qu, FP, FQ, FR, qv, qw, aI int32
	var hN, qx, FS, FT, FU, qy, FV, FW, FX, eb, hO, FY, FZ, F0, F1, bA int32
	var F2, ec, qz, F3, F4, F5, qA, qB, qC, F6, F7, ed, ds, qD, qE, qF int32
	var F8, F9, Ga, qG, qH, a5, qI, Gb, Gc, Gd, qJ, Ge, Gf, Gg, ee, hP int32
	var Gh, Gi, Gj, Gk, bB, Gl, ef, qK, qL, Gm, Gn, Go, qM, qN, N, eg int32
	var qO, Gp, Gq, Gr, qP, Gs, Gt, Gu, qQ, Gv, Gw, Gx, qR, Gy, Gz, GA int32
	var eh, hQ, GB, GC, GD, GE, bC, GF, ei, qS, GG, GH, GI, qT, qU, O int32
	var GJ, GK, GL, GM, GN, GO, GP, GQ, GR, GS, GT, GU, GV, GW, GX, GY int32
	var GZ, G4, Ha, Hb, Hc, Hd, He, Hf, G, qV, Hg, Hh, Hi, qW, Hj, Hk int32
	var Hl, qX, Hm, Hn, Ho, qY, Hp, Hq, Hr, qZ, Hs, Ht, Hu, q0, Hv, Hw int32
	var Hx, q1, Hy, Hz, HA, q2, HB, HC, HD, q3, HE, HF, HG, ej, hR, HH int32
	var HI, HJ, HK, a6, HL, q4, q5, q6, q7, q8, q9, ra, HM, HN, HO, rb int32
	var rc, P, ek, rd, HP, HQ, HR, re, HS, HT, HU, rf, HV, HW, HX, rg int32
	var HY, HZ, H0, el, hS, H1, H2, H3, H4, bD, H5, em, hT, rh, H6, H7 int32
	var H8, ri, rj, rk, H9, Ia, ae, gp, a3, rl, Ib, Ic, Id, rm, Ie, If int32
	var Ig, rn, Ih, Ii, Ij, Ik, Il, Im, ro, In, Io, rp, rq, rr, rs, Ip int32
	var Iq, bE, Ir, Is, It, en, rt, dt, ru, rv, rw, Iu, Iv, Iw, rx, ry int32
	var rz, rA, rB, rC, H, du, rD, Ix, Iy, Iz, rE, IA, IB, IC, rF, ID int32
	var IE, IF, rG, IG, IH, II, rH, IJ, IK, IL, eo, hU, IM, IN, IO, IP int32
	var bF, IQ, ep, rI, IR, IS, IT, rJ, rK, af, gq, rL, IU, IV, IW, rM int32
	var IX, IY, IZ, rN, I0, I1, I2, eq, hV, I3, I4, I5, I6, bG, I7, er int32
	var rO, rP, I8, I9, Ja, rQ, rR, I, dv, rS, Jb, Jc, Jd, rT, Je, Jf int32
	var Jg, rU, Jh, Ji, Jj, rV, Jk, Jl, Jm, rW, Jn, Jo, Jp, es, Jq, rX int32
	var Jr, Js, Jt, bH, Ju, et, rY, Jv, Jw, Jx, rZ, r0, r1, Jy, Jz, ap int32
	var J, dw, r2, JA, JB, JC, r3, JD, JE, JF, r4, JG, JH, JI, r5, JJ int32
	var JK, JL, r6, JM, JN, JO, JP, JQ, JR, r7, JS, JT, r8, r9, sa, sb int32
	var JU, JV, a7, JW, sc, JX, JY, eu, sd, dx, se, sf, sg, JZ, J0, J1 int32
	var sh, si, sj, sk, sl, sm, o, aq, sn, J2, J3, J4, so, J5, J6, J7 int32
	var sp, J8, J9, Ka, sq, Kb, Kc, Kd, sr, Ke, Kf, Kg, ss, Kh, Ki, Kj int32
	var st, Kk, Kl, Km, su, Kn, Ko, Kp, sv, Kq, Kr, Ks, sw, Kt, Ku, Kv int32
	var sx, Kw, Kx, Ky, ev, Kz, sy, KA, KB, KC, ag, KD, hW, KE, KF, sz int32
	var sA, KG, KH, sB, KI, KJ, ew, sC, KK, KL, KM, sD, sE, K, dy, sF int32
	var KN, KO, KP, sG, KQ, KR, KS, sH, KT, KU, KV, sI, KW, KX, KY, sJ int32
	var KZ, K0, K1, ex, hX, K2, K3, K4, K5, bI, K6, ey, sK, K7, K8, K9 int32
	var sL, sM, aJ, hY, sN, La, Lb, Lc, sO, Ld, Le, Lf, ez, hZ, Lg, Lh int32
	var Li, Lj, bJ, Lk, eA, sP, sQ, Ll, Lm, Ln, sR, sS, aK, h0, sT, Lo int32
	var Lp, Lq, sU, Lr, Ls, Lt, eB, h1, Lu, Lv, Lw, Lx, bK, Ly, eC, sV int32
	var Lz, LA, LB, sW, sX, Q, eD, sY, LC, LD, LE, sZ, LF, LG, LH, s0 int32
	var LI, LJ, LK, s1, LL, LM, LN, eE, h2, LO, LP, LQ, LR, bL, LS, eF int32
	var s2, s3, LT, LU, LV, s4, s5, ah, gr, s6, LW, LX, LY, s7, LZ, L0 int32
	var L3, s8, L5, L7, Ma, eG, h3, Mb, Mc, Md, Me, bM, Mf, eH, s9, Mg int32
	var Mh, Mi, ta, tb, R, eI, tc, Mj, Mk, Ml, td, Mm, Mn, Mo, te, Mp int32
	var Mq, Mr, tf, Ms, Mt, Mu, eJ, h4, Mv, Mw, Mx, My, bN, Mz, eK, tg int32
	var th, MA, MB, MC, ti, tj, ai, gs, tk, MD, ME, MF, tl, MG, MH, MI int32
	var tm, MJ, MK, ML, eL, h5, MM, MN, MO, MP, bO, MQ, eM, tn, MR, MS int32
	var MT, to, tp, aL, h6, tq, MU, MV, MW, tr, MX, MY, MZ, eN, h7, M0 int32
	var M1, M2, M3, bP, M4, eO, ts, tt, M5, M6, M7, tu, tv, aM, h8, tw int32
	var M8, M9, Na, tx, Nb, Nc, Nd, eP, h9, Ne, Nf, Ng, Nh, bQ, Ni, eQ int32
	var ty, Nj, Nk, Nl, tz, tA, aj, gt, tB, Nm, Nn, No, tC, Np, Nq, Nr int32
	var tD, Ns, Nt, Nu, eR, ia, Nv, Nw, Nx, Ny, bR, Nz, eS, tE, tF, NA int32
	var NB, NC, tG, tH, aN, ib, tI, ND, NE, NF, tJ, NG, NH, NI, eT, ic int32
	var NJ, NK, NL, NM, bS, NN, eU, tK, NO, NP, NQ, tL, tM, aO, id, tN int32
	var NR, NS, NT, tO, NU, NV, NW, eV, ie, NX, NY, NZ, N0, bT, N1, eW int32
	var tP, tQ, N2, N3, N4, tR, tS, aP, ig, tT, N5, N6, N7, tU, N8, N9 int32
	var Oa, eX, ih, Ob, Oc, Od, Oe, bU, Of, eY, tV, Og, Oh, Oi, tW, tX int32
	var ak, gu, tY, Oj, Ok, Ol, tZ, Om, On, Oo, t0, Op, Oq, Or, eZ, ii int32
	var Os, Ot, Ou, Ov, bV, Ow, e0, t1, t2, Ox, Oy, Oz, t3, t4, aQ, ij int32
	var t5, OA, OB, OC, t6, OD, OE, OF, e1, OG, t7, OH, OI, OJ, bW, OK int32
	var e2, t8, OL, OM, ON, t9, ua, al, gv, ub, OO, OP, OQ, uc, OR, OS int32
	var OT, ud, OU, OV, OW, e3, OX, ue, OY, OZ, O0, bX, O1, e4, uf, ug int32
	var O2, O3, O4, uh, ui, am, gw, uj, O5, O6, O7, uk, O8, O9, Pa, ul int32
	var Pb, Pc, Pd, e5, ik, Pe, Pf, Pg, Ph, bY, Pi, e6, um, Pj, Pk, Pl int32
	var un, uo, S, e7, up, Pm, Pn, Po, uq, Pp, Pq, Pr, ur, Ps, Pt, Pu int32
	var us, Pv, Pw, Px, e8, Py, ut, Pz, PA, PB, bZ, PC, e9, uu, uv, PD int32
	var PE, PF, uw, ux, T, fa, uy, PG, PH, PI, uz, PJ, PK, PL, uA, PM int32
	var PN, PO, uB, PP, PQ, PR, fb, PS, uC, PT, PU, PV, b0, PW, fc, uD int32
	var PX, PY, PZ, uE, uF, U, fd, uG, P0, P1, P2, uH, P3, P4, P5, uI int32
	var P6, P7, P8, uJ, P9, Qa, Qb, fe, il, Qc, Qd, Qe, Qf, b1, Qg, ff int32
	var uK, uL, Qh, Qi, Qj, uM, uN, an, gx, uO, Qk, Ql, Qm, uP, Qn, Qo int32
	var Qp, uQ, Qq, Qr, Qs, fg, im, Qt, Qu, Qv, Qw, b2, Qx, fh, uR, Qy int32
	var Qz, QA, uS, uT, V, fi, uU, QB, QC, QD, uV, QE, QF, QG, uW, QH int32
	var QI, QJ, uX, QK, QL, QM, fj, in, QN, QO, QP, QQ, b3, QR, fk, uY int32
	var uZ, QS, QT, QU, u0, u1, a8, u2, QV, QW, QX, u3, QY, QZ, Q0, fl int32
	var io, Q1, Q2, Q3, Q4, b4, Q5, fm, u4, Q6, Q7, Q8, u5, u6, aR, u7 int32
	var Q9, Ra, Rb, Rc, aS, u8, Rd, Re, Rf, u9, Rg, Rh, Ri, va, Rj, Rk int32
	var Rl, fn, ip, Rm, Rn, Ro, Rp, a9, Rq, vb, vc, vd, ve, vf, vg, vh int32
	var Rr, Rs, Rt, vi, vj, dz, vk, Ru, Rv, Rw, vl, vm, vn, b5, b6, i int32
	var j, vo, vp, ba, bb, bc, vq, u, v, w, vr, vs, vt, vu, vv, vw int32
	var vx, ar, as, at, iq, ir, vy, x, y, z, A, vz, W, X, Y, Z int32
	var l, n, fo, fp, fq, fr, is, it, iu, iv, iw, vA, vB, vC, vD, vE int32
	var vF, vG, gy, gz, gA, bd, be, bf, bg, vH, vI, vJ, vK, vL, ix, b7 int32
	var b8, b9, bh, ca, cb, cc, cd, vM, vN, gB, gC, gD, gE, gF, gG, gH int32
	var vO, vP, fs, ft, fu, fv, fw, fx, gI, gJ, gK, gL, gM, gN, gO, vQ int32
	var vR, fy, fz, fA, fB, fC, fD, gP, gQ, gR, gS, gT, gU, vS, vT, fE int32
	var fF, fG, fH, fI, p, q, r, s, t, vU, vV, fJ, fK, fL, fM, aT int32
	var aU, aV, aW, vW, vX, fN, fO, fP, f, g, h, iy, vY, vZ, v0, Rx int32
	var Ry, Rz, iz, iA, v1, v2, d, c, e, RA, v3, RB, RC, iB, v4, gV int32
	var RD, v5, v6, RE, RF, RG, RH, bi, RI, RJ, v7, iC, iD int32
	var RK, RL, RM, RN, RO, RP, RQ, RR, RS, RT, RU, RV, RW, RX, RY, RZ int64
	var R0, R1, R2, R3, R4, R5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wh, CC, CQ, C7, Do, DC, DQ, D4, Ei, Ew, EK, EY, Ff, Ft, F2, Gl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = GF, HL, H5, Ir, IQ, I7, Ju, JW, KD, K6, Lk, Ly, LS, Mf, Mz, MQ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = M4, Ni, Nz, NN, N1, Of, Ow, OK, O1, Pi, PC, PW, Qg, Qx, QR, Q5
	_ = Rq
	v8 = m.G0
	b = v8 - 256
	m.G0 = b
	v9 = m.G1
	iE = *(*int32)(unsafe.Add(a, uint32(v9)+uint32(_consts[6])))
	if iE == 0 {
		goto da
	}
	if iE != l0 {
		goto db
	}
	iC = 0
	iD = b
az:
	m.G0 = iD + 256
	return iC
da:
	iF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iF {
		goto dc
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iF + 1
dc:
	iG = m.G1
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[6]))) = l0
	fQ = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iG)+uint32(_consts[7]))) = fQ
	gW = 0
	if fQ != 0 {
		goto dd
	}
	d = gW
	c = b
	e = 1
a:
	RA = m.G1
	v3 = *(*int32)(unsafe.Add(a, uint32(RA)+uint32(_consts[6])))
	if v3 == 0 {
		goto de
	}
	RB = m.G1
	RC = *(*int32)(unsafe.Add(a, uint32(RB)+uint32(_consts[7])))
	if d^1|base.B2i32(RC == 0) != 0 {
		gV = v3
		goto df
	}
	iB = m.G1
	Fn1806(m, iB+18912, e, iB+2056)
	a = m.M
	v4 = *(*int32)(unsafe.Add(a, uint32(iB)+uint32(_consts[6])))
	if v4 == 0 {
		bi = c
		goto m
	}
	gV = v4
df:
	RD = m.G1
	*(*int32)(unsafe.Add(a, uint32(RD)+uint32(_consts[6]))) = 0
	v5 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if 1073741823 < v5 {
		bi = c
		goto m
	}
	v6 = v5 + -1
	*(*int32)(unsafe.Add(a, uint32(gV))) = v6
	if v6 != 0 {
		bi = c
		goto m
	}
	m.Env.X_Py_Dealloc(m, gV)
	a = m.M
	bi = c
m:
	RI = m.G1
	RJ = *(*int32)(unsafe.Add(a, uint32(RI)+uint32(_consts[6])))
	if RJ != 0 {
		goto dg
	}
	v7 = -1
dh:
	iC = v7
	iD = bi
	goto az
db:
	wa = m.G1
	wb = m.G6
	wc = *(*int32)(unsafe.Add(a, uint32(wb)))
	m.Env.PyErr_SetString(m, wc, wa+89904)
	a = m.M
	iC = -1
	iD = b
	goto az
dd:
	iH = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if 1073741823 < iH {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(fQ))) = iH + 1
di:
	iI = m.G1
	iJ = m.Env.PyImport_AddModuleRef(m, iI+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iI)+uint32(_consts[8]))) = iJ
	if iJ == 0 {
		d = gW
		c = b
		e = 1
		goto a
	}
	iK = m.G1
	iL = m.Env.PyImport_AddModuleRef(m, iK+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iK)+uint32(_consts[9]))) = iL
	if iL == 0 {
		d = gW
		c = b
		e = 1
		goto a
	}
	iM = 0
	gX = m.G1
	wd = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[6])))
	we = *(*int32)(unsafe.Add(a, uint32(gX)+uint32(_consts[8])))
	wf = m.Env.PyObject_SetAttrString(m, wd, gX+76223, we)
	a = m.M
	if !(iM <= wf) {
		d = iM
		c = b
		e = 1
		goto a
	}
	wg = m.G7
	gY = *(*int32)(unsafe.Add(a, uint32(wg)))
	if gY&-65536 == 51314688 {
		goto dj
	}
	iN = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(gY) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(gY)>>(uint(iN)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	gZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = gZ + 18917
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = gZ + 49329
	iO = b + 48
	wh = m.Env.PyOS_snprintf(m, iO, int32(200), gZ+66380, b+iN)
	a = m.M
	iP = 1
	g0 = 0
	wi = m.Env.PyErr_WarnEx(m, g0, iO, iP)
	a = m.M
	if wi < g0 {
		d = g0
		c = b
		e = iP
		goto a
	}
dj:
	iQ = 0
	wj = m.G1
	iR = m.Env.PyTuple_New(m, iQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wj)+uint32(_consts[10]))) = iR
	if iR == 0 {
		d = iQ
		c = b
		e = 1
		goto a
	}
	iS = 0
	iT = m.G1
	iU = m.Env.PyBytes_FromStringAndSize(m, iT+95378, iS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[11]))) = iU
	if iU == 0 {
		d = iS
		c = b
		e = 1
		goto a
	}
	iV = 0
	iW = m.G1
	iX = m.Env.PyUnicode_FromStringAndSize(m, iW+95378, iV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iW)+uint32(_consts[12]))) = iX
	if iX == 0 {
		d = iV
		c = b
		e = 1
		goto a
	}
	g1 = 0
	aa = m.Env.PyBytes_FromStringAndSize(m, g1, int32(16845))
	a = m.M
	if aa == g1 {
		d = g1
		c = b
		e = 1
		goto a
	}
	dA = aa + 16
	iY = 0
	iZ = iY
	g2 = iY
dk:
	wk = m.G1
	wl = int32(*(*uint8)(unsafe.Add(a, uint32(wk+138960+g2))))
	cA = iZ
	fR = wl | 65280
	ce = g2 + 1
dl:
	if fR&1 == 0 {
		goto dm
	}
	wm = m.G1
	wn = int32(*(*uint8)(unsafe.Add(a, uint32(wm+138960+ce))))
	*(*uint8)(unsafe.Add(a, uint32(dA+cA))) = uint8(wn)
	i0 = 1
	fT = cA + i0
	fU = ce + i0
dn:
	if 16845 <= uint32(fT) {
		goto do
	}
	if fR&512 == 0 {
		iZ = fT
		g2 = fU
		goto dk
	}
	cA = fT
	fR = int32(uint32(fR) >> 1)
	ce = fU
	goto dl
do:
	if fU != 10947 {
		goto dp
	}
	g7 = 0
	g8 = g7
	fV = g7
	g9 = g7
dq:
	wr = m.G1
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(wr+136320+fV))))
	i5 = 0
	fW = m.Env.PyUnicode_DecodeUTF8(m, dA+g8, i4, i5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = fW
	if fW == i5 {
		fX = fW
		goto aA
	}
	if uint32(g9) < 81 {
		fX = fW
		goto aA
	}
	m.Env.PyUnicode_InternInPlace(m, b+48)
	a = m.M
	ws = *(*int32)(unsafe.Add(a, uint32(b)+48))
	fX = ws
aA:
	if fX != 0 {
		goto dr
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < i6 {
		goto aB
	}
	i7 = i6 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = i7
	if i7 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aB:
	d = 0
	c = b
	e = 1
	goto a
dm:
	i1 = ce + 2
	wo = m.G1
	i2 = wo + 138960 + ce
	i3 = int32(*(*int8)(unsafe.Add(a, uint32(i2))))
	g3 = i3 & 255
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(i2+1))))
	if i3 <= -1 {
		goto ds
	}
	g4 = i1
	fS = dB
	g5 = g3
aC:
	g6 = fS + 3
	if g6 == 0 {
		goto dt
	}
	base.MemoryCopy(m, dA+cA, dA+(cA-(g5+fS))+-3, g6)
dt:
	fT = g6 + cA
	fU = g4
	goto dn
ds:
	if !(base.I32_extend8_s(dB) < 0) {
		g4 = i1
		fS = dB & 31
		g5 = dB<<2&384 + g3
		goto aC
	}
	wp = m.G1
	wq = int32(*(*uint8)(unsafe.Add(a, uint32(wp+138960+ce+2))))
	g4 = ce + 3
	fS = wq
	g5 = dB<<7&16256 + g3
	goto aC
dp:
	Rx = m.G1
	Ry = m.G6
	Rz = *(*int32)(unsafe.Add(a, uint32(Ry)))
	m.Env.PyErr_SetString(m, Rz, Rx+64509)
	a = m.M
	iz = 1
	iA = 0
	v1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < v1 {
		d = iA
		c = b
		e = iz
		goto a
	}
	v2 = v1 + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = v2
	if v2 != 0 {
		d = iA
		c = b
		e = iz
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = iA
	c = b
	e = iz
	goto a
du:
	ha = i8
	fY = -252
dv:
	ja = m.G1
	wu = int32(*(*uint16)(unsafe.Add(a, uint32(ja+138704+fY+252))))
	jb = wu & 1023
	jc = m.Env.PyBytes_FromStringAndSize(m, dA+ha, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ja+826084+fY+3500))) = jc
	if jc != 0 {
		goto dw
	}
	hb = 1
	hc = 0
	jd = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jd {
		d = hc
		c = b
		e = hb
		goto a
	}
	je = jd + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = je
	if je != 0 {
		d = hc
		c = b
		e = hb
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = hc
	c = b
	e = hb
	goto a
dr:
	wt = m.G1
	*(*int32)(unsafe.Add(a, uint32(wt+826084+fV+864))) = fX
	i8 = g8 + i4
	i9 = g9 + 1
	if i9 != 596 {
		g8 = i8
		fV = fV + 4
		g9 = i9
		goto dq
	}
	goto du
dx:
	jg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < jg {
		goto aD
	}
	jh = jg + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = jh
	if jh != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
aD:
	hd = 864
dy:
	ji = 1
	wv = m.G1
	ww = *(*int32)(unsafe.Add(a, uint32(wv+826084+hd)))
	wx = m.Env.PyObject_Hash(m, ww)
	a = m.M
	if wx == -1 {
		goto dz
	}
	jj = hd + 4
	if jj != 3500 {
		hd = jj
		goto dy
	}
	cf = 0
	wy = m.G1
	jk = m.Env.PyLong_FromLong(m, cf)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wy)+uint32(_consts[13]))) = jk
	if jk == cf {
		d = cf
		c = b
		e = ji
		goto a
	}
	dC = 1
	wz = m.G1
	jl = m.Env.PyLong_FromLong(m, dC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wz)+uint32(_consts[14]))) = jl
	if jl == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	wA = m.G1
	jm = m.Env.PyLong_FromLong(m, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wA)+uint32(_consts[15]))) = jm
	if jm == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	wB = m.G1
	jn = m.Env.PyLong_FromLong(m, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wB)+uint32(_consts[16]))) = jn
	if jn == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	wC = m.G1
	jo = m.Env.PyLong_FromLong(m, int32(14))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wC)+uint32(_consts[17]))) = jo
	if jo == 0 {
		d = cf
		c = b
		e = dC
		goto a
	}
	jp = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	if jp == 0 {
		goto t
	}
	wD = m.G1
	dD = m.Env.PyUnicode_FromStringAndSize(m, wD+82819, int32(9))
	a = m.M
	if dD == 0 {
		goto t
	}
	dE = m.Env.PyObject_GetItem(m, jp, dD)
	a = m.M
	jq = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < jq {
		goto aE
	}
	jr = jq + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = jr
	if jr != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
aE:
	if dE == 0 {
		goto t
	}
	js = m.Env.PyObject_IsTrue(m, dE)
	a = m.M
	jt = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < jt {
		goto aF
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = ju
	if ju != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
aF:
	if js == -1 {
		goto t
	}
	wE = m.G1
	*(*int32)(unsafe.Add(a, uint32(wE)+uint32(_consts[18]))) = js
dA:
	wH = m.Env.PyErr_Occurred(m)
	a = m.M
	if wH != 0 {
		goto d
	}
	wI = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = wI
	jw = 1
	dF = m.Env.PyTuple_Pack(m, jw, b)
	a = m.M
	if dF == 0 {
		goto dB
	}
	jx = m.G1
	jy = Fn1765(m, 0, jx+657248, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jx)+uint32(_consts[19]))) = jy
	jz = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < jz {
		jB = jy
		goto dC
	}
	jA = jz + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = jA
	if jA != 0 {
		goto dD
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
dD:
	wJ = m.G1
	wK = *(*int32)(unsafe.Add(a, uint32(wJ)+uint32(_consts[19])))
	jB = wK
dC:
	if jB != 0 {
		goto aG
	}
dB:
	wL = m.Env.PyErr_Occurred(m)
	a = m.M
	if wL == 0 {
		goto aG
	}
	d = jw
	c = b
	e = 1
	goto a
dw:
	jf = fY + 4
	if jf != 0 {
		ha = ha + jb
		fY = jf
		goto dv
	}
	goto dx
dz:
	d = 0
	c = b
	e = ji
	goto a
t:
	jv = 1
	wF = m.G1
	*(*int32)(unsafe.Add(a, uint32(wF)+uint32(_consts[18]))) = jv
	wG = m.Env.PyErr_Occurred(m)
	a = m.M
	if wG == 0 {
		goto dA
	}
	d = jv
	c = b
	e = 1
	goto a
d:
	v0 = 1
	d = v0
	c = b
	e = v0
	goto a
aG:
	wM = m.Env.PyErr_Occurred(m)
	a = m.M
	if wM != 0 {
		goto d
	}
	he = m.G1
	wN = *(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[19])))
	jC = 0
	jD = Fn1765(m, wN, he+657336, jC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(he)+uint32(_consts[20]))) = jD
	if jD == jC {
		goto dE
	}
	jE = m.G1
	jF = 0
	jG = Fn1765(m, jF, jE+657356, jF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[21]))) = jG
	if jG != 0 {
		goto dF
	}
dE:
	wO = m.Env.PyErr_Occurred(m)
	a = m.M
	if wO != 0 {
		goto d
	}
dF:
	wP = m.Env.PyErr_Occurred(m)
	a = m.M
	if wP != 0 {
		goto d
	}
	hf = m.G1
	wQ = *(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[19])))
	jH = Fn1765(m, wQ, hf+657920, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hf)+uint32(_consts[22]))) = jH
	if jH != 0 {
		goto dG
	}
	wR = m.Env.PyErr_Occurred(m)
	a = m.M
	if wR != 0 {
		goto d
	}
dG:
	hg = m.G1
	wS = *(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[19])))
	jI = 0
	jJ = Fn1765(m, wS, hg+658324, jI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(hg)+uint32(_consts[23]))) = jJ
	if jJ == jI {
		goto w
	}
	jK = m.G1
	hh = 0
	jL = Fn1765(m, hh, jK+658344, hh)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[24]))) = jL
	if jL == hh {
		goto w
	}
	jM = m.G1
	hi = 0
	jN = Fn1765(m, hi, jM+658364, hi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[25]))) = jN
	if jN == hi {
		goto w
	}
	jO = m.G1
	jP = 0
	jQ = Fn1765(m, jP, jO+658384, jP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jO)+uint32(_consts[26]))) = jQ
	if jQ != 0 {
		goto dH
	}
w:
	wT = m.Env.PyErr_Occurred(m)
	a = m.M
	if wT != 0 {
		goto d
	}
dH:
	wU = m.G1
	wV = *(*int32)(unsafe.Add(a, uint32(wU)+uint32(_consts[27])))
	if wV == 0 {
		goto dI
	}
	hj = m.G1
	wW = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[6])))
	wX = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[28])))
	wY = *(*int32)(unsafe.Add(a, uint32(hj)+uint32(_consts[29])))
	wZ = m.Env.PyObject_SetAttr(m, wW, wX, wY)
	a = m.M
	if wZ < 0 {
		goto d
	}
dI:
	hk = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if hk == 0 {
		goto d
	}
	w0 = m.G1
	w1 = m.Env.PyDict_GetItemString(m, hk, w0+18917)
	a = m.M
	if w1 != 0 {
		goto dJ
	}
	jR = m.G1
	w2 = *(*int32)(unsafe.Add(a, uint32(jR)+uint32(_consts[6])))
	w3 = m.Env.PyDict_SetItemString(m, hk, jR+18917, w2)
	a = m.M
	if w3 < 0 {
		goto d
	}
dJ:
	w4 = Fn1766(m)
	a = m.M
	if w4 < 0 {
		goto d
	}
	w5 = Fn1767(m)
	a = m.M
	if w5 < 0 {
		goto d
	}
	w6 = Fn1768(m)
	a = m.M
	if w6 < 0 {
		goto d
	}
	w7 = Fn1769(m)
	a = m.M
	if w7 < 0 {
		goto d
	}
	w8 = Fn1770(m)
	a = m.M
	if w8 < 0 {
		goto d
	}
	w9 = Fn1771(m)
	a = m.M
	if w9 < 0 {
		goto d
	}
	xa = Fn1772(m)
	a = m.M
	if xa < 0 {
		goto d
	}
	xb = Fn1773(m)
	a = m.M
	if xb < 0 {
		goto d
	}
	xc = Fn1774(m)
	a = m.M
	if xc < 0 {
		goto d
	}
	xd = Fn1775(m)
	a = m.M
	if xd < 0 {
		goto d
	}
	xe = Fn1776(m)
	a = m.M
	if xe < 0 {
		goto d
	}
	xf = Fn1777(m)
	a = m.M
	if xf < 0 {
		goto d
	}
	xg = Fn1778(m)
	a = m.M
	if xg < 0 {
		goto d
	}
	xh = Fn1779(m)
	a = m.M
	if xh < 0 {
		goto d
	}
	xi = Fn1780(m)
	a = m.M
	if xi < 0 {
		goto d
	}
	xj = Fn1781(m)
	a = m.M
	if xj < 0 {
		goto d
	}
	xk = Fn1782(m)
	a = m.M
	if xk < 0 {
		goto d
	}
	xl = Fn1783(m)
	a = m.M
	if xl < 0 {
		goto d
	}
	xm = Fn1784(m)
	a = m.M
	if xm < 0 {
		goto d
	}
	xn = Fn1785(m)
	a = m.M
	if xn < 0 {
		goto d
	}
	xo = Fn1786(m)
	a = m.M
	if xo < 0 {
		goto d
	}
	xp = Fn1787(m)
	a = m.M
	if xp < 0 {
		goto d
	}
	xq = Fn1788(m)
	a = m.M
	if xq < 0 {
		goto d
	}
	xr = Fn1789(m)
	a = m.M
	if xr < 0 {
		goto d
	}
	xs = Fn1790(m)
	a = m.M
	if xs < 0 {
		goto d
	}
	xt = Fn1791(m)
	a = m.M
	if xt < 0 {
		goto d
	}
	xu = Fn1792(m)
	a = m.M
	if xu < 0 {
		goto d
	}
	xv = Fn1793(m)
	a = m.M
	if xv < 0 {
		goto d
	}
	xw = Fn1794(m)
	a = m.M
	if xw < 0 {
		goto d
	}
	xx = Fn1795(m)
	a = m.M
	if xx < 0 {
		goto d
	}
	xy = Fn1796(m)
	a = m.M
	if xy < 0 {
		goto d
	}
	xz = Fn1797(m)
	a = m.M
	if xz < 0 {
		goto d
	}
	fZ = 0
	xA = m.G1
	xB = *(*int32)(unsafe.Add(a, uint32(xA)+uint32(_consts[30])))
	cB = Fn1798(m, xB, fZ, fZ)
	a = m.M
	if cB == fZ {
		goto d
	}
	jS = m.G1
	xC = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[7])))
	xD = *(*int32)(unsafe.Add(a, uint32(jS)+uint32(_consts[30])))
	xE = m.Env.PyDict_SetItem(m, xC, xD, cB)
	a = m.M
	if 0 <= xE {
		goto dK
	}
	gy = 1
	gz = cB
	gA = fZ
x:
	bd = gy
	be = gz
	bf = gA
	bg = 0
n:
	vH = bd
	vI = be
	vJ = bf
	vK = bg
	vL = 0
dL:
	ix = 0
	b7 = vH
	b8 = ix
	b9 = ix
	bh = vI
	ca = ix
	cb = vJ
	cc = vK
	cd = vL
r:
	vM = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < vM {
		goto aH
	}
	vN = vM + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = vN
	if vN != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
aH:
	if b8 == 0 {
		fs = b7
		ft = b9
		fu = ca
		fv = cb
		fw = cc
		fx = cd
		goto y
	}
	gB = b7
	gC = b8
	gD = b9
	gE = ca
	gF = cb
	gG = cc
	gH = cd
dM:
	vO = *(*int32)(unsafe.Add(a, uint32(gC)))
	if 1073741823 < vO {
		fs = gB
		ft = gD
		fu = gE
		fv = gF
		fw = gG
		fx = gH
		goto y
	}
	vP = vO + -1
	*(*int32)(unsafe.Add(a, uint32(gC))) = vP
	if vP != 0 {
		fs = gB
		ft = gD
		fu = gE
		fv = gF
		fw = gG
		fx = gH
		goto y
	}
	m.Env.X_Py_Dealloc(m, gC)
	a = m.M
	fs = gB
	ft = gD
	fu = gE
	fv = gF
	fw = gG
	fx = gH
y:
	if ft == 0 {
		fy = b
		fz = fs
		fA = fu
		fB = fv
		fC = fw
		fD = fx
		goto z
	}
	gI = b
	gJ = fs
	gK = ft
	gL = fu
	gM = fv
	gN = fw
	gO = fx
dN:
	vQ = *(*int32)(unsafe.Add(a, uint32(gK)))
	if 1073741823 < vQ {
		fy = gI
		fz = gJ
		fA = gL
		fB = gM
		fC = gN
		fD = gO
		goto z
	}
	vR = vQ + -1
	*(*int32)(unsafe.Add(a, uint32(gK))) = vR
	if vR != 0 {
		fy = gI
		fz = gJ
		fA = gL
		fB = gM
		fC = gN
		fD = gO
		goto z
	}
	m.Env.X_Py_Dealloc(m, gK)
	a = m.M
	fy = gI
	fz = gJ
	fA = gL
	fB = gM
	fC = gN
	fD = gO
z:
	if fA == 0 {
		fE = fy
		fF = fz
		fG = fB
		fH = fC
		fI = fD
		goto A
	}
	gP = fy
	gQ = fz
	gR = fA
	gS = fB
	gT = fC
	gU = fD
dO:
	vS = *(*int32)(unsafe.Add(a, uint32(gR)))
	if 1073741823 < vS {
		fE = gP
		fF = gQ
		fG = gS
		fH = gT
		fI = gU
		goto A
	}
	vT = vS + -1
	*(*int32)(unsafe.Add(a, uint32(gR))) = vT
	if vT != 0 {
		fE = gP
		fF = gQ
		fG = gS
		fH = gT
		fI = gU
		goto A
	}
	m.Env.X_Py_Dealloc(m, gR)
	a = m.M
	fE = gP
	fF = gQ
	fG = gS
	fH = gT
	fI = gU
A:
	if fI == 0 {
		fJ = fE
		fK = fF
		fL = fG
		fM = fH
		goto B
	}
	p = fE
	q = fF
	r = fG
	s = fH
	t = fI
f:
	vU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < vU {
		fJ = p
		fK = q
		fL = r
		fM = s
		goto B
	}
	vV = vU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = vV
	if vV != 0 {
		fJ = p
		fK = q
		fL = r
		fM = s
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	fJ = p
	fK = q
	fL = r
	fM = s
B:
	if fM == 0 {
		fN = fJ
		fO = fK
		fP = fL
		goto C
	}
	aT = fJ
	aU = fK
	aV = fL
	aW = fM
o:
	vW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < vW {
		fN = aT
		fO = aU
		fP = aV
		goto C
	}
	vX = vW + -1
	*(*int32)(unsafe.Add(a, uint32(aW))) = vX
	if vX != 0 {
		fN = aT
		fO = aU
		fP = aV
		goto C
	}
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	fN = aT
	fO = aU
	fP = aV
C:
	if fP == 0 {
		goto dP
	}
	f = fN
	g = fO
	h = fP
b:
	iy = 1
	vY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < vY {
		d = iy
		c = f
		e = g
		goto a
	}
	vZ = vY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = vZ
	if vZ != 0 {
		d = iy
		c = f
		e = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = iy
	c = f
	e = g
	goto a
dP:
	d = 1
	c = fN
	e = fO
	goto a
dK:
	jT = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < jT {
		goto aI
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = jU
	if jU != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aI:
	dG = 1
	hl = 0
	xF = m.G1
	xG = *(*int32)(unsafe.Add(a, uint32(xF)+uint32(_consts[31])))
	cC = Fn1798(m, xG, hl, hl)
	a = m.M
	if cC == 0 {
		d = dG
		c = b
		e = 2
		goto a
	}
	jV = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[7])))
	xI = *(*int32)(unsafe.Add(a, uint32(jV)+uint32(_consts[31])))
	xJ = m.Env.PyDict_SetItem(m, xH, xI, cC)
	a = m.M
	if !(0 <= xJ) {
		gy = 2
		gz = cC
		gA = hl
		goto x
	}
	jW = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < jW {
		goto aJ
	}
	jX = jW + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = jX
	if jX != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aJ:
	hm = 0
	xK = m.G1
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+uint32(_consts[32])))
	cD = Fn1798(m, xL, hm, hm)
	a = m.M
	if cD == 0 {
		d = dG
		c = b
		e = 3
		goto a
	}
	jY = m.G1
	xM = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[7])))
	xN = *(*int32)(unsafe.Add(a, uint32(jY)+uint32(_consts[32])))
	xO = m.Env.PyDict_SetItem(m, xM, xN, cD)
	a = m.M
	if !(0 <= xO) {
		gy = 3
		gz = cD
		gA = hm
		goto x
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < jZ {
		goto aK
	}
	j0 = jZ + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = j0
	if j0 != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
aK:
	bj = m.G1
	xP = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xP
	RK = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RK
	xQ = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xQ
	xR = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xR
	RL = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = RL
	xS = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = xS
	xT = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xT
	xU = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[40])))
	cE = Fn1798(m, xU, b+48, 9)
	a = m.M
	if cE == 0 {
		d = dG
		c = b
		e = 4
		goto a
	}
	cg = m.G1
	xV = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = xV
	RM = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RM
	xW = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = xW
	xX = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xX
	RN = *(*int64)(unsafe.Add(a, uint32(cg)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = RN
	xY = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = xZ
	hn = 0
dQ:
	j1 = *(*int32)(unsafe.Add(a, uint32(b+48+hn)))
	cF = Fn1799(m, cE, j1)
	a = m.M
	if cF == 0 {
		goto aL
	}
	x0 = m.G1
	x1 = *(*int32)(unsafe.Add(a, uint32(x0)+uint32(_consts[7])))
	x2 = m.Env.PyDict_SetItem(m, x1, j1, cF)
	a = m.M
	if x2 < 0 {
		goto aL
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < j2 {
		goto aM
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = j3
	if j3 != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
aM:
	j4 = hn + 4
	if j4 != 36 {
		hn = j4
		goto dQ
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < j5 {
		goto aN
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = j6
	if j6 != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
aN:
	f0 = m.G1
	RO = *(*int64)(unsafe.Add(a, uint32(f0)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RO
	x3 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x3
	x4 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x4
	x5 = *(*int32)(unsafe.Add(a, uint32(f0)+uint32(_consts[44])))
	L = Fn1798(m, x5, b+48, 4)
	a = m.M
	if L != 0 {
		goto dR
	}
	d = dG
	c = b
	e = 15
	goto a
aO:
	vG = 0
	b7 = vA
	b8 = vB
	b9 = vG
	bh = vC
	ca = vG
	cb = vD
	cc = vE
	cd = vF
	goto r
D:
	vA = is
	vB = it
	vC = iu
	vD = iv
	vE = iw
	vF = 0
	goto aO
s:
	is = fo
	it = fp
	iu = fq
	iv = fr
	iw = 0
	goto D
dR:
	f1 = m.G1
	j7 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[43])))
	j8 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[42])))
	j9 = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[45])))
	bk = 15
	ka = *(*int32)(unsafe.Add(a, uint32(f1)+uint32(_consts[41])))
	cG = Fn1799(m, L, ka)
	a = m.M
	if cG == 0 {
		l = bk
		n = L
		goto e
	}
	kb = 0
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[7])))
	x8 = m.Env.PyDict_SetItem(m, x7, ka, cG)
	a = m.M
	if x8 < kb {
		W = bk
		X = cG
		Y = L
		Z = kb
		goto i
	}
	kc = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < kc {
		goto aP
	}
	kd = kc + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = kd
	if kd != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
aP:
	cH = Fn1799(m, L, j9)
	a = m.M
	if cH == 0 {
		l = bk
		n = L
		goto e
	}
	ke = 0
	x9 = m.G1
	ya = *(*int32)(unsafe.Add(a, uint32(x9)+uint32(_consts[7])))
	yb = m.Env.PyDict_SetItem(m, ya, j9, cH)
	a = m.M
	if yb < ke {
		W = bk
		X = cH
		Y = L
		Z = ke
		goto i
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < kf {
		goto aQ
	}
	kg = kf + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = kg
	if kg != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
aQ:
	cI = Fn1799(m, L, j8)
	a = m.M
	if cI == 0 {
		l = bk
		n = L
		goto e
	}
	kh = 0
	yc = m.G1
	yd = *(*int32)(unsafe.Add(a, uint32(yc)+uint32(_consts[7])))
	ye = m.Env.PyDict_SetItem(m, yd, j8, cI)
	a = m.M
	if ye < kh {
		W = bk
		X = cI
		Y = L
		Z = kh
		goto i
	}
	ki = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < ki {
		goto aR
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = kj
	if kj != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
aR:
	cJ = Fn1799(m, L, j7)
	a = m.M
	if cJ == 0 {
		l = bk
		n = L
		goto e
	}
	kk = 0
	yf = m.G1
	yg = *(*int32)(unsafe.Add(a, uint32(yf)+uint32(_consts[7])))
	yh = m.Env.PyDict_SetItem(m, yg, j7, cJ)
	a = m.M
	if yh < kk {
		x = bk
		y = cJ
		z = L
		A = kk
		goto h
	}
	kl = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < kl {
		goto aS
	}
	km = kl + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = km
	if km != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
aS:
	kn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < kn {
		goto aT
	}
	ko = kn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = ko
	if ko != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
aT:
	kp = m.G1
	kq = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = kq
	yi = *(*int32)(unsafe.Add(a, uint32(kp)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = yi
	aX = Fn1798(m, kq, b+48, 2)
	a = m.M
	if aX != 0 {
		goto dS
	}
	d = dG
	c = b
	e = 21
	goto a
aL:
	fo = 4
	fp = cF
	fq = cE
	fr = 0
	goto s
e:
	gy = l
	gz = n
	gA = 0
	goto x
i:
	is = W
	it = X
	iu = Y
	iv = 0
	iw = Z
	goto D
h:
	vz = 0
	vA = x
	vB = y
	vC = z
	vD = vz
	vE = vz
	vF = A
	goto aO
dS:
	kr = m.G1
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[47])))
	f2 = 21
	kt = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[46])))
	cK = Fn1799(m, aX, kt)
	a = m.M
	if cK == 0 {
		l = f2
		n = aX
		goto e
	}
	ku = 0
	yj = m.G1
	yk = *(*int32)(unsafe.Add(a, uint32(yj)+uint32(_consts[7])))
	yl = m.Env.PyDict_SetItem(m, yk, kt, cK)
	a = m.M
	if yl < ku {
		W = f2
		X = cK
		Y = aX
		Z = ku
		goto i
	}
	kv = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < kv {
		goto aU
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = kw
	if kw != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
aU:
	cL = Fn1799(m, aX, ks)
	a = m.M
	if cL == 0 {
		l = f2
		n = aX
		goto e
	}
	kx = 0
	ym = m.G1
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+uint32(_consts[7])))
	yo = m.Env.PyDict_SetItem(m, yn, ks, cL)
	a = m.M
	if yo < kx {
		x = f2
		y = cL
		z = aX
		A = kx
		goto h
	}
	ky = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < ky {
		goto aV
	}
	kz = ky + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = kz
	if kz != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
aV:
	kA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < kA {
		goto aW
	}
	kB = kA + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = kB
	if kB != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
aW:
	kC = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yp
	kD = 1
	yq = *(*int32)(unsafe.Add(a, uint32(kC)+uint32(_consts[30])))
	ch = Fn1798(m, yq, b+48, kD)
	a = m.M
	if ch == 0 {
		d = kD
		c = b
		e = 22
		goto a
	}
	kE = 22
	yr = m.G1
	kF = *(*int32)(unsafe.Add(a, uint32(yr)+uint32(_consts[48])))
	cM = Fn1799(m, ch, kF)
	a = m.M
	if cM == 0 {
		l = kE
		n = ch
		goto e
	}
	kG = 0
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[7])))
	yu = m.Env.PyDict_SetItem(m, yt, kF, cM)
	a = m.M
	if yu < kG {
		x = kE
		y = cM
		z = ch
		A = kG
		goto h
	}
	kH = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < kH {
		goto aX
	}
	kI = kH + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = kI
	if kI != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
aX:
	kJ = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < kJ {
		goto aY
	}
	kK = kJ + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = kK
	if kK != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
aY:
	kL = m.G1
	yv = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yv
	ho = 1
	yw = *(*int32)(unsafe.Add(a, uint32(kL)+uint32(_consts[50])))
	ci = Fn1798(m, yw, b+48, ho)
	a = m.M
	if ci == 0 {
		d = ho
		c = b
		e = 23
		goto a
	}
	kM = 23
	yx = m.G1
	kN = *(*int32)(unsafe.Add(a, uint32(yx)+uint32(_consts[49])))
	cN = Fn1799(m, ci, kN)
	a = m.M
	if cN == 0 {
		l = kM
		n = ci
		goto e
	}
	kO = 0
	yy = m.G1
	yz = *(*int32)(unsafe.Add(a, uint32(yy)+uint32(_consts[7])))
	yA = m.Env.PyDict_SetItem(m, yz, kN, cN)
	a = m.M
	if yA < kO {
		x = kM
		y = cN
		z = ci
		A = kO
		goto h
	}
	kP = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < kP {
		goto aZ
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = kQ
	if kQ != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
aZ:
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	if 1073741823 < kR {
		goto a0
	}
	kS = kR + -1
	*(*int32)(unsafe.Add(a, uint32(ci))) = kS
	if kS != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, ci)
	a = m.M
a0:
	bl = m.G1
	RP = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RP
	yB = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yB
	yC = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yD
	yE = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yE
	yF = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yF
	yG = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yG
	yH = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[58])))
	cO = Fn1798(m, yH, b+48, 8)
	a = m.M
	if cO == 0 {
		d = ho
		c = b
		e = 24
		goto a
	}
	cj = m.G1
	RQ = *(*int64)(unsafe.Add(a, uint32(cj)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RQ
	yI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = yI
	yJ = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = yJ
	yK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = yK
	yL = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = yL
	yM = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = yM
	yN = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = yN
	hp = 0
dT:
	kT = *(*int32)(unsafe.Add(a, uint32(b+48+hp)))
	cP = Fn1799(m, cO, kT)
	a = m.M
	if cP == 0 {
		goto a1
	}
	yO = m.G1
	yP = *(*int32)(unsafe.Add(a, uint32(yO)+uint32(_consts[7])))
	yQ = m.Env.PyDict_SetItem(m, yP, kT, cP)
	a = m.M
	if yQ < 0 {
		goto a1
	}
	kU = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < kU {
		goto a2
	}
	kV = kU + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = kV
	if kV != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
a2:
	kW = hp + 4
	if kW != 32 {
		hp = kW
		goto dT
	}
	kX = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < kX {
		goto a3
	}
	kY = kX + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = kY
	if kY != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
a3:
	kZ = m.G1
	yR = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yR
	k0 = 1
	yS = *(*int32)(unsafe.Add(a, uint32(kZ)+uint32(_consts[60])))
	ck = Fn1798(m, yS, b+48, k0)
	a = m.M
	if ck != 0 {
		goto dU
	}
	d = k0
	c = b
	e = 34
	goto a
E:
	vy = 0
	bd = iq
	be = ir
	bf = vy
	bg = vy
	goto n
j:
	bd = ar
	be = as
	bf = 0
	bg = at
	goto n
a4:
	vx = 0
	gB = vs
	gC = vt
	gD = vu
	gE = vv
	gF = vx
	gG = vx
	gH = vw
	goto dM
g:
	vr = 0
	vs = u
	vt = v
	vu = w
	vv = vr
	vw = vr
	goto a4
l:
	vq = 0
	vH = ba
	vI = bb
	vJ = vq
	vK = vq
	vL = bc
	goto dL
a5:
	b7 = qg
	b8 = vp
	b9 = aE
	bh = aD
	ca = aF
	cb = F
	cc = aH
	cd = aG
	goto r
F:
	aT = b
	aU = 348
	aV = 0
	aW = a5
	goto o
c:
	vo = 0
	p = b
	q = i
	r = vo
	s = vo
	t = j
	goto f
q:
	aT = b
	aU = 389
	aV = 0
	aW = O
	goto o
k:
	p = b
	q = 389
	r = 0
	s = O
	t = G
	goto f
u:
	p = b
	q = gp
	r = a3
	s = 0
	t = ae
	goto f
a6:
	p = b
	q = 505
	r = bE
	s = 0
	t = ae
	goto f
p:
	p = b
	q = b5
	r = ap
	s = 0
	t = b6
	goto f
G:
	vn = 0
	p = b
	q = 1572
	r = vn
	s = vn
	t = a8
	goto f
v:
	p = b
	q = 1577
	r = aR
	s = 0
	t = aS
	goto f
a7:
	fo = 83
	fp = dd
	fq = db
	fr = 0
	goto s
a8:
	fo = 68
	fp = c3
	fq = c2
	fr = 0
	goto s
a9:
	fo = 38
	fp = cU
	fq = cT
	fr = 0
	goto s
a1:
	fo = 24
	fp = cP
	fq = cO
	fr = 0
	goto s
dU:
	k1 = 34
	yT = m.G1
	k2 = *(*int32)(unsafe.Add(a, uint32(yT)+uint32(_consts[59])))
	cQ = Fn1799(m, ck, k2)
	a = m.M
	if cQ == 0 {
		l = k1
		n = ck
		goto e
	}
	k3 = 0
	yU = m.G1
	yV = *(*int32)(unsafe.Add(a, uint32(yU)+uint32(_consts[7])))
	yW = m.Env.PyDict_SetItem(m, yV, k2, cQ)
	a = m.M
	if yW < k3 {
		x = k1
		y = cQ
		z = ck
		A = k3
		goto h
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < k4 {
		goto ba
	}
	k5 = k4 + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = k5
	if k5 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
ba:
	k6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < k6 {
		goto bb
	}
	k7 = k6 + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = k7
	if k7 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
bb:
	k8 = m.G1
	yX = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = yX
	k9 = 1
	yY = *(*int32)(unsafe.Add(a, uint32(k8)+uint32(_consts[62])))
	cl = Fn1798(m, yY, b+48, k9)
	a = m.M
	if cl == 0 {
		d = k9
		c = b
		e = 36
		goto a
	}
	la = 36
	yZ = m.G1
	lb = *(*int32)(unsafe.Add(a, uint32(yZ)+uint32(_consts[61])))
	cR = Fn1799(m, cl, lb)
	a = m.M
	if cR == 0 {
		l = la
		n = cl
		goto e
	}
	lc = 0
	y0 = m.G1
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+uint32(_consts[7])))
	y2 = m.Env.PyDict_SetItem(m, y1, lb, cR)
	a = m.M
	if y2 < lc {
		x = la
		y = cR
		z = cl
		A = lc
		goto h
	}
	ld = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < ld {
		goto bc
	}
	le = ld + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = le
	if le != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
bc:
	lf = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < lf {
		goto bd
	}
	lg = lf + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = lg
	if lg != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
bd:
	lh = m.G1
	y3 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y3
	hq = 1
	y4 = *(*int32)(unsafe.Add(a, uint32(lh)+uint32(_consts[64])))
	cm = Fn1798(m, y4, b+48, hq)
	a = m.M
	if cm == 0 {
		d = hq
		c = b
		e = 37
		goto a
	}
	li = 37
	y5 = m.G1
	lj = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[63])))
	cS = Fn1799(m, cm, lj)
	a = m.M
	if cS == 0 {
		l = li
		n = cm
		goto e
	}
	lk = 0
	y6 = m.G1
	y7 = *(*int32)(unsafe.Add(a, uint32(y6)+uint32(_consts[7])))
	y8 = m.Env.PyDict_SetItem(m, y7, lj, cS)
	a = m.M
	if y8 < lk {
		x = li
		y = cS
		z = cm
		A = lk
		goto h
	}
	ll = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < ll {
		goto be
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = lm
	if lm != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
be:
	ln = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < ln {
		goto bf
	}
	lo = ln + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = lo
	if lo != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
bf:
	D = m.G1
	y9 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y9
	za = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = za
	zb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zb
	zc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zc
	zd = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zd
	ze = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ze
	zf = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zf
	RR = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = RR
	zg = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zg
	zh = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zh
	RS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = RS
	zi = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zi
	RT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = RT
	zj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zk
	zl = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zl
	zm = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = zm
	zn = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[82])))
	cT = Fn1798(m, zn, b+48, 20)
	a = m.M
	if cT == 0 {
		d = hq
		c = b
		e = 38
		goto a
	}
	E = m.G1
	zo = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zo
	zp = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zp
	zq = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zq
	zr = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zr
	zs = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zs
	zt = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = zt
	zu = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = zu
	RU = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = RU
	zv = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = zv
	zw = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = zw
	RV = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = RV
	zx = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = zx
	RW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = RW
	zy = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = zy
	zz = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = zz
	zA = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = zA
	zB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = zB
	hr = 0
dV:
	lp = *(*int32)(unsafe.Add(a, uint32(b+48+hr)))
	cU = Fn1799(m, cT, lp)
	a = m.M
	if cU == 0 {
		goto a9
	}
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[7])))
	zE = m.Env.PyDict_SetItem(m, zD, lp, cU)
	a = m.M
	if zE < 0 {
		goto a9
	}
	lq = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < lq {
		goto bg
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = lr
	if lr != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bg:
	ls = hr + 4
	if ls != 80 {
		hr = ls
		goto dV
	}
	lt = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < lt {
		goto bh
	}
	lu = lt + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = lu
	if lu != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bh:
	lv = m.G1
	zF = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zF
	f3 = 1
	zG = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[84])))
	cn = Fn1798(m, zG, b+48, f3)
	a = m.M
	if cn == 0 {
		d = f3
		c = b
		e = 60
		goto a
	}
	lw = 60
	zH = m.G1
	lx = *(*int32)(unsafe.Add(a, uint32(zH)+uint32(_consts[83])))
	cV = Fn1799(m, cn, lx)
	a = m.M
	if cV == 0 {
		l = lw
		n = cn
		goto e
	}
	ly = 0
	zI = m.G1
	zJ = *(*int32)(unsafe.Add(a, uint32(zI)+uint32(_consts[7])))
	zK = m.Env.PyDict_SetItem(m, zJ, lx, cV)
	a = m.M
	if zK < ly {
		x = lw
		y = cV
		z = cn
		A = ly
		goto h
	}
	lz = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < lz {
		goto bi
	}
	lA = lz + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = lA
	if lA != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bi:
	lB = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < lB {
		goto bj
	}
	lC = lB + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = lC
	if lC != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
bj:
	cW = m.G1
	zL = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = zL
	zM = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = zM
	zN = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = zN
	zO = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = zP
	zQ = *(*int32)(unsafe.Add(a, uint32(cW)+uint32(_consts[90])))
	B = Fn1798(m, zQ, b+48, 5)
	a = m.M
	if B == 0 {
		d = f3
		c = b
		e = 61
		goto a
	}
	dH = m.G1
	lD = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[89])))
	lE = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[88])))
	lF = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[87])))
	lG = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[86])))
	aY = 61
	lH = *(*int32)(unsafe.Add(a, uint32(dH)+uint32(_consts[85])))
	cX = Fn1799(m, B, lH)
	a = m.M
	if cX == 0 {
		l = aY
		n = B
		goto e
	}
	lI = 0
	zR = m.G1
	zS = *(*int32)(unsafe.Add(a, uint32(zR)+uint32(_consts[7])))
	zT = m.Env.PyDict_SetItem(m, zS, lH, cX)
	a = m.M
	if zT < lI {
		W = aY
		X = cX
		Y = B
		Z = lI
		goto i
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < lJ {
		goto bk
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = lK
	if lK != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bk:
	cY = Fn1799(m, B, lG)
	a = m.M
	if cY == 0 {
		l = aY
		n = B
		goto e
	}
	lL = 0
	zU = m.G1
	zV = *(*int32)(unsafe.Add(a, uint32(zU)+uint32(_consts[7])))
	zW = m.Env.PyDict_SetItem(m, zV, lG, cY)
	a = m.M
	if zW < lL {
		W = aY
		X = cY
		Y = B
		Z = lL
		goto i
	}
	lM = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < lM {
		goto bl
	}
	lN = lM + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = lN
	if lN != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bl:
	cZ = Fn1799(m, B, lF)
	a = m.M
	if cZ == 0 {
		l = aY
		n = B
		goto e
	}
	lO = 0
	zX = m.G1
	zY = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[7])))
	zZ = m.Env.PyDict_SetItem(m, zY, lF, cZ)
	a = m.M
	if zZ < lO {
		W = aY
		X = cZ
		Y = B
		Z = lO
		goto i
	}
	lP = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < lP {
		goto bm
	}
	lQ = lP + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = lQ
	if lQ != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bm:
	c0 = Fn1799(m, B, lE)
	a = m.M
	if c0 == 0 {
		l = aY
		n = B
		goto e
	}
	lR = 0
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[7])))
	z2 = m.Env.PyDict_SetItem(m, z1, lE, c0)
	a = m.M
	if z2 < lR {
		W = aY
		X = c0
		Y = B
		Z = lR
		goto i
	}
	lS = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < lS {
		goto bn
	}
	lT = lS + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = lT
	if lT != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bn:
	c1 = Fn1799(m, B, lD)
	a = m.M
	if c1 == 0 {
		l = aY
		n = B
		goto e
	}
	lU = 0
	z3 = m.G1
	z4 = *(*int32)(unsafe.Add(a, uint32(z3)+uint32(_consts[7])))
	z5 = m.Env.PyDict_SetItem(m, z4, lD, c1)
	a = m.M
	if z5 < lU {
		x = aY
		y = c1
		z = B
		A = lU
		goto h
	}
	lV = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < lV {
		goto bo
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = lW
	if lW != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bo:
	lX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < lX {
		goto bp
	}
	lY = lX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = lY
	if lY != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
bp:
	bm = m.G1
	z6 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z6
	RX = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RX
	z7 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z7
	z8 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = z8
	z9 = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = z9
	Aa = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Aa
	Ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ab
	Ac = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[98])))
	c2 = Fn1798(m, Ac, b+48, 8)
	a = m.M
	if c2 == 0 {
		d = f3
		c = b
		e = 68
		goto a
	}
	co = m.G1
	Ad = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ad
	RY = *(*int64)(unsafe.Add(a, uint32(co)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = RY
	Ae = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Ae
	Af = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Af
	Ag = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Ag
	Ah = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Ah
	Ai = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Ai
	hs = 0
dW:
	lZ = *(*int32)(unsafe.Add(a, uint32(b+48+hs)))
	c3 = Fn1799(m, c2, lZ)
	a = m.M
	if c3 == 0 {
		goto a8
	}
	Aj = m.G1
	Ak = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[7])))
	Al = m.Env.PyDict_SetItem(m, Ak, lZ, c3)
	a = m.M
	if Al < 0 {
		goto a8
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < l1 {
		goto bq
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = l2
	if l2 != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bq:
	l3 = hs + 4
	if l3 != 32 {
		hs = l3
		goto dW
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < l4 {
		goto br
	}
	l5 = l4 + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = l5
	if l5 != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
br:
	l6 = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Am
	l7 = 1
	An = *(*int32)(unsafe.Add(a, uint32(l6)+uint32(_consts[100])))
	cp = Fn1798(m, An, b+48, l7)
	a = m.M
	if cp == 0 {
		d = l7
		c = b
		e = 78
		goto a
	}
	l8 = 78
	Ao = m.G1
	l9 = *(*int32)(unsafe.Add(a, uint32(Ao)+uint32(_consts[99])))
	c4 = Fn1799(m, cp, l9)
	a = m.M
	if c4 == 0 {
		l = l8
		n = cp
		goto e
	}
	ma = 0
	Ap = m.G1
	Aq = *(*int32)(unsafe.Add(a, uint32(Ap)+uint32(_consts[7])))
	Ar = m.Env.PyDict_SetItem(m, Aq, l9, c4)
	a = m.M
	if Ar < ma {
		x = l8
		y = c4
		z = cp
		A = ma
		goto h
	}
	mb = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < mb {
		goto bs
	}
	mc = mb + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = mc
	if mc != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bs:
	md = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < md {
		goto bt
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = me
	if me != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
bt:
	mf = m.G1
	As = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = As
	mg = 1
	At = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[102])))
	cq = Fn1798(m, At, b+48, mg)
	a = m.M
	if cq == 0 {
		d = mg
		c = b
		e = 79
		goto a
	}
	mh = 79
	Au = m.G1
	mi = *(*int32)(unsafe.Add(a, uint32(Au)+uint32(_consts[101])))
	c5 = Fn1799(m, cq, mi)
	a = m.M
	if c5 == 0 {
		l = mh
		n = cq
		goto e
	}
	mj = 0
	Av = m.G1
	Aw = *(*int32)(unsafe.Add(a, uint32(Av)+uint32(_consts[7])))
	Ax = m.Env.PyDict_SetItem(m, Aw, mi, c5)
	a = m.M
	if Ax < mj {
		x = mh
		y = c5
		z = cq
		A = mj
		goto h
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < mk {
		goto bu
	}
	ml = mk + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = ml
	if ml != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bu:
	mm = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < mm {
		goto bv
	}
	mn = mm + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = mn
	if mn != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
bv:
	mo = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Ay
	dI = 1
	Az = *(*int32)(unsafe.Add(a, uint32(mo)+uint32(_consts[104])))
	cr = Fn1798(m, Az, b+48, dI)
	a = m.M
	if cr == 0 {
		d = dI
		c = b
		e = 80
		goto a
	}
	mp = 80
	AA = m.G1
	mq = *(*int32)(unsafe.Add(a, uint32(AA)+uint32(_consts[103])))
	c6 = Fn1799(m, cr, mq)
	a = m.M
	if c6 == 0 {
		l = mp
		n = cr
		goto e
	}
	mr = 0
	AB = m.G1
	AC = *(*int32)(unsafe.Add(a, uint32(AB)+uint32(_consts[7])))
	AD = m.Env.PyDict_SetItem(m, AC, mq, c6)
	a = m.M
	if AD < mr {
		x = mp
		y = c6
		z = cr
		A = mr
		goto h
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ms {
		goto bw
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = mt
	if mt != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bw:
	mu = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < mu {
		goto bx
	}
	mv = mu + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = mv
	if mv != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
bx:
	ht = m.G1
	AE = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AE
	AF = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AF
	AG = *(*int32)(unsafe.Add(a, uint32(ht)+uint32(_consts[107])))
	aZ = Fn1798(m, AG, b+48, 2)
	a = m.M
	if aZ == 0 {
		d = dI
		c = b
		e = 81
		goto a
	}
	mw = m.G1
	mx = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[106])))
	f4 = 81
	my = *(*int32)(unsafe.Add(a, uint32(mw)+uint32(_consts[105])))
	c7 = Fn1799(m, aZ, my)
	a = m.M
	if c7 == 0 {
		l = f4
		n = aZ
		goto e
	}
	mz = 0
	AH = m.G1
	AI = *(*int32)(unsafe.Add(a, uint32(AH)+uint32(_consts[7])))
	AJ = m.Env.PyDict_SetItem(m, AI, my, c7)
	a = m.M
	if AJ < mz {
		W = f4
		X = c7
		Y = aZ
		Z = mz
		goto i
	}
	mA = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < mA {
		goto by
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = mB
	if mB != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
by:
	c8 = Fn1799(m, aZ, mx)
	a = m.M
	if c8 == 0 {
		l = f4
		n = aZ
		goto e
	}
	mC = 0
	AK = m.G1
	AL = *(*int32)(unsafe.Add(a, uint32(AK)+uint32(_consts[7])))
	AM = m.Env.PyDict_SetItem(m, AL, mx, c8)
	a = m.M
	if AM < mC {
		x = f4
		y = c8
		z = aZ
		A = mC
		goto h
	}
	mD = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < mD {
		goto bz
	}
	mE = mD + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = mE
	if mE != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bz:
	mF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < mF {
		goto bA
	}
	mG = mF + -1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = mG
	if mG != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
bA:
	hu = m.G1
	AN = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = AN
	AO = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(hu)+uint32(_consts[110])))
	a0 = Fn1798(m, AP, b+48, 2)
	a = m.M
	if a0 == 0 {
		d = dI
		c = b
		e = 82
		goto a
	}
	mH = m.G1
	mI = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[109])))
	f5 = 82
	mJ = *(*int32)(unsafe.Add(a, uint32(mH)+uint32(_consts[108])))
	c9 = Fn1799(m, a0, mJ)
	a = m.M
	if c9 == 0 {
		l = f5
		n = a0
		goto e
	}
	mK = 0
	AQ = m.G1
	AR = *(*int32)(unsafe.Add(a, uint32(AQ)+uint32(_consts[7])))
	AS = m.Env.PyDict_SetItem(m, AR, mJ, c9)
	a = m.M
	if AS < mK {
		W = f5
		X = c9
		Y = a0
		Z = mK
		goto i
	}
	mL = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < mL {
		goto bB
	}
	mM = mL + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = mM
	if mM != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bB:
	da = Fn1799(m, a0, mI)
	a = m.M
	if da == 0 {
		l = f5
		n = a0
		goto e
	}
	mN = 0
	AT = m.G1
	AU = *(*int32)(unsafe.Add(a, uint32(AT)+uint32(_consts[7])))
	AV = m.Env.PyDict_SetItem(m, AU, mI, da)
	a = m.M
	if AV < mN {
		x = f5
		y = da
		z = a0
		A = mN
		goto h
	}
	mO = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < mO {
		goto bC
	}
	mP = mO + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = mP
	if mP != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
bC:
	mQ = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < mQ {
		goto bD
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(a0))) = mR
	if mR != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
bD:
	cs = m.G1
	RZ = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = RZ
	R0 = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R0
	AW = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = AW
	R1 = *(*int64)(unsafe.Add(a, uint32(cs)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = R1
	AX = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = AX
	AY = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = AY
	AZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[117])))
	db = Fn1798(m, AZ, b+48, 9)
	a = m.M
	if db == 0 {
		d = dI
		c = b
		e = 83
		goto a
	}
	dc = m.G1
	R2 = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[111])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R2
	R3 = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R3
	A0 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A0
	R4 = *(*int64)(unsafe.Add(a, uint32(dc)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = R4
	A1 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A1
	A2 = *(*int32)(unsafe.Add(a, uint32(dc)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A2
	hv = 0
dX:
	mS = *(*int32)(unsafe.Add(a, uint32(b+48+hv)))
	dd = Fn1799(m, db, mS)
	a = m.M
	if dd == 0 {
		goto a7
	}
	A3 = m.G1
	A4 = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[7])))
	A5 = m.Env.PyDict_SetItem(m, A4, mS, dd)
	a = m.M
	if A5 < 0 {
		goto a7
	}
	mT = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < mT {
		goto bE
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = mU
	if mU != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
bE:
	mV = hv + 4
	if mV != 36 {
		hv = mV
		goto dX
	}
	mW = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < mW {
		goto bF
	}
	mX = mW + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = mX
	if mX != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bF:
	mY = m.G1
	A6 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A6
	mZ = 1
	A7 = *(*int32)(unsafe.Add(a, uint32(mY)+uint32(_consts[119])))
	ct = Fn1798(m, A7, b+48, mZ)
	a = m.M
	if ct == 0 {
		d = mZ
		c = b
		e = 94
		goto a
	}
	m0 = 94
	A8 = m.G1
	m1 = *(*int32)(unsafe.Add(a, uint32(A8)+uint32(_consts[118])))
	de = Fn1799(m, ct, m1)
	a = m.M
	if de == 0 {
		l = m0
		n = ct
		goto e
	}
	m2 = 0
	A9 = m.G1
	Ba = *(*int32)(unsafe.Add(a, uint32(A9)+uint32(_consts[7])))
	Bb = m.Env.PyDict_SetItem(m, Ba, m1, de)
	a = m.M
	if Bb < m2 {
		x = m0
		y = de
		z = ct
		A = m2
		goto h
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < m3 {
		goto bG
	}
	m4 = m3 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = m4
	if m4 != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
bG:
	m5 = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < m5 {
		goto bH
	}
	m6 = m5 + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = m6
	if m6 != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
bH:
	m7 = m.G1
	Bc = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bc
	m8 = 1
	Bd = *(*int32)(unsafe.Add(a, uint32(m7)+uint32(_consts[121])))
	cu = Fn1798(m, Bd, b+48, m8)
	a = m.M
	if cu == 0 {
		d = m8
		c = b
		e = 95
		goto a
	}
	m9 = 95
	Be = m.G1
	na = *(*int32)(unsafe.Add(a, uint32(Be)+uint32(_consts[120])))
	df = Fn1799(m, cu, na)
	a = m.M
	if df == 0 {
		l = m9
		n = cu
		goto e
	}
	nb = 0
	Bf = m.G1
	Bg = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[7])))
	Bh = m.Env.PyDict_SetItem(m, Bg, na, df)
	a = m.M
	if Bh < nb {
		x = m9
		y = df
		z = cu
		A = nb
		goto h
	}
	nc = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < nc {
		goto bI
	}
	nd = nc + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = nd
	if nd != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
bI:
	ne = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ne {
		goto bJ
	}
	nf = ne + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = nf
	if nf != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
bJ:
	ng = m.G1
	Bi = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bi
	nh = 1
	Bj = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[122])))
	cv = Fn1798(m, Bj, b+48, nh)
	a = m.M
	if cv == 0 {
		d = nh
		c = b
		e = 96
		goto a
	}
	ni = 96
	Bk = m.G1
	Bl = *(*int32)(unsafe.Add(a, uint32(Bk)+uint32(_consts[83])))
	dg = Fn1799(m, cv, Bl)
	a = m.M
	if dg == 0 {
		l = ni
		n = cv
		goto e
	}
	nj = 0
	nk = m.G1
	Bm = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[7])))
	Bn = *(*int32)(unsafe.Add(a, uint32(nk)+uint32(_consts[123])))
	Bo = m.Env.PyDict_SetItem(m, Bm, Bn, dg)
	a = m.M
	if Bo < nj {
		x = ni
		y = dg
		z = cv
		A = nj
		goto h
	}
	nl = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < nl {
		goto bK
	}
	nm = nl + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = nm
	if nm != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
bK:
	nn = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < nn {
		goto bL
	}
	no = nn + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = no
	if no != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
bL:
	np = m.G1
	Bp = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bp
	f6 = 1
	Bq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[125])))
	cw = Fn1798(m, Bq, b+48, f6)
	a = m.M
	if cw == 0 {
		d = f6
		c = b
		e = 97
		goto a
	}
	nq = 97
	Br = m.G1
	nr = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[124])))
	dh = Fn1799(m, cw, nr)
	a = m.M
	if dh == 0 {
		l = nq
		n = cw
		goto e
	}
	ns = 0
	Bs = m.G1
	Bt = *(*int32)(unsafe.Add(a, uint32(Bs)+uint32(_consts[7])))
	Bu = m.Env.PyDict_SetItem(m, Bt, nr, dh)
	a = m.M
	if Bu < ns {
		x = nq
		y = dh
		z = cw
		A = ns
		goto h
	}
	nt = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < nt {
		goto bM
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = nu
	if nu != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
bM:
	nv = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < nv {
		goto bN
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = nw
	if nw != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
bN:
	dJ = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Bv
	R5 = *(*int64)(unsafe.Add(a, uint32(dJ)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = R5
	Bw = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Bw
	Bx = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Bx
	By = *(*int32)(unsafe.Add(a, uint32(dJ)+uint32(_consts[130])))
	C = Fn1798(m, By, b+48, 5)
	a = m.M
	if C == 0 {
		d = f6
		c = b
		e = 98
		goto a
	}
	dK = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[129])))
	ny = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[128])))
	nz = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[131])))
	nA = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[127])))
	a1 = 98
	nB = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[126])))
	di = Fn1799(m, C, nB)
	a = m.M
	if di == 0 {
		l = a1
		n = C
		goto e
	}
	nC = 0
	Bz = m.G1
	BA = *(*int32)(unsafe.Add(a, uint32(Bz)+uint32(_consts[7])))
	BB = m.Env.PyDict_SetItem(m, BA, nB, di)
	a = m.M
	if BB < nC {
		W = a1
		X = di
		Y = C
		Z = nC
		goto i
	}
	nD = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < nD {
		goto bO
	}
	nE = nD + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = nE
	if nE != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
bO:
	dj = Fn1799(m, C, nA)
	a = m.M
	if dj == 0 {
		l = a1
		n = C
		goto e
	}
	nF = 0
	BC = m.G1
	BD = *(*int32)(unsafe.Add(a, uint32(BC)+uint32(_consts[7])))
	BE = m.Env.PyDict_SetItem(m, BD, nA, dj)
	a = m.M
	if BE < nF {
		W = a1
		X = dj
		Y = C
		Z = nF
		goto i
	}
	nG = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < nG {
		goto bP
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = nH
	if nH != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
bP:
	dk = Fn1799(m, C, nz)
	a = m.M
	if dk == 0 {
		l = a1
		n = C
		goto e
	}
	nI = 0
	BF = m.G1
	BG = *(*int32)(unsafe.Add(a, uint32(BF)+uint32(_consts[7])))
	BH = m.Env.PyDict_SetItem(m, BG, nz, dk)
	a = m.M
	if BH < nI {
		W = a1
		X = dk
		Y = C
		Z = nI
		goto i
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < nJ {
		goto bQ
	}
	nK = nJ + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = nK
	if nK != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
bQ:
	dl = Fn1799(m, C, ny)
	a = m.M
	if dl == 0 {
		l = a1
		n = C
		goto e
	}
	nL = 0
	BI = m.G1
	BJ = *(*int32)(unsafe.Add(a, uint32(BI)+uint32(_consts[7])))
	BK = m.Env.PyDict_SetItem(m, BJ, ny, dl)
	a = m.M
	if BK < nL {
		W = a1
		X = dl
		Y = C
		Z = nL
		goto i
	}
	nM = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < nM {
		goto bR
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = nN
	if nN != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
bR:
	dm = Fn1799(m, C, nx)
	a = m.M
	if dm == 0 {
		l = a1
		n = C
		goto e
	}
	nO = 0
	BL = m.G1
	BM = *(*int32)(unsafe.Add(a, uint32(BL)+uint32(_consts[7])))
	BN = m.Env.PyDict_SetItem(m, BM, nx, dm)
	a = m.M
	if BN < nO {
		x = a1
		y = dm
		z = C
		A = nO
		goto h
	}
	nP = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < nP {
		goto bS
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = nQ
	if nQ != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
bS:
	nR = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < nR {
		goto bT
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = nS
	if nS != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
bT:
	hw = m.G1
	BO = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BO
	BP = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = BP
	BQ = *(*int32)(unsafe.Add(a, uint32(hw)+uint32(_consts[134])))
	a2 = Fn1798(m, BQ, b+48, 2)
	a = m.M
	if a2 == 0 {
		d = f6
		c = b
		e = 105
		goto a
	}
	nT = m.G1
	nU = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[133])))
	f7 = 105
	nV = *(*int32)(unsafe.Add(a, uint32(nT)+uint32(_consts[132])))
	dn = Fn1799(m, a2, nV)
	a = m.M
	if dn == 0 {
		l = f7
		n = a2
		goto e
	}
	nW = 0
	BR = m.G1
	BS = *(*int32)(unsafe.Add(a, uint32(BR)+uint32(_consts[7])))
	BT = m.Env.PyDict_SetItem(m, BS, nV, dn)
	a = m.M
	if BT < nW {
		W = f7
		X = dn
		Y = a2
		Z = nW
		goto i
	}
	nX = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < nX {
		goto bU
	}
	nY = nX + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = nY
	if nY != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
bU:
	do = Fn1799(m, a2, nU)
	a = m.M
	if do == 0 {
		l = f7
		n = a2
		goto e
	}
	nZ = 0
	BU = m.G1
	BV = *(*int32)(unsafe.Add(a, uint32(BU)+uint32(_consts[7])))
	BW = m.Env.PyDict_SetItem(m, BV, nU, do)
	a = m.M
	if BW < nZ {
		x = f7
		y = do
		z = a2
		A = nZ
		goto h
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < n0 {
		goto bV
	}
	n1 = n0 + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = n1
	if n1 != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
bV:
	n2 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < n2 {
		goto bW
	}
	n3 = n2 + -1
	*(*int32)(unsafe.Add(a, uint32(a2))) = n3
	if n3 != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
bW:
	n4 = m.G1
	BX = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = BX
	n5 = 1
	BY = *(*int32)(unsafe.Add(a, uint32(n4)+uint32(_consts[136])))
	cx = Fn1798(m, BY, b+48, n5)
	a = m.M
	if cx == 0 {
		d = n5
		c = b
		e = 106
		goto a
	}
	n6 = 106
	BZ = m.G1
	n7 = *(*int32)(unsafe.Add(a, uint32(BZ)+uint32(_consts[135])))
	dp = Fn1799(m, cx, n7)
	a = m.M
	if dp == 0 {
		iq = n6
		ir = cx
		goto E
	}
	n8 = 0
	B0 = m.G1
	B1 = *(*int32)(unsafe.Add(a, uint32(B0)+uint32(_consts[7])))
	B2 = m.Env.PyDict_SetItem(m, B1, n7, dp)
	a = m.M
	if B2 < n8 {
		x = n6
		y = dp
		z = cx
		A = n8
		goto h
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < n9 {
		goto bX
	}
	oa = n9 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = oa
	if oa != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
bX:
	ob = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < ob {
		goto bY
	}
	oc = ob + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = oc
	if oc != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
bY:
	od = m.G1
	B3 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B3
	oe = 1
	B4 = *(*int32)(unsafe.Add(a, uint32(od)+uint32(_consts[138])))
	cy = Fn1798(m, B4, b+48, oe)
	a = m.M
	if cy == 0 {
		d = oe
		c = b
		e = 107
		goto a
	}
	of = 107
	B5 = m.G1
	og = *(*int32)(unsafe.Add(a, uint32(B5)+uint32(_consts[137])))
	dq = Fn1799(m, cy, og)
	a = m.M
	if dq == 0 {
		iq = of
		ir = cy
		goto E
	}
	oh = 0
	B6 = m.G1
	B7 = *(*int32)(unsafe.Add(a, uint32(B6)+uint32(_consts[7])))
	B8 = m.Env.PyDict_SetItem(m, B7, og, dq)
	a = m.M
	if B8 < oh {
		x = of
		y = dq
		z = cy
		A = oh
		goto h
	}
	oi = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < oi {
		goto bZ
	}
	oj = oi + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = oj
	if oj != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
bZ:
	ok = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < ok {
		goto b0
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = ol
	if ol != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
b0:
	om = m.G1
	B9 = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B9
	k = 1
	Ca = *(*int32)(unsafe.Add(a, uint32(om)+uint32(_consts[140])))
	cz = Fn1798(m, Ca, b+48, k)
	a = m.M
	if cz == 0 {
		d = k
		c = b
		e = 108
		goto a
	}
	on = 108
	Cb = m.G1
	oo = *(*int32)(unsafe.Add(a, uint32(Cb)+uint32(_consts[139])))
	dr = Fn1799(m, cz, oo)
	a = m.M
	if dr == 0 {
		iq = on
		ir = cz
		goto E
	}
	op = 0
	Cc = m.G1
	Cd = *(*int32)(unsafe.Add(a, uint32(Cc)+uint32(_consts[7])))
	Ce = m.Env.PyDict_SetItem(m, Cd, oo, dr)
	a = m.M
	if Ce < op {
		x = on
		y = dr
		z = cz
		A = op
		goto h
	}
	oq = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < oq {
		goto b1
	}
	or = oq + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = or
	if or != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
b1:
	os = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < os {
		goto b2
	}
	ot = os + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = ot
	if ot != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
b2:
	hx = m.G1
	Cf = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[7])))
	Cg = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[141])))
	Ch = *(*int32)(unsafe.Add(a, uint32(hx)+uint32(_consts[64])))
	Ci = m.Env.PyDict_SetItem(m, Cf, Cg, Ch)
	a = m.M
	if !(0 <= Ci) {
		d = k
		c = b
		e = 110
		goto a
	}
	hy = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[7])))
	Ck = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[142])))
	Cl = *(*int32)(unsafe.Add(a, uint32(hy)+uint32(_consts[143])))
	Cm = m.Env.PyDict_SetItem(m, Cj, Ck, Cl)
	a = m.M
	if !(0 <= Cm) {
		d = k
		c = b
		e = 111
		goto a
	}
	hz = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[7])))
	Co = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[144])))
	Cp = *(*int32)(unsafe.Add(a, uint32(hz)+uint32(_consts[145])))
	Cq = m.Env.PyDict_SetItem(m, Cn, Co, Cp)
	a = m.M
	if !(0 <= Cq) {
		d = k
		c = b
		e = 113
		goto a
	}
	hA = m.G1
	Cr = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[7])))
	Cs = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[146])))
	Ct = *(*int32)(unsafe.Add(a, uint32(hA)+uint32(_consts[147])))
	Cu = m.Env.PyDict_SetItem(m, Cr, Cs, Ct)
	a = m.M
	if !(0 <= Cu) {
		d = k
		c = b
		e = 118
		goto a
	}
	a4 = m.Env.PyDict_New(m)
	a = m.M
	if a4 == 0 {
		d = k
		c = b
		e = 128
		goto a
	}
	ou = 0
	ov = 128
	ow = m.G1
	Cv = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[148])))
	Cw = *(*int32)(unsafe.Add(a, uint32(ow)+uint32(_consts[149])))
	Cx = m.Env.PyDict_SetItem(m, a4, Cv, Cw)
	a = m.M
	if Cx < ou {
		ar = ov
		as = a4
		at = ou
		goto j
	}
	f8 = 0
	dL = m.G1
	Cy = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[150])))
	Cz = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[151])))
	CA = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[7])))
	CB = *(*int32)(unsafe.Add(a, uint32(dL)+uint32(_consts[152])))
	bn = Fn1800(m, dL+656512, f8, Cy, f8, Cz, CA, CB)
	a = m.M
	if bn == f8 {
		ba = ov
		bb = a4
		bc = f8
		goto l
	}
	CC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bn)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bn)+76)) = a4
	dM = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < dM {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dM + 1
	if dM == 1073741823 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = dM
	if dM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, a4)
	a = m.M
H:
	ox = 0
	oy = m.G1
	CD = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[7])))
	CE = *(*int32)(unsafe.Add(a, uint32(oy)+uint32(_consts[150])))
	CF = m.Env.PyDict_SetItem(m, CD, CE, bn)
	a = m.M
	if !(ox <= CF) {
		u = 128
		v = bn
		w = ox
		goto g
	}
	oz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < oz {
		goto b3
	}
	oA = oz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = oA
	if oA != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
b3:
	au = m.Env.PyDict_New(m)
	a = m.M
	if au == 0 {
		d = k
		c = b
		e = 154
		goto a
	}
	oB = 0
	hB = 154
	oC = m.G1
	CG = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[153])))
	CH = *(*int32)(unsafe.Add(a, uint32(oC)+uint32(_consts[154])))
	CI = m.Env.PyDict_SetItem(m, au, CG, CH)
	a = m.M
	if CI < oB {
		u = hB
		v = au
		w = oB
		goto g
	}
	oD = 0
	oE = m.G1
	CJ = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[148])))
	CK = *(*int32)(unsafe.Add(a, uint32(oE)+uint32(_consts[155])))
	CL = m.Env.PyDict_SetItem(m, au, CJ, CK)
	a = m.M
	if CL < oD {
		u = hB
		v = au
		w = oD
		goto g
	}
	f9 = 0
	dN = m.G1
	CM = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[156])))
	CN = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[151])))
	CO = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[7])))
	CP = *(*int32)(unsafe.Add(a, uint32(dN)+uint32(_consts[157])))
	bo = Fn1800(m, dN+656528, f9, CM, f9, CN, CO, CP)
	a = m.M
	if bo == f9 {
		u = hB
		v = au
		w = f9
		goto g
	}
	CQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bo)+76)) = au
	dO = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < dO {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO + 1
	if dO == 1073741823 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = dO
	if dO != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, au)
	a = m.M
I:
	oF = 0
	oG = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[7])))
	CS = *(*int32)(unsafe.Add(a, uint32(oG)+uint32(_consts[156])))
	CT = m.Env.PyDict_SetItem(m, CR, CS, bo)
	a = m.M
	if !(oF <= CT) {
		bd = 154
		be = bo
		bf = 0
		bg = oF
		goto n
	}
	oH = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < oH {
		goto b4
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = oI
	if oI != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
b4:
	ab = m.Env.PyDict_New(m)
	a = m.M
	if ab == 0 {
		d = k
		c = b
		e = 165
		goto a
	}
	oJ = 0
	ga = 165
	oK = m.G1
	CU = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[158])))
	CV = *(*int32)(unsafe.Add(a, uint32(oK)+uint32(_consts[159])))
	CW = m.Env.PyDict_SetItem(m, ab, CU, CV)
	a = m.M
	if CW < oJ {
		ar = ga
		as = ab
		at = oJ
		goto j
	}
	oL = 0
	oM = m.G1
	CX = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[153])))
	CY = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[154])))
	CZ = m.Env.PyDict_SetItem(m, ab, CX, CY)
	a = m.M
	if CZ < oL {
		ar = ga
		as = ab
		at = oL
		goto j
	}
	oN = 0
	oO = m.G1
	C0 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[148])))
	C1 = *(*int32)(unsafe.Add(a, uint32(oO)+uint32(_consts[159])))
	C2 = m.Env.PyDict_SetItem(m, ab, C0, C1)
	a = m.M
	if C2 < oN {
		ar = ga
		as = ab
		at = oN
		goto j
	}
	gb = 0
	dP = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[160])))
	C4 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[151])))
	C5 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[7])))
	C6 = *(*int32)(unsafe.Add(a, uint32(dP)+uint32(_consts[161])))
	bp = Fn1800(m, dP+656544, gb, C3, gb, C4, C5, C6)
	a = m.M
	if bp == gb {
		ba = ga
		bb = ab
		bc = gb
		goto l
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bp)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bp)+76)) = ab
	dQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < dQ {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ + 1
	if dQ == 1073741823 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = dQ
	if dQ != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
J:
	oP = 0
	oQ = m.G1
	C8 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[7])))
	C9 = *(*int32)(unsafe.Add(a, uint32(oQ)+uint32(_consts[160])))
	Da = m.Env.PyDict_SetItem(m, C8, C9, bp)
	a = m.M
	if !(oP <= Da) {
		u = 165
		v = bp
		w = oP
		goto g
	}
	oR = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < oR {
		goto b5
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = oS
	if oS != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
b5:
	ac = m.Env.PyDict_New(m)
	a = m.M
	if ac == 0 {
		d = k
		c = b
		e = 171
		goto a
	}
	oT = 0
	gc = 171
	oU = m.G1
	Db = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[158])))
	Dc = *(*int32)(unsafe.Add(a, uint32(oU)+uint32(_consts[162])))
	Dd = m.Env.PyDict_SetItem(m, ac, Db, Dc)
	a = m.M
	if Dd < oT {
		u = gc
		v = ac
		w = oT
		goto g
	}
	oV = 0
	oW = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[163])))
	Df = *(*int32)(unsafe.Add(a, uint32(oW)+uint32(_consts[164])))
	Dg = m.Env.PyDict_SetItem(m, ac, De, Df)
	a = m.M
	if Dg < oV {
		u = gc
		v = ac
		w = oV
		goto g
	}
	oX = 0
	oY = m.G1
	Dh = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[148])))
	Di = *(*int32)(unsafe.Add(a, uint32(oY)+uint32(_consts[91])))
	Dj = m.Env.PyDict_SetItem(m, ac, Dh, Di)
	a = m.M
	if Dj < oX {
		u = gc
		v = ac
		w = oX
		goto g
	}
	gd = 0
	dR = m.G1
	Dk = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[165])))
	Dl = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[151])))
	Dm = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[7])))
	Dn = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[166])))
	bq = Fn1800(m, dR+656560, gd, Dk, gd, Dl, Dm, Dn)
	a = m.M
	if bq == gd {
		u = gc
		v = ac
		w = gd
		goto g
	}
	Do = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bq)+76)) = ac
	dS = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < dS {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS + 1
	if dS == 1073741823 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = dS
	if dS != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
K:
	oZ = 0
	o0 = m.G1
	Dp = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[7])))
	Dq = *(*int32)(unsafe.Add(a, uint32(o0)+uint32(_consts[165])))
	Dr = m.Env.PyDict_SetItem(m, Dp, Dq, bq)
	a = m.M
	if !(oZ <= Dr) {
		bd = 171
		be = bq
		bf = 0
		bg = oZ
		goto n
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < o1 {
		goto b6
	}
	o2 = o1 + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = o2
	if o2 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
b6:
	av = m.Env.PyDict_New(m)
	a = m.M
	if av == 0 {
		d = k
		c = b
		e = 198
		goto a
	}
	o3 = 0
	hC = 198
	o4 = m.G1
	Ds = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[167])))
	Dt = *(*int32)(unsafe.Add(a, uint32(o4)+uint32(_consts[91])))
	Du = m.Env.PyDict_SetItem(m, av, Ds, Dt)
	a = m.M
	if Du < o3 {
		ar = hC
		as = av
		at = o3
		goto j
	}
	o5 = 0
	o6 = m.G1
	Dv = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[148])))
	Dw = *(*int32)(unsafe.Add(a, uint32(o6)+uint32(_consts[168])))
	Dx = m.Env.PyDict_SetItem(m, av, Dv, Dw)
	a = m.M
	if Dx < o5 {
		ar = hC
		as = av
		at = o5
		goto j
	}
	ge = 0
	dT = m.G1
	Dy = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[169])))
	Dz = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[151])))
	DA = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[7])))
	DB = *(*int32)(unsafe.Add(a, uint32(dT)+uint32(_consts[170])))
	br = Fn1800(m, dT+656576, ge, Dy, ge, Dz, DA, DB)
	a = m.M
	if br == ge {
		ba = hC
		bb = av
		bc = ge
		goto l
	}
	DC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, br)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(br)+76)) = av
	dU = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < dU {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dU + 1
	if dU == 1073741823 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = dU
	if dU != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, av)
	a = m.M
L:
	o7 = 0
	o8 = m.G1
	DD = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[7])))
	DE = *(*int32)(unsafe.Add(a, uint32(o8)+uint32(_consts[169])))
	DF = m.Env.PyDict_SetItem(m, DD, DE, br)
	a = m.M
	if !(o7 <= DF) {
		u = 198
		v = br
		w = o7
		goto g
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < o9 {
		goto b7
	}
	pa = o9 + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = pa
	if pa != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
b7:
	aw = m.Env.PyDict_New(m)
	a = m.M
	if aw == 0 {
		d = k
		c = b
		e = 208
		goto a
	}
	pb = 0
	hD = 208
	pc = m.G1
	DG = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[153])))
	DH = *(*int32)(unsafe.Add(a, uint32(pc)+uint32(_consts[154])))
	DI = m.Env.PyDict_SetItem(m, aw, DG, DH)
	a = m.M
	if DI < pb {
		u = hD
		v = aw
		w = pb
		goto g
	}
	pd = 0
	pe = m.G1
	DJ = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[148])))
	DK = *(*int32)(unsafe.Add(a, uint32(pe)+uint32(_consts[171])))
	DL = m.Env.PyDict_SetItem(m, aw, DJ, DK)
	a = m.M
	if DL < pd {
		u = hD
		v = aw
		w = pd
		goto g
	}
	gf = 0
	dV = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[172])))
	DN = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[151])))
	DO = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[7])))
	DP = *(*int32)(unsafe.Add(a, uint32(dV)+uint32(_consts[173])))
	bs = Fn1800(m, dV+656592, gf, DM, gf, DN, DO, DP)
	a = m.M
	if bs == gf {
		u = hD
		v = aw
		w = gf
		goto g
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bs)+76)) = aw
	dW = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < dW {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dW + 1
	if dW == 1073741823 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aw))) = dW
	if dW != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, aw)
	a = m.M
M:
	pf = 0
	pg = m.G1
	DR = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[7])))
	DS = *(*int32)(unsafe.Add(a, uint32(pg)+uint32(_consts[172])))
	DT = m.Env.PyDict_SetItem(m, DR, DS, bs)
	a = m.M
	if !(pf <= DT) {
		bd = 208
		be = bs
		bf = 0
		bg = pf
		goto n
	}
	ph = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ph {
		goto b8
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = pi
	if pi != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
b8:
	ax = m.Env.PyDict_New(m)
	a = m.M
	if ax == 0 {
		d = k
		c = b
		e = 218
		goto a
	}
	pj = 0
	hE = 218
	pk = m.G1
	DU = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[174])))
	DV = *(*int32)(unsafe.Add(a, uint32(pk)+uint32(_consts[65])))
	DW = m.Env.PyDict_SetItem(m, ax, DU, DV)
	a = m.M
	if DW < pj {
		ar = hE
		as = ax
		at = pj
		goto j
	}
	pl = 0
	pm = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[148])))
	DY = *(*int32)(unsafe.Add(a, uint32(pm)+uint32(_consts[171])))
	DZ = m.Env.PyDict_SetItem(m, ax, DX, DY)
	a = m.M
	if DZ < pl {
		ar = hE
		as = ax
		at = pl
		goto j
	}
	gg = 0
	dX = m.G1
	D0 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[175])))
	D1 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[151])))
	D2 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[7])))
	D3 = *(*int32)(unsafe.Add(a, uint32(dX)+uint32(_consts[176])))
	bt = Fn1800(m, dX+656608, gg, D0, gg, D1, D2, D3)
	a = m.M
	if bt == gg {
		ba = hE
		bb = ax
		bc = gg
		goto l
	}
	D4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bt)+76)) = ax
	dY = *(*int32)(unsafe.Add(a, uint32(ax)))
	if 1073741823 < dY {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY + 1
	if dY == 1073741823 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = dY
	if dY != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, ax)
	a = m.M
N:
	pn = 0
	po = m.G1
	D5 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[7])))
	D6 = *(*int32)(unsafe.Add(a, uint32(po)+uint32(_consts[175])))
	D7 = m.Env.PyDict_SetItem(m, D5, D6, bt)
	a = m.M
	if !(pn <= D7) {
		u = 218
		v = bt
		w = pn
		goto g
	}
	pp = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < pp {
		goto b9
	}
	pq = pp + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = pq
	if pq != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
b9:
	ay = m.Env.PyDict_New(m)
	a = m.M
	if ay == 0 {
		d = k
		c = b
		e = 227
		goto a
	}
	pr = 0
	hF = 227
	ps = m.G1
	D8 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[177])))
	D9 = *(*int32)(unsafe.Add(a, uint32(ps)+uint32(_consts[178])))
	Ea = m.Env.PyDict_SetItem(m, ay, D8, D9)
	a = m.M
	if Ea < pr {
		u = hF
		v = ay
		w = pr
		goto g
	}
	pt = 0
	pu = m.G1
	Eb = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[148])))
	Ec = *(*int32)(unsafe.Add(a, uint32(pu)+uint32(_consts[168])))
	Ed = m.Env.PyDict_SetItem(m, ay, Eb, Ec)
	a = m.M
	if Ed < pt {
		u = hF
		v = ay
		w = pt
		goto g
	}
	gh = 0
	dZ = m.G1
	Ee = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[179])))
	Ef = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[151])))
	Eg = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[7])))
	Eh = *(*int32)(unsafe.Add(a, uint32(dZ)+uint32(_consts[180])))
	bu = Fn1800(m, dZ+656624, gh, Ee, gh, Ef, Eg, Eh)
	a = m.M
	if bu == gh {
		u = hF
		v = ay
		w = gh
		goto g
	}
	Ei = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bu)+76)) = ay
	d0 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < d0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d0 + 1
	if d0 == 1073741823 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ay))) = d0
	if d0 != 0 {
		goto O
	}
	m.Env.X_Py_Dealloc(m, ay)
	a = m.M
O:
	pv = 0
	pw = m.G1
	Ej = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[7])))
	Ek = *(*int32)(unsafe.Add(a, uint32(pw)+uint32(_consts[179])))
	El = m.Env.PyDict_SetItem(m, Ej, Ek, bu)
	a = m.M
	if !(pv <= El) {
		bd = 227
		be = bu
		bf = 0
		bg = pv
		goto n
	}
	px = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < px {
		goto ca
	}
	py = px + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = py
	if py != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
ca:
	az = m.Env.PyDict_New(m)
	a = m.M
	if az == 0 {
		d = k
		c = b
		e = 237
		goto a
	}
	pz = 0
	hG = 237
	pA = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[167])))
	En = *(*int32)(unsafe.Add(a, uint32(pA)+uint32(_consts[91])))
	Eo = m.Env.PyDict_SetItem(m, az, Em, En)
	a = m.M
	if Eo < pz {
		ar = hG
		as = az
		at = pz
		goto j
	}
	pB = 0
	pC = m.G1
	Ep = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[148])))
	Eq = *(*int32)(unsafe.Add(a, uint32(pC)+uint32(_consts[168])))
	Er = m.Env.PyDict_SetItem(m, az, Ep, Eq)
	a = m.M
	if Er < pB {
		ar = hG
		as = az
		at = pB
		goto j
	}
	gi = 0
	d1 = m.G1
	Es = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[181])))
	Et = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[151])))
	Eu = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[7])))
	Ev = *(*int32)(unsafe.Add(a, uint32(d1)+uint32(_consts[182])))
	bv = Fn1800(m, d1+656640, gi, Es, gi, Et, Eu, Ev)
	a = m.M
	if bv == gi {
		ba = hG
		bb = az
		bc = gi
		goto l
	}
	Ew = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bv)+76)) = az
	d2 = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < d2 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d2 + 1
	if d2 == 1073741823 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(az))) = d2
	if d2 != 0 {
		goto P
	}
	m.Env.X_Py_Dealloc(m, az)
	a = m.M
P:
	pD = 0
	pE = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[7])))
	Ey = *(*int32)(unsafe.Add(a, uint32(pE)+uint32(_consts[181])))
	Ez = m.Env.PyDict_SetItem(m, Ex, Ey, bv)
	a = m.M
	if !(pD <= Ez) {
		u = 237
		v = bv
		w = pD
		goto g
	}
	pF = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pF {
		goto cb
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pG
	if pG != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
cb:
	aA = m.Env.PyDict_New(m)
	a = m.M
	if aA == 0 {
		d = k
		c = b
		e = 266
		goto a
	}
	pH = 0
	hH = 266
	pI = m.G1
	EA = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[183])))
	EB = *(*int32)(unsafe.Add(a, uint32(pI)+uint32(_consts[184])))
	EC = m.Env.PyDict_SetItem(m, aA, EA, EB)
	a = m.M
	if EC < pH {
		u = hH
		v = aA
		w = pH
		goto g
	}
	pJ = 0
	pK = m.G1
	ED = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[148])))
	EE = *(*int32)(unsafe.Add(a, uint32(pK)+uint32(_consts[185])))
	EF = m.Env.PyDict_SetItem(m, aA, ED, EE)
	a = m.M
	if EF < pJ {
		u = hH
		v = aA
		w = pJ
		goto g
	}
	gj = 0
	d3 = m.G1
	EG = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[186])))
	EH = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[151])))
	EI = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[7])))
	EJ = *(*int32)(unsafe.Add(a, uint32(d3)+uint32(_consts[187])))
	bw = Fn1800(m, d3+656656, gj, EG, gj, EH, EI, EJ)
	a = m.M
	if bw == gj {
		u = hH
		v = aA
		w = gj
		goto g
	}
	EK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bw)+76)) = aA
	d4 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < d4 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4 + 1
	if d4 == 1073741823 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = d4
	if d4 != 0 {
		goto Q
	}
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
Q:
	pL = 0
	pM = m.G1
	EL = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[7])))
	EM = *(*int32)(unsafe.Add(a, uint32(pM)+uint32(_consts[186])))
	EN = m.Env.PyDict_SetItem(m, EL, EM, bw)
	a = m.M
	if !(pL <= EN) {
		bd = 266
		be = bw
		bf = 0
		bg = pL
		goto n
	}
	pN = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pN {
		goto cc
	}
	pO = pN + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = pO
	if pO != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
cc:
	aB = m.Env.PyDict_New(m)
	a = m.M
	if aB == 0 {
		d = k
		c = b
		e = 281
		goto a
	}
	pP = 0
	hI = 281
	pQ = m.G1
	EO = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[183])))
	EP = *(*int32)(unsafe.Add(a, uint32(pQ)+uint32(_consts[184])))
	EQ = m.Env.PyDict_SetItem(m, aB, EO, EP)
	a = m.M
	if EQ < pP {
		ar = hI
		as = aB
		at = pP
		goto j
	}
	pR = 0
	pS = m.G1
	ER = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[148])))
	ES = *(*int32)(unsafe.Add(a, uint32(pS)+uint32(_consts[185])))
	ET = m.Env.PyDict_SetItem(m, aB, ER, ES)
	a = m.M
	if ET < pR {
		ar = hI
		as = aB
		at = pR
		goto j
	}
	gk = 0
	d5 = m.G1
	EU = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[188])))
	EV = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[151])))
	EW = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[7])))
	EX = *(*int32)(unsafe.Add(a, uint32(d5)+uint32(_consts[189])))
	bx = Fn1800(m, d5+656672, gk, EU, gk, EV, EW, EX)
	a = m.M
	if bx == gk {
		ba = hI
		bb = aB
		bc = gk
		goto l
	}
	EY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bx)+76)) = aB
	d6 = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < d6 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6 + 1
	if d6 == 1073741823 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = d6
	if d6 != 0 {
		goto R
	}
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
R:
	pT = 0
	pU = m.G1
	EZ = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[7])))
	E0 = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[188])))
	E1 = m.Env.PyDict_SetItem(m, EZ, E0, bx)
	a = m.M
	if !(pT <= E1) {
		u = 281
		v = bx
		w = pT
		goto g
	}
	pV = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pV {
		goto cd
	}
	pW = pV + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = pW
	if pW != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
cd:
	ad = m.Env.PyDict_New(m)
	a = m.M
	if ad == 0 {
		d = k
		c = b
		e = 298
		goto a
	}
	pX = 0
	gl = 298
	pY = m.G1
	E2 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[153])))
	E3 = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[154])))
	E4 = m.Env.PyDict_SetItem(m, ad, E2, E3)
	a = m.M
	if E4 < pX {
		u = gl
		v = ad
		w = pX
		goto g
	}
	pZ = 0
	p0 = m.G1
	E5 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[190])))
	E6 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[191])))
	E7 = m.Env.PyDict_SetItem(m, ad, E5, E6)
	a = m.M
	if E7 < pZ {
		u = gl
		v = ad
		w = pZ
		goto g
	}
	p1 = 0
	p2 = m.G1
	E8 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[148])))
	E9 = *(*int32)(unsafe.Add(a, uint32(p2)+uint32(_consts[154])))
	Fa = m.Env.PyDict_SetItem(m, ad, E8, E9)
	a = m.M
	if Fa < p1 {
		u = gl
		v = ad
		w = p1
		goto g
	}
	hJ = 0
	d7 = m.G1
	Fb = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[192])))
	Fc = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[151])))
	Fd = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[7])))
	Fe = *(*int32)(unsafe.Add(a, uint32(d7)+uint32(_consts[193])))
	by = Fn1800(m, d7+656688, hJ, Fb, hJ, Fc, Fd, Fe)
	a = m.M
	if by == 0 {
		p3 = 0
		vs = gl
		vt = ad
		vu = p3
		vv = p3
		vw = hJ
		goto a4
	}
	Ff = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, by)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(by)+76)) = ad
	d8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < d8 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8 + 1
	if d8 == 1073741823 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = d8
	if d8 != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
S:
	p4 = 0
	p5 = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[7])))
	Fh = *(*int32)(unsafe.Add(a, uint32(p5)+uint32(_consts[192])))
	Fi = m.Env.PyDict_SetItem(m, Fg, Fh, by)
	a = m.M
	if !(p4 <= Fi) {
		bd = 298
		be = by
		bf = 0
		bg = p4
		goto n
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < p6 {
		goto ce
	}
	p7 = p6 + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = p7
	if p7 != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
ce:
	aC = m.Env.PyDict_New(m)
	a = m.M
	if aC == 0 {
		d = k
		c = b
		e = 307
		goto a
	}
	p8 = 0
	hK = 307
	p9 = m.G1
	Fj = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[183])))
	Fk = *(*int32)(unsafe.Add(a, uint32(p9)+uint32(_consts[184])))
	Fl = m.Env.PyDict_SetItem(m, aC, Fj, Fk)
	a = m.M
	if Fl < p8 {
		ba = hK
		bb = aC
		bc = p8
		goto l
	}
	qa = 0
	qb = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[148])))
	Fn = *(*int32)(unsafe.Add(a, uint32(qb)+uint32(_consts[154])))
	Fo = m.Env.PyDict_SetItem(m, aC, Fm, Fn)
	a = m.M
	if Fo < qa {
		ba = hK
		bb = aC
		bc = qa
		goto l
	}
	gm = 0
	d9 = m.G1
	Fp = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[194])))
	Fq = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[151])))
	Fr = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[7])))
	Fs = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[195])))
	bz = Fn1800(m, d9+656704, gm, Fp, gm, Fq, Fr, Fs)
	a = m.M
	if bz == gm {
		ba = hK
		bb = aC
		bc = gm
		goto l
	}
	Ft = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bz)+76)) = aC
	ea = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < ea {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea + 1
	if ea == 1073741823 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aC))) = ea
	if ea != 0 {
		goto T
	}
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
T:
	hL = 0
	qc = m.G1
	Fu = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[7])))
	Fv = *(*int32)(unsafe.Add(a, uint32(qc)+uint32(_consts[194])))
	Fw = m.Env.PyDict_SetItem(m, Fu, Fv, bz)
	a = m.M
	if !(hL <= Fw) {
		u = 307
		v = bz
		w = hL
		goto g
	}
	qd = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < qd {
		goto cf
	}
	qe = qd + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = qe
	if qe != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
cf:
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[34])))
	ao = Fn1801(m, Fy)
	a = m.M
	if ao == 0 {
		d = k
		c = b
		e = 320
		goto a
	}
	Fz = m.G1
	FA = *(*int32)(unsafe.Add(a, uint32(Fz)+uint32(_consts[196])))
	aD = Fn1801(m, FA)
	a = m.M
	if aD == 0 {
		u = 321
		v = ao
		w = hL
		goto g
	}
	gn = 0
	FB = m.G1
	FC = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[33])))
	aE = Fn1801(m, FC)
	a = m.M
	if aE == 0 {
		is = 322
		it = ao
		iu = aD
		iv = 0
		iw = gn
		goto D
	}
	FD = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(FD)+uint32(_consts[37])))
	aF = Fn1801(m, FE)
	a = m.M
	if aF == 0 {
		hM = 0
		b7 = 323
		b8 = ao
		b9 = aE
		bh = aD
		ca = hM
		cb = hM
		cc = gn
		cd = hM
		goto r
	}
	FF = m.G1
	FG = *(*int32)(unsafe.Add(a, uint32(FF)+uint32(_consts[197])))
	aG = Fn1801(m, FG)
	a = m.M
	if aG == 0 {
		qf = 0
		b7 = 324
		b8 = ao
		b9 = aE
		bh = aD
		ca = aF
		cb = qf
		cc = gn
		cd = qf
		goto r
	}
	FH = m.G1
	FI = *(*int32)(unsafe.Add(a, uint32(FH)+uint32(_consts[36])))
	aH = Fn1801(m, FI)
	a = m.M
	if aH == 0 {
		b7 = 325
		b8 = ao
		b9 = aE
		bh = aD
		ca = aF
		cb = 0
		cc = gn
		cd = aG
		goto r
	}
	qg = 320
	F = m.Env.PySet_New(m, int32(0))
	a = m.M
	if F == 0 {
		b7 = qg
		b8 = ao
		b9 = aE
		bh = aD
		ca = aF
		cb = 0
		cc = aH
		cd = aG
		goto r
	}
	FJ = m.Env.PySet_Add(m, F, ao)
	a = m.M
	if FJ < 0 {
		vp = ao
		goto a5
	}
	qh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < qh {
		goto cg
	}
	qi = qh + -1
	*(*int32)(unsafe.Add(a, uint32(ao))) = qi
	if qi != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, ao)
	a = m.M
cg:
	qj = 0
	FK = m.Env.PySet_Add(m, F, aD)
	a = m.M
	if FK < qj {
		vp = qj
		goto a5
	}
	qk = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < qk {
		goto ch
	}
	ql = qk + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = ql
	if ql != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ch:
	FL = m.Env.PySet_Add(m, F, aE)
	a = m.M
	if !(0 <= FL) {
		gI = b
		gJ = 320
		gK = aE
		gL = aF
		gM = F
		gN = aH
		gO = aG
		goto dN
	}
	qm = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < qm {
		goto ci
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(aE))) = qn
	if qn != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
ci:
	FM = m.Env.PySet_Add(m, F, aF)
	a = m.M
	if !(0 <= FM) {
		gP = b
		gQ = 320
		gR = aF
		gS = F
		gT = aH
		gU = aG
		goto dO
	}
	qo = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < qo {
		goto cj
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(aF))) = qp
	if qp != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, aF)
	a = m.M
cj:
	FN = m.Env.PySet_Add(m, F, aG)
	a = m.M
	if !(0 <= FN) {
		p = b
		q = 320
		r = F
		s = aH
		t = aG
		goto f
	}
	qq = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < qq {
		goto ck
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(aG))) = qr
	if qr != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
ck:
	FO = m.Env.PySet_Add(m, F, aH)
	a = m.M
	if !(0 <= FO) {
		aT = b
		aU = 320
		aV = F
		aW = aH
		goto o
	}
	qs = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < qs {
		goto cl
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(aH))) = qt
	if qt != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
cl:
	qu = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[7])))
	FQ = *(*int32)(unsafe.Add(a, uint32(qu)+uint32(_consts[198])))
	FR = m.Env.PyDict_SetItem(m, FP, FQ, F)
	a = m.M
	if !(0 <= FR) {
		f = b
		g = 319
		h = F
		goto b
	}
	qv = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < qv {
		goto cm
	}
	qw = qv + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = qw
	if qw != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
cm:
	aI = m.Env.PyDict_New(m)
	a = m.M
	if aI == 0 {
		d = k
		c = b
		e = 329
		goto a
	}
	hN = 329
	qx = m.G1
	FS = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[153])))
	FT = *(*int32)(unsafe.Add(a, uint32(qx)+uint32(_consts[154])))
	FU = m.Env.PyDict_SetItem(m, aI, FS, FT)
	a = m.M
	if FU < 0 {
		f = b
		g = hN
		h = aI
		goto b
	}
	qy = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[148])))
	FW = *(*int32)(unsafe.Add(a, uint32(qy)+uint32(_consts[199])))
	FX = m.Env.PyDict_SetItem(m, aI, FV, FW)
	a = m.M
	if FX < 0 {
		f = b
		g = hN
		h = aI
		goto b
	}
	eb = m.G1
	hO = 0
	FY = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[200])))
	FZ = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[151])))
	F0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[7])))
	F1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[201])))
	bA = Fn1800(m, eb+656720, hO, FY, hO, FZ, F0, F1)
	a = m.M
	if bA == hO {
		f = b
		g = hN
		h = aI
		goto b
	}
	F2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bA)+76)) = aI
	ec = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < ec {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec + 1
	if ec == 1073741823 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = ec
	if ec != 0 {
		goto U
	}
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
U:
	qz = m.G1
	F3 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[7])))
	F4 = *(*int32)(unsafe.Add(a, uint32(qz)+uint32(_consts[200])))
	F5 = m.Env.PyDict_SetItem(m, F3, F4, bA)
	a = m.M
	if !(0 <= F5) {
		aT = b
		aU = 329
		aV = 0
		aW = bA
		goto o
	}
	qA = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < qA {
		goto cn
	}
	qB = qA + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = qB
	if qB != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
cn:
	qC = 345
	F6 = m.G1
	F7 = *(*int32)(unsafe.Add(a, uint32(F6)+uint32(_consts[59])))
	ed = Fn1801(m, F7)
	a = m.M
	if ed == 0 {
		d = k
		c = b
		e = qC
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ds = Fn1802(m, ed, b+52, -2147483648, 0)
	a = m.M
	qD = *(*int32)(unsafe.Add(a, uint32(ed)))
	if 1073741823 < qD {
		goto co
	}
	qE = qD + -1
	*(*int32)(unsafe.Add(a, uint32(ed))) = qE
	if qE != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, ed)
	a = m.M
co:
	if ds == 0 {
		d = k
		c = b
		e = qC
		goto a
	}
	qF = m.G1
	F8 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[7])))
	F9 = *(*int32)(unsafe.Add(a, uint32(qF)+uint32(_consts[202])))
	Ga = m.Env.PyDict_SetItem(m, F8, F9, ds)
	a = m.M
	if !(0 <= Ga) {
		aT = b
		aU = 343
		aV = 0
		aW = ds
		goto o
	}
	qG = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < qG {
		goto cp
	}
	qH = qG + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = qH
	if qH != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cp:
	a5 = m.Env.PyDict_New(m)
	a = m.M
	if a5 == 0 {
		d = k
		c = b
		e = 348
		goto a
	}
	qI = m.G1
	Gb = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[183])))
	Gc = *(*int32)(unsafe.Add(a, uint32(qI)+uint32(_consts[184])))
	Gd = m.Env.PyDict_SetItem(m, a5, Gb, Gc)
	a = m.M
	if Gd < 0 {
		goto F
	}
	qJ = m.G1
	Ge = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[148])))
	Gf = *(*int32)(unsafe.Add(a, uint32(qJ)+uint32(_consts[184])))
	Gg = m.Env.PyDict_SetItem(m, a5, Ge, Gf)
	a = m.M
	if Gg < 0 {
		goto F
	}
	ee = m.G1
	hP = 0
	Gh = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[203])))
	Gi = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[151])))
	Gj = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[7])))
	Gk = *(*int32)(unsafe.Add(a, uint32(ee)+uint32(_consts[204])))
	bB = Fn1800(m, ee+656736, hP, Gh, hP, Gi, Gj, Gk)
	a = m.M
	if bB == hP {
		goto F
	}
	Gl = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bB)+76)) = a5
	ef = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < ef {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef + 1
	if ef == 1073741823 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5))) = ef
	if ef != 0 {
		goto V
	}
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
V:
	qK = 0
	qL = m.G1
	Gm = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[7])))
	Gn = *(*int32)(unsafe.Add(a, uint32(qL)+uint32(_consts[203])))
	Go = m.Env.PyDict_SetItem(m, Gm, Gn, bB)
	a = m.M
	if !(qK <= Go) {
		p = b
		q = 348
		r = 0
		s = qK
		t = bB
		goto f
	}
	qM = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < qM {
		goto cq
	}
	qN = qM + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = qN
	if qN != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
cq:
	N = m.Env.PyDict_New(m)
	a = m.M
	if N == 0 {
		d = k
		c = b
		e = 368
		goto a
	}
	eg = 368
	qO = m.G1
	Gp = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[183])))
	Gq = *(*int32)(unsafe.Add(a, uint32(qO)+uint32(_consts[184])))
	Gr = m.Env.PyDict_SetItem(m, N, Gp, Gq)
	a = m.M
	if Gr < 0 {
		i = eg
		j = N
		goto c
	}
	qP = m.G1
	Gs = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[205])))
	Gt = *(*int32)(unsafe.Add(a, uint32(qP)+uint32(_consts[164])))
	Gu = m.Env.PyDict_SetItem(m, N, Gs, Gt)
	a = m.M
	if Gu < 0 {
		i = eg
		j = N
		goto c
	}
	qQ = m.G1
	Gv = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[206])))
	Gw = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[87])))
	Gx = m.Env.PyDict_SetItem(m, N, Gv, Gw)
	a = m.M
	if Gx < 0 {
		i = eg
		j = N
		goto c
	}
	qR = m.G1
	Gy = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[148])))
	Gz = *(*int32)(unsafe.Add(a, uint32(qR)+uint32(_consts[87])))
	GA = m.Env.PyDict_SetItem(m, N, Gy, Gz)
	a = m.M
	if GA < 0 {
		i = eg
		j = N
		goto c
	}
	eh = m.G1
	hQ = 0
	GB = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[207])))
	GC = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[151])))
	GD = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[7])))
	GE = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[208])))
	bC = Fn1800(m, eh+656752, hQ, GB, hQ, GC, GD, GE)
	a = m.M
	if bC == hQ {
		i = eg
		j = N
		goto c
	}
	GF = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bC)+76)) = N
	ei = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ei {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ei + 1
	if ei == 1073741823 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ei
	if ei != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
W:
	qS = m.G1
	GG = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[7])))
	GH = *(*int32)(unsafe.Add(a, uint32(qS)+uint32(_consts[207])))
	GI = m.Env.PyDict_SetItem(m, GG, GH, bC)
	a = m.M
	if !(0 <= GI) {
		aT = b
		aU = 368
		aV = 0
		aW = bC
		goto o
	}
	qT = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qT {
		goto cr
	}
	qU = qT + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qU
	if qU != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
cr:
	O = m.Env.PyDict_New(m)
	a = m.M
	if O == 0 {
		d = k
		c = b
		e = 389
		goto a
	}
	GJ = m.G1
	GK = *(*int32)(unsafe.Add(a, uint32(GJ)+uint32(_consts[205])))
	GL = m.G5
	GM = m.Env.PyDict_SetItem(m, O, GK, GL)
	a = m.M
	if GM < 0 {
		goto q
	}
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[209])))
	GP = m.G5
	GQ = m.Env.PyDict_SetItem(m, O, GO, GP)
	a = m.M
	if GQ < 0 {
		goto q
	}
	GR = m.G1
	GS = *(*int32)(unsafe.Add(a, uint32(GR)+uint32(_consts[210])))
	GT = m.G5
	GU = m.Env.PyDict_SetItem(m, O, GS, GT)
	a = m.M
	if GU < 0 {
		goto q
	}
	GV = m.G1
	GW = *(*int32)(unsafe.Add(a, uint32(GV)+uint32(_consts[211])))
	GX = m.G12
	GY = m.Env.PyDict_SetItem(m, O, GW, GX)
	a = m.M
	if GY < 0 {
		goto q
	}
	GZ = m.G1
	G4 = *(*int32)(unsafe.Add(a, uint32(GZ)+uint32(_consts[212])))
	Ha = m.G5
	Hb = m.Env.PyDict_SetItem(m, O, G4, Ha)
	a = m.M
	if Hb < 0 {
		goto q
	}
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[213])))
	He = m.G5
	Hf = m.Env.PyDict_SetItem(m, O, Hd, He)
	a = m.M
	if Hf < 0 {
		goto q
	}
	G = m.Env.X_PyDict_NewPresized(m, int32(9))
	a = m.M
	if G == 0 {
		goto q
	}
	qV = m.G1
	Hg = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[163])))
	Hh = *(*int32)(unsafe.Add(a, uint32(qV)+uint32(_consts[164])))
	Hi = m.Env.PyDict_SetItem(m, G, Hg, Hh)
	a = m.M
	if Hi < 0 {
		goto k
	}
	qW = m.G1
	Hj = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[183])))
	Hk = *(*int32)(unsafe.Add(a, uint32(qW)+uint32(_consts[184])))
	Hl = m.Env.PyDict_SetItem(m, G, Hj, Hk)
	a = m.M
	if Hl < 0 {
		goto k
	}
	qX = m.G1
	Hm = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[205])))
	Hn = *(*int32)(unsafe.Add(a, uint32(qX)+uint32(_consts[214])))
	Ho = m.Env.PyDict_SetItem(m, G, Hm, Hn)
	a = m.M
	if Ho < 0 {
		goto k
	}
	qY = m.G1
	Hp = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[209])))
	Hq = *(*int32)(unsafe.Add(a, uint32(qY)+uint32(_consts[215])))
	Hr = m.Env.PyDict_SetItem(m, G, Hp, Hq)
	a = m.M
	if Hr < 0 {
		goto k
	}
	qZ = m.G1
	Hs = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[210])))
	Ht = *(*int32)(unsafe.Add(a, uint32(qZ)+uint32(_consts[215])))
	Hu = m.Env.PyDict_SetItem(m, G, Hs, Ht)
	a = m.M
	if Hu < 0 {
		goto k
	}
	q0 = m.G1
	Hv = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[211])))
	Hw = *(*int32)(unsafe.Add(a, uint32(q0)+uint32(_consts[216])))
	Hx = m.Env.PyDict_SetItem(m, G, Hv, Hw)
	a = m.M
	if Hx < 0 {
		goto k
	}
	q1 = m.G1
	Hy = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[212])))
	Hz = *(*int32)(unsafe.Add(a, uint32(q1)+uint32(_consts[217])))
	HA = m.Env.PyDict_SetItem(m, G, Hy, Hz)
	a = m.M
	if HA < 0 {
		goto k
	}
	q2 = m.G1
	HB = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[213])))
	HC = *(*int32)(unsafe.Add(a, uint32(q2)+uint32(_consts[218])))
	HD = m.Env.PyDict_SetItem(m, G, HB, HC)
	a = m.M
	if HD < 0 {
		goto k
	}
	q3 = m.G1
	HE = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[148])))
	HF = *(*int32)(unsafe.Add(a, uint32(q3)+uint32(_consts[91])))
	HG = m.Env.PyDict_SetItem(m, G, HE, HF)
	a = m.M
	if HG < 0 {
		goto k
	}
	ej = m.G1
	hR = 0
	HH = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[219])))
	HI = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[151])))
	HJ = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[7])))
	HK = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[220])))
	a6 = Fn1800(m, ej+656768, hR, HH, hR, HI, HJ, HK)
	a = m.M
	if a6 == hR {
		goto k
	}
	HL = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a6)+68)) = O
	q4 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q4 {
		goto dY
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = q4 + 1
dY:
	*(*int32)(unsafe.Add(a, uint32(a6)+76)) = G
	q5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < q5 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = q5 + 1
dZ:
	q6 = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < q6 {
		goto cs
	}
	q7 = q6 + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = q7
	if q7 != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
cs:
	q8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < q8 {
		goto ct
	}
	q9 = q8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = q9
	if q9 != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
ct:
	ra = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[7])))
	HN = *(*int32)(unsafe.Add(a, uint32(ra)+uint32(_consts[219])))
	HO = m.Env.PyDict_SetItem(m, HM, HN, a6)
	a = m.M
	if !(0 <= HO) {
		f = b
		g = 389
		h = a6
		goto b
	}
	rb = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < rb {
		goto cu
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(a6))) = rc
	if rc != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
cu:
	P = m.Env.PyDict_New(m)
	a = m.M
	if P == 0 {
		d = k
		c = b
		e = 481
		goto a
	}
	ek = 481
	rd = m.G1
	HP = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[221])))
	HQ = *(*int32)(unsafe.Add(a, uint32(rd)+uint32(_consts[164])))
	HR = m.Env.PyDict_SetItem(m, P, HP, HQ)
	a = m.M
	if HR < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	re = m.G1
	HS = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[222])))
	HT = *(*int32)(unsafe.Add(a, uint32(re)+uint32(_consts[154])))
	HU = m.Env.PyDict_SetItem(m, P, HS, HT)
	a = m.M
	if HU < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	rf = m.G1
	HV = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[167])))
	HW = *(*int32)(unsafe.Add(a, uint32(rf)+uint32(_consts[91])))
	HX = m.Env.PyDict_SetItem(m, P, HV, HW)
	a = m.M
	if HX < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	rg = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[148])))
	HZ = *(*int32)(unsafe.Add(a, uint32(rg)+uint32(_consts[223])))
	H0 = m.Env.PyDict_SetItem(m, P, HY, HZ)
	a = m.M
	if H0 < 0 {
		f = b
		g = ek
		h = P
		goto b
	}
	el = m.G1
	hS = 0
	H1 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[224])))
	H2 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[151])))
	H3 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[7])))
	H4 = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[225])))
	bD = Fn1800(m, el+656784, hS, H1, hS, H2, H3, H4)
	a = m.M
	if bD == hS {
		f = b
		g = ek
		h = P
		goto b
	}
	H5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bD)+76)) = P
	em = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < em {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = em + 1
	if em == 1073741823 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = em
	if em != 0 {
		goto X
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
X:
	hT = 0
	rh = m.G1
	H6 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[7])))
	H7 = *(*int32)(unsafe.Add(a, uint32(rh)+uint32(_consts[224])))
	H8 = m.Env.PyDict_SetItem(m, H6, H7, bD)
	a = m.M
	if !(hT <= H8) {
		p = b
		q = 481
		r = 0
		s = hT
		t = bD
		goto f
	}
	ri = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ri {
		goto cv
	}
	rj = ri + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = rj
	if rj != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cv:
	rk = m.G1
	H9 = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[226])))
	Ia = *(*int32)(unsafe.Add(a, uint32(rk)+uint32(_consts[151])))
	ae = Fn1803(m, H9, Ia)
	a = m.M
	if ae == 0 {
		d = k
		c = b
		e = 506
		goto a
	}
	gp = 506
	a3 = m.Env.PyDict_New(m)
	a = m.M
	if a3 == 0 {
		p = b
		q = gp
		r = 0
		s = hT
		t = ae
		goto f
	}
	rl = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[222])))
	Ic = *(*int32)(unsafe.Add(a, uint32(rl)+uint32(_consts[154])))
	Id = m.Env.PyDict_SetItem(m, a3, Ib, Ic)
	a = m.M
	if Id < 0 {
		goto u
	}
	rm = m.G1
	Ie = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[158])))
	If = *(*int32)(unsafe.Add(a, uint32(rm)+uint32(_consts[227])))
	Ig = m.Env.PyDict_SetItem(m, a3, Ie, If)
	a = m.M
	if Ig < 0 {
		goto u
	}
	rn = m.G1
	Ih = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[174])))
	Ii = *(*int32)(unsafe.Add(a, uint32(rn)+uint32(_consts[228])))
	Ij = m.Env.PyDict_SetItem(m, a3, Ih, Ii)
	a = m.M
	if Ij < 0 {
		goto u
	}
	Ik = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	Il = m.G9
	Im = m.G1
	ro = *(*int32)(unsafe.Add(a, uint32(Im)+uint32(_consts[229])))
	if Ik != Il {
		goto d0
	}
	In = m.Env.PyDict_SetItem(m, ae, ro, a3)
	a = m.M
	rp = In
d1:
	if rp < 0 {
		goto u
	}
	rq = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < rq {
		goto cw
	}
	rr = rq + -1
	*(*int32)(unsafe.Add(a, uint32(a3))) = rr
	if rr != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
cw:
	rs = m.G1
	Ip = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[226])))
	Iq = *(*int32)(unsafe.Add(a, uint32(rs)+uint32(_consts[10])))
	bE = Fn1804(m, Ip, Iq, ae)
	a = m.M
	if bE == 0 {
		i = gp
		j = ae
		goto c
	}
	Ir = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bE)
	a = m.M
	Is = m.G1
	It = *(*int32)(unsafe.Add(a, uint32(Is)+uint32(_consts[48])))
	en = Fn1801(m, It)
	a = m.M
	if en == 0 {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bE
	rt = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = rt
	dt = Fn1802(m, en, b+52, -2147483647, rt)
	a = m.M
	ru = *(*int32)(unsafe.Add(a, uint32(en)))
	if 1073741823 < ru {
		goto cx
	}
	rv = ru + -1
	*(*int32)(unsafe.Add(a, uint32(en))) = rv
	if rv != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, en)
	a = m.M
cx:
	if dt == 0 {
		goto a6
	}
	rw = m.G1
	Iu = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[7])))
	Iv = *(*int32)(unsafe.Add(a, uint32(rw)+uint32(_consts[226])))
	Iw = m.Env.PyDict_SetItem(m, Iu, Iv, dt)
	a = m.M
	if 0 <= Iw {
		goto d2
	}
	p = b
	q = gp
	r = bE
	s = dt
	t = ae
	goto f
d0:
	Io = m.Env.PyObject_SetItem(m, ae, ro, a3)
	a = m.M
	rp = Io
	goto d1
d2:
	rx = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < rx {
		goto cy
	}
	ry = rx + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = ry
	if ry != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cy:
	rz = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < rz {
		goto cz
	}
	rA = rz + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = rA
	if rA != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
cz:
	rB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < rB {
		goto cA
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = rC
	if rC != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
cA:
	H = m.Env.PyDict_New(m)
	a = m.M
	if H == 0 {
		d = k
		c = b
		e = 512
		goto a
	}
	du = 512
	rD = m.G1
	Ix = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[221])))
	Iy = *(*int32)(unsafe.Add(a, uint32(rD)+uint32(_consts[164])))
	Iz = m.Env.PyDict_SetItem(m, H, Ix, Iy)
	a = m.M
	if Iz < 0 {
		i = du
		j = H
		goto c
	}
	rE = m.G1
	IA = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[153])))
	IB = *(*int32)(unsafe.Add(a, uint32(rE)+uint32(_consts[154])))
	IC = m.Env.PyDict_SetItem(m, H, IA, IB)
	a = m.M
	if IC < 0 {
		i = du
		j = H
		goto c
	}
	rF = m.G1
	ID = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[230])))
	IE = *(*int32)(unsafe.Add(a, uint32(rF)+uint32(_consts[154])))
	IF = m.Env.PyDict_SetItem(m, H, ID, IE)
	a = m.M
	if IF < 0 {
		i = du
		j = H
		goto c
	}
	rG = m.G1
	IG = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[231])))
	IH = *(*int32)(unsafe.Add(a, uint32(rG)+uint32(_consts[232])))
	II = m.Env.PyDict_SetItem(m, H, IG, IH)
	a = m.M
	if II < 0 {
		i = du
		j = H
		goto c
	}
	rH = m.G1
	IJ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[148])))
	IK = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[226])))
	IL = m.Env.PyDict_SetItem(m, H, IJ, IK)
	a = m.M
	if IL < 0 {
		i = du
		j = H
		goto c
	}
	eo = m.G1
	hU = 0
	IM = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[233])))
	IN = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[151])))
	IO = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[7])))
	IP = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[234])))
	bF = Fn1800(m, eo+656800, hU, IM, hU, IN, IO, IP)
	a = m.M
	if bF == hU {
		i = du
		j = H
		goto c
	}
	IQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bF)+76)) = H
	ep = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ep {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ep + 1
	if ep == 1073741823 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ep
	if ep != 0 {
		goto Y
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
Y:
	rI = m.G1
	IR = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[7])))
	IS = *(*int32)(unsafe.Add(a, uint32(rI)+uint32(_consts[233])))
	IT = m.Env.PyDict_SetItem(m, IR, IS, bF)
	a = m.M
	if !(0 <= IT) {
		f = b
		g = 512
		h = bF
		goto b
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rJ {
		goto cB
	}
	rK = rJ + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = rK
	if rK != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cB:
	af = m.Env.PyDict_New(m)
	a = m.M
	if af == 0 {
		d = k
		c = b
		e = 677
		goto a
	}
	gq = 677
	rL = m.G1
	IU = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[174])))
	IV = *(*int32)(unsafe.Add(a, uint32(rL)+uint32(_consts[65])))
	IW = m.Env.PyDict_SetItem(m, af, IU, IV)
	a = m.M
	if IW < 0 {
		f = b
		g = gq
		h = af
		goto b
	}
	rM = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[167])))
	IY = *(*int32)(unsafe.Add(a, uint32(rM)+uint32(_consts[91])))
	IZ = m.Env.PyDict_SetItem(m, af, IX, IY)
	a = m.M
	if IZ < 0 {
		f = b
		g = gq
		h = af
		goto b
	}
	rN = m.G1
	I0 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[148])))
	I1 = *(*int32)(unsafe.Add(a, uint32(rN)+uint32(_consts[149])))
	I2 = m.Env.PyDict_SetItem(m, af, I0, I1)
	a = m.M
	if I2 < 0 {
		f = b
		g = gq
		h = af
		goto b
	}
	eq = m.G1
	hV = 0
	I3 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[235])))
	I4 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[151])))
	I5 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[7])))
	I6 = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[236])))
	bG = Fn1800(m, eq+656816, hV, I3, hV, I4, I5, I6)
	a = m.M
	if bG == hV {
		f = b
		g = gq
		h = af
		goto b
	}
	I7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bG)+76)) = af
	er = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < er {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = er + 1
	if er == 1073741823 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = er
	if er != 0 {
		goto Z
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
Z:
	rO = 0
	rP = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[7])))
	I9 = *(*int32)(unsafe.Add(a, uint32(rP)+uint32(_consts[235])))
	Ja = m.Env.PyDict_SetItem(m, I8, I9, bG)
	a = m.M
	if !(rO <= Ja) {
		p = b
		q = 677
		r = 0
		s = rO
		t = bG
		goto f
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rQ {
		goto cC
	}
	rR = rQ + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rR
	if rR != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cC:
	I = m.Env.PyDict_New(m)
	a = m.M
	if I == 0 {
		d = k
		c = b
		e = 693
		goto a
	}
	dv = 693
	rS = m.G1
	Jb = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[167])))
	Jc = *(*int32)(unsafe.Add(a, uint32(rS)+uint32(_consts[91])))
	Jd = m.Env.PyDict_SetItem(m, I, Jb, Jc)
	a = m.M
	if Jd < 0 {
		i = dv
		j = I
		goto c
	}
	rT = m.G1
	Je = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[237])))
	Jf = *(*int32)(unsafe.Add(a, uint32(rT)+uint32(_consts[42])))
	Jg = m.Env.PyDict_SetItem(m, I, Je, Jf)
	a = m.M
	if Jg < 0 {
		i = dv
		j = I
		goto c
	}
	rU = m.G1
	Jh = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[238])))
	Ji = *(*int32)(unsafe.Add(a, uint32(rU)+uint32(_consts[191])))
	Jj = m.Env.PyDict_SetItem(m, I, Jh, Ji)
	a = m.M
	if Jj < 0 {
		i = dv
		j = I
		goto c
	}
	rV = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[239])))
	Jl = *(*int32)(unsafe.Add(a, uint32(rV)+uint32(_consts[240])))
	Jm = m.Env.PyDict_SetItem(m, I, Jk, Jl)
	a = m.M
	if Jm < 0 {
		i = dv
		j = I
		goto c
	}
	rW = m.G1
	Jn = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[148])))
	Jo = *(*int32)(unsafe.Add(a, uint32(rW)+uint32(_consts[154])))
	Jp = m.Env.PyDict_SetItem(m, I, Jn, Jo)
	a = m.M
	if Jp < 0 {
		i = dv
		j = I
		goto c
	}
	es = m.G1
	Jq = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[241])))
	rX = 0
	Jr = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[151])))
	Js = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[7])))
	Jt = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[242])))
	bH = Fn1800(m, es+656832, 8, Jq, rX, Jr, Js, Jt)
	a = m.M
	if bH == rX {
		i = dv
		j = I
		goto c
	}
	Ju = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bH)+76)) = I
	et = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < et {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = et + 1
	if et == 1073741823 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = et
	if et != 0 {
		goto aa
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
aa:
	rY = m.G1
	Jv = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[7])))
	Jw = *(*int32)(unsafe.Add(a, uint32(rY)+uint32(_consts[241])))
	Jx = m.Env.PyDict_SetItem(m, Jv, Jw, bH)
	a = m.M
	if !(0 <= Jx) {
		f = b
		g = 693
		h = bH
		goto b
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < rZ {
		goto cD
	}
	r0 = rZ + -1
	*(*int32)(unsafe.Add(a, uint32(bH))) = r0
	if r0 != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bH)
	a = m.M
cD:
	r1 = m.G1
	Jy = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[243])))
	Jz = *(*int32)(unsafe.Add(a, uint32(r1)+uint32(_consts[151])))
	ap = Fn1803(m, Jy, Jz)
	a = m.M
	if ap == 0 {
		d = k
		c = b
		e = 734
		goto a
	}
	J = m.Env.PyDict_New(m)
	a = m.M
	if J == 0 {
		f = b
		g = 734
		h = ap
		goto b
	}
	dw = 734
	r2 = m.G1
	JA = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[244])))
	JB = *(*int32)(unsafe.Add(a, uint32(r2)+uint32(_consts[191])))
	JC = m.Env.PyDict_SetItem(m, J, JA, JB)
	a = m.M
	if JC < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r3 = m.G1
	JD = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[245])))
	JE = *(*int32)(unsafe.Add(a, uint32(r3)+uint32(_consts[246])))
	JF = m.Env.PyDict_SetItem(m, J, JD, JE)
	a = m.M
	if JF < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r4 = m.G1
	JG = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[247])))
	JH = *(*int32)(unsafe.Add(a, uint32(r4)+uint32(_consts[248])))
	JI = m.Env.PyDict_SetItem(m, J, JG, JH)
	a = m.M
	if JI < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r5 = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[249])))
	JK = *(*int32)(unsafe.Add(a, uint32(r5)+uint32(_consts[135])))
	JL = m.Env.PyDict_SetItem(m, J, JJ, JK)
	a = m.M
	if JL < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r6 = m.G1
	JM = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[250])))
	JN = *(*int32)(unsafe.Add(a, uint32(r6)+uint32(_consts[251])))
	JO = m.Env.PyDict_SetItem(m, J, JM, JN)
	a = m.M
	if JO < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	JP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	JQ = m.G9
	JR = m.G1
	r7 = *(*int32)(unsafe.Add(a, uint32(JR)+uint32(_consts[229])))
	if JP != JQ {
		goto d3
	}
	JS = m.Env.PyDict_SetItem(m, ap, r7, J)
	a = m.M
	r8 = JS
d4:
	if r8 < 0 {
		b5 = dw
		b6 = J
		goto p
	}
	r9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < r9 {
		goto cE
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = sa
	if sa != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
cE:
	sb = m.G1
	JU = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[243])))
	JV = *(*int32)(unsafe.Add(a, uint32(sb)+uint32(_consts[10])))
	a7 = Fn1804(m, JU, JV, ap)
	a = m.M
	if a7 != 0 {
		goto d5
	}
	f = b
	g = 734
	h = ap
	goto b
d3:
	JT = m.Env.PyObject_SetItem(m, ap, r7, J)
	a = m.M
	r8 = JT
	goto d4
d5:
	JW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	sc = 733
	JX = m.G1
	JY = *(*int32)(unsafe.Add(a, uint32(JX)+uint32(_consts[48])))
	eu = Fn1801(m, JY)
	a = m.M
	if eu == 0 {
		b5 = sc
		b6 = a7
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	sd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = sd
	dx = Fn1802(m, eu, b+52, -2147483647, sd)
	a = m.M
	se = *(*int32)(unsafe.Add(a, uint32(eu)))
	if 1073741823 < se {
		goto cF
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(eu))) = sf
	if sf != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, eu)
	a = m.M
cF:
	if dx == 0 {
		b5 = sc
		b6 = a7
		goto p
	}
	sg = m.G1
	JZ = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[7])))
	J0 = *(*int32)(unsafe.Add(a, uint32(sg)+uint32(_consts[243])))
	J1 = m.Env.PyDict_SetItem(m, JZ, J0, dx)
	a = m.M
	if !(0 <= J1) {
		p = b
		q = 734
		r = ap
		s = dx
		t = a7
		goto f
	}
	sh = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < sh {
		goto cG
	}
	si = sh + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = si
	if si != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cG:
	sj = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < sj {
		goto cH
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = sk
	if sk != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
cH:
	sl = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < sl {
		goto cI
	}
	sm = sl + -1
	*(*int32)(unsafe.Add(a, uint32(ap))) = sm
	if sm != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, ap)
	a = m.M
cI:
	o = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if o == 0 {
		d = k
		c = b
		e = 742
		goto a
	}
	aq = 742
	sn = m.G1
	J2 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[239])))
	J3 = *(*int32)(unsafe.Add(a, uint32(sn)+uint32(_consts[240])))
	J4 = m.Env.PyDict_SetItem(m, o, J2, J3)
	a = m.M
	if J4 < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	so = m.G1
	J5 = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[167])))
	J6 = *(*int32)(unsafe.Add(a, uint32(so)+uint32(_consts[91])))
	J7 = m.Env.PyDict_SetItem(m, o, J5, J6)
	a = m.M
	if J7 < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sp = m.G1
	J8 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[252])))
	J9 = *(*int32)(unsafe.Add(a, uint32(sp)+uint32(_consts[154])))
	Ka = m.Env.PyDict_SetItem(m, o, J8, J9)
	a = m.M
	if Ka < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sq = m.G1
	Kb = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[247])))
	Kc = *(*int32)(unsafe.Add(a, uint32(sq)+uint32(_consts[248])))
	Kd = m.Env.PyDict_SetItem(m, o, Kb, Kc)
	a = m.M
	if Kd < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sr = m.G1
	Ke = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[249])))
	Kf = *(*int32)(unsafe.Add(a, uint32(sr)+uint32(_consts[253])))
	Kg = m.Env.PyDict_SetItem(m, o, Ke, Kf)
	a = m.M
	if Kg < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	ss = m.G1
	Kh = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[254])))
	Ki = *(*int32)(unsafe.Add(a, uint32(ss)+uint32(_consts[199])))
	Kj = m.Env.PyDict_SetItem(m, o, Kh, Ki)
	a = m.M
	if Kj < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	st = m.G1
	Kk = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[250])))
	Kl = *(*int32)(unsafe.Add(a, uint32(st)+uint32(_consts[255])))
	Km = m.Env.PyDict_SetItem(m, o, Kk, Kl)
	a = m.M
	if Km < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	su = m.G1
	Kn = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[256])))
	Ko = *(*int32)(unsafe.Add(a, uint32(su)+uint32(_consts[42])))
	Kp = m.Env.PyDict_SetItem(m, o, Kn, Ko)
	a = m.M
	if Kp < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sv = m.G1
	Kq = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[257])))
	Kr = *(*int32)(unsafe.Add(a, uint32(sv)+uint32(_consts[216])))
	Ks = m.Env.PyDict_SetItem(m, o, Kq, Kr)
	a = m.M
	if Ks < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sw = m.G1
	Kt = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[258])))
	Ku = *(*int32)(unsafe.Add(a, uint32(sw)+uint32(_consts[259])))
	Kv = m.Env.PyDict_SetItem(m, o, Kt, Ku)
	a = m.M
	if Kv < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	sx = m.G1
	Kw = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[148])))
	Kx = *(*int32)(unsafe.Add(a, uint32(sx)+uint32(_consts[243])))
	Ky = m.Env.PyDict_SetItem(m, o, Kw, Kx)
	a = m.M
	if Ky < 0 {
		f = b
		g = aq
		h = o
		goto b
	}
	ev = m.G1
	Kz = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[260])))
	sy = 0
	KA = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[151])))
	KB = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[7])))
	KC = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[261])))
	ag = Fn1800(m, ev+656848, 8, Kz, sy, KA, KB, KC)
	a = m.M
	if ag == sy {
		f = b
		g = aq
		h = o
		goto b
	}
	KD = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, ag)
	a = m.M
	hW = 0
	KE = m.G1
	KF = *(*int32)(unsafe.Add(a, uint32(KE)+uint32(_consts[262])))
	sz = m.Env.PyObject_CallObject(m, KF, hW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ag)+56)) = sz
	sA = 742
	if sz == 0 {
		p = b
		q = sA
		r = o
		s = hW
		t = ag
		goto f
	}
	KG = m.G1
	KH = *(*int32)(unsafe.Add(a, uint32(KG)+uint32(_consts[67])))
	sB = Fn1801(m, KH)
	a = m.M
	if sB == 0 {
		p = b
		q = 746
		r = o
		s = hW
		t = ag
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+76)) = o
	KI = *(*int32)(unsafe.Add(a, uint32(ag)+56))
	*(*int32)(unsafe.Add(a, uint32(KI)+8)) = sB
	KJ = m.G2
	*(*int32)(unsafe.Add(a, uint32(ag)+72)) = KJ + 860
	ew = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ew {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew + 1
	if ew == 1073741823 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ew
	if ew != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
ab:
	sC = m.G1
	KK = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[7])))
	KL = *(*int32)(unsafe.Add(a, uint32(sC)+uint32(_consts[260])))
	KM = m.Env.PyDict_SetItem(m, KK, KL, ag)
	a = m.M
	if KM < 0 {
		i = sA
		j = ag
		goto c
	}
	sD = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < sD {
		goto cJ
	}
	sE = sD + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = sE
	if sE != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
cJ:
	K = m.Env.PyDict_New(m)
	a = m.M
	if K == 0 {
		d = k
		c = b
		e = 925
		goto a
	}
	dy = 925
	sF = m.G1
	KN = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[174])))
	KO = *(*int32)(unsafe.Add(a, uint32(sF)+uint32(_consts[65])))
	KP = m.Env.PyDict_SetItem(m, K, KN, KO)
	a = m.M
	if KP < 0 {
		i = dy
		j = K
		goto c
	}
	sG = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[230])))
	KR = *(*int32)(unsafe.Add(a, uint32(sG)+uint32(_consts[154])))
	KS = m.Env.PyDict_SetItem(m, K, KQ, KR)
	a = m.M
	if KS < 0 {
		i = dy
		j = K
		goto c
	}
	sH = m.G1
	KT = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[244])))
	KU = *(*int32)(unsafe.Add(a, uint32(sH)+uint32(_consts[191])))
	KV = m.Env.PyDict_SetItem(m, K, KT, KU)
	a = m.M
	if KV < 0 {
		i = dy
		j = K
		goto c
	}
	sI = m.G1
	KW = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[263])))
	KX = *(*int32)(unsafe.Add(a, uint32(sI)+uint32(_consts[264])))
	KY = m.Env.PyDict_SetItem(m, K, KW, KX)
	a = m.M
	if KY < 0 {
		i = dy
		j = K
		goto c
	}
	sJ = m.G1
	KZ = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[148])))
	K0 = *(*int32)(unsafe.Add(a, uint32(sJ)+uint32(_consts[265])))
	K1 = m.Env.PyDict_SetItem(m, K, KZ, K0)
	a = m.M
	if K1 < 0 {
		i = dy
		j = K
		goto c
	}
	ex = m.G1
	hX = 0
	K2 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[266])))
	K3 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[151])))
	K4 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[7])))
	K5 = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[267])))
	bI = Fn1800(m, ex+656864, hX, K2, hX, K3, K4, K5)
	a = m.M
	if bI == hX {
		i = dy
		j = K
		goto c
	}
	K6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+76)) = K
	ey = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ey {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ey + 1
	if ey == 1073741823 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ey
	if ey != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ac:
	sK = m.G1
	K7 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[7])))
	K8 = *(*int32)(unsafe.Add(a, uint32(sK)+uint32(_consts[266])))
	K9 = m.Env.PyDict_SetItem(m, K7, K8, bI)
	a = m.M
	if !(0 <= K9) {
		f = b
		g = 925
		h = bI
		goto b
	}
	sL = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < sL {
		goto cK
	}
	sM = sL + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = sM
	if sM != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cK:
	aJ = m.Env.PyDict_New(m)
	a = m.M
	if aJ == 0 {
		d = k
		c = b
		e = 940
		goto a
	}
	hY = 940
	sN = m.G1
	La = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[174])))
	Lb = *(*int32)(unsafe.Add(a, uint32(sN)+uint32(_consts[65])))
	Lc = m.Env.PyDict_SetItem(m, aJ, La, Lb)
	a = m.M
	if Lc < 0 {
		f = b
		g = hY
		h = aJ
		goto b
	}
	sO = m.G1
	Ld = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[148])))
	Le = *(*int32)(unsafe.Add(a, uint32(sO)+uint32(_consts[216])))
	Lf = m.Env.PyDict_SetItem(m, aJ, Ld, Le)
	a = m.M
	if Lf < 0 {
		f = b
		g = hY
		h = aJ
		goto b
	}
	ez = m.G1
	hZ = 0
	Lg = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[268])))
	Lh = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[151])))
	Li = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[7])))
	Lj = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[269])))
	bJ = Fn1800(m, ez+656880, hZ, Lg, hZ, Lh, Li, Lj)
	a = m.M
	if bJ == hZ {
		f = b
		g = hY
		h = aJ
		goto b
	}
	Lk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bJ)+76)) = aJ
	eA = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < eA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA + 1
	if eA == 1073741823 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = eA
	if eA != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ad:
	sP = 0
	sQ = m.G1
	Ll = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[7])))
	Lm = *(*int32)(unsafe.Add(a, uint32(sQ)+uint32(_consts[268])))
	Ln = m.Env.PyDict_SetItem(m, Ll, Lm, bJ)
	a = m.M
	if !(sP <= Ln) {
		p = b
		q = 940
		r = 0
		s = sP
		t = bJ
		goto f
	}
	sR = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < sR {
		goto cL
	}
	sS = sR + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = sS
	if sS != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cL:
	aK = m.Env.PyDict_New(m)
	a = m.M
	if aK == 0 {
		d = k
		c = b
		e = 944
		goto a
	}
	h0 = 944
	sT = m.G1
	Lo = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[230])))
	Lp = *(*int32)(unsafe.Add(a, uint32(sT)+uint32(_consts[154])))
	Lq = m.Env.PyDict_SetItem(m, aK, Lo, Lp)
	a = m.M
	if Lq < 0 {
		i = h0
		j = aK
		goto c
	}
	sU = m.G1
	Lr = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[148])))
	Ls = *(*int32)(unsafe.Add(a, uint32(sU)+uint32(_consts[216])))
	Lt = m.Env.PyDict_SetItem(m, aK, Lr, Ls)
	a = m.M
	if Lt < 0 {
		i = h0
		j = aK
		goto c
	}
	eB = m.G1
	h1 = 0
	Lu = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[270])))
	Lv = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[151])))
	Lw = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[7])))
	Lx = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[271])))
	bK = Fn1800(m, eB+656896, h1, Lu, h1, Lv, Lw, Lx)
	a = m.M
	if bK == h1 {
		i = h0
		j = aK
		goto c
	}
	Ly = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bK)+76)) = aK
	eC = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < eC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC + 1
	if eC == 1073741823 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = eC
	if eC != 0 {
		goto ae
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
ae:
	sV = m.G1
	Lz = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[7])))
	LA = *(*int32)(unsafe.Add(a, uint32(sV)+uint32(_consts[270])))
	LB = m.Env.PyDict_SetItem(m, Lz, LA, bK)
	a = m.M
	if !(0 <= LB) {
		f = b
		g = 944
		h = bK
		goto b
	}
	sW = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < sW {
		goto cM
	}
	sX = sW + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sX
	if sX != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cM:
	Q = m.Env.PyDict_New(m)
	a = m.M
	if Q == 0 {
		d = k
		c = b
		e = 949
		goto a
	}
	eD = 949
	sY = m.G1
	LC = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[174])))
	LD = *(*int32)(unsafe.Add(a, uint32(sY)+uint32(_consts[65])))
	LE = m.Env.PyDict_SetItem(m, Q, LC, LD)
	a = m.M
	if LE < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	sZ = m.G1
	LF = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[244])))
	LG = *(*int32)(unsafe.Add(a, uint32(sZ)+uint32(_consts[272])))
	LH = m.Env.PyDict_SetItem(m, Q, LF, LG)
	a = m.M
	if LH < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	s0 = m.G1
	LI = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[273])))
	LJ = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[164])))
	LK = m.Env.PyDict_SetItem(m, Q, LI, LJ)
	a = m.M
	if LK < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	s1 = m.G1
	LL = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[148])))
	LM = *(*int32)(unsafe.Add(a, uint32(s1)+uint32(_consts[154])))
	LN = m.Env.PyDict_SetItem(m, Q, LL, LM)
	a = m.M
	if LN < 0 {
		f = b
		g = eD
		h = Q
		goto b
	}
	eE = m.G1
	h2 = 0
	LO = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[274])))
	LP = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[151])))
	LQ = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[7])))
	LR = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[275])))
	bL = Fn1800(m, eE+656912, h2, LO, h2, LP, LQ, LR)
	a = m.M
	if bL == h2 {
		f = b
		g = eD
		h = Q
		goto b
	}
	LS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bL)+76)) = Q
	eF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < eF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF + 1
	if eF == 1073741823 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = eF
	if eF != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
af:
	s2 = 0
	s3 = m.G1
	LT = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[7])))
	LU = *(*int32)(unsafe.Add(a, uint32(s3)+uint32(_consts[274])))
	LV = m.Env.PyDict_SetItem(m, LT, LU, bL)
	a = m.M
	if !(s2 <= LV) {
		p = b
		q = 949
		r = 0
		s = s2
		t = bL
		goto f
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < s4 {
		goto cN
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = s5
	if s5 != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cN:
	ah = m.Env.PyDict_New(m)
	a = m.M
	if ah == 0 {
		d = k
		c = b
		e = 980
		goto a
	}
	gr = 980
	s6 = m.G1
	LW = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[276])))
	LX = *(*int32)(unsafe.Add(a, uint32(s6)+uint32(_consts[272])))
	LY = m.Env.PyDict_SetItem(m, ah, LW, LX)
	a = m.M
	if LY < 0 {
		i = gr
		j = ah
		goto c
	}
	s7 = m.G1
	LZ = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[277])))
	L0 = *(*int32)(unsafe.Add(a, uint32(s7)+uint32(_consts[232])))
	L3 = m.Env.PyDict_SetItem(m, ah, LZ, L0)
	a = m.M
	if L3 < 0 {
		i = gr
		j = ah
		goto c
	}
	s8 = m.G1
	L5 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[148])))
	L7 = *(*int32)(unsafe.Add(a, uint32(s8)+uint32(_consts[278])))
	Ma = m.Env.PyDict_SetItem(m, ah, L5, L7)
	a = m.M
	if Ma < 0 {
		i = gr
		j = ah
		goto c
	}
	eG = m.G1
	h3 = 0
	Mb = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[279])))
	Mc = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[151])))
	Md = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[7])))
	Me = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[280])))
	bM = Fn1800(m, eG+656928, h3, Mb, h3, Mc, Md, Me)
	a = m.M
	if bM == h3 {
		i = gr
		j = ah
		goto c
	}
	Mf = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bM)+76)) = ah
	eH = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < eH {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH + 1
	if eH == 1073741823 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = eH
	if eH != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
ag:
	s9 = m.G1
	Mg = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[7])))
	Mh = *(*int32)(unsafe.Add(a, uint32(s9)+uint32(_consts[279])))
	Mi = m.Env.PyDict_SetItem(m, Mg, Mh, bM)
	a = m.M
	if !(0 <= Mi) {
		f = b
		g = 980
		h = bM
		goto b
	}
	ta = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < ta {
		goto cO
	}
	tb = ta + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = tb
	if tb != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cO:
	R = m.Env.PyDict_New(m)
	a = m.M
	if R == 0 {
		d = k
		c = b
		e = 1004
		goto a
	}
	eI = 1004
	tc = m.G1
	Mj = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[281])))
	Mk = *(*int32)(unsafe.Add(a, uint32(tc)+uint32(_consts[65])))
	Ml = m.Env.PyDict_SetItem(m, R, Mj, Mk)
	a = m.M
	if Ml < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	td = m.G1
	Mm = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[282])))
	Mn = *(*int32)(unsafe.Add(a, uint32(td)+uint32(_consts[283])))
	Mo = m.Env.PyDict_SetItem(m, R, Mm, Mn)
	a = m.M
	if Mo < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	te = m.G1
	Mp = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[276])))
	Mq = *(*int32)(unsafe.Add(a, uint32(te)+uint32(_consts[272])))
	Mr = m.Env.PyDict_SetItem(m, R, Mp, Mq)
	a = m.M
	if Mr < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	tf = m.G1
	Ms = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[148])))
	Mt = *(*int32)(unsafe.Add(a, uint32(tf)+uint32(_consts[265])))
	Mu = m.Env.PyDict_SetItem(m, R, Ms, Mt)
	a = m.M
	if Mu < 0 {
		f = b
		g = eI
		h = R
		goto b
	}
	eJ = m.G1
	h4 = 0
	Mv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[284])))
	Mw = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[151])))
	Mx = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[7])))
	My = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[285])))
	bN = Fn1800(m, eJ+656944, h4, Mv, h4, Mw, Mx, My)
	a = m.M
	if bN == h4 {
		f = b
		g = eI
		h = R
		goto b
	}
	Mz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bN)+76)) = R
	eK = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < eK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eK + 1
	if eK == 1073741823 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = eK
	if eK != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ah:
	tg = 0
	th = m.G1
	MA = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[7])))
	MB = *(*int32)(unsafe.Add(a, uint32(th)+uint32(_consts[284])))
	MC = m.Env.PyDict_SetItem(m, MA, MB, bN)
	a = m.M
	if !(tg <= MC) {
		p = b
		q = 1004
		r = 0
		s = tg
		t = bN
		goto f
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < ti {
		goto cP
	}
	tj = ti + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = tj
	if tj != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cP:
	ai = m.Env.PyDict_New(m)
	a = m.M
	if ai == 0 {
		d = k
		c = b
		e = 1075
		goto a
	}
	gs = 1075
	tk = m.G1
	MD = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[177])))
	ME = *(*int32)(unsafe.Add(a, uint32(tk)+uint32(_consts[178])))
	MF = m.Env.PyDict_SetItem(m, ai, MD, ME)
	a = m.M
	if MF < 0 {
		i = gs
		j = ai
		goto c
	}
	tl = m.G1
	MG = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[276])))
	MH = *(*int32)(unsafe.Add(a, uint32(tl)+uint32(_consts[286])))
	MI = m.Env.PyDict_SetItem(m, ai, MG, MH)
	a = m.M
	if MI < 0 {
		i = gs
		j = ai
		goto c
	}
	tm = m.G1
	MJ = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[148])))
	MK = *(*int32)(unsafe.Add(a, uint32(tm)+uint32(_consts[287])))
	ML = m.Env.PyDict_SetItem(m, ai, MJ, MK)
	a = m.M
	if ML < 0 {
		i = gs
		j = ai
		goto c
	}
	eL = m.G1
	h5 = 0
	MM = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[288])))
	MN = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[151])))
	MO = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[7])))
	MP = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[289])))
	bO = Fn1800(m, eL+656960, h5, MM, h5, MN, MO, MP)
	a = m.M
	if bO == h5 {
		i = gs
		j = ai
		goto c
	}
	MQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bO)+76)) = ai
	eM = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < eM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM + 1
	if eM == 1073741823 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = eM
	if eM != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
ai:
	tn = m.G1
	MR = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[7])))
	MS = *(*int32)(unsafe.Add(a, uint32(tn)+uint32(_consts[288])))
	MT = m.Env.PyDict_SetItem(m, MR, MS, bO)
	a = m.M
	if !(0 <= MT) {
		f = b
		g = 1075
		h = bO
		goto b
	}
	to = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < to {
		goto cQ
	}
	tp = to + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = tp
	if tp != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cQ:
	aL = m.Env.PyDict_New(m)
	a = m.M
	if aL == 0 {
		d = k
		c = b
		e = 1107
		goto a
	}
	h6 = 1107
	tq = m.G1
	MU = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[153])))
	MV = *(*int32)(unsafe.Add(a, uint32(tq)+uint32(_consts[154])))
	MW = m.Env.PyDict_SetItem(m, aL, MU, MV)
	a = m.M
	if MW < 0 {
		f = b
		g = h6
		h = aL
		goto b
	}
	tr = m.G1
	MX = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[148])))
	MY = *(*int32)(unsafe.Add(a, uint32(tr)+uint32(_consts[290])))
	MZ = m.Env.PyDict_SetItem(m, aL, MX, MY)
	a = m.M
	if MZ < 0 {
		f = b
		g = h6
		h = aL
		goto b
	}
	eN = m.G1
	h7 = 0
	M0 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[291])))
	M1 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[151])))
	M2 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[7])))
	M3 = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[292])))
	bP = Fn1800(m, eN+656976, h7, M0, h7, M1, M2, M3)
	a = m.M
	if bP == h7 {
		f = b
		g = h6
		h = aL
		goto b
	}
	M4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bP)+76)) = aL
	eO = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < eO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO + 1
	if eO == 1073741823 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aL))) = eO
	if eO != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aj:
	ts = 0
	tt = m.G1
	M5 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[7])))
	M6 = *(*int32)(unsafe.Add(a, uint32(tt)+uint32(_consts[291])))
	M7 = m.Env.PyDict_SetItem(m, M5, M6, bP)
	a = m.M
	if !(ts <= M7) {
		p = b
		q = 1107
		r = 0
		s = ts
		t = bP
		goto f
	}
	tu = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < tu {
		goto cR
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = tv
	if tv != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cR:
	aM = m.Env.PyDict_New(m)
	a = m.M
	if aM == 0 {
		d = k
		c = b
		e = 1123
		goto a
	}
	h8 = 1123
	tw = m.G1
	M8 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[153])))
	M9 = *(*int32)(unsafe.Add(a, uint32(tw)+uint32(_consts[154])))
	Na = m.Env.PyDict_SetItem(m, aM, M8, M9)
	a = m.M
	if Na < 0 {
		i = h8
		j = aM
		goto c
	}
	tx = m.G1
	Nb = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[148])))
	Nc = *(*int32)(unsafe.Add(a, uint32(tx)+uint32(_consts[154])))
	Nd = m.Env.PyDict_SetItem(m, aM, Nb, Nc)
	a = m.M
	if Nd < 0 {
		i = h8
		j = aM
		goto c
	}
	eP = m.G1
	h9 = 0
	Ne = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[293])))
	Nf = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[151])))
	Ng = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[7])))
	Nh = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[294])))
	bQ = Fn1800(m, eP+656992, h9, Ne, h9, Nf, Ng, Nh)
	a = m.M
	if bQ == h9 {
		i = h8
		j = aM
		goto c
	}
	Ni = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bQ)+76)) = aM
	eQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < eQ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ + 1
	if eQ == 1073741823 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = eQ
	if eQ != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
ak:
	ty = m.G1
	Nj = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[7])))
	Nk = *(*int32)(unsafe.Add(a, uint32(ty)+uint32(_consts[293])))
	Nl = m.Env.PyDict_SetItem(m, Nj, Nk, bQ)
	a = m.M
	if !(0 <= Nl) {
		f = b
		g = 1123
		h = bQ
		goto b
	}
	tz = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < tz {
		goto cS
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = tA
	if tA != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cS:
	aj = m.Env.PyDict_New(m)
	a = m.M
	if aj == 0 {
		d = k
		c = b
		e = 1143
		goto a
	}
	gt = 1143
	tB = m.G1
	Nm = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[230])))
	Nn = *(*int32)(unsafe.Add(a, uint32(tB)+uint32(_consts[154])))
	No = m.Env.PyDict_SetItem(m, aj, Nm, Nn)
	a = m.M
	if No < 0 {
		f = b
		g = gt
		h = aj
		goto b
	}
	tC = m.G1
	Np = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[282])))
	Nq = *(*int32)(unsafe.Add(a, uint32(tC)+uint32(_consts[283])))
	Nr = m.Env.PyDict_SetItem(m, aj, Np, Nq)
	a = m.M
	if Nr < 0 {
		f = b
		g = gt
		h = aj
		goto b
	}
	tD = m.G1
	Ns = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[148])))
	Nt = *(*int32)(unsafe.Add(a, uint32(tD)+uint32(_consts[154])))
	Nu = m.Env.PyDict_SetItem(m, aj, Ns, Nt)
	a = m.M
	if Nu < 0 {
		f = b
		g = gt
		h = aj
		goto b
	}
	eR = m.G1
	ia = 0
	Nv = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[295])))
	Nw = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[151])))
	Nx = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[7])))
	Ny = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[296])))
	bR = Fn1800(m, eR+657008, ia, Nv, ia, Nw, Nx, Ny)
	a = m.M
	if bR == ia {
		f = b
		g = gt
		h = aj
		goto b
	}
	Nz = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bR)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bR)+76)) = aj
	eS = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < eS {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS + 1
	if eS == 1073741823 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = eS
	if eS != 0 {
		goto al
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
al:
	tE = 0
	tF = m.G1
	NA = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[7])))
	NB = *(*int32)(unsafe.Add(a, uint32(tF)+uint32(_consts[295])))
	NC = m.Env.PyDict_SetItem(m, NA, NB, bR)
	a = m.M
	if !(tE <= NC) {
		p = b
		q = 1143
		r = 0
		s = tE
		t = bR
		goto f
	}
	tG = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tG {
		goto cT
	}
	tH = tG + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tH
	if tH != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
cT:
	aN = m.Env.PyDict_New(m)
	a = m.M
	if aN == 0 {
		d = k
		c = b
		e = 1167
		goto a
	}
	ib = 1167
	tI = m.G1
	ND = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[174])))
	NE = *(*int32)(unsafe.Add(a, uint32(tI)+uint32(_consts[65])))
	NF = m.Env.PyDict_SetItem(m, aN, ND, NE)
	a = m.M
	if NF < 0 {
		i = ib
		j = aN
		goto c
	}
	tJ = m.G1
	NG = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[148])))
	NH = *(*int32)(unsafe.Add(a, uint32(tJ)+uint32(_consts[290])))
	NI = m.Env.PyDict_SetItem(m, aN, NG, NH)
	a = m.M
	if NI < 0 {
		i = ib
		j = aN
		goto c
	}
	eT = m.G1
	ic = 0
	NJ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[297])))
	NK = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[151])))
	NL = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[7])))
	NM = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[298])))
	bS = Fn1800(m, eT+657024, ic, NJ, ic, NK, NL, NM)
	a = m.M
	if bS == ic {
		i = ib
		j = aN
		goto c
	}
	NN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bS)+76)) = aN
	eU = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < eU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU + 1
	if eU == 1073741823 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = eU
	if eU != 0 {
		goto am
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
am:
	tK = m.G1
	NO = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[7])))
	NP = *(*int32)(unsafe.Add(a, uint32(tK)+uint32(_consts[297])))
	NQ = m.Env.PyDict_SetItem(m, NO, NP, bS)
	a = m.M
	if !(0 <= NQ) {
		f = b
		g = 1167
		h = bS
		goto b
	}
	tL = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tL {
		goto cU
	}
	tM = tL + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tM
	if tM != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
cU:
	aO = m.Env.PyDict_New(m)
	a = m.M
	if aO == 0 {
		d = k
		c = b
		e = 1180
		goto a
	}
	id = 1180
	tN = m.G1
	NR = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[174])))
	NS = *(*int32)(unsafe.Add(a, uint32(tN)+uint32(_consts[65])))
	NT = m.Env.PyDict_SetItem(m, aO, NR, NS)
	a = m.M
	if NT < 0 {
		f = b
		g = id
		h = aO
		goto b
	}
	tO = m.G1
	NU = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[148])))
	NV = *(*int32)(unsafe.Add(a, uint32(tO)+uint32(_consts[171])))
	NW = m.Env.PyDict_SetItem(m, aO, NU, NV)
	a = m.M
	if NW < 0 {
		f = b
		g = id
		h = aO
		goto b
	}
	eV = m.G1
	ie = 0
	NX = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[299])))
	NY = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[151])))
	NZ = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[7])))
	N0 = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[300])))
	bT = Fn1800(m, eV+657040, ie, NX, ie, NY, NZ, N0)
	a = m.M
	if bT == ie {
		f = b
		g = id
		h = aO
		goto b
	}
	N1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bT)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bT)+76)) = aO
	eW = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < eW {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW + 1
	if eW == 1073741823 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = eW
	if eW != 0 {
		goto an
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
an:
	tP = 0
	tQ = m.G1
	N2 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[7])))
	N3 = *(*int32)(unsafe.Add(a, uint32(tQ)+uint32(_consts[299])))
	N4 = m.Env.PyDict_SetItem(m, N2, N3, bT)
	a = m.M
	if !(tP <= N4) {
		p = b
		q = 1180
		r = 0
		s = tP
		t = bT
		goto f
	}
	tR = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tR {
		goto cV
	}
	tS = tR + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tS
	if tS != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
cV:
	aP = m.Env.PyDict_New(m)
	a = m.M
	if aP == 0 {
		d = k
		c = b
		e = 1185
		goto a
	}
	ig = 1185
	tT = m.G1
	N5 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[177])))
	N6 = *(*int32)(unsafe.Add(a, uint32(tT)+uint32(_consts[168])))
	N7 = m.Env.PyDict_SetItem(m, aP, N5, N6)
	a = m.M
	if N7 < 0 {
		i = ig
		j = aP
		goto c
	}
	tU = m.G1
	N8 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[148])))
	N9 = *(*int32)(unsafe.Add(a, uint32(tU)+uint32(_consts[216])))
	Oa = m.Env.PyDict_SetItem(m, aP, N8, N9)
	a = m.M
	if Oa < 0 {
		i = ig
		j = aP
		goto c
	}
	eX = m.G1
	ih = 0
	Ob = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[301])))
	Oc = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[151])))
	Od = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[7])))
	Oe = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[302])))
	bU = Fn1800(m, eX+657056, ih, Ob, ih, Oc, Od, Oe)
	a = m.M
	if bU == ih {
		i = ig
		j = aP
		goto c
	}
	Of = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bU)+76)) = aP
	eY = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < eY {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY + 1
	if eY == 1073741823 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = eY
	if eY != 0 {
		goto ao
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
ao:
	tV = m.G1
	Og = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[7])))
	Oh = *(*int32)(unsafe.Add(a, uint32(tV)+uint32(_consts[301])))
	Oi = m.Env.PyDict_SetItem(m, Og, Oh, bU)
	a = m.M
	if !(0 <= Oi) {
		f = b
		g = 1185
		h = bU
		goto b
	}
	tW = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tW {
		goto cW
	}
	tX = tW + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tX
	if tX != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
cW:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		d = k
		c = b
		e = 1216
		goto a
	}
	gu = 1216
	tY = m.G1
	Oj = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[303])))
	Ok = *(*int32)(unsafe.Add(a, uint32(tY)+uint32(_consts[168])))
	Ol = m.Env.PyDict_SetItem(m, ak, Oj, Ok)
	a = m.M
	if Ol < 0 {
		f = b
		g = gu
		h = ak
		goto b
	}
	tZ = m.G1
	Om = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[304])))
	On = *(*int32)(unsafe.Add(a, uint32(tZ)+uint32(_consts[126])))
	Oo = m.Env.PyDict_SetItem(m, ak, Om, On)
	a = m.M
	if Oo < 0 {
		f = b
		g = gu
		h = ak
		goto b
	}
	t0 = m.G1
	Op = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[148])))
	Oq = *(*int32)(unsafe.Add(a, uint32(t0)+uint32(_consts[305])))
	Or = m.Env.PyDict_SetItem(m, ak, Op, Oq)
	a = m.M
	if Or < 0 {
		f = b
		g = gu
		h = ak
		goto b
	}
	eZ = m.G1
	ii = 0
	Os = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[306])))
	Ot = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[151])))
	Ou = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[7])))
	Ov = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[307])))
	bV = Fn1800(m, eZ+657072, ii, Os, ii, Ot, Ou, Ov)
	a = m.M
	if bV == ii {
		f = b
		g = gu
		h = ak
		goto b
	}
	Ow = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bV)+76)) = ak
	e0 = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < e0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0 + 1
	if e0 == 1073741823 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = e0
	if e0 != 0 {
		goto ap
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ap:
	t1 = 0
	t2 = m.G1
	Ox = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[7])))
	Oy = *(*int32)(unsafe.Add(a, uint32(t2)+uint32(_consts[306])))
	Oz = m.Env.PyDict_SetItem(m, Ox, Oy, bV)
	a = m.M
	if !(t1 <= Oz) {
		p = b
		q = 1216
		r = 0
		s = t1
		t = bV
		goto f
	}
	t3 = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < t3 {
		goto cX
	}
	t4 = t3 + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t4
	if t4 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
cX:
	aQ = m.Env.PyDict_New(m)
	a = m.M
	if aQ == 0 {
		d = k
		c = b
		e = 1234
		goto a
	}
	ij = 1234
	t5 = m.G1
	OA = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[308])))
	OB = *(*int32)(unsafe.Add(a, uint32(t5)+uint32(_consts[129])))
	OC = m.Env.PyDict_SetItem(m, aQ, OA, OB)
	a = m.M
	if OC < 0 {
		i = ij
		j = aQ
		goto c
	}
	t6 = m.G1
	OD = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[148])))
	OE = *(*int32)(unsafe.Add(a, uint32(t6)+uint32(_consts[309])))
	OF = m.Env.PyDict_SetItem(m, aQ, OD, OE)
	a = m.M
	if OF < 0 {
		i = ij
		j = aQ
		goto c
	}
	e1 = m.G1
	OG = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[310])))
	t7 = 0
	OH = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[151])))
	OI = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[7])))
	OJ = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[311])))
	bW = Fn1800(m, e1+657088, 8, OG, t7, OH, OI, OJ)
	a = m.M
	if bW == t7 {
		i = ij
		j = aQ
		goto c
	}
	OK = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bW)+76)) = aQ
	e2 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < e2 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2 + 1
	if e2 == 1073741823 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(aQ))) = e2
	if e2 != 0 {
		goto aq
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
aq:
	t8 = m.G1
	OL = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[7])))
	OM = *(*int32)(unsafe.Add(a, uint32(t8)+uint32(_consts[310])))
	ON = m.Env.PyDict_SetItem(m, OL, OM, bW)
	a = m.M
	if !(0 <= ON) {
		f = b
		g = 1234
		h = bW
		goto b
	}
	t9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < t9 {
		goto cY
	}
	ua = t9 + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ua
	if ua != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
cY:
	al = m.Env.PyDict_New(m)
	a = m.M
	if al == 0 {
		d = k
		c = b
		e = 1243
		goto a
	}
	gv = 1243
	ub = m.G1
	OO = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[303])))
	OP = *(*int32)(unsafe.Add(a, uint32(ub)+uint32(_consts[168])))
	OQ = m.Env.PyDict_SetItem(m, al, OO, OP)
	a = m.M
	if OQ < 0 {
		f = b
		g = gv
		h = al
		goto b
	}
	uc = m.G1
	OR = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[304])))
	OS = *(*int32)(unsafe.Add(a, uint32(uc)+uint32(_consts[126])))
	OT = m.Env.PyDict_SetItem(m, al, OR, OS)
	a = m.M
	if OT < 0 {
		f = b
		g = gv
		h = al
		goto b
	}
	ud = m.G1
	OU = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[148])))
	OV = *(*int32)(unsafe.Add(a, uint32(ud)+uint32(_consts[312])))
	OW = m.Env.PyDict_SetItem(m, al, OU, OV)
	a = m.M
	if OW < 0 {
		f = b
		g = gv
		h = al
		goto b
	}
	e3 = m.G1
	OX = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[313])))
	ue = 0
	OY = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[151])))
	OZ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[7])))
	O0 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[314])))
	bX = Fn1800(m, e3+657104, 8, OX, ue, OY, OZ, O0)
	a = m.M
	if bX == ue {
		f = b
		g = gv
		h = al
		goto b
	}
	O1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bX)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bX)+76)) = al
	e4 = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < e4 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e4 + 1
	if e4 == 1073741823 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = e4
	if e4 != 0 {
		goto ar
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
ar:
	uf = 0
	ug = m.G1
	O2 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[7])))
	O3 = *(*int32)(unsafe.Add(a, uint32(ug)+uint32(_consts[313])))
	O4 = m.Env.PyDict_SetItem(m, O2, O3, bX)
	a = m.M
	if !(uf <= O4) {
		p = b
		q = 1243
		r = 0
		s = uf
		t = bX
		goto f
	}
	uh = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < uh {
		goto cZ
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = ui
	if ui != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
cZ:
	am = m.Env.PyDict_New(m)
	a = m.M
	if am == 0 {
		d = k
		c = b
		e = 1267
		goto a
	}
	gw = 1267
	uj = m.G1
	O5 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[282])))
	O6 = *(*int32)(unsafe.Add(a, uint32(uj)+uint32(_consts[283])))
	O7 = m.Env.PyDict_SetItem(m, am, O5, O6)
	a = m.M
	if O7 < 0 {
		i = gw
		j = am
		goto c
	}
	uk = m.G1
	O8 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[304])))
	O9 = *(*int32)(unsafe.Add(a, uint32(uk)+uint32(_consts[126])))
	Pa = m.Env.PyDict_SetItem(m, am, O8, O9)
	a = m.M
	if Pa < 0 {
		i = gw
		j = am
		goto c
	}
	ul = m.G1
	Pb = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[148])))
	Pc = *(*int32)(unsafe.Add(a, uint32(ul)+uint32(_consts[216])))
	Pd = m.Env.PyDict_SetItem(m, am, Pb, Pc)
	a = m.M
	if Pd < 0 {
		i = gw
		j = am
		goto c
	}
	e5 = m.G1
	ik = 0
	Pe = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[315])))
	Pf = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[151])))
	Pg = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[7])))
	Ph = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[316])))
	bY = Fn1800(m, e5+657120, ik, Pe, ik, Pf, Pg, Ph)
	a = m.M
	if bY == ik {
		i = gw
		j = am
		goto c
	}
	Pi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bY)+76)) = am
	e6 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < e6 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e6 + 1
	if e6 == 1073741823 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = e6
	if e6 != 0 {
		goto as
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
as:
	um = m.G1
	Pj = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[7])))
	Pk = *(*int32)(unsafe.Add(a, uint32(um)+uint32(_consts[315])))
	Pl = m.Env.PyDict_SetItem(m, Pj, Pk, bY)
	a = m.M
	if !(0 <= Pl) {
		f = b
		g = 1267
		h = bY
		goto b
	}
	un = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < un {
		goto c0
	}
	uo = un + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = uo
	if uo != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
c0:
	S = m.Env.PyDict_New(m)
	a = m.M
	if S == 0 {
		d = k
		c = b
		e = 1283
		goto a
	}
	e7 = 1283
	up = m.G1
	Pm = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[174])))
	Pn = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[65])))
	Po = m.Env.PyDict_SetItem(m, S, Pm, Pn)
	a = m.M
	if Po < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	uq = m.G1
	Pp = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[317])))
	Pq = *(*int32)(unsafe.Add(a, uint32(uq)+uint32(_consts[290])))
	Pr = m.Env.PyDict_SetItem(m, S, Pp, Pq)
	a = m.M
	if Pr < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	ur = m.G1
	Ps = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[304])))
	Pt = *(*int32)(unsafe.Add(a, uint32(ur)+uint32(_consts[126])))
	Pu = m.Env.PyDict_SetItem(m, S, Ps, Pt)
	a = m.M
	if Pu < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	us = m.G1
	Pv = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[148])))
	Pw = *(*int32)(unsafe.Add(a, uint32(us)+uint32(_consts[154])))
	Px = m.Env.PyDict_SetItem(m, S, Pv, Pw)
	a = m.M
	if Px < 0 {
		f = b
		g = e7
		h = S
		goto b
	}
	e8 = m.G1
	Py = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[318])))
	ut = 0
	Pz = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[151])))
	PA = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[7])))
	PB = *(*int32)(unsafe.Add(a, uint32(e8)+uint32(_consts[319])))
	bZ = Fn1800(m, e8+657136, 8, Py, ut, Pz, PA, PB)
	a = m.M
	if bZ == ut {
		f = b
		g = e7
		h = S
		goto b
	}
	PC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bZ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bZ)+76)) = S
	e9 = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < e9 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9 + 1
	if e9 == 1073741823 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = e9
	if e9 != 0 {
		goto at
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
at:
	uu = 0
	uv = m.G1
	PD = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[7])))
	PE = *(*int32)(unsafe.Add(a, uint32(uv)+uint32(_consts[318])))
	PF = m.Env.PyDict_SetItem(m, PD, PE, bZ)
	a = m.M
	if !(uu <= PF) {
		p = b
		q = 1283
		r = 0
		s = uu
		t = bZ
		goto f
	}
	uw = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < uw {
		goto c1
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = ux
	if ux != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, bZ)
	a = m.M
c1:
	T = m.Env.PyDict_New(m)
	a = m.M
	if T == 0 {
		d = k
		c = b
		e = 1300
		goto a
	}
	fa = 1300
	uy = m.G1
	PG = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[303])))
	PH = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[168])))
	PI = m.Env.PyDict_SetItem(m, T, PG, PH)
	a = m.M
	if PI < 0 {
		i = fa
		j = T
		goto c
	}
	uz = m.G1
	PJ = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[304])))
	PK = *(*int32)(unsafe.Add(a, uint32(uz)+uint32(_consts[154])))
	PL = m.Env.PyDict_SetItem(m, T, PJ, PK)
	a = m.M
	if PL < 0 {
		i = fa
		j = T
		goto c
	}
	uA = m.G1
	PM = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[257])))
	PN = *(*int32)(unsafe.Add(a, uint32(uA)+uint32(_consts[216])))
	PO = m.Env.PyDict_SetItem(m, T, PM, PN)
	a = m.M
	if PO < 0 {
		i = fa
		j = T
		goto c
	}
	uB = m.G1
	PP = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[148])))
	PQ = *(*int32)(unsafe.Add(a, uint32(uB)+uint32(_consts[320])))
	PR = m.Env.PyDict_SetItem(m, T, PP, PQ)
	a = m.M
	if PR < 0 {
		i = fa
		j = T
		goto c
	}
	fb = m.G1
	PS = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[321])))
	uC = 0
	PT = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[151])))
	PU = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[7])))
	PV = *(*int32)(unsafe.Add(a, uint32(fb)+uint32(_consts[322])))
	b0 = Fn1800(m, fb+657152, 8, PS, uC, PT, PU, PV)
	a = m.M
	if b0 == uC {
		i = fa
		j = T
		goto c
	}
	PW = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = T
	fc = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < fc {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc + 1
	if fc == 1073741823 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = fc
	if fc != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
au:
	uD = m.G1
	PX = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[7])))
	PY = *(*int32)(unsafe.Add(a, uint32(uD)+uint32(_consts[321])))
	PZ = m.Env.PyDict_SetItem(m, PX, PY, b0)
	a = m.M
	if !(0 <= PZ) {
		f = b
		g = 1300
		h = b0
		goto b
	}
	uE = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < uE {
		goto c2
	}
	uF = uE + -1
	*(*int32)(unsafe.Add(a, uint32(b0))) = uF
	if uF != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, b0)
	a = m.M
c2:
	U = m.Env.PyDict_New(m)
	a = m.M
	if U == 0 {
		d = k
		c = b
		e = 1376
		goto a
	}
	fd = 1376
	uG = m.G1
	P0 = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[282])))
	P1 = *(*int32)(unsafe.Add(a, uint32(uG)+uint32(_consts[283])))
	P2 = m.Env.PyDict_SetItem(m, U, P0, P1)
	a = m.M
	if P2 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	uH = m.G1
	P3 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[323])))
	P4 = *(*int32)(unsafe.Add(a, uint32(uH)+uint32(_consts[120])))
	P5 = m.Env.PyDict_SetItem(m, U, P3, P4)
	a = m.M
	if P5 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	uI = m.G1
	P6 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[324])))
	P7 = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[114])))
	P8 = m.Env.PyDict_SetItem(m, U, P6, P7)
	a = m.M
	if P8 < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	uJ = m.G1
	P9 = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[148])))
	Qa = *(*int32)(unsafe.Add(a, uint32(uJ)+uint32(_consts[191])))
	Qb = m.Env.PyDict_SetItem(m, U, P9, Qa)
	a = m.M
	if Qb < 0 {
		f = b
		g = fd
		h = U
		goto b
	}
	fe = m.G1
	il = 0
	Qc = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[325])))
	Qd = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[151])))
	Qe = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[7])))
	Qf = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[326])))
	b1 = Fn1800(m, fe+657168, il, Qc, il, Qd, Qe, Qf)
	a = m.M
	if b1 == il {
		f = b
		g = fd
		h = U
		goto b
	}
	Qg = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b1)+76)) = U
	ff = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ff {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ff + 1
	if ff == 1073741823 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ff
	if ff != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
av:
	uK = 0
	uL = m.G1
	Qh = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[7])))
	Qi = *(*int32)(unsafe.Add(a, uint32(uL)+uint32(_consts[325])))
	Qj = m.Env.PyDict_SetItem(m, Qh, Qi, b1)
	a = m.M
	if !(uK <= Qj) {
		p = b
		q = 1376
		r = 0
		s = uK
		t = b1
		goto f
	}
	uM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < uM {
		goto c3
	}
	uN = uM + -1
	*(*int32)(unsafe.Add(a, uint32(b1))) = uN
	if uN != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, b1)
	a = m.M
c3:
	an = m.Env.PyDict_New(m)
	a = m.M
	if an == 0 {
		d = k
		c = b
		e = 1420
		goto a
	}
	gx = 1420
	uO = m.G1
	Qk = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[327])))
	Ql = *(*int32)(unsafe.Add(a, uint32(uO)+uint32(_consts[168])))
	Qm = m.Env.PyDict_SetItem(m, an, Qk, Ql)
	a = m.M
	if Qm < 0 {
		i = gx
		j = an
		goto c
	}
	uP = m.G1
	Qn = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[328])))
	Qo = *(*int32)(unsafe.Add(a, uint32(uP)+uint32(_consts[191])))
	Qp = m.Env.PyDict_SetItem(m, an, Qn, Qo)
	a = m.M
	if Qp < 0 {
		i = gx
		j = an
		goto c
	}
	uQ = m.G1
	Qq = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[148])))
	Qr = *(*int32)(unsafe.Add(a, uint32(uQ)+uint32(_consts[149])))
	Qs = m.Env.PyDict_SetItem(m, an, Qq, Qr)
	a = m.M
	if Qs < 0 {
		i = gx
		j = an
		goto c
	}
	fg = m.G1
	im = 0
	Qt = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[329])))
	Qu = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[151])))
	Qv = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[7])))
	Qw = *(*int32)(unsafe.Add(a, uint32(fg)+uint32(_consts[330])))
	b2 = Fn1800(m, fg+657184, im, Qt, im, Qu, Qv, Qw)
	a = m.M
	if b2 == im {
		i = gx
		j = an
		goto c
	}
	Qx = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b2)+76)) = an
	fh = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < fh {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fh + 1
	if fh == 1073741823 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = fh
	if fh != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, an)
	a = m.M
aw:
	uR = m.G1
	Qy = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[7])))
	Qz = *(*int32)(unsafe.Add(a, uint32(uR)+uint32(_consts[329])))
	QA = m.Env.PyDict_SetItem(m, Qy, Qz, b2)
	a = m.M
	if !(0 <= QA) {
		f = b
		g = 1420
		h = b2
		goto b
	}
	uS = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < uS {
		goto c4
	}
	uT = uS + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = uT
	if uT != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, b2)
	a = m.M
c4:
	V = m.Env.PyDict_New(m)
	a = m.M
	if V == 0 {
		d = k
		c = b
		e = 1480
		goto a
	}
	fi = 1480
	uU = m.G1
	QB = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[327])))
	QC = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[168])))
	QD = m.Env.PyDict_SetItem(m, V, QB, QC)
	a = m.M
	if QD < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	uV = m.G1
	QE = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[205])))
	QF = *(*int32)(unsafe.Add(a, uint32(uV)+uint32(_consts[164])))
	QG = m.Env.PyDict_SetItem(m, V, QE, QF)
	a = m.M
	if QG < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	uW = m.G1
	QH = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[257])))
	QI = *(*int32)(unsafe.Add(a, uint32(uW)+uint32(_consts[216])))
	QJ = m.Env.PyDict_SetItem(m, V, QH, QI)
	a = m.M
	if QJ < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	uX = m.G1
	QK = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[148])))
	QL = *(*int32)(unsafe.Add(a, uint32(uX)+uint32(_consts[228])))
	QM = m.Env.PyDict_SetItem(m, V, QK, QL)
	a = m.M
	if QM < 0 {
		f = b
		g = fi
		h = V
		goto b
	}
	fj = m.G1
	in = 0
	QN = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[331])))
	QO = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[151])))
	QP = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[7])))
	QQ = *(*int32)(unsafe.Add(a, uint32(fj)+uint32(_consts[332])))
	b3 = Fn1800(m, fj+657200, in, QN, in, QO, QP, QQ)
	a = m.M
	if b3 == in {
		f = b
		g = fi
		h = V
		goto b
	}
	QR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+76)) = V
	fk = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < fk {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fk + 1
	if fk == 1073741823 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = fk
	if fk != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
ax:
	uY = 0
	uZ = m.G1
	QS = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[7])))
	QT = *(*int32)(unsafe.Add(a, uint32(uZ)+uint32(_consts[331])))
	QU = m.Env.PyDict_SetItem(m, QS, QT, b3)
	a = m.M
	if !(uY <= QU) {
		p = b
		q = 1480
		r = 0
		s = uY
		t = b3
		goto f
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < u0 {
		goto c5
	}
	u1 = u0 + -1
	*(*int32)(unsafe.Add(a, uint32(b3))) = u1
	if u1 != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
c5:
	a8 = m.Env.PyDict_New(m)
	a = m.M
	if a8 == 0 {
		d = k
		c = b
		e = 1572
		goto a
	}
	u2 = m.G1
	QV = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[174])))
	QW = *(*int32)(unsafe.Add(a, uint32(u2)+uint32(_consts[65])))
	QX = m.Env.PyDict_SetItem(m, a8, QV, QW)
	a = m.M
	if QX < 0 {
		goto G
	}
	u3 = m.G1
	QY = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[148])))
	QZ = *(*int32)(unsafe.Add(a, uint32(u3)+uint32(_consts[164])))
	Q0 = m.Env.PyDict_SetItem(m, a8, QY, QZ)
	a = m.M
	if Q0 < 0 {
		goto G
	}
	fl = m.G1
	io = 0
	Q1 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[333])))
	Q2 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[151])))
	Q3 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[7])))
	Q4 = *(*int32)(unsafe.Add(a, uint32(fl)+uint32(_consts[334])))
	b4 = Fn1800(m, fl+657216, io, Q1, io, Q2, Q3, Q4)
	a = m.M
	if b4 == io {
		goto G
	}
	Q5 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, b4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b4)+76)) = a8
	fm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < fm {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fm + 1
	if fm == 1073741823 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(a8))) = fm
	if fm != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ay:
	u4 = m.G1
	Q6 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[7])))
	Q7 = *(*int32)(unsafe.Add(a, uint32(u4)+uint32(_consts[333])))
	Q8 = m.Env.PyDict_SetItem(m, Q6, Q7, b4)
	a = m.M
	if !(0 <= Q8) {
		f = b
		g = 1572
		h = b4
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < u5 {
		goto c6
	}
	u6 = u5 + -1
	*(*int32)(unsafe.Add(a, uint32(b4))) = u6
	if u6 != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, b4)
	a = m.M
c6:
	aR = m.Env.PyDict_New(m)
	a = m.M
	if aR == 0 {
		d = k
		c = b
		e = 1577
		goto a
	}
	u7 = 1577
	Q9 = m.G1
	Ra = *(*int32)(unsafe.Add(a, uint32(Q9)+uint32(_consts[335])))
	Rb = m.G11
	Rc = m.Env.PyDict_SetItem(m, aR, Ra, Rb)
	a = m.M
	if Rc < 0 {
		f = b
		g = u7
		h = aR
		goto b
	}
	aS = m.Env.PyDict_New(m)
	a = m.M
	if aS == 0 {
		f = b
		g = u7
		h = aR
		goto b
	}
	u8 = m.G1
	Rd = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[174])))
	Re = *(*int32)(unsafe.Add(a, uint32(u8)+uint32(_consts[65])))
	Rf = m.Env.PyDict_SetItem(m, aS, Rd, Re)
	a = m.M
	if Rf < 0 {
		goto v
	}
	u9 = m.G1
	Rg = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[335])))
	Rh = *(*int32)(unsafe.Add(a, uint32(u9)+uint32(_consts[216])))
	Ri = m.Env.PyDict_SetItem(m, aS, Rg, Rh)
	a = m.M
	if Ri < 0 {
		goto v
	}
	va = m.G1
	Rj = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[148])))
	Rk = *(*int32)(unsafe.Add(a, uint32(va)+uint32(_consts[336])))
	Rl = m.Env.PyDict_SetItem(m, aS, Rj, Rk)
	a = m.M
	if Rl < 0 {
		goto v
	}
	fn = m.G1
	ip = 0
	Rm = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[337])))
	Rn = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[151])))
	Ro = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[7])))
	Rp = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[338])))
	a9 = Fn1800(m, fn+657232, ip, Rm, ip, Rn, Ro, Rp)
	a = m.M
	if a9 == ip {
		goto v
	}
	Rq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a9)+68)) = aR
	vb = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vb {
		goto d6
	}
	*(*int32)(unsafe.Add(a, uint32(aR))) = vb + 1
d6:
	*(*int32)(unsafe.Add(a, uint32(a9)+76)) = aS
	vc = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vc {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = vc + 1
d7:
	vd = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < vd {
		goto c7
	}
	ve = vd + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = ve
	if ve != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
c7:
	vf = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < vf {
		goto c8
	}
	vg = vf + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = vg
	if vg != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
c8:
	vh = m.G1
	Rr = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[7])))
	Rs = *(*int32)(unsafe.Add(a, uint32(vh)+uint32(_consts[337])))
	Rt = m.Env.PyDict_SetItem(m, Rr, Rs, a9)
	a = m.M
	if !(0 <= Rt) {
		aT = b
		aU = 1577
		aV = 0
		aW = a9
		goto o
	}
	vi = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < vi {
		goto c9
	}
	vj = vi + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = vj
	if vj != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
c9:
	dz = m.Env.PyDict_New(m)
	a = m.M
	if dz == 0 {
		goto d
	}
	vk = m.G1
	Ru = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[7])))
	Rv = *(*int32)(unsafe.Add(a, uint32(vk)+uint32(_consts[339])))
	Rw = m.Env.PyDict_SetItem(m, Ru, Rv, dz)
	a = m.M
	if !(0 <= Rw) {
		aT = b
		aU = 1
		aV = 0
		aW = dz
		goto o
	}
	vl = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < vl {
		bi = b
		goto m
	}
	vm = vl + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = vm
	if vm != 0 {
		bi = b
		goto m
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
	bi = b
	goto m
de:
	RE = m.Env.PyErr_Occurred(m)
	a = m.M
	if RE != 0 {
		bi = c
		goto m
	}
	RF = m.G1
	RG = m.G3
	RH = *(*int32)(unsafe.Add(a, uint32(RG)))
	m.Env.PyErr_SetString(m, RH, RF+18912)
	a = m.M
	bi = c
	goto m
dg:
	v7 = 0
	goto dh
}
func Fn9182(m *base.Module, l0 int32) int32 {
	a := m.M
	var wK, b, wL, iV, wM, wN, wO, iW, iX, fA, g5, iY, iZ, i0, i1, i2 int32
	var i3, g6, wP, wQ, wR, wS, g7, g8, i4, wT, i5, g9, wU, i6, wV, i7 int32
	var i8, i9, ja, jb, jc, jd, ha, T, d3, je, jf, hb, wW, wX, cd, fB int32
	var a5, wY, wZ, jg, jh, w0, ji, jj, hc, d4, w1, w2, hd, fC, he, hf int32
	var fD, fE, hg, hh, fF, hi, w3, w4, jk, jl, fG, w5, fH, jm, jn, w6 int32
	var jo, jp, hj, fI, jq, w7, jr, js, hk, hl, jt, ju, jv, jw, jx, hm int32
	var jy, w8, w9, xa, jz, fJ, xb, jA, jB, xc, jC, xd, jD, d5, jE, jF int32
	var jG, jH, xe, xf, jI, xg, xh, xi, xj, hn, xk, xl, xm, xn, ho, xo int32
	var xp, jJ, xq, xr, xs, xt, jK, xu, jL, xv, xw, hp, xx, xy, a6, xz int32
	var R, jM, ce, cf, xA, jN, xB, xC, hq, xD, xE, xF, hr, jO, d6, xG int32
	var xH, fK, hs, xI, jP, jQ, ht, fL, hu, hv, cg, jR, jS, xJ, xK, xL int32
	var jT, jU, xM, jV, xN, xO, hw, xP, xQ, xR, hx, jW, d7, xS, xT, fM int32
	var hy, xU, jX, jY, fN, hz, hA, hB, ch, jZ, xV, xW, xX, ci, j0, j1 int32
	var j2, j3, d8, xY, xZ, x0, x1, x2, cj, fO, j4, x3, x4, x5, j5, j6 int32
	var ak, fP, x6, x7, aD, fQ, x8, j7, x9, ya, U, yb, yc, j8, j9, ka int32
	var yd, ye, kb, kc, yf, yg, yh, kd, yi, yj, yk, yl, ke, hC, kf, ym int32
	var yn, a7, hD, hE, yo, kg, kh, yp, yq, yr, ki, kj, kk, kl, km, kn int32
	var ko, kp, ys, yt, ck, kq, kr, J, ks, kt, ku, f, hF, kv, kw, kx int32
	var g, ky, hG, kz, yu, yv, c, kA, yw, yx, kB, kC, yy, yz, kD, kE int32
	var kF, yA, yB, kG, fR, fS, yC, yD, cl, d9, yE, yF, yG, yH, cm, yI int32
	var kH, a8, kI, kJ, kK, kL, yJ, yK, yL, kM, yM, yN, kN, kO, kP, kQ int32
	var kR, ea, yO, yP, yQ, yR, aJ, yS, yT, yU, yV, kS, yW, yX, kT, kU int32
	var kV, kW, hH, kX, yY, yZ, cn, eb, y0, y1, y2, y3, co, y4, kY, ec int32
	var kZ, k0, k1, k2, hI, y5, y6, a9, k3, k4, y7, y8, y9, k5, za, zb int32
	var k6, k7, k8, k9, hJ, la, zc, zd, cp, ed, ze, zf, zg, zh, cq, zi int32
	var lb, ee, lc, ld, le, lf, hK, zj, zk, ba, lg, lh, zl, zm, zn, li int32
	var zo, zp, lj, lk, ll, lm, hL, fT, zq, zr, cr, ef, zs, zt, zu, zv int32
	var cs, zw, ln, bb, lo, lp, lq, lr, zx, zy, zz, ls, zA, zB, lt, lu int32
	var lv, lw, hM, fU, zC, zD, ct, eg, zE, zF, zG, zH, cu, zI, lx, bc int32
	var ly, lz, lA, lB, zJ, zK, zL, lC, zM, zN, lD, lE, lF, lG, hN, fV int32
	var zO, zP, cv, eh, zQ, zR, zS, zT, cw, lH, zU, lI, bd, lJ, lK, lL int32
	var lM, zV, zW, zX, lN, zY, zZ, lO, lP, lQ, lR, hO, fW, z0, z1, cx int32
	var ei, z2, z3, z4, z5, cy, z6, lS, be, lT, lU, lV, lW, z7, z8, z9 int32
	var lX, Aa, Ab, lY, lZ, l1, l2, l3, ej, Ac, Ad, Ae, Af, aK, Ag, Ah int32
	var Ai, Aj, l4, Ak, Al, l5, l6, l7, l8, l9, ek, Am, An, Ao, Ap, aL int32
	var Aq, Ar, As, At, ma, Au, Av, mb, mc, md, me, hP, fX, Aw, Ax, cz int32
	var el, Ay, Az, AA, AB, cA, AC, mf, bf, mg, mh, mi, mj, AD, AE, AF int32
	var mk, AG, AH, ml, mm, mn, mo, hQ, fY, AI, AJ, cB, em, AK, AL, AM int32
	var AN, cC, AO, mp, bg, mq, mr, ms, mt, AP, AQ, AR, mu, AS, AT, mv int32
	var mw, mx, my, hR, fZ, AU, AV, cD, en, AW, AX, AY, AZ, cE, A0, mz int32
	var bh, mA, mB, mC, mD, A1, A2, A3, mE, A4, A5, mF, mG, mH, mI, hS int32
	var f0, A6, A7, cF, eo, A8, A9, Ba, Bb, cG, Bc, mJ, bi, mK, mL, mM int32
	var mN, Bd, Be, Bf, mO, Bg, Bh, mP, mQ, mR, hT, f1, Bi, Bj, cH, ep int32
	var Bk, Bl, Bm, Bn, cI, Bo, mS, bj, mT, mU, mV, mW, Bp, Bq, Br, mX int32
	var Bs, Bt, mY, mZ, m0, hU, f2, Bu, Bv, cJ, eq, Bw, Bx, By, Bz, cK int32
	var BA, m1, bk, m2, m3, m4, m5, BB, BC, BD, m6, BE, BF, m7, m8, m9 int32
	var hV, f3, BG, BH, cL, er, BI, BJ, BK, BL, cM, BM, na, bl, nb, nc int32
	var nd, ne, BN, BO, BP, nf, BQ, BR, ng, nh, ni, hW, f4, BS, BT, cN int32
	var es, BU, BV, BW, BX, cO, BY, nj, bm, nk, nl, nm, nn, BZ, B0, B1 int32
	var no, B2, B3, np, nq, nr, hX, f5, B4, B5, cP, et, B6, B7, B8, B9 int32
	var cQ, Ca, ns, bn, nt, nu, nv, nw, Cb, Cc, Cd, nx, Ce, Cf, ny, nz int32
	var nA, hY, Cg, Ch, bo, Ci, nB, Cj, Ck, Cl, nC, nD, nE, nF, nG, nH int32
	var nI, nJ, Cm, Cn, aM, Co, nK, Cp, nL, Cq, Cr, cR, nM, nN, Cs, nO int32
	var f6, nP, nQ, nR, nS, Ct, Cu, cS, H, nT, nU, nV, nW, h, nX, nY int32
	var nZ, n0, i, n1, n2, hZ, n3, Cv, Cw, d, n4, n5, Cx, Cy, n6, n7 int32
	var n8, Cz, CA, n9, oa, ob, CB, CC, oc, f7, f8, CD, CE, cT, eu, CF int32
	var CG, CH, CI, cU, CJ, od, bp, oe, of, og, oh, CK, CL, CM, oi, CN int32
	var CO, oj, ok, ol, h0, f9, CP, CQ, cV, ev, CR, CS, CT, CU, cW, CV int32
	var om, bq, on, oo, op, oq, CW, CX, CY, or, CZ, C0, os, ot, ou, h1 int32
	var ga, C1, C2, cX, ew, C3, C4, C5, C6, cY, C7, ov, br, ow, ox, oy int32
	var oz, C8, C9, Da, oA, Db, Dc, oB, oC, oD, h2, gb, Dd, De, cZ, ex int32
	var Df, Dg, Dh, Di, c0, Dj, oE, bs, oF, oG, oH, oI, Dk, Dl, Dm, oJ int32
	var Dn, Do, oK, oL, oM, h3, gc, Dp, Dq, c1, ey, Dr, Ds, Dt, Du, bt int32
	var Dv, Dw, h4, oN, oO, bu, oP, oQ, oR, oS, Dx, Dy, Dz, oT, DA, DB int32
	var oU, oV, oW, oX, ez, DC, DD, DE, DF, aN, DG, DH, DI, DJ, oY, DK int32
	var DL, oZ, o0, o1, o2, eA, DM, DN, DO, DP, aO, DQ, DR, DS, DT, o3 int32
	var DU, DV, o4, o5, o6, h5, gd, DW, DX, c2, eB, DY, DZ, D0, D1, c3 int32
	var D2, o7, bv, o8, o9, pa, pb, D3, D4, D5, pc, D6, D7, pd, pe, pf int32
	var h6, ge, D8, D9, c4, eC, Ea, Eb, Ec, Ed, c5, Ee, pg, bw, ph, pi int32
	var pj, pk, Ef, Eg, Eh, pl, Ei, Ej, pm, pn, po, h7, gf, Ek, El, c6 int32
	var eD, Em, En, Eo, Ep, c7, Eq, pp, bx, pq, pr, ps, pt, Er, Es, Et int32
	var pu, Eu, Ev, pv, pw, px, h8, gg, Ew, Ex, c8, eE, Ey, Ez, EA, EB int32
	var c9, EC, py, by, pz, pA, pB, pC, ED, EE, EF, pD, EG, EH, pE, pF int32
	var pG, h9, gh, EI, EJ, da, eF, EK, EL, EM, EN, db, EO, pH, bz, pI int32
	var pJ, pK, pL, EP, EQ, ER, pM, ES, ET, pN, pO, pP, ia, gi, EU, EV int32
	var dc, eG, EW, EX, EY, EZ, dd, E0, pQ, bA, pR, pS, pT, pU, E1, E2 int32
	var E3, pV, E4, E5, pW, pX, pY, pZ, eH, E6, E7, E8, E9, aP, Fa, Fb int32
	var Fc, Fd, p0, Fe, Ff, p1, p2, p3, ib, eI, Fg, Fh, Fi, Fj, de, Fk int32
	var ic, Fl, Fm, bB, p4, p5, Fn, Fo, Fp, p6, Fq, Fr, p7, p8, p9, id int32
	var eJ, Fs, Ft, Fu, Fv, df, Fw, ie, Fx, Fy, bC, qa, qb, Fz, FA, FB int32
	var qc, FC, FD, qd, qe, qf, qg, eK, FE, FF, FG, FH, aQ, FI, FJ, FK int32
	var FL, qh, FM, FN, qi, qj, qk, ig, FO, FP, bD, FQ, ql, FR, FS, FT int32
	var qm, qn, qo, qp, qq, qr, qs, qt, FU, FV, aR, FW, qu, FX, qv, FY int32
	var FZ, dg, qw, qx, F0, qy, gj, qz, qA, qB, qC, F1, F2, dh, qD, qE int32
	var K, ih, qF, qG, qH, z, ii, qI, qJ, qK, A, qL, ij, qM, F3, F4 int32
	var q, ik, qN, F5, F6, qO, qP, F7, F8, qQ, qR, qS, F9, Ga, qT, gk int32
	var qU, Gb, Gc, di, eL, Gd, Ge, Gf, Gg, dj, gl, Gh, qV, eM, qW, qX int32
	var qY, qZ, il, Gi, Gj, bE, q0, q1, Gk, Gl, Gm, q2, Gn, Go, q3, q4 int32
	var q5, im, q6, Gp, Gq, dk, eN, Gr, Gs, Gt, Gu, dl, q7, Gv, q8, eO int32
	var q9, ra, rb, rc, in, Gw, Gx, bF, rd, re, Gy, Gz, GA, rf, GB, GC int32
	var rg, rh, ri, rj, eP, GD, GE, GF, GG, aS, GH, GI, GJ, GK, rk, GL int32
	var GM, rl, rm, rn, io, GN, GO, bG, GP, ro, GQ, GR, GS, rp, rq, rr int32
	var rs, rt, ru, rv, rw, GT, GU, dm, I, rx, ry, rz, rA, gm, j, bH int32
	var rB, rC, rD, k, gn, ip, iq, rE, GV, GW, e, GX, GY, rF, rG, GZ int32
	var G2, rH, rI, rJ, Ha, Hb, rK, gp, ir, Hc, Hd, dn, eQ, He, Hf, Hg int32
	var Hh, do, Hi, rL, bI, rM, rN, rO, rP, Hj, Hk, Hl, rQ, Hm, Hn, rR int32
	var rS, rT, rU, eR, Ho, Hp, Hq, Hr, aT, Hs, Ht, Hu, Hv, rV, Hw, Hx int32
	var rW, rX, rY, rZ, is, Hy, Hz, dp, eS, HA, HB, HC, HD, bJ, gq, HE int32
	var HF, it, r0, r1, bK, r2, r3, r4, r5, HG, HH, HI, r6, HJ, HK, r7 int32
	var r8, r9, sa, iu, HL, HM, dq, eT, HN, HO, HP, HQ, dr, HR, sb, bL int32
	var sc, sd, se, sf, HS, HT, HU, sg, HV, HW, sh, si, sj, sk, iv, HX int32
	var HY, ds, eU, HZ, H0, H1, H2, dt, sl, H3, sm, bM, sn, so, sp, sq int32
	var H4, H5, H6, sr, H7, H8, ss, st, su, sv, iw, H9, Ia, du, eV, Ib int32
	var Ic, Id, Ie, dv, gr, If, sw, bN, sx, sy, sz, sA, Ig, Ih, Ii, sB int32
	var Ij, Ik, sC, sD, sE, sF, ix, Il, Im, dw, eW, In, Io, Ip, Iq, dx int32
	var Ir, sG, bO, sH, sI, sJ, sK, Is, It, Iu, sL, Iv, Iw, sM, sN, sO int32
	var sP, iy, Ix, Iy, dy, eX, Iz, IA, IB, IC, dz, sQ, ID, sR, bP, sS int32
	var sT, sU, sV, IE, IF, IG, sW, IH, II, sX, sY, sZ, s0, iz, IJ, IK int32
	var dA, eY, IL, IM, IN, IO, dB, gs, IP, s1, bQ, s2, s3, s4, s5, IQ int32
	var IR, IS, s6, IT, IU, s7, s8, s9, ta, iA, IV, IW, dC, eZ, IX, IY int32
	var IZ, I0, dD, I1, tb, bR, tc, td, te, tf, I2, I3, I4, tg, I5, I6 int32
	var th, ti, tj, tk, iB, I7, I8, dE, e0, I9, Ja, Jb, Jc, dF, tl, Jd int32
	var tm, bS, tn, to, tp, tq, Je, Jf, Jg, tr, Jh, Ji, ts, tt, tu, tv int32
	var iC, Jj, Jk, dG, e1, Jl, Jm, Jn, Jo, dH, gt, Jp, tw, bT, tx, ty int32
	var tz, tA, Jq, Jr, Js, tB, Jt, Ju, tC, tD, tE, tF, iD, Jv, Jw, dI int32
	var e2, Jx, Jy, Jz, JA, dJ, JB, tG, bU, tH, tI, tJ, tK, JC, JD, JE int32
	var tL, JF, JG, tM, tN, tO, tP, iE, JH, JI, dK, e3, JJ, JK, JL, JM int32
	var dL, tQ, JN, tR, bV, tS, tT, tU, tV, JO, JP, JQ, tW, JR, JS, tX int32
	var tY, tZ, t0, e4, JT, JU, JV, JW, aU, JX, JY, JZ, J0, t1, J1, J2 int32
	var t2, t3, t4, t5, t6, e5, J3, J4, J5, J6, dM, J7, t7, J8, J9, bW int32
	var t8, t9, Ka, Kb, Kc, ua, Kd, Ke, ub, uc, ud, ue, uf, e6, Kf, Kg int32
	var Kh, Ki, dN, Kj, ug, Kk, Kl, bX, uh, ui, Km, Kn, Ko, uj, Kp, Kq int32
	var uk, ul, um, un, iF, Kr, Ks, bY, Kt, uo, up, Ku, Kv, Kw, uq, ur int32
	var us, ut, uu, uv, uw, ux, Kx, Ky, aV, Kz, uy, KA, uz, KB, KC, dO int32
	var iG, uA, uB, KD, uC, gu, uD, uE, uF, uG, dP, uH, uI, KE, KF, KG int32
	var uJ, uK, B, C, D, E, F, G, y, al, am, an, ao, ap, e7, e8 int32
	var e9, fa, fb, fc, dQ, dR, dS, dT, dU, dV, dW, uL, gv, gw, gx, gy int32
	var uM, uN, uO, uP, uQ, gz, uR, uS, uT, uU, uV, gA, t, u, v, w int32
	var x, uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va int32
	var vb, vc, aE, aF, aG, aH, aI, V, W, X, Y, Z, aa, vd, gB, gC int32
	var gD, gE, bZ, b0, b1, gF, ve, vf, vg, b2, b3, b4, b5, b6, L, N int32
	var O, P, Q, vh, l, n, o, p, dX, dY, dZ, d0, d1, d2, vi, iH int32
	var iI, iJ, iK, iL, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB int32
	var aC, fd, fe, ff, fg, fh, fi, fj, fk, vj, vk, iM, vl, vm, vn, vo int32
	var iN, gG, gH, gI, gJ, gK, gL, gM, vp, vq, vr, vs, vt, vu, vv, vw int32
	var vx, vy, vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM int32
	var vN, vO, vP, vQ, vR, vS, vT, vU, vV, gN, gO, KH, KI, KJ, KK, iO int32
	var iP, iQ, vW, vX, vY, vZ, v0, v1, v2, v3, v4, v5, v6, v7, v8, v9 int32
	var wa, wb, wc, wd, we, wf, wg, ab, ac, ad, S, ae, af, ag, ah, ai int32
	var aj, wh, wi, aW, aX, aY, aZ, a0, a1, a2, a3, a4, wj, wk, fl, fm int32
	var fn, fo, fp, fq, fr, fs, gP, gQ, gR, gS, gT, gU, gV, gW, wl, wm int32
	var ft, fu, fv, fw, fx, fy, fz, gX, gY, gZ, g0, g1, g2, g3, wn, wo int32
	var b7, b8, b9, ca, cb, cc, wp, wq, wr, ws, wt, wu, wv, ww, wx, wy int32
	var wz, KL, KM, KN, iR, iS, wA, wB, wC, wD, wE, r, s, KO, wF, KP int32
	var KQ, iT, wG, g4, KR, wH, wI, KS, KT, KU, KV, KW, KX, wJ, iU int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = wT, yo, yI, yS, y4, zi, zw, zI, zU, z6, Ag, Aq, AC, AO, A0, Bc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Bo, BA, BM, BY, Ca, Ci, CJ, CV, C7, Dj, Dv, DG, DQ, D2, Ee, Eq
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = EC, EO, E0, Fa, Fk, Fw, FI, FQ, Gh, Gv, GH, GP, Hi, Hs, HE, HR
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = H3, If, Ir, ID, IP, I1, Jd, Jp, JB, JN, JX, J7, Kj, Kt, KK
	wK = m.G0
	b = wK - 272
	m.G0 = b
	wL = m.G1
	iV = *(*int32)(unsafe.Add(a, uint32(wL)+uint32(_consts[340])))
	if iV == 0 {
		goto ds
	}
	if iV != l0 {
		goto dt
	}
	iU = 0
I:
	m.G0 = b + 272
	return iU
ds:
	iW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < iW {
		goto du
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = iW + 1
du:
	iX = m.G1
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[340]))) = l0
	fA = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iX)+uint32(_consts[341]))) = fA
	g5 = 0
	if fA != 0 {
		goto dv
	}
	r = g5
	s = 1
b:
	KO = m.G1
	wF = *(*int32)(unsafe.Add(a, uint32(KO)+uint32(_consts[340])))
	if wF == 0 {
		goto dw
	}
	KP = m.G1
	KQ = *(*int32)(unsafe.Add(a, uint32(KP)+uint32(_consts[341])))
	if r^1|base.B2i32(KQ == 0) != 0 {
		g4 = wF
		goto dx
	}
	iT = m.G1
	Fn9196(m, iT+17138, s, iT+1755)
	a = m.M
	wG = *(*int32)(unsafe.Add(a, uint32(iT)+uint32(_consts[340])))
	if wG == 0 {
		goto m
	}
	g4 = wG
dx:
	KR = m.G1
	*(*int32)(unsafe.Add(a, uint32(KR)+uint32(_consts[340]))) = 0
	wH = *(*int32)(unsafe.Add(a, uint32(g4)))
	if 1073741823 < wH {
		goto m
	}
	wI = wH + -1
	*(*int32)(unsafe.Add(a, uint32(g4))) = wI
	if wI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g4)
	a = m.M
m:
	KW = m.G1
	KX = *(*int32)(unsafe.Add(a, uint32(KW)+uint32(_consts[340])))
	if KX != 0 {
		goto dy
	}
	wJ = -1
dz:
	iU = wJ
	goto I
dt:
	wM = m.G1
	wN = m.G6
	wO = *(*int32)(unsafe.Add(a, uint32(wN)))
	m.Env.PyErr_SetString(m, wO, wM+89159)
	a = m.M
	iU = -1
	goto I
dv:
	iY = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 1073741823 < iY {
		goto dA
	}
	*(*int32)(unsafe.Add(a, uint32(fA))) = iY + 1
dA:
	iZ = m.G1
	i0 = m.Env.PyImport_AddModuleRef(m, iZ+18158)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(iZ)+uint32(_consts[342]))) = i0
	if i0 == 0 {
		r = g5
		s = 1
		goto b
	}
	i1 = m.G1
	i2 = m.Env.PyImport_AddModuleRef(m, i1+56585)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i1)+uint32(_consts[343]))) = i2
	if i2 == 0 {
		r = g5
		s = 1
		goto b
	}
	i3 = 0
	g6 = m.G1
	wP = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[340])))
	wQ = *(*int32)(unsafe.Add(a, uint32(g6)+uint32(_consts[342])))
	wR = m.Env.PyObject_SetAttrString(m, wP, g6+76223, wQ)
	a = m.M
	if !(i3 <= wR) {
		r = i3
		s = 1
		goto b
	}
	wS = m.G7
	g7 = *(*int32)(unsafe.Add(a, uint32(wS)))
	if g7&-65536 == 51314688 {
		goto dB
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = int32(uint32(g7) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+52))) = int32(uint32(g7)>>16) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 64424509443
	g8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = g8 + 17143
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g8 + 49329
	i4 = b + 64
	wT = m.Env.PyOS_snprintf(m, i4, int32(200), g8+66380, b+32)
	a = m.M
	i5 = 1
	g9 = 0
	wU = m.Env.PyErr_WarnEx(m, g9, i4, i5)
	a = m.M
	if wU < g9 {
		r = g9
		s = i5
		goto b
	}
dB:
	i6 = 0
	wV = m.G1
	i7 = m.Env.PyTuple_New(m, i6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(wV)+uint32(_consts[344]))) = i7
	if i7 == 0 {
		r = i6
		s = 1
		goto b
	}
	i8 = 0
	i9 = m.G1
	ja = m.Env.PyBytes_FromStringAndSize(m, i9+95378, i8)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i9)+uint32(_consts[345]))) = ja
	if ja == 0 {
		r = i8
		s = 1
		goto b
	}
	jb = 0
	jc = m.G1
	jd = m.Env.PyUnicode_FromStringAndSize(m, jc+95378, jb)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jc)+uint32(_consts[346]))) = jd
	if jd == 0 {
		r = jb
		s = 1
		goto b
	}
	ha = 0
	T = m.Env.PyBytes_FromStringAndSize(m, ha, int32(2940))
	a = m.M
	if T == ha {
		r = ha
		s = 1
		goto b
	}
	d3 = T + 16
	je = 0
	jf = je
	hb = je
dC:
	wW = m.G1
	wX = int32(*(*uint8)(unsafe.Add(a, uint32(wW+519232+hb))))
	cd = jf
	fB = wX | 65280
	a5 = hb + 1
dD:
	if fB&1 == 0 {
		goto dE
	}
	wY = m.G1
	wZ = int32(*(*uint8)(unsafe.Add(a, uint32(wY+519232+a5))))
	*(*uint8)(unsafe.Add(a, uint32(d3+cd))) = uint8(wZ)
	jg = 1
	fD = cd + jg
	fE = a5 + jg
dF:
	if 2940 <= uint32(fD) {
		goto dG
	}
	if fB&512 == 0 {
		jf = fD
		hb = fE
		goto dC
	}
	cd = fD
	fB = int32(uint32(fB) >> 1)
	a5 = fE
	goto dD
dG:
	if fE != 1687 {
		goto dH
	}
	hg = 0
	hh = hg
	fF = hg
	hi = hg
dI:
	w3 = m.G1
	w4 = int32(*(*uint16)(unsafe.Add(a, uint32(w3+518544+fF))))
	jk = w4 & 511
	jl = 0
	fG = m.Env.PyUnicode_DecodeUTF8(m, d3+hh, jk, jl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = fG
	if fG == jl {
		fH = fG
		goto J
	}
	if uint32(hi) < 8 {
		fH = fG
		goto J
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	w5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	fH = w5
J:
	if fH != 0 {
		goto dJ
	}
	jm = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jm {
		goto K
	}
	jn = jm + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jn
	if jn != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
K:
	wE = 1
dK:
	r = 0
	s = wE
	goto b
dE:
	jh = a5 + 2
	w0 = m.G1
	ji = w0 + 519232 + a5
	jj = int32(*(*int8)(unsafe.Add(a, uint32(ji))))
	hc = jj & 255
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(ji+1))))
	if jj <= -1 {
		goto dL
	}
	hd = jh
	fC = d4
	he = hc
L:
	hf = fC + 3
	if hf == 0 {
		goto dM
	}
	base.MemoryCopy(m, d3+cd, d3+(cd-(he+fC))+-3, hf)
dM:
	fD = hf + cd
	fE = hd
	goto dF
dL:
	if !(base.I32_extend8_s(d4) < 0) {
		hd = jh
		fC = d4 & 31
		he = d4<<2&384 + hc
		goto L
	}
	w1 = m.G1
	w2 = int32(*(*uint8)(unsafe.Add(a, uint32(w1+519232+a5+2))))
	hd = a5 + 3
	fC = w2
	he = d4<<7&16256 + hc
	goto L
M:
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	r = wC
	s = wD
	goto b
dH:
	KL = m.G1
	KM = m.G6
	KN = *(*int32)(unsafe.Add(a, uint32(KM)))
	m.Env.PyErr_SetString(m, KN, KL+64509)
	a = m.M
	iR = 1
	iS = 0
	wA = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < wA {
		r = iS
		s = iR
		goto b
	}
	wB = wA + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = wB
	if wB != 0 {
		r = iS
		s = iR
		goto b
	}
	wC = iS
	wD = iR
	goto M
dN:
	hj = jo
	fI = -80
dO:
	jq = m.G1
	w7 = int32(*(*uint8)(unsafe.Add(a, uint32(jq+519152+fI+80))))
	jr = w7 & 31
	js = m.Env.PyBytes_FromStringAndSize(m, d3+hj, jr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jq+916052+fI+992))) = js
	if js != 0 {
		goto dP
	}
	hk = 1
	hl = 0
	jt = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jt {
		r = hl
		s = hk
		goto b
	}
	ju = jt + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = ju
	if ju == 0 {
		wC = hl
		wD = hk
		goto M
	}
	r = hl
	s = hk
	goto b
dJ:
	w6 = m.G1
	*(*int32)(unsafe.Add(a, uint32(w6+916052+fF+312))) = fH
	jo = hh + jk
	jp = hi + 1
	if jp != 150 {
		hh = jo
		fF = fF + 4
		hi = jp
		goto dI
	}
	goto dN
dQ:
	jw = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < jw {
		goto N
	}
	jx = jw + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = jx
	if jx != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
N:
	hm = 312
dR:
	jy = 1
	w8 = m.G1
	w9 = *(*int32)(unsafe.Add(a, uint32(w8+916052+hm)))
	xa = m.Env.PyObject_Hash(m, w9)
	a = m.M
	if xa == -1 {
		wE = jy
		goto dK
	}
	jz = hm + 4
	if jz != 992 {
		hm = jz
		goto dR
	}
	fJ = 0
	xb = m.G1
	jA = m.Env.PyLong_FromLong(m, fJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xb)+uint32(_consts[347]))) = jA
	if jA == fJ {
		r = fJ
		s = jy
		goto b
	}
	jB = 1
	xc = m.G1
	jC = m.Env.PyLong_FromLong(m, jB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xc)+uint32(_consts[348]))) = jC
	if jC == 0 {
		r = fJ
		s = jB
		goto b
	}
	xd = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = xd
	jD = 1
	d5 = m.Env.PyTuple_Pack(m, jD, b+16)
	a = m.M
	if d5 == 0 {
		goto dS
	}
	jE = m.G1
	jF = Fn9183(m, 0, jE+774240, d5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(jE)+uint32(_consts[349]))) = jF
	jG = *(*int32)(unsafe.Add(a, uint32(d5)))
	if 1073741823 < jG {
		jI = jF
		goto dT
	}
	jH = jG + -1
	*(*int32)(unsafe.Add(a, uint32(d5))) = jH
	if jH != 0 {
		goto dU
	}
	m.Env.X_Py_Dealloc(m, d5)
	a = m.M
dU:
	xe = m.G1
	xf = *(*int32)(unsafe.Add(a, uint32(xe)+uint32(_consts[349])))
	jI = xf
dT:
	if jI != 0 {
		goto O
	}
dS:
	xg = m.Env.PyErr_Occurred(m)
	a = m.M
	if xg == 0 {
		goto O
	}
	r = jD
	s = 1
	goto b
dP:
	jv = fI + 4
	if jv != 0 {
		hj = hj + jr
		fI = jv
		goto dO
	}
	goto dQ
O:
	xh = m.Env.PyErr_Occurred(m)
	a = m.M
	if xh != 0 {
		goto n
	}
	xi = m.G1
	xj = *(*int32)(unsafe.Add(a, uint32(xi)+uint32(_consts[350])))
	if xj == 0 {
		goto dV
	}
	hn = m.G1
	xk = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[340])))
	xl = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[351])))
	xm = *(*int32)(unsafe.Add(a, uint32(hn)+uint32(_consts[352])))
	xn = m.Env.PyObject_SetAttr(m, xk, xl, xm)
	a = m.M
	if xn < 0 {
		goto n
	}
dV:
	ho = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if ho == 0 {
		goto n
	}
	xo = m.G1
	xp = m.Env.PyDict_GetItemString(m, ho, xo+17143)
	a = m.M
	if xp != 0 {
		goto dW
	}
	jJ = m.G1
	xq = *(*int32)(unsafe.Add(a, uint32(jJ)+uint32(_consts[340])))
	xr = m.Env.PyDict_SetItemString(m, ho, jJ+17143, xq)
	a = m.M
	if xr < 0 {
		goto n
	}
dW:
	xs = Fn9184(m)
	a = m.M
	if xs < 0 {
		goto n
	}
	xt = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xt
	jK = 1
	xu = m.G1
	jL = m.Env.PyTuple_FromArray(m, b+64, jK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(xu)+uint32(_consts[353]))) = jL
	if jL != 0 {
		goto dX
	}
	r = jK
	s = 1
	goto b
n:
	wz = 1
	r = wz
	s = wz
	goto b
dX:
	xv = Fn9185(m)
	a = m.M
	if xv < 0 {
		goto n
	}
	xw = Fn9186(m)
	a = m.M
	if xw < 0 {
		goto n
	}
	hp = m.G1
	xx = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xx
	xy = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[355])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xy
	a6 = 1
	xz = *(*int32)(unsafe.Add(a, uint32(hp)+uint32(_consts[356])))
	R = Fn9187(m, xz, b+64)
	a = m.M
	if R == 0 {
		r = a6
		s = 33
		goto b
	}
	jM = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[355])))
	cf = *(*int32)(unsafe.Add(a, uint32(jM)+uint32(_consts[354])))
	xA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(xA)+72))
	if jN == 0 {
		goto dY
	}
	xB = m.T0[jN].(func(*base.Module, int32, int32) int32)(m, R, cf)
	a = m.M
	hq = xB
dZ:
	if hq != 0 {
		cg = hq
		goto d0
	}
	xD = m.G4
	xE = *(*int32)(unsafe.Add(a, uint32(xD)))
	xF = m.Env.PyErr_ExceptionMatches(m, xE)
	a = m.M
	if xF == 0 {
		gO = cf
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	hr = 0
	jO = m.Env.PyModule_GetName(m, R)
	a = m.M
	if jO == hr {
		goto P
	}
	d6 = m.Env.PyUnicode_FromString(m, jO)
	a = m.M
	if d6 == 0 {
		goto P
	}
	xG = m.G1
	xH = *(*int32)(unsafe.Add(a, uint32(xG)+uint32(_consts[357])))
	fK = m.Env.PyUnicode_Concat(m, d6, xH)
	a = m.M
	if fK == 0 {
		jP = d6
		goto Q
	}
	hs = m.Env.PyUnicode_Concat(m, fK, cf)
	a = m.M
	if hs != 0 {
		goto d1
	}
	ht = d6
	fL = hr
	hu = 0
	hv = fK
R:
	Fn9181(m, hu)
	a = m.M
	Fn9181(m, hv)
	a = m.M
	Fn9181(m, ht)
	a = m.M
	if fL == 0 {
		gO = cf
		goto u
	}
	cg = fL
d0:
	jR = 0
	jS = 33
	xJ = m.G1
	xK = *(*int32)(unsafe.Add(a, uint32(xJ)+uint32(_consts[341])))
	xL = m.Env.PyDict_SetItem(m, xK, cf, cg)
	a = m.M
	if jR <= xL {
		goto d2
	}
	vL = jS
	vM = cg
	vN = R
	vO = 0
	vP = jR
d3:
	vQ = vL
	vR = vM
	vS = vN
	vT = vO
	vU = vP
	vV = 0
d4:
	gN = 0
	ab = vQ
	ac = vR
	ad = gN
	S = vS
	ae = vT
	af = gN
	ag = gN
	ah = vU
	ai = vV
	aj = gN
h:
	wh = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < wh {
		goto S
	}
	wi = wh + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = wi
	if wi != 0 {
		goto S
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
S:
	if ac == 0 {
		fl = ab
		fm = ad
		fn = ae
		fo = af
		fp = ag
		fq = ah
		fr = ai
		fs = aj
		goto z
	}
	aW = ab
	aX = ac
	aY = ad
	aZ = ae
	a0 = af
	a1 = ag
	a2 = ah
	a3 = ai
	a4 = aj
r:
	wj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < wj {
		fl = aW
		fm = aY
		fn = aZ
		fo = a0
		fp = a1
		fq = a2
		fr = a3
		fs = a4
		goto z
	}
	wk = wj + -1
	*(*int32)(unsafe.Add(a, uint32(aX))) = wk
	if wk != 0 {
		fl = aW
		fm = aY
		fn = aZ
		fo = a0
		fp = a1
		fq = a2
		fr = a3
		fs = a4
		goto z
	}
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	fl = aW
	fm = aY
	fn = aZ
	fo = a0
	fp = a1
	fq = a2
	fr = a3
	fs = a4
z:
	if fp == 0 {
		ft = fl
		fu = fm
		fv = fn
		fw = fo
		fx = fq
		fy = fr
		fz = fs
		goto A
	}
	gP = fl
	gQ = fm
	gR = fn
	gS = fo
	gT = fp
	gU = fq
	gV = fr
	gW = fs
d5:
	wl = *(*int32)(unsafe.Add(a, uint32(gT)))
	if 1073741823 < wl {
		ft = gP
		fu = gQ
		fv = gR
		fw = gS
		fx = gU
		fy = gV
		fz = gW
		goto A
	}
	wm = wl + -1
	*(*int32)(unsafe.Add(a, uint32(gT))) = wm
	if wm != 0 {
		ft = gP
		fu = gQ
		fv = gR
		fw = gS
		fx = gU
		fy = gV
		fz = gW
		goto A
	}
	m.Env.X_Py_Dealloc(m, gT)
	a = m.M
	ft = gP
	fu = gQ
	fv = gR
	fw = gS
	fx = gU
	fy = gV
	fz = gW
A:
	if fw == 0 {
		b7 = ft
		b8 = fu
		b9 = fv
		ca = fx
		cb = fy
		cc = fz
		goto B
	}
	gX = ft
	gY = fu
	gZ = fv
	g0 = fw
	g1 = fx
	g2 = fy
	g3 = fz
d6:
	wn = *(*int32)(unsafe.Add(a, uint32(g0)))
	if 1073741823 < wn {
		b7 = gX
		b8 = gY
		b9 = gZ
		ca = g1
		cb = g2
		cc = g3
		goto B
	}
	wo = wn + -1
	*(*int32)(unsafe.Add(a, uint32(g0))) = wo
	if wo != 0 {
		b7 = gX
		b8 = gY
		b9 = gZ
		ca = g1
		cb = g2
		cc = g3
		goto B
	}
	m.Env.X_Py_Dealloc(m, g0)
	a = m.M
	b7 = gX
	b8 = gY
	b9 = gZ
	ca = g1
	cb = g2
	cc = g3
B:
	if cc == 0 {
		goto C
	}
	wp = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < wp {
		goto C
	}
	wq = wp + -1
	*(*int32)(unsafe.Add(a, uint32(cc))) = wq
	if wq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, cc)
	a = m.M
C:
	if b8 == 0 {
		goto D
	}
	wr = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < wr {
		goto D
	}
	ws = wr + -1
	*(*int32)(unsafe.Add(a, uint32(b8))) = ws
	if ws != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, b8)
	a = m.M
D:
	if cb == 0 {
		goto E
	}
	wt = *(*int32)(unsafe.Add(a, uint32(cb)))
	if 1073741823 < wt {
		goto E
	}
	wu = wt + -1
	*(*int32)(unsafe.Add(a, uint32(cb))) = wu
	if wu != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, cb)
	a = m.M
E:
	if ca == 0 {
		goto F
	}
	wv = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < wv {
		goto F
	}
	ww = wv + -1
	*(*int32)(unsafe.Add(a, uint32(ca))) = ww
	if ww != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ca)
	a = m.M
F:
	if b9 == 0 {
		r = a6
		s = b7
		goto b
	}
	wx = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < wx {
		r = a6
		s = b7
		goto b
	}
	wy = wx + -1
	*(*int32)(unsafe.Add(a, uint32(b9))) = wy
	if wy != 0 {
		r = a6
		s = b7
		goto b
	}
	m.Env.X_Py_Dealloc(m, b9)
	a = m.M
	r = a6
	s = b7
	goto b
dY:
	xC = m.Env.PyObject_GetAttr(m, R, cf)
	a = m.M
	hq = xC
	goto dZ
T:
	wg = 0
	ab = v8
	ac = wg
	ad = v9
	S = wa
	ae = wb
	af = wc
	ag = wg
	ah = wd
	ai = we
	aj = wf
	goto h
U:
	v7 = 0
	v8 = v1
	v9 = v2
	wa = v3
	wb = v4
	wc = v7
	wd = v5
	we = v6
	wf = v7
	goto T
V:
	v0 = 0
	v1 = vW
	v2 = v0
	v3 = vX
	v4 = vY
	v5 = vZ
	v6 = v0
	goto U
G:
	vW = iO
	vX = iP
	vY = iQ
	vZ = 0
	goto V
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = gO
	KH = m.G1
	KI = m.G3
	KJ = *(*int32)(unsafe.Add(a, uint32(KI)))
	KK = m.Env.PyErr_Format(m, KJ, KH+84550, b)
	a = m.M
	iO = 33
	iP = R
	iQ = 0
	goto G
Q:
	jQ = 0
	ht = jP
	fL = hr
	hu = jQ
	hv = jQ
	goto R
P:
	jP = 0
	goto Q
d1:
	xI = m.Env.PyImport_GetModule(m, hs)
	a = m.M
	ht = d6
	fL = xI
	hu = hs
	hv = fK
	goto R
d2:
	jT = *(*int32)(unsafe.Add(a, uint32(cg)))
	if 1073741823 < jT {
		goto W
	}
	jU = jT + -1
	*(*int32)(unsafe.Add(a, uint32(cg))) = jU
	if jU != 0 {
		goto W
	}
	m.Env.X_Py_Dealloc(m, cg)
	a = m.M
W:
	xM = *(*int32)(unsafe.Add(a, uint32(R)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(xM)+72))
	if jV == 0 {
		goto d7
	}
	xN = m.T0[jV].(func(*base.Module, int32, int32) int32)(m, R, ce)
	a = m.M
	hw = xN
d8:
	if hw != 0 {
		ch = hw
		goto X
	}
	xP = m.G4
	xQ = *(*int32)(unsafe.Add(a, uint32(xP)))
	xR = m.Env.PyErr_ExceptionMatches(m, xQ)
	a = m.M
	if xR != 0 {
		goto d9
	}
	gO = ce
	goto u
d7:
	xO = m.Env.PyObject_GetAttr(m, R, ce)
	a = m.M
	hw = xO
	goto d8
X:
	jZ = 0
	xV = m.G1
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+uint32(_consts[341])))
	xX = m.Env.PyDict_SetItem(m, xW, ce, ch)
	a = m.M
	if jZ <= xX {
		goto ea
	}
	ci = 0
	ab = jS
	ac = ch
	ad = ci
	S = R
	ae = ci
	af = jZ
	ag = ci
	ah = ci
	ai = ci
	aj = ci
	goto h
d9:
	m.Env.PyErr_Clear(m)
	a = m.M
	hx = 0
	jW = m.Env.PyModule_GetName(m, R)
	a = m.M
	if jW == hx {
		goto Y
	}
	d7 = m.Env.PyUnicode_FromString(m, jW)
	a = m.M
	if d7 == 0 {
		goto Y
	}
	xS = m.G1
	xT = *(*int32)(unsafe.Add(a, uint32(xS)+uint32(_consts[357])))
	fM = m.Env.PyUnicode_Concat(m, d7, xT)
	a = m.M
	if fM == 0 {
		jX = d7
		goto Z
	}
	hy = m.Env.PyUnicode_Concat(m, fM, ce)
	a = m.M
	if hy != 0 {
		goto eb
	}
	fN = hx
	hz = 0
	hA = d7
	hB = fM
aa:
	Fn9181(m, hz)
	a = m.M
	Fn9181(m, hB)
	a = m.M
	Fn9181(m, hA)
	a = m.M
	if fN != 0 {
		ch = fN
		goto X
	}
	gO = ce
	goto u
Z:
	jY = 0
	fN = hx
	hz = jY
	hA = jX
	hB = jY
	goto aa
Y:
	jX = 0
	goto Z
eb:
	xU = m.Env.PyImport_GetModule(m, hy)
	a = m.M
	fN = xU
	hz = hy
	hA = d7
	hB = fM
	goto aa
ea:
	j0 = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 1073741823 < j0 {
		goto ab
	}
	j1 = j0 + -1
	*(*int32)(unsafe.Add(a, uint32(ch))) = j1
	if j1 != 0 {
		goto ab
	}
	m.Env.X_Py_Dealloc(m, ch)
	a = m.M
ab:
	j2 = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < j2 {
		goto ac
	}
	j3 = j2 + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = j3
	if j3 != 0 {
		goto ac
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
ac:
	d8 = m.G1
	xY = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[358])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = xY
	xZ = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[359])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = xZ
	x0 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x0
	x1 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[361])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x1
	x2 = *(*int32)(unsafe.Add(a, uint32(d8)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x2
	cj = Fn9188(m, b+64, 5)
	a = m.M
	if cj == 0 {
		r = a6
		s = 35
		goto b
	}
	fO = 0
	j4 = m.G1
	x3 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[341])))
	x4 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[363])))
	x5 = m.Env.PyDict_SetItem(m, x3, x4, cj)
	a = m.M
	if !(fO <= x5) {
		iO = 35
		iP = cj
		iQ = fO
		goto G
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(cj)))
	if 1073741823 < j5 {
		goto ad
	}
	j6 = j5 + -1
	*(*int32)(unsafe.Add(a, uint32(cj))) = j6
	if j6 != 0 {
		goto ad
	}
	m.Env.X_Py_Dealloc(m, cj)
	a = m.M
ad:
	ak = m.Env.PyDict_New(m)
	a = m.M
	if ak == 0 {
		r = a6
		s = 37
		goto b
	}
	fP = 37
	x6 = m.G1
	x7 = *(*int32)(unsafe.Add(a, uint32(x6)+uint32(_consts[354])))
	aD = Fn9189(m, x7)
	a = m.M
	if aD == 0 {
		iO = fP
		iP = ak
		iQ = fO
		goto G
	}
	fQ = m.G1
	x8 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[344])))
	j7 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[358])))
	x9 = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[364])))
	ya = *(*int32)(unsafe.Add(a, uint32(fQ)+uint32(_consts[365])))
	U = Fn9190(m, aD, x8, j7, j7, ak, x9, ya)
	a = m.M
	if U == 0 {
		vL = fP
		vM = aD
		vN = ak
		vO = fO
		vP = 0
		goto d3
	}
	yb = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yc = m.G9
	j8 = m.G1
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[344])))
	ka = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[366])))
	if yb != yc {
		goto ec
	}
	yd = m.Env.PyDict_SetItem(m, U, ka, j9)
	a = m.M
	kb = yd
ed:
	kc = 0
	if kc <= kb {
		goto ee
	}
	hD = 43
	hE = kc
ae:
	vp = hD
	vq = aD
	vr = ak
	vs = hE
	vt = U
	vu = 0
ef:
	vv = vp
	vw = vq
	vx = vr
	vy = vs
	vz = vt
	vA = vu
	vB = 0
eg:
	vC = vv
	vD = vw
	vE = 0
	vF = vx
	vG = vy
	vH = vz
	vI = vA
	vJ = vB
eh:
	vK = 0
	ab = vC
	ac = vD
	ad = vE
	S = vF
	ae = vG
	af = vK
	ag = vH
	ah = vI
	ai = vJ
	aj = vK
	goto h
ec:
	ye = m.Env.PyObject_SetItem(m, U, ka, j9)
	a = m.M
	kb = ye
	goto ed
ei:
	yo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, a7)
	a = m.M
	kg = 0
	kh = m.G1
	yp = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[341])))
	yq = *(*int32)(unsafe.Add(a, uint32(kh)+uint32(_consts[358])))
	yr = m.Env.PyDict_SetItem(m, yp, yq, a7)
	a = m.M
	if yr < kg {
		gG = fP
		gH = aD
		gI = kg
		gJ = ak
		gK = a7
		gL = U
		goto v
	}
	ki = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < ki {
		goto af
	}
	kj = ki + -1
	*(*int32)(unsafe.Add(a, uint32(a7))) = kj
	if kj != 0 {
		goto af
	}
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
af:
	kk = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < kk {
		goto ag
	}
	kl = kk + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = kl
	if kl != 0 {
		goto ag
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
ag:
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < km {
		goto ah
	}
	kn = km + -1
	*(*int32)(unsafe.Add(a, uint32(aD))) = kn
	if kn != 0 {
		goto ah
	}
	m.Env.X_Py_Dealloc(m, aD)
	a = m.M
ah:
	ko = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < ko {
		goto ai
	}
	kp = ko + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = kp
	if kp != 0 {
		goto ai
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
ai:
	ys = m.G1
	yt = *(*int32)(unsafe.Add(a, uint32(ys)+uint32(_consts[358])))
	ck = Fn9189(m, yt)
	a = m.M
	if ck != 0 {
		goto ej
	}
	r = 1
	s = 57
	goto b
ee:
	yf = *(*int32)(unsafe.Add(a, uint32(U)+4))
	yg = m.G9
	yh = m.G1
	kd = *(*int32)(unsafe.Add(a, uint32(yh)+uint32(_consts[367])))
	if yf != yg {
		goto ek
	}
	yi = m.G5
	yj = m.Env.PyDict_SetItem(m, U, kd, yi)
	a = m.M
	ke = yj
el:
	hC = 0
	if hC <= ke {
		goto em
	}
	hD = 46
	hE = hC
	goto ae
ek:
	yk = m.G5
	yl = m.Env.PyObject_SetItem(m, U, kd, yk)
	a = m.M
	ke = yl
	goto el
em:
	kf = m.G1
	ym = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[358])))
	yn = *(*int32)(unsafe.Add(a, uint32(kf)+uint32(_consts[344])))
	a7 = Fn9191(m, aD, ym, yn, U, ak, 1)
	a = m.M
	if a7 != 0 {
		goto ei
	}
	hD = fP
	hE = hC
	goto ae
v:
	gM = 0
	ab = gG
	ac = gH
	ad = gI
	S = gJ
	ae = gM
	af = gK
	ag = gL
	ah = gM
	ai = gM
	aj = gM
	goto h
ej:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ck
	kq = 0
	kr = 57
	J = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if J == 0 {
		vW = kr
		vX = ck
		vY = 0
		vZ = kq
		goto V
	}
	ks = *(*int32)(unsafe.Add(a, uint32(ck)))
	if 1073741823 < ks {
		goto aj
	}
	kt = ks + -1
	*(*int32)(unsafe.Add(a, uint32(ck))) = kt
	if kt != 0 {
		goto aj
	}
	m.Env.X_Py_Dealloc(m, ck)
	a = m.M
aj:
	ku = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ku {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ku + 1
en:
	f = Fn9192(m, J)
	a = m.M
	if f != 0 {
		goto eo
	}
	hF = 0
	vk = kr
	iM = J
	vl = hF
	vm = hF
	vn = kq
	vo = hF
ep:
	iN = 0
	ab = vk
	ac = iM
	ad = vl
	S = iM
	ae = vm
	af = iN
	ag = iN
	ah = vn
	ai = vo
	aj = iN
	goto h
eo:
	kv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kv {
		goto ak
	}
	kw = kv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kw
	if kw != 0 {
		goto ak
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
ak:
	kx = 0
	g = Fn9193(m, kx, f)
	a = m.M
	if g != 0 {
		goto eq
	}
	al = 57
	am = J
	an = kx
	ao = f
	ap = 0
k:
	e7 = al
	e8 = am
	e9 = 0
	fa = an
	fb = ao
	fc = ap
w:
	dQ = e7
	dR = e8
	dS = e9
	dT = fa
	dU = fb
	dV = 0
	dW = fc
s:
	uL = 0
	aW = dQ
	aX = dR
	aY = dS
	aZ = uL
	a0 = dT
	a1 = dU
	a2 = uL
	a3 = dV
	a4 = dW
	goto r
t:
	vj = 0
	ab = fd
	ac = vj
	ad = fe
	S = ff
	ae = fg
	af = fh
	ag = fi
	ah = fj
	ai = fk
	aj = vj
	goto h
i:
	fd = aw
	fe = 0
	ff = ax
	fg = ay
	fh = az
	fi = aA
	fj = aB
	fk = aC
	goto t
j:
	aw = aq
	ax = ar
	ay = as
	az = at
	aA = au
	aB = av
	aC = 0
	goto i
H:
	aq = iH
	ar = iI
	as = iJ
	at = iK
	au = iL
	av = 0
	goto j
q:
	vi = 0
	fd = dX
	fe = dY
	ff = dZ
	fg = d0
	fh = d1
	fi = d2
	fj = vi
	fk = vi
	goto t
a:
	iH = l
	iI = n
	iJ = 0
	iK = o
	iL = p
	goto H
f:
	vh = 0
	aw = L
	ax = N
	ay = vh
	az = O
	aA = P
	aB = vh
	aC = Q
	goto i
o:
	aq = b2
	ar = b3
	as = 0
	at = b4
	au = b5
	av = b6
	goto j
al:
	aw = ve
	ax = g
	ay = 0
	az = c
	aA = f
	aB = vf
	aC = vg
	goto i
p:
	gF = 0
	ab = bZ
	ac = b0
	ad = b1
	S = g
	ae = gF
	af = c
	ag = f
	ah = gF
	ai = gF
	aj = gF
	goto h
x:
	gE = 0
	ab = gB
	ac = gC
	ad = gE
	S = g
	ae = gE
	af = c
	ag = f
	ah = gE
	ai = gE
	aj = gD
	goto h
g:
	vd = 0
	fd = V
	fe = W
	ff = X
	fg = vd
	fh = Y
	fi = Z
	fj = vd
	fk = aa
	goto t
l:
	dX = aE
	dY = aF
	dZ = aG
	d0 = 0
	d1 = aH
	d2 = aI
	goto q
am:
	vc = 0
	ab = u4
	ac = u5
	ad = vc
	S = u6
	ae = u7
	af = u8
	ag = u9
	ah = va
	ai = vb
	aj = vc
	goto h
an:
	u4 = uX
	u5 = uY
	u6 = uZ
	u7 = u0
	u8 = u1
	u9 = u2
	va = u3
	vb = 0
	goto am
c:
	uW = 0
	uX = t
	uY = u
	uZ = v
	u0 = uW
	u1 = w
	u2 = x
	u3 = uW
	goto an
ao:
	r = 1
	s = 169
	goto b
ap:
	gA = 0
	gX = uT
	gY = gA
	gZ = gA
	g0 = uU
	g1 = gA
	g2 = gA
	g3 = uV
	goto d6
aq:
	uT = uR
	uU = uS
	uV = 0
	goto ap
ar:
	gz = 0
	gP = uN
	gQ = gz
	gR = uO
	gS = gz
	gT = uP
	gU = uQ
	gV = gz
	gW = gz
	goto d5
y:
	uM = 0
	aq = gv
	ar = gw
	as = uM
	at = gx
	au = gy
	av = uM
	goto j
as:
	r = 1
	s = 289
	goto b
eq:
	ky = 0
	hG = m.G1
	kz = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[359])))
	yu = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[364])))
	yv = *(*int32)(unsafe.Add(a, uint32(hG)+uint32(_consts[368])))
	c = Fn9190(m, g, f, kz, kz, ky, yu, yv)
	a = m.M
	if c == 0 {
		vp = 57
		vq = J
		vr = g
		vs = 0
		vt = f
		vu = ky
		goto ef
	}
	if f == J {
		goto at
	}
	kA = 0
	yw = m.G1
	yx = m.Env.PyDict_SetItemString(m, c, yw+76538, J)
	a = m.M
	if kA <= yx {
		goto at
	}
	B = 57
	C = J
	D = g
	E = c
	F = f
	G = kA
e:
	uX = B
	uY = C
	uZ = D
	u0 = 0
	u1 = E
	u2 = F
	u3 = G
	goto an
d:
	al = y
	am = e
	an = j
	ao = k
	ap = 0
	goto k
at:
	kB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < kB {
		goto au
	}
	kC = kB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = kC
	if kC != 0 {
		goto au
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
au:
	yy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yz = m.G9
	kD = m.G1
	kE = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[344])))
	kF = *(*int32)(unsafe.Add(a, uint32(kD)+uint32(_consts[366])))
	if yy != yz {
		goto er
	}
	yA = m.Env.PyDict_SetItem(m, c, kF, kE)
	a = m.M
	kG = yA
es:
	fR = 0
	if fR <= kG {
		goto et
	}
	iH = 68
	iI = g
	iJ = fR
	iK = c
	iL = f
	goto H
er:
	yB = m.Env.PyObject_SetItem(m, c, kF, kE)
	a = m.M
	kG = yB
	goto es
et:
	fS = 70
	yC = m.G1
	yD = *(*int32)(unsafe.Add(a, uint32(yC)+uint32(_consts[355])))
	cl = Fn9189(m, yD)
	a = m.M
	if cl == 0 {
		iH = fS
		iI = g
		iJ = fR
		iK = c
		iL = f
		goto H
	}
	d9 = m.G1
	yE = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[369])))
	yF = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[364])))
	yG = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[341])))
	yH = *(*int32)(unsafe.Add(a, uint32(d9)+uint32(_consts[370])))
	cm = Fn9194(m, d9+773344, yE, yF, yG, yH)
	a = m.M
	if cm == 0 {
		dX = fS
		dY = cl
		dZ = g
		d0 = fR
		d1 = c
		d2 = f
		goto q
	}
	yI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cm)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cm
	kH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kH
	a8 = Fn9195(m, cl, b+68, -2147483647, kH)
	a = m.M
	kI = *(*int32)(unsafe.Add(a, uint32(cm)))
	if 1073741823 < kI {
		goto av
	}
	kJ = kI + -1
	*(*int32)(unsafe.Add(a, uint32(cm))) = kJ
	if kJ != 0 {
		goto av
	}
	m.Env.X_Py_Dealloc(m, cm)
	a = m.M
av:
	kK = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < kK {
		goto aw
	}
	kL = kK + -1
	*(*int32)(unsafe.Add(a, uint32(cl))) = kL
	if kL != 0 {
		goto aw
	}
	m.Env.X_Py_Dealloc(m, cl)
	a = m.M
aw:
	if a8 == 0 {
		l = fS
		n = g
		o = c
		p = f
		goto a
	}
	yJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yK = m.G9
	yL = m.G1
	kM = *(*int32)(unsafe.Add(a, uint32(yL)+uint32(_consts[371])))
	if yJ != yK {
		goto eu
	}
	yM = m.Env.PyDict_SetItem(m, c, kM, a8)
	a = m.M
	kN = yM
ev:
	kO = 0
	if kN < kO {
		gG = fS
		gH = a8
		gI = kO
		gJ = g
		gK = c
		gL = f
		goto v
	}
	kP = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < kP {
		goto ax
	}
	kQ = kP + -1
	*(*int32)(unsafe.Add(a, uint32(a8))) = kQ
	if kQ != 0 {
		goto ax
	}
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
ax:
	kR = 74
	ea = m.G1
	yO = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[372])))
	yP = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[364])))
	yQ = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[341])))
	yR = *(*int32)(unsafe.Add(a, uint32(ea)+uint32(_consts[373])))
	aJ = Fn9194(m, ea+773360, yO, yP, yQ, yR)
	a = m.M
	if aJ == 0 {
		l = kR
		n = g
		o = c
		p = f
		goto a
	}
	yS = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aJ)
	a = m.M
	yT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yU = m.G9
	yV = m.G1
	kS = *(*int32)(unsafe.Add(a, uint32(yV)+uint32(_consts[374])))
	if yT != yU {
		goto ew
	}
	yW = m.Env.PyDict_SetItem(m, c, kS, aJ)
	a = m.M
	kT = yW
ex:
	kU = 0
	if kT < kU {
		gG = kR
		gH = aJ
		gI = kU
		gJ = g
		gK = c
		gL = f
		goto v
	}
	kV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < kV {
		goto ay
	}
	kW = kV + -1
	*(*int32)(unsafe.Add(a, uint32(aJ))) = kW
	if kW != 0 {
		goto ay
	}
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
ay:
	hH = 0
	kX = 79
	yY = m.G1
	yZ = *(*int32)(unsafe.Add(a, uint32(yY)+uint32(_consts[355])))
	cn = Fn9189(m, yZ)
	a = m.M
	if cn == hH {
		L = kX
		N = g
		O = c
		P = f
		Q = hH
		goto f
	}
	eb = m.G1
	y0 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[375])))
	y1 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[364])))
	y2 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[341])))
	y3 = *(*int32)(unsafe.Add(a, uint32(eb)+uint32(_consts[376])))
	co = Fn9194(m, eb+773376, y0, y1, y2, y3)
	a = m.M
	if co != 0 {
		goto ey
	}
	aw = 78
	ax = g
	ay = 0
	az = c
	aA = f
	aB = cn
	aC = hH
	goto i
eu:
	yN = m.Env.PyObject_SetItem(m, c, kM, a8)
	a = m.M
	kN = yN
	goto ev
ew:
	yX = m.Env.PyObject_SetItem(m, c, kS, aJ)
	a = m.M
	kT = yX
	goto ex
ey:
	y4 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, co)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = co
	kY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = kY
	ec = Fn9195(m, cn, b+68, -2147483647, kY)
	a = m.M
	kZ = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < kZ {
		goto az
	}
	k0 = kZ + -1
	*(*int32)(unsafe.Add(a, uint32(co))) = k0
	if k0 != 0 {
		goto az
	}
	m.Env.X_Py_Dealloc(m, co)
	a = m.M
az:
	k1 = *(*int32)(unsafe.Add(a, uint32(cn)))
	if 1073741823 < k1 {
		goto aA
	}
	k2 = k1 + -1
	*(*int32)(unsafe.Add(a, uint32(cn))) = k2
	if k2 != 0 {
		goto aA
	}
	m.Env.X_Py_Dealloc(m, cn)
	a = m.M
aA:
	if ec == 0 {
		l = kX
		n = g
		o = c
		p = f
		goto a
	}
	hI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hI
	y5 = m.G1
	y6 = *(*int32)(unsafe.Add(a, uint32(y5)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ec
	a9 = Fn9195(m, y6, b+68, -2147483647, hI)
	a = m.M
	k3 = *(*int32)(unsafe.Add(a, uint32(ec)))
	if 1073741823 < k3 {
		goto aB
	}
	k4 = k3 + -1
	*(*int32)(unsafe.Add(a, uint32(ec))) = k4
	if k4 != 0 {
		goto aB
	}
	m.Env.X_Py_Dealloc(m, ec)
	a = m.M
aB:
	if a9 == 0 {
		aq = 78
		ar = g
		as = 0
		at = c
		au = f
		av = hI
		goto j
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y8 = m.G9
	y9 = m.G1
	k5 = *(*int32)(unsafe.Add(a, uint32(y9)+uint32(_consts[378])))
	if y7 != y8 {
		goto ez
	}
	za = m.Env.PyDict_SetItem(m, c, k5, a9)
	a = m.M
	k6 = za
eA:
	k7 = 0
	if k7 <= k6 {
		goto eB
	}
	bZ = 78
	b0 = a9
	b1 = k7
	goto p
ez:
	zb = m.Env.PyObject_SetItem(m, c, k5, a9)
	a = m.M
	k6 = zb
	goto eA
eB:
	k8 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < k8 {
		goto aC
	}
	k9 = k8 + -1
	*(*int32)(unsafe.Add(a, uint32(a9))) = k9
	if k9 != 0 {
		goto aC
	}
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
aC:
	hJ = 0
	la = 88
	zc = m.G1
	zd = *(*int32)(unsafe.Add(a, uint32(zc)+uint32(_consts[355])))
	cp = Fn9189(m, zd)
	a = m.M
	if cp == hJ {
		b2 = la
		b3 = g
		b4 = c
		b5 = f
		b6 = hJ
		goto o
	}
	ed = m.G1
	ze = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[379])))
	zf = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[364])))
	zg = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[341])))
	zh = *(*int32)(unsafe.Add(a, uint32(ed)+uint32(_consts[380])))
	cq = Fn9194(m, ed+773392, ze, zf, zg, zh)
	a = m.M
	if cq == 0 {
		aq = 87
		ar = g
		as = cp
		at = c
		au = f
		av = hJ
		goto j
	}
	zi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cq
	lb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lb
	ee = Fn9195(m, cp, b+68, -2147483647, lb)
	a = m.M
	lc = *(*int32)(unsafe.Add(a, uint32(cq)))
	if 1073741823 < lc {
		goto aD
	}
	ld = lc + -1
	*(*int32)(unsafe.Add(a, uint32(cq))) = ld
	if ld != 0 {
		goto aD
	}
	m.Env.X_Py_Dealloc(m, cq)
	a = m.M
aD:
	le = *(*int32)(unsafe.Add(a, uint32(cp)))
	if 1073741823 < le {
		goto aE
	}
	lf = le + -1
	*(*int32)(unsafe.Add(a, uint32(cp))) = lf
	if lf != 0 {
		goto aE
	}
	m.Env.X_Py_Dealloc(m, cp)
	a = m.M
aE:
	if ee == 0 {
		l = la
		n = g
		o = c
		p = f
		goto a
	}
	hK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = hK
	zj = m.G1
	zk = *(*int32)(unsafe.Add(a, uint32(zj)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ee
	ba = Fn9195(m, zk, b+68, -2147483647, hK)
	a = m.M
	lg = *(*int32)(unsafe.Add(a, uint32(ee)))
	if 1073741823 < lg {
		goto aF
	}
	lh = lg + -1
	*(*int32)(unsafe.Add(a, uint32(ee))) = lh
	if lh != 0 {
		goto aF
	}
	m.Env.X_Py_Dealloc(m, ee)
	a = m.M
aF:
	if ba == 0 {
		aq = 87
		ar = g
		as = 0
		at = c
		au = f
		av = hK
		goto j
	}
	zl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zm = m.G9
	zn = m.G1
	li = *(*int32)(unsafe.Add(a, uint32(zn)+uint32(_consts[381])))
	if zl != zm {
		goto eC
	}
	zo = m.Env.PyDict_SetItem(m, c, li, ba)
	a = m.M
	lj = zo
eD:
	lk = 0
	if lk <= lj {
		goto eE
	}
	bZ = 87
	b0 = ba
	b1 = lk
	goto p
eC:
	zp = m.Env.PyObject_SetItem(m, c, li, ba)
	a = m.M
	lj = zp
	goto eD
eE:
	ll = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ll {
		goto aG
	}
	lm = ll + -1
	*(*int32)(unsafe.Add(a, uint32(ba))) = lm
	if lm != 0 {
		goto aG
	}
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
aG:
	hL = 0
	fT = 96
	zq = m.G1
	zr = *(*int32)(unsafe.Add(a, uint32(zq)+uint32(_consts[355])))
	cr = Fn9189(m, zr)
	a = m.M
	if cr == hL {
		b2 = fT
		b3 = g
		b4 = c
		b5 = f
		b6 = hL
		goto o
	}
	ef = m.G1
	zs = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[382])))
	zt = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[364])))
	zu = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[341])))
	zv = *(*int32)(unsafe.Add(a, uint32(ef)+uint32(_consts[383])))
	cs = Fn9194(m, ef+773408, zs, zt, zu, zv)
	a = m.M
	if cs == 0 {
		ve = fT
		vf = hL
		vg = cr
		goto al
	}
	zw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cs)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cs
	ln = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ln
	bb = Fn9195(m, cr, b+68, -2147483647, ln)
	a = m.M
	lo = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < lo {
		goto aH
	}
	lp = lo + -1
	*(*int32)(unsafe.Add(a, uint32(cs))) = lp
	if lp != 0 {
		goto aH
	}
	m.Env.X_Py_Dealloc(m, cs)
	a = m.M
aH:
	lq = *(*int32)(unsafe.Add(a, uint32(cr)))
	if 1073741823 < lq {
		goto aI
	}
	lr = lq + -1
	*(*int32)(unsafe.Add(a, uint32(cr))) = lr
	if lr != 0 {
		goto aI
	}
	m.Env.X_Py_Dealloc(m, cr)
	a = m.M
aI:
	if bb == 0 {
		l = fT
		n = g
		o = c
		p = f
		goto a
	}
	zx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zy = m.G9
	zz = m.G1
	ls = *(*int32)(unsafe.Add(a, uint32(zz)+uint32(_consts[384])))
	if zx != zy {
		goto eF
	}
	zA = m.Env.PyDict_SetItem(m, c, ls, bb)
	a = m.M
	lt = zA
eG:
	lu = 0
	if lt < lu {
		bZ = fT
		b0 = bb
		b1 = lu
		goto p
	}
	lv = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < lv {
		goto aJ
	}
	lw = lv + -1
	*(*int32)(unsafe.Add(a, uint32(bb))) = lw
	if lw != 0 {
		goto aJ
	}
	m.Env.X_Py_Dealloc(m, bb)
	a = m.M
aJ:
	hM = 0
	fU = 101
	zC = m.G1
	zD = *(*int32)(unsafe.Add(a, uint32(zC)+uint32(_consts[355])))
	ct = Fn9189(m, zD)
	a = m.M
	if ct == hM {
		b2 = fU
		b3 = g
		b4 = c
		b5 = f
		b6 = hM
		goto o
	}
	eg = m.G1
	zE = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[385])))
	zF = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[364])))
	zG = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[341])))
	zH = *(*int32)(unsafe.Add(a, uint32(eg)+uint32(_consts[386])))
	cu = Fn9194(m, eg+773424, zE, zF, zG, zH)
	a = m.M
	if cu != 0 {
		goto eH
	}
	aq = fU
	ar = g
	as = ct
	at = c
	au = f
	av = hM
	goto j
eF:
	zB = m.Env.PyObject_SetItem(m, c, ls, bb)
	a = m.M
	lt = zB
	goto eG
eH:
	zI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cu)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cu
	lx = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lx
	bc = Fn9195(m, ct, b+68, -2147483647, lx)
	a = m.M
	ly = *(*int32)(unsafe.Add(a, uint32(cu)))
	if 1073741823 < ly {
		goto aK
	}
	lz = ly + -1
	*(*int32)(unsafe.Add(a, uint32(cu))) = lz
	if lz != 0 {
		goto aK
	}
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
aK:
	lA = *(*int32)(unsafe.Add(a, uint32(ct)))
	if 1073741823 < lA {
		goto aL
	}
	lB = lA + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = lB
	if lB != 0 {
		goto aL
	}
	m.Env.X_Py_Dealloc(m, ct)
	a = m.M
aL:
	if bc == 0 {
		l = fU
		n = g
		o = c
		p = f
		goto a
	}
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zK = m.G9
	zL = m.G1
	lC = *(*int32)(unsafe.Add(a, uint32(zL)+uint32(_consts[387])))
	if zJ != zK {
		goto eI
	}
	zM = m.Env.PyDict_SetItem(m, c, lC, bc)
	a = m.M
	lD = zM
eJ:
	lE = 0
	if lD < lE {
		bZ = fU
		b0 = bc
		b1 = lE
		goto p
	}
	lF = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < lF {
		goto aM
	}
	lG = lF + -1
	*(*int32)(unsafe.Add(a, uint32(bc))) = lG
	if lG != 0 {
		goto aM
	}
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
aM:
	hN = 0
	fV = 106
	zO = m.G1
	zP = *(*int32)(unsafe.Add(a, uint32(zO)+uint32(_consts[355])))
	cv = Fn9189(m, zP)
	a = m.M
	if cv == hN {
		b2 = fV
		b3 = g
		b4 = c
		b5 = f
		b6 = hN
		goto o
	}
	eh = m.G1
	zQ = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[388])))
	zR = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[364])))
	zS = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[341])))
	zT = *(*int32)(unsafe.Add(a, uint32(eh)+uint32(_consts[389])))
	cw = Fn9194(m, eh+773440, zQ, zR, zS, zT)
	a = m.M
	if cw != 0 {
		goto eK
	}
	lH = 0
	fd = fV
	fe = cv
	ff = g
	fg = lH
	fh = c
	fi = f
	fj = hN
	fk = lH
	goto t
eI:
	zN = m.Env.PyObject_SetItem(m, c, lC, bc)
	a = m.M
	lD = zN
	goto eJ
eK:
	zU = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cw
	lI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lI
	bd = Fn9195(m, cv, b+68, -2147483647, lI)
	a = m.M
	lJ = *(*int32)(unsafe.Add(a, uint32(cw)))
	if 1073741823 < lJ {
		goto aN
	}
	lK = lJ + -1
	*(*int32)(unsafe.Add(a, uint32(cw))) = lK
	if lK != 0 {
		goto aN
	}
	m.Env.X_Py_Dealloc(m, cw)
	a = m.M
aN:
	lL = *(*int32)(unsafe.Add(a, uint32(cv)))
	if 1073741823 < lL {
		goto aO
	}
	lM = lL + -1
	*(*int32)(unsafe.Add(a, uint32(cv))) = lM
	if lM != 0 {
		goto aO
	}
	m.Env.X_Py_Dealloc(m, cv)
	a = m.M
aO:
	if bd == 0 {
		l = fV
		n = g
		o = c
		p = f
		goto a
	}
	zV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zW = m.G9
	zX = m.G1
	lN = *(*int32)(unsafe.Add(a, uint32(zX)+uint32(_consts[390])))
	if zV != zW {
		goto eL
	}
	zY = m.Env.PyDict_SetItem(m, c, lN, bd)
	a = m.M
	lO = zY
eM:
	lP = 0
	if lO < lP {
		bZ = fV
		b0 = bd
		b1 = lP
		goto p
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < lQ {
		goto aP
	}
	lR = lQ + -1
	*(*int32)(unsafe.Add(a, uint32(bd))) = lR
	if lR != 0 {
		goto aP
	}
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
aP:
	hO = 0
	fW = 111
	z0 = m.G1
	z1 = *(*int32)(unsafe.Add(a, uint32(z0)+uint32(_consts[355])))
	cx = Fn9189(m, z1)
	a = m.M
	if cx == hO {
		b2 = fW
		b3 = g
		b4 = c
		b5 = f
		b6 = hO
		goto o
	}
	ei = m.G1
	z2 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[391])))
	z3 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[364])))
	z4 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[341])))
	z5 = *(*int32)(unsafe.Add(a, uint32(ei)+uint32(_consts[392])))
	cy = Fn9194(m, ei+773456, z2, z3, z4, z5)
	a = m.M
	if cy == 0 {
		ve = fW
		vf = hO
		vg = cx
		goto al
	}
	z6 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cy)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cy
	lS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = lS
	be = Fn9195(m, cx, b+68, -2147483647, lS)
	a = m.M
	lT = *(*int32)(unsafe.Add(a, uint32(cy)))
	if 1073741823 < lT {
		goto aQ
	}
	lU = lT + -1
	*(*int32)(unsafe.Add(a, uint32(cy))) = lU
	if lU != 0 {
		goto aQ
	}
	m.Env.X_Py_Dealloc(m, cy)
	a = m.M
aQ:
	lV = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < lV {
		goto aR
	}
	lW = lV + -1
	*(*int32)(unsafe.Add(a, uint32(cx))) = lW
	if lW != 0 {
		goto aR
	}
	m.Env.X_Py_Dealloc(m, cx)
	a = m.M
aR:
	if be == 0 {
		l = fW
		n = g
		o = c
		p = f
		goto a
	}
	z7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z8 = m.G9
	z9 = m.G1
	lX = *(*int32)(unsafe.Add(a, uint32(z9)+uint32(_consts[393])))
	if z7 != z8 {
		goto eN
	}
	Aa = m.Env.PyDict_SetItem(m, c, lX, be)
	a = m.M
	lY = Aa
eO:
	lZ = 0
	if lY < lZ {
		bZ = fW
		b0 = be
		b1 = lZ
		goto p
	}
	l1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < l1 {
		goto aS
	}
	l2 = l1 + -1
	*(*int32)(unsafe.Add(a, uint32(be))) = l2
	if l2 != 0 {
		goto aS
	}
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
aS:
	l3 = 116
	ej = m.G1
	Ac = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[394])))
	Ad = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[364])))
	Ae = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[341])))
	Af = *(*int32)(unsafe.Add(a, uint32(ej)+uint32(_consts[395])))
	aK = Fn9194(m, ej+773472, Ac, Ad, Ae, Af)
	a = m.M
	if aK == 0 {
		l = l3
		n = g
		o = c
		p = f
		goto a
	}
	Ag = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aK)
	a = m.M
	Ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Ai = m.G9
	Aj = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(Aj)+uint32(_consts[396])))
	if Ah != Ai {
		goto eP
	}
	Ak = m.Env.PyDict_SetItem(m, c, l4, aK)
	a = m.M
	l5 = Ak
eQ:
	l6 = 0
	if l5 < l6 {
		bZ = l3
		b0 = aK
		b1 = l6
		goto p
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < l7 {
		goto aT
	}
	l8 = l7 + -1
	*(*int32)(unsafe.Add(a, uint32(aK))) = l8
	if l8 != 0 {
		goto aT
	}
	m.Env.X_Py_Dealloc(m, aK)
	a = m.M
aT:
	l9 = 120
	ek = m.G1
	Am = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[397])))
	An = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[364])))
	Ao = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[341])))
	Ap = *(*int32)(unsafe.Add(a, uint32(ek)+uint32(_consts[398])))
	aL = Fn9194(m, ek+773488, Am, An, Ao, Ap)
	a = m.M
	if aL == 0 {
		l = l9
		n = g
		o = c
		p = f
		goto a
	}
	Aq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aL)
	a = m.M
	Ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	As = m.G9
	At = m.G1
	ma = *(*int32)(unsafe.Add(a, uint32(At)+uint32(_consts[399])))
	if Ar != As {
		goto eR
	}
	Au = m.Env.PyDict_SetItem(m, c, ma, aL)
	a = m.M
	mb = Au
eS:
	mc = 0
	if mb < mc {
		gB = l9
		gC = aL
		gD = mc
		goto x
	}
	md = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < md {
		goto aU
	}
	me = md + -1
	*(*int32)(unsafe.Add(a, uint32(aL))) = me
	if me != 0 {
		goto aU
	}
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
aU:
	hP = 0
	fX = 124
	Aw = m.G1
	Ax = *(*int32)(unsafe.Add(a, uint32(Aw)+uint32(_consts[355])))
	cz = Fn9189(m, Ax)
	a = m.M
	if cz == hP {
		L = fX
		N = g
		O = c
		P = f
		Q = hP
		goto f
	}
	el = m.G1
	Ay = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[400])))
	Az = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[364])))
	AA = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[341])))
	AB = *(*int32)(unsafe.Add(a, uint32(el)+uint32(_consts[401])))
	cA = Fn9194(m, el+773504, Ay, Az, AA, AB)
	a = m.M
	if cA != 0 {
		goto eT
	}
	aw = fX
	ax = g
	ay = cz
	az = c
	aA = f
	aB = 0
	aC = hP
	goto i
eL:
	zZ = m.Env.PyObject_SetItem(m, c, lN, bd)
	a = m.M
	lO = zZ
	goto eM
eN:
	Ab = m.Env.PyObject_SetItem(m, c, lX, be)
	a = m.M
	lY = Ab
	goto eO
eP:
	Al = m.Env.PyObject_SetItem(m, c, l4, aK)
	a = m.M
	l5 = Al
	goto eQ
eR:
	Av = m.Env.PyObject_SetItem(m, c, ma, aL)
	a = m.M
	mb = Av
	goto eS
eT:
	AC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cA
	mf = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mf
	bf = Fn9195(m, cz, b+68, -2147483647, mf)
	a = m.M
	mg = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 1073741823 < mg {
		goto aV
	}
	mh = mg + -1
	*(*int32)(unsafe.Add(a, uint32(cA))) = mh
	if mh != 0 {
		goto aV
	}
	m.Env.X_Py_Dealloc(m, cA)
	a = m.M
aV:
	mi = *(*int32)(unsafe.Add(a, uint32(cz)))
	if 1073741823 < mi {
		goto aW
	}
	mj = mi + -1
	*(*int32)(unsafe.Add(a, uint32(cz))) = mj
	if mj != 0 {
		goto aW
	}
	m.Env.X_Py_Dealloc(m, cz)
	a = m.M
aW:
	if bf == 0 {
		l = fX
		n = g
		o = c
		p = f
		goto a
	}
	AD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AE = m.G9
	AF = m.G1
	mk = *(*int32)(unsafe.Add(a, uint32(AF)+uint32(_consts[402])))
	if AD != AE {
		goto eU
	}
	AG = m.Env.PyDict_SetItem(m, c, mk, bf)
	a = m.M
	ml = AG
eV:
	mm = 0
	if ml < mm {
		gB = fX
		gC = bf
		gD = mm
		goto x
	}
	mn = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < mn {
		goto aX
	}
	mo = mn + -1
	*(*int32)(unsafe.Add(a, uint32(bf))) = mo
	if mo != 0 {
		goto aX
	}
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
aX:
	hQ = 0
	fY = 129
	AI = m.G1
	AJ = *(*int32)(unsafe.Add(a, uint32(AI)+uint32(_consts[355])))
	cB = Fn9189(m, AJ)
	a = m.M
	if cB == hQ {
		L = fY
		N = g
		O = c
		P = f
		Q = hQ
		goto f
	}
	em = m.G1
	AK = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[403])))
	AL = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[364])))
	AM = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[341])))
	AN = *(*int32)(unsafe.Add(a, uint32(em)+uint32(_consts[404])))
	cC = Fn9194(m, em+773520, AK, AL, AM, AN)
	a = m.M
	if cC == 0 {
		V = fY
		W = cB
		X = g
		Y = c
		Z = f
		aa = hQ
		goto g
	}
	AO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cC)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cC
	mp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mp
	bg = Fn9195(m, cB, b+68, -2147483647, mp)
	a = m.M
	mq = *(*int32)(unsafe.Add(a, uint32(cC)))
	if 1073741823 < mq {
		goto aY
	}
	mr = mq + -1
	*(*int32)(unsafe.Add(a, uint32(cC))) = mr
	if mr != 0 {
		goto aY
	}
	m.Env.X_Py_Dealloc(m, cC)
	a = m.M
aY:
	ms = *(*int32)(unsafe.Add(a, uint32(cB)))
	if 1073741823 < ms {
		goto aZ
	}
	mt = ms + -1
	*(*int32)(unsafe.Add(a, uint32(cB))) = mt
	if mt != 0 {
		goto aZ
	}
	m.Env.X_Py_Dealloc(m, cB)
	a = m.M
aZ:
	if bg == 0 {
		l = fY
		n = g
		o = c
		p = f
		goto a
	}
	AP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	AQ = m.G9
	AR = m.G1
	mu = *(*int32)(unsafe.Add(a, uint32(AR)+uint32(_consts[405])))
	if AP != AQ {
		goto eW
	}
	AS = m.Env.PyDict_SetItem(m, c, mu, bg)
	a = m.M
	mv = AS
eX:
	mw = 0
	if mv < mw {
		gB = fY
		gC = bg
		gD = mw
		goto x
	}
	mx = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < mx {
		goto a0
	}
	my = mx + -1
	*(*int32)(unsafe.Add(a, uint32(bg))) = my
	if my != 0 {
		goto a0
	}
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
a0:
	hR = 0
	fZ = 134
	AU = m.G1
	AV = *(*int32)(unsafe.Add(a, uint32(AU)+uint32(_consts[355])))
	cD = Fn9189(m, AV)
	a = m.M
	if cD == hR {
		aE = fZ
		aF = hR
		aG = g
		aH = c
		aI = f
		goto l
	}
	en = m.G1
	AW = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[406])))
	AX = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[364])))
	AY = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[341])))
	AZ = *(*int32)(unsafe.Add(a, uint32(en)+uint32(_consts[407])))
	cE = Fn9194(m, en+773536, AW, AX, AY, AZ)
	a = m.M
	if cE == 0 {
		V = fZ
		W = hR
		X = g
		Y = c
		Z = f
		aa = cD
		goto g
	}
	A0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cE)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cE
	mz = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mz
	bh = Fn9195(m, cD, b+68, -2147483647, mz)
	a = m.M
	mA = *(*int32)(unsafe.Add(a, uint32(cE)))
	if 1073741823 < mA {
		goto a1
	}
	mB = mA + -1
	*(*int32)(unsafe.Add(a, uint32(cE))) = mB
	if mB != 0 {
		goto a1
	}
	m.Env.X_Py_Dealloc(m, cE)
	a = m.M
a1:
	mC = *(*int32)(unsafe.Add(a, uint32(cD)))
	if 1073741823 < mC {
		goto a2
	}
	mD = mC + -1
	*(*int32)(unsafe.Add(a, uint32(cD))) = mD
	if mD != 0 {
		goto a2
	}
	m.Env.X_Py_Dealloc(m, cD)
	a = m.M
a2:
	if bh == 0 {
		l = fZ
		n = g
		o = c
		p = f
		goto a
	}
	A1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A2 = m.G9
	A3 = m.G1
	mE = *(*int32)(unsafe.Add(a, uint32(A3)+uint32(_consts[408])))
	if A1 != A2 {
		goto eY
	}
	A4 = m.Env.PyDict_SetItem(m, c, mE, bh)
	a = m.M
	mF = A4
eZ:
	mG = 0
	if mF < mG {
		gB = fZ
		gC = bh
		gD = mG
		goto x
	}
	mH = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < mH {
		goto a3
	}
	mI = mH + -1
	*(*int32)(unsafe.Add(a, uint32(bh))) = mI
	if mI != 0 {
		goto a3
	}
	m.Env.X_Py_Dealloc(m, bh)
	a = m.M
a3:
	hS = 0
	f0 = 139
	A6 = m.G1
	A7 = *(*int32)(unsafe.Add(a, uint32(A6)+uint32(_consts[355])))
	cF = Fn9189(m, A7)
	a = m.M
	if cF == hS {
		L = f0
		N = g
		O = c
		P = f
		Q = hS
		goto f
	}
	eo = m.G1
	A8 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[409])))
	A9 = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[364])))
	Ba = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[341])))
	Bb = *(*int32)(unsafe.Add(a, uint32(eo)+uint32(_consts[410])))
	cG = Fn9194(m, eo+773552, A8, A9, Ba, Bb)
	a = m.M
	if cG != 0 {
		goto e0
	}
	aw = f0
	ax = g
	ay = cF
	az = c
	aA = f
	aB = 0
	aC = hS
	goto i
eU:
	AH = m.Env.PyObject_SetItem(m, c, mk, bf)
	a = m.M
	ml = AH
	goto eV
eW:
	AT = m.Env.PyObject_SetItem(m, c, mu, bg)
	a = m.M
	mv = AT
	goto eX
eY:
	A5 = m.Env.PyObject_SetItem(m, c, mE, bh)
	a = m.M
	mF = A5
	goto eZ
e0:
	Bc = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cG)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cG
	mJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mJ
	bi = Fn9195(m, cF, b+68, -2147483647, mJ)
	a = m.M
	mK = *(*int32)(unsafe.Add(a, uint32(cG)))
	if 1073741823 < mK {
		goto a4
	}
	mL = mK + -1
	*(*int32)(unsafe.Add(a, uint32(cG))) = mL
	if mL != 0 {
		goto a4
	}
	m.Env.X_Py_Dealloc(m, cG)
	a = m.M
a4:
	mM = *(*int32)(unsafe.Add(a, uint32(cF)))
	if 1073741823 < mM {
		goto a5
	}
	mN = mM + -1
	*(*int32)(unsafe.Add(a, uint32(cF))) = mN
	if mN != 0 {
		goto a5
	}
	m.Env.X_Py_Dealloc(m, cF)
	a = m.M
a5:
	if bi == 0 {
		l = f0
		n = g
		o = c
		p = f
		goto a
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Be = m.G9
	Bf = m.G1
	mO = *(*int32)(unsafe.Add(a, uint32(Bf)+uint32(_consts[411])))
	if Bd != Be {
		goto e1
	}
	Bg = m.Env.PyDict_SetItem(m, c, mO, bi)
	a = m.M
	mP = Bg
e2:
	if mP < 0 {
		t = f0
		u = bi
		v = g
		w = c
		x = f
		goto c
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < mQ {
		goto a6
	}
	mR = mQ + -1
	*(*int32)(unsafe.Add(a, uint32(bi))) = mR
	if mR != 0 {
		goto a6
	}
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
a6:
	hT = 0
	f1 = 144
	Bi = m.G1
	Bj = *(*int32)(unsafe.Add(a, uint32(Bi)+uint32(_consts[355])))
	cH = Fn9189(m, Bj)
	a = m.M
	if cH == hT {
		L = f1
		N = g
		O = c
		P = f
		Q = hT
		goto f
	}
	ep = m.G1
	Bk = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[412])))
	Bl = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[364])))
	Bm = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[341])))
	Bn = *(*int32)(unsafe.Add(a, uint32(ep)+uint32(_consts[413])))
	cI = Fn9194(m, ep+773568, Bk, Bl, Bm, Bn)
	a = m.M
	if cI == 0 {
		V = f1
		W = cH
		X = g
		Y = c
		Z = f
		aa = hT
		goto g
	}
	Bo = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cI)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cI
	mS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = mS
	bj = Fn9195(m, cH, b+68, -2147483647, mS)
	a = m.M
	mT = *(*int32)(unsafe.Add(a, uint32(cI)))
	if 1073741823 < mT {
		goto a7
	}
	mU = mT + -1
	*(*int32)(unsafe.Add(a, uint32(cI))) = mU
	if mU != 0 {
		goto a7
	}
	m.Env.X_Py_Dealloc(m, cI)
	a = m.M
a7:
	mV = *(*int32)(unsafe.Add(a, uint32(cH)))
	if 1073741823 < mV {
		goto a8
	}
	mW = mV + -1
	*(*int32)(unsafe.Add(a, uint32(cH))) = mW
	if mW != 0 {
		goto a8
	}
	m.Env.X_Py_Dealloc(m, cH)
	a = m.M
a8:
	if bj == 0 {
		l = f1
		n = g
		o = c
		p = f
		goto a
	}
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Bq = m.G9
	Br = m.G1
	mX = *(*int32)(unsafe.Add(a, uint32(Br)+uint32(_consts[414])))
	if Bp != Bq {
		goto e3
	}
	Bs = m.Env.PyDict_SetItem(m, c, mX, bj)
	a = m.M
	mY = Bs
e4:
	if mY < 0 {
		t = f1
		u = bj
		v = g
		w = c
		x = f
		goto c
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < mZ {
		goto a9
	}
	m0 = mZ + -1
	*(*int32)(unsafe.Add(a, uint32(bj))) = m0
	if m0 != 0 {
		goto a9
	}
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
a9:
	hU = 0
	f2 = 149
	Bu = m.G1
	Bv = *(*int32)(unsafe.Add(a, uint32(Bu)+uint32(_consts[355])))
	cJ = Fn9189(m, Bv)
	a = m.M
	if cJ == hU {
		aE = f2
		aF = hU
		aG = g
		aH = c
		aI = f
		goto l
	}
	eq = m.G1
	Bw = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[415])))
	Bx = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[364])))
	By = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[341])))
	Bz = *(*int32)(unsafe.Add(a, uint32(eq)+uint32(_consts[416])))
	cK = Fn9194(m, eq+773584, Bw, Bx, By, Bz)
	a = m.M
	if cK == 0 {
		V = f2
		W = hU
		X = g
		Y = c
		Z = f
		aa = cJ
		goto g
	}
	BA = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cK
	m1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = m1
	bk = Fn9195(m, cJ, b+68, -2147483647, m1)
	a = m.M
	m2 = *(*int32)(unsafe.Add(a, uint32(cK)))
	if 1073741823 < m2 {
		goto ba
	}
	m3 = m2 + -1
	*(*int32)(unsafe.Add(a, uint32(cK))) = m3
	if m3 != 0 {
		goto ba
	}
	m.Env.X_Py_Dealloc(m, cK)
	a = m.M
ba:
	m4 = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if 1073741823 < m4 {
		goto bb
	}
	m5 = m4 + -1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = m5
	if m5 != 0 {
		goto bb
	}
	m.Env.X_Py_Dealloc(m, cJ)
	a = m.M
bb:
	if bk == 0 {
		l = f2
		n = g
		o = c
		p = f
		goto a
	}
	BB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BC = m.G9
	BD = m.G1
	m6 = *(*int32)(unsafe.Add(a, uint32(BD)+uint32(_consts[417])))
	if BB != BC {
		goto e5
	}
	BE = m.Env.PyDict_SetItem(m, c, m6, bk)
	a = m.M
	m7 = BE
e6:
	if m7 < 0 {
		t = f2
		u = bk
		v = g
		w = c
		x = f
		goto c
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < m8 {
		goto bc
	}
	m9 = m8 + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = m9
	if m9 != 0 {
		goto bc
	}
	m.Env.X_Py_Dealloc(m, bk)
	a = m.M
bc:
	hV = 0
	f3 = 154
	BG = m.G1
	BH = *(*int32)(unsafe.Add(a, uint32(BG)+uint32(_consts[355])))
	cL = Fn9189(m, BH)
	a = m.M
	if cL == hV {
		L = f3
		N = g
		O = c
		P = f
		Q = hV
		goto f
	}
	er = m.G1
	BI = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[418])))
	BJ = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[364])))
	BK = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[341])))
	BL = *(*int32)(unsafe.Add(a, uint32(er)+uint32(_consts[419])))
	cM = Fn9194(m, er+773600, BI, BJ, BK, BL)
	a = m.M
	if cM != 0 {
		goto e7
	}
	aw = f3
	ax = g
	ay = cL
	az = c
	aA = f
	aB = 0
	aC = hV
	goto i
e1:
	Bh = m.Env.PyObject_SetItem(m, c, mO, bi)
	a = m.M
	mP = Bh
	goto e2
e3:
	Bt = m.Env.PyObject_SetItem(m, c, mX, bj)
	a = m.M
	mY = Bt
	goto e4
e5:
	BF = m.Env.PyObject_SetItem(m, c, m6, bk)
	a = m.M
	m7 = BF
	goto e6
e7:
	BM = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cM
	na = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = na
	bl = Fn9195(m, cL, b+68, -2147483647, na)
	a = m.M
	nb = *(*int32)(unsafe.Add(a, uint32(cM)))
	if 1073741823 < nb {
		goto bd
	}
	nc = nb + -1
	*(*int32)(unsafe.Add(a, uint32(cM))) = nc
	if nc != 0 {
		goto bd
	}
	m.Env.X_Py_Dealloc(m, cM)
	a = m.M
bd:
	nd = *(*int32)(unsafe.Add(a, uint32(cL)))
	if 1073741823 < nd {
		goto be
	}
	ne = nd + -1
	*(*int32)(unsafe.Add(a, uint32(cL))) = ne
	if ne != 0 {
		goto be
	}
	m.Env.X_Py_Dealloc(m, cL)
	a = m.M
be:
	if bl == 0 {
		l = f3
		n = g
		o = c
		p = f
		goto a
	}
	BN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	BO = m.G9
	BP = m.G1
	nf = *(*int32)(unsafe.Add(a, uint32(BP)+uint32(_consts[420])))
	if BN != BO {
		goto e8
	}
	BQ = m.Env.PyDict_SetItem(m, c, nf, bl)
	a = m.M
	ng = BQ
e9:
	if ng < 0 {
		t = f3
		u = bl
		v = g
		w = c
		x = f
		goto c
	}
	nh = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < nh {
		goto bf
	}
	ni = nh + -1
	*(*int32)(unsafe.Add(a, uint32(bl))) = ni
	if ni != 0 {
		goto bf
	}
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
bf:
	hW = 0
	f4 = 159
	BS = m.G1
	BT = *(*int32)(unsafe.Add(a, uint32(BS)+uint32(_consts[355])))
	cN = Fn9189(m, BT)
	a = m.M
	if cN == hW {
		L = f4
		N = g
		O = c
		P = f
		Q = hW
		goto f
	}
	es = m.G1
	BU = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[421])))
	BV = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[364])))
	BW = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[341])))
	BX = *(*int32)(unsafe.Add(a, uint32(es)+uint32(_consts[422])))
	cO = Fn9194(m, es+773616, BU, BV, BW, BX)
	a = m.M
	if cO == 0 {
		V = f4
		W = cN
		X = g
		Y = c
		Z = f
		aa = hW
		goto g
	}
	BY = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cO
	nj = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nj
	bm = Fn9195(m, cN, b+68, -2147483647, nj)
	a = m.M
	nk = *(*int32)(unsafe.Add(a, uint32(cO)))
	if 1073741823 < nk {
		goto bg
	}
	nl = nk + -1
	*(*int32)(unsafe.Add(a, uint32(cO))) = nl
	if nl != 0 {
		goto bg
	}
	m.Env.X_Py_Dealloc(m, cO)
	a = m.M
bg:
	nm = *(*int32)(unsafe.Add(a, uint32(cN)))
	if 1073741823 < nm {
		goto bh
	}
	nn = nm + -1
	*(*int32)(unsafe.Add(a, uint32(cN))) = nn
	if nn != 0 {
		goto bh
	}
	m.Env.X_Py_Dealloc(m, cN)
	a = m.M
bh:
	if bm == 0 {
		l = f4
		n = g
		o = c
		p = f
		goto a
	}
	BZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	B0 = m.G9
	B1 = m.G1
	no = *(*int32)(unsafe.Add(a, uint32(B1)+uint32(_consts[423])))
	if BZ != B0 {
		goto fa
	}
	B2 = m.Env.PyDict_SetItem(m, c, no, bm)
	a = m.M
	np = B2
fb:
	if np < 0 {
		t = f4
		u = bm
		v = g
		w = c
		x = f
		goto c
	}
	nq = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < nq {
		goto bi
	}
	nr = nq + -1
	*(*int32)(unsafe.Add(a, uint32(bm))) = nr
	if nr != 0 {
		goto bi
	}
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
bi:
	hX = 0
	f5 = 164
	B4 = m.G1
	B5 = *(*int32)(unsafe.Add(a, uint32(B4)+uint32(_consts[355])))
	cP = Fn9189(m, B5)
	a = m.M
	if cP == hX {
		aE = f5
		aF = hX
		aG = g
		aH = c
		aI = f
		goto l
	}
	et = m.G1
	B6 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[424])))
	B7 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[364])))
	B8 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[341])))
	B9 = *(*int32)(unsafe.Add(a, uint32(et)+uint32(_consts[425])))
	cQ = Fn9194(m, et+773632, B6, B7, B8, B9)
	a = m.M
	if cQ == 0 {
		V = f5
		W = hX
		X = g
		Y = c
		Z = f
		aa = cP
		goto g
	}
	Ca = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cQ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cQ
	ns = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ns
	bn = Fn9195(m, cP, b+68, -2147483647, ns)
	a = m.M
	nt = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if 1073741823 < nt {
		goto bj
	}
	nu = nt + -1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = nu
	if nu != 0 {
		goto bj
	}
	m.Env.X_Py_Dealloc(m, cQ)
	a = m.M
bj:
	nv = *(*int32)(unsafe.Add(a, uint32(cP)))
	if 1073741823 < nv {
		goto bk
	}
	nw = nv + -1
	*(*int32)(unsafe.Add(a, uint32(cP))) = nw
	if nw != 0 {
		goto bk
	}
	m.Env.X_Py_Dealloc(m, cP)
	a = m.M
bk:
	if bn == 0 {
		l = f5
		n = g
		o = c
		p = f
		goto a
	}
	Cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Cc = m.G9
	Cd = m.G1
	nx = *(*int32)(unsafe.Add(a, uint32(Cd)+uint32(_consts[426])))
	if Cb != Cc {
		goto fc
	}
	Ce = m.Env.PyDict_SetItem(m, c, nx, bn)
	a = m.M
	ny = Ce
fd:
	if ny < 0 {
		t = f5
		u = bn
		v = g
		w = c
		x = f
		goto c
	}
	nz = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < nz {
		goto bl
	}
	nA = nz + -1
	*(*int32)(unsafe.Add(a, uint32(bn))) = nA
	if nA != 0 {
		goto bl
	}
	m.Env.X_Py_Dealloc(m, bn)
	a = m.M
bl:
	hY = 0
	Cg = m.G1
	Ch = *(*int32)(unsafe.Add(a, uint32(Cg)+uint32(_consts[359])))
	bo = Fn9191(m, g, Ch, f, c, hY, hY)
	a = m.M
	if bo != 0 {
		goto fe
	}
	L = 57
	N = g
	O = c
	P = f
	Q = hY
	goto f
e8:
	BR = m.Env.PyObject_SetItem(m, c, nf, bl)
	a = m.M
	ng = BR
	goto e9
fa:
	B3 = m.Env.PyObject_SetItem(m, c, no, bm)
	a = m.M
	np = B3
	goto fb
fc:
	Cf = m.Env.PyObject_SetItem(m, c, nx, bn)
	a = m.M
	ny = Cf
	goto fd
fe:
	Ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bo)
	a = m.M
	nB = m.G1
	Cj = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[341])))
	Ck = *(*int32)(unsafe.Add(a, uint32(nB)+uint32(_consts[359])))
	Cl = m.Env.PyDict_SetItem(m, Cj, Ck, bo)
	a = m.M
	if !(0 <= Cl) {
		t = 57
		u = bo
		v = g
		w = c
		x = f
		goto c
	}
	nC = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < nC {
		goto bm
	}
	nD = nC + -1
	*(*int32)(unsafe.Add(a, uint32(bo))) = nD
	if nD != 0 {
		goto bm
	}
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
bm:
	nE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < nE {
		goto bn
	}
	nF = nE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = nF
	if nF != 0 {
		goto bn
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
bn:
	nG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < nG {
		goto bo
	}
	nH = nG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = nH
	if nH != 0 {
		goto bo
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
bo:
	nI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < nI {
		goto bp
	}
	nJ = nI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = nJ
	if nJ != 0 {
		goto bp
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
bp:
	Cm = m.G1
	Cn = *(*int32)(unsafe.Add(a, uint32(Cm)+uint32(_consts[359])))
	aM = Fn9189(m, Cn)
	a = m.M
	if aM == 0 {
		goto ao
	}
	Co = m.G1
	nK = *(*int32)(unsafe.Add(a, uint32(Co)+uint32(_consts[427])))
	Cp = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	nL = *(*int32)(unsafe.Add(a, uint32(Cp)+72))
	if nL == 0 {
		goto ff
	}
	Cq = m.T0[nL].(func(*base.Module, int32, int32) int32)(m, aM, nK)
	a = m.M
	cR = Cq
fg:
	if cR != 0 {
		goto fh
	}
	uR = 169
	uS = aM
	goto aq
ff:
	Cr = m.Env.PyObject_GetAttr(m, aM, nK)
	a = m.M
	cR = Cr
	goto fg
fh:
	nM = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < nM {
		goto bq
	}
	nN = nM + -1
	*(*int32)(unsafe.Add(a, uint32(aM))) = nN
	if nN != 0 {
		goto bq
	}
	m.Env.X_Py_Dealloc(m, aM)
	a = m.M
bq:
	Cs = m.G66
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Cs
	nO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = nO
	f6 = Fn9195(m, cR, b+68, -2147483647, nO)
	a = m.M
	nP = *(*int32)(unsafe.Add(a, uint32(cR)))
	if 1073741823 < nP {
		goto br
	}
	nQ = nP + -1
	*(*int32)(unsafe.Add(a, uint32(cR))) = nQ
	if nQ != 0 {
		goto br
	}
	m.Env.X_Py_Dealloc(m, cR)
	a = m.M
br:
	if f6 == 0 {
		goto ao
	}
	nR = *(*int32)(unsafe.Add(a, uint32(f6)))
	if 1073741823 < nR {
		goto bs
	}
	nS = nR + -1
	*(*int32)(unsafe.Add(a, uint32(f6))) = nS
	if nS != 0 {
		goto bs
	}
	m.Env.X_Py_Dealloc(m, f6)
	a = m.M
bs:
	Ct = m.G1
	Cu = *(*int32)(unsafe.Add(a, uint32(Ct)+uint32(_consts[359])))
	cS = Fn9189(m, Cu)
	a = m.M
	if cS == 0 {
		r = 1
		s = 172
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = cS
	H = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if H == 0 {
		nT = 0
		uN = 172
		uO = nT
		uP = cS
		uQ = nT
		goto ar
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cS)))
	if 1073741823 < nU {
		goto bt
	}
	nV = nU + -1
	*(*int32)(unsafe.Add(a, uint32(cS))) = nV
	if nV != 0 {
		goto bt
	}
	m.Env.X_Py_Dealloc(m, cS)
	a = m.M
bt:
	nW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nW {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = nW + 1
fi:
	h = Fn9192(m, H)
	a = m.M
	if h == 0 {
		nX = 0
		al = 172
		am = H
		an = nX
		ao = H
		ap = nX
		goto k
	}
	nY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < nY {
		goto bu
	}
	nZ = nY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = nZ
	if nZ != 0 {
		goto bu
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bu:
	n0 = 0
	i = Fn9193(m, n0, h)
	a = m.M
	if i == 0 {
		n1 = 0
		vQ = 172
		vR = H
		vS = h
		vT = n1
		vU = n1
		vV = n0
		goto d4
	}
	n2 = 0
	hZ = m.G1
	n3 = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[360])))
	Cv = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[364])))
	Cw = *(*int32)(unsafe.Add(a, uint32(hZ)+uint32(_consts[428])))
	d = Fn9190(m, i, h, n3, n3, n2, Cv, Cw)
	a = m.M
	if d == 0 {
		n4 = 0
		vv = 172
		vw = H
		vx = h
		vy = n4
		vz = i
		vA = n4
		vB = n2
		goto eg
	}
	if h == H {
		goto fj
	}
	n5 = 0
	Cx = m.G1
	Cy = m.Env.PyDict_SetItemString(m, d, Cx+76538, H)
	a = m.M
	if !(n5 <= Cy) {
		n6 = 0
		u4 = 172
		u5 = H
		u6 = h
		u7 = n6
		u8 = d
		u9 = i
		va = n6
		vb = n5
		goto am
	}
fj:
	n7 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < n7 {
		goto bv
	}
	n8 = n7 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = n8
	if n8 != 0 {
		goto bv
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
bv:
	Cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CA = m.G9
	n9 = m.G1
	oa = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[344])))
	ob = *(*int32)(unsafe.Add(a, uint32(n9)+uint32(_consts[366])))
	if Cz != CA {
		goto fk
	}
	CB = m.Env.PyDict_SetItem(m, d, ob, oa)
	a = m.M
	oc = CB
fl:
	f7 = 0
	if f7 <= oc {
		goto fm
	}
	aq = 181
	ar = h
	as = 0
	at = d
	au = i
	av = f7
	goto j
fk:
	CC = m.Env.PyObject_SetItem(m, d, ob, oa)
	a = m.M
	oc = CC
	goto fl
fm:
	f8 = 183
	CD = m.G1
	CE = *(*int32)(unsafe.Add(a, uint32(CD)+uint32(_consts[355])))
	cT = Fn9189(m, CE)
	a = m.M
	if cT == 0 {
		b2 = f8
		b3 = h
		b4 = d
		b5 = i
		b6 = f7
		goto o
	}
	eu = m.G1
	CF = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[429])))
	CG = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[364])))
	CH = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[341])))
	CI = *(*int32)(unsafe.Add(a, uint32(eu)+uint32(_consts[430])))
	cU = Fn9194(m, eu+773648, CF, CG, CH, CI)
	a = m.M
	if cU == 0 {
		aq = f8
		ar = h
		as = cT
		at = d
		au = i
		av = f7
		goto j
	}
	CJ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cU
	od = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = od
	bp = Fn9195(m, cT, b+68, -2147483647, od)
	a = m.M
	oe = *(*int32)(unsafe.Add(a, uint32(cU)))
	if 1073741823 < oe {
		goto bw
	}
	of = oe + -1
	*(*int32)(unsafe.Add(a, uint32(cU))) = of
	if of != 0 {
		goto bw
	}
	m.Env.X_Py_Dealloc(m, cU)
	a = m.M
bw:
	og = *(*int32)(unsafe.Add(a, uint32(cT)))
	if 1073741823 < og {
		goto bx
	}
	oh = og + -1
	*(*int32)(unsafe.Add(a, uint32(cT))) = oh
	if oh != 0 {
		goto bx
	}
	m.Env.X_Py_Dealloc(m, cT)
	a = m.M
bx:
	if bp == 0 {
		l = f8
		n = h
		o = d
		p = i
		goto a
	}
	CK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CL = m.G9
	CM = m.G1
	oi = *(*int32)(unsafe.Add(a, uint32(CM)+uint32(_consts[431])))
	if CK != CL {
		goto fn
	}
	CN = m.Env.PyDict_SetItem(m, d, oi, bp)
	a = m.M
	oj = CN
fo:
	if oj < 0 {
		t = f8
		u = bp
		v = h
		w = d
		x = i
		goto c
	}
	ok = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ok {
		goto by
	}
	ol = ok + -1
	*(*int32)(unsafe.Add(a, uint32(bp))) = ol
	if ol != 0 {
		goto by
	}
	m.Env.X_Py_Dealloc(m, bp)
	a = m.M
by:
	h0 = 0
	f9 = 190
	CP = m.G1
	CQ = *(*int32)(unsafe.Add(a, uint32(CP)+uint32(_consts[355])))
	cV = Fn9189(m, CQ)
	a = m.M
	if cV == h0 {
		L = f9
		N = h
		O = d
		P = i
		Q = h0
		goto f
	}
	ev = m.G1
	CR = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[432])))
	CS = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[364])))
	CT = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[341])))
	CU = *(*int32)(unsafe.Add(a, uint32(ev)+uint32(_consts[433])))
	cW = Fn9194(m, ev+773664, CR, CS, CT, CU)
	a = m.M
	if cW == 0 {
		V = f9
		W = cV
		X = h
		Y = d
		Z = i
		aa = h0
		goto g
	}
	CV = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cW)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cW
	om = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = om
	bq = Fn9195(m, cV, b+68, -2147483647, om)
	a = m.M
	on = *(*int32)(unsafe.Add(a, uint32(cW)))
	if 1073741823 < on {
		goto bz
	}
	oo = on + -1
	*(*int32)(unsafe.Add(a, uint32(cW))) = oo
	if oo != 0 {
		goto bz
	}
	m.Env.X_Py_Dealloc(m, cW)
	a = m.M
bz:
	op = *(*int32)(unsafe.Add(a, uint32(cV)))
	if 1073741823 < op {
		goto bA
	}
	oq = op + -1
	*(*int32)(unsafe.Add(a, uint32(cV))) = oq
	if oq != 0 {
		goto bA
	}
	m.Env.X_Py_Dealloc(m, cV)
	a = m.M
bA:
	if bq == 0 {
		l = f9
		n = h
		o = d
		p = i
		goto a
	}
	CW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CX = m.G9
	CY = m.G1
	or = *(*int32)(unsafe.Add(a, uint32(CY)+uint32(_consts[434])))
	if CW != CX {
		goto fp
	}
	CZ = m.Env.PyDict_SetItem(m, d, or, bq)
	a = m.M
	os = CZ
fq:
	if os < 0 {
		t = f9
		u = bq
		v = h
		w = d
		x = i
		goto c
	}
	ot = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ot {
		goto bB
	}
	ou = ot + -1
	*(*int32)(unsafe.Add(a, uint32(bq))) = ou
	if ou != 0 {
		goto bB
	}
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
bB:
	h1 = 0
	ga = 203
	C1 = m.G1
	C2 = *(*int32)(unsafe.Add(a, uint32(C1)+uint32(_consts[355])))
	cX = Fn9189(m, C2)
	a = m.M
	if cX == h1 {
		aE = ga
		aF = h1
		aG = h
		aH = d
		aI = i
		goto l
	}
	ew = m.G1
	C3 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[435])))
	C4 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[364])))
	C5 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[341])))
	C6 = *(*int32)(unsafe.Add(a, uint32(ew)+uint32(_consts[436])))
	cY = Fn9194(m, ew+773680, C3, C4, C5, C6)
	a = m.M
	if cY == 0 {
		V = ga
		W = h1
		X = h
		Y = d
		Z = i
		aa = cX
		goto g
	}
	C7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, cY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cY
	ov = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ov
	br = Fn9195(m, cX, b+68, -2147483647, ov)
	a = m.M
	ow = *(*int32)(unsafe.Add(a, uint32(cY)))
	if 1073741823 < ow {
		goto bC
	}
	ox = ow + -1
	*(*int32)(unsafe.Add(a, uint32(cY))) = ox
	if ox != 0 {
		goto bC
	}
	m.Env.X_Py_Dealloc(m, cY)
	a = m.M
bC:
	oy = *(*int32)(unsafe.Add(a, uint32(cX)))
	if 1073741823 < oy {
		goto bD
	}
	oz = oy + -1
	*(*int32)(unsafe.Add(a, uint32(cX))) = oz
	if oz != 0 {
		goto bD
	}
	m.Env.X_Py_Dealloc(m, cX)
	a = m.M
bD:
	if br == 0 {
		l = ga
		n = h
		o = d
		p = i
		goto a
	}
	C8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	C9 = m.G9
	Da = m.G1
	oA = *(*int32)(unsafe.Add(a, uint32(Da)+uint32(_consts[437])))
	if C8 != C9 {
		goto fr
	}
	Db = m.Env.PyDict_SetItem(m, d, oA, br)
	a = m.M
	oB = Db
fs:
	if oB < 0 {
		t = ga
		u = br
		v = h
		w = d
		x = i
		goto c
	}
	oC = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < oC {
		goto bE
	}
	oD = oC + -1
	*(*int32)(unsafe.Add(a, uint32(br))) = oD
	if oD != 0 {
		goto bE
	}
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
bE:
	h2 = 0
	gb = 208
	Dd = m.G1
	De = *(*int32)(unsafe.Add(a, uint32(Dd)+uint32(_consts[355])))
	cZ = Fn9189(m, De)
	a = m.M
	if cZ == h2 {
		L = gb
		N = h
		O = d
		P = i
		Q = h2
		goto f
	}
	ex = m.G1
	Df = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[438])))
	Dg = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[364])))
	Dh = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[341])))
	Di = *(*int32)(unsafe.Add(a, uint32(ex)+uint32(_consts[439])))
	c0 = Fn9194(m, ex+773696, Df, Dg, Dh, Di)
	a = m.M
	if c0 != 0 {
		goto ft
	}
	aw = gb
	ax = h
	ay = cZ
	az = d
	aA = i
	aB = 0
	aC = h2
	goto i
fn:
	CO = m.Env.PyObject_SetItem(m, d, oi, bp)
	a = m.M
	oj = CO
	goto fo
fp:
	C0 = m.Env.PyObject_SetItem(m, d, or, bq)
	a = m.M
	os = C0
	goto fq
fr:
	Dc = m.Env.PyObject_SetItem(m, d, oA, br)
	a = m.M
	oB = Dc
	goto fs
ft:
	Dj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c0
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oE
	bs = Fn9195(m, cZ, b+68, -2147483647, oE)
	a = m.M
	oF = *(*int32)(unsafe.Add(a, uint32(c0)))
	if 1073741823 < oF {
		goto bF
	}
	oG = oF + -1
	*(*int32)(unsafe.Add(a, uint32(c0))) = oG
	if oG != 0 {
		goto bF
	}
	m.Env.X_Py_Dealloc(m, c0)
	a = m.M
bF:
	oH = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if 1073741823 < oH {
		goto bG
	}
	oI = oH + -1
	*(*int32)(unsafe.Add(a, uint32(cZ))) = oI
	if oI != 0 {
		goto bG
	}
	m.Env.X_Py_Dealloc(m, cZ)
	a = m.M
bG:
	if bs == 0 {
		l = gb
		n = h
		o = d
		p = i
		goto a
	}
	Dk = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dl = m.G9
	Dm = m.G1
	oJ = *(*int32)(unsafe.Add(a, uint32(Dm)+uint32(_consts[440])))
	if Dk != Dl {
		goto fu
	}
	Dn = m.Env.PyDict_SetItem(m, d, oJ, bs)
	a = m.M
	oK = Dn
fv:
	if oK < 0 {
		t = gb
		u = bs
		v = h
		w = d
		x = i
		goto c
	}
	oL = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < oL {
		goto bH
	}
	oM = oL + -1
	*(*int32)(unsafe.Add(a, uint32(bs))) = oM
	if oM != 0 {
		goto bH
	}
	m.Env.X_Py_Dealloc(m, bs)
	a = m.M
bH:
	h3 = 0
	gc = 213
	Dp = m.G1
	Dq = *(*int32)(unsafe.Add(a, uint32(Dp)+uint32(_consts[355])))
	c1 = Fn9189(m, Dq)
	a = m.M
	if c1 == h3 {
		L = gc
		N = h
		O = d
		P = i
		Q = h3
		goto f
	}
	ey = m.G1
	Dr = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[441])))
	Ds = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[364])))
	Dt = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[341])))
	Du = *(*int32)(unsafe.Add(a, uint32(ey)+uint32(_consts[442])))
	bt = Fn9194(m, ey+773712, Dr, Ds, Dt, Du)
	a = m.M
	if bt == 0 {
		V = gc
		W = c1
		X = h
		Y = d
		Z = i
		aa = h3
		goto g
	}
	Dv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bt)
	a = m.M
	Dw = m.G1
	h4 = *(*int32)(unsafe.Add(a, uint32(Dw)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(bt)+64)) = h4
	oN = *(*int32)(unsafe.Add(a, uint32(h4)))
	if 1073741823 < oN {
		goto fw
	}
	*(*int32)(unsafe.Add(a, uint32(h4))) = oN + 1
fw:
	oO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bt
	bu = Fn9195(m, c1, b+68, -2147483647, oO)
	a = m.M
	oP = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < oP {
		goto bI
	}
	oQ = oP + -1
	*(*int32)(unsafe.Add(a, uint32(bt))) = oQ
	if oQ != 0 {
		goto bI
	}
	m.Env.X_Py_Dealloc(m, bt)
	a = m.M
bI:
	oR = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1073741823 < oR {
		goto bJ
	}
	oS = oR + -1
	*(*int32)(unsafe.Add(a, uint32(c1))) = oS
	if oS != 0 {
		goto bJ
	}
	m.Env.X_Py_Dealloc(m, c1)
	a = m.M
bJ:
	if bu == 0 {
		l = gc
		n = h
		o = d
		p = i
		goto a
	}
	Dx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Dy = m.G9
	Dz = m.G1
	oT = *(*int32)(unsafe.Add(a, uint32(Dz)+uint32(_consts[443])))
	if Dx != Dy {
		goto fx
	}
	DA = m.Env.PyDict_SetItem(m, d, oT, bu)
	a = m.M
	oU = DA
fy:
	if oU < 0 {
		t = gc
		u = bu
		v = h
		w = d
		x = i
		goto c
	}
	oV = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < oV {
		goto bK
	}
	oW = oV + -1
	*(*int32)(unsafe.Add(a, uint32(bu))) = oW
	if oW != 0 {
		goto bK
	}
	m.Env.X_Py_Dealloc(m, bu)
	a = m.M
bK:
	oX = 222
	ez = m.G1
	DC = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[444])))
	DD = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[364])))
	DE = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[341])))
	DF = *(*int32)(unsafe.Add(a, uint32(ez)+uint32(_consts[445])))
	aN = Fn9194(m, ez+773728, DC, DD, DE, DF)
	a = m.M
	if aN == 0 {
		l = oX
		n = h
		o = d
		p = i
		goto a
	}
	DG = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aN)
	a = m.M
	DH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DI = m.G9
	DJ = m.G1
	oY = *(*int32)(unsafe.Add(a, uint32(DJ)+uint32(_consts[446])))
	if DH != DI {
		goto fz
	}
	DK = m.Env.PyDict_SetItem(m, d, oY, aN)
	a = m.M
	oZ = DK
fA:
	if oZ < 0 {
		t = oX
		u = aN
		v = h
		w = d
		x = i
		goto c
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < o0 {
		goto bL
	}
	o1 = o0 + -1
	*(*int32)(unsafe.Add(a, uint32(aN))) = o1
	if o1 != 0 {
		goto bL
	}
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
bL:
	o2 = 230
	eA = m.G1
	DM = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[447])))
	DN = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[364])))
	DO = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[341])))
	DP = *(*int32)(unsafe.Add(a, uint32(eA)+uint32(_consts[448])))
	aO = Fn9194(m, eA+773744, DM, DN, DO, DP)
	a = m.M
	if aO == 0 {
		l = o2
		n = h
		o = d
		p = i
		goto a
	}
	DQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aO)
	a = m.M
	DR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	DS = m.G9
	DT = m.G1
	o3 = *(*int32)(unsafe.Add(a, uint32(DT)+uint32(_consts[449])))
	if DR != DS {
		goto fB
	}
	DU = m.Env.PyDict_SetItem(m, d, o3, aO)
	a = m.M
	o4 = DU
fC:
	if o4 < 0 {
		t = o2
		u = aO
		v = h
		w = d
		x = i
		goto c
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < o5 {
		goto bM
	}
	o6 = o5 + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = o6
	if o6 != 0 {
		goto bM
	}
	m.Env.X_Py_Dealloc(m, aO)
	a = m.M
bM:
	h5 = 0
	gd = 238
	DW = m.G1
	DX = *(*int32)(unsafe.Add(a, uint32(DW)+uint32(_consts[355])))
	c2 = Fn9189(m, DX)
	a = m.M
	if c2 == h5 {
		aE = gd
		aF = h5
		aG = h
		aH = d
		aI = i
		goto l
	}
	eB = m.G1
	DY = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[450])))
	DZ = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[364])))
	D0 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[341])))
	D1 = *(*int32)(unsafe.Add(a, uint32(eB)+uint32(_consts[451])))
	c3 = Fn9194(m, eB+773760, DY, DZ, D0, D1)
	a = m.M
	if c3 == 0 {
		V = gd
		W = h5
		X = h
		Y = d
		Z = i
		aa = c2
		goto g
	}
	D2 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c3)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c3
	o7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o7
	bv = Fn9195(m, c2, b+68, -2147483647, o7)
	a = m.M
	o8 = *(*int32)(unsafe.Add(a, uint32(c3)))
	if 1073741823 < o8 {
		goto bN
	}
	o9 = o8 + -1
	*(*int32)(unsafe.Add(a, uint32(c3))) = o9
	if o9 != 0 {
		goto bN
	}
	m.Env.X_Py_Dealloc(m, c3)
	a = m.M
bN:
	pa = *(*int32)(unsafe.Add(a, uint32(c2)))
	if 1073741823 < pa {
		goto bO
	}
	pb = pa + -1
	*(*int32)(unsafe.Add(a, uint32(c2))) = pb
	if pb != 0 {
		goto bO
	}
	m.Env.X_Py_Dealloc(m, c2)
	a = m.M
bO:
	if bv == 0 {
		l = gd
		n = h
		o = d
		p = i
		goto a
	}
	D3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	D4 = m.G9
	D5 = m.G1
	pc = *(*int32)(unsafe.Add(a, uint32(D5)+uint32(_consts[452])))
	if D3 != D4 {
		goto fD
	}
	D6 = m.Env.PyDict_SetItem(m, d, pc, bv)
	a = m.M
	pd = D6
fE:
	if pd < 0 {
		t = gd
		u = bv
		v = h
		w = d
		x = i
		goto c
	}
	pe = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < pe {
		goto bP
	}
	pf = pe + -1
	*(*int32)(unsafe.Add(a, uint32(bv))) = pf
	if pf != 0 {
		goto bP
	}
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
bP:
	h6 = 0
	ge = 243
	D8 = m.G1
	D9 = *(*int32)(unsafe.Add(a, uint32(D8)+uint32(_consts[355])))
	c4 = Fn9189(m, D9)
	a = m.M
	if c4 == h6 {
		L = ge
		N = h
		O = d
		P = i
		Q = h6
		goto f
	}
	eC = m.G1
	Ea = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[453])))
	Eb = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[364])))
	Ec = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[341])))
	Ed = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[454])))
	c5 = Fn9194(m, eC+773776, Ea, Eb, Ec, Ed)
	a = m.M
	if c5 != 0 {
		goto fF
	}
	aw = ge
	ax = h
	ay = c4
	az = d
	aA = i
	aB = 0
	aC = h6
	goto i
fu:
	Do = m.Env.PyObject_SetItem(m, d, oJ, bs)
	a = m.M
	oK = Do
	goto fv
fx:
	DB = m.Env.PyObject_SetItem(m, d, oT, bu)
	a = m.M
	oU = DB
	goto fy
fz:
	DL = m.Env.PyObject_SetItem(m, d, oY, aN)
	a = m.M
	oZ = DL
	goto fA
fB:
	DV = m.Env.PyObject_SetItem(m, d, o3, aO)
	a = m.M
	o4 = DV
	goto fC
fD:
	D7 = m.Env.PyObject_SetItem(m, d, pc, bv)
	a = m.M
	pd = D7
	goto fE
fF:
	Ee = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c5
	pg = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pg
	bw = Fn9195(m, c4, b+68, -2147483647, pg)
	a = m.M
	ph = *(*int32)(unsafe.Add(a, uint32(c5)))
	if 1073741823 < ph {
		goto bQ
	}
	pi = ph + -1
	*(*int32)(unsafe.Add(a, uint32(c5))) = pi
	if pi != 0 {
		goto bQ
	}
	m.Env.X_Py_Dealloc(m, c5)
	a = m.M
bQ:
	pj = *(*int32)(unsafe.Add(a, uint32(c4)))
	if 1073741823 < pj {
		goto bR
	}
	pk = pj + -1
	*(*int32)(unsafe.Add(a, uint32(c4))) = pk
	if pk != 0 {
		goto bR
	}
	m.Env.X_Py_Dealloc(m, c4)
	a = m.M
bR:
	if bw == 0 {
		l = ge
		n = h
		o = d
		p = i
		goto a
	}
	Ef = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Eg = m.G9
	Eh = m.G1
	pl = *(*int32)(unsafe.Add(a, uint32(Eh)+uint32(_consts[455])))
	if Ef != Eg {
		goto fG
	}
	Ei = m.Env.PyDict_SetItem(m, d, pl, bw)
	a = m.M
	pm = Ei
fH:
	if pm < 0 {
		t = ge
		u = bw
		v = h
		w = d
		x = i
		goto c
	}
	pn = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < pn {
		goto bS
	}
	po = pn + -1
	*(*int32)(unsafe.Add(a, uint32(bw))) = po
	if po != 0 {
		goto bS
	}
	m.Env.X_Py_Dealloc(m, bw)
	a = m.M
bS:
	h7 = 0
	gf = 248
	Ek = m.G1
	El = *(*int32)(unsafe.Add(a, uint32(Ek)+uint32(_consts[355])))
	c6 = Fn9189(m, El)
	a = m.M
	if c6 == h7 {
		L = gf
		N = h
		O = d
		P = i
		Q = h7
		goto f
	}
	eD = m.G1
	Em = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[456])))
	En = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[364])))
	Eo = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[341])))
	Ep = *(*int32)(unsafe.Add(a, uint32(eD)+uint32(_consts[457])))
	c7 = Fn9194(m, eD+773792, Em, En, Eo, Ep)
	a = m.M
	if c7 == 0 {
		V = gf
		W = c6
		X = h
		Y = d
		Z = i
		aa = h7
		goto g
	}
	Eq = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c7)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c7
	pp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pp
	bx = Fn9195(m, c6, b+68, -2147483647, pp)
	a = m.M
	pq = *(*int32)(unsafe.Add(a, uint32(c7)))
	if 1073741823 < pq {
		goto bT
	}
	pr = pq + -1
	*(*int32)(unsafe.Add(a, uint32(c7))) = pr
	if pr != 0 {
		goto bT
	}
	m.Env.X_Py_Dealloc(m, c7)
	a = m.M
bT:
	ps = *(*int32)(unsafe.Add(a, uint32(c6)))
	if 1073741823 < ps {
		goto bU
	}
	pt = ps + -1
	*(*int32)(unsafe.Add(a, uint32(c6))) = pt
	if pt != 0 {
		goto bU
	}
	m.Env.X_Py_Dealloc(m, c6)
	a = m.M
bU:
	if bx == 0 {
		l = gf
		n = h
		o = d
		p = i
		goto a
	}
	Er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Es = m.G9
	Et = m.G1
	pu = *(*int32)(unsafe.Add(a, uint32(Et)+uint32(_consts[458])))
	if Er != Es {
		goto fI
	}
	Eu = m.Env.PyDict_SetItem(m, d, pu, bx)
	a = m.M
	pv = Eu
fJ:
	if pv < 0 {
		t = gf
		u = bx
		v = h
		w = d
		x = i
		goto c
	}
	pw = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < pw {
		goto bV
	}
	px = pw + -1
	*(*int32)(unsafe.Add(a, uint32(bx))) = px
	if px != 0 {
		goto bV
	}
	m.Env.X_Py_Dealloc(m, bx)
	a = m.M
bV:
	h8 = 0
	gg = 253
	Ew = m.G1
	Ex = *(*int32)(unsafe.Add(a, uint32(Ew)+uint32(_consts[355])))
	c8 = Fn9189(m, Ex)
	a = m.M
	if c8 == h8 {
		aE = gg
		aF = h8
		aG = h
		aH = d
		aI = i
		goto l
	}
	eE = m.G1
	Ey = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[459])))
	Ez = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[364])))
	EA = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[341])))
	EB = *(*int32)(unsafe.Add(a, uint32(eE)+uint32(_consts[460])))
	c9 = Fn9194(m, eE+773808, Ey, Ez, EA, EB)
	a = m.M
	if c9 == 0 {
		V = gg
		W = h8
		X = h
		Y = d
		Z = i
		aa = c8
		goto g
	}
	EC = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, c9)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c9
	py = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = py
	by = Fn9195(m, c8, b+68, -2147483647, py)
	a = m.M
	pz = *(*int32)(unsafe.Add(a, uint32(c9)))
	if 1073741823 < pz {
		goto bW
	}
	pA = pz + -1
	*(*int32)(unsafe.Add(a, uint32(c9))) = pA
	if pA != 0 {
		goto bW
	}
	m.Env.X_Py_Dealloc(m, c9)
	a = m.M
bW:
	pB = *(*int32)(unsafe.Add(a, uint32(c8)))
	if 1073741823 < pB {
		goto bX
	}
	pC = pB + -1
	*(*int32)(unsafe.Add(a, uint32(c8))) = pC
	if pC != 0 {
		goto bX
	}
	m.Env.X_Py_Dealloc(m, c8)
	a = m.M
bX:
	if by == 0 {
		l = gg
		n = h
		o = d
		p = i
		goto a
	}
	ED = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EE = m.G9
	EF = m.G1
	pD = *(*int32)(unsafe.Add(a, uint32(EF)+uint32(_consts[461])))
	if ED != EE {
		goto fK
	}
	EG = m.Env.PyDict_SetItem(m, d, pD, by)
	a = m.M
	pE = EG
fL:
	if pE < 0 {
		t = gg
		u = by
		v = h
		w = d
		x = i
		goto c
	}
	pF = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < pF {
		goto bY
	}
	pG = pF + -1
	*(*int32)(unsafe.Add(a, uint32(by))) = pG
	if pG != 0 {
		goto bY
	}
	m.Env.X_Py_Dealloc(m, by)
	a = m.M
bY:
	h9 = 0
	gh = 258
	EI = m.G1
	EJ = *(*int32)(unsafe.Add(a, uint32(EI)+uint32(_consts[355])))
	da = Fn9189(m, EJ)
	a = m.M
	if da == h9 {
		L = gh
		N = h
		O = d
		P = i
		Q = h9
		goto f
	}
	eF = m.G1
	EK = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[462])))
	EL = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[364])))
	EM = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[341])))
	EN = *(*int32)(unsafe.Add(a, uint32(eF)+uint32(_consts[463])))
	db = Fn9194(m, eF+773824, EK, EL, EM, EN)
	a = m.M
	if db != 0 {
		goto fM
	}
	aw = gh
	ax = h
	ay = da
	az = d
	aA = i
	aB = 0
	aC = h9
	goto i
fG:
	Ej = m.Env.PyObject_SetItem(m, d, pl, bw)
	a = m.M
	pm = Ej
	goto fH
fI:
	Ev = m.Env.PyObject_SetItem(m, d, pu, bx)
	a = m.M
	pv = Ev
	goto fJ
fK:
	EH = m.Env.PyObject_SetItem(m, d, pD, by)
	a = m.M
	pE = EH
	goto fL
fM:
	EO = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, db)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = db
	pH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pH
	bz = Fn9195(m, da, b+68, -2147483647, pH)
	a = m.M
	pI = *(*int32)(unsafe.Add(a, uint32(db)))
	if 1073741823 < pI {
		goto bZ
	}
	pJ = pI + -1
	*(*int32)(unsafe.Add(a, uint32(db))) = pJ
	if pJ != 0 {
		goto bZ
	}
	m.Env.X_Py_Dealloc(m, db)
	a = m.M
bZ:
	pK = *(*int32)(unsafe.Add(a, uint32(da)))
	if 1073741823 < pK {
		goto b0
	}
	pL = pK + -1
	*(*int32)(unsafe.Add(a, uint32(da))) = pL
	if pL != 0 {
		goto b0
	}
	m.Env.X_Py_Dealloc(m, da)
	a = m.M
b0:
	if bz == 0 {
		l = gh
		n = h
		o = d
		p = i
		goto a
	}
	EP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	EQ = m.G9
	ER = m.G1
	pM = *(*int32)(unsafe.Add(a, uint32(ER)+uint32(_consts[464])))
	if EP != EQ {
		goto fN
	}
	ES = m.Env.PyDict_SetItem(m, d, pM, bz)
	a = m.M
	pN = ES
fO:
	if pN < 0 {
		t = gh
		u = bz
		v = h
		w = d
		x = i
		goto c
	}
	pO = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < pO {
		goto b1
	}
	pP = pO + -1
	*(*int32)(unsafe.Add(a, uint32(bz))) = pP
	if pP != 0 {
		goto b1
	}
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
b1:
	ia = 0
	gi = 265
	EU = m.G1
	EV = *(*int32)(unsafe.Add(a, uint32(EU)+uint32(_consts[355])))
	dc = Fn9189(m, EV)
	a = m.M
	if dc == ia {
		L = gi
		N = h
		O = d
		P = i
		Q = ia
		goto f
	}
	eG = m.G1
	EW = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[465])))
	EX = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[364])))
	EY = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[341])))
	EZ = *(*int32)(unsafe.Add(a, uint32(eG)+uint32(_consts[466])))
	dd = Fn9194(m, eG+773840, EW, EX, EY, EZ)
	a = m.M
	if dd == 0 {
		V = gi
		W = dc
		X = h
		Y = d
		Z = i
		aa = ia
		goto g
	}
	E0 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dd)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dd
	pQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pQ
	bA = Fn9195(m, dc, b+68, -2147483647, pQ)
	a = m.M
	pR = *(*int32)(unsafe.Add(a, uint32(dd)))
	if 1073741823 < pR {
		goto b2
	}
	pS = pR + -1
	*(*int32)(unsafe.Add(a, uint32(dd))) = pS
	if pS != 0 {
		goto b2
	}
	m.Env.X_Py_Dealloc(m, dd)
	a = m.M
b2:
	pT = *(*int32)(unsafe.Add(a, uint32(dc)))
	if 1073741823 < pT {
		goto b3
	}
	pU = pT + -1
	*(*int32)(unsafe.Add(a, uint32(dc))) = pU
	if pU != 0 {
		goto b3
	}
	m.Env.X_Py_Dealloc(m, dc)
	a = m.M
b3:
	if bA == 0 {
		l = gi
		n = h
		o = d
		p = i
		goto a
	}
	E1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	E2 = m.G9
	E3 = m.G1
	pV = *(*int32)(unsafe.Add(a, uint32(E3)+uint32(_consts[467])))
	if E1 != E2 {
		goto fP
	}
	E4 = m.Env.PyDict_SetItem(m, d, pV, bA)
	a = m.M
	pW = E4
fQ:
	if pW < 0 {
		t = gi
		u = bA
		v = h
		w = d
		x = i
		goto c
	}
	pX = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < pX {
		goto b4
	}
	pY = pX + -1
	*(*int32)(unsafe.Add(a, uint32(bA))) = pY
	if pY != 0 {
		goto b4
	}
	m.Env.X_Py_Dealloc(m, bA)
	a = m.M
b4:
	pZ = 271
	eH = m.G1
	E6 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[468])))
	E7 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[364])))
	E8 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[341])))
	E9 = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[469])))
	aP = Fn9194(m, eH+773856, E6, E7, E8, E9)
	a = m.M
	if aP == 0 {
		l = pZ
		n = h
		o = d
		p = i
		goto a
	}
	Fa = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aP)
	a = m.M
	Fb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fc = m.G9
	Fd = m.G1
	p0 = *(*int32)(unsafe.Add(a, uint32(Fd)+uint32(_consts[371])))
	if Fb != Fc {
		goto fR
	}
	Fe = m.Env.PyDict_SetItem(m, d, p0, aP)
	a = m.M
	p1 = Fe
fS:
	if p1 < 0 {
		t = pZ
		u = aP
		v = h
		w = d
		x = i
		goto c
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < p2 {
		goto b5
	}
	p3 = p2 + -1
	*(*int32)(unsafe.Add(a, uint32(aP))) = p3
	if p3 != 0 {
		goto b5
	}
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
b5:
	ib = 275
	eI = m.G1
	Fg = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[470])))
	Fh = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[364])))
	Fi = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[341])))
	Fj = *(*int32)(unsafe.Add(a, uint32(eI)+uint32(_consts[471])))
	de = Fn9194(m, eI+773872, Fg, Fh, Fi, Fj)
	a = m.M
	if de == 0 {
		l = ib
		n = h
		o = d
		p = i
		goto a
	}
	Fk = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, de)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = de
	ic = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ic
	Fl = m.G1
	Fm = *(*int32)(unsafe.Add(a, uint32(Fl)+uint32(_consts[377])))
	bB = Fn9195(m, Fm, b+68, -2147483647, ic)
	a = m.M
	p4 = *(*int32)(unsafe.Add(a, uint32(de)))
	if 1073741823 < p4 {
		goto b6
	}
	p5 = p4 + -1
	*(*int32)(unsafe.Add(a, uint32(de))) = p5
	if p5 != 0 {
		goto b6
	}
	m.Env.X_Py_Dealloc(m, de)
	a = m.M
b6:
	if bB == 0 {
		L = ib
		N = h
		O = d
		P = i
		Q = ic
		goto f
	}
	Fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Fo = m.G9
	Fp = m.G1
	p6 = *(*int32)(unsafe.Add(a, uint32(Fp)+uint32(_consts[378])))
	if Fn != Fo {
		goto fT
	}
	Fq = m.Env.PyDict_SetItem(m, d, p6, bB)
	a = m.M
	p7 = Fq
fU:
	if p7 < 0 {
		t = ib
		u = bB
		v = h
		w = d
		x = i
		goto c
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < p8 {
		goto b7
	}
	p9 = p8 + -1
	*(*int32)(unsafe.Add(a, uint32(bB))) = p9
	if p9 != 0 {
		goto b7
	}
	m.Env.X_Py_Dealloc(m, bB)
	a = m.M
b7:
	id = 280
	eJ = m.G1
	Fs = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[472])))
	Ft = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[364])))
	Fu = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[341])))
	Fv = *(*int32)(unsafe.Add(a, uint32(eJ)+uint32(_consts[473])))
	df = Fn9194(m, eJ+773888, Fs, Ft, Fu, Fv)
	a = m.M
	if df == 0 {
		l = id
		n = h
		o = d
		p = i
		goto a
	}
	Fw = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, df)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = df
	ie = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ie
	Fx = m.G1
	Fy = *(*int32)(unsafe.Add(a, uint32(Fx)+uint32(_consts[377])))
	bC = Fn9195(m, Fy, b+68, -2147483647, ie)
	a = m.M
	qa = *(*int32)(unsafe.Add(a, uint32(df)))
	if 1073741823 < qa {
		goto b8
	}
	qb = qa + -1
	*(*int32)(unsafe.Add(a, uint32(df))) = qb
	if qb != 0 {
		goto b8
	}
	m.Env.X_Py_Dealloc(m, df)
	a = m.M
b8:
	if bC == 0 {
		aE = id
		aF = ie
		aG = h
		aH = d
		aI = i
		goto l
	}
	Fz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FA = m.G9
	FB = m.G1
	qc = *(*int32)(unsafe.Add(a, uint32(FB)+uint32(_consts[381])))
	if Fz != FA {
		goto fV
	}
	FC = m.Env.PyDict_SetItem(m, d, qc, bC)
	a = m.M
	qd = FC
fW:
	if qd < 0 {
		t = id
		u = bC
		v = h
		w = d
		x = i
		goto c
	}
	qe = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < qe {
		goto b9
	}
	qf = qe + -1
	*(*int32)(unsafe.Add(a, uint32(bC))) = qf
	if qf != 0 {
		goto b9
	}
	m.Env.X_Py_Dealloc(m, bC)
	a = m.M
b9:
	qg = 285
	eK = m.G1
	FE = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[474])))
	FF = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[364])))
	FG = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[341])))
	FH = *(*int32)(unsafe.Add(a, uint32(eK)+uint32(_consts[475])))
	aQ = Fn9194(m, eK+773904, FE, FF, FG, FH)
	a = m.M
	if aQ == 0 {
		gv = qg
		gw = h
		gx = d
		gy = i
		goto y
	}
	FI = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aQ)
	a = m.M
	FJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	FK = m.G9
	FL = m.G1
	qh = *(*int32)(unsafe.Add(a, uint32(FL)+uint32(_consts[423])))
	if FJ != FK {
		goto fX
	}
	FM = m.Env.PyDict_SetItem(m, d, qh, aQ)
	a = m.M
	qi = FM
fY:
	if qi < 0 {
		t = qg
		u = aQ
		v = h
		w = d
		x = i
		goto c
	}
	qj = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < qj {
		goto ca
	}
	qk = qj + -1
	*(*int32)(unsafe.Add(a, uint32(aQ))) = qk
	if qk != 0 {
		goto ca
	}
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
ca:
	ig = 0
	FO = m.G1
	FP = *(*int32)(unsafe.Add(a, uint32(FO)+uint32(_consts[360])))
	bD = Fn9191(m, i, FP, h, d, ig, ig)
	a = m.M
	if bD != 0 {
		goto fZ
	}
	dX = 172
	dY = ig
	dZ = h
	d0 = 0
	d1 = d
	d2 = i
	goto q
fN:
	ET = m.Env.PyObject_SetItem(m, d, pM, bz)
	a = m.M
	pN = ET
	goto fO
fP:
	E5 = m.Env.PyObject_SetItem(m, d, pV, bA)
	a = m.M
	pW = E5
	goto fQ
fR:
	Ff = m.Env.PyObject_SetItem(m, d, p0, aP)
	a = m.M
	p1 = Ff
	goto fS
fT:
	Fr = m.Env.PyObject_SetItem(m, d, p6, bB)
	a = m.M
	p7 = Fr
	goto fU
fV:
	FD = m.Env.PyObject_SetItem(m, d, qc, bC)
	a = m.M
	qd = FD
	goto fW
fX:
	FN = m.Env.PyObject_SetItem(m, d, qh, aQ)
	a = m.M
	qi = FN
	goto fY
fZ:
	FQ = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bD)
	a = m.M
	ql = m.G1
	FR = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[341])))
	FS = *(*int32)(unsafe.Add(a, uint32(ql)+uint32(_consts[360])))
	FT = m.Env.PyDict_SetItem(m, FR, FS, bD)
	a = m.M
	if !(0 <= FT) {
		t = 172
		u = bD
		v = h
		w = d
		x = i
		goto c
	}
	qm = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < qm {
		goto cb
	}
	qn = qm + -1
	*(*int32)(unsafe.Add(a, uint32(bD))) = qn
	if qn != 0 {
		goto cb
	}
	m.Env.X_Py_Dealloc(m, bD)
	a = m.M
cb:
	qo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < qo {
		goto cc
	}
	qp = qo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = qp
	if qp != 0 {
		goto cc
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
cc:
	qq = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < qq {
		goto cd
	}
	qr = qq + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = qr
	if qr != 0 {
		goto cd
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
cd:
	qs = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < qs {
		goto ce
	}
	qt = qs + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = qt
	if qt != 0 {
		goto ce
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
ce:
	FU = m.G1
	FV = *(*int32)(unsafe.Add(a, uint32(FU)+uint32(_consts[360])))
	aR = Fn9189(m, FV)
	a = m.M
	if aR == 0 {
		goto as
	}
	FW = m.G1
	qu = *(*int32)(unsafe.Add(a, uint32(FW)+uint32(_consts[427])))
	FX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	qv = *(*int32)(unsafe.Add(a, uint32(FX)+72))
	if qv == 0 {
		goto f0
	}
	FY = m.T0[qv].(func(*base.Module, int32, int32) int32)(m, aR, qu)
	a = m.M
	dg = FY
f1:
	if dg != 0 {
		goto f2
	}
	uR = 289
	uS = aR
	goto aq
f0:
	FZ = m.Env.PyObject_GetAttr(m, aR, qu)
	a = m.M
	dg = FZ
	goto f1
f2:
	qw = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < qw {
		goto cf
	}
	qx = qw + -1
	*(*int32)(unsafe.Add(a, uint32(aR))) = qx
	if qx != 0 {
		goto cf
	}
	m.Env.X_Py_Dealloc(m, aR)
	a = m.M
cf:
	F0 = m.G33
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F0
	qy = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qy
	gj = Fn9195(m, dg, b+68, -2147483647, qy)
	a = m.M
	qz = *(*int32)(unsafe.Add(a, uint32(dg)))
	if 1073741823 < qz {
		goto cg
	}
	qA = qz + -1
	*(*int32)(unsafe.Add(a, uint32(dg))) = qA
	if qA != 0 {
		goto cg
	}
	m.Env.X_Py_Dealloc(m, dg)
	a = m.M
cg:
	if gj == 0 {
		goto as
	}
	qB = *(*int32)(unsafe.Add(a, uint32(gj)))
	if 1073741823 < qB {
		goto ch
	}
	qC = qB + -1
	*(*int32)(unsafe.Add(a, uint32(gj))) = qC
	if qC != 0 {
		goto ch
	}
	m.Env.X_Py_Dealloc(m, gj)
	a = m.M
ch:
	F1 = m.G1
	F2 = *(*int32)(unsafe.Add(a, uint32(F1)+uint32(_consts[360])))
	dh = Fn9189(m, F2)
	a = m.M
	if dh == 0 {
		r = 1
		s = 292
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dh
	qD = 0
	qE = 292
	K = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if K == 0 {
		ih = 0
		v1 = qE
		v2 = qD
		v3 = dh
		v4 = ih
		v5 = ih
		v6 = ih
		goto U
	}
	qF = *(*int32)(unsafe.Add(a, uint32(dh)))
	if 1073741823 < qF {
		goto ci
	}
	qG = qF + -1
	*(*int32)(unsafe.Add(a, uint32(dh))) = qG
	if qG != 0 {
		goto ci
	}
	m.Env.X_Py_Dealloc(m, dh)
	a = m.M
ci:
	qH = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qH {
		goto f3
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = qH + 1
f3:
	z = Fn9192(m, K)
	a = m.M
	if z == 0 {
		ii = 0
		vk = qE
		iM = K
		vl = qD
		vm = ii
		vn = ii
		vo = ii
		goto ep
	}
	qI = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qI {
		goto cj
	}
	qJ = qI + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qJ
	if qJ != 0 {
		goto cj
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
cj:
	qK = 0
	A = Fn9193(m, qK, z)
	a = m.M
	if A == 0 {
		al = 292
		am = K
		an = qK
		ao = z
		ap = 0
		goto k
	}
	qL = 0
	ij = m.G1
	qM = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[361])))
	F3 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[364])))
	F4 = *(*int32)(unsafe.Add(a, uint32(ij)+uint32(_consts[476])))
	q = Fn9190(m, A, z, qM, qM, qL, F3, F4)
	a = m.M
	if q == 0 {
		ik = 0
		vC = 292
		vD = K
		vE = qL
		vF = A
		vG = ik
		vH = z
		vI = ik
		vJ = ik
		goto eh
	}
	if z == K {
		goto f4
	}
	qN = 0
	F5 = m.G1
	F6 = m.Env.PyDict_SetItemString(m, q, F5+76538, K)
	a = m.M
	if !(qN <= F6) {
		gG = 292
		gH = K
		gI = qN
		gJ = A
		gK = q
		gL = z
		goto v
	}
f4:
	qO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < qO {
		goto ck
	}
	qP = qO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = qP
	if qP != 0 {
		goto ck
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
ck:
	F7 = *(*int32)(unsafe.Add(a, uint32(q)+4))
	F8 = m.G9
	qQ = m.G1
	qR = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[344])))
	qS = *(*int32)(unsafe.Add(a, uint32(qQ)+uint32(_consts[366])))
	if F7 != F8 {
		goto f5
	}
	F9 = m.Env.PyDict_SetItem(m, q, qS, qR)
	a = m.M
	qT = F9
f6:
	gk = 0
	if gk <= qT {
		goto f7
	}
	aq = 299
	ar = A
	as = 0
	at = q
	au = z
	av = gk
	goto j
f5:
	Ga = m.Env.PyObject_SetItem(m, q, qS, qR)
	a = m.M
	qT = Ga
	goto f6
f7:
	qU = 302
	Gb = m.G1
	Gc = *(*int32)(unsafe.Add(a, uint32(Gb)+uint32(_consts[355])))
	di = Fn9189(m, Gc)
	a = m.M
	if di == 0 {
		b2 = qU
		b3 = A
		b4 = q
		b5 = z
		b6 = gk
		goto o
	}
	eL = m.G1
	Gd = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[477])))
	Ge = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[364])))
	Gf = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[341])))
	Gg = *(*int32)(unsafe.Add(a, uint32(eL)+uint32(_consts[478])))
	dj = Fn9194(m, eL+773920, Gd, Ge, Gf, Gg)
	a = m.M
	if dj == 0 {
		gl = 0
		ab = 301
		ac = gl
		ad = gl
		S = A
		ae = gl
		af = q
		ag = z
		ah = gk
		ai = gl
		aj = di
		goto h
	}
	Gh = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dj
	qV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = qV
	eM = Fn9195(m, di, b+68, -2147483647, qV)
	a = m.M
	qW = *(*int32)(unsafe.Add(a, uint32(dj)))
	if 1073741823 < qW {
		goto cl
	}
	qX = qW + -1
	*(*int32)(unsafe.Add(a, uint32(dj))) = qX
	if qX != 0 {
		goto cl
	}
	m.Env.X_Py_Dealloc(m, dj)
	a = m.M
cl:
	qY = *(*int32)(unsafe.Add(a, uint32(di)))
	if 1073741823 < qY {
		goto cm
	}
	qZ = qY + -1
	*(*int32)(unsafe.Add(a, uint32(di))) = qZ
	if qZ != 0 {
		goto cm
	}
	m.Env.X_Py_Dealloc(m, di)
	a = m.M
cm:
	if eM == 0 {
		gv = qU
		gw = A
		gx = q
		gy = z
		goto y
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = il
	Gi = m.G1
	Gj = *(*int32)(unsafe.Add(a, uint32(Gi)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eM
	bE = Fn9195(m, Gj, b+68, -2147483647, il)
	a = m.M
	q0 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if 1073741823 < q0 {
		goto cn
	}
	q1 = q0 + -1
	*(*int32)(unsafe.Add(a, uint32(eM))) = q1
	if q1 != 0 {
		goto cn
	}
	m.Env.X_Py_Dealloc(m, eM)
	a = m.M
cn:
	if bE == 0 {
		dX = 301
		dY = il
		dZ = A
		d0 = 0
		d1 = q
		d2 = z
		goto q
	}
	Gk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Gl = m.G9
	Gm = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(Gm)+uint32(_consts[479])))
	if Gk != Gl {
		goto f8
	}
	Gn = m.Env.PyDict_SetItem(m, q, q2, bE)
	a = m.M
	q3 = Gn
f9:
	if 0 <= q3 {
		goto ga
	}
	t = 301
	u = bE
	v = A
	w = q
	x = z
	goto c
f8:
	Go = m.Env.PyObject_SetItem(m, q, q2, bE)
	a = m.M
	q3 = Go
	goto f9
ga:
	q4 = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < q4 {
		goto co
	}
	q5 = q4 + -1
	*(*int32)(unsafe.Add(a, uint32(bE))) = q5
	if q5 != 0 {
		goto co
	}
	m.Env.X_Py_Dealloc(m, bE)
	a = m.M
co:
	im = 0
	q6 = 308
	Gp = m.G1
	Gq = *(*int32)(unsafe.Add(a, uint32(Gp)+uint32(_consts[355])))
	dk = Fn9189(m, Gq)
	a = m.M
	if dk == im {
		aE = q6
		aF = im
		aG = A
		aH = q
		aI = z
		goto l
	}
	eN = m.G1
	Gr = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[480])))
	Gs = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[364])))
	Gt = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[341])))
	Gu = *(*int32)(unsafe.Add(a, uint32(eN)+uint32(_consts[481])))
	dl = Fn9194(m, eN+773936, Gr, Gs, Gt, Gu)
	a = m.M
	if dl == 0 {
		q7 = 0
		fd = 307
		fe = im
		ff = A
		fg = q7
		fh = q
		fi = z
		fj = dk
		fk = q7
		goto t
	}
	Gv = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dl)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dl
	q8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q8
	eO = Fn9195(m, dk, b+68, -2147483647, q8)
	a = m.M
	q9 = *(*int32)(unsafe.Add(a, uint32(dl)))
	if 1073741823 < q9 {
		goto cp
	}
	ra = q9 + -1
	*(*int32)(unsafe.Add(a, uint32(dl))) = ra
	if ra != 0 {
		goto cp
	}
	m.Env.X_Py_Dealloc(m, dl)
	a = m.M
cp:
	rb = *(*int32)(unsafe.Add(a, uint32(dk)))
	if 1073741823 < rb {
		goto cq
	}
	rc = rb + -1
	*(*int32)(unsafe.Add(a, uint32(dk))) = rc
	if rc != 0 {
		goto cq
	}
	m.Env.X_Py_Dealloc(m, dk)
	a = m.M
cq:
	if eO == 0 {
		gv = q6
		gw = A
		gx = q
		gy = z
		goto y
	}
	in = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = in
	Gw = m.G1
	Gx = *(*int32)(unsafe.Add(a, uint32(Gw)+uint32(_consts[377])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = eO
	bF = Fn9195(m, Gx, b+68, -2147483647, in)
	a = m.M
	rd = *(*int32)(unsafe.Add(a, uint32(eO)))
	if 1073741823 < rd {
		goto cr
	}
	re = rd + -1
	*(*int32)(unsafe.Add(a, uint32(eO))) = re
	if re != 0 {
		goto cr
	}
	m.Env.X_Py_Dealloc(m, eO)
	a = m.M
cr:
	if bF == 0 {
		dX = 307
		dY = in
		dZ = A
		d0 = 0
		d1 = q
		d2 = z
		goto q
	}
	Gy = *(*int32)(unsafe.Add(a, uint32(q)+4))
	Gz = m.G9
	GA = m.G1
	rf = *(*int32)(unsafe.Add(a, uint32(GA)+uint32(_consts[482])))
	if Gy != Gz {
		goto gb
	}
	GB = m.Env.PyDict_SetItem(m, q, rf, bF)
	a = m.M
	rg = GB
gc:
	if 0 <= rg {
		goto gd
	}
	t = 307
	u = bF
	v = A
	w = q
	x = z
	goto c
gb:
	GC = m.Env.PyObject_SetItem(m, q, rf, bF)
	a = m.M
	rg = GC
	goto gc
gd:
	rh = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < rh {
		goto cs
	}
	ri = rh + -1
	*(*int32)(unsafe.Add(a, uint32(bF))) = ri
	if ri != 0 {
		goto cs
	}
	m.Env.X_Py_Dealloc(m, bF)
	a = m.M
cs:
	rj = 317
	eP = m.G1
	GD = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[483])))
	GE = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[364])))
	GF = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[341])))
	GG = *(*int32)(unsafe.Add(a, uint32(eP)+uint32(_consts[484])))
	aS = Fn9194(m, eP+773952, GD, GE, GF, GG)
	a = m.M
	if aS == 0 {
		gv = rj
		gw = A
		gx = q
		gy = z
		goto y
	}
	GH = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aS)
	a = m.M
	GI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	GJ = m.G9
	GK = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(GK)+uint32(_consts[431])))
	if GI != GJ {
		goto ge
	}
	GL = m.Env.PyDict_SetItem(m, q, rk, aS)
	a = m.M
	rl = GL
gf:
	if rl < 0 {
		t = rj
		u = aS
		v = A
		w = q
		x = z
		goto c
	}
	rm = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < rm {
		goto ct
	}
	rn = rm + -1
	*(*int32)(unsafe.Add(a, uint32(aS))) = rn
	if rn != 0 {
		goto ct
	}
	m.Env.X_Py_Dealloc(m, aS)
	a = m.M
ct:
	io = 0
	GN = m.G1
	GO = *(*int32)(unsafe.Add(a, uint32(GN)+uint32(_consts[361])))
	bG = Fn9191(m, A, GO, z, q, io, io)
	a = m.M
	if bG != 0 {
		goto gg
	}
	dX = 292
	dY = io
	dZ = A
	d0 = 0
	d1 = q
	d2 = z
	goto q
ge:
	GM = m.Env.PyObject_SetItem(m, q, rk, aS)
	a = m.M
	rl = GM
	goto gf
gg:
	GP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bG)
	a = m.M
	ro = m.G1
	GQ = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[341])))
	GR = *(*int32)(unsafe.Add(a, uint32(ro)+uint32(_consts[361])))
	GS = m.Env.PyDict_SetItem(m, GQ, GR, bG)
	a = m.M
	if !(0 <= GS) {
		t = 292
		u = bG
		v = A
		w = q
		x = z
		goto c
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < rp {
		goto cu
	}
	rq = rp + -1
	*(*int32)(unsafe.Add(a, uint32(bG))) = rq
	if rq != 0 {
		goto cu
	}
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
cu:
	rr = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < rr {
		goto cv
	}
	rs = rr + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = rs
	if rs != 0 {
		goto cv
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
cv:
	rt = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < rt {
		goto cw
	}
	ru = rt + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ru
	if ru != 0 {
		goto cw
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
cw:
	rv = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < rv {
		goto cx
	}
	rw = rv + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = rw
	if rw != 0 {
		goto cx
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
cx:
	GT = m.G1
	GU = *(*int32)(unsafe.Add(a, uint32(GT)+uint32(_consts[361])))
	dm = Fn9189(m, GU)
	a = m.M
	if dm == 0 {
		r = 1
		s = 328
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = dm
	I = m.Env.PyTuple_FromArray(m, b+64, int32(1))
	a = m.M
	if I == 0 {
		rx = 0
		uN = 328
		uO = rx
		uP = dm
		uQ = rx
		goto ar
	}
	ry = *(*int32)(unsafe.Add(a, uint32(dm)))
	if 1073741823 < ry {
		goto cy
	}
	rz = ry + -1
	*(*int32)(unsafe.Add(a, uint32(dm))) = rz
	if rz != 0 {
		goto cy
	}
	m.Env.X_Py_Dealloc(m, dm)
	a = m.M
cy:
	rA = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rA {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = rA + 1
gh:
	gm = 328
	j = Fn9192(m, I)
	a = m.M
	if j == 0 {
		bH = 0
		ab = gm
		ac = bH
		ad = bH
		S = I
		ae = bH
		af = bH
		ag = I
		ah = bH
		ai = bH
		aj = bH
		goto h
	}
	rB = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rB {
		goto cz
	}
	rC = rB + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rC
	if rC != 0 {
		goto cz
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cz:
	rD = 0
	k = Fn9193(m, rD, j)
	a = m.M
	if k == 0 {
		gn = 0
		v8 = gm
		v9 = rD
		wa = I
		wb = gn
		wc = j
		wd = gn
		we = gn
		wf = gn
		goto T
	}
	ip = 0
	iq = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[362])))
	GV = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[364])))
	GW = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[485])))
	e = Fn9190(m, k, j, rE, rE, ip, GV, GW)
	a = m.M
	if e == ip {
		aE = gm
		aF = ip
		aG = I
		aH = j
		aI = k
		goto l
	}
	if j == I {
		goto gi
	}
	GX = m.G1
	GY = m.Env.PyDict_SetItemString(m, e, GX+76538, I)
	a = m.M
	if GY < 0 {
		t = gm
		u = e
		v = I
		w = j
		x = k
		goto c
	}
gi:
	rF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < rF {
		goto cA
	}
	rG = rF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = rG
	if rG != 0 {
		goto cA
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
cA:
	GZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	G2 = m.G9
	rH = m.G1
	rI = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[344])))
	rJ = *(*int32)(unsafe.Add(a, uint32(rH)+uint32(_consts[366])))
	if GZ != G2 {
		goto gj
	}
	Ha = m.Env.PyDict_SetItem(m, e, rJ, rI)
	a = m.M
	rK = Ha
gk:
	gp = 0
	if gp <= rK {
		goto gl
	}
	al = 335
	am = e
	an = j
	ao = k
	ap = gp
	goto k
gj:
	Hb = m.Env.PyObject_SetItem(m, e, rJ, rI)
	a = m.M
	rK = Hb
	goto gk
gl:
	ir = 337
	Hc = m.G1
	Hd = *(*int32)(unsafe.Add(a, uint32(Hc)+uint32(_consts[355])))
	dn = Fn9189(m, Hd)
	a = m.M
	if dn == 0 {
		al = ir
		am = e
		an = j
		ao = k
		ap = gp
		goto k
	}
	eQ = m.G1
	He = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[486])))
	Hf = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[364])))
	Hg = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[341])))
	Hh = *(*int32)(unsafe.Add(a, uint32(eQ)+uint32(_consts[487])))
	do = Fn9194(m, eQ+773968, He, Hf, Hg, Hh)
	a = m.M
	if do == 0 {
		dQ = ir
		dR = e
		dS = 0
		dT = j
		dU = k
		dV = dn
		dW = gp
		goto s
	}
	Hi = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, do)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = do
	rL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = rL
	bI = Fn9195(m, dn, b+68, -2147483647, rL)
	a = m.M
	rM = *(*int32)(unsafe.Add(a, uint32(do)))
	if 1073741823 < rM {
		goto cB
	}
	rN = rM + -1
	*(*int32)(unsafe.Add(a, uint32(do))) = rN
	if rN != 0 {
		goto cB
	}
	m.Env.X_Py_Dealloc(m, do)
	a = m.M
cB:
	rO = *(*int32)(unsafe.Add(a, uint32(dn)))
	if 1073741823 < rO {
		goto cC
	}
	rP = rO + -1
	*(*int32)(unsafe.Add(a, uint32(dn))) = rP
	if rP != 0 {
		goto cC
	}
	m.Env.X_Py_Dealloc(m, dn)
	a = m.M
cC:
	if bI == 0 {
		y = ir
		goto d
	}
	Hj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Hk = m.G9
	Hl = m.G1
	rQ = *(*int32)(unsafe.Add(a, uint32(Hl)+uint32(_consts[488])))
	if Hj != Hk {
		goto gm
	}
	Hm = m.Env.PyDict_SetItem(m, e, rQ, bI)
	a = m.M
	rR = Hm
gn:
	rS = 0
	if rS <= rR {
		goto gp
	}
	B = 337
	C = e
	D = bI
	E = j
	F = k
	G = rS
	goto e
gm:
	Hn = m.Env.PyObject_SetItem(m, e, rQ, bI)
	a = m.M
	rR = Hn
	goto gn
gp:
	rT = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < rT {
		goto cD
	}
	rU = rT + -1
	*(*int32)(unsafe.Add(a, uint32(bI))) = rU
	if rU != 0 {
		goto cD
	}
	m.Env.X_Py_Dealloc(m, bI)
	a = m.M
cD:
	eR = m.G1
	Ho = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[489])))
	Hp = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[364])))
	Hq = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[341])))
	Hr = *(*int32)(unsafe.Add(a, uint32(eR)+uint32(_consts[490])))
	aT = Fn9194(m, eR+773984, Ho, Hp, Hq, Hr)
	a = m.M
	if aT == 0 {
		al = 342
		am = e
		an = j
		ao = k
		ap = 0
		goto k
	}
	Hs = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aT)
	a = m.M
	Ht = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Hu = m.G9
	Hv = m.G1
	rV = *(*int32)(unsafe.Add(a, uint32(Hv)+uint32(_consts[491])))
	if Ht != Hu {
		goto gq
	}
	Hw = m.Env.PyDict_SetItem(m, e, rV, aT)
	a = m.M
	rW = Hw
gr:
	rX = 0
	if rX <= rW {
		goto gs
	}
	B = 342
	C = e
	D = aT
	E = j
	F = k
	G = rX
	goto e
gq:
	Hx = m.Env.PyObject_SetItem(m, e, rV, aT)
	a = m.M
	rW = Hx
	goto gr
gs:
	rY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 1073741823 < rY {
		goto cE
	}
	rZ = rY + -1
	*(*int32)(unsafe.Add(a, uint32(aT))) = rZ
	if rZ != 0 {
		goto cE
	}
	m.Env.X_Py_Dealloc(m, aT)
	a = m.M
cE:
	is = 346
	Hy = m.G1
	Hz = *(*int32)(unsafe.Add(a, uint32(Hy)+uint32(_consts[355])))
	dp = Fn9189(m, Hz)
	a = m.M
	if dp == 0 {
		y = is
		goto d
	}
	eS = m.G1
	HA = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[492])))
	HB = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[364])))
	HC = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[341])))
	HD = *(*int32)(unsafe.Add(a, uint32(eS)+uint32(_consts[493])))
	bJ = Fn9194(m, eS+774000, HA, HB, HC, HD)
	a = m.M
	if bJ == 0 {
		gq = 0
		aW = is
		aX = e
		aY = gq
		aZ = gq
		a0 = j
		a1 = k
		a2 = dp
		a3 = gq
		a4 = gq
		goto r
	}
	HE = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bJ)
	a = m.M
	HF = m.G1
	it = *(*int32)(unsafe.Add(a, uint32(HF)+uint32(_consts[353])))
	*(*int32)(unsafe.Add(a, uint32(bJ)+64)) = it
	r0 = *(*int32)(unsafe.Add(a, uint32(it)))
	if 1073741823 < r0 {
		goto gt
	}
	*(*int32)(unsafe.Add(a, uint32(it))) = r0 + 1
gt:
	r1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	bK = Fn9195(m, dp, b+68, -2147483647, r1)
	a = m.M
	r2 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < r2 {
		goto cF
	}
	r3 = r2 + -1
	*(*int32)(unsafe.Add(a, uint32(bJ))) = r3
	if r3 != 0 {
		goto cF
	}
	m.Env.X_Py_Dealloc(m, bJ)
	a = m.M
cF:
	r4 = *(*int32)(unsafe.Add(a, uint32(dp)))
	if 1073741823 < r4 {
		goto cG
	}
	r5 = r4 + -1
	*(*int32)(unsafe.Add(a, uint32(dp))) = r5
	if r5 != 0 {
		goto cG
	}
	m.Env.X_Py_Dealloc(m, dp)
	a = m.M
cG:
	if bK == 0 {
		y = is
		goto d
	}
	HG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	HH = m.G9
	HI = m.G1
	r6 = *(*int32)(unsafe.Add(a, uint32(HI)+uint32(_consts[414])))
	if HG != HH {
		goto gu
	}
	HJ = m.Env.PyDict_SetItem(m, e, r6, bK)
	a = m.M
	r7 = HJ
gv:
	r8 = 0
	if r8 <= r7 {
		goto gw
	}
	B = 346
	C = e
	D = bK
	E = j
	F = k
	G = r8
	goto e
gu:
	HK = m.Env.PyObject_SetItem(m, e, r6, bK)
	a = m.M
	r7 = HK
	goto gv
gw:
	r9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < r9 {
		goto cH
	}
	sa = r9 + -1
	*(*int32)(unsafe.Add(a, uint32(bK))) = sa
	if sa != 0 {
		goto cH
	}
	m.Env.X_Py_Dealloc(m, bK)
	a = m.M
cH:
	iu = 357
	HL = m.G1
	HM = *(*int32)(unsafe.Add(a, uint32(HL)+uint32(_consts[355])))
	dq = Fn9189(m, HM)
	a = m.M
	if dq == 0 {
		y = iu
		goto d
	}
	eT = m.G1
	HN = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[494])))
	HO = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[364])))
	HP = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[341])))
	HQ = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[495])))
	dr = Fn9194(m, eT+774016, HN, HO, HP, HQ)
	a = m.M
	if dr == 0 {
		e7 = iu
		e8 = e
		e9 = dq
		fa = j
		fb = k
		fc = 0
		goto w
	}
	HR = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dr)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dr
	sb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sb
	bL = Fn9195(m, dq, b+68, -2147483647, sb)
	a = m.M
	sc = *(*int32)(unsafe.Add(a, uint32(dr)))
	if 1073741823 < sc {
		goto cI
	}
	sd = sc + -1
	*(*int32)(unsafe.Add(a, uint32(dr))) = sd
	if sd != 0 {
		goto cI
	}
	m.Env.X_Py_Dealloc(m, dr)
	a = m.M
cI:
	se = *(*int32)(unsafe.Add(a, uint32(dq)))
	if 1073741823 < se {
		goto cJ
	}
	sf = se + -1
	*(*int32)(unsafe.Add(a, uint32(dq))) = sf
	if sf != 0 {
		goto cJ
	}
	m.Env.X_Py_Dealloc(m, dq)
	a = m.M
cJ:
	if bL == 0 {
		y = iu
		goto d
	}
	HS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	HT = m.G9
	HU = m.G1
	sg = *(*int32)(unsafe.Add(a, uint32(HU)+uint32(_consts[496])))
	if HS != HT {
		goto gx
	}
	HV = m.Env.PyDict_SetItem(m, e, sg, bL)
	a = m.M
	sh = HV
gy:
	si = 0
	if si <= sh {
		goto gz
	}
	B = 357
	C = e
	D = bL
	E = j
	F = k
	G = si
	goto e
gx:
	HW = m.Env.PyObject_SetItem(m, e, sg, bL)
	a = m.M
	sh = HW
	goto gy
gz:
	sj = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < sj {
		goto cK
	}
	sk = sj + -1
	*(*int32)(unsafe.Add(a, uint32(bL))) = sk
	if sk != 0 {
		goto cK
	}
	m.Env.X_Py_Dealloc(m, bL)
	a = m.M
cK:
	iv = 362
	HX = m.G1
	HY = *(*int32)(unsafe.Add(a, uint32(HX)+uint32(_consts[355])))
	ds = Fn9189(m, HY)
	a = m.M
	if ds == 0 {
		y = iv
		goto d
	}
	eU = m.G1
	HZ = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[497])))
	H0 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[364])))
	H1 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[341])))
	H2 = *(*int32)(unsafe.Add(a, uint32(eU)+uint32(_consts[498])))
	dt = Fn9194(m, eU+774032, HZ, H0, H1, H2)
	a = m.M
	if dt == 0 {
		sl = 0
		dQ = iv
		dR = e
		dS = sl
		dT = j
		dU = k
		dV = ds
		dW = sl
		goto s
	}
	H3 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dt)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dt
	sm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sm
	bM = Fn9195(m, ds, b+68, -2147483647, sm)
	a = m.M
	sn = *(*int32)(unsafe.Add(a, uint32(dt)))
	if 1073741823 < sn {
		goto cL
	}
	so = sn + -1
	*(*int32)(unsafe.Add(a, uint32(dt))) = so
	if so != 0 {
		goto cL
	}
	m.Env.X_Py_Dealloc(m, dt)
	a = m.M
cL:
	sp = *(*int32)(unsafe.Add(a, uint32(ds)))
	if 1073741823 < sp {
		goto cM
	}
	sq = sp + -1
	*(*int32)(unsafe.Add(a, uint32(ds))) = sq
	if sq != 0 {
		goto cM
	}
	m.Env.X_Py_Dealloc(m, ds)
	a = m.M
cM:
	if bM == 0 {
		y = iv
		goto d
	}
	H4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	H5 = m.G9
	H6 = m.G1
	sr = *(*int32)(unsafe.Add(a, uint32(H6)+uint32(_consts[499])))
	if H4 != H5 {
		goto gA
	}
	H7 = m.Env.PyDict_SetItem(m, e, sr, bM)
	a = m.M
	ss = H7
gB:
	st = 0
	if st <= ss {
		goto gC
	}
	B = 362
	C = e
	D = bM
	E = j
	F = k
	G = st
	goto e
gA:
	H8 = m.Env.PyObject_SetItem(m, e, sr, bM)
	a = m.M
	ss = H8
	goto gB
gC:
	su = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < su {
		goto cN
	}
	sv = su + -1
	*(*int32)(unsafe.Add(a, uint32(bM))) = sv
	if sv != 0 {
		goto cN
	}
	m.Env.X_Py_Dealloc(m, bM)
	a = m.M
cN:
	iw = 367
	H9 = m.G1
	Ia = *(*int32)(unsafe.Add(a, uint32(H9)+uint32(_consts[355])))
	du = Fn9189(m, Ia)
	a = m.M
	if du == 0 {
		y = iw
		goto d
	}
	eV = m.G1
	Ib = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[500])))
	Ic = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[364])))
	Id = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[341])))
	Ie = *(*int32)(unsafe.Add(a, uint32(eV)+uint32(_consts[501])))
	dv = Fn9194(m, eV+774048, Ib, Ic, Id, Ie)
	a = m.M
	if dv == 0 {
		gr = 0
		aW = iw
		aX = e
		aY = gr
		aZ = gr
		a0 = j
		a1 = k
		a2 = du
		a3 = gr
		a4 = gr
		goto r
	}
	If = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dv)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dv
	sw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sw
	bN = Fn9195(m, du, b+68, -2147483647, sw)
	a = m.M
	sx = *(*int32)(unsafe.Add(a, uint32(dv)))
	if 1073741823 < sx {
		goto cO
	}
	sy = sx + -1
	*(*int32)(unsafe.Add(a, uint32(dv))) = sy
	if sy != 0 {
		goto cO
	}
	m.Env.X_Py_Dealloc(m, dv)
	a = m.M
cO:
	sz = *(*int32)(unsafe.Add(a, uint32(du)))
	if 1073741823 < sz {
		goto cP
	}
	sA = sz + -1
	*(*int32)(unsafe.Add(a, uint32(du))) = sA
	if sA != 0 {
		goto cP
	}
	m.Env.X_Py_Dealloc(m, du)
	a = m.M
cP:
	if bN == 0 {
		y = iw
		goto d
	}
	Ig = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Ih = m.G9
	Ii = m.G1
	sB = *(*int32)(unsafe.Add(a, uint32(Ii)+uint32(_consts[502])))
	if Ig != Ih {
		goto gD
	}
	Ij = m.Env.PyDict_SetItem(m, e, sB, bN)
	a = m.M
	sC = Ij
gE:
	sD = 0
	if sD <= sC {
		goto gF
	}
	B = 367
	C = e
	D = bN
	E = j
	F = k
	G = sD
	goto e
gD:
	Ik = m.Env.PyObject_SetItem(m, e, sB, bN)
	a = m.M
	sC = Ik
	goto gE
gF:
	sE = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < sE {
		goto cQ
	}
	sF = sE + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = sF
	if sF != 0 {
		goto cQ
	}
	m.Env.X_Py_Dealloc(m, bN)
	a = m.M
cQ:
	ix = 372
	Il = m.G1
	Im = *(*int32)(unsafe.Add(a, uint32(Il)+uint32(_consts[355])))
	dw = Fn9189(m, Im)
	a = m.M
	if dw == 0 {
		y = ix
		goto d
	}
	eW = m.G1
	In = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[503])))
	Io = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[364])))
	Ip = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[341])))
	Iq = *(*int32)(unsafe.Add(a, uint32(eW)+uint32(_consts[504])))
	dx = Fn9194(m, eW+774064, In, Io, Ip, Iq)
	a = m.M
	if dx == 0 {
		e7 = ix
		e8 = e
		e9 = dw
		fa = j
		fb = k
		fc = 0
		goto w
	}
	Ir = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dx)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dx
	sG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sG
	bO = Fn9195(m, dw, b+68, -2147483647, sG)
	a = m.M
	sH = *(*int32)(unsafe.Add(a, uint32(dx)))
	if 1073741823 < sH {
		goto cR
	}
	sI = sH + -1
	*(*int32)(unsafe.Add(a, uint32(dx))) = sI
	if sI != 0 {
		goto cR
	}
	m.Env.X_Py_Dealloc(m, dx)
	a = m.M
cR:
	sJ = *(*int32)(unsafe.Add(a, uint32(dw)))
	if 1073741823 < sJ {
		goto cS
	}
	sK = sJ + -1
	*(*int32)(unsafe.Add(a, uint32(dw))) = sK
	if sK != 0 {
		goto cS
	}
	m.Env.X_Py_Dealloc(m, dw)
	a = m.M
cS:
	if bO == 0 {
		y = ix
		goto d
	}
	Is = *(*int32)(unsafe.Add(a, uint32(e)+4))
	It = m.G9
	Iu = m.G1
	sL = *(*int32)(unsafe.Add(a, uint32(Iu)+uint32(_consts[505])))
	if Is != It {
		goto gG
	}
	Iv = m.Env.PyDict_SetItem(m, e, sL, bO)
	a = m.M
	sM = Iv
gH:
	sN = 0
	if sN <= sM {
		goto gI
	}
	B = 372
	C = e
	D = bO
	E = j
	F = k
	G = sN
	goto e
gG:
	Iw = m.Env.PyObject_SetItem(m, e, sL, bO)
	a = m.M
	sM = Iw
	goto gH
gI:
	sO = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < sO {
		goto cT
	}
	sP = sO + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = sP
	if sP != 0 {
		goto cT
	}
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
cT:
	iy = 377
	Ix = m.G1
	Iy = *(*int32)(unsafe.Add(a, uint32(Ix)+uint32(_consts[355])))
	dy = Fn9189(m, Iy)
	a = m.M
	if dy == 0 {
		y = iy
		goto d
	}
	eX = m.G1
	Iz = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[506])))
	IA = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[364])))
	IB = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[341])))
	IC = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[507])))
	dz = Fn9194(m, eX+774080, Iz, IA, IB, IC)
	a = m.M
	if dz == 0 {
		sQ = 0
		dQ = iy
		dR = e
		dS = sQ
		dT = j
		dU = k
		dV = dy
		dW = sQ
		goto s
	}
	ID = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dz)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dz
	sR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = sR
	bP = Fn9195(m, dy, b+68, -2147483647, sR)
	a = m.M
	sS = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 1073741823 < sS {
		goto cU
	}
	sT = sS + -1
	*(*int32)(unsafe.Add(a, uint32(dz))) = sT
	if sT != 0 {
		goto cU
	}
	m.Env.X_Py_Dealloc(m, dz)
	a = m.M
cU:
	sU = *(*int32)(unsafe.Add(a, uint32(dy)))
	if 1073741823 < sU {
		goto cV
	}
	sV = sU + -1
	*(*int32)(unsafe.Add(a, uint32(dy))) = sV
	if sV != 0 {
		goto cV
	}
	m.Env.X_Py_Dealloc(m, dy)
	a = m.M
cV:
	if bP == 0 {
		y = iy
		goto d
	}
	IE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	IF = m.G9
	IG = m.G1
	sW = *(*int32)(unsafe.Add(a, uint32(IG)+uint32(_consts[508])))
	if IE != IF {
		goto gJ
	}
	IH = m.Env.PyDict_SetItem(m, e, sW, bP)
	a = m.M
	sX = IH
gK:
	sY = 0
	if sY <= sX {
		goto gL
	}
	B = 377
	C = e
	D = bP
	E = j
	F = k
	G = sY
	goto e
gJ:
	II = m.Env.PyObject_SetItem(m, e, sW, bP)
	a = m.M
	sX = II
	goto gK
gL:
	sZ = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < sZ {
		goto cW
	}
	s0 = sZ + -1
	*(*int32)(unsafe.Add(a, uint32(bP))) = s0
	if s0 != 0 {
		goto cW
	}
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
cW:
	iz = 382
	IJ = m.G1
	IK = *(*int32)(unsafe.Add(a, uint32(IJ)+uint32(_consts[355])))
	dA = Fn9189(m, IK)
	a = m.M
	if dA == 0 {
		y = iz
		goto d
	}
	eY = m.G1
	IL = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[509])))
	IM = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[364])))
	IN = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[341])))
	IO = *(*int32)(unsafe.Add(a, uint32(eY)+uint32(_consts[510])))
	dB = Fn9194(m, eY+774096, IL, IM, IN, IO)
	a = m.M
	if dB == 0 {
		gs = 0
		aW = iz
		aX = e
		aY = gs
		aZ = gs
		a0 = j
		a1 = k
		a2 = dA
		a3 = gs
		a4 = gs
		goto r
	}
	IP = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dB)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dB
	s1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s1
	bQ = Fn9195(m, dA, b+68, -2147483647, s1)
	a = m.M
	s2 = *(*int32)(unsafe.Add(a, uint32(dB)))
	if 1073741823 < s2 {
		goto cX
	}
	s3 = s2 + -1
	*(*int32)(unsafe.Add(a, uint32(dB))) = s3
	if s3 != 0 {
		goto cX
	}
	m.Env.X_Py_Dealloc(m, dB)
	a = m.M
cX:
	s4 = *(*int32)(unsafe.Add(a, uint32(dA)))
	if 1073741823 < s4 {
		goto cY
	}
	s5 = s4 + -1
	*(*int32)(unsafe.Add(a, uint32(dA))) = s5
	if s5 != 0 {
		goto cY
	}
	m.Env.X_Py_Dealloc(m, dA)
	a = m.M
cY:
	if bQ == 0 {
		y = iz
		goto d
	}
	IQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	IR = m.G9
	IS = m.G1
	s6 = *(*int32)(unsafe.Add(a, uint32(IS)+uint32(_consts[511])))
	if IQ != IR {
		goto gM
	}
	IT = m.Env.PyDict_SetItem(m, e, s6, bQ)
	a = m.M
	s7 = IT
gN:
	s8 = 0
	if s8 <= s7 {
		goto gO
	}
	B = 382
	C = e
	D = bQ
	E = j
	F = k
	G = s8
	goto e
gM:
	IU = m.Env.PyObject_SetItem(m, e, s6, bQ)
	a = m.M
	s7 = IU
	goto gN
gO:
	s9 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < s9 {
		goto cZ
	}
	ta = s9 + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ta
	if ta != 0 {
		goto cZ
	}
	m.Env.X_Py_Dealloc(m, bQ)
	a = m.M
cZ:
	iA = 387
	IV = m.G1
	IW = *(*int32)(unsafe.Add(a, uint32(IV)+uint32(_consts[355])))
	dC = Fn9189(m, IW)
	a = m.M
	if dC == 0 {
		y = iA
		goto d
	}
	eZ = m.G1
	IX = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[512])))
	IY = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[364])))
	IZ = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[341])))
	I0 = *(*int32)(unsafe.Add(a, uint32(eZ)+uint32(_consts[513])))
	dD = Fn9194(m, eZ+774112, IX, IY, IZ, I0)
	a = m.M
	if dD == 0 {
		e7 = iA
		e8 = e
		e9 = dC
		fa = j
		fb = k
		fc = 0
		goto w
	}
	I1 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dD)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dD
	tb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tb
	bR = Fn9195(m, dC, b+68, -2147483647, tb)
	a = m.M
	tc = *(*int32)(unsafe.Add(a, uint32(dD)))
	if 1073741823 < tc {
		goto c0
	}
	td = tc + -1
	*(*int32)(unsafe.Add(a, uint32(dD))) = td
	if td != 0 {
		goto c0
	}
	m.Env.X_Py_Dealloc(m, dD)
	a = m.M
c0:
	te = *(*int32)(unsafe.Add(a, uint32(dC)))
	if 1073741823 < te {
		goto c1
	}
	tf = te + -1
	*(*int32)(unsafe.Add(a, uint32(dC))) = tf
	if tf != 0 {
		goto c1
	}
	m.Env.X_Py_Dealloc(m, dC)
	a = m.M
c1:
	if bR == 0 {
		y = iA
		goto d
	}
	I2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	I3 = m.G9
	I4 = m.G1
	tg = *(*int32)(unsafe.Add(a, uint32(I4)+uint32(_consts[514])))
	if I2 != I3 {
		goto gP
	}
	I5 = m.Env.PyDict_SetItem(m, e, tg, bR)
	a = m.M
	th = I5
gQ:
	ti = 0
	if ti <= th {
		goto gR
	}
	B = 387
	C = e
	D = bR
	E = j
	F = k
	G = ti
	goto e
gP:
	I6 = m.Env.PyObject_SetItem(m, e, tg, bR)
	a = m.M
	th = I6
	goto gQ
gR:
	tj = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < tj {
		goto c2
	}
	tk = tj + -1
	*(*int32)(unsafe.Add(a, uint32(bR))) = tk
	if tk != 0 {
		goto c2
	}
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
c2:
	iB = 392
	I7 = m.G1
	I8 = *(*int32)(unsafe.Add(a, uint32(I7)+uint32(_consts[355])))
	dE = Fn9189(m, I8)
	a = m.M
	if dE == 0 {
		y = iB
		goto d
	}
	e0 = m.G1
	I9 = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[515])))
	Ja = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[364])))
	Jb = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[341])))
	Jc = *(*int32)(unsafe.Add(a, uint32(e0)+uint32(_consts[516])))
	dF = Fn9194(m, e0+774128, I9, Ja, Jb, Jc)
	a = m.M
	if dF == 0 {
		tl = 0
		dQ = iB
		dR = e
		dS = tl
		dT = j
		dU = k
		dV = dE
		dW = tl
		goto s
	}
	Jd = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dF)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dF
	tm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tm
	bS = Fn9195(m, dE, b+68, -2147483647, tm)
	a = m.M
	tn = *(*int32)(unsafe.Add(a, uint32(dF)))
	if 1073741823 < tn {
		goto c3
	}
	to = tn + -1
	*(*int32)(unsafe.Add(a, uint32(dF))) = to
	if to != 0 {
		goto c3
	}
	m.Env.X_Py_Dealloc(m, dF)
	a = m.M
c3:
	tp = *(*int32)(unsafe.Add(a, uint32(dE)))
	if 1073741823 < tp {
		goto c4
	}
	tq = tp + -1
	*(*int32)(unsafe.Add(a, uint32(dE))) = tq
	if tq != 0 {
		goto c4
	}
	m.Env.X_Py_Dealloc(m, dE)
	a = m.M
c4:
	if bS == 0 {
		y = iB
		goto d
	}
	Je = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Jf = m.G9
	Jg = m.G1
	tr = *(*int32)(unsafe.Add(a, uint32(Jg)+uint32(_consts[517])))
	if Je != Jf {
		goto gS
	}
	Jh = m.Env.PyDict_SetItem(m, e, tr, bS)
	a = m.M
	ts = Jh
gT:
	tt = 0
	if tt <= ts {
		goto gU
	}
	B = 392
	C = e
	D = bS
	E = j
	F = k
	G = tt
	goto e
gS:
	Ji = m.Env.PyObject_SetItem(m, e, tr, bS)
	a = m.M
	ts = Ji
	goto gT
gU:
	tu = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < tu {
		goto c5
	}
	tv = tu + -1
	*(*int32)(unsafe.Add(a, uint32(bS))) = tv
	if tv != 0 {
		goto c5
	}
	m.Env.X_Py_Dealloc(m, bS)
	a = m.M
c5:
	iC = 397
	Jj = m.G1
	Jk = *(*int32)(unsafe.Add(a, uint32(Jj)+uint32(_consts[355])))
	dG = Fn9189(m, Jk)
	a = m.M
	if dG == 0 {
		y = iC
		goto d
	}
	e1 = m.G1
	Jl = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[518])))
	Jm = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[364])))
	Jn = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[341])))
	Jo = *(*int32)(unsafe.Add(a, uint32(e1)+uint32(_consts[519])))
	dH = Fn9194(m, e1+774144, Jl, Jm, Jn, Jo)
	a = m.M
	if dH == 0 {
		gt = 0
		aW = iC
		aX = e
		aY = gt
		aZ = gt
		a0 = j
		a1 = k
		a2 = dG
		a3 = gt
		a4 = gt
		goto r
	}
	Jp = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dH
	tw = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tw
	bT = Fn9195(m, dG, b+68, -2147483647, tw)
	a = m.M
	tx = *(*int32)(unsafe.Add(a, uint32(dH)))
	if 1073741823 < tx {
		goto c6
	}
	ty = tx + -1
	*(*int32)(unsafe.Add(a, uint32(dH))) = ty
	if ty != 0 {
		goto c6
	}
	m.Env.X_Py_Dealloc(m, dH)
	a = m.M
c6:
	tz = *(*int32)(unsafe.Add(a, uint32(dG)))
	if 1073741823 < tz {
		goto c7
	}
	tA = tz + -1
	*(*int32)(unsafe.Add(a, uint32(dG))) = tA
	if tA != 0 {
		goto c7
	}
	m.Env.X_Py_Dealloc(m, dG)
	a = m.M
c7:
	if bT == 0 {
		y = iC
		goto d
	}
	Jq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Jr = m.G9
	Js = m.G1
	tB = *(*int32)(unsafe.Add(a, uint32(Js)+uint32(_consts[520])))
	if Jq != Jr {
		goto gV
	}
	Jt = m.Env.PyDict_SetItem(m, e, tB, bT)
	a = m.M
	tC = Jt
gW:
	tD = 0
	if tD <= tC {
		goto gX
	}
	B = 397
	C = e
	D = bT
	E = j
	F = k
	G = tD
	goto e
gV:
	Ju = m.Env.PyObject_SetItem(m, e, tB, bT)
	a = m.M
	tC = Ju
	goto gW
gX:
	tE = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < tE {
		goto c8
	}
	tF = tE + -1
	*(*int32)(unsafe.Add(a, uint32(bT))) = tF
	if tF != 0 {
		goto c8
	}
	m.Env.X_Py_Dealloc(m, bT)
	a = m.M
c8:
	iD = 402
	Jv = m.G1
	Jw = *(*int32)(unsafe.Add(a, uint32(Jv)+uint32(_consts[355])))
	dI = Fn9189(m, Jw)
	a = m.M
	if dI == 0 {
		y = iD
		goto d
	}
	e2 = m.G1
	Jx = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[521])))
	Jy = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[364])))
	Jz = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[341])))
	JA = *(*int32)(unsafe.Add(a, uint32(e2)+uint32(_consts[522])))
	dJ = Fn9194(m, e2+774160, Jx, Jy, Jz, JA)
	a = m.M
	if dJ == 0 {
		e7 = iD
		e8 = e
		e9 = dI
		fa = j
		fb = k
		fc = 0
		goto w
	}
	JB = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dJ)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dJ
	tG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tG
	bU = Fn9195(m, dI, b+68, -2147483647, tG)
	a = m.M
	tH = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if 1073741823 < tH {
		goto c9
	}
	tI = tH + -1
	*(*int32)(unsafe.Add(a, uint32(dJ))) = tI
	if tI != 0 {
		goto c9
	}
	m.Env.X_Py_Dealloc(m, dJ)
	a = m.M
c9:
	tJ = *(*int32)(unsafe.Add(a, uint32(dI)))
	if 1073741823 < tJ {
		goto da
	}
	tK = tJ + -1
	*(*int32)(unsafe.Add(a, uint32(dI))) = tK
	if tK != 0 {
		goto da
	}
	m.Env.X_Py_Dealloc(m, dI)
	a = m.M
da:
	if bU == 0 {
		y = iD
		goto d
	}
	JC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JD = m.G9
	JE = m.G1
	tL = *(*int32)(unsafe.Add(a, uint32(JE)+uint32(_consts[523])))
	if JC != JD {
		goto gY
	}
	JF = m.Env.PyDict_SetItem(m, e, tL, bU)
	a = m.M
	tM = JF
gZ:
	tN = 0
	if tN <= tM {
		goto g0
	}
	B = 402
	C = e
	D = bU
	E = j
	F = k
	G = tN
	goto e
gY:
	JG = m.Env.PyObject_SetItem(m, e, tL, bU)
	a = m.M
	tM = JG
	goto gZ
g0:
	tO = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < tO {
		goto db
	}
	tP = tO + -1
	*(*int32)(unsafe.Add(a, uint32(bU))) = tP
	if tP != 0 {
		goto db
	}
	m.Env.X_Py_Dealloc(m, bU)
	a = m.M
db:
	iE = 407
	JH = m.G1
	JI = *(*int32)(unsafe.Add(a, uint32(JH)+uint32(_consts[355])))
	dK = Fn9189(m, JI)
	a = m.M
	if dK == 0 {
		y = iE
		goto d
	}
	e3 = m.G1
	JJ = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[524])))
	JK = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[364])))
	JL = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[341])))
	JM = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[525])))
	dL = Fn9194(m, e3+774176, JJ, JK, JL, JM)
	a = m.M
	if dL == 0 {
		tQ = 0
		dQ = iE
		dR = e
		dS = tQ
		dT = j
		dU = k
		dV = dK
		dW = tQ
		goto s
	}
	JN = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dL
	tR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = tR
	bV = Fn9195(m, dK, b+68, -2147483647, tR)
	a = m.M
	tS = *(*int32)(unsafe.Add(a, uint32(dL)))
	if 1073741823 < tS {
		goto dc
	}
	tT = tS + -1
	*(*int32)(unsafe.Add(a, uint32(dL))) = tT
	if tT != 0 {
		goto dc
	}
	m.Env.X_Py_Dealloc(m, dL)
	a = m.M
dc:
	tU = *(*int32)(unsafe.Add(a, uint32(dK)))
	if 1073741823 < tU {
		goto dd
	}
	tV = tU + -1
	*(*int32)(unsafe.Add(a, uint32(dK))) = tV
	if tV != 0 {
		goto dd
	}
	m.Env.X_Py_Dealloc(m, dK)
	a = m.M
dd:
	if bV == 0 {
		y = iE
		goto d
	}
	JO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JP = m.G9
	JQ = m.G1
	tW = *(*int32)(unsafe.Add(a, uint32(JQ)+uint32(_consts[526])))
	if JO != JP {
		goto g1
	}
	JR = m.Env.PyDict_SetItem(m, e, tW, bV)
	a = m.M
	tX = JR
g2:
	tY = 0
	if tY <= tX {
		goto g3
	}
	B = 407
	C = e
	D = bV
	E = j
	F = k
	G = tY
	goto e
g1:
	JS = m.Env.PyObject_SetItem(m, e, tW, bV)
	a = m.M
	tX = JS
	goto g2
g3:
	tZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < tZ {
		goto de
	}
	t0 = tZ + -1
	*(*int32)(unsafe.Add(a, uint32(bV))) = t0
	if t0 != 0 {
		goto de
	}
	m.Env.X_Py_Dealloc(m, bV)
	a = m.M
de:
	e4 = m.G1
	JT = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[527])))
	JU = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[364])))
	JV = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[341])))
	JW = *(*int32)(unsafe.Add(a, uint32(e4)+uint32(_consts[528])))
	aU = Fn9194(m, e4+774192, JT, JU, JV, JW)
	a = m.M
	if aU == 0 {
		al = 413
		am = e
		an = j
		ao = k
		ap = 0
		goto k
	}
	JX = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, aU)
	a = m.M
	JY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	JZ = m.G9
	J0 = m.G1
	t1 = *(*int32)(unsafe.Add(a, uint32(J0)+uint32(_consts[431])))
	if JY != JZ {
		goto g4
	}
	J1 = m.Env.PyDict_SetItem(m, e, t1, aU)
	a = m.M
	t2 = J1
g5:
	t3 = 0
	if t3 <= t2 {
		goto g6
	}
	B = 413
	C = e
	D = aU
	E = j
	F = k
	G = t3
	goto e
g4:
	J2 = m.Env.PyObject_SetItem(m, e, t1, aU)
	a = m.M
	t2 = J2
	goto g5
g6:
	t4 = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < t4 {
		goto df
	}
	t5 = t4 + -1
	*(*int32)(unsafe.Add(a, uint32(aU))) = t5
	if t5 != 0 {
		goto df
	}
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
df:
	t6 = 417
	e5 = m.G1
	J3 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[529])))
	J4 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[364])))
	J5 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[341])))
	J6 = *(*int32)(unsafe.Add(a, uint32(e5)+uint32(_consts[530])))
	dM = Fn9194(m, e5+774208, J3, J4, J5, J6)
	a = m.M
	if dM == 0 {
		y = t6
		goto d
	}
	J7 = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dM)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dM
	t7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t7
	J8 = m.G1
	J9 = *(*int32)(unsafe.Add(a, uint32(J8)+uint32(_consts[377])))
	bW = Fn9195(m, J9, b+68, -2147483647, t7)
	a = m.M
	t8 = *(*int32)(unsafe.Add(a, uint32(dM)))
	if 1073741823 < t8 {
		goto dg
	}
	t9 = t8 + -1
	*(*int32)(unsafe.Add(a, uint32(dM))) = t9
	if t9 != 0 {
		goto dg
	}
	m.Env.X_Py_Dealloc(m, dM)
	a = m.M
dg:
	if bW == 0 {
		y = t6
		goto d
	}
	Ka = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kb = m.G9
	Kc = m.G1
	ua = *(*int32)(unsafe.Add(a, uint32(Kc)+uint32(_consts[479])))
	if Ka != Kb {
		goto g7
	}
	Kd = m.Env.PyDict_SetItem(m, e, ua, bW)
	a = m.M
	ub = Kd
g8:
	uc = 0
	if uc <= ub {
		goto g9
	}
	B = 417
	C = e
	D = bW
	E = j
	F = k
	G = uc
	goto e
g7:
	Ke = m.Env.PyObject_SetItem(m, e, ua, bW)
	a = m.M
	ub = Ke
	goto g8
g9:
	ud = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < ud {
		goto dh
	}
	ue = ud + -1
	*(*int32)(unsafe.Add(a, uint32(bW))) = ue
	if ue != 0 {
		goto dh
	}
	m.Env.X_Py_Dealloc(m, bW)
	a = m.M
dh:
	uf = 422
	e6 = m.G1
	Kf = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[531])))
	Kg = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[364])))
	Kh = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[341])))
	Ki = *(*int32)(unsafe.Add(a, uint32(e6)+uint32(_consts[532])))
	dN = Fn9194(m, e6+774224, Kf, Kg, Kh, Ki)
	a = m.M
	if dN == 0 {
		y = uf
		goto d
	}
	Kj = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, dN)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = dN
	ug = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ug
	Kk = m.G1
	Kl = *(*int32)(unsafe.Add(a, uint32(Kk)+uint32(_consts[377])))
	bX = Fn9195(m, Kl, b+68, -2147483647, ug)
	a = m.M
	uh = *(*int32)(unsafe.Add(a, uint32(dN)))
	if 1073741823 < uh {
		goto di
	}
	ui = uh + -1
	*(*int32)(unsafe.Add(a, uint32(dN))) = ui
	if ui != 0 {
		goto di
	}
	m.Env.X_Py_Dealloc(m, dN)
	a = m.M
di:
	if bX == 0 {
		y = uf
		goto d
	}
	Km = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Kn = m.G9
	Ko = m.G1
	uj = *(*int32)(unsafe.Add(a, uint32(Ko)+uint32(_consts[482])))
	if Km != Kn {
		goto ha
	}
	Kp = m.Env.PyDict_SetItem(m, e, uj, bX)
	a = m.M
	uk = Kp
hb:
	ul = 0
	if ul <= uk {
		goto hc
	}
	B = 422
	C = e
	D = bX
	E = j
	F = k
	G = ul
	goto e
ha:
	Kq = m.Env.PyObject_SetItem(m, e, uj, bX)
	a = m.M
	uk = Kq
	goto hb
hc:
	um = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < um {
		goto dj
	}
	un = um + -1
	*(*int32)(unsafe.Add(a, uint32(bX))) = un
	if un != 0 {
		goto dj
	}
	m.Env.X_Py_Dealloc(m, bX)
	a = m.M
dj:
	iF = 0
	Kr = m.G1
	Ks = *(*int32)(unsafe.Add(a, uint32(Kr)+uint32(_consts[362])))
	bY = Fn9191(m, k, Ks, j, e, iF, iF)
	a = m.M
	if bY == 0 {
		al = 328
		am = e
		an = j
		ao = k
		ap = iF
		goto k
	}
	Kt = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, bY)
	a = m.M
	uo = 0
	up = m.G1
	Ku = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[341])))
	Kv = *(*int32)(unsafe.Add(a, uint32(up)+uint32(_consts[362])))
	Kw = m.Env.PyDict_SetItem(m, Ku, Kv, bY)
	a = m.M
	if !(uo <= Kw) {
		B = 328
		C = e
		D = bY
		E = j
		F = k
		G = uo
		goto e
	}
	uq = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < uq {
		goto dk
	}
	ur = uq + -1
	*(*int32)(unsafe.Add(a, uint32(bY))) = ur
	if ur != 0 {
		goto dk
	}
	m.Env.X_Py_Dealloc(m, bY)
	a = m.M
dk:
	us = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < us {
		goto dl
	}
	ut = us + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ut
	if ut != 0 {
		goto dl
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
dl:
	uu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < uu {
		goto dm
	}
	uv = uu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = uv
	if uv != 0 {
		goto dm
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
dm:
	uw = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < uw {
		goto dn
	}
	ux = uw + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ux
	if ux != 0 {
		goto dn
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
dn:
	Kx = m.G1
	Ky = *(*int32)(unsafe.Add(a, uint32(Kx)+uint32(_consts[362])))
	aV = Fn9189(m, Ky)
	a = m.M
	if aV == 0 {
		goto do
	}
	Kz = m.G1
	uy = *(*int32)(unsafe.Add(a, uint32(Kz)+uint32(_consts[427])))
	KA = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	uz = *(*int32)(unsafe.Add(a, uint32(KA)+72))
	if uz == 0 {
		goto hd
	}
	KB = m.T0[uz].(func(*base.Module, int32, int32) int32)(m, aV, uy)
	a = m.M
	dO = KB
he:
	if dO != 0 {
		goto hf
	}
	iG = 0
	al = 427
	am = aV
	an = iG
	ao = iG
	ap = iG
	goto k
do:
	r = 1
	s = 427
	goto b
hd:
	KC = m.Env.PyObject_GetAttr(m, aV, uy)
	a = m.M
	dO = KC
	goto he
hf:
	uA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < uA {
		goto dp
	}
	uB = uA + -1
	*(*int32)(unsafe.Add(a, uint32(aV))) = uB
	if uB != 0 {
		goto dp
	}
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
dp:
	KD = m.G34
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = KD
	uC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = uC
	gu = Fn9195(m, dO, b+68, -2147483647, uC)
	a = m.M
	uD = *(*int32)(unsafe.Add(a, uint32(dO)))
	if 1073741823 < uD {
		goto dq
	}
	uE = uD + -1
	*(*int32)(unsafe.Add(a, uint32(dO))) = uE
	if uE != 0 {
		goto dq
	}
	m.Env.X_Py_Dealloc(m, dO)
	a = m.M
dq:
	if gu == 0 {
		goto do
	}
	uF = *(*int32)(unsafe.Add(a, uint32(gu)))
	if 1073741823 < uF {
		goto dr
	}
	uG = uF + -1
	*(*int32)(unsafe.Add(a, uint32(gu))) = uG
	if uG != 0 {
		goto dr
	}
	m.Env.X_Py_Dealloc(m, gu)
	a = m.M
dr:
	dP = m.Env.PyDict_New(m)
	a = m.M
	if dP == 0 {
		goto n
	}
	uH = 0
	uI = m.G1
	KE = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[341])))
	KF = *(*int32)(unsafe.Add(a, uint32(uI)+uint32(_consts[533])))
	KG = m.Env.PyDict_SetItem(m, KE, KF, dP)
	a = m.M
	if !(uH <= KG) {
		uT = 1
		uU = dP
		uV = uH
		goto ap
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(dP)))
	if 1073741823 < uJ {
		goto m
	}
	uK = uJ + -1
	*(*int32)(unsafe.Add(a, uint32(dP))) = uK
	if uK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, dP)
	a = m.M
	goto m
dw:
	KS = m.Env.PyErr_Occurred(m)
	a = m.M
	if KS != 0 {
		goto m
	}
	KT = m.G1
	KU = m.G3
	KV = *(*int32)(unsafe.Add(a, uint32(KU)))
	m.Env.PyErr_SetString(m, KV, KT+17138)
	a = m.M
	goto m
dy:
	wJ = 0
	goto dz
}
