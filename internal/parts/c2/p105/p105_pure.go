//go:build !arm64 && !amd64

package p105

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p104"
	"unsafe"
)

func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ac, bG, L, N, ad, O, ae, bH, bI, af, bJ, ag, bK, ah int32
	var P, bL, B, bM, bN, bO, C, ai, aj, D, ak, Q, R, al, bP, am int32
	var bQ, an, n, ao, bR, bS, S, bT, q, ap, o, bU, aq, ar, as, bV int32
	var bW, bX, E, at, au, av, aw, bY, bZ, b0, ax, d, b1, b2, F, h int32
	var ay, az, aA, aB, b3, aC, T, b4, aD, r, i, s, aE, aF, aG, e int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, b5, b6, c, aP, U, aQ, aR, aS int32
	var aT, b7, b8, b9, G, aU, aV, aW, aX, aY, ca, V, cb, t, aZ, a0 int32
	var cc, cd, ce, a1, a2, a3, a4, f, a5, cf, W, cg, u, a6, a7, ch int32
	var ci, cj, a8, j, ck, cl, X, Y, a9, ba, bb, bc, p, k, bd, be int32
	var cm, l, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, H, Z, v int32
	var bq, br, bs, bt, bu, w, I, aa, bv, bw, bx, ab, x, by, y, z int32
	var bz, bA, g, J, bB, bC, K, bD, bE, A int32
	var cn int64
	_, _, _ = bO, bU, bX
	bF = m.G0
	b = bF - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	cn = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cn
	if l3 == 0 {
		goto r
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto g
	}
	if L == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66660
	bU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aq = o + 6718
O:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aq
	if l2 < 1 {
		goto P
	}
	ar = 2
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ar
	if l2 < 1 {
		goto R
	}
	as = o + 27538
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, o+124398, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	Fn907(m, av+66638, 66, av+4337)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		A = g
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bD {
		A = g
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bE
	if bE != 0 {
		A = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	A = g
	goto d
j:
	bz = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bz {
		g = z
		goto a
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bA
	if bA != 0 {
		g = z
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	g = z
	goto a
b:
	by = m.G1
	Fn907(m, by+66638, x, by+4337)
	a = m.M
	y = c
	z = 0
	goto j
k:
	bv = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bv {
		goto u
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bw
	if bw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	bx = m.G1
	Fn907(m, bx+66638, aa, bx+4337)
	a = m.M
	ab = 0
	if I == ab {
		g = ab
		goto a
	}
	y = I
	z = ab
	goto j
l:
	a5 = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[2])))
	W = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[5])))
	cg = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, cf, W, cg)
	a = m.M
	if u == 0 {
		goto T
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		j = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = a6 + 1
	j = u
v:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cl = m.G12
	if ck == cl {
		goto U
	}
	p = f
	k = 0
	bd = -2147483646
	be = b + 64 | 4
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	cm = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[4])))
	if l == 0 {
		H = p
		Z = j
		v = k
		goto w
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = bf + 1
W:
	bg = m.Env.PyObject_Vectorcall(m, p, be, bd, l)
	a = m.M
	if k == 0 {
		goto m
	}
	bh = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bh {
		goto m
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bi
	if bi != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto x
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bl {
		goto y
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	bn = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if bg != 0 {
		y = c
		z = bg
		goto j
	}
	x = 79
	goto b
e:
	a4 = m.G1
	Fn907(m, a4+66638, 76, a4+4337)
	a = m.M
	g = 0
	goto a
n:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G12
	if b1 != b2 {
		goto X
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto A
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	b3 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[4])))
	if aC == 0 {
		goto aa
	}
	r = F
	i = aC
	s = h
	aE = b + 64
	aF = 1
ab:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aG + 1
ac:
	e = m.Env.PyObject_Vectorcall(m, r, aE, aF, i)
	a = m.M
	if s == 0 {
		goto o
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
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
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if e == 0 {
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aN + 1
ad:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, b6, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		goto p
	}
	U = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = U
	if U != 0 {
		aR = U
		goto ae
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ
ae:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aT + 1
af:
	b7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	G = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483645), int32(0))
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
	if G != 0 {
		goto ag
	}
	x = 77
	goto b
ah:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ai
	}
	bY = m.G22
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aw, bZ)
	a = m.M
	if b0 == 0 {
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ax = Fn904(m, S)
	a = m.M
	if ax == 0 {
		goto e
	}
	d = ax
	goto n
f:
	ao = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bS = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[2])))
	S = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[3])))
	bT = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bS, S, bT)
	a = m.M
	if q == 0 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		d = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	d = q
	goto n
r:
	switch l2 + -1 {
	case 0:
		Q = 0
		goto E
	case 1:
		goto aj
	default:
		goto M
	}
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
s:
	bH = m.G1
	bI = Fn946(m, l3, l1+l2<<2, b+64, b+56, l2, L, bH+66660)
	a = m.M
	if bI < 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		P = af
		goto ak
	}
	bJ = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ag {
		goto al
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ag + 1
al:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ah
	P = ah
ak:
	if l2 != 0 {
		n = P
		goto f
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bL != 0 {
		n = P
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 66660
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 124857
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+124398, b+32)
	a = m.M
	goto g
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	goto s
L:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto t
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	if Q != 0 {
		n = Q
		goto f
	}
	bP = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < am {
		goto ap
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = am + 1
ap:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	n = an
	goto f
aj:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	Q = D
	goto E
N:
	aq = o + 7192
	goto O
P:
	ar = 1
	goto Q
R:
	as = o + 124857
	goto S
ar:
	w = d
	I = 0
	aa = 76
	goto k
aa:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		goto F
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	w = F
	I = 0
	aa = 76
	goto k
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	b4 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[4])))
	if aD == T {
		goto ar
	}
	r = d
	i = aD
	s = T
	aE = b + 68
	aF = -2147483648
	goto ab
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	aY = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[2])))
	V = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	cb = *(*int32)(unsafe.Add(a, uint32(V)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, ca, V, cb)
	a = m.M
	if t == 0 {
		goto as
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		f = t
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aZ + 1
	f = t
	goto l
as:
	a0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a0 == 0 {
		goto H
	}
	cc = m.G22
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_GivenExceptionMatches(m, a0, cd)
	a = m.M
	if ce != 0 {
		goto at
	}
	x = 79
	goto b
H:
	a1 = Fn904(m, V)
	a = m.M
	if a1 != 0 {
		f = a1
		goto l
	}
	x = 79
	goto b
at:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
w:
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto I
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
I:
	if v == 0 {
		goto q
	}
	bs = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bs {
		goto q
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bt
	if bt != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	bu = 79
	if Z == 0 {
		x = bu
		goto b
	}
	w = Z
	I = c
	aa = bu
	goto k
J:
	bp = 0
	H = f
	Z = bp
	v = bp
	goto w
T:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto au
	}
	ch = m.G22
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_GivenExceptionMatches(m, a7, ci)
	a = m.M
	if cj == 0 {
		goto J
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	a8 = Fn904(m, W)
	a = m.M
	if a8 == 0 {
		goto J
	}
	j = a8
	goto v
U:
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a9 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a9 + 1
av:
	ba = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ba {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ba + 1
aw:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
K:
	p = X
	k = Y
	bd = 3
	be = b + 64
	goto V
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, bK, b, K, L, N, af, O, ag, P, ah, Q, ai, R, aj, bL int32
	var ak, bM, al, bN, am, bO, an, r, ao, bP, ap, bQ, aq, s, ar, bR int32
	var as, bS, at, t, bT, S, bU, T, u, au, av, v, aw, ax, ay, w int32
	var az, U, V, W, X, aA, Y, aB, bV, aC, bW, aD, Z, bX, aE, bY int32
	var aF, aa, bZ, aG, b0, aH, n, b1, aI, aJ, b2, b3, b4, g, h, i int32
	var b5, aK, ab, c, b6, aL, b7, b8, aM, aN, b9, aO, ca, aP, cb, cc int32
	var aQ, cd, aR, ce, aS, cf, cg, aT, ch, aU, ci, aV, cj, ck, aW, cl int32
	var aX, cm, aY, cn, co, cp, cq, aZ, a0, cr, ac, cs, o, a1, a2, ct int32
	var cu, cv, a3, e, cw, cx, ad, ae, a4, a5, a6, a7, j, a8, p, a9 int32
	var f, ba, bb, bc, bd, x, cy, be, cz, bf, cA, cB, bg, y, bh, bi int32
	var bj, bk, bl, d, bm, k, z, bn, bo, A, bp, bq, B, br, bs, C int32
	var bt, bu, D, bv, bw, bx, E, cC, cD, cE, F, by, bz, G, bA, bB int32
	var H, bC, bD, I, bE, bF, J, bG, bH, bI, q int32
	var bJ, cF, cG, cH int64
	_, _, _ = b1, b4, cE
	l = 0
	bK = m.G0
	b = bK - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	bJ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bJ
	K = m.G1
	cF = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cF
	cG = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cH
	if l3 == l {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aI = n + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aI
	if l2 < 2 {
		goto I
	}
	aJ = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aJ
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, n+124398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bA {
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bB
	if bB != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bE = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bE {
		goto h
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bF
	if bF != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bG {
		goto i
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bH
	if bH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bI = m.G1
	Fn1382(m, bI+91195, 277, bI+4195)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	by = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < by {
		goto c
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bz
	if bz != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, E+124398, b+32)
	a = m.M
	goto e
b:
	b5 = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[12])))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b6)+76))
	if aL == 0 {
		goto K
	}
	b7 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, ab)
	a = m.M
	aM = b7
L:
	aN = 0
	if aN <= aM {
		goto M
	}
	d = 284
a:
	bm = m.G1
	Fn1382(m, bm+91195, d, bm+4195)
	a = m.M
	k = aN
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	br = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < br {
		goto l
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bs
	if bs != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bt {
		goto m
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bu
	if bu != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		q = k
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bv {
		q = k
		goto d
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bw
	if bw != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = k
	goto d
o:
	T = 0
	switch l2 + -2 {
	case 0:
		U = T
		V = l
		W = T
		goto w
	case 1:
		ax = l
		ay = T
		goto x
	case 2:
		av = l
		goto y
	case 3:
		goto N
	default:
		goto F
	}
p:
	bL = m.G1
	ak = 0
	bM = Fn1428(m, l3, l1+l2<<2, b+64, b+96, l2, L, bL+93776, ak)
	a = m.M
	if bM < ak {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if al != 0 {
		r = al
		goto O
	}
	bN = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < am {
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = am + 1
P:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = an
	r = an
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ao != 0 {
		s = ao
		goto Q
	}
	bP = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < ap {
		goto R
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = ap + 1
R:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aq
	s = aq
Q:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ar != 0 {
		t = ar
		goto S
	}
	bR = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < as {
		goto T
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = as + 1
T:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = at
	t = at
S:
	if 1 < uint32(l2) {
		g = s
		h = t
		i = r
		goto b
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bx = l2
		goto u
	}
	S = l2 + 1
	if S == 2 {
		g = s
		h = t
		i = r
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+S<<2)))
	if bU == 0 {
		bx = S
		goto u
	}
	g = s
	h = t
	i = r
	goto b
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto p
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto q
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto s
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto t
w:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aA {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aA + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aB {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aB + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	if W != 0 {
		Z = W
		goto ab
	}
	bV = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aC {
		goto ac
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	Z = aD
ab:
	if U != 0 {
		aa = U
		goto ad
	}
	bX = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aE {
		goto ae
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aE + 1
ae:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aF
	aa = aF
ad:
	if V != 0 {
		g = aa
		h = V
		i = Z
		goto b
	}
	bZ = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aG {
		goto af
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aG + 1
af:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aH
	g = aa
	h = aH
	i = Z
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	U = ay
	V = ax
	W = w
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	ax = av
	ay = v
	goto x
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	av = u
	goto y
G:
	aI = n + 7192
	goto H
I:
	aJ = 2
	goto J
K:
	b8 = m.Env.PyObject_SetAttr(m, c, aK, ab)
	a = m.M
	aM = b8
	goto L
M:
	b9 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[13])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if aP == 0 {
		goto aj
	}
	cb = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, i)
	a = m.M
	aQ = cb
ak:
	if 0 <= aQ {
		goto al
	}
	d = 285
	goto a
aj:
	cc = m.Env.PyObject_SetAttr(m, c, aO, i)
	a = m.M
	aQ = cc
	goto ak
al:
	cd = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[14])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(ce)+76))
	if aS == 0 {
		goto am
	}
	cf = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, g)
	a = m.M
	aT = cf
an:
	if 0 <= aT {
		goto ao
	}
	d = 286
	goto a
am:
	cg = m.Env.PyObject_SetAttr(m, c, aR, g)
	a = m.M
	aT = cg
	goto an
ao:
	ch = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[15])))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if aV == 0 {
		goto ap
	}
	cj = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = cj
aq:
	if 0 <= aW {
		goto ar
	}
	d = 287
	goto a
ap:
	ck = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = ck
	goto aq
ar:
	cl = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[16])))
	cm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cm)+76))
	if aY == 0 {
		goto as
	}
	cn = m.G5
	co = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, cn)
	a = m.M
	aZ = co
at:
	if 0 <= aZ {
		goto au
	}
	d = 288
	goto a
as:
	cp = m.G5
	cq = m.Env.PyObject_SetAttr(m, c, aX, cp)
	a = m.M
	aZ = cq
	goto at
au:
	a0 = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[17])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[18])))
	cs = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cr, ac, cs)
	a = m.M
	if o == 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		e = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
	e = o
z:
	cw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cx = m.G12
	if cw == cx {
		goto aw
	}
	j = 0
	a8 = b + 68
	p = e
	a9 = -2147483647
ax:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	f = Fn1375(m, p, a8, a9)
	a = m.M
	if j == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	x = 289
	if f == 0 {
		d = x
		goto a
	}
	cy = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[19])))
	cz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+76))
	if bf == 0 {
		goto ay
	}
	cA = m.T0[bf].(func(*base.Module, int32, int32, int32) int32)(m, c, be, f)
	a = m.M
	bg = cA
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if bg < 0 {
		goto aA
	}
	if 1073741823 < y {
		goto B
	}
	bh = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bi = m.G5
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < bj {
		k = bi
		goto v
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj + 1
	k = bk
	goto v
av:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto C
	}
	ct = m.G22
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = m.Env.PyErr_GivenExceptionMatches(m, a2, cu)
	a = m.M
	if cv != 0 {
		goto aB
	}
	d = 289
	goto a
C:
	a3 = Fn1384(m, ac)
	a = m.M
	if a3 != 0 {
		e = a3
		goto z
	}
	d = 289
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	j = ae
	a8 = b + 64
	p = ad
	a9 = 2
	goto ax
ay:
	cB = m.Env.PyObject_SetAttr(m, c, be, f)
	a = m.M
	bg = cB
	goto az
aA:
	if 1073741823 < y {
		d = x
		goto a
	}
	bl = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = x
	goto a
}
func Fn2208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, bL, b, K, L, N, af, O, ag, P, ah, Q, ai, R, aj, S int32
	var bM, bN, ak, bO, al, bP, am, r, an, bQ, ao, bR, ap, s, aq, bS int32
	var ar, bT, as, t, bU, T, bV, U, u, at, au, v, av, aw, ax, w int32
	var ay, V, W, X, Y, az, Z, aA, bW, aB, bX, aC, aa, bY, aD, bZ int32
	var aE, ab, b0, aF, b1, aG, n, b2, aH, aI, b3, b4, b5, g, h, i int32
	var b6, aJ, aK, c, b7, aL, b8, b9, aM, aN, ca, aO, cb, aP, cc, cd int32
	var aQ, ce, aR, cf, aS, cg, ch, aT, ci, aU, cj, aV, ck, cl, aW, cm int32
	var aX, cn, aY, co, cp, cq, cr, aZ, a0, cs, ac, ct, o, a1, a2, cu int32
	var cv, cw, a3, e, cx, cy, ad, ae, a4, a5, a6, a7, j, a8, p, a9 int32
	var ba, f, bb, bc, bd, be, x, cz, bf, cA, bg, cB, cC, bh, y, bi int32
	var bj, bk, bl, bm, d, bn, k, z, bo, bp, A, bq, br, B, bs, bt int32
	var C, bu, bv, D, bw, bx, by, E, cD, cE, cF, F, bz, bA, G, bB int32
	var bC, H, bD, bE, I, bF, bG, J, bH, bI, bJ, q int32
	var bK, cG, cH, cI int64
	_, _, _ = b2, b5, cF
	l = 0
	bL = m.G0
	b = bL - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bK
	K = m.G1
	cG = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cI
	if l3 == l {
		goto o
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto e
	}
	if L == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27538
	b2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aH = n + 6718
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aH
	if l2 < 2 {
		goto I
	}
	aI = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aI
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, n+124398, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto f
	}
	bB = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bB {
		goto f
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bC
	if bC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bJ = m.G1
	Fn2087(m, bJ+91416, 431, bJ+4378)
	a = m.M
	q = 0
d:
	m.G0 = b + 128
	return q
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bz {
		goto c
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bA
	if bA != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = by
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, E+124398, b+32)
	a = m.M
	goto e
b:
	b6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[23])))
	aK = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aL == 0 {
		goto K
	}
	b8 = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aJ, aK)
	a = m.M
	aM = b8
L:
	aN = 0
	if aN <= aM {
		goto M
	}
	d = 438
a:
	bn = m.G1
	Fn2087(m, bn+91416, d, bn+4378)
	a = m.M
	k = aN
v:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bo {
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bp
	if bp != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bs {
		goto l
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bt
	if bt != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto m
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bu {
		goto m
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bv
	if bv != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		q = k
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bw {
		q = k
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bx
	if bx != 0 {
		q = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	q = k
	goto d
o:
	U = 0
	switch l2 + -2 {
	case 0:
		V = U
		W = l
		X = U
		goto w
	case 1:
		aw = l
		ax = U
		goto x
	case 2:
		au = l
		goto y
	case 3:
		goto N
	default:
		goto F
	}
p:
	S = 0
	bM = m.G1
	bN = Fn2189(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bM+93776, S)
	a = m.M
	if bN < S {
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		r = ak
		goto O
	}
	bO = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bO)))
	if 1073741823 < al {
		goto P
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(bP))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	r = am
O:
	an = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if an != 0 {
		s = an
		goto Q
	}
	bQ = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if 1073741823 < ao {
		goto R
	}
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(bR))) = ao + 1
R:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ap
	s = ap
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aq != 0 {
		t = aq
		goto S
	}
	bS = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bS)))
	if 1073741823 < ar {
		goto T
	}
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(bT))) = ar + 1
T:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = as
	t = as
