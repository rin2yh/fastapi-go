//go:build !arm64 && !amd64

package p107

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p106"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bO, b, ao, ap, d, Q, bP, R, S, aq, T, ar, U, as, V int32
	var at, au, av, bQ, bR, aw, bS, ax, bT, ay, u, az, bU, aA, bV, aB int32
	var v, aC, W, X, aD, bW, aE, aF, Y, k, l, bX, bY, bZ, b0, aG int32
	var Z, w, aH, aI, x, aJ, aa, ab, ac, aK, ad, aL, b1, aM, b2, aN int32
	var ae, b3, aO, b4, aP, o, p, y, af, b5, g, z, b6, b7, b8, aQ int32
	var h, aR, aS, A, B, aT, aU, aV, aW, c, i, b9, aX, aY, aZ, a0 int32
	var a1, a2, ca, ag, cb, q, a3, a4, cc, cd, ce, a5, C, a6, ah, a7 int32
	var a8, a9, e, cf, cg, ai, aj, ba, bb, bc, bd, r, n, be, bf, D int32
	var bg, bh, bi, bj, bk, bl, f, bm, bn, E, bo, ak, ch, al, am, F int32
	var bp, bq, br, j, G, bs, bt, H, bu, bv, I, bw, bx, J, by, bz int32
	var bA, bB, s, K, ci, cj, ck, L, bC, bD, N, bE, bF, O, bG, bH int32
	var P, bI, bJ, bK, bL, bM, t int32
	var bN, cl, cm int64
	_, _ = b8, ck
	an = 0
	bO = m.G0
	b = bO - 112
	m.G0 = b
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	ao = 4
	if ao < l2 {
		goto G
	}
	ap = ao
H:
	d = m.Env.PyTuple_FromArray(m, l1+16, ap+-4)
	a = m.M
	if d == 0 {
		t = an
		goto c
	}
	Q = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bP
	cl = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cm
	if l3 == 0 {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto t
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	case 3:
		goto L
	default:
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
L:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
I:
	au = 4
	if l2 < au {
		goto Q
	}
	av = au
R:
	bQ = m.G1
	bR = Fn346(m, l3, l1+l2<<2, b+64, b+96, av, R, bQ+13829)
	a = m.M
	if bR < 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aw != 0 {
		u = aw
		goto S
	}
	bS = m.G17
	ax = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ax {
		goto T
	}
	bT = m.G17
	*(*int32)(unsafe.Add(a, uint32(bT))) = ax + 1
T:
	ay = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ay
	u = ay
S:
	az = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if az != 0 {
		v = az
		goto U
	}
	bU = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aA {
		goto V
	}
	bV = m.G17
	*(*int32)(unsafe.Add(a, uint32(bV))) = aA + 1
V:
	aB = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aB
	v = aB
U:
	if 1 < l2 {
		o = u
		p = v
		goto a
	}
	aC = (2 - l2) & 3
	if aC == 0 {
		Y = l2
		goto W
	}
	W = b + 96 + l2<<2
	X = l2
	aD = aC
X:
	bW = *(*int32)(unsafe.Add(a, uint32(W)))
	if bW == 0 {
		s = X
		goto d
	}
	aE = X + 1
	aF = aD + -1
	if aF != 0 {
		W = W + 4
		X = aE
		aD = aF
		goto X
	}
	Y = aE
W:
	if uint32(l2+1) < 3 {
		o = u
		p = v
		goto a
	}
	k = b + 96 + Y<<2
	l = Y
Y:
	bX = *(*int32)(unsafe.Add(a, uint32(k)))
	if bX == 0 {
		s = l
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bY != 0 {
		goto Z
	}
	s = l + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 13829
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, K+124861, b+32)
	a = m.M
t:
	L = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if L == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if N == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	O = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if O == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if P == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bK {
		goto u
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bL
	if bL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bM = m.G1
	Fn249(m, bM+13822, 181, bM+3523)
	a = m.M
	t = an
c:
	m.G0 = b + 112
	return t
G:
	ap = l2
	goto H
aa:
	s = l + 2
	goto d
ab:
	s = l + 3
	goto d
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto n
	}
	bw = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bw {
		goto n
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bx
	if bx != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	bA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bA {
		t = j
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bB
	if bB != 0 {
		t = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = j
	goto c
p:
	j = 0
	goto b
v:
	br = m.G1
	Fn249(m, br+13822, bq, br+3523)
	a = m.M
	goto p
w:
	if 1073741823 < al {
		j = F
		goto b
	}
	bp = al + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = bp
	if bp != 0 {
		j = F
		goto b
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
	j = F
	goto b
x:
	ch = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = ch
	am = ak
	F = 0
	goto w
f:
	bo = m.G1
	Fn249(m, bo+13822, E, bo+3523)
	a = m.M
	ak = c
	goto x
g:
	bm = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bm {
		j = f
		goto b
	}
	bn = bm + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bn
	al = bn
	am = f
	F = f
	goto w
q:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cg = m.G12
	if cf == cg {
		goto ac
	}
	r = e
	n = 0
	be = -2147483645
	bf = b + 64 | 4
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	D = Fn253(m, r, bf, be)
	a = m.M
	if n == 0 {
		goto r
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	bi = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bi {
		goto y
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bj
	if bj != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if D != 0 {
		goto ae
	}
	E = 187
	goto f
z:
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto A
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
A:
	a9 = m.G1
	Fn249(m, a9+13822, a6, a9+3523)
	a = m.M
	if ah != 0 {
		ak = ah
		goto x
	}
	goto p
h:
	i = Fn378(m, af, -1, 1)
	a = m.M
	if i != 0 {
		goto af
	}
	E = 186
	goto f
ag:
	if 1073741823 < B {
		goto B
	}
	aV = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	aW = m.G1
	Fn249(m, aW+13822, 183, aW+3523)
	a = m.M
	goto p
ah:
	aU = m.Env.PyNumber_Remainder(m, af, y)
	a = m.M
	if aU != 0 {
		c = aU
		goto h
	}
	bq = 185
	goto v
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = y
	h = m.Env.PyNumber_Add(m, g, d)
	a = m.M
	if h != 0 {
		goto ak
	}
	C = g
	a6 = 183
	ah = 0
	goto z
al:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 13829
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, z+124861, b)
	a = m.M
	goto e
a:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b5 == 0 {
		goto ah
	}
	g = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if g != 0 {
		goto ai
	}
	bq = 183
	goto v
s:
	Z = 0
	switch l2 {
	case 0, 1:
		goto al
	case 2:
		aa = Z
		ab = Z
		goto am
	case 3:
		aI = Z
		goto an
	default:
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aH {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aH + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	aI = w
an:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aa = x
	ab = aI
am:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aK {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aL {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aL + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto as
	}
	b1 = m.G17
	aM = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aM {
		goto at
	}
	b2 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM + 1
at:
	aN = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ae = aN
as:
	if ab != 0 {
		o = ae
		p = ab
		goto a
	}
	b3 = m.G17
	aO = *(*int32)(unsafe.Add(a, uint32(b3)))
	if 1073741823 < aO {
		goto au
	}
	b4 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b4))) = aO + 1
au:
	aP = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aP
	o = ae
	p = aP
	goto a
Q:
	av = l2
	goto R
Z:
	bZ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bZ == 0 {
		goto aa
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if b0 == 0 {
		goto ab
	}
	aG = l + 4
	if aG != 2 {
		k = k + 16
		l = aG
		goto Y
	}
	o = u
	p = v
	goto a
ak:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	A = m.Env.PyNumber_Remainder(m, af, h)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if A == 0 {
		goto ag
	}
	if 1073741823 < B {
		c = A
		goto h
	}
	aT = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		c = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	c = A
	goto h
af:
	b9 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[3])))
	if i != aX {
		goto av
	}
	aZ = 0
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto D
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a1
	if a1 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	if aZ == 0 {
		goto ax
	}
	f = c
	goto g
ay:
	C = i
	a6 = 186
	ah = c
	goto z
av:
	aY = m.Env.PyUnicode_Contains(m, aX, i)
	a = m.M
	if aY < 0 {
		goto ay
	}
	aZ = base.B2i32(aY != 1)
	goto aw
ax:
	a2 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[5])))
	cb = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, ca, ag, cb)
	a = m.M
	if q == 0 {
		goto az
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a3 {
		e = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = a3 + 1
	e = q
	goto q
az:
	a4 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a4 == 0 {
		goto E
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a4, cd)
	a = m.M
	if ce != 0 {
		goto aA
	}
	E = 187
	goto f
E:
	a5 = Fn269(m, ag)
	a = m.M
	if a5 != 0 {
		e = a5
		goto q
	}
	E = 187
	goto f
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ac:
	ai = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ba {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = ba + 1
aB:
	bb = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < bb {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = bb + 1
aC:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
F:
	r = ai
	n = aj
	be = 4
	bf = b + 64
	goto ad
ae:
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bk {
		f = D
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bl
	if bl != 0 {
		f = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = D
	goto g
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	ck = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[7])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 65976
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto M
	}
	am = k + 6745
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
	ao = k + 27635
R:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+124861, b)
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
	Fn249(m, ar+65969, 609, ar+3523)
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
	Fn249(m, bs+65969, e, bs+3523)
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
	cd = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[4])))
	W = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[11])))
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
	bi = Fn253(m, w, bg, bh)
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
	bC = Fn346(m, l3, l1+l2<<2, b+64, b+56, l2, I, bB+65976)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 65976
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 125320
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, z+124861, b+32)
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
	am = k + 7219
	goto N
O:
	an = 1
	goto P
Q:
	ao = k + 125320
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
	bU = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[8])))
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
	ax = Fn269(m, P)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[4])))
	R = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[10])))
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
	t = Fn253(m, s, aO, aP)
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
	E = Fn253(m, u, aY, aZ)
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[4])))
	Q = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[9])))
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
	aD = Fn269(m, Q)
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
	aJ = Fn269(m, R)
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
	bb = Fn269(m, W)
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
func Fn1287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, x, b, y, d, l, i, n, z, o, A, B, p, C, D, e int32
	var E, F, G, j, q, H, r, I, J, f, s, K, t, L, N, g int32
	var O, P, Q, h, u, v, w, c int32
	var R int64
	_, _ = G, Q
	k = 0
	x = m.G0
	b = x - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	y = m.G1
	R = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	if l3 == k {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 0 {
		goto a
	}
	if d == 0 {
		goto e
	}
	l = l1 + l2<<2
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 7992
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 125320
	O = m.G15
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, g+124861, b)
	a = m.M
a:
	w = m.G1
	Fn1228(m, w+7946, 52, w+1388)
	a = m.M
	c = 0
b:
	m.G0 = b + 80
	return c
c:
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if h == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
d:
	H = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < r {
		goto i
	}
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = r + 1
i:
	J = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if f == 0 {
		c = J
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	K = m.G5
	if 1073741823 < s {
		c = K
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	L = m.G5
	if t != 0 {
		c = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	N = m.G5
	c = N
	goto b
e:
	if l2 != 1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	goto d
f:
	B = m.G1
	p = 0
	C = Fn1273(m, l3, l, b+64, b+76, l2, d, B+7992, p)
	a = m.M
	if C < p {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 7992
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 125320
	E = m.G15
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+124861, b+32)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = n + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	z = m.G1
	o = 0
	A = Fn1273(m, l3, l, b+64, b+76, l2, d, z+7992, o)
	a = m.M
	if o <= A {
		goto d
	}
	goto c
	goto c
}
func Fn1460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cy = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 43091
	cg = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto K
	}
	a2 = i + 6745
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
	a4 = i + 27635
P:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = a4
	ch = m.G15
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, i+124861, b)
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
	Fn1387(m, bd+43062, 497, bd+4222)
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
	Fn1387(m, bB+43062, F, bB+4222)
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
	f = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[16])))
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
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[17])))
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
	C = Fn1380(m, l, bk, bl)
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
	ce = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	ag = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[19])))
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
	bR = Fn1433(m, l3, l1+l2<<2, b+64, b+96, l2, O, bQ+43091, ar)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, p+124861, b+32)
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
	a2 = i + 7219
	goto L
M:
	a3 = 1
	goto N
O:
	a4 = i + 125320
	goto P
