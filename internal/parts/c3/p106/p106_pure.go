//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p105"
	"unsafe"
)

func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 36681
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 102944
	bM = m.G15
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, B+102398, b)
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
	Fn359(m, br+36654, 691, br+2146)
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
	Fn359(m, ba+36654, q, ba+2146)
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
	Fn359(m, a1+36654, 695, a1+2146)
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
	Fn359(m, a0+36654, 695, a0+2146)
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
	i = Fn342(m, bG, b+64, 1)
	a = m.M
	if i == 0 {
		goto K
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[2])))
	g = Fn343(m, i, bI)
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
	bB = m.G23
	al = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < al {
		goto P
	}
	bC = m.G23
	*(*int32)(unsafe.Add(a, uint32(bC))) = al + 1
P:
	bD = m.G23
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bD
	A = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	bE = m.G23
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
	bu = Fn490(m, l3, l1+l2<<2, b+64, d, b+80, l2, P, bt+36681, 1)
	a = m.M
	if bu < 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ad != 0 {
		R = ad
		goto R
	}
	bv = m.G23
	ae = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ae {
		goto S
	}
	bw = m.G23
	*(*int32)(unsafe.Add(a, uint32(bw))) = ae + 1
S:
	af = m.G23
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 36681
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, y+102398, b+32)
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
	b4 = Fn559(m, f, d)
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
	b5 = Fn560(m, f, d)
	a = m.M
	aH = b5
	goto ah
ai:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b7 = m.G28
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
func Fn766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, e, a8, n, o, G, p, H, q, a9, ba, I, bb, J, bc int32
	var K, r, L, bd, N, be, O, s, P, bf, Q, bg, R, t, S, bh int32
	var T, bi, U, u, V, bj, g, W, v, X, bk, Y, bl, Z, w, aa int32
	var bm, ab, bn, ac, x, ad, bo, ae, bp, af, y, ag, bq, ah, br, ai int32
	var z, bs, A, bt, B, bu, bv, bw, bx, h, by, bz, bA, aj, i, bB int32
	var bC, bD, C, ak, bE, bF, bG, bH, bI, D, j, al, am, an, ao, bJ int32
	var bK, c, ap, bL, bM, bN, aq, k, ar, bO, as, bP, at, au, bQ, av int32
	var bR, aw, bS, bT, ax, bU, ay, bV, az, bW, bX, aA, bY, aB, bZ, aC int32
	var b0, b1, aD, b2, aE, b3, aF, b4, b5, aG, b6, aH, b7, aI, b8, b9 int32
	var aJ, ca, aK, cb, aL, cc, cd, aM, ce, aN, cf, aO, cg, ch, aP, ci int32
	var aQ, cj, aR, ck, cl, aS, cm, aT, cn, aU, co, cp, aV, cq, aW, cr int32
	var aX, cs, ct, aY, aZ, a0, a1, d, a2, E, F, l, a3, a4, a5, a6 int32
	var f, cu, cv, cw, cx, cy, cz int64
	_, _, _, _ = bx, bA, bD, bI
	a7 = m.G0
	b = a7 - 208
	m.G0 = b
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	e = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = a8
	cu = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cx
	cy = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cy
	cz = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cz
	if l3 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto f
	}
	switch l2 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h + 21592
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, h+102398, b+16)
	a = m.M
b:
	D = 0
o:
	j = *(*int32)(unsafe.Add(a, uint32(b+160+D)))
	if j == 0 {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto c
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
c:
	an = D + 4
	if an != 48 {
		D = an
		goto o
	}
	ao = m.G1
	Fn632(m, ao+75877, 187, ao+1605)
	a = m.M
	a6 = 0
p:
	m.G0 = b + 208
	return a6
q:
	bJ = m.G11
	bK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c = *(*int32)(unsafe.Add(a, uint32(b)+160))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ap {
		goto r
	}
	bL = m.G11
	*(*int32)(unsafe.Add(a, uint32(bL))) = ap + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[17])))
	aq = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aq
	k = m.Env.PyObject_VectorcallMethod(m, bN, b+96, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		goto i
	}
	bO = m.G11
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(bO))) = as
	if as != 0 {
		goto i
	}
	bP = m.G11
	m.Env.X_Py_Dealloc(m, bP)
	a = m.M
i:
	if k != 0 {
		goto s
	}
	d = 202
a:
	a2 = m.G1
	Fn632(m, a2+75877, d, a2+1605)
	a = m.M
	E = 0
j:
	F = 0
t:
	l = *(*int32)(unsafe.Add(a, uint32(b+160+F)))
	if l == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
d:
	a5 = F + 4
	if a5 != 48 {
		F = a5
		goto t
	}
	a6 = E
	goto p
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if C != 0 {
		goto q
	}
	ak = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ak + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bF
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, ak+94253, b+48)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aj
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i + 21592
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, i+102398, b+64)
	a = m.M
	goto b
f:
	if l2 != 2 {
		goto n
	}
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 78734
	bu = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, B+94253, b)
	a = m.M
	goto b
g:
	q = 0
	a9 = m.G1
	ba = Fn760(m, l3, l1+l2<<2, b+96, q, b+160, l2, n, a9+78734, q)
	a = m.M
	if ba < q {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if I != 0 {
		r = I
		goto u
	}
	bb = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(bb)))
	if 1073741823 < J {
		goto v
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(bc))) = J + 1
v:
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = K
	r = K
u:
	L = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if L != 0 {
		s = L
		goto w
	}
	bd = m.G5
	N = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < N {
		goto x
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = N + 1
x:
	O = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = O
	s = O
w:
	P = *(*int32)(unsafe.Add(a, uint32(b)+180))
	if P != 0 {
		t = P
		goto y
	}
	bf = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < Q {
		goto z
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = Q + 1
z:
	R = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = R
	t = R
y:
	S = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if S != 0 {
		u = S
		goto A
	}
	bh = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < T {
		goto B
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = T + 1
B:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = U
	u = U
A:
	V = *(*int32)(unsafe.Add(a, uint32(b)+188))
	if V != 0 {
		v = V
		goto C
	}
	bj = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[18])))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < W {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = W + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = g
	v = g
C:
	X = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if X != 0 {
		w = X
		goto E
	}
	bk = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < Y {
		goto F
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = Y + 1
F:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = Z
	w = Z
E:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+196))
	if aa != 0 {
		x = aa
		goto G
	}
	bm = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto H
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
H:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = ac
	x = ac
G:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if ad != 0 {
		y = ad
		goto I
	}
	bo = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ae {
		goto J
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = ae + 1
J:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = af
	y = af
I:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+204))
	if ag != 0 {
		z = ag
		goto K
	}
	bq = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ah {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ah + 1
L:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = ai
	z = ai
K:
	if 2 <= uint32(l2) {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+160+l2<<2)))
	if bs == 0 {
		aj = l2
		goto k
	}
	A = l2 + 1
	if A == 2 {
		goto e
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+160+A<<2)))
	if bt != 0 {
		goto e
	}
	aj = A
	goto k
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < H {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = H + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = p
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = o
	goto h
s:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
l:
	bQ = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[16])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aw == 0 {
		goto O
	}
	bS = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, C)
	a = m.M
	ax = bS
P:
	if 0 <= ax {
		goto Q
	}
	d = 203
	goto a
O:
	bT = m.Env.PyObject_SetAttr(m, c, av, C)
	a = m.M
	ax = bT
	goto P
Q:
	bU = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[19])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bV)+76))
	if az == 0 {
		goto R
	}
	bW = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, r)
	a = m.M
	aA = bW
S:
	if 0 <= aA {
		goto T
	}
	d = 204
	goto a
R:
	bX = m.Env.PyObject_SetAttr(m, c, ay, r)
	a = m.M
	aA = bX
	goto S
T:
	bY = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[20])))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bZ)+76))
	if aC == 0 {
		goto U
	}
	b0 = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, s)
	a = m.M
	aD = b0
V:
	if 0 <= aD {
		goto W
	}
	d = 205
	goto a
U:
	b1 = m.Env.PyObject_SetAttr(m, c, aB, s)
	a = m.M
	aD = b1
	goto V
W:
	b2 = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[21])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(b3)+76))
	if aF == 0 {
		goto X
	}
	b4 = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, c, aE, t)
	a = m.M
	aG = b4
Y:
	if 0 <= aG {
		goto Z
	}
	d = 206
	goto a
X:
	b5 = m.Env.PyObject_SetAttr(m, c, aE, t)
	a = m.M
	aG = b5
	goto Y
Z:
	b6 = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[22])))
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b7)+76))
	if aI == 0 {
		goto aa
	}
	b8 = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, c, aH, u)
	a = m.M
	aJ = b8
ab:
	if 0 <= aJ {
		goto ac
	}
	d = 207
	goto a
aa:
	b9 = m.Env.PyObject_SetAttr(m, c, aH, u)
	a = m.M
	aJ = b9
	goto ab
ac:
	ca = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[23])))
	cb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(cb)+76))
	if aL == 0 {
		goto ad
	}
	cc = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, v)
	a = m.M
	aM = cc
ae:
	if 0 <= aM {
		goto af
	}
	d = 208
	goto a
ad:
	cd = m.Env.PyObject_SetAttr(m, c, aK, v)
	a = m.M
	aM = cd
	goto ae
af:
	ce = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[24])))
	cf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(cf)+76))
	if aO == 0 {
		goto ag
	}
	cg = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, w)
	a = m.M
	aP = cg
ah:
	if 0 <= aP {
		goto ai
	}
	d = 209
	goto a
ag:
	ch = m.Env.PyObject_SetAttr(m, c, aN, w)
	a = m.M
	aP = ch
	goto ah
ai:
	ci = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[25])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if aR == 0 {
		goto aj
	}
	ck = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, c, aQ, x)
	a = m.M
	aS = ck
ak:
	if 0 <= aS {
		goto al
	}
	d = 210
	goto a
aj:
	cl = m.Env.PyObject_SetAttr(m, c, aQ, x)
	a = m.M
	aS = cl
	goto ak
al:
	cm = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[26])))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cn)+76))
	if aU == 0 {
		goto am
	}
	co = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, c, aT, y)
	a = m.M
	aV = co
an:
	if 0 <= aV {
		goto ao
	}
	d = 211
	goto a
am:
	cp = m.Env.PyObject_SetAttr(m, c, aT, y)
	a = m.M
	aV = cp
	goto an
ao:
	cq = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(cq)+uint32(_consts[27])))
	cr = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cr)+76))
	if aX == 0 {
		goto ap
	}
	cs = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, c, aW, z)
	a = m.M
	aY = cs
aq:
	if 0 <= aY {
		goto ar
	}
	d = 212
	goto a
ap:
	ct = m.Env.PyObject_SetAttr(m, c, aW, z)
	a = m.M
	aY = ct
	goto aq
ar:
	aZ = m.G5
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < a0 {
		E = aZ
		goto j
	}
	a1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a1))) = a0 + 1
	E = a1
	goto j
}
func Fn1535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+102398, b)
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
	Fn1309(m, bm+93207, 210, bm+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+102398, b+32)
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
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[30])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[32])))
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
	aX = 214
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
	Fn1309(m, bd+93207, r, bd+1774)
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
	bv = Fn1520(m, l3, V, b+64, b+56, l2, A, bu+94235)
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
	bq = Fn1520(m, l3, V, b+64, b+56, l2, A, bp+94235)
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
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ah, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	r = 212
	goto a
v:
	ai = Fn1312(m, Q)
	a = m.M
	if ai != 0 {
		d = ai
		goto r
	}
	r = 212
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
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[33])))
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
	aX = 215
	goto O
Z:
	bO = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	f = bO
	goto aa
ab:
	bP = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[34])))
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
	aY = 216
	aZ = f
	goto P
ac:
	bS = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	h = bS
	goto ad
ae:
	bT = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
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
	l = 217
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
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[36])))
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
	l = 218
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
	b2 = m.G28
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
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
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
	r = 212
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
	l = 212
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
func Fn1548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cz = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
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
	bo = Fn1520(m, l3, l1+l2<<2, b+32, b+64, Z, C, bn+11021)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < Z {
		goto A
	}
	if f != 0 {
		D = f
		goto B
	}
	bp = m.G24
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto C
	}
	bq = m.G24
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
C:
	ab = m.G24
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[42])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, O)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[32])))
	b4 = m.Env.PyDict_SetItem(m, c, b3, N)
	a = m.M
	if b4 < 0 {
		goto b
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[34])))
	b7 = m.Env.PyDict_SetItem(m, c, b6, Q)
	a = m.M
	if b7 < 0 {
		goto b
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[33])))
	ca = m.Env.PyDict_SetItem(m, c, b9, R)
	a = m.M
	if ca < 0 {
		goto b
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[35])))
	cd = m.Env.PyDict_SetItem(m, c, cc, S)
	a = m.M
	if cd < 0 {
		goto b
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[36])))
	cg = m.Env.PyDict_SetItem(m, c, cf, T)
	a = m.M
	if cg < 0 {
		goto b
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[43])))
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
	Fn1309(m, aS+11003, 317, aS+1774)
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
	bY = m.G24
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
	Fn1309(m, aO+11003, 306, aO+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 11021
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, n+102398, b)
	a = m.M
	goto a
s:
	if l2 != 0 {
		goto t
	}
	bD = m.G24
	au = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < au {
		goto S
	}
	bE = m.G24
	*(*int32)(unsafe.Add(a, uint32(bE))) = au + 1
S:
	bF = m.G24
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
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[30])))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[44])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	aY = b + 32 | 4
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[46])))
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
	Fn1309(m, a5+11003, 318, a5+1774)
	a = m.M
	u = 0
	goto ad
Y:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ae
	}
	cm = m.G17
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aV, cn)
	a = m.M
	if co == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aW = Fn1312(m, U)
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
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+102398, b)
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
	Fn1309(m, bm+93901, 684, bm+1774)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 94235
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+102398, b+32)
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
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[30])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[31])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[32])))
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
	Fn1309(m, bd+93901, r, bd+1774)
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
	bv = Fn1520(m, l3, V, b+64, b+56, l2, A, bu+94235)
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
	bq = Fn1520(m, l3, V, b+64, b+56, l2, A, bp+94235)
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
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ah, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	r = 686
	goto a
v:
	ai = Fn1312(m, Q)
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
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[33])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[34])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[35])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[36])))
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
	b2 = m.G28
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
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[37])))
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
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bi, b, bj, O, P, aa, bk, bl, n, F, bm, bn, bo, G, ab int32
	var g, bp, ac, Q, bq, ad, br, H, bs, bt, bu, ae, af, bv, k, ag int32
	var bw, R, bx, x, ah, ai, by, bz, bA, aj, o, ak, al, am, an, ao int32
	var bB, ap, bC, aq, bD, bE, l, bF, ar, bG, as, bH, bI, p, I, at int32
	var au, av, aw, ax, bJ, S, bK, y, ay, az, bL, bM, bN, aA, h, bO int32
	var bP, T, U, aB, aC, aD, aE, z, aF, t, aG, e, aH, aI, aJ, aK int32
	var A, bQ, bR, bS, bT, aL, aM, aN, q, aO, aP, J, bU, bV, aQ, aR int32
	var d, bW, bX, bY, bZ, aS, aT, aU, r, aV, aW, b0, V, b1, B, aX int32
	var aY, b2, b3, b4, aZ, W, i, b5, b6, X, Y, a0, a1, a2, a3, u int32
	var C, a4, a5, j, a6, a7, a8, a9, D, v, s, w, ba, bb, K, L int32
	var bc, bd, f, be, c, N, bf, bg, bh, E int32
	var b7 int64
	_, _ = bo, bu
	Z = 0
	bi = m.G0
	b = bi - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	bj = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bj)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == Z {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto c
	}
	if O == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 17137
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 102944
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, H+102398, b)
	a = m.M
c:
	bh = m.G1
	Fn1708(m, bh+17118, 188, bh+2326)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
k:
	if k != 0 {
		goto G
	}
	f = 199
b:
	be = m.G1
	Fn1708(m, be+17118, f, be+2326)
	a = m.M
	c = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		E = c
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		E = c
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		E = c
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	E = c
	goto d
H:
	bv = m.Env.PyObject_GetAttr(m, Q, ac)
	a = m.M
	k = bv
	goto k
I:
	if n == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto c
f:
	bp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[48])))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ad == 0 {
		goto H
	}
	br = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, Q, ac)
	a = m.M
	k = br
	goto k
i:
	if l2 != 1 {
		goto F
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	g = G
	goto f
j:
	bk = m.G1
	bl = Fn1806(m, l3, l1+l2<<2, b+56, b+52, l2, O, bk+17137)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bl < 0 {
		goto I
	}
	if l2 != 0 {
		g = n
		goto f
	}
	if n != 0 {
		g = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 17137
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 102944
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, F+102398, b+32)
	a = m.M
	goto c
E:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aa {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aa + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto j
G:
	ag = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[49])))
	R = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[50])))
	bx = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bw, R, bx)
	a = m.M
	if x == 0 {
		goto L
	}
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ah {
		o = x
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ah + 1
	o = x
l:
	ak = m.Env.PySequence_Contains(m, o, k)
	a = m.M
	if 0 <= ak {
		goto M
	}
	v = o
	s = k
	w = 199
e:
	ba = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if v == 0 {
		f = w
		goto b
	}
	K = v
	L = w
N:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bc {
		f = L
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bd
	if bd != 0 {
		f = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	f = L
	goto b
n:
	v = 0
	s = k
	w = 199
	goto e
L:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto O
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, ai, bz)
	a = m.M
	if bA == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	aj = Fn1720(m, R)
	a = m.M
	if aj == 0 {
		goto n
	}
	o = aj
	goto l
M:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if ak != 1 {
		goto P
	}
	bB = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[52])))
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aq == 0 {
		goto Q
	}
	bD = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, ap)
	a = m.M
	l = bD
R:
	if l != 0 {
		goto S
	}
	f = 200
	goto b
