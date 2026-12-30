//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p105"
	"unsafe"
)

func Fn957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 66905
	bU = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto N
	}
	aq = o + 6745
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
	as = o + 27635
S:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, o+124861, b)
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
	Fn911(m, av+66883, 66, av+4364)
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
	Fn911(m, by+66883, x, by+4364)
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
	Fn911(m, bx+66883, aa, bx+4364)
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
	Fn911(m, a4+66883, 76, a4+4364)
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
	ax = Fn908(m, S)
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
	bI = Fn950(m, l3, l1+l2<<2, b+64, b+56, l2, L, bH+66905)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 66905
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 125320
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+124861, b+32)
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
	aq = o + 7219
	goto O
P:
	ar = 1
	goto Q
R:
	as = o + 125320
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
	a1 = Fn908(m, V)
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
	a8 = Fn908(m, W)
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
func Fn1447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aI = n + 6745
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
	b4 = m.Env.PyErr_Format(m, b3, n+124861, b)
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
	Fn1387(m, bI+91464, 277, bI+4222)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	cC = m.G15
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	cE = m.Env.PyErr_Format(m, cD, E+124861, b+32)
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
	Fn1387(m, bm+91464, d, bm+4222)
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
	bM = Fn1433(m, l3, l1+l2<<2, b+64, b+96, l2, L, bL+94045, ak)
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
	aI = n + 7219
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
	f = Fn1380(m, p, a8, a9)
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
	a3 = Fn1389(m, ac)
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
func Fn1454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, bO, b, K, s, L, an, N, ao, O, ap, P, aq, Q, ar, bP int32
	var bQ, R, as, S, T, U, at, au, av, V, W, bR, aw, ax, bS, bT int32
	var X, ay, Y, az, bU, aA, bV, bW, aB, bX, aC, bY, aD, t, aE, bZ int32
	var aF, b0, aG, u, aH, b1, aI, b2, aJ, v, aK, Z, aa, aL, b3, aM int32
	var aN, ab, g, h, b4, b5, b6, b7, aO, ac, w, aP, aQ, x, aR, aS int32
	var aT, y, aU, ad, ae, af, ag, aV, ah, aW, b8, aX, b9, aY, ai, ca int32
	var aZ, cb, a0, aj, cc, a1, cd, a2, j, k, l, a3, ce, cf, ak, cg int32
	var n, a4, o, ch, a5, a6, ci, cj, ck, a7, cl, cm, cn, a8, d, co int32
	var cp, al, am, a9, ba, bb, bc, e, c, bd, be, cq, f, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, bp, bq, br, p, z, bs, bt, A, bu int32
	var bv, B, bw, bx, C, by, bz, D, bA, bB, q, E, cr, cs, ct, F int32
	var bC, bD, G, bE, bF, H, bG, bH, I, bI, bJ, J, bK, bL, bM, r int32
	var bN, cu, cv, cw int64
	_, _, _ = ch, ck, ct
	i = 0
	bO = m.G0
	b = bO - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = i
	bN = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bN
	K = m.G1
	cu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cw
	if l3 == i {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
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
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27635
	ch = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	a5 = o + 6745
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a5
	if l2 < 2 {
		goto J
	}
	a6 = 5
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a6
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, o+124861, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto g
	}
	bE = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bE {
		goto g
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bF
	if bF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto h
	}
	bG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bG {
		goto h
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bH
	if bH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bI {
		goto i
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bJ
	if bJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto j
	}
	bK = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bK {
		goto j
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bL
	if bL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bM = m.G1
	Fn1387(m, bM+42948, 420, bM+4222)
	a = m.M
	r = 0
f:
	m.G0 = b + 128
	return r
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 43091
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, E+124861, b+32)
	a = m.M
	goto d
L:
	q = h + 2
	goto b
M:
	q = h + 3
	goto b
x:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bs {
		goto k
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bt
	if bt != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bu {
		goto l
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bv
	if bv != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto m
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bw {
		goto m
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bx
	if bx != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto n
	}
	by = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < by {
		goto n
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bz
	if bz != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
n:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		r = p
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bA {
		r = p
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bB
	if bB != 0 {
		r = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	r = p
	goto f
a:
	br = m.G1
	Fn1387(m, br+42948, 429, br+4222)
	a = m.M
	p = 0
	goto x
o:
	co = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cp = m.G12
	if co == cp {
		goto N
	}
	e = d
	c = 0
	bd = b + 64 | 4
	be = -2147483647
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ce
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cq = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[20])))
	if f == 0 {
		goto P
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = bf + 1
Q:
	bg = m.Env.PyObject_Vectorcall(m, e, bd, be, f)
	a = m.M
	if c == 0 {
		goto p
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		goto p
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	bj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	bl = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if bg == 0 {
		goto a
	}
	p = bg
	goto x
R:
	a7 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a7 == 0 {
		goto S
	}
	cl = m.G22
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, a7, cm)
	a = m.M
	if cn == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	a8 = Fn1389(m, ak)
	a = m.M
	if a8 == 0 {
		goto a
	}
	d = a8
	goto o
c:
	a3 = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cf = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[17])))
	ak = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[18])))
	cg = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, cf, ak, cg)
	a = m.M
	if n == 0 {
		goto R
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a4 {
		d = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = a4 + 1
	d = n
	goto o
r:
	ac = 0
	switch l2 + -2 {
	case 0:
		ad = i
		ae = ac
		af = ac
		goto A
	case 1:
		aS = ac
		aT = i
		goto B
	case 2:
		aQ = i
		goto C
	case 3:
		goto T
	default:
		goto G
	}
s:
	bP = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+87)))
	if bQ&4 == 0 {
		goto U
	}
	R = l2 << 2
	as = l1 + R
	S = b + 64 + R
	T = 0
V:
	U = T << 2
	at = *(*int32)(unsafe.Add(a, uint32(l3+16+U)))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if au == 0 {
		goto W
	}
	av = au
	V = S + 4
	W = b + 96 + R
X:
	bR = *(*int32)(unsafe.Add(a, uint32(av)))
	if bR == at {
		goto Y
	}
	aw = 4
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if ax != 0 {
		av = ax
		V = V + aw
		W = W + aw
		goto X
	}
W:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bS = m.G1
	bT = Fn1434(m, at, b+64, S, b+124, bS+43091)
	a = m.M
	switch bT + 1 {
	case 0:
		goto d
	default:
	case 2:
		goto Z
	}
D:
	aA = T + 1
	if aA != s {
		T = aA
		goto V
	}
aa:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aB != 0 {
		t = aB
		goto ab
	}
	bX = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aC {
		goto ac
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aC + 1
ac:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	t = aD
ab:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aE != 0 {
		u = aE
		goto ad
	}
	bZ = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aF {
		goto ae
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aF + 1
ae:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
	u = aG
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH != 0 {
		v = aH
		goto af
	}
	b1 = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aI {
		goto ag
	}
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b2))) = aI + 1
ag:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aJ
	v = aJ
af:
	if 1 < l2 {
		j = v
		k = t
		l = u
		goto c
	}
	aK = (2 - l2) & 3
	if aK == 0 {
		ab = l2
		goto ah
	}
	Z = b + 96 + l2<<2
	aa = l2
	aL = aK
ai:
	b3 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if b3 == 0 {
		q = aa
		goto b
	}
	aM = aa + 1
	aN = aL + -1
	if aN != 0 {
		Z = Z + 4
		aa = aM
		aL = aN
		goto ai
	}
	ab = aM
ah:
	if uint32(l2+1) < 3 {
		j = v
		k = t
		l = u
		goto c
	}
	g = b + 96 + ab<<2
	h = ab
aj:
	b4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if b4 == 0 {
		q = h
		goto b
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if b5 != 0 {
		goto ak
	}
	q = h + 1
	goto b
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aq {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aq + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto t
v:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ap {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ap + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto u
w:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ao {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ao + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto v
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < an {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = an + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto w
U:
	bV = m.G1
	bW = Fn1435(m, l3, b+64, b+96, l2, s, bV+43091, 1)
	a = m.M
	if bW < 0 {
		goto d
	}
	goto aa
Z:
	Y = *(*int32)(unsafe.Add(a, uint32(as+U)))
	az = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < az {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = az + 1
aq:
	bU = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bU<<2))) = Y
	goto D
Y:
	X = *(*int32)(unsafe.Add(a, uint32(as+U)))
	ay = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ay {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ay + 1
ar:
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	goto D
ak:
	b6 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if b6 == 0 {
		goto L
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if b7 == 0 {
		goto M
	}
	aO = h + 4
	if aO != 2 {
		g = g + 16
		h = aO
		goto aj
	}
	j = v
	k = t
	l = u
	goto c
A:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aV {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aV + 1
as:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aW {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aW + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ah
	if ae != 0 {
		ai = ae
		goto au
	}
	b8 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aX {
		goto av
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aX + 1
av:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aY
	ai = aY
au:
	if af != 0 {
		aj = af
		goto aw
	}
	ca = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(ca)))
	if 1073741823 < aZ {
		goto ax
	}
	cb = m.G5
	*(*int32)(unsafe.Add(a, uint32(cb))) = aZ + 1
ax:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = a0
	aj = a0
aw:
	if ad != 0 {
		j = ad
		k = ai
		l = aj
		goto c
	}
	cc = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(cc)))
	if 1073741823 < a1 {
		goto ay
	}
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(cd))) = a1 + 1
ay:
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a2
	j = a2
	k = ai
	l = aj
	goto c
B:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aU + 1
az:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	ad = aT
	ae = y
	af = aS
	goto A
C:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aR + 1
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aS = x
	aT = aQ
	goto B
T:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aP + 1
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aQ = w
	goto C
H:
	a5 = o + 7219
	goto I
J:
	a6 = 2
	goto K
N:
	al = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(d)+12))
	a9 = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < a9 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = a9 + 1
aC:
	ba = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < ba {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = ba + 1
aD:
	bb = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bb {
		goto E
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bc
	if bc != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	e = al
	c = am
	bd = b + 64
	be = 2
	goto O
P:
	if c == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto a
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bq
	if bq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, n, bK, T, U, ak, V, al, W, am, X, an, Y, ao, bL int32
	var bM, ap, bN, aq, bO, ar, o, as, bP, p, at, q, au, bQ, r, av int32
	var s, aw, bR, ax, bS, ay, t, bT, Z, bU, g, u, az, aA, v, aB int32
	var aC, aD, w, aE, aa, ab, ac, ad, aF, ae, aG, bV, aH, bW, aI, aJ int32
	var bX, x, aK, aL, bY, y, aM, aN, bZ, aO, b0, aP, j, b1, aQ, aR int32
	var b2, b3, b4, z, k, A, B, e, b5, b6, b7, C, aS, b8, aT, aU int32
	var D, af, b9, ca, cb, aV, aW, cc, cd, c, aX, aY, h, ag, aZ, ah int32
	var ce, f, a0, cf, cg, E, a1, a2, a3, a4, a5, a6, a7, a8, ch, a9 int32
	var ci, ba, cj, ck, bb, bc, bd, be, ai, bf, bg, bh, d, bi, i, F int32
	var bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, K, bt int32
	var bu, bv, L, cl, cm, cn, N, bw, bx, O, by, bz, P, bA, bB, Q int32
	var bC, bD, R, bE, bF, S, bG, bH, bI, l int32
	var aj, co, cp, cq int64
	_, _, _ = b1, b4, cn
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	co = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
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
		goto u
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aQ = j + 6745
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto K
	}
	aR = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, j+124861, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bI = m.G1
	Fn1615(m, bI+88069, 194, bI+1428)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+124861, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto M
	}
	b5 = m.G1
	b6 = m.G6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+51400)
	a = m.M
	d = 203
a:
	bi = m.G1
	Fn1615(m, bi+88069, d, bi+1428)
	a = m.M
	i = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		l = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = i
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = i
	goto c
p:
	g = 0
	switch l2 + -2 {
	case 0:
		aa = g
		ab = g
		ac = g
		goto x
	case 1:
		aC = g
		aD = g
		goto y
	case 2:
		aA = g
		goto z
	case 3:
		goto N
	default:
		goto H
	}
q:
	bL = m.G1
	bM = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+94045)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		o = ap
		goto O
	}
	bN = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aq {
		goto P
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aq + 1
P:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ar
	o = ar
O:
	as = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if as != 0 {
		q = as
		goto Q
	}
	bP = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[25])))
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	q = p
Q:
	au = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if au != 0 {
		s = au
		goto S
	}
	bQ = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[25])))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = av + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = r
	s = r
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		t = aw
		goto U
	}
	bR = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ax {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	t = ay
U:
	if 1 < uint32(l2) {
		z = q
		k = o
		A = s
		B = t
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bv = l2
		goto v
	}
	Z = l2 + 1
	if Z == 2 {
		z = q
		k = o
		A = s
		B = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bU == 0 {
		bv = Z
		goto v
	}
	z = q
	k = o
	A = s
	B = t
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto t
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		aJ = ab
		goto ad
	}
	bV = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bV)))
	if 1073741823 < aH {
		goto ae
	}
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(bW))) = aH + 1
ae:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aI
	aJ = aI