C:
	co = m.G5
	bf = Fn1389(m, ag)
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
func Fn1543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bJ, b, H, r, I, ak, J, al, K, am, L, an, N, ao, bK int32
	var bL, O, ap, P, Q, R, aq, ar, as, S, T, bM, at, au, bN, bO int32
	var U, av, V, aw, bP, ax, bQ, bR, ay, bS, az, bT, aA, s, aB, bU int32
	var aC, bV, aD, t, bW, bX, aE, bY, bZ, aF, W, X, aG, b0, aH, aI int32
	var Y, g, h, b1, b2, b3, b4, aJ, Z, aa, aK, aL, u, aM, aN, aO int32
	var v, aP, ab, aQ, ac, ad, aR, ae, aS, b5, aT, b6, aU, af, b7, aV int32
	var b8, aW, ag, b9, aX, ca, cb, i, j, aY, cc, cd, ah, ce, k, aZ int32
	var l, cf, a0, a1, cg, ch, ci, a2, cj, ck, cl, a3, d, cm, cn, ai int32
	var aj, a4, a5, a6, a7, e, c, a8, a9, co, f, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, bj, bk, bl, bm, n, w, bn, bo, x, bp, bq, y int32
	var br, bs, z, bt, bu, A, bv, bw, o, B, cp, cq, cr, C, bx, by int32
	var D, bz, bA, E, bB, bC, F, bD, bE, G, bF, bG, bH, p int32
	var bI, cs, ct, cu int64
	_, _, _ = cf, ci, cr
	q = 0
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = q
	bI = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	H = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cu
	if l3 == q {
		goto r
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto d
	}
	if r == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 27635
	cf = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	a0 = l + 6745
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	if l2 < 2 {
		goto J
	}
	a1 = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a1
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, l+124861, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if D == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if E == 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bB {
		goto h
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bC
	if bC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if F == 0 {
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bD {
		goto i
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bE
	if bE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto j
	}
	bF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bF {
		goto j
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bG
	if bG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
j:
	bH = m.G1
	Fn1491(m, bH+41018, 142, bH+4270)
	a = m.M
	p = 0
f:
	m.G0 = b + 128
	return p
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if C == 0 {
		goto e
	}
	bx = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bx {
		goto e
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = by
	if by != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 41166
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, B+124861, b+32)
	a = m.M
	goto d
L:
	o = h + 2
	goto b
M:
	o = h + 3
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if w == 0 {
		goto k
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto k
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if x == 0 {
		goto l
	}
	bp = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bp {
		goto l
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bq
	if bq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if y == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if z == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if A == 0 {
		p = n
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bv {
		p = n
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bw
	if bw != 0 {
		p = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	p = n
	goto f
a:
	bm = m.G1
	Fn1491(m, bm+41018, 151, bm+4270)
	a = m.M
	n = 0
	goto x
o:
	cm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cn = m.G12
	if cm == cn {
		goto N
	}
	e = d
	c = 0
	a8 = -2147483647
	a9 = b + 64 | 4
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	co = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[23])))
	if f == 0 {
		goto P
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ba + 1
Q:
	bb = m.Env.PyObject_Vectorcall(m, e, a9, a8, f)
	a = m.M
	if c == 0 {
		goto p
	}
	bc = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bc {
		goto p
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bd
	if bd != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	be = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < be {
		goto y
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bf
	if bf != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bg {
		goto z
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if bb == 0 {
		goto a
	}
	n = bb
	goto x
R:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto S
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, a2, ck)
	a = m.M
	if cl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	a3 = Fn1493(m, ah)
	a = m.M
	if a3 == 0 {
		goto a
	}
	d = a3
	goto o
c:
	aY = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cd = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[24])))
	ah = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[25])))
	ce = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ah, ce)
	a = m.M
	if k == 0 {
		goto R
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		d = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
	d = k
	goto o
r:
	Z = 1
	switch l2 + -2 {
	case 0:
		ab = q
		aQ = Z
		ac = 0
		goto A
	case 1:
		aN = q
		aO = Z
		goto B
	case 2:
		aL = Z
		goto C
	case 3:
		goto T
	default:
		goto G
	}
s:
	bK = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+87)))
	if bL&4 == 0 {
		goto U
	}
	O = l2 << 2
	ap = l1 + O
	P = b + 64 + O
	Q = 0
V:
	R = Q << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l3+16+R)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar == 0 {
		goto W
	}
	as = ar
	S = P + 4
	T = b + 96 + O
X:
	bM = *(*int32)(unsafe.Add(a, uint32(as)))
	if bM == aq {
		goto Y
	}
	at = 4
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au != 0 {
		as = au
		S = S + at
		T = T + at
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bN = m.G1
	bO = Fn1538(m, aq, b+64, P, b+124, bN+41166)
	a = m.M
	switch bO + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto Z
	}
D:
	ax = Q + 1
	if ax != r {
		Q = ax
		goto V
	}
aa:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ay != 0 {
		s = ay
		goto ab
	}
	bS = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < az {
		goto ac
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = az + 1
ac:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aA
	s = aA
ab:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aB != 0 {
		t = aB
		goto ad
	}
	bU = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < aC {
		goto ae
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = aC + 1
ae:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aD
	t = aD
ad:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bW != 0 {
		goto af
	}
	bX = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aE {
		goto ag
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE + 1
ag:
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bZ
af:
	if 1 < l2 {
		i = t
		j = s
		goto c
	}
	aF = (2 - l2) & 3
	if aF == 0 {
		Y = l2
		goto ah
	}
	W = b + 96 + l2<<2
	X = l2
	aG = aF
ai:
	b0 = *(*int32)(unsafe.Add(a, uint32(W)))
	if b0 == 0 {
		o = X
		goto b
	}
	aH = X + 1
	aI = aG + -1
	if aI != 0 {
		W = W + 4
		X = aH
		aG = aI
		goto ai
	}
	Y = aH
ah:
	if uint32(l2+1) < 3 {
		i = t
		j = s
		goto c
	}
	g = b + 96 + Y<<2
	h = Y
aj:
	b1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b1 == 0 {
		o = h
		goto b
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b2 != 0 {
		goto ak
	}
	o = h + 1
	goto b
t:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = N
	goto s
u:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = L
	goto t
v:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	goto u
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	goto v
F:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ak {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	goto w
U:
	bQ = m.G1
	bR = Fn1539(m, l3, b+64, b+96, l2, r, bQ+41166, 1)
	a = m.M
	if bR < 0 {
		goto d
	}
	goto aa
Z:
	V = *(*int32)(unsafe.Add(a, uint32(ap+R)))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
aq:
	bP = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bP<<2))) = V
	goto D
Y:
	U = *(*int32)(unsafe.Add(a, uint32(ap+R)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	goto D
ak:
	b3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b3 == 0 {
		goto L
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b4 == 0 {
		goto M
	}
	aJ = h + 4
	if aJ != 2 {
		g = g + 16
		h = aJ
		goto aj
	}
	i = t
	j = s
	goto c
A:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aR {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aS + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ac != 0 {
		af = ac
		goto au
	}
	b5 = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(b5)))
	if 1073741823 < aT {
		goto av
	}
	b6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b6))) = aT + 1
av:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aU
	af = aU
au:
	if ab != 0 {
		ag = ab
		goto aw
	}
	b7 = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aV {
		goto ax
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aV + 1
ax:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aW
	ag = aW
aw:
	if aQ == 0 {
		i = ag
		j = af
		goto c
	}
	b9 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 1073741823 < aX {
		goto ay
	}
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(ca))) = aX + 1
ay:
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cb
	i = ag
	j = af
	goto c
B:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aP + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = v
	ab = aN
	aQ = aO
	ac = v
	goto A
C:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aM + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	aN = u
	aO = aL
	goto B
T:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aK {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aK + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aa
	aL = 0
	goto C
H:
	a0 = l + 7219
	goto I
J:
	a1 = 2
	goto K
N:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	e = ai
	c = aj
	a8 = 2
	a9 = b + 64
	goto O
P:
	if c == 0 {
		goto q
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bi {
		goto q
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bj
	if bj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bk = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bk {
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bl
	if bl != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, by, b, C, o, D, ag, E, ah, F, ai, G, aj, bz, bA, H int32
	var ak, I, J, K, al, am, an, L, N, bB, ao, ap, bC, bD, O, aq int32
	var P, ar, bE, as, bF, bG, bH, bI, Q, at, bJ, bK, R, au, bL, bM int32
	var av, bN, bO, aw, S, T, ax, bP, ay, az, U, e, f, bQ, bR, bS int32
	var bT, aA, V, W, aB, aC, X, aD, aE, aF, Y, aG, Z, aH, bU, aa int32
	var aI, bV, ab, aJ, bW, aK, bX, bY, i, bZ, aL, aM, b0, b1, b2, aN int32
	var b3, ac, b4, j, aO, aP, b5, b6, b7, aQ, c, b8, aR, b9, aS, ca int32
	var cb, d, p, aT, cc, cd, ad, ae, aU, aV, aW, aX, g, k, aY, aZ int32
	var ce, cf, a0, q, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, h int32
	var r, bc, bd, s, be, bf, t, bg, bh, u, bi, bj, v, bk, bl, l int32
	var w, cg, ch, ci, x, bm, bn, y, bo, bp, z, bq, br, A, bs, bt int32
	var B, bu, bv, bw, n int32
	var bx, cj, ck, cl int64
	_, _, _ = bZ, b2, ci
	af = 0
	by = m.G0
	b = by - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = af
	bx = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bx
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	C = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cj
	ck = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cl
	if l3 == af {
		goto p
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto c
	}
	if o == 0 {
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
		goto t
	case 4:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 66345
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27635
	bZ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	aL = i + 6745
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	if l2 < 2 {
		goto H
	}
	aM = 4
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aM
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, i+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto g
	}
	bo = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bo {
		goto g
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bp
	if bp != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bq {
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = br
	if br != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto j
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto j
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bw = m.G1
	Fn1491(m, bw+66307, 498, bw+4270)
	a = m.M
	n = 0
e:
	m.G0 = b + 128
	return n
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bm {
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bn
	if bn != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 66345
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	cg = m.G15
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, w+124861, b+32)
	a = m.M
	goto c
J:
	l = f + 2
	goto b
K:
	l = f + 3
	goto b
f:
	aN = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[24])))
	ac = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[29])))
	b4 = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b3, ac, b4)
	a = m.M
	if j == 0 {
		goto L
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		c = j
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aO + 1
	c = j
u:
	b8 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[30])))
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aS == 0 {
		goto M
	}
	ca = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	d = ca
N:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto O
	}
	if 1073741823 < p {
		goto v
	}
	aT = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	cc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cd = m.G12
	if cc == cd {
		goto P
	}
	g = 0
	k = d
	aY = b + 68
	aZ = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cf
	a0 = 0
	q = Fn1483(m, k, aY, aZ, a0)
	a = m.M
	if g == a0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if q == 0 {
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		h = a7
		goto y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	h = a9
y:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
n:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		n = h
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bk {
		n = h
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bl
	if bl != 0 {
		n = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	n = h
	goto e
p:
	V = 1
	switch l2 + -2 {
	case 0:
		aE = V
		aF = V
		goto z
	case 1:
		aC = V
		goto A
	case 2:
		goto R
	default:
		goto E
	}
q:
	bz = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+87)))
	if bA&4 == 0 {
		goto S
	}
	H = l2 << 2
	ak = l1 + H
	I = b + 64 + H
	J = 0
T:
	K = J << 2
	al = *(*int32)(unsafe.Add(a, uint32(l3+16+K)))
	am = *(*int32)(unsafe.Add(a, uint32(I)))
	if am == 0 {
		goto U
	}
	an = am
	L = I + 4
	N = b + 96 + H
V:
	bB = *(*int32)(unsafe.Add(a, uint32(an)))
	if bB == al {
		goto W
	}
	ao = 4
	ap = *(*int32)(unsafe.Add(a, uint32(L)))
	if ap != 0 {
		an = ap
		L = L + ao
		N = N + ao
		goto V
	}
U:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bC = m.G1
	bD = Fn1538(m, al, b+64, I, b+124, bC+66345)
	a = m.M
	switch bD + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto X
	}
