//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p106"
	"unsafe"
)

func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, Z, bA, I, J, aa, K, ab, bB, bC, ac, bD, ad, bE, ae int32
	var L, bF, z, bG, bH, bI, A, af, ag, B, ah, N, O, ai, bJ, aj int32
	var bK, ak, c, bL, al, bM, bN, bO, bP, k, bQ, am, an, ao, bR, bS int32
	var bT, C, ap, aq, ar, as, at, au, bU, P, bV, p, av, aw, bW, bX int32
	var bY, ax, i, ay, D, az, aA, bZ, Q, b0, q, aB, aC, b1, b2, b3 int32
	var aD, aE, aF, d, aG, b4, R, b5, r, aH, aI, b6, b7, b8, aJ, g int32
	var b9, ca, S, T, aK, aL, aM, aN, s, l, aO, aP, t, aQ, aR, aS int32
	var aT, cb, cc, U, V, aU, aV, aW, aX, n, u, aY, aZ, E, a0, a1 int32
	var a2, a3, a4, a5, a6, a7, j, a8, cd, W, ce, v, a9, ba, cf, cg int32
	var ch, bb, h, ci, cj, X, Y, bc, bd, be, bf, o, bg, w, bh, bi int32
	var bj, bk, bl, bm, bn, bo, bp, bq, br, e, f, bs, x, F, bt, bu int32
	var G, bv, bw, H, bx, by, y int32
	var ck int64
	_, _, _ = bI, bQ, bT
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	ck = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
	if l3 == 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto f
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65731
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 6718
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto O
	}
	an = 2
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto Q
	}
	ao = k + 27538
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+124398, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	ap = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ap {
		goto g
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aq
	if aq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	ar = m.G1
	Fn248(m, ar+65724, 609, ar+3496)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
r:
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
s:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		y = x
		goto c
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bx {
		y = x
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = by
	if by != 0 {
		y = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	y = x
	goto c
a:
	bs = m.G1
	Fn248(m, bs+65724, e, bs+3496)
	a = m.M
	x = 0
	F = f
	goto r
t:
	if at != 0 {
		goto S
	}
	j = c
d:
	a8 = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[6])))
	ce = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, cd, W, ce)
	a = m.M
	if v == 0 {
		goto T
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a9 {
		h = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a9 + 1
	h = v
u:
	ci = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cj = m.G12
	if ci == cj {
		goto U
	}
	o = 0
	bg = b + 68
	w = h
	bh = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	bi = Fn252(m, w, bg, bh)
	a = m.M
	if o == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	bl = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bl {
		goto v
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bm
	if bm != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	if bi == 0 {
		goto j
	}
	x = bi
	F = j
	goto r
W:
	as = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= as {
		at = as
		goto t
	}
	e = 621
	f = c
	goto a
e:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
X:
	bM = m.G18
	if c == bM {
		goto w
	}
	bN = m.G17
	if c == bN {
		goto w
	}
	bO = m.G5
	if c != bO {
		goto W
	}
w:
	bP = m.G18
	at = base.B2i32(c == bP)
	goto t
o:
	switch l2 + -1 {
	case 0:
		N = 0
		goto x
	case 1:
		goto Y
	default:
		goto L
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto b
p:
	bB = m.G1
	bC = Fn344(m, l3, l1+l2<<2, b+64, b+56, l2, I, bB+65731)
	a = m.M
	if bC < 0 {
		goto f
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac != 0 {
		L = ac
		goto Z
	}
	bD = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ad {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ad + 1
aa:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	L = ae
Z:
	if l2 != 0 {
		c = L
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bF != 0 {
		c = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 65731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 124857
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+124398, b+32)
	a = m.M
	goto f
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	goto p
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto q
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	if N != 0 {
		c = N
		goto e
	}
	bJ = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aj {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = aj + 1
ae:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	c = ak
	goto e
Y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ah + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	N = B
	goto x
M:
	am = k + 7192
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 124857
	goto R
j:
	e = 624
	f = j
	goto a
y:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	e = bq
	f = c
	goto a
k:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if bn <= 1073741823 {
		goto ag
	}
	e = 623
	f = c
	goto a
S:
	au = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[2])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[3])))
	bV = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bU, P, bV)
	a = m.M
	if p == 0 {
		goto ah
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		i = p
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = av + 1
	i = p
z:
	ay = m.Env.PyObject_IsInstance(m, c, i)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if ay == -1 {
		goto ai
	}
	if 1073741823 < D {
		goto A
	}
	az = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if ay == 0 {
		goto aj
	}
	j = c
	goto d
ah:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto B
	}
	bW = m.G22
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, aw, bX)
	a = m.M
	if bY != 0 {
		goto ak
	}
	e = 621
	f = c
	goto a
B:
	ax = Fn268(m, P)
	a = m.M
	if ax != 0 {
		i = ax
		goto z
	}
	e = 621
	f = c
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
l:
	aG = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[5])))
	b5 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, b4, R, b5)
	a = m.M
	if r == 0 {
		goto al
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		g = r
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aH + 1
	g = r
C:
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ca = m.G12
	if b9 == ca {
		goto am
	}
	s = g
	l = 0
	aO = b + 68
	aP = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	t = Fn252(m, s, aO, aP)
	a = m.M
	if l == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto D
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if t == 0 {
		goto k
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G12
	if cb == cc {
		goto ao
	}
	n = 0
	u = d
	aY = b + 68
	aZ = -2147483647
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	E = Fn252(m, u, aY, aZ)
	a = m.M
	if n == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a2 {
		goto E
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a3
	if a3 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		goto F
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if E != 0 {
		goto aq
	}
	e = 623
	f = c
	goto a
ai:
	if D <= 1073741823 {
		goto ar
	}
	e = 621
	f = c
	goto a
aj:
	aA = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, Q, b0)
	a = m.M
	if q == 0 {
		goto as
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		d = q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
	d = q
	goto l
as:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto G
	}
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aC, b2)
	a = m.M
	if b3 != 0 {
		goto at
	}
	e = 623
	f = c
	goto a
G:
	aD = Fn268(m, Q)
	a = m.M
	if aD != 0 {
		d = aD
		goto l
	}
	e = 623
	f = c
	goto a
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
ar:
	aE = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aE
	aF = 621
	if aE == 0 {
		bq = aF
		br = i
		goto y
	}
	e = aF
	f = c
	goto a
al:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto au
	}
	b6 = m.G22
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aI, b7)
	a = m.M
	if b8 == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aJ = Fn268(m, R)
	a = m.M
	if aJ == 0 {
		goto k
	}
	g = aJ
	goto C
am:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
av:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
aw:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto H
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	s = S
	l = T
	aO = b + 64
	aP = 2
	goto an
ao:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aU {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aU + 1
ax:
	aV = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aV {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aV + 1
ay:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto I
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	n = V
	u = U
	aY = b + 64
	aZ = 2
	goto ap
aq:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		j = E
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		j = E
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = E
	goto d
T:
	ba = m.Env.PyErr_Occurred(m)
	a = m.M
	if ba == 0 {
		goto az
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, ba, cg)
	a = m.M
	if ch == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
az:
	bb = Fn268(m, W)
	a = m.M
	if bb == 0 {
		goto j
	}
	h = bb
	goto u
U:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bc {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = bc + 1
aA:
	bd = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bd {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = bd + 1
aB:
	be = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < be {
		goto J
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bf
	if bf != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	o = Y
	bg = b + 64
	w = X
	bh = 3
	goto V
ag:
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	bp = 623
	if bo != 0 {
		e = bp
		f = c
		goto a
	}
	bq = bp
	br = d
	goto y
}
func Fn1433(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, bz, b, H, I, J, aa, K, ab, L, ac, N, ad, O, ae, bA int32
	var af, bB, ag, bC, ah, bD, ai, o, aj, bE, ak, bF, al, p, am, bG int32
	var an, bH, ao, q, bI, P, bJ, Q, r, ap, aq, s, ar, as, at, t int32
	var au, R, S, T, U, av, V, aw, bK, ax, bL, ay, W, bM, az, bN int32
	var aA, X, bO, aB, bP, aC, l, bQ, aD, aE, bR, bS, bT, g, h, i int32
	var e, bU, bV, bW, c, aF, aG, aH, aI, u, Y, bX, bY, bZ, aJ, aK int32
	var b0, b1, d, aL, aM, aN, aO, aP, b2, b3, v, aQ, Z, aR, aS, aT int32
	var aU, aV, b4, aW, b5, aX, b6, b7, aY, b8, aZ, b9, a0, ca, cb, a1 int32
	var cc, a2, cd, a3, ce, cf, a4, cg, a5, ch, a6, ci, cj, a7, a8, a9 int32
	var ba, f, bb, j, w, bc, bd, x, be, bf, y, bg, bh, z, bi, bj int32
	var A, bk, bl, bm, B, ck, cl, cm, C, bn, bo, D, bp, bq, E, br int32
	var bs, F, bt, bu, G, bv, bw, bx, n int32
	var by, cn, co, cp int64
	_, _, _ = bQ, bT, cm
	k = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	by = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = by
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = by
	H = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == k {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27538
	bQ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	aD = l + 6718
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aD
	if l2 < 2 {
		goto G
	}
	aE = 5
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, l+124398, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bx = m.G1
	Fn1382(m, bx+91245, 146, bx+4195)
	a = m.M
	n = 0
d:
	m.G0 = b + 128
	return n
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bn {
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bo
	if bo != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27538
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_Format(m, cl, B+124398, b+32)
	a = m.M
	goto e
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto I
	}
	bU = m.G1
	bV = m.G6
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	m.Env.PyErr_SetString(m, bW, bU+51173)
	a = m.M
	f = 153
a:
	bb = m.G1
	Fn1382(m, bb+91245, f, bb+4195)
	a = m.M
	j = 0
v:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		n = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		n = j
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	if bl != 0 {
		n = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	n = j
	goto d
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = k
		T = Q
		goto w
	case 1:
		as = k
		at = Q
		goto x
	case 2:
		aq = k
		goto y
	case 3:
		goto J
	default:
		goto D
	}
p:
	bA = m.G1
	af = 0
	bB = Fn1428(m, l3, l1+l2<<2, b+64, b+96, l2, I, bA+93776, af)
	a = m.M
	if bB < af {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ag != 0 {
		o = ag
		goto K
	}
	bC = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ah {
		goto L
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ai
	o = ai
K:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aj != 0 {
		p = aj
		goto M
	}
	bE = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < ak {
		goto N
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if am != 0 {
		q = am
		goto O
	}
	bG = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < an {
		goto P
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = an + 1
P:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ao
	q = ao
O:
	if 1 < uint32(l2) {
		g = p
		h = q
		i = o
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bI == 0 {
		bm = l2
		goto u
	}
	P = l2 + 1
	if P == 2 {
		g = p
		h = q
		i = o
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bJ == 0 {
		bm = P
		goto u
	}
	g = p
	h = q
	i = o
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto t
w:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if T != 0 {
		W = T
		goto X
	}
	bK = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < ax {
		goto Y
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = ax + 1
Y:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	W = ay
X:
	if R != 0 {
		X = R
		goto Z
	}
	bM = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < az {
		goto aa
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = az + 1
aa:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	X = aA
Z:
	if S != 0 {
		g = X
		h = S
		i = W
		goto b
	}
	bO = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < aB {
		goto ab
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = aB + 1
ab:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aC
	g = X
	h = aC
	i = W
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	R = at
	S = as
	T = t
	goto w
y:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	as = aq
	at = s
	goto x
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aq = r
	goto y
E:
	aD = l + 7192
	goto F
G:
	aE = 2
	goto H
I:
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aF + 1
af:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aH = b + 68
	aI = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[10])))
	Y = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[11])))
	if Y != bX {
		goto ag
	}
	aJ = 24
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(u+aJ)))
	if aK == 0 {
		goto z
	}
	b0 = m.T0[aK].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, aH, -2147483646, 0)
	a = m.M
	d = b0
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aN = 153
	if d == 0 {
		f = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
aj:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aP
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	v = m.Env.PyObject_VectorcallMethod(m, b3, b+64, int32(-2147483647), aP)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto n
	}
	Z = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		aS = Z
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto n
	}
	aS = aR
ak:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if v == 0 {
		f = aN
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
B:
	b4 = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[13])))
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aX == 0 {
		goto al
	}
	b6 = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, aG)
	a = m.M
	aY = b6
am:
	if 0 <= aY {
		goto an
	}
	f = 154
	goto a
z:
	b1 = m.Env.PyObject_VectorcallDict(m, u, aH, int32(-2147483646), int32(0))
	a = m.M
	d = b1
	goto ai
ag:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+85)))
	if bY&8 == 0 {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+28))
	aJ = bZ
	goto ah
al:
	b7 = m.Env.PyObject_SetAttr(m, c, aW, aG)
	a = m.M
	aY = b7
	goto am
an:
	b8 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[14])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if a0 == 0 {
		goto ao
	}
	ca = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, c, aZ, i)
	a = m.M
	a1 = ca
ap:
	if 0 <= a1 {
		goto aq
	}
	f = 155
	goto a
ao:
	cb = m.Env.PyObject_SetAttr(m, c, aZ, i)
	a = m.M
	a1 = cb
	goto ap
aq:
	cc = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[15])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if a3 == 0 {
		goto ar
	}
	ce = m.T0[a3].(func(*base.Module, int32, int32, int32) int32)(m, c, a2, g)
	a = m.M
	a4 = ce
as:
	if 0 <= a4 {
		goto at
	}
	f = 156
	goto a
ar:
	cf = m.Env.PyObject_SetAttr(m, c, a2, g)
	a = m.M
	a4 = cf
	goto as
at:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[16])))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+76))
	if a6 == 0 {
		goto au
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32, int32) int32)(m, c, a5, h)
	a = m.M
	a7 = ci
av:
	if 0 <= a7 {
		goto aw
	}
	f = 157
	goto a
au:
	cj = m.Env.PyObject_SetAttr(m, c, a5, h)
	a = m.M
	a7 = cj
	goto av
aw:
	a8 = m.G5
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < a9 {
		j = a8
		goto v
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = a9 + 1
	j = ba
	goto v
}
func Fn1455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, bP, b, N, O, P, am, Q, an, R, ao, S, ap, T, aq, bQ int32
	var ar, bR, as, bS, at, bT, au, U, av, bU, aw, bV, ax, V, ay, bW int32
	var az, bX, aA, W, aB, bY, aC, bZ, aD, X, b0, p, b1, b2, b3, q int32
	var aE, aF, h, r, aG, aH, s, aI, aJ, aK, t, aL, aM, aN, aO, u int32
	var aP, Y, Z, aa, ab, ac, aQ, b4, aR, b5, aS, ad, b6, aT, b7, aU int32
	var ae, b8, aV, b9, aW, af, ca, aX, cb, aY, v, w, e, x, cc, aZ int32
	var cd, a0, ce, ag, cf, k, a1, i, cg, a2, a3, a4, ch, ci, cj, y int32
	var a5, a6, z, a7, a8, A, a9, ba, B, bb, bc, bd, be, ck, cl, cm int32
	var cn, co, bf, d, cp, cq, ah, ai, bg, bh, bi, bj, j, l, bk, bl int32
	var bm, C, bn, bo, bp, bq, cr, cs, br, ct, bs, cu, c, aj, bt, ak int32
	var cv, f, bu, cw, cx, bv, bw, bx, by, bz, al, bA, D, E, F, bB int32
	var G, n, bC, bD, H, bE, bF, I, bG, bH, J, bI, bJ, K, bK, bL int32
	var L, bM, bN, o int32
	var bO, cy, cz, cA int64
	_, _, _ = b3, cg, cj
	g = 0
	bP = m.G0
	b = bP - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = g
	bO = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	N = m.G1
	cy = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cA
	if l3 == g {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 42994
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	a2 = i + 6718
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	if l2 < 1 {
		goto M
	}
	a3 = 5
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a3
	if l2 < 1 {
		goto O
	}
	a4 = i + 27538
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, i+124398, b)
	a = m.M
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bd = m.G1
	Fn1382(m, bd+42965, 497, bd+4195)
	a = m.M
	o = 0
b:
	m.G0 = b + 128
	return o
x:
	bC = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bC {
		goto y
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bD
	if bD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
y:
	H = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if H == 0 {
		goto l
	}
	bE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bE {
		goto l
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bF
	if bF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bG {
		goto m
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bH
	if bH != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
m:
	J = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if J == 0 {
		goto n
	}
	bI = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bI {
		goto n
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bJ
	if bJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if K == 0 {
		goto o
	}
	bK = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bK {
		goto o
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bL
	if bL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if L == 0 {
		o = n
		goto b
	}
	bM = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bM {
		o = n
		goto b
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bN
	if bN != 0 {
		o = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	o = n
	goto b
c:
	bB = m.G1
	Fn1382(m, bB+42965, F, bB+4195)
	a = m.M
	G = E
	n = 0
	goto x
d:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		ak = aj
		goto Q
	}
	bt = aj + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bt
	ak = bt
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cv = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[20])))
	if f == 0 {
		goto R
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bu {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bu + 1
S:
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[21])))
	bv = m.Env.PyObject_VectorcallMethod(m, cx, b+64, int32(-2147483646), f)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bw {
		goto z
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto A
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if bv == 0 {
		goto T
	}
	G = c
	n = bv
	goto x
p:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cq = m.G12
	if cp == cq {
		goto U
	}
	j = 0
	l = d
	bk = b + 68
	bl = -2147483648
V:
	bm = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	C = Fn1375(m, l, bk, bl)
	a = m.M
	if j == bm {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto B
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cr = m.G5
	if C != 0 {
		goto W
	}
	E = cr
	F = 512
	goto c
X:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto C
	}
	ck = m.G22
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.G5
	cn = m.Env.PyErr_GivenExceptionMatches(m, be, cl)
	a = m.M
	if cn != 0 {
		goto Y
	}
	E = cm
	F = 512
	goto c
e:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aZ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ + 1
Z:
	cd = m.G5
	if e != cd {
		c = e
		goto d
	}
	a0 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[22])))
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[23])))
	cf = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, ce, ag, cf)
	a = m.M
	if k == 0 {
		goto X
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		d = k
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a1 + 1
	d = k
	goto p
r:
	h = 0
	switch l2 + -1 {
	case 0:
		Y = h
		Z = g
		aa = h
		ab = h
		goto D
	case 1:
		aM = g
		aN = h
		aO = h
		goto E
	case 2:
		aJ = g
		aK = h
		goto F
	case 3:
		aH = g
		goto G
	case 4:
		goto aa
	default:
		goto J
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto a
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
s:
	bQ = m.G1
	ar = 0
	bR = Fn1428(m, l3, l1+l2<<2, b+64, b+96, l2, O, bQ+42994, ar)
	a = m.M
	if bR < ar {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if as != 0 {
		U = as
		goto ab
	}
	bS = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < at {
		goto ac
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = at + 1
ac:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = au
	U = au
ab:
	av = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if av != 0 {
		V = av
		goto ad
	}
	bU = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aw {
		goto ae
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aw + 1
ae:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ax
	V = ax
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ay != 0 {
		W = ay
		goto af
	}
	bW = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < az {
		goto ag
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = az + 1
ag:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aA
	W = aA
af:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aB != 0 {
		X = aB
		goto ah
	}
	bY = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aC {
		goto ai
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aC + 1
ai:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	X = aD
ah:
	if l2 != 0 {
		v = U
		w = X
		e = V
		x = W
		goto e
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if b0 != 0 {
		v = U
		w = X
		e = V
		x = W
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 42994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 124857
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, p+124398, b+32)
	a = m.M
	goto g
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto s
u:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto u
w:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto v
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto w
D:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	if Y != 0 {
		ad = Y
		goto ap
	}
	b4 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aR {
		goto aq
	}
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b5))) = aR + 1
aq:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aS
	ad = aS
ap:
	if aa != 0 {
		ae = aa
		goto ar
	}
	b6 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b6)))
	if 1073741823 < aT {
		goto as
	}
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b7))) = aT + 1
as:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	ae = aU
ar:
	if ab != 0 {
		af = ab
		goto at
	}
	b8 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aV {
		goto au
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aV + 1
au:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	af = aW
at:
	if Z != 0 {
		v = ad
		w = Z
		e = ae
		x = af
		goto e
	}
	ca = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aX {
		goto av
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aX + 1
av:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aY
	v = ad
	w = aY
	e = ae
	x = af
	goto e
E:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aP + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = u
	Y = u
	Z = aM
	aa = aO
	ab = aN
	goto D
F:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aM = aJ
	aN = aK
	aO = t
	goto E
G:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	aJ = aH
	aK = s
	goto F
aa:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aG {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aG + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	aH = r
	goto G
K:
	a2 = i + 7192
	goto L
M:
	a3 = 1
	goto N
O:
	a4 = i + 124857
	goto P
C:
	co = m.G5
	bf = Fn1384(m, ag)
	a = m.M
	if bf != 0 {
		d = bf
		goto p
	}
	E = co
	F = 512
	goto c
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
U:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bg {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bg + 1
aA:
	bh = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < bh {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = bh + 1
aB:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto H
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	j = ai
	l = ah
	bk = b + 64
	bl = 1
	goto V
W:
	cs = m.G5
	br = *(*int32)(unsafe.Add(a, uint32(cs)))
	if 1073741823 < br {
		c = C
		goto d
	}
	ct = m.G5
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(ct))) = bs
	if bs != 0 {
		c = C
		goto d
	}
	cu = m.G5
	m.Env.X_Py_Dealloc(m, cu)
	a = m.M
	c = C
	goto d
f:
	E = c
	F = D
	goto c
R:
	al = 513
	if 1073741823 < ak {
		D = al
		goto f
	}
	bA = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bA
	if bA != 0 {
		D = al
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = al
	goto f
T:
	D = 513
	goto f
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, br, b, bs, L, N, X, O, bt, bu, k, E, bv, bw, bx, F int32
	var Y, c, by, Z, bz, aa, bA, G, bB, bC, bD, ab, ac, bE, f, bF int32
	var bG, bH, bI, ad, ae, af, ag, bJ, ah, bK, ai, bL, bM, P, aj, bN int32
	var Q, bO, v, ak, al, bP, bQ, bR, am, g, bS, bT, bU, bV, an, ao int32
	var ap, aq, ar, bW, R, bX, w, as, at, bY, bZ, b0, au, b1, av, b2 int32
	var aw, b3, b4, S, h, b5, ax, b6, ay, b7, b8, e, az, aA, aB, b9 int32
	var aC, ca, aD, cb, cc, i, aE, cd, aF, ce, aG, cf, cg, j, aH, ch int32
	var aI, ci, aJ, cj, ck, l, cl, aK, cm, aL, cn, co, s, cp, cq, T int32
	var U, aM, aN, aO, aP, aQ, x, t, aR, n, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, cr, a4, cs, a5, ct, cu, a6, a7, a8, cv int32
	var a9, cw, ba, cx, cy, V, y, u, z, A, bb, bc, H, I, J, bd int32
	var be, o, p, q, bf, bg, bh, bi, B, C, bj, bk, bl, bm, d, bn int32
	var r, K, bo, bp, bq, D int32
	var cz int64
	_, _ = bx, bD
	W = 0
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bs = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cz
	if l3 == W {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 44663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, G+124398, b)
	a = m.M
b:
	bq = m.G1
	Fn2087(m, bq+44631, 445, bq+4378)
	a = m.M
	D = 0
c:
	m.G0 = b + 96
	return D
m:
	if f != 0 {
		goto H
	}
	d = 447
a:
	bn = m.G1
	Fn2087(m, bn+44631, d, bn+4378)
	a = m.M
	r = 0
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		D = r
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		D = r
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		D = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = r
	goto c
I:
	bE = m.Env.PyObject_GetAttr(m, c, Z)
	a = m.M
	f = bE
	goto m
J:
	if k == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
e:
	by = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[25])))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if aa == 0 {
		goto I
	}
	bA = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, c, Z)
	a = m.M
	f = bA
	goto m