ad:
	if aa != 0 {
		aL = aa
		goto af
	}
	bX = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[25])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aK + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aL = x
af:
	if ac != 0 {
		aN = ac
		goto ah
	}
	bY = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[25])))
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aM + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	aN = y
ah:
	bZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aO {
		goto aj
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	z = aL
	k = aJ
	A = aN
	B = aP
	goto d
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aa = aD
	ab = w
	ac = aC
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto y
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto z
I:
	aQ = j + 7219
	goto J
K:
	aR = 2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 68
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	af = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[27])))
	if af != b9 {
		goto ao
	}
	aV = 24
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	if aW == 0 {
		goto A
	}
	cc = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aT, -2147483646, 0)
	a = m.M
	c = cc
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = 203
	if c == 0 {
		d = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ag
		goto ar
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	ah = aZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[28])))
	if f == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
at:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[29])))
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483644), f)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		d = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[30])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ba == 0 {
		goto au
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, C, a9, k)
	a = m.M
	bb = cj
av:
	if 0 <= bb {
		goto aw
	}
	d = 204
	goto a
A:
	cd = m.Env.PyObject_VectorcallDict(m, D, aT, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto aq
ao:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if ca&8 == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aV = cb
	goto ap
as:
	if 1073741823 < ah {
		d = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		bg = ai
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		d = h
		goto a
	}
	bg = bf
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
au:
	ck = m.Env.PyObject_SetAttr(m, C, a9, k)
	a = m.M
	bb = ck
	goto av
aw:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		i = bc
		goto w
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	i = be
	goto w
}
func Fn1743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, n, bK, T, U, ak, V, al, W, am, X, an, Y, ao, bL int32
	var bM, ap, bN, o, aq, p, ar, bO, q, as, r, at, bP, au, bQ, av int32
	var s, aw, bR, ax, bS, ay, t, bT, Z, bU, g, u, az, aA, v, aB int32
	var aC, aD, w, aE, aa, ab, ac, ad, aF, ae, aG, bV, x, aH, aI, bW int32
	var y, aJ, aK, bX, aL, bY, aM, aN, bZ, aO, b0, aP, j, b1, aQ, aR int32
	var b2, b3, b4, z, A, k, B, e, b5, b6, b7, C, aS, b8, aT, aU int32
	var D, af, b9, ca, cb, aV, aW, cc, cd, c, aX, aY, h, ag, aZ, ah int32
	var ce, f, a0, cf, cg, E, a1, a2, a3, a4, a5, a6, a7, a8, ch, a9 int32
	var ci, ba, cj, ck, bb, bc, bd, be, ai, bf, bg, bh, d, bi, i, F int32
	var bj, bk, G, bl, bm, H, bn, bo, I, bp, bq, J, br, bs, K, bt int32
	var bu, bv, L, cl, cm, cn, N, bw, bx, O, by, bz, P, bA, bB, Q int32
	var bC, bD, R, bE, bF, S, bG, bH, bI, l int32
	var aj, co, cp, cq int64
	_, _, _ = b1, b4, cn
	bJ = m.G0
	b = bJ - 128
	m.G0 = b
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	n = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	co = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cq
	if l3 == 0 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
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
		goto u
	case 5:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 27635
	b1 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aQ = j + 6745
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	if l2 < 2 {
		goto K
	}
	aR = 5
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aR
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, j+124861, b)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if O == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < by {
		goto f
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bz
	if bz != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto g
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Q == 0 {
		goto h
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto h
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if R == 0 {
		goto i
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto i
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
i:
	S = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if S == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
j:
	bI = m.G1
	Fn1615(m, bI+92301, 487, bI+1428)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if N == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bw {
		goto b
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bx
	if bx != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, L+124861, b+32)
	a = m.M
	goto e
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto M
	}
	b5 = m.G1
	b6 = m.G6
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	m.Env.PyErr_SetString(m, b7, b5+51400)
	a = m.M
	d = 496
a:
	bi = m.G1
	Fn1615(m, bi+92301, d, bi+1428)
	a = m.M
	i = 0
w:
	F = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if F == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if G == 0 {
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		goto l
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if I == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if J == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	K = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if K == 0 {
		l = i
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		l = i
		goto c
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	l = i
	goto c
p:
	g = 0
	switch l2 + -2 {
	case 0:
		aa = g
		ab = g
		ac = g
		goto x
	case 1:
		aC = g
		aD = g
		goto y
	case 2:
		aA = g
		goto z
	case 3:
		goto N
	default:
		goto H
	}
q:
	bL = m.G1
	bM = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, T, bL+94045)
	a = m.M
	if bM < 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ap != 0 {
		p = ap
		goto O
	}
	bN = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[25])))
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aq {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aq + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	p = o
O:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ar != 0 {
		r = ar
		goto Q
	}
	bO = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[25])))
	as = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = as + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
Q:
	at = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if at != 0 {
		s = at
		goto S
	}
	bP = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < au {
		goto T
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = au + 1
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = av
	s = av
S:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aw != 0 {
		t = aw
		goto U
	}
	bR = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < ax {
		goto V
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = ax + 1
V:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ay
	t = ay
U:
	if 1 < uint32(l2) {
		z = r
		A = p
		k = s
		B = t
		goto d
	}
	bT = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bT == 0 {
		bv = l2
		goto v
	}
	Z = l2 + 1
	if Z == 2 {
		z = r
		A = p
		k = s
		B = t
		goto d
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b+96+Z<<2)))
	if bU == 0 {
		bv = Z
		goto v
	}
	z = r
	A = p
	k = s
	B = t
	goto d
r:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ao + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Y
	goto q
s:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	goto r
t:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	goto s
u:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	goto t
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	goto u
x:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aF {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aF + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = aG + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ae
	if ab != 0 {
		aI = ab
		goto ad
	}
	bV = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[25])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aI = x
ad:
	if aa != 0 {
		aK = aa
		goto af
	}
	bW = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[25])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	aK = y
af:
	if ac != 0 {
		aN = ac
		goto ah
	}
	bX = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bX)))
	if 1073741823 < aL {
		goto ai
	}
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(bY))) = aL + 1
ai:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aM
	aN = aM
ah:
	bZ = m.G5
	aO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if 1073741823 < aO {
		goto aj
	}
	b0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b0))) = aO + 1
aj:
	aP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	z = aK
	A = aI
	k = aN
	B = aP
	goto d
y:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	aa = aD
	ab = w
	ac = aC
	goto x
z:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	aC = aA
	aD = v
	goto y
N:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	aA = u
	goto z
I:
	aQ = j + 7219
	goto J
K:
	aR = 2
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aS + 1
an:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 68
	aU = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[26])))
	af = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[27])))
	if af != b9 {
		goto ao
	}
	aV = 24
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(D+aV)))
	if aW == 0 {
		goto A
	}
	cc = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, D, aT, -2147483646, 0)
	a = m.M
	c = cc
aq:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	h = 496
	if c == 0 {
		d = h
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		ah = ag
		goto ar
	}
	aZ = ag + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	ah = aZ
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ce = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[35])))
	if f == 0 {
		goto as
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = a0 + 1
at:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[29])))
	E = m.Env.PyObject_VectorcallMethod(m, cg, b+64, int32(-2147483646), f)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	a3 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if E == 0 {
		d = h
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
F:
	ch = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[36])))
	ci = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(ci)+76))
	if ba == 0 {
		goto au
	}
	cj = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, C, a9, k)
	a = m.M
	bb = cj
av:
	if 0 <= bb {
		goto aw
	}
	d = 497
	goto a
A:
	cd = m.Env.PyObject_VectorcallDict(m, D, aT, int32(-2147483646), int32(0))
	a = m.M
	c = cd
	goto aq
ao:
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(af)+85)))
	if ca&8 == 0 {
		goto A
	}
	cb = *(*int32)(unsafe.Add(a, uint32(af)+28))
	aV = cb
	goto ap
as:
	if 1073741823 < ah {
		d = h
		goto a
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		bg = ai
		goto ax
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bf {
		d = h
		goto a
	}
	bg = bf
ax:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bh
	if bh != 0 {
		d = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = h
	goto a
au:
	ck = m.Env.PyObject_SetAttr(m, C, a9, k)
	a = m.M
	bb = ck
	goto av
aw:
	bc = m.G5
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < bd {
		i = bc
		goto w
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = bd + 1
	i = be
	goto w
}
func Fn2215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cG = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cG
	cH = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cH
	cI = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[39])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 27635
	b2 = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aH = n + 6745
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
	b5 = m.Env.PyErr_Format(m, b4, n+124861, b)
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
	Fn2093(m, bJ+91685, 431, bJ+4405)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	cD = m.G15
	cE = *(*int32)(unsafe.Add(a, uint32(cD)))
	cF = m.Env.PyErr_Format(m, cE, E+124861, b+32)
	a = m.M
	goto e
b:
	b6 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[40])))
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
	Fn2093(m, bn+91685, d, bn+4405)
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
	bN = Fn2196(m, l3, l1+l2<<2, b+64, S, b+96, l2, L, bM+94045, S)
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
	aH = n + 7219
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
	aO = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[41])))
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
	aR = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[42])))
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
	aU = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[43])))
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
	aX = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[44])))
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
	cs = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[45])))
	ac = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[46])))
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
	f = Fn2079(m, p, a8, a9)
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
	bf = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[47])))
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
	a3 = Fn2096(m, ac)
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
func Fn3626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var q, r, bv, bw, bx, by, ar, as, k, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, l, W, aw, ax, ay, bE, az, bF, aA, bG, bH, n int32
	var X, bI, aB, bJ, aC, bK, bL, s, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, aO, b5, y, Z int32
	var b6, aP, aa, aQ, aR, aS, aT, z, aU, ab, ac, ad, b7, b8, ae, aV int32
	var b9, af, ca, cb, cc, aW, cd, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, cu, a0, cv, cw, a1, cx int32
	var A, a2, a3, cy, cz, t, a4, e, a5, a6, a7, a8, a9, g, h, i int32
	var ba, ag, bb, o, p, bc, bd, j, H, be, bf, B, I, cA, cB, cC int32
	var J, bg, bh, K, bi, bj, bk, C int32
	var cD int64
	var cE, cF, u, v float64
	_, _ = br, cC
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 87554
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124861, b)
	a = m.M
g:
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
	Fn3457(m, bk+87537, 231, bk+4472)
	a = m.M
	C = 0
h:
	m.G0 = b + 80
	return C
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 87554
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+124861, b+32)
	a = m.M
	goto f
E:
	B = q + 2
	goto e
F:
	B = q + 3
	goto e
i:
	as = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[50])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	l = w
r:
	W = 232
	aw = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aw != -1 {
		goto H
	}
	g = l
	h = 0
	i = W
d:
	Fn3438(m, g)
	a = m.M
	Fn3438(m, h)
	a = m.M
	ba = m.G1
	Fn3457(m, ba+87537, i, ba+4472)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		j = ag
		goto j
	}
	o = bb
	p = ag
k:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = p
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = j
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = j
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = j
	goto h