B:
	as = J + 1
	if as != o {
		J = as
		goto T
	}
Y:
	bH = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bH != 0 {
		goto Z
	}
	bI = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[32])))
	at = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = at + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
Z:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bJ != 0 {
		goto ab
	}
	bK = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[32])))
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < au {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = au + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bL != 0 {
		goto ad
	}
	bM = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bM)))
	if 1073741823 < av {
		goto ae
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(bN))) = av + 1
ae:
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bO
ad:
	if 1 < l2 {
		goto f
	}
	aw = (2 - l2) & 3
	if aw == 0 {
		U = l2
		goto af
	}
	S = b + 96 + l2<<2
	T = l2
	ax = aw
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(S)))
	if bP == 0 {
		l = T
		goto b
	}
	ay = T + 1
	az = ax + -1
	if az != 0 {
		S = S + 4
		T = ay
		ax = az
		goto ag
	}
	U = ay
af:
	if uint32(l2+1) < 3 {
		goto f
	}
	e = b + 96 + U<<2
	f = U
ah:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if bQ == 0 {
		l = f
		goto b
	}
	bR = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bR != 0 {
		goto ai
	}
	l = f + 1
	goto b
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	goto q
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ai {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ai + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = F
	goto r
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = E
	goto s
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	goto t
S:
	bF = m.G1
	bG = Fn1539(m, l3, b+64, b+96, l2, o, bF+66345, 1)
	a = m.M
	if bG < 0 {
		goto c
	}
	goto Y
X:
	P = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
an:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bE<<2))) = P
	goto B
W:
	O = *(*int32)(unsafe.Add(a, uint32(ak+K)))
	aq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aq {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aq + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	goto B
ai:
	bS = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if bS == 0 {
		goto J
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if bT == 0 {
		goto K
	}
	aA = f + 4
	if aA != 2 {
		e = e + 16
		f = aA
		goto ah
	}
	goto f
z:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aG {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aH + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if aE == 0 {
		goto ar
	}
	bU = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[32])))
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aa
ar:
	if aF == 0 {
		goto at
	}
	bV = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[32])))
	aJ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aJ {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aJ + 1
au:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
at:
	bW = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aK {
		goto av
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aK + 1
av:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bY
	goto f
A:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = X
	aE = 0
	aF = aC
	goto z
R:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aB {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aB + 1
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = W
	aC = 0
	goto A
F:
	aL = i + 7219
	goto G
H:
	aM = 2
	goto I
a:
	bb = m.G1
	Fn1491(m, bb+66307, 515, bb+4270)
	a = m.M
	h = 0
	goto y
L:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ay
	}
	b5 = m.G22
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_GivenExceptionMatches(m, aP, b6)
	a = m.M
	if b7 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ay:
	aQ = Fn1493(m, ac)
	a = m.M
	if aQ == 0 {
		goto a
	}
	c = aQ
	goto u
M:
	cb = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	d = cb
	goto N
O:
	if 1073741823 < p {
		goto a
	}
	ba = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
P:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aU + 1
az:
	aV = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aV {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aV + 1
aA:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto C
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	g = ae
	k = ad
	aY = b + 64
	aZ = 2
	goto Q
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int64)(unsafe.Add(a, uint32(bM)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 61411
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 125320
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+124861, b)
	a = m.M
b:
	ao = m.G1
	Fn2724(m, ao+61349, 21, ao+1481)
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
	Fn2724(m, bI+61349, c, bI+1481)
	a = m.M
	w = 0
	goto e
f:
	b0 = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[36])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[34])))
	Z = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[35])))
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
	bO = Fn2813(m, l3, l1+l2<<2, b+64, Y, b+60, l2, W, bN+61411, Y)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 61411
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 125320
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, I+124861, b+32)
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
	an = Fn2727(m, Z)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[37])))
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
	cb = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[34])))
	L = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[38])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[39])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[39])))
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
	aB = Fn2727(m, L)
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
	aE = Fn2727(m, L)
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
	aS = Fn2715(m, z, aQ, aR)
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
	ct = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[34])))
	ad = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[40])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[41])))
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
	be = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[42])))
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
	a5 = Fn2727(m, ad)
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
	bf = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[42])))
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
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bz = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	ch = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[44])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 66609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, E+124861, b)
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
	Fn3790(m, bx+66597, 66, bx+1905)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 66609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, J+124861, b+32)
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
	bN = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[45])))
	U = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[46])))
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
	f = Fn3820(m, z, az, ay)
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
	Fn3790(m, bi+66597, l, bi+1905)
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
	bG = Fn3872(m, l3, af, b+64, b+56, l2, D, bF+66609)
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
	bB = Fn3872(m, l3, af, b+64, b+56, l2, D, bA+66609)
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
	at = Fn3802(m, U)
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
	Y = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[47])))
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		aF = Y
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[47])))
	aF = bW
ab:
	c = aF
	e = 0
n:
	aG = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[45])))
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[48])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[49])))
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
	q = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[50])))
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
	a2 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[47])))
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
	G = Fn3887(m, c, d)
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
	aJ = Fn3802(m, Z)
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
	a4 = Fn3874(m, cd)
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
func Fn4236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b6 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[52])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 23215
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+124861, b)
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
	Fn4121(m, bt+23200, 244, bt+3506)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 23215
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, I+124861, b+32)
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
	aq = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[53])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[54])))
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
	Fn4121(m, be+23200, ad, be+3506)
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
	bB = Fn4214(m, l3, ag, b+64, b+80, l2, w, bA+23215)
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
	bw = Fn4214(m, l3, ag, b+64, b+80, l2, w, bv+23215)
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
	Fn4121(m, bd+23200, 245, bd+3506)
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
	h = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[55])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[56])))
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
	Fn4121(m, bc+23200, o, bc+3506)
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
	B = Fn4130(m, i, z, A)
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
	E = Fn4130(m, j, C, D)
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
func Fn4244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var am, bB, b, bC, P, Q, an, bD, bE, r, E, bF, bG, bH, F, ao int32
	var d, bI, ap, bJ, aq, bK, G, bL, bM, bN, ar, as, bO, h, bP, bQ int32
	var bR, bS, at, au, av, aw, ax, bT, ay, bU, az, bV, bW, i, aA, aB int32
	var R, bX, bY, c, aC, S, aD, aE, aF, bZ, b0, b1, b2, aG, aH, T int32
	var b3, b4, aI, aJ, aK, aL, b5, aM, b6, aN, b7, b8, b9, ca, aO, aP int32
	var aQ, cb, cc, aR, aS, aT, e, cd, aU, ce, cf, cg, ch, U, ci, f int32
	var cj, ck, aV, cl, V, aW, cm, W, aX, X, l, cn, co, cp, cq, cr int32
	var H, aY, aZ, cs, I, Y, a0, a1, a2, a3, a4, x, a5, a6, Z, aa int32
	var ab, ct, cu, ac, a7, cv, cw, y, cx, cy, ad, g, a8, a9, ba, bb int32
	var ae, cz, cA, n, cB, cC, af, ag, bc, bd, be, bf, ah, z, bg, bh int32
	var cD, cE, A, bi, bj, ai, bk, bl, bm, bn, bo, o, s, p, q, bp int32
	var bq, br, bs, bt, bu, bv, u, v, j, k, bw, J, aj, cF, ak, al int32
	var K, bx, L, N, w, t, O, by, bz, bA, B, C int32
	var cG int64
	var D float64
	_, _ = bH, bN
	am = 0
	bB = m.G0
	b = bB - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = am
	bC = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(bC)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cG
	if l3 == am {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto c
	}
	if P == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 63427
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 125320
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+124861, b)
	a = m.M
c:
	bA = m.G1
	Fn4121(m, bA+63410, 297, bA+3506)
	a = m.M
	B = 0
	C = b
f:
	m.G0 = C + 64
	return B
n:
	if h != 0 {
		goto F
	}
	j = 0
	k = 298
b:
	bw = m.G1
	Fn4121(m, bw+63410, k, bw+3506)
	a = m.M
	J = j
	aj = 0
G:
	if J == 0 {
		L = b
		N = aj
		goto h
	}
	cF = *(*int32)(unsafe.Add(a, uint32(J)))
	ak = J
	al = cF
	K = aj
H:
	if 1073741823 < al {
		L = b
		N = K
		goto h
	}
	bx = al + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bx
	if bx != 0 {
		L = b
		N = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	L = b
	N = K
h:
	w = N
	t = L
o:
	O = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if O == 0 {
		B = w
		C = t
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		B = w
		C = t
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		B = w
		C = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	B = w
	C = t
	goto f
I:
	bO = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	h = bO
	goto n
J:
	if r == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ar {
		goto c
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = as
	if as != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
i:
	bI = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[54])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aq == 0 {
		goto I
	}
	bK = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	h = bK
	goto n
l:
	if l2 != 1 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	d = F
	goto i
m:
	bD = m.G1
	bE = Fn4214(m, l3, l1+l2<<2, b+56, b+52, l2, P, bD+63427)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bE < 0 {
		goto J
	}
	if l2 != 0 {
		d = r
		goto i
	}
	if r != 0 {
		d = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 63427
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 125320
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, E+124861, b+32)
	a = m.M
	goto c
D:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto m
F:
	bP = m.G18
	if h == bP {
		goto p
	}
	bQ = m.G17
	if h == bQ {
		goto p
	}
	bR = m.G5
	if h != bR {
		goto M
	}
p:
	bS = m.G18
	av = base.B2i32(h == bS)
N:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto q
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if av == 0 {
		goto O
	}
	bT = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[54])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if az == 0 {
		goto P
	}
	bV = m.T0[az].(func(*base.Module, int32, int32) int32)(m, d, ay)
	a = m.M
	i = bV
Q:
	aA = 299
	if i != 0 {
		goto R
	}
	j = 0
	k = aA
	goto b
d:
	j = u
	k = v
	goto b
r:
	m.Env.X_Py_Dealloc(m, bv)
	a = m.M
	u = bt
	v = bu
	goto d
e:
	bp = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if q == 0 {
		u = o
		v = p
		goto d
	}
	br = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < br {
		u = o
		v = p
		goto d
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bs
	if bs != 0 {
		j = o
		k = p
		goto b
	}
	bt = o
	bu = p
	bv = q
	goto r
M:
	at = 0
	au = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if at <= au {
		av = au
		goto N
	}
	o = at
	s = h
	p = 298
	q = 0
	goto e
t:
	if aL != 0 {
		goto S
	}
	b5 = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[54])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aN == 0 {
		goto T
	}
	b7 = m.G5
	b8 = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, d, aM, b7)
	a = m.M
	aO = b8
U:
	if 0 <= aO {
		goto V
	}
	j = c
	k = 301
	goto b
O:
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aH + 1
W:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aI = m.Env.PyObject_VectorcallMethod(m, b4, b+56, int32(-2147483647), T)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if aI != 0 {
		w = aI
		t = b
		goto o
	}
	j = T
	k = 308
	goto b
P:
	bW = m.Env.PyObject_GetAttr(m, d, ay)
	a = m.M
	i = bW
	goto Q
R:
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
X:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bY, b+56, int32(-2147483647), R)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aC {
		goto j
	}
	S = aC + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		aE = S
		goto Y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD
Y:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	if c == 0 {
		j = R
		k = aA
		goto b
	}
	bZ = m.G18
	if c == bZ {
		goto v
	}
	b0 = m.G17
	if c == b0 {
		goto v
	}
	b1 = m.G5
	if c != b1 {
		goto Z
	}
v:
	b2 = m.G18
	aL = base.B2i32(c == b2)
	goto t
Z:
	aG = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aG {
		aL = aG
		goto t
	}
	j = c
	k = 300
	goto b
S:
	e = Fn4131(m, c, -1, 1)
	a = m.M
	if e != 0 {
		goto aa
	}
	j = c
	k = 303
	goto b
T:
	b9 = m.G5
	ca = m.Env.PyObject_SetAttr(m, d, aM, b9)
	a = m.M
	aO = ca
	goto U
V:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
ab:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aQ
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aR = m.Env.PyObject_VectorcallMethod(m, cc, b+56, int32(-2147483647), aQ)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if aR != 0 {
		J = c
		aj = aR
		goto G
	}
	j = c
	k = 302
	goto b
