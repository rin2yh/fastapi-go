//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p107"
	"unsafe"
)

func Fn481(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, bs, b, d, aa, ab, P, Q, ac, bt, bu, ad, bv, ae, bw, af int32
	var R, ag, x, ah, S, bx, y, by, bz, bA, z, ai, aj, T, ak, bB int32
	var al, bC, bD, A, am, bE, U, V, an, e, bF, bG, i, bH, bI, g int32
	var s, ao, ap, bJ, aq, bK, ar, bL, B, bM, bN, bO, bP, h, bQ, as int32
	var bR, at, bS, bT, c, au, av, aw, bU, k, ax, bV, bW, j, ay, az int32
	var aA, aB, aC, W, f, aD, aE, aF, aG, bX, bY, bZ, X, b0, b1, b2 int32
	var b3, b4, b5, aH, aI, b6, b7, Y, Z, aJ, aK, aL, aM, t, p, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, u, C int32
	var D, E, a2, a3, F, G, H, a4, a5, l, n, o, a6, a7, a8, a9 int32
	var q, ba, I, bb, bc, r, J, bd, be, K, bf, bg, L, bh, bi, bj int32
	var bk, N, bl, bm, O, bn, bo, bp, bq, br, v int32
	var b8, b9 int64
	_, _ = bA, bO
	w = 0
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == w {
		v = w
		goto b
	}
	aa = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto f
	}
	if P == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 37402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104833
	bM = m.G12
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+104287, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if N == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto g
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if O == 0 {
		goto h
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto h
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bp {
		goto s
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bq
	if bq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	br = m.G1
	Fn269(m, br+37375, 691, br+2151)
	a = m.M
	v = w
b:
	m.G0 = b + 96
	return v
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bf {
		goto j
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bg
	if bg != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if L == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= bj {
		v = r
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bk
	if bk != 0 {
		v = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = r
	goto b
t:
	bb = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bb {
		r = I
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bc
	if bc != 0 {
		r = I
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	r = I
	goto d
a:
	ba = m.G1
	Fn269(m, ba+37375, q, ba+2151)
	a = m.M
	I = 0
	goto t
e:
	if l == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if n == 0 {
		q = o
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a8 {
		q = o
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a9
	if a9 != 0 {
		q = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	q = o
	goto a
u:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		l = F
		n = G
		o = H
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		l = F
		n = G
		o = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = F
	n = G
	o = H
	goto e
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	if c == 0 {
		l = C
		n = D
		o = E
		goto e
	}
	F = C
	G = D
	H = E
	goto u
w:
	r = 0
	goto d
K:
	a1 = m.G1
	Fn269(m, a1+37375, 695, a1+2151)
	a = m.M
	goto w
L:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto x
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	a0 = m.G1
	Fn269(m, a0+37375, 695, a0+2151)
	a = m.M
	goto w
y:
	if h != 0 {
		goto M
	}
	q = 697
	goto a
N:
	bP = m.Env.PyObject_GetAttr(m, e, aq)
	a = m.M
	h = bP
	goto y
n:
	an = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bF = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	i = Fn252(m, bG, b+64, 1)
	a = m.M
	if i == 0 {
		goto K
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	g = Fn253(m, i, bI)
	a = m.M
	if g == 0 {
		goto L
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 1
	if s == 1073741823 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	bJ = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[4])))
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ar == 0 {
		goto N
	}
	bL = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, e, aq)
	a = m.M
	h = bL
	goto y
q:
	if l2 != 1 {
		goto J
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = T
	bB = m.G9
	al = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < al {
		goto P
	}
	bC = m.G9
	*(*int32)(unsafe.Add(a, uint32(bC))) = al + 1
P:
	bD = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	A = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bE = m.G9
	U = A
	V = bE
	goto n
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ai {
		goto c
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aj
	if aj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
r:
	bt = m.G1
	bu = Fn401(m, l3, l1+l2<<2, b+64, d, b+80, l2, P, bt+37402, 1)
	a = m.M
	if bu < 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad != 0 {
		R = ad
		goto R
	}
	bv = m.G9
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ae {
		goto S
	}
	bw = m.G9
	*(*int32)(unsafe.Add(a, uint32(bw))) = ae + 1
S:
	af = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = af
	R = af
R:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ag != 0 {
		S = ag
		goto T
	}
	x = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	S = x
T:
	if l2 != 0 {
		U = S
		V = R
		goto n
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bx != 0 {
		U = S
		V = R
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 37402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	by = m.G12
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+104287, b+32)
	a = m.M
	goto f
I:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	goto r
M:
	bQ = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if at == 0 {
		goto W
	}
	bS = m.T0[at].(func(*base.Module, int32, int32) int32)(m, h, as)
	a = m.M
	c = bS
X:
	if c != 0 {
		goto Y
	}
	aD = h
	aE = 697
Z:
	aF = 0
	u = aD
	C = aF
	D = aF
	E = aE
	goto m
W:
	bT = m.Env.PyObject_GetAttr(m, h, as)
	a = m.M
	c = bT
	goto X
aa:
	aG = 0
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[6])))
	bZ = m.Env.PyDict_SetItem(m, f, bY, g)
	a = m.M
	if aG <= bZ {
		goto ab
	}
	u = j
	C = f
	D = aG
	E = W
	goto m
Y:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	bU = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[7])))
	if k == 0 {
		aC = e
		goto ad
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
ae:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[8])))
	j = m.Env.PyObject_VectorcallMethod(m, bW, b+64, int32(-2147483647), k)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto B
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto C
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
C:
	if j != 0 {
		goto af
	}
	aC = 0
ad:
	F = aC
	G = 0
	H = 698
	goto u
af:
	W = 698
	f = m.Env.PyDict_New(m)
	a = m.M
	if f != 0 {
		goto aa
	}
	aD = j
	aE = W
	goto Z
ab:
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(X)+84))
	b1 = m.G33
	if X == b1 {
		goto D
	}
	if b0&536870912 != 0 {
		goto D
	}
	b2 = m.G33
	b3 = m.Env.PyType_IsSubtype(m, X, b2)
	a = m.M
	if b3 == 0 {
		goto ag
	}
D:
	b4 = Fn470(m, f, d)
	a = m.M
	aH = b4
ah:
	aI = 0
	if aI <= aH {
		goto ai
	}
	u = j
	C = aI
	D = f
	E = W
	goto m
ag:
	b5 = Fn471(m, f, d)
	a = m.M
	aH = b5
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G21
	if b6 == b7 {
		goto aj
	}
	t = c
	p = 0
	aN = b + 68
	aO = -2147483647
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aP = m.Env.PyObject_VectorcallDict(m, t, aN, aO, f)
	a = m.M
	if p == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto E
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
E:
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
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto G
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
G:
	if aP != 0 {
		I = aP
		goto t
	}
	q = 697
	goto a
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aJ {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aJ + 1
al:
	aK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aK + 1
am:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto H
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	t = Y
	p = Z
	aN = b + 64
	aO = 2
	goto ak
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bm, b, l, C, Z, bn, bo, f, bp, aa, bq, ab, D, ac, br int32
	var ad, bs, ae, E, af, bt, ag, bu, ah, F, ai, bv, aj, bw, ak, G int32
	var al, bx, am, by, an, H, ao, bz, ap, bA, aq, I, ar, bB, as, bC int32
	var at, bD, au, bE, bF, bG, g, bH, av, aw, bI, ax, bJ, bK, ay, J int32
	var bL, bM, az, n, bN, bO, bP, aA, aB, o, aC, aD, p, aE, aF, q int32
	var aG, aH, r, aI, aJ, s, aK, aL, t, aM, aN, aO, bQ, bR, K, bS int32
	var bT, aP, bU, bV, L, bW, bX, d, bY, N, O, P, Q, R, S, T int32
	var c, bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, aQ, aR, aS, aT, ck, U, cl, j, aU, aV int32
	var cm, cn, co, aW, h, i, aX, cp, aY, cq, cr, V, cs, ct, aZ, cu int32
	var a0, cv, cw, cx, cy, W, a1, a2, a3, a4, a5, u, a6, a7, e, v int32
	var a8, a9, w, ba, bb, x, bc, bd, y, be, bf, z, bg, bh, A, bi int32
	var bj, B, bk, bl, k int32
	var X, cz, cA, cB, cC int64
	_ = bP
	Y = 0
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	X = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	l = m.G1
	cz = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cC
	if l3 == Y {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C <= -1 {
		goto a
	}
	if C == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	Z = 0
	bn = m.G1
	bo = Fn1434(m, l3, l1+l2<<2, b+32, b+64, Z, C, bn+11407)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < Z {
		goto A
	}
	if f != 0 {
		D = f
		goto B
	}
	bp = m.G10
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto C
	}
	bq = m.G10
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
C:
	ab = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ab
	D = ab
B:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ac != 0 {
		E = ac
		goto D
	}
	br = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ad {
		goto E
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad + 1
E:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ae
	E = ae
D:
	af = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if af != 0 {
		F = af
		goto F
	}
	bt = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto G
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
G:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ah
	F = ah
F:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ai != 0 {
		G = ai
		goto H
	}
	bv = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aj {
		goto I
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aj + 1
I:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ak
	G = ak
H:
	al = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if al != 0 {
		H = al
		goto J
	}
	bx = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < am {
		goto K
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = am + 1
K:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	H = an
J:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ao != 0 {
		I = ao
		goto L
	}
	bz = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ap {
		goto M
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ap + 1
M:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	I = aq
L:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ar != 0 {
		N = E
		O = D
		P = ar
		Q = F
		R = G
		S = H
		T = I
		goto u
	}
	bB = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < as {
		goto N
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = as + 1
N:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	N = E
	O = D
	P = at
	Q = F
	R = G
	S = H
	T = I
u:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[13])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, O)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[14])))
	b4 = m.Env.PyDict_SetItem(m, c, b3, N)
	a = m.M
	if b4 < 0 {
		goto b
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[15])))
	b7 = m.Env.PyDict_SetItem(m, c, b6, Q)
	a = m.M
	if b7 < 0 {
		goto b
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[16])))
	ca = m.Env.PyDict_SetItem(m, c, b9, R)
	a = m.M
	if ca < 0 {
		goto b
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[17])))
	cd = m.Env.PyDict_SetItem(m, c, cc, S)
	a = m.M
	if cd < 0 {
		goto b
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[18])))
	cg = m.Env.PyDict_SetItem(m, c, cf, T)
	a = m.M
	if cg < 0 {
		goto b
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[19])))
	cj = m.Env.PyDict_SetItem(m, c, ci, P)
	a = m.M
	if 0 <= cj {
		goto O
	}
b:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aS = m.G1
	Fn1222(m, aS+11389, 317, aS+1806)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < be {
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bf
	if bf != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto l
	}
	bi = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bi {
		goto l
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bj
	if bj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		k = e
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bk {
		k = e
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bl
	if bl != 0 {
		k = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = e
d:
	m.G0 = b + 96
	return k
v:
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bS
	if 1073741823 < K {
		goto P
	}
	bT = m.G5
	aP = K + 1
	*(*int32)(unsafe.Add(a, uint32(bT))) = aP
	L = aP
Q:
	bW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	if 1073741823 < L {
		goto R
	}
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(bX))) = L + 1
R:
	d = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	bY = m.G10
	N = d
	O = bY
	P = d
	Q = d
	R = d
	S = d
	T = d
	goto u
w:
	bQ = m.G5
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	K = bR
	goto v
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto m
	}
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto m
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto n
	}
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto o
	}
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto o
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto r
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aO = m.G1
	Fn1222(m, aO+11389, 306, aO+1806)
	a = m.M
	k = 0
	goto d
A:
	if f == 0 {
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto a
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 11407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	bN = m.G12
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, n+104287, b)
	a = m.M
	goto a
s:
	if l2 != 0 {
		goto t
	}
	bD = m.G10
	au = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < au {
		goto S
	}
	bE = m.G10
	*(*int32)(unsafe.Add(a, uint32(bE))) = au + 1
S:
	bF = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bF
	bG = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bG)))
	if g < 1073741824 {
		goto T
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bH
U:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aw
	bI = *(*int32)(unsafe.Add(a, uint32(aw)))
	J = bI
V:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bL
	if 1073741823 < J {
		goto w
	}
	bM = m.G5
	az = J + 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = az
	K = az
	goto v
W:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	if g < 1073741822 {
		goto X
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bJ
	goto w
T:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	if g != 1073741823 {
		goto W
	}
	goto U
X:
	bK = m.G5
	ay = g + 3
	*(*int32)(unsafe.Add(a, uint32(bK))) = ay
	J = ay
	goto V
P:
	bU = m.G5
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	L = bV
	goto Q
O:
	aT = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[20])))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[21])))
	cl = *(*int32)(unsafe.Add(a, uint32(U)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ck, U, cl)
	a = m.M
	if j == 0 {
		goto Y
	}
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		h = j
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aU + 1
	h = j
x:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aX = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	aY = b + 32 | 4
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[23])))
	cr = m.G8
	V = *(*int32)(unsafe.Add(a, uint32(cr)+4))
	if cq != V {
		goto aa
	}
	aZ = 24
ab:
	cu = m.G8
	a0 = *(*int32)(unsafe.Add(a, uint32(cu+aZ)))
	if a0 == 0 {
		goto y
	}
	cv = m.G8
	cw = m.T0[a0].(func(*base.Module, int32, int32, int32, int32) int32)(m, cv, aY, -2147483645, 0)
	a = m.M
	W = cw
ac:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	if W == 0 {
		goto c
	}
	u = W
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		e = u
		goto f
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		e = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = u
	goto f
c:
	a5 = m.G1
	Fn1222(m, a5+11389, 318, a5+1806)
	a = m.M
	u = 0
	goto ad
Y:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ae
	}
	cm = m.G16
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aV, cn)
	a = m.M
	if co == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aW = Fn1225(m, U)
	a = m.M
	if aW == 0 {
		goto c
	}
	h = aW
	goto x
Z:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	if a4 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
y:
	cx = m.G8
	cy = m.Env.PyObject_VectorcallDict(m, cx, aY, int32(-2147483645), int32(0))
	a = m.M
	W = cy
	goto ac
aa:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(V)+85)))
	if cs&8 == 0 {
		goto y
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)+28))
	aZ = ct
	goto ab
}
func Fn1505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, U, bo, A, V, I, W, J, X, bp, bq, K, Y, L, Z int32
	var B, br, bs, bt, bu, bv, aa, N, O, ab, bw, ac, ad, P, s, t int32
	var bx, by, bz, bA, ae, af, bB, c, bC, Q, bD, x, ag, ah, bE, bF int32
	var bG, ai, d, bH, aj, bI, ak, bJ, bK, e, R, bL, al, bM, am, bN int32
	var bO, f, bP, an, bQ, ao, bR, bS, h, bT, ap, bU, aq, bV, bW, i int32
	var bX, ar, bY, as, bZ, b0, j, b1, b2, S, T, at, au, av, aw, u int32
	var ax, g, ay, b3, k, az, C, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY int32
	var aZ, a0, v, l, n, o, p, q, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, r, bd, w, D, be, bf, E, bg, bh, y, F, b4 int32
	var b5, b6, G, bi, bj, H, bk, bl, bm, z int32
	var b7 int64
	_, _ = bt, b6
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	U = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto p
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto q
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21920
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+104287, b)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	bm = m.G1
	Fn1222(m, bm+95738, 684, bm+1806)
	a = m.M
	z = 0
e:
	m.G0 = b + 96
	return z
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 96072
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	b4 = m.G12
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+104287, b+32)
	a = m.M
	goto c
I:
	y = s + 2
	goto b
J:
	y = s + 3
	goto b
f:
	af = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[26])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if x == 0 {
		goto K
	}
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		d = x
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
	d = x
r:
	bH = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[14])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ak == 0 {
		goto L
	}
	bJ = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = bJ
M:
	R = 0
	if e != 0 {
		goto N
	}
	aX = 688
O:
	aY = aX
	aZ = 0
P:
	a0 = 0
	v = d
	l = aY
	n = aZ
	o = a0
	p = a0
	q = R
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto s
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if e == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a5 {
		goto j
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a6
	if a6 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	if q == 0 {
		r = l
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		r = l
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bc
	if bc != 0 {
		r = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	r = l
a:
	bd = m.G1
	Fn1222(m, bd+95738, r, bd+1806)
	a = m.M
	w = 0
t:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto m
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		z = w
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		z = w
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		z = w
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	z = w
	goto e
u:
	aa = (2 - l2) & 3
	if aa == 0 {
		P = l2
		goto Q
	}
	N = l2
	O = b + 56 + l2<<2
	ab = aa
R:
	bw = *(*int32)(unsafe.Add(a, uint32(O)))
	if bw == 0 {
		y = N
		goto b
	}
	ac = N + 1
	ad = ab + -1
	if ad != 0 {
		N = ac
		O = O + 4
		ab = ad
		goto R
	}
	P = ac
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	s = P
	t = b + 56 + P<<2
S:
	bx = *(*int32)(unsafe.Add(a, uint32(t)))
	if bx == 0 {
		y = s
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if by != 0 {
		goto T
	}
	y = s + 1
	goto b
F:
	bu = m.G1
	bv = Fn1434(m, l3, V, b+64, b+56, l2, A, bu+96072)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto u
p:
	if l2 != 2 {
		goto H
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	bp = m.G1
	bq = Fn1434(m, l3, V, b+64, b+56, l2, A, bp+96072)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
G:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto q
T:
	bz = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if bz == 0 {
		goto I
	}
	bA = *(*int32)(unsafe.Add(a, uint32(t+12)))
	if bA == 0 {
		goto J
	}
	ae = s + 4
	if ae != 2 {
		s = ae
		t = t + 16
		goto S
	}
	goto f
K:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	bE = m.G16
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ah, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	r = 686
	goto a
v:
	ai = Fn1225(m, Q)
	a = m.M
	if ai != 0 {
		d = ai
		goto r
	}
	r = 686
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
L:
	bK = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bK
	goto M
N:
	bL = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[16])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if am == 0 {
		goto Z
	}
	bN = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	f = bN
aa:
	if f != 0 {
		goto ab
	}
	aX = 689
	goto O
Z:
	bO = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	f = bO
	goto aa
ab:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[15])))
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if ao == 0 {
		goto ac
	}
	bR = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	h = bR
ad:
	if h != 0 {
		goto ae
	}
	aY = 690
	aZ = f
	goto P
ac:
	bS = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	h = bS
	goto ad
ae:
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aq == 0 {
		goto af
	}
	bV = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, c, ap)
	a = m.M
	i = bV
ag:
	if i != 0 {
		goto ah
	}
	v = d
	l = 691
	n = f
	o = h
	p = 0
	q = R
	goto h
af:
	bW = m.Env.PyObject_GetAttr(m, c, ap)
	a = m.M
	i = bW
	goto ag
ah:
	bX = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[18])))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if as == 0 {
		goto ai
	}
	bZ = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = bZ
aj:
	if j != 0 {
		goto ak
	}
	v = d
	l = 692
	n = f
	o = h
	p = i
	q = R
	goto h
ai:
	b0 = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = b0
	goto aj
ak:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G21
	if b1 == b2 {
		goto al
	}
	u = d
	ax = b + 64 | 4
	g = 0
	ay = -2147483647
am:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = g
	b3 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[27])))
	if k == 0 {
		goto an
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ao:
	C = m.Env.PyObject_Vectorcall(m, u, ax, ay, k)
	a = m.M
	if g == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if C != 0 {
		goto ap
	}
	r = 686
	goto a
al:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
aq:
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
ar:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto D
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = S
	ax = b + 64
	g = T
	ay = 2
	goto am
an:
	if g == 0 {
		goto o
	}
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto o
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	v = u
	l = 686
	n = f
	o = h
	p = i
	q = j
	goto h
ap:
	aQ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aQ {
		goto E
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aR
	if aR != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
E:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		w = aS
		goto t
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	w = aU
	goto t
}
func Fn1520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bi, b, l, C, W, bj, bk, g, bl, X, bm, Y, D, Z, bn int32
	var aa, bo, ab, E, ac, bp, ad, bq, ae, F, af, br, ag, bs, ah, G int32
	var ai, bt, aj, bu, ak, H, al, bv, am, bw, an, I, ao, bx, ap, by int32
	var aq, bz, d, bA, ar, bB, as, bC, at, bD, au, bE, av, bF, aw, bG int32
	var e, n, bH, bI, bJ, ax, ay, o, az, aA, p, aB, aC, q, aD, aE int32
	var r, aF, aG, s, aH, aI, t, aJ, aK, aL, J, K, L, N, O, P int32
	var Q, c, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX int32
	var bY, bZ, b0, b1, b2, b3, b4, aM, aN, aO, aP, b5, R, b6, j, aQ int32
	var aR, b7, b8, b9, aS, h, i, aT, ca, aU, cb, cc, S, cd, ce, aV int32
	var cf, aW, cg, ch, ci, cj, T, aX, aY, aZ, a0, a1, u, a2, a3, f int32
	var v, a4, a5, w, a6, a7, x, a8, a9, y, ba, bb, z, bc, bd, A int32
	var be, bf, B, bg, bh, k int32
	var U, ck, cl, cm, cn int64
	_ = bJ
	V = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = V
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	l = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = cn
	if l3 == V {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C <= -1 {
		goto a
	}
	if C == 0 {
		goto s
	}
	if l2 != 0 {
		goto t
	}
	W = 0
	bj = m.G1
	bk = Fn1434(m, l3, l1+l2<<2, b+32, b+64, W, C, bj+44144)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk < W {
		goto z
	}
	if g != 0 {
		D = g
		goto A
	}
	bl = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < X {
		goto B
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = X + 1
B:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Y
	D = Y
A:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Z != 0 {
		E = Z
		goto C
	}
	bn = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < aa {
		goto D
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = aa + 1
D:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	E = ab
C:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ac != 0 {
		F = ac
		goto E
	}
	bp = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ad {
		goto F
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = ad + 1
F:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ae
	F = ae
E:
	af = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if af != 0 {
		G = af
		goto G
	}
	br = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ag {
		goto H
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ag + 1
H:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ah
	G = ah
G:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ai != 0 {
		H = ai
		goto I
	}
	bt = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < aj {
		goto J
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = aj + 1
J:
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	H = ak
I:
	al = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if al != 0 {
		I = al
		goto K
	}
	bv = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < am {
		goto L
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = am + 1
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	I = an
K:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ao != 0 {
		J = E
		K = D
		L = ao
		N = F
		O = G
		P = H
		Q = I
		goto u
	}
	bx = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ap {
		goto M
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ap + 1
M:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aq
	J = E
	K = D
	L = aq
	N = F
	O = G
	P = H
	Q = I
u:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto e
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[14])))
	bM = m.Env.PyDict_SetItem(m, c, bL, K)
	a = m.M
	if bM < 0 {
		goto b
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[15])))
	bP = m.Env.PyDict_SetItem(m, c, bO, J)
	a = m.M
	if bP < 0 {
		goto b
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[16])))
	bS = m.Env.PyDict_SetItem(m, c, bR, N)
	a = m.M
	if bS < 0 {
		goto b
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[17])))
	bV = m.Env.PyDict_SetItem(m, c, bU, O)
	a = m.M
	if bV < 0 {
		goto b
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[32])))
	bY = m.Env.PyDict_SetItem(m, c, bX, P)
	a = m.M
	if bY < 0 {
		goto b
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[33])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, Q)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[18])))
	b4 = m.Env.PyDict_SetItem(m, c, b3, L)
	a = m.M
	if 0 <= b4 {
		goto N
	}
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	aO = m.G1
	Fn1222(m, aO+44126, 755, aO+1806)
	a = m.M
	f = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if v == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if w == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto i
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto i
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		k = f
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		k = f
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		k = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = f
d:
	m.G0 = b + 96
	return k
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if o == 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < az {
		goto m
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if p == 0 {
		goto n
	}
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto n
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if q == 0 {
		goto o
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if r == 0 {
		goto p
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto p
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if s == 0 {
		goto q
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto q
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if t == 0 {
		goto r
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aL = m.G1
	Fn1222(m, aL+44126, 743, aL+1806)
	a = m.M
	k = 0
	goto d
z:
	if g == 0 {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 44144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21920
	bH = m.G12
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, n+104287, b)
	a = m.M
	goto a
s:
	if l2 != 0 {
		goto t
	}
	bz = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(bz)))
	if d < 1073741824 {
		goto O
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
P:
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
Q:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bC
R:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bD
S:
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
T:
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
v:
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	J = e
	K = e
	L = e
	N = e
	O = e
	P = e
	Q = e
	goto u
U:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = d + 6
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	if 1073741817 < d {
		goto v
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = d + 7
	goto v
V:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = d + 5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	if d != 1073741819 {
		goto U
	}
	goto T
W:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = d + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	if d < 1073741820 {
		goto V
	}
	goto S
X:
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = d + 3
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	if d != 1073741821 {
		goto W
	}
	goto R
Y:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = d + 2
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = as
	if d < 1073741822 {
		goto X
	}
	goto Q
O:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar
	if d != 1073741823 {
		goto Y
	}
	goto P
N:
	aP = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[20])))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
	b6 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, b5, R, b6)
	a = m.M
	if j == 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		h = j
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
	h = j
w:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	aT = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	aU = b + 32 | 4
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[23])))
	cc = m.G8
	S = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if cb != S {
		goto ab
	}
	aV = 24
ac:
	cf = m.G8
	aW = *(*int32)(unsafe.Add(a, uint32(cf+aV)))
	if aW == 0 {
		goto x
	}
	cg = m.G8
	ch = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, cg, aU, -2147483645, 0)
	a = m.M
	T = ch
ad:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	if T == 0 {
		goto c
	}
	u = T
ae:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		f = u
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		f = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = u
	goto f
c:
	a1 = m.G1
	Fn1222(m, a1+44126, 757, a1+1806)
	a = m.M
	u = 0
	goto ae
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto af
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aR, b8)
	a = m.M
	if b9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aS = Fn1225(m, R)
	a = m.M
	if aS == 0 {
		goto c
	}
	h = aS
	goto w
aa:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto c
x:
	ci = m.G8
	cj = m.Env.PyObject_VectorcallDict(m, ci, aU, int32(-2147483645), int32(0))
	a = m.M
	T = cj
	goto ad
ab:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if cd&8 == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(S)+28))
	aV = ce
	goto ac
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, V, a3, w, W, E, X, F, Y, a4, a5, G, Z, H, aa int32
	var x, a6, a7, a8, a9, ba, ab, I, J, ac, bb, ad, ae, K, j, k int32
	var bc, bd, be, bf, af, bg, ag, h, g, bh, ah, bi, bj, i, ai, aj int32
	var ak, al, am, an, ao, ap, bk, bl, d, aq, ar, as, L, bm, bn, c int32
	var at, au, o, bo, av, bp, bq, br, N, bs, bt, aw, bu, bv, ax, bw int32
	var y, O, ay, az, aA, aB, p, bx, aC, P, Q, R, by, bz, S, aD int32
	var bA, T, bB, bC, aE, bD, bE, bF, bG, bH, bI, bJ, bK, aF, bL, bM int32
	var aG, bN, bO, bP, bQ, bR, bS, aH, bT, bU, bV, bW, bX, bY, aI, U int32
	var bZ, b0, l, aJ, e, aK, aL, aM, aN, q, r, n, aO, aP, aQ, aR int32
	var aS, f, z, aT, aU, A, aV, aW, s, B, b1, b2, b3, C, aX, aY int32
	var D, aZ, a0, a1, t int32
	var b4 int64
	var b5, b6, u, v float64
	_, _ = a8, b3
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	V = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto g
	}
	if w == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21920
	a6 = m.G12
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+104287, b)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	a1 = m.G1
	Fn1222(m, a1+89905, 869, a1+1806)
	a = m.M
	t = 0
i:
	m.G0 = b + 80
	return t
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 90028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21920
	b1 = m.G12
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+104287, b+32)
	a = m.M
	goto g
C:
	s = j + 2
	goto e
D:
	s = j + 3
	goto e
j:
	bg = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[38])))
	h = *(*int32)(unsafe.Add(a, uint32(b)+76))
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ah == 0 {
		goto E
	}
	bi = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	i = bi
F:
	if i == 0 {
		goto f
	}
	ai = m.Env.PyObject_IsInstance(m, h, i)
	a = m.M
	if ai != -1 {
		goto G
	}
	r = i
	n = 0
r:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	if n == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	aS = m.G1
	Fn1222(m, aS+89905, 870, aS+1806)
	a = m.M
	f = 0
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		t = f
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		t = f
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		t = f
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	t = f
	goto i
t:
	ab = (2 - l2) & 3
	if ab == 0 {
		K = l2
		goto H
	}
	I = l2
	J = b + 72 + l2<<2
	ac = ab
I:
	bb = *(*int32)(unsafe.Add(a, uint32(J)))
	if bb == 0 {
		s = I
		goto e
	}
	ad = I + 1
	ae = ac + -1
	if ae != 0 {
		I = ad
		J = J + 4
		ac = ae
		goto I
	}
	K = ad
H:
	if uint32(l2+1) < 3 {
		goto j
	}
	j = K
	k = b + 72 + K<<2
J:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if bc == 0 {
		s = j
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bd != 0 {
		goto K
	}
	s = j + 1
	goto e
z:
	a9 = m.G1
	ba = Fn1434(m, l3, W, b+56, b+72, l2, w, a9+90028)
	a = m.M
	if ba < 0 {
		goto g
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto j
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	a4 = m.G1
	a5 = Fn1434(m, l3, W, b+56, b+72, l2, w, a4+90028)
	a = m.M
	if a5 < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto t
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto q
K:
	be = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bf == 0 {
		goto D
	}
	af = j + 4
	if af != 2 {
		j = af
		k = k + 16
		goto J
	}
	goto j
E:
	bj = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	i = bj
	goto F
G:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if ai != 0 {
		goto P
	}
	al = m.G10
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto d
	}
	an = m.G10
	*(*int32)(unsafe.Add(a, uint32(an))) = am + 1
	f = an
	goto d
P:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ao + 1
Q:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bl, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto v
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	if d == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
R:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	c = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), L)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto w
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	if c == 0 {
		r = d
		n = L
		goto r
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bo = m.G29
	if o != bo {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G29
	if av != bp {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bq = m.G9
	if base.F64_ne(b6, b5) != 0 {
		goto b
	}
	e = bq
a:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		f = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		f = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = e
	goto d
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
	e = l
	goto a
n:
	b0 = m.G10
	l = b0
	goto m
o:
	bZ = m.G9
	if U == 0 {
		l = bZ
		goto m
	}
	goto n
c:
	aI = m.Env.PyObject_RichCompare(m, d, c, int32(2))
	a = m.M
	if aI != 0 {
		e = aI
		goto a
	}
	r = d
	n = c
	goto r
U:
	bX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = bX - bY
	goto o
V:
	bE = m.G27
	if o != bE {
		goto W
	}
	bF = m.G9
	if d == c {
		e = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G27
	if bG != bH {
		goto c
	}
	bI = m.G10
	bJ = m.G9
	bK = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bK != 0 {
		goto X
	}
	aF = bI
Y:
	e = aF
	goto a
b:
	bD = m.G10
	e = bD
	goto a
S:
	bu = m.G28
	if o != bu {
		goto V
	}
	bv = m.G9
	if d == c {
		e = bv
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G28
	if ax != bw {
		goto Z
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != O {
		goto aa
	}
	p = int32(uint32(y) >> 3)
ab:
	bx = m.G9
	if p == 0 {
		l = bx
		goto m
	}
	if p == 1 {
		goto U
	}
	aC = p<<2 + 8
	P = d + aC
	Q = p
	R = c + aC
ac:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	S = by - bz
	if uint32(Q) < 2 {
		U = S
		goto o
	}
	aD = -4
	if S == 0 {
		P = P + aD
		Q = Q + -1
		R = R + aD
		goto ac
	}
	U = S
	goto o
T:
	br = m.G28
	if av != br {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = m.G9
	if base.F64_ne(u, base.F64_convert_i32_s(bs*(1-N&3))) != 0 {
		goto b
	}
	e = bt
	goto a
ad:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(u)<<1) {
		goto b
	}
	aw = N & 3
	if base.F64_ge(u, float64(0)) == 0 {
		goto ae
	}
	if 1 < uint32(aw) {
		goto b
	}
	if base.F64_lt(u, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
ae:
	if aw == 0 {
		goto b
	}
	if base.F64_gt(u, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
Z:
	bA = m.G29
	if ax != bA {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(T) {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = m.G9
	if base.F64_ne(v, base.F64_convert_i32_s(bB*(1-T&3))) != 0 {
		goto b
	}
	e = bC
	goto a
aa:
	ay = 3
	az = y & ay
	if az != O&ay {
		goto n
	}
	aA = 3
	aB = int32(uint32(y) >> (uint(aA) % 32))
	if base.B2i32(aB-int32(uint32(O)>>(uint(aA)%32)) != 0)&base.B2i32(az != 1) != 0 {
		goto n
	}
	p = aB
	goto ab
af:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto b
	}
	aE = T & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aE) {
		goto b
	}
	if base.F64_lt(v, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
ag:
	if aE == 0 {
		goto b
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
W:
	bL = m.G35
	if o != bL {
		goto ah
	}
	bM = m.G9
	if d == c {
		e = bM
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G35
	if aG != bN {
		goto ai
	}
	bO = Fn1533(m, d, c)
	a = m.M
	e = bO
	goto a
X:
	aF = bJ
	goto Y
ah:
	bR = m.G36
	if o != bR {
		goto c
	}
	bS = m.G9
	if d == c {
		e = bS
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G36
	if aH != bT {
		goto aj
	}
	bU = Fn1535(m, d, c)
	a = m.M
	e = bU
	goto a
ai:
	bP = m.G36
	if aG != bP {
		goto c
	}
	bQ = Fn1534(m, d, c)
	a = m.M
	e = bQ
	goto a
aj:
	bV = m.G35
	if aH != bV {
		goto c
	}
	bW = Fn1536(m, d, c)
	a = m.M
	e = bW
	goto a
}
func Fn2852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, l, D, E, ac, F, bu, bv, ad, bw, ae, bx, af, G int32
	var ag, by, ah, bz, ai, H, aj, bA, ak, bB, al, I, am, bC, an, bD int32
	var ao, J, ap, bE, aq, bF, ar, K, as, bG, at, bH, au, L, bI, n int32
	var bJ, bK, bL, o, av, aw, N, ax, bM, h, bN, ay, az, bO, aA, bP int32
	var bQ, aB, O, bR, bS, aC, p, bT, bU, bV, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, v, aN, aO, aP, bW, bX, P int32
	var bY, bZ, aQ, b0, b1, Q, b2, b3, f, R, S, T, U, V, W, aR int32
	var b4, b5, X, b6, i, aS, aT, b7, b8, b9, aU, d, ca, cb, Y, Z int32
	var aV, aW, aX, aY, c, e, aZ, a0, a1, cc, g, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, j, w, bf, bg, x, bh, bi, y int32
	var bj, bk, z, bl, bm, A, bn, bo, B, bp, bq, C, br, bs, k int32
	var aa, cd, ce, cf, cg int64
	_, _ = bL, bV
	ab = 0
	bt = m.G0
	b = bt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == ab {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 66115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+104287, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = m.G1
	Fn2648(m, aP+66089, 3483, aP+2613)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if i == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
	d = i
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G21
	if ca == cb {
		goto E
	}
	c = 0
	e = d
	aZ = b + 96 | 4
	a0 = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[47])))
	if g == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
H:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, g)
	a = m.M
	if c == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if a3 == 0 {
		goto a
	}
	j = a3
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		k = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		k = j
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = j
	goto c
y:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if 1073741823 < P {
		goto J
	}
	bZ = m.G5
	aQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aQ
	Q = aQ
K:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	if 1073741823 < Q {
		goto L
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q + 1
L:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto k
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto y
t:
	if l2 != 1 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bM = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h < 1073741824 {
		goto N
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bO
P:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if 1073741823 < O {
		goto z
	}
	bS = m.G5
	aC = O + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	P = aC
	goto y
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	F = 0
	bu = m.G1
	bv = Fn2754(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+66115, F)
	a = m.M
	if bv < F {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		G = ad
		goto Q
	}
	bw = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto R
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	G = af
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		H = ag
		goto S
	}
	by = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ah {
		goto T
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	H = ai
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		I = aj
		goto U
	}
	bA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ak {
		goto V
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	I = al
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		J = am
		goto W
	}
	bC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	J = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		K = ap
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	K = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		L = as
		goto aa
	}
	bG = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < at {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	L = au
aa:
	if l2 != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+104287, b+32)
	a = m.M
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto u
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if h < 1073741822 {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	goto z
N:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if h != 1073741823 {
		goto ad
	}
	goto O
ae:
	bQ = m.G5
	aB = h + 3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aB
	O = aB
	goto P
J:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto K
a:
	be = m.G1
	Fn2648(m, be+66089, 3511, be+2613)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn2664(m, X)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto v
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	c = Z
	e = Y
	aZ = b + 96
	a0 = 1
	goto F
G:
	if c == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, l, D, E, ac, F, bu, bv, ad, bw, ae, bx, af, G int32
	var ag, by, ah, bz, ai, H, aj, bA, ak, bB, al, I, am, bC, an, bD int32
	var ao, J, ap, bE, aq, bF, ar, K, as, bG, at, bH, au, L, bI, n int32
	var bJ, bK, bL, o, av, aw, N, ax, bM, h, bN, ay, az, bO, aA, bP int32
	var bQ, aB, O, bR, bS, aC, p, bT, bU, bV, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, v, aN, aO, aP, bW, bX, P int32
	var bY, bZ, aQ, b0, b1, Q, b2, b3, f, R, S, T, U, V, W, aR int32
	var b4, b5, X, b6, i, aS, aT, b7, b8, b9, aU, d, ca, cb, Y, Z int32
	var aV, aW, aX, aY, c, e, aZ, a0, a1, cc, g, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, j, w, bf, bg, x, bh, bi, y int32
	var bj, bk, z, bl, bm, A, bn, bo, B, bp, bq, C, br, bs, k int32
	var aa, cd, ce, cf, cg int64
	_, _ = bL, bV
	ab = 0
	bt = m.G0
	b = bt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == ab {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 66402
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+104287, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = m.G1
	Fn2648(m, aP+66376, 3615, aP+2613)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if i == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
	d = i
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G21
	if ca == cb {
		goto E
	}
	c = 0
	e = d
	aZ = b + 96 | 4
	a0 = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[53])))
	if g == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
H:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, g)
	a = m.M
	if c == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if a3 == 0 {
		goto a
	}
	j = a3
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		k = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		k = j
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = j
	goto c
y:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if 1073741823 < P {
		goto J
	}
	bZ = m.G5
	aQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aQ
	Q = aQ
K:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	if 1073741823 < Q {
		goto L
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q + 1
L:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto k
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto y
t:
	if l2 != 1 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bM = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h < 1073741824 {
		goto N
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bO
P:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if 1073741823 < O {
		goto z
	}
	bS = m.G5
	aC = O + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	P = aC
	goto y
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	F = 0
	bu = m.G1
	bv = Fn2754(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+66402, F)
	a = m.M
	if bv < F {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		G = ad
		goto Q
	}
	bw = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto R
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	G = af
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		H = ag
		goto S
	}
	by = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ah {
		goto T
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	H = ai
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		I = aj
		goto U
	}
	bA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ak {
		goto V
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	I = al
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		J = am
		goto W
	}
	bC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	J = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		K = ap
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	K = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		L = as
		goto aa
	}
	bG = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < at {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	L = au
aa:
	if l2 != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 66402
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+104287, b+32)
	a = m.M
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto u
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if h < 1073741822 {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	goto z
N:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if h != 1073741823 {
		goto ad
	}
	goto O
ae:
	bQ = m.G5
	aB = h + 3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aB
	O = aB
	goto P
J:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto K
a:
	be = m.G1
	Fn2648(m, be+66376, 3643, be+2613)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn2664(m, X)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto v
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	c = Z
	e = Y
	aZ = b + 96
	a0 = 1
	goto F
G:
	if c == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bo, b, h, I, J, ac, K, ad, L, bp, bq, ae, br, af, bs int32
	var ag, l, ah, bt, ai, bu, aj, n, ak, bv, al, bw, am, o, an, bx int32
	var ao, by, ap, p, aq, bz, ar, bA, as, q, at, bB, au, bC, av, r int32
	var aw, bD, ax, bE, ay, s, az, bF, aA, bG, aB, t, aC, bH, aD, bI int32
	var aE, u, bJ, N, bK, O, aF, P, aG, bL, i, bM, aH, aI, bN, aJ int32
	var bO, bP, aK, Q, bQ, bR, aL, v, bS, bT, bU, bV, bW, R, bX, bY int32
	var aM, bZ, b0, S, b1, b2, aN, b3, b4, T, b5, b6, aO, b7, b8, U int32
	var b9, ca, aP, cb, cc, V, cd, ce, c, w, x, y, z, A, B, C int32
	var D, E, aQ, cf, cg, ch, W, ci, j, aR, aS, cj, ck, cl, aT, e int32
	var cm, cn, X, Y, aU, aV, aW, aX, f, d, aY, aZ, a0, co, g, a1 int32
	var a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, Z, F, bf int32
	var bg, bh, bi, G, cp, cq, cr, aa, H, bj, bk, bl, bm, bn int32
	var k, cs, ct, cu, cv, cw, cx int64
	_, _ = bU, cr
	ab = 0
	bo = m.G0
	b = bo - 176
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	h = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	if l3 == ab {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto h
	}
	switch l2 {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 66188
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21920
	bS = m.G12
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, v+104287, b)
	a = m.M
c:
	aa = 0
t:
	H = *(*int32)(unsafe.Add(a, uint32(b+64+aa)))
	if H == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
d:
	bl = aa + 4
	if bl != 44 {
		aa = bl
		goto t
	}
	bm = m.G1
	Fn2648(m, bm+66162, 3845, bm+2613)
	a = m.M
	bn = 0
u:
	m.G0 = b + 176
	return bn
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 66188
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21920
	cp = m.G12
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, G+104287, b+32)
	a = m.M
	goto c
b:
	aQ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[44])))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[45])))
	ci = *(*int32)(unsafe.Add(a, uint32(W)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, ch, W, ci)
	a = m.M
	if j == 0 {
		goto v
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		e = j
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aR + 1
	e = j
l:
	cm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cn = m.G21
	if cm == cn {
		goto w
	}
	f = e
	d = 0
	aY = b + 112 | 4
	aZ = -2147483648
x:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = cf
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cg
	a0 = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	g = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[61])))
	if g == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