s:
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
		goto i
	}
	q = U
	r = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv == 0 {
		B = q
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bw != 0 {
		goto L
	}
	B = q + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn3584(m, l3, ai, b+56, R, b+72, l2, D, bs+87554, R)
	a = m.M
	if bt < R {
		goto f
	}
	goto s
p:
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
	goto i
q:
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
	bo = Fn3584(m, l3, ai, b+56, O, b+72, l2, D, bn+87554, O)
	a = m.M
	if bo < O {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
L:
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if by == 0 {
		goto F
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto K
	}
	goto i
t:
	a9 = 0
	g = a9
	h = a9
	i = 232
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
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn3476(m, V)
	a = m.M
	if av == 0 {
		goto t
	}
	l = av
	goto r
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[52])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	n = bG
S:
	X = 0
	if n != 0 {
		goto T
	}
	g = X
	h = 0
	i = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 234
	if d != 0 {
		goto X
	}
	g = X
	h = 0
	i = G
	goto d
v:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		o = f
		p = F
		goto k
	}
	j = F
	goto j
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	n = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[52])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	s = bK
aa:
	if s != 0 {
		goto ab
	}
	g = n
	h = 0
	i = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	s = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if n == s {
		goto U
	}
	goto v
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[53])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		g = X
		h = d
		i = G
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
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G18
	if base.F64_lt(cF, cE) == 0 {
		goto b
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		o = f
		p = e
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		o = f
		p = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = e
	goto k
ac:
	bU = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	c = bU
	goto ad
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
	e = t
	goto a
l:
	cz = m.G17
	t = cz
	goto n
z:
	cy = m.G18
	if a3 < 0 {
		t = cy
		goto n
	}
	goto l
o:
	if A == 0 {
		goto l
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
b:
	cx = m.G17
	e = cx
	goto a
c:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	g = c
	h = d
	i = G
	goto d
ae:
	b4 = m.G26
	if x != b4 {
		goto ai
	}
	if d == c {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G26
	if aO != b5 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		goto l
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = d + aU
	ac = z
	ad = c + aU
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b7 - b8
	if uint32(ac) < 2 {
		A = ae
		goto o
	}
	aV = -4
	if ae == 0 {
		ab = ab + aV
		ac = ac + -1
		ad = ad + aV
		goto an
	}
	A = ae
	goto o
af:
	bY = m.G26
	if aM != bY {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G18
	if base.F64_lt(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto b
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G18
	if base.F64_lt(u, float64(0)) == 0 {
		goto b
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	if 1 < uint32(aN) {
		goto b
	}
	b2 = m.G18
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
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
		goto b
	}
	goto c
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cv - cw
	goto o
ai:
	cf = m.G27
	if x != cf {
		goto ar
	}
	if d == c {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G27
	if cg != ch {
		goto c
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto A
	}
	g = c
	h = d
	i = G
	goto d
aj:
	b9 = m.G10
	if aO != b9 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = m.G18
	if base.F64_gt(v, base.F64_convert_i32_s(ca*(1-af&3))) != 0 {
		e = cb
		goto a
	}
	goto b
ak:
	b6 = m.G18
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		t = b6
		goto n
	}
	if uint32(aa) < uint32(aQ) {
		goto l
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
	cc = m.G18
	if base.F64_gt(v, float64(0)) == 0 {
		goto b
	}
	e = cc
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	cd = m.G18
	if 1 < uint32(aW) {
		e = cd
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
au:
	if aW == 0 {
		goto b
	}
	ce = m.G18
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = ce
	goto a
A:
	ct = m.G17
	cu = m.G18
	if aX < 0 {
		goto av
	}
	a0 = ct
aw:
	e = a0
	goto a
ar:
	cj = m.G31
	if x != cj {
		goto ax
	}
	if d == c {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G31
	if aY != ck {
		goto ay
	}
	cl = Fn3627(m, d, c)
	a = m.M
	e = cl
	goto a
ax:
	co = m.G32
	if x != co {
		goto c
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G32
	if aZ != cp {
		goto az
	}
	cq = Fn3629(m, d, c)
	a = m.M
	e = cq
	goto a
ay:
	cm = m.G32
	if aY != cm {
		goto c
	}
	cn = Fn3628(m, d, c)
	a = m.M
	e = cn
	goto a
az:
	cr = m.G31
	if aZ != cr {
		goto c
	}
	cs = Fn3630(m, d, c)
	a = m.M
	e = cs
	goto a
av:
	a0 = cu
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn3636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, D, ai, L, aj, N, ak, O, bn, bo, P, al, Q int32
	var am, E, bp, bq, br, R, bs, bt, an, S, T, ao, bu, ap, aq, U int32
	var q, r, bv, bw, bx, by, ar, as, k, f, bz, V, bA, w, at, au int32
	var bB, bC, bD, av, l, W, aw, ax, ay, bE, az, bF, aA, bG, bH, n int32
	var X, bI, aB, bJ, aC, bK, bL, s, aD, aE, aF, aG, bM, F, aH, bN int32
	var aI, bO, aJ, bP, bQ, d, G, bR, aK, bS, aL, bT, bU, c, x, bV int32
	var aM, bW, bX, bY, Y, bZ, b0, b1, aN, b2, b3, b4, aO, b5, y, Z int32
	var aP, aa, aQ, b6, aR, aS, aT, z, aU, ab, ac, ad, b7, b8, ae, aV int32
	var b9, af, ca, cb, cc, aW, cd, ce, cf, cg, ch, aX, ci, cj, aY, ck int32
	var cl, cm, cn, co, aZ, cp, cq, cr, cs, ct, cu, a0, cv, cw, cx, a1 int32
	var A, a2, a3, cy, cz, t, a4, e, a5, a6, a7, a8, a9, g, h, i int32
	var ba, ag, bb, o, p, bc, bd, j, H, be, bf, B, I, cA, cB, cC int32
	var J, bg, bh, K, bi, bj, bk, C int32
	var cD int64
	var cE, cF, u, v float64
	_, _ = br, cC
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bm
	cD = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cD
	if l3 == 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
		goto p
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 94105
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 27635
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124861, b)
	a = m.M
g:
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
	Fn3457(m, bk+94088, 241, bk+4472)
	a = m.M
	C = 0
h:
	m.G0 = b + 80
	return C
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 94105
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 27635
	cA = m.G15
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	cC = m.Env.PyErr_Format(m, cB, I+124861, b+32)
	a = m.M
	goto f
E:
	B = q + 2
	goto e
F:
	B = q + 3
	goto e
i:
	as = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[50])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[51])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if w == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		l = w
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = at + 1
	l = w
r:
	W = 242
	aw = m.Env.PyObject_IsInstance(m, k, l)
	a = m.M
	if aw != -1 {
		goto H
	}
	g = l
	h = 0
	i = W
d:
	Fn3438(m, g)
	a = m.M
	Fn3438(m, h)
	a = m.M
	ba = m.G1
	Fn3457(m, ba+94088, i, ba+4472)
	a = m.M
	ag = 0
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if bb == ag {
		j = ag
		goto j
	}
	o = bb
	p = ag
k:
	bc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bc {
		j = p
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bd
	if bd != 0 {
		j = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = p
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		C = j
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < be {
		C = j
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bf
	if bf != 0 {
		C = j
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	C = j
	goto h
s:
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
		goto i
	}
	q = U
	r = b + 72 + U<<2
K:
	bv = *(*int32)(unsafe.Add(a, uint32(r)))
	if bv == 0 {
		B = q
		goto e
	}
	bw = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bw != 0 {
		goto L
	}
	B = q + 1
	goto e
B:
	R = 0
	bs = m.G1
	bt = Fn3584(m, l3, ai, b+56, R, b+72, l2, D, bs+94105, R)
	a = m.M
	if bt < R {
		goto f
	}
	goto s
p:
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
	goto i
q:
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
	bo = Fn3584(m, l3, ai, b+56, O, b+72, l2, D, bn+94105, O)
	a = m.M
	if bo < O {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto q
L:
	bx = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if by == 0 {
		goto F
	}
	ar = q + 4
	if ar != 2 {
		q = ar
		r = r + 16
		goto K
	}
	goto i
t:
	a9 = 0
	g = a9
	h = a9
	i = 242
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
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Q:
	av = Fn3476(m, V)
	a = m.M
	if av == 0 {
		goto t
	}
	l = av
	goto r
H:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	if aw == 0 {
		goto v
	}
	bE = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[52])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aA == 0 {
		goto R
	}
	bG = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, f, az)
	a = m.M
	n = bG
S:
	X = 0
	if n != 0 {
		goto T
	}
	g = X
	h = 0
	i = W
	goto d
U:
	bN = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[53])))
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aJ == 0 {
		goto V
	}
	bP = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, f, aI)
	a = m.M
	d = bP
W:
	G = 244
	if d != 0 {
		goto X
	}
	g = X
	h = 0
	i = G
	goto d
v:
	bM = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[54])))
	aH = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aH + 1
Y:
	if f != 0 {
		o = f
		p = F
		goto k
	}
	j = F
	goto j
R:
	bH = m.Env.PyObject_GetAttr(m, f, az)
	a = m.M
	n = bH
	goto S
T:
	bI = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[52])))
	bJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aC == 0 {
		goto Z
	}
	bK = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, k, aB)
	a = m.M
	s = bK
aa:
	if s != 0 {
		goto ab
	}
	g = n
	h = 0
	i = W
	goto d
Z:
	bL = m.Env.PyObject_GetAttr(m, k, aB)
	a = m.M
	s = bL
	goto aa
ab:
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aF {
		goto x
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aG
	if aG != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	if n == s {
		goto U
	}
	goto v
V:
	bQ = m.Env.PyObject_GetAttr(m, f, aI)
	a = m.M
	d = bQ
	goto W
X:
	bR = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[53])))
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aL == 0 {
		goto ac
	}
	bT = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, k, aK)
	a = m.M
	c = bT