aa:
	cd = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[60])))
	ce = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if ce == 0 {
		cf = m.G1
		cg = m.G21
		ch = *(*int32)(unsafe.Add(a, uint32(cg)))
		m.Env.PyErr_SetString(m, ch, cf+66626)
		a = m.M
		o = c
		s = e
		p = 303
		q = 0
		goto e
	}
	U = 303
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+16)))
	f = m.Env.PyLong_FromLong(m, ci)
	a = m.M
	if f == 0 {
		o = c
		s = e
		p = U
		q = 0
		goto e
	}
	cj = m.G5
	if f != cj {
		goto ac
	}
	ck = m.G5
	if e != ck {
		goto x
	}
	g = 0
a:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		goto ad
	}
	ae = 304
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[61])))
	n = Fn4118(m, cA)
	a = m.M
	if n == 0 {
		u = c
		v = ae
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cC = m.G12
	if cB == cC {
		goto ae
	}
	ah = 0
	z = n
	bg = b + 60
	bh = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ah
	cD = m.G1
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cE
	A = Fn4130(m, z, bg, bh)
	a = m.M
	Fn4106(m, ah)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bi {
		goto A
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bj
	if bj != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if A == 0 {
		u = c
		v = ae
		goto d
	}
	ai = 0
	Fn4169(m, A, ai, ai, ai)
	a = m.M
	bk = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bk {
		u = c
		v = ae
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bl
	bm = 304
	if bl != 0 {
		j = c
		k = bm
		goto b
	}
	bt = c
	bu = bm
	bv = A
	goto r
k:
	g = base.B2i32(ad != 0)
	goto a
ag:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ad = cx - cy
	goto k
g:
	if y < 0 {
		o = c
		s = e
		p = U
		q = f
		goto e
	}
	g = y
	goto a
x:
	cv = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	cw = Fn4224(m, cv)
	a = m.M
	y = cw
	goto g
ac:
	if e == f {
		g = 0
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cl = m.G10
	if aV != cl {
		goto ah
	}
	D = *(*float64)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 15 < uint32(V) {
		goto ai
	}
	aW = 1
	cm = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if base.F64_ne(D, base.F64_convert_i32_s(cm*(aW-V&3))) != 0 {
		g = aW
		goto a
	}
	g = 0
	goto a
ah:
	cs = m.G26
	if aV != cs {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if I != Y {
		goto aj
	}
	x = int32(uint32(I) >> 3)
ak:
	a5 = 0
	if x == a5 {
		g = a5
		goto a
	}
	if x == 1 {
		goto ag
	}
	a6 = x<<2 + 8
	Z = x
	aa = e + a6
	ab = f + a6
al:
	ct = *(*int32)(unsafe.Add(a, uint32(aa)))
	cu = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = ct - cu
	if uint32(Z) < 2 {
		ad = ac
		goto k
	}
	a7 = -4
	if ac == 0 {
		Z = Z + -1
		aa = aa + a7
		ab = ab + a7
		goto al
	}
	ad = ac
	goto k
ai:
	W = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(D)<<1) {
		g = W
		goto a
	}
	aX = V & 3
	if base.F64_ge(D, float64(0)) == 0 {
		goto am
	}
	X = 1
	if uint32(X) < uint32(aX) {
		g = X
		goto a
	}
	if base.F64_lt(D, float64(1.073741824e+09)) != 0 {
		g = X
		goto a
	}
an:
	l = m.Env.PyObject_RichCompare(m, e, f, int32(3))
	a = m.M
	if l == 0 {
		o = c
		s = e
		p = U
		q = f
		goto e
	}
	cn = m.G18
	if l == cn {
		goto B
	}
	co = m.G17
	if l == co {
		goto B
	}
	cp = m.G5
	if l != cp {
		goto ao
	}
B:
	cq = m.G18
	H = base.B2i32(l == cq)
ap:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		y = H
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		y = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	y = H
	goto g
am:
	if aX == 0 {
		g = W
		goto a
	}
	if base.F64_gt(D, float64(-1.073741824e+09)) != 0 {
		g = W
		goto a
	}
	goto an
ao:
	cr = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	H = cr
	goto ap
aj:
	a0 = 3
	a1 = I & a0
	if a1 != Y&a0 {
		g = 1
		goto a
	}
	a2 = 1
	a3 = 3
	a4 = int32(uint32(I) >> (uint(a3) % 32))
	if base.B2i32(a4-int32(uint32(Y)>>(uint(a3)%32)) != 0)&base.B2i32(a1 != a2) != 0 {
		g = a2
		goto a
	}
	x = a4
	goto ak
ad:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		w = c
		t = b
		goto o
	}
	bo = bn + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	ak = c
	al = bo
	K = c
	goto H
ae:
	af = *(*int32)(unsafe.Add(a, uint32(n)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(n)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = bc + 1
aq:
	bd = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bd {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bd + 1
ar:
	be = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < be {
		goto C
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bf
	if bf != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	ah = ag
	z = af
	bg = b + 56
	bh = 2
	goto af
}
func Fn4294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bI = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bI
	cv = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 58213
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 27635
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, L+124861, b)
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
	Fn4121(m, bG+58197, 518, bG+3506)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = T + 58213
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = T + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = T + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, T+124861, b+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[65])))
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
	Fn4121(m, bw+58197, f, bw+3506)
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
	bP = Fn4214(m, l3, aj, b+56, b+72, l2, K, bO+58213)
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
	bK = Fn4214(m, l3, aj, b+56, b+72, l2, K, bJ+58213)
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
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[66])))
	if b4 == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aC
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[67])))
	h = Fn4130(m, b6, b+60, -2147483647)
	a = m.M
	if h == aC {
		goto z
	}
	b7 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[68])))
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
	aL = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[68])))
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
	Fn4169(m, cc, ae, ae, ae)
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[69])))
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
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[70])))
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
	a1 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[68])))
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
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[67])))
	q = Fn4130(m, cq, b+60, -2147483647)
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
func Fn4317(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bx = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[64])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 7130
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, y+124861, b)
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
	Fn4121(m, bv+7114, 1018, bv+3506)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 7130
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, L+124861, b+32)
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
	am = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[71])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[72])))
	X = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[73])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[70])))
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
	Fn4121(m, bl+7114, e, bl+3506)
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
	bE = Fn4214(m, l3, ac, b+64, b+56, l2, x, bD+7130)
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
	bz = Fn4214(m, l3, ac, b+64, b+56, l2, x, by+7130)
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
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[74])))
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
	bZ = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[72])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[75])))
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[72])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[76])))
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
	r = Fn4233(m, f, g, 0)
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
	aw = Fn4134(m, X)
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
	aG = Fn4134(m, Y)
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
	aK = Fn4134(m, Z)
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
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[70])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[77])))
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
func Fn4418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bC, b, bD, O, P, ad, bE, bF, i, G, bG, bH, bI, H, ae int32
	var d, af, bJ, Q, bK, y, ag, I, bL, bM, bN, ah, ai, aj, bO, bP int32
	var bQ, ak, g, al, am, bR, bS, an, z, ao, ap, bT, bU, R, S, aq int32
	var ar, as, at, A, au, r, av, bV, bW, c, aw, ax, ay, az, aA, aB int32
	var aC, bX, bY, aD, bZ, T, aE, aF, U, b0, b1, b2, b3, aG, aH, aI int32
	var b4, b5, b6, aJ, V, aK, aL, W, B, aM, aN, f, aO, aP, aQ, b7 int32
	var aR, C, aS, b8, b9, aT, aU, aV, aW, aX, aY, ca, aZ, cb, cc, cd int32
	var a0, e, a1, ce, X, cf, D, a2, a3, cg, ch, ci, a4, j, Y, a5 int32
	var a6, a7, a8, cj, ck, J, cl, cm, E, Z, a9, ba, cn, bb, co, bc int32
	var cp, cq, k, l, bd, be, cr, bf, cs, bg, ct, cu, n, cv, bh, bi int32
	var bj, bk, bl, bm, bn, o, bo, s, p, t, u, bp, bq, K, v, L int32
	var q, br, bs, bt, bu, bv, aa, bw, ab, w, x, bx, by, h, N, bz int32
	var bA, bB, F int32
	var cw int64
	_, _, _, _, _ = bI, bN, b3, b6, cd
	ac = 0
	bC = m.G0
	b = bC - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ac
	bD = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(bD)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cw
	if l3 == ac {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = I + 6651
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I + 125320
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, I+124861, b+48)
	a = m.M
b:
	bB = m.G1
	Fn4121(m, bB+6633, 1791, bB+3506)
	a = m.M
	F = 0
g:
	m.G0 = b + 128
	return F
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		F = h
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bz {
		F = h
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bA
	if bA != 0 {
		F = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	F = h
	goto g
h:
	bx = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bx {
		h = w
		goto c
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = by
	if by != 0 {
		h = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	h = w
	goto c
p:
	bw = m.G1
	Fn4121(m, bw+6633, bv, bw+3506)
	a = m.M
	ab = 0
	if aa == ab {
		h = ab
		goto c
	}
	w = ab
	x = aa
	goto h
i:
	br = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < br {
		goto q
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bs
	if bs != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if q == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
j:
	bv = K
	aa = L
	goto p
d:
	bp = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	if u == 0 {
		bv = s
		aa = t
		goto p
	}
	K = s
	v = u
	L = t
	q = 0
	goto i
e:
	a1 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[72])))
	X = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[82])))
	cf = *(*int32)(unsafe.Add(a, uint32(X)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ce, X, cf)
	a = m.M
	if D == 0 {
		goto L
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		j = D
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a2 + 1
	j = D
s:
	Y = 0
	a5 = Fn4342(m, e, j)
	a = m.M
	if Y <= a5 {
		goto M
	}
	s = 1793
	p = j
	t = e
	u = Y
	goto d
f:
	a0 = m.G1
	Fn4121(m, a0+6633, 1792, a0+3506)
	a = m.M
	h = 0
	goto c
k:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < al {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = al + 1
N:
	am = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	an = 0
	z = m.Env.PyObject_VectorcallMethod(m, bS, b+112, int32(-2147483646), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if z != 0 {
		goto O
	}
	K = 1792
	v = g
	L = 0
	q = an
	goto i
P:
	aj = m.Env.PyErr_Occurred(m)
	a = m.M
	if aj == 0 {
		goto Q
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aj, bP)
	a = m.M
	if bQ == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	ak = Fn4134(m, Q)
	a = m.M
	if ak == 0 {
		goto f
	}
	g = ak
	goto k
R:
	if i == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	af = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[72])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	bK = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, Q, bK)
	a = m.M
	if y == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		g = y
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ag + 1
	g = y
	goto k
n:
	if l2 != 1 {
		goto K
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	d = H
	goto l
o:
	bE = m.G1
	bF = Fn4214(m, l3, l1+l2<<2, b+112, b+108, l2, O, bE+6651)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bF < 0 {
		goto R
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G + 6651
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G + 125320
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, G+124861, b+80)
	a = m.M
	goto b
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto o
O:
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bU = m.G12
	if bT == bU {
		goto U
	}
	A = g
	au = b + 116
	r = 0
	av = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = z
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bW
	c = Fn4130(m, A, au, av)
	a = m.M
	if r == 0 {
		goto m
	}
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	if c == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G13
	if aC == bX {
		goto W
	}
	bY = m.G14
	if aC != bY {
		goto X
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD != 1 {
		U = aD
		goto w
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bZ)))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if aE <= 1073741823 {
		aL = aE
		W = T
		goto x
	}
	B = T
y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		e = B
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN == 0 {
		aV = c
		aW = B
		goto z
	}
	e = B
	goto e
U:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	ar = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ar + 1
Z:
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
	A = R
	au = b + 112
	r = S
	av = 3
	goto V
aa:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	ca = Fn4263(m)
	a = m.M
	if ca != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aZ + 27635
	cb = m.G9
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, aZ+53039, b+32)
	a = m.M
	goto f
z:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	e = aW
	goto e
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	C = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if C == 0 {
		goto aa
	}
	aS = 0
	b8 = m.T0[aR].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b9 = Fn4268(m, b8, 1)
	a = m.M
	if aS <= b9 {
		goto ac
	}
	K = 1792
	v = C
	L = aS
	q = f
	goto i
D:
	aO = 0
	s = 1792
	p = c
	t = aO
	u = aO
	goto d
X:
	f = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if f != 0 {
		goto ab
	}
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(W))) = aL + 1
	B = W
	goto y