P:
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[51])))
	bK = *(*int32)(unsafe.Add(a, uint32(S)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, S, bK)
	a = m.M
	if y == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ay {
		h = y
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ay + 1
	h = y
q:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bP = m.G28
	if bO == bP {
		goto U
	}
	z = h
	aF = b + 60
	t = 0
	aG = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	e = Fn1714(m, z, aF, aG)
	a = m.M
	if t == 0 {
		goto g
	}
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto g
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
g:
	aJ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aJ {
		goto r
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
r:
	A = 202
	if e == 0 {
		f = A
		goto b
	}
	bQ = m.G23
	if e == bQ {
		goto s
	}
	bR = m.G24
	if e == bR {
		goto s
	}
	bS = m.G5
	if e != bS {
		goto W
	}
s:
	bT = m.G23
	aN = base.B2i32(e == bT)
X:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN != 0 {
		goto Y
	}
	if 1073741823 < q {
		goto t
	}
	aO = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	aP = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[53])))
	bU = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[52])))
	bV = m.Env.PyObject_GetOptionalAttr(m, g, bU, b+56)
	a = m.M
	if bV != 0 {
		goto Z
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aQ {
		d = J
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aQ + 1
	d = J
u:
	bW = m.G23
	if d == bW {
		goto v
	}
	bX = m.G24
	if d == bX {
		goto v
	}
	bY = m.G5
	if d != bY {
		goto aa
	}
v:
	bZ = m.G23
	aU = base.B2i32(d == bZ)
ab:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if aU != 0 {
		goto ac
	}
	if 1073741823 < r {
		goto w
	}
	aV = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aW = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[49])))
	V = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[54])))
	b1 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, V, b1)
	a = m.M
	if B == 0 {
		goto ad
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		i = B
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aX + 1
	i = B
x:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b6 = m.G28
	if b5 == b6 {
		goto ae
	}
	u = 0
	C = i
	a4 = b + 60
	a5 = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	j = Fn1714(m, C, a4, a5)
	a = m.M
	if u == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
h:
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
y:
	if j == 0 {
		f = A
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < D {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D + 1
	if D == 1073741823 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = D
	if D != 0 {
		c = j
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = j
	goto a
Q:
	bE = m.Env.PyObject_GetAttr(m, g, ap)
	a = m.M
	l = bE
	goto R
S:
	bF = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[55])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if as == 0 {
		goto ag
	}
	bH = m.T0[as].(func(*base.Module, int32, int32) int32)(m, g, ar)
	a = m.M
	p = bH
ah:
	if p != 0 {
		goto ai
	}
	K = l
	L = 200
	goto N
ag:
	bI = m.Env.PyObject_GetAttr(m, g, ar)
	a = m.M
	p = bI
	goto ah
ai:
	I = Fn1823(m, l, p)
	a = m.M
	if I == 0 {
		v = l
		s = p
		w = 200
		goto e
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	av = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < av {
		c = I
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aw
	if aw != 0 {
		c = I
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	c = I
	goto a
T:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto A
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, az, bM)
	a = m.M
	if bN != 0 {
		goto aj
	}
	f = 202
	goto b
A:
	aA = Fn1720(m, S)
	a = m.M
	if aA != 0 {
		h = aA
		goto q
	}
	f = 202
	goto b
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
ak:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
al:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto B
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	z = T
	aF = b + 56
	t = U
	aG = 2
	goto V
W:
	aL = 0
	aM = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aL <= aM {
		aN = aM
		goto X
	}
	v = aL
	s = e
	w = 202
	goto e
C:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	c = W
	goto a
aa:
	aS = 0
	aT = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aS <= aT {
		aU = aT
		goto ab
	}
	v = aS
	s = d
	w = 202
	goto e
Y:
	if q <= 1073741823 {
		goto am
	}
	c = e
	goto a
Z:
	aR = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aR == 0 {
		f = A
		goto b
	}
	d = aR
	goto u
am:
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	if q == 1073741823 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q == 0 {
		W = e
		goto C
	}
	c = e
	goto a
ac:
	if r <= 1073741823 {
		goto an
	}
	c = d
	goto a
ad:
	aY = m.Env.PyErr_Occurred(m)
	a = m.M
	if aY == 0 {
		goto ao
	}
	b2 = m.G17
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aY, b3)
	a = m.M
	if b4 == 0 {
		f = A
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ao:
	aZ = Fn1720(m, V)
	a = m.M
	if aZ == 0 {
		f = A
		goto b
	}
	i = aZ
	goto x
an:
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 1
	if r == 1073741823 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r == 0 {
		W = d
		goto C
	}
	c = d
	goto a
ae:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	a0 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a0 + 1
ap:
	a1 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a1 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a1 + 1
aq:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	u = Y
	C = X
	a4 = b + 56
	a5 = 2
	goto af
}
func Fn1855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, V, b, W, p, q, t, X, Y, g, l, Z, aa, ab, n, u int32
	var d, v, ac, r, ad, i, w, o, ae, af, ag, x, y, z, ah, ai int32
	var aj, A, c, ak, B, al, C, am, an, h, D, E, F, G, H, I int32
	var J, K, ao, ap, L, aq, ar, j, N, O, P, Q, R, as, e, f int32
	var S, T, U, k int32
	var at int64
	_, _ = ab, ag
	s = 0
	V = m.G0
	b = V - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s
	W = m.G1
	at = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	if l3 == s {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto a
	}
	if p == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto m
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 54812
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 102944
	ae = m.G15
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = m.Env.PyErr_Format(m, af, o+102398, b)
	a = m.M
a:
	U = m.G1
	Fn1708(m, U+54793, 491, U+2326)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
b:
	if f == 0 {
		k = e
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < S {
		k = e
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	if T != 0 {
		k = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = e
	goto c
i:
	Fn1694(m, Q)
	a = m.M
	Fn1694(m, P)
	a = m.M
	R = m.G1
	Fn1708(m, R+54793, 495, R+2326)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = 0
	f = as
	goto b
j:
	P = 0
	Q = O
	goto i
d:
	O = 0
	goto j
e:
	ak = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[58])))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(al)+72))
	if C == 0 {
		goto o
	}
	am = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	h = am
p:
	if h == 0 {
		O = c
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto k
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	F = m.Env.PyObject_IsInstance(m, d, h)
	a = m.M
	if F != -1 {
		goto q
	}
	P = h
	Q = 0
	goto i
r:
	z = m.Env.PyErr_Occurred(m)
	a = m.M
	if z == 0 {
		goto s
	}
	ah = m.G17
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_GivenExceptionMatches(m, z, ai)
	a = m.M
	if aj == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
s:
	A = Fn1720(m, r)
	a = m.M
	if A == 0 {
		goto d
	}
	c = A
	goto e
t:
	if g == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto a
f:
	v = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	r = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[57])))
	ad = *(*int32)(unsafe.Add(a, uint32(r)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, ac, r, ad)
	a = m.M
	if i == 0 {
		goto r
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		c = i
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
	c = i
	goto e
g:
	if l2 != 1 {
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = u + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	d = n
	goto f
h:
	X = m.G1
	Y = Fn1806(m, l3, l1+l2<<2, b+64, b+76, l2, p, X+54812)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y < 0 {
		goto t
	}
	if l2 != 0 {
		d = g
		goto f
	}
	if g != 0 {
		d = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l + 54812
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l + 102944
	Z = m.G15
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	ab = m.Env.PyErr_Format(m, aa, l+102398, b+32)
	a = m.M
	goto a
m:
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < t {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = t + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	goto h
o:
	an = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	h = an
	goto p
q:
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < G {
		goto l
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	if H != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	if F != 0 {
		goto w
	}
	I = m.G24
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		e = I
		f = d
		goto b
	}
	K = m.G24
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	e = K
	f = d
	goto b
w:
	ao = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[59])))
	L = m.Env.PyObject_HasAttrWithError(m, d, ap)
	a = m.M
	if L == -1 {
		goto d
	}
	aq = m.G24
	ar = m.G23
	if L != 0 {
		goto x
	}
	j = aq
y:
	N = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < N {
		e = j
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = N + 1
	e = j
	f = d
	goto b
x:
	j = ar
	goto y
}
func Fn2059(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bJ, b, as, bK, I, at, T, au, U, av, V, bL, bM, W, aw, X int32
	var ax, J, bN, bO, bP, Y, bQ, bR, ay, Z, aa, az, bS, aA, aB, ab int32
	var k, l, bT, bU, bV, bW, aC, c, z, aD, bX, bY, aE, aF, K, bZ int32
	var aG, aH, aI, d, ac, i, h, b0, b1, aJ, b2, ad, aK, ae, aL, aM int32
	var af, ag, aN, aO, b3, b4, b5, aP, aQ, aR, aS, aT, aU, n, aV, aW int32
	var b6, b7, aX, b8, b9, aY, e, aZ, ah, ca, cb, a0, a1, j, A, a2 int32
	var a3, ai, cc, a4, a5, cd, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn int32
	var o, a6, aj, co, cp, ak, al, cq, cr, cs, ct, cu, cv, cw, cx, cy int32
	var cz, cA, L, f, g, am, cB, cC, cD, a7, cE, cF, a8, a9, ba, bb int32
	var bc, B, bd, be, bf, bg, an, cG, cH, C, bh, bi, N, p, bj, bk int32
	var q, r, ao, ap, aq, ar, bl, bm, bn, bo, D, s, t, u, v, w int32
	var bp, bq, br, bs, bt, bu, bv, bw, E, F, bx, x, y, by, bz, O int32
	var bA, bB, P, bC, bD, G, Q, cI, cJ, cK, R, bE, bF, S, bG, bH int32
	var bI, H int32
	var cL int64
	_, _ = bP, cK
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	as = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	cL = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cL
	if l3 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto c
	}
	if I == 0 {
		goto r
	}
	at = l1 + l2<<2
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
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 57446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 21592
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, J+102398, b)
	a = m.M
d:
	S = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	Fn1902(m, bI+57428, 162, bI+1577)
	a = m.M
	H = 0
e:
	m.G0 = b + 112
	return H
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if R == 0 {
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bE {
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bF
	if bF != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = G
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Q + 57446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = Q + 21592
	cI = m.G15
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	cK = m.Env.PyErr_Format(m, cJ, Q+102398, b+32)
	a = m.M
	goto c
L:
	G = k + 2
	goto b
M:
	G = k + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aD = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bX = m.G12
	if aD == bX {
		goto N
	}
	bY = m.G29
	if aD != bY {
		goto O
	}
N:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		aF = 0
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aE + 1
	aF = 0
P:
	aI = 0
	d = z
	ac = aF
Q:
	i = aI
	h = 0
R:
	if ac != 0 {
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G12
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto T
	}
	if aJ <= i {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(b2+i<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(ad)))
	if aK < 1073741824 {
		aM = aK
		af = ad
		goto t
	}
	ag = ad
u:
	aU = i + 1
	n = ag
U:
	if h == 0 {
		goto k
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto k
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	b6 = m.Env.PyObject_GetOptionalAttr(m, n, c, b+80)
	a = m.M
	if b6 != 0 {
		goto V
	}
	b7 = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < aX {
		goto W
	}
	b8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b8))) = aX + 1
W:
	b9 = m.G5
	j = b9
	A = 0
h:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto v
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if A == 0 {
		i = aU
		h = n
		goto R
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cc = m.G11
	if ai != cc {
		goto X
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a4 <= 1073741823 {
		goto Y
	}
	f = c
	g = c
l:
	am = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cD
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	cE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	a9 = 25
	ba = 31
	bb = 2
	bc = 7
	B = Fn2044(m, b+80, 5, cE+cF+88, a8<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(a8)>>(uint(bb)%32))&bc|(a7<<(uint(a9)%32)>>(uint(ba)%32)+int32(uint32(a7)>>(uint(bb)%32))&bc))
	a = m.M
	if B != 0 {
		goto Z
	}
	D = d
	s = 0
	t = n
	u = 169
	v = f
	w = g
w:
	bp = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bp {
		goto x
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bq
	if bq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
x:
	if s == 0 {
		goto m
	}
	br = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < br {
		goto m
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bs
	if bs != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bt {
		goto n
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bu
	if bu != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if v == 0 {
		E = t
		F = u
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bv {
		E = t
		F = u
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bw
	if bw != 0 {
		E = t
		F = u
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	E = t
	F = u
i:
	bx = m.G1
	Fn1902(m, bx+57428, F, bx+1577)
	a = m.M
	x = 0
	y = E
y:
	if y == 0 {
		goto o
	}
	by = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < by {
		goto o
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bz
	if bz != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	O = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if O == 0 {
		goto p
	}
	bA = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bA {
		goto p
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bB
	if bB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		H = x
		goto e
	}
	bC = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bC {
		H = x
		goto e
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bD
	if bD != 0 {
		H = x
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	H = x
	goto e
z:
	ay = (2 - l2) & 3
	if ay == 0 {
		ab = l2
		goto aa
	}
	Z = l2
	aa = b + 64 + l2<<2
	az = ay
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(aa)))
	if bS == 0 {
		G = Z
		goto b
	}
	aA = Z + 1
	aB = az + -1
	if aB != 0 {
		Z = aA
		aa = aa + 4
		az = aB
		goto ab
	}
	ab = aA
aa:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = ab
	l = b + 64 + ab<<2
ac:
	bT = *(*int32)(unsafe.Add(a, uint32(l)))
	if bT == 0 {
		G = k
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bU != 0 {
		goto ad
	}
	G = k + 1
	goto b
I:
	Y = 0
	bQ = m.G1
	bR = Fn2040(m, l3, at, b+80, Y, b+64, l2, I, bQ+57446, Y)
	a = m.M
	if bR < Y {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = X
	goto f
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = 0
	bL = m.G1
	bM = Fn2040(m, l3, at, b+80, V, b+64, l2, I, bL+57446, V)
	a = m.M
	if bM < V {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
J:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = T
	goto s
ad:
	bV = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bV == 0 {
		goto L
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bW == 0 {
		goto M
	}
	aC = k + 4
	if aC != 2 {
		k = aC
		l = l + 16
		goto ac
	}
	goto f
A:
	D = d
	s = bm
	t = n
	u = bn
	v = 0
	w = bo
	goto w
q:
	bl = 0
	D = ao
	s = ap
	t = aq
	u = ar
	v = bl
	w = bl
	goto w
O:
	K = m.Env.PyObject_GetIter(m, z)
	a = m.M
	if K == 0 {
		E = 0
		F = 166
		goto i
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aG != 0 {
		aI = -1
		d = K
		ac = aG
		goto Q
	}
	aH = 0
	ao = K
	ap = aH
	aq = aH
	ar = 166
	goto q
a:
	ao = d
	ap = q
	aq = n
	ar = r
	goto q
g:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		x = aR
		y = h
		goto y
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	x = aT
	y = h
	goto y
S:
	aN = m.T0[ac].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aN != 0 {
		aU = i
		n = aN
		goto U
	}
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto g
	}
	b3 = m.G30
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn1927(m, aO, b4)
	a = m.M
	if b5 != 0 {
		goto ai
	}
	ao = d
	ap = 0
	aq = h
	ar = 166
	goto q
t:
	*(*int32)(unsafe.Add(a, uint32(af))) = aM + 1
	ag = af
	goto u
T:
	if aJ <= i {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aL {
		ag = ae
		goto u
	}
	aM = aL
	af = ae
	goto t
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
V:
	aY = 167
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if e == 0 {
		q = 0
		r = aY
		goto a
	}
	aZ = m.G23
	ah = base.B2i32(e == aZ)
	if e == aZ {
		j = e
		A = ah
		goto h
	}
	ca = m.G24
	if e == ca {
		j = e
		A = ah
		goto h
	}
	cb = m.G5
	if e == cb {
		j = e
		A = ah
		goto h
	}
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a1 < a0 {
		bm = e
		bn = aY
		bo = a0
		goto A
	}
	j = e
	A = a1
	goto h
aj:
	cq = m.G25
	if aj != cq {
		goto ak
	}
	cr = m.G25
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+44))
	ct = m.T0[cs].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	L = ct
C:
	if L != 0 {
		f = L
		g = o
		goto l
	}
	bm = a6
	bn = 170
	bo = o
	goto A
D:
	if 1073741823 < ak {
		f = c
		g = al
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
	f = c
	g = al
	goto l
X:
	cd = m.G25
	if ai != cd {
		goto al
	}
	ce = m.G25
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+44))
	cg = m.T0[cf].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	o = cg
E:
	a6 = 0
	if o != 0 {
		goto am
	}
	q = a6
	r = 169
	goto a
Y:
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ak = a5
	al = c
	goto D
al:
	ch = m.G22
	if ai == ch {
		ci = m.G22
		cj = *(*int32)(unsafe.Add(a, uint32(ci)+44))
		ck = m.T0[cj].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		o = ck
		goto E
	}
	cl = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[65])))
	cn = m.Env.PyObject_Format(m, c, cm)
	a = m.M
	o = cn
	goto E
am:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	co = m.G11
	if aj != co {
		goto aj
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = cp
	al = o
	goto D
ak:
	cu = m.G22
	if aj == cu {
		cv = m.G22
		cw = *(*int32)(unsafe.Add(a, uint32(cv)+44))
		cx = m.T0[cw].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		L = cx
		goto C
	}
	cy = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+uint32(_consts[65])))
	cA = m.Env.PyObject_Format(m, c, cz)
	a = m.M
	L = cA
	goto C
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto F
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = be
	if be != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bf {
		goto G
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bg
	if bg != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = an
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	cG = m.G18
	cH = *(*int32)(unsafe.Add(a, uint32(cG)))
	C = Fn1895(m, cH, b+76, -2147483647, an)
	a = m.M
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto H
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bi
	if bi != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
H:
	N = 168
	if C == 0 {
		q = an
		r = N
		goto a
	}
	p = 0
	Fn1938(m, C, p, p, p)
	a = m.M
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		q = p
		r = N
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		q = p
		r = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = p
	r = N
	goto a
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aj, bw, b, bx, R, S, ak, T, by, bz, q, F, bA, bB, bC, G int32
	var al, c, bD, am, bE, an, bF, H, bG, bH, bI, ao, ap, bJ, h, aq int32
	var bK, U, bL, w, ar, as, bM, bN, bO, at, k, au, I, av, aw, i int32
	var bP, V, r, bQ, ax, W, ay, X, az, bR, l, d, e, bS, bT, bU int32
	var bV, aA, Y, aB, aC, aD, bW, Z, bX, x, aE, aF, bY, bZ, b0, aG int32
	var n, aH, J, aI, b1, K, aJ, b2, b3, aK, aL, aM, aa, aN, s, aO int32
	var b4, o, f, b5, aP, b6, b7, b8, b9, ca, aQ, ab, aR, ac, ad, aS int32
	var aT, ae, aU, cb, y, aV, cc, af, cd, ce, cf, cg, ch, ci, L, aW int32
	var aX, aY, z, aZ, N, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba int32
	var bb, bc, cj, ag, ck, A, bd, be, cl, cm, cn, bf, j, co, cp, B int32
	var C, bg, bh, ah, ai, bi, bj, p, t, O, P, bk, bl, bm, bn, bo int32
	var bp, g, bq, u, D, br, bs, v, Q, bt, bu, bv, E int32
	var cq int64
	_, _ = bC, bI
	aj = 0
	bw = m.G0
	b = bw - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aj
	bx = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == aj {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto c
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto L
	default:
	}
M:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 525
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 102944
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, H+102398, b)
	a = m.M
c:
	bv = m.G1
	Fn1902(m, bv+507, 676, bv+1577)
	a = m.M
	E = 0
g:
	m.G0 = b + 64
	return E
u:
	if h != 0 {
		goto N
	}
	g = 683
a:
	bq = m.G1
	Fn1902(m, bq+507, g, bq+1577)
	a = m.M
	u = 0
d:
	if h == 0 {
		v = u
		goto i
	}
	D = u
v:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < br {
		v = D
		goto i
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bs
	if bs != 0 {
		v = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = D
i:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		E = v
		goto g
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bt {
		E = v
		goto g
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bu
	if bu != 0 {
		E = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	E = v
	goto g
O:
	bJ = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	h = bJ
	goto u
P:
	if q == 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto c
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto c
j:
	bD = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[67])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if an == 0 {
		goto O
	}
	bF = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	h = bF
	goto u
s:
	if l2 != 1 {
		goto M
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	c = G
	goto j
t:
	T = 0
	by = m.G1
	bz = Fn2040(m, l3, l1+l2<<2, b+56, T, b+52, l2, R, by+525, T)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bz < T {
		goto P
	}
	if l2 != 0 {
		c = q
		goto j
	}
	if q != 0 {
		c = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 525
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 102944
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, F+102398, b+32)
	a = m.M
	goto c
L:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto t
N:
	aq = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[68])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[69])))
	bL = *(*int32)(unsafe.Add(a, uint32(U)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bK, U, bL)
	a = m.M
	if w == 0 {
		goto S
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		k = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	k = w
w:
	au = m.Env.PySequence_Contains(m, k, h)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	if au < 0 {
		goto T
	}
	if 1073741823 < I {
		goto x
	}
	av = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	if au != 1 {
		goto U
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		D = c
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
	D = c
	goto v
S:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto y
	}
	bM = m.G17
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_GivenExceptionMatches(m, as, bN)
	a = m.M
	if bO != 0 {
		goto V
	}
	g = 684
	goto a
y:
	at = Fn1905(m, U)
	a = m.M
	if at != 0 {
		k = at
		goto w
	}
	g = 684
	goto a
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
e:
	bc = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[68])))
	ag = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[70])))
	ck = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, cj, ag, ck)
	a = m.M
	if A == 0 {
		goto W
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		j = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = bd + 1
	j = A
z:
	co = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cp = m.G28
	if co == cp {
		goto X
	}
	p = 0
	t = j
	O = -2147483647
	P = b + 60
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	bk = 0
	bl = Fn1895(m, t, P, O, bk)
	a = m.M
	if p == bk {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bo = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bo {
		goto A
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bp
	if bp != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	if bl != 0 {
		u = bl
		goto d
	}
	g = 694
	goto a
B:
	if d == 0 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto m
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a8 {
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a9
	if a9 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if e == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto e
C:
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+92))
	N = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = l
	if N == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	if d == 0 {
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if e != 0 {
		goto Y
	}
	u = z
	goto d
b:
	aO = *(*int32)(unsafe.Add(a, uint32(i)+88))
	b4 = m.G15
	if aO == 0 {
		goto Z
	}
	o = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	f = *(*int32)(unsafe.Add(a, uint32(b4)))
	if o == f {
		goto q
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(b5)+84))
	if aP&67108864 == 0 {
		goto aa
	}
	b6 = Fn2048(m, o, f)
	a = m.M
	af = b6
D:
	if af != 0 {
		goto q
	}
Z:
	cd = m.G35
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn2042(m, i, ce)
	a = m.M
	if cf != 0 {
		goto q
	}
	cg = m.G6
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = Fn2042(m, i, ch)
	a = m.M
	if ci == 0 {
		goto ab
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(i)+88))
	aW = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = aW
	if L == aW {
		goto r
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto r
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aY
	if aY != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
r:
	Fn2046(m, i, d, l, e)
	a = m.M
	goto e
E:
	if aC != 0 {
		goto B
	}
	aD = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[68])))
	Z = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[71])))
	bX = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Z, bX)
	a = m.M
	if x == 0 {
		goto ac
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		n = x
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aE + 1
	n = x
F:
	aH = m.Env.PySequence_Contains(m, n, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if aH < 0 {
		goto ad
	}
	if 1073741823 < J {
		goto G
	}
	aI = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aI
	if aI != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
G:
	if aH != 1 {
		goto B
	}
	b1 = m.G29
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if h != b1 {
		goto ae
	}
	if 1073741823 < K {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
af:
	z = c
	goto C
T:
	Y = 684
	if 1073741823 < I {
		g = Y
		goto a
	}
	aB = I + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		g = Y
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	g = Y
	goto a
U:
	i = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bP = *(*int32)(unsafe.Add(a, uint32(i)+92))
	V = bP
ag:
	r = *(*int32)(unsafe.Add(a, uint32(V)))
	if r == 0 {
		goto ah
	}
	bQ = m.G5
	if r != bQ {
		goto ai
	}
ah:
	ax = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if ax != 0 {
		V = ax
		goto ag
	}
	W = 0
	l = W
	d = W
	e = W
aj:
	bS = m.G23
	if c == bS {
		goto H
	}
	bT = m.G24
	if c == bT {
		goto H
	}
	bU = m.G5
	if c != bU {
		goto ak
	}
H:
	bV = m.G23
	aC = base.B2i32(c == bV)
	goto E
ai:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ay + 1
al:
	X = *(*int32)(unsafe.Add(a, uint32(r)+4))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
am:
	bR = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	l = r
	d = X
	e = bR
	goto aj
ak:
	aA = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aA {
		aC = aA
		goto E
	}
	s = 687
	goto b
ac:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto I
	}
	bY = m.G17
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aF, bZ)
	a = m.M
	if b0 != 0 {
		goto an
	}
	s = 687
	goto b
I:
	aG = Fn1905(m, Z)
	a = m.M
	if aG != 0 {
		n = aG
		goto F
	}
	s = 687
	goto b
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto I
ad:
	aa = 687
	if 1073741823 < J {
		s = aa
		goto b
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		s = aa
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	s = aa
	goto b
ae:
	if 1073741823 < K {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = K + 1
ao:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aJ
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aK = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483647), aJ)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto J
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
J:
	if aK != 0 {
		z = aK
		goto C
	}
	s = 689
	goto b
ab:
	Fn2046(m, i, d, l, e)
	a = m.M
	g = s
	goto a
aa:
	b7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+84))
	if -1 < b8 {
		goto h
	}
	if -1 < aP {
		goto h
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b9&1073741824 == 0 {
		goto h
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if ca&64 == 0 {
		goto h
	}
	aQ = 1
	if o == f {
		y = aQ
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ab == 0 {
		goto ap
	}
	aR = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if 1 <= aR {
		goto aq
	}
	aV = 0
ar:
	af = aV
	goto D
h:
	cc = m.Env.PyErr_GivenExceptionMatches(m, o, f)
	a = m.M
	af = cc
	goto D
f:
	aV = y
	goto ar
ap:
	ae = o
as:
	if ae == 0 {
		goto at
	}
	aU = *(*int32)(unsafe.Add(a, uint32(ae)+128))
	if aU != f {
		ae = aU
		goto as
	}
	y = aQ
	goto f
aq:
	ac = ab + 16
	ad = aR + -1
au:
	aS = *(*int32)(unsafe.Add(a, uint32(ac)))
	aT = base.B2i32(aS == f)
	if aS == f {
		y = aT
		goto f
	}
	if ad != 0 {
		ac = ac + 4
		ad = ad + -1
		goto au
	}
	y = aT
	goto f
at:
	cb = m.G20
	y = base.B2i32(f == cb)
	goto f
Y:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if !(a4 <= 1073741823) {
		u = z
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		u = z
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = z
	goto d
W:
	be = m.Env.PyErr_Occurred(m)
	a = m.M
	if be == 0 {
		goto K
	}
	cl = m.G17
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_GivenExceptionMatches(m, be, cm)
	a = m.M
	if cn != 0 {
		goto av
	}
	g = 694
	goto a
K:
	bf = Fn1905(m, ag)
	a = m.M
	if bf != 0 {
		j = bf
		goto z
	}
	g = 694
	goto a
av:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto K
X:
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = bg + 1
aw:
	bh = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bh {
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = bh + 1
ax:
	ah = 2
	ai = b + 56
	bi = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bi {
		p = C
		t = B
		O = ah
		P = ai
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bj
	if bj != 0 {
		p = C
		t = B
		O = ah
		P = ai
		goto k
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	p = C
	t = B
	O = ah
	P = ai
	goto k
}
func Fn2419(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, a5, b, a6, V, a7, a8, a9, W, X, s, C, Y, Z, aa, ab int32
	var ac, ad, D, ba, bb, bc, bd, E, ae, F, af, be, ag, G, bf, ah int32
	var bg, ai, aj, ak, al, H, am, an, I, t, J, K, ao, bh, ap, aq int32
	var u, bi, v, bj, ar, as, at, au, av, L, w, bk, aw, N, bl, bm int32
	var bn, ax, bo, bp, ay, n, az, aA, aB, aC, bq, br, aD, bs, bt, O int32
	var bu, aE, bv, bw, bx, P, by, bz, bA, bB, Q, bC, bD, aF, bE, bF int32
	var i, aG, bG, bH, bI, bJ, R, bK, bL, bM, bN, h, S, bO, bP, bQ int32
	var bR, o, aH, bS, bT, bU, bV, bW, bX, bY, bZ, b0, b1, x, b2, b3 int32
	var b4, b5, aI, b6, b7, b8, b9, ca, f, aJ, aK, cb, cc, cd, y, ce int32
	var cf, cg, ch, g, ci, p, aL, cj, ck, aM, cl, aN, aO, j, aP, aQ int32
	var cm, cn, co, aR, aS, q, r, cp, cq, cr, aT, aU, aV, c, d, z int32
	var aW, aX, k, l, A, aY, aZ, cs, a0, ct, cu, T, a1, B, cv, a2 int32
	var a3, cw, cx, cy, cz, cA, cB, a4, U int32
	_, _ = be, ci
	e = 0
	a5 = m.G0
	b = a5 - 272
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	a6 = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[73])))
	if V == e {
		goto l
	}
	if V == l0 {
		U = e
		goto g
	}
	a7 = m.G1
	a8 = m.G6
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.Env.PyErr_SetString(m, a9, a7+99995)
	a = m.M
	U = -1
g:
	m.G0 = b + 272
	return U
l:
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < W {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = W + 1
m:
	X = m.G1
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[73]))) = l0
	s = m.Env.PyModule_GetDict(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[74]))) = s
	C = 0
	if s != 0 {
		goto n
	}
	c = C
	d = 1
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if z == 0 {
		k = c
		l = d
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		k = c
		l = d
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		k = c
		l = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = c
	l = d
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if A == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
e:
	cs = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cs)+uint32(_consts[73])))
	if a0 == 0 {
		goto o
	}
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[74])))
	if k^1|base.B2i32(cu == 0) != 0 {
		B = a0
		goto p
	}
	T = m.G1
	Fn2427(m, T+39864, l, T+2116)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[73])))
	if a1 == 0 {
		goto c
	}
	B = a1
