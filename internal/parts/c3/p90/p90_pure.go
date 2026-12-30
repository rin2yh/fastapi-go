//go:build !arm64 && !amd64

package p90

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p89"
	"unsafe"
)

func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b)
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
	Fn363(m, bm+80823, 210, bm+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 18628
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+88888, b+32)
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
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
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
	Fn363(m, bd+80823, r, bd+1587)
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
	bv = Fn574(m, l3, V, b+64, b+56, l2, A, bu+81547)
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
	bq = Fn574(m, l3, V, b+64, b+56, l2, A, bp+81547)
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
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ah, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	r = 212
	goto a
v:
	ai = Fn366(m, Q)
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
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[5])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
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
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[9])))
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
func Fn602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cz = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cz
	cA = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cA
	cB = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cB
	cC = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[13])))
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
	bo = Fn574(m, l3, l1+l2<<2, b+32, b+64, Z, C, bn+9862)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bo < Z {
		goto A
	}
	if f != 0 {
		D = f
		goto B
	}
	bp = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto C
	}
	bq = m.G12
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
C:
	ab = m.G12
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
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[14])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, O)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[4])))
	b4 = m.Env.PyDict_SetItem(m, c, b3, N)
	a = m.M
	if b4 < 0 {
		goto b
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[6])))
	b7 = m.Env.PyDict_SetItem(m, c, b6, Q)
	a = m.M
	if b7 < 0 {
		goto b
	}
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[5])))
	ca = m.Env.PyDict_SetItem(m, c, b9, R)
	a = m.M
	if ca < 0 {
		goto b
	}
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[7])))
	cd = m.Env.PyDict_SetItem(m, c, cc, S)
	a = m.M
	if cd < 0 {
		goto b
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[8])))
	cg = m.Env.PyDict_SetItem(m, c, cf, T)
	a = m.M
	if cg < 0 {
		goto b
	}
	ch = m.G1
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[15])))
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
	Fn363(m, aS+9844, 317, aS+1587)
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
	bY = m.G12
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
	Fn363(m, aO+9844, 306, aO+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 9862
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, n+88888, b)
	a = m.M
	goto a
s:
	if l2 != 0 {
		goto t
	}
	bD = m.G12
	au = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < au {
		goto S
	}
	bE = m.G12
	*(*int32)(unsafe.Add(a, uint32(bE))) = au + 1
S:
	bF = m.G12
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
	ck = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[2])))
	U = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[16])))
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
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cp
	aY = b + 32 | 4
	cq = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[18])))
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
	Fn363(m, a5+9844, 318, a5+1587)
	a = m.M
	u = 0
	goto ad
Y:
	aV = m.Env.PyErr_Occurred(m)
	a = m.M
	if aV == 0 {
		goto ae
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, aV, cn)
	a = m.M
	if co == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aW = Fn366(m, U)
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
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bp, d, bq, i, n, W, br, bs, bt, X, bu, bv, Y, Z, B, bw int32
	var aa, b, G, ab, k, bx, by, ac, bz, H, ad, I, ae, J, af, K int32
	var ag, ah, bA, bB, bC, ai, aj, ak, al, am, c, an, ao, bD, bE, ap int32
	var aq, C, ar, bF, as, L, at, au, t, bG, bH, bI, bJ, N, av, aw int32
	var bK, bL, bM, D, ax, O, ay, az, P, aA, u, v, aB, aC, e, aD int32
	var aE, bN, Q, j, w, aF, bO, bP, aG, aH, aI, aJ, aK, x, y, E int32
	var aL, aM, F, aN, aO, bQ, R, aP, bR, bS, bT, aQ, aR, S, bU, T int32
	var bV, aS, z, bW, o, aT, aU, aV, bX, aW, aX, aY, aZ, bY, a0, bZ int32
	var a1, b0, a2, b1, b2, b3, b4, b5, b6, b7, a3, a4, a5, a6, a7, b8 int32
	var a8, a9, b9, ca, cb, U, ba, bb, f, g, h, bc, p, A, q, r int32
	var s, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, V, cc, bn, l, bo int32
	_, _, _, _, _, _ = bt, bJ, bM, bT, b7, cb
	bp = m.G0
	d = bp - 96
	m.G0 = d
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bq != 0 {
		bo = 0
		goto B
	}
	if l2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if n != 0 {
		goto C
	}
	W = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = W + 82728
	br = m.G42
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, W+6390, d)
	a = m.M
b:
	V = 0
	cc = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cc == V {
		l = V
		goto c
	}
	bn = m.G1
	Fn586(m)
	a = m.M
	Fn363(m, bn+22065, 623, bn+1587)
	a = m.M
	l = V
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn382(m, l0)
	a = m.M
	bo = l
B:
	m.G0 = d + 96
	return bo
C:
	X = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bu = m.G20
	if X == bu {
		goto D
	}
	bv = m.G21
	if X != bv {
		goto E
	}