k:
	if l2 != 1 {
		goto G
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	c = F
	goto e
l:
	O = 0
	bt = m.G1
	bu = Fn2189(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bt+44663, O)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bu < O {
		goto J
	}
	if l2 != 0 {
		c = k
		goto e
	}
	if k != 0 {
		c = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 44663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 124857
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, E+124398, b+32)
	a = m.M
	goto b
F:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto l
H:
	bF = m.G18
	if f == bF {
		goto n
	}
	bG = m.G17
	if f == bG {
		goto n
	}
	bH = m.G5
	if f != bH {
		goto M
	}
n:
	bI = m.G18
	ae = base.B2i32(f == bI)
N:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto o
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if ae == 0 {
		goto O
	}
	bJ = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[25])))
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ai == 0 {
		goto P
	}
	bL = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	P = bL
Q:
	if P != 0 {
		r = P
		goto d
	}
	d = 448
	goto a
p:
	m.Env.X_Py_Dealloc(m, bm)
	a = m.M
	d = bl
	goto a
f:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		d = B
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		d = B
		goto a
	}
	bl = B
	bm = C
	goto p
M:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto N
	}
	B = 447
	C = f
	goto f
O:
	aj = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[26])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[27])))
	bO = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bN, Q, bO)
	a = m.M
	if v == 0 {
		goto R
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ak + 1
	g = v
q:
	bS = m.G18
	if g == bS {
		goto r
	}
	bT = m.G17
	if g == bT {
		goto r
	}
	bU = m.G5
	if g != bU {
		goto S
	}
r:
	bV = m.G18
	ao = base.B2i32(g == bV)
T:
	ap = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if ao == 0 {
		goto U
	}
	ar = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[27])))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bW, R, bX)
	a = m.M
	if w == 0 {
		goto V
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = as + 1
	h = w
t:
	b5 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[29])))
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if ay == 0 {
		goto W
	}
	b7 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, h, ax)
	a = m.M
	e = b7
X:
	if e != 0 {
		goto Y
	}
	az = 0
	y = 451
	u = h
	z = az
	A = az
g:
	bb = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bb {
		goto u
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bc
	if bc != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if e == 0 {
		o = y
		p = z
		q = A
		goto h
	}
	H = y
	I = z
	J = A
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		o = H
		p = I
		q = J
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		o = H
		p = I
		q = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = H
	p = I
	q = J
h:
	if q == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if p == 0 {
		d = o
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bh {
		d = o
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bi
	if bi == 0 {
		bl = o
		bm = p
		goto p
	}
	d = o
	goto a
P:
	bM = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	P = bM
	goto Q
R:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto v
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, al, bQ)
	a = m.M
	if bR != 0 {
		goto aa
	}
	d = 450
	goto a
v:
	am = Fn2090(m, Q)
	a = m.M
	if am != 0 {
		g = am
		goto q
	}
	d = 450
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
S:
	an = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= an {
		ao = an
		goto T
	}
	B = 450
	C = g
	goto f
U:
	b1 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[28])))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b2)+72))
	if aw == 0 {
		goto ab
	}
	b3 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	S = b3
ac:
	if S != 0 {
		r = S
		goto d
	}
	d = 458
	goto a
V:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto w
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, at, bZ)
	a = m.M
	if b0 != 0 {
		goto ad
	}
	d = 451
	goto a
w:
	au = Fn2090(m, R)
	a = m.M
	if au != 0 {
		h = au
		goto t
	}
	d = 451
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
ab:
	b4 = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	S = b4
	goto ac
W:
	b8 = m.Env.PyObject_GetAttr(m, h, ax)
	a = m.M
	e = b8
	goto X
Y:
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
	b9 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[30])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aD == 0 {
		goto ae
	}
	cb = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	i = cb
af:
	if i != 0 {
		goto ag
	}
	aE = 0
	H = 452
	I = aE
	J = aE
	goto Z
ae:
	cc = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	i = cc
	goto af
ag:
	cd = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[31])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aG == 0 {
		goto ah
	}
	cf = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	j = cf
ai:
	aH = 0
	if j != 0 {
		goto aj
	}
	y = 453
	u = i
	z = aH
	A = 0
	goto g
ah:
	cg = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	j = cg
	goto ai
aj:
	ch = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[32])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if aJ == 0 {
		goto ak
	}
	cj = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	l = cj
al:
	if l != 0 {
		goto am
	}
	y = 454
	u = i
	z = aH
	A = j
	goto g
ak:
	ck = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	l = ck
	goto al
am:
	cl = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[33])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aL == 0 {
		goto an
	}
	cn = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, c, aK)
	a = m.M
	s = cn
ao:
	if s != 0 {
		goto ap
	}
	y = 455
	u = i
	z = l
	A = j
	goto g
an:
	co = m.Env.PyObject_GetAttr(m, c, aK)
	a = m.M
	s = co
	goto ao
ap:
	cp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cq = m.G12
	if cp == cq {
		goto aq
	}
	aQ = b + 64 | 4
	x = e
	t = 0
	aR = -2147483644
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	n = Fn2073(m, x, aQ, aR)
	a = m.M
	if t == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aW = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
A:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto B
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto C
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	if n != 0 {
		goto as
	}
	d = 451
	goto a
aq:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
at:
	aN = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aN + 1
au:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	aQ = b + 64
	x = T
	t = U
	aR = 5
	goto ar
as:
	cr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[25])))
	cs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cs)+76))
	if a5 == 0 {
		goto av
	}
	ct = m.T0[a5].(func(*base.Module, int32, int32, int32) int32)(m, c, a4, n)
	a = m.M
	a6 = ct
aw:
	if 0 <= a6 {
		goto ax
	}
	B = 451
	C = n
	goto f
av:
	cu = m.Env.PyObject_SetAttr(m, c, a4, n)
	a = m.M
	a6 = cu
	goto aw
ax:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
E:
	cv = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[25])))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if ba == 0 {
		goto ay
	}
	cx = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, c, a9)
	a = m.M
	V = cx
az:
	if V != 0 {
		r = V
		goto d
	}
	d = 457
	goto a
ay:
	cy = m.Env.PyObject_GetAttr(m, c, a9)
	a = m.M
	V = cy
	goto az
}
func Fn2212(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, bA, b, c, bB, bC, N, af, bD, bE, bF, bG, ag, O, bH, ah int32
	var bI, bJ, f, bK, ai, bL, aj, bM, bN, d, ak, al, bO, i, am, bP int32
	var an, bQ, bR, P, bS, bT, bU, bV, Q, q, e, r, s, x, ao, R int32
	var S, T, y, g, ap, aq, ar, as, bW, bX, bY, bZ, at, au, av, aw int32
	var ax, ay, b0, az, b1, aA, b2, b3, U, aB, aC, b4, V, b5, b6, aD int32
	var b7, b8, b9, ca, t, aE, aF, aG, aH, aI, aJ, aK, h, aL, aM, aN int32
	var aO, W, cb, aP, aQ, j, cc, aR, aS, aT, u, cd, aU, aV, k, aW int32
	var aX, aY, D, ce, aZ, l, cf, E, X, a0, a1, a2, a3, z, v, a4 int32
	var a5, a6, w, a7, a8, a9, ba, bb, bc, bd, cg, Y, n, ch, be, Z int32
	var bf, aa, bg, ci, bh, bi, bj, bk, cj, bl, F, bm, bn, ck, cl, ab int32
	var ac, bo, bp, cm, cn, A, o, p, G, bq, br, H, I, bs, bt, B int32
	var J, bu, bv, K, bw, bx, ad, co, by, L, ae int32
	var bz int64
	C = 0
	bA = m.G0
	b = bA - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bB {
	case 0:
		goto I
	case 1:
		goto J
	default:
		ae = C
	}
s:
	m.G0 = b + 32
	return ae
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2100(m, l0)
	a = m.M
	ae = L
	goto s
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if J == 0 {
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if K == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	ad = 0
	co = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if co == ad {
		L = ad
		goto e
	}
	by = m.G1
	Fn2216(m)
	a = m.M
	Fn2087(m, by+50163, B, by+4378)
	a = m.M
	L = ad
	goto e
t:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		B = H
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		B = H
		goto b
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = H
	goto b
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if G == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	if p == 0 {
		B = o
		goto b
	}
	H = o
	I = p
	goto t
c:
	o = 465
	p = A
	goto a
i:
	A = 0
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	cb = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[34])))
	j = m.Env.X_PyType_Lookup(m, aP, aQ)
	a = m.M
	if j == W {
		goto K
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+136))
	if aR != 0 {
		goto L
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		u = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
	u = j
x:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[35])))
	k = m.Env.X_PyType_Lookup(m, aU, aV)
	a = m.M
	if k == 0 {
		goto M
	}
	aW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+136))
	if aX != 0 {
		goto N
	}
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aY + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	aZ = aW
	l = k
P:
	cf = m.G12
	if aZ == cf {
		goto Q
	}
	z = l
	v = 0
	a4 = b + 12
	a5 = -2147483648
R:
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = Fn2073(m, z, a4, a5)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w
	if v == a6 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bb
	if w == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	Y = cg
S:
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	if n == 0 {
		goto T
	}
	ch = m.G5
	if n != ch {
		goto U
	}
T:
	be = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if be != 0 {
		Y = be
		goto S
	}
	Z = 0
	bh = Z
	bi = Z
	bj = Z
V:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	bk = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bk {
		bl = w
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = bk + 1
	cj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bl = cj
W:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = u
	F = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if F == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	ae = bl
	goto s
J:
	q = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	bz = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bz
	r = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bz
	if l2 != 0 {
		goto X
	}
	x = 0
	Fn2058(m, x)
	a = m.M
	Fn2058(m, x)
	a = m.M
	Fn2058(m, x)
	a = m.M
	ao = m.G1
	Fn2087(m, ao+50029, 466, ao+4378)
	a = m.M
	Fn2214(m, l1, b+20, b+24, b+28)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	T = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = T
	y = m.Env.PyTuple_FromArray(m, b+8, int32(3))
	a = m.M
	if y == x {
		goto m
	}
	g = Fn2122(m, e, y, 0)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ap {
		goto A
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	if aq != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if g == 0 {
		goto m
	}
	bW = m.G18
	if g == bW {
		goto C
	}
	bX = m.G17
	if g == bX {
		goto C
	}
	bY = m.G5
	if g != bY {
		goto Y
	}
C:
	bZ = m.G18
	U = base.B2i32(g == bZ)
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto D
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	if U < 0 {
		goto m
	}
	if U != 0 {
		goto aa
	}
	b4 = m.Env.PyThreadState_Get(m)
	a = m.M
	Fn2112(m, b4, R, S, T)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = V
m:
	Fn2215(m, l1, q, s, r)
	a = m.M
	A = x
	goto c
I:
	bC = m.G5
	if l2 == bC {
		goto ab
	}
	N = 0
	af = 463
	if l2 == N {
		o = af
		p = N
		goto a
	}
	bD = m.G1
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	m.Env.PyErr_SetString(m, bF, bD+36494)
	a = m.M
	o = af
	p = N
	goto a
ab:
	bG = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[36])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ah == 0 {
		goto ac
	}
	bI = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, O, ag)
	a = m.M
	f = bI
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	if f != 0 {
		goto ae
	}
	B = 465
	goto b
ac:
	bJ = m.Env.PyObject_GetAttr(m, O, ag)
	a = m.M
	f = bJ
	goto ad
ae:
	bK = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[37])))
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aj == 0 {
		goto af
	}
	bM = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	d = bM
ag:
	if d == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto E
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = m.Env.PyDict_Copy(m, bO)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	if i != 0 {
		goto ah
	}
	H = 465
	I = d
	goto t
af:
	bN = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	d = bN
	goto ag
ah:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bP)+64))
	if an == 0 {
		goto ai
	}
	bQ = m.G1
	bR = m.Env.Py_EnterRecursiveCall(m, bQ+12755)
	a = m.M
	if bR != 0 {
		goto n
	}
	P = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, d, am, i)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if P == 0 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = P
	h = P
	goto u
ai:
	Q = m.Env.PyObject_Call(m, d, am, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = Q
	if Q != 0 {
		h = Q
		goto u
	}
	A = d
	goto c
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	A = d
	goto c
aj:
	bS = m.Env.PyErr_Occurred(m)
	a = m.M
	if bS != 0 {
		goto n
	}
	bT = m.G1
	bU = m.G20
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	m.Env.PyErr_SetString(m, bV, bT+51292)
	a = m.M
	goto n
d:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		L = aI
		goto e
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	L = aK
	goto e
aa:
	Fn2058(m, R)
	a = m.M
	Fn2058(m, S)
	a = m.M
	Fn2058(m, T)
	a = m.M
	Fn2215(m, l1, q, s, r)
	a = m.M
	goto d
o:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto F
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	if t == 0 {
		goto i
	}
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
ak:
	b5 = m.G1
	b6 = m.Env.Py_EnterRecursiveCall(m, b5+12755)
	a = m.M
	if b6 != 0 {
		goto G
	}
	aD = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, e, az, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aD != 0 {
		t = aD
		goto o
	}
	b7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b7 != 0 {
		goto G
	}
	b8 = m.G1
	b9 = m.G20
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	m.Env.PyErr_SetString(m, ca, b8+51292)
	a = m.M
G:
	t = 0
	goto o
Y:
	b3 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	U = b3
	goto Z
X:
	if q == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if s == 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto q
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	if r == 0 {
		goto r
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto r
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	if e == 0 {
		goto d
	}
	b0 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[38])))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	if aA != 0 {
		goto ak
	}
	b2 = m.Env.PyObject_Call(m, e, az, int32(0))
	a = m.M
	t = b2
	goto o
K:
	cm = m.G4
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetObject(m, cn, aQ)
	a = m.M
	A = W
	goto c
L:
	aT = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, j, h, aP)
	a = m.M
	if aT == 0 {
		goto i
	}
	u = aT
	goto x
k:
	ab = 0
	ac = 465
	bo = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bo {
		o = ac
		p = ab
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bp
	if bp != 0 {
		o = ac
		p = ab
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	o = ac
	p = ab
	goto a
M:
	ck = m.G4
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	m.Env.PyErr_SetObject(m, cl, aV)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	goto k
N:
	D = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, k, h, aU)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	if D == 0 {
		goto k
	}
	ce = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aZ = ce
	l = D
	goto P
Q:
	E = *(*int32)(unsafe.Add(a, uint32(l)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
al:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = a1 + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	z = E
	v = X
	a4 = b + 8
	a5 = 1
	goto R
U:
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = bf + 1
an:
	aa = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bg {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bg + 1
ao:
	ci = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	bh = n
	bi = aa
	bj = ci
	goto V
}
func Fn2802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bL, b, bM, W, X, ag, Y, bN, bO, o, I, bP, bQ, bR, J int32
	var ah, x, ai, bS, Z, bT, y, aj, K, bU, bV, bW, ak, al, am, bX int32
	var bY, bZ, an, ao, f, b0, ap, b1, aq, b2, b3, g, ar, as, at, b4 int32
	var b5, h, b6, b7, b8, b9, ca, aa, au, av, aw, ax, ay, cb, L, cc int32
	var e, az, aA, cd, ce, cf, aB, aC, aD, cg, ch, ci, aE, aF, aG, aH int32
	var i, cj, aI, ck, aJ, cl, cm, j, aK, aL, cn, co, ab, ac, aM, aN int32
	var aO, aP, z, s, aQ, aR, aS, aT, aU, aV, aW, k, cp, aX, cq, aY int32
	var cr, cs, d, aZ, a0, a1, a2, ct, ad, cu, A, a3, a4, cv, cw, cx int32
	var a5, l, cy, a6, cz, a7, cA, cB, n, a8, a9, cC, cD, N, B, ba int32
	var bb, bc, bd, cE, be, ae, cF, bf, bg, C, p, D, bh, bi, bj, bk int32
	var bl, bm, bn, bo, bp, bq, br, O, P, Q, R, bs, bt, bu, E, F int32
	var G, bv, bw, bx, by, bz, bA, bB, t, u, v, S, T, U, bC, bD int32
	var q, r, bE, bF, bG, bH, c, bI, w, V, bJ, bK, H int32
	var cG int64
	_, _ = bR, bW
	af = 0
	bL = m.G0
	b = bL - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	bM = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cG
	if l3 == af {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if W < 0 {
		goto b
	}
	if W == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 61166
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 124857
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+124398, b)
	a = m.M
b:
	ao = m.G1
	Fn2715(m, ao+61104, 21, ao+1481)
	a = m.M
	H = 0
c:
	m.G0 = b + 80
	return H
e:
	V = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if V == 0 {
		H = w
		goto c
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bJ {
		H = w
		goto c
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bK
	if bK != 0 {
		H = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	H = w
	goto c
a:
	bI = m.G1
	Fn2715(m, bI+61104, c, bI+1481)
	a = m.M
	w = 0
	goto e
f:
	b0 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[42])))
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(b1)+72))
	if aq == 0 {
		goto M
	}
	b2 = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, f, ap)
	a = m.M
	g = b2
N:
	if g != 0 {
		goto O
	}
	ar = 0
	O = ar
	P = f
	Q = ar
	R = 22
P:
	bs = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bs {
		t = O
		u = Q
		v = R
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bt
	if bt == 0 {
		by = O
		bz = P
		bA = Q
		bB = R
		goto o
	}
	t = O
	u = Q
	v = R
d:
	if u == 0 {
		q = t
		r = v
		goto g
	}
	S = t
	T = u
	U = v
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bC {
		q = S
		r = U
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bD
	if bD != 0 {
		q = S
		r = U
		goto g
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	q = S
	r = U
g:
	if q == 0 {
		c = r
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bE {
		c = r
		goto a
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bF
	if bF != 0 {
		c = r
		goto a
	}
	bG = q
	bH = r
R:
	m.Env.X_Py_Dealloc(m, bG)
	a = m.M
	c = bH
	goto a
S:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto p
	}
	bX = m.G22
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, am, bY)
	a = m.M
	if bZ != 0 {
		goto T
	}
	c = 22
	goto a
U:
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
h:
	ai = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[40])))
	Z = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[41])))
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bS, Z, bT)
	a = m.M
	if y == 0 {
		goto S
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		f = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
	f = y
	goto f
m:
	if l2 != 1 {
		goto L
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	x = J
	goto h
n:
	Y = 0
	bN = m.G1
	bO = Fn2803(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bN+61166, Y)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bO < Y {
		goto U
	}
	if l2 != 0 {
		x = o
		goto h
	}
	if o != 0 {
		x = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 61166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 124857
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+124398, b+32)
	a = m.M
	goto b
K:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	goto n
p:
	an = Fn2718(m, Z)
	a = m.M
	if an != 0 {
		f = an
		goto f
	}
	c = 22
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	b3 = m.Env.PyObject_GetAttr(m, f, ap)
	a = m.M
	g = b3
	goto N
o:
	m.Env.X_Py_Dealloc(m, bz)
	a = m.M
	t = by
	u = bA
	v = bB
	goto d
i:
	bv = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bv {
		t = 0
		u = F
		v = G
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bw
	bx = 0
	if bw != 0 {
		t = bx
		u = F
		v = G
		goto d
	}
	by = bx
	bz = E
	bA = F
	bB = G
	goto o
q:
	S = bu
	T = d
	U = 26
	goto Q
r:
	bu = 0
	goto q
O:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto s
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[43])))
	h = m.Env.PyObject_RichCompare(m, g, b5, int32(5))
	a = m.M
	if h == 0 {
		goto t
	}
	b6 = m.G18
	if h == b6 {
		goto u
	}
	b7 = m.G17
	if h == b7 {
		goto u
	}
	b8 = m.G5
	if h != b8 {
		goto X
	}
u:
	b9 = m.G18
	aa = base.B2i32(h == b9)