ad:
	V = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aK {
		B = V
		goto y
	}
	aL = aK
	W = V
	goto x
w:
	if U < 2 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	b0 = m.G1
	b1 = m.G9
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, b0+124945, b)
	a = m.M
	goto D
W:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aF == 1 {
		goto ad
	}
	U = aF
	goto w
ae:
	aG = 0
	if U < aG {
		aJ = aG
		goto af
	}
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aI + 27635
	b4 = m.G9
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, aI+53039, b+16)
	a = m.M
	aJ = aH
af:
	s = 1792
	p = c
	t = aJ
	u = 0
	goto d
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		e = C
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		e = C
		goto e
	}
	aV = f
	aW = C
	goto z
a:
	bo = m.G1
	Fn4121(m, bo+6633, o, bo+3506)
	a = m.M
	w = 0
	x = e
	goto h
L:
	a3 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a3 == 0 {
		goto E
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, a3, ch)
	a = m.M
	if ci != 0 {
		goto ag
	}
	o = 1793
	goto a
E:
	a4 = Fn4134(m, X)
	a = m.M
	if a4 != 0 {
		j = a4
		goto s
	}
	o = 1793
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
F:
	if a5 == 0 {
		goto ah
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a8
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	J = 1794
	cl = m.G9
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	E = Fn4130(m, cm, b+116, -2147483647)
	a = m.M
	if E == a8 {
		o = J
		goto a
	}
	Z = 0
	Fn4169(m, E, Z, Z, Z)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a9 {
		o = J
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ba
	if ba != 0 {
		o = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = J
	goto a
ah:
	cn = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[84])))
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if bc == 0 {
		goto ai
	}
	cp = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, d, bb)
	a = m.M
	k = cp
aj:
	if k != 0 {
		goto ak
	}
	o = 1795
	goto a
ai:
	cq = m.Env.PyObject_GetAttr(m, d, bb)
	a = m.M
	k = cq
	goto aj
ak:
	l = Fn4131(m, k, -1, 1)
	a = m.M
	if l == 0 {
		s = 1795
		p = k
		t = e
		u = Y
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto G
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	cr = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[68])))
	cs = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cs)+72))
	if bg == 0 {
		goto al
	}
	ct = m.T0[bg].(func(*base.Module, int32, int32) int32)(m, d, bf)
	a = m.M
	n = ct
am:
	if n != 0 {
		goto an
	}
	K = 1795
	v = l
	L = e
	q = 0
	goto i
al:
	cu = m.Env.PyObject_GetAttr(m, d, bf)
	a = m.M
	n = cu
	goto am
an:
	cv = m.Env.PyObject_SetItem(m, n, e, l)
	a = m.M
	if !(0 <= cv) {
		s = 1795
		p = n
		t = e
		u = l
		goto d
	}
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
	bj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bj {
		goto I
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bk
	if bk != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
I:
	bl = m.G5
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < bm {
		w = bl
		x = e
		goto h
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = bm + 1
	w = bn
	x = e
	goto h
}
func Fn4608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, am, bw, G, an, V, ao, W, ap, bx, by, X, aq, Y, ar int32
	var H, bz, bA, bB, bC, bD, as, Z, aa, at, bE, au, av, ab, s, t int32
	var bF, bG, bH, bI, aw, w, g, f, n, bJ, ac, o, bK, ax, ad, ay int32
	var ae, az, bL, x, h, i, bM, aA, bN, aB, bO, bP, e, aC, aD, aE int32
	var aF, bQ, bR, bS, bT, p, aG, aH, aI, I, aJ, aK, aL, aM, aN, aO int32
	var af, bU, bV, bW, ag, y, bX, u, aP, aQ, aR, ah, aS, aT, ai, aU int32
	var aV, aj, aW, aX, bY, bZ, b0, z, b1, b2, b3, ak, q, J, b4, b5 int32
	var b6, aY, v, b7, b8, A, aZ, a0, a1, b9, ca, B, a2, a3, C, cb int32
	var a4, a5, c, d, cc, cd, ce, K, a6, a7, j, D, L, a8, a9, N int32
	var ba, bb, O, bc, bd, P, be, bf, Q, bg, bh, bi, bj, bk, al, bl int32
	var k, l, bm, bn, r, R, bo, bp, E, S, cf, cg, ch, T, bq, br int32
	var U, bs, bt, bu, F int32
	var ci int64
	_, _ = bB, ch
	bv = m.G0
	b = bv - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	am = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	ci = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto d
	}
	if G == 0 {
		goto s
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto t
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 27635
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, H+124861, b)
	a = m.M
e:
	U = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if U == 0 {
		goto i
	}
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bs {
		goto i
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bt
	if bt != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
i:
	bu = m.G1
	Fn4518(m, bu+97268, 194, bu+3249)
	a = m.M
	F = 0
f:
	m.G0 = b + 128
	return F
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	S = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = S + 97431
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = S + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = S + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, S+124861, b+32)
	a = m.M
	goto d
J:
	E = s + 2
	goto b
K:
	E = s + 3
	goto b
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(n)+92))
	ac = bJ
L:
	o = *(*int32)(unsafe.Add(a, uint32(ac)))
	if o == 0 {
		goto M
	}
	bK = m.G5
	if o != bK {
		goto N
	}
M:
	ax = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ax != 0 {
		ac = ax
		goto L
	}
	ad = 0
	x = ad
	h = ad
	i = ad
O:
	bM = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[87])))
	bN = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aB == 0 {
		goto P
	}
	bO = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	e = bO
Q:
	if e == 0 {
		goto u
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+56))
	if aE == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF == 0 {
		goto v
	}
	bQ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, e, w)
	a = m.M
	p = bQ