S:
	if 1 < uint32(l2) {
		g = s
		h = t
		i = r
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bU == 0 {
		by = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		g = s
		h = t
		i = r
		goto b
	}
	bV = *(*int32)(unsafe.Add(a, uint32(b+96+T<<2)))
	if bV == 0 {
		by = T
		goto u
	}
	g = s
	h = t
	i = r
	goto b
q:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	goto p
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	goto q
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	goto r
t:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	goto s
E:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = N
	goto t
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Z
	if X != 0 {
		aa = X
		goto ab
	}
	bW = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < aB {
		goto ac
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = aB + 1
ac:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aa = aC
ab:
	if V != 0 {
		ab = V
		goto ad
	}
	bY = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < aD {
		goto ae
	}
	bZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aD + 1
ae:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aE
	ab = aE
ad:
	if W != 0 {
		g = ab
		h = W
		i = aa
		goto b
	}
	b0 = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < aF {
		goto af
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = aF + 1
af:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aG
	g = ab
	h = aG
	i = aa
	goto b
x:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	V = ax
	W = aw
	X = w
	goto w
y:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aw = au
	ax = v
	goto x
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	au = u
	goto y
G:
	aH = n + 7192
	goto H
I:
	aI = 2
	goto J
K:
	b9 = m.Env.PyObject_SetAttr(m, c, aJ, aK)
	a = m.M
	aM = b9
	goto L
M:
	ca = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[24])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aP == 0 {
		goto aj
	}
	cc = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, i)
	a = m.M
	aQ = cc
ak:
	if 0 <= aQ {
		goto al
	}
	d = 439
	goto a
aj:
	cd = m.Env.PyObject_SetAttr(m, c, aO, i)
	a = m.M
	aQ = cd
	goto ak
al:
	ce = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[25])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aS == 0 {
		goto am
	}
	cg = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, c, aR, g)
	a = m.M
	aT = cg
an:
	if 0 <= aT {
		goto ao
	}
	d = 440
	goto a
am:
	ch = m.Env.PyObject_SetAttr(m, c, aR, g)
	a = m.M
	aT = ch
	goto an
ao:
	ci = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[26])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aV == 0 {
		goto ap
	}
	ck = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, h)
	a = m.M
	aW = ck
aq:
	if 0 <= aW {
		goto ar
	}
	d = 441
	goto a
ap:
	cl = m.Env.PyObject_SetAttr(m, c, aU, h)
	a = m.M
	aW = cl
	goto aq
ar:
	cm = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[27])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aY == 0 {
		goto as
	}
	co = m.G5
	cp = m.T0[aY].(func(*base.Module, int32, int32, int32) int32)(m, c, aX, co)
	a = m.M
	aZ = cp
at:
	if 0 <= aZ {
		goto au
	}
	d = 442
	goto a
as:
	cq = m.G5
	cr = m.Env.PyObject_SetAttr(m, c, aX, cq)
	a = m.M
	aZ = cr
	goto at
au:
	a0 = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[28])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[29])))
	ct = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, cs, ac, ct)
	a = m.M
	if o == 0 {
		goto av
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		e = o
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = a1 + 1
	e = o
z:
	cx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cy = m.G12
	if cx == cy {
		goto aw
	}
	j = 0
	a8 = b + 68
	p = e
	a9 = -2147483648
ax:
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ba
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	f = Fn2073(m, p, a8, a9)
	a = m.M
	if j == ba {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bd {
		goto A
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = be
	if be != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	x = 443
	if f == 0 {
		d = x
		goto a
	}
	cz = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[30])))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(cA)+76))
	if bg == 0 {
		goto ay
	}
	cB = m.T0[bg].(func(*base.Module, int32, int32, int32) int32)(m, c, bf, f)
	a = m.M
	bh = cB
az:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh < 0 {
		goto aA
	}
	if 1073741823 < y {
		goto B
	}
	bi = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		k = bj
		goto v
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	k = bl
	goto v
av:
	a2 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a2 == 0 {
		goto C
	}
	cu = m.G22
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = m.Env.PyErr_GivenExceptionMatches(m, a2, cv)
	a = m.M
	if cw != 0 {
		goto aB
	}
	d = 443
	goto a
C:
	a3 = Fn2090(m, ac)
	a = m.M
	if a3 != 0 {
		e = a3
		goto z
	}
	d = 443
	goto a
aB:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < a4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = a4 + 1
aC:
	a5 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < a5 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = a5 + 1
aD:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto D
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	j = ae
	a8 = b + 64
	p = ad
	a9 = 1
	goto ax
ay:
	cC = m.Env.PyObject_SetAttr(m, c, bf, f)
	a = m.M
	bh = cC
	goto az
aA:
	if 1073741823 < y {
		d = x
		goto a
	}
	bm = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bm
	if bm != 0 {
		d = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = x
	goto a
}
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var r, s, bv, bw, bx, by, ar, as, l, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, n, W, aw, ax, ay, bE, az, bF, aA, bG, bH, o int32
	var X, bI, aB, bJ, aC, bK, bL, t, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, b5, aO, b6, y int32
	var Z, b7, aP, aa, aQ, aR, aS, aT, z, b8, aU, ab, ac, ad, b9, ca int32
	var ae, aV, cb, af, cc, cd, ce, aW, cf, cg, ch, ci, cj, ck, aX, cl int32
	var cm, cn, aY, co, cp, cq, cr, cs, ct, aZ, cu, cv, cw, cx, cy, cz int32
	var a0, cA, cB, a1, cC, A, cD, a2, a3, cE, cF, g, a4, e, a5, a6 int32
	var a7, a8, a9, h, i, j, ba, ag, bb, p, q, bc, bd, k, H, be int32
	var bf, B, I, cG, cH, cI, J, bg, bh, K, bi, bj, bk, C int32
	var cJ int64
	var cK, cL, u, v float64
	_, _ = br, cI
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 105446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124398, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn3445(m, bk+105429, 236, bk+4445)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 105446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27538
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, I+124398, b+32)
	a = m.M
	goto g
E:
	B = r + 2
	goto e
F:
	B = r + 3
	goto e
j:
	as = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		n = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	n = w
q:
	W = 237
	aw = m.Env.PyObject_IsInstance(m, l, n)
	a = m.M
	if aw != -1 {
		goto H
	}
	h = n
	i = 0
	j = W
d:
	Fn3426(m, h)
	a = m.M
	Fn3426(m, i)
	a = m.M
	ba = m.G1
	Fn3445(m, ba+105429, j, ba+4445)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		k = ag
		goto k
	}
	p = bb
	q = ag
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		k = q
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		k = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = k
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = k
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = k
	goto i
r:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == 0 {
		B = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bw != 0 {
		goto L
	}
	B = r + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn3571(m, l3, ai, b+56, R, b+72, l2, D, bs+105446, R)
	a = m.M
	if bt < R {
		goto g
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn3571(m, l3, ai, b+56, O, b+72, l2, D, bn+105446, O)
	a = m.M
	if bo < O {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto r
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
L:
	bx = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if by == 0 {
		goto F
	}
	ar = r + 4
	if ar != 2 {
		r = ar
		s = s + 16
		goto K
	}
	goto j
s:
	a9 = 0
	h = a9
	i = a9
	j = 237
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn3464(m, V)
	a = m.M
	if av == 0 {
		goto s
	}
	n = av
	goto q
H:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[35])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	o = bG
S:
	X = 0
	if o != 0 {
		goto T
	}
	h = X
	i = 0
	j = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 239
	if d != 0 {
		goto X
	}
	h = X
	i = 0
	j = G
	goto d
u:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		p = f
		q = F
		goto l
	}
	k = F
	goto k
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	o = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	t = bK
aa:
	if t != 0 {
		goto ab
	}
	h = o
	i = 0
	j = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	t = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == t {
		goto U
	}
	goto u
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		h = X
		i = d
		j = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G10
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G10
	if aM != bW {
		goto af
	}
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G18
	if base.F64_le(cL, cK) == 0 {
		goto c
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		p = f
		q = e
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		p = f
		q = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	q = e
	goto l
ac:
	bU = m.Env.PyObject_GetAttr(m, l, aK)
	a = m.M
	c = bU
	goto ad
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	e = g
	goto a
y:
	cF = m.G17
	g = cF
	goto f
z:
	cE = m.G18
	if a3 < 1 {
		g = cE
		goto f
	}
	goto y
n:
	cD = m.G18
	if A == 0 {
		g = cD
		goto f
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
c:
	cC = m.G17
	e = cC
	goto a
b:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	h = c
	i = d
	j = G
	goto d
ae:
	b4 = m.G26
	if x != b4 {
		goto ai
	}
	b5 = m.G18
	if d == c {
		e = b5
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G26
	if aO != b6 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	b8 = m.G18
	if z == 0 {
		g = b8
		goto f
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = z
	ac = d + aU
	ad = c + aU
an:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b9 - ca
	if uint32(ab) < 2 {
		A = ae
		goto n
	}
	aV = -4
	if ae == 0 {
		ab = ab + -1
		ac = ac + aV
		ad = ad + aV
		goto an
	}
	A = ae
	goto n
af:
	bY = m.G26
	if aM != bY {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G18
	if base.F64_le(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto c
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G18
	if base.F64_le(u, float64(0)) == 0 {
		goto c
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	if 1 < uint32(aN) {
		goto c
	}
	b2 = m.G18
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = b2
	goto a
aq:
	b3 = m.G18
	if aN == 0 {
		e = b3
		goto a
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
am:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cA - cB
	goto n
ai:
	ch = m.G27
	if x != ch {
		goto ar
	}
	ci = m.G18
	if d == c {
		e = ci
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G27
	if cj != ck {
		goto b
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	cl = m.Env.PyErr_Occurred(m)
	a = m.M
	if cl == 0 {
		goto A
	}
	h = c
	i = d
	j = G
	goto d
aj:
	cb = m.G10
	if aO != cb {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = m.G18
	if base.F64_ge(v, base.F64_convert_i32_s(cc*(1-af&3))) != 0 {
		e = cd
		goto a
	}
	goto c
ak:
	b7 = m.G18
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		g = b7
		goto f
	}
	if uint32(aa) < uint32(aQ) {
		goto y
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto al
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	ce = m.G18
	if base.F64_ge(v, float64(0)) == 0 {
		goto c
	}
	e = ce
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	cf = m.G18
	if 1 < uint32(aW) {
		e = cf
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto b
au:
	if aW == 0 {
		goto c
	}
	cg = m.G18
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = cg
	goto a
A:
	cy = m.G17
	cz = m.G18
	if aX < 1 {
		goto av
	}
	a0 = cy
aw:
	e = a0
	goto a
ar:
	cm = m.G31
	if x != cm {
		goto ax
	}
	cn = m.G18
	if d == c {
		e = cn
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G31
	if aY != co {
		goto ay
	}
	cp = Fn3619(m, d, c)
	a = m.M
	e = cp
	goto a
ax:
	cs = m.G32
	if x != cs {
		goto b
	}
	ct = m.G18
	if d == c {
		e = ct
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cu = m.G32
	if aZ != cu {
		goto az
	}
	cv = Fn3621(m, d, c)
	a = m.M
	e = cv
	goto a
ay:
	cq = m.G32
	if aY != cq {
		goto b
	}
	cr = Fn3620(m, d, c)
	a = m.M
	e = cr
	goto a
az:
	cw = m.G31
	if aZ != cw {
		goto b
	}
	cx = Fn3622(m, d, c)
	a = m.M
	e = cx
	goto a
av:
	a0 = cz
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn3628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var r, s, bv, bw, bx, by, ar, as, l, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, n, W, aw, ax, ay, bE, az, bF, aA, bG, bH, o int32
	var X, bI, aB, bJ, aC, bK, bL, t, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, b5, aO, b6, y int32
	var Z, aP, aa, aQ, b7, aR, aS, aT, z, b8, aU, ab, ac, ad, b9, ca int32
	var ae, aV, cb, af, cc, cd, ce, aW, cf, cg, ch, ci, cj, ck, cl, aX int32
	var cm, cn, co, aY, cp, cq, cr, cs, ct, cu, aZ, cv, cw, cx, cy, cz int32
	var cA, a0, cB, cC, a1, A, cD, a2, a3, cE, cF, g, a4, e, a5, a6 int32
	var a7, a8, a9, h, i, j, ba, ag, bb, p, q, bc, bd, k, H, be int32
	var bf, B, I, cG, cH, cI, J, bg, bh, K, bi, bj, bk, C int32
	var cJ int64
	var cK, cL, u, v float64
	_, _ = br, cI
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cJ = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cJ
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto o
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 105516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124398, b)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto m
	}
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bi {
		goto m
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bj
	if bj != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
m:
	bk = m.G1
	Fn3445(m, bk+105499, 246, bk+4445)
	a = m.M
	C = 0
i:
	m.G0 = b + 80
	return C
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 105516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27538
	cG = m.G15
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	cI = m.Env.PyErr_Format(m, cH, I+124398, b+32)
	a = m.M
	goto g
E:
	B = r + 2
	goto e
F:
	B = r + 3
	goto e
j:
	as = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[33])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[34])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		n = w
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	n = w
q:
	W = 247
	aw = m.Env.PyObject_IsInstance(m, l, n)
	a = m.M
	if aw != -1 {
		goto H
	}
	h = n
	i = 0
	j = W
d:
	Fn3426(m, h)
	a = m.M
	Fn3426(m, i)
	a = m.M
	ba = m.G1
	Fn3445(m, ba+105499, j, ba+4445)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		k = ag
		goto k
	}
	p = bb
	q = ag
l:
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		k = q
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		k = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	k = q
k:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = k
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = k
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = k
	goto i
r:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto I
	}
	S = l2
	T = b + 72 + l2<<2
	ao = an
J:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		B = S
		goto e
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto J
	}
	U = ap
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	r = U
	s = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(s)))
	if bv == 0 {
		B = r
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bw != 0 {
		goto L
	}
	B = r + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn3571(m, l3, ai, b+56, R, b+72, l2, D, bs+105516, R)
	a = m.M
	if bt < R {
		goto g
	}
	goto r
o:
	if l2 != 2 {
		goto D
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto j
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = 0
	bn = m.G1
	bo = Fn3571(m, l3, ai, b+56, O, b+72, l2, D, bn+105516, O)
	a = m.M
	if bo < O {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto r
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
L:
	bx = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if by == 0 {
		goto F
	}
	ar = r + 4
	if ar != 2 {
		r = ar
		s = s + 16
		goto K
	}
	goto j
s:
	a9 = 0
	h = a9
	i = a9
	j = 247
	goto d
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Q
	}
	bB = m.G22
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto s
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn3464(m, V)
	a = m.M
	if av == 0 {
		goto s
	}
	n = av
	goto q
H:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if aw == 0 {
		goto u
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[35])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	o = bG
S:
	X = 0
	if o != 0 {
		goto T
	}
	h = X
	i = 0
	j = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[36])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 249
	if d != 0 {
		goto X
	}
	h = X
	i = 0
	j = G
	goto d
u:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[37])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		p = f
		q = F
		goto l
	}
	k = F
	goto k
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	o = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[35])))
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	t = bK
aa:
	if t != 0 {
		goto ab
	}
	h = o
	i = 0
	j = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	t = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if o == t {
		goto U
	}
	goto u
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[36])))
	bS = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, l, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		h = X
		i = d
		j = G
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G10
	if x != bV {
		goto ae
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G10
	if aM != bW {
		goto af
	}
	cK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G18
	if base.F64_ge(cL, cK) == 0 {
		goto c
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		p = f
		q = e
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		p = f
		q = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = f
	q = e
	goto l
ac:
	bU = m.Env.PyObject_GetAttr(m, l, aK)
	a = m.M
	c = bU
	goto ad
f:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a4 + 1
	e = g
	goto a
y:
	cF = m.G17
	g = cF
	goto f
z:
	cE = m.G18
	if -1 < a3 {
		g = cE
		goto f
	}
	goto y
n:
	cD = m.G18
	if A == 0 {
		g = cD
		goto f
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
b:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	h = c
	i = d
	j = G
	goto d
ai:
	cB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cB - cC
	goto n
aj:
	ci = m.G27
	if x != ci {
		goto ak
	}
	cj = m.G18
	if d == c {
		e = cj
		goto a
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cl = m.G27
	if ck != cl {
		goto b
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	cm = m.Env.PyErr_Occurred(m)
	a = m.M
	if cm == 0 {
		goto A
	}
	h = c
	i = d
	j = G
	goto d
c:
	ch = m.G17
	e = ch
	goto a
ae:
	b4 = m.G26
	if x != b4 {
		goto aj
	}
	b5 = m.G18
	if d == c {
		e = b5
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b6 = m.G26
	if aO != b6 {
		goto al
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto am
	}
	z = int32(uint32(y) >> 3)
an:
	b8 = m.G18
	if z == 0 {
		g = b8
		goto f
	}
	if z == 1 {
		goto ai
	}
	aU = z<<2 + 8
	ab = z
	ac = d + aU
	ad = c + aU
ao:
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)))
	ca = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b9 - ca
	if uint32(ab) < 2 {
		A = ae
		goto n
	}
	aV = -4
	if ae == 0 {
		ab = ab + -1
		ac = ac + aV
		ad = ad + aV
		goto ao
	}
	A = ae
	goto n
af:
	bY = m.G26
	if aM != bY {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ap
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G18
	if base.F64_ge(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto c
	}
	e = b0
	goto a
ap:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto aq
	}
	b1 = m.G18
	if base.F64_ge(u, float64(0)) == 0 {
		goto c
	}
	e = b1
	goto a
aq:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ar
	}
	b2 = m.G18
	if 1 < uint32(aN) {
		e = b2
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ar:
	if aN == 0 {
		goto c
	}
	b3 = m.G18
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = b3
	goto a
al:
	cb = m.G10
	if aO != cb {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cd = m.G18
	if base.F64_le(v, base.F64_convert_i32_s(cc*(1-af&3))) == 0 {
		goto c
	}
	e = cd
	goto a
am:
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		goto y
	}
	b7 = m.G18
	if uint32(aa) < uint32(aQ) {
		g = b7
		goto f
	}
	aR = 3
	aS = int32(uint32(y) >> (uint(aR) % 32))
	aT = (aS - int32(uint32(Z)>>(uint(aR)%32))) * (1 - aa)
	if aT != 0 {
		a3 = aT
		goto z
	}
	z = aS
	goto an
as:
	if uint64(base.I64_reinterpret_f64(v)<<1) < 18437736874454810624 {
		goto at
	}
	ce = m.G18
	if base.F64_le(v, float64(0)) == 0 {
		goto c
	}
	e = ce
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	if 1 < uint32(aW) {
		goto c
	}
	cf = m.G18
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		e = cf
		goto a
	}
	goto b
au:
	cg = m.G18
	if aW == 0 {
		e = cg
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
A:
	cz = m.G17
	cA = m.G18
	if -1 < aX {
		goto av
	}
	a0 = cz
aw:
	e = a0
	goto a
ak:
	cn = m.G31
	if x != cn {
		goto ax
	}
	co = m.G18
	if d == c {
		e = co
		goto a
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G31
	if aY != cp {
		goto ay
	}
	cq = Fn3629(m, d, c)
	a = m.M
	e = cq
	goto a
ax:
	ct = m.G32
	if x != ct {
		goto b
	}
	cu = m.G18
	if d == c {
		e = cu
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G32
	if aZ != cv {
		goto az
	}
	cw = Fn3631(m, d, c)
	a = m.M
	e = cw
	goto a
ay:
	cr = m.G32
	if aY != cr {
		goto b
	}
	cs = Fn3630(m, d, c)
	a = m.M
	e = cs
	goto a
az:
	cx = m.G31
	if aZ != cx {
		goto b
	}
	cy = Fn3632(m, d, c)
	a = m.M
	e = cy
	goto a
av:
	a0 = cA
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var au, b, H, av, n, I, w, J, x, K, y, aw, ax, z, L, A int32
	var N, o, ay, az, aA, B, aB, aC, O, C, D, P, aD, Q, R, E int32
	var f, g, aE, aF, aG, aH, S, T, p, F, G, U, aI, V, W, c int32
	var aJ, aK, X, Y, Z, aa, d, ab, ac, aL, h, aM, aN, aO, aP, aQ int32
	var q, ad, ae, i, af, ag, ah, ai, aj, ak, e, r, al, am, s, an int32
	var ao, j, t, aR, aS, aT, u, ap, aq, v, ar, as, at, k int32
	var aU, l int64
	_, _, _ = aA, aJ, aT
	au = m.G0
	b = au - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	H = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = av
	aU = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aU
	if l3 == 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto j
	}
	I = l1 + l2<<2
	switch l2 {
	case 0:
		goto o
	case 1:
		goto k
	case 2:
		goto p
	default:
	}
q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54004
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27538
	ay = m.G15
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = m.Env.PyErr_Format(m, az, o+124398, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	at = m.G1
	Fn3445(m, at+53991, 1014, at+4445)
	a = m.M
	k = 0
d:
	m.G0 = b + 80
	return k
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto c
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 54004
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+124398, b+32)
	a = m.M
	goto b
r:
	j = f + 2
	goto a
s:
	j = f + 3
	goto a
e:
	T = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[40])))
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	G = *(*int32)(unsafe.Add(a, uint32(b)+72))
	U = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[41])))
	if U < 1 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if aI != 40 {
		goto l
	}
	V = m.G1
	W = U + -1
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[41]))) = W
	c = *(*int32)(unsafe.Add(a, uint32(V+972676+W<<2)+3644))
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	aJ = m.Env.PyObject_Init(m, c, p)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
t:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = F
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
v:
	aL = m.G2
	h = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	aN = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	aO = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	aQ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	q = Fn3583(m, aM, aL+1805, aN, d, aO, aP, aQ)
	a = m.M
	if q == 0 {
		i = d
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		e = q
		goto f
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae == 0 {
		aj = q
		ak = d
		goto m
	}
	e = q
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto i
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto i
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		k = e
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		k = e
		goto d
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	k = e
	goto d
n:
	O = (2 - l2) & 3
	if O == 0 {
		E = l2
		goto w
	}
	C = l2
	D = b + 72 + l2<<2
	P = O
x:
	aD = *(*int32)(unsafe.Add(a, uint32(D)))
	if aD == 0 {
		j = C
		goto a
	}
	Q = C + 1
	R = P + -1
	if R != 0 {
		C = Q
		D = D + 4
		P = R
		goto x
	}
	E = Q
w:
	if uint32(l2+1) < 3 {
		goto e
	}
	f = E
	g = b + 72 + E<<2
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if aE == 0 {
		j = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aF != 0 {
		goto z
	}
	j = f + 1
	goto a
o:
	B = 0
	aB = m.G1
	aC = Fn3571(m, l3, I, b+56, B, b+72, l2, n, aB+54004, B)
	a = m.M
	if aC < B {
		goto b
	}
	goto n
j:
	if l2 != 2 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto e
k:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	y = 0
	aw = m.G1
	ax = Fn3571(m, l3, I, b+56, y, b+72, l2, n, aw+54004, y)
	a = m.M
	if ax < y {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto n
p:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < J {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = J + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	goto k
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aG == 0 {
		goto r
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aH == 0 {
		goto s
	}
	S = f + 4
	if S != 2 {
		f = S
		g = g + 16
		goto y
	}
	goto e
m:
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
	e = aj
	goto f
h:
	af = m.G1
	Fn3445(m, af+53991, 1014, af+4445)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		e = 0
		goto f
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	ai = 0
	if ah != 0 {
		e = ai
		goto f
	}
	aj = ai
	ak = i
	goto m
l:
	aK = *(*int32)(unsafe.Add(a, uint32(p)+152))
	X = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, p, 0)
	a = m.M
	if X != 0 {
		d = X
		goto t
	}
	Y = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < Z {
		i = Y
		goto h
	}
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(aa))) = Z + 1
	i = aa
	goto h
}
func Fn3886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, an, bD, A, ao, T, ap, U, aq, bE, bF, V, ar, W, as int32
	var B, bG, bH, bI, bJ, bK, at, X, Y, au, bL, av, aw, Z, n, o int32
	var bM, bN, bO, bP, ax, bQ, aa, ab, ac, ay, bR, d, t, bS, ad, k int32
	var bT, az, ae, aA, af, aB, bU, ag, f, g, bV, aC, bW, aD, bX, bY int32
	var c, ah, bZ, b0, b1, aE, b2, b3, p, q, aF, aG, ai, aj, aH, aI int32
	var l, h, C, D, r, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS int32
	var aT, u, aU, aV, ak, aW, b4, aX, b5, b6, e, al, b7, aY, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, F, v, cj, ck, w, am, aZ int32
	var a0, a1, cl, cm, x, a2, a3, a4, cn, a5, a6, s, G, H, a7, I int32
	var a8, a9, ba, bb, bc, bd, J, be, bf, K, bg, bh, L, bi, bj, N int32
	var bk, bl, bm, i, j, bn, bo, bp, bq, br, bs, O, bt, bu, P, bv int32
	var bw, y, Q, co, cp, cq, R, bx, by, S, bz, bA, bB, z int32
	var cr int64
	_, _ = bI, cq
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto x
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto y
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 40846
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bB = m.G1
	Fn3777(m, bB+40834, 179, bB+1905)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 40846
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+124398, b+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto a
J:
	y = n + 3
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		d = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = bR
K:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ad = bS
L:
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k == 0 {
		goto M
	}
	bT = m.G5
	if k != bT {
		goto N
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if az != 0 {
		ad = az
		goto L
	}
	ae = 0
	ag = ae
	f = ae
	g = ae
O:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[49])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto P
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	c = bX
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if c != 0 {
		goto R
	}
	bZ = m.G4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn3776(m, t, b0)
	a = m.M
	if b1 != 0 {
		goto S
	}
	G = ah
	H = 182
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bm = m.G1
	Fn3777(m, bm+40834, H, bm+1905)
	a = m.M
	i = G
	j = 0
g:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = j
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		z = j
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = j
	goto e
A:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
U:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bL == 0 {
		y = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto U
	}
	Z = av
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = b + 56 + Z<<2
V:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == 0 {
		y = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bN != 0 {
		goto W
	}
	y = n + 1
	goto a
F:
	bJ = m.G1
	bK = Fn3858(m, l3, ao, b+64, b+56, l2, A, bJ+40846)
	a = m.M
	if bK < 0 {
		goto c
	}
	goto A
x:
	if l2 != 2 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bE = m.G1
	bF = Fn3858(m, l3, ao, b+64, b+56, l2, A, bE+40846)
	a = m.M
	if bF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto y
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bP == 0 {
		goto J
	}
	ax = n + 4
	if ax != 2 {
		n = ax
		o = o + 16
		goto V
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ab:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ac:
	bU = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	ag = k
	f = af
	g = bU
	goto O
P:
	bY = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	c = bY
	goto Q
S:
	ak = m.G1
	Fn3777(m, ak+40834, 182, ak+1905)
	a = m.M
	Fn3778(m, t, b+92, b+84, b+88)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto ad
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = b5
ae:
	if e != 0 {
		goto af
	}
	G = ah
	H = 184
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G12
	if b2 == b3 {
		goto ah
	}
	l = c
	h = 0
	C = b + 68
	D = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	r = Fn3807(m, l, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if h == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if r != 0 {
		goto ai
	}
	G = aL
	H = 187
	goto i
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ai = 3
	aj = b + 64
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = q
	h = p
	C = aj
	D = ai
	goto t
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if E == aP {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	u = 0
	if g == u {
		i = u
		j = r
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		i = u
		j = r
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		i = u
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = r
	goto g
ad:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = b6
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G27
	if al != b7 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
an:
	v = 185
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[51])))
	w = Fn3885(m, b+80, ck)
	a = m.M
	if w == 0 {
		s = v
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = Fn3807(m, cm, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		s = v
		goto b
	}
	a4 = 0
	cn = m.G5
	Fn3815(m, x, a4, a4, cn)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		s = v
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = v
b:
	G = e
	H = s
	goto i
al:
	b8 = m.G26
	if al != b8 {
		goto ao
	}
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = cb
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if F != 0 {
		goto an
	}
	s = 185
	goto b
ao:
	cc = m.G10
	if al == cc {
		cd = m.G10
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = cf
		goto E
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[52])))
	ci = m.Env.PyObject_Format(m, e, ch)
	a = m.M
	F = ci
	goto E
}
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, an, bD, A, ao, T, ap, U, aq, bE, bF, V, ar, W, as int32
	var B, bG, bH, bI, bJ, bK, at, X, Y, au, bL, av, aw, Z, n, o int32
	var bM, bN, bO, bP, ax, bQ, aa, ab, ac, ay, bR, d, t, bS, ad, k int32
	var bT, az, ae, aA, af, aB, bU, ag, f, g, bV, aC, bW, aD, bX, bY int32
	var c, ah, bZ, b0, b1, aE, b2, b3, p, q, aF, aG, ai, aj, aH, aI int32
	var l, h, C, D, r, aJ, aK, aL, aM, aN, aO, E, aP, aQ, aR, aS int32
	var aT, u, aU, aV, ak, aW, b4, aX, b5, b6, e, al, b7, aY, b8, b9 int32
	var ca, cb, cc, cd, ce, cf, cg, ch, ci, F, v, cj, ck, w, am, aZ int32
	var a0, a1, cl, cm, x, a2, a3, a4, cn, a5, a6, s, G, H, a7, I int32
	var a8, a9, ba, bb, bc, bd, J, be, bf, K, bg, bh, L, bi, bj, N int32
	var bk, bl, bm, i, j, bn, bo, bp, bq, br, bs, O, bt, bu, P, bv int32
	var bw, y, Q, co, cp, cq, R, bx, by, S, bz, bA, bB, z int32
	var cr int64
	_, _ = bI, cq
	bC = m.G0
	b = bC - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	an = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bD
	cr = *(*int64)(unsafe.Add(a, uint32(an)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto x
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto x
	}
	ao = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto y
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 41091
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, B+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	bB = m.G1
	Fn3777(m, bB+41079, 190, bB+1905)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bx {
		goto d
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = by
	if by != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 41091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, Q+124398, b+32)
	a = m.M
	goto c
I:
	y = n + 2
	goto a
J:
	y = n + 3
	goto a
f:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ay {
		d = ac
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ay + 1
	bR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	d = bR
K:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bS = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ad = bS
L:
	k = *(*int32)(unsafe.Add(a, uint32(ad)))
	if k == 0 {
		goto M
	}
	bT = m.G5
	if k != bT {
		goto N
	}
M:
	az = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if az != 0 {
		ad = az
		goto L
	}
	ae = 0
	ag = ae
	f = ae
	g = ae
O:
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[53])))
	bW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aD == 0 {
		goto P
	}
	bX = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, d, aC)
	a = m.M
	c = bX