z:
	a2 = m.Env.PyObject_Vectorcall(m, f, aY, aZ, g)
	a = m.M
	if d == 0 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto e
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if a2 == 0 {
		goto a
	}
	be = a2
A:
	Z = 0
B:
	F = *(*int32)(unsafe.Add(a, uint32(b+64+Z)))
	if F == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
f:
	bh = Z + 4
	if bh != 44 {
		Z = bh
		goto B
	}
	bn = be
	goto u
o:
	bX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	if 1073741823 < R {
		goto C
	}
	bY = m.G5
	aM = R + 1
	*(*int32)(unsafe.Add(a, uint32(bY))) = aM
	S = aM
D:
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b1
	if 1073741823 < S {
		goto E
	}
	b2 = m.G5
	aN = S + 1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aN
	T = aN
F:
	b5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b5
	if 1073741823 < T {
		goto G
	}
	b6 = m.G5
	aO = T + 1
	*(*int32)(unsafe.Add(a, uint32(b6))) = aO
	U = aO
H:
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b9
	if 1073741823 < U {
		goto I
	}
	ca = m.G5
	aP = U + 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = aP
	V = aP
J:
	cd = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cd
	if 1073741823 < V {
		goto K
	}
	ce = m.G5
	*(*int32)(unsafe.Add(a, uint32(ce))) = V + 1
K:
	c = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	w = c
	x = c
	y = c
	z = c
	A = c
	B = c
	C = c
	D = c
	E = c
	goto b
p:
	bV = m.G5
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	R = bW
	goto o