w:
	if p == 0 {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aI = *(*int32)(unsafe.Add(a, uint32(n)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = x
	if I == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if h == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if i == 0 {
		k = p
		l = g
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		k = p
		l = g
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		k = p
		l = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = p
	l = g
c:
	bm = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bm {
		r = k
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bn
	if bn != 0 {
		r = k
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	r = k
l:
	R = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if R == 0 {
		F = r
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bo {
		F = r
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bp
	if bp != 0 {
		F = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	F = r
	goto f
y:
	as = (2 - l2) & 3
	if as == 0 {
		ab = l2
		goto R
	}
	Z = l2
	aa = b + 80 + l2<<2
	at = as
S:
	bE = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bE == 0 {
		E = Z
		goto b
	}
	au = Z + 1
	av = at + -1
	if av != 0 {
		Z = au
		aa = aa + 4
		at = av
		goto S
	}
	ab = au
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	s = ab
	t = b + 80 + ab<<2
T:
	bF = *(*int32)(unsafe.Add(a, uint32(t)))
	if bF == 0 {
		E = s
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bG != 0 {
		goto U
	}
	E = s + 1
	goto b
G:
	bC = m.G1
	bD = Fn4602(m, l3, an, b+64, b+80, l2, G, bC+97431)
	a = m.M
	if bD < 0 {
		goto d
	}
	goto y
s:
	if l2 != 2 {
		goto I
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	goto g
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bx = m.G1
	by = Fn4602(m, l3, an, b+64, b+80, l2, G, bx+97431)
	a = m.M
	if by < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
H:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto t
U:
	bH = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bH == 0 {
		goto J
	}
	bI = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bI == 0 {
		goto K
	}
	aw = s + 4
	if aw != 2 {
		s = aw
		t = t + 16
		goto T
	}
	goto g
N:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ay + 1
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
aa:
	bL = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	x = o
	h = ae
	i = bL
	goto O
P:
	bP = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	e = bP
	goto Q
u:
	Fn4501(m, e)
	a = m.M
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = af
	bU = m.G36
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = Fn4611(m, n, bV)
	a = m.M
	if bW != 0 {
		goto ab
	}
	Fn4612(m, n, h, x, i)
	a = m.M
	j = af
	D = 196
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if L == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if N == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto o
	}
	bc = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bc {
		goto o
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bd
	if bd != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if P == 0 {
		goto p
	}
	be = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < be {
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bf
	if bf != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto q
	}
	bg = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bg {
		goto q
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bh
	if bh != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
q:
	if j == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		goto r
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	bk = m.G1
	Fn4518(m, bk+97268, D, bk+3249)
	a = m.M
	al = 0
	bl = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bl == al {
		r = al
		goto l
	}
	k = al
	l = bl
	goto c
v:
	if aD == 0 {
		goto ac
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if bR != 0 {
		bS = Fn4609(m, e, w)
		a = m.M
		p = bS
		goto w
	}
ac:
	bT = Fn4610(m, e, w)
	a = m.M
	p = bT
	goto w
ab:
	ag = m.G1
	Fn4518(m, ag+97268, 196, ag+3249)
	a = m.M
	Fn4613(m, n, b+120, b+124, b+116)
	a = m.M
	y = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn4614(m, y, b+112, b+108, b+104)
	a = m.M
	bX = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[88])))
	u = Fn4512(m, bX)
	a = m.M
	if u == 0 {
		goto z
	}
	aP = Fn4615(m, u, w)
	a = m.M
	if aP == 0 {
		goto z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aS = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ah))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
B:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+120))
	aU = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
C:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	aW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
D:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4612(m, y, bY, bZ, b0)
	a = m.M
	Fn4612(m, n, h, x, i)
	a = m.M
	k = aP
	l = g
	goto c
z:
	Fn4501(m, u)
	a = m.M
	z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = z
	b1 = m.G36
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn4611(m, y, b2)
	a = m.M
	if b3 != 0 {
		goto ad
	}
	c = z
	d = 199
a:
	cc = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cd = *(*int32)(unsafe.Add(a, uint32(b)+108))
	ce = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Fn4612(m, y, cc, cd, ce)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Fn4612(m, n, h, x, i)
	a = m.M
	if K == 0 {
		j = c
		D = d
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		j = c
		D = d
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		j = c
		D = d
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	j = c
	D = d
	goto h
ad:
	ak = m.G1
	Fn4518(m, ak+97268, 199, ak+3249)
	a = m.M
	Fn4613(m, y, b+96, b+100, b+92)
	a = m.M
	q = 201
	J = m.Env.PyObject_Repr(m, w)
	a = m.M
	if J == 0 {
		c = z
		d = q
		goto a
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[89])))
	b5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	b6 = m.G27
	if b5 == b6 {
		v = J
		goto ae
	}
	aY = Fn4616(m, J, b4)
	a = m.M
	if aY == 0 {
		c = z
		d = q
		goto a
	}
	v = aY
ae:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[90])))
	A = m.Env.PyUnicode_Concat(m, b8, v)
	a = m.M
	if A == 0 {
		c = v
		d = q
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto E
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	b9 = m.G4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	B = Fn4517(m, ca, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if B == 0 {
		c = a1
		d = q
		goto a
	}
	C = 0
	cb = m.G5
	Fn4551(m, B, C, C, cb)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		c = C
		d = q
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		c = C
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	d = q
	goto a
}
func Fn5139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bH, b, bI, Q, R, ak, bJ, bK, k, G, bL, bM, bN, H, al int32
	var d, am, bO, S, bP, y, an, I, bQ, bR, bS, ao, ap, aq, bT, bU int32
	var bV, ar, as, f, bW, bX, T, U, at, au, av, aw, z, ax, t, ay int32
	var e, az, aA, aB, aC, bY, bZ, b0, b1, aD, aE, aF, aG, aH, l, b2 int32
	var V, n, b3, aI, W, aJ, X, aK, b4, J, o, p, b5, aL, b6, aM int32
	var b7, b8, u, b9, ca, cb, K, aN, aO, aP, aQ, cc, Y, cd, A, aR int32
	var aS, L, aT, aU, aV, aW, aX, aY, aZ, ce, cf, cg, a0, g, ch, ci int32
	var Z, aa, a1, a2, a3, a4, a5, B, v, a6, h, a7, a8, a9, ba, i int32
	var bb, bc, bd, cj, ab, ck, C, be, bf, cl, cm, cn, bg, j, co, cp int32
	var ac, ad, bh, bi, bj, bk, D, w, bl, bm, x, bn, bo, bp, bq, br int32
	var N, bs, bt, bu, bv, q, bw, ae, af, ag, bx, ah, O, E, by, bz int32
	var bA, bB, bC, ai, r, s, bD, bE, c, P, bF, bG, F int32
	var cq int64
	_, _ = bN, bS
	aj = 0
	bH = m.G0
	b = bH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	bI = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == aj {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto c
	}
	if Q == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 46170
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 125320
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, I+124861, b)
	a = m.M
c:
	as = m.G1
	Fn5020(m, as+46139, 308, as+1555)
	a = m.M
	F = 0
e:
	m.G0 = b + 64
	return F
a:
	P = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if P == 0 {
		F = c
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		F = c
		goto e
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		F = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	F = c
	goto e
d:
	bD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bD {
		c = s
		goto a
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bE
	if bE != 0 {
		c = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	c = s
	goto a
r:
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto s
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	if E == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	bC = m.G1
	Fn5020(m, bC+46139, bx, bC+1555)
	a = m.M
	ai = 0
	if ah == ai {
		c = ai
		goto a
	}
	r = ah
	s = ai
	goto d
g:
	bx = ae
	ah = af
	O = ag
	E = 0
	goto r
t:
	ae = 323
	af = h
	ag = i
	goto g
b:
	bw = m.G1
	Fn5020(m, bw+46139, q, bw+1555)
	a = m.M
	c = 0
	goto a
h:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G12
	if bW == bX {
		goto J
	}
	z = f
	ax = b + 60
	t = 0
	ay = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn5014(m, z, ax, ay)
	a = m.M
	if t == 0 {
		goto i
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto i
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	aB = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if e != 0 {
		goto L
	}
	q = 315
	goto b
M:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto v
	}
	bT = m.G22
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aq, bU)
	a = m.M
	if bV != 0 {
		goto N
	}
	q = 315
	goto b
O:
	if k == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
j:
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[92])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[93])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bO, S, bP)
	a = m.M
	if y == 0 {
		goto M
	}
	an = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < an {
		f = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = an + 1
	f = y
	goto h
p:
	if l2 != 1 {
		goto I
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	d = H
	goto j
q:
	bJ = m.G1
	bK = Fn5123(m, l3, l1+l2<<2, b+56, b+52, l2, Q, bJ+46170)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK < 0 {
		goto O
	}
	if l2 != 0 {
		d = k
		goto j
	}
	if k != 0 {
		d = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 46170
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 125320
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, G+124861, b+32)
	a = m.M
	goto c
H:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = R
	goto q
v:
	ar = Fn5023(m, S)
	a = m.M
	if ar != 0 {
		f = ar
		goto h
	}
	q = 315
	goto b
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
J:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
R:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
S:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	z = T
	ax = b + 56
	t = U
	ay = 2
	goto K
L:
	bY = m.G18
	if e == bY {
		goto x
	}
	bZ = m.G17
	if e == bZ {
		goto x
	}
	b0 = m.G5
	if e != b0 {
		goto T
	}
x:
	b1 = m.G18
	aF = base.B2i32(e == b1)
U:
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if aF != 0 {
		goto V
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	V = b2
W:
	n = *(*int32)(unsafe.Add(a, uint32(V)))
	if n == 0 {
		goto X
	}
	b3 = m.G5
	if n != b3 {
		goto Y
	}
X:
	aI = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if aI != 0 {
		V = aI
		goto W
	}
	W = 0
	J = W
	o = W
	p = W
Z:
	b5 = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[94])))
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aM == 0 {
		goto aa
	}
	b7 = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, d, aL)
	a = m.M
	u = b7
ab:
	if u != 0 {
		goto ac
	}
	b9 = m.G4
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = Fn5132(m, l, ca)
	a = m.M
	if cb == 0 {
		goto ad
	}
	K = *(*int32)(unsafe.Add(a, uint32(l)+88))
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = aN
	if K == aN {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aO {
		goto k
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = aP
	if aP != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	Fn5133(m, l, o, J, p)
	a = m.M
V:
	aQ = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[92])))
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[95])))
	cd = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cc, Y, cd)
	a = m.M
	if A == 0 {
		goto ae
	}
	aR = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aR {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aR + 1
	g = A
z:
	ch = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ci = m.G12
	if ch == ci {
		goto af
	}
	a5 = b + 60
	B = g
	v = 0
	a6 = -2147483647
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	h = Fn5014(m, B, a5, a6)
	a = m.M
	if v == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if h != 0 {
		goto ah
	}
	q = 322
	goto b
T:
	aD = 0
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aD <= aE {
		aF = aE
		goto U
	}
	ae = 315
	af = aD
	ag = e
	goto g
ad:
	Fn5133(m, l, o, J, p)
	a = m.M
	q = 317
	goto b
ae:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto B
	}
	ce = m.G22
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_GivenExceptionMatches(m, aZ, cf)
	a = m.M
	if cg != 0 {
		goto ai
	}
	q = 322
	goto b
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(l)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = J
	if L == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	if o == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	if p == 0 {
		c = u
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		c = u
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		c = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = u
	goto a
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ + 1
aj:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aK {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aK + 1
ak:
	b4 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	J = n
	o = X
	p = b4
	goto Z
aa:
	b8 = m.Env.PyObject_GetAttr(m, d, aL)
	a = m.M
	u = b8
	goto ab
B:
	a0 = Fn5023(m, Y)
	a = m.M
	if a0 != 0 {
		g = a0
		goto z
	}
	q = 322
	goto b
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1 + 1
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a2 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a2 + 1
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a5 = b + 56
	B = Z
	v = aa
	a6 = 2
	goto ag
ah:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		bb = m.G1
		Fn5020(m, bb+46139, 323, bb+1555)
		a = m.M
		r = h
		s = 0
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bc {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bc + 1
an:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = d
	bd = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[92])))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[96])))
	ck = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ab, ck)
	a = m.M
	if C == 0 {
		goto ao
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		j = C
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = be + 1
	j = C
D:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G12
	if co == cp {
		goto ap
	}
	D = j
	w = 0
	bl = b + 60
	bm = -2147483647
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	x = Fn5014(m, D, bl, bm)
	a = m.M
	if w == 0 {
		goto o
	}
	bn = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bn {
		goto o
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bo
	if bo != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto E
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	br = 323
	if x == 0 {
		ae = br
		af = h
		ag = i
		goto g
	}
	N = m.Env.PyNumber_Add(m, i, x)
	a = m.M
	if N == 0 {
		bx = br
		ah = h
		O = i
		E = x
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bs {
		goto F
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bt
	if bt != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bu = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bu {
		r = h
		s = N
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bv
	if bv != 0 {
		r = h
		s = N
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = h
	s = N
	goto d
ao:
	bf = m.Env.PyErr_Occurred(m)
	a = m.M
	if bf == 0 {
		goto ar
	}
	cl = m.G22
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, bf, cm)
	a = m.M
	if cn == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	bg = Fn5023(m, ab)
	a = m.M
	if bg == 0 {
		goto t
	}
	j = bg
	goto D
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < bh {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = bh + 1
as:
	bi = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bi {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = bi + 1
at:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto G
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	D = ac
	w = ad
	bl = b + 56
	bm = 2
	goto aq
}
func Fn5173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 56062
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124861, b+16)
	a = m.M
b:
	br = m.G1
	Fn5020(m, br+56031, 743, br+1555)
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
	Fn5020(m, bk+56031, q, bk+1555)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[100])))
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
	Fn5020(m, a2+56031, 756, a2+1555)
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
	b4 = m.Env.PyErr_Format(m, b3, b1+36386, b)
	a = m.M
	goto u
d:
	aZ = m.G1
	Fn5020(m, aZ+56031, 755, aZ+1555)
	a = m.M
	l = 0
	goto e
j:
	ag = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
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
	x = Fn5014(m, w, ao, ap)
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
	o = Fn5014(m, y, ay, az)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101])))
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
	af = Fn5023(m, N)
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
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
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
	bv = Fn5123(m, l3, l1+l2<<2, b+72, b+68, l2, J, bu+56062)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 56062
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+124861, b+48)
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
	aj = Fn5023(m, O)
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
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
	aT = Fn5169(m)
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
func Fn5175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H + 56006
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = H + 125320
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, H+124861, b+16)
	a = m.M
b:
	br = m.G1
	Fn5020(m, br+55975, 778, br+1555)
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
	Fn5020(m, bk+55975, q, bk+1555)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[100])))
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
	Fn5020(m, a2+55975, 780, a2+1555)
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
	b4 = m.Env.PyErr_Format(m, b3, b1+36386, b)
	a = m.M
	goto u
d:
	aZ = m.G1
	Fn5020(m, aZ+55975, 779, aZ+1555)
	a = m.M
	l = 0
	goto e
j:
	ag = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[92])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[99])))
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
	x = Fn5014(m, w, ao, ap)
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
	o = Fn5014(m, y, ay, az)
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
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101])))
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
	af = Fn5023(m, N)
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
	bz = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[92])))
	N = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[98])))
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
	bv = Fn5123(m, l3, l1+l2<<2, b+72, b+68, l2, J, bu+56006)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 56006
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 125320
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+124861, b+48)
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
	aj = Fn5023(m, O)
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
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[102])))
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
	aT = Fn5169(m)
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
	z = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[104])))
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
func Fn5544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bx, b, ai, A, aj, P, ak, Q, al, R, am, by, bz, S, an int32
	var T, ao, U, ap, B, bA, bB, bC, bD, bE, aq, ar, V, W, bF, X int32
	var Y, n, o, bG, bH, bI, bJ, as, bK, at, bL, c, k, bM, au, bN int32
	var bO, p, av, aw, bP, ax, bQ, bR, u, v, ay, az, Z, aa, aA, aB int32
	var j, C, l, D, d, aC, aD, aE, aF, bS, bT, ab, bU, aG, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, b4, b5, E, f, b6, aH, b7, aI, b8 int32
	var b9, e, aJ, ac, ca, aK, aL, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, F, cm, G, ad, aM, g, aN, cn, co, aO, cp, cq, aP, aQ int32
	var aR, aS, aT, w, aU, aV, aW, aX, cr, cs, x, aY, aZ, ae, a0, a1 int32
	var a2, ct, a3, cu, a4, cv, cw, a5, af, a6, a7, a8, q, r, a9, ba int32
	var bb, bc, ag, bd, be, bf, bg, h, i, bh, s, t, bi, bj, H, bk int32
	var bl, I, bm, bn, J, bo, bp, y, K, cx, cy, cz, L, bq, br, N int32
	var bs, bt, O, bu, bv, bw, z int32
	var cA, cB int64
	_, _ = bC, cz
	ah = 0
	bx = m.G0
	b = bx - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ai = m.G1
	cA = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[105])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[106])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cB
	if l3 == ah {
		goto q
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto q
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 46648
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+124861, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	Fn5410(m, bw+46621, 159, bw+2478)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 46648
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	cx = m.G15
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = m.Env.PyErr_Format(m, cy, K+124861, b+32)
	a = m.M
	goto c
L:
	y = o + 2
	goto b
M:
	y = o + 3
	goto b
N:
	y = l2 + W
	goto b
f:
	bK = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[107])))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	k = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(k)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if au == 0 {
		goto O
	}
	bN = m.T0[au].(func(*base.Module, int32, int32) int32)(m, k, at)
	a = m.M
	p = bN
P:
	if p != 0 {
		goto Q
	}
	bg = 164
R:
	h = bg
	i = 0
a:
	bh = m.G1
	Fn5410(m, bh+46621, h, bh+2478)
	a = m.M
	s = 0
	t = i
t:
	if t == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		z = s
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		z = s
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = s
	goto e
u:
	aq = 3
	ar = l2 & aq
	if ar == aq {
		Y = l2
		goto S
	}
	V = b + 56 + l2<<2
	W = 0
T:
	bF = *(*int32)(unsafe.Add(a, uint32(V)))
	if bF == 0 {
		goto N
	}
	X = W + 1
	if ar^X != 3 {
		V = V + 4
		W = X
		goto T
	}
	Y = l2 + X