p:
	cv = m.G1
	*(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[73]))) = 0
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a3
	if a3 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
c:
	cA = m.G1
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+uint32(_consts[73])))
	if cB != 0 {
		goto q
	}
	a4 = -1
r:
	U = a4
	goto g
n:
	Y = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Y + 1
s:
	Z = m.G1
	aa = m.Env.PyImport_AddModuleRef(m, Z+15656)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[75]))) = aa
	if aa == 0 {
		c = C
		d = 1
		goto a
	}
	ab = m.G1
	ac = m.Env.PyImport_AddModuleRef(m, ab+56488)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76]))) = ac
	if ac == 0 {
		c = C
		d = 1
		goto a
	}
	ad = 0
	D = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[73])))
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	bc = m.Env.PyObject_SetAttrString(m, ba, D+82552, bb)
	a = m.M
	if !(ad <= bc) {
		c = ad
		d = 1
		goto a
	}
	bd = m.G7
	E = *(*int32)(unsafe.Add(a, uint32(bd)))
	if E&-65536 == 51314688 {
		goto t
	}
	ae = 16
	*(*int32)(unsafe.Add(a, uint32(b+32))) = int32(uint32(E) >> 24)
	*(*int32)(unsafe.Add(a, uint32(b+36))) = int32(uint32(E)>>(uint(ae)%32)) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 64424509443
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = F + 39869
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 45249
	af = b + 64
	be = m.Env.PyOS_snprintf(m, af, int32(200), F+66868, b+ae)
	a = m.M
	ag = 1
	G = 0
	bf = m.Env.PyErr_WarnEx(m, G, af, ag)
	a = m.M
	if bf < G {
		c = G
		d = ag
		goto a
	}
t:
	ah = 0
	bg = m.G1
	ai = m.Env.PyTuple_New(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[77]))) = ai
	if ai == 0 {
		c = ah
		d = 1
		goto a
	}
	aj = 0
	ak = m.G1
	al = m.Env.PyBytes_FromStringAndSize(m, ak+102944, aj)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[78]))) = al
	if al == 0 {
		c = aj
		d = 1
		goto a
	}
	H = 0
	am = m.G1
	an = m.Env.PyUnicode_FromStringAndSize(m, am+102944, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79]))) = an
	if an == H {
		c = H
		d = 1
		goto a
	}
	I = 0
	t = I
	J = I
	K = I
u:
	ao = m.G1
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(ao+189152+t))))
	ap = bh & 31
	aq = 0
	u = m.Env.PyUnicode_DecodeUTF8(m, ao+189424+J, ap, aq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	if u == aq {
		v = u
		goto h
	}
	if uint32(K) < 20 {
		v = u
		goto h
	}
	m.Env.PyUnicode_InternInPlace(m, b+64)
	a = m.M
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = bi
h:
	if v != 0 {
		goto v
	}
	c = 0
	d = 1
	goto a
w:
	at = m.G1
	au = at + 189424 + ar
	av = m.Env.PyBytes_FromStringAndSize(m, au, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[80]))) = av
	L = 1
	w = 0
	if av == w {
		c = w
		d = L
		goto a
	}
	bk = m.G1
	aw = m.Env.PyBytes_FromStringAndSize(m, au+2, int32(141))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[81]))) = aw
	if aw == 0 {
		c = w
		d = L
		goto a
	}
	N = 88
x:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl+881684+N)))
	bn = m.Env.PyObject_Hash(m, bm)
	a = m.M
	if bn == -1 {
		c = w
		d = L
		goto a
	}
	ax = N + 4
	if ax != 364 {
		N = ax
		goto x
	}
	bo = m.Env.PyErr_Occurred(m)
	a = m.M
	if bo != 0 {
		goto b
	}
	bp = m.G8
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	ay = 1
	n = m.Env.PyTuple_Pack(m, ay, b)
	a = m.M
	if n == 0 {
		goto y
	}
	az = m.G1
	aA = Fn2420(m, 0, az+708160, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[82]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		aD = aA
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[82])))
	aD = br
z:
	if aD != 0 {
		goto i
	}
y:
	bs = m.Env.PyErr_Occurred(m)
	a = m.M
	if bs == 0 {
		goto i
	}
	c = ay
	d = 1
	goto a
v:
	bj = m.G1
	*(*int32)(unsafe.Add(a, uint32(bj+881684+t+88))) = v
	ar = J + ap
	as = K + 1
	if as != 67 {
		t = t + 4
		J = ar
		K = as
		goto u
	}
	goto w
b:
	aV = 1
	c = aV
	d = aV
	goto a
i:
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		goto b
	}
	O = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	aE = Fn2420(m, bu, O+708248, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[83]))) = aE
	if aE != 0 {
		goto B
	}
	bv = m.Env.PyErr_Occurred(m)
	a = m.M
	if bv != 0 {
		goto b
	}
B:
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[84])))
	if bx == 0 {
		goto C
	}
	P = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[73])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[85])))
	bA = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[86])))
	bB = m.Env.PyObject_SetAttr(m, by, bz, bA)
	a = m.M
	if bB < 0 {
		goto b
	}
C:
	Q = m.Env.PyImport_GetModuleDict(m)
	a = m.M
	if Q == 0 {
		goto b
	}
	bC = m.G1
	bD = m.Env.PyDict_GetItemString(m, Q, bC+39869)
	a = m.M
	if bD != 0 {
		goto D
	}
	aF = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[73])))
	bF = m.Env.PyDict_SetItemString(m, Q, aF+39869, bE)
	a = m.M
	if bF < 0 {
		goto b
	}
D:
	i = m.G1
	aG = m.G9
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87]))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[88]))) = aG
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[89]))) = i + 882024
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[90]))) = i + 881952
	bG = Fn2421(m)
	a = m.M
	if bG < 0 {
		goto b
	}
	bH = Fn2422(m)
	a = m.M
	if bH < 0 {
		goto b
	}
	bI = Fn2423(m)
	a = m.M
	if bI < 0 {
		goto b
	}
	bJ = Fn2424(m)
	a = m.M
	if bJ < 0 {
		goto b
	}
	R = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[91])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[92])))
	bN = m.Env.PyDict_SetItem(m, bK, bL, bM)
	a = m.M
	if bN < 0 {
		goto b
	}
	h = 1
	S = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[74])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[93])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[94])))
	bR = m.Env.PyDict_SetItem(m, bO, bP, bQ)
	a = m.M
	if !(0 <= bR) {
		c = h
		d = 3
		goto a
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	Fn2425(m, o, b+60, b+56, b+52)
	a = m.M
	aH = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[74])))
	bT = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[95])))
	bU = m.G23
	bV = m.Env.PyDict_SetItem(m, bS, bT, bU)
	a = m.M
	if -1 < bV {
		goto E
	}
	bW = m.G4
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = Fn2426(m, o, bX)
	a = m.M
	if bY != 0 {
		goto F
	}
	q = 0
	r = 11
G:
	cp = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2429(m, o, cp, cq, cr)
	a = m.M
	if q == 0 {
		c = h
		d = r
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		c = h
		d = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		c = h
		d = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	c = h
	d = r
	goto a
j:
	f = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = f
	aJ = 16
	if f == 0 {
		c = h
		d = aJ
		goto a
	}
	aK = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[96])))
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[97])))
	cd = m.Env.PyDict_SetItem(m, f, cb, cc)
	a = m.M
	if cd < 0 {
		c = h
		d = aJ
		goto a
	}
	y = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[98])))
	cf = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[99])))
	cg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[74])))
	ch = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	g = Fn2430(m, ce, cf, cg, ch)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	if g != 0 {
		goto H
	}
	k = 1
	l = 16
	goto d
F:
	x = m.G1
	Fn2427(m, x+39869, 11, x+2116)
	a = m.M
	Fn2428(m, o, b+48, b+44, b+40)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[74])))
	b3 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[95])))
	b4 = m.G24
	b5 = m.Env.PyDict_SetItem(m, b2, b3, b4)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if 0 <= b5 {
		goto I
	}
	q = aI
	r = 13
	goto G