h:
	if l2 != 2 {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aF = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aF {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aF + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aG {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bL = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(bL)))
	if i < 1073741824 {
		goto N
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bM
O:
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aI
	bN = *(*int32)(unsafe.Add(a, uint32(aI)))
	Q = bN
P:
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	if 1073741823 < Q {
		goto p
	}
	bR = m.G5
	aL = Q + 1
	*(*int32)(unsafe.Add(a, uint32(bR))) = aL
	R = aL
	goto o
i:
	L = 0
	bp = m.G1
	bq = Fn2754(m, l3, l1+l2<<2, b+112, L, b+64, l2, I, bp+66188, L)
	a = m.M
	if bq < L {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		l = ae
		goto Q
	}
	br = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < af {
		goto R
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = af + 1
R:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	l = ag
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		n = ah
		goto S
	}
	bt = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ai {
		goto T
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ai + 1
T:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	n = aj
S:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		o = ak
		goto U
	}
	bv = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < al {
		goto V
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = al + 1
V:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	o = am
U:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		p = an
		goto W
	}
	bx = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ao {
		goto X
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ao + 1
X:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	p = ap
W:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		q = aq
		goto Y
	}
	bz = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ar {
		goto Z
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ar + 1
Z:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	q = as
Y:
	at = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if at != 0 {
		r = at
		goto aa
	}
	bB = m.G5
	au = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < au {
		goto ab
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = au + 1
ab:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	r = av
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if aw != 0 {
		s = aw
		goto ac
	}
	bD = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ax {
		goto ad
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ax + 1
ad:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ay
	s = ay
ac:
	az = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if az != 0 {
		t = az
		goto ae
	}
	bF = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(bF)))
	if 1073741823 < aA {
		goto af
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(bG))) = aA + 1
af:
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aB
	t = aB
ae:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aC != 0 {
		u = aC
		goto ag
	}
	bH = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < aD {
		goto ah
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = aD + 1
ah:
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aE
	u = aE
ag:
	if 1 < uint32(l2) {
		w = l
		x = u
		y = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bJ == 0 {
		bi = l2
		goto k
	}
	N = l2 + 1
	if N == 2 {
		w = l
		x = u
		y = n
		z = o
		A = p
		B = q
		C = r
		D = s
		E = t
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+64+N<<2)))
	if bK == 0 {
		bi = N
		goto k
	}
	w = l
	x = u
	y = n
	z = o
	A = p
	B = q
	C = r
	D = s
	E = t
	goto b
j:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	goto i
r:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto j
ak:
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = i + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aJ
	if i < 1073741822 {
		goto al
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	goto p
N:
	aH = m.G5
	*(*int32)(unsafe.Add(a, uint32(aH))) = i + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aH
	if i != 1073741823 {
		goto ak
	}
	goto O
al:
	bP = m.G5
	aK = i + 3
	*(*int32)(unsafe.Add(a, uint32(bP))) = aK
	Q = aK
	goto P
C:
	bZ = m.G5
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	S = b0
	goto D
E:
	b3 = m.G5
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	T = b4
	goto F
G:
	b7 = m.G5
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	U = b8
	goto H
I:
	cb = m.G5
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	V = cc
	goto J
a:
	bd = m.G1
	Fn2648(m, bd+66162, 3886, bd+2613)
	a = m.M
	be = 0
	goto A
v:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto am
	}
	cj = m.G16
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aS, ck)
	a = m.M
	if cl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aT = Fn2664(m, W)
	a = m.M
	if aT == 0 {
		goto a
	}
	e = aT
	goto l
w:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
ao:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	f = X
	d = Y
	aY = b + 112
	aZ = 1
	goto x
y:
	if d == 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto g
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	bb = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bb {
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bc
	if bc != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
}
func Fn2865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bt, b, l, D, E, ac, F, bu, bv, ad, bw, ae, bx, af, G int32
	var ag, by, ah, bz, ai, H, aj, bA, ak, bB, al, I, am, bC, an, bD int32
	var ao, J, ap, bE, aq, bF, ar, K, as, bG, at, bH, au, L, bI, n int32
	var bJ, bK, bL, o, av, aw, N, ax, bM, h, bN, ay, az, bO, aA, bP int32
	var bQ, aB, O, bR, bS, aC, p, bT, bU, bV, q, aD, aE, r, aF, aG int32
	var s, aH, aI, t, aJ, aK, u, aL, aM, v, aN, aO, aP, bW, bX, P int32
	var bY, bZ, aQ, b0, b1, Q, b2, b3, f, R, S, T, U, V, W, aR int32
	var b4, b5, X, b6, i, aS, aT, b7, b8, b9, aU, d, ca, cb, Y, Z int32
	var aV, aW, aX, aY, c, e, aZ, a0, a1, cc, g, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, be, j, w, bf, bg, x, bh, bi, y int32
	var bj, bk, z, bl, bm, A, bn, bo, B, bp, bq, C, br, bs, k int32
	var aa, cd, ce, cf, cg int64
	_, _ = bL, bV
	ab = 0
	bt = m.G0
	b = bt - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cg
	if l3 == ab {
		goto t
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 72999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 104833
	bT = m.G12
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+104287, b)
	a = m.M
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if q == 0 {
		goto e
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto e
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if r == 0 {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if s == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if t == 0 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if u == 0 {
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto i
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aN {
		goto j
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aO
	if aO != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	aP = m.G1
	Fn2648(m, aP+72973, 4320, aP+2613)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	b6 = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, b5, X, b6)
	a = m.M
	if i == 0 {
		goto D
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		d = i
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
	d = i
v:
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G21
	if ca == cb {
		goto E
	}
	c = 0
	e = d
	aZ = b + 96 | 4
	a0 = -2147483648
F:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b4
	a1 = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[67])))
	if g == 0 {
		goto G
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
H:
	a3 = m.Env.PyObject_Vectorcall(m, e, aZ, a0, g)
	a = m.M
	if c == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto w
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a8 {
		goto x
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if a3 == 0 {
		goto a
	}
	j = a3
I:
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if w == 0 {
		goto m
	}
	bf = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bg
	if bg != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bh {
		goto n
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bi
	if bi != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bj {
		goto o
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bk
	if bk != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto p
	}
	bl = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
p:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto q
	}
	bn = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto r
	}
	bp = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bp {
		goto r
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bq
	if bq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
r:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		k = j
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < br {
		k = j
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bs
	if bs != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	k = j
	goto c
y:
	bY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	if 1073741823 < P {
		goto J
	}
	bZ = m.G5
	aQ = P + 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = aQ
	Q = aQ
K:
	b2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	if 1073741823 < Q {
		goto L
	}
	b3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b3))) = Q + 1
L:
	f = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	R = f
	S = f
	T = f
	U = f
	V = f
	W = f
	goto k
z:
	bW = m.G5
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	P = bX
	goto y
t:
	if l2 != 1 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ax {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ax + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	bM = m.G5
	h = *(*int32)(unsafe.Add(a, uint32(bM)))
	if h < 1073741824 {
		goto N
	}
	bN = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
O:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = az
	bO = *(*int32)(unsafe.Add(a, uint32(az)))
	O = bO
P:
	bR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bR
	if 1073741823 < O {
		goto z
	}
	bS = m.G5
	aC = O + 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	P = aC
	goto y
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if o == 0 {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
u:
	F = 0
	bu = m.G1
	bv = Fn2754(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+72999, F)
	a = m.M
	if bv < F {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ad != 0 {
		G = ad
		goto Q
	}
	bw = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ae {
		goto R
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ae + 1
R:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	G = af
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ag != 0 {
		H = ag
		goto S
	}
	by = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ah {
		goto T
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	H = ai
S:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if aj != 0 {
		I = aj
		goto U
	}
	bA = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ak {
		goto V
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = al
	I = al
U:
	am = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if am != 0 {
		J = am
		goto W
	}
	bC = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < an {
		goto X
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = an + 1
X:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	J = ao
W:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ap != 0 {
		K = ap
		goto Y
	}
	bE = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bE)))
	if 1073741823 < aq {
		goto Z
	}
	bF = m.G5
	*(*int32)(unsafe.Add(a, uint32(bF))) = aq + 1
Z:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ar
	K = ar
Y:
	as = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if as != 0 {
		L = as
		goto aa
	}
	bG = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < at {
		goto ab
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = at + 1
ab:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	L = au
aa:
	if l2 != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bI != 0 {
		R = G
		S = L
		T = H
		U = I
		V = J
		W = K
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 72999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 104833
	bJ = m.G12
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+104287, b+32)
	a = m.M
	goto d
B:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto u
ad:
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = h + 2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	if h < 1073741822 {
		goto ae
	}
	bP = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bP
	goto z
N:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ay
	if h != 1073741823 {
		goto ad
	}
	goto O
ae:
	bQ = m.G5
	aB = h + 3
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aB
	O = aB
	goto P
J:
	b0 = m.G5
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	Q = b1
	goto K
a:
	be = m.G1
	Fn2648(m, be+72973, 4359, be+2613)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G16
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn2664(m, X)
	a = m.M
	if aU == 0 {
		goto a
	}
	d = aU
	goto v
E:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aV = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aV {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aV + 1
ag:
	aW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aW {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aW + 1
ah:
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	c = Z
	e = Y
	aZ = b + 96
	a0 = 1
	goto F
G:
	if c == 0 {
		goto s
	}
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto s
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, l, O, P, ac, Q, ad, R, bt, bu, ae, bv, af, bw int32
	var ag, n, ah, bx, ai, by, aj, o, ak, bz, al, bA, am, p, an, bB int32
	var ao, bC, ap, q, aq, bD, ar, bE, as, r, bF, S, bG, T, at, U int32
	var au, bH, g, bI, av, aw, bJ, ax, bK, bL, ay, V, bM, bN, az, s int32
	var bO, bP, bQ, bR, bS, W, bT, bU, h, t, u, v, w, x, aA, bV int32
	var bW, bX, X, bY, i, aB, aC, bZ, b0, b1, aD, d, b2, b3, Y, Z int32
	var aE, aF, aG, aH, c, e, aI, aJ, aK, b4, f, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, j, y, aY, aZ, z, a0, a1, A int32
	var a2, a3, B, a4, a5, C, a6, a7, D, a8, a9, E, ba, bb, bc, F int32
	var b5, b6, b7, G, bd, be, H, bf, bg, I, bh, bi, J, bj, bk, K int32
	var bl, bm, L, bn, bo, N, bp, bq, br, k int32
	var aa, b8, b9, ca, cb int64
	_, _ = bQ, b7
	ab = 0
	bs = m.G0
	b = bs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	if l3 == ab {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 71939
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, s+104287, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	br = m.G1
	Fn2648(m, br+71913, 4382, br+2613)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 71939
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+104287, b+32)
	a = m.M
	goto e
d:
	aA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[45])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bX, X, bY)
	a = m.M
	if i == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		d = i
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	d = i
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G21
	if b2 == b3 {
		goto G
	}
	c = 0
	e = d
	aI = b + 96 | 4
	aJ = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	f = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[73])))
	if f == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
J:
	aM = m.Env.PyObject_Vectorcall(m, e, aI, aJ, f)
	a = m.M
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aM == 0 {
		goto a
	}
	j = aM
K:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		k = j
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = j
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
A:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if 1073741823 < W {
		goto L
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = W + 1
L:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	t = h
	u = h
	v = h
	w = h
	x = h
	goto d
B:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	W = bS
	goto A
t:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bH = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g < 1073741824 {
		goto O
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
P:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	V = bJ
Q:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if 1073741823 < V {
		goto B
	}
	bN = m.G5
	az = V + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	W = az
	goto A
u:
	R = 0
	bt = m.G1
	bu = Fn2754(m, l3, l1+l2<<2, b+96, R, b+64, l2, O, bt+71939, R)
	a = m.M
	if bu < R {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		n = ae
		goto R
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	n = ag
R:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		o = ah
		goto T
	}
	bx = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ai {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	o = aj
T:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		p = ak
		goto V
	}
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto W
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
W:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	p = am
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		q = an
		goto X
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto Y
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	q = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		r = aq
		goto Z
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	r = as
Z:
	if 1 < uint32(l2) {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bF == 0 {
		bc = l2
		goto w
	}
	S = l2 + 1
	if S == 2 {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bG == 0 {
		bc = S
		goto w
	}
	t = n
	u = r
	v = o
	w = p
	x = q
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto u
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto v
ad:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if g < 1073741822 {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	goto B
O:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if g != 1073741823 {
		goto ad
	}
	goto P
ae:
	bL = m.G5
	ay = g + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = ay
	V = ay
	goto Q
a:
	aX = m.G1
	Fn2648(m, aX+71913, 4424, aX+2613)
	a = m.M
	j = 0
	goto K
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto af
	}
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aC, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aD = Fn2664(m, X)
	a = m.M
	if aD == 0 {
		goto a
	}
	d = aD
	goto x
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = Z
	e = Y
	aI = b + 96
	aJ = 1
	goto H
I:
	if c == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn2867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, l, O, P, ac, Q, ad, R, bt, bu, ae, bv, af, bw int32
	var ag, n, ah, bx, ai, by, aj, o, ak, bz, al, bA, am, p, an, bB int32
	var ao, bC, ap, q, aq, bD, ar, bE, as, r, bF, S, bG, T, at, U int32
	var au, bH, g, bI, av, aw, bJ, ax, bK, bL, ay, V, bM, bN, az, s int32
	var bO, bP, bQ, bR, bS, W, bT, bU, h, t, u, v, w, x, aA, bV int32
	var bW, bX, X, bY, i, aB, aC, bZ, b0, b1, aD, d, b2, b3, Y, Z int32
	var aE, aF, aG, aH, c, e, aI, aJ, aK, b4, f, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, j, y, aY, aZ, z, a0, a1, A int32
	var a2, a3, B, a4, a5, C, a6, a7, D, a8, a9, E, ba, bb, bc, F int32
	var b5, b6, b7, G, bd, be, H, bf, bg, I, bh, bi, J, bj, bk, K int32
	var bl, bm, L, bn, bo, N, bp, bq, br, k int32
	var aa, b8, b9, ca, cb int64
	_, _ = bQ, b7
	ab = 0
	bs = m.G0
	b = bs - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	aa = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	l = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cb
	if l3 == ab {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto e
	}
	if O == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 70910
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21920
	bO = m.G12
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, s+104287, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if H == 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bf {
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bg
	if bg != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	br = m.G1
	Fn2648(m, br+70884, 4447, br+2613)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bd {
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = be
	if be != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 70910
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+104287, b+32)
	a = m.M
	goto e
d:
	aA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[44])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[45])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bX, X, bY)
	a = m.M
	if i == 0 {
		goto F
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		d = i
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
	d = i
x:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G21
	if b2 == b3 {
		goto G
	}
	c = 0
	e = d
	aI = b + 96 | 4
	aJ = -2147483648
H:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bW
	aK = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	f = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[79])))
	if f == 0 {
		goto I
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
J:
	aM = m.Env.PyObject_Vectorcall(m, e, aI, aJ, f)
	a = m.M
	if c == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto l
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if aM == 0 {
		goto a
	}
	j = aM
K:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
o:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto p
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
p:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto q
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto q
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
q:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto r
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		goto r
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		k = j
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ba {
		k = j
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bb
	if bb != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
A:
	bT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bT
	if 1073741823 < W {
		goto L
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = W + 1
L:
	h = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	t = h
	u = h
	v = h
	w = h
	x = h
	goto d
B:
	bR = m.G5
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	W = bS
	goto A
t:
	if l2 != 2 {
		goto E
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < at {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = at + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	bH = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(bH)))
	if g < 1073741824 {
		goto O
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bI
P:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aw
	bJ = *(*int32)(unsafe.Add(a, uint32(aw)))
	V = bJ
Q:
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bM
	if 1073741823 < V {
		goto B
	}
	bN = m.G5
	az = V + 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = az
	W = az
	goto A
u:
	R = 0
	bt = m.G1
	bu = Fn2754(m, l3, l1+l2<<2, b+96, R, b+64, l2, O, bt+70910, R)
	a = m.M
	if bu < R {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if ae != 0 {
		n = ae
		goto R
	}
	bv = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < af {
		goto S
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	n = ag
R:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ah != 0 {
		o = ah
		goto T
	}
	bx = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ai {
		goto U
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = ai + 1
U:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	o = aj
T:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ak != 0 {
		p = ak
		goto V
	}
	bz = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < al {
		goto W
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = al + 1
W:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	p = am
V:
	an = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if an != 0 {
		q = an
		goto X
	}
	bB = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ao {
		goto Y
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ao + 1
Y:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ap
	q = ap
X:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aq != 0 {
		r = aq
		goto Z
	}
	bD = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ar {
		goto aa
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ar + 1
aa:
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = as
	r = as
Z:
	if 1 < uint32(l2) {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bF == 0 {
		bc = l2
		goto w
	}
	S = l2 + 1
	if S == 2 {
		t = n
		u = r
		v = o
		w = p
		x = q
		goto d
	}
	bG = *(*int32)(unsafe.Add(a, uint32(b+64+S<<2)))
	if bG == 0 {
		bc = S
		goto w
	}
	t = n
	u = r
	v = o
	w = p
	x = q
	goto d
v:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = Q
	goto u
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ac {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ac + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto v
ad:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = g + 2
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ax
	if g < 1073741822 {
		goto ae
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bK
	goto B
O:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = g + 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	if g != 1073741823 {
		goto ad
	}
	goto P
ae:
	bL = m.G5
	ay = g + 3
	*(*int32)(unsafe.Add(a, uint32(bL))) = ay
	V = ay
	goto Q
a:
	aX = m.G1
	Fn2648(m, aX+70884, 4481, aX+2613)
	a = m.M
	j = 0
	goto K
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto af
	}
	bZ = m.G16
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aC, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aD = Fn2664(m, X)
	a = m.M
	if aD == 0 {
		goto a
	}
	d = aD
	goto x
G:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
ah:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto C
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	c = Z
	e = Y
	aI = b + 96
	aJ = 1
	goto H
I:
	if c == 0 {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn3345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bi, b, bj, d, bk, bl, L, N, bm, bn, bo, bp, bq, br, O, D int32
	var P, bs, bt, bu, bv, bw, bx, Q, i, R, by, bz, bA, S, T, bB int32
	var bC, u, U, V, W, X, bD, l, Y, bE, bF, bG, bH, bI, bJ, bK int32
	var Z, n, aa, bL, bM, bN, bO, bP, bQ, bR, ab, ac, bS, bT, f, ad int32
	var bU, bV, bW, ae, af, bX, bY, o, ag, ah, ai, aj, ak, bZ, b0, al int32
	var v, am, b1, b2, b3, an, b4, e, b5, b6, b7, E, F, ao, ap, aq int32
	var ar, s, p, as, at, b8, au, w, av, aw, ax, ay, az, aA, aB, b9 int32
	var ca, cb, aC, aD, cc, cd, g, aE, ce, cf, cg, aF, aG, ch, ci, q int32
	var aH, aI, aJ, aK, aL, cj, ck, aM, x, aN, cl, cm, cn, aO, co, h int32
	var cp, aP, cq, cr, cs, ct, cu, G, H, aQ, aR, aS, aT, t, r, aU int32
	var aV, cv, aW, y, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var z, I, J, a9, ba, bb, bc, A, B, C, bd, be, j, k, bf, bg int32
	var c, bh, K int32
	_, _, _, _, _, _, _, _, _, _, _ = bo, bu, bA, bG, bN, bW, b3, cb, cg, cn, cs
	bi = m.G0
	b = bi - 176
	m.G0 = b
	bj = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[80])))
	if bk != 0 {
		goto B
	}
	bl = *(*int32)(unsafe.Add(a, uint32(d)+72))
	i = bl
C:
	if i != 0 {
		goto D
	}
	R = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 31781
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, R+57119, b)
	a = m.M
	c = 2012
a:
	bh = m.G1
	Fn3081(m, bh+65368, c, bh+843)
	a = m.M
	K = 0
f:
	m.G0 = b + 176
	return K
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = N + 45611
		bm = m.G13
		bn = *(*int32)(unsafe.Add(a, uint32(bm)))
		bo = m.Env.PyErr_Format(m, bn, N+57119, b+144)
		a = m.M
		c = 2010
		goto a
	}
	bp = m.G5
	if L == bp {
		bq = m.G40
		br = *(*int32)(unsafe.Add(a, uint32(bq)))
		O = 0
		Fn3118(m, br, O, O)
		a = m.M
		c = 2010
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if D == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = P + 31781
		bs = m.G13
		bt = *(*int32)(unsafe.Add(a, uint32(bs)))
		bu = m.Env.PyErr_Format(m, bt, P+57119, b+160)
		a = m.M
		c = 2011
		goto a
	}
	bv = m.G5
	if D != bv {
		i = D
		goto C
	}
	bw = m.G40
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = 0
	Fn3118(m, bx, Q, Q)
	a = m.M
	c = 2011
	goto a
D:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
E:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = T
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = i
	u = m.Env.PyObject_VectorcallMethod(m, bC, b+168, int32(-2147483647), T)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	if u == 0 {
		c = 2012
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < W {
		goto h
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = X
	if X != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if bD == 0 {
		goto F
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if l != 0 {
		goto G
	}
	Y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 60079
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, Y+57119, b+80)
	a = m.M
	c = 2014
	goto a
c:
	if j == 0 {
		c = k
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		c = k
		goto a
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		c = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = k
	goto a
i:
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		j = A
		k = B
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		j = A
		k = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	j = A
	k = B
	goto c
j:
	A = 0
	B = bb
	C = bc
	goto i
k:
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if J == 0 {
		c = I
		goto a
	}
	bb = I
	bc = J
	goto j
m:
	z = a7
	I = a8
	J = 0
	goto k
b:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		K = a4
		goto f
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	K = a6
	goto f
n:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	goto b
o:
	if aD == 0 {
		goto b
	}
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[80])))
	if cd == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto H
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE + 45611
	ce = m.G13
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aE+57119, b+128)
	a = m.M
	c = 2015
	goto a
F:
	n = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if n != 0 {
		goto I
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 66321
	bL = m.G13
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aa+57119, b+16)
	a = m.M
	c = 2018
	goto a
G:
	bH = m.G9
	if l == bH {
		goto q
	}
	bI = m.G10
	if l == bI {
		goto q
	}
	bJ = m.G5
	if l != bJ {
		goto J
	}
q:
	bK = m.G9
	aD = base.B2i32(l == bK)
	goto o
J:
	Z = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= Z {
		aD = Z
		goto o
	}
	c = 2014
	goto a
I:
	bO = m.G9
	if n == bO {
		goto r
	}
	bP = m.G10
	if n == bP {
		goto r
	}
	bQ = m.G5
	if n != bQ {
		goto K
	}
r:
	bR = m.G9
	ac = base.B2i32(n == bR)
L:
	if ac == 0 {
		goto b
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[80])))
	if bT == 0 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto M
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 45611
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, ad+57119, b+64)
	a = m.M
	c = 2019
	goto a
K:
	ab = m.Env.PyObject_IsTrue(m, n)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto L
	}
	c = 2018
	goto a
s:
	v = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if v != 0 {
		goto N
	}
	am = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 66321
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, am+57119, b+32)
	a = m.M
	c = 2020
	goto a
M:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
O:
	af = 2019
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[82])))
	o = Fn3063(m, bY)
	a = m.M
	if o == 0 {
		bb = af
		bc = f
		goto j
	}
	ag = m.Env.PyObject_IsInstance(m, f, o)
	a = m.M
	if ag == -1 {
		A = o
		B = af
		C = f
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto t
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	if ag != 0 {
		goto s
	}
	bZ = m.G40
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	al = 0
	Fn3118(m, b0, al, al)
	a = m.M
	c = 2019
	goto a
N:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		e = v
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	e = b4
P:
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b5 == 0 {
		goto Q
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G21
	if b6 == b7 {
		goto R
	}
	s = e
	p = 0
	as = b + 172
	at = -2147483647
S:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = p
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b8
	au = 0
	w = Fn3071(m, s, as, at, au)
	a = m.M
	if p == au {
		goto d
	}
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		goto d
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
d:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if w != 0 {
		goto T
	}
	c = 2020
	goto a
Q:
	aB = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 45611
	b9 = m.G13
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aB+57119, b+48)
	a = m.M
	aC = 2020
	if e == 0 {
		c = aC
		goto a
	}
	a7 = e
	a8 = aC
	goto m
R:
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ao {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ao + 1
U:
	ap = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ap {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ap + 1
V:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	s = E
	p = F
	as = b + 168
	at = 2
	goto S
T:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto b
	}
	a3 = w
	goto n
p:
	x = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if x != 0 {
		goto W
	}
	aN = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN + 60079
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aN+57119, b+96)
	a = m.M
	c = 2016
	goto a
H:
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aF + 1
X:
	aG = 2015
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[83])))
	q = Fn3063(m, ci)
	a = m.M
	if q == 0 {
		a7 = g
		a8 = aG
		goto m
	}
	aH = m.Env.PyObject_IsInstance(m, g, q)
	a = m.M
	if aH == -1 {
		z = g
		I = aG
		J = q
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if aH != 0 {
		goto p
	}
	cj = m.G40
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = 0
	Fn3118(m, ck, aM, aM)
	a = m.M
	c = 2015
	goto a
W:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		h = x
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aO + 1
	co = *(*int32)(unsafe.Add(a, uint32(d)+64))
	h = co
Y:
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cp == 0 {
		aP = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 45611
		cq = m.G13
		cr = *(*int32)(unsafe.Add(a, uint32(cq)))
		cs = m.Env.PyErr_Format(m, cr, aP+57119, b+112)
		a = m.M
		j = h
		k = 2016
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cu = m.G21
	if ct == cu {
		goto Z
	}
	t = h
	r = 0
	aU = b + 172
	aV = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = r
	cv = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = cv
	aW = 0
	y = Fn3071(m, t, aU, aV, aW)
	a = m.M
	if r == aW {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
e:
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
z:
	if y != 0 {
		goto ab
	}
	c = 2016
	goto a
Z:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aQ + 1
ac:
	aR = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aR {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aR + 1
ad:
	aS = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	t = G
	r = H
	aU = b + 168
	aV = 2
	goto aa
ab:
	a1 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a1 {
		goto b
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a2
	if a2 != 0 {
		goto b
	}
	a3 = y
	goto n
}
func Fn4146(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a8, b, R, a9, u, S, G, T, H, U, ba, bb, I, V, J, W int32
	var v, bc, bd, be, bf, bg, X, K, L, Y, bh, Z, aa, N, k, l int32
	var bi, bj, bk, bl, ab, i, bm, bn, bo, j, ac, bp, ad, ae, w, O int32
	var bq, br, bs, af, ag, bt, bu, f, ah, ai, aj, bv, bw, c, ak, P int32
	var al, am, an, bx, ao, by, ap, bz, bA, d, aq, bB, ar, bC, as, bD int32
	var bE, n, bF, bG, x, at, au, av, aw, ax, ay, az, aA, bH, aB, bI int32
	var aC, bJ, bK, e, aD, bL, aE, bM, aF, bN, bO, o, bP, bQ, y, aG int32
	var aH, aI, aJ, aK, aL, aM, aN, aO, aP, p, q, r, z, aQ, aR, aS int32
	var aT, aU, aV, g, aW, bR, Q, A, aX, aY, h, B, aZ, a0, C, a1 int32
	var a2, s, D, bS, bT, bU, E, a3, a4, F, a5, a6, a7, t int32
	var bV int64
	_, _ = be, bU
	a8 = m.G0
	b = a8 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bV = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21920
	bc = m.G12
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, v+104287, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto h
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	a7 = m.G1
	Fn4053(m, a7+31240, 297, a7+1180)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 31413
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21920
	bS = m.G12
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, D+104287, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto b
E:
	s = k + 3
	goto b
f:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		goto F
	}
	bm = m.G1
	bn = m.G6
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	m.Env.PyErr_SetString(m, bo, bm+43478)
	a = m.M
n:
	aY = m.G1
	Fn4053(m, aY+31240, 298, aY+1180)
	a = m.M
	h = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		t = h
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		t = h
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = h
	goto e
o:
	X = (2 - l2) & 3
	if X == 0 {
		N = l2
		goto G
	}
	K = l2
	L = b + 56 + l2<<2
	Y = X
H:
	bh = *(*int32)(unsafe.Add(a, uint32(L)))
	if bh == 0 {
		s = K
		goto b
	}
	Z = K + 1
	aa = Y + -1
	if aa != 0 {
		K = Z
		L = L + 4
		Y = aa
		goto H
	}
	N = Z
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = N
	l = b + 56 + N<<2
I:
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if bi == 0 {
		s = k
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bj != 0 {
		goto J
	}
	s = k + 1
	goto b
A:
	bf = m.G1
	bg = Fn4093(m, l3, S, b+64, b+56, l2, u, bf+31413)
	a = m.M
	if bg < 0 {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	ba = m.G1
	bb = Fn4093(m, l3, S, b+64, b+56, l2, u, ba+31413)
	a = m.M
	if bb < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto m
J:
	bk = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bk == 0 {
		goto D
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bl == 0 {
		goto E
	}
	ab = k + 4
	if ab != 2 {
		k = ab
		l = l + 16
		goto I
	}
	goto f
F:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
O:
	bp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ad = b + 68
	ae = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[86])))
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[87])))
	if O != bq {
		goto P
	}
	af = 24
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(w+af)))
	if ag == 0 {
		goto p
	}
	bt = m.T0[ag].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, ad, -2147483646, 0)
	a = m.M
	f = bt
R:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if f == 0 {
		goto n
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aj + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, bw, b+64, int32(-2147483646), int32(0))
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto j
	}
	P = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		am = P
		goto T
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto j
	}
	am = al
T:
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = an
	if an != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if c == 0 {
		goto n
	}
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[89])))
	by = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ap == 0 {
		goto U
	}
	bz = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, j, ao)
	a = m.M
	d = bz
V:
	if d != 0 {
		goto W
	}
	g = 299
a:
	aW = m.G1
	Fn4053(m, aW+31240, g, aW+1180)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = bR
	A = 0
X:
	if 1073741823 < Q {
		h = A
		goto g
	}
	aX = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		h = A
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto g
p:
	bu = m.Env.PyObject_VectorcallDict(m, w, ad, int32(-2147483646), int32(0))
	a = m.M
	f = bu
	goto R
P:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if br&8 == 0 {
		goto p
	}
	bs = *(*int32)(unsafe.Add(a, uint32(O)+28))
	af = bs
	goto Q
U:
	bA = m.Env.PyObject_GetAttr(m, j, ao)
	a = m.M
	d = bA
	goto V
W:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
Y:
	bB = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[90])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if as == 0 {
		goto Z
	}
	bD = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	n = bD
aa:
	if n != 0 {
		goto ab
	}
	p = d
	q = 299
	r = 0
	z = d
ac:
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	if p == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	if r == 0 {
		g = q
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		g = q
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		g = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	g = q
	goto a
Z:
	bE = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	n = bE
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	x = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if x == 0 {
		g = 299
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
v:
	bH = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[92])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aC == 0 {
		goto ad
	}
	bJ = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, j, aB)
	a = m.M
	e = bJ
ae:
	if e != 0 {
		goto af
	}
	g = 300
	goto a
ad:
	bK = m.Env.PyObject_GetAttr(m, j, aB)
	a = m.M
	e = bK
	goto ae
af:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
ag:
	bL = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[90])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aF == 0 {
		goto ah
	}
	bN = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	o = bN
ai:
	if o != 0 {
		goto aj
	}
	p = 0
	q = 300
	r = e
	z = e
	goto ac
ah:
	bO = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	o = bO
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[91])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	y = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	if y == 0 {
		g = 300
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
z:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aO <= 1073741823) {
		h = c
		goto g
	}
	aP = aO + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	Q = aP
	A = c
	goto X
}
func Fn4584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bh, b, bi, N, O, Y, bj, Z, bk, l, y, bl, bm, bn, z int32
	var aa, P, ab, bo, Q, bp, s, ac, A, bq, br, bs, ad, ae, af, bt int32
	var bu, bv, ag, d, bw, bx, R, S, ah, ai, aj, ak, o, t, al, am int32
	var an, g, ao, ap, aq, ar, as, by, T, bz, u, at, au, bA, bB, bC int32
	var av, e, bD, aw, bE, ax, bF, bG, h, ay, az, aA, bH, U, bI, v int32
	var aB, aC, bJ, bK, bL, aD, f, bM, aE, bN, aF, bO, bP, B, C, aG int32
	var aH, aI, c, aJ, aK, bQ, bR, bS, aL, aM, aN, bT, aO, bU, aP, bV int32
	var bW, n, aQ, aR, aS, aT, bX, bY, w, aU, aV, aW, aX, aY, D, E int32
	var F, aZ, a0, a1, a2, a3, a4, p, q, r, G, H, I, a5, a6, J int32
	var K, a7, V, W, a8, a9, i, j, ba, bb, bc, bd, k, L, be, bf int32
	var bg, x int32
	var bZ int64
	_, _ = bn, bs
	X = 0
	bh = m.G0
	b = bh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = X
	bi = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bZ
	if l3 == X {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto a
	}
	if N == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 61050
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104833
	bq = m.G12
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+104287, b)
	a = m.M
a:
	bg = m.G1
	Fn4346(m, bg+61043, 962, bg+2225)
	a = m.M
	x = 0