Y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto v
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if aa < 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	ay = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[40])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[44])))
	cc = *(*int32)(unsafe.Add(a, uint32(L)+12))
	e = m.Env.X_PyDict_GetItem_KnownHash(m, cb, L, cc)
	a = m.M
	if aa == 0 {
		goto Z
	}
	if e == 0 {
		goto aa
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		k = e
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
	k = e
x:
	cp = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[45])))
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cq)+72))
	if aY == 0 {
		goto ab
	}
	cr = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, k, aX)
	a = m.M
	d = cr
ac:
	aZ = 26
	if d != 0 {
		goto ad
	}
	E = k
	F = 0
	G = aZ
	goto i
j:
	cj = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[45])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aJ == 0 {
		goto ae
	}
	cl = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, i, aI)
	a = m.M
	j = cl
af:
	if j != 0 {
		goto ag
	}
	E = i
	F = 0
	G = 27
	goto i
t:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if aF <= 1073741823 {
		goto ah
	}
	c = 22
	goto a
X:
	ca = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	aa = ca
	goto Y
Z:
	if e == 0 {
		goto ai
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		i = e
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
	i = e
	goto j
aa:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aA, ce)
	a = m.M
	if cf != 0 {
		goto aj
	}
	c = 26
	goto a
y:
	aB = Fn2718(m, L)
	a = m.M
	if aB != 0 {
		k = aB
		goto x
	}
	c = 26
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
ai:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto z
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aD, ch)
	a = m.M
	if ci != 0 {
		goto ak
	}
	c = 27
	goto a
z:
	aE = Fn2718(m, L)
	a = m.M
	if aE != 0 {
		i = aE
		goto j
	}
	c = 27
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ah:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	aH = 22
	if aG != 0 {
		c = aH
		goto a
	}
	bG = g
	bH = aH
	goto R
ae:
	cm = m.Env.PyObject_GetAttr(m, i, aI)
	a = m.M
	j = cm
	goto af
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	co = m.G12
	if cn == co {
		goto al
	}
	z = j
	s = 0
	aQ = b + 68
	aR = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aS = Fn2706(m, z, aQ, aR)
	a = m.M
	if s == 0 {
		goto k
	}
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto k
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
B:
	if aS != 0 {
		w = aS
		goto e
	}
	c = 27
	goto a
al:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aM + 1
an:
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	z = ab
	s = ac
	aQ = b + 64
	aR = 2
	goto am
ab:
	cs = m.Env.PyObject_GetAttr(m, k, aX)
	a = m.M
	d = cs
	goto ac
ad:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	a2 = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[46])))
	cu = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ct, ad, cu)
	a = m.M
	if A == 0 {
		goto ap
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		l = A
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = a3 + 1
	l = A
E:
	cy = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[47])))
	cz = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(cz)+72))
	if a7 == 0 {
		goto aq
	}
	cA = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, l, a6)
	a = m.M
	n = cA
ar:
	if n == 0 {
		E = l
		F = d
		G = aZ
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
F:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cD = m.G12
	if cC != cD {
		goto as
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ba + 1
at:
	bb = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bb {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = bb + 1
au:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = B
	cE = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[48])))
	if be == 0 {
		goto av
	}
	bg = b + 64
	C = B
	p = be
	D = N
	bh = 2
aw:
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = bi + 1
ax:
	bj = m.Env.PyObject_Vectorcall(m, D, bg, bh, p)
	a = m.M
	if C == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
H:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto I
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
I:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bq {
		goto J
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = br
	if br != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
J:
	if bj != 0 {
		w = bj
		goto e
	}
	c = 26
	goto a
ap:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto ay
	}
	cv = m.G22
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	cx = m.Env.PyErr_GivenExceptionMatches(m, a4, cw)
	a = m.M
	if cx == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	a5 = Fn2718(m, ad)
	a = m.M
	if a5 == 0 {
		goto r
	}
	l = a5
	goto E
aq:
	cB = m.Env.PyObject_GetAttr(m, l, a6)
	a = m.M
	n = cB
	goto ar
av:
	O = n
	P = B
	Q = N
	R = 26
	goto P
as:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	cF = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[48])))
	if bf == ae {
		bu = n
		goto q
	}
	bg = b + 68
	C = ae
	p = bf
	D = d
	bh = -2147483647
	goto aw
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, az, b, aA, z, A, H, aB, aC, f, o, aD, aE, aF, p, I int32
	var c, q, aG, J, aH, K, aI, r, aJ, aK, aL, L, N, aM, O, B int32
	var aN, P, aO, Q, aP, aQ, R, aR, S, aS, T, aT, aU, U, k, aV int32
	var C, g, aW, V, D, W, E, X, aX, s, h, i, aY, Y, aZ, Z int32
	var a0, a1, d, aa, ab, l, ac, ad, ae, t, af, ag, ah, ai, aj, ak int32
	var a2, a3, a4, a5, a6, a7, a8, a9, F, al, ba, bb, bc, n, am, bd int32
	var an, ao, u, v, ap, aq, e, w, ar, as, x, at, au, av, j, aw int32
	var ax, ay, y int32
	var be int64
	_, _, _ = aF, aL, a6
	G = 0
	az = m.G0
	b = az - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	aA = m.G1
	be = *(*int64)(unsafe.Add(a, uint32(aA)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = be
	if l3 == G {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 99803
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 124857
	aJ = m.G15
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = m.Env.PyErr_Format(m, aK, r+124398, b+16)
	a = m.M
b:
	ay = m.G1
	Fn2851(m, ay+99709, 37, ay+2605)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
m:
	B = 42
	if O < 0 {
		e = B
		goto a
	}
	aN = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[50])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aO)+76))
	if Q == 0 {
		goto r
	}
	aP = m.T0[Q].(func(*base.Module, int32, int32, int32) int32)(m, c, P, 0)
	a = m.M
	R = aP
s:
	if R < 0 {
		e = B
		goto a
	}
	aR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[51])))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(aS)+76))
	if T == 0 {
		goto t
	}
	aT = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, c, S, 0)
	a = m.M
	U = aT
u:
	if U < 0 {
		e = B
		goto a
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(k)+92))
	C = aV
v:
	g = *(*int32)(unsafe.Add(a, uint32(C)))
	if g == 0 {
		goto w
	}
	aW = m.G5
	if g != aW {
		goto x
	}
w:
	V = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if V != 0 {
		C = V
		goto v
	}
	D = 0
	s = D
	h = D
	i = D
y:
	aY = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[52])))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(aZ)+72))
	if Z == 0 {
		goto z
	}
	a0 = m.T0[Z].(func(*base.Module, int32, int32) int32)(m, c, Y)
	a = m.M
	d = a0
A:
	if d == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	if ab == 0 {
		goto B
	}
	l = m.T0[ab].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if l != 0 {
		goto C
	}
	Fn2960(m)
	a = m.M
n:
	Fn2831(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a7 = m.G25
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = Fn2961(m, k, a8)
	a = m.M
	if a9 != 0 {
		goto D
	}
	Fn2962(m, k, h, s, i)
	a = m.M
	e = 44
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if w == 0 {
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto f
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		goto g
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = au
	if au != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	av = m.G1
	Fn2851(m, av+99709, e, av+2605)
	a = m.M
	j = 0
c:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		y = j
		goto e
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		y = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = j
	goto e
E:
	aM = m.Env.PyObject_SetAttr(m, c, J, int32(0))
	a = m.M
	O = aM
	goto m
F:
	if f == 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto b
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
d:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	aG = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[53])))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	K = *(*int32)(unsafe.Add(a, uint32(aH)+76))
	if K == q {
		goto E
	}
	aI = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, c, J, 0)
	a = m.M
	O = aI
	goto m
k:
	if l2 != 1 {
		goto q
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < I {
		c = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 1
	c = p
	goto d
l:
	aB = m.G1
	aC = Fn2959(m, l3, l1+l2<<2, b+72, b+68, l2, z, aB+99803)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if aC < 0 {
		goto F
	}
	if l2 != 0 {
		c = f
		goto d
	}
	if f != 0 {
		c = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 99803
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o + 124857
	aD = m.G15
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, o+124398, b+48)
	a = m.M
	goto b
p:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < H {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = H + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	goto l
r:
	aQ = m.Env.PyObject_SetAttr(m, c, P, int32(0))
	a = m.M
	R = aQ
	goto s
t:
	aU = m.Env.PyObject_SetAttr(m, c, S, int32(0))
	a = m.M
	U = aU
	goto u
x:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
H:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
I:
	aX = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	s = g
	h = E
	i = aX
	goto y
z:
	a1 = m.Env.PyObject_GetAttr(m, c, Y)
	a = m.M
	d = a1
	goto A
B:
	a2 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	a3 = m.G1
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, a3+36289, b)
	a = m.M
	goto n
C:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+92))
	t = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = s
	if t == 0 {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < af {
		goto h
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ag
	if ag != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ah {
		goto i
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ai
	if ai != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	if i == 0 {
		j = l
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		j = l
		goto c
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		j = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = l
	goto c
D:
	F = m.G1
	Fn2851(m, F+99709, 44, F+2605)
	a = m.M
	Fn2963(m, k, b+88, b+92, b+84)
	a = m.M
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = al
	ba = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ba
	bb = m.G6
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	n = Fn2843(m, bc, b+76, -2147483647)
	a = m.M
	if n == al {
		goto j
	}
	am = 0
	bd = m.G5
	Fn2885(m, n, am, am, bd)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2962(m, k, h, s, i)
	a = m.M
	v = 46
	if u == 0 {
		e = v
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		e = v
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	e = v
	goto a
}
func Fn3872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var by, b, ae, bz, D, af, N, ag, O, ah, bA, bB, P, ai, Q, aj int32
	var E, bC, bD, bE, bF, bG, ak, R, S, al, bH, am, an, T, r, s int32
	var bI, bJ, bK, bL, ao, ap, bM, aq, bN, U, bO, y, ar, as, bP, bQ int32
	var bR, at, i, bS, bT, V, W, au, av, aw, ax, t, ay, z, az, f int32
	var aA, aB, aC, aD, X, bU, Y, aE, bV, bW, aF, c, e, aG, bX, Z int32
	var bY, A, aH, aI, bZ, b0, b1, aJ, g, b2, aK, b3, aL, b4, b5, j int32
	var F, aM, b6, b7, aa, ab, aN, aO, aP, aQ, p, aR, h, aS, b8, q int32
	var aT, d, aU, aV, aW, aX, aY, aZ, a0, a1, b9, a2, a3, ca, cb, cc int32
	var cd, a4, a5, a6, a7, a8, a9, ba, bb, bc, ac, G, bd, be, bf, bg int32
	var bh, ad, k, l, n, o, bi, u, v, w, x, bj, bk, bl, bm, bn int32
	var bo, H, bp, bq, I, br, bs, B, J, ce, cf, cg, K, bt, bu, L int32
	var bv, bw, bx, C int32
	var ch int64
	var ci float64
	_, _ = bE, cg
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	ch = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == 0 {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto c
	}
	if D == 0 {
		goto r
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto s
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 66364
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, E+124398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto h
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto h
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	bx = m.G1
	Fn3777(m, bx+66352, 66, bx+1905)
	a = m.M
	C = 0
e:
	m.G0 = b + 96
	return C
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 66364
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27538
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, J+124398, b+32)
	a = m.M
	goto c
K:
	B = r + 2
	goto b
L:
	B = r + 3
	goto b
f:
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[57])))
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[58])))
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bN, U, bO)
	a = m.M
	if y == 0 {
		goto M
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		i = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	i = y
t:
	bS = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bT = m.G12
	if bS == bT {
		goto N
	}
	t = 0
	ay = -2147483647
	z = i
	az = b + 68
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	f = Fn3807(m, z, az, ay)
	a = m.M
	if t == 0 {
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aA {
		goto i
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aB
	if aB != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if f != 0 {
		goto P
	}
	X = 0
	k = X
	l = 74
	n = X
	o = X
a:
	bi = m.G1
	Fn3777(m, bi+66352, l, bi+1905)
	a = m.M
	u = 0
	v = k
	w = n
	x = o
v:
	if x == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bl {
		goto k
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bm
	if bm != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if w == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		C = u
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		C = u
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		C = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	C = u
	goto e
w:
	ak = (2 - l2) & 3
	if ak == 0 {
		T = l2
		goto Q
	}
	R = l2
	S = b + 56 + l2<<2
	al = ak
R:
	bH = *(*int32)(unsafe.Add(a, uint32(S)))
	if bH == 0 {
		B = R
		goto b
	}
	am = R + 1
	an = al + -1
	if an != 0 {
		R = am
		S = S + 4
		al = an
		goto R
	}
	T = am
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = T
	s = b + 56 + T<<2
S:
	bI = *(*int32)(unsafe.Add(a, uint32(s)))
	if bI == 0 {
		B = r
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bJ != 0 {
		goto T
	}
	B = r + 1
	goto b
H:
	bF = m.G1
	bG = Fn3858(m, l3, af, b+64, b+56, l2, D, bF+66364)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto w
r:
	if l2 != 2 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto f
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	bA = m.G1
	bB = Fn3858(m, l3, af, b+64, b+56, l2, D, bA+66364)
	a = m.M
	if bB < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto s
T:
	bK = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bK == 0 {
		goto K
	}
	bL = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bL == 0 {
		goto L
	}
	ao = r + 4
	if ao != 2 {
		r = ao
		s = s + 16
		goto S
	}
	goto f
x:
	ad = 0
	k = ad
	l = 74
	n = ad
	o = ad
	goto a
M:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto Y
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, as, bQ)
	a = m.M
	if bR == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	at = Fn3789(m, U)
	a = m.M
	if at == 0 {
		goto x
	}
	i = at
	goto t
N:
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
Z:
	av = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto y
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	t = W
	ay = 2
	z = V
	az = b + 64
	goto O
P:
	bU = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[59])))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		aF = Y
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[59])))
	aF = bW
ab:
	c = aF
	e = 0
n:
	aG = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[57])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[60])))
	bY = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, Z, bY)
	a = m.M
	if A == 0 {
		goto ac
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aH + 1
	g = A
z:
	b2 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[61])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aL == 0 {
		goto ad
	}
	b4 = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, g, aK)
	a = m.M
	j = b4
ae:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if j == 0 {
		goto af
	}
	if 1073741823 < F {
		goto A
	}
	aM = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b7 = m.G12
	if b6 == b7 {
		goto ag
	}
	p = j
	aR = -2147483645
	h = 0
	aS = b + 64 | 4
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	b8 = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[62])))
	if q == 0 {
		goto ai
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aT + 1
aj:
	d = m.Env.PyObject_Vectorcall(m, p, aS, aR, q)
	a = m.M
	if h == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
B:
	aY = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aY {
		goto C
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aZ
	if aZ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
C:
	if d == 0 {
		goto g
	}
	if e == 0 {
		goto p
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto p
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	b9 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[59])))
	if d == a2 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ca = m.G26
	if a3 != ca {
		goto ak
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = cb & 1
E:
	if ac != 0 {
		goto D
	}
	G = Fn3873(m, c, d)
	a = m.M
	if G != 0 {
		goto al
	}
	k = c
	l = 81
	n = d
	o = f
	goto a
D:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if bg <= 1073741823 {
		goto am
	}
	u = bf
	v = c
	w = d
	x = f
	goto v
g:
	k = c
	l = 77
	n = e
	o = f
	goto a
ac:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto an
	}
	bZ = m.G22
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aI, b0)
	a = m.M
	if b1 == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aJ = Fn3789(m, Z)
	a = m.M
	if aJ == 0 {
		goto g
	}
	g = aJ
	goto z
ad:
	b5 = m.Env.PyObject_GetAttr(m, g, aK)
	a = m.M
	j = b5
	goto ae
F:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	goto g
ai:
	if h == 0 {
		goto q
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a7 {
		goto q
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a8
	if a8 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	a9 = 77
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ba {
		k = c
		l = a9
		n = e
		o = f
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bb
	if bb != 0 {
		k = c
		l = a9
		n = e
		o = f
		goto a
	}
	bc = p
	goto F
af:
	a5 = 77
	if 1073741823 < F {
		k = c
		l = a5
		n = e
		o = f
		goto a
	}
	a6 = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 == 0 {
		bc = g
		goto F
	}
	k = c
	l = a5
	n = e
	o = f
	goto a
ag:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
ao:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	p = aa
	aR = 4
	h = ab
	aS = b + 64
	goto ah
ak:
	cc = m.G10
	if a3 == cc {
		ci = *(*float64)(unsafe.Add(a, uint32(d)+8))
		ac = base.F64_eq(ci, float64(0))
		goto E
	}
	cd = m.Env.PyObject_RichCompare(m, d, a2, int32(2))
	a = m.M
	a4 = Fn3860(m, cd)
	a = m.M
	if 0 <= a4 {
		ac = a4
		goto E
	}
	k = c
	l = 79
	n = d
	o = f
	goto a
al:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		c = G
		e = d
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		c = G
		e = d
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = G
	e = d
	goto n
am:
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	u = bh
	v = c
	w = d
	x = f
	goto v
}
func Fn4220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bu, b, af, w, ag, N, ah, O, ai, P, aj, bv, bw, Q, ak int32
	var R, al, S, am, x, bx, by, bz, bA, bB, an, ao, T, U, bC, V int32
	var W, l, n, bD, bE, bF, bG, ap, bH, aq, bI, bJ, d, bK, ar, bL int32
	var bM, c, bN, as, bO, at, bP, bQ, e, bR, bS, bT, bU, au, av, aw int32
	var ax, X, ay, Y, bV, bW, h, az, bX, bY, y, aA, aB, aC, aD, aE int32
	var aF, aG, bZ, b0, p, q, aH, aI, Z, aa, aJ, aK, f, i, z, A int32
	var B, aL, aM, aN, aO, aP, aQ, aR, b1, b2, r, s, aS, aT, ab, ac int32
	var aU, aV, g, j, C, D, E, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, a7, a8, a9, ba, bb, o, bc, bd, ad, be, t, bf, bg, k int32
	var F, bh, bi, G, bj, bk, H, bl, bm, u, I, b3, b4, b5, J, bn int32
	var bo, K, bp, bq, L, br, bs, bt, v int32
	var b6, b7 int64
	_, _ = bz, b5
	ae = 0
	bu = m.G0
	b = bu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	af = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ae {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto q
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 23124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+124398, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bt = m.G1
	Fn4106(m, bt+23109, 244, bt+3479)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 23124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27538
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, I+124398, b+32)
	a = m.M
	goto c
I:
	u = n + 2
	goto a
J:
	u = n + 3
	goto a
K:
	u = l2 + U
	goto a
f:
	bH = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[65])))
	bI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	d = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ar == 0 {
		goto L
	}
	bL = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	c = bL
M:
	if c == 0 {
		goto N
	}
	bN = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[66])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if at == 0 {
		goto O
	}
	bP = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	e = bP
P:
	if e != 0 {
		goto Q
	}
	ad = 246
t:
	be = m.G1
	Fn4106(m, be+23109, ad, be+3479)
	a = m.M
R:
	t = 0