E:
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	Fn2418(m, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	Fn2418(m, b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2418(m, b1)
	a = m.M
	goto j
I:
	Fn2418(m, aI)
	a = m.M
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn2418(m, b6)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	b7 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn2418(m, b7)
	a = m.M
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ca = *(*int32)(unsafe.Add(a, uint32(b)+52))
	Fn2429(m, o, b8, b9, ca)
	a = m.M
	goto j
H:
	ci = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+76)) = f
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	if p == 1073741823 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aL = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[74])))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[98])))
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aM
	cl = m.Env.PyDict_SetItem(m, cj, ck, g)
	a = m.M
	if !(aM <= cl) {
		c = 1
		d = 16
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	j = m.Env.PyDict_New(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	if j == 0 {
		aP = 1
		k = aP
		l = aP
		goto d
	}
	aQ = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[74])))
	cn = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[101])))
	co = m.Env.PyDict_SetItem(m, cm, cn, j)
	a = m.M
	if co < 0 {
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
o:
	cw = m.Env.PyErr_Occurred(m)
	a = m.M
	if cw != 0 {
		goto c
	}
	cx = m.G1
	cy = m.G3
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	m.Env.PyErr_SetString(m, cz, cx+39864)
	a = m.M
	goto c
q:
	a4 = 0
	goto r
}
func Fn3924(m *base.Module) int32 {
	a := m.M
	var ac, b, A, c, n, ad, ae, af, ag, ah, ai, aj, B, o, ak, al int32
	var C, am, an, ao, ap, D, u, aq, E, ar, as, at, au, F, d, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, G int32
	var v, aL, aM, aN, aO, aP, aQ, H, h, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, I, i, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, J int32
	var e, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp int32
	var bq, br, K, p, bs, bt, bu, bv, bw, bx, by, L, q, bz, bA, bB int32
	var bC, bD, bE, bF, N, l, bG, bH, bI, bJ, bK, bL, bM, bN, O, r int32
	var bO, bP, bQ, bR, bS, bT, bU, P, s, bV, bW, bX, bY, bZ, b0, b1 int32
	var Q, t, b2, b3, b4, b5, b6, b7, b8, R, g, b9, ca, cb, cc, cd int32
	var ce, cf, cg, ch, ci, cj, S, j, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, T, f, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int32
	var cG, cH, cI, U, k, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, V int32
	var w, cT, cU, cV, cW, cX, W, X, Y, y, Z, z, aa, ab, x int32
	var cY, cZ, c0, c1 int64
	ac = m.G0
	b = ac - 144
	m.G0 = b
	A = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		x = A
		goto b
	}
	n = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106])))
	ai = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	aj = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108])))
	B = Fn3937(m, b+76, b+80, ah, ai, aj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[109]))) = B
	if B == 0 {
		goto a
	}
	o = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	am = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	ao = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	ap = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[114])))
	D = Fn3937(m, b+72, b+80, an, ao, ap, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115]))) = D
	if D == 0 {
		goto a
	}
	u = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aq
	E = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	ar = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	at = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[118])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[119])))
	F = Fn3937(m, b+68, b+80, as, at, au, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[120]))) = F
	if F == 0 {
		goto a
	}
	d = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aE
	cY = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cY
	aF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106])))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	aK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	G = Fn3937(m, b+64, b+80, aI, aJ, aK, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = G
	if G == 0 {
		goto a
	}
	v = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	aP = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	aQ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139])))
	H = Fn3937(m, b+60, b+80, aO, aP, aQ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[140]))) = H
	if H == 0 {
		goto a
	}
	h = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[144])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
	cZ = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cZ
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[106])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	aZ = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	a0 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a0
	I = Fn3937(m, b+56, b+80, aX, aY, aZ, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149]))) = I
	if I == 0 {
		goto a
	}
	i = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a2
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	a9 = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[154])))
	ba = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	J = Fn3937(m, b+52, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156]))) = J
	if J == 0 {
		goto a
	}
	e = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bm
	bn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	bq = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
	K = Fn3937(m, b+48, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[168]))) = K
	if K == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[106])))
	bx = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	by = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	L = Fn3937(m, b+44, b+80, bw, bx, by, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172]))) = L
	if L == 0 {
		goto a
	}
	q = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[106])))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[175])))
	N = Fn3937(m, b+40, b+80, bD, bE, bF, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[176]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[106])))
	bM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[179])))
	bN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[180])))
	O = Fn3937(m, b+36, b+80, bL, bM, bN, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[181]))) = O
	if O == 0 {
		goto a
	}
	r = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[106])))
	bT = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[183])))
	bU = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[184])))
	P = Fn3937(m, b+32, b+80, bS, bT, bU, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[185]))) = P
	if P == 0 {
		goto a
	}
	s = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[106])))
	b0 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[187])))
	b1 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[188])))
	Q = Fn3937(m, b+28, b+80, bZ, b0, b1, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[189]))) = Q
	if Q == 0 {
		goto a
	}
	t = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[106])))
	b7 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[191])))
	b8 = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[192])))
	R = Fn3937(m, b+24, b+80, b6, b7, b8, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193]))) = R
	if R == 0 {
		goto a
	}
	g = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cb
	c0 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[161])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = c0
	cc = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cd
	c1 = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = c1
	ce = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	ci = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[196])))
	cj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[197])))
	S = Fn3937(m, b+20, b+80, ch, ci, cj, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[198]))) = S
	if S == 0 {
		goto a
	}
	j = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cn
	co = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = co
	cp = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	cs = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[202])))
	ct = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[203])))
	T = Fn3937(m, b+16, b+80, cr, cs, ct, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204]))) = T
	if T == 0 {
		goto a
	}
	f = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cx
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cA
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cB
	cC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = cC
	cD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
	cH = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
	cI = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212])))
	U = Fn3937(m, b+12, b+80, cG, cH, cI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[213]))) = U
	if U == 0 {
		goto a
	}
	k = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cL
	cM = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cN
	cO = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cO
	cP = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[106])))
	cR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[215])))
	cS = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[216])))
	V = Fn3937(m, b+8, b+80, cQ, cR, cS, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[217]))) = V
	if V == 0 {
		goto a
	}
	w = m.G1
	cT = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cT
	cU = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[106])))
	cW = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	cX = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	W = Fn3937(m, b+4, b+80, cV, cW, cX, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221]))) = W
	if W == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		x = 0
		goto b
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	y = 0
	if Y == y {
		ab = y
		goto c
	}
	x = y
b:
	m.G0 = b + 144
	return x
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	x = ab
	goto b
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		x = A
		goto b
	}
	z = -1
	aa = Z + z
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		x = z
		goto b
	}
	ab = z
	goto c
}
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bz, b, bA, K, L, Z, bB, aa, bC, n, D, bD, bE, bF, E int32
	var ab, N, ac, bG, O, bH, u, ad, F, bI, bJ, bK, ae, af, ag, bL int32
	var bM, bN, ah, f, bO, ai, bP, aj, bQ, bR, g, ak, al, bS, bT, P int32
	var Q, am, an, ao, ap, v, p, aq, ar, as, c, at, au, av, aw, ax int32
	var bU, bV, ay, az, G, aA, bW, aB, R, aC, aD, w, bX, bY, bZ, b0 int32
	var aE, aF, b1, b2, b3, H, aG, S, aH, aI, aJ, T, x, y, aK, aL int32
	var d, aM, aN, b4, U, e, o, b5, b6, aO, aP, aQ, aR, aS, h, i int32
	var q, aT, b7, V, b8, z, aU, aV, b9, ca, cb, aW, aX, aY, r, s int32
	var aZ, a0, a1, j, cc, cd, W, X, a2, a3, a4, a5, a6, A, t, a7 int32
	var a8, a9, ba, bb, bc, bd, I, be, B, bf, bg, bh, bi, bj, bk, bl int32
	var bm, bn, ce, bo, bp, cf, cg, ch, k, bq, br, bs, bt, bu, bv, l int32
	var J, bw, bx, by, C int32
	var ci int64
	_, _, _, _, _ = bF, bK, b0, b3, ch
	Y = 0
	bz = m.G0
	b = bz - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Y
	bA = m.G1
	ci = *(*int64)(unsafe.Add(a, uint32(bA)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ci
	if l3 == Y {
		goto q
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 60667
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 102944
	bI = m.G15
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, F+102398, b+48)
	a = m.M
a:
	by = m.G1
	Fn4423(m, by+60660, 1456, by+2220)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		C = l
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bw {
		C = l
		goto d
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bx
	if bx != 0 {
		C = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	C = l
	goto d
h:
	l = 0
	goto b
e:
	bt = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bt {
		goto s
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bu
	if bu != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bv = m.G1
	Fn4423(m, bv+60660, 1462, bv+2220)
	a = m.M
	goto h
c:
	if k == 0 {
		goto i
	}
	bq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bq {
		goto i
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = br
	if br != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	bs = m.G1
	Fn4423(m, bs+60660, 1462, bs+2220)
	a = m.M
	goto h
t:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		goto u
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	ce = Fn4637(m)
	a = m.M
	if ce != 0 {
		k = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bl
	bo = m.G1
	if e != 0 {
		goto L
	}
	bp = 21592
M:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bo + bp
	cf = m.G35
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, bo+44210, b+32)
	a = m.M
	k = e
	goto c
v:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bf {
		goto w
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	bh = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bh {
		goto x
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bi
	if bi != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
x:
	if q == 0 {
		l = B
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bj {
		l = B
		goto b
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bk
	if bk != 0 {
		l = B
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = B
	goto b
f:
	be = m.G1
	Fn4423(m, be+60660, I, be+2220)
	a = m.M
	B = 0
	goto v
j:
	cc = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cd = m.G28
	if cc == cd {
		goto N
	}
	a6 = b + 112 | 4
	A = j
	t = 0
	a7 = -2147483645
O:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = t
	a8 = 0
	a9 = Fn4448(m, A, a6, a7, a8)
	a = m.M
	if t == a8 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bc {
		goto y
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bd
	if bd != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	if a9 != 0 {
		B = a9
		goto v
	}
	I = 1464
	goto f
l:
	a1 = m.G1
	Fn4423(m, a1+60660, 1462, a1+2220)
	a = m.M
	goto h
m:
	bO = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[225])))
	bP = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aj == 0 {
		goto P
	}
	bQ = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	g = bQ
Q:
	if g != 0 {
		goto R
	}
	r = f
	s = 0
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		k = s
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	if a0 != 0 {
		k = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	k = s
	goto c
S:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto T
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_GivenExceptionMatches(m, ag, bM)
	a = m.M
	if bN == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ah = Fn4447(m, O)
	a = m.M
	if ah == 0 {
		goto l
	}
	f = ah
	goto m
U:
	if n == 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
o:
	ac = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[223])))
	O = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[224])))
	bH = *(*int32)(unsafe.Add(a, uint32(O)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bG, O, bH)
	a = m.M
	if u == 0 {
		goto S
	}
	ad = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ad {
		f = u
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = ad + 1
	f = u
	goto m
q:
	if l2 != 1 {
		goto K
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	N = E
	goto o
r:
	bB = m.G1
	aa = 0
	bC = Fn4566(m, l3, l1+l2<<2, b+112, b+108, l2, K, bB+60667, aa)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bC < aa {
		goto U
	}
	if l2 != 0 {
		N = n
		goto o
	}
	if n != 0 {
		N = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 60667
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 102944
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+102398, b+80)
	a = m.M
	goto a
J:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto r
P:
	bR = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	g = bR
	goto Q
R:
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto z
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = al
	if al != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bT = m.G28
	if bS == bT {
		goto X
	}
	v = g
	p = 0
	aq = b + 116
	ar = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	as = 0
	c = Fn4448(m, v, aq, ar, as)
	a = m.M
	if p == as {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if c == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G29
	if ax == bU {
		goto Z
	}
	bV = m.G12
	if ax != bV {
		goto aa
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ay != 2 {
		w = ay
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+12))
	G = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		aB = az
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aB = bW
ab:
	R = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	if aC <= 1073741823 {
		aI = aC
		aJ = G
		T = R
		goto C
	}
	x = G
	y = R
D:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		h = x
		i = y
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = x
		aS = y
		goto E
	}
	h = x
	i = y
g:
	q = Fn4692(m, h, i)
	a = m.M
	if q != 0 {
		goto ac
	}
	I = 1463
	goto f
X:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
ad:
	an = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < an {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = an + 1
ae:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ao {
		goto F
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	if ap != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
F:
	v = P
	p = Q
	aq = b + 112
	ar = 2
	goto Y
af:
	aX = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aX {
		r = d
		s = e
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aY
	if aY != 0 {
		r = d
		s = e
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	r = d
	s = e
	goto n
E:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	h = aR
	i = aS
	goto g
aa:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto G
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
G:
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b4)+112))
	e = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if e != 0 {
		goto ag
	}
	bl = 0
	goto t
C:
	*(*int32)(unsafe.Add(a, uint32(T))) = aI + 1
	x = aJ
	y = T
	goto D
ah:
	H = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aG {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aG + 1
ai:
	S = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741824 <= aH {
		x = H
		y = S
		goto D
	}
	aI = aH
	aJ = H
	T = S
	goto C
B:
	if w < 3 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bX = m.G1
	bY = m.G35
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_Format(m, bZ, bX+102482, b)
	a = m.M
	goto e
Z:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aD == 2 {
		goto ah
	}
	w = aD
	goto B
aj:
	if w < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w
	aE = m.G1
	if w == 1 {
		goto ak
	}
	aF = 21592
al:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aE + aF
	b1 = m.G35
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, aE+44210, b+16)
	a = m.M
	goto e
ak:
	aF = 102944
	goto al
ag:
	o = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if o == 0 {
		bl = 1
		goto t
	}
	b5 = m.T0[U].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	b6 = Fn4636(m, b5, 2)
	a = m.M
	if b6 < 0 {
		goto af
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		h = e
		i = o
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	if aP != 0 {
		h = e
		i = o
		goto g
	}
	aQ = d
	aR = e
	aS = o
	goto E
ac:
	aT = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[223])))
	V = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[226])))
	b8 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, b7, V, b8)
	a = m.M
	if z == 0 {
		goto am
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		j = z
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aU + 1
	j = z
	goto j
am:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto H
	}
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aV, ca)
	a = m.M
	if cb != 0 {
		goto an
	}
	I = 1464
	goto f
H:
	aW = Fn4447(m, V)
	a = m.M
	if aW != 0 {
		j = aW
		goto j
	}
	I = 1464
	goto f
an:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto H
N:
	W = *(*int32)(unsafe.Add(a, uint32(j)+8))
	X = *(*int32)(unsafe.Add(a, uint32(j)+12))
	a2 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a2 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = a2 + 1
ao:
	a3 = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < a3 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = a3 + 1
ap:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
I:
	a6 = b + 112
	A = W
	t = X
	a7 = 4
	goto O
L:
	bp = 102944
	goto M
}
func Fn5950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bX, b, c, bY, ad, ae, az, bZ, b0, n, I, b1, b2, b3, J int32
	var aA, j, aB, b4, af, b5, x, aC, K, b6, b7, b8, aD, aE, aF, b9 int32
	var ca, cb, aG, d, aH, e, y, aI, cc, aJ, f, g, cd, ce, ag, aK int32
	var cf, h, ah, aL, cg, i, aM, aN, aO, aP, ch, ci, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, cj, ck, cl, cm, cn, o, z, A, aZ, a0, ai int32
	var aj, a1, a2, p, L, l, N, a3, O, a4, a5, a6, a7, a8, a9, ba int32
	var co, q, bb, cp, cq, bc, bd, be, bf, bg, bh, B, C, cr, cs, bi int32
	var bj, bk, bl, P, k, ct, ak, cu, al, bm, bn, Q, bo, bp, bq, br int32
	var bs, am, an, D, ao, ap, bt, bu, bv, E, bw, bx, by, bz, bA, aq int32
	var ar, as, at, au, av, aw, ax, R, S, T, U, V, W, X, Y, bB int32
	var bC, r, s, F, t, Z, u, v, bD, bE, bF, bG, bH, bI, bJ, bK int32
	var bL, bM, bN, ay, aa, ab, bO, bP, w, ac, bQ, bR, bS, bT, bU, bV int32
	var bW, G int32
	var cv int64
	_, _ = b3, b8
	H = 0
	bX = m.G0
	b = bX - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == H {
		G = H
		goto c
	}
	bY = m.G1
	cv = *(*int64)(unsafe.Add(a, uint32(bY)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cv
	if l3 == 0 {
		goto w
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad < 0 {
		goto a
	}
	if ad == 0 {
		goto w
	}
	switch l2 {
	case 0:
		goto x
	case 1:
		goto N
	default:
	}
O:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 16264
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 102944
	b6 = m.G15
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, K+102398, b)
	a = m.M
a:
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bU {
		goto y
	}
	bV = bU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bV
	if bV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bW = m.G1
	Fn5790(m, bW+16235, 169, bW+1713)
	a = m.M
	G = H
c:
	m.G0 = b + 80
	return G
b:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ac == 0 {
		goto f
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < bQ {
		goto f
	}
	bR = bQ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bR
	if bR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
f:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bS {
		G = w
		goto c
	}
	bT = bS + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bT
	if bT != 0 {
		G = w
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	G = w
	goto c
z:
	bO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bO {
		w = ab
		goto b
	}
	bP = bO + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = bP
	if bP != 0 {
		w = ab
		goto b
	}
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	w = ab
	goto b
d:
	if s == 0 {
		goto g
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bD {
		goto g
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bE
	if bE != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	if r == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	if u == 0 {
		goto i
	}
	bH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bH {
		goto i
	}
	bI = bH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bI
	if bI != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	if t == 0 {
		goto j
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bJ {
		goto j
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bK
	if bK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
j:
	if v == 0 {
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bL {
		goto k
	}
	bM = bL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bM
	if bM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	bN = m.G1
	Fn5790(m, bN+16235, Z, bN+1713)
	a = m.M
	ay = 0
	if F == ay {
		w = ay
		goto b
	}
	aa = F
	ab = ay
	goto z
A:
	bB = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bB {
		r = R
		s = S
		F = T
		t = U
		Z = V
		u = W
		v = Y
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bC
	if bC != 0 {
		r = R
		s = S
		F = T
		t = U
		Z = V
		u = W
		v = Y
		goto d
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	r = R
	s = S
	F = T
	t = U
	Z = V
	u = W
	v = Y
	goto d
B:
	if aw == 0 {
		r = aq
		s = ar
		F = as
		t = at
		Z = au
		u = av
		v = ax
		goto d
	}
	R = aq
	S = ar
	T = as
	U = at
	V = au
	W = av
	X = aw
	Y = ax
	goto A
C:
	by = 0
	if E == by {
		goto l
	}
	bz = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bz {
		goto l
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bA
	if bA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	aq = c
	ar = e
	as = by
	at = bv
	au = 170
	av = bw
	aw = d
	ax = bx
	goto B
m:
	bt = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bt {
		goto D
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bu
	if bu != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
D:
	bv = ap
	E = an
	bw = ao
	bx = am
	goto C
E:
	am = bq
	an = i
	D = h
	ao = br
	ap = bs
	goto m
n:
	bp = m.G1
	Fn5790(m, bp+16235, 170, bp+1713)
	a = m.M
	w = 0
	goto b
o:
	aH = 0
	e = m.Env.PyList_New(m, aH)
	a = m.M
	if e != 0 {
		goto P
	}
	y = 0
	R = y
	S = y
	T = y
	U = y
	V = 170
	W = aH
	X = d
	Y = y
	goto A
Q:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto R
	}
	b9 = m.G17
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_GivenExceptionMatches(m, aF, ca)
	a = m.M
	if cb == 0 {
		goto n
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	aG = Fn5793(m, af)
	a = m.M
	if aG == 0 {
		goto n
	}
	d = aG
	goto o
S:
	if n == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto a
p:
	aB = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[228])))
	af = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[229])))
	b5 = *(*int32)(unsafe.Add(a, uint32(af)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, b4, af, b5)
	a = m.M
	if x == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aC {
		d = x
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aC + 1
	d = x
	goto o
w:
	if l2 != 1 {
		goto O
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aA + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	j = J
	goto p
x:
	bZ = m.G1
	b0 = Fn5908(m, l3, l1+l2<<2, b+64, c, b+60, l2, ad, bZ+16264, 1)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if b0 < 0 {
		goto S
	}
	if l2 != 0 {
		j = n
		goto p
	}
	if n != 0 {
		j = n
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 16264
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 102944
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, I+102398, b+32)
	a = m.M
	goto a
N:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < az {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = az + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	goto x
P:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aI
	cc = m.Env.PyDict_Size(m, c)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ + 1
V:
	f = 0
	g = aI
W:
	cd = m.Env.PyDict_Size(m, c)
	a = m.M
	if cc != cd {
		goto X
	}
	ce = m.Env.PyDict_Next(m, c, b+72, b+64, b+76)
	a = m.M
	if ce == 0 {
		goto Y
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aK = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aK {
		h = ag
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = aK + 1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+64))
	h = cf
Z:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aL {
		i = ah
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = aL + 1
	cg = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = cg
aa:
	if f == 0 {
		goto q
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	aO = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ch = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ci = m.G11
	if ch != ci {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		C = h
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
	C = h
F:
	cr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cs = m.G11
	if cr != cs {
		goto ac
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bi {
		P = i
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bi + 1
	P = i
G:
	k = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if k != 0 {
		goto ad
	}
	bq = 0
	br = P
	bs = C
	goto E
ae:
	bo = 0
	bq = k
	br = bo
	bs = bo
	goto E
H:
	am = 0
	an = i
	D = h
	ao = bk
	ap = bl
	goto m
e:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	a3 = 0
	O = Fn5785(m, p, N, L, a3)
	a = m.M
	if l == a3 {
		goto s
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto s
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto I
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a8 {
		goto J
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a9
	if a9 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
J:
	if O == 0 {
		goto n
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ba + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	co = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(co)+uint32(_consts[230])))
	if q != 0 {
		goto ag
	}
	bh = j
ah:
	B = 0
	aq = B
	ar = B
	as = O
	at = B
	au = 171
	av = B
	aw = bh
	ax = B
	goto B
ai:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ + 1
aj:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = a0 + 1
ak:
	ai = 2
	aj = b + 64
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		p = z
		L = ai
		l = A
		N = aj
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 != 0 {
		p = z
		L = ai
		l = A
		N = aj
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	p = z
	L = ai
	l = A
	N = aj
	goto e
X:
	cl = m.G1
	cm = m.G6
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	m.Env.PyErr_SetString(m, cn, cl+38869)
	a = m.M
	o = 0
	if f == o {
		bv = o
		E = g
		bw = o
		bx = o
		goto C
	}
	am = o
	an = g
	D = f
	ao = o
	ap = o
	goto m
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		goto K
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
K:
	if f == 0 {
		goto t
	}
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto t
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	if g == 0 {
		goto u
	}
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto u
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	cj = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ck = m.G28
	if cj == ck {
		goto ai
	}
	p = d
	L = -2147483647
	l = 0
	N = b + 68
	goto e
ab:
	aR = m.Env.PyObject_Str(m, h)
	a = m.M
	if aR != 0 {
		C = aR
		goto F
	}
	aS = 0
	bk = aS
	bl = aS
	goto H
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = bb + 1
al:
	cp = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+uint32(_consts[231])))
	bc = m.Env.PyObject_VectorcallMethod(m, cq, b+64, int32(-2147483647), q)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
L:
	bf = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bf {
		goto M
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bg
	if bg != 0 {
		goto M
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
M:
	if bc != 0 {
		aa = O
		ab = bc
		goto z
	}
	bh = 0
	goto ah
ac:
	bj = m.Env.PyObject_Str(m, i)
	a = m.M
	if bj != 0 {
		P = bj
		goto G
	}
	bk = 0
	bl = C
	goto H
ad:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = C
	ct = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ct <= ak {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ak + 1
	cu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(cu+ak<<2))) = k
	Q = 0
v:
	if Q == 0 {
		f = h
		g = i
		goto W
	}
	goto ae
am:
	al = m.Env.PyList_Append(m, e, k)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bm {
		Q = al
		goto v
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bn
	if bn != 0 {
		Q = al
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	Q = al
	goto v
}
func Fn6121(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, I, br, J, K, Z, L, aa, N, ab, O, ac, bs, bt, ad int32
	var bu, ae, bv, af, r, ag, bw, ah, bx, ai, s, by, P, bz, Q, t int32
	var aj, ak, u, al, R, S, T, am, U, an, bA, ao, bB, ap, V, bC int32
	var aq, bD, ar, n, bE, as, at, bF, bG, bH, k, h, W, g, au, bI int32
	var av, bJ, X, bK, o, aw, ax, bL, bM, bN, bO, bP, ay, d, bQ, az int32
	var bR, aA, bS, bT, e, v, aB, bU, aC, bV, aD, bW, bX, c, w, aE int32
	var aF, aG, bY, bZ, x, aH, Y, aI, aJ, aK, b0, b1, aL, b2, aM, b3 int32
	var f, b4, aN, b5, aO, b6, b7, aP, b8, aQ, b9, aR, ca, cb, aS, cc int32
	var aT, cd, aU, ce, cf, aV, aW, aX, aY, cg, aZ, a0, ch, ci, a1, a2 int32
	var cj, a3, ck, y, i, j, a4, p, l, a5, a6, z, a7, a8, A, a9 int32
	var ba, B, bb, bc, C, bd, be, bf, D, cl, cm, cn, E, bg, bh, F int32
	var bi, bj, G, bk, bl, H, bm, bn, bo, q int32
	var bp, co, cp int64
	_, _, _ = bE, bH, cn
	bq = m.G0
	b = bq - 112
	m.G0 = b
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bp
	I = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	co = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cp
	if l3 == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto f
	}
	if J == 0 {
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
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21592
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	as = n + 4913
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto G
	}
	at = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, n+102398, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if F == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto i
	}
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
i:
	bo = m.G1
	Fn6082(m, bo+75694, 8, bo+1381)
	a = m.M
	q = 0
d:
	m.G0 = b + 112
	return q
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto c
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
t:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21592
	cl = m.G15
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, D+102398, b+32)
	a = m.M
	goto f
b:
	W = *(*int32)(unsafe.Add(a, uint32(b)+100))
	g = *(*int32)(unsafe.Add(a, uint32(b)+96))
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
I:
	bI = m.G5
	if h != bI {
		f = h
		goto j
	}
	av = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[238])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[239])))
	bK = *(*int32)(unsafe.Add(a, uint32(X)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bJ, X, bK)
	a = m.M
	if o == 0 {
		goto J
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		d = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aw + 1
	d = o
u:
	bQ = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[240])))
	bR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aA == 0 {
		goto K
	}
	bS = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	e = bS
L:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto M
	}
	if 1073741823 < v {
		goto v
	}
	aB = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bU = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[241])))
	bV = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aD == 0 {
		goto N
	}
	bW = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, e, aC)
	a = m.M
	c = bW
O:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if c == 0 {
		goto P
	}
	if 1073741823 < w {
		goto w
	}
	aE = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aF + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = W
	aG = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[242])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[243])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483645), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto k
	}
	Y = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		aJ = Y
		goto R
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI
R:
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	b0 = m.G5
	if x == 0 {
		y = b0
		goto e
	}
	b1 = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 1073741823 < aL {
		f = x
		goto j
	}
	b2 = m.G5
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(b2))) = aM
	if aM != 0 {
		f = x
		goto j
	}
	b3 = m.G5
	m.Env.X_Py_Dealloc(m, b3)
	a = m.M
	f = x