ad:
	if c == 0 {
		g = X
		h = d
		i = G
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
	cE = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cF = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bX = m.G18
	if base.F64_gt(cF, cE) == 0 {
		goto b
	}
	e = bX
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		o = f
		p = e
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		o = f
		p = e
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	o = f
	p = e
	goto k
ac:
	bU = m.Env.PyObject_GetAttr(m, k, aK)
	a = m.M
	c = bU
	goto ad
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		e = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = a4 + 1
	e = t
	goto a
l:
	cz = m.G17
	t = cz
	goto n
z:
	cy = m.G18
	if 0 < a3 {
		t = cy
		goto n
	}
	goto l
o:
	if A == 0 {
		goto l
	}
	if y&2 != 0 {
		goto ag
	}
	a2 = A
ah:
	a3 = a2
	goto z
c:
	a1 = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if a1 != 0 {
		e = a1
		goto a
	}
	g = c
	h = d
	i = G
	goto d
b:
	cx = m.G17
	e = cx
	goto a
ae:
	b4 = m.G26
	if x != b4 {
		goto ai
	}
	if d == c {
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b5 = m.G26
	if aO != b5 {
		goto aj
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != Z {
		goto ak
	}
	z = int32(uint32(y) >> 3)
al:
	if z == 0 {
		goto l
	}
	if z == 1 {
		goto am
	}
	aU = z<<2 + 8
	ab = d + aU
	ac = z
	ad = c + aU
an:
	b7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	b8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = b7 - b8
	if uint32(ac) < 2 {
		A = ae
		goto o
	}
	aV = -4
	if ae == 0 {
		ab = ab + aV
		ac = ac + -1
		ad = ad + aV
		goto an
	}
	A = ae
	goto o
af:
	bY = m.G26
	if aM != bY {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(Y) {
		goto ao
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b0 = m.G18
	if base.F64_gt(u, base.F64_convert_i32_s(bZ*(1-Y&3))) == 0 {
		goto b
	}
	e = b0
	goto a
ao:
	if uint64(base.I64_reinterpret_f64(u)<<1) < 18437736874454810624 {
		goto ap
	}
	b1 = m.G18
	if base.F64_gt(u, float64(0)) == 0 {
		goto b
	}
	e = b1
	goto a
ap:
	aN = Y & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto aq
	}
	b2 = m.G18
	if 1 < uint32(aN) {
		e = b2
		goto a
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
aq:
	if aN == 0 {
		goto b
	}
	b3 = m.G18
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = b3
	goto a
am:
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = cv - cw
	goto o
ai:
	cf = m.G27
	if x != cf {
		goto ar
	}
	if d == c {
		goto b
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ch = m.G27
	if cg != ch {
		goto c
	}
	aX = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aX != -1 {
		goto A
	}
	ci = m.Env.PyErr_Occurred(m)
	a = m.M
	if ci == 0 {
		goto A
	}
	g = c
	h = d
	i = G
	goto d
aj:
	b9 = m.G10
	if aO != b9 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(af) {
		goto as
	}
	ca = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cb = m.G18
	if base.F64_lt(v, base.F64_convert_i32_s(ca*(1-af&3))) == 0 {
		goto b
	}
	e = cb
	goto a
ak:
	aP = 3
	aa = y & aP
	aQ = Z & aP
	if uint32(aQ) < uint32(aa) {
		goto l
	}
	b6 = m.G18
	if uint32(aa) < uint32(aQ) {
		t = b6
		goto n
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
	cc = m.G18
	if base.F64_lt(v, float64(0)) == 0 {
		goto b
	}
	e = cc
	goto a
at:
	aW = af & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto au
	}
	if 1 < uint32(aW) {
		goto b
	}
	cd = m.G18
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		e = cd
		goto a
	}
	goto c
au:
	ce = m.G18
	if aW == 0 {
		e = ce
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
A:
	ct = m.G17
	cu = m.G18
	if 0 < aX {
		goto av
	}
	a0 = ct
aw:
	e = a0
	goto a
ar:
	cj = m.G31
	if x != cj {
		goto ax
	}
	if d == c {
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ck = m.G31
	if aY != ck {
		goto ay
	}
	cl = Fn3637(m, d, c)
	a = m.M
	e = cl
	goto a
ax:
	co = m.G32
	if x != co {
		goto c
	}
	if d == c {
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cp = m.G32
	if aZ != cp {
		goto az
	}
	cq = Fn3639(m, d, c)
	a = m.M
	e = cq
	goto a
ay:
	cm = m.G32
	if aY != cm {
		goto c
	}
	cn = Fn3638(m, d, c)
	a = m.M
	e = cn
	goto a
az:
	cr = m.G31
	if aZ != cr {
		goto c
	}
	cs = Fn3640(m, d, c)
	a = m.M
	e = cs
	goto a
av:
	a0 = cu
	goto aw
ag:
	a2 = 0 - A
	goto ah
}
func Fn4070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, am, bI, y, an, P, ao, Q, ap, R, bJ, bK, S, aq, T int32
	var ar, z, bL, bM, bN, U, bO, bP, as, V, W, at, bQ, au, av, X int32
	var l, n, bR, bS, bT, bU, aw, bV, A, ax, o, bW, Y, i, bX, ay int32
	var Z, az, aa, aA, bY, B, c, d, aB, aC, bZ, ab, b0, r, aD, aE int32
	var b1, b2, b3, aF, f, b4, b5, s, t, aG, aH, ac, ad, aI, aJ, g int32
	var j, C, D, aK, b6, aL, aM, aN, aO, u, v, b7, b8, aP, p, aQ int32
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, a2, a3, G int32
	var a4, a5, a6, b9, k, h, ca, a7, cb, cc, cd, ce, cf, ae, a8, af int32
	var a9, cg, ba, ag, bb, ch, ci, ah, ai, q, bc, aj, bd, be, ak, bf int32
	var bg, al, bh, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs int32
	var bt, bu, bv, bw, bx, e, J, by, bz, K, bA, bB, w, L, cj, ck int32
	var cl, N, bC, bD, O, bE, bF, bG, x int32
	var cm int64
	_, _ = bN, cl
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	if l3 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto x
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto y
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87418
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+124861, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	bG = m.G1
	Fn3936(m, bG+87390, 203, bG+2454)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 87418
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+124861, b+32)
	a = m.M
	goto d
K:
	w = l + 2
	goto c
L:
	w = l + 3
	goto c
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Y = bW
M:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == 0 {
		goto N
	}
	bX = m.G5
	if i != bX {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay != 0 {
		Y = ay
		goto M
	}
	Z = 0
	B = Z
	c = Z
	d = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
Q:
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ab, b0)
	a = m.M
	if r == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	f = r
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G12
	if b4 == b5 {
		goto S
	}
	g = 0
	j = f
	C = b + 76
	D = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aK = 0
	b6 = Fn3935(m, j, C, D, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[59])))
	aP = 0
	p = m.Env.PyObject_VectorcallMethod(m, b8, b+72, int32(-2147483645), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if v == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if p == aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	if E == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		x = e
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		x = e
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		x = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = e
	goto f
C:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 64 + l2<<2
	at = as
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ == 0 {
		w = V
		goto c
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto V
	}
	X = au
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 64 + X<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR == 0 {
		w = l
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bS != 0 {
		goto X
	}
	w = l + 1
	goto c
H:
	U = 0
	bO = m.G1
	bP = Fn4020(m, l3, an, b+72, U, b+64, l2, y, bO+87418, U)
	a = m.M
	if bP < U {
		goto d
	}
	goto C
x:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = 0
	bJ = m.G1
	bK = Fn4020(m, l3, an, b+72, R, b+64, l2, y, bJ+87418, R)
	a = m.M
	if bK < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bU == 0 {
		goto L
	}
	aw = l + 4
	if aw != 2 {
		l = aw
		n = n + 16
		goto W
	}
	goto g
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ad:
	bY = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	B = i
	c = aa
	d = bY
	goto P
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	b9 = m.G15
	if a6 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b9)))
	if k == h {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	if a7&67108864 == 0 {
		goto ae
	}
	cb = Fn4071(m, k, h)
	a = m.M
	ah = cb
D:
	if ah == 0 {
		goto h
	}
r:
	ai = m.G1
	Fn3936(m, ai+87390, 205, ai+2454)
	a = m.M
	Fn4045(m, o, b+92, b+84, b+88)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bc + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	if H == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		e = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		e = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto a
R:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aE, b2)
	a = m.M
	if b3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn3943(m, ab)
	a = m.M
	if aF == 0 {
		goto b
	}
	f = aF
	goto z
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
ai:
	ac = 2
	ad = b + 72
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	j = s
	C = ad
	D = ac
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	if I == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bx = m.G1
	Fn3936(m, bx+87390, 205, bx+2454)
	a = m.M
	e = 0
	goto a
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto i
	}
	if -1 < a7 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if ce&1073741824 == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cf&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if ae == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if a8 < 1 {
		goto h
	}
	af = ae + 16
	a9 = a8
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg == h {
		goto r
	}
	ba = a9 + -1
	if ba == 0 {
		goto h
	}
	af = af + 4
	a9 = ba
	goto ak
i:
	ci = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	ah = ci
	goto D
aj:
	ag = k
al:
	if ag == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bb != h {
		ag = bb
		goto al
	}
	goto r
am:
	ch = m.G24
	ah = base.B2i32(h == ch)
	goto D
}
func Fn4072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bH, b, am, bI, y, an, P, ao, Q, ap, R, bJ, bK, S, aq, T int32
	var ar, z, bL, bM, bN, U, bO, bP, as, V, W, at, bQ, au, av, X int32
	var l, n, bR, bS, bT, bU, aw, bV, A, ax, o, bW, Y, i, bX, ay int32
	var Z, az, aa, aA, bY, B, c, d, aB, aC, bZ, ab, b0, r, aD, aE int32
	var b1, b2, b3, aF, f, b4, b5, s, t, aG, aH, ac, ad, aI, aJ, g int32
	var j, C, D, aK, b6, aL, aM, aN, aO, u, v, b7, b8, aP, p, aQ int32
	var aR, aS, aT, aU, aV, E, aW, aX, aY, aZ, a0, a1, F, a2, a3, G int32
	var a4, a5, a6, b9, k, h, ca, a7, cb, cc, cd, ce, cf, ae, a8, af int32
	var a9, cg, ba, ag, bb, ch, ci, ah, ai, q, bc, aj, bd, be, ak, bf int32
	var bg, al, bh, bi, bj, H, bk, bl, bm, bn, bo, bp, bq, I, br, bs int32
	var bt, bu, bv, bw, bx, e, J, by, bz, K, bA, bB, w, L, cj, ck int32
	var cl, N, bC, bD, O, bE, bF, bG, x int32
	var cm int64
	_, _ = bN, cl
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	am = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	cm = *(*int64)(unsafe.Add(a, uint32(am)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cm
	if l3 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto x
	}
	an = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto y
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 87320
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 27635
	bL = m.G15
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, z+124861, b)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	bG = m.G1
	Fn3936(m, bG+87292, 209, bG+2454)
	a = m.M
	x = 0
f:
	m.G0 = b + 96
	return x
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bC {
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bD
	if bD != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 87320
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 27635
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_Format(m, ck, L+124861, b+32)
	a = m.M
	goto d
K:
	w = l + 2
	goto c
L:
	w = l + 3
	goto c
g:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bW = *(*int32)(unsafe.Add(a, uint32(o)+92))
	Y = bW
M:
	i = *(*int32)(unsafe.Add(a, uint32(Y)))
	if i == 0 {
		goto N
	}
	bX = m.G5
	if i != bX {
		goto O
	}
N:
	ay = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if ay != 0 {
		Y = ay
		goto M
	}
	Z = 0
	B = Z
	c = Z
	d = Z
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	aB = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aB {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aB + 1
Q:
	aC = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	ab = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	b0 = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, ab, b0)
	a = m.M
	if r == 0 {
		goto R
	}
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		f = r
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aD + 1
	f = r
z:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G12
	if b4 == b5 {
		goto S
	}
	g = 0
	j = f
	C = b + 76
	D = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	aK = 0
	b6 = Fn3935(m, j, C, D, aK)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b6
	if g == aK {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bV
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[59])))
	aP = 0
	p = m.Env.PyObject_VectorcallMethod(m, b8, b+72, int32(-2147483645), aP)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if v == aP {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aU
	if p == aU {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(o)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = B
	if E == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if c == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if d == 0 {
		e = p
		goto a
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		e = p
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		e = p
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = p
a:
	J = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if J == 0 {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < by {
		goto p
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bz
	if bz != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
p:
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if K == 0 {
		x = e
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bA {
		x = e
		goto f
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	if bB != 0 {
		x = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	x = e
	goto f
C:
	as = (2 - l2) & 3
	if as == 0 {
		X = l2
		goto U
	}
	V = l2
	W = b + 64 + l2<<2
	at = as
V:
	bQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if bQ == 0 {
		w = V
		goto c
	}
	au = V + 1
	av = at + -1
	if av != 0 {
		V = au
		W = W + 4
		at = av
		goto V
	}
	X = au
U:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = X
	n = b + 64 + X<<2
W:
	bR = *(*int32)(unsafe.Add(a, uint32(n)))
	if bR == 0 {
		w = l
		goto c
	}
	bS = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bS != 0 {
		goto X
	}
	w = l + 1
	goto c
H:
	U = 0
	bO = m.G1
	bP = Fn4020(m, l3, an, b+72, U, b+64, l2, y, bO+87320, U)
	a = m.M
	if bP < U {
		goto d
	}
	goto C
x:
	if l2 != 2 {
		goto J
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ar + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto g
y:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	R = 0
	bJ = m.G1
	bK = Fn4020(m, l3, an, b+72, R, b+64, l2, y, bJ+87320, R)
	a = m.M
	if bK < R {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto y
X:
	bT = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bT == 0 {
		goto K
	}
	bU = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bU == 0 {
		goto L
	}
	aw = l + 4
	if aw != 2 {
		l = aw
		n = n + 16
		goto W
	}
	goto g
O:
	az = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = az + 1
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aA + 1
ad:
	bY = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	B = i
	c = aa
	d = bY
	goto P
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto q
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
q:
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+88))
	b9 = m.G15
	if a6 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	h = *(*int32)(unsafe.Add(a, uint32(b9)))
	if k == h {
		goto r
	}
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+84))
	if a7&67108864 == 0 {
		goto ae
	}
	cb = Fn4071(m, k, h)
	a = m.M
	ah = cb
D:
	if ah == 0 {
		goto h
	}
r:
	ai = m.G1
	Fn3936(m, ai+87292, 211, ai+2454)
	a = m.M
	Fn4045(m, o, b+92, b+84, b+88)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[60])))
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bc + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bd = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < bd {
		goto E
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = be
	if be != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
E:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bf = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < bf {
		goto F
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(ak))) = bg
	if bg != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, ak)
	a = m.M
F:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bh = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bh {
		goto G
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(al))) = bi
	if bi != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, al)
	a = m.M