u:
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		k = t
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bg
	if bg != 0 {
		k = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = t
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if F == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if G == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		v = k
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bl {
		v = k
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bm
	if bm != 0 {
		v = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	v = k
	goto e
v:
	an = 3
	ao = l2 & an
	if ao == an {
		W = l2
		goto S
	}
	T = b + 80 + l2<<2
	U = 0
T:
	bC = *(*int32)(unsafe.Add(a, uint32(T)))
	if bC == 0 {
		goto K
	}
	V = U + 1
	if ao^V != 3 {
		T = T + 4
		U = V
		goto T
	}
	W = l2 + V
S:
	if uint32(l2) < 3 {
		goto f
	}
	l = b + 80 + W<<2
	n = W
U:
	bD = *(*int32)(unsafe.Add(a, uint32(l)))
	if bD == 0 {
		u = n
		goto a
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bE != 0 {
		goto V
	}
	u = n + 1
	goto a
F:
	bA = m.G1
	bB = Fn4198(m, l3, ag, b+64, b+80, l2, w, bA+23124)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto v
q:
	if l2 != 3 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto f
r:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	bv = m.G1
	bw = Fn4198(m, l3, ag, b+64, b+80, l2, w, bv+23124)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto v
s:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	goto r
G:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	goto s
V:
	bF = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bF == 0 {
		goto I
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bG == 0 {
		goto J
	}
	ap = n + 4
	if ap != 3 {
		l = l + 16
		n = ap
		goto U
	}
	goto f
L:
	bM = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	c = bM
	goto M
N:
	bd = m.G1
	Fn4106(m, bd+23109, 245, bd+3479)
	a = m.M
	k = 0
	goto j
O:
	bQ = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	e = bQ
	goto P
Q:
	bR = m.G18
	if e == bR {
		goto w
	}
	bS = m.G17
	if e == bS {
		goto w
	}
	bT = m.G5
	if e != bT {
		goto ac
	}
w:
	bU = m.G18
	av = base.B2i32(e == bU)
ad:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if av == 0 {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		Y = X
		goto ae
	}
	ay = X + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	Y = ay
ae:
	bV = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bW = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[67])))
	if h == 0 {
		goto af
	}
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
ag:
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[68])))
	y = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483647), h)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto y
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	aC = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aC {
		goto z
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	if y != 0 {
		goto ah
	}
	o = 248
b:
	bc = m.G1
	Fn4106(m, bc+23109, o, bc+3479)
	a = m.M
	goto R
A:
	m.Env.X_Py_Dealloc(m, ba)
	a = m.M
	o = bb
	goto b
af:
	if Y <= 1073741823 {
		goto ai
	}
	o = 248
	goto b
aj:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 <= 1073741823 {
		goto ak
	}
	o = 246
	goto b
ac:
	au = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if au < 0 {
		goto aj
	}
	av = au
	goto ad
g:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G12
	if bZ == b0 {
		goto am
	}
	f = 0
	i = c
	z = b + 68
	A = -2147483647
m:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	B = Fn4115(m, i, z, A)
	a = m.M
	if f == 0 {
		goto n
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if B != 0 {
		goto an
	}
	ad = 256
	goto t
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto g
am:
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aH + 1
ao:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aI + 1
ap:
	Z = 2
	aa = b + 64
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		f = q
		i = p
		z = aa
		A = Z
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		f = q
		i = p
		z = aa
		A = Z
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = q
	i = p
	z = aa
	A = Z
	goto m
an:
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
aq:
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b2 = m.G12
	if b1 == b2 {
		goto ar
	}
	g = 0
	j = c
	C = b + 68
	D = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	E = Fn4115(m, j, C, D)
	a = m.M
	if g == 0 {
		goto p
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto p
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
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
	if E != 0 {
		goto as
	}
	ad = 257
	goto t
ar:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aS + 1
at:
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aT + 1
au:
	ab = 2
	ac = b + 64
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		g = s
		j = r
		C = ac
		D = ab
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		g = s
		j = r
		C = ac
		D = ab
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = s
	j = r
	C = ac
	D = ab
	goto o
as:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
E:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		t = a2
		goto u
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	t = a4
	goto u
ak:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	a7 = 246
	if a6 == 0 {
		ba = e
		bb = a7
		goto A
	}
	o = a7
	goto b
ai:
	a8 = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	a9 = 248
	if a8 != 0 {
		o = a9
		goto b
	}
	ba = d
	bb = a9
	goto A
}
func Fn4278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, ai, bI, K, aj, W, ak, X, al, bJ, bK, Y, am, Z, an int32
	var L, bL, bM, bN, bO, bP, ao, aa, ab, ap, bQ, aq, ar, ac, o, p int32
	var bR, bS, bT, bU, as, bV, at, u, c, bW, au, bX, bY, d, bZ, b0 int32
	var b1, b2, av, aw, ax, ay, az, aA, aB, b3, b4, aC, b5, b6, h, b7 int32
	var aD, b8, aE, b9, ca, i, aF, ad, aG, aH, aI, aJ, aK, cb, cc, ae int32
	var cd, aL, ce, aM, cf, cg, j, af, aN, aO, N, v, ch, ci, w, aP int32
	var aQ, aR, aS, aT, cj, ck, O, aU, aV, aW, aX, aY, aZ, ag, e, a0 int32
	var cl, a1, cm, a2, cn, co, g, a3, cp, cq, q, a4, cr, a5, a6, a7 int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn int32
	var r, x, y, z, A, bo, bp, B, C, D, E, bq, br, F, G, H int32
	var P, Q, R, bs, bt, k, l, bu, bv, f, bw, ah, bx, s, t, by int32
	var bz, n, S, bA, bB, I, T, cs, ct, cu, U, bC, bD, V, bE, bF int32
	var bG, J int32
	var cv int64
	_, _ = bN, cu
	bH = m.G0
	b = bH - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cv = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cv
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
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto M
	case 1:
		goto o
	case 2:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 57986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27538
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, L+124398, b)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if V == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
j:
	bG = m.G1
	Fn4106(m, bG+57970, 518, bG+3479)
	a = m.M
	J = 0
e:
	m.G0 = b + 80
	return J
c:
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if U == 0 {
		goto d
	}
	bC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bC {
		goto d
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bD
	if bD != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = I
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 57986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27538
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, T+124398, b+32)
	a = m.M
	goto c
P:
	I = o + 2
	goto b
Q:
	I = o + 3
	goto b
f:
	bV = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[71])))
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if au == 0 {
		goto R
	}
	bX = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	d = bX
S:
	if d != 0 {
		goto T
	}
	f = 533
a:
	bw = m.G1
	Fn4106(m, bw+57970, f, bw+3479)
	a = m.M
	ah = 0
	bx = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bx == ah {
		n = ah
		goto k
	}
	s = bx
	t = ah
l:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		n = t
		goto k
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		n = t
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	n = t
k:
	S = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if S == 0 {
		J = n
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bA {
		J = n
		goto e
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bB
	if bB != 0 {
		J = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	J = n
	goto e
p:
	ao = (2 - l2) & 3
	if ao == 0 {
		ac = l2
		goto U
	}
	aa = l2
	ab = b + 72 + l2<<2
	ap = ao
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bQ == 0 {
		I = aa
		goto b
	}
	aq = aa + 1
	ar = ap + -1
	if ar != 0 {
		aa = aq
		ab = ab + 4
		ap = ar
		goto V
	}
	ac = aq
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = ac
	p = b + 72 + ac<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(p)))
	if bR == 0 {
		I = o
		goto b
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bS != 0 {
		goto X
	}
	I = o + 1
	goto b
M:
	bO = m.G1
	bP = Fn4198(m, l3, aj, b+56, b+72, l2, K, bO+57986)
	a = m.M
	if bP < 0 {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto O
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Z
	goto f
o:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = X
	bJ = m.G1
	bK = Fn4198(m, l3, aj, b+56, b+72, l2, K, bJ+57986)
	a = m.M
	if bK < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
N:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	goto o
X:
	bT = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bT == 0 {
		goto P
	}
	bU = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bU == 0 {
		goto Q
	}
	as = o + 4
	if as != 2 {
		o = as
		p = p + 16
		goto W
	}
	goto f
R:
	bY = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	d = bY
	goto S
T:
	bZ = m.G18
	if d == bZ {
		goto q
	}
	b0 = m.G17
	if d == b0 {
		goto q
	}
	b1 = m.G5
	if d != b1 {
		goto ac
	}
q:
	b2 = m.G18
	ax = base.B2i32(d == b2)
ad:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ax == 0 {
		goto ae
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if aB < 1073741824 {
		bd = aB
		goto s
	}
	s = c
	t = aA
	goto l
g:
	if k == 0 {
		f = l
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bu {
		f = l
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bv
	if bv != 0 {
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
	goto a
t:
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		k = P
		l = R
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		k = P
		l = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	k = P
	l = R
	goto g
h:
	if G == 0 {
		k = F
		l = H
		goto g
	}
	P = F
	Q = G
	R = H
	goto t
m:
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bq {
		F = C
		G = D
		H = E
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = br
	if br != 0 {
		F = C
		G = D
		H = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	F = C
	G = D
	H = E
	goto h
i:
	bo = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bo {
		goto u
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bp
	if bp != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if x == 0 {
		F = y
		G = z
		H = A
		goto h
	}
	B = x
	C = y
	D = z
	E = A
	goto m
v:
	bn = 0
	r = bk
	x = bn
	y = bl
	z = bn
	A = bm
	goto i
ac:
	av = 0
	aw = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if av <= aw {
		ax = aw
		goto ad
	}
	bk = d
	bl = av
	bm = 533
	goto v
w:
	bj = 0
	B = bh
	C = bj
	D = bj
	E = bi
	goto m
x:
	r = c
	x = 0
	y = bf
	z = bg
	A = 537
	goto i
s:
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	s = c
	t = be
	goto l
ae:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[72])))
	if b4 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[73])))
	h = Fn4115(m, b6, b+60, -2147483647)
	a = m.M
	if h == aC {
		goto z
	}
	b7 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[74])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if aE == 0 {
		goto af
	}
	b9 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	i = b9
ag:
	aF = 535
	ad = 0
	if i == ad {
		bk = h
		bl = ad
		bm = aF
		goto v
	}
	aG = m.Env.PySequence_Contains(m, i, h)
	a = m.M
	if 0 <= aG {
		goto ah
	}
	r = h
	x = i
	y = ad
	z = 0
	A = aF
	goto i
y:
	cd = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[74])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aM == 0 {
		goto ai
	}
	cf = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	j = cf
aj:
	if j != 0 {
		goto ak
	}
	f = 536
	goto a
z:
	f = 535
	goto a
af:
	ca = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	i = ca
	goto ag
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	if aG == 0 {
		goto y
	}
	cb = m.G57
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	ae = 0
	Fn4154(m, cc, ae, ae, ae)
	a = m.M
	goto z
ai:
	cg = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	j = cg
	goto aj
ak:
	af = m.Env.PyObject_Size(m, j)
	a = m.M
	if af == -1 {
		bh = j
		bi = 536
		goto w
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
C:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 1
	if N == 1073741823 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = N + 2
D:
	v = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if v == 0 {
		bf = c
		bg = 0
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	w = m.Env.PyObject_VectorcallMethod(m, ci, b+56, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto F
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if w == 0 {
		aT = 0
		bf = aT
		bg = aT
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	O = m.Env.PyObject_VectorcallMethod(m, ck, b+56, int32(-2147483646), int32(0))
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto G
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto H
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if O == 0 {
		f = 537
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
I:
	ag = m.Env.PyLong_FromSsize_t(m, af)
	a = m.M
	if ag == 0 {
		f = 538
		goto a
	}
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		bh = ag
		bi = 538
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ag
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a0 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = u
	cl = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[74])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if a2 == 0 {
		goto am
	}
	cn = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	g = cn
an:
	if g != 0 {
		goto ao
	}
	P = 0
	Q = e
	R = 538
	goto t
am:
	co = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	g = co
	goto an
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a3
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[73])))
	q = Fn4115(m, cq, b+60, -2147483647)
	a = m.M
	if q == 0 {
		B = g
		C = a3
		D = e
		E = 538
		goto m
	}
	a4 = 0
	cr = m.Env.PyObject_SetItem(m, g, q, e)
	a = m.M
	if !(a4 <= cr) {
		r = q
		x = g
		y = a4
		z = e
		A = 538
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto J
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto K
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
K:
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto L
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ba
	if ba != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	bb = m.G5
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741824 <= bc {
		s = c
		t = bb
		goto l
	}
	bd = bc
	goto s
}
func Fn4301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bw, b, ab, bx, x, ac, P, ad, Q, ae, by, bz, R, af, S, ag int32
	var y, bA, bB, bC, bD, bE, ah, T, U, ai, bF, aj, ak, V, k, l int32
	var bG, bH, bI, bJ, al, bK, am, W, c, bL, an, bM, bN, d, ao, bO int32
	var bP, bQ, bR, ap, aq, ar, as, z, at, bS, X, bT, o, au, av, bU int32
	var bV, bW, aw, n, bX, bY, A, ax, ay, az, aA, aB, aC, aD, bZ, Y int32
	var b0, p, aE, aF, b1, b2, b3, aG, f, aH, b4, Z, b5, q, aI, aJ int32
	var b6, b7, b8, aK, g, r, aL, aM, aN, aO, b9, ca, B, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, cb, cc, C, aX, aY, aZ, a0, a1, cd, ce, D int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, E, F, G, s, bd int32
	var be, H, I, J, bf, bg, h, i, bh, bi, bj, bk, e, bl, aa, bm int32
	var t, u, bn, bo, j, K, bp, bq, v, L, cf, cg, ch, N, br, bs int32
	var O, bt, bu, bv, w int32
	var ci int64
	_, _ = bC, ch
	bw = m.G0
	b = bw - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto d
	}
	if x == 0 {
		goto l
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto m
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7103
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+124398, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bv = m.G1
	Fn4106(m, bv+7087, 1018, bv+3479)
	a = m.M
	w = 0
f:
	m.G0 = b + 80
	return w
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < br {
		goto e
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bs
	if bs != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 7103
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27538
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, L+124398, b+32)
	a = m.M
	goto d
O:
	v = k + 2
	goto b
P:
	v = k + 3
	goto b
g:
	bK = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[77])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if an == 0 {
		goto Q
	}
	bM = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	d = bM
R:
	ao = 1019
	if d == 0 {
		e = ao
		goto a
	}
	bO = m.G18
	if d == bO {
		goto n
	}
	bP = m.G17
	if d == bP {
		goto n
	}
	bQ = m.G5
	if d != bQ {
		goto S
	}
n:
	bR = m.G18
	aq = base.B2i32(d == bR)
T:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if aq == 0 {
		goto U
	}
	if 1073741823 < z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
V:
	at = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[78])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[79])))
	bT = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bS, X, bT)
	a = m.M
	if o == 0 {
		goto W
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		n = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = au + 1
	n = o
p:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto q
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	if A != 0 {
		goto X
	}
	e = 1020
a:
	bl = m.G1
	Fn4106(m, bl+7087, e, bl+3479)
	a = m.M
	aa = 0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bm == aa {
		j = aa
		goto j
	}
	t = aa
	u = bm
s:
	bn = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bn {
		j = t
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bo
	if bo != 0 {
		j = t
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	j = t
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		w = j
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bp {
		w = j
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bq
	if bq != 0 {
		w = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	w = j
	goto f
t:
	ah = (2 - l2) & 3
	if ah == 0 {
		V = l2
		goto Y
	}
	T = l2
	U = b + 56 + l2<<2
	ai = ah
Z:
	bF = *(*int32)(unsafe.Add(a, uint32(U)))
	if bF == 0 {
		v = T
		goto b
	}
	aj = T + 1
	ak = ai + -1
	if ak != 0 {
		T = aj
		U = U + 4
		ai = ak
		goto Z
	}
	V = aj
Y:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = V
	l = b + 56 + V<<2
aa:
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	if bG == 0 {
		v = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bH != 0 {
		goto ab
	}
	v = k + 1
	goto b
L:
	bD = m.G1
	bE = Fn4198(m, l3, ac, b+64, b+56, l2, x, bD+7103)
	a = m.M
	if bE < 0 {
		goto d
	}
	goto t
l:
	if l2 != 2 {
		goto N
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto g
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	by = m.G1
	bz = Fn4198(m, l3, ac, b+64, b+56, l2, x, by+7103)
	a = m.M
	if bz < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
M:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto m
ab:
	bI = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bI == 0 {
		goto O
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bJ == 0 {
		goto P
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto aa
	}
	goto g
Q:
	bN = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	d = bN
	goto R
u:
	m.Env.X_Py_Dealloc(m, bj)
	a = m.M
	e = bk
	goto a
h:
	if h == 0 {
		e = i
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		e = i
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		e = i
		goto a
	}
	bj = h
	bk = i
	goto u
v:
	bf = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bf {
		h = H
		i = J
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bg
	if bg != 0 {
		h = H
		i = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	h = H
	i = J
	goto h
k:
	bd = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bd {
		goto w
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = be
	if be != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	if F == 0 {
		h = E
		i = G
		goto h
	}
	H = E
	I = F
	J = G
	goto v
x:
	bc = 0
	E = bc
	F = bc
	G = 1020
	s = c
	goto k
y:
	H = 0
	I = c
	J = 1022
	goto v
z:
	E = 0
	F = c
	G = 1022
	s = f
	goto k
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		e = ao
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	bb = 1019
	if ba != 0 {
		e = bb
		goto a
	}
	bj = d
	bk = bb
	goto u
S:
	ap = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if ap < 0 {
		goto ag
	}
	aq = ap
	goto T
c:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.Env.PyObject_VectorcallMethod(m, cc, b+64, int32(-2147483646), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if C != 0 {
		goto ai
	}
	e = 1024
	goto a
B:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto c
U:
	if 1073741823 < z {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
aj:
	aD = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[78])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	b0 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, Y, b0)
	a = m.M
	if p == 0 {
		goto ak
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		f = p
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aE + 1
	f = p
C:
	aH = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[78])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[82])))
	b5 = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, b4, Z, b5)
	a = m.M
	if q == 0 {
		goto al
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		g = q
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aI + 1
	g = q
D:
	r = Fn4217(m, f, g, 0)
	a = m.M
	if r != 0 {
		goto am
	}
	E = g
	F = c
	G = 1022
	s = f
	goto k
W:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto an
	}
	bU = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, av, bV)
	a = m.M
	if bW == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aw = Fn4119(m, X)
	a = m.M
	if aw == 0 {
		goto x
	}
	n = aw
	goto p
X:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto c
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC == 0 {
		aV = A
		goto B
	}
	goto c
ak:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ao
	}
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aF, b2)
	a = m.M
	if b3 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aG = Fn4119(m, Y)
	a = m.M
	if aG == 0 {
		goto y
	}
	f = aG
	goto C
al:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ap
	}
	b6 = m.G22
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aJ, b7)
	a = m.M
	if b8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ap:
	aK = Fn4119(m, Z)
	a = m.M
	if aK == 0 {
		goto z
	}
	g = aK
	goto D
am:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto E
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto F
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, ca, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto G
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto H
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
H:
	if B == 0 {
		e = 1022
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto c
	}
	aV = B
	goto B
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a1 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, ce, b+64, int32(-2147483645), int32(0))
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto J
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if D == 0 {
		e = 1025
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto K
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
K:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		t = a6
		u = c
		goto s
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	t = a8
	u = c
	goto s
}
func Fn4398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, by, b, bz, Z, aa, an, bA, bB, i, J, bC, bD, bE, K, ao int32
	var c, ap, aq, bF, bG, j, ar, as, at, au, L, bH, bI, bJ, av, aw int32
	var ab, d, ax, ay, N, bK, ac, k, bL, az, ad, aA, ae, aB, bM, s int32
	var t, u, bN, aC, bO, aD, bP, bQ, f, x, aE, aF, aG, aH, bR, bS int32
	var bT, bU, e, aI, aJ, aK, bV, bW, aL, O, aM, bX, bY, bZ, b0, P int32
	var af, aN, b1, b2, b3, b4, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, ag, b5, a4, b6, b7, b8, b9, ca, cb, cc int32
	var cd, ce, cf, cg, Q, l, ch, ci, ah, a5, a6, cj, ck, g, cl, cm int32
	var ai, aj, a7, a8, a9, ba, y, ak, bb, bc, z, bd, be, A, cn, bf int32
	var bg, R, B, C, D, bh, S, T, U, V, bi, bj, n, o, p, W int32
	var bk, bl, E, v, h, w, X, bm, bn, bo, bp, bq, al, F, G, H int32
	var br, bs, q, r, bt, bu, Y, bv, bw, bx, I int32
	var co int64
	_, _ = bE, bJ
	am = 0
	by = m.G0
	b = by - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	bz = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(bz)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	if l3 == am {
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Z < 0 {
		goto a
	}
	if Z == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 11582
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 124857
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, L+124398, b)
	a = m.M
a:
	bx = m.G1
	Fn4106(m, bx+11564, 1759, bx+3479)
	a = m.M
	I = 0
c:
	m.G0 = b + 80
	return I
d:
	if r == 0 {
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bt {
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bu
	if bu != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if Y == 0 {
		I = q
		goto c
	}
	bv = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bv {
		I = q
		goto c
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bw
	if bw != 0 {
		I = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	I = q
	goto c
h:
	br = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < br {
		q = F
		r = G
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bs
	if bs != 0 {
		q = F
		r = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	q = F
	r = G
	goto d
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if X == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	bq = m.G1
	Fn4106(m, bq+11564, E, bq+3479)
	a = m.M
	al = 0
	if w == al {
		q = al
		r = v
		goto d
	}
	F = al
	G = v
	H = w
	goto h
I:
	ab = 0
	d = Fn4116(m, j, ab, ab)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	if d != 0 {
		goto J
	}
	S = 1760
	T = j
	U = ab
	V = 0
K:
	bi = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bi {
		n = S
		o = U
		p = V
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bj
	if bj != 0 {
		n = S
		o = U
		p = V
		goto k
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	n = S
	o = U
	p = V
k:
	W = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if W == 0 {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bk {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bl
	if bl != 0 {
		E = n
		v = o
		h = p
		w = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	E = n
	v = o
	h = p
	w = d
	goto b
L:
	if i == 0 {
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
M:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+72, int32(-2147483646), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = at
	if j != 0 {
		goto I
	}
	au = 0
	E = 1760
	v = au
	h = at
	w = au
	goto b
r:
	if l2 != 1 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ao {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ao + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	c = K
	goto l
s:
	bA = m.G1
	bB = Fn4198(m, l3, l1+l2<<2, b+72, b+56, l2, Z, bA+11582)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bB < 0 {
		goto L
	}
	if l2 != 0 {
		c = i
		goto l
	}
	if i != 0 {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 11582
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 124857
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, J+124398, b+32)
	a = m.M
	goto a
G:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = an + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aa
	goto s
J:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	N = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bK = *(*int32)(unsafe.Add(a, uint32(N)+92))
	ac = bK
P:
	k = *(*int32)(unsafe.Add(a, uint32(ac)))
	if k == 0 {
		goto Q
	}
	bL = m.G5
	if k != bL {
		goto R
	}
Q:
	az = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if az != 0 {
		ac = az
		goto P
	}
	ad = 0
	s = ad
	t = ad
	u = ad
S:
	bN = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[74])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aD == 0 {
		goto T
	}
	bP = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	f = bP
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	x = 0
	if f == x {
		af = x
		goto m
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	aG = *(*int32)(unsafe.Add(a, uint32(aE)+56))
	if aG == 0 {
		goto v
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	if aH == 0 {
		goto v
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, d)
	a = m.M
	e = bR
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aI = 0
	if e == aI {
		af = aI
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G14
	if bV != bW {
		goto V
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aL <= O {
		goto y
	}
	if O <= aL>>1 {
		goto y
	}
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aM + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	bX = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bX+O<<2))) = e
e:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aS
	if t == aS {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	if s == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	if u == 0 {
		goto p
	}
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto p
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	aZ = 0
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		F = a0
		G = aZ
		H = d
		goto h
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	F = a2
	G = aZ
	H = d
	goto h
R:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
X:
	ae = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aB + 1
Y:
	bM = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	s = k
	t = ae
	u = bM
	goto S
T:
	bQ = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	f = bQ
	goto U
f:
	Fn4108(m, N, t, s, u)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bh == 0 {
		n = B
		o = C
		p = D
		goto k
	}
	S = B
	T = bh
	U = C
	V = D
	goto K
Z:
	a3 = m.G1
	Fn4106(m, a3+11564, 1762, a3+3479)
	a = m.M
	Fn4107(m, N, b+68, b+64, b+60)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G27
	if ag != b5 {
		goto aa
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		l = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a4 + 1
	l = d
A:
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[87])))
	ah = m.Env.PyUnicode_Concat(m, ci, l)
	a = m.M
	if ah != 0 {
		goto ab
	}
	B = 1764
	C = x
	D = l
	goto f
ac:
	aO = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aO {
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = aP
	if aP != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
m:
	Fn4091(m, af)
	a = m.M
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aN
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn4091(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	b2 = m.G36
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = Fn4105(m, N, b3)
	a = m.M
	if b4 != 0 {
		goto Z
	}
	B = 1762
	C = x
	D = 0
	goto f
v:
	if aF == 0 {
		goto ad
	}
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	if bS != 0 {
		bT = Fn4243(m, f, d)
		a = m.M
		e = bT
		goto w
	}
ad:
	bU = Fn4244(m, f, d)
	a = m.M
	e = bU
	goto w
B:
	af = e
	goto m
V:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	P = m.Env.PyObject_VectorcallMethod(m, b0, b+72, int32(-2147483646), int32(0))
	a = m.M
	if P != 0 {
		goto ac
	}
	goto B
y:
	bY = m.Env.PyList_Append(m, c, e)
	a = m.M
	if bY < 0 {
		goto B
	}
	goto e
aa:
	b6 = m.G26
	if ag != b6 {
		goto ae
	}
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	Q = b9
C:
	if Q != 0 {
		l = Q
		goto A
	}
	B = 1764
	C = x
	D = 0
	goto f
ae:
	ca = m.G10
	if ag == ca {
		cb = m.G10
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		Q = cd
		goto C
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[89])))
	cg = m.Env.PyObject_Format(m, d, cf)
	a = m.M
	Q = cg
	goto C
ab:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto D
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
D:
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[90])))
	g = Fn4103(m, ck)
	a = m.M
	if g == 0 {
		goto af
	}
	cl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G12
	if cl == cm {
		goto ag
	}
	y = g
	ak = 0
	bb = -2147483647
	bc = b + 76
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ak
	z = Fn4115(m, y, bc, bb)
	a = m.M
	Fn4091(m, ak)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if z != 0 {
		goto ai
	}
af:
	R = 0
q:
	B = 1765
	C = ah
	D = R
	goto f
ai:
	A = 0
	cn = m.G5
	Fn4154(m, z, A, A, cn)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		R = A
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		R = A
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	R = A
	goto q
ag:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a7 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a7 + 1
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a8 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a8 + 1
ak:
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
	y = ai
	ak = aj
	bb = 2
	bc = b + 72
	goto ah
}
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, bz, b, ag, L, N, ah, O, ai, P, aj, bA, bB, ak, bC, al int32
	var bD, am, s, bE, Q, bF, t, an, R, S, ao, u, ap, bG, aq, bH int32
	var ar, n, bI, as, at, bJ, bK, bL, v, bM, e, o, p, T, k, bN int32
	var U, i, bO, au, V, av, W, aw, bP, w, c, d, bQ, ax, bR, ay int32
	var bS, bT, f, az, bU, bV, q, aA, X, aB, aC, aD, aE, x, aF, aG int32
	var aH, aI, aJ, aK, y, aL, bW, z, j, h, bX, aM, bY, bZ, b0, b1 int32
	var b2, Y, aN, Z, aO, b3, aP, aa, aQ, b4, b5, ab, ac, aR, b6, aS int32
	var b7, b8, l, r, aT, A, aU, aV, aW, aX, aY, aZ, B, a0, a1, C int32
	var a2, a3, D, a4, a5, a6, ad, a7, a8, ae, a9, ba, af, bb, bc, bd int32
	var E, be, bf, bg, bh, bi, bj, bk, g, bl, bm, bn, bo, bp, bq, br int32
	var F, b9, ca, cb, G, bs, bt, H, bu, bv, I, bw, bx, by, J int32
	var cc, cd int64
	_, _, _ = bI, bL, cb
	K = 0
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	ag = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == K {
		goto x
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto f
	}
	if L == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	bI = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	as = n + 6718
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto O
	}
	at = 3
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+124398, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if H == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	by = m.G1
	Fn5002(m, by+94071, 190, by+1555)
	a = m.M
	J = 0
i:
	m.G0 = b + 112
	return J
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
B:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = br
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 94352
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27538
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+124398, b+32)
	a = m.M
	goto f
C:
	p = *(*int32)(unsafe.Add(a, uint32(b)+92))
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(k)+92))
	U = bN
Q:
	i = *(*int32)(unsafe.Add(a, uint32(U)))
	if i == 0 {
		goto R
	}
	bO = m.G5
	if i != bO {
		goto S
	}
R:
	au = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if au != 0 {
		U = au
		goto Q
	}
	V = 0
	w = V
	c = V
	d = V
T:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[93])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto U
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, e, ax)
	a = m.M
	f = bS
V:
	if f == 0 {
		goto D
	}
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = az + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	q = m.Env.PyObject_VectorcallMethod(m, bV, b+64, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto j
	}
	X = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = X
	if X == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	aC = X
Y:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if q == 0 {
		goto D
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = w
	if x == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aF {
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aG
	if aG != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		g = q
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		g = q
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK == 0 {
		bk = q
		goto E
	}
	g = q
a:
	if e == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if p == 0 {
		goto n
	}
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto n
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		J = g
		goto i
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		J = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	J = g
	goto i
c:
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	e = bM
	o = v
	goto C
x:
	switch l2 + -2 {
	case 0:
		R = K
		goto F
	case 1:
		goto Z
	default:
		goto L
	}
y:
	bA = m.G1
	bB = Fn5104(m, l3, l1+l2<<2, b+64, b+88, l2, L, bA+94352)
	a = m.M
	if bB < 0 {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ak != 0 {
		s = ak
		goto aa
	}
	bC = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < al {
		goto ab
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = al + 1
ab:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = am
	s = am
aa:
	if 1 < uint32(l2) {
		v = s
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+88+l2<<2)))
	if bE == 0 {
		br = l2
		goto B
	}
	Q = l2 + 1
	if Q == 2 {
		v = s
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+88+Q<<2)))
	if bF == 0 {
		br = Q
		goto B
	}
	v = s
	goto c
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto y
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	goto z
K:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto A
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ao {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ao + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ap + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	if R != 0 {
		e = u
		o = R
		goto C
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto ah
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
ah:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ar
	v = ar
	goto c
Z:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = t
	R = t
	goto F
M:
	as = n + 7192
	goto N
O:
	at = 2
	goto P
S:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = av + 1
aj:
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ak:
	bP = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	w = i
	c = W
	d = bP
	goto T
U:
	bT = m.Env.PyObject_GetAttr(m, e, ax)
	a = m.M
	f = bT
	goto V
E:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = bk
	goto a
D:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = y
	aL = *(*int32)(unsafe.Add(a, uint32(k)+88))
	bW = m.G4
	z = 192
	if aL == y {
		r = z
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bW)))
	if j == h {
		goto o
	}
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if aM&67108864 == 0 {
		goto al
	}
	bY = Fn5111(m, j, h)
	a = m.M
	ab = bY
G:
	if ab == 0 {
		r = z
		goto d
	}
o:
	ac = m.G1
	Fn5002(m, ac+94071, 192, ac+1555)
	a = m.M
	Fn5112(m, k, b+108, b+100, b+104)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[93])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aS == 0 {
		goto am
	}
	b7 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, e, aR)
	a = m.M
	l = b7
an:
	if l != 0 {
		goto ao
	}
	r = 195
d:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+92))
	A = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = w
	if A == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto r
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto s
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if C == 0 {
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a2 {
		goto t
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a3
	if a3 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a4 {
		goto u
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a5
	if a5 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
	a6 = m.G1
	Fn5002(m, a6+94071, r, a6+1555)
	a = m.M
	g = 0
	goto a
X:
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB
	goto Y
ao:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+108))
	a7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a7 {
		goto H
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = a8
	if a8 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
H:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+104))
	a9 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a9 {
		goto I
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba
	if ba != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
I:
	af = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto J
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bc
	if bc != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
J:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(bd))) = w
	if E == 0 {
		goto v
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto v
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if c == 0 {
		goto w
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bg {
		goto w
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if d == 0 {
		g = l
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		g = l
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		g = l
		goto a
	}
	bk = l
	goto E
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+84))
	if -1 < b0 {
		goto e
	}
	if -1 < aM {
		goto e
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if b1&1073741824 == 0 {
		goto e
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if b2&64 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Y == 0 {
		goto ap
	}
	aN = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aN < 1 {
		r = z
		goto d
	}
	Z = Y + 16
	aO = aN
aq:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b3 == h {
		goto o
	}
	aP = aO + -1
	if aP == 0 {
		r = z
		goto d
	}
	Z = Z + 4
	aO = aP
	goto aq
e:
	b5 = m.Env.PyErr_GivenExceptionMatches(m, j, h)
	a = m.M
	ab = b5
	goto G
ap:
	aa = j
ar:
	if aa == 0 {
		goto as
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aQ != h {
		aa = aQ
		goto ar
	}
	goto o
as:
	b4 = m.G24
	ab = base.B2i32(h == b4)
	goto G
am:
	b8 = m.Env.PyObject_GetAttr(m, e, aR)
	a = m.M
	l = b8
	goto an
}
func Fn5154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bs, b, bt, J, K, Y, bu, bv, n, F, bw, bx, by, G, Z int32
	var L, aa, bz, N, bA, u, ab, H, bB, bC, bD, ac, ad, ae, bE, bF int32
	var bG, af, e, ag, bH, O, bI, v, ah, ai, bJ, bK, bL, aj, g, bM int32
	var bN, P, Q, ak, al, am, an, r, w, ao, ap, x, aq, ar, as, at int32
	var bO, bP, R, S, au, av, aw, ax, ay, y, s, az, o, aA, aB, aC int32
	var aD, aE, aF, bQ, aG, bR, aH, bS, bT, f, aI, aJ, T, bU, bV, t int32
	var aK, U, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, c, aU, aV, bW int32
	var bX, bY, bZ, aW, aX, aY, aZ, b0, b1, b2, b3, b4, a0, a1, a2, a3 int32
	var a4, b5, a5, b6, a6, b7, b8, d, b9, z, ca, cb, V, cc, cd, ce int32
	var a7, i, cf, cg, ch, ci, cj, W, a8, a9, ck, A, ba, bb, bc, bd int32
	var be, bf, bg, bh, B, C, D, bi, bj, p, q, bk, j, k, bl, bm int32
	var bn, bo, l, I, bp, bq, br, E int32
	var cl int64
	_, _, _ = by, bD, b4
	X = 0
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == X {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 55835
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124398, b+16)
	a = m.M
b:
	br = m.G1
	Fn5002(m, br+55804, 743, br+1555)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		E = l
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		E = l
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	E = l
	goto f
c:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		l = j
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		l = j
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
a:
	bk = m.G1
	Fn5002(m, bk+55804, q, bk+1555)
	a = m.M
	j = 0
	k = p
	goto c
i:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		p = B
		q = D
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		p = B
		q = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = B
	q = D
	goto a
s:
	if a4 == 0 {
		goto t
	}
	b5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[99])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a6 == 0 {
		goto K
	}
	b7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	d = b7
L:
	if d != 0 {
		goto M
	}
	p = c
	q = 757
	goto a
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	a2 = m.G1
	Fn5002(m, a2+55804, 756, a2+1555)
	a = m.M
	a3 = 0
	j = a3
	k = a3
	goto c
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+36289, b)
	a = m.M
	goto u
d:
	aZ = m.G1
	Fn5002(m, aZ+55804, 755, aZ+1555)
	a = m.M
	l = 0
	goto e
j:
	ag = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	bI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, O, bI)
	a = m.M
	if v == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		g = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	g = v
w:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G12
	if bM == bN {
		goto P
	}
	r = 0
	w = g
	ao = b + 76
	ap = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	x = Fn4996(m, w, ao, ap)
	a = m.M
	if r == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = m.G12
	if bO == bP {
		goto R
	}
	ay = b + 76
	y = e
	s = 0
	az = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	o = Fn4996(m, y, ay, az)
	a = m.M
	if s == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if o == 0 {
		goto d
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[100])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto T
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, o, aG)
	a = m.M
	f = bS
U:
	aI = 756
	if f != 0 {
		goto V
	}
	p = 0
	q = aI
	goto a
W:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto X
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ae, bF)
	a = m.M
	if bG == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	af = Fn5005(m, N)
	a = m.M
	if af == 0 {
		goto d
	}
	e = af
	goto j
Y:
	if n == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	aa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, N, bA)
	a = m.M
	if u == 0 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	e = u
	goto j
p:
	if l2 != 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	L = G
	goto n
q:
	bu = m.G1
	bv = Fn5104(m, l3, l1+l2<<2, b+72, b+68, l2, J, bu+55835)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bv < 0 {
		goto Y
	}
	if l2 != 0 {
		L = n
		goto n
	}
	if n != 0 {
		L = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 55835
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+124398, b+48)
	a = m.M
	goto b
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto q
l:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
O:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ab
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ai, bK)
	a = m.M
	if bL == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aj = Fn5005(m, O)
	a = m.M
	if aj == 0 {
		goto l
	}
	g = aj
	goto w
P:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ac:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto A
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	r = Q
	w = P
	ao = b + 72
	ap = 2
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ay = b + 72
	y = R
	s = S
	az = 2
	goto S
T:
	bT = m.Env.PyObject_GetAttr(m, o, aG)
	a = m.M
	f = bT
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ag:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bV, b+72, int32(-2147483647), T)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto o
	}
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		aM = U
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if t == 0 {
		p = T
		q = aI
		goto a
	}
	h = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if h == 0 {
		B = 0
		C = t
		D = 756
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if aR == 0 {
		goto N
	}
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		c = aS
		goto ai
	}
	aT = Fn5150(m)
	a = m.M
	if aT == 0 {
		goto u
	}
	c = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bW = m.G18
	if c == bW {
		goto E
	}
	bX = m.G17
	if c == bX {
		goto E
	}
	bY = m.G5
	if c != bY {
		goto aj
	}
E:
	bZ = m.G18
	a4 = base.B2i32(c == bZ)
	goto s
aj:
	aW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aW {
		a4 = aW
		goto s
	}
	p = c
	q = 757
	goto a
t:
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		j = bf
		k = c
		goto c
	}
	bh = m.G17
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	j = bh
	k = c
	goto c
K:
	b8 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	d = b8
	goto L
M:
	b9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[102])))
	ca = m.G5
	if z != ca {
		goto ak
	}
	cb = m.G5
	if d != cb {
		goto g
	}
	A = 1
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if A == 0 {
		goto t
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		j = bc
		k = c
		goto c
	}
	be = m.G18
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	j = be
	k = c
	goto c
al:
	ck = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(ck != 0)
	goto h
g:
	a7 = 757
	i = m.Env.PyObject_RichCompare(m, d, z, int32(2))
	a = m.M
	if i == 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	cf = m.G18
	if i == cf {
		goto G
	}
	cg = m.G17
	if i == cg {
		goto G
	}
	ch = m.G5
	if i != ch {
		goto am
	}
G:
	ci = m.G18
	W = base.B2i32(i == ci)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if W < 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	A = W
	goto h
ak:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G10
	if V == cc {
		goto g
	}
	cd = m.G26
	if V != cd {
		goto ao
	}
	if d != z {
		goto g
	}
	A = 1
	goto h
ao:
	ce = m.G27
	if V != ce {
		goto g
	}
	if d != z {
		goto al
	}
	A = 1
	goto h
am:
	cj = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	W = cj
	goto an
}
func Fn5156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bs, b, bt, J, K, Y, bu, bv, n, F, bw, bx, by, G, Z int32
	var L, aa, bz, N, bA, u, ab, H, bB, bC, bD, ac, ad, ae, bE, bF int32
	var bG, af, e, ag, bH, O, bI, v, ah, ai, bJ, bK, bL, aj, g, bM int32
	var bN, P, Q, ak, al, am, an, r, w, ao, ap, x, aq, ar, as, at int32
	var bO, bP, R, S, au, av, aw, ax, ay, y, s, az, o, aA, aB, aC int32
	var aD, aE, aF, bQ, aG, bR, aH, bS, bT, f, aI, aJ, T, bU, bV, t int32
	var aK, U, aL, aM, aN, h, aO, aP, aQ, aR, aS, aT, c, aU, aV, bW int32
	var bX, bY, bZ, aW, aX, aY, aZ, b0, b1, b2, b3, b4, a0, a1, a2, a3 int32
	var a4, b5, a5, b6, a6, b7, b8, d, b9, z, ca, cb, V, cc, cd, ce int32
	var a7, i, cf, cg, ch, ci, cj, W, a8, a9, ck, A, ba, bb, bc, bd int32
	var be, bf, bg, bh, B, C, D, bi, bj, p, q, bk, j, k, bl, bm int32
	var bn, bo, l, I, bp, bq, br, E int32
	var cl int64
	_, _, _ = by, bD, b4
	X = 0
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	bt = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	if l3 == X {
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto b
	}
	if J == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 55779
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 124857
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124398, b+16)
	a = m.M
b:
	br = m.G1
	Fn5002(m, br+55748, 778, br+1555)
	a = m.M
	E = 0
f:
	m.G0 = b + 80
	return E
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		E = l
		goto f
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		E = l
		goto f
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		E = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	E = l
	goto f
c:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto r
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	if k == 0 {
		l = j
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bn {
		l = j
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bo
	if bo != 0 {
		l = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = j
	goto e
a:
	bk = m.G1
	Fn5002(m, bk+55748, q, bk+1555)
	a = m.M
	j = 0
	k = p
	goto c
i:
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		p = B
		q = D
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		p = B
		q = D
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	p = B
	q = D
	goto a
s:
	if a4 == 0 {
		goto t
	}
	b5 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[99])))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if a6 == 0 {
		goto K
	}
	b7 = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, c, a5)
	a = m.M
	d = b7
L:
	if d != 0 {
		goto M
	}
	p = c
	q = 781
	goto a
u:
	a0 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	a2 = m.G1
	Fn5002(m, a2+55748, 780, a2+1555)
	a = m.M
	a3 = 0
	j = a3
	k = a3
	goto c
N:
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+36289, b)
	a = m.M
	goto u
d:
	aZ = m.G1
	Fn5002(m, aZ+55748, 779, aZ+1555)
	a = m.M
	l = 0
	goto e
j:
	ag = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[98])))
	bI = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, O, bI)
	a = m.M
	if v == 0 {
		goto O
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		g = v
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	g = v
w:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G12
	if bM == bN {
		goto P
	}
	r = 0
	w = g
	ao = b + 76
	ap = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	x = Fn4996(m, w, ao, ap)
	a = m.M
	if r == 0 {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
x:
	if x == 0 {
		goto l
	}
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bP = m.G12
	if bO == bP {
		goto R
	}
	ay = b + 76
	y = e
	s = 0
	az = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	o = Fn4996(m, y, ay, az)
	a = m.M
	if s == 0 {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	if o == 0 {
		goto d
	}
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[100])))
	bR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aH == 0 {
		goto T
	}
	bS = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, o, aG)
	a = m.M
	f = bS
U:
	aI = 780
	if f != 0 {
		goto V
	}
	p = 0
	q = aI
	goto a
W:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto X
	}
	bE = m.G22
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ae, bF)
	a = m.M
	if bG == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	af = Fn5005(m, N)
	a = m.M
	if af == 0 {
		goto d
	}
	e = af
	goto j
Y:
	if n == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	aa = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[96])))
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[97])))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, N, bA)
	a = m.M
	if u == 0 {
		goto W
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		e = u
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ab + 1
	e = u
	goto j
p:
	if l2 != 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	L = G
	goto n
q:
	bu = m.G1
	bv = Fn5104(m, l3, l1+l2<<2, b+72, b+68, l2, J, bu+55779)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bv < 0 {
		goto Y
	}
	if l2 != 0 {
		L = n
		goto n
	}
	if n != 0 {
		L = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 55779
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 124857
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+124398, b+48)
	a = m.M
	goto b
I:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto q
l:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
O:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ab
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, ai, bK)
	a = m.M
	if bL == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aj = Fn5005(m, O)
	a = m.M
	if aj == 0 {
		goto l
	}
	g = aj
	goto w
P:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
ac:
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
ad:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto A
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	r = Q
	w = P
	ao = b + 72
	ap = 2
	goto Q
R:
	R = *(*int32)(unsafe.Add(a, uint32(e)+8))
	S = *(*int32)(unsafe.Add(a, uint32(e)+12))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
af:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	ay = b + 72
	y = R
	s = S
	az = 2
	goto S
T:
	bT = m.Env.PyObject_GetAttr(m, o, aG)
	a = m.M
	f = bT
	goto U
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ag:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	t = m.Env.PyObject_VectorcallMethod(m, bV, b+72, int32(-2147483647), T)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto o
	}
	U = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
		aM = U
		goto ah
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto o
	}
	aM = aL
ah:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if t == 0 {
		p = T
		q = aI
		goto a
	}
	h = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if h == 0 {
		B = 0
		C = t
		D = 780
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+112))
	if aR == 0 {
		goto N
	}
	aS = m.T0[aR].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		c = aS
		goto ai
	}
	aT = Fn5150(m)
	a = m.M
	if aT == 0 {
		goto u
	}
	c = aT
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bW = m.G18
	if c == bW {
		goto E
	}
	bX = m.G17
	if c == bX {
		goto E
	}
	bY = m.G5
	if c != bY {
		goto aj
	}
E:
	bZ = m.G18
	a4 = base.B2i32(c == bZ)
	goto s
aj:
	aW = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aW {
		a4 = aW
		goto s
	}
	p = c
	q = 781
	goto a
t:
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		j = bf
		k = c
		goto c
	}
	bh = m.G17
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	j = bh
	k = c
	goto c
K:
	b8 = m.Env.PyObject_GetAttr(m, c, a5)
	a = m.M
	d = b8
	goto L
M:
	b9 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[103])))
	ca = m.G5
	if z != ca {
		goto ak
	}
	cb = m.G5
	if d != cb {
		goto g
	}
	A = 1
h:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	if A == 0 {
		goto t
	}
	bc = m.G18
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		j = bc
		k = c
		goto c
	}
	be = m.G18
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	j = be
	k = c
	goto c
al:
	ck = m.Env.PyUnicode_Equal(m, d, z)
	a = m.M
	A = base.B2i32(ck != 0)
	goto h