Q:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ah
	if c != 0 {
		goto R
	}
	bZ = m.G4
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn3776(m, t, b0)
	a = m.M
	if b1 != 0 {
		goto S
	}
	G = ah
	H = 193
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = ag
	if I == 0 {
		goto j
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		goto j
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	if f == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto n
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto o
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto o
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
o:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
p:
	bm = m.G1
	Fn3777(m, bm+41079, H, bm+1905)
	a = m.M
	i = G
	j = 0
g:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto z
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bo
	if bo != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if c == 0 {
		goto q
	}
	bp = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bp {
		goto q
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bq
	if bq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if i == 0 {
		goto r
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto r
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto s
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
s:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = j
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		z = j
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = j
	goto e
A:
	at = (2 - l2) & 3
	if at == 0 {
		Z = l2
		goto T
	}
	X = l2
	Y = b + 56 + l2<<2
	au = at
U:
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bL == 0 {
		y = X
		goto a
	}
	av = X + 1
	aw = au + -1
	if aw != 0 {
		X = av
		Y = Y + 4
		au = aw
		goto U
	}
	Z = av
T:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = Z
	o = b + 56 + Z<<2
V:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	if bM == 0 {
		y = n
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bN != 0 {
		goto W
	}
	y = n + 1
	goto a
F:
	bJ = m.G1
	bK = Fn3858(m, l3, ao, b+64, b+56, l2, A, bJ+41091)
	a = m.M
	if bK < 0 {
		goto c
	}
	goto A
x:
	if l2 != 2 {
		goto H
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto f
y:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bE = m.G1
	bF = Fn3858(m, l3, ao, b+64, b+56, l2, A, bE+41091)
	a = m.M
	if bF < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto A
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto y
W:
	bO = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bO == 0 {
		goto I
	}
	bP = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bP == 0 {
		goto J
	}
	ax = n + 4
	if ax != 2 {
		n = ax
		o = o + 16
		goto V
	}
	goto f
N:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aA + 1
ab:
	af = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < aB {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = aB + 1
ac:
	bU = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	ag = k
	f = af
	g = bU
	goto O
P:
	bY = m.Env.PyObject_GetAttr(m, d, aC)
	a = m.M
	c = bY
	goto Q
S:
	ak = m.G1
	Fn3777(m, ak+41079, 193, ak+1905)
	a = m.M
	Fn3778(m, t, b+92, b+84, b+88)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(b4)+72))
	if aX == 0 {
		goto ad
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, d, aW)
	a = m.M
	e = b5
ae:
	if e != 0 {
		goto af
	}
	G = ah
	H = 195
	goto i
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G12
	if b2 == b3 {
		goto ah
	}
	l = c
	h = 0
	C = b + 68
	D = -2147483646
t:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aa
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	r = Fn3807(m, l, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	if h == 0 {
		goto u
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = 0
	if r != 0 {
		goto ai
	}
	G = aL
	H = 198
	goto i
ah:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
aj:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aG + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = q
	ai = 3
	aj = b + 64
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		l = q
		h = p
		C = aj
		D = ai
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = q
	h = p
	C = aj
	D = ai
	goto t
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = ag
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aP
	if E == aP {
		goto v
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	if f == 0 {
		goto w
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	u = 0
	if g == u {
		i = u
		j = r
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		i = u
		j = r
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		i = u
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = r
	goto g
ad:
	b6 = m.Env.PyObject_GetAttr(m, d, aW)
	a = m.M
	e = b6
	goto ae
af:
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G27
	if al != b7 {
		goto al
	}
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aY + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
an:
	v = 196
	cj = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[54])))
	w = Fn3885(m, b+80, ck)
	a = m.M
	if w == 0 {
		s = v
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aZ = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(am))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, am)
	a = m.M
C:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	x = Fn3807(m, cm, b+68, -2147483647)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if x == 0 {
		s = v
		goto b
	}
	a4 = 0
	cn = m.G5
	Fn3815(m, x, a4, a4, cn)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		s = v
		goto b
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		s = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = v
b:
	G = e
	H = s
	goto i
al:
	b8 = m.G26
	if al != b8 {
		goto ao
	}
	b9 = m.G26
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+44))
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = cb
E:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	if F != 0 {
		goto an
	}
	s = 196
	goto b
ao:
	cc = m.G10
	if al == cc {
		cd = m.G10
		ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
		cf = m.T0[ce].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = cf
		goto E
	}
	cg = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[52])))
	ci = m.Env.PyObject_Format(m, e, ch)
	a = m.M
	F = ci
	goto E
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ay, bZ, b, b0, ag, ah, az, ai, b1, b2, p, R, b3, b4, b5, S int32
	var aA, f, b6, aB, b7, aC, b8, T, b9, ca, cb, aD, aE, cc, g, aF int32
	var cd, aG, ce, aH, cf, cg, c, aj, aI, aJ, aK, ch, ak, ci, D, aL int32
	var aM, cj, ck, cl, aN, h, cm, cn, al, am, aO, aP, aQ, aR, x, E int32
	var aS, aT, aU, j, aV, aW, aX, aY, aZ, co, cp, F, G, a0, a1, an int32
	var ao, a2, a3, k, q, U, V, a4, r, a5, a6, a7, a8, a9, W, H int32
	var X, ba, bb, e, bc, bd, be, ap, d, aq, l, ar, bf, cq, cr, i int32
	var bg, bh, bi, Y, bj, cs, ct, bk, bl, bm, bn, bo, bp, bq, cu, cv int32
	var I, J, br, bs, as, at, bt, bu, Z, s, n, aa, bv, y, bw, bx int32
	var by, bz, bA, ab, bB, bC, bD, bE, bF, bG, au, av, bH, bI, bJ, z int32
	var A, B, C, bK, K, aw, ac, ad, ae, bL, bM, bN, ax, L, N, O int32
	var P, bO, bP, t, u, v, w, bQ, bR, bS, bT, bU, bV, o, af, bW int32
	var bX, bY, Q int32
	var cw int64
	_, _ = b5, cb
	ay = 0
	bZ = m.G0
	b = bZ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ay
	b0 = m.G1
	cw = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cw
	if l3 == ay {
		goto p
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag < 0 {
		goto a
	}
	if ag == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 14665
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = T + 124857
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, T+124398, b)
	a = m.M
a:
	bY = m.G1
	Fn3922(m, bY+14637, 224, bY+2454)
	a = m.M
	Q = 0
c:
	m.G0 = b + 64
	return Q
r:
	if g != 0 {
		goto O
	}
	aF = m.G1
	Fn3922(m, aF+14637, 227, aF+2454)
	a = m.M
	o = 0
d:
	af = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if af == 0 {
		Q = o
		goto c
	}
	bW = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bW {
		Q = o
		goto c
	}
	bX = bW + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bX
	if bX != 0 {
		Q = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	Q = o
	goto c
P:
	cc = m.Env.PyObject_GetAttr(m, f, aB)
	a = m.M
	g = cc
	goto r
Q:
	if p == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
e:
	b6 = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[56])))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aC == 0 {
		goto P
	}
	b8 = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, f, aB)
	a = m.M
	g = b8
	goto r
p:
	if l2 != 1 {
		goto N
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aA {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aA + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	f = S
	goto e
q:
	ai = 0
	b1 = m.G1
	b2 = Fn4005(m, l3, l1+l2<<2, b+56, ai, b+52, l2, ag, b1+14665, ai)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if b2 < ai {
		goto Q
	}
	if l2 != 0 {
		f = p
		goto e
	}
	if p != 0 {
		f = p
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R + 14665
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = R + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = R + 124857
	b3 = m.G15
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, R+124398, b+32)
	a = m.M
	goto a
M:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < az {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = az + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ah
	goto q
O:
	cd = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[57])))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if aH == 0 {
		goto T
	}
	cf = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	c = cf
U:
	if c != 0 {
		goto V
	}
	aj = 0
	K = g
	aw = 227
	ac = aj
	ad = aj
	ae = aj