j:
	b4 = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[235])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(b5)+76))
	if aO == 0 {
		goto S
	}
	b6 = m.T0[aO].(func(*base.Module, int32, int32, int32) int32)(m, g, aN, W)
	a = m.M
	aP = b6
T:
	if 0 <= aP {
		goto U
	}
	i = f
	j = 11
a:
	a4 = m.G1
	Fn6082(m, a4+75694, j, a4+1381)
	a = m.M
	p = i
	l = 0
x:
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
y:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
n:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		q = l
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bd {
		q = l
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = be
	if be != 0 {
		q = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	q = l
	goto d
o:
	Q = 0
	switch l2 + -2 {
	case 0:
		R = Q
		S = Q
		goto z
	case 1:
		ak = Q
		goto A
	case 2:
		goto V
	default:
		goto D
	}
p:
	bs = m.G1
	bt = Fn6122(m, l3, l1+l2<<2, b+64, b+96, l2, J, bs+78734)
	a = m.M
	if bt < 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ad != 0 {
		r = ad
		goto W
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto X
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
X:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = af
	r = af
W:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ag != 0 {
		s = ag
		goto Y
	}
	bw = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(bw)))
	if 1073741823 < ah {
		goto Z
	}
	bx = m.G5
	*(*int32)(unsafe.Add(a, uint32(bx))) = ah + 1
Z:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	s = ai
Y:
	if 1 < uint32(l2) {
		k = s
		h = r
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if by == 0 {
		bf = l2
		goto t
	}
	P = l2 + 1
	if P == 2 {
		k = s
		h = r
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if bz == 0 {
		bf = P
		goto t
	}
	k = s
	h = r
	goto b
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = N
	goto q
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = L
	goto r
C:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = K
	goto s
z:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < an {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = an + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ag
	}
	bA = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < ao {
		goto ah
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = ao + 1
ah:
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ap
	V = ap
ag:
	if R != 0 {
		k = R
		h = V
		goto b
	}
	bC = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < aq {
		goto ai
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aq + 1
ai:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	k = ar
	h = V
	goto b
A:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	R = ak
	S = u
	goto z
V:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aj + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = t
	ak = t
	goto A
E:
	as = n + 5666
	goto F
G:
	at = 2
	goto H
e:
	i = y
	j = 10
	goto a
B:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	ck = m.G5
	y = ck
	goto e
P:
	ci = m.G5
	a1 = 10
	if 1073741823 < w {
		i = ci
		j = a1
		goto a
	}
	a2 = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	cj = m.G5
	if a2 != 0 {
		i = cj
		j = a1
		goto a
	}
	a3 = e
	goto B
M:
	cg = m.G5
	aZ = 10
	if 1073741823 < v {
		i = cg
		j = aZ
		goto a
	}
	a0 = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	ch = m.G5
	if a0 == 0 {
		a3 = d
		goto B
	}
	i = ch
	j = aZ
	goto a
J:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto al
	}
	bL = m.G17
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.G5
	bO = m.Env.PyErr_GivenExceptionMatches(m, ax, bM)
	a = m.M
	if bO == 0 {
		y = bN
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	bP = m.G5
	ay = Fn6123(m, X)
	a = m.M
	if ay == 0 {
		y = bP
		goto e
	}
	d = ay
	goto u
K:
	bT = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	e = bT
	goto L
N:
	bX = m.Env.PyObject_GetAttr(m, e, aC)
	a = m.M
	c = bX
	goto O
S:
	b7 = m.Env.PyObject_SetAttr(m, g, aN, W)
	a = m.M
	aP = b7
	goto T
U:
	b8 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[236])))
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b9)+76))
	if aR == 0 {
		goto am
	}
	ca = m.T0[aR].(func(*base.Module, int32, int32, int32) int32)(m, g, aQ, f)
	a = m.M
	aS = ca
an:
	if 0 <= aS {
		goto ao
	}
	i = f
	j = 12
	goto a
am:
	cb = m.Env.PyObject_SetAttr(m, g, aQ, f)
	a = m.M
	aS = cb
	goto an
ao:
	cc = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[237])))
	cd = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cd)+76))
	if aU == 0 {
		goto ap
	}
	ce = m.T0[aU].(func(*base.Module, int32, int32, int32) int32)(m, g, aT, k)
	a = m.M
	aV = ce
aq:
	if 0 <= aV {
		goto ar
	}
	i = f
	j = 13
	goto a
ap:
	cf = m.Env.PyObject_SetAttr(m, g, aT, k)
	a = m.M
	aV = cf
	goto aq
ar:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if !(aX <= 1073741823) {
		p = f
		l = aW
		goto x
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	p = f
	l = aY
	goto x
}
func Fn7657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bu, b, bv, T, U, aj, V, bw, bx, o, C, by, bz, bA, D int32
	var ak, j, p, bB, bC, bD, E, bE, bF, bG, al, am, bH, an, bI, ao int32
	var bJ, bK, s, ap, W, F, bL, d, aq, ar, as, at, bM, bN, au, bO int32
	var n, av, bP, bQ, aw, bR, X, c, ax, ay, az, G, aA, bS, bT, k int32
	var aB, aC, bU, bV, bW, bX, aD, aE, aF, aG, bY, bZ, H, aH, aI, i int32
	var b0, b1, b2, aJ, b3, b4, b5, b6, b7, b8, aK, b9, Y, ca, t, aL int32
	var aM, cb, cc, cd, aN, l, ce, cf, I, u, aO, aP, aQ, aR, cg, aS int32
	var Z, ch, aT, q, v, w, aU, aV, aW, r, aX, aY, aZ, a0, a1, a2 int32
	var ci, a3, cj, a4, ck, cl, a5, a6, a7, aa, ab, ac, cm, a8, cn, a9 int32
	var co, cp, ad, ae, af, ag, ah, J, ba, bb, K, L, N, O, bc, bd int32
	var P, Q, R, be, bf, bg, bh, bi, bj, e, f, g, h, bk, x, y int32
	var z, A, bl, bm, bn, bo, bp, bq, S, br, bs, bt, B int32
	var cq int64
	_, _ = bA, bG
	ai = 0
	bu = m.G0
	b = bu - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ai
	bv = m.G1
	cq = *(*int64)(unsafe.Add(a, uint32(bv)+uint32(_consts[244])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cq
	if l3 == ai {
		goto j
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 41833
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 102944
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+102398, b)
	a = m.M
b:
	bt = m.G1
	Fn7453(m, bt+41799, 116, bt+996)
	a = m.M
	B = 0
c:
	m.G0 = b + 64
	return B
l:
	if x == 0 {
		goto e
	}
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bl {
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bm
	if bm != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
e:
	if y == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
f:
	if z == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		B = A
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < br {
		B = A
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bs
	if bs != 0 {
		B = A
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	B = A
	goto c
a:
	bk = m.G1
	Fn7453(m, bk+41799, h, bk+996)
	a = m.M
	x = e
	y = f
	z = g
	A = p
	goto l
m:
	m.Env.X_Py_Dealloc(m, bi)
	a = m.M
	e = d
	f = bg
	g = bh
	h = bj
	goto a
n:
	be = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < be {
		e = d
		f = c
		g = P
		h = R
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bf
	if bf != 0 {
		e = d
		f = c
		g = P
		h = R
		goto a
	}
	bg = c
	bh = P
	bi = Q
	bj = R
	goto m
o:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		e = d
		f = K
		g = L
		h = O
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		e = d
		f = K
		g = L
		h = O
		goto a
	}
	bg = K
	bh = L
	bi = N
	bj = O
	goto m
I:
	K = c
	L = i
	N = l
	O = 130
	goto o
p:
	ba = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ba {
		goto q
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bb
	if bb != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if ag != 0 {
		K = ae
		L = af
		N = ag
		O = ah
		goto o
	}
	e = d
	f = ae
	g = af
	h = ah
	goto a
J:
	ae = c
	af = i
	ag = I
	ah = 130
	J = u
	goto p
r:
	cm = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[245])))
	cn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(cn)+72))
	if a9 == 0 {
		goto K
	}
	co = m.T0[a9].(func(*base.Module, int32, int32) int32)(m, j, a8)
	a = m.M
	ad = co
L:
	if ad == 0 {
		goto M
	}
	x = ac
	y = ab
	z = aa
	A = ad
	goto l
N:
	bH = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[246])))
	bI = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if ao == 0 {
		goto O
	}
	bJ = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, j, an)
	a = m.M
	s = bJ
P:
	ap = 119
	if s != 0 {
		goto Q
	}
	W = 0
	e = W
	f = W
	g = W
	h = ap
	goto a
R:
	if o == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	p = 0
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[245])))
	bD = m.Env.PyObject_HasAttrWithError(m, j, bC)
	a = m.M
	switch bD + 1 {
	case 0:
		e = p
		f = p
		g = p
		h = 118
		goto a
	case 1:
		goto N
	default:
		aa = p
		ab = p
		ac = p
		goto r
	}
j:
	if l2 != 1 {
		goto H
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	j = D
	goto h
k:
	V = 0
	bw = m.G1
	bx = Fn7638(m, l3, l1+l2<<2, b+56, V, b+52, l2, T, bw+41833, V)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bx < V {
		goto R
	}
	if l2 != 0 {
		j = o
		goto h
	}
	if o != 0 {
		j = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 41833
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 102944
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+102398, b+32)
	a = m.M
	goto b
G:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto k
O:
	bK = m.Env.PyObject_GetAttr(m, j, an)
	a = m.M
	s = bK
	goto P
Q:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	bL = m.G9
	d = Fn7464(m, bL, b+60, -2147483647, F)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	if d == 0 {
		as = 0
		e = as
		f = F
		g = as
		h = ap
		goto a
	}
	at = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[247])))
	bN = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[248])))
	au = m.Env.PyDict_GetItemWithError(m, d, bN)
	a = m.M
	if au != 0 {
		n = au
		goto t
	}
	bO = m.Env.PyErr_Occurred(m)
	a = m.M
	if bO == 0 {
		n = bM
		goto t
	}
	e = d
	f = F
	g = 0
	h = 123
	goto a
t:
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
U:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[249])))
	aw = m.Env.PyDict_GetItemWithError(m, d, bQ)
	a = m.M
	if aw != 0 {
		c = aw
		goto u
	}
	bR = m.Env.PyErr_Occurred(m)
	a = m.M
	if bR == 0 {
		c = n
		goto u
	}
	X = 0
	ae = X
	af = X
	ag = X
	ah = 123
	J = n
	goto p
u:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ax + 1
V:
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 1
	if G == 1073741823 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = G + 2
w:
	aA = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	k = m.Env.PyObject_VectorcallMethod(m, bT, b+56, int32(-2147483646), int32(0))
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if k == 0 {
		e = d
		f = c
		g = c
		h = 125
		goto a
	}
	bU = m.G23
	if k == bU {
		goto y
	}
	bV = m.G24
	if k == bV {
		goto y
	}
	bW = m.G5
	if k != bW {
		goto W
	}
y:
	bX = m.G23
	aE = base.B2i32(k == bX)
X:
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
z:
	if aE != 0 {
		i = c
		goto d
	}
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[250])))
	H = m.Env.PyNumber_InPlaceAdd(m, c, bZ)
	a = m.M
	if H != 0 {
		goto Y
	}
	e = d
	f = c
	g = c
	h = 126
	goto a
W:
	aD = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if 0 <= aD {
		aE = aD
		goto X
	}
	P = c
	Q = k
	R = 125
	goto n
d:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[252])))
	b2 = m.Env.PyDict_SetItem(m, d, b1, i)
	a = m.M
	if 0 <= b2 {
		goto Z
	}
	e = d
	f = c
	g = i
	h = 127
	goto a
Y:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		i = H
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		i = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = H
	goto d