D:
	Y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Y {
		Z = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Y + 1
	Z = 0
F:
	b = n
	G = Z
	ab = 0
G:
	k = ab
H:
	if G != 0 {
		goto I
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+4))
	by = m.G20
	ac = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bx != by {
		goto J
	}
	if ac <= k {
		goto d
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bz+k<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad < 1073741824 {
		J = H
		af = ad
		goto l
	}
	K = H
m:
	c = K
	an = k + 1
K:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G21
	if ao == bD {
		goto L
	}
	bE = m.G20
	if ao != bE {
		goto M
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ap != 2 {
		t = ap
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = *(*int32)(unsafe.Add(a, uint32(aq)))
	ar = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ar {
		as = aq
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ar + 1
	bF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	as = bF
N:
	L = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if at <= 1073741823 {
		az = C
		P = L
		aA = at
		goto o
	}
	u = C
	v = L
p:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		x = u
		y = v
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC == 0 {
		aI = c
		aJ = u
		aK = v
		goto q
	}
	x = u
	y = v
e:
	E = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = x
	if E == 0 {
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aL {
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aM
	if aM != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
f:
	F = *(*int32)(unsafe.Add(a, uint32(i)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = y
	if F == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
g:
	bQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	R = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if R != 0 {
		goto O
	}
	aP = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aP + 3495
	bR = m.G19
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, aP+48262, d+16)
	a = m.M
	aQ = 0
	f = aQ
	g = b
	h = aQ
a:
	bc = 0
	p = f
	A = g
	q = h
	r = bc
	s = bc
r:
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto s
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
s:
	if p == 0 {
		goto h
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		goto h
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
h:
	if q == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	if r == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if s == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto b
t:
	bb = 0
	f = bb
	g = ba
	h = bb
	goto a
E:
	B = m.Env.PyObject_GetIter(m, n)
	a = m.M
	if B == 0 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(bw)+112))
	if aa == 0 {
		ba = B
		goto t
	}
	b = B
	G = aa
	ab = -1
	goto G
k:
	f = U
	g = b
	h = 0
	goto a
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto v
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	a7 = 0
	b8 = Fn373(m)
	a = m.M
	if b8 != 0 {
		f = a7
		g = b
		h = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = a4
	a8 = m.G1
	if j != 0 {
		goto P
	}
	a9 = 18628
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = a8 + a9
	b9 = m.G38
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, a8+37992, d+80)
	a = m.M
	f = a7
	g = b
	h = j
	goto a
w:
	b3 = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = b3
	b4 = m.G1
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, b4+52105, d+32)
	a = m.M
	a3 = 0
	f = a3
	g = b
	h = a3
	goto a
R:
	bY = m.G11
	a0 = *(*int32)(unsafe.Add(a, uint32(bY)))
	if 1073741823 < a0 {
		goto S
	}
	bZ = m.G11
	*(*int32)(unsafe.Add(a, uint32(bZ))) = a0 + 1
S:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)))
	b0 = m.G11
	if 1073741823 < a1 {
		l = b0
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a2
	b1 = m.G11
	if a2 != 0 {
		l = b1
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b2 = m.G11
	l = b2
	goto c
d:
	ai = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ai {
		goto x
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj
	if aj != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
x:
	ak = m.G12
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < al {
		l = ak
		goto c
	}
	am = m.G12
	*(*int32)(unsafe.Add(a, uint32(am))) = al + 1
	l = am
	goto c
I:
	ag = m.T0[G].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ag != 0 {
		c = ag
		an = k
		goto K
	}
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto d
	}
	bA = m.G37
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = Fn393(m, ah, bB)
	a = m.M
	if bC == 0 {
		ba = b
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
	K = J
	goto m
J:
	if ac <= k {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+16+k<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		K = I
		goto m
	}
	J = I
	af = ae
	goto l
q:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	x = aJ
	y = aK
	goto e
M:
	e = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if e == 0 {
		U = c
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(bN)+112))
	j = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j != 0 {
		goto T
	}
	a4 = 0
	goto u
o:
	*(*int32)(unsafe.Add(a, uint32(P))) = aA + 1
	u = az
	v = P
	goto p
U:
	D = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ax {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ax + 1
V:
	O = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741824 <= ay {
		u = D
		v = O
		goto p
	}
	az = D
	P = O
	aA = ay
	goto o
n:
	if t < 3 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 2
	bG = m.G1
	bH = m.G38
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+88972, d+48)
	a = m.M
	f = c
	g = b
	h = 0
	goto a
L:
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au == 2 {
		goto U
	}
	t = au
	goto n
W:
	N = 0
	if t < N {
		f = c
		g = b
		h = N
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = t
	av = m.G1
	if t == 1 {
		goto X
	}
	aw = 18628
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = av + aw
	bK = m.G38
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, av+37992, d+64)
	a = m.M
	f = c
	g = b
	h = N
	goto a
X:
	aw = 89434
	goto Y
T:
	w = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if w == 0 {
		a4 = 1
		goto u
	}
	aF = 0
	bO = m.T0[Q].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	bP = Fn636(m, bO)
	a = m.M
	if bP < aF {
		p = aF
		A = b
		q = j
		r = w
		s = e
		goto r
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aG {
		x = j
		y = w
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aH
	if aH != 0 {
		x = j
		y = w
		goto e
	}
	aI = e
	aJ = j
	aK = w
	goto q
O:
	aR = *(*int32)(unsafe.Add(a, uint32(R)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aR)+56))
	if S == 0 {
		goto w
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if bU == 0 {
		goto w
	}
	T = 0
	bV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aS = m.G5
	z = m.Env.PySlice_New(m, bV, aS, aS)
	a = m.M
	if z == T {
		U = T
		goto k
	}
	bW = *(*int32)(unsafe.Add(a, uint32(S)+4))
	o = m.T0[bW].(func(*base.Module, int32, int32) int32)(m, R, z)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	if o == 0 {
		U = T
		goto k
	}
	aV = 0
	bX = *(*int32)(unsafe.Add(a, uint32(i)+20))
	aW = m.Env.PySequence_Contains(m, o, bX)
	a = m.M
	if !(aV <= aW) {
		aX = 0
		p = o
		A = b
		q = aX
		r = aX
		s = aV
		goto r
	}
	aY = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if aW != 1 {
		k = an
		goto H
	}
	goto R
P:
	a9 = 89434
	goto Q
}
func Fn645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b7 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+88888, b)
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
	Fn363(m, bm+81321, 684, bm+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 81547
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 18628
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, F+88888, b+32)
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
	bC = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[2])))
	Q = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[3])))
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
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[4])))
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
	Fn363(m, bd+81321, r, bd+1587)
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
	bv = Fn574(m, l3, V, b+64, b+56, l2, A, bu+81547)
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
	bq = Fn574(m, l3, V, b+64, b+56, l2, A, bp+81547)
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
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ah, bF)
	a = m.M
	if bG != 0 {
		goto Y
	}
	r = 686
	goto a