s:
	bL = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bL {
		goto t
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bM
	if bM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
t:
	bN = m.G1
	Fn3922(m, bN+14637, aw, bN+2454)
	a = m.M
	ax = 0
	if c == ax {
		t = ax
		u = ac
		v = ad
		w = ae
		goto f
	}
	L = ax
	N = ac
	O = ad
	P = ae
u:
	bO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bO {
		t = L
		u = N
		v = O
		w = P
		goto f
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bP
	if bP != 0 {
		t = L
		u = N
		v = O
		w = P
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = L
	u = N
	v = O
	w = P
f:
	if v == 0 {
		goto g
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bQ {
		goto g
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bR
	if bR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	if u == 0 {
		goto h
	}
	bS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bS {
		goto h
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bT
	if bT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	if w == 0 {
		o = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bU {
		o = t
		goto d
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bV
	if bV != 0 {
		o = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	o = t
	goto d
T:
	cg = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	c = cg
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aK = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[58])))
	ak = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[59])))
	ci = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, ch, ak, ci)
	a = m.M
	if D == 0 {
		goto W
	}
	aL = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aL {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aL + 1
	h = D
w:
	cm = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cn = m.G12
	if cm == cn {
		goto X
	}
	x = 0
	E = h
	aS = b + 60
	aT = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aU = 0
	j = Fn3921(m, E, aS, aT, aU)
	a = m.M
	if x == aU {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
x:
	if j == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ + 1
Z:
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co == cp {
		goto aa
	}
	k = 0
	q = c
	U = b + 60
	V = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	a4 = 0
	r = Fn3921(m, q, U, V, a4)
	a = m.M
	if k == a4 {
		goto l
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto l
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	a7 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a7 {
		goto y
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a8
	if a8 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	a9 = 229
	if r == 0 {
		bH = j
		bI = a9
		goto z
	}
	W = 0
	H = Fn4037(m, r, W, W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if H == W {
		goto ab
	}
	if 1073741823 < X {
		goto A
	}
	ba = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
A:
	bb = 0
	e = m.Env.PyList_New(m, bb)
	a = m.M
	if e != 0 {
		goto ac
	}
	z = H
	A = j
	B = bb
	C = 230
b:
	bK = m.G1
	Fn3922(m, bK+14637, C, bK+2454)
	a = m.M
	L = 0
	N = z
	O = A
	P = B
	goto u
z:
	bJ = 0
	z = bJ
	A = bH
	B = bJ
	C = bI
	goto b
j:
	bH = 0
	bI = 228
	goto z
W:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ad
	}
	cj = m.G22
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aM, ck)
	a = m.M
	if cl == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aN = Fn3929(m, ak)
	a = m.M
	if aN == 0 {
		goto j
	}
	h = aN
	goto w
X:
	al = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < aO {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = aO + 1
ae:
	aP = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aP {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aP + 1
af:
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
	x = am
	E = al
	aS = b + 56
	aT = 2
	goto Y
aa:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = a0 + 1
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = a1 + 1
ah:
	an = 2
	ao = b + 56
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		k = G
		q = F
		U = ao
		V = an
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		k = G
		q = F
		U = ao
		V = an
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = G
	q = F
	U = ao
	V = an
	goto k
m:
	z = d
	A = au
	B = e
	C = av
	goto b
ab:
	if 1073741823 < X {
		goto C
	}
	bG = X + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	z = 0
	A = j
	B = W
	C = a9
	goto b
ac:
	bc = 231
	bd = Fn4007(m, j, H)
	a = m.M
	if !(0 <= bd) {
		z = H
		A = j
		B = e
		C = bc
		goto b
	}
	ap = bd
	aq = H
	ar = j
	be = ap
	d = aq
	l = ar
ai:
	if be == 0 {
		goto aj
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	cq = m.G1
	cr = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	i = m.Env.PyObject_VectorcallMethod(m, cr, b+56, int32(-2147483646), int32(0))
	a = m.M
	bg = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bg {
		goto D
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bh
	if bh != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	if i != 0 {
		goto al
	}
	au = l
	av = 232
	goto m
E:
	z = ab
	A = d
	B = e
	C = bc
	goto b
F:
	bl = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bl {
		goto G
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bn {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = bn + 1
am:
	bo = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
H:
	bq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bq {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bq + 1
an:
	cu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cv = m.G12
	if cu == cv {
		goto ao
	}
	Z = -2147483647
	s = c
	n = 0
	aa = b + 60
n:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	bv = 0
	y = Fn3921(m, s, aa, Z, bv)
	a = m.M
	if n == bv {
		goto o
	}
	bw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bw {
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bx
	if bx != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	by = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < by {
		goto I
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bz
	if bz != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
I:
	if y != 0 {
		goto ap
	}
	au = d
	av = 234
	goto m
aj:
	bk = m.Env.PyList_AsTuple(m, e)
	a = m.M
	if bk == 0 {
		goto aq
	}
	L = bk
	N = d
	O = l
	P = e
	goto u
al:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bi <= Y {
		goto J
	}
	if Y <= bi>>1 {
		goto J
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bj + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y + 1
	cs = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cs+Y<<2))) = i
	goto F
J:
	ct = m.Env.PyList_Append(m, e, i)
	a = m.M
	if ct != -1 {
		goto F
	}
	K = i
	aw = 232
	ac = d
	ad = l
	ae = e
	goto s
aq:
	au = l
	av = 235
	goto m
ao:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = br + 1
as:
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = bs + 1
at:
	as = 2
	at = b + 56
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		Z = as
		s = I
		n = J
		aa = at
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		Z = as
		s = I
		n = J
		aa = at
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	Z = as
	s = I
	n = J
	aa = at
	goto n
ap:
	bA = 0
	ab = Fn4037(m, y, bA, bA)
	a = m.M
	if ab == 0 {
		K = y
		aw = 234
		ac = d
		ad = d
		ae = e
		goto s
	}
	bB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bB {
		goto K
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bC
	if bC != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
K:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bD {
		goto L
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bE
	if bE != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
L:
	bF = Fn4007(m, d, ab)
	a = m.M
	if 0 <= bF {
		ap = bF
		aq = ab
		ar = d
		be = ap
		d = aq
		l = ar
		goto ai
	}
	goto E
	goto E
}
func Fn4966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bk, d, bl, Q, R, Y, S, bm, bn, u, J, bo, bp, bq, K int32
	var Z, b, c, aa, L, br, bs, bt, ab, ac, T, bu, bv, bw, ad, bx int32
	var U, by, E, ae, af, bz, bA, bB, ag, h, bC, ah, bD, ai, bE, bF int32
	var p, aj, ak, al, bG, bH, i, bI, bJ, bK, bL, bM, V, am, an, ao int32
	var ap, bN, aq, bO, ar, bP, bQ, A, as, at, bR, bS, au, bT, av, bU int32
	var bV, v, bW, bX, bY, aw, ax, bZ, ay, b0, az, b1, b2, B, aA, aB int32
	var b3, b4, aC, b5, aD, b6, b7, w, b8, b9, ca, aE, aF, cb, aG, cc int32
	var aH, cd, ce, C, aI, aJ, cf, cg, aK, ch, aL, ci, cj, x, ck, cl int32
	var cm, aM, aN, cn, aO, co, aP, cp, cq, D, aQ, aR, cr, cs, ct, cu int32
	var cv, aS, cw, W, cx, F, aT, aU, cy, cz, cA, aV, j, cB, aW, cC int32
	var aX, cD, cE, e, aY, aZ, G, f, cF, a0, cG, a1, cH, cI, a2, cJ int32
	var cK, cL, cM, a3, N, a4, a5, a6, a7, k, q, r, s, a8, a9, l int32
	var n, o, ba, bb, H, O, bc, bd, g, be, y, z, bf, bg, t, P int32
	var bh, bi, bj, I int32
	var cN int64
	_, _ = bq, bt
	X = 0
	bk = m.G0
	d = bk - 80
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = X
	bl = m.G1
	cN = *(*int64)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = cN
	if l3 == X {
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto b
	}
	if Q == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(d+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 69862
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L + 4654
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L + 124857
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, L+124398, d)
	a = m.M
b:
	bj = m.G1
	Fn4873(m, bj+69830, 208, bj+2233)
	a = m.M
	I = 0
h:
	m.G0 = d + 80
	return I
e:
	P = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if P == 0 {
		I = t
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bh {
		I = t
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bi
	if bi != 0 {
		I = t
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	I = t
	goto h
G:
	T = 0
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[62])))
	bw = m.Env.PyDict_SetItem(m, c, bv, b)
	a = m.M
	if T <= bw {
		goto H
	}
	k = c
	q = T
	r = 0
	s = 209
c:
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		goto p
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if q == 0 {
		H = r
		O = s
		goto k
	}
	l = q
	n = r
	o = s
d:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		H = n
		O = o
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		H = n
		O = o
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	H = n
	O = o
k:
	bc = m.G1
	Fn4873(m, bc+69830, O, bc+2233)
	a = m.M
	bd = 0
	if H != 0 {
		y = bd
		z = H
		goto f
	}
	t = bd
	goto e
I:
	if u == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
l:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto G
	}
	aa = m.G1
	Fn4873(m, aa+69830, 209, aa+2233)
	a = m.M
	t = 0
	goto e
n:
	if l2 != 1 {
		goto F
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = K
	b = K
	goto l
o:
	S = 0
	bm = m.G1
	bn = Fn4950(m, l3, l1+l2<<2, d+64, S, d+76, l2, Q, bm+69862, S)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)+76))
	if bn < S {
		goto I
	}
	if l2 != 0 {
		b = u
		goto l
	}
	if u != 0 {
		b = u
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J + 69862
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J + 124857
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, J+124398, d+32)
	a = m.M
	goto b
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Y {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Y + 1
K:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = R
	goto o
f:
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bf {
		t = y
		goto e
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bg
	if bg != 0 {
		t = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = y
	goto e
a:
	be = m.G1
	Fn4873(m, be+69830, g, be+2233)
	a = m.M
	y = 0
	z = c
	goto f
m:
	g = 212
	goto a
H:
	ad = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[63])))
	U = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[64])))
	by = *(*int32)(unsafe.Add(a, uint32(U)+12))
	E = m.Env.X_PyDict_GetItem_KnownHash(m, bx, U, by)
	a = m.M
	if E == 0 {
		goto L
	}
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		h = E
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
	h = E
q:
	bC = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[65])))
	bD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ai == 0 {
		goto M
	}
	bE = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, h, ah)
	a = m.M
	p = bE
N:
	if p != 0 {
		goto O
	}
	k = h
	q = T
	r = c
	s = 212
	goto c
L:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto P
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, af, bA)
	a = m.M
	if bB == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ag = Fn4875(m, U)
	a = m.M
	if ag == 0 {
		goto m
	}
	h = ag
	goto q
M:
	bF = m.Env.PyObject_GetAttr(m, h, ah)
	a = m.M
	p = bF
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aj {
		goto r
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ak
	if ak != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	al = 212
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[66])))
	i = m.Env.PyObject_RichCompare(m, p, bH, int32(5))
	a = m.M
	if i == 0 {
		l = p
		n = c
		o = al
		goto d
	}
	bI = m.G18
	if i == bI {
		goto s
	}
	bJ = m.G17
	if i == bJ {
		goto s
	}
	bK = m.G5
	if i != bK {
		goto Q
	}
s:
	bL = m.G18
	V = base.B2i32(i == bL)
R:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	if 0 <= V {
		goto S
	}
	l = p
	n = c
	o = al
	goto d
Q:
	bM = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	V = bM
	goto R
S:
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if V == 0 {
		goto g
	}
	bN = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[67])))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if ar == 0 {
		goto T
	}
	bP = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, b, aq)
	a = m.M
	A = bP
U:
	if A == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
v:
	bR = m.G5
	if A == bR {
		goto g
	}
	bS = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[67])))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if av == 0 {
		goto V
	}
	bU = m.T0[av].(func(*base.Module, int32, int32) int32)(m, b, au)
	a = m.M
	v = bU
W:
	if v != 0 {
		goto X
	}
	g = 213
	goto a
g:
	bZ = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[68])))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b0)+72))
	if az == 0 {
		goto Y
	}
	b1 = m.T0[az].(func(*base.Module, int32, int32) int32)(m, b, ay)
	a = m.M
	B = b1
Z:
	if B != 0 {
		goto aa
	}
	g = 216
	goto a
T:
	bQ = m.Env.PyObject_GetAttr(m, b, aq)
	a = m.M
	A = bQ
	goto U
V:
	bV = m.Env.PyObject_GetAttr(m, b, au)
	a = m.M
	v = bV
	goto W
X:
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[69])))
	bY = m.Env.PyDict_SetItem(m, c, bX, v)
	a = m.M
	if !(0 <= bY) {
		l = v
		n = c
		o = 213
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ax
	if ax != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto g
Y:
	b2 = m.Env.PyObject_GetAttr(m, b, ay)
	a = m.M
	B = b2
	goto Z
aa:
	aA = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	b3 = m.G5
	if B == b3 {
		goto i
	}
	b4 = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[68])))
	b5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aD == 0 {
		goto ab
	}
	b6 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, b, aC)
	a = m.M
	w = b6
ac:
	if w != 0 {
		goto ad
	}
	g = 217
	goto a
i:
	cb = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[70])))
	cc = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(cc)+72))
	if aH == 0 {
		goto ae
	}
	cd = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, b, aG)
	a = m.M
	C = cd
af:
	if C != 0 {
		goto ag
	}
	g = 220
	goto a
ab:
	b7 = m.Env.PyObject_GetAttr(m, b, aC)
	a = m.M
	w = b7
	goto ac
ad:
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[68])))
	ca = m.Env.PyDict_SetItem(m, c, b9, w)
	a = m.M
	if !(0 <= ca) {
		l = w
		n = c
		o = 217
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto i
ae:
	ce = m.Env.PyObject_GetAttr(m, b, aG)
	a = m.M
	C = ce
	goto af
ag:
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	cf = m.G18
	if C == cf {
		goto j
	}
	cg = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[70])))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aL == 0 {
		goto ah
	}
	ci = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, b, aK)
	a = m.M
	x = ci
ai:
	if x != 0 {
		goto aj
	}
	g = 221
	goto a
j:
	cn = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[71])))
	co = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if aP == 0 {
		goto ak
	}
	cp = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, b, aO)
	a = m.M
	D = cp
al:
	if D != 0 {
		goto am
	}
	g = 225
	goto a
ah:
	cj = m.Env.PyObject_GetAttr(m, b, aK)
	a = m.M
	x = cj
	goto ai
aj:
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[70])))
	cm = m.Env.PyDict_SetItem(m, c, cl, x)
	a = m.M
	if !(0 <= cm) {
		l = x
		n = c
		o = 221
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto j
ak:
	cq = m.Env.PyObject_GetAttr(m, b, aO)
	a = m.M
	D = cq
	goto al
am:
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
y:
	cr = m.G17
	if D != cr {
		goto an
	}
	cs = m.G1
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[71])))
	cu = m.G17
	cv = m.Env.PyDict_SetItem(m, c, ct, cu)
	a = m.M
	if !(0 <= cv) {
		g = 226
		goto a
	}
an:
	aS = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[63])))
	W = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[72])))
	cx = *(*int32)(unsafe.Add(a, uint32(W)+12))
	F = m.Env.X_PyDict_GetItem_KnownHash(m, cw, W, cx)
	a = m.M
	if F == 0 {
		goto ao
	}
	aT = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aT {
		j = F
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aT + 1
	j = F
z:
	cB = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[73])))
	cC = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if aX == 0 {
		goto ap
	}
	cD = m.T0[aX].(func(*base.Module, int32, int32) int32)(m, j, aW)
	a = m.M
	e = cD
aq:
	if e != 0 {
		goto ar
	}
	l = j
	n = c
	o = 228
	goto d
ao:
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto A
	}
	cy = m.G22
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = m.Env.PyErr_GivenExceptionMatches(m, aU, cz)
	a = m.M
	if cA != 0 {
		goto as
	}
	g = 228
	goto a
A:
	aV = Fn4875(m, W)
	a = m.M
	if aV != 0 {
		j = aV
		goto z
	}
	g = 228
	goto a
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ap:
	cE = m.Env.PyObject_GetAttr(m, j, aW)
	a = m.M
	e = cE
	goto aq
ar:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	G = 228
	f = m.Env.PyDict_Copy(m, c)
	a = m.M
	if f == 0 {
		k = e
		q = 0
		r = c
		s = G
		goto c
	}
	cF = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[74])))
	cG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(cG)+64))
	if a1 == 0 {
		goto at
	}
	cH = m.G1
	cI = m.Env.Py_EnterRecursiveCall(m, cH+12755)
	a = m.M
	if cI != 0 {
		k = e
		q = f
		r = c
		s = G
		goto c
	}
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, e, a0, f)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a2 != 0 {
		N = a2
		goto C
	}
	cJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if cJ != 0 {
		k = e
		q = f
		r = c
		s = G
		goto c
	}
	cK = m.G1
	cL = m.G20
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	m.Env.PyErr_SetString(m, cM, cK+51292)
	a = m.M
	k = e
	q = f
	r = c
	s = G
	goto c
C:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		y = N
		z = c
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		y = N
		z = c
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	y = N
	z = c
	goto f
at:
	a3 = m.Env.PyObject_Call(m, e, a0, f)
	a = m.M
	if a3 == 0 {
		k = e
		q = f
		r = c
		s = G
		goto c
	}
	N = a3
	goto C
}
func Fn6666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bv, b, ae, bw, B, af, O, ag, P, ah, Q, bx, by, R, ai, S int32
	var aj, C, bz, bA, bB, T, bC, bD, ak, U, V, al, bE, am, an, W int32
	var r, s, bF, bG, bH, bI, ao, ap, bJ, D, bK, X, bL, v, aq, ar int32
	var bM, bN, bO, as, i, bP, at, bQ, au, bR, bS, d, w, av, aw, bT int32
	var ax, bU, ay, bV, bW, c, az, Y, bX, aA, aB, bY, bZ, b0, b1, b2 int32
	var b3, b4, b5, b6, b7, b8, E, b9, F, Z, aC, g, aD, ca, cb, cc int32
	var aE, j, aF, aG, cd, ce, aa, ab, aH, aI, aJ, aK, k, h, aL, aM int32
	var aN, cf, n, aO, G, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, o int32
	var cg, ch, ci, aZ, a0, a1, H, ac, cj, ck, cl, a2, a3, cm, cn, e int32
	var a4, a5, a6, a7, co, cp, a8, a9, ad, ba, bb, bc, bd, be, p, l int32
	var q, bf, bg, x, t, u, bh, bi, bj, bk, f, bl, y, I, bm, bn int32
	var J, bo, bp, z, K, cq, cr, cs, L, bq, br, N, bs, bt, bu, A int32
	var ct int64
	_, _ = bB, cs
	bv = m.G0
	b = bv - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	ct = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ct
	if l3 == 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto d
	}
	if B == 0 {
		goto n
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto o
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 39833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27538
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+124398, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bs = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bs {
		goto h
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bt
	if bt != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bu = m.G1
	Fn6524(m, bu+39779, 297, bu+2958)
	a = m.M
	A = 0
f:
	m.G0 = b + 96
	return A
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = z
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 39833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, K+124398, b+32)
	a = m.M
	goto d
I:
	z = r + 2
	goto b
J:
	z = r + 3
	goto b
g:
	ap = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[77])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[78])))
	bL = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bK, X, bL)
	a = m.M
	if v == 0 {
		goto K
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		i = v
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aq + 1
	i = v
p:
	bP = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[79])))
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if au == 0 {
		goto L
	}
	bR = m.T0[au].(func(*base.Module, int32, int32) int32)(m, i, at)
	a = m.M
	d = bR
M:
	w = 298
	if d != 0 {
		goto N
	}
	p = 0
	l = i
	q = w
c:
	bf = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	if p != 0 {
		goto O
	}
	f = q
a:
	bl = m.G1
	Fn6524(m, bl+39779, f, bl+2958)
	a = m.M
	y = 0
P:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		A = y
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bo {
		A = y
		goto f
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bp
	if bp != 0 {
		A = y
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	A = y
	goto f
r:
	ak = (2 - l2) & 3
	if ak == 0 {
		W = l2
		goto Q
	}
	U = l2
	V = b + 56 + l2<<2
	al = ak
R:
	bE = *(*int32)(unsafe.Add(a, uint32(V)))
	if bE == 0 {
		z = U
		goto b
	}
	am = U + 1
	an = al + -1
	if an != 0 {
		U = am
		V = V + 4
		al = an
		goto R
	}
	W = am
Q:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = W
	s = b + 56 + W<<2
S:
	bF = *(*int32)(unsafe.Add(a, uint32(s)))
	if bF == 0 {
		z = r
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bG != 0 {
		goto T
	}
	z = r + 1
	goto b
F:
	T = 0
	bC = m.G1
	bD = Fn6625(m, l3, af, b+80, T, b+56, l2, B, bC+39833, T)
	a = m.M
	if bD < T {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto H
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto g
o:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = 0
	bx = m.G1
	by = Fn6625(m, l3, af, b+80, Q, b+56, l2, B, bx+39833, Q)
	a = m.M
	if by < Q {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto o
T:
	bH = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bH == 0 {
		goto I
	}
	bI = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bI == 0 {
		goto J
	}
	ao = r + 4
	if ao != 2 {
		r = ao
		s = s + 16
		goto S
	}
	goto g
K:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto s
	}
	bM = m.G22
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, ar, bN)
	a = m.M
	if bO != 0 {
		goto Y
	}
	f = 298
	goto a
s:
	as = Fn6527(m, X)
	a = m.M
	if as != 0 {
		i = as
		goto p
	}
	f = 298
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
L:
	bS = m.Env.PyObject_GetAttr(m, i, at)
	a = m.M
	d = bS
	goto M
j:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto t
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
t:
	if u == 0 {
		f = t
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bj {
		f = t
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bk
	if bk != 0 {
		f = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = t
	goto a
N:
	av = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bT = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[80])))
	bU = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if ay == 0 {
		goto Z
	}
	bV = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, D, ax)
	a = m.M
	c = bV
aa:
	az = 299
	if c != 0 {
		goto ab
	}
	x = d
	t = az
	u = 0
	goto j
Z:
	bW = m.Env.PyObject_GetAttr(m, D, ax)
	a = m.M
	c = bW
	goto aa
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bX = m.G27
	if Y != bX {
		goto ac
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto ad
	}
	g = c
k:
	aD = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = Fn6626(m, b+80, 3, cc+137, aE<<25>>31+int32(uint32(aE)>>2)&7)
	a = m.M
	if j == 0 {
		x = d
		t = az
		u = g
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G12
	if cd == ce {
		goto ae
	}
	k = d
	h = 0
	aL = b + 72
	aM = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	aN = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[84])))
	if n == 0 {
		goto ag
	}
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aO + 1
ah:
	G = m.Env.PyObject_Vectorcall(m, k, aL, aM, n)
	a = m.M
	if h == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto w
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto y
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	if G != 0 {
		goto ai
	}
	f = 298
	goto a
z:
	if 1073741823 < Z {
		g = F
		goto k
	}
	aC = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		g = F
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = F
	goto k
ac:
	bY = m.G26
	if Y != bY {
		goto aj
	}
	bZ = m.G26
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+44))
	b1 = m.T0[b0].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	E = b1
A:
	if E != 0 {
		goto ak
	}
	p = d
	l = c
	q = 299
	goto c
ad:
	aB = aA + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	F = c
	Z = aB
	goto z
aj:
	b2 = m.G10
	if Y == b2 {
		b3 = m.G10
		b4 = *(*int32)(unsafe.Add(a, uint32(b3)+44))
		b5 = m.T0[b4].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		E = b5
		goto A
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[85])))
	b8 = m.Env.PyObject_Format(m, c, b7)
	a = m.M
	E = b8
	goto A
ak:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	F = E
	Z = b9
	goto z
ae:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aH + 1
al:
	aI = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aI {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aI + 1
am:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	k = aa
	h = ab
	aL = b + 68
	aM = 2
	goto af
ag:
	if h == 0 {
		p = k
		l = j
		q = w
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bd {
		p = k
		l = j
		q = w
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = be
	if be != 0 {
		p = k
		l = j
		q = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	p = k
	l = j
	q = w
	goto c
ai:
	aX = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
C:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if o == 0 {
		cg = m.G1
		ch = m.G6
		ci = *(*int32)(unsafe.Add(a, uint32(ch)))
		m.Env.PyErr_SetString(m, ci, cg+51173)
		a = m.M
		f = 303
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aZ {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a0 = b + 72
	a1 = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[86])))
	ac = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[87])))
	if ac != cj {
		goto ao
	}
	a2 = 24
ap:
	a3 = *(*int32)(unsafe.Add(a, uint32(H+a2)))
	if a3 == 0 {
		goto D
	}
	cm = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, a0, -2147483646, 0)
	a = m.M
	e = cm
aq:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
E:
	a6 = 303
	if e == 0 {
		f = a6
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a7 + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	a8 = m.Env.PyObject_VectorcallMethod(m, cp, b+68, int32(-2147483646), int32(0))
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a9 {
		goto m
	}
	ad = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		bb = ad
		goto as
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba
as:
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if a8 == 0 {
		f = a6
		goto a
	}
	y = a8
	goto P
D:
	cn = m.Env.PyObject_VectorcallDict(m, H, a0, int32(-2147483646), int32(0))
	a = m.M
	e = cn
	goto aq
ao:
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+85)))
	if ck&8 == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	a2 = cl
	goto ap
O:
	x = p
	t = q
	u = 0
	goto j
}
func Fn7609(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bN, b, as, bO, A, at, Z, au, aa, av, bP, bQ, ab, aw, ac, ax int32
	var B, bR, bS, bT, bU, bV, ay, ad, ae, az, bW, aA, aB, af, k, l int32
	var bX, bY, bZ, b0, aC, aD, c, ag, t, b1, ah, g, b2, aE, ai, aF int32
	var aj, aG, b3, ak, n, o, aH, aI, aJ, p, aK, aL, aM, aN, al, am int32
	var b4, b5, d, e, aO, aP, b6, b7, b8, C, b9, ca, cb, aQ, q, aR int32
	var cc, cd, ce, aS, aT, cf, cg, D, an, aU, aV, aW, aX, aY, ao, aZ int32
	var u, ch, ci, r, a0, a1, a2, a3, a4, a5, E, a6, a7, a8, a9, F int32
	var ba, bb, bc, bd, be, bf, G, H, I, bg, J, K, L, N, bh, bi int32
	var ap, bj, bk, O, cj, ck, cl, bl, aq, cm, bm, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, P, h, v, cy, cz, w, bn, bo, bp, cA int32
	var cB, x, bq, br, s, bs, bt, i, f, Q, bu, bv, R, bw, bx, S int32
	var by, bz, bA, bB, bC, ar, bD, T, U, bE, bF, j, V, bG, bH, y int32
	var W, cC, cD, cE, X, bI, bJ, Y, bK, bL, bM, z int32
	var cF int64
	_, _ = bT, cE
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	cF = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cF
	if l3 == 0 {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto s
	}
	at = l1 + l2<<2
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 38110
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27538
	bR = m.G15
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, B+124398, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Y == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
i:
	bM = m.G1
	Fn7462(m, bM+38079, 323, bM+1676)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	X = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if X == 0 {
		goto d
	}
	bI = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bI {
		goto d
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bJ
	if bJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W + 38110
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = W + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = W + 27538
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, W+124398, b+32)
	a = m.M
	goto c
J:
	y = k + 2
	goto b
K:
	y = k + 3
	goto b
f:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	ah = b1
L:
	g = *(*int32)(unsafe.Add(a, uint32(ah)))
	if g == 0 {
		goto M
	}
	b2 = m.G5
	if g != b2 {
		goto N
	}
M:
	aE = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if aE != 0 {
		ah = aE
		goto L
	}
	ai = 0
	ak = ai
	n = ai
	o = ai
O:
	aH = 325
	aI = 0
	aJ = m.Env.PyObject_Size(m, c)
	a = m.M
	if aJ == -1 {
		goto u
	}
	p = m.Env.PyLong_FromSsize_t(m, aJ)
	a = m.M
	if p == 0 {
		goto u
	}
	aK = 0
	aL = Fn7610(m, p, aD)
	a = m.M
	if aK <= aL {
		goto P
	}
	J = p
	K = aH
	L = aK
	N = 0
j:
	bh = J
	bi = 0
	ap = K
	bj = L
	bk = N
Q:
	Fn7445(m, bi)
	a = m.M
	Fn7445(m, bh)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	Fn7445(m, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = O
	Fn7445(m, bj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = Fn7562(m, t, ck)
	a = m.M
	if cl == O {
		i = ap
		f = aI
		goto a
	}
	bl = m.G1
	Fn7462(m, bl+38079, ap, bl+1676)
	a = m.M
	Fn7560(m, t, b+92, b+88, b+84)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cm = m.G27
	if aq != cm {
		goto R
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		h = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = bm + 1
	h = c
v:
	v = 332
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[91])))
	w = m.Env.PyUnicode_Concat(m, cz, h)
	a = m.M
	if w != 0 {
		goto S
	}
	i = v
	f = h
a:
	Fn7564(m, t, n, ak, o)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if Q == 0 {
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bu {
		goto k
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bv
	if bv != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto l
	}
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bw {
		goto l
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bx
	if bx != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto m
	}
	by = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < by {
		goto m
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bz
	if bz != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
m:
	if f == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bA {
		goto n
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bB
	if bB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	bC = m.G1
	Fn7462(m, bC+38079, i, bC+1676)
	a = m.M
	ar = 0
	bD = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bD == ar {
		j = ar
		goto o
	}
	T = bD
	U = ar
T:
	bE = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bE {
		j = U
		goto o
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bF
	if bF != 0 {
		j = U
		goto o
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
	j = U
o:
	V = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if V == 0 {
		z = j
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bG {
		z = j
		goto e
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bH
	if bH != 0 {
		z = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	z = j
	goto e
w:
	ay = (2 - l2) & 3
	if ay == 0 {
		af = l2
		goto U
	}
	ad = l2
	ae = b + 64 + l2<<2
	az = ay
V:
	bW = *(*int32)(unsafe.Add(a, uint32(ae)))
	if bW == 0 {
		y = ad
		goto b
	}
	aA = ad + 1
	aB = az + -1
	if aB != 0 {
		ad = aA
		ae = ae + 4
		az = aB
		goto V
	}
	af = aA
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = af
	l = b + 64 + af<<2
W:
	bX = *(*int32)(unsafe.Add(a, uint32(l)))
	if bX == 0 {
		y = k
		goto b
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bY != 0 {
		goto X
	}
	y = k + 1
	goto b
G:
	bU = m.G1
	bV = Fn7553(m, l3, at, b+72, b+64, l2, A, bU+38110)
	a = m.M
	if bV < 0 {
		goto c
	}
	goto w
s:
	if l2 != 2 {
		goto I
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aw {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aw + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ac
	goto f
t:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
	bP = m.G1
	bQ = Fn7553(m, l3, at, b+72, b+64, l2, A, bP+38110)
	a = m.M
	if bQ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
H:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	goto t
X:
	bZ = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bZ == 0 {
		goto J
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if b0 == 0 {
		goto K
	}
	aC = k + 4
	if aC != 2 {
		k = aC
		l = l + 16
		goto W
	}
	goto f
N:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
ac:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aG {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aG + 1
ad:
	b3 = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	ak = g
	n = aj
	o = b3
	goto O
g:
	bg = 0
	J = bg
	K = H
	L = I
	N = bg
	goto j
u:
	H = aH
	I = 0
	goto g
P:
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aL == 0 {
		goto ae
	}
	al = 326
	am = 0
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[92])))
	d = Fn7458(m, b5)
	a = m.M
	if d == am {
		H = al
		I = am
		goto g
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto af
	}
	J = 0
	K = 328
	L = am
	N = d
	goto j
h:
	J = G
	K = 328
	L = e
	N = d
	goto j
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a8 + 1
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)+92))
	F = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ak
	if F == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	if n == 0 {
		goto q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	if o == 0 {
		goto r
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto r
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	T = c
	U = c
	goto T
af:
	aO = 0
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[93])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[94])))
	b8 = m.Env.PyDict_SetItem(m, e, b6, b7)
	a = m.M
	if b8 < aO {
		G = aO
		goto h
	}
	C = 0
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[95])))
	cb = m.Env.PyDict_SetItem(m, e, ca, aD)
	a = m.M
	if cb < C {
		G = C
		goto h
	}
	aQ = m.Env.PyObject_Size(m, c)
	a = m.M
	if aQ == -1 {
		G = C
		goto h
	}
	q = m.Env.PyLong_FromSsize_t(m, aQ)
	a = m.M
	if q == 0 {
		G = C
		goto h
	}
	aR = 0
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[96])))
	ce = m.Env.PyDict_SetItem(m, e, cd, q)
	a = m.M
	if !(aR <= ce) {
		bh = aR
		bi = q
		ap = 328
		bj = e
		bk = d
		goto Q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aT
	if aT != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G12
	if cf == cg {
		goto ah
	}
	aY = -2147483646
	ao = 0
	aZ = b + 76
	u = d
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ao
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ci
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	r = Fn7459(m, u, aZ, aY)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = r
	Fn7445(m, ao)
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto z
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	if r == a5 {
		H = al
		I = a2
		goto g
	}
	E = 0
	Fn7495(m, r, E, E, E)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	H = al
	I = E
	goto g
ah:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	an = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < aU {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = aU + 1
aj:
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aV + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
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
	aY = 3
	ao = an
	aZ = b + 72
	u = D
	goto ai
R:
	cn = m.G26
	if aq != cn {
		goto al
	}
	co = m.G26
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	P = cq
D:
	if P == 0 {
		i = 332
		f = aI
		goto a
	}
	h = P
	goto v
al:
	cr = m.G10
	if aq == cr {
		cs = m.G10
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		P = cu
		goto D
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[98])))
	cx = m.Env.PyObject_Format(m, c, cw)
	a = m.M
	P = cx
	goto D
S:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto E
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	bp = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	x = Fn7459(m, cB, b+76, -2147483647)
	a = m.M
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		goto F
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
F:
	if x == 0 {
		i = v
		f = bp
		goto a
	}
	s = 0
	Fn7495(m, x, s, s, s)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bs {
		i = v
		f = s
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bt
	if bt != 0 {
		i = v
		f = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	i = v
	f = s
	goto a
}
func Fn8051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn7895(m, bM+108262, 234, bM+2740)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124398, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[101])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[102])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[103])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 238
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn7895(m, bz+108262, p, bz+2740)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn8023(m, l3, ap, b+64, b+80, l2, F, bT+109564)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn8023(m, l3, ap, b+64, b+80, l2, F, bO+109564)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 238
	goto a
v:
	aC = Fn7900(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 238
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[104])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 239
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[101])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[102])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[105])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn7888(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[106])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 238
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 239
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn7900(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 239
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[106])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn9016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bo, b, Z, bp, C, aa, K, ab, L, ac, bq, br, N, ad, O, ae int32
	var D, bs, bt, bu, bv, bw, af, P, Q, ag, bx, ah, ai, R, o, p int32
	var by, bz, bA, bB, aj, bC, ak, q, i, bD, al, bE, bF, c, bG, t int32
	var bH, bI, S, bJ, bK, bL, am, j, bM, bN, bO, bP, bQ, T, an, ao int32
	var bR, u, ap, aq, ar, as, bS, bT, g, at, au, bU, bV, bW, bX, av int32
	var bY, aw, bZ, ax, b0, b1, d, b2, v, b3, b4, U, b5, b6, b7, ay int32
	var k, b8, b9, ca, cb, cc, V, az, aA, cd, w, aB, aC, aD, aE, aF int32
	var aG, ce, W, cf, x, aH, aI, cg, ch, ci, aJ, e, cj, aK, ck, aL int32
	var cl, cm, r, cn, co, X, Y, aM, aN, aO, aP, aQ, y, s, aR, E int32
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, l, n int32
	var a6, a7, a8, a9, f, ba, bb, bc, bd, cp, cq, z, be, h, F, bf int32
	var bg, G, bh, bi, A, H, cr, cs, ct, I, bj, bk, J, bl, bm, bn int32
	var B int32
	var cu int64
	_, _ = bu, ct
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	cu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cu
	if l3 == 0 {
		goto p
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto e
	}
	if C == 0 {
		goto p
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 7788
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27538
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, D+124398, b)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
m:
	bn = m.G1
	Fn8736(m, bn+7748, 1899, bn+3760)
	a = m.M
	B = 0
g:
	m.G0 = b + 80
	return B
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto f
	}
	bj = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bj {
		goto f
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bk
	if bk != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 7788
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27538
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, H+124398, b+32)
	a = m.M
	goto e
M:
	A = o + 2
	goto c
N:
	A = o + 3
	goto c
h:
	bC = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[109])))
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if al == 0 {
		goto O
	}
	bE = m.T0[al].(func(*base.Module, int32, int32) int32)(m, i, ak)
	a = m.M
	c = bE
P:
	if c != 0 {
		goto Q
	}
	f = 1908
a:
	ba = m.G1
	Fn8736(m, ba+7748, f, ba+3760)
	a = m.M
	h = 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto n
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		B = h
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		B = h
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		B = h
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	B = h
	goto g
r:
	af = (2 - l2) & 3
	if af == 0 {
		R = l2
		goto R
	}
	P = l2
	Q = b + 72 + l2<<2
	ag = af
S:
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bx == 0 {
		A = P
		goto c
	}
	ah = P + 1
	ai = ag + -1
	if ai != 0 {
		P = ah
		Q = Q + 4
		ag = ai
		goto S
	}
	R = ah
R:
	if uint32(l2+1) < 3 {
		goto h
	}
	o = R
	p = b + 72 + R<<2
T:
	by = *(*int32)(unsafe.Add(a, uint32(p)))
	if by == 0 {
		A = o
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bz != 0 {
		goto U
	}
	A = o + 1
	goto c
J:
	bv = m.G1
	bw = Fn8873(m, l3, aa, b+56, b+72, l2, C, bv+7788)
	a = m.M
	if bw < 0 {
		goto e
	}
	goto r
p:
	if l2 != 2 {
		goto L
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto h
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	bq = m.G1
	br = Fn8873(m, l3, aa, b+56, b+72, l2, C, bq+7788)
	a = m.M
	if br < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto r
K:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = K
	goto q
U:
	bA = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bA == 0 {
		goto M
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bB == 0 {
		goto N
	}
	aj = o + 4
	if aj != 2 {
		o = aj
		p = p + 16
		goto T
	}
	goto h
O:
	bF = m.Env.PyObject_GetAttr(m, i, ak)
	a = m.M
	c = bF
	goto P
s:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	cp = m.G18
	cq = m.G17
	if bb != 0 {
		goto Z
	}
	z = cp
aa:
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < be {
		h = z
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = be + 1
	h = z
	goto b
Q:
	bG = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[110])))
	bH = m.G5
	if t != bH {
		goto ab
	}
	bI = m.G5
	if c != bI {
		goto i
	}
	u = 1
j:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u == 0 {
		goto ac
	}
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ar + 1
ad:
	as = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	g = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if g != 0 {
		goto ae
	}
	f = 1911
	goto a
w:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	f = a9
	goto a
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		f = n
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		f = n
		goto a
	}
	a8 = l
	a9 = n
	goto w
af:
	bR = m.Env.PyUnicode_Equal(m, c, t)
	a = m.M
	u = base.B2i32(bR != 0)
	goto j
i:
	am = 1908
	j = m.Env.PyObject_RichCompare(m, c, t, int32(2))
	a = m.M
	if j == 0 {
		l = c
		n = am
		goto d
	}
	bM = m.G18
	if j == bM {
		goto x
	}
	bN = m.G17
	if j == bN {
		goto x
	}
	bO = m.G5
	if j != bO {
		goto ag
	}
x:
	bP = m.G18
	T = base.B2i32(j == bP)