G:
	bj = *(*int32)(unsafe.Add(a, uint32(o)+92))
	H = *(*int32)(unsafe.Add(a, uint32(bj)))
	*(*int32)(unsafe.Add(a, uint32(bj))) = B
	if H == 0 {
		goto s
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto s
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
s:
	if c == 0 {
		goto t
	}
	bm = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bm {
		goto t
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bn
	if bn != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if d == 0 {
		e = q
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bo {
		e = q
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bp
	if bp != 0 {
		e = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = q
	goto a
R:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto ag
	}
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aE, b2)
	a = m.M
	if b3 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aF = Fn3943(m, ab)
	a = m.M
	if aF == 0 {
		goto b
	}
	f = aF
	goto z
S:
	s = *(*int32)(unsafe.Add(a, uint32(f)+8))
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aH + 1
ai:
	ac = 2
	ad = b + 72
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		g = t
		j = s
		C = ad
		D = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = t
	j = s
	C = ad
	D = ac
	goto k
T:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a2 {
		goto b
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a3
	if a3 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
h:
	bq = *(*int32)(unsafe.Add(a, uint32(o)+92))
	I = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = B
	if I == 0 {
		goto u
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto u
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
u:
	if c == 0 {
		goto v
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto v
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if d == 0 {
		goto w
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bv {
		goto w
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bw
	if bw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	bx = m.G1
	Fn3936(m, bx+87292, 211, bx+2454)
	a = m.M
	e = 0
	goto a
ae:
	cc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+84))
	if -1 < cd {
		goto i
	}
	if -1 < a7 {
		goto i
	}
	ce = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if ce&1073741824 == 0 {
		goto i
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if cf&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)+172))
	if ae == 0 {
		goto aj
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if a8 < 1 {
		goto h
	}
	af = ae + 16
	a9 = a8
ak:
	cg = *(*int32)(unsafe.Add(a, uint32(af)))
	if cg == h {
		goto r
	}
	ba = a9 + -1
	if ba == 0 {
		goto h
	}
	af = af + 4
	a9 = ba
	goto ak
i:
	ci = m.Env.PyErr_GivenExceptionMatches(m, k, h)
	a = m.M
	ah = ci
	goto D
aj:
	ag = k
al:
	if ag == 0 {
		goto am
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if bb != h {
		ag = bb
		goto al
	}
	goto r
am:
	ch = m.G24
	ah = base.B2i32(h == ch)
	goto D
}
func Fn4984(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 70107
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L + 4681
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L + 125320
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, L+124861, d)
	a = m.M
b:
	bj = m.G1
	Fn4890(m, bj+70075, 208, bj+2233)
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
	Fn4890(m, bc+70075, O, bc+2233)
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
	Fn4890(m, aa+70075, 209, aa+2233)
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
	bn = Fn4968(m, l3, l1+l2<<2, d+64, S, d+76, l2, Q, bm+70107, S)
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
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = J + 70107
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = J + 125320
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, J+124861, d+32)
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
	Fn4890(m, be+70075, g, be+2233)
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
	ag = Fn4892(m, U)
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
	aV = Fn4892(m, W)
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
	cI = m.Env.Py_EnterRecursiveCall(m, cH+12782)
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
	m.Env.PyErr_SetString(m, cM, cK+51519)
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
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bQ, b, aq, bR, J, ar, aa, as, ab, at, bS, bT, ac, au, ad, av int32
	var K, bU, bV, bW, bX, bY, aw, ae, af, ax, bZ, ay, az, ag, t, u int32
	var b0, b1, b2, b3, aA, aB, l, L, b4, ah, b5, A, aC, aD, b6, b7 int32
	var b8, aE, i, b9, ca, ai, aj, aF, aG, aH, aI, v, aJ, B, aK, C int32
	var aL, aM, aN, aO, aP, ak, cb, cc, e, aQ, aR, aS, cd, ce, aT, aU int32
	var aV, aW, aX, N, cf, aY, cg, al, O, P, Q, aZ, R, c, D, f int32
	var n, ch, ci, a0, cj, am, a1, an, a2, ao, a3, ap, a4, a5, ck, cl int32
	var cm, a6, a7, cn, a8, co, a9, cp, cq, g, ba, bb, bc, bd, cr, cs int32
	var ct, cu, w, be, bf, d, bg, bh, bi, cv, bj, cw, bk, cx, cy, o int32
	var bl, bm, bn, cz, bo, cA, bp, cB, cC, h, bq, br, bs, bt, cD, cE int32
	var cF, cG, x, bu, bv, bw, bx, by, bz, S, E, T, U, bA, bB, p int32
	var q, r, bC, bD, j, k, bE, F, G, y, z, bF, bG, s, V, bH int32
	var bI, W, bJ, bK, H, X, cH, cI, cJ, Y, bL, bM, Z, bN, bO, bP int32
	var I int32
	var cK int64
	_, _ = bW, cJ
	bQ = m.G0
	b = bQ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	aq = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bR
	cK = *(*int64)(unsafe.Add(a, uint32(aq)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cK
	if l3 == 0 {
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto c
	}
	if J == 0 {
		goto r
	}
	ar = l1 + l2<<2
	switch l2 {
	case 0:
		goto L
	case 1:
		goto s
	case 2:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 16152
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 27635
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, K+124861, b)
	a = m.M
d:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Z == 0 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bN {
		goto i
	}
	bO = bN + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bO
	if bO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
i:
	bP = m.G1
	Fn5020(m, bP+16121, 392, bP+1555)
	a = m.M
	I = 0
e:
	m.G0 = b + 80
	return I
c:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Y == 0 {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bL {
		goto d
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = bM
	if bM != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = H
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = X + 16152
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = X + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = X + 27635
	cH = m.G15
	cI = *(*int32)(unsafe.Add(a, uint32(cH)))
	cJ = m.Env.PyErr_Format(m, cI, X+124861, b+32)
	a = m.M
	goto c
O:
	H = t + 2
	goto b
P:
	H = t + 3
	goto b
f:
	aB = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b)+76))
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[77])))
	ah = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[78])))
	b5 = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b4, ah, b5)
	a = m.M
	if A == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		i = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aC + 1
	i = A
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ca = m.G12
	if b9 == ca {
		goto R
	}
	v = 0
	aJ = -2147483647
	B = i
	aK = b + 60
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = v
	C = Fn5014(m, B, aK, aJ)
	a = m.M
	if v == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
u:
	aP = 407
	ak = 0
	if C == ak {
		j = ak
		k = aP
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	e = Fn5014(m, cc, b+60, -2147483647)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto v
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
v:
	if e == 0 {
		j = ak
		k = aP
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G14
	if aS == cd {
		goto T
	}
	ce = m.G13
	if aS != ce {
		goto U
	}
T:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if aT <= 1073741823 {
		goto V
	}
	R = 0
	c = e
	D = 0
k:
	f = 0
	n = R
W:
	if D != 0 {
		goto X
	}
	ch = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ci = m.G14
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ch != ci {
		goto Y
	}
	if a0 <= n {
		goto g
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(cj+n<<2)))
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	if a1 < 1073741824 {
		ao = am
		a3 = a1
		goto w
	}
	ap = am
x:
	d = ap
	bg = n + 1
Z:
	if f == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	cv = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[80])))
	cw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(cw)+72))
	if bk == 0 {
		goto aa
	}
	cx = m.T0[bk].(func(*base.Module, int32, int32) int32)(m, d, bj)
	a = m.M
	o = cx
ab:
	if o != 0 {
		goto ac
	}
	p = d
	q = c
	r = 408
h:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bC {
		j = p
		k = r
		goto a
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bD
	if bD != 0 {
		j = p
		k = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = p
	k = r
a:
	bE = m.G1
	Fn5020(m, bE+16121, k, bE+1555)
	a = m.M
	F = j
	G = 0
m:
	if F == 0 {
		s = G
		goto n
	}
	y = F
	z = G
o:
	bF = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bF {
		s = z
		goto n
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bG
	if bG != 0 {
		s = z
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = z
n:
	V = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if V == 0 {
		goto p
	}
	bH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bH {
		goto p
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bI
	if bI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
p:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if W == 0 {
		I = s
		goto e
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < bJ {
		I = s
		goto e
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = bK
	if bK != 0 {
		I = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	I = s
	goto e
y:
	aw = (2 - l2) & 3
	if aw == 0 {
		ag = l2
		goto ad
	}
	ae = l2
	af = b + 72 + l2<<2
	ax = aw
ae:
	bZ = *(*int32)(unsafe.Add(a, uint32(af)))
	if bZ == 0 {
		H = ae
		goto b
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ae = ay
		af = af + 4
		ax = az
		goto ae
	}
	ag = ay
ad:
	if uint32(l2+1) < 3 {
		goto f
	}
	t = ag
	u = b + 72 + ag<<2
af:
	b0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if b0 == 0 {
		H = t
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if b1 != 0 {
		goto ag
	}
	H = t + 1
	goto b
L:
	bX = m.G1
	bY = Fn5123(m, l3, ar, b+56, b+72, l2, J, bX+16152)
	a = m.M
	if bY < 0 {
		goto c
	}
	goto y
r:
	if l2 != 2 {
		goto N
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	goto f
s:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	bS = m.G1
	bT = Fn5123(m, l3, ar, b+56, b+72, l2, J, bS+16152)
	a = m.M
	if bT < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto y
M:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aa
	goto s
ag:
	b2 = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if b2 == 0 {
		goto O
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(u+12)))
	if b3 == 0 {
		goto P
	}
	aA = t + 4
	if aA != 2 {
		t = aA
		u = u + 16
		goto af
	}
	goto f
z:
	j = 0
	k = 407
	goto a
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto al
	}
	b6 = m.G22
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aD, b7)
	a = m.M
	if b8 == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aE = Fn5023(m, ah)
	a = m.M
	if aE == 0 {
		goto z
	}
	i = aE
	goto t
R:
	ai = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aj))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	v = aj
	aJ = 2
	B = ai
	aK = b + 56
	goto S
q:
	bA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bA {
		goto B
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bB
	if bB != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
B:
	if T == 0 {
		j = S
		k = U
		goto a
	}
	p = S
	q = T
	r = U
	goto h
C:
	if 1073741823 < al {
		R = O
		c = P
		D = Q
		goto k
	}
	aZ = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		R = O
		c = P
		D = Q
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	R = O
	c = P
	D = Q
	goto k
U:
	aW = 0
	aX = 407
	N = m.Env.PyObject_GetIter(m, e)
	a = m.M
	if N != 0 {
		goto ao
	}
	S = aW
	E = e
	T = 0
	U = aX
	goto q
V:
	aU = aT + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	aV = 0
	al = aU
	O = aV
	P = e
	Q = aV
	goto C
ao:
	cf = *(*int32)(unsafe.Add(a, uint32(N)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(cf)+112))
	if aY == 0 {
		S = aW
		E = e
		T = N
		U = aX
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(e)))
	al = cg
	O = -1
	P = N
	Q = aY
	goto C
D:
	S = d
	E = by
	T = c
	U = bz
	goto q
ap:
	cz = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[80])))
	cA = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bp = *(*int32)(unsafe.Add(a, uint32(cA)+72))
	if bp == 0 {
		goto aq
	}
	cB = m.T0[bp].(func(*base.Module, int32, int32) int32)(m, d, bo)
	a = m.M
	h = cB
ar:
	if h != 0 {
		goto as
	}
	p = d
	q = c
	r = 409
	goto h
g:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto E
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	cn = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cn)+uint32(_consts[80])))
	co = *(*int32)(unsafe.Add(a, uint32(L)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(co)+72))
	if a9 == 0 {
		goto at
	}
	cp = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, L, a8)
	a = m.M
	g = cp
au:
	if g != 0 {
		goto av
	}
	j = f
	k = 410
	goto a
X:
	a4 = m.T0[D].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if a4 != 0 {
		d = a4
		bg = n
		goto Z
	}
	a5 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a5 == 0 {
		goto g
	}
	ck = m.G25
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = Fn5044(m, a5, cl)
	a = m.M
	if cm != 0 {
		goto aw
	}
	p = f
	q = c
	r = 407
	goto h
w:
	*(*int32)(unsafe.Add(a, uint32(ao))) = a3 + 1
	ap = ao
	goto x
Y:
	if a0 <= n {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(c+16+n<<2)))
	a2 = *(*int32)(unsafe.Add(a, uint32(an)))
	if 1073741823 < a2 {
		ap = an
		goto x
	}
	ao = an
	a3 = a2
	goto w
aw:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
at:
	cq = m.Env.PyObject_GetAttr(m, L, a8)
	a = m.M
	g = cq
	goto au
av:
	ba = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+52))
	bc = *(*int32)(unsafe.Add(a, uint32(ba)+56))
	if bc == 0 {
		goto F
	}
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if bd == 0 {
		goto F
	}
	cr = m.T0[bd].(func(*base.Module, int32, int32) int32)(m, g, l)
	a = m.M
	w = cr
G:
	if w != 0 {
		goto ax
	}
	p = f
	q = g
	r = 410
	goto h
F:
	if bb == 0 {
		goto ay
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	if cs != 0 {
		ct = Fn5024(m, g, l)
		a = m.M
		w = ct
		goto G
	}
ay:
	cu = Fn5025(m, g, l)
	a = m.M
	w = cu
	goto G
ax:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		F = f
		G = w
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		F = f
		G = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	F = f
	G = w
	goto m
aa:
	cy = m.Env.PyObject_GetAttr(m, d, bj)
	a = m.M
	o = cy
	goto ab
ac:
	bl = m.Env.PySequence_Contains(m, o, l)
	a = m.M
	if !(0 <= bl) {
		by = o
		bz = 408
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bm {
		goto H
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bn
	if bn != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
H:
	if bl != 1 {
		f = d
		n = bg
		goto W
	}
	goto ap
aq:
	cC = m.Env.PyObject_GetAttr(m, d, bo)
	a = m.M
	h = cC
	goto ar
as:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+4))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+56))
	if bs == 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto I
	}
	cD = m.T0[bt].(func(*base.Module, int32, int32) int32)(m, h, l)
	a = m.M
	x = cD
J:
	if x != 0 {
		goto az
	}
	by = h
	bz = 409
	goto D
I:
	if br == 0 {
		goto aA
	}
	cE = *(*int32)(unsafe.Add(a, uint32(br)+12))
	if cE != 0 {
		cF = Fn5024(m, h, l)
		a = m.M
		x = cF
		goto J
	}
aA:
	cG = Fn5025(m, h, l)
	a = m.M
	x = cG
	goto J