g:
	a7 = 781
	i = m.Env.PyObject_RichCompare(m, d, z, int32(2))
	a = m.M
	if i == 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	cf = m.G18
	if i == cf {
		goto G
	}
	cg = m.G17
	if i == cg {
		goto G
	}
	ch = m.G5
	if i != ch {
		goto am
	}
G:
	ci = m.G18
	W = base.B2i32(i == ci)
an:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a8 {
		goto H
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
H:
	if W < 0 {
		B = c
		C = d
		D = a7
		goto i
	}
	A = W
	goto h
ak:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G10
	if V == cc {
		goto g
	}
	cd = m.G26
	if V != cd {
		goto ao
	}
	if d != z {
		goto g
	}
	A = 1
	goto h
ao:
	ce = m.G27
	if V != ce {
		goto g
	}
	if d != z {
		goto al
	}
	A = 1
	goto h
am:
	cj = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	W = cj
	goto an
}
func Fn6029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bx, b, ak, by, z, al, P, am, Q, an, bz, bA, R, ao, S, ap int32
	var A, bB, bC, bD, bE, bF, aq, T, U, ar, bG, as, at, V, j, k int32
	var bH, bI, bJ, bK, au, av, l, aw, bL, bM, f, ax, ay, bN, bO, bP int32
	var bQ, az, aA, aB, aC, aD, bR, W, bS, r, aE, aF, bT, bU, bV, aG int32
	var n, aH, bW, X, bX, s, aI, aJ, bY, bZ, b0, aK, aL, aM, aN, b1 int32
	var b2, h, b3, b4, Y, Z, aO, aP, aQ, aR, t, aS, aa, aT, e, aU int32
	var aV, ab, b5, aW, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, B int32
	var C, ac, u, aX, o, D, aY, aZ, ad, a0, a1, a2, a3, g, a4, ch int32
	var ci, cj, a5, v, a6, a7, ck, cl, w, a8, a9, ba, ae, bb, bc, bd int32
	var E, F, af, be, bf, ag, bg, G, H, I, bh, bi, ah, ai, aj, c int32
	var d, bj, p, q, bk, bl, bm, bn, i, J, bo, bp, K, bq, br, x int32
	var L, cm, cn, co, N, bs, bt, O, bu, bv, bw, y int32
	var cp int64
	_, _ = bD, co
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ak = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = by
	cp = *(*int64)(unsafe.Add(a, uint32(ak)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	if l3 == 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto l
	}
	al = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto m
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27538
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, A+124398, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if O == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bw = m.G1
	Fn5680(m, bw+4503, 1135, bw+3791)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 4554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27538
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, L+124398, b+32)
	a = m.M
	goto c
J:
	x = j + 2
	goto b
K:
	x = j + 3
	goto b
f:
	av = *(*int32)(unsafe.Add(a, uint32(b)+68))
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aw + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	f = m.Env.PyObject_VectorcallMethod(m, bM, b+80, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto n
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if f == 0 {
		goto M
	}
	bN = m.G18
	if f == bN {
		goto o
	}
	bO = m.G17
	if f == bO {
		goto o
	}
	bP = m.G5
	if f != bP {
		goto N
	}
o:
	bQ = m.G18
	aC = base.B2i32(f == bQ)
O:
	if aC != 0 {
		goto P
	}
	aD = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[107])))
	W = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[108])))
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bR, W, bS)
	a = m.M
	if r == 0 {
		goto Q
	}
	aE = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aE {
		n = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aE + 1
	n = r
p:
	aH = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[107])))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	bX = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bW, X, bX)
	a = m.M
	if s == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		E = s
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	E = s
q:
	F = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if F == 0 {
		af = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = n
	p = F
	q = 0
s:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto t
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if q == 0 {
		i = p
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bm {
		i = p
		goto g
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bn
	if bn != 0 {
		i = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	i = p
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		goto i
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		y = i
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bq {
		y = i
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = br
	if br != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = i
	goto e
u:
	aq = (2 - l2) & 3
	if aq == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 64 + l2<<2
	ar = aq
T:
	bG = *(*int32)(unsafe.Add(a, uint32(U)))
	if bG == 0 {
		x = T
		goto b
	}
	as = T + 1
	at = ar + -1
	if at != 0 {
		T = as
		U = U + 4
		ar = at
		goto T
	}
	V = as
S:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = V
	k = b + 64 + V<<2
U:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bH == 0 {
		x = j
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bI != 0 {
		goto V
	}
	x = j + 1
	goto b
G:
	bE = m.G1
	bF = Fn5882(m, l3, al, b+80, b+64, l2, z, bE+4554)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto u
l:
	if l2 != 2 {
		goto I
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	goto f
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	bz = m.G1
	bA = Fn5882(m, l3, al, b+80, b+64, l2, z, bz+4554)
	a = m.M
	if bA < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto m
V:
	bJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bJ == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bK == 0 {
		goto K
	}
	au = j + 4
	if au != 2 {
		j = au
		k = k + 16
		goto U
	}
	goto f
a:
	bj = m.G1
	Fn5680(m, bj+4503, d, bj+3791)
	a = m.M
	p = 0
	q = c
	goto s
M:
	aB = m.G1
	Fn5680(m, aB+4503, 1136, aB+3791)
	a = m.M
	i = 0
	goto g
N:
	az = 0
	aA = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if az <= aA {
		aC = aA
		goto O
	}
	c = az
	d = 1137
	goto a
v:
	c = 0
	d = 1138
	goto a
j:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	c = ai
	d = aj
	goto a
w:
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		c = H
		d = I
		goto a
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		c = H
		d = I
		goto a
	}
	ah = G
	ai = H
	aj = I
	goto j
r:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto x
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	ag = 0
	bg = 1138
	if af == ag {
		c = ag
		d = bg
		goto a
	}
	G = af
	H = ag
	I = bg
	goto w
y:
	af = 0
	goto r
P:
	aL = 0
	aM = m.Env.PyObject_Size(m, f)
	a = m.M
	if aM != -1 {
		goto aa
	}
	c = aL
	d = 1139
	goto a
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto ab
	}
	bT = m.G22
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aF, bU)
	a = m.M
	if bV == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aG = Fn5683(m, W)
	a = m.M
	if aG == 0 {
		goto v
	}
	n = aG
	goto p
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ac
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aJ, bZ)
	a = m.M
	if b0 == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aK = Fn5683(m, X)
	a = m.M
	if aK != 0 {
		E = aK
		goto q
	}
	goto y
aa:
	if 1 < aM {
		goto ad
	}
	aN = 1140
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[109])))
	h = Fn5661(m, b2)
	a = m.M
	if h == 0 {
		c = aL
		d = aN
		goto a
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b4 = m.G12
	if b3 == b4 {
		goto ae
	}
	t = h
	aS = b + 84
	aa = 0
	aT = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aa
	e = Fn5667(m, t, aS, aT)
	a = m.M
	Fn5630(m, aa)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto z
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if e != 0 {
		goto ag
	}
	c = 0
	d = aN
	goto a
k:
	a4 = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	v = Fn5891(m, b+80, 3, cj+39, a5<<25>>31+int32(uint32(a5)>>2)&7)
	a = m.M
	if v != 0 {
		goto ah
	}
	G = g
	H = e
	I = 1141
	goto w
ad:
	C = 0
	ac = 1142
	u = Fn5877(m, f, C, C)
	a = m.M
	if u == C {
		c = C
		d = ac
		goto a
	}
	aX = 0
	o = Fn5877(m, f, 1, aX)
	a = m.M
	if o == aX {
		goto A
	}
	D = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if D == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = u
	p = D
	q = 0
	goto s
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ai:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
aj:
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
	t = Y
	aS = b + 80
	aa = Z
	aT = 2
	goto af
ag:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G27
	if ab != b5 {
		goto ak
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		g = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aW + 1
	g = e
	goto k
ak:
	b6 = m.G26
	if ab != b6 {
		goto al
	}
	b7 = m.G26
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = b9
C:
	if B != 0 {
		g = B
		goto k
	}
	c = e
	d = 1141
	goto a
al:
	ca = m.G10
	if ab == ca {
		cb = m.G10
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = cd
		goto C
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[112])))
	cg = m.Env.PyObject_Format(m, e, cf)
	a = m.M
	B = cg
	goto C
A:
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto D
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
D:
	ad = 0
	if o == ad {
		c = ad
		d = ac
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a0 {
		c = ad
		d = ac
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a1
	a2 = 0
	a3 = 1142
	if a1 != 0 {
		c = a2
		d = a3
		goto a
	}
	ah = o
	ai = a2
	aj = a3
	goto j
ah:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	ck = m.G15
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	w = Fn5667(m, cl, b+76, -2147483647)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto F
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	ba = 1141
	if w == 0 {
		c = e
		d = ba
		goto a
	}
	ae = 0
	Fn5715(m, w, ae, ae, ae)
	a = m.M
	bb = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bb {
		c = e
		d = ba
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bc
	bd = 1141
	if bc == 0 {
		ah = w
		ai = e
		aj = bd
		goto j
	}
	c = e
	d = bd
	goto a
}
func Fn6059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ax, bQ, b, bR, L, ay, ab, az, bS, bT, bU, bV, bW, N, bX, bY int32
	var bZ, ac, aA, ad, b0, b1, aB, b2, q, aC, O, b3, b4, b5, b6, b7 int32
	var e, aD, w, aE, aF, c, ae, P, x, b8, b9, ca, cb, af, j, cc int32
	var aG, cd, ce, cf, aH, aI, aJ, cg, ag, ch, y, aK, aL, ci, cj, ck int32
	var aM, f, cl, aN, cm, aO, cn, co, d, aP, aQ, aR, aS, cp, ah, cq int32
	var z, aT, aU, cr, cs, ct, aV, g, cu, aW, cv, aX, cw, cx, h, aY int32
	var aZ, a0, cy, cz, ai, aj, a1, a2, a3, a4, a5, A, r, a6, a7, s int32
	var a8, a9, ba, bb, cA, cB, ak, al, bc, bd, be, bf, t, bg, k, bh int32
	var cC, l, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, am, bs, bt, bu int32
	var an, bv, u, Q, R, S, bw, bx, ao, ap, aq, ar, as, T, U, V int32
	var W, X, by, bz, B, C, n, D, bA, bB, at, au, av, E, F, Y int32
	var G, bC, bD, bE, bF, v, H, bG, aw, I, J, bH, bI, o, p, bJ int32
	var bK, i, Z, bL, bM, aa, bN, bO, bP, K int32
	var cD int64
	_, _ = bZ, b5
	ax = 0
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	bR = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bR)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ax {
		goto m
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto m
	}
	ay = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = O + 78961
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = O + 124857
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, O+124398, b)
	a = m.M
a:
	bP = m.G1
	Fn5680(m, bP+78910, 1843, bP+3791)
	a = m.M
	K = 0
c:
	m.G0 = b + 80
	return K
n:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aa == 0 {
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bN {
		goto a
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bO
	if bO != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	goto a
b:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		K = i
		goto c
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bL {
		K = i
		goto c
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bM
	if bM != 0 {
		K = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	K = i
	goto c
K:
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[114])))
	e = Fn5660(m, q, b7)
	a = m.M
	if e != 0 {
		goto L
	}
	aD = 0
	u = q
	Q = aD
	R = aD
	S = 1845
e:
	bw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ao = 0
	ap = Q
	aq = 0
	ar = R
	as = S
M:
	if ap == 0 {
		B = ao
		C = aq
		n = ar
		D = as
		goto f
	}
	T = ao
	U = ap
	V = aq
	W = ar
	X = as
N:
	by = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < by {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bz
	if bz != 0 {
		B = T
		C = V
		n = W
		D = X
		goto f
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	B = T
	C = V
	n = W
	D = X
f:
	if n == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	if C == 0 {
		v = B
		H = D
		goto d
	}
	at = B
	au = C
	av = D
p:
	E = at
	F = 0
	Y = au
	G = av
O:
	bC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bC {
		goto q
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bD
	if bD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
q:
	if F == 0 {
		v = E
		H = G
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bE {
		v = E
		H = G
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bF
	if bF != 0 {
		v = E
		H = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = E
	H = G
d:
	bG = m.G1
	Fn5680(m, bG+78910, H, bG+3791)
	a = m.M
	aw = 0
	if e == aw {
		o = v
		p = aw
		goto h
	}
	I = v
	J = aw
r:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bH {
		o = I
		p = J
		goto h
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bI
	if bI != 0 {
		o = I
		p = J
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = I
	p = J
h:
	if o == 0 {
		i = p
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bJ {
		i = p
		goto b
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bK
	if bK != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	i = p
	goto b
i:
	ad = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[115])))
	aB = 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[116])))
	q = Fn5659(m, b1, b+64, aB, b2, aB)
	a = m.M
	if q != 0 {
		goto K
	}
	aC = m.G1
	Fn5680(m, aC+78910, 1845, aC+3791)
	a = m.M
	i = 0
	goto b
m:
	if l2 != 1 {
		goto J
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ac
	goto i
H:
	bU = m.G1
	bV = Fn5882(m, l3, ay, b+64, b+60, l2, L, bU+78961)
	a = m.M
	if bV < 0 {
		goto n
	}
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bW != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 78961
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 124857
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, N+124398, b+32)
	a = m.M
	goto a
I:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bS = m.G1
	bT = Fn5882(m, l3, ay, b+64, b+60, l2, L, bS+78961)
	a = m.M
	if 0 <= bT {
		goto i
	}
	goto n
L:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
	if w == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto R
	}
	an = 1847
t:
	bv = m.G1
	Fn5680(m, bv+78910, an, bv+3791)
	a = m.M
	I = c
	J = 0
	goto r
R:
	ae = 1847
	P = 0
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[117])))
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[118])))
	ca = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[107])))
	cb = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[119])))
	af = Fn5668(m, x+854968, P, b8, P, b9, ca, cb)
	a = m.M
	if af == 0 {
		u = c
		Q = 0
		R = P
		S = ae
		goto e
	}
	j = m.Env.PyList_New(m, int32(1))
	a = m.M
	if j == 0 {
		u = c
		Q = af
		R = P
		S = ae
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(cc))) = af
	aG = 0
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[120])))
	cf = m.Env.PyDict_SetItem(m, c, ce, j)
	a = m.M
	if !(aG <= cf) {
		u = c
		Q = aG
		R = j
		S = ae
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aH {
		goto u
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	aJ = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[107])))
	ag = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[121])))
	ch = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cg, ag, ch)
	a = m.M
	if y == 0 {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		f = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	f = y
v:
	cl = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[122])))
	cm = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cm)+72))
	if aO == 0 {
		goto T
	}
	cn = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, f, aN)
	a = m.M
	d = cn
U:
	if d != 0 {
		goto V
	}
	aP = 0
	T = c
	U = f
	V = aP
	W = aP
	X = 1848
	goto N
S:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto w
	}
	ci = m.G22
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_GivenExceptionMatches(m, aL, cj)
	a = m.M
	if ck != 0 {
		goto W
	}
	an = 1848
	goto t
w:
	aM = Fn5683(m, ag)
	a = m.M
	if aM != 0 {
		f = aM
		goto v
	}
	an = 1848
	goto t
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
T:
	co = m.Env.PyObject_GetAttr(m, f, aN)
	a = m.M
	d = co
	goto U
V:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto x
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aS = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[107])))
	ah = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[121])))
	cq = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, cp, ah, cq)
	a = m.M
	if z == 0 {
		goto X
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		g = z
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aT + 1
	g = z
y:
	cu = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cu)+uint32(_consts[123])))
	cv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cv)+72))
	if aX == 0 {
		goto Y
	}
	cw = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, g, aW)
	a = m.M
	h = cw
Z:
	aY = 1850
	if h == 0 {
		E = c
		F = g
		Y = d
		G = aY
		goto O
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	cy = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cz = m.G12
	if cy == cz {
		goto aa
	}
	a5 = b + 68
	A = h
	r = 0
	a6 = -2147483648
ab:
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a7
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	s = Fn5667(m, A, a5, a6)
	a = m.M
	if r == a7 {
		goto k
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		goto k
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto A
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
A:
	if s == 0 {
		at = c
		au = d
		av = aY
		goto p
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cB = m.G12
	if cA == cB {
		goto ac
	}
	t = d
	bg = b + 64 | 4
	k = 0
	bh = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	cC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cC)+uint32(_consts[124])))
	if l == 0 {
		bs = s
		bt = t
		bu = k
		goto ae
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bi + 1
af:
	bj = m.Env.PyObject_Vectorcall(m, t, bg, bh, l)
	a = m.M
	if k == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bn
	if bn != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto C
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto D
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	if bj != 0 {
		I = c
		J = bj
		goto r
	}
	am = 0
	bs = am
	bt = am
	bu = am
ae:
	ao = c
	ap = bs
	aq = bt
	ar = bu
	as = 1848
	goto M
E:
	at = c
	au = d
	av = 1850
	goto p
X:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto ag
	}
	cr = m.G22
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_GivenExceptionMatches(m, aU, cs)
	a = m.M
	if ct == 0 {
		goto E
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aV = Fn5683(m, ah)
	a = m.M
	if aV == 0 {
		goto E
	}
	g = aV
	goto y
Y:
	cx = m.Env.PyObject_GetAttr(m, g, aW)
	a = m.M
	h = cx
	goto Z
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a1 + 1
ah:
	a2 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a2 + 1
ai:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto F
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	a5 = b + 64
	A = ai
	r = aj
	a6 = 1
	goto ab
ac:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	al = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bc {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bc + 1
aj:
	bd = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bd {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = bd + 1
ak:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		goto G
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
G:
	t = ak
	bg = b + 64
	k = al
	bh = 2
	goto ad
}
func Fn6829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, bw, b, q, bx, by, af, L, bz, bA, bB, bC, ag, N, bD, ah int32
	var bE, bF, g, O, bG, bH, y, ai, D, aj, bI, ak, bJ, bK, bL, P int32
	var E, al, am, an, ao, bM, ap, Q, bN, aq, bO, bP, l, u, bQ, ar int32
	var bR, as, bS, bT, j, at, au, bU, av, bV, aw, bW, bX, R, ax, bY int32
	var bZ, b0, b1, S, ay, F, az, aA, aB, aC, b2, aD, b3, G, aE, aF int32
	var b4, r, aG, b5, aH, T, b6, aI, b7, b8, h, aJ, b9, aK, U, ca int32
	var aL, cb, cc, i, aM, H, cd, ce, aN, cf, aO, cg, ch, ci, cj, v int32
	var aP, aQ, aR, aS, ck, aT, V, cl, aU, cm, cn, n, w, co, aV, cp int32
	var aW, cq, cr, k, aX, aY, cs, aZ, ct, a0, cu, cv, W, a1, cw, cx int32
	var cy, cz, X, a2, I, a3, a4, a5, a6, a7, a8, a9, cA, cB, ba, cC int32
	var bb, cD, cE, cF, bc, cG, z, bd, be, bf, bg, cH, bh, Y, cI, bi int32
	var cJ, cK, o, Z, cL, bj, cM, bk, cN, cO, s, bl, bm, cP, cQ, J int32
	var bn, bo, bp, bq, cR, cS, cT, cU, cV, cW, t, br, bs, bt, aa, ab int32
	var ac, cX, cY, cZ, c0, x, c1, c2, bu, A, B, C, c, d, e, f int32
	var ad, c3, bv, K, ae int32
	p = 0
	bw = m.G0
	b = bw - 32
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto A
	case 1:
		goto B
	default:
		ae = p
	}
f:
	m.G0 = b + 32
	return ae
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6739(m, l0)
	a = m.M
	ae = K
	goto f
a:
	Fn6709(m, e)
	a = m.M
	Fn6709(m, d)
	a = m.M
	ad = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if c3 == ad {
		K = ad
		goto c
	}
	bv = m.G1
	Fn6834(m)
	a = m.M
	Fn6727(m, bv+53934, f, bv+2011)
	a = m.M
	K = ad
	goto c
b:
	c = A
	d = 0
	e = B
	f = C
	goto a
g:
	A = l1
	B = 0
	C = bu
	goto b
B:
	if l2 != 0 {
		goto C
	}
	r = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	Fn6830(m, r, b+8, b+4, b)
	a = m.M
	Fn6812(m, r, b+20, b+16, b+12)
	a = m.M
	b5 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[125])))
	T = *(*int32)(unsafe.Add(a, uint32(q)+8))
	b6 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aI == aG {
		goto D
	}
	b7 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, T, aH)
	a = m.M
	h = b7
E:
	aJ = 299
	if h != 0 {
		goto F
	}
	br = aJ
G:
	bs = 0
	bt = br
H:
	aa = 0
	ab = bs
	ac = bt
h:
	cX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6811(m, r, cX, cY, cZ)
	a = m.M
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn6709(m, c0)
	a = m.M
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn6709(m, c1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	c2 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6709(m, c2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	c = r
	d = aa
	e = ab
	f = ac
	goto a
A:
	by = m.G5
	if l2 == by {
		goto I
	}
	af = 290
	L = 0
	if l2 == L {
		A = l1
		B = L
		C = af
		goto b
	}
	bz = m.G1
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+36494)
	a = m.M
	A = l1
	B = L
	C = af
	goto b
I:
	bC = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[125])))
	N = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ah == 0 {
		goto J
	}
	bE = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, N, ag)
	a = m.M
	g = bE
K:
	O = 293
	if g == 0 {
		bu = O
		goto g
	}
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bH = m.G14
	y = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if bG != bH {
		goto L
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+16))
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ai <= D {
		goto i
	}
	if D <= ai>>1 {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = D + 1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(bI+D<<2))) = y
d:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto j
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	bM = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[127])))
	Q = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bN = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aq == 0 {
		goto N
	}
	bO = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, Q, ap)
	a = m.M
	l = bO