S:
	if uint32(l2) < 3 {
		goto f
	}
	n = b + 56 + Y<<2
	o = Y
U:
	bG = *(*int32)(unsafe.Add(a, uint32(n)))
	if bG == 0 {
		y = o
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bH != 0 {
		goto V
	}
	y = o + 1
	goto b
I:
	bD = m.G1
	bE = Fn5520(m, l3, aj, b+80, b+56, l2, A, bD+46648)
	a = m.M
	if bE < 0 {
		goto c
	}
	goto u
q:
	if l2 != 3 {
		goto K
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	goto f
r:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	by = m.G1
	bz = Fn5520(m, l3, aj, b+80, b+56, l2, A, by+46648)
	a = m.M
	if bz < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
s:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto r
J:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	goto s
V:
	bI = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bI == 0 {
		goto L
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bJ == 0 {
		goto M
	}
	as = o + 4
	if as != 3 {
		n = n + 16
		o = as
		goto U
	}
	goto f
O:
	bO = m.Env.PyObject_GetAttr(m, k, at)
	a = m.M
	p = bO
	goto P
Q:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	bP = m.G5
	if p != bP {
		af = 0
		goto w
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
ac:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G12
	if bQ == bR {
		goto ad
	}
	j = 0
	C = b + 84
	l = c
	D = -2147483646
l:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	d = Fn5407(m, l, C, D)
	a = m.M
	if j == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if d != 0 {
		goto ae
	}
	bg = 165
	goto R
y:
	h = 167
	i = d
	goto a
z:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	goto y
n:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		goto A
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	if q == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	ag = 167
	if r == 0 {
		h = ag
		i = d
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		h = ag
		i = d
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		h = ag
		i = d
		goto a
	}
	bf = r
	goto z
w:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		s = a6
		t = af
		goto t
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	s = a8
	t = af
	goto t
ad:
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
af:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
ag:
	Z = 3
	aa = b + 80
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		j = v
		C = aa
		l = u
		D = Z
		goto l
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		j = v
		C = aa
		l = u
		D = Z
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = v
	C = aa
	l = u
	D = Z
	goto l
ae:
	bS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+87)))
	if bT&16 != 0 {
		goto ah
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G27
	if ab != bU {
		goto ai
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = c
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
	f = c
B:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aI == 0 {
		goto aj
	}
	b8 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, d, aH)
	a = m.M
	e = b8
ak:
	aJ = 0
	if e != 0 {
		goto al
	}
	q = 0
	r = aJ
	goto n
ah:
	ct = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[107])))
	cu = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cu)+76))
	if a4 == 0 {
		goto am
	}
	cv = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, k, a3, d)
	a = m.M
	a5 = cv
an:
	if 0 <= a5 {
		af = d
		goto w
	}
	h = 169
	i = d
	goto a
ai:
	bV = m.G26
	if ab != bV {
		goto ao
	}
	bW = m.G26
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+44))
	bY = m.T0[bX].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = bY
C:
	if E == 0 {
		goto y
	}
	f = E
	goto B
ao:
	bZ = m.G10
	if ab == bZ {
		b0 = m.G10
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)+44))
		b2 = m.T0[b1].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		E = b2
		goto C
	}
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[109])))
	b5 = m.Env.PyObject_Format(m, c, b4)
	a = m.M
	E = b5
	goto C
aj:
	b9 = m.Env.PyObject_GetAttr(m, d, aH)
	a = m.M
	e = b9
	goto ak
al:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ca = m.G27
	if ac != ca {
		goto ap
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if aK <= 1073741823 {
		goto aq
	}
	g = e
p:
	aN = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cp = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aQ = 25
	aR = 31
	aS = 2
	aT = 7
	w = Fn5526(m, b+80, 4, cp+cq+44, aP<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aP)>>(uint(aS)%32))&aT|(aO<<(uint(aQ)%32)>>(uint(aR)%32)+int32(uint32(aO)>>(uint(aS)%32))&aT))
	a = m.M
	if w != 0 {
		goto ar
	}
	q = 0
	r = g
	goto n
D:
	if 1073741823 < ad {
		g = G
		goto p
	}
	aM = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		g = G
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = G
	goto p
ap:
	cb = m.G26
	if ac != cb {
		goto as
	}
	cc = m.G26
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+44))
	ce = m.T0[cd].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = ce
E:
	if F == 0 {
		q = e
		r = aJ
		goto n
	}
	cm = *(*int32)(unsafe.Add(a, uint32(e)))
	G = F
	ad = cm
	goto D
aq:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	G = e
	ad = aL
	goto D
as:
	cf = m.G10
	if ac == cf {
		cg = m.G10
		ch = *(*int32)(unsafe.Add(a, uint32(cg)+44))
		ci = m.T0[ch].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = ci
		goto E
	}
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[109])))
	cl = m.Env.PyObject_Format(m, e, ck)
	a = m.M
	F = cl
	goto E
ar:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	x = Fn5407(m, cs, b+76, -2147483647)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aY {
		goto H
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aZ
	if aZ != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
H:
	ae = 167
	if x == 0 {
		h = ae
		i = d
		goto a
	}
	a0 = 0
	Fn5443(m, x, a0, a0)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a1 {
		h = ae
		i = d
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a2
	if a2 != 0 {
		h = ae
		i = d
		goto a
	}
	bf = x
	goto z
am:
	cw = m.Env.PyObject_SetAttr(m, k, a3, d)
	a = m.M
	a5 = cw
	goto an
}
func Fn8957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bu, b, ae, bv, af, O, P, ag, Q, ah, bw, bx, ai, z, aj, R int32
	var by, A, bz, bA, bB, B, ak, al, C, am, S, T, an, D, ao, d int32
	var bC, k, ap, bD, bE, l, bF, aq, ar, as, bG, bH, bI, E, at, au int32
	var av, U, V, aw, ax, ay, az, n, q, aA, aB, c, aC, aD, aE, aF int32
	var h, r, bJ, bK, bL, W, F, aG, aH, bM, X, bN, s, aI, aJ, bO int32
	var bP, bQ, aK, i, t, bR, bS, bT, bU, G, aL, bV, f, bW, bX, Y int32
	var Z, aM, aN, aO, aP, aQ, o, u, aR, H, aS, aT, aU, aV, aW, aX int32
	var aY, e, bY, aZ, bZ, b0, b1, b2, b3, aa, ab, a0, a1, a2, a3, p int32
	var v, a4, a5, b4, w, a6, a7, a8, a9, b5, b6, I, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, x, bj, bk, J, bl, bm, ac, bn, b7, b8, b9 int32
	var j, bo, ca, ad, K, bp, g, L, bq, br, N, bs, bt, y int32
	var cb int64
	_, _, _, _, _ = bB, bF, bI, b1, b9
	bu = m.G0
	b = bu - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	ae = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bv
	cb = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto g
	}
	if O == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 72994
	bF = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto J
	}
	aq = l + 6745
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 1 {
		goto L
	}
	ar = 2
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	if l2 < 1 {
		goto N
	}
	as = l + 27635
O:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, l+124861, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	av = m.G1
	Fn8765(m, av+72939, 545, av+3787)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = n
	c = Fn8758(m, q, aA, aB)
	a = m.M
	if n == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aE {
		goto t
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aF
	if aF != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	if c == 0 {
		goto P
	}
	h = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if h != 0 {
		goto Q
	}
	ac = 550
u:
	bn = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bn + 75301
	b7 = m.G11
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, bn+62705, b+32)
	a = m.M
	j = ac
b:
	bo = m.G1
	Fn8765(m, bo+72939, j, bo+3787)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ca
	K = 0
R:
	if 1073741823 < ad {
		g = K
		goto e
	}
	bp = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		g = K
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = K
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if L == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if N == 0 {
		y = g
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		y = g
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		y = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	y = g
	goto d
S:
	U = *(*int32)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aw + 1
T:
	ax = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ax {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ax + 1
U:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	n = V
	q = U
	aA = b + 88
	aB = 2
	goto s
f:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ap + 1
V:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G12
	if bD == bE {
		goto S
	}
	n = 0
	q = d
	aA = b + 92
	aB = -2147483647
	goto s
p:
	switch l2 + -1 {
	case 0:
		S = 0
		goto w
	case 1:
		goto W
	default:
		goto I
	}
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ak {
		goto c
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = al
	if al != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
q:
	bw = m.G1
	bx = Fn8903(m, l3, l1+l2<<2, b+88, b+104, l2, O, bw+72994)
	a = m.M
	if bx < 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ai != 0 {
		R = ai
		goto X
	}
	z = *(*int32)(unsafe.Add(a, uint32(af)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	R = z
X:
	if l2 != 0 {
		d = R
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if by != 0 {
		d = R
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A + 72994
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A + 125320
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+124861, b+64)
	a = m.M
	goto g
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = Q
	goto q
H:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = P
	goto r
w:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < an {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = an + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	if S != 0 {
		d = S
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ao + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = D
	d = D
	goto f
W:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = am + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = C
	S = C
	goto w
J:
	aq = l + 7219
	goto K
L:
	ar = 1
	goto M
N:
	as = l + 125320
	goto O
x:
	bj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	J = 551
	if x == 0 {
		j = J
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		j = J
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		j = J
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	j = J
	goto b
k:
	x = 0
	goto x
a:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh <= 1073741823 {
		goto ae
	}
	g = c
	goto e
z:
	m.Env.X_Py_Dealloc(m, bg)
	a = m.M
	goto a
l:
	bY = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if bY != 0 {
		goto af
	}
	aZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aZ + 75301
	bZ = m.G11
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_Format(m, b0, aZ+62705, b+48)
	a = m.M
	x = e
	goto x
P:
	aY = m.G1
	Fn8765(m, aY+72939, 549, aY+3787)
	a = m.M
	g = 0
	goto e
Q:
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r < 1073741824 {
		goto ag
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+84))
	F = bK
m:
	if F&536870912 == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
ai:
	aH = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[114])))
	X = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[115])))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bM, X, bN)
	a = m.M
	if s == 0 {
		goto aj
	}
	aI = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aI {
		e = s
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aI + 1
	e = s
	goto l
ag:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	W = *(*int32)(unsafe.Add(a, uint32(bL)+84))
	if r == 1073741823 {
		F = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	if r != 0 {
		F = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	F = W
	goto m
ah:
	i = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if i != 0 {
		goto ak
	}
	ac = 552
	goto u
aj:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto al
	}
	bO = m.G22
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aJ, bP)
	a = m.M
	if bQ == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aK = Fn8768(m, X)
	a = m.M
	if aK != 0 {
		e = aK
		goto l
	}
	goto k
ak:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if t < 1073741824 {
		goto am
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if bS == 0 {
		goto a
	}
an:
	G = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if G != 0 {
		goto ao
	}
	ac = 554
	goto u
am:
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	bT = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if t == 1073741823 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if bU == 0 {
		goto a
	}
	goto an
ao:
	aL = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aL {
		f = G
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aL + 1
	bV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = bV
ap:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G12
	if bW == bX {
		goto aq
	}
	aQ = b + 92
	o = 0
	u = f
	aR = -2147483647
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	H = Fn8758(m, u, aQ, aR)
	a = m.M
	if o == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto B
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if H != 0 {
		goto as
	}
	j = 554
	goto b
aq:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
at:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
au:
	aO = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	aQ = b + 88
	o = Z
	u = Y
	aR = 2
	goto ar
as:
	aW = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aW {
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aX
	if aX != 0 {
		goto a
	}
	bg = H
	goto z
af:
	b2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b3 = m.G12
	if b2 == b3 {
		goto av
	}
	p = 0
	v = e
	a4 = b + 92
	a5 = -2147483647
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	b4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	w = Fn8758(m, v, a4, a5)
	a = m.M
	if p == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto D
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
D:
	if w == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	I = m.Env.PyObject_VectorcallMethod(m, b6, b+88, int32(-2147483646), int32(0))
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto E
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	bc = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bc {
		goto F
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bd
	if bd != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if I != 0 {
		goto ax
	}
	j = 551
	goto b
av:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < a0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = a0 + 1
ay:
	a1 = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < a1 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = a1 + 1
az:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
G:
	p = ab
	v = aa
	a4 = b + 88
	a5 = 2
	goto aw
ax:
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		goto a
	}
	bg = I
	goto z
ae:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	ad = bi
	K = c
	goto R
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bn = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bn
	cp = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[118])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 80298
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+124861, b)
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
	Fn8765(m, bl+80258, 1284, bl+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 80298
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27635
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, H+124861, b+32)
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
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[119])))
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
	Fn8765(m, ba+80258, j, ba+3787)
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
	bu = Fn8903(m, l3, ac, b+80, b+56, l2, z, bt+80298)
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
	bp = Fn8903(m, l3, ac, b+80, b+56, l2, z, bo+80298)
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
	s = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[120])))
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
	aI = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[121])))
	if aH == bZ {
		goto ac
	}
	b1 = m.G35
	if aH != b1 {
		goto ad
	}