v:
	ai = Fn366(m, Q)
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
	al = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[5])))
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
	an = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[6])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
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
	ar = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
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
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[9])))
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
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ck = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cl
	cm = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cm
	cn = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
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
	bk = Fn574(m, l3, l1+l2<<2, b+32, b+64, W, C, bj+36858)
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
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[4])))
	bM = m.Env.PyDict_SetItem(m, c, bL, K)
	a = m.M
	if bM < 0 {
		goto b
	}
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[6])))
	bP = m.Env.PyDict_SetItem(m, c, bO, J)
	a = m.M
	if bP < 0 {
		goto b
	}
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[5])))
	bS = m.Env.PyDict_SetItem(m, c, bR, N)
	a = m.M
	if bS < 0 {
		goto b
	}
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[7])))
	bV = m.Env.PyDict_SetItem(m, c, bU, O)
	a = m.M
	if bV < 0 {
		goto b
	}
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[23])))
	bY = m.Env.PyDict_SetItem(m, c, bX, P)
	a = m.M
	if bY < 0 {
		goto b
	}
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[24])))
	b1 = m.Env.PyDict_SetItem(m, c, b0, Q)
	a = m.M
	if b1 < 0 {
		goto b
	}
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[8])))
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
	Fn363(m, aO+36840, 755, aO+1587)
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
	Fn363(m, aL+36840, 743, aL+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 36858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, n+88888, b)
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
	b5 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[2])))
	R = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[25])))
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
	ca = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ca
	aU = b + 32 | 4
	cb = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[18])))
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
	Fn363(m, a1+36840, 757, a1+1587)
	a = m.M
	u = 0
	goto ae
Z:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto af
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aR, b8)
	a = m.M
	if b9 == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aS = Fn366(m, R)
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
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a3 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[28])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 18628
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, x+88888, b)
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
	Fn363(m, a1+76450, 869, a1+1587)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 76573
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 18628
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, B+88888, b+32)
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
	ag = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[29])))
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
	Fn363(m, aS+76450, 870, aS+1587)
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
	ba = Fn574(m, l3, W, b+56, b+72, l2, w, a9+76573)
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
	a5 = Fn574(m, l3, W, b+56, b+72, l2, w, a4+76573)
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
	al = m.G12
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < am {
		f = al
		goto d
	}
	an = m.G12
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
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[30])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[30])))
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
	bo = m.G27
	if o != bo {
		goto S
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bp = m.G27
	if av != bp {
		goto T
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bq = m.G11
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
	b0 = m.G12
	l = b0
	goto m
o:
	bZ = m.G11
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
	bE = m.G10
	if o != bE {
		goto W
	}
	bF = m.G11
	if d == c {
		e = bF
		goto a
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bH = m.G10
	if bG != bH {
		goto c
	}
	bI = m.G12
	bJ = m.G11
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
	bD = m.G12
	e = bD
	goto a
S:
	bu = m.G26
	if o != bu {
		goto V
	}
	bv = m.G11
	if d == c {
		e = bv
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bw = m.G26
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
	bx = m.G11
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
	br = m.G26
	if av != br {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(N) {
		goto ad
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bt = m.G11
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
	bA = m.G27
	if ax != bA {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(T) {
		goto af
	}
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = m.G11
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
	bL = m.G32
	if o != bL {
		goto ah
	}
	bM = m.G11
	if d == c {
		e = bM
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G32
	if aG != bN {
		goto ai
	}
	bO = Fn673(m, d, c)
	a = m.M
	e = bO
	goto a
X:
	aF = bJ
	goto Y
ah:
	bR = m.G41
	if o != bR {
		goto c
	}
	bS = m.G11
	if d == c {
		e = bS
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bT = m.G41
	if aH != bT {
		goto aj
	}
	bU = Fn675(m, d, c)
	a = m.M
	e = bU
	goto a
ai:
	bP = m.G41
	if aG != bP {
		goto c
	}
	bQ = Fn674(m, d, c)
	a = m.M
	e = bQ
	goto a
aj:
	bV = m.G32
	if aH != bV {
		goto c
	}
	bW = Fn676(m, d, c)
	a = m.M
	e = bW
	goto a
}
func Fn1986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56174
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+88888, b)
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
	Fn1783(m, aP+56148, 3483, aP+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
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
	cb = m.G28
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
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[38])))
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
	bv = Fn1888(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+56174, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56174
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+88888, b+32)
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
	Fn1783(m, be+56148, 3511, be+2303)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn1799(m, X)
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
func Fn1988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[42])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 56415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+88888, b)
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
	Fn1783(m, aP+56389, 3615, aP+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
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
	cb = m.G28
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
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[44])))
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
	bv = Fn1888(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+56415, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 56415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+88888, b+32)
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
	Fn1783(m, be+56389, 3643, be+2303)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn1799(m, X)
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
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cs = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = cs
	ct = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ct
	cu = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = cu
	cv = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cw
	cx = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 56247
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, v+88888, b)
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
	Fn1783(m, bm+56221, 3845, bm+2303)
	a = m.M
	bn = 0
u:
	m.G0 = b + 176
	return bn
k:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 56247
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 18628
	cp = m.G13
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	cr = m.Env.PyErr_Format(m, cq, G+88888, b+32)
	a = m.M
	goto c
b:
	aQ = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ch = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[35])))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[36])))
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
	cn = m.G28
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
	co = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = co
	g = *(*int32)(unsafe.Add(a, uint32(a0)+uint32(_consts[52])))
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
	bq = Fn1888(m, l3, l1+l2<<2, b+112, L, b+64, l2, I, bp+56247, L)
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
	Fn1783(m, bd+56221, 3886, bd+2303)
	a = m.M
	be = 0
	goto A
v:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto am
	}
	cj = m.G15
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	cl = m.Env.PyErr_GivenExceptionMatches(m, aS, ck)
	a = m.M
	if cl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aT = Fn1799(m, W)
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
func Fn1999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cd = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = cd
	ce = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ce
	cf = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cf
	cg = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 62184
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 89434
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, p+88888, b)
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
	Fn1783(m, aP+62158, 4320, aP+2303)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
k:
	aR = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	b5 = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[35])))
	X = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[36])))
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
	cb = m.G28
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
	cc = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cc
	g = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[58])))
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
	bv = Fn1888(m, l3, l1+l2<<2, b+96, F, b+64, l2, D, bu+62184, F)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 62184
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 89434
	bJ = m.G13
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, n+88888, b+32)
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
	Fn1783(m, be+62158, 4359, be+2303)
	a = m.M
	j = 0
	goto I
D:
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto af
	}
	b7 = m.G15
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_GivenExceptionMatches(m, aT, b8)
	a = m.M
	if b9 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aU = Fn1799(m, X)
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
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 61262
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, s+88888, b)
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
	Fn1783(m, br+61236, 4382, br+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 61262
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 18628
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+88888, b+32)
	a = m.M
	goto e
d:
	aA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[36])))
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
	b3 = m.G28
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	f = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[64])))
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
	bu = Fn1888(m, l3, l1+l2<<2, b+96, R, b+64, l2, O, bt+61262, R)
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
	Fn1783(m, aX+61236, 4424, aX+2303)
	a = m.M
	j = 0
	goto K
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto af
	}
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aC, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aD = Fn1799(m, X)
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
func Fn2001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b8 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b9
	ca = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 60415
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 18628
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, s+88888, b)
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
	Fn1783(m, br+60389, 4447, br+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 60415
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 18628
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, F+88888, b+32)
	a = m.M
	goto e
d:
	aA = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bX = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[35])))
	X = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[36])))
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
	b3 = m.G28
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
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b4
	f = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[70])))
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
	bu = Fn1888(m, l3, l1+l2<<2, b+96, R, b+64, l2, O, bt+60415, R)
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
	Fn1783(m, aX+60389, 4481, aX+2303)
	a = m.M
	j = 0
	goto K
F:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto af
	}
	bZ = m.G15
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aC, b0)
	a = m.M
	if b1 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aD = Fn1799(m, X)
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
func Fn2478(m *base.Module, l0 int32, l1 int32) int32 {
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[71])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = R + 27018
	by = m.G19
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, R+48262, b)
	a = m.M
	c = 2012
a:
	bh = m.G1
	Fn2215(m, bh+55461, c, bh+741)
	a = m.M
	K = 0
f:
	m.G0 = b + 176
	return K
B:
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if L == 0 {
		N = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+144)) = N + 38282
		bm = m.G19
		bn = *(*int32)(unsafe.Add(a, uint32(bm)))
		bo = m.Env.PyErr_Format(m, bn, N+48262, b+144)
		a = m.M
		c = 2010
		goto a
	}
	bp = m.G5
	if L == bp {
		bq = m.G50
		br = *(*int32)(unsafe.Add(a, uint32(bq)))
		O = 0
		Fn2252(m, br, O, O)
		a = m.M
		c = 2010
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if D == 0 {
		P = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+160)) = P + 27018
		bs = m.G19
		bt = *(*int32)(unsafe.Add(a, uint32(bs)))
		bu = m.Env.PyErr_Format(m, bt, P+48262, b+160)
		a = m.M
		c = 2011
		goto a
	}
	bv = m.G5
	if D != bv {
		i = D
		goto C
	}
	bw = m.G50
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	Q = 0
	Fn2252(m, bx, Q, Q)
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
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[72])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Y + 51005
	bE = m.G19
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, Y+48262, b+80)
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
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[71])))
	if cd == 0 {
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if g != 0 {
		goto H
	}
	aE = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE + 38282
	ce = m.G19
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aE+48262, b+128)
	a = m.M
	c = 2015
	goto a
F:
	n = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if n != 0 {
		goto I
	}
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aa + 56380
	bL = m.G19
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, aa+48262, b+16)
	a = m.M
	c = 2018
	goto a
G:
	bH = m.G11
	if l == bH {
		goto q
	}
	bI = m.G12
	if l == bI {
		goto q
	}
	bJ = m.G5
	if l != bJ {
		goto J
	}
q:
	bK = m.G11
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
	bO = m.G11
	if n == bO {
		goto r
	}
	bP = m.G12
	if n == bP {
		goto r
	}
	bQ = m.G5
	if n != bQ {
		goto K
	}
r:
	bR = m.G11
	ac = base.B2i32(n == bR)
L:
	if ac == 0 {
		goto b
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[71])))
	if bT == 0 {
		goto s
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if f != 0 {
		goto M
	}
	ad = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad + 38282
	bU = m.G19
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, ad+48262, b+64)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = am + 56380
	b1 = m.G19
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, am+48262, b+32)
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
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[73])))
	o = Fn2197(m, bY)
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
	bZ = m.G50
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	al = 0
	Fn2252(m, b0, al, al)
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
	b7 = m.G28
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
	w = Fn2205(m, s, as, at, au)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aB + 38282
	b9 = m.G19
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, aB+48262, b+48)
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
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aN + 51005
	cl = m.G19
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, aN+48262, b+96)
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
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[74])))
	q = Fn2197(m, ci)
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
	cj = m.G50
	ck = *(*int32)(unsafe.Add(a, uint32(cj)))
	aM = 0
	Fn2252(m, ck, aM, aM)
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
		*(*int32)(unsafe.Add(a, uint32(b)+112)) = aP + 38282
		cq = m.G19
		cr = *(*int32)(unsafe.Add(a, uint32(cq)))
		cs = m.Env.PyErr_Format(m, cr, aP+48262, b+112)
		a = m.M
		j = h
		k = 2016
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(h)+4))
	cu = m.G28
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
	y = Fn2205(m, t, aU, aV, aW)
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
func Fn3995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[75])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 29028
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 89434
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, A+88888, b)
	a = m.M