e:
	m.G0 = b + 64
	return x
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		x = k
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < be {
		x = k
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bf
	if bf != 0 {
		x = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	x = k
	goto e
c:
	ba = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ba {
		goto n
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bb
	if bb != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if i == 0 {
		k = j
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		k = j
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		k = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
	goto b
o:
	i = a9
	j = 0
	goto c
g:
	a8 = m.G1
	Fn4346(m, a8+61043, W, a8+2225)
	a = m.M
	a9 = V
	goto o
p:
	V = 0
	W = 964
	goto g
f:
	a7 = m.G1
	Fn4346(m, a7+61043, K, a7+2225)
	a = m.M
	a9 = J
	goto o
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		J = G
		K = I
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		J = G
		K = I
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	J = G
	K = I
	goto f
r:
	G = 0
	H = h
	I = 964
	goto q
d:
	if q == 0 {
		J = p
		K = r
		goto f
	}
	G = p
	H = q
	I = r
	goto q
s:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	p = a1
	q = a3
	r = a4
	goto d
t:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aZ {
		p = c
		q = E
		r = F
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a0
	if a0 != 0 {
		p = c
		q = E
		r = F
		goto d
	}
	a1 = c
	a2 = D
	a3 = E
	a4 = F
	goto s
h:
	aY = m.G1
	Fn4346(m, aY+61043, 963, aY+2225)
	a = m.M
	k = 0
	goto b
i:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bx = m.G21
	if bw == bx {
		goto D
	}
	o = 0
	t = d
	al = b + 60
	am = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = o
	an = 0
	g = Fn4371(m, t, al, am, an)
	a = m.M
	if o == an {
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto j
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if g == 0 {
		goto h
	}
	as = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[94])))
	T = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[96])))
	bz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, by, T, bz)
	a = m.M
	if u == 0 {
		goto F
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		e = u
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	e = u
v:
	bD = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[97])))
	bE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if ax == 0 {
		goto G
	}
	bF = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, e, aw)
	a = m.M
	h = bF
H:
	if h == 0 {
		C = e
		goto I
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aA = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[94])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[96])))
	bI = *(*int32)(unsafe.Add(a, uint32(U)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bH, U, bI)
	a = m.M
	if v == 0 {
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aB {
		f = v
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aB + 1
	f = v
x:
	bM = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[98])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aF == 0 {
		goto K
	}
	bO = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	B = bO
L:
	if B != 0 {
		goto M
	}
	C = f
I:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if aG <= 1073741823 {
		goto N
	}
	p = 0
	q = h
	r = 964
	goto d
O:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto P
	}
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, af, bu)
	a = m.M
	if bv == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ag = Fn4370(m, Q)
	a = m.M
	if ag == 0 {
		goto h
	}
	d = ag
	goto i
Q:
	if l == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto a
k:
	ab = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[94])))
	Q = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[95])))
	bp = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bo, Q, bp)
	a = m.M
	if s == 0 {
		goto O
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		d = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ac + 1
	d = s
	goto i
l:
	if l2 != 1 {
		goto C
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	P = z
	goto k
m:
	bj = m.G1
	Z = 0
	bk = Fn4490(m, l3, l1+l2<<2, b+56, b+52, l2, N, bj+61050, Z)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bk < Z {
		goto Q
	}
	if l2 != 0 {
		P = l
		goto k
	}
	if l != 0 {
		P = l
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 61050
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+104287, b+32)
	a = m.M
	goto a
B:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < Y {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = Y + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
D:
	R = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto y
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	o = S
	t = R
	al = b + 56
	am = 2
	goto E
F:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, au, bB)
	a = m.M
	if bC == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	av = Fn4370(m, T)
	a = m.M
	if av == 0 {
		goto p
	}
	e = av
	goto v
G:
	bG = m.Env.PyObject_GetAttr(m, e, aw)
	a = m.M
	h = bG
	goto H
N:
	aV = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	aW = 0
	aX = 964
	if aV != 0 {
		p = aW
		q = h
		r = aX
		goto d
	}
	a1 = aW
	a2 = C
	a3 = h
	a4 = aX
	goto s
M:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	c = m.Env.PyList_New(m, int32(2))
	a = m.M
	if c != 0 {
		goto W
	}
	D = B
	E = h
	F = 964
	goto t
J:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto X
	}
	bJ = m.G16
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aC, bK)
	a = m.M
	if bL == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aD = Fn4370(m, U)
	a = m.M
	if aD == 0 {
		goto r
	}
	f = aD
	goto x
K:
	bP = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	B = bP
	goto L
W:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aJ))) = h
	aK = 965
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[99])))
	bS = m.Env.PyObject_HasAttrWithError(m, g, bR)
	a = m.M
	switch bS + 1 {
	case 0:
		V = c
		W = aK
		goto g
	case 1:
		goto Y
	default:
	}
	bT = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[99])))
	bU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aP == 0 {
		goto Z
	}
	bV = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, g, aO)
	a = m.M
	n = bV
aa:
	if n == 0 {
		V = c
		W = aK
		goto g
	}
	aQ = 0
	aR = m.Env.PySequence_Contains(m, c, n)
	a = m.M
	if aQ <= aR {
		goto ab
	}
	D = n
	E = aQ
	F = 965
	goto t
Y:
	aL = m.G10
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	if 1073741823 < aM {
		i = c
		j = aL
		goto c
	}
	aN = m.G10
	*(*int32)(unsafe.Add(a, uint32(aN))) = aM + 1
	i = c
	j = aN
	goto c
Z:
	bW = m.Env.PyObject_GetAttr(m, g, aO)
	a = m.M
	n = bW
	goto aa
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bX = m.G10
	bY = m.G9
	if aR == 1 {
		goto ac
	}
	w = bX
ad:
	aU = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aU {
		i = c
		j = w
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aU + 1
	i = c
	j = w
	goto c
ac:
	w = bY
	goto ad
}
func Fn4866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bh, b, bi, H, I, S, bj, bk, h, y, bl, bm, bn, z, T int32
	var c, U, bo, J, bp, s, V, A, bq, br, bs, W, X, Y, bt, bu int32
	var bv, Z, e, aa, K, bw, bx, t, ab, ac, ad, by, bz, L, N, ae int32
	var af, ag, ah, u, n, ai, aj, i, ak, al, am, an, ao, ap, aq, bA int32
	var ar, bB, as, bC, bD, j, at, au, bE, av, bF, aw, bG, bH, f, bI int32
	var ax, bJ, ay, bK, bL, g, bM, k, az, bN, bO, d, aA, aB, aC, aD int32
	var aE, aF, aG, aH, aI, aJ, aK, aL, aM, bP, bQ, v, aN, aO, bR, bS int32
	var B, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, C, o, w, p, D int32
	var O, aZ, a0, a1, a2, a3, a4, a5, P, Q, a6, a7, E, a8, a9, l int32
	var F, q, ba, bb, bc, bd, r, G, be, bf, bg, x int32
	var bT int64
	_, _ = bn, bs
	R = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bi = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == R {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto a
	}
	if H == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 34273
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 104833
	bq = m.G12
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+104287, b)
	a = m.M
a:
	bg = m.G1
	Fn4766(m, bg+34259, 281, bg+922)
	a = m.M
	x = 0
b:
	m.G0 = b + 96
	return x
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = r
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		x = r
		goto b
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		x = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = r
	goto b
c:
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if l == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	r = F
	goto f
h:
	a9 = m.G1
	Fn4766(m, a9+34259, 287, a9+922)
	a = m.M
	r = 0
	goto f
i:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
I:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), K)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto q
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if t != 0 {
		goto J
	}
	ad = 0
	o = ad
	w = e
	p = K
	D = ad
	O = 287
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aZ {
		goto s
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a0
	if a0 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	if p == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	a5 = m.G1
	Fn4766(m, a5+34259, O, a5+922)
	a = m.M
	P = 0
	if D != 0 {
		l = P
		F = P
		q = D
		goto c
	}
	r = P
	goto f
K:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto L
	}
	bt = m.G16
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, Y, bu)
	a = m.M
	if bv == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Z = Fn4790(m, J)
	a = m.M
	if Z == 0 {
		goto h
	}
	e = Z
	goto i
M:
	if h == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < W {
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = X
	if X != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
l:
	U = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[101])))
	J = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	bp = *(*int32)(unsafe.Add(a, uint32(J)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bo, J, bp)
	a = m.M
	if s == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < V {
		e = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = V + 1
	e = s
	goto i
n:
	if l2 != 1 {
		goto H
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	c = z
	goto l
o:
	bj = m.G1
	bk = Fn4845(m, l3, l1+l2<<2, b+64, b+60, l2, H, bj+34273)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bk < 0 {
		goto M
	}
	if l2 != 0 {
		c = h
		goto l
	}
	if h != 0 {
		c = h
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 34273
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104833
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+104287, b+32)
	a = m.M
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto o
d:
	a8 = m.G1
	Fn4766(m, a8+34259, E, a8+922)
	a = m.M
	l = d
	F = 0
	q = i
	goto c
P:
	Q = 289
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		E = Q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		E = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	E = Q
	goto d
J:
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bz = m.G21
	if by == bz {
		goto Q
	}
	u = e
	n = 0
	ai = b + 68
	aj = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	i = Fn4772(m, u, ai, aj)
	a = m.M
	if n == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < am {
		goto t
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = an
	if an != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
u:
	if i == 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
S:
	bA = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if as == 0 {
		goto T
	}
	bC = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = bC
U:
	at = 288
	au = 0
	if j != 0 {
		goto V
	}
	o = au
	w = c
	p = 0
	D = i
	O = at
	goto r
Q:
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ae + 1
W:
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto v
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	u = L
	n = N
	ai = b + 64
	aj = 2
	goto R
T:
	bD = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bD
	goto U
V:
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[105])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aw == 0 {
		goto Y
	}
	bG = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, c, av)
	a = m.M
	f = bG
Z:
	if f == 0 {
		C = au
		goto e
	}
	bI = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[106])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ay == 0 {
		goto aa
	}
	bK = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	g = bK
ab:
	if g == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bM = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[107])))
	if k == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = az + 1
ac:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[108])))
	d = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483644), k)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto x
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto y
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	if d != 0 {
		goto ad
	}
	E = 288
	goto d
Y:
	bH = m.Env.PyObject_GetAttr(m, c, av)
	a = m.M
	f = bH
	goto Z
e:
	o = C
	w = c
	p = j
	D = i
	O = at
	goto r
aa:
	bL = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	g = bL
	goto ab
w:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		C = g
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		C = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	C = g
	goto e
ad:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
ae:
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
af:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aM
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	v = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483647), aM)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if v == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	B = m.Env.PyObject_VectorcallMethod(m, bS, b+64, int32(-2147483646), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
E:
	if B == 0 {
		aT = m.G1
		Fn4766(m, aT+34259, 289, aT+922)
		a = m.M
		l = d
		F = 0
		q = i
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aU {
		goto F
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aV
	if aV != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aW + 1
ag:
	l = d
	F = d
	q = i
	goto c
}
func Fn5470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, bz, b, e, W, X, l, Y, Z, aa, bA, I, J, ab, K, ac int32
	var ad, ae, bB, bC, af, L, N, ag, bD, ah, ai, O, r, s, bE, bF int32
	var bG, bH, aj, P, ak, Q, al, B, bI, bJ, bK, bL, am, R, n, bM int32
	var an, bN, bO, t, ao, ap, bP, S, bQ, bR, aq, bS, bT, v, ar, as int32
	var at, au, bU, av, bV, aw, bW, bX, c, C, ax, ay, bY, T, bZ, w int32
	var az, aA, b0, b1, b2, aB, d, o, aC, f, aD, aE, g, b3, aF, b4 int32
	var b5, aG, b6, b7, b8, b9, aH, x, aI, aJ, aK, aL, aM, aN, aO, ca int32
	var cb, D, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, h int32
	var i, j, a2, U, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd, be int32
	var k, bf, V, bg, y, z, bh, bi, u, E, bj, bk, bl, bm, bn, bo int32
	var bp, A, F, cc, cd, ce, G, bq, br, H, bs, bt, bu, bv, bw, bx int32
	var by, p int32
	var cf int64
	_, _ = bK, ce
	q = 0
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == q {
		p = q
		goto b
	}
	W = 2
	if W < l2 {
		goto G
	}
	X = W
H:
	l = m.Env.PyTuple_FromArray(m, l1+8, X+-2)
	a = m.M
	if l != 0 {
		goto I
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		p = q
		goto b
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z == 0 {
		bp = q
		goto n
	}
	p = q
b:
	m.G0 = b + 80
	return p
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	bs = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bs {
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bt
	if bt != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	bu = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bu {
		goto o
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bv
	if bv != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	bw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bw {
		goto p
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bx
	if bx != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	by = m.G1
	Fn5366(m, by+56005, 104, by+1486)
	a = m.M
	p = q
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
e:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 56038
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21920
	cc = m.G12
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, F+104287, b+32)
	a = m.M
	goto h
J:
	A = s + 2
	goto e
K:
	A = s + 3
	goto e
n:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	p = bp
	goto b
I:
	aa = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	cf = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == 0 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto h
	}
	if I == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
M:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
L:
	ad = 2
	if l2 < ad {
		goto P
	}
	ae = ad
Q:
	bB = m.G1
	bC = Fn5454(m, l3, l1+l2<<2, b+64, e, b+56, ae, I, bB+56038, 1)
	a = m.M
	if bC < 0 {
		goto h
	}
	if 1 < l2 {
		goto f
	}
	af = (2 - l2) & 3
	if af == 0 {
		O = l2
		goto R
	}
	L = b + 56 + l2<<2
	N = l2
	ag = af
S:
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if bD == 0 {
		A = N
		goto e
	}
	ah = N + 1
	ai = ag + -1
	if ai != 0 {
		L = L + 4
		N = ah
		ag = ai
		goto S
	}
	O = ah
R:
	if uint32(l2+1) < 3 {
		goto f
	}
	r = b + 56 + O<<2
	s = O
T:
	bE = *(*int32)(unsafe.Add(a, uint32(r)))
	if bE == 0 {
		A = s
		goto e
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bF != 0 {
		goto U
	}
	A = s + 1
	goto e
G:
	X = l2
	goto H
f:
	bL = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[113])))
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if an == 0 {
		goto V
	}
	bN = m.T0[an].(func(*base.Module, int32, int32) int32)(m, n, am)
	a = m.M
	t = bN
W:
	if t != 0 {
		goto X
	}
	k = 105
a:
	bf = m.G1
	Fn5366(m, bf+56005, k, bf+1486)
	a = m.M
	V = 0
	bg = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bg == V {
		u = V
		goto i
	}
	y = V
	z = bg
r:
	bh = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bh {
		u = y
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bi
	if bi != 0 {
		u = y
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = y
i:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	bl = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= bl {
		goto s
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bm
	if bm != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bn = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bn {
		p = u
		goto b
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bo
	if bo != 0 {
		p = u
		goto b
	}
	bp = u
	goto n
q:
	if l2 < 2 {
		goto Y
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto f
P:
	ae = l2
	goto Q
U:
	bG = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bG == 0 {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bH == 0 {
		goto K
	}
	aj = s + 4
	if aj != 2 {
		r = r + 16
		s = aj
		goto T
	}
	goto f
Y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 56038
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21920
	bI = m.G12
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, B+104287, b)
	a = m.M
	goto d
V:
	bO = m.Env.PyObject_GetAttr(m, n, am)
	a = m.M
	t = bO
	goto W
X:
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	bP = m.G5
	if t == bP {
		goto ab
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	aq = 106
	bS = m.G6
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = Fn5362(m, bT, b+68, -2147483647, S)
	a = m.M
	if v == S {
		k = aq
		goto a
	}
	ar = 0
	Fn5397(m, v, ar, ar)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		k = aq
		goto a
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	au = 106
	if at != 0 {
		k = au
		goto a
	}
	bd = v
	be = au
ac:
	m.Env.X_Py_Dealloc(m, bd)
	a = m.M
	k = be
	goto a
ab:
	bU = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	bV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aw == 0 {
		goto ad
	}
	bW = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, n, av)
	a = m.M
	c = bW
ae:
	C = 107
	if c == 0 {
		k = C
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
af:
	ay = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[116])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[117])))
	bZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bY, T, bZ)
	a = m.M
	if w == 0 {
		goto ag
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		d = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = az + 1
	d = w
u:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		a0 = d
		goto v
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aC + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = R
	f = m.Env.PyNumber_Add(m, o, l)
	a = m.M
	if f != 0 {
		goto ai
	}
	h = o
	i = d
	j = 0
c:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto k
	}
	U = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		a4 = U
		goto aj
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3
aj:
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if i == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a8 {
		goto m
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a9
	if a9 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if j == 0 {
		k = C
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		k = C
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	bc = 107
	if bb != 0 {
		k = bc
		goto a
	}
	bd = j
	be = bc
	goto ac
ad:
	bX = m.Env.PyObject_GetAttr(m, n, av)
	a = m.M
	c = bX
	goto ae
v:
	a1 = 0
	h = a1
	i = a0
	j = a1
	goto c
w:
	a0 = 0
	goto v
ag:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ak
	}
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aA, b1)
	a = m.M
	if b2 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aB = Fn5368(m, T)
	a = m.M
	if aB == 0 {
		goto w
	}
	d = aB
	goto u
ai:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	g = m.Env.PyDict_Copy(m, e)
	a = m.M
	if g == 0 {
		h = 0
		i = d
		j = f
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	if aF == 0 {
		goto al
	}
	b4 = m.G1
	b5 = m.Env.Py_EnterRecursiveCall(m, b4+11065)
	a = m.M
	if b5 != 0 {
		h = g
		i = d
		j = f
		goto c
	}
	aG = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aG != 0 {
		x = aG
		goto y
	}
	b6 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b6 != 0 {
		h = g
		i = d
		j = f
		goto c
	}
	b7 = m.G1
	b8 = m.G19
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+43629)
	a = m.M
	h = g
	i = d
	j = f
	goto c
y:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = x
	aO = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	D = m.Env.PyObject_VectorcallMethod(m, cb, b+64, int32(-2147483645), int32(0))
	a = m.M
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
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto D
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
D:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto E
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
E:
	if D == 0 {
		k = C
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto F
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
F:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		y = aX
		z = n
		goto r
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	y = aZ
	z = n
	goto r
al:
	aH = m.Env.PyObject_Call(m, d, f, g)
	a = m.M
	if aH == 0 {
		h = g
		i = d
		j = f
		goto c
	}
	x = aH
	goto y
}
func Fn6400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, bh, b, bi, G, H, P, bj, bk, o, w, bl, bm, bn, x, Q int32
	var c, bo, R, bp, S, bq, y, br, bs, bt, T, U, bu, g, V, W int32
	var bv, bw, e, X, I, Y, Z, aa, bx, p, by, bz, J, bA, bB, bC int32
	var K, bD, bE, bF, ab, bG, ac, ad, h, bH, bI, bJ, bK, bL, L, ae int32
	var af, bM, ag, bN, ah, bO, bP, i, bQ, ai, bR, aj, bS, bT, j, ak int32
	var bU, al, bV, am, bW, bX, an, ao, ap, aq, ar, as, bY, at, bZ, au int32
	var b0, b1, k, b2, av, b3, aw, b4, b5, d, ax, ay, b6, az, b7, aA int32
	var b8, b9, z, A, N, f, aB, ca, cb, aC, B, aD, cc, aE, cd, ce int32
	var cf, aF, C, aG, aH, aI, aJ, aK, aL, aM, aN, aO, cg, aP, ch, ci int32
	var aQ, aR, aS, aT, aU, cj, aV, ck, cl, aW, aX, aY, aZ, a0, a1, a2 int32
	var a3, a4, s, q, t, l, a5, a6, a7, a8, D, E, a9, ba, n, bb int32
	var u, bc, bd, r, F, be, bf, bg, v int32
	var cm int64
	_, _ = bn, bt
	O = 0
	bh = m.G0
	b = bh - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	bi = m.G1
	cm = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cm
	if l3 == O {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto c
	}
	if G == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 65526
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104833
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+104287, b)
	a = m.M
c:
	bg = m.G1
	Fn6260(m, bg+65427, 197, bg+1307)
	a = m.M
	v = 0
f:
	m.G0 = b + 64
	return v
p:
	if g == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = V + 1
D:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	e = m.Env.PyObject_VectorcallMethod(m, bw, b+56, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < X {
		goto i
	}
	I = X + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = I
	if I != 0 {
		Z = I
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Y {
		goto i
	}
	Z = Y
E:
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
i:
	if e == 0 {
		goto q
	}
	bx = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[123])))
	by = m.G5
	if p != by {
		goto F
	}
	bz = m.G5
	if e != bz {
		goto g
	}
d:
	bM = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[124])))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if ah == 0 {
		goto G
	}
	bO = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	i = bO