ah:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if 0 <= T {
		u = T
		goto j
	}
	l = c
	n = am
	goto d
ab:
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bJ = m.G10
	if S == bJ {
		goto i
	}
	bK = m.G26
	if S != bK {
		goto ai
	}
	if c != t {
		goto i
	}
	u = 1
	goto j
ai:
	bL = m.G27
	if S != bL {
		goto i
	}
	if c != t {
		goto af
	}
	u = 1
	goto j
ag:
	bQ = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	T = bQ
	goto ah
ac:
	bY = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[109])))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ax == 0 {
		goto aj
	}
	b0 = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, i, aw)
	a = m.M
	d = b0
ak:
	if d != 0 {
		goto al
	}
	f = 1912
	goto a
ae:
	bU = m.G18
	if g == bU {
		goto z
	}
	bV = m.G17
	if g == bV {
		goto z
	}
	bW = m.G5
	if g != bW {
		goto am
	}
z:
	bX = m.G18
	bb = base.B2i32(g == bX)
	goto s
am:
	av = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= av {
		bb = av
		goto s
	}
	l = g
	n = 1911
	goto d
aj:
	b1 = m.Env.PyObject_GetAttr(m, i, aw)
	a = m.M
	d = b1
	goto ak
al:
	b2 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[113])))
	b3 = m.G5
	if v != b3 {
		goto an
	}
	b4 = m.G5
	if d != b4 {
		goto k
	}
	w = 1
l:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	if w == 0 {
		goto ao
	}
	aD = m.G18
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 1073741823 < aE {
		h = aD
		goto b
	}
	aF = m.G18
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE + 1
	h = aF
	goto b
ap:
	cd = m.Env.PyUnicode_Equal(m, d, v)
	a = m.M
	w = base.B2i32(cd != 0)
	goto l
k:
	ay = 1912
	k = m.Env.PyObject_RichCompare(m, d, v, int32(2))
	a = m.M
	if k == 0 {
		l = d
		n = ay
		goto d
	}
	b8 = m.G18
	if k == b8 {
		goto B
	}
	b9 = m.G17
	if k == b9 {
		goto B
	}
	ca = m.G5
	if k != ca {
		goto aq
	}
B:
	cb = m.G18
	V = base.B2i32(k == cb)
ar:
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if V < 0 {
		l = d
		n = ay
		goto d
	}
	w = V
	goto l
an:
	U = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b5 = m.G10
	if U == b5 {
		goto k
	}
	b6 = m.G26
	if U != b6 {
		goto as
	}
	if d != v {
		goto k
	}
	w = 1
	goto l
as:
	b7 = m.G27
	if U != b7 {
		goto k
	}
	if d != v {
		goto ap
	}
	w = 1
	goto l
aq:
	cc = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	V = cc
	goto ar
ao:
	aG = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[114])))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[115])))
	cf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, ce, W, cf)
	a = m.M
	if x == 0 {
		goto at
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		e = x
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	e = x
D:
	cj = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[109])))
	ck = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(ck)+72))
	if aL == 0 {
		goto au
	}
	cl = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, i, aK)
	a = m.M
	r = cl
av:
	if r == 0 {
		goto aw
	}
	cn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	co = m.G12
	if cn == co {
		goto ax
	}
	aQ = b + 60
	y = e
	s = 0
	aR = -2147483647
ay:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	E = Fn8729(m, y, aQ, aR)
	a = m.M
	if s == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
o:
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
F:
	if E != 0 {
		goto az
	}
	f = 1915
	goto a
at:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto G
	}
	cg = m.G22
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aI, ch)
	a = m.M
	if ci != 0 {
		goto aA
	}
	f = 1915
	goto a
G:
	aJ = Fn8739(m, W)
	a = m.M
	if aJ != 0 {
		e = aJ
		goto D
	}
	f = 1915
	goto a
aA:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto G
au:
	cm = m.Env.PyObject_GetAttr(m, i, aK)
	a = m.M
	r = cm
	goto av
aw:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a3 <= 1073741823 {
		goto aB
	}
	f = 1915
	goto a
ax:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aM {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aM + 1
aC:
	aN = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aN {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aN + 1
aD:
	aO = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aO {
		goto H
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aP
	if aP != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aQ = b + 56
	y = X
	s = Y
	aR = 2
	goto ay
az:
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		goto I
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
I:
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		h = a0
		goto b
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	h = a2
	goto b
aB:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	a5 = 1915
	if a4 != 0 {
		f = a5
		goto a
	}
	a8 = e
	a9 = a5
	goto w
Z:
	z = cq
	goto aa
}
func Fn9029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, ab, bk, E, ac, N, ad, O, ae, bl, bm, P, af, Q, ag int32
	var F, bn, bo, bp, bq, br, ah, R, S, ai, bs, aj, ak, T, s, t int32
	var bt, bu, bv, bw, al, u, am, h, an, bx, by, c, ao, ap, bz, bA int32
	var bB, bC, aq, ar, o, as, at, bD, U, bE, x, au, av, bF, bG, bH int32
	var aw, ax, ay, e, bI, az, bJ, aA, bK, bL, i, G, aB, bM, bN, V int32
	var W, aC, aD, aE, aF, y, v, aG, aH, aI, k, aJ, aK, aL, aM, z int32
	var X, f, aN, bO, bP, g, aO, aP, bQ, aQ, bR, aR, bS, bT, d, bU int32
	var A, bV, bW, Y, bX, bY, bZ, aS, j, b0, b1, b2, b3, b4, Z, aT int32
	var aU, b5, B, aV, aW, l, aa, aX, b6, b7, b8, aY, b9, ca, cb, cc int32
	var cd, ce, p, q, aZ, a0, w, a1, a2, r, a3, a4, a5, a6, a7, a8 int32
	var a9, n, H, ba, bb, I, bc, bd, C, J, cf, cg, ch, K, be, bf int32
	var L, bg, bh, bi, D int32
	var ci int64
	_, _ = bp, ch
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ci
	if l3 == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
		goto q
	}
	ac = l1 + l2<<2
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
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 79633
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27538
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, F+124398, b)
	a = m.M
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	bi = m.G1
	Fn8736(m, bi+79593, 2238, bi+3760)
	a = m.M
	D = 0
h:
	m.G0 = b + 80
	return D
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 79633
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27538
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, J+124398, b+32)
	a = m.M
	goto f
K:
	C = s + 2
	goto c
L:
	C = s + 3
	goto c
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
M:
	h = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	c = m.Env.PyObject_VectorcallMethod(m, by, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto s
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
s:
	if c == 0 {
		goto a
	}
	bz = m.G18
	if c == bz {
		goto t
	}
	bA = m.G17
	if c == bA {
		goto t
	}
	bB = m.G5
	if c != bB {
		goto N
	}
t:
	bC = m.G18
	ar = base.B2i32(c == bC)
O:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if ar != 0 {
		goto P
	}
	if 1073741823 < o {
		goto u
	}
	as = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	at = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[114])))
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[119])))
	bE = *(*int32)(unsafe.Add(a, uint32(U)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bD, U, bE)
	a = m.M
	if x == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < au {
		e = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = au + 1
	e = x
v:
	bI = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[120])))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aA == 0 {
		goto R
	}
	bK = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, e, az)
	a = m.M
	i = bK
S:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if i == 0 {
		goto T
	}
	if 1073741823 < G {
		goto w
	}
	aB = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	bM = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bN = m.G12
	if bM == bN {
		goto U
	}
	y = i
	v = 0
	aG = b + 60
	aH = -2147483648
V:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aI
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	k = Fn8729(m, y, aG, aH)
	a = m.M
	if v == aI {
		goto n
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto n
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	if k == 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < z {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z + 1
	if z == 1073741823 {
		f = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z != 0 {
		f = k
		goto b
	}
	X = k
W:
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	f = X
b:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aN + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	g = m.Env.PyObject_VectorcallMethod(m, bP, b+56, int32(-2147483646), int32(0))
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if g != 0 {
		goto Y
	}
	w = 2248
d:
	a1 = m.G1
	Fn8736(m, a1+79593, w, a1+3760)
	a = m.M
	r = 0
o:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto z
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if g == 0 {
		n = r
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		n = r
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		n = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = r
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		D = n
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		D = n
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		D = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	D = n
	goto h
A:
	ah = (2 - l2) & 3
	if ah == 0 {
		T = l2
		goto Z
	}
	R = l2
	S = b + 72 + l2<<2
	ai = ah
aa:
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if bs == 0 {
		C = R
		goto c
	}
	aj = R + 1
	ak = ai + -1
	if ak != 0 {
		R = aj
		S = S + 4
		ai = ak
		goto aa
	}
	T = aj
Z:
	if uint32(l2+1) < 3 {
		goto i
	}
	s = T
	t = b + 72 + T<<2
ab:
	bt = *(*int32)(unsafe.Add(a, uint32(t)))
	if bt == 0 {
		C = s
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if bu != 0 {
		goto ac
	}
	C = s + 1
	goto c
H:
	bq = m.G1
	br = Fn8873(m, l3, ac, b+56, b+72, l2, E, bq+79633)
	a = m.M
	if br < 0 {
		goto f
	}
	goto A
q:
	if l2 != 2 {
		goto J
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ag {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ag + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Q
	goto i
r:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	bl = m.G1
	bm = Fn8873(m, l3, ac, b+56, b+72, l2, E, bl+79633)
	a = m.M
	if bm < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto A
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto r
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bv == 0 {
		goto K
	}
	bw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bw == 0 {
		goto L
	}
	al = s + 4
	if al != 2 {
		s = al
		t = t + 16
		goto ab
	}
	goto i
B:
	n = 0
	goto j
T:
	if 1073741823 < G {
		goto C
	}
	a8 = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	a9 = m.G1
	Fn8736(m, a9+79593, 2247, a9+3760)
	a = m.M
	goto B
a:
	a7 = m.G1
	Fn8736(m, a7+79593, 2247, a7+3760)
	a = m.M
	goto B
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
N:
	aq = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aq < 0 {
		goto ah
	}
	ar = aq
	goto O
P:
	if 1073741823 < o {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		X = c
		goto W
	}
	f = c
	goto b
Q:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ai
	}
	bF = m.G22
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, av, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aw = Fn8739(m, U)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	goto a
R:
	bL = m.Env.PyObject_GetAttr(m, e, az)
	a = m.M
	i = bL
	goto S
U:
	V = *(*int32)(unsafe.Add(a, uint32(i)+8))
	W = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aC + 1
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aD + 1
ak:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto D
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	y = V
	v = W
	aG = b + 56
	aH = 1
	goto V
al:
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		r = g
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
	r = g
	goto o
Y:
	bQ = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[109])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aR == 0 {
		goto am
	}
	bS = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, h, aQ)
	a = m.M
	d = bS
an:
	if d != 0 {
		goto ao
	}
	w = 2249
	goto d
am:
	bT = m.Env.PyObject_GetAttr(m, h, aQ)
	a = m.M
	d = bT
	goto an
ao:
	bU = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[113])))
	bV = m.G5
	if A != bV {
		goto ap
	}
	bW = m.G5
	if d != bW {
		goto k
	}
	B = 1
l:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	if B == 0 {
		goto al
	}
	l = m.Env.PyDict_New(m)
	a = m.M
	if l != 0 {
		goto aq
	}
	w = 2250
	goto d
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		w = q
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		w = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	w = q
	goto d
ar:
	b5 = m.Env.PyUnicode_Equal(m, d, A)
	a = m.M
	B = base.B2i32(b5 != 0)
	goto l
k:
	aS = 2249
	j = m.Env.PyObject_RichCompare(m, d, A, int32(2))
	a = m.M
	if j == 0 {
		p = d
		q = aS
		goto e
	}
	b0 = m.G18
	if j == b0 {
		goto F
	}
	b1 = m.G17
	if j == b1 {
		goto F
	}
	b2 = m.G5
	if j != b2 {
		goto as
	}
F:
	b3 = m.G18
	Z = base.B2i32(j == b3)
at:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto G
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	if 0 <= Z {
		B = Z
		goto l
	}
	p = d
	q = aS
	goto e
ap:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G10
	if Y == bX {
		goto k
	}
	bY = m.G26
	if Y != bY {
		goto au
	}
	if d != A {
		goto k
	}
	B = 1
	goto l
au:
	bZ = m.G27
	if Y != bZ {
		goto k
	}
	if d != A {
		goto ar
	}
	B = 1
	goto l
as:
	b4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	Z = b4
	goto at
aq:
	aa = 2250
	aX = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[122])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[123])))
	b8 = m.Env.PyDict_SetItem(m, l, b6, b7)
	a = m.M
	if b8 < 0 {
		p = l
		q = aa
		goto e
	}
	aY = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[124])))
	ca = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[125])))
	cb = m.Env.PyDict_SetItem(m, l, b9, ca)
	a = m.M
	if cb < 0 {
		p = l
		q = aa
		goto e
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[126])))
	ce = m.Env.PyDict_SetItem(m, l, cd, g)
	a = m.M
	if 0 <= ce {
		r = l
		goto o
	}
	p = l
	q = aa
	goto e
}
func Fn9034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bG, b, ah, bH, F, ai, Q, aj, R, ak, bI, bJ, S, al, T, am int32
	var G, bK, bL, bM, bN, bO, an, U, V, ao, bP, ap, aq, W, p, q int32
	var bQ, bR, bS, bT, ar, as, X, r, bU, Y, bV, x, at, au, bW, bX int32
	var bY, av, e, aw, bZ, b0, ax, b1, b2, b3, s, ay, b4, b5, Z, aa int32
	var az, aA, aB, aC, aD, y, t, aE, g, aF, aG, aH, aI, aJ, aK, aL int32
	var b6, b7, c, aM, aN, aO, b8, b9, aP, aQ, H, aR, ca, aS, ab, aT int32
	var aU, z, cb, cc, cd, ce, aV, aW, cf, cg, ch, I, aX, ac, aY, aZ int32
	var ad, a0, A, B, a1, a2, d, a3, a4, ci, ae, f, k, cj, ck, J int32
	var a5, a6, a7, a8, u, h, a9, af, ba, bb, bc, bd, be, cl, bf, bg int32
	var cm, cn, co, C, v, l, i, bh, bi, bj, bk, bl, ag, bm, bn, bo int32
	var bp, bq, w, n, j, br, bs, bt, bu, bv, bw, o, K, bx, by, L int32
	var bz, bA, D, N, cp, cq, cr, O, bB, bC, P, bD, bE, bF, E int32
	var cs int64
	_, _, _, _, _ = bM, ce, ch, co, cr
	bG = m.G0
	b = bG - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 0
	ah = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	cs = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cs
	if l3 == 0 {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto r
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto K
	case 1:
		goto s
	case 2:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 81672
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 27538
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+124398, b+48)
	a = m.M
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if P == 0 {
		goto k
	}
	bD = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bD {
		goto k
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bE
	if bE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
k:
	bF = m.G1
	Fn8736(m, bF+81632, 2311, bF+3760)
	a = m.M
	E = 0
d:
	m.G0 = b + 128
	return E
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if O == 0 {
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bB {
		goto c
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bC
	if bC != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+96))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 81672
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 27538
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, N+124398, b+80)
	a = m.M
	goto b
N:
	D = p + 2
	goto a
O:
	D = p + 3
	goto a
e:
	as = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	r = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[127])))
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bU, Y, bV)
	a = m.M
	if x == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < at {
		e = x
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = at + 1
	e = x
t:
	aw = *(*int32)(unsafe.Add(a, uint32(X)+4))
	bZ = m.G16
	b0 = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[128])))
	if aw == bZ {
		goto Q
	}
	b1 = m.G35
	if aw != b1 {
		goto R
	}
Q:
	b2 = Fn8894(m, X, ax)
	a = m.M
	s = b2
S:
	if s != 0 {
		goto T
	}
	ay = 0
	C = 2320
	v = ay
	l = e
	i = ay
f:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto u
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if i == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	bl = m.G1
	Fn8736(m, bl+81632, C, bl+3760)
	a = m.M
	ag = 0
	if v != 0 {
		w = v
		n = ag
		j = ag
		goto g
	}
	o = ag