az:
	bu = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bu {
		goto K
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bv
	if bv != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
K:
	bw = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(bw <= 1073741823) {
		y = d
		z = x
		goto o
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bx
	if bx != 0 {
		y = d
		z = x
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	y = d
	z = x
	goto o
}
func Fn6151(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aP, b, N, aQ, q, O, B, P, C, Q, aR, aS, D, R, E, S int32
	var r, aT, aU, aV, aW, aX, T, F, G, U, aY, V, W, H, i, j int32
	var aZ, a0, a1, a2, X, I, s, Y, a3, a4, Z, a5, a6, a7, g, a8 int32
	var aa, a9, ab, ba, bb, f, ac, bc, t, ad, ae, bd, J, be, l, af int32
	var ag, bf, bg, bh, ah, ai, aj, ak, c, bi, al, bj, am, bk, bl, d int32
	var u, an, bm, bn, K, L, ao, ap, aq, ar, as, k, n, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, e, aD, v, aE, aF, h, w, aG, aH int32
	var x, aI, aJ, o, y, bo, bp, bq, z, aK, aL, A, aM, aN, aO, p int32
	var br int64
	_, _ = aV, bq
	aP = m.G0
	b = aP - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ
	br = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = br
	if l3 == 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto k
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto l
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 84212
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aT = m.G15
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = m.Env.PyErr_Format(m, aU, r+124861, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn5700(m, aO+84163, 2905, aO+3818)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 84212
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27635
	bo = m.G15
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, y+124861, b+32)
	a = m.M
	goto c
x:
	o = i + 2
	goto b
y:
	o = i + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a3 = m.G16
	a4 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[83])))
	if Y == a3 {
		goto z
	}
	a5 = m.G35
	if Y != a5 {
		goto A
	}
z:
	a6 = Fn5686(m, s, Z)
	a = m.M
	g = a6
B:
	if g == 0 {
		goto C
	}
	a8 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[84])))
	a9 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if ab == 0 {
		goto D
	}
	ba = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, I, aa)
	a = m.M
	f = ba
E:
	ac = 2911
	if f == 0 {
		e = ac
		goto a
	}
	bc = m.Env.PyObject_SetItem(m, f, g, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if bc < 0 {
		goto F
	}
	if 1073741823 < t {
		goto m
	}
	ad = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ae = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[85])))
	J = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	be = *(*int32)(unsafe.Add(a, uint32(J)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bd, J, be)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		c = l
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	c = l
n:
	bi = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[87])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if am == 0 {
		goto H
	}
	bk = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bk
I:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto J
	}
	if 1073741823 < u {
		goto o
	}
	an = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto K
	}
	as = b + 60
	k = 0
	n = d
	at = -2147483647
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	au = Fn5687(m, n, as, at)
	a = m.M
	if k == 0 {
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < av {
		goto h
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aw
	if aw != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if au != 0 {
		v = au
		goto M
	}
	e = 2912
a:
	aD = m.G1
	Fn5700(m, aD+84163, e, aD+3818)
	a = m.M
	v = 0
M:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		h = v
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		h = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		p = h
		goto e
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		p = h
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		p = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = h
	goto e
q:
	T = (2 - l2) & 3
	if T == 0 {
		H = l2
		goto N
	}
	F = l2
	G = b + 72 + l2<<2
	U = T
O:
	aY = *(*int32)(unsafe.Add(a, uint32(G)))
	if aY == 0 {
		o = F
		goto b
	}
	V = F + 1
	W = U + -1
	if W != 0 {
		F = V
		G = G + 4
		U = W
		goto O
	}
	H = V
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = H
	j = b + 72 + H<<2
P:
	aZ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aZ == 0 {
		o = i
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a0 != 0 {
		goto Q
	}
	o = i + 1
	goto b
u:
	aW = m.G1
	aX = Fn5903(m, l3, O, b+56, b+72, l2, q, aW+84212)
	a = m.M
	if aX < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto w
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aR = m.G1
	aS = Fn5903(m, l3, O, b+56, b+72, l2, q, aR+84212)
	a = m.M
	if aS < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
v:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
Q:
	a1 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a1 == 0 {
		goto x
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a2 == 0 {
		goto y
	}
	X = i + 4
	if X != 2 {
		i = X
		j = j + 16
		goto P
	}
	goto f
A:
	a7 = m.Env.PyObject_GetItem(m, s, Z)
	a = m.M
	g = a7
	goto B
r:
	m.Env.X_Py_Dealloc(m, aB)
	a = m.M
	e = aC
	goto a
C:
	ak = m.G1
	Fn5700(m, ak+84163, 2910, ak+3818)
	a = m.M
	h = 0
	goto i
D:
	bb = m.Env.PyObject_GetAttr(m, I, aa)
	a = m.M
	f = bb
	goto E
F:
	if 1073741823 < t {
		e = ac
		goto a
	}
	ai = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	aj = 2911
	if ai == 0 {
		aB = f
		aC = aj
		goto r
	}
	e = aj
	goto a
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto s
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh != 0 {
		goto V
	}
	e = 2912
	goto a
s:
	ah = Fn5703(m, J)
	a = m.M
	if ah != 0 {
		c = ah
		goto n
	}
	e = 2912
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
H:
	bl = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bl
	goto I
J:
	if u <= 1073741823 {
		goto W
	}
	e = 2912
	goto a
K:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
X:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto t
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	as = b + 56
	k = L
	n = K
	at = 2
	goto L
W:
	az = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 2912
	if az != 0 {
		e = aA
		goto a
	}
	aB = c
	aC = aA
	goto r
}
func Fn6689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bw = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bw
	ct = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[89])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 39930
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 27635
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, C+124861, b)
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
	Fn6546(m, bu+39876, 297, bu+2985)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 39930
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27635
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	cs = m.Env.PyErr_Format(m, cr, K+124861, b+32)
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
	bK = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[90])))
	X = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[91])))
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
	at = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[92])))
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
	Fn6546(m, bl+39876, f, bl+2985)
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
	bD = Fn6648(m, l3, af, b+80, T, b+56, l2, B, bC+39930, T)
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
	by = Fn6648(m, l3, af, b+80, Q, b+56, l2, B, bx+39930, Q)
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
	as = Fn6549(m, X)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[93])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	j = Fn6649(m, b+80, 3, cc+137, aE<<25>>31+int32(uint32(aE)>>2)&7)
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
	cf = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	n = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[97])))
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
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[98])))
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
		m.Env.PyErr_SetString(m, ci, cg+51400)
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
	H = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[99])))
	ac = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cj = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[100])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[101])))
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
func Fn6710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, ab, bC, z, ac, H, ad, I, ae, J, bD, bE, K, af, L int32
	var ag, A, bF, bG, bH, N, bI, bJ, ah, O, P, ai, bK, aj, ak, Q int32
	var p, q, bL, bM, bN, bO, al, am, bP, B, bQ, R, bR, t, an, ao int32
	var bS, bT, bU, ap, e, bV, bW, S, T, aq, ar, as, at, au, u, r int32
	var av, bX, bY, aw, c, ax, ay, az, aA, aB, bZ, U, b0, v, aC, aD int32
	var b1, b2, b3, aE, f, b4, b5, V, W, aF, aG, aH, aI, s, w, aJ int32
	var aK, aL, d, aM, aN, aO, aP, aQ, X, b6, aR, aS, aT, Y, b7, aU int32
	var b8, b9, i, aV, aW, aX, aY, aZ, ca, cb, cc, cd, a0, ce, cf, a1 int32
	var a2, a3, a4, j, cg, a5, ch, a6, ci, cj, k, a7, a8, a9, ba, bb int32
	var ck, bc, cl, bd, cm, cn, be, bf, bg, bh, g, l, bi, bj, bk, bl int32
	var bm, Z, aa, bn, n, o, bo, bp, bq, br, h, C, bs, bt, D, bu int32
	var bv, x, E, co, cp, cq, F, bw, bx, G, by, bz, bA, y int32
	var cr int64
	_, _ = bH, cq
	bB = m.G0
	b = bB - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ab = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
	cr = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cr
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto r
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto s
	case 2:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 73198
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27635
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, A+124861, b)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	bA = m.G1
	Fn6546(m, bA+73159, 499, bA+2985)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bw {
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bx
	if bx != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 73198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27635
	co = m.G15
	cp = *(*int32)(unsafe.Add(a, uint32(co)))
	cq = m.Env.PyErr_Format(m, cp, E+124861, b+32)
	a = m.M
	goto c
L:
	x = p + 2
	goto a
M:
	x = p + 3
	goto a
f:
	am = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bQ = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[90])))
	R = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[104])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if t == 0 {
		goto N
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		e = t
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = an + 1
	e = t
t:
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bW = m.G12
	if bV == bW {
		goto O
	}
	au = b + 68
	u = e
	r = 0
	av = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	aw = 0
	c = Fn6537(m, u, au, av, aw)
	a = m.M
	if r == aw {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto j
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < az {
		goto u
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aA
	if aA != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if c == 0 {
		goto k
	}
	aB = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[90])))
	U = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[106])))
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, U, b0)
	a = m.M
	if v == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aC + 1
	f = v
v:
	b4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G12
	if b4 == b5 {
		goto R
	}
	s = 0
	w = f
	aJ = b + 68
	aK = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aL = 0
	d = Fn6537(m, w, aJ, aK, aL)
	a = m.M
	if s == aL {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if d == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ + 1
T:
	X = 0
	b6 = m.G5
	aR = Fn6703(m, c, b6)
	a = m.M
	if X <= aR {
		goto U
	}
	g = X
	l = c
g:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto x
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bk {
		goto n
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bl
	if bl != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bm = m.G1
	Fn6546(m, bm+73159, 502, bm+2985)
	a = m.M
	n = 0
	o = d
o:
	bo = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bo {
		goto y
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bp
	if bp != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if o == 0 {
		h = n
		goto h
	}
	bq = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bq {
		h = n
		goto h
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = br
	if br != 0 {
		h = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	h = n
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bs {
		goto p
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bt
	if bt != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		y = h
		goto e
	}
	bu = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bu {
		y = h
		goto e
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bv
	if bv != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	y = h
	goto e
z:
	ah = (2 - l2) & 3
	if ah == 0 {
		Q = l2
		goto V
	}
	O = l2
	P = b + 56 + l2<<2
	ai = ah
W:
	bK = *(*int32)(unsafe.Add(a, uint32(P)))
	if bK == 0 {
		x = O
		goto a
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		O = aj
		P = P + 4
		ai = ak
		goto W
	}
	Q = aj
V:
	if uint32(l2+1) < 3 {
		goto f
	}
	p = Q
	q = b + 56 + Q<<2
X:
	bL = *(*int32)(unsafe.Add(a, uint32(q)))
	if bL == 0 {
		x = p
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bM != 0 {
		goto Y
	}
	x = p + 1
	goto a
I:
	N = 0
	bI = m.G1
	bJ = Fn6648(m, l3, ac, b+64, N, b+56, l2, z, bI+73198, N)
	a = m.M
	if bJ < N {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto K
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = 0
	bD = m.G1
	bE = Fn6648(m, l3, ac, b+64, J, b+56, l2, z, bD+73198, J)
	a = m.M
	if bE < J {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto s
Y:
	bN = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bN == 0 {
		goto L
	}
	bO = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bO == 0 {
		goto M
	}
	al = p + 4
	if al != 2 {
		p = al
		q = q + 16
		goto X
	}
	goto f
q:
	bn = m.G1
	Fn6546(m, bn+73159, Z, bn+2985)
	a = m.M
	n = 0
	o = aa
	goto o
m:
	Z = 501
	aa = 0
	goto q
A:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		n = bf
		o = d
		goto o
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	n = bh
	o = d
	goto o
b:
	ck = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[105])))
	cl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(cl)+76))
	if bd == 0 {
		goto ad
	}
	cm = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, B, bc, d)
	a = m.M
	be = cm
ae:
	if 0 <= be {
		goto A
	}
	Z = 509
	aa = d
	goto q
B:
	cg = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[107])))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(ch)+72))
	if a6 == 0 {
		goto af
	}
	ci = m.T0[a6].(func(*base.Module, int32, int32) int32)(m, d, a5)
	a = m.M
	k = ci
ag:
	if k != 0 {
		goto ah
	}
	g = 0
	l = j
	goto g
k:
	a4 = m.G1
	Fn6546(m, a4+73159, 500, a4+2985)
	a = m.M
	h = 0
	goto h
N:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ai
	}
	bS = m.G22
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ao, bT)
	a = m.M
	if bU == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ap = Fn6549(m, R)
	a = m.M
	if ap == 0 {
		goto k
	}
	e = ap
	goto t
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
aj:
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ak:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	au = b + 64
	u = S
	r = T
	av = 3
	goto P
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto al
	}
	b1 = m.G22
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aD, b2)
	a = m.M
	if b3 == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aE = Fn6549(m, U)
	a = m.M
	if aE == 0 {
		goto m
	}
	f = aE
	goto v