ac:
	b2 = Fn8924(m, g, aI)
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
	bQ = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[123])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[124])))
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
	ch = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	cj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+16))
	u = Fn8938(m, b+80, 3, cj+43, aO<<25>>31+int32(uint32(aO)>>2)&7)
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
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[127])))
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
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[128])))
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
func Fn9771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bP, b, ad, L, ae, bQ, bR, q, bS, af, bT, ag, N, ah, bU int32
	var ai, bV, aj, O, ak, bW, al, bX, am, bY, r, bZ, an, b0, ao, b1 int32
	var D, E, b2, b3, b4, ap, aq, F, ar, as, G, at, au, av, d, H int32
	var P, aw, b5, Q, b6, x, ax, ay, b7, b8, b9, az, c, ca, aA, cb int32
	var R, cc, y, aB, aC, cd, ce, cf, aD, g, cg, ch, S, T, aE, aF int32
	var aG, aH, z, aI, s, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, o, aS int32
	var ci, U, cj, A, aT, aU, ck, cl, cm, aV, h, cn, aW, co, aX, cp int32
	var cq, e, V, aY, aZ, cr, cs, ct, cu, a0, a1, a2, a3, a4, a5, t int32
	var cv, cw, W, X, a6, a7, a8, a9, B, u, ba, bb, Y, bc, bd, be int32
	var bf, bg, bh, Z, bi, f, cx, bj, cy, cz, bk, bl, bm, bn, cA, cB int32
	var cC, cD, v, aa, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ab, i int32
	var j, k, l, n, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, w, bI int32
	var p, I, bJ, bK, J, bL, bM, K, bN, bO, C int32
	var cE, cF int64
	_ = b4
	ac = 0
	bP = m.G0
	b = bP - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	ad = m.G1
	cE = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cE
	cF = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cF
	if l3 == ac {
		goto p
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L <= -1 {
		goto a
	}
	if L == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	ae = 0
	bQ = m.G1
	bR = Fn9762(m, l3, l1+l2<<2, b+32, b+48, ae, L, bQ+23029)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bR < ae {
		goto O
	}
	if q != 0 {
		N = q
		goto P
	}
	bS = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < af {
		goto Q
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = af + 1
Q:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ag
	N = ag
P:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ah != 0 {
		O = ah
		goto R
	}
	bU = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bU)))
	if 1073741823 < ai {
		goto S
	}
	bV = m.G5
	*(*int32)(unsafe.Add(a, uint32(bV))) = ai + 1
S:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	O = aj
R:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ak != 0 {
		d = N
		H = ak
		P = O
		goto r
	}
	bW = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < al {
		goto T
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = al + 1
T:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = am
	d = N
	H = am
	P = O
r:
	aw = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[131])))
	Q = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[132])))
	b6 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b5, Q, b6)
	a = m.M
	if x == 0 {
		goto U
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		c = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	c = x
s:
	ca = m.G5
	if H == ca {
		goto V
	}
	aA = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[131])))
	R = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[133])))
	cc = *(*int32)(unsafe.Add(a, uint32(R)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cb, R, cc)
	a = m.M
	if y == 0 {
		goto W
	}
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		g = y
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
	g = y
t:
	cg = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ch = m.G12
	if cg == ch {
		goto X
	}
	z = g
	aI = -2147483647
	s = 0
	aJ = b + 36
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s
	aK = Fn9643(m, z, aJ, aI)
	a = m.M
	if s == 0 {
		goto e
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto e
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	aN = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
u:
	if aK == 0 {
		goto f
	}
	o = aK
v:
	aS = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[131])))
	U = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[134])))
	cj = *(*int32)(unsafe.Add(a, uint32(U)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, ci, U, cj)
	a = m.M
	if A == 0 {
		goto Z
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		h = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aT + 1
	h = A
w:
	cn = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[135])))
	co = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aX == 0 {
		goto aa
	}
	cp = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, h, aW)
	a = m.M
	e = cp
ab:
	V = 688
	if e == 0 {
		bs = h
		goto x
	}
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	cr = m.G18
	if d == cr {
		goto z
	}
	cs = m.G17
	if d == cs {
		goto z
	}
	ct = m.G5
	if d != ct {
		goto ac
	}
z:
	cu = m.G18
	a2 = base.B2i32(d == cu)
ad:
	if a2 == 0 {
		goto ae
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		t = d
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = a3 + 1
	t = d
A:
	cv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cw = m.G12
	if cv == cw {
		goto af
	}
	B = e
	u = 0
	ba = b + 36
	bb = -2147483646
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	Y = Fn9643(m, B, ba, bb)
	a = m.M
	if u == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto B
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
B:
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
C:
	Z = 0
	if Y == Z {
		bs = Z
		goto x
	}
	bi = 685
	f = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if f == 0 {
		bt = Z
		bu = bi
		bv = Y
		goto D
	}
	cx = m.G31
	bj = *(*int32)(unsafe.Add(a, uint32(cx)))
	if 1073741823 < bj {
		goto ah
	}
	cy = m.G31
	*(*int32)(unsafe.Add(a, uint32(cy))) = bj + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = Y
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = o
	cz = m.G31
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = cz
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+52))
	bm = *(*int32)(unsafe.Add(a, uint32(bk)+56))
	if bm == 0 {
		goto E
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if bn == 0 {
		goto E
	}
	cA = m.T0[bn].(func(*base.Module, int32, int32) int32)(m, c, f)
	a = m.M
	v = cA
F:
	if v != 0 {
		goto ai
	}
	aa = 0
	i = f
	j = aa
	k = bi
	l = aa
	n = aa
c:
	by = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < by {
		goto G
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	if n == 0 {
		goto h
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bA {
		goto h
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bB
	if bB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if l == 0 {
		goto i
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bC {
		goto i
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bD
	if bD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if j == 0 {
		goto j
	}
	bE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bE {
		goto j
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bF
	if bF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	if i == 0 {
		w = k
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bG {
		w = k
		goto b
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bH
	if bH != 0 {
		w = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = k
b:
	bI = m.G1
	Fn9657(m, bI+23014, w, bI+2429)
	a = m.M
	p = 0
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if I == 0 {
		goto l
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		goto m
	}
	bL = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bL {
		goto m
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bM
	if bM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		C = p
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bN {
		C = p
		goto d
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bO
	if bO != 0 {
		C = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	C = p
d:
	m.G0 = b + 64
	return C
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		goto n
	}
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		goto n
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = as
	if as != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	av = m.G1
	Fn9657(m, av+23014, 669, av+2429)
	a = m.M
	C = 0
	goto d
O:
	if q == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 23029
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, E+124861, b)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	bY = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(bY)))
	if r < 1073741824 {
		goto aj
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bZ
ak:
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = b0
H:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	d = D
	H = D
	P = D
	goto r
al:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = r + 2
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ao
	if 1073741821 < r {
		goto H
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = r + 3
	goto H
aj:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(an))) = r + 1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = an
	if r != 1073741823 {
		goto al
	}
	goto ak
U:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto I
	}
	b7 = m.G22
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, ay, b8)
	a = m.M
	if b9 != 0 {
		goto am
	}
	w = 685
	goto b
I:
	az = Fn9660(m, Q)
	a = m.M
	if az != 0 {
		c = az
		goto s
	}
	w = 685
	goto b
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
J:
	ab = 0
	i = ab
	j = ab
	k = bw
	l = ab
	n = bx
	goto c
f:
	bw = 687
	bx = 0
	goto J
V:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		o = aP
		goto v
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	o = aR
	goto v
W:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto an
	}
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aC, ce)
	a = m.M
	if cf == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aD = Fn9660(m, R)
	a = m.M
	if aD == 0 {
		goto f
	}
	g = aD
	goto t
X:
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aE {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aE + 1
ao:
	aF = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aF {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aF + 1
ap:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto K
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
K:
	z = S
	aI = 2
	s = T
	aJ = b + 32
	goto Y
L:
	bw = 688
	bx = o
	goto J
Z:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto aq
	}
	ck = m.G22
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = m.Env.PyErr_GivenExceptionMatches(m, aU, cl)
	a = m.M
	if cm == 0 {
		goto L
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aV = Fn9660(m, U)
	a = m.M
	if aV == 0 {
		goto L
	}
	h = aV
	goto w
aa:
	cq = m.Env.PyObject_GetAttr(m, h, aW)
	a = m.M
	e = cq
	goto ab
D:
	i = 0
	j = bt
	k = bu
	l = bv
	n = o
	goto c
x:
	bt = bs
	bu = V
	bv = 0
	goto D
ac:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto ad
	}
	i = e
	j = 0
	k = V
	l = a0
	n = o
	goto c
ae:
	a4 = 0
	a5 = m.Env.PyLong_FromLong(m, a4)
	a = m.M
	if a5 != 0 {
		t = a5
		goto A
	}
	i = e
	j = 0
	k = V
	l = a4
	n = o
	goto c
af:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a6 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a6 + 1
ar:
	a7 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a7 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a7 + 1
as:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto M
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
M:
	B = W
	u = X
	ba = b + 32
	bb = 3
	goto ag
E:
	if bl == 0 {
		goto at
	}
	cB = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if cB != 0 {
		cC = Fn9665(m, c, f)
		a = m.M
		v = cC
		goto F
	}
at:
	cD = Fn9666(m, c, f)
	a = m.M
	v = cD
	goto F
ai:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto N
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto N
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
N:
	bq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bq {
		p = v
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = br
	if br != 0 {
		p = v
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = v
	goto k
}
func Fn9800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+124861, b)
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
	Fn9657(m, bt+108701, 1526, bt+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	b5 = m.G15
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+124861, b+32)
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
	bI = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[131])))
	y = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[138])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[139])))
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
	Fn9657(m, bg+108701, c, bg+2429)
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
	bB = Fn9762(m, l3, ac, b+64, b+80, l2, w, bA+109833)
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
	bw = Fn9762(m, l3, ac, b+64, b+80, l2, w, bv+109833)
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
	a9 = Fn9643(m, t, a7, a8)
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
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[139])))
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
	r = Fn9643(m, q, aC, aD)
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
	aq = Fn9660(m, y)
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
	at = Fn9660(m, y)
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
	aO = Fn9643(m, s, aM, aN)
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
func Fn11762(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cf = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[140])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 5584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 125320
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, E+124861, b)
	a = m.M
b:
	bk = m.G1
	Fn11546(m, bk+5554, 1159, bk+2541)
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
	Fn11546(m, bf+5554, A, bf+2541)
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
	Fn11546(m, be+5554, a7, be+2541)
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
	Fn11546(m, a6+5554, a3, a6+2541)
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
	au = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[143])))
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
	Fn11546(m, ar+5554, 1163, ar+2541)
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
	Fn11546(m, aq+5554, 1163, aq+2541)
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
	bs = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	i = Fn11530(m, bt, b+64, 1)
	a = m.M
	if i == 0 {
		goto Q
	}
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[141])))
	f = Fn11531(m, i, bv)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[144])))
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
	bo = Fn11665(m, l3, l1+l2<<2, b+64, K, b+60, l2, I, bn+5584, K)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 5584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 125320
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, C+124861, b+32)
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
	bD = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	L = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146])))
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
	c = Fn11721(m, j, n)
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
	ai = Fn11549(m, L)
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
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[147])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[145])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[148])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[143])))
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
	k = Fn11533(m, w, aS, aT, aU)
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
	aF = Fn11549(m, N)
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