a:
	bg = m.G1
	Fn3895(m, bg+29014, 281, bg+820)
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
	Fn3895(m, a9+29014, 287, a9+820)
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
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[78])))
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
	Fn3895(m, a5+29014, O, a5+820)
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
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, Y, bu)
	a = m.M
	if bv == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	Z = Fn3919(m, J)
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
	bo = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[76])))
	J = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[77])))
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
	bk = Fn3974(m, l3, l1+l2<<2, b+64, b+60, l2, H, bj+29028)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 29028
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 89434
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+88888, b+32)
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
	Fn3895(m, a8+29014, E, a8+820)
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
	bz = m.G28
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
	i = Fn3901(m, u, ai, aj)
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
	ar = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[80])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[81])))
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
	k = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[82])))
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
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[83])))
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
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[85])))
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
		Fn3895(m, aT+29014, 289, aT+820)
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
func Fn4401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn4298(m, by+47191, 104, by+1355)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 47224
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 18628
	cc = m.G13
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	ce = m.Env.PyErr_Format(m, cd, F+88888, b+32)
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
	bA = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bA
	cf = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[87])))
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
	bC = Fn4385(m, l3, l1+l2<<2, b+64, e, b+56, ae, I, bB+47224, 1)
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
	am = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[88])))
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
	Fn4298(m, bf+47191, k, bf+1355)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 47224
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, B+88888, b)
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
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	aq = 106
	bS = m.G6
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	v = Fn4294(m, bT, b+68, -2147483647, S)
	a = m.M
	if v == S {
		k = aq
		goto a
	}
	ar = 0
	Fn4329(m, v, ar, ar)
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
	av = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[90])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[91])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[92])))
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
	b0 = m.G15
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aA, b1)
	a = m.M
	if b2 == 0 {
		goto w
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ak:
	aB = Fn4300(m, T)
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
	b5 = m.Env.Py_EnterRecursiveCall(m, b4+9520)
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
	b8 = m.G16
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	m.Env.PyErr_SetString(m, b9, b7+36487)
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
	ca = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+uint32(_consts[94])))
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
func Fn4980(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = br
	co = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = co
	cp = *(*int64)(unsafe.Add(a, uint32(I)+uint32(_consts[97])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 18628
	bE = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto E
	}
	as = n + 4318
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = as
	if l2 < 2 {
		goto G
	}
	at = 4
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, n+88888, b)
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
	Fn4941(m, bo+65837, 8, bo+1282)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 68419
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 5029
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 18628
	cl = m.G13
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = m.Env.PyErr_Format(m, cm, D+88888, b+32)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[101])))
	X = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[102])))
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
	az = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[103])))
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
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[104])))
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
	bY = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[106])))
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
	aN = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[98])))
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
	Fn4941(m, a4+65837, j, a4+1282)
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
	bt = Fn4981(m, l3, l1+l2<<2, b+64, b+96, l2, J, bs+68419)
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
	as = n + 5029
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
	bL = m.G15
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
	ay = Fn4982(m, X)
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
	aQ = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[99])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[100])))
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
func Fn5149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cm = *(*int64)(unsafe.Add(a, uint32(bi)+uint32(_consts[107])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 55619
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 89434
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+88888, b)
	a = m.M
c:
	bg = m.G1
	Fn5010(m, bg+55520, 197, bg+1176)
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[109])))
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
	p = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[110])))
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
	ag = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[111])))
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
	Fn5010(m, bb+55520, n, bb+1176)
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
	R = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[108])))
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
	bk = Fn5114(m, l3, l1+l2<<2, b+56, b+52, l2, G, bj+55619)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 55619
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 89434
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, w+88888, b+32)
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
	at = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[112])))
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
	bH = m.G11
	if h == bH {
		goto u
	}
	bI = m.G12
	if h == bI {
		goto u
	}
	bJ = m.G5
	if h != bJ {
		goto Q
	}
u:
	bK = m.G11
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
	Fn5010(m, ac+55520, 198, ac+1176)
	a = m.M
	r = 0
	goto k
F:
	J = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bA = m.G27
	if J == bA {
		goto g
	}
	bB = m.G26
	if J != bB {
		goto S
	}
	if e == p {
		goto d
	}
	goto g
S:
	bC = m.G32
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
	ai = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[112])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[113])))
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
	av = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[114])))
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
	az = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[111])))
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
	cb = m.G20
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
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[115])))
	aO = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[108])))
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
	Fn5010(m, a1+55520, a0, a1+1176)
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
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[116])))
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
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[115])))
	aU = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[111])))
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
func Fn6532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cf = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[117])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 46120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 89434
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, H+88888, b)
	a = m.M
b:
	al = m.G1
	Fn6328(m, al+46102, 47, al+2057)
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
	Fn6328(m, bg+46102, e, bg+2057)
	a = m.M
	o = 0
	q = d
	goto c
m:
	am = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[120])))
	P = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[121])))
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
	bE = m.G28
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
	h = Fn6326(m, w, au, av, aw)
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
	bF = m.G11
	if h == bF {
		goto p
	}
	bG = m.G12
	if h == bG {
		goto p
	}
	bH = m.G5
	if h != bH {
		goto H
	}