m:
	K = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if K == 0 {
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bx {
		goto n
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = by
	if by != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if L == 0 {
		E = o
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bz {
		E = o
		goto d
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bA
	if bA != 0 {
		E = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = o
	goto d
v:
	an = (2 - l2) & 3
	if an == 0 {
		W = l2
		goto U
	}
	U = l2
	V = b + 120 + l2<<2
	ao = an
V:
	bP = *(*int32)(unsafe.Add(a, uint32(V)))
	if bP == 0 {
		D = U
		goto a
	}
	ap = U + 1
	aq = ao + -1
	if aq != 0 {
		U = ap
		V = V + 4
		ao = aq
		goto V
	}
	W = ap
U:
	if uint32(l2+1) < 3 {
		goto e
	}
	p = W
	q = b + 120 + W<<2
W:
	bQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if bQ == 0 {
		D = p
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bR != 0 {
		goto X
	}
	D = p + 1
	goto a
K:
	bN = m.G1
	bO = Fn8873(m, l3, ai, b+104, b+120, l2, F, bN+81672)
	a = m.M
	if bO < 0 {
		goto b
	}
	goto v
r:
	if l2 != 2 {
		goto M
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	goto e
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = R
	bI = m.G1
	bJ = Fn8873(m, l3, ai, b+104, b+120, l2, F, bI+81672)
	a = m.M
	if bJ < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
L:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = Q
	goto s
X:
	bS = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bS == 0 {
		goto N
	}
	bT = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bT == 0 {
		goto O
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto W
	}
	goto e
g:
	br = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < br {
		goto w
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bs
	if bs != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if n == 0 {
		goto o
	}
	bt = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bt {
		goto o
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bu
	if bu != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if j != 0 {
		goto ac
	}
	o = 0
	goto m
x:
	bq = 0
	w = g
	n = bq
	j = bq
	goto g
h:
	bp = m.G1
	Fn8736(m, bp+81632, 2321, bp+3760)
	a = m.M
	goto x
i:
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
ad:
	bm = m.G1
	Fn8736(m, bm+81632, 2321, bm+3760)
	a = m.M
	goto x
y:
	bd = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	cl = Fn8896(m)
	a = m.M
	if cl != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bf = m.G1
	if f != 0 {
		goto af
	}
	bg = 27538
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf + bg
	cm = m.G9
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bf+52812, b+32)
	a = m.M
ae:
	if f == 0 {
		goto ad
	}
	C = 2321
	v = g
	l = f
	i = 0
	goto f
p:
	bb = m.G1
	Fn8736(m, bb+81632, 2320, bb+3760)
	a = m.M
	o = 0
	goto m
P:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ah
	}
	bW = m.G22
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, au, bX)
	a = m.M
	if bY == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	av = Fn8739(m, Y)
	a = m.M
	if av == 0 {
		goto p
	}
	e = av
	goto t
R:
	b3 = m.Env.PyObject_GetItem(m, X, ax)
	a = m.M
	s = b3
	goto S
T:
	b4 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b5 = m.G12
	if b4 == b5 {
		goto ai
	}
	aD = b + 108
	y = e
	t = 0
	aE = -2147483647
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	g = Fn8729(m, y, aD, aE)
	a = m.M
	if t == 0 {
		goto q
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
A:
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	if g == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = g
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	c = m.Env.PyObject_VectorcallMethod(m, b7, b+104, int32(-2147483646), int32(0))
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto C
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
C:
	if c == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G13
	if aO == b8 {
		goto al
	}
	b9 = m.G14
	if aO != b9 {
		goto am
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP != 2 {
		z = aP
		goto D
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aR {
		aS = aQ
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aR + 1
	ca = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = ca
an:
	ab = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if aT <= 1073741823 {
		aZ = H
		ad = ab
		a0 = aT
		goto E
	}
	A = H
	B = ab
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		u = A
		h = B
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 == 0 {
		a6 = c
		a7 = A
		a8 = B
		goto G
	}
	u = A
	h = B
j:
	a9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a9 {
		w = g
		n = u
		j = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a9 + 1
	w = g
	n = u
	j = h
	goto g
ai:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = az + 1
ao:
	aA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aA {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aA + 1
ap:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto H
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
H:
	aD = b + 104
	y = Z
	t = aa
	aE = 2
	goto aj
aq:
	af = 2321
	if 1073741823 < J {
		C = af
		v = g
		l = f
		i = k
		goto f
	}
	ba = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		C = af
		v = g
		l = f
		i = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	C = af
	v = g
	l = f
	i = k
	goto f
G:
	m.Env.X_Py_Dealloc(m, a6)
	a = m.M
	u = a7
	h = a8
	goto j
am:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
I:
	ci = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ci)+112))
	f = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto ar
	}
	bc = 0
	goto y
E:
	*(*int32)(unsafe.Add(a, uint32(ad))) = a0 + 1
	A = aZ
	B = ad
	goto F
as:
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aX + 1
at:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741824 <= aY {
		A = I
		B = ac
		goto F
	}
	aZ = I
	ad = ac
	a0 = aY
	goto E
D:
	if z < 3 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	cb = m.G1
	cc = m.G9
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, cb+124482, b)
	a = m.M
	goto i
al:
	aU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aU == 2 {
		goto as
	}
	z = aU
	goto D
au:
	if z < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	aV = m.G1
	if z == 1 {
		goto av
	}
	aW = 27538
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cf = m.G9
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aV+52812, b+16)
	a = m.M
	goto i
av:
	aW = 124857
	goto aw
ar:
	k = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k == 0 {
		bc = 1
		goto y
	}
	cj = m.T0[ae].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	ck = Fn8900(m, cj, 2)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if ck < 0 {
		goto aq
	}
	if 1073741823 < J {
		u = f
		h = k
		goto j
	}
	a5 = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		u = f
		h = k
		goto j
	}
	a6 = d
	a7 = f
	a8 = k
	goto G
af:
	bg = 124857
	goto ag
ac:
	bv = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bv {
		goto J
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bw
	if bw != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
J:
	o = j
	goto m
}
func Fn9295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn9125(m, bM+107604, 1247, bM+2093)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124398, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[134])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1253
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn9125(m, bz+107604, p, bz+2093)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn9182(m, l3, ap, b+64, b+80, l2, F, bT+109564)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn9182(m, l3, ap, b+64, b+80, l2, F, bO+109564)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1253
	goto a
v:
	aC = Fn9128(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1253
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[135])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1254
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[136])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn9118(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[137])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1253
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1254
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn9128(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1254
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[137])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn9299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn9125(m, bM+109473, 1286, bM+2093)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124398, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[134])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1292
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn9125(m, bz+109473, p, bz+2093)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn9182(m, l3, ap, b+64, b+80, l2, F, bT+109564)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn9182(m, l3, ap, b+64, b+80, l2, F, bO+109564)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1292
	goto a
v:
	aC = Fn9128(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1292
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[135])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1293
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[136])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn9118(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[137])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1292
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1293
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn9128(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1293
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[137])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn9303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bN, b, ao, F, ap, U, aq, V, ar, W, as, bO, bP, X, at int32
	var Y, au, Z, av, G, bQ, bR, bS, bT, bU, aw, ax, aa, ab, bV, ac int32
	var ad, q, r, bW, bX, bY, bZ, ay, az, ae, b0, af, b1, x, aA, aB int32
	var b2, b3, b4, aC, e, b5, aD, b6, aE, b7, b8, c, ag, ah, aF, aG int32
	var b9, aH, ca, aI, cb, cc, d, aJ, aK, cd, ai, ce, y, aL, aM, cf int32
	var cg, ch, aN, f, ci, aO, cj, aP, ck, cl, g, aQ, aR, cm, cn, aj int32
	var ak, aS, aT, aU, aV, z, s, aW, aX, aY, h, aZ, a0, a1, a2, al int32
	var co, cp, H, i, a3, a4, a5, a6, cq, a7, am, cr, a8, j, a9, A int32
	var B, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, k, t, u, v, w, br, bs, I, J, K, L, bt, bu, l int32
	var n, o, bv, bw, bx, by, p, bz, C, N, bA, bB, O, bC, bD, P int32
	var bE, bF, D, Q, cs, ct, cu, R, bG, bH, S, bI, bJ, T, bK, bL int32
	var bM, E int32
	var cv, cw int64
	_, _ = bS, cu
	an = 0
	bN = m.G0
	b = bN - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ao = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(ao)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == an {
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto c
	}
	if F == 0 {
		goto p
	}
	ap = l1 + l2<<2
	switch l2 {
	case 0:
		goto J
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, G+124398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if S == 0 {
		goto h
	}
	bI = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bI {
		goto h
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bJ
	if bJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
h:
	T = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if T == 0 {
		goto i
	}
	bK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < bK {
		goto i
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bL
	if bL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
i:
	bM = m.G1
	Fn9125(m, bM+108790, 1327, bM+2093)
	a = m.M
	E = 0
e:
	m.G0 = b + 96
	return E
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if R == 0 {
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bG {
		goto d
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bH
	if bH != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27538
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124398, b+32)
	a = m.M
	goto c
M:
	D = r + 2
	goto b
N:
	D = r + 3
	goto b
O:
	D = l2 + ab
	goto b
f:
	az = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(b)+80))
	b0 = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	af = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	b1 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, af, b1)
	a = m.M
	if x == 0 {
		goto P
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		e = x
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
	e = x
s:
	b5 = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[134])))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(b6)+72))
	if aE == 0 {
		goto Q
	}
	b7 = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	c = b7
R:
	ag = 1333
	if c != 0 {
		goto S
	}
	ah = 0
	k = e
	t = ah
	u = ah
	v = ah
	w = ag
g:
	br = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < br {
		goto t
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bs
	if bs != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if v == 0 {
		l = t
		n = u
		o = w
		goto j
	}
	I = t
	J = u
	K = v
	L = w
T:
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = I
		n = J
		o = L
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = I
		n = J
		o = L
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = I
	n = J
	o = L
j:
	if n == 0 {
		goto k
	}
	bv = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bv {
		goto k
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bw
	if bw != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	if l == 0 {
		p = o
		goto a
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		p = o
		goto a
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		p = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = o
a:
	bz = m.G1
	Fn9125(m, bz+108790, p, bz+2093)
	a = m.M
	C = 0
U:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bA {
		goto l
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bB
	if bB != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto m
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bC {
		goto m
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bD
	if bD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if P == 0 {
		E = C
		goto e
	}
	bE = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bE {
		E = C
		goto e
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bF
	if bF != 0 {
		E = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	E = C
	goto e
u:
	aw = 3
	ax = l2 & aw
	if ax == aw {
		ad = l2
		goto V
	}
	aa = b + 80 + l2<<2
	ab = 0
W:
	bV = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bV == 0 {
		goto O
	}
	ac = ab + 1
	if ax^ac != 3 {
		aa = aa + 4
		ab = ac
		goto W
	}
	ad = l2 + ac
V:
	if uint32(l2) < 3 {
		goto f
	}
	q = b + 80 + ad<<2
	r = ad
X:
	bW = *(*int32)(unsafe.Add(a, uint32(q)))
	if bW == 0 {
		D = r
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bX != 0 {
		goto Y
	}
	D = r + 1
	goto b
J:
	bT = m.G1
	bU = Fn9182(m, l3, ap, b+64, b+80, l2, F, bT+109564)
	a = m.M
	if bU < 0 {
		goto c
	}
	goto u
p:
	if l2 != 3 {
		goto L
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = av + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	goto f
q:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	bO = m.G1
	bP = Fn9182(m, l3, ap, b+64, b+80, l2, F, bO+109564)
	a = m.M
	if bP < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
r:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ar {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ar + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = V
	goto q
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aq {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aq + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	goto r
Y:
	bY = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bY == 0 {
		goto M
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bZ == 0 {
		goto N
	}
	ay = r + 4
	if ay != 3 {
		q = q + 16
		r = ay
		goto X
	}
	goto f
P:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aB, b3)
	a = m.M
	if b4 != 0 {
		goto af
	}
	p = 1333
	goto a
v:
	aC = Fn9128(m, af)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	p = 1333
	goto a
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
Q:
	b8 = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	c = b8
	goto R
S:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	b9 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[135])))
	ca = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(ca)+72))
	if aI == 0 {
		goto ag
	}
	cb = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, ae, aH)
	a = m.M
	d = cb
ah:
	if d != 0 {
		goto ai
	}
	aJ = 0
	I = aJ
	J = aJ
	K = c
	L = 1334
	goto T
ag:
	cc = m.Env.PyObject_GetAttr(m, ae, aH)
	a = m.M
	d = cc
	goto ah
ai:
	aK = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[132])))
	ai = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[133])))
	ce = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cd, ai, ce)
	a = m.M
	if y == 0 {
		goto aj
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		f = y
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aL + 1
	f = y
x:
	ci = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[136])))
	cj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aP == 0 {
		goto ak
	}
	ck = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, f, aO)
	a = m.M
	g = ck
al:
	if g == 0 {
		bp = f
		goto y
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	cm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cn = m.G12
	if cm == cn {
		goto am
	}
	z = g
	s = 0
	aW = b + 68
	aX = -2147483648
an:
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	h = Fn9118(m, z, aW, aX)
	a = m.M
	if s == aY {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	al = 0
	if h == al {
		bp = al
		goto y
	}
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G12
	if co != cp {
		goto ao
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = a4 + 1
aq:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto B
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	cq = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[137])))
	if a7 == 0 {
		goto ar
	}
	j = a7
	a9 = b + 64
	A = H
	B = i
	ba = 2
as:
	bb = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bb {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = bb + 1
at:
	bc = m.Env.PyObject_Vectorcall(m, A, a9, ba, j)
	a = m.M
	if B == 0 {
		goto o
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto o
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto C
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	bh = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bh {
		goto D
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bi
	if bi != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto E
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
	bl = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bl {
		goto F
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bm
	if bm != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
F:
	if bc != 0 {
		C = bc
		goto U
	}
	p = 1333
	goto a
G:
	bq = 0
	k = d
	t = bq
	u = bq
	v = c
	w = 1334
	goto g
aj:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto au
	}
	cf = m.G22
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_GivenExceptionMatches(m, aM, cg)
	a = m.M
	if ch == 0 {
		goto G
	}
	m.Env.PyErr_Clear(m)
	a = m.M
au:
	aN = Fn9128(m, ai)
	a = m.M
	if aN == 0 {
		goto G
	}
	f = aN
	goto x
ak:
	cl = m.Env.PyObject_GetAttr(m, f, aO)
	a = m.M
	g = cl
	goto al
y:
	k = d
	t = bp
	u = 0
	v = c
	w = 1334
	goto g
am:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < aS {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = aS + 1
av:
	aT = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aT {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aT + 1
aw:
	aU = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	z = aj
	s = ak
	aW = b + 64
	aX = 1
	goto an
ax:
	k = d
	t = 0
	u = h
	v = c
	w = ag
	goto g
ar:
	bn = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bn {
		goto I
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bo
	if bo != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
I:
	k = d
	t = al
	u = h
	v = H
	w = ag
	goto g
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = am
	cr = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[137])))
	if a8 == am {
		goto ax
	}
	j = a8
	a9 = b + 68
	A = c
	B = am
	ba = -2147483647
	goto as
}
func Fn9757(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, by, b, ac, x, ad, J, ae, K, af, L, ag, bz, bA, N, ah int32
	var O, ai, P, aj, y, bB, bC, bD, bE, bF, ak, al, Q, R, bG, S int32
	var T, k, l, bH, bI, bJ, bK, am, g, an, bL, n, bM, bN, U, V int32
	var ao, ap, aq, ar, s, o, as, at, c, au, av, aw, ax, ay, bO, W int32
	var bP, t, az, aA, bQ, bR, bS, aB, aC, d, aD, bT, bU, aE, bV, bW int32
	var bX, e, X, bY, aF, bZ, aG, b0, b1, h, b2, aH, b3, aI, b4, b5 int32
	var p, q, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, b6, b7, Y, Z int32
	var aT, aU, aV, aW, u, r, aX, aY, b8, b9, z, aZ, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, ca, a9, cb, ba, cc, cd, i, bb, ce, cf, cg int32
	var A, bc, bd, be, bf, bg, bh, bi, f, bj, ch, B, aa, bk, j, C int32
	var bl, bm, D, bn, bo, E, bp, bq, v, F, ci, cj, ck, G, br, bs int32
	var H, bt, bu, I, bv, bw, bx, w int32
	var cl, cm int64
	_, _ = bD, ck
	ab = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	cl = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cm
	if l3 == ab {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto o
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+124398, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bx = m.G1
	Fn9626(m, bx+108556, 1180, bx+2429)
	a = m.M
	w = 0
e:
	m.G0 = b + 96
	return w
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 109564
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27538
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, F+124398, b+32)
	a = m.M
	goto c
J:
	v = l + 2
	goto b
K:
	v = l + 3
	goto b
L:
	v = l2 + R
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = an + 1
M:
	bL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bN = m.G12
	if bM == bN {
		goto N
	}
	s = g
	o = 0
	as = b + 84
	at = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	c = Fn9612(m, s, as, at)
	a = m.M
	if o == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	if c == 0 {
		goto P
	}
	ay = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[140])))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[141])))
	bP = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bO, W, bP)
	a = m.M
	if t == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		d = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = az + 1
	d = t
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G16
	bU = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[142])))
	if aD == bT {
		goto R
	}
	bV = m.G35
	if aD != bV {
		goto S
	}
R:
	bW = Fn9758(m, c, aE)
	a = m.M
	e = bW
T:
	X = 0
	if e == X {
		q = X
		goto t
	}
	bY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[143])))
	bZ = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aG == 0 {
		goto U
	}
	b0 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, n, aF)
	a = m.M
	h = b0
V:
	if h == 0 {
		q = X
		goto t
	}
	b2 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[144])))
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aI == 0 {
		goto W
	}
	b4 = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, h, aH)
	a = m.M
	p = b4
X:
	if p != 0 {
		goto Y
	}
	q = h
t:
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
	if e == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aN = 1182
	if q == 0 {
		f = aN
		goto a
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		f = aN
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	aQ = 1182
	if aP == 0 {
		bh = aQ
		bi = q
		goto v
	}
	f = aQ
a:
	bj = m.G1
	Fn9626(m, bj+108556, f, bj+2429)
	a = m.M
	ch = *(*int32)(unsafe.Add(a, uint32(c)))
	B = 0
	aa = ch
Z:
	if 1073741823 < aa {
		j = B
		goto g
	}
	bk = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bk
	if bk != 0 {
		j = B
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		w = j
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bp {
		w = j
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bq
	if bq != 0 {
		w = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	w = j
	goto e
w:
	ak = 3
	al = l2 & ak
	if al == ak {
		T = l2
		goto aa
	}
	Q = b + 64 + l2<<2
	R = 0
ab:
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bG == 0 {
		goto L
	}
	S = R + 1
	if al^S != 3 {
		Q = Q + 4
		R = S
		goto ab
	}
	T = l2 + S
aa:
	if uint32(l2) < 3 {
		goto f
	}
	k = b + 64 + T<<2
	l = T
ac:
	bH = *(*int32)(unsafe.Add(a, uint32(k)))
	if bH == 0 {
		v = l
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bI != 0 {
		goto ad
	}
	v = l + 1
	goto b
G:
	bE = m.G1
	bF = Fn9730(m, l3, ad, b+80, b+64, l2, x, bE+109564)
	a = m.M
	if bF < 0 {
		goto c
	}
	goto w
o:
	if l2 != 3 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto f
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	bz = m.G1
	bA = Fn9730(m, l3, ad, b+80, b+64, l2, x, bz+109564)
	a = m.M
	if bA < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
q:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto q
ad:
	bJ = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bJ == 0 {
		goto J
	}
	bK = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bK == 0 {
		goto K
	}
	am = l + 4
	if am != 3 {
		k = k + 16
		l = am
		goto ac
	}
	goto f
N:
	U = *(*int32)(unsafe.Add(a, uint32(g)+8))
	V = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
ak:
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
al:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto x
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	s = U
	o = V
	as = b + 80
	at = 2
	goto O
P:
	aC = m.G1
	Fn9626(m, aC+108556, 1181, aC+2429)
	a = m.M
	j = 0
	goto g
Q:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto y
	}
	bQ = m.G22
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aA, bR)
	a = m.M
	if bS != 0 {
		goto am
	}
	f = 1182
	goto a
y:
	aB = Fn9629(m, W)
	a = m.M
	if aB != 0 {
		d = aB
		goto s
	}
	f = 1182
	goto a
am:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	bX = m.Env.PyObject_GetItem(m, c, aE)
	a = m.M
	e = bX
	goto T
v:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	f = bh
	goto a
Y:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G12
	if b6 == b7 {
		goto an
	}
	u = d
	r = 0
	aX = b + 80 | 4
	aY = -2147483645
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	z = Fn9612(m, u, aX, aY)
	a = m.M
	if r == 0 {
		goto n
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto n
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto B
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a5 {
		goto C
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a6
	if a6 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if z != 0 {
		goto ap
	}
	f = 1182
	goto a
U:
	b1 = m.Env.PyObject_GetAttr(m, n, aF)
	a = m.M
	h = b1
	goto V
W:
	b5 = m.Env.PyObject_GetAttr(m, h, aH)
	a = m.M
	p = b5
	goto X
an:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aT + 1
aq:
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ar:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = Y
	r = Z
	aX = b + 80
	aY = 4
	goto ao
ap:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto E
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
E:
	ca = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[146])))
	cb = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if ba == 0 {
		goto as
	}
	cc = m.T0[ba].(func(*base.Module, int32, int32) int32)(m, n, a9)
	a = m.M
	i = cc
at:
	bb = 1183
	if i == 0 {
		f = bb
		goto a
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[147])))
	cg = m.Env.PyObject_SetItem(m, c, cf, i)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if cg < 0 {
		goto au
	}
	if 1073741823 < A {
		goto F
	}
	bc = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if bd <= 1073741823 {
		goto av
	}
	j = c
	goto g
as:
	cd = m.Env.PyObject_GetAttr(m, n, a9)
	a = m.M
	i = cd
	goto at
au:
	if 1073741823 < A {
		f = bb
		goto a
	}
	bf = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	bg = 1183
	if bf != 0 {
		f = bg
		goto a
	}
	bh = bg
	bi = i
	goto v