Z:
	aJ = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[253])))
	b4 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[254])))
	b5 = m.Env.PyDict_SetItem(m, d, b3, b4)
	a = m.M
	if !(0 <= b5) {
		e = d
		f = c
		g = i
		h = 128
		goto a
	}
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[248])))
	b8 = m.Env.PyDict_SetItem(m, d, b7, c)
	a = m.M
	if !(0 <= b8) {
		e = d
		f = c
		g = i
		h = 129
		goto a
	}
	aK = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[255])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[256])))
	ca = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b9, Y, ca)
	a = m.M
	if t == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = t
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aL + 1
	l = t
A:
	ce = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cf = m.G28
	if ce != cf {
		goto ab
	}
	I = *(*int32)(unsafe.Add(a, uint32(l)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aO + 1
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aP {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aP + 1
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	cg = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[257])))
	if aS == 0 {
		goto J
	}
	q = aS
	v = u
	w = I
	aU = b + 56
	aV = 1
ae:
	aW = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aW {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aW + 1
af:
	r = m.Env.PyObject_Vectorcall(m, w, aU, aV, q)
	a = m.M
	if v == 0 {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto D
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	if r != 0 {
		goto ag
	}
	e = d
	f = c
	g = i
	h = 130
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto E
	}
	cb = m.G17
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_GivenExceptionMatches(m, aM, cc)
	a = m.M
	if cd != 0 {
		goto ah
	}
	e = d
	f = c
	g = i
	h = 130
	goto a
E:
	aN = Fn7469(m, Y)
	a = m.M
	if aN != 0 {
		l = aN
		goto A
	}
	e = d
	f = c
	g = i
	h = 130
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Z
	ch = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[257])))
	if aT == Z {
		goto I
	}
	q = aT
	v = Z
	w = l
	aU = b + 60
	aV = -2147483648
	goto ae
ag:
	ci = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[245])))
	cj = *(*int32)(unsafe.Add(a, uint32(j)+4))
	a4 = *(*int32)(unsafe.Add(a, uint32(cj)+76))
	if a4 == 0 {
		goto ai
	}
	ck = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, j, a3, r)
	a = m.M
	a5 = ck
aj:
	if 0 <= a5 {
		goto ak
	}
	P = i
	Q = r
	R = 130
	goto n
ai:
	cl = m.Env.PyObject_SetAttr(m, j, a3, r)
	a = m.M
	a5 = cl
	goto aj
ak:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a6 {
		goto F
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a7
	if a7 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	aa = i
	ab = c
	ac = d
	goto r
K:
	cp = m.Env.PyObject_GetAttr(m, j, a8)
	a = m.M
	ad = cp
	goto L
M:
	e = ac
	f = ab
	g = aa
	h = 131
	goto a
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bB, b, p, bC, N, O, ah, P, ai, Q, aj, R, ak, S, al, T int32
	var am, bD, bE, an, bF, q, ao, r, ap, bG, aq, bH, ar, s, as, bI int32
	var at, bJ, au, t, av, bK, aw, bL, ax, u, bM, U, bN, d, v, ay int32
	var az, w, aA, aB, aC, x, aD, aE, aF, aG, y, aH, V, W, X, Y int32
	var Z, aI, aa, aJ, bO, z, aK, ab, bP, aL, bQ, aM, ac, bR, aN, bS int32
	var aO, ad, bT, aP, bU, aQ, h, bV, aR, aS, bW, bX, bY, e, i, j int32
	var k, l, n, f, bZ, b0, b1, aT, aU, aV, A, ae, b2, b3, b4, aW int32
	var aX, b5, b6, c, aY, aZ, a0, b7, b8, B, a1, af, a2, a3, a4, a5 int32
	var a6, a7, a8, a9, ba, g, bb, bc, bd, be, bf, bg, C, bh, bi, D int32
	var bj, bk, E, bl, bm, bn, F, b9, ca, cb, G, bo, bp, H, bq, br int32
	var I, bs, bt, J, bu, bv, K, bw, bx, L, by, bz, bA, o int32
	var ag, cc, cd, ce int64
	_, _, _ = bV, bY, cb
	bB = m.G0
	b = bB - 128
	m.G0 = b
	ag = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	cc = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[259])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[260])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	if l3 == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto d
	}
	if N == 0 {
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
		goto u
	case 6:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21592
	bV = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto I
	}
	aR = h + 4913
J:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	if l2 < 2 {
		goto K
	}
	aS = 6
L:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aS
	bW = m.G15
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, h+102398, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if H == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto e
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if I == 0 {
		goto f
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if J == 0 {
		goto g
	}
	bu = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bu {
		goto g
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bv
	if bv != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bw {
		goto h
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bx
	if bx != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < by {
		goto i
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bz
	if bz != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	bA = m.G1
	Fn7741(m, bA+76940, 189, bA+1683)
	a = m.M
	o = 0
c:
	m.G0 = b + 128
	return o
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if G == 0 {
		goto b
	}
	bo = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bo {
		goto b
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bp
	if bp != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 78734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5666
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21592
	b9 = m.G15
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, F+102398, b+32)
	a = m.M
	goto d
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f != 0 {
		goto M
	}
	bZ = m.G1
	b0 = m.G6
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.Env.PyErr_SetString(m, b1, bZ+42410)
	a = m.M
w:
	ba = m.G1
	Fn7741(m, ba+76940, 197, ba+1683)
	a = m.M
	g = 0
x:
	if n == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bb {
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bc
	if bc != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bd {
		goto k
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	if be != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto y
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto l
	}
	bh = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bh {
		goto l
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bi
	if bi != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if D == 0 {
		goto m
	}
	bj = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bj {
		goto m
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bk
	if bk != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
m:
	E = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if E == 0 {
		o = g
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bl {
		o = g
		goto c
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bm
	if bm != 0 {
		o = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	o = g
	goto c
o:
	d = 0
	switch l2 + -2 {
	case 0:
		V = d
		W = d
		X = d
		Y = d
		goto z
	case 1:
		aE = d
		aF = d
		aG = d
		goto A
	case 2:
		aB = d
		aC = d
		goto B
	case 3:
		az = d
		goto C
	case 4:
		goto N
	default:
		goto H
	}
p:
	bD = m.G1
	bE = Fn7951(m, l3, l1+l2<<2, b+64, b+96, l2, N, bD+78734)
	a = m.M
	if bE < 0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if an != 0 {
		r = an
		goto O
	}
	bF = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[262])))
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ao + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	r = q
O:
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		s = ap
		goto Q
	}
	bG = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aq {
		goto R
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aq + 1
R:
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ar
	s = ar
Q:
	as = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if as != 0 {
		t = as
		goto S
	}
	bI = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bI)))
	if 1073741823 < at {
		goto T
	}
	bJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bJ))) = at + 1
T:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = au
	t = au
S:
	av = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if av != 0 {
		u = av
		goto U
	}
	bK = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1073741823 < aw {
		goto V
	}
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(bL))) = aw + 1
V:
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	u = ax
U:
	if 1 < uint32(l2) {
		e = r
		i = s
		j = t
		k = u
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bM == 0 {
		bn = l2
		goto v
	}
	U = l2 + 1
	if U == 2 {
		e = r
		i = s
		j = t
		k = u
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b+96+U<<2)))
	if bN == 0 {
		bn = U
		goto v
	}
	e = r
	i = s
	j = t
	k = u
	goto a
q:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = T
	goto p
r:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = S
	goto q
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = R
	goto r
t:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Q
	goto s
u:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = P
	goto t
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = O
	goto u
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aI {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aI + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aJ + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aa
	if V != 0 {
		ab = V
		goto ae
	}
	bO = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[262])))
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aK + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	ab = z
ae:
	if W != 0 {
		ac = W
		goto ag
	}
	bP = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aL {
		goto ah
	}
	bQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aL + 1
ah:
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aM
	ac = aM
ag:
	if X != 0 {
		ad = X
		goto ai
	}
	bR = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(bR)))
	if 1073741823 < aN {
		goto aj
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aN + 1
aj:
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aO
	ad = aO
ai:
	if Y != 0 {
		e = ab
		i = ac
		j = ad
		k = Y
		goto a
	}
	bT = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(bT)))
	if 1073741823 < aP {
		goto ak
	}
	bU = m.G5
	*(*int32)(unsafe.Add(a, uint32(bU))) = aP + 1
ak:
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aQ
	e = ab
	i = ac
	j = ad
	k = aQ
	goto a
A:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aH + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = y
	V = y
	W = aE
	X = aG
	Y = aF
	goto z
B:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aD + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	aE = x
	aF = aB
	aG = aC
	goto A
C:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aA {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aA + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	aB = az
	aC = w
	goto B
N:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ay + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = v
	az = v
	goto C
I:
	aR = h + 5666
	goto J
K:
	aS = 2
	goto L
M:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aT + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aU = b + 68
	aV = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[263])))
	ae = *(*int32)(unsafe.Add(a, uint32(A)+4))
	b2 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[264])))
	if ae != b2 {
		goto aq
	}
	aW = 24
ar:
	aX = *(*int32)(unsafe.Add(a, uint32(A+aW)))
	if aX == 0 {
		goto D
	}
	b5 = m.T0[aX].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, aU, -2147483646, 0)
	a = m.M
	c = b5
as:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto E
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if c == 0 {
		goto w
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a0 + 1
at:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[265])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	B = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483642), int32(0))
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto n
	}
	af = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		a3 = af
		goto au
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2
au:
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if B == 0 {
		goto w
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto F
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
F:
	a7 = m.G5
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < a8 {
		g = a7
		goto x
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8 + 1
	g = a9
	goto x
D:
	b6 = m.Env.PyObject_VectorcallDict(m, A, aU, int32(-2147483646), int32(0))
	a = m.M
	c = b6
	goto as
aq:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+85)))
	if b3&8 == 0 {
		goto D
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae)+28))
	aW = b4
	goto ar
}
func Fn8415(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bs, b, bt, N, O, ac, P, bu, bv, o, F, bw, bx, by, G int32
	var ad, Q, ae, H, af, bz, ag, ah, v, bA, I, bB, bC, bD, ai, aj int32
	var bE, ak, al, am, an, ao, ap, c, aq, bF, R, bG, w, ar, as, bH int32
	var bI, bJ, at, h, bK, au, bL, av, bM, bN, j, J, aw, bO, bP, S int32
	var T, ax, ay, az, aA, x, q, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var bQ, U, bR, y, aK, aL, bS, bT, bU, aM, V, aN, i, bV, aO, bW int32
	var aP, bX, bY, k, K, aQ, bZ, b0, W, X, aR, aS, aT, aU, z, r int32
	var aV, aW, b1, aX, g, aY, aZ, a0, a1, s, f, a2, b2, b3, b4, a3 int32
	var b5, b6, b7, A, a4, b8, b9, ca, cb, t, B, cc, cd, Y, Z, a5 int32
	var a6, a7, a8, a9, C, u, ba, bb, l, bc, bd, be, bf, bg, bh, D int32
	var bi, bj, bk, bl, aa, bm, d, e, bn, n, p, bo, bp, L, bq, br int32
	var E int32
	var ce int64
	_, _, _ = by, bA, bD
	ab = 0
	bs = m.G0
	b = bs - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ab
	bt = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bt)+uint32(_consts[266])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ce
	if l3 == ab {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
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
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = I + 4204
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = I + 102944
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, I+102398, b)
	a = m.M
b:
	ap = m.G1
	Fn8113(m, ap+4186, 574, ap+2298)
	a = m.M
	E = 0
d:
	m.G0 = b + 64
	return E
c:
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L == 0 {
		E = n
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		E = n
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		E = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	E = n
	goto d
a:
	bn = m.G1
	Fn8113(m, bn+4186, d, bn+2298)
	a = m.M
	n = 0
	p = e
	goto c
o:
	aq = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[269])))
	R = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[270])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if w == 0 {
		goto F
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		h = w
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ar + 1
	h = w
p:
	bK = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[271])))
	bL = *(*int32)(unsafe.Add(a, uint32(h)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if av == 0 {
		goto G
	}
	bM = m.T0[av].(func(*base.Module, int32, int32) int32)(m, h, au)
	a = m.M
	j = bM
H:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if j == 0 {
		goto I
	}
	if 1073741823 < J {
		goto q
	}
	aw = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	bO = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bP = m.G28
	if bO == bP {
		goto J
	}
	x = j
	q = 0
	aB = b + 60
	aC = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aD = 0
	aE = Fn8111(m, x, aB, aC, aD)
	a = m.M
	if q == aD {
		goto f
	}
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto f
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
f:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		goto r
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	if aI != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
r:
	if aE != 0 {
		goto L
	}
	d = 577
	e = c
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(H)+152))
	ak = m.T0[bE].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if ak != 0 {
		c = ak
		goto o
	}
	al = 574
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < an {
		d = al
		e = am
		goto a
	}
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	d = al
	e = ao
	goto a
M:
	if o == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
g:
	ae = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[267])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[268])))
	if af < 1 {
		goto s
	}
	bz = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if bz != 12 {
		goto s
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[268]))) = ah
	v = *(*int32)(unsafe.Add(a, uint32(ag+930772+ah<<2)+2972))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	bA = m.Env.PyObject_Init(m, v, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, v)
	a = m.M
	c = v
	goto o
l:
	if l2 != 1 {
		goto E
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	Q = G
	goto g
m:
	P = 0
	bu = m.G1
	bv = Fn8310(m, l3, l1+l2<<2, b+56, P, b+52, l2, N, bu+4204, P)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bv < P {
		goto M
	}
	if l2 != 0 {
		Q = o
		goto g
	}
	if o != 0 {
		Q = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 4204
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 102944
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, F+102398, b+32)
	a = m.M
	goto b
D:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ac {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ac + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = O
	goto m
F:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto t
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, as, bI)
	a = m.M
	if bJ != 0 {
		goto P
	}
	d = 577
	e = c
	goto a
t:
	at = Fn8120(m, R)
	a = m.M
	if at != 0 {
		h = at
		goto p
	}
	d = 577
	e = c
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
G:
	bN = m.Env.PyObject_GetAttr(m, h, au)
	a = m.M
	j = bN
	goto H
h:
	bV = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[273])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aP == 0 {
		goto Q
	}
	bX = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, i, aO)
	a = m.M
	k = bX
R:
	K = *(*int32)(unsafe.Add(a, uint32(i)))
	if k == 0 {
		goto S
	}
	if 1073741823 < K {
		goto u
	}
	aQ = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	bZ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b0 = m.G28
	if bZ == b0 {
		goto T
	}
	z = k
	r = 0
	aV = b + 60
	aW = -2147483647
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = b1
	aX = 0
	g = Fn8111(m, z, aV, aW, aX)
	a = m.M
	if r == aX {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto v
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	s = 579
	if g == 0 {
		d = s
		e = c
		goto a
	}
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		goto e
	}
	a2 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[274])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[275])))
	b4 = m.Env.PyDict_SetItem(m, f, b2, b3)
	a = m.M
	if b4 < 0 {
		goto e
	}
	a3 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[276])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[277])))
	b7 = m.Env.PyDict_SetItem(m, f, b5, b6)
	a = m.M
	if b7 < 0 {
		goto e
	}
	A = m.G1
	a4 = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[278])))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[279])))
	ca = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[269])))
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[280])))
	t = Fn8107(m, A+802016, a4, b8, c, b9, ca, cb)
	a = m.M
	if t == a4 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(t)+76)) = f
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B + 1
	if B == 1073741823 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	cc = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cd = m.G28
	if cc == cd {
		goto V
	}
	a9 = b + 60
	C = g
	u = 0
	ba = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	bb = 0
	l = Fn8111(m, C, a9, ba, bb)
	a = m.M
	if u == bb {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
k:
	be = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < be {
		goto w
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bf
	if bf != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	bg = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bg {
		goto x
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bh
	if bh != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
x:
	if l == 0 {
		d = s
		e = c
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= D {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D + 1
	if D == 1073741823 {
		n = l
		p = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	if D != 0 {
		n = l
		p = c
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = l
	p = c
	goto c
I:
	V = 577
	if 1073741823 < J {
		d = V
		e = c
		goto a
	}
	aN = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		d = V
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	d = V
	e = c
	goto a
J:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	x = S
	q = T
	aB = b + 56
	aC = 2
	goto K
L:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	aJ = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[269])))
	U = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[272])))
	bR = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, U, bR)
	a = m.M
	if y == 0 {
		goto Z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aK {
		i = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aK + 1
	i = y
	goto h
Z:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto z
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aL, bT)
	a = m.M
	if bU != 0 {
		goto aa
	}
	d = 579
	e = c
	goto a
z:
	aM = Fn8120(m, U)
	a = m.M
	if aM != 0 {
		i = aM
		goto h
	}
	d = 579
	e = c
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
Q:
	bY = m.Env.PyObject_GetAttr(m, i, aO)
	a = m.M
	k = bY
	goto R
S:
	aa = 579
	if 1073741823 < K {
		d = aa
		e = c
		goto a
	}
	bm = K + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bm
	if bm != 0 {
		d = aa
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	d = aa
	e = c
	goto a
T:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aR {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aR + 1
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aS {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + 1
ac:
	aT = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aT {
		goto A
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aU
	if aU != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	z = W
	r = X
	aV = b + 56
	aW = 2
	goto U
e:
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
	if f == 0 {
		d = s
		e = c
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		d = s
		e = c
		goto a
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		d = s
		e = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = s
	e = c
	goto a
V:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(g)+12))
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a5 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = a5 + 1
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a6 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6 + 1
ae:
	a7 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a7 {
		goto C
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a8
	if a8 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	a9 = b + 56
	C = Y
	u = Z
	ba = 2
	goto W
}
func Fn9901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, Y, bm, z, Z, N, aa, O, ab, P, bn, bo, Q, ac, R int32
	var ad, A, bp, bq, br, S, bs, bt, ae, T, U, af, bu, ag, ah, V int32
	var k, l, bv, bw, bx, by, ai, aj, B, bz, C, ak, bA, al, am, p int32
	var bB, bC, an, ao, ap, aq, ar, c, as, bD, D, bE, at, bF, au, bG int32
	var bH, f, n, av, q, bI, bJ, bK, bL, r, bM, bN, g, aw, ax, ay int32
	var az, aA, aB, bO, bP, bQ, bR, aC, aD, W, aE, aF, aG, aH, aI, aJ int32
	var h, aK, aL, bS, bT, E, aM, aN, aO, aP, F, bU, bV, s, aQ, aR int32
	var bW, aS, bX, aT, bY, bZ, i, b0, b1, aU, aV, aW, G, b2, b3, t int32
	var aX, aY, b4, b5, b6, aZ, X, b7, a0, b8, b9, j, ca, cb, a1, a2 int32
	var a3, cc, cd, a4, a5, a6, u, v, a7, a8, d, e, a9, o, w, ba int32
	var bb, H, bc, bd, I, be, bf, x, J, ce, cf, cg, K, bg, bh, L int32
	var bi, bj, bk, y int32
	var ch int64
	_, _, _ = br, bB, cg
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Y = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	ch = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[282])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto j
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto k
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 9144
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21592
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+102398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto g
	}
	bi = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bi {
		goto g
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bj
	if bj != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	bk = m.G1
	Fn9710(m, bk+9126, 769, bk+2355)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 9144
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21592
	ce = m.G15
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, J+102398, b+32)
	a = m.M
	goto c
C:
	x = k + 2
	goto b
D:
	x = k + 3
	goto b
f:
	aj = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[283])))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[284])))
	if ak < 1 {
		goto l
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bA != 12 {
		goto l
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[284]))) = am
	p = *(*int32)(unsafe.Add(a, uint32(al+945556+am<<2)+3152))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	bB = m.Env.PyObject_Init(m, p, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	c = p
E:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	as = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < as {
		D = C
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = as + 1
	bD = *(*int32)(unsafe.Add(a, uint32(c)+8))
	D = bD
F:
	bE = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[285])))
	bF = *(*int32)(unsafe.Add(a, uint32(D)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if au == 0 {
		goto G
	}
	bG = m.T0[au].(func(*base.Module, int32, int32) int32)(m, D, at)
	a = m.M
	f = bG
H:
	n = 770
	if f == 0 {
		d = c
		e = n
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = av + 1
I:
	q = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[286])))
	bJ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[287])))
	bK = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[288])))
	bL = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[289])))
	r = Fn9716(m, q+825524, bI, c, bJ, bK, bL)
	a = m.M
	if r == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[290])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483645), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto m
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	ay = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ay {
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = az
	if az != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
n:
	aA = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if g == 0 {
		d = c
		e = n
		goto a
	}
	bO = m.G23
	if g == bO {
		goto p
	}
	bP = m.G24
	if g == bP {
		goto p
	}
	bQ = m.G5
	if g != bQ {
		goto K
	}
p:
	bR = m.G23
	aH = base.B2i32(g == bR)
L:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto q
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aH != 0 {
		goto M
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aK + 1
N:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[291])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = h
	E = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483647), aL)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	if E != 0 {
		goto O
	}
	d = c
	e = 772