H:
	if i != 0 {
		goto I
	}
	n = 200
a:
	bb = m.G1
	Fn6260(m, bb+65427, n, bb+1307)
	a = m.M
	u = 0
j:
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		r = u
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bd
	if bd != 0 {
		r = u
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	r = u
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if F == 0 {
		v = r
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		v = r
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		v = r
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = r
	goto f
J:
	bu = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = bu
	goto p
K:
	if o == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
l:
	bo = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[121])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if S == 0 {
		goto J
	}
	bq = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = bq
	goto p
n:
	if l2 != 1 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = x
	c = x
	goto l
o:
	bj = m.G1
	bk = Fn6365(m, l3, l1+l2<<2, b+56, b+52, l2, G, bj+65526)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bk < 0 {
		goto K
	}
	if l2 != 0 {
		c = o
		goto l
	}
	if o != 0 {
		c = o
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 65526
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104833
	bl = m.G12
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, w+104287, b+32)
	a = m.M
	goto c
B:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < P {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = P + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = H
	goto o
r:
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		n = E
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		n = E
		goto a
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	n = E
	goto a
e:
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto s
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if l == 0 {
		goto m
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto m
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if s == 0 {
		n = t
		goto a
	}
	D = s
	E = t
	goto r
t:
	s = 0
	q = a2
	t = a3
	l = a4
	goto e
b:
	bY = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[125])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if au == 0 {
		goto N
	}
	b0 = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	k = b0
O:
	if k != 0 {
		goto P
	}
	n = 201
	goto a
g:
	ad = 199
	h = m.Env.PyObject_RichCompare(m, e, p, int32(2))
	a = m.M
	if h == 0 {
		n = ad
		goto a
	}
	bH = m.G9
	if h == bH {
		goto u
	}
	bI = m.G10
	if h == bI {
		goto u
	}
	bJ = m.G5
	if h != bJ {
		goto Q
	}
u:
	bK = m.G9
	L = base.B2i32(h == bK)
R:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto v
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if L < 0 {
		n = ad
		goto a
	}
	if L == 0 {
		goto b
	}
	goto d
q:
	ac = m.G1
	Fn6260(m, ac+65427, 198, ac+1307)
	a = m.M
	r = 0
	goto k
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G29
	if J == bA {
		goto g
	}
	bB = m.G28
	if J != bB {
		goto S
	}
	if e == p {
		goto d
	}
	goto g
S:
	bC = m.G35
	if J != bC {
		goto g
	}
	if e == p {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if K != bD {
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if bE != bF {
		goto b
	}
	if K == 1 {
		goto d
	}
	ab = 16
	bG = m.Env.Memcmp(m, e+ab, p+ab, K)
	a = m.M
	if bG == 0 {
		goto d
	}
	goto b
Q:
	bL = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	L = bL
	goto R
G:
	bP = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	i = bP
	goto H
I:
	bQ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[125])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aj == 0 {
		goto T
	}
	bS = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	j = bS
U:
	ak = 200
	if j != 0 {
		goto V
	}
	a2 = i
	a3 = ak
	a4 = 0
	goto t
T:
	bT = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	j = bT
	goto U
V:
	bU = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[126])))
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if am == 0 {
		goto W
	}
	bW = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, j, al, i)
	a = m.M
	an = bW
X:
	ao = 0
	if an < ao {
		s = j
		q = i
		t = ak
		l = ao
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
W:
	bX = m.Env.PyObject_SetAttr(m, j, al, i)
	a = m.M
	an = bX
	goto X
N:
	b1 = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	k = b1
	goto O
P:
	b2 = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[127])))
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aw == 0 {
		goto Y
	}
	b4 = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, k, av)
	a = m.M
	d = b4
Z:
	if d != 0 {
		goto aa
	}
	D = k
	E = 201
	goto r
Y:
	b5 = m.Env.PyObject_GetAttr(m, k, av)
	a = m.M
	d = b5
	goto Z
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	b6 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[124])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aA == 0 {
		goto ab
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	z = b8
ac:
	A = 201
	N = 0
	if z == N {
		a2 = d
		a3 = A
		a4 = N
		goto t
	}
	f = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if f == 0 {
		s = z
		q = d
		t = A
		l = N
		goto e
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	ca = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cb = m.G32
	if ca != cb {
		goto ae
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aC <= B {
		goto y
	}
	if B <= aC>>1 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
af:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B + 1
	cc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cc+B<<2))) = f
h:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	aM = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[128])))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[121])))
	cg = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(cg)+76))
	if aP == 0 {
		goto ag
	}
	ch = m.T0[aP].(func(*base.Module, int32, int32, int32) int32)(m, c, aO, aN)
	a = m.M
	aQ = ch
ah:
	aR = 0
	if aR <= aQ {
		goto ai
	}
	a0 = 202
aj:
	a1 = m.G1
	Fn6260(m, a1+65427, a0, a1+1307)
	a = m.M
	u = aR
	goto j
ab:
	b9 = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	z = b9
	goto ac
ae:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aF = 0
	C = m.Env.PyObject_VectorcallMethod(m, cf, b+56, int32(-2147483646), aF)
	a = m.M
	if C != 0 {
		goto ak
	}
	s = aF
	q = d
	t = A
	l = f
	goto e
y:
	aE = 0
	cd = m.Env.PyList_Append(m, d, f)
	a = m.M
	if aE <= cd {
		goto h
	}
	s = aE
	q = d
	t = A
	l = f
	goto e
ak:
	aG = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto h
ag:
	ci = m.Env.PyObject_SetAttr(m, c, aO, aN)
	a = m.M
	aQ = ci
	goto ah
ai:
	aS = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[128])))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[124])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aV == 0 {
		goto al
	}
	ck = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, aT)
	a = m.M
	aW = ck
am:
	if 0 <= aW {
		goto an
	}
	a0 = 203
	goto aj
al:
	cl = m.Env.PyObject_SetAttr(m, c, aU, aT)
	a = m.M
	aW = cl
	goto am
an:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 1073741823 < aY {
		u = aX
		goto j
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	u = aZ
	goto j
}
func Fn8683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, bm, L, N, Y, O, bn, bo, p, E, bp, bq, br, F int32
	var Z, n, aa, G, ab, bs, ac, ad, u, bt, H, bu, bv, bw, ae, af int32
	var bx, ag, ah, ai, aj, ak, al, c, am, by, P, bz, v, an, ao, bA int32
	var bB, bC, ap, l, bD, bE, Q, R, aq, ar, as, at, w, au, r, av int32
	var aw, h, ax, ay, az, aA, f, bF, bG, bH, bI, aB, aC, aD, aE, aF int32
	var aG, bJ, S, bK, x, aH, aI, bL, bM, bN, aJ, j, bO, aK, bP, aL int32
	var bQ, bR, i, I, aM, aN, bS, T, bT, y, aO, aP, bU, bV, bW, aQ int32
	var s, bX, bY, U, V, aR, aS, aT, aU, z, t, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, W, J, g, a5, bZ, b0, b1, a6, b2, b3, b4 int32
	var a7, b5, b6, b7, a8, b8, b9, ca, A, cb, cc, cd, ce, k, B, C int32
	var a9, ba, bb, bc, bd, be, bf, d, e, bg, o, q, bh, bi, K, bj int32
	var bk, D int32
	var cf int64
	_, _, _ = br, bt, bw
	X = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = X
	bm = m.G1
	cf = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cf
	if l3 == X {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto b
	}
	if L == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 54689
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 104833
	bu = m.G12
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, H+104287, b)
	a = m.M
b:
	al = m.G1
	Fn8478(m, al+54671, 47, al+2303)
	a = m.M
	D = 0
e:
	m.G0 = b + 80
	return D
c:
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		D = o
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		D = o
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		D = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	D = o
	goto e
a:
	bg = m.G1
	Fn8478(m, bg+54671, e, bg+2303)
	a = m.M
	o = 0
	q = d
	goto c
m:
	am = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[133])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[134])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if v == 0 {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		l = v
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
	l = v
n:
	bD = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bE = m.G21
	if bD == bE {
		goto F
	}
	w = l
	au = b + 68
	r = 0
	av = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	aw = 0
	h = Fn8476(m, w, au, av, aw)
	a = m.M
	if r == aw {
		goto f
	}
	ax = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ax {
		goto f
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ay
	if ay != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	f = 55
	if h == 0 {
		d = c
		e = f
		goto a
	}
	bF = m.G9
	if h == bF {
		goto p
	}
	bG = m.G10
	if h == bG {
		goto p
	}
	bH = m.G5
	if h != bH {
		goto H
	}
p:
	bI = m.G9
	aC = base.B2i32(h == bI)
I:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if aC == 0 {
		goto J
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aF {
		W = n
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aF + 1
	W = n
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = W
	J = 58
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == 0 {
		d = c
		e = J
		goto a
	}
	a5 = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[136])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[137])))
	b1 = m.Env.PyDict_SetItem(m, g, bZ, b0)
	a = m.M
	if b1 < 0 {
		goto d
	}
	a6 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[138])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[139])))
	b4 = m.Env.PyDict_SetItem(m, g, b2, b3)
	a = m.M
	if b4 < 0 {
		goto d
	}
	a7 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[140])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[141])))
	b7 = m.Env.PyDict_SetItem(m, g, b5, b6)
	a = m.M
	if b7 < 0 {
		goto d
	}
	a8 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[142])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[143])))
	ca = m.Env.PyDict_SetItem(m, g, b8, b9)
	a = m.M
	if ca < 0 {
		goto d
	}
	A = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[144])))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[145])))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	k = Fn8472(m, A+813520, 8, cb, c, cc, cd, ce)
	a = m.M
	if k == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = g
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B + 1
	if B == 1073741823 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741824 <= C {
		o = k
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C + 1
	if C == 1073741823 {
		o = k
		q = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = C
	if C != 0 {
		o = k
		q = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = k
	q = c
	goto c
s:
	bx = *(*int32)(unsafe.Add(a, uint32(G)+152))
	ag = m.T0[bx].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if ag != 0 {
		c = ag
		goto m
	}
	ah = 47
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		d = ai
		e = ah
		goto a
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	d = ak
	e = ah
	goto a
K:
	if p == 0 {
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	if af != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
h:
	aa = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[131])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[132])))
	if ab < 1 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bs != 12 {
		goto s
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[132]))) = ad
	u = *(*int32)(unsafe.Add(a, uint32(ac+945652+ad<<2)+2468))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	bt = m.Env.PyObject_Init(m, u, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	c = u
	goto m
j:
	if l2 != 1 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	n = F
	goto h
k:
	O = 0
	bn = m.G1
	bo = Fn8676(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bn+54689, O)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bo < O {
		goto K
	}
	if l2 != 0 {
		n = p
		goto h
	}
	if p != 0 {
		n = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 54689
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 104833
	bp = m.G12
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104287, b+32)
	a = m.M
	goto b
C:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto k
E:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto t
	}
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ao, bB)
	a = m.M
	if bC != 0 {
		goto N
	}
	d = c
	e = 55
	goto a
t:
	ap = Fn8485(m, P)
	a = m.M
	if ap != 0 {
		l = ap
		goto n
	}
	d = c
	e = 55
	goto a
N:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
F:
	Q = *(*int32)(unsafe.Add(a, uint32(l)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
O:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
P:
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	w = Q
	au = b + 64
	r = R
	av = 2
	goto G
v:
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		d = c
		e = f
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		d = c
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = c
	e = f
	goto a
Q:
	if 1073741823 < I {
		d = c
		e = f
		goto a
	}
	bd = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		d = c
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = c
	e = f
	goto a
R:
	bb = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bb {
		d = c
		e = f
		goto a
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bc
	if bc != 0 {
		d = c
		e = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = c
	e = f
	goto a
H:
	aB = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if aB < 0 {
		goto R
	}
	aC = aB
	goto I
J:
	aG = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[133])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[135])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if x == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		j = x
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	j = x
w:
	bO = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[147])))
	bP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aL == 0 {
		goto T
	}
	bQ = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, j, aK)
	a = m.M
	i = bQ
U:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if i == 0 {
		goto Q
	}
	if 1073741823 < I {
		goto x
	}
	aM = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aN = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[133])))
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[148])))
	bT = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bS, T, bT)
	a = m.M
	if y == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		s = y
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aO + 1
	s = y
y:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bY = m.G21
	if bX == bY {
		goto W
	}
	z = i
	t = 0
	aV = b + 68
	aW = -2147483646
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = t
	aX = 0
	aY = Fn8476(m, z, aV, aW, aX)
	a = m.M
	if t == aX {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto z
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
z:
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if aY == 0 {
		d = c
		e = f
		goto a
	}
	W = aY
	goto r
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto Y
	}
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, aI, bM)
	a = m.M
	if bN == 0 {
		d = c
		e = f
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aJ = Fn8485(m, S)
	a = m.M
	if aJ == 0 {
		d = c
		e = f
		goto a
	}
	j = aJ
	goto w
T:
	bR = m.Env.PyObject_GetAttr(m, j, aK)
	a = m.M
	i = bR
	goto U
V:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto Z
	}
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aP, bV)
	a = m.M
	if bW == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aQ = Fn8485(m, T)
	a = m.M
	if aQ == 0 {
		goto v
	}
	s = aQ
	goto y
W:
	U = *(*int32)(unsafe.Add(a, uint32(i)+8))
	V = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aR {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aR + 1
aa:
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aS + 1
ab:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto B
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	z = U
	t = V
	aV = b + 64
	aW = 3
	goto X
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		d = c
		e = J
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		d = c
		e = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = c
	e = J
	goto a
}
func Fn8802(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, C, bi, D, E, V, F, W, G, X, H, Y, I, bj, bk int32
	var Z, bl, aa, bm, ab, k, bn, J, bo, K, bp, q, ac, L, N, ad int32
	var O, ae, P, af, bq, ag, br, ah, l, bs, ai, aj, bt, bu, bv, j int32
	var ak, bw, bx, Q, by, R, bz, n, al, am, bA, bB, bC, an, e, bD int32
	var bE, S, T, ao, ap, aq, ar, g, as, d, at, bF, i, au, f, av int32
	var aw, ax, ay, az, aA, bG, aB, bH, aC, bI, bJ, c, bK, bL, aD, r int32
	var aE, bM, bN, bO, aF, s, aG, aH, bP, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, o, aX, aY, h, t, aZ, a0, u int32
	var a1, a2, v, a3, a4, w, a5, a6, U, x, bQ, bR, bS, y, a7, a8 int32
	var z, a9, ba, A, bb, bc, B, bd, be, bf, p int32
	var bg, bT, bU int64
	_, _, _ = bs, bv, bS
	bh = m.G0
	b = bh - 112
	m.G0 = b
	bg = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bg
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bg
	C = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bT = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bU
	if l3 == 0 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto g
	}
	if D == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 7115
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l + 21920
	bs = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto J
	}
	ai = l + 5130
K:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if l2 < 3 {
		goto L
	}
	aj = 4
M:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aj
	bt = m.G12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, l+104287, b)
	a = m.M
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto h
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto i
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto i
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto j
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
j:
	bf = m.G1
	Fn8478(m, bf+7051, 754, bf+2303)
	a = m.M
	p = 0
c:
	m.G0 = b + 112
	return p
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a7 {
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a8
	if a8 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = U
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 7115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 5883
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21920
	bQ = m.G12
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, x+104287, b+32)
	a = m.M
	goto g
a:
	ak = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[133])))
	R = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[152])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if n == 0 {
		goto N
	}
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		e = n
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = al + 1
	e = n
v:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G21
	if bD == bE {
		goto O
	}
	g = e
	as = b + 64 | 4
	d = 0
	at = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[153])))
	if i == 0 {
		goto Q
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = au + 1
R:
	f = m.Env.PyObject_Vectorcall(m, g, as, at, i)
	a = m.M
	if d == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	if f == 0 {
		goto d
	}
	bG = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[154])))
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aC == 0 {
		goto S
	}
	bI = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, Q, aB)
	a = m.M
	c = bI
T:
	if c == 0 {
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G32
	if bK != bL {
		goto V
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD <= r {
		goto y
	}
	if r <= aD>>1 {
		goto y
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aE + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + 1
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bM+r<<2))) = f
e:
	aS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		o = aU
		goto A
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	o = aW
A:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		h = o
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		h = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = o
f:
	t = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if t == 0 {
		goto m
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto n
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto n
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		p = h
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		p = h
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		p = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	p = h
	goto c
q:
	switch l2 + -3 {
	case 0:
		L = 0
		goto B
	case 1:
		goto X
	default:
		goto I
	}
r:
	I = 0
	bj = m.G1
	bk = Fn8676(m, l3, l1+l2<<2, b+64, I, b+96, l2, D, bj+7115, I)
	a = m.M
	if bk < I {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		k = Z
		goto Y
	}
	bl = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aa {
		goto Z
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = aa + 1
Z:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	k = ab
Y:
	if 2 < uint32(l2) {
		j = k
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto aa
	}
	U = l2
	goto k
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto s
u:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto t
H:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto u
aa:
	J = l2 + 1
	if J == 3 {
		j = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+J<<2)))
	if bo == 0 {
		U = J
		goto k
	}
	K = l2 + 2
	if K == 3 {
		j = k
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bp == 0 {
		U = K
		goto k
	}
	j = k
	goto a
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < af {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = af + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = P
	if L != 0 {
		j = L
		goto a
	}
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto ai
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
ai:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	j = ah
	goto a
X:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	L = q
	goto B
J:
	ai = l + 5883
	goto K
L:
	aj = 3
	goto M
C:
	o = 0
	goto A
U:
	aR = m.G1
	Fn8478(m, aR+7051, 756, aR+2303)
	a = m.M
	goto C
D:
	aQ = m.G1
	Fn8478(m, aQ+7051, 755, aQ+2303)
	a = m.M
	h = 0
	goto f
N:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto ak
	}
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC == 0 {
		goto D
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	an = Fn8485(m, R)
	a = m.M
	if an == 0 {
		goto D
	}
	e = an
	goto v
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
al:
	ap = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ap {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ap + 1
am:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto E
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	g = S
	as = b + 64
	d = T
	at = 2
	goto P
d:
	aP = m.G1
	Fn8478(m, aP+7051, 755, aP+2303)
	a = m.M
	h = 0
	goto f
Q:
	if d == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
S:
	bJ = m.Env.PyObject_GetAttr(m, Q, aB)
	a = m.M
	c = bJ
	goto T
F:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto G
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	aK = m.G1
	Fn8478(m, aK+7051, 756, aK+2303)
	a = m.M
	goto C
y:
	bP = m.Env.PyList_Append(m, c, f)
	a = m.M
	if 0 <= bP {
		goto e
	}
	goto F
V:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aF = 0
	s = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), aF)
	a = m.M
	if s == aF {
		goto F
	}
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
}
func Fn9468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a4, b, T, v, U, C, V, D, W, E, X, F, a5, a6, G int32
	var Y, H, Z, I, aa, w, a7, a8, a9, J, ba, bb, ab, ac, K, L int32
	var bc, N, O, i, j, bd, be, bf, bg, ad, bh, d, c, ae, bi, af int32
	var bj, bk, bl, l, P, ag, ah, bm, ai, bn, bo, bp, bq, br, aj, bs int32
	var ak, bt, n, bu, al, bv, bw, am, an, bx, ao, by, bz, bA, o, Q int32
	var ap, aq, bB, ar, bC, bD, bE, bF, bG, as, bH, at, bI, p, bJ, au int32
	var av, bK, aw, bL, bM, bN, q, R, ax, ay, bO, az, bP, bQ, bR, bS int32
	var bT, aA, bU, aB, bV, r, bW, aC, aD, bX, k, aE, bY, bZ, g, aF int32
	var aG, h, aH, b0, b1, b2, b3, s, aI, aJ, aK, aL, aM, b4, b5, b6 int32
	var b7, aN, aO, aP, e, aQ, f, x, aR, aS, aT, aU, aV, aW, t, y int32
	var b8, b9, ca, z, aX, aY, A, aZ, a0, B, a1, a2, a3, u int32
	var cb, cc int64
	_, _, _ = a9, b7, ca
	S = 0
	a4 = m.G0
	b = a4 - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	T = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[157])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	if l3 == S {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 66048
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 21920
	a7 = m.G12
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+104287, b+16)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	a3 = m.G1
	Fn9364(m, a3+66031, 284, a3+2775)
	a = m.M
	u = 0