R:
	V = *(*int32)(unsafe.Add(a, uint32(f)+8))
	W = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aF {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aF + 1
am:
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aG + 1
an:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto D
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	s = W
	w = V
	aJ = b + 64
	aK = 2
	goto S
U:
	if aR != 0 {
		goto ao
	}
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[105])))
	Y = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[108])))
	b7 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aU == 0 {
		goto ap
	}
	b8 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, Y, aT)
	a = m.M
	i = b8
aq:
	if i == 0 {
		g = X
		l = c
		goto g
	}
	aV = Fn6703(m, c, i)
	a = m.M
	if 0 <= aV {
		goto ar
	}
	g = i
	l = c
	goto g
as:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a3 != 0 {
		j = a3
		goto B
	}
	Z = 502
	aa = d
	goto q
ao:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
ap:
	b9 = m.Env.PyObject_GetAttr(m, Y, aT)
	a = m.M
	i = b9
	goto aq
ar:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto E
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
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
	if aV != 0 {
		goto b
	}
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[107])))
	cc = m.Env.PyObject_GetOptionalAttr(m, c, cb, b+64)
	a = m.M
	if cc != 0 {
		goto as
	}
	cd = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)))
	if 1073741823 < a0 {
		goto at
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = a0 + 1
at:
	cf = m.G5
	j = cf
	goto B
af:
	cj = m.Env.PyObject_GetAttr(m, d, a5)
	a = m.M
	k = cj
	goto ag
ah:
	a7 = Fn6703(m, j, k)
	a = m.M
	if a7 < 0 {
		g = k
		l = j
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ba {
		goto H
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bb
	if bb != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
H:
	if a7 == 0 {
		goto A
	}
	goto b
ad:
	cn = m.Env.PyObject_SetAttr(m, B, bc, d)
	a = m.M
	be = cn
	goto ae
}
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bp = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bp
	cu = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[110])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 7815
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 27635
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, D+124861, b)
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
	Fn8765(m, bn+7775, 1899, bn+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 7815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 27635
	cr = m.G15
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, H+124861, b+32)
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
	ak = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[111])))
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
	Fn8765(m, ba+7775, f, ba+3787)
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
	bw = Fn8903(m, l3, aa, b+56, b+72, l2, C, bv+7815)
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
	br = Fn8903(m, l3, aa, b+56, b+72, l2, C, bq+7815)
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
	t = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[112])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[114])))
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
	aw = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[111])))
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
	v = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[115])))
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
	ce = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[116])))
	W = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[117])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(cj)+uint32(_consts[111])))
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
	E = Fn8758(m, y, aQ, aR)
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
	aJ = Fn8768(m, W)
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
func Fn9059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bk
	ci = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 79878
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 27635
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, F+124861, b)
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
	Fn8765(m, bi+79838, 2238, bi+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 79878
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27635
	cf = m.G15
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, J+124861, b+32)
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
	bx = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[114])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[116])))
	U = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[121])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[122])))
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
	k = Fn8758(m, y, aG, aH)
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
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[123])))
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
	Fn8765(m, a1+79838, w, a1+3787)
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
	br = Fn8903(m, l3, ac, b+56, b+72, l2, E, bq+79878)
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
	bm = Fn8903(m, l3, ac, b+56, b+72, l2, E, bl+79878)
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
	Fn8765(m, a9+79838, 2247, a9+3787)
	a = m.M
	goto B
a:
	a7 = m.G1
	Fn8765(m, a7+79838, 2247, a7+3787)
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
	aw = Fn8768(m, U)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[111])))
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
	A = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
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
	b6 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[124])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[125])))
	b8 = m.Env.PyDict_SetItem(m, l, b6, b7)
	a = m.M
	if b8 < 0 {
		p = l
		q = aa
		goto e
	}
	aY = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[126])))
	ca = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[127])))
	cb = m.Env.PyDict_SetItem(m, l, b9, ca)
	a = m.M
	if cb < 0 {
		p = l
		q = aa
		goto e
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[128])))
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
func Fn9064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bH
	cs = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[119])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = G + 81917
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G + 27635
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+124861, b+48)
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
	Fn8765(m, bF+81877, 2311, bF+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N + 81917
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N + 27635
	cp = m.G15
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, N+124861, b+80)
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
	bU = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[116])))
	Y = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[129])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[130])))
	if aw == bZ {
		goto Q
	}
	b1 = m.G35
	if aw != b1 {
		goto R
	}
Q:
	b2 = Fn8924(m, X, ax)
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
	Fn8765(m, bl+81877, C, bl+3787)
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
	bO = Fn8903(m, l3, ai, b+104, b+120, l2, F, bN+81917)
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
	bJ = Fn8903(m, l3, ai, b+104, b+120, l2, F, bI+81917)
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
	Fn8765(m, bp+81877, 2321, bp+3787)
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
	Fn8765(m, bm+81877, 2321, bm+3787)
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
	cl = Fn8926(m)
	a = m.M
	if cl != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	bf = m.G1
	if f != 0 {
		goto af
	}
	bg = 27635
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bf + bg
	cm = m.G9
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_Format(m, cn, bf+53039, b+32)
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
	Fn8765(m, bb+81877, 2320, bb+3787)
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
	av = Fn8768(m, Y)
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
	g = Fn8758(m, y, aD, aE)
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
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[131])))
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
	ce = m.Env.PyErr_Format(m, cd, cb+124945, b)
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
	aW = 27635
aw:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aV + aW
	cf = m.G9
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, aV+53039, b+16)
	a = m.M
	goto i
av:
	aW = 125320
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
	ck = Fn8930(m, cj, 2)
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
	bg = 125320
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
func Fn9788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bw, b, af, w, ag, K, ah, L, ai, N, aj, bx, by, O, ak int32
	var P, al, Q, am, x, bz, bA, bB, bC, bD, an, ao, R, S, bE, T int32
	var U, o, p, bF, bG, bH, bI, ap, f, aq, bJ, V, bK, bL, W, X int32
	var ar, as, at, au, q, t, av, aw, c, ax, ay, az, aA, aB, bM, aC int32
	var bN, aD, bO, bP, e, bQ, aE, bR, aF, Y, bS, bT, Z, aG, bU, bV int32
	var bW, bX, aH, aI, y, aJ, aK, aL, aM, aN, bY, aO, bZ, aP, b0, b1 int32
	var d, aa, ab, b2, aQ, aR, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc int32
	var cd, z, ce, ac, A, aS, j, cf, cg, r, aT, aU, aV, ch, n, aW int32
	var ci, cj, B, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, k, g, h, i, bb, bc, bd, be, bf, bg, s, bh, ck, ad, C int32
	var bi, l, D, bj, bk, E, bl, bm, F, bn, bo, u, G, cl, cm, cn int32
	var H, bp, bq, I, br, bs, J, bt, bu, bv, v int32
	var co, cp int64
	_, _ = bB, cn
	ae = 0
	bw = m.G0
	b = bw - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	af = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == ae {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto p
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, x+124861, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < br {
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bs
	if bs != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto j
	}
	bt = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bt {
		goto j
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bu
	if bu != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bv = m.G1
	Fn9657(m, bv+106759, 1172, bv+2429)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto e
	}
	bp = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bp {
		goto e
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bq
	if bq != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 107328
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, G+124861, b+32)
	a = m.M
	goto d
L:
	u = p + 2
	goto a
M:
	u = p + 3
	goto a
N:
	u = l2 + S
	goto a
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aq + 1
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto P
	}
	q = 0
	t = f
	av = b + 68
	aw = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	c = Fn9643(m, t, av, aw)
	a = m.M
	if q == 0 {
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ax {
		goto k
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ay
	if ay != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto s
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if c != 0 {
		goto R
	}
	aB = m.G1
	Fn9657(m, aB+106759, 1175, aB+2429)
	a = m.M
	l = 0
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto m
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		goto m
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = l
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bn {
		v = l
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bo
	if bo != 0 {
		v = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = l
	goto f
t:
	an = 3
	ao = l2 & an
	if ao == an {
		U = l2
		goto S
	}
	R = b + 80 + l2<<2
	S = 0
T:
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if bE == 0 {
		goto N
	}
	T = S + 1
	if ao^T != 3 {
		R = R + 4
		S = T
		goto T
	}
	U = l2 + T
S:
	if uint32(l2) < 3 {
		goto g
	}
	o = b + 80 + U<<2
	p = U
U:
	bF = *(*int32)(unsafe.Add(a, uint32(o)))
	if bF == 0 {
		u = p
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bG != 0 {
		goto V
	}
	u = p + 1
	goto a
I:
	bC = m.G1
	bD = Fn9762(m, l3, ag, b+64, b+80, l2, w, bC+107328)
	a = m.M
	if bD < 0 {
		goto d
	}
	goto t
p:
	if l2 != 3 {
		goto K
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto g
q:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bx = m.G1
	by = Fn9762(m, l3, ag, b+64, b+80, l2, w, bx+107328)
	a = m.M
	if by < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto t
r:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto q
J:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto r
V:
	bH = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bH == 0 {
		goto L
	}
	bI = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bI == 0 {
		goto M
	}
	ap = p + 4
	if ap != 3 {
		o = o + 16
		p = ap
		goto U
	}
	goto g
P:
	W = *(*int32)(unsafe.Add(a, uint32(f)+8))
	X = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
ac:
	as = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < as {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = as + 1
ad:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	q = X
	t = W
	av = b + 64
	aw = 2
	goto Q
R:
	bM = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[134])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aD == 0 {
		goto ae
	}
	bO = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	e = bO
af:
	if e != 0 {
		goto ag
	}
	s = 1176
b:
	bh = m.G1
	Fn9657(m, bh+106759, s, bh+2429)
	a = m.M
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	ad = ck
	C = 0
ah:
	if 1073741823 < ad {
		l = C
		goto h
	}
	bi = ad + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		l = C
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = C
	goto h
ae:
	bP = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	e = bP
	goto af
ag:
	bQ = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[135])))
	bR = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aF == 0 {
		goto ai
	}
	Y = 1176
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+12782)
	a = m.M
	if bT != 0 {
		a8 = e
		a9 = Y
		goto v
	}
	Z = 0
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, e, aE, Z)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		y = aG
		goto w
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU == 0 {
		goto aj
	}
	k = e
	g = 0
	h = Z
	i = Y
c:
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto x
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if g == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if h == 0 {
		s = i
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		s = i
		goto b
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		s = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	s = i
	goto b
v:
	ba = 0
	k = a8
	g = ba
	h = ba
	i = a9
	goto c
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
ak:
	bY = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[136])))
	bZ = *(*int32)(unsafe.Add(a, uint32(V)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aP == 0 {
		goto al
	}
	b0 = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, V, aO)
	a = m.M
	d = b0
am:
	aa = 1177
	if d != 0 {
		goto an
	}
	a8 = c
	a9 = aa
	goto v
ai:
	aH = 0
	aI = m.Env.PyObject_Call(m, e, aE, aH)
	a = m.M
	if aI != 0 {
		y = aI
		goto w
	}
	k = e
	g = 0
	h = aH
	i = 1176
	goto c
aj:
	bV = m.G1
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+51519)
	a = m.M
	k = e
	g = 0
	h = Z
	i = Y
	goto c
al:
	b1 = m.Env.PyObject_GetAttr(m, V, aO)
	a = m.M
	d = b1
	goto am
an:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G27
	if ab != b2 {
		goto ao
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ <= 1073741823 {
		goto ap
	}
	j = d
o:
	cf = m.G1
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[137])))
	r = m.Env.PyUnicode_Concat(m, cg, j)
	a = m.M
	if r != 0 {
		goto aq
	}
	k = c
	g = 0
	h = j
	i = aa
	goto c
A:
	k = c
	g = a7
	h = 0
	i = aa
	goto c
B:
	if 1073741823 < ac {
		j = A
		goto o
	}
	aS = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		j = A
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = A
	goto o
ao:
	b3 = m.G26
	if ab != b3 {
		goto ar
	}
	b4 = m.G26
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+44))
	b6 = m.T0[b5].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = b6
C:
	if z == 0 {
		a7 = d
		goto A
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = ce
	A = z
	goto B
ap:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	ac = aR
	A = d
	goto B
ar:
	b7 = m.G10
	if ab == b7 {
		b8 = m.G10
		b9 = *(*int32)(unsafe.Add(a, uint32(b8)+44))
		ca = m.T0[b9].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = ca
		goto C
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[138])))
	cd = m.Env.PyObject_Format(m, d, cc)
	a = m.M
	z = cd
	goto C