p:
	bI = m.G11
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
	bZ = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[123])))
	b0 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[124])))
	b1 = m.Env.PyDict_SetItem(m, g, bZ, b0)
	a = m.M
	if b1 < 0 {
		goto d
	}
	a6 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[125])))
	b3 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[126])))
	b4 = m.Env.PyDict_SetItem(m, g, b2, b3)
	a = m.M
	if b4 < 0 {
		goto d
	}
	a7 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[127])))
	b6 = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[128])))
	b7 = m.Env.PyDict_SetItem(m, g, b5, b6)
	a = m.M
	if b7 < 0 {
		goto d
	}
	a8 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[129])))
	b9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[130])))
	ca = m.Env.PyDict_SetItem(m, g, b8, b9)
	a = m.M
	if ca < 0 {
		goto d
	}
	A = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[131])))
	cc = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	cd = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[120])))
	ce = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[133])))
	k = Fn6322(m, A+694576, 8, cb, c, cc, cd, ce)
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
	G = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[118])))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[119])))
	if ab < 1 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if bs != 12 {
		goto s
	}
	ac = m.G1
	ad = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[119]))) = ad
	u = *(*int32)(unsafe.Add(a, uint32(ac+806180+ad<<2)+2468))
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
	bo = Fn6525(m, l3, l1+l2<<2, b+64, O, b+60, l2, L, bn+46120, O)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 46120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 89434
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+88888, b+32)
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
	bA = m.G15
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
	ap = Fn6335(m, P)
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
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[120])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[122])))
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
	aK = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[134])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[120])))
	T = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[135])))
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
	bY = m.G28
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
	aY = Fn6326(m, z, aV, aW, aX)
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
	bL = m.G15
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
	aJ = Fn6335(m, S)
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
	bU = m.G15
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aP, bV)
	a = m.M
	if bW == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aQ = Fn6335(m, T)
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
func Fn7315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	cb = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = cb
	cc = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[137])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 56107
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 18628
	a7 = m.G13
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, w+88888, b+16)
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
	Fn7211(m, a3+56090, 284, a3+2436)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = y + 56107
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = y + 18628
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, y+88888, b+48)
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
	bb = Fn7273(m, l3, U, b+80, J, b+96, l2, v, ba+56107, J)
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
	a6 = Fn7273(m, l3, U, b+80, F, b+96, l2, v, a5+56107, F)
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
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[138])))
	if c == af {
		goto o
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bk = m.G10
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
	ao = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[139])))
	if c == ao {
		goto p
	}
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G10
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
	aw = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[140])))
	if c == aw {
		goto q
	}
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G10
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
	k = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[141])))
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aE + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = c
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[142])))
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
	b0 = m.G10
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
	b2 = m.G38
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	s = Fn7206(m, b3, b+84, -2147483647)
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
	Fn7286(m, s)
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
	Fn7211(m, aQ+56090, e, aQ+2436)
	a = m.M
	f = 0
	goto b
o:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G10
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
	al = Fn7311(m, bu)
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
	au = Fn7311(m, bJ)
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
	aC = Fn7311(m, bW)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = aM + 18771
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b4
	b5 = m.G13
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, aM+18399, b)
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
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bq = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bq
	cd = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[144])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 7886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 18628
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+88888, b)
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
	Fn7766(m, bo+7865, 157, bo+1722)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 7886
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 18628
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, E+88888, b+32)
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
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[145])))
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
	Fn7766(m, bf+7865, r, bf+1722)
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
	bx = Fn7840(m, l3, ae, b+56, N, b+72, l2, u, bw+7886, N)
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
	bs = Fn7840(m, l3, ae, b+56, J, b+72, l2, u, br+7886, J)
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
	bH = m.G11
	bI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if q != bH {
		goto W
	}
	bJ = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[146])))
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
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[147])))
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
	bT = m.G20
	if aJ == bT {
		goto ab
	}
	bU = m.G21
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
	bX = m.G20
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
	b2 = m.G11
	if c == b2 {
		goto z
	}
	b3 = m.G12
	if c == b3 {
		goto z
	}
	b4 = m.G5
	if c != b4 {
		goto ag
	}