f:
	m.G0 = b + 112
	return u
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 66048
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 21920
	b8 = m.G12
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, y+104287, b+48)
	a = m.M
	goto d
E:
	t = j + 2
	goto c
F:
	t = j + 3
	goto c
G:
	t = l2 + L
	goto c
g:
	bh = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bh != c {
		goto H
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ae + 1
	f = d
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	if d == 0 {
		goto n
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto n
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if c == 0 {
		u = f
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		u = f
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		u = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = f
	goto f
u:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		O = l2
		goto I
	}
	K = b + 96 + l2<<2
	L = 0
J:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc == 0 {
		goto G
	}
	N = L + 1
	if ac^N != 3 {
		K = K + 4
		L = N
		goto J
	}
	O = l2 + N
I:
	if uint32(l2) < 3 {
		goto g
	}
	i = b + 96 + O<<2
	j = O
K:
	bd = *(*int32)(unsafe.Add(a, uint32(i)))
	if bd == 0 {
		t = j
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if be != 0 {
		goto L
	}
	t = j + 1
	goto c
B:
	J = 0
	ba = m.G1
	bb = Fn9426(m, l3, U, b+80, J, b+96, l2, v, ba+66048, J)
	a = m.M
	if bb < J {
		goto d
	}
	goto u
r:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	F = 0
	a5 = m.G1
	a6 = Fn9426(m, l3, U, b+80, F, b+96, l2, v, a5+66048, F)
	a = m.M
	if a6 < F {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
t:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto s
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto t
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bf == 0 {
		goto E
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bg == 0 {
		goto F
	}
	ad = j + 4
	if ad != 3 {
		i = i + 16
		j = ad
		goto K
	}
	goto g
H:
	bi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[158])))
	if c == af {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G27
	if bj != bk {
		goto S
	}
	bl = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bl != 1 {
		goto v
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+16))
	P = l & 32
	ag = int32(uint32(l)>>2) & 7
	if ag == 1 {
		goto T
	}
	if ag != 2 {
		goto U
	}
	if P == 0 {
		goto V
	}
	if l&64 != 0 {
		goto W
	}
	ah = 28
X:
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(c+ah))))
	n = bm
h:
	if n == 115 {
		goto o
	}
v:
	bx = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[159])))
	if c == ao {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G27
	if by != bz {
		goto Y
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != 1 {
		goto w
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Q = o & 32
	ap = int32(uint32(o)>>2) & 7
	if ap == 1 {
		goto Z
	}
	if ap != 2 {
		goto aa
	}
	if Q == 0 {
		goto ab
	}
	if o&64 != 0 {
		goto ac
	}
	aq = 28
ad:
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(c+aq))))
	p = bB
i:
	if p == 114 {
		goto p
	}
w:
	bK = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[160])))
	if c == aw {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G27
	if bL != bM {
		goto ae
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN != 1 {
		goto x
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+16))
	R = q & 32
	ax = int32(uint32(q)>>2) & 7
	if ax == 1 {
		goto af
	}
	if ax != 2 {
		goto ag
	}
	if R == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	ay = 28
aj:
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(c+ay))))
	r = bO
j:
	if r == 97 {
		goto q
	}
x:
	bX = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[161])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	g = m.Env.PyObject_VectorcallMethod(m, bZ, b+80, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
y:
	h = 294
	if g == 0 {
		e = h
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G27
	if aH == b0 {
		goto al
	}
	b1 = m.G5
	if g != b1 {
		goto am
	}
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	b2 = m.G22
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	s = Fn9359(m, b3, b+84, -2147483647)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if s == 0 {
		e = h
		goto a
	}
	Fn9439(m, s)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		e = h
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL == 0 {
		aP = s
		goto A
	}
	e = h
a:
	aQ = m.G1
	Fn9364(m, aQ+66031, e, aQ+2775)
	a = m.M
	f = 0
	goto b
o:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G27
	if bv != bw {
		goto an
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = am + 1
	f = d
	goto b
S:
	bu = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	al = Fn9464(m, bu)
	a = m.M
	if 0 <= al {
		goto ao
	}
	e = 288
	goto a
U:
	if P == 0 {
		goto ap
	}
	if l&64 != 0 {
		goto aq
	}
	aj = 28
ar:
	ak = c + aj
as:
	bt = *(*int32)(unsafe.Add(a, uint32(ak)))
	n = bt
	goto h
V:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	n = br
	goto h
T:
	if P == 0 {
		goto at
	}
	if l&64 != 0 {
		goto au
	}
	ai = 28
av:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c+ai))))
	n = bn
	goto h
W:
	ah = 20
	goto X
at:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	n = bp
	goto h
au:
	ai = 20
	goto av
ap:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ak = bs
	goto as
aq:
	aj = 20
	goto ar
ao:
	if al == 0 {
		goto v
	}
	goto o
an:
	an = m.Env.PyObject_Str(m, d)
	a = m.M
	if an != 0 {
		f = an
		goto b
	}
	e = 289
	goto a
p:
	av = m.Env.PyObject_Repr(m, d)
	a = m.M
	if av != 0 {
		f = av
		goto b
	}
	e = 291
	goto a
Y:
	bJ = m.Env.PyObject_RichCompare(m, c, ao, int32(2))
	a = m.M
	au = Fn9464(m, bJ)
	a = m.M
	if 0 <= au {
		goto aw
	}
	e = 290
	goto a
aa:
	if Q == 0 {
		goto ax
	}
	if o&64 != 0 {
		goto ay
	}
	as = 28
az:
	at = c + as
aA:
	bI = *(*int32)(unsafe.Add(a, uint32(at)))
	p = bI
	goto i
ab:
	bF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	p = bG
	goto i
Z:
	if Q == 0 {
		goto aB
	}
	if o&64 != 0 {
		goto aC
	}
	ar = 28
aD:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c+ar))))
	p = bC
	goto i
ac:
	aq = 20
	goto ad
aB:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	p = bE
	goto i
aC:
	ar = 20
	goto aD
ax:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	at = bH
	goto aA
ay:
	as = 20
	goto az
aw:
	if au == 0 {
		goto w
	}
	goto p
q:
	aD = m.Env.PyObject_ASCII(m, d)
	a = m.M
	if aD != 0 {
		f = aD
		goto b
	}
	e = 293
	goto a
ae:
	bW = m.Env.PyObject_RichCompare(m, c, aw, int32(2))
	a = m.M
	aC = Fn9464(m, bW)
	a = m.M
	if 0 <= aC {
		goto aE
	}
	e = 292
	goto a
ag:
	if R == 0 {
		goto aF
	}
	if q&64 != 0 {
		goto aG
	}
	aA = 28
aH:
	aB = c + aA
aI:
	bV = *(*int32)(unsafe.Add(a, uint32(aB)))
	r = bV
	goto j
ah:
	bS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	r = bT
	goto j
af:
	if R == 0 {
		goto aJ
	}
	if q&64 != 0 {
		goto aK
	}
	az = 28
aL:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(c+az))))
	r = bP
	goto j
ai:
	ay = 20
	goto aj
aJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	r = bR
	goto j
aK:
	az = 20
	goto aL
aF:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aB = bU
	goto aI
aG:
	aA = 20
	goto aH
aE:
	if aC == 0 {
		goto x
	}
	goto q
A:
	m.Env.X_Py_Dealloc(m, aP)
	a = m.M
	e = h
	goto a
am:
	aM = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 22063
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = m.G12
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aM+21685, b)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		e = h
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		e = h
		goto a
	}
	aP = g
	goto A
}
func Fn10002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, ad, bq, u, ae, H, af, I, ag, J, br, bs, K, ah, L int32
	var ai, v, bt, bu, bv, N, bw, bx, aj, O, P, ak, by, al, am, Q int32
	var o, p, bz, bA, bB, bC, an, bD, ao, ap, l, bE, aq, bF, bG, q int32
	var ar, as, bH, bI, w, bJ, at, bK, bL, h, au, av, bM, bN, aw, ax int32
	var R, ay, az, aA, bO, aB, bP, bQ, i, aC, aD, bR, bS, aE, aF, S int32
	var aG, aH, aI, f, T, d, aJ, bT, bU, aK, aL, aM, x, bV, aN, U int32
	var e, y, j, g, bW, bX, aO, bY, V, aP, W, aQ, X, aR, Y, aS int32
	var aT, bZ, b0, b1, aU, aV, aW, aX, aY, aZ, a0, a1, z, c, a2, a3 int32
	var b2, b3, b4, b5, a4, a5, b6, Z, a6, b7, b8, aa, A, a7, a8, k int32
	var a9, ba, bb, bc, bd, b9, ab, ac, B, be, r, bf, n, C, bg, bh int32
	var D, bi, bj, s, E, ca, cb, cc, F, bk, bl, G, bm, bn, bo, t int32
	var cd int64
	_, _ = bv, cc
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	cd = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cd
	if l3 == 0 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto r
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto G
	case 1:
		goto s
	case 2:
		goto H
	default:
	}
I:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 9076
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21920
	bt = m.G12
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+104287, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
k:
	bo = m.G1
	Fn9920(m, bo+9055, 157, bo+1941)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 9076
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21920
	ca = m.G12
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, E+104287, b+32)
	a = m.M
	goto d
J:
	s = o + 2
	goto b
K:
	s = o + 3
	goto b
g:
	bD = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[165])))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aq == 0 {
		goto L
	}
	bF = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, l, ao)
	a = m.M
	q = bF
M:
	if q != 0 {
		goto N
	}
	r = 172
h:
	bf = m.G1
	Fn9920(m, bf+9055, r, bf+1941)
	a = m.M
	n = 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto l
	}
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto l
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D == 0 {
		t = n
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		t = n
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		t = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	t = n
	goto f
t:
	aj = (2 - l2) & 3
	if aj == 0 {
		Q = l2
		goto O
	}
	O = l2
	P = b + 72 + l2<<2
	ak = aj
P:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if by == 0 {
		s = O
		goto b
	}
	al = O + 1
	am = ak + -1
	if am != 0 {
		O = al
		P = P + 4
		ak = am
		goto P
	}
	Q = al
O:
	if uint32(l2+1) < 3 {
		goto g
	}
	o = Q
	p = b + 72 + Q<<2
Q:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz == 0 {
		s = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bA != 0 {
		goto R
	}
	s = o + 1
	goto b
G:
	N = 0
	bw = m.G1
	bx = Fn9995(m, l3, ae, b+56, N, b+72, l2, u, bw+9076, N)
	a = m.M
	if bx < N {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto g
s:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = 0
	br = m.G1
	bs = Fn9995(m, l3, ae, b+56, J, b+72, l2, u, br+9076, J)
	a = m.M
	if bs < J {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
H:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto s
R:
	bB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bC == 0 {
		goto K
	}
	an = o + 4
	if an != 2 {
		o = an
		p = p + 16
		goto Q
	}
	goto g
L:
	bG = m.Env.PyObject_GetAttr(m, l, ao)
	a = m.M
	q = bG
	goto M
N:
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	bH = m.G9
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if q != bH {
		goto W
	}
	bJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[166])))
	if w == 0 {
		goto X
	}
	bK = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l, at)
	a = m.M
	h = bK
Y:
	au = 173
	if h == 0 {
		r = au
		goto h
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	aw = m.Env.PyObject_VectorcallMethod(m, bN, b+56, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto m
	}
	R = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		az = R
		goto aa
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto m
	}
	az = ay
aa:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if aw != 0 {
		f = aw
		goto v
	}
	r = au
	goto h
v:
	T = 0
	d = m.Env.PyList_New(m, T)
	a = m.M
	if d == T {
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G32
	if aJ == bT {
		goto ab
	}
	bU = m.G31
	if aJ != bU {
		goto ac
	}
ab:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		U = aK
		e = f
		y = aK
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
	aM = 0
	U = aM
	e = f
	y = aM
w:
	j = U
	g = 0
n:
	if y != 0 {
		goto ad
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = m.G32
	aO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bW != bX {
		goto ae
	}
	if aO <= j {
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	V = *(*int32)(unsafe.Add(a, uint32(bY+j<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(V)))
	if aP < 1073741824 {
		X = V
		aR = aP
		goto x
	}
	Y = V
y:
	z = j + 1
	c = Y
af:
	if g == 0 {
		goto o
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	b2 = m.G9
	if c == b2 {
		goto z
	}
	b3 = m.G10
	if c == b3 {
		goto z
	}
	b4 = m.G5
	if c != b4 {
		goto ag
	}
z:
	b5 = m.G9
	a5 = base.B2i32(c == b5)
ah:
	if a5 == 0 {
		j = z
		g = c
		goto n
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b6 <= Z {
		goto ai
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a6 + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Z + 1
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b7+Z<<2))) = c
	j = z
	g = c
	goto n
W:
	bO = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[168])))
	if w == 0 {
		goto ak
	}
	bP = m.T0[w].(func(*base.Module, int32, int32) int32)(m, l, aB)
	a = m.M
	i = bP
al:
	aC = 175
	if i == 0 {
		r = aC
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	aE = m.Env.PyObject_VectorcallMethod(m, bS, b+56, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto p
	}
	S = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = S
	if S != 0 {
		aH = S
		goto an
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG
an:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if aE == 0 {
		r = aC
		goto h
	}
	f = aE
	goto v
X:
	bL = m.Env.PyObject_GetAttr(m, l, at)
	a = m.M
	h = bL
	goto Y
ak:
	bQ = m.Env.PyObject_GetAttr(m, l, aB)
	a = m.M
	i = bQ
	goto al
A:
	if 1073741823 < ab {
		n = B
		goto i
	}
	be = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = be
	if be != 0 {
		n = B
		goto i
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	n = B
	goto i
c:
	bd = m.G1
	Fn9920(m, bd+9055, 176, bd+1941)
	a = m.M
	b9 = *(*int32)(unsafe.Add(a, uint32(f)))
	ab = b9
	ac = f
	B = T
	goto A
a:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto B
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if k == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
ac:
	x = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if x == 0 {
		k = 0
		goto a
	}
	bV = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bV)+112))
	if aN == 0 {
		k = x
		goto a
	}
	U = -1
	e = x
	y = aN
	goto w
C:
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		k = e
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		k = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = e
	goto a
D:
	if aa == 0 {
		k = e
		goto a
	}
	A = aa
	goto C
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto E
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	if g == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto F
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a0 <= 1073741823 {
		goto ao
	}
	n = d
	goto i
ad:
	aS = m.T0[y].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if aS != 0 {
		z = j
		c = aS
		goto af
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto j
	}
	bZ = m.G23
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn9940(m, aT, b0)
	a = m.M
	if b1 != 0 {
		goto ap
	}
	aa = g
	goto D
x:
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
	Y = X
	goto y
ae:
	if aO <= j {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(e+16+j<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aQ {
		Y = W
		goto y
	}
	X = W
	aR = aQ
	goto x
ap:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
ao:
	a1 = a0 + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	ab = a1
	ac = d
	B = d
	goto A
ag:
	a4 = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if a4 < 0 {
		aa = c
		goto D
	}
	a5 = a4
	goto ah
ai:
	b8 = m.Env.PyList_Append(m, d, c)
	a = m.M
	if b8 == 0 {
		j = z
		g = c
		goto n
	}
	A = c
	goto C
}
func Fn10677(m *base.Module) int32 {
	a := m.M
	var a6, b, y, z, A, B, C, a7, D, f, a8, a9, E, g, ba, bb int32
	var F, h, bc, bd, G, i, be, bf, H, j, bg, bh, I, J, bi, K int32
	var L, k, bj, bk, N, l, bl, bm, O, P, bn, Q, R, n, bo, bp int32
	var bq, S, T, br, U, V, W, bs, X, Y, c, bt, bu, bv, bw, bx int32
	var Z, o, by, bz, aa, p, bA, bB, ab, ac, bC, ad, q, bD, bE, ae int32
	var r, bF, bG, af, s, bH, bI, ag, ah, bJ, ai, aj, ak, bK, al, am int32
	var an, bL, ao, ap, aq, bM, ar, as, bN, at, t, bO, bP, au, av, bQ int32
	var aw, ax, bR, ay, az, bS, aA, aB, bT, aC, aD, bU, aE, u, bV, bW int32
	var aF, aG, bX, aH, v, bY, bZ, aI, w, b0, b1, aJ, b2, b3, aK, aL int32
	var b4, aM, aN, b5, aO, b6, b7, aP, x, b8, b9, aQ, aR, ca, e, cb int32
	var cc, cd, aS, ce, d, cf, cg, aT, ch, ci, aU, aV, aW, cj, aX, aY int32
	var aZ, ck, a0, a1, cl, a2, a3, cm, a4, a5 int32
	var cn, co int64
	a6 = m.G0
	b = a6 - 32
	m.G0 = b
	y = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[170]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[171])))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[172]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[174]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[179]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[181]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[183]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[187])))
	K = m.G5
	L = m.Env.PySlice_New(m, K, bi, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[188]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[191]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[189])))
	Q = m.G5
	R = m.Env.PySlice_New(m, Q, bn, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[192]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[189])))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[193])))
	bq = m.G5
	S = m.Env.PySlice_New(m, bo, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[194]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[189])))
	U = m.G5
	V = m.Env.PySlice_New(m, br, U, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[195]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[187])))
	X = m.G5
	Y = m.Env.PySlice_New(m, bs, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[196]))) = Y
	if Y == 0 {
		goto a
	}
	c = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	Z = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[202]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[206]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[208]))) = ad
	if ad == 0 {
		goto a
	}
	q = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[211]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[212]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[215]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[193])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, bJ, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[216]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[217])))
	al = m.G5
	am = m.Env.PySlice_New(m, al, bK, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[218]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[217])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, bL, ao, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[219]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[221]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[222]))) = at
	if at == 0 {
		goto a
	}
	t = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[224]))) = au
	if au == 0 {
		goto a
	}
	av = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[225]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[226]))) = ay
	if ay == 0 {
		goto a
	}
	az = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	aA = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[227]))) = aA
	if aA == 0 {
		goto a
	}
	aB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	aC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[228]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[230]))) = aE
	if aE == 0 {
		goto a
	}
	u = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	aF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[233]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[234])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[235]))) = aH
	if aH == 0 {
		goto a
	}
	v = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[236])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[237])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[238]))) = aI
	if aI == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[239])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	aJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[241]))) = aJ
	if aJ == 0 {
		goto a
	}
	b2 = m.G10
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	aK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[242]))) = aK
	if aK == 0 {
		goto a
	}
	aL = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	aM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[244]))) = aM
	if aM == 0 {
		goto a
	}
	aN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[246]))) = aO
	if aO == 0 {
		goto a
	}
	b6 = m.G9
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[247]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[250]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	e = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[249])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	aS = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252]))) = aS
	if aS == 0 {
		goto a
	}
	ce = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[253])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G39
	if cf != cg {
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aT + 1
d:
	ch = m.G1
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[254]))) = d
b:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[256]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	a0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[257]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[258]))) = a2
	if a2 == 0 {
		goto a
	}
	a3 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	a4 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[259]))) = a4
	if a4 != 0 {
		a5 = 0
		goto e
	}