aq:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	aV = m.G1
	ch = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ch
	n = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[140])))
	if n == 0 {
		a7 = r
		goto A
	}
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aW + 1
as:
	ci = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[141])))
	B = m.Env.PyObject_VectorcallMethod(m, cj, b+64, int32(-2147483647), n)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto G
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if B == 0 {
		s = 1177
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto H
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a5 <= 1073741823) {
		l = c
		goto h
	}
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a6
	ad = a6
	C = c
	goto ah
}
func Fn9789(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cl = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[143])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+124861, b)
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
	Fn9657(m, bx+108825, 1180, bx+2429)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 109833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 27635
	ci = m.G15
	cj = *(*int32)(unsafe.Add(a, uint32(ci)))
	ck = m.Env.PyErr_Format(m, cj, F+124861, b+32)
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
	c = Fn9643(m, s, as, at)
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
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[144])))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[146])))
	if aD == bT {
		goto R
	}
	bV = m.G35
	if aD != bV {
		goto S
	}
R:
	bW = Fn9790(m, c, aE)
	a = m.M
	e = bW
T:
	X = 0
	if e == X {
		q = X
		goto t
	}
	bY = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[147])))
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
	aH = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[148])))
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
	Fn9657(m, bj+108825, f, bj+2429)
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
	bF = Fn9762(m, l3, ad, b+80, b+64, l2, x, bE+109833)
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
	bA = Fn9762(m, l3, ad, b+80, b+64, l2, x, bz+109833)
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
	Fn9657(m, aC+108825, 1181, aC+2429)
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
	aB = Fn9660(m, W)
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
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b9
	z = Fn9643(m, u, aX, aY)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[136])))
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[149])))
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
func Fn10194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cK = *(*int64)(unsafe.Add(a, uint32(bH)+uint32(_consts[150])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H + 125320
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, H+124861, b+96)
	a = m.M
b:
	bF = m.G1
	Fn10060(m, bF+73935, 92, bF+1596)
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
	Fn10060(m, bB+73935, O, bB+1596)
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
	Fn10060(m, bj+73935, 96, bj+1596)
	a = m.M
	ag = e
	goto q
i:
	bi = m.G1
	Fn10060(m, bi+73935, 93, bi+1596)
	a = m.M
	j = 0
	goto c
j:
	bV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bV != 0 {
		goto K
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 60988
	bW = m.G11
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, as+62705, b)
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
	ar = Fn10063(m, U)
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
	bN = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[151])))
	U = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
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
	bJ = Fn10181(m, l3, l1+l2<<2, b+160, b+156, l2, R, bI+74009)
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
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = F + 74009
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = F + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = F + 125320
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, F+124861, b+128)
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
	e = Fn10059(m, A, ax, ay)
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
	b2 = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[151])))
	Y = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[153])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aH + 27009
	b8 = m.G11
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, aH+62705, b+16)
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
	aG = Fn10063(m, Y)
	a = m.M
	if aG == 0 {
		goto x
	}
	i = aG
	goto z
T:
	aI = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[151])))
	Z = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[154])))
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
	aM = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[155])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = aO + 61451
	cl = m.G11
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aO+62705, b+32)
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
	aL = Fn10063(m, Z)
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
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = aP + 50861
		cp = m.G11
		cq = *(*int32)(unsafe.Add(a, uint32(cp)))
		cr = m.Env.PyErr_Format(m, cq, aP+62705, b+48)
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
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = aQ + 14071
		ct = m.G11
		cu = *(*int32)(unsafe.Add(a, uint32(ct)))
		cv = m.Env.PyErr_Format(m, cu, aQ+62705, b+64)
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
		*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR + 26400
		cx = m.G11
		cy = *(*int32)(unsafe.Add(a, uint32(cx)))
		cz = m.Env.PyErr_Format(m, cy, aR+62705, b+80)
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
	s = *(*int32)(unsafe.Add(a, uint32(cG)+uint32(_consts[156])))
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
func Fn10837(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var br, b, aj, bs, A, ak, T, al, U, am, bt, bu, V, an, W, ao int32
	var B, bv, bw, bx, by, bz, ap, X, Y, aq, bA, ar, as, Z, q, r int32
	var bB, bC, bD, bE, at, j, d, au, aa, bF, bG, bH, bI, av, e, bJ int32
	var ab, l, bK, aw, ac, ax, ad, ay, bL, f, C, g, bM, bN, az, D int32
	var bO, bP, bQ, s, n, aA, E, aB, aC, aD, aE, aF, aG, aH, aI, F int32
	var t, bR, o, k, bS, aJ, bT, bU, bV, bW, bX, ae, aK, af, aL, bY int32
	var aM, ag, aN, bZ, b0, ah, b1, G, aO, H, aP, aQ, b2, aR, b3, aS int32
	var I, aT, aU, aV, aW, b4, aX, b5, aY, b6, b7, b8, b9, ca, aZ, ai int32
	var cb, a0, cc, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, J, i, a1 int32
	var cn, co, u, cp, a2, v, a3, a4, w, cq, cr, x, a5, a6, a7, a8 int32
	var p, h, K, a9, ba, L, bb, bc, N, bd, be, bf, bg, bh, c, O int32
	var bi, bj, P, bk, bl, y, Q, cs, ct, cu, R, bm, bn, S, bo, bp int32
	var bq, z int32
	var cv int64
	_, _ = bx, cu
	br = m.G0
	b = br - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aj = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	cv = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[158])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cv
	if l3 == 0 {
		goto w
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto w
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto x
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 73721
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 27635
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+124861, b)
	a = m.M
f:
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == 0 {
		goto k
	}
	bo = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bo {
		goto k
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bp
	if bp != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
k:
	bq = m.G1
	Fn10791(m, bq+73694, 66, bq+3429)
	a = m.M
	z = 0
g:
	m.G0 = b + 96
	return z
e:
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if R == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bm {
		goto f
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bn
	if bn != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 73721
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 27635
	cs = m.G15
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_Format(m, ct, Q+124861, b+32)
	a = m.M
	goto e
J:
	y = q + 2
	goto c
K:
	y = q + 3
	goto c
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = au
	aa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	bG = m.G10
	if aa == bG {
		goto y
	}
	if bF&16777216 != 0 {
		goto y
	}
	bH = m.G10
	bI = m.Env.PyType_IsSubtype(m, aa, bH)
	a = m.M
	if bI == 0 {
		goto L
	}
y:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
	c = d
a:
	O = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if O == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if P == 0 {
		z = c
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bk {
		z = c
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bl
	if bl != 0 {
		z = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = c
	goto g
z:
	ap = (2 - l2) & 3
	if ap == 0 {
		Z = l2
		goto M
	}
	X = l2
	Y = b + 56 + l2<<2
	aq = ap
N:
	bA = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bA == 0 {
		y = X
		goto c
	}
	ar = X + 1
	as = aq + -1
	if as != 0 {
		X = ar
		Y = Y + 4
		aq = as
		goto N
	}
	Z = ar
M:
	if uint32(l2+1) < 3 {
		goto h
	}
	q = Z
	r = b + 56 + Z<<2
O:
	bB = *(*int32)(unsafe.Add(a, uint32(r)))
	if bB == 0 {
		y = q
		goto c
	}
	bC = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bC != 0 {
		goto P
	}
	y = q + 1
	goto c
G:
	by = m.G1
	bz = Fn10838(m, l3, ak, b+72, b+56, l2, A, by+73721)
	a = m.M
	if bz < 0 {
		goto e
	}
	goto z
w:
	if l2 != 2 {
		goto I
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto h
x:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < am {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = am + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = U
	bt = m.G1
	bu = Fn10838(m, l3, ak, b+72, b+56, l2, A, bt+73721)
	a = m.M
	if bu < 0 {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto z
H:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	goto x
P:
	bD = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bD == 0 {
		goto J
	}
	bE = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bE == 0 {
		goto K
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto O
	}
	goto h
L:
	e = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+92))
	ab = bJ
U:
	l = *(*int32)(unsafe.Add(a, uint32(ab)))
	if l == 0 {
		goto V
	}
	bK = m.G5
	if l != bK {
		goto W
	}
V:
	aw = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if aw != 0 {
		ab = aw
		goto U
	}
	ac = 0
	f = ac
	C = ac
	g = ac
X:
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G10
	if bM != bN {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		n = d
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
	n = d
m:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = C
	if E == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	if f == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		c = n
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		c = n
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	c = n
	goto a
W:
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ax + 1
Z:
	ad = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < ay {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = ay + 1
aa:
	bL = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	f = ad
	C = l
	g = bL
	goto X
d:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	t = *(*int32)(unsafe.Add(a, uint32(e)+88))
	bR = m.G9
	if t == F {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bR)))
	if o != k {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = 0
	H = t
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aP {
		goto p
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ
	if aQ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	b2 = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(b2)))
	if 1073741823 < aR {
		goto ad
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(e)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = C
	if I == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
q:
	if f == 0 {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	b4 = m.G5
	if g == 0 {
		c = b4
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	b5 = m.G5
	if 1073741823 < aX {
		c = b5
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	b6 = m.G5
	if aY != 0 {
		c = b6
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	b7 = m.G5
	c = b7
	goto a
ae:
	if s == 0 {
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
Y:
	D = Fn10839(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	if D == 0 {
		goto d
	}
	bO = *(*int32)(unsafe.Add(a, uint32(D)+4))
	bP = m.G10
	if bO == bP {
		n = D
		goto m
	}
	bQ = Fn10840(m, b+92)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bQ < 0 {
		goto ae
	}
	n = s
	goto m
i:
	b8 = m.G15
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = Fn10842(m, e, b9)
	a = m.M
	if ca != 0 {
		goto af
	}
	p = 70
	h = F
b:
	Fn10845(m, e, f, C, g)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if K == 0 {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a9 {
		goto s
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ba
	if ba != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
s:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto t
	}
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bb {
		goto t
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bc
	if bc != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
t:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto u
	}
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
u:
	if h == 0 {
		goto v
	}
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	bh = m.G1
	Fn10791(m, bh+73694, p, bh+3429)
	a = m.M
	c = 0
	goto a
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bS)+84))
	if aJ&67108864 == 0 {
		goto ag
	}
	bT = Fn10841(m, o, k)
	a = m.M
	ah = bT
A:
	if ah == 0 {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	G = b1
B:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = aO
	if G == aO {
		goto p
	}
	H = G
	goto ac
ag:
	bU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+84))
	if -1 < bV {
		goto j
	}
	if -1 < aJ {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if bW&1073741824 == 0 {
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bX&64 == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ae == 0 {
		goto ah
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aK < 1 {
		goto i
	}
	af = ae + 16
	aL = aK
ai:
	bY = *(*int32)(unsafe.Add(a, uint32(af)))
	if bY == k {
		G = t
		goto B
	}
	aM = aL + -1
	if aM == 0 {
		goto i
	}
	af = af + 4
	aL = aM
	goto ai
j:
	b0 = m.Env.PyErr_GivenExceptionMatches(m, o, k)
	a = m.M
	ah = b0
	goto A
ah:
	ag = o
aj:
	if ag == 0 {
		goto ak
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aN != k {
		ag = aN
		goto aj
	}
	G = t
	goto B
ak:
	bZ = m.G24
	ah = base.B2i32(k == bZ)
	goto A
af:
	aZ = m.G1
	Fn10791(m, aZ+73694, 70, aZ+3429)
	a = m.M
	Fn10843(m, e, b+92, b+88, b+84)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cb = m.G27
	if ai != cb {
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		i = j
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = a0 + 1
	i = j
C:
	a1 = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = co
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	u = 74
	cp = *(*int32)(unsafe.Add(a, uint32(i)+8))
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	v = Fn10787(m, b+72, cp+52, a2<<25>>31+int32(uint32(a2)>>2)&7)
	a = m.M
	if v != 0 {
		goto am
	}
	p = u
	h = i
	goto b
al:
	cc = m.G26
	if ai != cc {
		goto an
	}
	cd = m.G26
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+44))
	cf = m.T0[ce].(func(*base.Module, int32) int32)(m, j)
	a = m.M
	J = cf
D:
	if J != 0 {
		i = J
		goto C
	}
	p = 74
	h = F
	goto b
an:
	cg = m.G10
	if ai == cg {
		ch = m.G10
		ci = *(*int32)(unsafe.Add(a, uint32(ch)+44))
		cj = m.T0[ci].(func(*base.Module, int32) int32)(m, j)
		a = m.M
		J = cj
		goto D
	}
	ck = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(ck)+uint32(_consts[161])))
	cm = m.Env.PyObject_Format(m, j, cl)
	a = m.M
	J = cm
	goto D
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto E
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
E:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	cq = m.G15
	cr = *(*int32)(unsafe.Add(a, uint32(cq)))
	x = Fn10786(m, cr, b+68, -2147483647)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
F:
	if x == 0 {
		p = u
		h = w
		goto b
	}
	Fn10844(m, x)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		p = u
		h = w
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		p = u
		h = w
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = u
	h = w
	goto b
}