z:
	b5 = m.G11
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
	aB = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[148])))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[147])))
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
	Fn7766(m, bd+7865, 176, bd+1722)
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
	bZ = m.G37
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = Fn7786(m, aT, b0)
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
func Fn8521(m *base.Module) int32 {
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
	cn = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	*(*int64)(unsafe.Add(a, uint32(b))) = cn
	z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150]))) = z
	if z == 0 {
		goto a
	}
	A = m.G1
	co = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b))) = co
	B = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[152]))) = B
	if B == 0 {
		goto a
	}
	C = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	D = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[154]))) = D
	if D == 0 {
		goto a
	}
	f = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = E
	if E == 0 {
		goto a
	}
	g = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bb
	F = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159]))) = F
	if F == 0 {
		goto a
	}
	h = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bd
	G = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161]))) = G
	if G == 0 {
		goto a
	}
	i = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	H = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[163]))) = H
	if H == 0 {
		goto a
	}
	j = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[166]))) = I
	if I == 0 {
		goto a
	}
	J = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[167])))
	K = m.G5
	L = m.Env.PySlice_New(m, K, bi, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[168]))) = L
	if L == 0 {
		goto a
	}
	k = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bk
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170]))) = N
	if N == 0 {
		goto a
	}
	l = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bl
	bm = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bm
	O = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[171]))) = O
	if O == 0 {
		goto a
	}
	P = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[169])))
	Q = m.G5
	R = m.Env.PySlice_New(m, Q, bn, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[172]))) = R
	if R == 0 {
		goto a
	}
	n = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	bp = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[173])))
	bq = m.G5
	S = m.Env.PySlice_New(m, bo, bp, bq)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[174]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[169])))
	U = m.G5
	V = m.Env.PySlice_New(m, br, U, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[175]))) = V
	if V == 0 {
		goto a
	}
	W = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167])))
	X = m.G5
	Y = m.Env.PySlice_New(m, bs, X, X)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[176]))) = Y
	if Y == 0 {
		goto a
	}
	c = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bx
	Z = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))) = Z
	if Z == 0 {
		goto a
	}
	o = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = by
	bz = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bz
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183]))) = aa
	if aa == 0 {
		goto a
	}
	p = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	ab = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[186]))) = ab
	if ab == 0 {
		goto a
	}
	ac = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC
	ad = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[188]))) = ad
	if ad == 0 {
		goto a
	}
	q = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bE
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191]))) = ae
	if ae == 0 {
		goto a
	}
	r = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[190])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bG
	af = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[192]))) = af
	if af == 0 {
		goto a
	}
	s = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bI
	ag = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[195]))) = ag
	if ag == 0 {
		goto a
	}
	ah = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[173])))
	ai = m.G5
	aj = m.Env.PySlice_New(m, bJ, ai, ai)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[196]))) = aj
	if aj == 0 {
		goto a
	}
	ak = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[197])))
	al = m.G5
	am = m.Env.PySlice_New(m, al, bK, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[198]))) = am
	if am == 0 {
		goto a
	}
	an = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[197])))
	ao = m.G5
	ap = m.Env.PySlice_New(m, bL, ao, ao)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[199]))) = ap
	if ap == 0 {
		goto a
	}
	aq = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bM
	ar = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[201]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bN
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[202]))) = at
	if at == 0 {
		goto a
	}
	t = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	au = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[204]))) = au
	if au == 0 {
		goto a
	}
	av = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bQ
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[205]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bR
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[206]))) = ay
	if ay == 0 {
		goto a
	}
	az = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bS
	aA = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[207]))) = aA
	if aA == 0 {
		goto a
	}
	aB = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	aC = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[208]))) = aC
	if aC == 0 {
		goto a
	}
	aD = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bU
	aE = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[210]))) = aE
	if aE == 0 {
		goto a
	}
	u = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bW
	aF = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[213]))) = aF
	if aF == 0 {
		goto a
	}
	aG = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bX
	aH = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[215]))) = aH
	if aH == 0 {
		goto a
	}
	v = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[216])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[217])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
	aI = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[218]))) = aI
	if aI == 0 {
		goto a
	}
	w = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b1
	aJ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[221]))) = aJ
	if aJ == 0 {
		goto a
	}
	b2 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b))) = b2
	b3 = m.G1
	aK = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[222]))) = aK
	if aK == 0 {
		goto a
	}
	aL = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b4
	aM = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aL)+uint32(_consts[224]))) = aM
	if aM == 0 {
		goto a
	}
	aN = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b5
	aO = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[226]))) = aO
	if aO == 0 {
		goto a
	}
	b6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b))) = b6
	b7 = m.G1
	aP = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[227]))) = aP
	if aP == 0 {
		goto a
	}
	x = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b9
	aQ = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[230]))) = aQ
	if aQ == 0 {
		goto a
	}
	aR = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	ca = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ca
	e = m.G1
	cb = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cb
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cd
	aS = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))) = aS
	if aS == 0 {
		goto a
	}
	ce = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[233])))
	cf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cg = m.G35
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
	*(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[234]))) = d
b:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	aW = m.G1
	cj = *(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cj
	aX = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aW)+uint32(_consts[236]))) = aX
	if aX == 0 {
		goto a
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aY
	aZ = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = ck
	a0 = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[237]))) = a0
	if a0 == 0 {
		goto a
	}
	a1 = m.G1
	cl = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[235])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cl
	a2 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[238]))) = a2
	if a2 == 0 {
		goto a
	}
	a3 = m.G1
	cm = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b))) = cm
	a4 = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[239]))) = a4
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
	*(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[234]))) = aU
	if aU == 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[241])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 80656
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+88888, b)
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
	Fn8860(m, a8+80646, 309, a8+2241)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 80656
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, I+88888, b+32)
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
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[243])))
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
	Fn8835(m, v)
	a = m.M
	Fn8835(m, w)
	a = m.M
	aZ = m.G1
	Fn8860(m, aZ+80646, x, aZ+2241)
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
	bh = Fn8960(m, l3, ae, b+56, b+72, l2, A, bg+80656)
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
	bc = Fn8960(m, l3, ae, b+56, b+72, l2, A, bb+80656)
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
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn8866(m, T)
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
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[244])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[244])))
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
	bA = m.G27
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G27
	if az != bB {
		goto W
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G11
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
	cl = m.G12
	g = cl
	goto e
y:
	ck = m.G11
	if aR < 1 {
		g = ck
		goto e
	}
	goto x
n:
	cj = m.G11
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
	ci = m.G12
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
	E = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[245])))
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
	bJ = m.G26
	if r != bJ {
		goto aa
	}
	bK = m.G11
	if d == c {
		e = bK
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G26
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
	bN = m.G11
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
	bD = m.G26
	if az != bD {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto af
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G11
	if base.F64_le(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto c
	}
	e = bF
	goto a
af:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ag
	}
	bG = m.G11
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
	bH = m.G11
	if base.F64_lt(o, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = bH
	goto a
ah:
	bI = m.G11
	if aA == 0 {
		e = bI
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto b
aa:
	bW = m.G10
	if r != bW {
		goto ai
	}
	bX = m.G11
	if d == c {
		e = bX
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G10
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
	bQ = m.G27
	if aB != bQ {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = m.G11
	if base.F64_ge(p, base.F64_convert_i32_s(bR*(1-ac&3))) != 0 {
		e = bS
		goto a
	}
	goto c
ac:
	bM = m.G11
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
	bT = m.G11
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
	bU = m.G11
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
	bV = m.G11
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bV
	goto a
z:
	cd = m.G12
	ce = m.G11
	if aK < 1 {
		goto am
	}
	aN = cd
an:
	e = aN
	goto a
ai:
	b1 = m.G32
	if r != b1 {
		goto ao
	}
	b2 = m.G11
	if d == c {
		e = b2
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b3 = m.G32
	if aL != b3 {
		goto ap
	}
	b4 = Fn9019(m, d, c)
	a = m.M
	e = b4
	goto a
ao:
	b7 = m.G41
	if r != b7 {
		goto b
	}
	b8 = m.G11
	if d == c {
		e = b8
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b9 = m.G41
	if aM != b9 {
		goto aq
	}
	ca = Fn9021(m, d, c)
	a = m.M
	e = ca
	goto a
ap:
	b5 = m.G41
	if aL != b5 {
		goto b
	}
	b6 = Fn9020(m, d, c)
	a = m.M
	e = b6
	goto a
aq:
	cb = m.G32
	if aM != cb {
		goto b
	}
	cc = Fn9022(m, d, c)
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
func Fn9023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	ba = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[240])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ba
	cq = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[241])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 80685
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 18628
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, B+88888, b)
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
	Fn8860(m, a8+80675, 314, a8+2241)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 80685
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 18628
	cn = m.G13
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	cp = m.Env.PyErr_Format(m, co, I+88888, b+32)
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
	bn = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[242])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[243])))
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
	Fn8835(m, v)
	a = m.M
	Fn8835(m, w)
	a = m.M
	aZ = m.G1
	Fn8860(m, aZ+80675, x, aZ+2241)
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
	bh = Fn8960(m, l3, ae, b+56, b+72, l2, A, bg+80685)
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
	bc = Fn8960(m, l3, ae, b+56, b+72, l2, A, bb+80685)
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
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_GivenExceptionMatches(m, aq, bq)
	a = m.M
	if br == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	ar = Fn8866(m, T)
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
	av = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[244])))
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
	ax = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[244])))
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
	bA = m.G27
	if r != bA {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G27
	if az != bB {
		goto W
	}
	cr = *(*float64)(unsafe.Add(a, uint32(c)+8))
	cs = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bC = m.G11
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
	cl = m.G12
	g = cl
	goto e
y:
	ck = m.G11
	if -1 < aR {
		g = ck
		goto e
	}
	goto x
n:
	cj = m.G11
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
	E = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[245])))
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
	bX = m.G10
	if r != bX {
		goto ab
	}
	bY = m.G11
	if d == c {
		e = bY
		goto a
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b0 = m.G10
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
	bW = m.G12
	e = bW
	goto a
V:
	bJ = m.G26
	if r != bJ {
		goto aa
	}
	bK = m.G11
	if d == c {
		e = bK
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G26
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
	bN = m.G11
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
	bD = m.G26
	if az != bD {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(V) {
		goto ag
	}
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = m.G11
	if base.F64_ge(o, base.F64_convert_i32_s(bE*(1-V&3))) == 0 {
		goto c
	}
	e = bF
	goto a
ag:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto ah
	}
	bG = m.G11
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
	bH = m.G11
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
	bI = m.G11
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = bI
	goto a
ac:
	bQ = m.G27
	if aB != bQ {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(ac) {
		goto aj
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bS = m.G11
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
	bM = m.G11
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
	bT = m.G11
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
	bU = m.G11
	if base.F64_lt(p, float64(1.073741824e+09)) != 0 {
		e = bU
		goto a
	}
	goto b
al:
	bV = m.G11
	if aJ == 0 {
		e = bV
		goto a
	}
	if base.F64_gt(p, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	goto c
z:
	ce = m.G12
	cf = m.G11
	if -1 < aK {
		goto am
	}
	aN = ce
an:
	e = aN
	goto a
ab:
	b2 = m.G32
	if r != b2 {
		goto ao
	}
	b3 = m.G11
	if d == c {
		e = b3
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b4 = m.G32
	if aL != b4 {
		goto ap
	}
	b5 = Fn9024(m, d, c)
	a = m.M
	e = b5
	goto a
ao:
	b8 = m.G41
	if r != b8 {
		goto b
	}
	b9 = m.G11
	if d == c {
		e = b9
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ca = m.G41
	if aM != ca {
		goto aq
	}
	cb = Fn9026(m, d, c)
	a = m.M
	e = cb
	goto a
ap:
	b6 = m.G41
	if aL != b6 {
		goto b
	}
	b7 = Fn9025(m, d, c)
	a = m.M
	e = b7
	goto a
aq:
	cc = m.G32
	if aM != cc {
		goto b
	}
	cd = Fn9027(m, d, c)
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
func Fn9368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bt = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[246])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bt
	cg = *(*int64)(unsafe.Add(a, uint32(ai)+uint32(_consts[247])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 18628
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, z+88888, b)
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
	Fn9206(m, br+71336, 128, br+2134)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 71509
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 2681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 18628
	cd = m.G13
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = m.Env.PyErr_Format(m, ce, J+88888, b+32)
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
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[248])))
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
	u = Fn9204(m, n, C, B, ad)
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
	bU = m.G11
	bV = m.G12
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
	bA = Fn9333(m, l3, aj, b+56, S, b+72, l2, y, bz+71509, S)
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
	bv = Fn9333(m, l3, aj, b+56, P, b+72, l2, y, bu+71509, P)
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
	bW = m.G46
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
	b7 = m.G12
	a3 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if 1073741823 < a3 {
		goto ah
	}
	b8 = m.G12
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
	b9 = m.G12
	if d == 0 {
		f = b9
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	ca = m.G12
	if 1073741823 < a9 {
		f = ca
		goto a
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	cb = m.G12
	if ba != 0 {
		f = cb
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	cc = m.G12
	f = cc
	goto a
y:
	if az == 0 {
		goto ai
	}
	bO = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if bO != 0 {
		bP = Fn9359(m, e, W)
		a = m.M
		g = bP
		goto z
	}
ai:
	bQ = Fn9360(m, e, W)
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
	Fn9206(m, bi+71336, 130, bi+2134)
	a = m.M
	f = 0
	goto a
af:
	bX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(bX)+84))
	if aV&67108864 == 0 {
		goto al
	}
	bY = Fn9342(m, o, i)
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
	b4 = m.G18
	ah = base.B2i32(i == b4)
	goto D
}