a:
	a9 = m.G1
	Fn9710(m, a9+9126, e, a9+2355)
	a = m.M
	o = 0
	w = d
s:
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto t
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
t:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		y = o
		goto e
	}
	be = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < be {
		y = o
		goto e
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bf
	if bf != 0 {
		y = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = o
	goto e
u:
	ae = (2 - l2) & 3
	if ae == 0 {
		V = l2
		goto P
	}
	T = l2
	U = b + 56 + l2<<2
	af = ae
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if bu == 0 {
		x = T
		goto b
	}
	ag = T + 1
	ah = af + -1
	if ah != 0 {
		T = ag
		U = U + 4
		af = ah
		goto Q
	}
	V = ag
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = V
	l = b + 56 + V<<2
R:
	bv = *(*int32)(unsafe.Add(a, uint32(l)))
	if bv == 0 {
		x = k
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bw != 0 {
		goto S
	}
	x = k + 1
	goto b
z:
	S = 0
	bs = m.G1
	bt = Fn9802(m, l3, Z, b+64, S, b+56, l2, z, bs+9144, S)
	a = m.M
	if bt < S {
		goto c
	}
	goto u
j:
	if l2 != 2 {
		goto B
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ac {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ac + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto f
k:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bn = m.G1
	bo = Fn9802(m, l3, Z, b+64, P, b+56, l2, z, bn+9144, P)
	a = m.M
	if bo < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
A:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto k
S:
	bx = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bx == 0 {
		goto C
	}
	by = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if by == 0 {
		goto D
	}
	ai = k + 4
	if ai != 2 {
		k = ai
		l = l + 16
		goto R
	}
	goto f
l:
	bC = *(*int32)(unsafe.Add(a, uint32(B)+152))
	an = m.T0[bC].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if an != 0 {
		c = an
		goto E
	}
	ao = 769
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		d = ap
		e = ao
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	d = ar
	e = ao
	goto a
G:
	bH = m.Env.PyObject_GetAttr(m, D, at)
	a = m.M
	f = bH
	goto H
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a7 {
		d = c
		e = v
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a8
	if a8 != 0 {
		d = c
		e = v
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	d = c
	e = v
	goto a
J:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		d = c
		e = n
		goto a
	}
	W = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = W
	if W != 0 {
		aF = W
		goto X
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aE {
		d = c
		e = n
		goto a
	}
	aF = aE
X:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		d = c
		e = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = c
	e = n
	goto a
K:
	aC = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aC {
		aH = aC
		goto L
	}
	u = g
	v = 770
	goto i
M:
	bW = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[292])))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aT == 0 {
		goto Y
	}
	bY = m.T0[aT].(func(*base.Module, int32, int32) int32)(m, h, aS)
	a = m.M
	i = bY
Z:
	if i != 0 {
		goto aa
	}
	d = c
	e = 774
	goto a
O:
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto v
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
v:
	F = 773
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[293])))
	s = Fn9714(m, bV)
	a = m.M
	if s == 0 {
		d = c
		e = F
		goto a
	}
	Fn9836(m, s, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aQ {
		d = c
		e = F
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aR
	if aR != 0 {
		d = c
		e = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	d = c
	e = F
	goto a
Y:
	bZ = m.Env.PyObject_GetAttr(m, h, aS)
	a = m.M
	i = bZ
	goto Z
aa:
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[294])))
	aU = Fn9874(m, i, b1)
	a = m.M
	if !(0 <= aU) {
		u = i
		v = 774
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if aU == 0 {
		goto ab
	}
	G = 775
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[293])))
	t = Fn9714(m, b3)
	a = m.M
	if t == 0 {
		d = c
		e = G
		goto a
	}
	Fn9836(m, t, 0)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		d = c
		e = G
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		d = c
		e = G
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	d = c
	e = G
	goto a
ab:
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[295])))
	if b5 == 0 {
		goto x
	}
	b6 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[292])))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	b7 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if a0 == 0 {
		goto ac
	}
	b8 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, X, aZ)
	a = m.M
	j = b8
ad:
	if j != 0 {
		goto ae
	}
	d = c
	e = 776
	goto a
x:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		o = a4
		w = c
		goto s
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	o = a6
	w = c
	goto s
ac:
	b9 = m.Env.PyObject_GetAttr(m, X, aZ)
	a = m.M
	j = b9
	goto ad
ae:
	ca = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[296])))
	a1 = Fn9847(m, j, cb, 1)
	a = m.M
	if !(0 <= a1) {
		u = j
		v = 776
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto y
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if a1 != 0 {
		goto x
	}
	cc = m.G44
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	Fn9836(m, cd, 0)
	a = m.M
	d = c
	e = 776
	goto a
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bx, b, by, H, I, Z, J, bz, bA, k, y, bB, bC, bD, z int32
	var aa, h, ab, bE, K, bF, s, ac, bG, A, bH, bI, bJ, ad, ae, af int32
	var ag, bK, bL, bM, L, bN, N, t, ah, bO, bP, bQ, ai, bR, aj, bS int32
	var bT, c, ak, bU, bV, bW, bX, al, am, an, ao, ap, aq, ar, l, bY int32
	var O, n, bZ, as, P, at, Q, au, b0, o, e, d, av, b1, R, b2 int32
	var u, aw, ax, b3, b4, b5, ay, f, b6, az, b7, aA, b8, b9, q, ca int32
	var cb, S, T, aB, aC, aD, aE, v, r, aF, aG, B, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, w, cc, p, i int32
	var cd, aX, ce, cf, cg, ch, ci, U, aY, V, aZ, cj, a0, W, a1, ck int32
	var cl, X, cm, C, a2, D, a3, a4, a5, E, a6, a7, a8, a9, ba, bb int32
	var bc, F, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, g int32
	var bq, br, bs, bt, j, G, bu, bv, bw, x int32
	var cn int64
	_, _ = bD, bJ
	Y = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	by = m.G1
	cn = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[297])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cn
	if l3 == Y {
		goto t
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto c
	}
	if H == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 57045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 102944
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, A+102398, b)
	a = m.M
c:
	bw = m.G1
	Fn9710(m, bw+57028, 1194, bw+2355)
	a = m.M
	x = 0
f:
	m.G0 = b + 64
	return x
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if G == 0 {
		x = j
		goto f
	}
	bu = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bu {
		x = j
		goto f
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bv
	if bv != 0 {
		x = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = j
	goto f
b:
	br = m.G5
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < bs {
		j = br
		goto e
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = bs + 1
	j = bt
	goto e
v:
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto b
a:
	bq = m.G1
	Fn9710(m, bq+57028, g, bq+2355)
	a = m.M
	j = 0
	goto e
w:
	m.Env.X_Py_Dealloc(m, bo)
	a = m.M
	g = bp
	goto a
L:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bl {
		g = ak
		goto a
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1195
	if bm != 0 {
		g = bn
		goto a
	}
	bo = c
	bp = bn
	goto w
M:
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bY = *(*int32)(unsafe.Add(a, uint32(l)+92))
	O = bY
N:
	n = *(*int32)(unsafe.Add(a, uint32(O)))
	if n == 0 {
		goto O
	}
	bZ = m.G5
	if n != bZ {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if as != 0 {
		O = as
		goto N
	}
	P = 0
	o = P
	e = P
	d = P
Q:
	av = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[288])))
	R = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[298])))
	b2 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, b1, R, b2)
	a = m.M
	if u == 0 {
		goto R
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		f = u
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
	f = u
x:
	b6 = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[299])))
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aA == 0 {
		goto S
	}
	b8 = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, h, az)
	a = m.M
	q = b8
T:
	if q == 0 {
		goto U
	}
	ca = *(*int32)(unsafe.Add(a, uint32(f)+4))
	cb = m.G28
	if ca == cb {
		goto V
	}
	v = f
	r = 0
	aF = b + 60
	aG = -2147483647
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	B = Fn9722(m, v, aF, aG)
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
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if B == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	if d == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if e == 0 {
		goto b
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto b
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto b
	}
	goto v
g:
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		j = ap
		goto e
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	j = ar
	goto e
m:
	bQ = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[299])))
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if aj == 0 {
		goto X
	}
	bS = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, h, ai)
	a = m.M
	c = bS
Y:
	ak = 1195
	if c == 0 {
		g = ak
		goto a
	}
	bU = m.G23
	if c == bU {
		goto B
	}
	bV = m.G24
	if c == bV {
		goto B
	}
	bW = m.G5
	if c != bW {
		goto Z
	}
B:
	bX = m.G23
	am = base.B2i32(c == bX)
aa:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto C
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if am != 0 {
		goto M
	}
	goto g
D:
	if 1073741823 < N {
		goto E
	}
	ah = N + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ah
	if ah != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	bO = m.G5
	if t != bO {
		goto m
	}
	goto g
ab:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto F
	}
	bK = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ag, bL)
	a = m.M
	if bM != 0 {
		goto ac
	}
	g = 1195
	goto a
ad:
	af = ac + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = af
	N = af
	t = s
	goto D
ae:
	if k == 0 {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto c
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto c
n:
	ab = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[288])))
	K = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[298])))
	bF = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bE, K, bF)
	a = m.M
	if s == 0 {
		goto ab
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac < 1073741824 {
		goto ad
	}
	bG = m.G5
	if s != bG {
		goto m
	}
	goto g
t:
	if l2 != 1 {
		goto K
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	h = z
	goto n
u:
	J = 0
	bz = m.G1
	bA = Fn9802(m, l3, l1+l2<<2, b+56, J, b+52, l2, H, bz+57045, J)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < J {
		goto ae
	}
	if l2 != 0 {
		h = k
		goto n
	}
	if k != 0 {
		h = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 57045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 102944
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, y+102398, b+32)
	a = m.M
	goto c
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	goto u
F:
	L = Fn9729(m, K)
	a = m.M
	if L != 0 {
		goto ah
	}
	g = 1195
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto F
ah:
	bN = *(*int32)(unsafe.Add(a, uint32(L)))
	N = bN
	t = L
	goto D
E:
	bP = m.G5
	if t == bP {
		goto g
	}
	goto m
X:
	bT = m.Env.PyObject_GetAttr(m, h, ai)
	a = m.M
	c = bT
	goto Y
Z:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto L
	}
	am = al
	goto aa
P:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = at + 1
ai:
	Q = *(*int32)(unsafe.Add(a, uint32(n)+4))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
aj:
	b0 = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	o = n
	e = b0
	d = Q
	goto Q
d:
	w = *(*int32)(unsafe.Add(a, uint32(l)+88))
	cc = m.G55
	if w == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(w)+4))
	i = *(*int32)(unsafe.Add(a, uint32(cc)))
	if p != i {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = 0
	D = w
al:
	a3 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a3 {
		goto o
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a4
	if a4 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+92))
	E = *(*int32)(unsafe.Add(a, uint32(a5)))
	*(*int32)(unsafe.Add(a, uint32(a5))) = o
	if E == 0 {
		goto p
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a6 {
		goto p
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a7
	if a7 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb == 0 {
		goto v
	}
	goto b
R:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto am
	}
	b3 = m.G17
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_GivenExceptionMatches(m, ax, b4)
	a = m.M
	if b5 == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	ay = Fn9729(m, R)
	a = m.M
	if ay == 0 {
		goto d
	}
	f = ay
	goto x
S:
	b9 = m.Env.PyObject_GetAttr(m, h, az)
	a = m.M
	q = b9
	goto T
U:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto d
V:
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
an:
	aC = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aC {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aC + 1
ao:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto G
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
G:
	v = S
	r = T
	aF = b + 56
	aG = 2
	goto W
h:
	bc = *(*int32)(unsafe.Add(a, uint32(l)+92))
	F = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = o
	if F == 0 {
		goto r
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto r
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if d == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bf {
		goto s
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bg
	if bg != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bh = 1198
	if e == 0 {
		g = bh
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bi {
		g = bh
		goto a
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bj
	bk = 1198
	if bj == 0 {
		bo = e
		bp = bk
		goto w
	}
	g = bk
	goto a
ak:
	cd = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(cd)+84))
	if aX&67108864 == 0 {
		goto ap
	}
	ce = Fn9727(m, p, i)
	a = m.M
	X = ce
H:
	if X == 0 {
		goto h
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l)+88))
	C = cm
I:
	a2 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = a2
	if C == a2 {
		goto o
	}
	D = C
	goto al
ap:
	cf = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+84))
	if -1 < cg {
		goto i
	}
	if -1 < aX {
		goto i
	}
	ch = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if ch&1073741824 == 0 {
		goto i
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if ci&64 == 0 {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if U == 0 {
		goto aq
	}
	aY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if aY < 1 {
		goto h
	}
	V = U + 16
	aZ = aY
ar:
	cj = *(*int32)(unsafe.Add(a, uint32(V)))
	if cj == i {
		C = w
		goto I
	}
	a0 = aZ + -1
	if a0 == 0 {
		goto h
	}
	V = V + 4
	aZ = a0
	goto ar
i:
	cl = m.Env.PyErr_GivenExceptionMatches(m, p, i)
	a = m.M
	X = cl
	goto H
aq:
	W = p
as:
	if W == 0 {
		goto at
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(W)+128))
	if a1 != i {
		W = a1
		goto as
	}
	C = w
	goto I
at:
	ck = m.G20
	X = base.B2i32(i == ck)
	goto H
}
func Fn10306(m *base.Module) int32 {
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
	cn = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[300])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[301]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[302])))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[303]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[304])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[305]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[310]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[312]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[314]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[318])))
	K = m.G5
	L = m.Env.PySlice_New(m, K, bi, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[319]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[321]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[313])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[320])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[322]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[320])))
	Q = m.G5
	R = m.Env.PySlice_New(m, Q, bn, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[323]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[320])))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[324])))
	bq = m.G5
	S = m.Env.PySlice_New(m, bo, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[325]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[320])))
	U = m.G5
	V = m.Env.PySlice_New(m, br, U, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[326]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[318])))
	X = m.G5
	Y = m.Env.PySlice_New(m, bs, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[327]))) = Y
	if Y == 0 {
		goto a
	}
	c = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[332])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	Z = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[328])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[334]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[336])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[337]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[338])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[339]))) = ad
	if ad == 0 {
		goto a
	}
	q = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[342]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[341])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[340])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[343]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[345])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[346]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[324])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, bJ, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[347]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[348])))
	al = m.G5
	am = m.Env.PySlice_New(m, al, bK, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[349]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[348])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, bL, ao, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[350]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[352]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[353]))) = at
	if at == 0 {
		goto a
	}
	t = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[354])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[355]))) = au
	if au == 0 {
		goto a
	}
	av = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[356]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[357]))) = ay
	if ay == 0 {
		goto a
	}
	az = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	aA = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[358]))) = aA
	if aA == 0 {
		goto a
	}
	aB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[351])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	aC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[359]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[360])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[361]))) = aE
	if aE == 0 {
		goto a
	}
	u = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[362])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[363])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	aF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[364]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[365])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[366]))) = aH
	if aH == 0 {
		goto a
	}
	v = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[367])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[368])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[369]))) = aI
	if aI == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[370])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[371])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	aJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[372]))) = aJ
	if aJ == 0 {
		goto a
	}
	b2 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	aK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[373]))) = aK
	if aK == 0 {
		goto a
	}
	aL = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[374])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	aM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[375]))) = aM
	if aM == 0 {
		goto a
	}
	aN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[376])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[377]))) = aO
	if aO == 0 {
		goto a
	}
	b6 = m.G23
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[378]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[381]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = m.G24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	e = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[379])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[380])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[382])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	aS = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[383]))) = aS
	if aS == 0 {
		goto a
	}
	ce = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[384])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G13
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
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[385]))) = d
b:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[387]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[307])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	a0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[388]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[386])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[389]))) = a2
	if a2 == 0 {
		goto a
	}
	a3 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	a4 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[390]))) = a4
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
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[385]))) = aU
	if aU == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn10786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, V, br, y, W, K, X, L, Y, bs, bt, N, Z, O, aa int32
	var z, bu, bv, bw, bx, by, ab, P, Q, ac, bz, ad, ae, R, o, p int32
	var bA, bB, bC, bD, af, bE, i, e, ag, ah, ai, bF, bG, aj, bH, bI int32
	var bJ, q, ak, bK, bL, A, al, am, an, ao, ap, aq, bM, f, ar, S int32
	var B, bN, bO, as, at, bP, C, bQ, c, au, av, bR, bS, bT, aw, d int32
	var ax, bU, bV, ay, bW, bX, bY, r, az, bZ, b0, T, U, aA, aB, aC int32
	var aD, u, aE, s, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, b1 int32
	var b2, b3, aQ, g, b4, aR, b5, aS, b6, b7, v, aT, aU, j, aV, b8 int32
	var b9, D, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, E, k int32
	var l, n, a8, a9, ba, bb, bc, bd, be, bf, h, bg, t, F, bh, bi int32
	var G, bj, bk, w, H, ca, cb, cc, I, bl, bm, J, bn, bo, bp, x int32
	var cd int64
	_, _ = bw, cc
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[391])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	cd = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[392])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto n
	}
	W = l1 + l2<<2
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
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92584
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21592
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, z+102398, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto j
	}
	bn = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bn {
		goto j
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bo
	if bo != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	bp = m.G1
	Fn10645(m, bp+92574, 284, bp+2510)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 92584
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21592
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, H+102398, b+32)
	a = m.M
	goto c