av:
	be = bd + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	B = c
	aa = be
	goto Z
}
func Fn10160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bG, b, bH, R, S, ak, bI, bJ, q, F, bK, bL, bM, G, al int32
	var T, am, d, bN, U, bO, z, an, H, bP, bQ, bR, ao, ap, aq, bS int32
	var bT, bU, ar, g, bV, as, bW, bX, bY, V, bZ, b0, W, X, at, au int32
	var av, aw, ax, v, A, ay, b1, e, az, aA, aB, aC, aD, b2, Y, b3 int32
	var B, aE, aF, b4, b5, b6, aG, i, b7, aH, b8, b9, ca, aI, cb, Z int32
	var cc, C, aJ, aK, cd, ce, cf, aL, c, cg, aM, ch, aN, ci, cj, f int32
	var w, x, ck, aO, cl, cm, cn, co, aP, cp, cq, cr, cs, aQ, ct, cu int32
	var cv, cw, aR, cx, cy, cz, cA, cB, aa, ab, aS, aT, aU, aV, y, aW int32
	var r, aX, cC, cD, cE, cF, cG, s, aY, ac, aZ, a0, a1, a2, a3, a4 int32
	var a5, a6, ad, a7, a8, a9, k, ae, ba, cH, bb, cI, bc, bd, be, bf int32
	var bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, af, l, n, o, p int32
	var h, br, bs, bt, bu, I, J, K, L, N, bv, bw, t, D, u, O int32
	var bx, by, bz, bA, bB, ag, cJ, ah, P, ai, bC, j, Q, bD, bE, bF int32
	var E int32
	var cK int64
	_, _, _, _, _, _, _, _ = bM, bR, bY, ca, cn, cr, cv, cz
	aj = 0
	bG = m.G0
	b = bG - 192
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aj
	bH = m.G1
	cK = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = cK
	if l3 == aj {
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
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+112))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H + 73764
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 124857
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, H+124398, b+96)
	a = m.M
b:
	bF = m.G1
	Fn10027(m, bF+73690, 92, bF+1596)
	a = m.M
	E = 0
d:
	m.G0 = b + 192
	return E
c:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if Q == 0 {
		E = j
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bD {
		E = j
		goto d
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bE
	if bE != 0 {
		E = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = j
	goto d
p:
	if 1073741823 < ah {
		j = P
		goto c
	}
	bC = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bC
	if bC != 0 {
		j = P
		goto c
	}
	m.Env.X_Py_Dealloc(m, ai)
	a = m.M
	j = P
	goto c
q:
	cJ = *(*int32)(unsafe.Add(a, uint32(ag)))
	ah = cJ
	P = 0
	ai = ag
	goto p
e:
	if t == 0 {
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bx {
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = by
	if by != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	if u == 0 {
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bz {
		goto g
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bA
	if bA != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	bB = m.G1
	Fn10027(m, bB+73690, O, bB+1596)
	a = m.M
	if D != 0 {
		ag = D
		goto q
	}
	j = 0
	goto c
r:
	bv = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bv {
		t = I
		D = K
		u = L
		O = N
		goto e
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bw
	if bw != 0 {
		t = I
		D = K
		u = L
		O = N
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	t = I
	D = K
	u = L
	O = N
	goto e
a:
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		goto s
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if h == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if n == 0 {
		t = l
		D = e
		u = o
		O = p
		goto e
	}
	I = l
	J = n
	K = e
	L = o
	N = p
	goto r
t:
	af = 0
	l = bp
	n = af
	o = af
	p = bq
	h = af
	goto a
u:
	bp = 0
	bq = bo
	goto t
v:
	bo = 99
	goto u
w:
	bn = 0
	l = bk
	n = bl
	o = bn
	p = bm
	h = bn
	goto a
x:
	bj = m.G1
	Fn10027(m, bj+73690, 96, bj+1596)
	a = m.M
	ag = e
	goto q
i:
	bi = m.G1
	Fn10027(m, bi+73690, 93, bi+1596)
	a = m.M
	j = 0
	goto c
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV != 0 {
		goto K
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 60743
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, as+62460, b)
	a = m.M
	V = 0
	I = V
	J = g
	K = V
	L = V
	N = 93
	goto r
L:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto M
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aq, bT)
	a = m.M
	if bU == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	ar = Fn10030(m, U)
	a = m.M
	if ar == 0 {
		goto i
	}
	g = ar
	goto j
N:
	if q == 0 {
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto b
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	am = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[149])))
	U = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[150])))
	bO = *(*int32)(unsafe.Add(a, uint32(U)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bN, U, bO)
	a = m.M
	if z == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < an {
		g = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = an + 1
	g = z
	goto j
n:
	if l2 != 1 {
		goto J
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = G
	T = G
	goto k
o:
	bI = m.G1
	bJ = Fn10147(m, l3, l1+l2<<2, b+160, b+156, l2, R, bI+73764)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if bJ < 0 {
		goto N
	}
	if l2 != 0 {
		T = q
		goto k
	}
	if q != 0 {
		T = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+144))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F + 73764
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F + 124857
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, F+124398, b+128)
	a = m.M
	goto b
I:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = S
	goto o
K:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G12
	if bZ == b0 {
		goto Q
	}
	ax = b + 164
	v = 0
	A = g
	ay = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = v
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b1
	e = Fn10026(m, A, ax, ay)
	a = m.M
	if v == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if e == 0 {
		goto i
	}
	aD = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[149])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[151])))
	b3 = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b2, Y, b3)
	a = m.M
	if B == 0 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aE {
		i = B
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aE + 1
	i = B
z:
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if b7 != 0 {
		goto T
	}
	aH = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + 26918
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aH+62460, b+16)
	a = m.M
	bo = 98
	goto u
Q:
	W = *(*int32)(unsafe.Add(a, uint32(g)+8))
	X = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = at + 1
U:
	au = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
V:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	ax = b + 160
	v = X
	A = W
	ay = 3
	goto R
S:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto W
	}
	b4 = m.G22
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aF, b5)
	a = m.M
	if b6 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aG = Fn10030(m, Y)
	a = m.M
	if aG == 0 {
		goto x
	}
	i = aG
	goto z
T:
	aI = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[149])))
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[152])))
	cc = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	C = m.Env.X_PyDict_GetItem_KnownHash(m, cb, Z, cc)
	a = m.M
	if C == 0 {
		goto X
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aJ {
		c = C
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ + 1
	c = C
B:
	cg = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[153])))
	ch = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if aN == 0 {
		goto Y
	}
	ci = m.T0[aN].(func(*base.Module, int32, int32) int32)(m, e, aM)
	a = m.M
	f = ci
Z:
	w = 99
	x = 0
	if f == x {
		bk = c
		bl = x
		bm = w
		goto w
	}
	ck = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if ck != 0 {
		goto aa
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 61206
	cl = m.G11
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aO+62460, b+32)
	a = m.M
	l = c
	n = x
	o = f
	p = w
	h = 0
	goto a
X:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto ab
	}
	cd = m.G22
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_GivenExceptionMatches(m, aK, ce)
	a = m.M
	if cf == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aL = Fn10030(m, Z)
	a = m.M
	if aL == 0 {
		goto v
	}
	c = aL
	goto B
Y:
	cj = m.Env.PyObject_GetAttr(m, e, aM)
	a = m.M
	f = cj
	goto Z
aa:
	co = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if co == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 50634
		cp = m.G11
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, aP+62460, b+48)
		a = m.M
		l = c
		n = x
		o = f
		p = w
		h = 0
		goto a
	}
	cs = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cs == 0 {
		aQ = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 13980
		ct = m.G11
		cu = *(*int32)(unsafe.Add(a, uint32(ct)))
		cv = m.Env.PyErr_Format(m, cu, aQ+62460, b+64)
		a = m.M
		l = c
		n = x
		o = f
		p = w
		h = 0
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if cw == 0 {
		aR = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR + 26309
		cx = m.G11
		cy = *(*int32)(unsafe.Add(a, uint32(cx)))
		cz = m.Env.PyErr_Format(m, cy, aR+62460, b+80)
		a = m.M
		l = c
		n = x
		o = f
		p = w
		h = 0
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cB = m.G12
	if cA == cB {
		goto ac
	}
	y = c
	aW = b + 160 | 4
	r = 0
	aX = -2147483648
ad:
	cC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = r
	cE = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = cF
	cG = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[154])))
	if s == 0 {
		a7 = y
		a8 = f
		a9 = r
		goto ae
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aY + 1
af:
	ac = m.Env.PyObject_Vectorcall(m, y, aW, aX, s)
	a = m.M
	if r == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
E:
	if ac != 0 {
		goto ag
	}
	ad = 0
	a7 = ad
	a8 = ad
	a9 = ad
ae:
	l = a7
	n = 0
	o = a8
	p = w
	h = a9
	goto a
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aS {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aS + 1
ah:
	aT = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aT {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aT + 1
ai:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	y = aa
	aW = b + 160
	r = ab
	aX = 1
	goto ad
ag:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k == 0 {
		bk = 0
		bl = ac
		bm = 98
		goto w
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < ba {
		bb = ae
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = ba + 1
	cH = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bb = cH
aj:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ac
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bb
	cI = m.Env.PyObject_SetAttr(m, e, i, k)
	a = m.M
	if cI == -1 {
		bp = k
		bq = 94
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
G:
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto H
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	bg = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(bg <= 1073741823) {
		j = e
		goto c
	}
	bh = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	ah = bh
	P = e
	ai = e
	goto p
}
func Fn10944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bL, d, W, F, X, bM, Y, Z, u, bN, bO, aa, ab, ac, ad, ae int32
	var b, H, af, ag, bP, I, bQ, v, ah, ai, bR, bS, bT, aj, f, bU int32
	var bV, bW, bX, J, K, ak, al, am, an, q, w, ao, ap, bY, bZ, aq int32
	var ar, as, at, au, av, aw, b0, L, b1, x, ax, ay, b2, b3, b4, az int32
	var aA, b5, b6, b7, aB, aC, aD, h, b8, b9, N, O, aE, aF, aG, aH int32
	var r, y, aI, aJ, aK, g, aL, aM, aN, aO, aP, e, aQ, ca, cb, cc int32
	var aR, cd, ce, cf, aS, cg, ch, ci, z, cj, ck, cl, cm, s, A, cn int32
	var co, P, Q, aT, aU, aV, aW, B, t, aX, aY, aZ, c, a0, a1, a2 int32
	var a3, a4, a5, cp, a6, a7, cq, a8, cr, cs, a9, ba, ct, bb, R, cu int32
	var bc, cv, cw, k, cx, bd, cy, be, cz, cA, bf, bg, bh, cB, bi, S int32
	var cC, bj, cD, cE, l, cF, bk, cG, bl, cH, cI, bm, bn, bo, cJ, bp int32
	var T, cK, bq, cL, cM, n, cN, br, cO, bs, cP, cQ, bt, bu, bv, bw int32
	var bx, by, bz, bA, bB, bC, C, D, bD, bE, o, bF, cR, U, G, bG int32
	var i, j, bH, V, p, E, bI, bJ int32
	var bK int64
	_, _ = bN, b7
	bL = m.G0
	d = bL - 16
	m.G0 = d
	W = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[155])))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[156])))
	if X < 1 {
		goto l
	}
	bM = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bM != 16 {
		goto l
	}
	Y = m.G1
	Z = X + -1
	*(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[156]))) = Z
	u = *(*int32)(unsafe.Add(a, uint32(Y+1053188+Z<<2)+1108))
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bK
	*(*int64)(unsafe.Add(a, uint32(u))) = bK
	bN = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	b = u
D:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
E:
	ag = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[157])))
	I = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[158])))
	bQ = *(*int32)(unsafe.Add(a, uint32(I)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bP, I, bQ)
	a = m.M
	if v == 0 {
		goto F
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ah {
		f = v
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ah + 1
	f = v
m:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if bV == 0 {
		goto G
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G12
	if bW == bX {
		goto H
	}
	q = 0
	w = f
	ao = d + 8
	ap = -2147483646
I:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	bY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bZ
	aq = 0
	ar = Fn10866(m, w, ao, ap, aq)
	a = m.M
	if q == aq {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = at
	if at != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	au = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if ar != 0 {
		goto J
	}
	i = 36
	j = b
a:
	bH = m.G1
	Fn10869(m, bH+60574, i, bH+2645)
	a = m.M
	V = j
o:
	p = V
	E = 0
d:
	bI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bI {
		goto p
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bJ
	if bJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	m.G0 = d + 16
	return E
l:
	bO = *(*int32)(unsafe.Add(a, uint32(F)+152))
	aa = m.T0[bO].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if aa != 0 {
		b = aa
		goto D
	}
	ab = 35
	ac = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < ad {
		i = ab
		j = ac
		goto a
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = ad + 1
	i = ab
	j = ae
	goto a
F:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto q
	}
	bR = m.G22
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, ai, bS)
	a = m.M
	if bT != 0 {
		goto K
	}
	i = 36
	j = b
	goto a
q:
	aj = Fn10872(m, I)
	a = m.M
	if aj != 0 {
		f = aj
		goto m
	}
	i = 36
	j = b
	goto a
K:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b9 = m.G12
	if b8 == b9 {
		goto L
	}
	r = 0
	y = h
	aI = d + 8
	aJ = -2147483647
M:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	aK = 0
	g = Fn10866(m, y, aI, aJ, aK)
	a = m.M
	if r == aK {
		goto g
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aM
	if aM != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	aN = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aN {
		goto r
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aO
	if aO != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	aP = 38
	if g == 0 {
		i = aP
		j = b
		goto a
	}
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == 0 {
		goto c
	}
	aQ = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[160])))
	cb = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[161])))
	cc = m.Env.PyDict_SetItem(m, e, ca, cb)
	a = m.M
	if cc < 0 {
		goto c
	}
	aR = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[162])))
	ce = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[161])))
	cf = m.Env.PyDict_SetItem(m, e, cd, ce)
	a = m.M
	if cf < 0 {
		goto c
	}
	aS = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[163])))
	ch = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[161])))
	ci = m.Env.PyDict_SetItem(m, e, cg, ch)
	a = m.M
	if ci < 0 {
		goto c
	}
	z = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[164])))
	ck = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[165])))
	cl = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[157])))
	cm = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[166])))
	s = Fn10865(m, z+928320, cj, b, ck, cl, cm)
	a = m.M
	if s == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(s)+76)) = e
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
	if A == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	cn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	co = m.G12
	if cn == co {
		goto N
	}
	B = g
	t = 0
	aX = d + 8
	aY = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	aZ = 0
	c = Fn10866(m, B, aX, aY, aZ)
	a = m.M
	if t == aZ {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto t
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
t:
	if c == 0 {
		i = aP
		j = b
		goto a
	}
	cp = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[167])))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cq)+76))
	if a8 == 0 {
		goto P
	}
	cr = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, a7)
	a = m.M
	a9 = cr
Q:
	ba = 0
	if ba <= a9 {
		goto R
	}
	o = 42
b:
	bF = m.G1
	Fn10869(m, bF+60574, o, bF+2645)
	a = m.M
	cR = *(*int32)(unsafe.Add(a, uint32(c)))
	U = cR
	G = ba
S:
	if 1073741823 < U {
		p = b
		E = G
		goto d
	}
	bG = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bG
	if bG != 0 {
		p = b
		E = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	p = b
	E = G
	goto d
G:
	aA = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA + 56629
	b5 = m.G11
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aA+62460, d)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	aD = m.G1
	Fn10869(m, aD+60574, 36, aD+2645)
	a = m.M
	V = b
	goto o
H:
	J = *(*int32)(unsafe.Add(a, uint32(f)+8))
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
U:
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto v
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = K
	w = J
	ao = d + 4
	ap = 3
	goto I
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ar
	aw = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[157])))
	L = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[159])))
	b1 = *(*int32)(unsafe.Add(a, uint32(L)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b0, L, b1)
	a = m.M
	if x == 0 {
		goto V
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		h = x
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ax + 1
	h = x
	goto f
V:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto w
	}
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, ay, b3)
	a = m.M
	if b4 != 0 {
		goto W
	}
	i = 38
	j = b
	goto a
w:
	az = Fn10872(m, L)
	a = m.M
	if az != 0 {
		h = az
		goto f
	}
	i = 38
	j = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
L:
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	O = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aF {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aF + 1
Y:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	r = O
	y = N
	aI = d + 4
	aJ = 2
	goto M
j:
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bD {
		o = D
		goto b
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bE
	if bE != 0 {
		o = D
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = D
	goto b
c:
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < by {
		goto y
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	if bz != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if e == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	bC = m.G1
	Fn10869(m, bC+60574, 38, bC+2645)
	a = m.M
	V = b
	goto o
N:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aT {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aT + 1
Z:
	aU = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aU {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aU + 1
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto z
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	B = P
	t = Q
	aX = d + 4
	aY = 2
	goto O
P:
	cs = m.Env.PyObject_SetAttr(m, c, a6, a7)
	a = m.M
	a9 = cs
	goto Q
R:
	ct = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[168])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(cu)+72))
	if bc == 0 {
		goto ab
	}
	cv = m.T0[bc].(func(*base.Module, int32, int32) int32)(m, R, bb)
	a = m.M
	k = cv
ac:
	if k != 0 {
		goto ad
	}
	o = 43
	goto b
ab:
	cw = m.Env.PyObject_GetAttr(m, R, bb)
	a = m.M
	k = cw
	goto ac
ad:
	cx = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[169])))
	cy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	be = *(*int32)(unsafe.Add(a, uint32(cy)+76))
	if be == 0 {
		goto ae
	}
	cz = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, c, bd, k)
	a = m.M
	bf = cz
af:
	if 0 <= bf {
		goto ag
	}
	C = k
	D = 43
	goto j
ae:
	cA = m.Env.PyObject_SetAttr(m, c, bd, k)
	a = m.M
	bf = cA
	goto af
ag:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto A
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cB = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(cB)+uint32(_consts[170])))
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cC = *(*int32)(unsafe.Add(a, uint32(S)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(cC)+72))
	if bj == 0 {
		goto ah
	}
	cD = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, S, bi)
	a = m.M
	l = cD
ai:
	if l != 0 {
		goto aj
	}
	o = 44
	goto b
ah:
	cE = m.Env.PyObject_GetAttr(m, S, bi)
	a = m.M
	l = cE
	goto ai
aj:
	cF = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[170])))
	cG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(cG)+76))
	if bl == 0 {
		goto ak
	}
	cH = m.T0[bl].(func(*base.Module, int32, int32, int32) int32)(m, c, bk, l)
	a = m.M
	bm = cH
al:
	if 0 <= bm {
		goto am
	}
	C = l
	D = 44
	goto j
ak:
	cI = m.Env.PyObject_SetAttr(m, c, bk, l)
	a = m.M
	bm = cI
	goto al
am:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bn {
		goto B
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bo
	if bo != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	cJ = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(cJ)+uint32(_consts[171])))
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cK = *(*int32)(unsafe.Add(a, uint32(T)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(cK)+72))
	if bq == 0 {
		goto an
	}
	cL = m.T0[bq].(func(*base.Module, int32, int32) int32)(m, T, bp)
	a = m.M
	n = cL
ao:
	if n != 0 {
		goto ap
	}
	o = 45
	goto b
an:
	cM = m.Env.PyObject_GetAttr(m, T, bp)
	a = m.M
	n = cM
	goto ao
ap:
	cN = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(cN)+uint32(_consts[171])))
	cO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(cO)+76))
	if bs == 0 {
		goto aq
	}
	cP = m.T0[bs].(func(*base.Module, int32, int32, int32) int32)(m, c, br, n)
	a = m.M
	bt = cP
ar:
	if 0 <= bt {
		goto as
	}
	C = n
	D = 45
	goto j
aq:
	cQ = m.Env.PyObject_SetAttr(m, c, br, n)
	a = m.M
	bt = cQ
	goto ar
as:
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bu {
		goto C
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bv
	if bv != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bw <= 1073741823) {
		p = b
		E = c
		goto d
	}
	bx = bw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	U = bx
	G = c
	goto S
}