a:
	a5 = -1
e:
	m.G0 = b + 32
	return a5
c:
	ci = m.G1
	aU = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[254]))) = aU
	if aU == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn11176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ad, ba, A, ae, L, af, N, ag, bb, bc, O, ah, P, ai int32
	var B, bd, be, bf, bg, bh, aj, Q, R, ak, bi, al, am, S, j, k int32
	var bj, bk, bl, bm, an, ao, C, f, bn, T, bo, q, ap, aq, bp, bq int32
	var br, ar, h, as, at, au, bs, av, bt, aw, bu, bv, d, U, D, bw int32
	var ax, bx, ay, by, bz, c, r, bA, az, bB, bC, bD, V, bE, bF, bG int32
	var aA, bH, bI, bJ, bK, aB, bL, s, W, bM, aC, X, aD, aE, aF, aG int32
	var t, bN, aH, Y, Z, aa, bO, bP, ab, aI, bQ, ac, bR, bS, bT, aJ int32
	var bU, bV, bW, bX, bY, bZ, aK, b0, b1, b2, aL, b3, b4, b5, b6, b7 int32
	var b8, aM, b9, ca, cb, cc, cd, ce, aN, cf, E, aO, cg, ch, aP, ci int32
	var u, cj, aQ, aR, ck, cl, g, aS, e, aT, aU, aV, aW, aX, aY, v int32
	var w, x, aZ, cm, F, G, l, n, a0, a1, i, H, a2, a3, y, I int32
	var cn, co, cp, J, a4, a5, K, a6, a7, a8, z int32
	var cq int64
	var cr, cs, o, p float64
	_, _ = bf, cp
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto o
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 94877
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+104287, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	a8 = m.G1
	Fn11017(m, a8+94867, 309, a8+2551)
	a = m.M
	z = 0
h:
	m.G0 = b + 80
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 94877
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21920
	cn = m.G12
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, I+104287, b+32)
	a = m.M
	goto f
D:
	y = j + 2
	goto d
E:
	y = j + 3
	goto d
i:
	ao = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[262])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[263])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bn, T, bo)
	a = m.M
	if q == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		h = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	h = q
q:
	as = m.Env.PyObject_IsInstance(m, C, h)
	a = m.M
	if as != -1 {
		goto G
	}
	v = h
	w = 0
	x = 310
j:
	Fn10992(m, v)
	a = m.M
	Fn10992(m, w)
	a = m.M
	aZ = m.G1
	Fn11017(m, aZ+94867, x, aZ+2551)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = cm
	G = 0
r:
	if F == 0 {
		i = G
		goto l
	}
	l = F
	n = G
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		i = n
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		i = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = n
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = i
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		z = i
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		z = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = i
	goto h
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 72 + l2<<2
	ak = aj
I:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if bi == 0 {
		y = Q
		goto d
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto I
	}
	S = al
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = S
	k = b + 72 + S<<2
J:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		y = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto K
	}
	y = j + 1
	goto d
A:
	bg = m.G1
	bh = Fn11118(m, l3, ae, b+56, b+72, l2, A, bg+94877)
	a = m.M
	if bh < 0 {
		goto f
	}
	goto s
o:
	if l2 != 2 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto i
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bb = m.G1
	bc = Fn11118(m, l3, ae, b+56, b+72, l2, A, bb+94877)
	a = m.M
	if bc < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
K:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	an = j + 4
	if an != 2 {
		j = an
		k = k + 16
		goto J
	}
	goto i
t:
	v = 0
	w = aX
	x = aY
	goto j
u:
	aX = 0
	aY = 310
	goto t
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto P
	}
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn11023(m, T)
	a = m.M
	if ar == 0 {
		goto u
	}
	h = ar
	goto q
G:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if as == 0 {
		goto Q
	}
	bs = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[264])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aw == 0 {
		goto R
	}
	bu = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bu
S:
	U = 0
	D = 311
	if d == U {
		aX = U
		aY = D
		goto t
	}
	bw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[264])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ay == 0 {
		goto T
	}
	by = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, C, ax)
	a = m.M
	c = by
U:
	if c == 0 {
		v = d
		w = U
		x = D
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G29
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G29
	if az != bB {
		goto W
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G9
	if base.F64_le(cs, cr) == 0 {
		goto c
	}
	e = bC
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		l = f
		n = e
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		l = f
		n = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto m
e:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
	e = g
	goto a
x:
	cl = m.G10
	g = cl
	goto e
y:
	ck = m.G9
	if aR < 1 {
		g = ck
		goto e
	}
	goto x
n:
	cj = m.G9
	if u == 0 {
		g = cj
		goto e
	}
	if s&2 != 0 {
		goto X
	}
	aQ = u
Y:
	aR = aQ
	goto y
c:
	ci = m.G10
	e = ci
	goto a
b:
	aP = m.Env.PyObject_RichCompare(m, d, c, int32(1))
	a = m.M
	if aP != 0 {
		e = aP
		goto a
	}
	v = d
	w = c
	x = D
	goto j
Z:
	cg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ch = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = cg - ch
	goto n
Q:
	cf = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[265])))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		F = f
		G = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
	F = f
	G = E
	goto r
R:
	bv = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bv
	goto S
T:
	bz = m.Env.PyObject_GetAttr(m, C, ax)
	a = m.M
	c = bz
	goto U
V:
	bJ = m.G28
	if r != bJ {
		goto aa
	}
	bK = m.G9
	if d == c {
		e = bK
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G28
	if aB != bL {
		goto ab
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != W {
		goto ac
	}
	t = int32(uint32(s) >> 3)
ad:
	bN = m.G9
	if t == 0 {
		g = bN
		goto e
	}
	if t == 1 {
		goto Z
	}
	aH = t<<2 + 8
	Y = d + aH
	Z = t
	aa = c + aH
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bO - bP
	if uint32(Z) < 2 {
		u = ab
		goto n
	}
	aI = -4
	if ab == 0 {
		Y = Y + aI
		Z = Z + -1
		aa = aa + aI
		goto ae
	}
	u = ab
	goto n
W:
	bD = m.G28
	if az != bD {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G9
	if base.F64_le(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto c
	}
	e = bF
	goto a
af:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ag
	}
	bG = m.G9
	if base.F64_le(o, float64(0)) == 0 {
		goto c
	}
	e = bG
	goto a
ag:
	aA = V & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ah
	}
	if 1 < uint32(aA) {
		goto c
	}
	bH = m.G9
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = bH
	goto a
ah:
	bI = m.G9
	if aA == 0 {
		e = bI
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
aa:
	bW = m.G27
	if r != bW {
		goto ai
	}
	bX = m.G9
	if d == c {
		e = bX
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G27
	if bY != bZ {
		goto b
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto z
	}
	b0 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b0 == 0 {
		goto z
	}
	v = d
	w = c
	x = D
	goto j
ab:
	bQ = m.G29
	if aB != bQ {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = m.G9
	if base.F64_ge(p, base.F64_convert_i32_s(bR*(1-ac&3))) != 0 {
		e = bS
		goto a
	}
	goto c
ac:
	bM = m.G9
	aC = 3
	X = s & aC
	aD = W & aC
	if uint32(aD) < uint32(X) {
		g = bM
		goto e
	}
	if uint32(X) < uint32(aD) {
		goto x
	}
	aE = 3
	aF = int32(uint32(s) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(W)>>(uint(aE)%32))) * (1 - X)
	if aG != 0 {
		aR = aG
		goto y
	}
	t = aF
	goto ad
aj:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	bT = m.G9
	if base.F64_ge(p, float64(0)) == 0 {
		goto c
	}
	e = bT
	goto a
ak:
	aJ = ac & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	bU = m.G9
	if 1 < uint32(aJ) {
		e = bU
		goto a
	}
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		goto c
	}
	goto b
al:
	if aJ == 0 {
		goto c
	}
	bV = m.G9
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bV
	goto a
z:
	cd = m.G10
	ce = m.G9
	if aK < 1 {
		goto am
	}
	aN = cd
an:
	e = aN
	goto a
ai:
	b1 = m.G35
	if r != b1 {
		goto ao
	}
	b2 = m.G9
	if d == c {
		e = b2
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G35
	if aL != b3 {
		goto ap
	}
	b4 = Fn11177(m, d, c)
	a = m.M
	e = b4
	goto a
ao:
	b7 = m.G36
	if r != b7 {
		goto b
	}
	b8 = m.G9
	if d == c {
		e = b8
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G36
	if aM != b9 {
		goto aq
	}
	ca = Fn11179(m, d, c)
	a = m.M
	e = ca
	goto a
ap:
	b5 = m.G36
	if aL != b5 {
		goto b
	}
	b6 = Fn11178(m, d, c)
	a = m.M
	e = b6
	goto a
aq:
	cb = m.G35
	if aM != cb {
		goto b
	}
	cc = Fn11180(m, d, c)
	a = m.M
	e = cc
	goto a
am:
	aN = ce
	goto an
X:
	aQ = 0 - u
	goto Y
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ad, ba, A, ae, L, af, N, ag, bb, bc, O, ah, P, ai int32
	var B, bd, be, bf, bg, bh, aj, Q, R, ak, bi, al, am, S, j, k int32
	var bj, bk, bl, bm, an, ao, C, f, bn, T, bo, q, ap, aq, bp, bq int32
	var br, ar, h, as, at, au, bs, av, bt, aw, bu, bv, d, U, D, bw int32
	var ax, bx, ay, by, bz, c, r, bA, az, bB, bC, bD, V, bE, bF, bG int32
	var aA, bH, bI, bJ, bK, aB, bL, s, W, aC, X, aD, bM, aE, aF, aG int32
	var t, bN, aH, Y, Z, aa, bO, bP, ab, aI, bQ, ac, bR, bS, bT, aJ int32
	var bU, bV, bW, bX, bY, bZ, b0, aK, b1, b2, b3, aL, b4, b5, b6, b7 int32
	var b8, b9, aM, ca, cb, cc, cd, ce, cf, aN, cg, E, aO, ch, ci, aP int32
	var u, cj, aQ, aR, ck, cl, g, aS, e, aT, aU, aV, aW, aX, aY, v int32
	var w, x, aZ, cm, F, G, l, n, a0, a1, i, H, a2, a3, y, I int32
	var cn, co, cp, J, a4, a5, K, a6, a7, a8, z int32
	var cq int64
	var cr, cs, o, p float64
	_, _ = bf, cp
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ad = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == 0 {
		goto o
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto f
	}
	if A == 0 {
		goto o
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto p
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 94906
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21920
	bd = m.G12
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+104287, b)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if K == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
k:
	a8 = m.G1
	Fn11017(m, a8+94896, 314, a8+2551)
	a = m.M
	z = 0
h:
	m.G0 = b + 80
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if J == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 94906
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3020
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21920
	cn = m.G12
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, I+104287, b+32)
	a = m.M
	goto f
D:
	y = j + 2
	goto d
E:
	y = j + 3
	goto d
i:
	ao = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[262])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[263])))
	bo = *(*int32)(unsafe.Add(a, uint32(T)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bn, T, bo)
	a = m.M
	if q == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		h = q
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ap + 1
	h = q
q:
	as = m.Env.PyObject_IsInstance(m, C, h)
	a = m.M
	if as != -1 {
		goto G
	}
	v = h
	w = 0
	x = 315
j:
	Fn10992(m, v)
	a = m.M
	Fn10992(m, w)
	a = m.M
	aZ = m.G1
	Fn11017(m, aZ+94896, x, aZ+2551)
	a = m.M
	cm = *(*int32)(unsafe.Add(a, uint32(b)+72))
	F = cm
	G = 0
r:
	if F == 0 {
		i = G
		goto l
	}
	l = F
	n = G
m:
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a0 {
		i = n
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a1
	if a1 != 0 {
		i = n
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = n
l:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H == 0 {
		z = i
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a2 {
		z = i
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a3
	if a3 != 0 {
		z = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	z = i
	goto h
s:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto H
	}
	Q = l2
	R = b + 72 + l2<<2
	ak = aj
I:
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if bi == 0 {
		y = Q
		goto d
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto I
	}
	S = al
H:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = S
	k = b + 72 + S<<2
J:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		y = j
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto K
	}
	y = j + 1
	goto d
A:
	bg = m.G1
	bh = Fn11118(m, l3, ae, b+56, b+72, l2, A, bg+94906)
	a = m.M
	if bh < 0 {
		goto f
	}
	goto s
o:
	if l2 != 2 {
		goto C
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto i
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	bb = m.G1
	bc = Fn11118(m, l3, ae, b+56, b+72, l2, A, bb+94906)
	a = m.M
	if bc < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto s
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	goto p
K:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	an = j + 4
	if an != 2 {
		j = an
		k = k + 16
		goto J
	}
	goto i
t:
	v = 0
	w = aX
	x = aY
	goto j
u:
	aX = 0
	aY = 315
	goto t
F:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto P
	}
	bp = m.G16
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn11023(m, T)
	a = m.M
	if ar == 0 {
		goto u
	}
	h = ar
	goto q
G:
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	if as == 0 {
		goto Q
	}
	bs = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[264])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aw == 0 {
		goto R
	}
	bu = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	d = bu
S:
	U = 0
	D = 316
	if d == U {
		aX = U
		aY = D
		goto t
	}
	bw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[264])))
	bx = *(*int32)(unsafe.Add(a, uint32(C)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ay == 0 {
		goto T
	}
	by = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, C, ax)
	a = m.M
	c = by
U:
	if c == 0 {
		v = d
		w = U
		x = D
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G29
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G29
	if az != bB {
		goto W
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G9
	if base.F64_ge(cs, cr) == 0 {
		goto c
	}
	e = bC
a:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		l = f
		n = e
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		l = f
		n = e
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = f
	n = e
	goto m
e:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		e = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aS + 1
	e = g
	goto a
x:
	cl = m.G10
	g = cl
	goto e
y:
	ck = m.G9
	if -1 < aR {
		g = ck
		goto e
	}
	goto x
n:
	cj = m.G9
	if u == 0 {
		g = cj
		goto e
	}
	if s&2 != 0 {
		goto X
	}
	aQ = u
Y:
	aR = aQ
	goto y
b:
	aP = m.Env.PyObject_RichCompare(m, d, c, int32(5))
	a = m.M
	if aP != 0 {
		e = aP
		goto a
	}
	v = d
	w = c
	x = D
	goto j
Z:
	ch = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ci = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = ch - ci
	goto n
Q:
	cg = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[265])))
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		F = f
		G = E
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aO + 1
	F = f
	G = E
	goto r
R:
	bv = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	d = bv
	goto S
T:
	bz = m.Env.PyObject_GetAttr(m, C, ax)
	a = m.M
	c = bz
	goto U
aa:
	bX = m.G27
	if r != bX {
		goto ab
	}
	bY = m.G9
	if d == c {
		e = bY
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G27
	if bZ != b0 {
		goto b
	}
	aK = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if aK != -1 {
		goto z
	}
	b1 = m.Env.PyErr_Occurred(m)
	a = m.M
	if b1 == 0 {
		goto z
	}
	v = d
	w = c
	x = D
	goto j
c:
	bW = m.G10
	e = bW
	goto a
V:
	bJ = m.G28
	if r != bJ {
		goto aa
	}
	bK = m.G9
	if d == c {
		e = bK
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G28
	if aB != bL {
		goto ac
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s != W {
		goto ad
	}
	t = int32(uint32(s) >> 3)
ae:
	bN = m.G9
	if t == 0 {
		g = bN
		goto e
	}
	if t == 1 {
		goto Z
	}
	aH = t<<2 + 8
	Y = d + aH
	Z = t
	aa = c + aH
af:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = bO - bP
	if uint32(Z) < 2 {
		u = ab
		goto n
	}
	aI = -4
	if ab == 0 {
		Y = Y + aI
		Z = Z + -1
		aa = aa + aI
		goto af
	}
	u = ab
	goto n
W:
	bD = m.G28
	if az != bD {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G9
	if base.F64_ge(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto c
	}
	e = bF
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ah
	}
	bG = m.G9
	if base.F64_ge(o, float64(0)) == 0 {
		goto c
	}
	e = bG
	goto a
ah:
	aA = V & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ai
	}
	bH = m.G9
	if 1 < uint32(aA) {
		e = bH
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto b
	}
	goto c
ai:
	if aA == 0 {
		goto c
	}
	bI = m.G9
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bI
	goto a
ac:
	bQ = m.G29
	if aB != bQ {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = m.G9
	if base.F64_le(p, base.F64_convert_i32_s(bR*(1-ac&3))) == 0 {
		goto c
	}
	e = bS
	goto a
ad:
	aC = 3
	X = s & aC
	aD = W & aC
	if uint32(aD) < uint32(X) {
		goto x
	}
	bM = m.G9
	if uint32(X) < uint32(aD) {
		g = bM
		goto e
	}
	aE = 3
	aF = int32(uint32(s) >> (uint(aE) % 32))
	aG = (aF - int32(uint32(W)>>(uint(aE)%32))) * (1 - X)
	if aG != 0 {
		aR = aG
		goto y
	}
	t = aF
	goto ae
aj:
	if uint64(base.I64_reinterpret_f64(p)<<1) < 18437736874454810624 {
		goto ak
	}
	bT = m.G9
	if base.F64_le(p, float64(0)) == 0 {
		goto c
	}
	e = bT
	goto a
ak:
	aJ = ac & 3
	if base.F64_ge(p, float64(0)) == 0 {
		goto al
	}
	if 1 < uint32(aJ) {
		goto c
	}
	bU = m.G9
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		e = bU
		goto a
	}
	goto b
al:
	bV = m.G9
	if aJ == 0 {
		e = bV
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
z:
	ce = m.G10
	cf = m.G9
	if -1 < aK {
		goto am
	}
	aN = ce
an:
	e = aN
	goto a
ab:
	b2 = m.G35
	if r != b2 {
		goto ao
	}
	b3 = m.G9
	if d == c {
		e = b3
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G35
	if aL != b4 {
		goto ap
	}
	b5 = Fn11182(m, d, c)
	a = m.M
	e = b5
	goto a
ao:
	b8 = m.G36
	if r != b8 {
		goto b
	}
	b9 = m.G9
	if d == c {
		e = b9
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G36
	if aM != ca {
		goto aq
	}
	cb = Fn11184(m, d, c)
	a = m.M
	e = cb
	goto a
ap:
	b6 = m.G36
	if aL != b6 {
		goto b
	}
	b7 = Fn11183(m, d, c)
	a = m.M
	e = b7
	goto a
aq:
	cc = m.G35
	if aM != cc {
		goto b
	}
	cd = Fn11185(m, d, c)
	a = m.M
	e = cd
	goto a
am:
	aN = cf
	goto an
X:
	aQ = 0 - u
	goto Y
}