I:
	w = o + 2
	goto b
J:
	w = o + 3
	goto b
f:
	bE = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	e = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[393])))
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ag + 1
K:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ai = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bF = m.G9
	bG = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[394])))
	if ai == bF {
		goto L
	}
	bH = m.G33
	if ai != bH {
		goto M
	}
L:
	bI = Fn10787(m, i, aj)
	a = m.M
	q = bI
N:
	if q == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	ak = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[394])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	A = m.Env.PyObject_VectorcallMethod(m, bL, b+64, int32(-2147483644), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if A != 0 {
		goto P
	}
	h = 285
a:
	bg = m.G1
	Fn10645(m, bg+92574, h, bg+2510)
	a = m.M
	t = 0
r:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = t
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bj {
		x = t
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	if bk != 0 {
		x = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = t
	goto e
s:
	ab = (2 - l2) & 3
	if ab == 0 {
		R = l2
		goto Q
	}
	P = l2
	Q = b + 56 + l2<<2
	ac = ab
R:
	bz = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bz == 0 {
		w = P
		goto b
	}
	ad = P + 1
	ae = ac + -1
	if ae != 0 {
		P = ad
		Q = Q + 4
		ac = ae
		goto R
	}
	R = ad
Q:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
S:
	bA = *(*int32)(unsafe.Add(a, uint32(p)))
	if bA == 0 {
		w = o
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bB != 0 {
		goto T
	}
	w = o + 1
	goto b
F:
	bx = m.G1
	by = Fn10745(m, l3, W, b+64, b+56, l2, y, bx+92584)
	a = m.M
	if by < 0 {
		goto c
	}
	goto s
n:
	if l2 != 2 {
		goto H
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bs = m.G1
	bt = Fn10745(m, l3, W, b+64, b+56, l2, y, bs+92584)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
G:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto o
T:
	bC = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bC == 0 {
		goto I
	}
	bD = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bD == 0 {
		goto J
	}
	af = o + 4
	if af != 2 {
		o = af
		p = p + 16
		goto S
	}
	goto f
M:
	bJ = m.Env.PyObject_GetItem(m, i, aj)
	a = m.M
	q = bJ
	goto N
t:
	m.Env.X_Py_Dealloc(m, be)
	a = m.M
	h = bf
	goto a
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto u
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if l == 0 {
		goto l
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto l
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	if k == 0 {
		h = n
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		h = n
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		h = n
		goto a
	}
	be = k
	bf = n
	goto t
h:
	k = S
	l = 0
	n = E
	goto g
v:
	E = 288
	goto h
O:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if a5 <= 1073741823 {
		goto Y
	}
	h = 285
	goto a
P:
	ap = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
w:
	bM = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[393])))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ar + 1
Z:
	S = 0
	B = 289
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[396])))
	as = m.Env.PySequence_Contains(m, i, bO)
	a = m.M
	if as < S {
		E = B
		goto h
	}
	at = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[397])))
	C = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[398])))
	bQ = *(*int32)(unsafe.Add(a, uint32(C)+12))
	c = m.Env.X_PyDict_GetItem_KnownHash(m, bP, C, bQ)
	a = m.M
	if as != 1 {
		goto aa
	}
	if c == 0 {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		d = c
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
	d = c
x:
	ax = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bU = m.G9
	bV = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[396])))
	if ax == bU {
		goto ac
	}
	bW = m.G33
	if ax != bW {
		goto ad
	}
ac:
	bX = Fn10787(m, i, ay)
	a = m.M
	r = bX
ae:
	az = 288
	if r != 0 {
		goto af
	}
	k = d
	l = 0
	n = az
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aV = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[396])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[395])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	D = m.Env.PyObject_VectorcallMethod(m, b9, b+64, int32(-2147483644), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto y
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	if D != 0 {
		goto ag
	}
	h = 287
	goto a
aa:
	if c == 0 {
		goto ah
	}
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		g = c
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aO + 1
	g = c
A:
	b4 = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[399])))
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aS == 0 {
		goto ai
	}
	b6 = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	v = b6
aj:
	if v != 0 {
		goto ak
	}
	k = S
	l = g
	n = B
	goto g
ab:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto al
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, av, bS)
	a = m.M
	if bT == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aw = Fn10651(m, C)
	a = m.M
	if aw == 0 {
		goto v
	}
	d = aw
	goto x
ad:
	bY = m.Env.PyObject_GetItem(m, i, ay)
	a = m.M
	r = bY
	goto ae
af:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b0 = m.G28
	if bZ == b0 {
		goto am
	}
	u = d
	aE = b + 68
	s = 0
	aF = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	aG = Fn10635(m, u, aE, aF)
	a = m.M
	if s == 0 {
		goto m
	}
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto m
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
B:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto C
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if aG != 0 {
		j = aG
		goto i
	}
	aN = 0
	k = aN
	l = aN
	n = az
	goto g
am:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aA {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aA + 1
ao:
	aB = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aB {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aB + 1
ap:
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	u = T
	aE = b + 64
	s = U
	aF = 2
	goto an
ah:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto aq
	}
	b1 = m.G17
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aP, b2)
	a = m.M
	if b3 == 0 {
		E = B
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aq:
	aQ = Fn10651(m, C)
	a = m.M
	if aQ == 0 {
		E = B
		goto h
	}
	g = aQ
	goto A
ai:
	b7 = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	v = b7
	goto aj
ak:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		j = v
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		j = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = v
	goto i
ag:
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
E:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		t = a2
		goto r
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	t = a4
	goto r
Y:
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	a7 = 285
	if a6 != 0 {
		h = a7
		goto a
	}
	be = e
	bf = a7
	goto t
}
func Fn10803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[401])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 93040
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+102398, b)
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
	Fn10645(m, a8+93030, 309, a8+2510)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 93040
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, I+102398, b+32)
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
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[397])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[402])))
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
	Fn10620(m, v)
	a = m.M
	Fn10620(m, w)
	a = m.M
	aZ = m.G1
	Fn10645(m, aZ+93030, x, aZ+2510)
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
	bh = Fn10745(m, l3, ae, b+56, b+72, l2, A, bg+93040)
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
	bc = Fn10745(m, l3, ae, b+56, b+72, l2, A, bb+93040)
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
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn10651(m, T)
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
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[394])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[394])))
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
	bA = m.G22
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G22
	if az != bB {
		goto W
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G23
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
	cl = m.G24
	g = cl
	goto e
y:
	ck = m.G23
	if aR < 1 {
		g = ck
		goto e
	}
	goto x
n:
	cj = m.G23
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
	ci = m.G24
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
	E = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[403])))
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
	bJ = m.G25
	if r != bJ {
		goto aa
	}
	bK = m.G23
	if d == c {
		e = bK
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G25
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
	bN = m.G23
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
	bD = m.G25
	if az != bD {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G23
	if base.F64_le(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto c
	}
	e = bF
	goto a
af:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ag
	}
	bG = m.G23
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
	bH = m.G23
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = bH
	goto a
ah:
	bI = m.G23
	if aA == 0 {
		e = bI
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
aa:
	bW = m.G11
	if r != bW {
		goto ai
	}
	bX = m.G23
	if d == c {
		e = bX
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G11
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
	bQ = m.G22
	if aB != bQ {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = m.G23
	if base.F64_ge(p, base.F64_convert_i32_s(bR*(1-ac&3))) != 0 {
		e = bS
		goto a
	}
	goto c
ac:
	bM = m.G23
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
	bT = m.G23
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
	bU = m.G23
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
	bV = m.G23
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bV
	goto a
z:
	cd = m.G24
	ce = m.G23
	if aK < 1 {
		goto am
	}
	aN = cd
an:
	e = aN
	goto a
ai:
	b1 = m.G10
	if r != b1 {
		goto ao
	}
	b2 = m.G23
	if d == c {
		e = b2
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G10
	if aL != b3 {
		goto ap
	}
	b4 = Fn10804(m, d, c)
	a = m.M
	e = b4
	goto a
ao:
	b7 = m.G26
	if r != b7 {
		goto b
	}
	b8 = m.G23
	if d == c {
		e = b8
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G26
	if aM != b9 {
		goto aq
	}
	ca = Fn10806(m, d, c)
	a = m.M
	e = ca
	goto a
ap:
	b5 = m.G26
	if aL != b5 {
		goto b
	}
	b6 = Fn10805(m, d, c)
	a = m.M
	e = b6
	goto a
aq:
	cb = m.G10
	if aM != cb {
		goto b
	}
	cc = Fn10807(m, d, c)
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
func Fn10808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[400])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[401])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 93069
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21592
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+102398, b)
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
	Fn10645(m, a8+93059, 314, a8+2510)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 93069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21592
	cn = m.G15
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, I+102398, b+32)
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
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[397])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[402])))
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
	Fn10620(m, v)
	a = m.M
	Fn10620(m, w)
	a = m.M
	aZ = m.G1
	Fn10645(m, aZ+93059, x, aZ+2510)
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
	bh = Fn10745(m, l3, ae, b+56, b+72, l2, A, bg+93069)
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
	bc = Fn10745(m, l3, ae, b+56, b+72, l2, A, bb+93069)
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
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn10651(m, T)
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
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[394])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[394])))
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
	bA = m.G22
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G22
	if az != bB {
		goto W
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G23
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
	cl = m.G24
	g = cl
	goto e
y:
	ck = m.G23
	if -1 < aR {
		g = ck
		goto e
	}
	goto x
n:
	cj = m.G23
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
	E = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[403])))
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
	bX = m.G11
	if r != bX {
		goto ab
	}
	bY = m.G23
	if d == c {
		e = bY
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G11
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
	bW = m.G24
	e = bW
	goto a
V:
	bJ = m.G25
	if r != bJ {
		goto aa
	}
	bK = m.G23
	if d == c {
		e = bK
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G25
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
	bN = m.G23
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
	bD = m.G25
	if az != bD {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G23
	if base.F64_ge(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto c
	}
	e = bF
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ah
	}
	bG = m.G23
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
	bH = m.G23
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
	bI = m.G23
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bI
	goto a
ac:
	bQ = m.G22
	if aB != bQ {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = m.G23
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
	bM = m.G23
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
	bT = m.G23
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
	bU = m.G23
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		e = bU
		goto a
	}
	goto b
al:
	bV = m.G23
	if aJ == 0 {
		e = bV
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
z:
	ce = m.G24
	cf = m.G23
	if -1 < aK {
		goto am
	}
	aN = ce
an:
	e = aN
	goto a
ab:
	b2 = m.G10
	if r != b2 {
		goto ao
	}
	b3 = m.G23
	if d == c {
		e = b3
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G10
	if aL != b4 {
		goto ap
	}
	b5 = Fn10809(m, d, c)
	a = m.M
	e = b5
	goto a
ao:
	b8 = m.G26
	if r != b8 {
		goto b
	}
	b9 = m.G23
	if d == c {
		e = b9
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G26
	if aM != ca {
		goto aq
	}
	cb = Fn10811(m, d, c)
	a = m.M
	e = cb
	goto a
ap:
	b6 = m.G26
	if aL != b6 {
		goto b
	}
	b7 = Fn10810(m, d, c)
	a = m.M
	e = b7
	goto a
aq:
	cc = m.G10
	if aM != cc {
		goto b
	}
	cd = Fn10812(m, d, c)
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
func Fn11153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, ai, bt, y, aj, N, ak, O, al, P, bu, bv, Q, am, R int32
	var an, z, bw, bx, by, S, bz, bA, ao, T, U, ap, bB, aq, ar, V int32
	var p, q, bC, bD, bE, bF, as, W, X, j, bG, Y, k, bH, at, Z int32
	var au, aa, av, bI, l, c, d, bJ, aw, bK, ax, bL, bM, e, ay, az int32
	var aA, aB, bN, bO, bP, bQ, g, A, aC, bR, bS, s, t, aD, aE, ab int32
	var ac, aF, aG, n, h, B, C, ad, u, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, bT, bU, bV, r, aR, aS, aT, aU, v, bW, o, i, bX int32
	var aV, bY, bZ, b0, b1, b2, ae, aW, af, aX, b3, aY, ag, aZ, b4, b5 int32
	var ah, b6, D, a0, E, a1, a2, b7, a3, b8, a4, F, a5, a6, a7, a8 int32
	var b9, a9, ca, ba, cb, cc, bb, G, bc, bd, be, bf, bg, bh, bi, f int32
	var H, bj, bk, I, bl, bm, w, J, cd, ce, cf, K, bn, bo, L, bp int32
	var bq, br, x int32
	var cg int64
	_, _ = by, cf
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ai = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[404])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cg = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[405])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cg
	if l3 == 0 {
		goto w
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto w
	}
	aj = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto x
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21592
	bw = m.G15
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+102398, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto j
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	br = m.G1
	Fn10991(m, br+82604, 128, br+2375)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 82777
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2979
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21592
	cd = m.G15
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, J+102398, b+32)
	a = m.M
	goto d
I:
	w = p + 2
	goto b
J:
	w = p + 3
	goto b
g:
	W = *(*int32)(unsafe.Add(a, uint32(b)+76))
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bG = *(*int32)(unsafe.Add(a, uint32(j)+92))
	Y = bG
K:
	k = *(*int32)(unsafe.Add(a, uint32(Y)))
	if k == 0 {
		goto L
	}
	bH = m.G5
	if k != bH {
		goto M
	}
L:
	at = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if at != 0 {
		Y = at
		goto K
	}
	Z = 0
	l = Z
	c = Z
	d = Z
N:
	bJ = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[406])))
	bK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ax == 0 {
		goto O
	}
	bL = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, X, aw)
	a = m.M
	e = bL
P:
	if e == 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+52))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if aA == 0 {
		goto y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto y
	}
	bN = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	g = bN
z:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto Q
	}
	if 1073741823 < A {
		goto A
	}
	aC = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bS = m.G28
	if bR == bS {
		goto R
	}
	n = g
	h = 0
	B = -2147483648
	C = b + 60
k:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	u = Fn10989(m, n, C, B, ad)
	a = m.M
	if h == ad {
		goto l
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto l
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	if u == 0 {
		goto c
	}
	if c == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if l == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if d == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	bT = m.G5
	bU = m.G23
	bV = m.G24
	if u == bT {
		goto S
	}
	r = bU
T:
	aR = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aR {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aR + 1
U:
	aS = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aS {
		f = r
		goto a
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aT
	if aT != 0 {
		f = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	f = r
a:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
p:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		x = f
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		x = f
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		x = f
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = f
	goto f
C:
	ao = (2 - l2) & 3
	if ao == 0 {
		V = l2
		goto V
	}
	T = l2
	U = b + 72 + l2<<2
	ap = ao
W:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if bB == 0 {
		w = T
		goto b
	}
	aq = T + 1
	ar = ap + -1
	if ar != 0 {
		T = aq
		U = U + 4
		ap = ar
		goto W
	}
	V = aq
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 72 + V<<2
X:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC == 0 {
		w = p
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bD != 0 {
		goto Y
	}
	w = p + 1
	goto b
F:
	S = 0
	bz = m.G1
	bA = Fn11118(m, l3, aj, b+56, S, b+72, l2, y, bz+82777, S)
	a = m.M
	if bA < S {
		goto d
	}
	goto C
w:
	if l2 != 2 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = am + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto g
x:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bu = m.G1
	bv = Fn11118(m, l3, aj, b+56, P, b+72, l2, y, bu+82777, P)
	a = m.M
	if bv < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto C
G:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto x
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bE == 0 {
		goto I
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bF == 0 {
		goto J
	}
	as = p + 4
	if as != 2 {
		p = as
		q = q + 16
		goto X
	}
	goto g
M:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
ad:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	av = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = av + 1
ae:
	bI = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	l = k
	c = aa
	d = bI
	goto N
O:
	bM = m.Env.PyObject_GetAttr(m, X, aw)
	a = m.M
	e = bM
	goto P
c:
	v = *(*int32)(unsafe.Add(a, uint32(j)+88))
	bW = m.G31
	if v == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(v)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bW)))
	if o != i {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = 0
	E = v
ag:
	a1 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
q:
	b7 = m.G24
	a3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < a3 {
		goto ah
	}
	b8 = m.G24
	*(*int32)(unsafe.Add(a, uint32(b8))) = a3 + 1
ah:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)+92))
	F = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = l
	if F == 0 {
		goto r
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a5 {
		goto r
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a6
	if a6 != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	b9 = m.G24
	if d == 0 {
		f = b9
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = m.G24
	if 1073741823 < a9 {
		f = ca
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	cb = m.G24
	if ba != 0 {
		f = cb
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cc = m.G24
	f = cc
	goto a
y:
	if az == 0 {
		goto ai
	}
	bO = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bO != 0 {
		bP = Fn11144(m, e, W)
		a = m.M
		g = bP
		goto z
	}
ai:
	bQ = Fn11145(m, e, W)
	a = m.M
	g = bQ
	goto z
Q:
	if 1073741823 < A {
		goto c
	}
	aU = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
R:
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	t = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aD + 1
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aE + 1
ak:
	ab = 1
	ac = b + 56
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		n = s
		h = t
		B = ab
		C = ac
		goto k
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		n = s
		h = t
		B = ab
		C = ac
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = s
	h = t
	B = ab
	C = ac
	goto k
S:
	r = bV
	goto T
h:
	bb = *(*int32)(unsafe.Add(a, uint32(j)+92))
	G = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(bb))) = l
	if G == 0 {
		goto t
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
t:
	if c == 0 {
		goto u
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < be {
		goto u
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bf
	if bf != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if d == 0 {
		goto v
	}
	bg = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bg {
		goto v
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bh
	if bh != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bi = m.G1
	Fn10991(m, bi+82604, 130, bi+2375)
	a = m.M
	f = 0
	goto a
af:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if aV&67108864 == 0 {
		goto al
	}
	bY = Fn11127(m, o, i)
	a = m.M
	ah = bY
D:
	if ah == 0 {
		goto h
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(j)+88))
	D = b6
E:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = a0
	if D == a0 {
		goto q
	}
	E = D
	goto ag
al:
	bZ = *(*int32)(unsafe.Add(a, uint32(o)+4))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+84))
	if -1 < b0 {
		goto i
	}
	if -1 < aV {
		goto i
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(o)+84))
	if b1&1073741824 == 0 {
		goto i
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if b2&64 == 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(o)+172))
	if ae == 0 {
		goto am
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if aW < 1 {
		goto h
	}
	af = ae + 16
	aX = aW
an:
	b3 = *(*int32)(unsafe.Add(a, uint32(af)))
	if b3 == i {
		D = v
		goto E
	}
	aY = aX + -1
	if aY == 0 {
		goto h
	}
	af = af + 4
	aX = aY
	goto an
i:
	b5 = m.Env.PyErr_GivenExceptionMatches(m, o, i)
	a = m.M
	ah = b5
	goto D
am:
	ag = o
ao:
	if ag == 0 {
		goto ap
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(ag)+128))
	if aZ != i {
		ag = aZ
		goto ao
	}
	D = v
	goto E
ap:
	b4 = m.G20
	ah = base.B2i32(i == b4)
	goto D
}