O:
	u = 295
	if l == 0 {
		bu = u
		goto g
	}
	bQ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[128])))
	bR = *(*int32)(unsafe.Add(a, uint32(l)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if as == 0 {
		goto P
	}
	bS = m.T0[as].(func(*base.Module, int32, int32) int32)(m, l, ar)
	a = m.M
	j = bS
Q:
	if j == 0 {
		A = l1
		B = l
		C = u
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto k
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bU = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[129])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+64))
	if aw == 0 {
		goto R
	}
	bW = m.G1
	bX = m.Env.Py_EnterRecursiveCall(m, bW+12755)
	a = m.M
	if bX == 0 {
		goto S
	}
	c = l1
	d = j
	e = 0
	f = u
	goto a
J:
	bF = m.Env.PyObject_GetAttr(m, N, ag)
	a = m.M
	g = bF
	goto K
L:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	P = 0
	E = m.Env.PyObject_VectorcallMethod(m, bL, b+24, int32(-2147483646), P)
	a = m.M
	if E == P {
		c = l1
		d = P
		e = g
		f = O
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < al {
		goto d
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = am
	if am != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
i:
	ak = 0
	bJ = m.Env.PyList_Append(m, g, y)
	a = m.M
	if ak <= bJ {
		goto d
	}
	c = l1
	d = ak
	e = g
	f = O
	goto a
N:
	bP = m.Env.PyObject_GetAttr(m, Q, ap)
	a = m.M
	l = bP
	goto O
P:
	bT = m.Env.PyObject_GetAttr(m, l, ar)
	a = m.M
	j = bT
	goto Q
l:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aB = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	b2 = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aD {
		goto T
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aD + 1
T:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	b4 = m.G5
	ae = b4
	goto f
R:
	S = 0
	ay = m.Env.PyObject_Call(m, j, av, S)
	a = m.M
	if ay == S {
		c = l1
		d = j
		e = S
		f = u
		goto a
	}
	F = ay
	goto l
S:
	R = 0
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, j, av, R)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		F = ax
		goto l
	}
	bY = m.Env.PyErr_Occurred(m)
	a = m.M
	if bY != 0 {
		c = l1
		d = j
		e = R
		f = u
		goto a
	}
	bZ = m.G1
	b0 = m.G20
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+51292)
	a = m.M
	c = l1
	d = j
	e = R
	f = u
	goto a
F:
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cB = m.G14
	if cA != cB {
		goto U
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if ba <= cC>>1 {
		goto V
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bb
	cD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cE = *(*int32)(unsafe.Add(a, uint32(cD+bb<<2)))
	bc = cE
W:
	z = bc
X:
	if z != 0 {
		goto Y
	}
	aa = h
	ab = 0
	ac = aJ
	goto h
C:
	b9 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[125])))
	U = *(*int32)(unsafe.Add(a, uint32(q)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(U)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aL == 0 {
		goto Z
	}
	cb = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, U, aK)
	a = m.M
	i = cb
aa:
	aM = 299
	H = 0
	if i != 0 {
		goto ab
	}
	c = l1
	d = H
	e = 0
	f = aM
	goto a
D:
	b8 = m.Env.PyObject_GetAttr(m, T, aH)
	a = m.M
	h = b8
	goto E
Z:
	cc = m.Env.PyObject_GetAttr(m, U, aK)
	a = m.M
	i = cc
	goto aa
ab:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ce = m.G14
	if cd != ce {
		goto ac
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cf = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if aN <= cf>>1 {
		goto ad
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aO
	cg = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(cg+aO<<2)))
	v = ch
o:
	if v == 0 {
		c = l1
		d = H
		e = i
		f = aM
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	ck = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[127])))
	V = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cl = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cl)+72))
	if aU == 0 {
		goto ae
	}
	cm = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, V, aT)
	a = m.M
	n = cm
af:
	w = 300
	if n != 0 {
		goto ag
	}
	c = l1
	d = H
	e = 0
	f = w
	goto a
ac:
	cj = Fn6832(m, i)
	a = m.M
	v = cj
	goto o
ad:
	ci = Fn6831(m, i)
	a = m.M
	v = ci
	goto o
ae:
	cn = m.Env.PyObject_GetAttr(m, V, aT)
	a = m.M
	n = cn
	goto af
ag:
	co = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[128])))
	cp = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(cp)+72))
	if aW == 0 {
		goto ah
	}
	cq = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, n, aV)
	a = m.M
	k = cq
ai:
	if k != 0 {
		goto aj
	}
	c = l1
	d = n
	e = 0
	f = w
	goto a
ah:
	cr = m.Env.PyObject_GetAttr(m, n, aV)
	a = m.M
	k = cr
	goto ai
aj:
	aX = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	cs = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[129])))
	ct = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	if a0 == 0 {
		goto ak
	}
	cu = m.G1
	cv = m.Env.Py_EnterRecursiveCall(m, cu+12755)
	a = m.M
	if cv != 0 {
		c = l1
		d = H
		e = k
		f = w
		goto a
	}
	W = 0
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, k, aZ, W)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		I = a1
		goto s
	}
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		c = l1
		d = W
		e = k
		f = w
		goto a
	}
	cx = m.G1
	cy = m.G20
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+51292)
	a = m.M
	c = l1
	d = W
	e = k
	f = w
	goto a
s:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto t
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	a5 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a5 {
		goto u
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a6
	if a6 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		K = a7
		goto c
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	K = a9
	goto c
ak:
	X = 0
	a2 = m.Env.PyObject_Call(m, k, aZ, X)
	a = m.M
	if a2 == X {
		c = l1
		d = X
		e = k
		f = w
		goto a
	}
	I = a2
	goto s
U:
	cG = Fn6832(m, h)
	a = m.M
	z = cG
	goto X
V:
	cF = Fn6831(m, h)
	a = m.M
	bc = cF
	goto W
Y:
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		goto v
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
w:
	cH = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(cH)+uint32(_consts[127])))
	Y = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(cI)+72))
	if bi == 0 {
		goto al
	}
	cJ = m.T0[bi].(func(*base.Module, int32, int32) int32)(m, Y, bh)
	a = m.M
	o = cJ
am:
	Z = 300
	if o == 0 {
		br = Z
		goto G
	}
	cL = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cL)+uint32(_consts[128])))
	cM = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cM)+72))
	if bk == 0 {
		goto an
	}
	cN = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, o, bj)
	a = m.M
	s = cN
ao:
	if s == 0 {
		bs = o
		bt = Z
		goto H
	}
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bl {
		goto x
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bm
	if bm != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	cP = m.G1
	cQ = *(*int32)(unsafe.Add(a, uint32(cP)+uint32(_consts[129])))
	J = Fn6761(m, s, cQ)
	a = m.M
	if J != 0 {
		goto ap
	}
	aa = s
	ab = 0
	ac = Z
	goto h
al:
	cK = m.Env.PyObject_GetAttr(m, Y, bh)
	a = m.M
	o = cK
	goto am
an:
	cO = m.Env.PyObject_GetAttr(m, o, bj)
	a = m.M
	s = cO
	goto ao
ap:
	bn = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bn {
		goto y
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bo
	if bo != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto z
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
z:
	cR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn6811(m, r, cR, cS, cT)
	a = m.M
	cU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn6751(m, r, cU, cV, cW)
	a = m.M
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	A = r
	B = t
	C = 297
	goto b
}
func Fn8985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bm, b, ab, bn, z, ac, K, ad, L, ae, bo, bp, N, af, O, ag int32
	var A, bq, br, bs, bt, bu, ah, P, Q, ai, bv, aj, ak, R, o, p int32
	var bw, bx, by, bz, al, bA, am, g, c, bB, an, bC, bD, f, S, bE int32
	var s, bF, bG, T, bH, bI, bJ, k, bK, bL, bM, bN, bO, U, ao, ap int32
	var aq, bP, t, ar, as, at, au, bQ, bR, d, av, aw, V, ax, ay, bS int32
	var bT, bU, bV, az, bW, W, aA, aB, aC, bX, bY, aD, aE, aF, l, aG int32
	var aH, bZ, b0, aI, b1, b2, b3, e, aJ, X, b4, aK, aL, b5, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, B, cg, Y, C, aM, h, aN, ch int32
	var ci, cj, aO, u, aP, aQ, ck, cl, aR, aS, aT, aU, aV, q, r, aW int32
	var aX, aY, aZ, a0, a1, a2, a3, v, w, a4, a5, a6, a7, a8, a9, i int32
	var j, ba, Z, aa, D, E, bb, bc, n, F, bd, be, G, bf, bg, x int32
	var H, cm, cn, co, I, bh, bi, J, bj, bk, bl, y int32
	var cp int64
	_, _ = bs, co
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	cp = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cp
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 80053
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27538
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+124398, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bl = m.G1
	Fn8736(m, bl+80013, 1284, bl+3760)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto d
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 80053
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27538
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, H+124398, b+32)
	a = m.M
	goto c
J:
	x = o + 2
	goto b
K:
	x = o + 3
	goto b
f:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[132])))
	g = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto L
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	f = bC
M:
	S = 1293
	if f != 0 {
		goto N
	}
	i = 0
	j = S
a:
	ba = m.G1
	Fn8736(m, ba+80013, j, ba+3760)
	a = m.M
	Z = i
	aa = 0
O:
	if Z == 0 {
		n = aa
		goto j
	}
	D = Z
	E = aa
P:
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		n = E
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		n = E
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		y = n
		goto e
	}
	bf = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bf {
		y = n
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bg
	if bg != 0 {
		y = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = n
	goto e
q:
	ah = (2 - l2) & 3
	if ah == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 56 + l2<<2
	ai = ah
R:
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bv == 0 {
		x = P
		goto b
	}
	aj = P + 1
	ak = ai + -1
	if ak != 0 {
		P = aj
		Q = Q + 4
		ai = ak
		goto R
	}
	R = aj
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
S:
	bw = *(*int32)(unsafe.Add(a, uint32(p)))
	if bw == 0 {
		x = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bx != 0 {
		goto T
	}
	x = o + 1
	goto b
G:
	bt = m.G1
	bu = Fn8873(m, l3, ac, b+80, b+56, l2, z, bt+80053)
	a = m.M
	if bu < 0 {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bo = m.G1
	bp = Fn8873(m, l3, ac, b+80, b+56, l2, z, bo+80053)
	a = m.M
	if bp < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto p
T:
	by = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if by == 0 {
		goto J
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bz == 0 {
		goto K
	}
	al = o + 4
	if al != 2 {
		o = al
		p = p + 16
		goto S
	}
	goto f
L:
	bD = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	f = bD
	goto M
N:
	bE = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[133])))
	bF = m.G5
	if s != bF {
		goto Y
	}
	bG = m.G5
	if f != bG {
		goto g
	}
	t = 1
h:
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if t != 0 {
		goto Z
	}
	l = 0
aa:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
ab:
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G16
	b0 = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[134])))
	if aH == bZ {
		goto ac
	}
	b1 = m.G35
	if aH != b1 {
		goto ad
	}
ac:
	b2 = Fn8894(m, g, aI)
	a = m.M
	e = b2
ae:
	aJ = 0
	if e != 0 {
		goto af
	}
	q = aJ
	r = 0
s:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto t
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if r == 0 {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	a0 = 1297
	if q == 0 {
		i = l
		j = a0
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		i = l
		j = a0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	a3 = 1297
	if a2 == 0 {
		a7 = q
		a8 = l
		a9 = a3
		goto u
	}
	i = l
	j = a3
	goto a
u:
	m.Env.X_Py_Dealloc(m, a7)
	a = m.M
	i = a8
	j = a9
	goto a
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		i = w
		j = S
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	a6 = 1293
	if a5 != 0 {
		i = w
		j = a6
		goto a
	}
	a7 = v
	a8 = w
	a9 = a6
	goto u
ag:
	bP = m.Env.PyUnicode_Equal(m, f, s)
	a = m.M
	t = base.B2i32(bP != 0)
	goto h
g:
	k = m.Env.PyObject_RichCompare(m, f, s, int32(2))
	a = m.M
	if k != 0 {
		goto ah
	}
	v = f
	w = 0
	goto m
Y:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bH = m.G10
	if T == bH {
		goto g
	}
	bI = m.G26
	if T != bI {
		goto ai
	}
	if f != s {
		goto g
	}
	t = 1
	goto h
ai:
	bJ = m.G27
	if T != bJ {
		goto g
	}
	if f != s {
		goto ag
	}
	t = 1
	goto h
ah:
	bK = m.G18
	if k == bK {
		goto v
	}
	bL = m.G17
	if k == bL {
		goto v
	}
	bM = m.G5
	if k != bM {
		goto aj
	}
v:
	bN = m.G18
	U = base.B2i32(k == bN)
ak:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto w
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aq = 0
	if U < aq {
		v = f
		w = aq
		goto m
	}
	t = U
	goto h
aj:
	bO = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	U = bO
	goto ak
Z:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
al:
	au = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bR, b+80, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto x
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if d == 0 {
		i = 0
		j = S
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		ay = V
		goto am
	}
	ax = V + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	ay = ax
am:
	bS = m.G18
	if d == bS {
		goto y
	}
	bT = m.G17
	if d == bT {
		goto y
	}
	bU = m.G5
	if d != bU {
		goto an
	}
y:
	bV = m.G18
	W = ay
	aA = base.B2i32(d != bV)
ao:
	if 1073741823 < W {
		goto z
	}
	aB = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if aA != 0 {
		l = d
		goto aa
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aC + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aD = m.Env.PyObject_VectorcallMethod(m, bY, b+80, int32(-2147483646), int32(0))
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto A
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if aD == 0 {
		goto aq
	}
	D = d
	E = aD
	goto P
an:
	az = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if !(0 <= az) {
		v = d
		w = d
		goto m
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)))
	W = bW
	aA = base.B2i32(az == 0)
	goto ao
aq:
	i = d
	j = 1294
	goto a
ad:
	b3 = m.Env.PyObject_GetItem(m, g, aI)
	a = m.M
	e = b3
	goto ae
af:
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b4 = m.G27
	if X != b4 {
		goto ar
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto as
	}
	h = e
n:
	aN = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = Fn8908(m, b+80, 3, cj+43, aO<<25>>31+int32(uint32(aO)>>2)&7)
	a = m.M
	if u != 0 {
		goto at
	}
	q = h
	r = 0
	goto s
B:
	if 1073741823 < Y {
		h = C
		goto n
	}
	aM = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		h = C
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = C
	goto n
ar:
	b5 = m.G26
	if X != b5 {
		goto au
	}
	b6 = m.G26
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+44))
	b8 = m.T0[b7].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	B = b8
C:
	if B == 0 {
		q = aJ
		r = e
		goto s
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	Y = cg
	C = B
	goto B
as:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	Y = aL
	C = e
	goto B
au:
	b9 = m.G10
	if X == b9 {
		ca = m.G10
		cb = *(*int32)(unsafe.Add(a, uint32(ca)+44))
		cc = m.T0[cb].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		B = cc
		goto C
	}
	cd = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[140])))
	cf = m.Env.PyObject_Format(m, e, ce)
	a = m.M
	B = cf
	goto C
at:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	aR = m.Env.PyObject_VectorcallMethod(m, cl, b+68, int32(-2147483645), int32(0))
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
F:
	if aR != 0 {
		Z = l
		aa = aR
		goto O
	}
	i = l
	j = 1296
	goto a
}
func Fn9768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bu, b, ab, w, ac, J, ad, K, ae, L, af, bv, bw, N, ag int32
	var O, ah, P, ai, x, bx, by, bz, bA, bB, aj, ak, Q, R, bC, S int32
	var T, j, k, bD, bE, bF, bG, al, am, bH, an, g, bI, y, bJ, d int32
	var ao, ap, bK, bL, bM, aq, ar, as, bN, bO, bP, at, e, bQ, au, bR int32
	var av, bS, bT, f, z, aw, ax, bU, bV, U, V, ay, az, aA, aB, l int32
	var q, aC, aD, r, aE, aF, aG, aH, bW, bX, W, X, aI, aJ, aK, aL int32
	var aM, s, n, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, h, bY, aX int32
	var bZ, aY, b0, b1, i, A, B, aZ, a0, a1, a2, b2, b3, Y, Z, a3 int32
	var a4, a5, a6, a7, o, t, a8, b4, a9, ba, bb, bc, bd, be, bf, c int32
	var bg, p, C, bh, bi, D, bj, bk, E, bl, bm, u, F, b5, b6, b7 int32
	var G, bn, bo, H, bp, bq, I, br, bs, bt, v int32
	var b8, b9 int64
	_, _ = bz, b7
	aa = 0
	bu = m.G0
	b = bu - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ab = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	if l3 == aa {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+124398, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	bt = m.G1
	Fn9626(m, bt+108432, 1526, bt+2429)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		goto d
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27538
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+124398, b+32)
	a = m.M
	goto c
J:
	u = k + 2
	goto b
K:
	u = k + 3
	goto b
L:
	u = l2 + R
	goto b
f:
	am = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+80))
	an = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[144])))
	y = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[145])))
	bJ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	d = m.Env.X_PyDict_GetItem_KnownHash(m, bI, y, bJ)
	a = m.M
	if bH != am {
		goto M
	}
	if d == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		h = d
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	h = d
q:
	bY = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aY == 0 {
		goto O
	}
	b0 = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, h, aX)
	a = m.M
	i = b0
P:
	if i != 0 {
		goto Q
	}
	A = h
	B = 1529
R:
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		c = B
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 == 0 {
		be = A
		bf = B
		goto r
	}
	c = B
a:
	bg = m.G1
	Fn9626(m, bg+108432, c, bg+2429)
	a = m.M
	p = 0
s:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		v = p
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		v = p
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		v = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = p
	goto e
t:
	aj = 3
	ak = l2 & aj
	if ak == aj {
		T = l2
		goto S
	}
	Q = b + 80 + l2<<2
	R = 0
T:
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bC == 0 {
		goto L
	}
	S = R + 1
	if ak^S != 3 {
		Q = Q + 4
		R = S
		goto T
	}
	T = l2 + S
S:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + T<<2
	k = T
U:
	bD = *(*int32)(unsafe.Add(a, uint32(j)))
	if bD == 0 {
		u = k
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bE != 0 {
		goto V
	}
	u = k + 1
	goto b
G:
	bA = m.G1
	bB = Fn9730(m, l3, ac, b+64, b+80, l2, w, bA+109564)
	a = m.M
	if bB < 0 {
		goto c
	}
	goto t
n:
	if l2 != 3 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bv = m.G1
	bw = Fn9730(m, l3, ac, b+64, b+80, l2, w, bv+109564)
	a = m.M
	if bw < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto t
p:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto o
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto p
V:
	bF = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bF == 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bG == 0 {
		goto K
	}
	al = k + 4
	if al != 3 {
		j = j + 16
		k = al
		goto U
	}
	goto f
r:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	c = bf
	goto a
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto u
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	if a2 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b3 = m.G12
	if b2 == b3 {
		goto ac
	}
	a7 = b + 68
	o = 0
	t = i
	a8 = -2147483647
ad:
	b4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	a9 = Fn9612(m, t, a7, a8)
	a = m.M
	if o == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bc {
		goto v
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bd
	if bd != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if a9 != 0 {
		p = a9
		goto s
	}
	c = 1529
	goto a
M:
	if d == 0 {
		goto ae
	}
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		e = d
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ar + 1
	e = d
w:
	bQ = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[146])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if av == 0 {
		goto af
	}
	bS = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	f = bS
ag:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto ah
	}
	if 1073741823 < z {
		goto x
	}
	aw = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ax + 1
ai:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bV = m.G12
	if bU == bV {
		goto aj
	}
	l = 0
	q = g
	aC = b + 68
	aD = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	r = Fn9612(m, q, aC, aD)
	a = m.M
	if l == 0 {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r != 0 {
		goto al
	}
	A = f
	B = 1531
	goto R
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto z
	}
	bK = m.G22
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ap, bL)
	a = m.M
	if bM != 0 {
		goto am
	}
	c = 1529
	goto a
z:
	aq = Fn9629(m, y)
	a = m.M
	if aq != 0 {
		h = aq
		goto q
	}
	c = 1529
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
ae:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto A
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, as, bO)
	a = m.M
	if bP != 0 {
		goto an
	}
	c = 1531
	goto a
A:
	at = Fn9629(m, y)
	a = m.M
	if at != 0 {
		e = at
		goto w
	}
	c = 1531
	goto a
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
af:
	bT = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	f = bT
	goto ag
ah:
	if z <= 1073741823 {
		goto ao
	}
	c = 1531
	goto a
aj:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ay {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ay + 1
ap:
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = az + 1
aq:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto B
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	l = V
	q = U
	aC = b + 64
	aD = 2
	goto ak
al:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G12
	if bW == bX {
		goto ar
	}
	aM = b + 68
	s = f
	n = 0
	aN = -2147483647
as:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aO = Fn9612(m, s, aM, aN)
	a = m.M
	if n == 0 {
		goto m
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto m
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	aT = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	if aO != 0 {
		p = aO
		goto s
	}
	c = 1531
	goto a
ar:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aI {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aI + 1
at:
	aJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ + 1
au:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto E
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	aM = b + 64
	s = W
	n = X
	aN = 2
	goto as
ao:
	aV = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	aW = 1531
	if aV != 0 {
		c = aW
		goto a
	}
	be = e
	bf = aW
	goto r
O:
	b1 = m.Env.PyObject_GetAttr(m, h, aX)
	a = m.M
	i = b1
	goto P
ac:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a3 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a3 + 1
av:
	a4 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a4 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a4 + 1
aw:
	a5 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	a7 = b + 64
	o = Z
	t = Y
	a8 = 2
	goto ad
}
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bx, b, ag, x, ah, J, ai, K, aj, L, ak, by, bz, N, al int32
	var O, am, P, an, y, bA, bB, bC, bD, bE, ao, ap, Q, R, bF, S int32
	var T, k, l, bG, bH, bI, bJ, aq, e, ar, bK, U, bL, bM, V, W int32
	var as, at, au, av, n, p, aw, ax, c, ay, az, aA, aB, aC, bN, X int32
	var bO, q, aD, aE, bP, bQ, bR, aF, d, aG, r, aH, bS, bT, s, aI int32
	var aJ, aK, aL, t, aM, aN, Y, aO, aP, aQ, Z, aR, bU, bV, aa, ab int32
	var aS, aT, aU, aV, aW, u, o, aX, bW, bX, f, aY, aZ, a0, a1, a2 int32
	var a3, bY, a4, bZ, a5, b0, b1, g, a6, b2, b3, b4, z, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, h, i, bg, b5, ac, ad, ae, bh, A, B int32
	var bi, bj, j, C, bk, bl, D, bm, bn, E, bo, bp, v, F, b6, b7 int32
	var b8, G, bq, br, H, bs, bt, I, bu, bv, bw, w int32
	var b9, ca int64
	_, _ = bC, b8
	af = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	b9 = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ca
	if l3 == af {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+124398, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if I == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bw = m.G1
	Fn9626(m, bw+108908, 3016, bw+2429)
	a = m.M
	w = 0
e:
	m.G0 = b + 96
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if G == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27538
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, F+124398, b+32)
	a = m.M
	goto c
H:
	v = l + 2
	goto b
I:
	v = l + 3
	goto b
J:
	v = l2 + R
	goto b
f:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ar + 1
K:
	bK = *(*int32)(unsafe.Add(a, uint32(b)+84))
	U = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bM = m.G12
	if bL == bM {
		goto L
	}
	n = 0
	p = e
	aw = b + 68
	ax = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	c = Fn9612(m, p, aw, ax)
	a = m.M
	if n == 0 {
		goto j
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto j
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if c == 0 {
		goto N
	}
	aC = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[144])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[149])))
	bO = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bN, X, bO)
	a = m.M
	if q == 0 {
		goto O
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
s:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
P:
	r = m.Env.PyDict_New(m)
	a = m.M
	if r == 0 {
		t = c
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483645), int32(0))
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto t
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s != 0 {
		goto R
	}
	t = 0
Q:
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	Y = 0
	aO = 3018
	if t == Y {
		h = Y
		i = aO
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aP {
		h = Y
		i = aO
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ
	Z = 0
	aR = 3018
	if aQ == Z {
		bc = Z
		bd = aR
		be = t
		goto w
	}
	h = Z
	i = aR
a:
	bg = m.G1
	Fn9626(m, bg+108908, i, bg+2429)
	a = m.M
	b5 = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = h
	ad = 0
	ae = b5
S:
	if 1073741823 < ae {
		goto x
	}
	bh = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if ac == 0 {
		j = ad
		goto g
	}
	A = ac
	B = ad
T:
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		j = B
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		j = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	j = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		w = j
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bo {
		w = j
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bp
	if bp != 0 {
		w = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = j
	goto e
y:
	ao = 3
	ap = l2 & ao
	if ap == ao {
		T = l2
		goto U
	}
	Q = b + 80 + l2<<2
	R = 0
V:
	bF = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bF == 0 {
		goto J
	}
	S = R + 1
	if ap^S != 3 {
		Q = Q + 4
		R = S
		goto V
	}
	T = l2 + S
U:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 80 + T<<2
	l = T
W:
	bG = *(*int32)(unsafe.Add(a, uint32(k)))
	if bG == 0 {
		v = l
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bH != 0 {
		goto X
	}
	v = l + 1
	goto b
E:
	bD = m.G1
	bE = Fn9730(m, l3, ah, b+64, b+80, l2, x, bD+109564)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto y
o:
	if l2 != 3 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	by = m.G1
	bz = Fn9730(m, l3, ah, b+64, b+80, l2, x, by+109564)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto y
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aj {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aj + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	goto p
F:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto q
X:
	bI = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bI == 0 {
		goto H
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bJ == 0 {
		goto I
	}
	aq = l + 4
	if aq != 3 {
		k = k + 16
		l = aq
		goto W
	}
	goto f
L:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ae:
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
af:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	n = W
	p = V
	aw = b + 64
	ax = 2
	goto M
m:
	h = 0
	i = 3018
	goto a
N:
	bf = m.G1
	Fn9626(m, bf+108908, 3017, bf+2429)
	a = m.M
	j = 0
	goto g
O:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aE, bQ)
	a = m.M
	if bR == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn9629(m, X)
	a = m.M
	if aF == 0 {
		goto m
	}
	d = aF
	goto s
w:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bc
	i = bd
	goto a
R:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G12
	if bU == bV {
		goto ah
	}
	aW = b + 68
	u = d
	o = 0
	aX = -2147483646
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	f = Fn9612(m, u, aW, aX)
	a = m.M
	if o == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if f == 0 {
		goto m
	}
	bY = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[153])))
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if a5 == 0 {
		goto aj
	}
	b0 = m.T0[a5].(func(*base.Module, int32, int32) int32)(m, U, a4)
	a = m.M
	g = b0
ak:
	a6 = 3019
	if g == 0 {
		h = f
		i = a6
		goto a
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[154])))
	b4 = m.Env.PyObject_SetItem(m, f, b3, g)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 < 0 {
		goto al
	}
	if 1073741823 < z {
		goto C
	}
	a7 = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a8 <= 1073741823 {
		goto am
	}
	A = f
	B = c
	goto T
ah:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
an:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
ao:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto D
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aW = b + 64
	u = aa
	o = ab
	aX = 3
	goto ai
aj:
	b1 = m.Env.PyObject_GetAttr(m, U, a4)
	a = m.M
	g = b1
	goto ak
al:
	if 1073741823 < z {
		h = f
		i = a6
		goto a
	}
	ba = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	bb = 3019
	if ba != 0 {
		h = f
		i = bb
		goto a
	}
	bc = f
	bd = bb
	be = g
	goto w
am:
	a9 = a8 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	ac = f
	ad = c
	ae = a9
	goto S
}
func Fn9880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bu, b, y, U, V, bv, bw, bx, by, j, bz, H, l, bA, W, I int32
	var X, J, Y, bB, z, d, e, n, Z, bC, bD, bE, aa, bF, bG, t int32
	var ab, ac, ad, A, ae, af, ag, ah, ai, aj, ak, al, bH, bI, bJ, bK int32
	var am, bL, K, bM, u, an, ao, bN, bO, bP, ap, aq, ar, as, f, at int32
	var bQ, L, bR, v, au, av, bS, bT, bU, aw, g, bV, ax, bW, ay, bX int32
	var bY, q, az, aA, bZ, b0, N, O, aB, aC, aD, aE, w, aF, aG, r int32
	var h, aH, aI, aJ, aK, aL, aM, aN, b1, b2, aO, b3, b4, b5, s, B int32
	var aP, o, aQ, b6, b7, b8, aR, b9, ca, aS, aT, aU, aV, C, aW, aX int32
	var aY, aZ, x, a0, a1, a2, a3, a4, P, cb, p, k, cc, a5, cd, ce int32
	var cf, cg, ch, Q, a6, R, a7, ci, a8, S, a9, cj, ck, T, ba, bb int32
	var D, bc, bd, cl, be, cm, bf, E, bg, bh, bi, bj, cn, bk, co, bl int32
	var cp, cq, bm, F, bn, bo, bp, bq, G, br, bs, i, bt, c int32
	_, _, _, _ = bx, bE, bJ, b8
	bu = m.G0
	b = bu - 64
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	U = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if U != 0 {
		goto E
	}
	V = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 42674
	bv = m.G11
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, V+62460, b)
	a = m.M
	i = 3127
b:
	bt = m.G1
	Fn9626(m, bt+57215, i, bt+2429)
	a = m.M
n:
	c = 0
a:
	m.G0 = b + 64
	return c
E:
	by = m.G5
	if U == by {
		goto F
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bz = *(*int32)(unsafe.Add(a, uint32(j)+92))
	H = bz
G:
	l = *(*int32)(unsafe.Add(a, uint32(H)))
	if l == 0 {
		goto H
	}
	bA = m.G5
	if l != bA {
		goto I
	}
H:
	W = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if W != 0 {
		H = W
		goto G
	}
	I = 0
	z = I
	d = I
	e = I
J:
	n = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if n != 0 {
		goto K
	}
	Z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = Z + 42674
	bC = m.G11
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, Z+62460, b+48)
	a = m.M
L:
	P = *(*int32)(unsafe.Add(a, uint32(j)+88))
	cb = m.G66
	if P == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(P)+4))
	k = *(*int32)(unsafe.Add(a, uint32(cb)))
	if p != k {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	D = P
N:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
e:
	cl = m.G5
	be = *(*int32)(unsafe.Add(a, uint32(cl)))
	if 1073741823 < be {
		goto O
	}
	cm = m.G5
	*(*int32)(unsafe.Add(a, uint32(cm))) = be + 1
O:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+92))
	E = *(*int32)(unsafe.Add(a, uint32(bf)))
	*(*int32)(unsafe.Add(a, uint32(bf))) = z
	if E == 0 {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto f
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	if d == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	cn = m.G5
	if e == 0 {
		c = cn
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	co = m.G5
	if 1073741823 < bk {
		c = co
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	cp = m.G5
	if bl != 0 {
		c = cp
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	cq = m.G5
	c = cq
	goto a
F:
	ak = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ak != 0 {
		goto P
	}
	al = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = al + 19189
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, al+62460, b+16)
	a = m.M
	i = 3132
	goto b
I:
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < X {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = X + 1
Q:
	J = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	bB = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	z = l
	d = J
	e = bB
	goto J
K:
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l1
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	t = m.Env.PyObject_VectorcallMethod(m, bG, b+52, int32(-2147483646), int32(0))
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto o
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ac
	if ac != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if t == 0 {
		goto L
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+92))
	A = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	if A == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ae {
		goto h
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = af
	if af != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	if d == 0 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto i
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		c = t
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ai {
		c = t
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aj
	if aj != 0 {
		c = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = t
	goto a
P:
	bK = m.G5
	if ak == bK {
		goto T
	}
	am = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[144])))
	K = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[149])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bL, K, bM)
	a = m.M
	if u == 0 {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		f = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
	f = u
p:
	at = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	bR = *(*int32)(unsafe.Add(a, uint32(L)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, L, bR)
	a = m.M
	if v == 0 {
		goto V
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		g = v
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	g = v
q:
	bV = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[156])))
	bW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if ay == 0 {
		goto W
	}
	bX = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	q = bX
X:
	if q == 0 {
		x = g
		goto r
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	bZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b0 = m.G12
	if bZ == b0 {
		goto Y
	}
	w = f
	aF = -2147483646
	aG = b + 56
	r = 0
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	h = Fn9612(m, w, aG, aF)
	a = m.M
	if r == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if h != 0 {
		goto aa
	}
	i = 3133
	goto b
T:
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		c = aq
		goto a
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	c = as
	goto a
U:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto v
	}
	bN = m.G22
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, ao, bO)
	a = m.M
	if bP != 0 {
		goto ab
	}
	i = 3133
	goto b
v:
	ap = Fn9629(m, K)
	a = m.M
	if ap != 0 {
		f = ap
		goto p
	}
	i = 3133
	goto b
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
r:
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto w
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	if x == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	a4 = m.G1
	Fn9626(m, a4+57215, 3133, a4+2429)
	a = m.M
	goto n
x:
	x = 0
	goto r
V:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ac
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, av, bT)
	a = m.M
	if bU == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aw = Fn9629(m, L)
	a = m.M
	if aw == 0 {
		goto x
	}
	g = aw
	goto q
W:
	bY = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	q = bY
	goto X
Y:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aB + 1
ad:
	aC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aC {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aC + 1
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	w = N
	aF = 3
	aG = b + 52
	r = O
	goto Z
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b1 = m.G16
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[157])))
	if aN == b1 {
		goto af
	}
	b3 = m.G35
	if aN != b3 {
		goto ag
	}
af:
	b4 = Fn9758(m, h, aO)
	a = m.M
	s = b4
ah:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if s == 0 {
		goto ai
	}
	if 1073741823 < B {
		goto z
	}
	aP = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	o = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if o != 0 {
		goto aj
	}
	aQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aQ + 19189
	b6 = m.G11
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, aQ+62460, b+32)
	a = m.M
ak:
	aV = m.G1
	Fn9626(m, aV+57215, 3134, aV+2429)
	a = m.M
	C = 0
al:
	aW = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aW {
		c = C
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aX
	if aX != 0 {
		c = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = C
	goto a
ag:
	b5 = m.Env.PyObject_GetItem(m, h, aO)
	a = m.M
	s = b5
	goto ah
ai:
	if 1073741823 < B {
		goto A
	}
	aY = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aZ = m.G1
	Fn9626(m, aZ+57215, 3133, aZ+2429)
	a = m.M
	goto n
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aR + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	aS = m.Env.PyObject_VectorcallMethod(m, ca, b+52, int32(-2147483646), int32(0))
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
B:
	if aS != 0 {
		C = aS
		goto al
	}
	goto ak
c:
	bm = *(*int32)(unsafe.Add(a, uint32(j)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int32)(unsafe.Add(a, uint32(bm))) = z
	if F == 0 {
		goto l
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		goto l
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
l:
	if d == 0 {
		goto m
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bp {
		goto m
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	G = 3129
	if e == 0 {
		i = G
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		i = G
		goto b
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		i = G
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = G
	goto b
M:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if a5&67108864 == 0 {
		goto an
	}
	cd = Fn9824(m, p, k)
	a = m.M
	T = cd
C:
	if T == 0 {
		goto c
	}
D:
	ba = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bb = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = bb
	if ba == bb {
		goto e
	}
	D = ba
	goto N
an:
	ce = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+84))
	if -1 < cf {
		goto d
	}
	if -1 < a5 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if cg&1073741824 == 0 {
		goto d
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if ch&64 == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Q == 0 {
		goto ao
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if a6 < 1 {
		goto c
	}
	R = Q + 16
	a7 = a6
ap:
	ci = *(*int32)(unsafe.Add(a, uint32(R)))
	if ci == k {
		goto D
	}
	a8 = a7 + -1
	if a8 == 0 {
		goto c
	}
	R = R + 4
	a7 = a8
	goto ap
d:
	ck = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	T = ck
	goto C
ao:
	S = p
aq:
	if S == 0 {
		goto ar
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if a9 != k {
		S = a9
		goto aq
	}
	goto D
ar:
	cj = m.G24
	T = base.B2i32(k == cj)
	goto C
}
func Fn11722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bl, b, bm, I, J, W, K, bn, bo, l, C, bp, bq, br, D int32
	var X, e, Y, bs, bt, i, bu, bv, f, t, Z, aa, bw, ab, bx, ac int32
	var by, E, bz, bA, bB, ad, ae, bC, j, af, bD, L, bE, u, ag, ah int32
	var bF, bG, bH, ai, n, c, aj, ak, al, am, bI, bJ, bK, bL, an, ao int32
	var ap, aq, ar, as, o, at, bM, au, bN, av, bO, bP, p, bQ, bR, aw int32
	var ax, ay, az, aA, aB, aC, bS, N, bT, v, aD, aE, bU, bV, bW, aF int32
	var g, bX, aG, bY, aH, bZ, b0, q, aI, O, h, aJ, b1, aK, b2, b3 int32
	var b4, aL, b5, b6, b7, aM, b8, b9, ca, aN, cb, cc, cd, ce, P, Q int32
	var aO, aP, aQ, aR, w, aS, s, aT, aU, k, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, x, R, a3, F, a4, a5, a6, S, T, U, G, a7, y, z int32
	var a8, a9, ba, bb, bc, bd, be, A, bf, d, bg, bh, r, H, bi, bj int32
	var bk, B int32
	var cf int64
	_, _ = br, bB
	V = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	bm = m.G1
	cf = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[159])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == V {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto b
	}
	if I == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 5557
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 124857
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+124398, b)
	a = m.M
b:
	bk = m.G1
	Fn11507(m, bk+5527, 1159, bk+2541)
	a = m.M
	B = 0
d:
	m.G0 = b + 80
	return B
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = r
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bi {
		B = r
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bj
	if bj != 0 {
		B = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = r
	goto d
a:
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		r = d
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		r = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = d
	goto e
c:
	bf = m.G1
	Fn11507(m, bf+5527, A, bf+2541)
	a = m.M
	d = 0
	goto a
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	if y == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	be = m.G1
	Fn11507(m, be+5527, a7, be+2541)
	a = m.M
	d = 0
	goto a
h:
	G = S
	a7 = T
	y = U
	z = 0
	goto n
p:
	S = j
	T = 1166
	U = 0
	goto h
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		goto r
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	a6 = m.G1
	Fn11507(m, a6+5527, a3, a6+2541)
	a = m.M
	d = 0
	goto a
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if as != 0 {
		goto M
	}
	if 1073741823 < o {
		goto t
	}
	at = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	bM = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[162])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if av == 0 {
		goto N
	}
	bO = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	p = bO
O:
	if p != 0 {
		goto P
	}
	A = 1167
	goto c
u:
	r = 0
	goto e
Q:
	ar = m.G1
	Fn11507(m, ar+5527, 1163, ar+2541)
	a = m.M
	goto u
R:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	aq = m.G1
	Fn11507(m, aq+5527, 1163, aq+2541)
	a = m.M
	goto u
w:
	if j != 0 {
		goto S
	}
	A = 1166
	goto c
T:
	bC = m.Env.PyObject_GetAttr(m, e, ab)
	a = m.M
	j = bC
	goto w
U:
	if l == 0 {
		goto b
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto b
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
i:
	Y = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[161])))
	i = Fn11491(m, bt, b+64, 1)
	a = m.M
	if i == 0 {
		goto Q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[160])))
	f = Fn11492(m, i, bv)
	a = m.M
	if f == 0 {
		goto R
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t + 1
	if t == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto x
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	bw = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[163])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ac == 0 {
		goto T
	}
	by = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, e, ab)
	a = m.M
	j = by
	goto w
l:
	if l2 != 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	e = D
	goto i
m:
	K = 0
	bn = m.G1
	bo = Fn11625(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, bn+5557, K)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < K {
		goto U
	}
	if l2 != 0 {
		e = l
		goto i
	}
	if l != 0 {
		e = l
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5557
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 124857
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124398, b+32)
	a = m.M
	goto b
K:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
S:
	af = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[165])))
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bD, L, bE)
	a = m.M
	if u == 0 {
		goto X
	}
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ag {
		n = u
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ag + 1
	n = u
y:
	c = Fn11681(m, j, n)
	a = m.M
	if c != 0 {
		goto Y
	}
	S = j
	T = 1166
	U = n
	goto h
X:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto Z
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ah, bG)
	a = m.M
	if bH == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	ai = Fn11510(m, L)
	a = m.M
	if ai == 0 {
		goto p
	}
	n = ai
	goto y
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto z
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto A
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bI = m.G18
	if c == bI {
		goto B
	}
	bJ = m.G17
	if c == bJ {
		goto B
	}
	bK = m.G5
	if c != bK {
		goto aa
	}
B:
	bL = m.G18
	as = base.B2i32(c == bL)
	goto s
aa:
	an = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= an {
		as = an
		goto s
	}
	a3 = 1166
	F = c
	goto q
C:
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	d = R
	goto a
P:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[166])))
	aw = m.Env.PyObject_HasAttrWithError(m, p, bR)
	a = m.M
	if aw != -1 {
		goto ab
	}
	a3 = 1167
	F = p
	goto q
M:
	if 1073741823 < o {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = c
		goto a
	}
	R = c
	goto C
N:
	bP = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	p = bP
	goto O
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if aw == 0 {
		goto ac
	}
	az = m.G18
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		d = az
		goto a
	}
	aB = m.G18
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	d = aB
	goto a
ac:
	aC = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[164])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[167])))
	bT = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bS, N, bT)
	a = m.M
	if v == 0 {
		goto ad
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		g = v
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	g = v
E:
	bX = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[162])))
	bY = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aH == 0 {
		goto ae
	}
	bZ = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	q = bZ
af:
	aI = 1168
	O = 0
	if q == O {
		S = g
		T = aI
		U = O
		goto h
	}
	h = m.Env.PyTuple_New(m, int32(5))
	a = m.M
	if h == 0 {
		G = g
		a7 = aI
		y = O
		z = q
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = f
	b1 = m.G14
	aK = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aK {
		goto ah
	}
	b2 = m.G14
	*(*int32)(unsafe.Add(a, uint32(b2))) = aK + 1
ah:
	b3 = m.G14
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b3
	b4 = m.G55
	aL = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aL {
		goto ai
	}
	b5 = m.G55
	*(*int32)(unsafe.Add(a, uint32(b5))) = aL + 1
ai:
	b6 = m.G55
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = b6
	b7 = m.G48
	aM = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aM {
		goto aj
	}
	b8 = m.G48
	*(*int32)(unsafe.Add(a, uint32(b8))) = aM + 1
aj:
	b9 = m.G48
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = b9
	ca = m.G16
	aN = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aN {
		goto ak
	}
	cb = m.G16
	*(*int32)(unsafe.Add(a, uint32(cb))) = aN + 1
ak:
	cc = m.G16
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ce = m.G12
	if cd == ce {
		goto al
	}
	w = g
	aS = b + 68
	s = 0
	aT = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aU = 0
	k = Fn11494(m, w, aS, aT, aU)
	a = m.M
	if s == aU {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto F
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
F:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto G
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto H
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	if k != 0 {
		goto an
	}
	A = 1168
	goto c
ad:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto I
	}
	bU = m.G22
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aE, bV)
	a = m.M
	if bW != 0 {
		goto ao
	}
	A = 1168
	goto c
I:
	aF = Fn11510(m, N)
	a = m.M
	if aF != 0 {
		g = aF
		goto E
	}
	A = 1168
	goto c
ao:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ae:
	b0 = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	q = b0
	goto af
al:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aO {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aO + 1
ap:
	aP = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aP {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aP + 1
aq:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aQ {
		goto J
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	if aR != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	w = P
	aS = b + 64
	s = Q
	aT = 3
	goto am
an:
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < x {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x + 1
	if x == 1073741823 {
		d = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	if x != 0 {
		d = k
		goto a
	}
	R = k
	goto C
}
