//go:build !arm64 && !amd64

package p83

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p82"
	"unsafe"
)

func Fn455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bm, b, ac, y, ad, I, ae, J, af, K, ag, L, bn, bo, N int32
	var ah, O, ai, P, aj, z, bp, bq, br, Q, bs, bt, ak, al, R, S int32
	var bu, T, U, k, l, bv, bw, bx, by, am, c, an, bz, bA, bB, ao int32
	var bC, ap, bD, bE, d, n, bF, q, bG, bH, bI, V, bJ, bK, bL, bM int32
	var bN, bO, bP, bQ, aq, ar, g, as, at, bR, h, au, bS, bT, f, av int32
	var aw, ax, ay, az, aA, aB, bU, aC, bV, aD, bW, bX, e, bY, bZ, b0 int32
	var b1, aE, aF, r, s, W, aG, aH, t, i, A, j, aI, aJ, aK, aL int32
	var aM, X, aN, aO, aP, aQ, Y, aR, aS, Z, aT, aU, aV, aW, b2, u int32
	var aX, aY, b3, b4, aZ, a0, a1, a2, a3, a4, v, o, aa, a5, a6, a7 int32
	var a8, p, B, a9, ba, C, bb, bc, D, bd, be, w, E, b5, b6, b7 int32
	var F, bf, bg, G, bh, bi, H, bj, bk, bl, x int32
	var b8, b9 int64
	_, _ = br, b7
	ab = 0
	bm = m.G0
	b = bm - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	b8 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b9
	if l3 == ab {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto b
	}
	if y == 0 {
		goto r
	}
	ad = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto s
	case 2:
		goto t
	case 3:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 646
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, z+94797, b)
	a = m.M
c:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto i
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto i
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto j
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	bl = m.G1
	Fn346(m, bl+621, 193, bl+903)
	a = m.M
	x = 0
d:
	m.G0 = b + 96
	return x
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto c
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 646
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 24961
	b5 = m.G10
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	b7 = m.Env.PyErr_Format(m, b6, E+94797, b+32)
	a = m.M
	goto b
K:
	w = l + 2
	goto a
L:
	w = l + 3
	goto a
M:
	w = l2 + S
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
N:
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[2])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ap == 0 {
		goto O
	}
	bD = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, c, ao)
	a = m.M
	d = bD
P:
	n = 0
	if d == n {
		r = n
		s = n
		goto k
	}
	bF = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[3])))
	bG = m.G5
	if q != bG {
		goto Q
	}
	bH = m.G5
	bI = m.G12
	if d != bH {
		goto f
	}
	g = bI
g:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto u
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bR = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[4])))
	if h == 0 {
		goto R
	}
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = au + 1
S:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[5])))
	f = m.Env.PyObject_VectorcallMethod(m, bT, b+80, int32(-2147483645), h)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if f != 0 {
		goto T
	}
	aB = m.G1
	Fn346(m, aB+621, 207, aB+903)
	a = m.M
	p = 0
y:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		x = p
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bd {
		x = p
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = be
	if be != 0 {
		x = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	x = p
	goto d
z:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto U
	}
	R = b + 64 + l2<<2
	S = 0
V:
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if bu == 0 {
		goto M
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto V
	}
	U = l2 + T
U:
	if uint32(l2) < 3 {
		goto e
	}
	k = b + 64 + U<<2
	l = U
W:
	bv = *(*int32)(unsafe.Add(a, uint32(k)))
	if bv == 0 {
		w = l
		goto a
	}
	bw = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bw != 0 {
		goto X
	}
	w = l + 1
	goto a
H:
	Q = 0
	bs = m.G1
	bt = Fn430(m, l3, ad, b+80, Q, b+64, l2, y, bs+646, Q)
	a = m.M
	if bt < Q {
		goto b
	}
	goto z
r:
	if l2 != 3 {
		goto J
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	goto e
s:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = 0
	bn = m.G1
	bo = Fn430(m, l3, ad, b+80, L, b+64, l2, y, bn+646, L)
	a = m.M
	if bo < L {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto z
t:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto s
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	goto t
X:
	bx = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bx == 0 {
		goto K
	}
	by = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if by == 0 {
		goto L
	}
	am = l + 4
	if am != 3 {
		k = k + 16
		l = am
		goto W
	}
	goto e
O:
	bE = m.Env.PyObject_GetAttr(m, c, ao)
	a = m.M
	d = bE
	goto P
n:
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	if o == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	p = aa
	goto y
B:
	a4 = m.G1
	Fn346(m, a4+621, a2, a4+903)
	a = m.M
	v = f
	o = a3
	aa = 0
	goto n
C:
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
	if aN == 0 {
		goto ae
	}
	aQ = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[6])))
	aR = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aR {
		u = Y
		goto E
	}
	aU = aR
	aV = Y
	aW = aQ + 815916
af:
	*(*int32)(unsafe.Add(a, uint32(aV))) = aU + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aW)))
	u = b2
E:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aX + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = u
	aY = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	aZ = m.Env.PyObject_VectorcallMethod(m, b4, b+80, int32(-2147483645), int32(0))
	a = m.M
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto F
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
F:
	if aZ == 0 {
		goto ah
	}
	v = f
	o = u
	aa = aZ
	goto n
h:
	if i == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	if j == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	aM = m.G1
	Fn346(m, aM+621, A, aM+903)
	a = m.M
	X = 0
	if t != 0 {
		v = t
		o = X
		aa = X
		goto n
	}
	p = X
	goto y
k:
	W = 207
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		t = n
		i = r
		A = W
		j = s
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		t = n
		i = r
		A = W
		j = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	t = n
	i = r
	A = W
	j = s
	goto h
f:
	ar = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if ar != 0 {
		g = ar
		goto g
	}
	r = d
	s = 0
	goto k
Q:
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bJ = m.G33
	if V == bJ {
		goto f
	}
	bK = m.G34
	if V != bK {
		goto ai
	}
	bL = m.G12
	if d == q {
		g = bL
		goto g
	}
	goto f
ai:
	bM = m.G20
	if V != bM {
		goto f
	}
	bN = m.G12
	if d == q {
		g = bN
		goto g
	}
	bO = m.G11
	bP = m.G12
	bQ = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	if bQ != 0 {
		goto aj
	}
	aq = bO
ak:
	g = aq
	goto g
aj:
	aq = bP
	goto ak
R:
	r = 0
	s = g
	goto k
T:
	bU = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[6])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aD == 0 {
		goto al
	}
	bW = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	e = bW
am:
	if e != 0 {
		goto an
	}
	a2 = 208
	a3 = 0
	goto B
al:
	bX = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	e = bX
	goto am
an:
	bY = m.G12
	if e == bY {
		goto G
	}
	bZ = m.G11
	if e == bZ {
		goto G
	}
	b0 = m.G5
	if e != b0 {
		goto ao
	}
G:
	b1 = m.G12
	aN = base.B2i32(e == b1)
	goto C
ao:
	aE = 0
	aF = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if aE <= aF {
		aN = aF
		goto C
	}
	t = f
	i = e
	A = 208
	j = aE
	goto h
ae:
	aS = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aS)+uint32(_consts[9])))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		u = Z
		goto E
	}
	aU = aT
	aV = Z
	aW = aS + 815656
	goto af
ah:
	a2 = 209
	a3 = u
	goto B
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, h, bo, Q, R, Z, S, aa, bp, bq, ab, br, ac, bs, ad int32
	var l, ae, bt, af, bu, ag, n, ah, bv, ai, bw, aj, o, ak, bx, al int32
	var by, am, p, an, bz, ao, bA, ap, q, aq, bB, ar, bC, as, r, bD int32
	var T, bE, U, at, V, au, bF, s, bG, av, bH, bI, bJ, aw, bK, bL int32
	var bM, f, bN, ax, bO, ay, bP, t, az, bQ, u, bR, bS, bT, d, v int32
	var w, x, y, z, bU, aA, i, g, bV, aB, bW, bX, c, W, aC, X int32
	var bY, e, aD, bZ, b0, aE, aF, aG, aH, aI, aJ, aK, Y, aL, aM, aN int32
	var aO, j, aP, aQ, aR, aS, aT, aU, A, aV, aW, B, aX, aY, C, aZ int32
	var a0, D, a1, a2, E, a3, a4, a5, F, b1, b2, b3, G, a6, a7, H int32
	var a8, a9, I, ba, bb, J, bc, bd, K, be, bf, L, bg, bh, N, bi int32
	var bj, O, bk, bl, bm, k int32
	var P, b4, b5, b6, b7 int64
	_, _ = bT, b3
	bn = m.G0
	b = bn - 144
	m.G0 = b
	P = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	h = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	b4 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	b6 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto e
	}
	if Q == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 41165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, u+94797, b)
	a = m.M
b:
	H = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if H == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if I == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
g:
	J = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if J == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	K = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if K == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if L == 0 {
		goto j
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if N == 0 {
		goto k
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto k
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if O == 0 {
		goto l
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto l
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	bm = m.G1
	Fn969(m, bm+41135, 218, bm+4316)
	a = m.M
	k = 0
c:
	m.G0 = b + 144
	return k
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if G == 0 {
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a6 {
		goto b
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a7
	if a7 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 41165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 24961
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, F+94797, b+32)
	a = m.M
	goto e
d:
	bU = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[15])))
	i = *(*int32)(unsafe.Add(a, uint32(b)+116))
	g = *(*int32)(unsafe.Add(a, uint32(b)+112))
	bV = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aB == 0 {
		goto E
	}
	bW = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, g, aA)
	a = m.M
	c = bW
F:
	if c == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		X = W
		goto G
	}
	aC = W + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	X = aC
G:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[16])))
	if e == 0 {
		goto H
	}
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
I:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[17])))
	aE = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483646), e)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aH {
		goto w
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto x
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if aE == 0 {
		goto a
	}
	j = aE
J:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if i == 0 {
		goto m
	}
	aR = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aR {
		goto m
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aS
	if aS != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	A = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if A == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if B == 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aX {
		goto o
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aY
	if aY != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if C == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto p
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	D = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if D == 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto q
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if E == 0 {
		k = j
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		k = j
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	k = j
	goto c
r:
	if l2 != 2 {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = V
	bF = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(bF)))
	if s < 1073741824 {
		goto M
	}
	bG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bG
A:
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bI
	bJ = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aw {
		goto N
	}
	bK = m.G12
	*(*int32)(unsafe.Add(a, uint32(bK))) = aw + 1
N:
	bL = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bL
	bM = m.G11
	f = *(*int32)(unsafe.Add(a, uint32(bM)))
	if f < 1073741824 {
		goto O
	}
	bN = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bN
P:
	bO = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bO
B:
	t = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = t
	az = m.G5
	bQ = m.G12
	d = az
	v = t
	w = az
	x = bQ
	y = t
	z = t
	goto d
s:
	bp = m.G1
	bq = Fn1066(m, l3, l1+l2<<2, b+64, b+112, l2, Q, bp+41165)
	a = m.M
	if bq < 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ab != 0 {
		l = ab
		goto Q
	}
	br = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ac {
		goto R
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = ac + 1
R:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ad
	l = ad
Q:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ae != 0 {
		n = ae
		goto S
	}
	bt = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < af {
		goto T
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = af + 1
T:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	n = ag
S:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if ah != 0 {
		o = ah
		goto U
	}
	bv = m.G12
	ai = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < ai {
		goto V
	}
	bw = m.G12
	*(*int32)(unsafe.Add(a, uint32(bw))) = ai + 1
V:
	aj = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aj
	o = aj
U:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if ak != 0 {
		p = ak
		goto W
	}
	bx = m.G11
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto X
	}
	by = m.G11
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
X:
	am = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = am
	p = am
W:
	an = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if an != 0 {
		q = an
		goto Y
	}
	bz = m.G11
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto Z
	}
	bA = m.G11
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
Z:
	ap = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ap
	q = ap
Y:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if aq != 0 {
		r = aq
		goto aa
	}
	bB = m.G11
	ar = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ar {
		goto ab
	}
	bC = m.G11
	*(*int32)(unsafe.Add(a, uint32(bC))) = ar + 1
ab:
	as = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = as
	r = as
aa:
	if 1 < uint32(l2) {
		d = l
		v = r
		w = n
		x = o
		y = p
		z = q
		goto d
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bD == 0 {
		a5 = l2
		goto u
	}
	T = l2 + 1
	if T == 2 {
		d = l
		v = r
		w = n
		x = o
		y = p
		z = q
		goto d
	}
	bE = *(*int32)(unsafe.Add(a, uint32(b+112+T<<2)))
	if bE == 0 {
		a5 = T
		goto u
	}
	d = l
	v = r
	w = n
	x = o
	y = p
	z = q
	goto d
t:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = S
	goto s
C:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	goto t
M:
	av = m.G5
	*(*int32)(unsafe.Add(a, uint32(av))) = s + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = av
	if s == 1073741823 {
		goto A
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = s + 2
	goto A
ae:
	ay = m.G11
	*(*int32)(unsafe.Add(a, uint32(ay))) = f + 2
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ay
	if 1073741821 < f {
		goto B
	}
	bP = m.G11
	*(*int32)(unsafe.Add(a, uint32(bP))) = f + 3
	goto B
O:
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(ax))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ax
	if f != 1073741823 {
		goto ae
	}
	goto P
E:
	bX = m.Env.PyObject_GetAttr(m, g, aA)
	a = m.M
	c = bX
	goto F
a:
	aO = m.G1
	Fn969(m, aO+41135, 234, aO+4316)
	a = m.M
	j = 0
	goto J
H:
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	if Y != 0 {
		aM = Y
		goto af
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto a
	}
	aM = aL
af:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bi, b, ac, w, ad, K, ae, L, af, N, ag, bj, bk, O, ah int32
	var P, ai, Q, aj, x, bl, bm, bn, bo, bp, ak, al, R, S, bq, T int32
	var U, h, i, br, bs, bt, bu, am, an, y, bv, V, bw, l, ao, ap int32
	var bx, by, bz, aq, e, ar, z, as, f, W, bA, at, bB, bC, bD, bE int32
	var bF, bG, bH, bI, bJ, bK, bL, bM, n, g, bN, bO, o, A, au, bP int32
	var bQ, p, av, aw, ax, ay, az, aA, aB, aC, bR, X, bS, q, aD, aE int32
	var bT, bU, bV, aF, aG, aH, aI, aJ, d, aK, bW, Y, bX, r, aL, aM int32
	var bY, bZ, b0, aN, j, b1, b2, Z, aa, aO, aP, aQ, aR, s, k, aS int32
	var aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, B, C, c, a4, t int32
	var D, a5, a6, E, a7, a8, F, a9, ba, u, G, b3, b4, b5, H, bb int32
	var bc, I, bd, be, J, bf, bg, bh, v int32
	var b6, b7 int64
	_, _ = bn, b5
	ab = 0
	bi = m.G0
	b = bi - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == ab {
		goto o
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto o
	}
	ad = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 53734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 24961
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+94797, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if J == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	bh = m.G1
	Fn1492(m, bh+53700, 132, bh+2307)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if H == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 53734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 24961
	b3 = m.G10
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, G+94797, b+32)
	a = m.M
	goto c
H:
	u = i + 2
	goto b
I:
	u = i + 3
	goto b
J:
	u = l2 + S
	goto b
f:
	an = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bv = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[20])))
	V = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	bw = *(*int32)(unsafe.Add(a, uint32(V)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bv, V, bw)
	a = m.M
	if l == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		e = l
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ao + 1
	e = l
r:
	ar = m.Env.PyObject_IsInstance(m, y, e)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar == -1 {
		goto L
	}
	if 1073741823 < z {
		goto s
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if ar != 0 {
		goto M
	}
	f = *(*int32)(unsafe.Add(a, uint32(y)+4))
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bA = m.G20
	if W != bA {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		g = f
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	bB = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n = bB
j:
	if n != 0 {
		g = n
		goto t
	}
	c = 135
a:
	a4 = m.G1
	Fn1492(m, a4+53700, c, a4+2307)
	a = m.M
	t = 0
O:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = t
	goto e
u:
	ak = 3
	al = l2 & ak
	if al == ak {
		U = l2
		goto P
	}
	R = b + 80 + l2<<2
	S = 0
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if bq == 0 {
		goto J
	}
	T = S + 1
	if al^T != 3 {
		R = R + 4
		S = T
		goto Q
	}
	U = l2 + T
P:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + U<<2
	i = U
R:
	br = *(*int32)(unsafe.Add(a, uint32(h)))
	if br == 0 {
		u = i
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bs != 0 {
		goto S
	}
	u = i + 1
	goto b
E:
	bo = m.G1
	bp = Fn1597(m, l3, ad, b+64, b+80, l2, w, bo+53734)
	a = m.M
	if bp < 0 {
		goto c
	}
	goto u
o:
	if l2 != 3 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Q
	goto f
p:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = N
	bj = m.G1
	bk = Fn1597(m, l3, ad, b+64, b+80, l2, w, bj+53734)
	a = m.M
	if bk < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto u
q:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto p
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto q
S:
	bt = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if bu == 0 {
		goto I
	}
	am = i + 4
	if am != 3 {
		h = h + 16
		i = am
		goto R
	}
	goto f
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto v
	}
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ap, by)
	a = m.M
	if bz != 0 {
		goto Z
	}
	c = 134
	goto a
v:
	aq = Fn1495(m, V)
	a = m.M
	if aq != 0 {
		e = aq
		goto r
	}
	c = 134
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
g:
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = C
	goto a
m:
	aK = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[20])))
	Y = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[22])))
	bX = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bW, Y, bX)
	a = m.M
	if r == 0 {
		goto aa
	}
	aL = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aL {
		j = r
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aL + 1
	j = r
w:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b2 = m.G21
	if b1 == b2 {
		goto ab
	}
	s = d
	k = 0
	aS = b + 68
	aT = -2147483646
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	aU = Fn1491(m, s, aS, aT)
	a = m.M
	if k == 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto n
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto x
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto y
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aU != 0 {
		t = aU
		goto O
	}
	c = 136
	goto a
ad:
	if A <= 1073741823 {
		goto ae
	}
	c = 135
	goto a
L:
	if z <= 1073741823 {
		goto af
	}
	c = 134
	goto a
M:
	aC = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[20])))
	X = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[23])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if q == 0 {
		goto ag
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		d = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	d = q
	goto m
t:
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[24])))
	o = m.Env.PyUnicode_Concat(m, bO, g)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if o == 0 {
		goto ad
	}
	if 1073741823 < A {
		goto z
	}
	au = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bP = m.G24
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	p = Fn1491(m, bQ, b+68, -2147483647)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	ax = 135
	if p == 0 {
		c = ax
		goto a
	}
	ay = 0
	Fn1524(m, p, ay, ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		c = ax
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	aB = 135
	if aA == 0 {
		B = p
		C = aB
		goto g
	}
	c = aB
	goto a
N:
	bC = m.G34
	if W == bC {
		bD = m.G34
		bE = *(*int32)(unsafe.Add(a, uint32(bD)+44))
		bF = m.T0[bE].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bF
		goto j
	}
	bG = m.G33
	if W == bG {
		bH = m.G33
		bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
		bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		n = bJ
		goto j
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[25])))
	bM = m.Env.PyObject_Format(m, f, bL)
	a = m.M
	n = bM
	goto j
ag:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto B
	}
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aE, bU)
	a = m.M
	if bV != 0 {
		goto ah
	}
	c = 136
	goto a
B:
	aF = Fn1495(m, X)
	a = m.M
	if aF != 0 {
		d = aF
		goto m
	}
	c = 136
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
af:
	aG = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	aH = 134
	if aG == 0 {
		B = e
		C = aH
		goto g
	}
	c = aH
	goto a
ae:
	aI = A + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aI
	aJ = 135
	if aI != 0 {
		c = aJ
		goto a
	}
	B = g
	C = aJ
	goto g
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 <= 1073741823 {
		goto ai
	}
	c = 136
	goto a
aa:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto aj
	}
	bY = m.G15
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	b0 = m.Env.PyErr_GivenExceptionMatches(m, aM, bZ)
	a = m.M
	if b0 == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aN = Fn1495(m, Y)
	a = m.M
	if aN == 0 {
		goto C
	}
	j = aN
	goto w
ab:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
ak:
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aP + 1
al:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
D:
	s = Z
	k = aa
	aS = b + 64
	aT = 3
	goto ac
ai:
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	a3 = 136
	if a2 != 0 {
		c = a3
		goto a
	}
	B = d
	C = a3
	goto g
}
func Fn2097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ak, bH, b, bI, T, U, al, bJ, bK, r, J, bL, bM, bN, K, am int32
	var s, an, c, ao, L, bO, bP, bQ, ap, aq, ar, bR, bS, as, at, N int32
	var au, bT, av, aw, ax, d, V, ay, az, i, h, f, bU, bV, aA, bW int32
	var W, aB, X, aC, Y, aD, Z, aE, aF, bX, bY, bZ, aG, aH, aI, aJ int32
	var e, A, aK, aL, aM, b0, aa, b1, B, aN, aO, b2, b3, b4, aP, j int32
	var b5, b6, ab, ac, aQ, aR, aS, aT, C, aU, x, aV, aW, g, aX, aY int32
	var aZ, a0, ad, a1, a2, a3, a4, a5, b7, a6, b8, ae, b9, D, a7, a8 int32
	var ca, cb, cc, a9, k, cd, ce, af, ag, ba, bb, bc, bd, be, E, bf int32
	var y, bg, z, bh, bi, bj, bk, bl, cf, bm, bn, bo, O, bp, cg, ch int32
	var ci, ah, ai, bq, br, bs, bt, l, n, t, o, p, bu, bv, bw, bx int32
	var F, G, H, by, cj, aj, P, Q, R, bz, u, v, w, bA, bB, bC int32
	var bD, q, S, bE, bF, bG, I int32
	var ck int64
	_, _ = bN, bQ
	ak = 0
	bH = m.G0
	b = bH - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ak
	bI = m.G1
	ck = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ck
	if l3 == ak {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto a
	}
	if T == 0 {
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
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = L + 18516
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 95378
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, L+94797, b)
	a = m.M
a:
	bG = m.G1
	Fn1806(m, bG+18489, 227, bG+2056)
	a = m.M
	I = 0
c:
	m.G0 = b + 64
	return I
b:
	S = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if S == 0 {
		I = q
		goto c
	}
	bE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bE {
		I = q
		goto c
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bF
	if bF != 0 {
		I = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	I = q
	goto c
J:
	ar = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bR = m.G30
	if ar == bR {
		goto K
	}
	bS = m.G31
	if ar != bS {
		goto L
	}
K:
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < as {
		at = 0
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = as + 1
	at = 0
M:
	ax = 0
	d = s
	V = at
N:
	ay = b + 60
	az = 0
	i = ax
	h = az
	f = az
d:
	if V != 0 {
		goto O
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G30
	aA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bU != bV {
		goto P
	}
	if aA <= i {
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(bW+i<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(W)))
	if aB < 1073741824 {
		Y = W
		aD = aB
		goto r
	}
	Z = W
s:
	e = Z
	A = i + 1
Q:
	if h == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	aM = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[27])))
	aa = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[28])))
	b1 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, b0, aa, b1)
	a = m.M
	if B == 0 {
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aN {
		j = B
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aN + 1
	j = B
t:
	b5 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G21
	if b5 == b6 {
		goto S
	}
	C = j
	aU = -2147483647
	x = 0
	aV = ay
T:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	aW = 0
	g = Fn1802(m, C, aV, aU, aW)
	a = m.M
	if x == aW {
		goto i
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto i
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto u
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
u:
	ad = 0
	if g != 0 {
		goto U
	}
	l = ad
	n = e
	t = d
	o = 230
	p = f
f:
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto v
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	if l == 0 {
		F = n
		G = o
		H = p
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bw {
		F = n
		G = o
		H = p
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bx
	if bx != 0 {
		F = n
		G = o
		H = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	F = n
	G = o
	H = p
g:
	by = m.G1
	Fn1806(m, by+18489, G, by+2056)
	a = m.M
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	aj = cj
	P = 0
	Q = F
	R = H
V:
	if 1073741823 < aj {
		u = P
		v = Q
		w = R
		goto j
	}
	bz = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bz
	if bz != 0 {
		u = P
		v = Q
		w = R
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	u = P
	v = Q
	w = R
j:
	if v == 0 {
		goto k
	}
	bA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bA {
		goto k
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bB
	if bB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	if w == 0 {
		q = u
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bC {
		q = u
		goto b
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bD
	if bD != 0 {
		q = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = u
	goto b
W:
	if r == 0 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
l:
	an = 0
	c = m.Env.PyList_New(m, an)
	a = m.M
	if c != 0 {
		goto J
	}
	ao = m.G1
	Fn1806(m, ao+18489, 228, ao+2056)
	a = m.M
	q = an
	goto b
p:
	if l2 != 1 {
		goto I
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = am + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	s = K
	goto l
q:
	bJ = m.G1
	bK = Fn2072(m, l3, l1+l2<<2, b+56, b+52, l2, T, bJ+18516)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bK < 0 {
		goto W
	}
	if l2 != 0 {
		s = r
		goto l
	}
	if r != 0 {
		s = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 18516
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, J+94797, b+32)
	a = m.M
	goto a
H:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = U
	goto q
w:
	l = 0
	n = bq
	t = br
	o = bs
	p = bt
	goto f
L:
	N = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if N == 0 {
		au = 0
		F = au
		G = 229
		H = au
		goto g
	}
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bT)+112))
	if av != 0 {
		ax = -1
		d = N
		V = av
		goto N
	}
	aw = 0
	bq = aw
	br = N
	bs = 229
	bt = aw
	goto w
x:
	l = 0
	n = e
	t = d
	o = 230
	p = f
	goto f
m:
	l = ah
	n = e
	t = d
	o = ai
	p = g
	goto f
y:
	ah = ad
	ai = 231
	goto m
Z:
	l = ad
	n = e
	t = d
	o = 233
	p = ci
	goto f
e:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto aa
	}
	u = c
	v = h
	w = f
	goto j
O:
	aE = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aE != 0 {
		e = aE
		A = i
		goto Q
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto e
	}
	bX = m.G25
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = Fn1841(m, aF, bY)
	a = m.M
	if bZ != 0 {
		goto ab
	}
	bq = h
	br = d
	bs = 229
	bt = f
	goto w
r:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aD + 1
	Z = Y
	goto s
P:
	if aA <= i {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aC {
		Z = X
		goto s
	}
	Y = X
	aD = aC
	goto r
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto e
aa:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	aj = aJ
	P = c
	Q = h
	R = f
	goto V
R:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto ac
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aO, b3)
	a = m.M
	if b4 == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aP = Fn1813(m, aa)
	a = m.M
	if aP == 0 {
		goto x
	}
	j = aP
	goto t
S:
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ad:
	aR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aR {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR + 1
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
A:
	C = ab
	aU = 2
	x = ac
	aV = b + 56
	goto T
U:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a1 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a1 + 1
af:
	if f == 0 {
		goto n
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a4 {
		goto B
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	if a5 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	b7 = m.G5
	if g == b7 {
		goto ag
	}
	a6 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[27])))
	ae = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[29])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	D = m.Env.X_PyDict_GetItem_KnownHash(m, b8, ae, b9)
	a = m.M
	if D == 0 {
		goto ah
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		k = D
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = a7 + 1
	k = D
C:
	cd = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ce = m.G21
	if cd == ce {
		goto ai
	}
	be = -2147483647
	E = k
	bf = ay
	y = 0
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = y
	bg = 0
	z = Fn1802(m, E, bf, be, bg)
	a = m.M
	if y == bg {
		goto o
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto o
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
o:
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto D
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	bl = 231
	if z != 0 {
		goto ak
	}
	ah = 0
	ai = bl
	goto m
E:
	ch = m.Env.PyList_Append(m, c, e)
	a = m.M
	ci = m.G5
	if ch != -1 {
		i = A
		h = e
		f = g
		goto d
	}
	goto Z
F:
	i = A
	h = e
	f = g
	goto d
ag:
	bo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bo <= O {
		goto E
	}
	if O <= bo>>1 {
		goto E
	}
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bp {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bp + 1
al:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O + 1
	cg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(cg+O<<2))) = e
	goto F
ah:
	a8 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a8 == 0 {
		goto am
	}
	ca = m.G15
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_GivenExceptionMatches(m, a8, cb)
	a = m.M
	if cc == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	a9 = Fn1813(m, ae)
	a = m.M
	if a9 == 0 {
		goto y
	}
	k = a9
	goto C
ai:
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ba {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = ba + 1
an:
	bb = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < bb {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = bb + 1
ao:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
G:
	be = 2
	E = af
	bf = b + 56
	y = ag
	goto aj
ak:
	cf = m.Env.PyList_Extend(m, c, z)
	a = m.M
	if cf == -1 {
		ah = z
		ai = bl
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		i = A
		h = e
		f = g
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		i = A
		h = e
		f = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto F
}
func Fn2285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ai, bH, b, bI, Q, R, aj, bJ, bK, o, B, bL, bM, bN, C, ak int32
	var d, al, am, bO, S, bP, u, an, D, bQ, bR, bS, ao, ap, aq, bT int32
	var bU, bV, ar, T, as, f, bW, bX, E, F, at, au, av, aw, ax, v int32
	var r, ay, bY, c, az, aA, aB, aC, aD, aE, aF, aG, aH, bZ, aI, b0 int32
	var b1, b2, aJ, b3, b4, aK, b5, aL, aM, aN, aO, p, aP, aQ, aR, b6 int32
	var b7, U, V, aS, aT, b8, G, H, w, W, X, g, aU, aV, s, h int32
	var i, b9, x, aW, aX, e, aY, aZ, a0, a1, a2, a3, a4, ca, cb, cc int32
	var cd, j, q, a5, t, a6, a7, a8, a9, ba, ce, bb, bc, bd, be, bf int32
	var bg, bh, bi, Y, Z, bj, bk, bl, bm, bn, bo, bp, aa, ab, ac, ad int32
	var y, ae, af, I, bq, z, J, br, bs, K, bt, bu, bv, bw, bx, by int32
	var bz, cf, ag, ah, L, N, O, bA, k, l, n, bB, bC, bD, bE, P int32
	var bF, bG, A int32
	var cg int64
	_, _, _ = bN, bS, b2
	ai = 0
	bH = m.G0
	b = bH - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	bI = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(bI)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	if l3 == ai {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Q < 0 {
		goto a
	}
	if Q == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto M
	default:
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = D + 22224
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D + 95378
	bQ = m.G10
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, D+94797, b+16)
	a = m.M
a:
	as = m.G1
	Fn2217(m, as+22207, 115, as+1688)
	a = m.M
	A = 0
c:
	m.G0 = b + 96
	return A
b:
	if l == 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bB {
		goto e
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bC
	if bC != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if n == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bD {
		goto f
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bE
	if bE != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		A = k
		goto c
	}
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bF {
		A = k
		goto c
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bG
	if bG != 0 {
		A = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	A = k
	goto c
s:
	if 1073741823 < ah {
		k = L
		l = N
		n = O
		goto b
	}
	bA = ah + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bA
	if bA != 0 {
		k = L
		l = N
		n = O
		goto b
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	k = L
	l = N
	n = O
	goto b
t:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J == 0 {
		goto g
	}
	br = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < br {
		goto g
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bs
	if bs != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if K == 0 {
		goto h
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto h
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	if y == 0 {
		goto i
	}
	bv = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bv {
		goto i
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bw
	if bw != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	if z == 0 {
		goto j
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bx {
		goto j
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = by
	if by != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	bz = m.G1
	Fn2217(m, bz+22207, bq, bz+1688)
	a = m.M
	if I != 0 {
		goto O
	}
	k = 0
	l = ae
	n = af
	goto b
k:
	ad = 0
	y = ad
	ae = aa
	af = ad
	I = ab
	bq = ac
	z = ad
	goto t
P:
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aH
	bZ = m.G5
	if d != bZ {
		goto Q
	}
	aI = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 18391
	b0 = m.G4
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, aI+95018, b)
	a = m.M
	aQ = aH
R:
	aa = aQ
	ab = c
	ac = 121
	goto k
u:
	aa = 0
	ab = aF
	ac = aG
	goto k
v:
	aF = aE
	aG = 118
	goto u
w:
	bW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bX = m.G21
	if bW == bX {
		goto S
	}
	ax = b + 76
	v = f
	r = 0
	ay = -2147483647
T:
	bY = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	c = Fn2224(m, v, ax, ay)
	a = m.M
	if r == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		goto l
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aA
	if aA != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	if c != 0 {
		goto P
	}
	aE = aB
	goto v
U:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto y
	}
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aq, bU)
	a = m.M
	if bV != 0 {
		goto V
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	aE = ar
	goto v
W:
	if o == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto a
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
m:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = al
	am = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[31])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[32])))
	bP = *(*int32)(unsafe.Add(a, uint32(S)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bO, S, bP)
	a = m.M
	if u == al {
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	f = u
	goto w
q:
	if l2 != 1 {
		goto N
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	d = C
	goto m
r:
	bJ = m.G1
	bK = Fn2269(m, l3, l1+l2<<2, b+72, b+68, l2, Q, bJ+22224)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bK < 0 {
		goto W
	}
	if l2 != 0 {
		d = o
		goto m
	}
	if o != 0 {
		d = o
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = B + 22224
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, B+94797, b+48)
	a = m.M
	goto a
M:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto r
y:
	T = Fn2232(m, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	if T != 0 {
		f = T
		goto w
	}
	aF = 0
	aG = 118
	goto u
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
S:
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = at + 1
aa:
	au = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < au {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = au + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto z
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ax = b + 72
	v = F
	r = E
	ay = 2
	goto T
A:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = s
	h = s
	i = s
ac:
	b9 = Fn2286(m, g, aU, b+84, b+88, b+92, aV)
	a = m.M
	switch b9 + 1 {
	case 0:
		bj = 0
		bk = h
		bl = i
		bm = 121
		bn = s
		goto ad
	case 1:
		goto ae
	default:
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if h == 0 {
		goto n
	}
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aW {
		goto n
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	e = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if i == 0 {
		goto o
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto o
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a0 + 1
af:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+52))
	a3 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if a4 == 0 {
		goto B
	}
	ca = m.T0[a4].(func(*base.Module, int32, int32) int32)(m, c, e)
	a = m.M
	j = ca
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = j
	if j == 0 {
		goto D
	}
	q = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if q == 0 {
		goto D
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a5 + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = x
	t = m.Env.PyNumber_InPlaceAdd(m, j, q)
	a = m.M
	if t == 0 {
		Y = q
		Z = s
		goto E
	}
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
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a8 {
		goto G
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a9
	if a9 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
G:
	ba = 0
	ce = m.Env.PyObject_SetItem(m, c, e, t)
	a = m.M
	if ba <= ce {
		goto ah
	}
	Y = ba
	Z = t
E:
	bj = Y
	bk = x
	bl = e
	bm = 122
	bn = Z
ad:
	bo = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bo {
		goto H
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bp
	if bp != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	y = bj
	ae = bk
	af = bl
	I = c
	bq = bm
	z = bn
	goto t
I:
	g = p
	aU = 0
	aV = aO
	goto A
p:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = w
	if w != 0 {
		g = w
		aU = W
		aV = X
		goto A
	}
	aa = 0
	ab = c
	ac = 121
	goto k
d:
	w = G
	W = H
	X = 0
	goto p
ai:
	b8 = m.Env.PyObject_GetIter(m, d)
	a = m.M
	G = b8
	H = 0
	goto d
aj:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	b6 = m.G31
	if aR == b6 {
		goto I
	}
	b7 = m.G30
	if aR == b7 {
		goto I
	}
	U = m.Env.PyObject_GetIter(m, p)
	a = m.M
	V = 0
	aS = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aS {
		G = U
		H = V
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aT
	if aT != 0 {
		G = U
		H = V
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	G = U
	H = V
	goto d
Q:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = m.G9
	b4 = m.G1
	if aJ == b3 {
		goto ak
	}
	aK = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[33])))
	b5 = m.G32
	if aJ != b5 {
		goto al
	}
ak:
	aL = m.Env.PyDict_Size(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		w = d
		W = aL
		X = 1
		goto p
	}
	aN = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM + aN
	w = d
	W = aL
	X = aN
	goto p
al:
	if aK == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	aO = 0
	p = m.Env.PyObject_VectorcallMethod(m, aK, b+72, int32(-2147483647), aO)
	a = m.M
	if p != 0 {
		goto aj
	}
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aP
	aQ = aP
	goto R
D:
	Y = 0
	Z = s
	goto E
ae:
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto J
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bg
	if bg != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
J:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if bh <= 1073741823 {
		goto am
	}
	k = c
	l = h
	n = i
	goto b
B:
	if a2 == 0 {
		goto an
	}
	cb = *(*int32)(unsafe.Add(a, uint32(a2)+12))
	if cb != 0 {
		cc = Fn2287(m, c, e)
		a = m.M
		j = cc
		goto C
	}
an:
	cd = Fn2288(m, c, e)
	a = m.M
	j = cd
	goto C
ah:
	bb = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bb {
		goto K
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bc
	if bc != 0 {
		goto K
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
K:
	bd = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bd {
		goto L
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = be
	if be != 0 {
		goto L
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	h = x
	i = e
	goto ac
am:
	bi = bh + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	ag = c
	ah = bi
	L = c
	N = h
	O = i
	goto s
O:
	cf = *(*int32)(unsafe.Add(a, uint32(I)))
	ag = I
	ah = cf
	L = 0
	N = ae
	O = af
	goto s
}
func Fn4541(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+2380 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[34])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[34]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+850452+h<<2+2012))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn4795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, Z, bq, y, aa, K, ab, L, ac, br, bs, N, ad, O, ae int32
	var z, bt, bu, bv, bw, bx, af, P, Q, ag, by, ah, ai, R, o, p int32
	var bz, bA, bB, bC, aj, c, j, ak, al, am, bD, S, bE, r, an, ao int32
	var bF, bG, bH, ap, f, bI, aq, bJ, ar, bK, bL, d, A, as, at, bM int32
	var bN, g, au, T, av, aw, ax, ay, az, aA, bO, U, bP, s, aB, aC int32
	var bQ, bR, bS, aD, aE, aF, h, bT, aG, bU, aH, bV, bW, e, B, aI int32
	var aJ, bX, bY, C, aK, V, aL, aM, aN, aO, aP, aQ, bZ, W, b0, t int32
	var aR, aS, b1, b2, b3, aT, i, b4, b5, X, Y, aU, aV, aW, aX, u int32
	var aY, q, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, k, l int32
	var n, bb, D, v, E, bc, bd, be, bf, F, bg, bh, G, bi, bj, w int32
	var H, b6, b7, b8, I, bk, bl, J, bm, bn, bo, x int32
	var b9 int64
	_, _ = bv, b8
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Z = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b9 = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b9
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
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto o
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 49284
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 24961
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+94797, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
h:
	bo = m.G1
	Fn4721(m, bo+49263, 22, bo+3023)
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
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto d
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 49284
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 24961
	b6 = m.G10
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_Format(m, b7, H+94797, b+32)
	a = m.M
	goto c
H:
	w = o + 2
	goto b
I:
	w = o + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ak = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ak + 1
J:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
K:
	am = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[37])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[38])))
	bE = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, S, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
p:
	bI = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[39])))
	bJ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ar == 0 {
		goto M
	}
	bK = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bK
N:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto O
	}
	if 1073741823 < A {
		goto q
	}
	as = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	g = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto i
	}
	T = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		aw = T
		goto Q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto i
	}
	aw = av
Q:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if g == 0 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto r
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
r:
	aA = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[37])))
	U = *(*int32)(unsafe.Add(a, uint32(aA)+uint32(_consts[38])))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, U, bP)
	a = m.M
	if s == 0 {
		goto R
	}
	aB = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aB {
		h = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aB + 1
	h = s
s:
	bT = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[39])))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aH == 0 {
		goto S
	}
	bV = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, h, aG)
	a = m.M
	e = bV
T:
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto U
	}
	if 1073741823 < B {
		goto t
	}
	aI = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bX = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	C = m.Env.PyObject_VectorcallMethod(m, bY, b+64, int32(-2147483646), int32(0))
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto j
	}
	V = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = V
	if V != 0 {
		aM = V
		goto W
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL
W:
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	if C != 0 {
		goto X
	}
	k = 38
	l = g
	n = c
a:
	bb = m.G1
	Fn4721(m, bb+49263, k, bb+3023)
	a = m.M
	D = l
	v = 0
	E = n
Y:
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto u
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
u:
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto k
	}
	bg = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bg {
		goto k
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bh
	if bh != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		x = v
		goto e
	}
	bi = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bi {
		x = v
		goto e
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bj
	if bj != 0 {
		x = v
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = v
	goto e
w:
	af = (2 - l2) & 3
	if af == 0 {
		R = l2
		goto Z
	}
	P = l2
	Q = b + 56 + l2<<2
	ag = af
aa:
	by = *(*int32)(unsafe.Add(a, uint32(Q)))
	if by == 0 {
		w = P
		goto b
	}
	ah = P + 1
	ai = ag + -1
	if ai != 0 {
		P = ah
		Q = Q + 4
		ag = ai
		goto aa
	}
	R = ah
Z:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = R
	p = b + 56 + R<<2
ab:
	bz = *(*int32)(unsafe.Add(a, uint32(p)))
	if bz == 0 {
		w = o
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bA != 0 {
		goto ac
	}
	w = o + 1
	goto b
E:
	bw = m.G1
	bx = Fn4796(m, l3, aa, b+64, b+56, l2, y, bw+49284)
	a = m.M
	if bx < 0 {
		goto c
	}
	goto w
n:
	if l2 != 2 {
		goto G
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	br = m.G1
	bs = Fn4796(m, l3, aa, b+64, b+56, l2, y, br+49284)
	a = m.M
	if bs < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
F:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto o
ac:
	bB = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bB == 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bC == 0 {
		goto I
	}
	aj = o + 4
	if aj != 2 {
		o = aj
		p = p + 16
		goto ab
	}
	goto f
x:
	k = ba
	l = j
	n = c
	goto a
g:
	ba = 37
	goto x
L:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto ah
	}
	bF = m.G15
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, ao, bG)
	a = m.M
	if bH == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	ap = Fn4727(m, S)
	a = m.M
	if ap == 0 {
		goto g
	}
	f = ap
	goto p
M:
	bL = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bL
	goto N
l:
	k = 39
	l = g
	n = C
	goto a
y:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	k = a7
	l = a8
	n = c
	goto a
O:
	if 1073741823 < A {
		goto g
	}
	aE = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	aF = 37
	if aE == 0 {
		a7 = aF
		a8 = j
		a9 = f
		goto y
	}
	ba = aF
	goto x
R:
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto z
	}
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aC, bR)
	a = m.M
	if bS != 0 {
		goto ai
	}
	k = 38
	l = g
	n = c
	goto a
z:
	aD = Fn4727(m, U)
	a = m.M
	if aD != 0 {
		h = aD
		goto s
	}
	k = 38
	l = g
	n = c
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
S:
	bW = m.Env.PyObject_GetAttr(m, h, aG)
	a = m.M
	e = bW
	goto T
U:
	if B <= 1073741823 {
		goto aj
	}
	k = 38
	l = g
	n = c
	goto a
X:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto A
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aQ = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[37])))
	W = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[41])))
	b0 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bZ, W, b0)
	a = m.M
	if t == 0 {
		goto ak
	}
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aR {
		i = t
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aR + 1
	i = t
B:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b5 = m.G21
	if b4 == b5 {
		goto al
	}
	u = i
	aY = b + 68
	q = 0
	aZ = -2147483646
am:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	a0 = Fn4720(m, u, aY, aZ)
	a = m.M
	if q == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto C
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	if a0 == 0 {
		goto l
	}
	D = g
	v = a0
	E = C
	goto Y
ak:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto an
	}
	b1 = m.G15
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_GivenExceptionMatches(m, aS, b2)
	a = m.M
	if b3 == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
an:
	aT = Fn4727(m, W)
	a = m.M
	if aT == 0 {
		goto l
	}
	i = aT
	goto B
al:
	X = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aU {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aU + 1
ao:
	aV = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aV {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aV + 1
ap:
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	u = X
	aY = b + 64
	q = Y
	aZ = 3
	goto am
aj:
	a5 = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	a6 = 38
	if a5 != 0 {
		k = a6
		l = g
		n = c
		goto a
	}
	a7 = a6
	a8 = g
	a9 = h
	goto y
}
func Fn4805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, bn, b, bo, F, G, U, bp, bq, j, y, br, bs, bt, z, V int32
	var H, W, bu, I, bv, q, X, A, bw, bx, by, Y, Z, aa, bz, bA int32
	var bB, ab, e, bC, bD, J, K, ac, ad, ae, af, o, r, ag, ah, ai int32
	var bE, bF, c, aj, ak, al, am, an, bG, bH, ao, ap, B, aq, bI, ar int32
	var L, as, at, s, bJ, bK, bL, bM, au, av, bN, bO, bP, C, aw, N int32
	var ax, ay, az, O, t, u, aA, aB, d, aC, aD, bQ, P, f, k, bR int32
	var bS, aE, aF, aG, aH, aI, h, i, aJ, bT, Q, bU, v, aK, aL, bV int32
	var bW, bX, aM, g, bY, bZ, R, S, aN, aO, aP, aQ, aR, w, p, aS int32
	var aT, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, a3, a4, a5, a6, a7 int32
	var a8, b0, a9, ba, b1, b2, b3, bb, l, bc, bd, be, bf, bg, bh, bi int32
	var bj, n, E, bk, bl, bm, x int32
	var b4 int64
	_, _, _, _, _ = bt, by, bM, bP, b3
	T = 0
	bn = m.G0
	b = bn - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	bo = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = b4
	if l3 == T {
		goto n
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto a
	}
	if F == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 53362
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 95378
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+94797, b+48)
	a = m.M
a:
	bm = m.G1
	Fn4721(m, bm+53339, 95, bm+3023)
	a = m.M
	x = 0
b:
	m.G0 = b + 128
	return x
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		x = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		x = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		x = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	x = n
	goto b
d:
	n = 0
	goto c
e:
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
	bj = m.G1
	Fn4721(m, bj+53339, 101, bj+3023)
	a = m.M
	goto d
f:
	bc = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bc {
		goto q
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bd
	if bd != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if l == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	bg = m.G1
	Fn4721(m, bg+53339, 101, bg+3023)
	a = m.M
	goto d
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto s
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	b0 = Fn4807(m)
	a = m.M
	if b0 != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = a6
	a9 = m.G1
	if f != 0 {
		goto I
	}
	ba = 24961
J:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = a9 + ba
	b1 = m.G24
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, a9+48057, b+32)
	a = m.M
H:
	if f != 0 {
		l = 0
		goto f
	}
	bb = m.G1
	Fn4721(m, bb+53339, 101, bb+3023)
	a = m.M
	goto d
i:
	a5 = m.G1
	Fn4721(m, a5+53339, 101, a5+3023)
	a = m.M
	goto d
j:
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G21
	if bC == bD {
		goto K
	}
	o = 0
	r = e
	ag = b + 112 | 4
	ah = -2147483645
L:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = o
	ai = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = bF
	c = Fn4720(m, r, ag, ah)
	a = m.M
	if o == 0 {
		goto k
	}
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
t:
	if c == 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bG = m.G31
	if an == bG {
		goto M
	}
	bH = m.G30
	if an != bH {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ao != 2 {
		s = ao
		goto u
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	B = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aq {
		ar = ap
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aq + 1
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = bI
O:
	L = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	as = *(*int32)(unsafe.Add(a, uint32(L)))
	if as <= 1073741823 {
		ay = B
		az = as
		O = L
		goto v
	}
	t = B
	u = L
w:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		h = t
		i = u
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB == 0 {
		aG = c
		aH = t
		aI = u
		goto x
	}
	h = t
	i = u
g:
	aJ = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[37])))
	Q = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[46])))
	bU = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bT, Q, bU)
	a = m.M
	if v == 0 {
		goto P
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		g = v
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aK + 1
	g = v
y:
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G21
	if bY == bZ {
		goto Q
	}
	aR = b + 116
	w = g
	p = 0
	aS = -2147483646
R:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	aT = Fn4720(m, w, aR, aS)
	a = m.M
	if p == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if aT != 0 {
		D = aT
		goto S
	}
A:
	aY = m.G1
	Fn4721(m, aY+53339, 102, aY+3023)
	a = m.M
	D = 0
S:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto B
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		n = D
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		n = D
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	n = D
	goto c
T:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto U
	}
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, aa, bA)
	a = m.M
	if bB == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ab = Fn4727(m, I)
	a = m.M
	if ab == 0 {
		goto i
	}
	e = ab
	goto j
V:
	if j == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
m:
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[37])))
	I = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[43])))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bu, I, bv)
	a = m.M
	if q == 0 {
		goto T
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		e = q
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	e = q
	goto j
n:
	if l2 != 1 {
		goto G
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = z
	H = z
	goto m
o:
	bp = m.G1
	bq = Fn4796(m, l3, l1+l2<<2, b+112, b+108, l2, F, bp+53362)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bq < 0 {
		goto V
	}
	if l2 != 0 {
		H = j
		goto m
	}
	if j != 0 {
		H = j
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y + 53362
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = y + 95378
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, y+94797, b+80)
	a = m.M
	goto a
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < U {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = U + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	goto o
K:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
Y:
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Z:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto C
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = af
	if af != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
C:
	o = K
	r = J
	ag = b + 112
	ah = 4
	goto L
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a3 {
		l = d
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	if a4 != 0 {
		l = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	l = d
	goto f
x:
	m.Env.X_Py_Dealloc(m, aG)
	a = m.M
	h = aH
	i = aI
	goto g
N:
	d = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto D
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	P = *(*int32)(unsafe.Add(a, uint32(bQ)+112))
	f = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if f != 0 {
		goto ab
	}
	a6 = 0
	goto r
v:
	*(*int32)(unsafe.Add(a, uint32(O))) = az + 1
	t = ay
	u = O
	goto w
ac:
	C = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aw {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aw + 1
ad:
	N = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741824 <= ax {
		t = C
		u = N
		goto w
	}
	ay = C
	az = ax
	O = N
	goto v
u:
	if s < 3 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 2
	bJ = m.G1
	bK = m.G24
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, bJ+94881, b)
	a = m.M
	goto e
M:
	at = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if at == 2 {
		goto ac
	}
	s = at
	goto u
ae:
	if s < 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	au = m.G1
	if s != 0 {
		goto af
	}
	av = 24961
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = au + av
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, au+48057, b+16)
	a = m.M
	goto e
af:
	av = 95378
	goto ag
ab:
	k = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if k == 0 {
		a6 = 1
		goto r
	}
	bR = m.T0[P].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	bS = Fn4806(m, bR)
	a = m.M
	if bS < 0 {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		h = f
		i = k
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		h = f
		i = k
		goto g
	}
	aG = d
	aH = f
	aI = k
	goto x
P:
	aL = m.Env.PyErr_Occurred(m)
	a = m.M
	if aL == 0 {
		goto ah
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aL, bW)
	a = m.M
	if bX == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aM = Fn4727(m, Q)
	a = m.M
	if aM == 0 {
		goto A
	}
	g = aM
	goto y
Q:
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aN {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aN + 1
ai:
	aO = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aO {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aO + 1
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto E
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
E:
	aR = b + 112
	w = R
	p = S
	aS = 3
	goto R
I:
	ba = 95378
	goto J
}
func Fn5803(m *base.Module) int32 {
	a := m.M
	var ae, b, C, c, d, af, ag, ah, ai, aj, ak, al, am, an, ao, ap int32
	var aq, ar, as, at, au, av, D, r, aw, ax, ay, az, aA, aB, E, k int32
	var aC, aD, aE, aF, aG, aH, aI, F, l, aJ, aK, aL, aM, aN, aO, aP int32
	var G, s, aQ, aR, aS, aT, aU, aV, H, n, aW, aX, aY, aZ, a0, a1 int32
	var a2, I, o, a3, a4, a5, a6, a7, a8, a9, J, p, ba, bb, bc, bd int32
	var be, bf, bg, K, t, bh, bi, bj, bk, bl, bm, L, u, bn, bo, bp int32
	var bq, br, bs, N, q, bt, bu, bv, bw, bx, by, bz, O, i, bA, bB int32
	var bC, bD, bE, bF, bG, bH, P, g, bI, bJ, bK, bL, bM, bN, bO, bP int32
	var bQ, bR, bS, Q, j, bT, bU, bV, bW, bX, bY, bZ, b0, R, h, b1 int32
	var b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, S, e, cc, cd, ce, cf int32
	var cg, ch, ci, cj, y, ck, w, T, U, cl, cm, cn, co, V, f, cp int32
	var cq, cr, cs, ct, cu, cv, cw, z, cx, x, W, X, cy, cz, cA, cB int32
	var Y, Z, aa, A, ab, B, ac, ad, v int32
	var cC, cD, cE int64
	ae = m.G0
	b = ae - 176
	m.G0 = b
	C = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		v = C
		goto b
	}
	d = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	cC = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = cC
	ai = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ak
	al = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = al
	am = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = am
	an = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ap
	aq = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ar
	as = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	at = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	au = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[63])))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[64])))
	D = Fn5817(m, b+76, b+80, at, au, av, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[65]))) = D
	if D == 0 {
		goto a
	}
	r = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[62])))
	aA = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	aB = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[70])))
	E = Fn5817(m, b+72, b+80, az, aA, aB, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[71]))) = E
	if E == 0 {
		goto a
	}
	k = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	aH = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[75])))
	aI = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[76])))
	F = Fn5817(m, b+68, b+80, aG, aH, aI, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[77]))) = F
	if F == 0 {
		goto a
	}
	l = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[62])))
	aO = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79])))
	aP = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	G = Fn5817(m, b+64, b+80, aN, aO, aP, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81]))) = G
	if G == 0 {
		goto a
	}
	s = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	aU = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
	aV = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[84])))
	H = Fn5817(m, b+60, b+80, aT, aU, aV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85]))) = H
	if H == 0 {
		goto a
	}
	n = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aX
	aY = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[62])))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	a2 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[91])))
	I = Fn5817(m, b+56, b+80, a0, a1, a2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[92]))) = I
	if I == 0 {
		goto a
	}
	o = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a3
	a4 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[62])))
	a8 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	a9 = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95])))
	J = Fn5817(m, b+52, b+80, a7, a8, a9, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96]))) = J
	if J == 0 {
		goto a
	}
	p = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[62])))
	bf = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[98])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	K = Fn5817(m, b+48, b+80, be, bf, bg, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[100]))) = K
	if K == 0 {
		goto a
	}
	t = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[62])))
	bl = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	bm = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103])))
	L = Fn5817(m, b+44, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[104]))) = L
	if L == 0 {
		goto a
	}
	u = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[62])))
	br = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[106])))
	bs = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[107])))
	N = Fn5817(m, b+40, b+80, bq, br, bs, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[108]))) = N
	if N == 0 {
		goto a
	}
	q = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[86])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[62])))
	by = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	bz = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[111])))
	O = Fn5817(m, b+36, b+80, bx, by, bz, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[112]))) = O
	if O == 0 {
		goto a
	}
	i = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bE
	cD = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cD, int64(32))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	bG = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[118])))
	bH = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	P = Fn5817(m, b+32, b+80, bF, bG, bH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120]))) = P
	if P == 0 {
		goto a
	}
	g = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[62])))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[125])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bS
	Q = Fn5817(m, b+28, b+80, bP, bQ, bR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[127]))) = Q
	if Q == 0 {
		goto a
	}
	j = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bX
	cE = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[117])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = base.I64_rotl(cE, int64(32))
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62])))
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[129])))
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[130])))
	R = Fn5817(m, b+24, b+80, bY, bZ, b0, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[131]))) = R
	if R == 0 {
		goto a
	}
	h = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b2
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = b4
	b5 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62])))
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[132])))
	ca = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cb
	S = Fn5817(m, b+20, b+80, b8, b9, ca, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))) = S
	if S == 0 {
		goto a
	}
	e = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cc
	cd = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ce
	cf = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cj
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = y
	ck = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ck
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = w
	T = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = T
	U = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = w
	cl = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
	cm = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
	cn = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
	co = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = co
	V = Fn5817(m, b+16, b+80, cl, cm, cn, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146]))) = V
	if V == 0 {
		goto a
	}
	f = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ct
	cu = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = cv
	cw = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = cw
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = z
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = z
	cx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cx
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = x
	W = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = W
	X = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = x
	cy = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	cz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	cA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[148])))
	cB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cB
	Y = Fn5817(m, b+12, b+80, cy, cz, cA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150]))) = Y
	if Y == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		v = 0
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	A = 0
	if aa == A {
		ad = A
		goto c
	}
	v = A
b:
	m.G0 = b + 176
	return v
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	v = ad
	goto b
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		v = C
		goto b
	}
	B = -1
	ac = ab + B
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		v = B
		goto b
	}
	ad = B
	goto c
}
func Fn5926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bE, b, bF, aa, ab, as, bG, bH, q, H, bI, bJ, bK, I, at int32
	var J, au, av, aw, ax, K, bL, bM, bN, ay, az, L, ac, bO, bP, bQ int32
	var bR, aA, bS, aB, N, bT, bU, bV, aC, aD, d, ad, aE, aF, aG, bW int32
	var bX, bY, bZ, b0, b1, aH, ae, aI, b2, t, u, aJ, v, i, aK, b3 int32
	var w, aL, aM, r, O, b4, b5, j, aN, aO, aP, b6, b7, aQ, aR, aS int32
	var P, b8, aT, b9, af, Q, R, S, aU, T, c, x, k, l, ca, cb int32
	var aV, cc, ag, aW, ah, aX, aY, ai, U, aj, aZ, cd, ce, cf, a0, a1 int32
	var a2, a3, a4, a5, V, W, a6, cg, ch, ci, cj, n, a7, a8, a9, ba int32
	var ck, ak, cl, y, bb, bc, cm, cn, co, bd, o, cp, cq, al, am, be int32
	var bf, bg, bh, s, z, bi, bj, cr, bk, bl, bm, bn, X, bo, bp, e int32
	var f, g, h, Y, bq, br, A, p, B, C, bs, bt, bu, an, ao, ap int32
	var bv, D, E, F, bw, bx, by, bz, Z, bA, bB, G int32
	var cs, ct, cu, bC, aq, bD int64
	_, _ = bK, bN
	ar = 0
	bE = m.G0
	b = bE - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	bF = m.G1
	cs = *(*int64)(unsafe.Add(a, uint32(bF)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cs
	if l3 == ar {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aa < 0 {
		goto b
	}
	if aa == 0 {
		goto q
	}
	switch l2 {
	case 0:
		goto r
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 5609
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K + 95378
	bL = m.G10
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, K+94797, b)
	a = m.M
b:
	bu = m.G1
	Fn5816(m, bu+5603, 211, bu+2650)
	a = m.M
	G = 0
c:
	m.G0 = b + 80
	return G
s:
	if E == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	if D == 0 {
		goto h
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < by {
		goto h
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bz
	if bz != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == 0 {
		G = F
		goto c
	}
	bA = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bA {
		G = F
		goto c
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bB
	if bB != 0 {
		G = F
		goto c
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	G = F
	goto c
i:
	bv = m.G1
	Fn5816(m, bv+5603, ap, bv+2650)
	a = m.M
	D = an
	E = ao
	F = au
	goto s
F:
	L = m.Env.PyLong_FromSsize_t(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = L
	ac = 0
	if L == ac {
		an = ac
		ao = ac
		ap = av
		goto i
	}
	bO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bP = m.G34
	if bO != bP {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[152])))
	aD = bR
	d = L
H:
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ad&1 == 0 {
		goto I
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aE + 1
J:
	v = d
	i = d
K:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	b3 = m.G62
	w = Fn5815(m, b3, b+68, -2147483647)
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	r = 214
	if w != 0 {
		goto L
	}
	e = 0
	f = aK
	g = r
	h = i
a:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if Y == 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < bq {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = br
	if br != 0 {
		A = e
		p = f
		B = g
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
	A = e
	p = f
	B = g
	C = h
d:
	if p == 0 {
		goto j
	}
	bs = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bs {
		goto j
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bt
	if bt != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	an = A
	ao = C
	ap = B
	goto i
M:
	if q == 0 {
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto b
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
k:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	av = 213
	aw = m.Env.PyObject_Size(m, J)
	a = m.M
	if aw != -1 {
		goto F
	}
	ax = 0
	an = ax
	ao = ax
	ap = av
	goto i
q:
	if l2 != 1 {
		goto E
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = at + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	J = I
	goto k
r:
	bG = m.G1
	bH = Fn5894(m, l3, l1+l2<<2, b+64, b+60, l2, aa, bG+5609)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bH < 0 {
		goto M
	}
	if l2 != 0 {
		J = q
		goto k
	}
	if q != 0 {
		J = q
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 5609
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 95378
	bI = m.G10
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, H+94797, b+32)
	a = m.M
	goto b
D:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < as {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = as + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	goto r
e:
	if t != 0 {
		v = t
		i = u
		goto K
	}
	aJ = 0
	e = aJ
	f = aJ
	g = 214
	h = u
	goto a
P:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if aF != 0 {
		goto Q
	}
	ae = aH
R:
	aI = base.I32_div_s(ae, int32(2))
	b2 = m.Env.PyLong_FromLong(m, aI-base.B2i32(ae < aI<<1))
	a = m.M
	t = b2
	u = d
	goto e
S:
	b1 = m.Env.PyNumber_FloorDivide(m, N, aC)
	a = m.M
	t = b1
	u = N
	goto e
G:
	aA = 0
	bS = Fn5921(m, b+76)
	a = m.M
	if !(aA <= bS) {
		aB = 0
		e = aB
		f = aA
		g = 213
		h = aB
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	bT = *(*int32)(unsafe.Add(a, uint32(N)+4))
	bU = m.G34
	bV = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[152])))
	if bT != bU {
		goto S
	}
	aD = aC
	d = N
	goto H
I:
	aF = ad & 2
	aG = int32(uint32(ad) >> 3)
	if aG == 1 {
		goto P
	}
	if aG != 2 {
		goto T
	}
	ct = int64(*(*uint32)(unsafe.Add(a, uint32(d)+16)))
	cu = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	bC = ct<<30 | cu
	if aF != 0 {
		goto U
	}
	aq = bC
V:
	bD = base.I64_div_s(aq, int64(2))
	bW = m.Env.PyLong_FromLongLong(m, bD-base.I64_extend_i32_u(base.B2i32(aq < bD<<1)))
	a = m.M
	t = bW
	u = d
	goto e
T:
	bX = m.G34
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+48))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+116))
	b0 = m.T0[bZ].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	t = b0
	u = d
	goto e
U:
	aq = 0 - bC
	goto V
Q:
	ae = 0 - aH
	goto R
L:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	j = Fn5815(m, b5, b+68, -2147483647)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
u:
	if j == 0 {
		e = O
		f = 0
		g = r
		h = i
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b6 = m.G30
	if aP == b6 {
		goto W
	}
	b7 = m.G31
	if aP != b7 {
		goto X
	}
W:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if aQ <= 1073741823 {
		goto Y
	}
	T = 0
	c = j
	x = 0
l:
	k = 0
	l = T
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	if x != 0 {
		goto Z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cb = m.G30
	aV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca != cb {
		goto aa
	}
	if aV <= l {
		goto f
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(cc+l<<2)))
	aW = *(*int32)(unsafe.Add(a, uint32(ag)))
	if aW < 1073741824 {
		aY = aW
		ai = ag
		goto v
	}
	U = ag
w:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = U
	V = U
	W = l + 1
ab:
	a6 = m.G5
	if V == a6 {
		n = a6
		goto n
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+4))
	ch = m.G34
	if cg == ch {
		n = V
		goto n
	}
	ci = Fn5921(m, b+76)
	a = m.M
	if 0 <= ci {
		goto ac
	}
	e = k
	f = c
	g = r
	h = i
	goto a
x:
	if 1073741823 < af {
		T = Q
		c = R
		x = S
		goto l
	}
	aU = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		T = Q
		c = R
		x = S
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	T = Q
	c = R
	x = S
	goto l
X:
	P = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if P != 0 {
		goto ad
	}
	e = O
	f = 0
	g = r
	h = i
	goto a
Y:
	aR = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	aS = 0
	af = aR
	Q = aS
	R = j
	S = aS
	goto x
ad:
	b8 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	if aT == 0 {
		e = O
		f = P
		g = r
		h = i
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(j)))
	af = b9
	Q = -1
	R = P
	S = aT
	goto x
f:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	a2 = m.G5
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < a3 {
		a5 = a2
		goto ae
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	a5 = a4
ae:
	D = k
	E = i
	F = a5
	goto s
Z:
	aj = m.T0[x].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = aj
	if aj != 0 {
		V = aj
		W = l
		goto ab
	}
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto f
	}
	cd = m.G25
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	cf = Fn5842(m, aZ, ce)
	a = m.M
	if cf != 0 {
		goto af
	}
	e = k
	f = c
	g = r
	h = i
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(ai))) = aY + 1
	U = ai
	goto w
aa:
	if aV <= l {
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aX = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < aX {
		U = ah
		goto w
	}
	aY = aX
	ai = ah
	goto v
af:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
n:
	if k == 0 {
		goto o
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a7 {
		goto o
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a8
	if a8 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	a9 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a9
	ba = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[154])))
	ak = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[132])))
	cl = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, ck, ak, cl)
	a = m.M
	if y == a9 {
		goto ag
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		o = y
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 1
	o = y
z:
	cp = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cq = m.G21
	if cp == cq {
		goto ah
	}
	s = 0
	z = o
	bi = -2147483646
	bj = b + 68
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s
	cr = Fn5815(m, z, bj, bi)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cr
	if s == 0 {
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto p
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
p:
	bm = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bm {
		goto A
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bn
	if bn != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if X != 0 {
		goto aj
	}
	A = n
	p = c
	B = 215
	C = i
	goto d
ac:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+76))
	n = cj
	goto n
ag:
	bc = m.Env.PyErr_Occurred(m)
	a = m.M
	if bc == 0 {
		goto B
	}
	cm = m.G15
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = m.Env.PyErr_GivenExceptionMatches(m, bc, cn)
	a = m.M
	if co != 0 {
		goto ak
	}
	e = n
	f = c
	g = 215
	h = i
	goto a
B:
	bd = Fn5825(m, ak)
	a = m.M
	if bd != 0 {
		o = bd
		goto z
	}
	e = n
	f = c
	g = 215
	h = i
	goto a
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
ah:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = *(*int32)(unsafe.Add(a, uint32(o)+12))
	be = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741823 < be {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(am))) = be + 1
al:
	bf = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < bf {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = bf + 1
am:
	bg = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	s = am
	z = al
	bi = 3
	bj = b + 64
	goto ai
aj:
	bo = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bo {
		k = n
		l = W
		goto m
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bp
	if bp != 0 {
		k = n
		l = W
		goto m
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	k = n
	l = W
	goto m
}
func Fn6530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bF, b, ah, bG, A, ai, R, aj, S, ak, T, bH, bI, U, al, V int32
	var am, B, bJ, bK, bL, W, bM, bN, an, X, Y, ao, bO, ap, aq, Z int32
	var o, p, bP, bQ, bR, bS, ar, as, at, bT, aa, bU, u, au, av, bV int32
	var bW, bX, aw, g, bY, ax, bZ, ay, b0, b1, h, az, aA, aB, b2, b3 int32
	var ab, ac, aC, aD, aE, aF, q, aG, v, aH, aI, c, aJ, aK, aL, aM int32
	var b4, b5, b6, b7, aN, aO, b8, aP, C, b9, ca, cb, aQ, f, cc, aR int32
	var cd, aS, ce, cf, j, ad, ae, r, aT, aU, cg, D, ch, ci, cj, aV int32
	var i, aW, aX, af, ck, cl, cm, aY, cn, co, aZ, a0, a1, a2, a3, w int32
	var a4, a5, a6, a7, a8, cp, cq, x, a9, ba, bb, ag, bc, bd, be, bf int32
	var bg, bh, bi, bj, E, F, G, bk, bl, H, I, J, K, bm, bn, k int32
	var l, n, bo, bp, bq, br, bs, d, e, bt, s, t, bu, bv, L, bw int32
	var bx, N, by, bz, y, O, cr, cs, ct, P, bA, bB, Q, bC, bD, bE int32
	var z int32
	var cu int64
	_, _ = bL, ct
	bF = m.G0
	b = bF - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	ah = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	cu = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[156])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cu
	if l3 == 0 {
		goto m
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto m
	}
	ai = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto n
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 61854
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 24961
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, B+94797, b)
	a = m.M
d:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if Q == 0 {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bC {
		goto g
	}
	bD = bC + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bD
	if bD != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	bE = m.G1
	Fn6298(m, bE+61827, 1329, bE+1266)
	a = m.M
	z = 0
e:
	m.G0 = b + 112
	return z
c:
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if P == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bA {
		goto d
	}
	bB = bA + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bB
	if bB != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 61854
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24961
	cr = m.G10
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	ct = m.Env.PyErr_Format(m, cs, O+94797, b+32)
	a = m.M
	goto c
G:
	y = o + 2
	goto b
H:
	y = o + 3
	goto b
f:
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bT = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[157])))
	aa = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[158])))
	bU = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, aa, bU)
	a = m.M
	if u == 0 {
		goto I
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		g = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = au + 1
	g = u
o:
	bY = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[159])))
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if ay == 0 {
		goto J
	}
	b0 = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	h = b0
K:
	if h != 0 {
		goto L
	}
	az = 0
	H = g
	I = az
	J = az
	K = 1332
M:
	bm = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bm {
		k = I
		l = J
		n = K
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bn
	if bn != 0 {
		k = I
		l = J
		n = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	k = I
	l = J
	n = K
h:
	if k == 0 {
		d = l
		e = n
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bo {
		d = l
		e = n
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bp
	if bp != 0 {
		d = l
		e = n
		goto a
	}
	bq = k
	br = l
	bs = n
N:
	m.Env.X_Py_Dealloc(m, bq)
	a = m.M
	d = br
	e = bs
a:
	bt = m.G1
	Fn6298(m, bt+61827, e, bt+1266)
	a = m.M
	s = 0
	t = d
p:
	if t == 0 {
		goto i
	}
	bu = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bu {
		goto i
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bv
	if bv != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if L == 0 {
		goto j
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto j
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if N == 0 {
		z = s
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < by {
		z = s
		goto e
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bz
	if bz != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	z = s
	goto e
q:
	an = (2 - l2) & 3
	if an == 0 {
		Z = l2
		goto O
	}
	X = l2
	Y = b + 64 + l2<<2
	ao = an
P:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		y = X
		goto b
	}
	ap = X + 1
	aq = ao + -1
	if aq != 0 {
		X = ap
		Y = Y + 4
		ao = aq
		goto P
	}
	Z = ap
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = Z
	p = b + 64 + Z<<2
Q:
	bP = *(*int32)(unsafe.Add(a, uint32(p)))
	if bP == 0 {
		y = o
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bQ != 0 {
		goto R
	}
	y = o + 1
	goto b
D:
	W = 0
	bM = m.G1
	bN = Fn6398(m, l3, ai, b+80, W, b+64, l2, A, bM+61854, W)
	a = m.M
	if bN < W {
		goto c
	}
	goto q
m:
	if l2 != 2 {
		goto F
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < am {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = am + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = V
	goto f
n:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	T = 0
	bH = m.G1
	bI = Fn6398(m, l3, ai, b+80, T, b+64, l2, A, bH+61854, T)
	a = m.M
	if bI < T {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
E:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	goto n
R:
	bR = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bR == 0 {
		goto G
	}
	bS = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bS == 0 {
		goto H
	}
	ar = o + 4
	if ar != 2 {
		o = ar
		p = p + 16
		goto Q
	}
	goto f
k:
	d = 0
	e = 1332
	goto a
I:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto W
	}
	bV = m.G15
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, av, bW)
	a = m.M
	if bX == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aw = Fn6301(m, aa)
	a = m.M
	if aw == 0 {
		goto k
	}
	g = aw
	goto o
J:
	b1 = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	h = b1
	goto K
L:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b3 = m.G21
	if b2 == b3 {
		goto X
	}
	q = 0
	aG = b + 84
	v = h
	aH = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = q
	aI = 0
	c = Fn6282(m, v, aG, aH, aI)
	a = m.M
	if q == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
s:
	if c == 0 {
		goto k
	}
	b4 = m.G12
	if c == b4 {
		goto t
	}
	b5 = m.G11
	if c == b5 {
		goto t
	}
	b6 = m.G5
	if c != b6 {
		goto Z
	}
t:
	b7 = m.G12
	aO = base.B2i32(c == b7)
aa:
	if aO == 0 {
		goto ab
	}
	b8 = m.G1
	aP = 1335
	C = m.Env.PyObject_Repr(m, at)
	a = m.M
	if C == 0 {
		d = c
		e = aP
		goto a
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[160])))
	ca = *(*int32)(unsafe.Add(a, uint32(C)+4))
	cb = m.G20
	if ca == cb {
		f = C
		goto ac
	}
	aQ = Fn6400(m, C, b9)
	a = m.M
	if aQ == 0 {
		d = c
		e = aP
		goto a
	}
	f = aQ
ac:
	cc = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[161])))
	cd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(cd)+72))
	if aS == 0 {
		goto ad
	}
	ce = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, c, aR)
	a = m.M
	j = ce
ae:
	ad = 1336
	if j != 0 {
		goto af
	}
	bi = 0
	bj = ad
ag:
	E = bi
	F = 0
	G = bj
u:
	bk = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bk {
		goto v
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bl
	if bl != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if E == 0 {
		k = F
		l = c
		n = G
		goto h
	}
	H = E
	I = F
	J = c
	K = G
	goto M
X:
	ab = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aC {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aC + 1
ah:
	aD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aD {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aD + 1
ai:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto w
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	q = ac
	aG = b + 80
	v = ab
	aH = 2
	goto Y
Z:
	aN = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aN {
		aO = aN
		goto aa
	}
	d = c
	e = 1333
	goto a
x:
	E = 0
	F = r
	G = ad
	goto u
ab:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		s = bf
		t = c
		goto p
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	s = bh
	t = c
	goto p
ad:
	cf = m.Env.PyObject_GetAttr(m, c, aR)
	a = m.M
	j = cf
	goto ae
af:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = 0
	r = Fn6282(m, j, b+80|4, -2147483648, ae)
	a = m.M
	if r == ae {
		E = j
		F = ae
		G = ad
		goto u
	}
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	cg = m.G1
	D = m.Env.PyObject_Repr(m, r)
	a = m.M
	if D == 0 {
		goto x
	}
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[160])))
	ci = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cj = m.G20
	if ci == cj {
		i = D
		goto aj
	}
	aV = Fn6400(m, D, ch)
	a = m.M
	if aV == 0 {
		goto x
	}
	i = aV
aj:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto z
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	af = m.G1
	ck = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ck
	cl = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = cl
	cm = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = cm
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = i
	cn = *(*int32)(unsafe.Add(a, uint32(f)+8))
	co = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	a0 = 25
	a1 = 31
	a2 = 2
	a3 = 7
	w = Fn6401(m, b+80, 5, cn+co+59, aZ<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aZ)>>(uint(a2)%32))&a3|(aY<<(uint(a0)%32)>>(uint(a1)%32)+int32(uint32(aY)>>(uint(a2)%32))&a3))
	a = m.M
	if w == 0 {
		bi = i
		bj = 1335
		goto ag
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto A
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
A:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto B
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	cp = m.G24
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	x = Fn6282(m, cq, b+76, -2147483647, a8)
	a = m.M
	a9 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a9 {
		goto C
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ba
	if ba != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
C:
	bb = 1334
	if x == 0 {
		d = c
		e = bb
		goto a
	}
	ag = 0
	Fn6335(m, x, ag, ag, ag)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < bc {
		d = c
		e = bb
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bd
	be = 1334
	if bd != 0 {
		d = c
		e = be
		goto a
	}
	bq = x
	br = c
	bs = be
	goto N
}
func Fn6537(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, by, b, ac, E, F, ad, G, ae, H, bz, bA, af, bB, ag, bC int32
	var ah, I, ai, bD, aj, bE, ak, J, bF, t, bG, bH, bI, u, al, am int32
	var v, an, K, L, ao, bJ, ap, bK, aq, ar, bL, as, bM, at, N, O int32
	var bN, au, c, bO, av, bP, k, bQ, aw, ax, ay, bR, bS, bT, w, az int32
	var aA, x, aB, aC, aD, bU, e, aE, bV, P, bW, l, aF, aG, bX, bY int32
	var bZ, aH, h, aI, Q, aJ, aK, aL, aM, aN, aO, aP, aQ, b0, R, b1 int32
	var n, aR, aS, b2, b3, b4, aT, S, b5, b6, f, b7, b8, T, U, aU int32
	var aV, aW, aX, aY, o, V, aZ, a0, p, a1, a2, W, a3, a4, a5, g int32
	var b9, a6, ca, a7, cb, cc, a8, a9, ba, X, bb, Y, cd, i, bc, ce int32
	var cf, y, bd, be, bf, bg, bh, bi, bj, bk, bl, bm, bn, z, A, bo int32
	var bp, Z, aa, d, bq, ab, br, q, r, bs, bt, j, B, bu, bv, C int32
	var bw, bx, s int32
	var cg, ch int64
	_, _, _ = bI, bQ, bT
	D = 0
	by = m.G0
	b = by - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ac = m.G1
	cg = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cg
	ch = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[166])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == D {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto d
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 16853
	bQ = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	aw = k + 7248
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aw
	if l2 < 1 {
		goto G
	}
	ax = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ax
	if l2 < 1 {
		goto I
	}
	ay = k + 24961
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ay
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, k+94797, b)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto e
	}
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto e
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto f
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
f:
	aD = m.G1
	Fn6298(m, aD+16826, 1382, aD+1266)
	a = m.M
	s = 0
c:
	m.G0 = b + 96
	return s
m:
	if e != 0 {
		goto K
	}
	d = 1389
a:
	bq = m.G1
	Fn6298(m, bq+16826, d, bq+1266)
	a = m.M
	ab = 0
	br = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if br == ab {
		j = ab
		goto g
	}
	q = br
	r = ab
n:
	bs = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bs {
		j = r
		goto g
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bt
	if bt != 0 {
		j = r
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	j = r
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		s = j
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bw {
		s = j
		goto c
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bx
	if bx != 0 {
		s = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = j
	goto c
L:
	bU = m.Env.PyObject_GetAttr(m, c, au)
	a = m.M
	e = bU
	goto m
i:
	bN = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[167])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if av == 0 {
		goto L
	}
	bP = m.T0[av].(func(*base.Module, int32, int32) int32)(m, c, au)
	a = m.M
	e = bP
	goto m
j:
	switch l2 + -1 {
	case 0:
		K = D
		goto o
	case 1:
		goto M
	default:
		goto D
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if u == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = am
	if am != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto b
k:
	H = 0
	bz = m.G1
	bA = Fn6398(m, l3, l1+l2<<2, b+64, H, b+80, l2, E, bz+16853, H)
	a = m.M
	if bA < H {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af != 0 {
		I = af
		goto N
	}
	bB = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < ag {
		goto O
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = ag + 1
O:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ah
	I = ah
N:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ai != 0 {
		J = ai
		goto P
	}
	bD = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aj {
		goto Q
	}
	bE = m.G11
	*(*int32)(unsafe.Add(a, uint32(bE))) = aj + 1
Q:
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ak
	J = ak
P:
	if l2 != 0 {
		N = I
		O = J
		goto i
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bF != 0 {
		N = I
		O = J
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 16853
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 95378
	bG = m.G10
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, t+94797, b+32)
	a = m.M
	goto d
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto k
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
o:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if K != 0 {
		ar = K
		goto U
	}
	bJ = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < ap {
		goto V
	}
	bK = m.G5
	*(*int32)(unsafe.Add(a, uint32(bK))) = ap + 1
V:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aq
	ar = aq
U:
	bL = m.G11
	as = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < as {
		goto W
	}
	bM = m.G11
	*(*int32)(unsafe.Add(a, uint32(bM))) = as + 1
W:
	at = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = at
	N = ar
	O = at
	goto i
M:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < an {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = an + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = v
	K = v
	goto o
E:
	aw = k + 7675
	goto F
G:
	ax = 1
	goto H
I:
	ay = k + 95378
	goto J
K:
	aE = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[157])))
	P = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[168])))
	bW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bV, P, bW)
	a = m.M
	if l == 0 {
		goto Y
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		h = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
	h = l
p:
	aI = Fn6411(m, e, h)
	a = m.M
	if 0 <= aI {
		goto Z
	}
	Q = h
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	aL = 1389
	if Q == 0 {
		d = aL
		goto a
	}
	z = aL
	A = Q
ab:
	bo = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bo {
		d = z
		goto a
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bp
	if bp != 0 {
		d = z
		goto a
	}
	Z = z
	aa = A
r:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	d = Z
	goto a
Z:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto s
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if aI == 0 {
		goto ac
	}
	aQ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[157])))
	R = *(*int32)(unsafe.Add(a, uint32(aQ)+uint32(_consts[170])))
	b1 = *(*int32)(unsafe.Add(a, uint32(R)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, b0, R, b1)
	a = m.M
	if n == 0 {
		goto ad
	}
	aR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aR {
		g = n
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aR + 1
	g = n
u:
	b9 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[167])))
	ca = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(ca)+76))
	if a7 == 0 {
		goto ae
	}
	cb = m.T0[a7].(func(*base.Module, int32, int32, int32) int32)(m, c, a6, g)
	a = m.M
	a8 = cb
af:
	if 0 <= a8 {
		goto ag
	}
	z = 1390
	A = g
	goto ab
Y:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ah
	}
	bX = m.G15
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_GivenExceptionMatches(m, aG, bY)
	a = m.M
	if bZ == 0 {
		goto ai
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aH = Fn6301(m, P)
	a = m.M
	if aH != 0 {
		h = aH
		goto p
	}
ai:
	Q = 0
	goto aa
ac:
	S = 1392
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[169])))
	f = Fn6279(m, b6)
	a = m.M
	if f == 0 {
		d = S
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b8 = m.G21
	if b7 == b8 {
		goto aj
	}
	aY = b + 68
	o = f
	V = 0
	aZ = -2147483648
ak:
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = V
	p = Fn6282(m, o, aY, aZ, a0)
	a = m.M
	Fn6265(m, V)
	a = m.M
	a1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p == 0 {
		d = S
		goto a
	}
	W = 0
	Fn6335(m, p, W, W, W)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		d = S
		goto a
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	a5 = 1392
	if a4 == 0 {
		Z = a5
		aa = p
		goto r
	}
	d = a5
	goto a
ad:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto w
	}
	b2 = m.G15
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_GivenExceptionMatches(m, aS, b3)
	a = m.M
	if b4 != 0 {
		goto al
	}
	d = 1390
	goto a
w:
	aT = Fn6301(m, R)
	a = m.M
	if aT != 0 {
		g = aT
		goto u
	}
	d = 1390
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
aj:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aU {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aU + 1
am:
	aV = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aV {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aV + 1
an:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	aY = b + 64
	o = T
	V = U
	aZ = 1
	goto ak
ae:
	cc = m.Env.PyObject_SetAttr(m, c, a6, g)
	a = m.M
	a8 = cc
	goto af
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a9 {
		goto y
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ba
	if ba != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	X = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < X {
		Y = X
		goto ao
	}
	bb = X + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	Y = bb
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	cd = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[171])))
	if i == 0 {
		goto ap
	}
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bc + 1
aq:
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[172])))
	y = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483646), i)
	a = m.M
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bd {
		goto z
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = be
	if be != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto A
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	if y != 0 {
		goto ar
	}
	d = 1393
	goto a
ap:
	if Y <= 1073741823 {
		goto as
	}
	d = 1393
	goto a
ar:
	bh = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bh {
		goto B
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	if bi != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	bj = m.G5
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < bk {
		q = c
		r = bj
		goto n
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = bk + 1
	q = c
	r = bl
	goto n
as:
	bm = Y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bm
	bn = 1393
	if bm != 0 {
		d = bn
		goto a
	}
	Z = bn
	aa = c
	goto r
}
func Fn6548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, aa, bt, C, ab, N, ac, O, ad, P, bu, bv, Q, ae, R int32
	var af, D, bw, bx, by, S, bz, bA, ag, T, U, ah, bB, ai, aj, V int32
	var p, q, bC, bD, bE, bF, ak, al, bG, bH, bI, W, bJ, u, am, an int32
	var bK, bL, bM, ao, e, bN, ap, bO, aq, bP, bQ, d, ar, r, as, at int32
	var au, bR, X, bS, v, av, aw, bT, bU, bV, ax, c, ay, bW, az, aA int32
	var aB, E, bX, bY, aC, aD, bZ, b0, b1, b2, i, b3, b4, f, aE, aF int32
	var aG, aH, b5, F, b6, b7, b8, aI, g, aJ, b9, ca, aK, cb, cc, aL int32
	var aM, aN, aO, aP, w, aQ, aR, aS, aT, cd, ce, Y, Z, aU, aV, aW int32
	var aX, aY, s, x, aZ, a0, G, a1, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var ba, bb, h, j, k, bc, bd, y, z, be, bf, l, n, bg, bh, o int32
	var bi, t, H, bj, bk, I, bl, bm, A, J, cf, cg, ch, K, bn, bo int32
	var L, bp, bq, br, B int32
	var ci int64
	_, _ = by, ch
	bs = m.G0
	b = bs - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	aa = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bt
	ci = *(*int64)(unsafe.Add(a, uint32(aa)+uint32(_consts[174])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ci
	if l3 == 0 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto n
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto o
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 24961
	bw = m.G10
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, D+94797, b)
	a = m.M
e:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bp {
		goto h
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bq
	if bq != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
h:
	br = m.G1
	Fn6298(m, br+73207, 1604, br+1266)
	a = m.M
	B = 0
f:
	m.G0 = b + 96
	return B
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 24961
	cf = m.G10
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, J+94797, b+32)
	a = m.M
	goto d
K:
	A = p + 2
	goto b
L:
	A = p + 3
	goto b
g:
	al = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bI = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[157])))
	W = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[175])))
	bJ = *(*int32)(unsafe.Add(a, uint32(W)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bI, W, bJ)
	a = m.M
	if u == 0 {
		goto M
	}
	am = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < am {
		e = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = am + 1
	e = u
p:
	bN = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[176])))
	bO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aq == 0 {
		goto N
	}
	bP = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bP
O:
	ar = 1605
	r = 0
	if d == r {
		h = e
		j = ar
		k = r
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	au = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[157])))
	X = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[177])))
	bS = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bR, X, bS)
	a = m.M
	if v == 0 {
		goto P
	}
	av = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < av {
		c = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = av + 1
	c = v
r:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+87)))
	if bW&1 == 0 {
		goto Q
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		i = c
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = az + 1
	i = c
i:
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[178])))
	f = m.Env.PyObject_Format(m, i, b4)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if f != 0 {
		goto R
	}
	h = c
	j = 1606
	k = r
c:
	bc = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bc {
		goto t
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bd
	if bd != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if d == 0 {
		l = j
		n = k
		goto j
	}
	y = j
	z = k
u:
	be = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < be {
		l = y
		n = z
		goto j
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bf
	if bf != 0 {
		l = y
		n = z
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	l = y
	n = z
j:
	if n == 0 {
		o = l
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bg {
		o = l
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bh
	if bh != 0 {
		o = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	o = l
a:
	bi = m.G1
	Fn6298(m, bi+73207, o, bi+1266)
	a = m.M
	t = 0
v:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto k
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		B = t
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		B = t
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		B = t
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	B = t
	goto f
w:
	ag = (2 - l2) & 3
	if ag == 0 {
		V = l2
		goto S
	}
	T = l2
	U = b + 56 + l2<<2
	ah = ag
T:
	bB = *(*int32)(unsafe.Add(a, uint32(U)))
	if bB == 0 {
		A = T
		goto b
	}
	ai = T + 1
	aj = ah + -1
	if aj != 0 {
		T = ai
		U = U + 4
		ah = aj
		goto T
	}
	V = ai
S:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = V
	q = b + 56 + V<<2
U:
	bC = *(*int32)(unsafe.Add(a, uint32(q)))
	if bC == 0 {
		A = p
		goto b
	}
	bD = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bD != 0 {
		goto V
	}
	A = p + 1
	goto b
H:
	S = 0
	bz = m.G1
	bA = Fn6398(m, l3, ab, b+80, S, b+56, l2, C, bz+74495, S)
	a = m.M
	if bA < S {
		goto d
	}
	goto w
n:
	if l2 != 2 {
		goto J
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
o:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ad {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ad + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bu = m.G1
	bv = Fn6398(m, l3, ab, b+80, P, b+56, l2, C, bu+74495, P)
	a = m.M
	if bv < P {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto w
I:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto o
V:
	bE = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bE == 0 {
		goto K
	}
	bF = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if bF == 0 {
		goto L
	}
	ak = p + 4
	if ak != 2 {
		p = ak
		q = q + 16
		goto U
	}
	goto g
M:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto x
	}
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, an, bL)
	a = m.M
	if bM != 0 {
		goto aa
	}
	o = 1605
	goto a
x:
	ao = Fn6301(m, W)
	a = m.M
	if ao != 0 {
		e = ao
		goto p
	}
	o = 1605
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
N:
	bQ = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = bQ
	goto O
y:
	y = 1606
	z = 0
	goto u
P:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto ab
	}
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aw, bU)
	a = m.M
	if bV == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	ax = Fn6301(m, X)
	a = m.M
	if ax == 0 {
		goto y
	}
	c = ax
	goto r
Q:
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+48))
	if aA == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+64))
	if aB == 0 {
		goto l
	}
	E = m.T0[aB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if E == 0 {
		goto l
	}
	bX = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bY = m.G34
	if bX == bY {
		i = E
		goto i
	}
	aC = Fn6509(m, E)
	a = m.M
	if aC != 0 {
		i = aC
		goto i
	}
	h = c
	j = 1606
	k = r
	goto c
l:
	aD = 1606
	bZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bZ != 0 {
		h = c
		j = aD
		k = r
		goto c
	}
	b0 = m.G1
	b1 = m.G10
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	m.Env.PyErr_SetString(m, b2, b0+64035)
	a = m.M
	h = c
	j = aD
	k = r
	goto c
R:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto z
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	b5 = m.G1
	F = m.Env.PyObject_Str(m, bG)
	a = m.M
	if F == 0 {
		goto A
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[160])))
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	b8 = m.G20
	if b7 == b8 {
		g = F
		goto ac
	}
	aI = Fn6400(m, F, b6)
	a = m.M
	if aI == 0 {
		goto A
	}
	g = aI
ac:
	aJ = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b9
	ca = *(*int32)(unsafe.Add(a, uint32(aJ)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ca
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	aK = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	cb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cc = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(g)+16))
	aM = 25
	aN = 31
	aO = 2
	aP = 7
	w = Fn6401(m, b+80, 4, cb+cc+34, aL<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aL)>>(uint(aO)%32))&aP|(aK<<(uint(aM)%32)>>(uint(aN)%32)+int32(uint32(aK)>>(uint(aO)%32))&aP))
	a = m.M
	if w != 0 {
		goto ad
	}
	h = g
	j = ar
	k = f
	goto c
A:
	y = 1606
	z = f
	goto u
ad:
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto B
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aR
	if aR != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	cd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ce = m.G21
	if cd == ce {
		goto ae
	}
	aY = b + 72
	s = 0
	x = d
	aZ = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	a0 = 0
	G = Fn6282(m, x, aY, aZ, a0)
	a = m.M
	if s == a0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto D
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
D:
	a5 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
E:
	if G != 0 {
		goto ag
	}
	o = 1605
	goto a
ae:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aU = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aU {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU + 1
ah:
	aV = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aV {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aV + 1
ai:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto F
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	aY = b + 68
	s = Z
	x = Y
	aZ = 3
	goto af
ag:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto G
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
G:
	a9 = m.G5
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ba {
		t = a9
		goto v
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ba + 1
	t = bb
	goto v
}
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bi, b, D, bj, q, U, E, V, F, W, G, X, H, Y, bk, bl int32
	var I, Z, J, aa, K, ab, L, ac, r, bm, bn, bo, bp, bq, ad, ae int32
	var N, af, O, br, ag, ah, P, g, h, bs, bt, bu, bv, ai, aj, d int32
	var ak, bw, bx, Q, al, by, R, bz, j, am, an, bA, bB, bC, ao, e int32
	var bD, bE, S, T, ap, aq, ar, as, k, at, i, au, av, l, aw, ax int32
	var ay, az, bF, bG, c, aA, aB, aC, aD, aE, bH, bI, s, aF, aG, aH int32
	var aI, bJ, aJ, bK, bL, bM, aK, t, aL, bN, aM, bO, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, aW, aX, n, aY, aZ, f, u, a0, a1, v, a2 int32
	var a3, w, a4, a5, x, a6, a7, o, y, bP, bQ, bR, z, a8, a9, A int32
	var ba, bb, B, bc, bd, C, be, bf, bg, p int32
	var bh, bS, bT int64
	_, _ = bo, bR
	bi = m.G0
	b = bi - 112
	m.G0 = b
	bh = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bh
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bh
	D = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bj
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[182])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[183])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto o
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto b
	}
	if q == 0 {
		goto o
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto r
	case 4:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 4
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 11277
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 24961
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, r+94797, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < ba {
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bb
	if bb != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	bg = m.G1
	Fn6578(m, bg+11253, 517, bg+2443)
	a = m.M
	p = 0
d:
	m.G0 = b + 112
	return p
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 4
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 11277
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bP = m.G10
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, y+94797, b+32)
	a = m.M
	goto b
I:
	o = h + 2
	goto a
J:
	o = h + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ak + 1
K:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	al = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[184])))
	R = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[185])))
	bz = *(*int32)(unsafe.Add(a, uint32(R)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, by, R, bz)
	a = m.M
	if j == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		e = j
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = am + 1
	e = j
s:
	bD = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bE = m.G21
	if bD == bE {
		goto M
	}
	k = e
	at = b + 68
	i = 0
	au = -2147483648
N:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = av
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	l = Fn6570(m, k, at, au)
	a = m.M
	if i == av {
		goto i
	}
	aw = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aw {
		goto i
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ax
	if ax != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	ay = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
t:
	if l == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	c = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483645), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	aC = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	if c == 0 {
		goto O
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Q
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	s = m.Env.PyObject_VectorcallMethod(m, bI, b+64, int32(-2147483644), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if s != 0 {
		goto Q
	}
	aW = 520
R:
	aX = m.G1
	Fn6578(m, aX+11253, aW, aX+2443)
	a = m.M
	n = 0
x:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		f = n
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		f = n
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = n
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
l:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		p = f
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a6 {
		p = f
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a7
	if a7 != 0 {
		p = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = f
	goto d
y:
	ad = 0
	ae = (ad - l2) & 3
	if ae == ad {
		P = l2
		goto S
	}
	N = b + 96 + l2<<2
	af = ae
	O = l2
T:
	br = *(*int32)(unsafe.Add(a, uint32(N)))
	if br == 0 {
		o = O
		goto a
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		N = N + 4
		af = ah
		O = ag
		goto T
	}
	P = ag
S:
	if uint32(l2+-1) < 3 {
		goto e
	}
	g = b + 96 + P<<2
	h = P
U:
	bs = *(*int32)(unsafe.Add(a, uint32(g)))
	if bs == 0 {
		o = h
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bt != 0 {
		goto V
	}
	o = h + 1
	goto a
F:
	bp = m.G1
	bq = Fn6669(m, l3, U, b+64, b+96, l2, q, bp+11277)
	a = m.M
	if bq < 0 {
		goto b
	}
	goto y
o:
	if l2 != 4 {
		goto H
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = L
	goto e
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = H
	bk = m.G1
	bl = Fn6669(m, l3, U, b+64, b+96, l2, q, bk+11277)
	a = m.M
	if bl < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	goto p
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = F
	goto q
G:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	goto r
V:
	bu = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if bu == 0 {
		goto I
	}
	bv = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bv == 0 {
		goto J
	}
	ai = 4
	aj = h + ai
	if aj != ai {
		g = g + 16
		h = aj
		goto U
	}
	goto e
z:
	f = 0
	goto k
O:
	aV = m.G1
	Fn6578(m, aV+11253, 519, aV+2443)
	a = m.M
	goto z
j:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto A
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aU = m.G1
	Fn6578(m, aU+11253, 519, aU+2443)
	a = m.M
	goto z
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ae
	}
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, an, bB)
	a = m.M
	if bC == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	ao = Fn6571(m, R)
	a = m.M
	if ao == 0 {
		goto j
	}
	e = ao
	goto s
M:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ap = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ap {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ap + 1
af:
	aq = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aq + 1
ag:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	k = S
	at = b + 64
	i = T
	au = 1
	goto N
Q:
	aH = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aH {
		goto C
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aI
	if aI != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
C:
	bJ = m.G9
	aJ = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aJ {
		goto ah
	}
	bK = m.G9
	*(*int32)(unsafe.Add(a, uint32(bK))) = aJ + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[188])))
	aK = m.G9
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	t = m.Env.PyObject_VectorcallMethod(m, bM, b+64, int32(-2147483644), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		goto D
	}
	bN = m.G9
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(bN))) = aM
	if aM != 0 {
		goto D
	}
	bO = m.G9
	m.Env.X_Py_Dealloc(m, bO)
	a = m.M
D:
	if t == 0 {
		aW = 521
		goto R
	}
	aN = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aP = m.G5
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if 1073741823 < aQ {
		n = aP
		goto x
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ + 1
	n = aR
	goto x
}
func Fn7220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, bj, b, c, bk, P, Q, V, bl, bm, j, B, bn, bo, bp, C int32
	var W, k, X, D, Y, bq, Z, aa, t, br, E, bs, bt, bu, ab, ac int32
	var bv, ad, ae, af, ag, ah, ai, aj, ak, d, al, F, am, l, bw, bx int32
	var G, an, ao, ap, aq, ar, H, as, by, at, au, h, bz, bA, av, aw int32
	var ax, ay, i, az, aA, bB, u, bC, bD, bE, bF, bG, v, aB, aC, aD int32
	var bH, R, bI, w, aE, x, I, aF, aG, aH, aI, bJ, bK, bL, aJ, e int32
	var bM, aK, bN, aL, bO, bP, g, J, aM, bQ, n, bR, S, bS, aN, bT int32
	var T, bU, bV, bW, bX, bY, bZ, b0, b1, y, b2, aO, aP, b3, b4, b5 int32
	var aQ, aR, b6, aS, f, aT, aU, K, U, b7, b8, b9, aV, aW, ca, cb int32
	var o, aX, aY, aZ, a0, a1, cc, cd, a2, a3, a4, a5, a6, a7, a8, a9 int32
	var L, ba, bb, p, q, bc, r, s, bd, be, N, bf, bg, bh, bi, z int32
	var ce, O int64
	_, _, _, _ = bp, br, bu, bz
	A = 0
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == A {
		z = A
		goto e
	}
	bk = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ce
	if l3 == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto b
	}
	if P == 0 {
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
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 23108
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 95378
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, E+94797, b)
	a = m.M
b:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto l
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ak = m.G1
	Fn7008(m, ak+23078, 255, ak+4278)
	a = m.M
	z = A
e:
	m.G0 = b + 80
	return z
f:
	bd = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
g:
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bh {
		z = s
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bi
	if bi != 0 {
		z = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	z = s
	goto e
c:
	bc = m.G1
	Fn7008(m, bc+23078, q, bc+4278)
	a = m.M
	r = p
	s = 0
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		l = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < am {
		l = F
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = am + 1
	l = F
o:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	G = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483646), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if G != 0 {
		goto E
	}
	p = d
	q = 275
	goto c
q:
	bv = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ad = m.T0[bv].(func(*base.Module, int32, int32) int32)(m, D, 0)
	a = m.M
	if ad != 0 {
		d = ad
		goto n
	}
	ae = 255
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		p = af
		q = ae
		goto c
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	p = ah
	q = ae
	goto c
F:
	if j == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
h:
	X = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[190])))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[191])))
	if Y < 1 {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bq != 12 {
		goto q
	}
	Z = m.G1
	aa = Y + -1
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[191]))) = aa
	t = *(*int32)(unsafe.Add(a, uint32(Z+889188+aa<<2)+3472))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(t))) = 0
	br = m.Env.PyObject_Init(m, t, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, t)
	a = m.M
	d = t
	goto n
j:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	k = C
	goto h
k:
	bl = m.G1
	bm = Fn7196(m, l3, l1+l2<<2, b+64, c, b+60, l2, P, bl+23108, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bm < 0 {
		goto F
	}
	if l2 != 0 {
		k = j
		goto h
	}
	if j != 0 {
		k = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 23108
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, B+94797, b+32)
	a = m.M
	goto b
C:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Q
	goto k
E:
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
r:
	ar = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[193])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[194])))
	if as < 1 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if by != 36 {
		goto s
	}
	at = m.G1
	au = as + -1
	*(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[194]))) = au
	h = *(*int32)(unsafe.Add(a, uint32(at+889188+au<<2)+3508))
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	O = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(h))) = O
	bz = m.Env.PyObject_Init(m, h, H)
	a = m.M
	m.Env.PyObject_GC_Track(m, h)
	a = m.M
	i = h
I:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = az + 1
J:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
K:
	bB = m.G2
	u = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[195])))
	bD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[196])))
	bE = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[197])))
	bF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[198])))
	bG = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[199])))
	v = Fn7207(m, bC, bB+3795, bD, i, bE, bF, bG)
	a = m.M
	if v == 0 {
		x = i
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto t
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
t:
	aD = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[200])))
	R = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[201])))
	bI = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bH, R, bI)
	a = m.M
	if w == 0 {
		goto L
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		e = w
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aE + 1
	e = w
u:
	bM = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[202])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aL == 0 {
		goto M
	}
	bO = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, e, aK)
	a = m.M
	g = bO
N:
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto O
	}
	if 1073741823 < J {
		goto v
	}
	aM = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bQ = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[203])))
	if n == 0 {
		goto w
	}
	bR = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[204])))
	if S == 4 {
		goto P
	}
	switch S + -128 {
	case 0:
		goto Q
	case 1:
		goto w
	case 2:
		goto R
	default:
	}
	switch S + -1 {
	case 0:
		goto S
	default:
	case 2:
		goto T
	}
w:
	b1 = m.G0
	y = b1 - 16
	m.G0 = y
	b2 = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[205])))
	if aO != 0 {
		aQ = aO
		goto U
	}
	aP = 0
	b3 = Fn7223(m)
	a = m.M
	if b3 < aP {
		aS = aP
		goto V
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[205])))
	aQ = b5
U:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = aR
	b6 = Fn7000(m, aQ, y+12, -2147483647, aR)
	a = m.M
	aS = b6
V:
	m.G0 = y + 16
	f = aS
d:
	if f == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aT = b + 64 | 4
	aU = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[206])))
	U = *(*int32)(unsafe.Add(a, uint32(K)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[207])))
	if U != b7 {
		goto X
	}
	aV = 24
Y:
	aW = *(*int32)(unsafe.Add(a, uint32(K+aV)))
	if aW == 0 {
		goto x
	}
	ca = m.T0[aW].(func(*base.Module, int32, int32, int32, int32) int32)(m, K, aT, -2147483645, 0)
	a = m.M
	o = ca
Z:
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	if o == 0 {
		goto a
	}
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a1
	cc = m.G1
	cd = *(*int32)(unsafe.Add(a, uint32(cc)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	a2 = Fn7000(m, cd, b+68, -2147483647, a1)
	a = m.M
	a3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a3 {
		goto A
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a4
	if a4 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	if a2 == 0 {
		goto a
	}
	L = a2
aa:
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ba {
		r = d
		s = L
		goto f
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bb
	if bb != 0 {
		r = d
		s = L
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = d
	s = L
	goto f
a:
	a9 = m.G1
	Fn7008(m, a9+23078, 277, a9+4278)
	a = m.M
	L = 0
	goto aa
L:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ab
	}
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aI, bK)
	a = m.M
	if bL == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aJ = Fn7015(m, R)
	a = m.M
	if aJ == 0 {
		goto a
	}
	e = aJ
	goto u
i:
	I = 276
	aF = m.G1
	Fn7008(m, aF+29911, I, aF+4278)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		p = d
		q = I
		goto c
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		p = d
		q = I
		goto c
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	p = d
	q = I
	goto c
s:
	bA = *(*int32)(unsafe.Add(a, uint32(H)+152))
	av = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, H, 0)
	a = m.M
	if av != 0 {
		i = av
		goto I
	}
	aw = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < ax {
		x = aw
		goto i
	}
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(ay))) = ax + 1
	x = ay
	goto i
M:
	bP = m.Env.PyObject_GetAttr(m, e, aK)
	a = m.M
	g = bP
	goto N
B:
	m.Env.X_Py_Dealloc(m, a8)
	a = m.M
	goto a
W:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		goto a
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		goto a
	}
	a8 = g
	goto B
O:
	if 1073741823 < J {
		goto a
	}
	a5 = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 == 0 {
		a8 = e
		goto B
	}
	goto a
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[209])))
	b0 = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, bZ)
	a = m.M
	f = b0
	goto d
T:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[209])))
	bX = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, bW, 0)
	a = m.M
	f = bX
	goto d
R:
	T = 0
	bU = m.T0[n].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bU
	goto d
Q:
	aN = 0
	bT = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, c, aN, aN)
	a = m.M
	f = bT
	goto d
P:
	bS = m.T0[n].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bS
	goto d
x:
	cb = m.Env.PyObject_VectorcallDict(m, K, aT, int32(-2147483645), int32(0))
	a = m.M
	o = cb
	goto Z
X:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+85)))
	if b8&8 == 0 {
		goto x
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(U)+28))
	aV = b9
	goto Y
}
func Fn7287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, bv, b, bw, T, U, ac, V, bx, by, l, B, bz, bA, bB, C int32
	var ad, q, ae, D, af, bC, ag, ah, u, bD, E, bE, bF, bG, ai, aj int32
	var W, bH, ak, al, am, an, ao, ap, d, aq, F, ar, r, as, bI, bJ int32
	var v, c, at, au, j, av, bK, bL, bM, bN, aw, bO, bP, ax, ay, az int32
	var aA, bQ, bR, bS, bT, aB, aC, X, aD, aE, aF, w, bU, bV, bW, bX int32
	var aG, aH, aI, aJ, aK, aL, aM, aN, aO, bY, bZ, i, aP, aQ, aR, G int32
	var aS, b0, aT, aU, n, b1, b2, aV, aW, aX, aY, k, aZ, a0, b3, x int32
	var b4, b5, b6, b7, b8, y, a1, a2, a3, a4, a5, a6, Y, b9, a7, ca int32
	var z, a8, a9, ba, bb, bc, bd, cb, s, be, bf, bg, H, Z, cc, cd int32
	var ce, bh, bi, cf, cg, aa, bj, bk, e, f, g, h, bl, I, J, K int32
	var L, N, O, P, Q, bm, bn, o, t, p, bo, bp, bq, br, R, bs int32
	var bt, A int32
	var ch, bu, S int64
	_, _, _, _ = bB, bD, bG, b1
	ab = 0
	bv = m.G0
	b = bv - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	bw = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(bw)+uint32(_consts[189])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ch
	if l3 == ab {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto b
	}
	if T == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 64437
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 95378
	bE = m.G10
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, E+94797, b)
	a = m.M
b:
	ap = m.G1
	Fn7008(m, ap+64405, 633, ap+4278)
	a = m.M
	A = 0
c:
	m.G0 = b + 80
	return A
d:
	if p == 0 {
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bo {
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bp
	if bp != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
e:
	bq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bq {
		goto k
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = br
	if br != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if R == 0 {
		A = o
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bs {
		A = o
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bt
	if bt != 0 {
		A = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = o
	goto c
l:
	bm = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bm {
		o = N
		t = P
		p = Q
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bn
	if bn != 0 {
		o = N
		t = P
		p = Q
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	o = N
	t = P
	p = Q
	goto d
f:
	if J == 0 {
		o = I
		t = K
		p = L
		goto d
	}
	N = I
	O = J
	P = K
	Q = L
	goto l
a:
	bl = m.G1
	Fn7008(m, bl+64405, h, bl+4278)
	a = m.M
	I = 0
	J = e
	K = f
	L = g
	goto f
m:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	aq = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aq {
		r = q
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aq + 1
	F = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ar {
		r = F
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ar + 1
	r = F
n:
	as = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	v = 0
	c = m.Env.PyObject_VectorcallMethod(m, bJ, b+64, int32(-2147483646), v)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < at {
		goto o
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = au
	if au != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	if c != 0 {
		goto D
	}
	e = 0
	f = d
	g = v
	h = 644
	goto a
p:
	W = 0
	bH = *(*int32)(unsafe.Add(a, uint32(D)+152))
	ak = m.T0[bH].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	if ak != 0 {
		d = ak
		goto m
	}
	al = 633
	am = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= 1073741823 {
		goto E
	}
	e = 0
	f = am
	g = W
	h = al
	goto a
F:
	if l == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
g:
	ae = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[210])))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[211])))
	if af < 1 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if bC != 16 {
		goto p
	}
	ag = m.G1
	ah = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[211]))) = ah
	u = *(*int32)(unsafe.Add(a, uint32(ag+889188+ah<<2)+3868))
	bu = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bu
	*(*int64)(unsafe.Add(a, uint32(u))) = bu
	bD = m.Env.PyObject_Init(m, u, D)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	d = u
	goto m
i:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ad + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	q = C
	goto g
j:
	V = 0
	bx = m.G1
	by = Fn7196(m, l3, l1+l2<<2, b+64, V, b+60, l2, T, bx+64437, V)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if by < V {
		goto F
	}
	if l2 != 0 {
		q = l
		goto g
	}
	if l != 0 {
		q = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 64437
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 95378
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, B+94797, b+32)
	a = m.M
	goto b
B:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ac {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ac + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = U
	goto j
E:
	ao = m.G5
	*(*int32)(unsafe.Add(a, uint32(ao))) = an + 1
	e = 0
	f = ao
	g = W
	h = al
	goto a
D:
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = av + 1
I:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[214])))
	bM = m.Env.PyObject_GetOptionalAttr(m, j, bL, b+64)
	a = m.M
	if bM != 0 {
		goto J
	}
	bN = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aw {
		goto K
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aw + 1
K:
	bP = m.G5
	ay = bP
L:
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto q
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aA
	if aA != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay
	bQ = m.G12
	if c == bQ {
		goto r
	}
	bR = m.G11
	if c == bR {
		goto r
	}
	bS = m.G5
	if c != bS {
		goto M
	}
r:
	bT = m.G12
	aF = base.B2i32(c == bT)
N:
	if aF == 0 {
		goto O
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bU = m.G12
	if w == bU {
		goto s
	}
	bV = m.G11
	if w == bV {
		goto s
	}
	bW = m.G5
	if w != bW {
		goto P
	}
s:
	bX = m.G12
	aI = base.B2i32(w == bX)
Q:
	if aI != 0 {
		goto R
	}
O:
	aJ = 0
	aK = m.G5
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 1073741823 < aL {
		I = aK
		J = c
		K = d
		L = aJ
		goto f
	}
	aM = m.G5
	*(*int32)(unsafe.Add(a, uint32(aM))) = aL + 1
	I = aM
	J = c
	K = d
	L = aJ
	goto f
S:
	X = 648
	aD = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aD {
		e = c
		f = d
		g = v
		h = X
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aE
	if aE != 0 {
		e = c
		f = d
		g = v
		h = X
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	e = c
	f = d
	g = v
	h = X
	goto a
J:
	ax = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ax == 0 {
		goto S
	}
	ay = ax
	goto L
M:
	aB = 0
	aC = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aB <= aC {
		aF = aC
		goto N
	}
	e = c
	f = d
	g = aB
	h = 649
	goto a
R:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aN + 1
T:
	aO = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aO
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[215])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), aO)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i != 0 {
		goto U
	}
	e = c
	f = d
	g = 0
	h = 657
	goto a
P:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, w)
	a = m.M
	if aG <= aH {
		aI = aH
		goto Q
	}
	e = c
	f = d
	g = aG
	h = 649
	goto a
U:
	aR = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[216])))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[217])))
	if aS < 1 {
		goto u
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b0 != 32 {
		goto u
	}
	aT = m.G1
	aU = aS + -1
	*(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[217]))) = aU
	n = *(*int32)(unsafe.Add(a, uint32(aT+889188+aU<<2)+3904))
	S = 0
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = S
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(n))) = S
	b1 = m.Env.PyObject_Init(m, n, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	k = n
V:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = d
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ + 1
W:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = i
	a0 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = a0 + 1
X:
	b3 = m.G2
	x = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[218])))
	b6 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[197])))
	b7 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[219])))
	b8 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[199])))
	y = Fn7207(m, b4, b3+3801, b5, k, b6, b7, b8)
	a = m.M
	if y == 0 {
		z = k
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a1 {
		goto v
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a2
	if a2 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a3 {
		goto w
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a4
	if a4 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[220])))
	Y = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[221])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if a7 == 0 {
		goto Y
	}
	ca = m.T0[a7].(func(*base.Module, int32, int32) int32)(m, Y, a6)
	a = m.M
	s = ca
Z:
	be = 659
	if s == 0 {
		e = c
		f = d
		g = y
		h = be
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bf = b + 68
	bg = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[206])))
	Z = *(*int32)(unsafe.Add(a, uint32(H)+4))
	cc = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[207])))
	if Z != cc {
		goto aa
	}
	bh = 24
ab:
	bi = *(*int32)(unsafe.Add(a, uint32(H+bh)))
	if bi == 0 {
		goto x
	}
	cf = m.T0[bi].(func(*base.Module, int32, int32, int32, int32) int32)(m, H, bf, -2147483646, 0)
	a = m.M
	aa = cf
ac:
	bj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bj {
		goto y
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bk
	if bk != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aa != 0 {
		N = aa
		O = c
		P = d
		Q = y
		goto l
	}
	e = c
	f = d
	g = y
	h = be
	goto a
Y:
	cb = m.Env.PyObject_GetAttr(m, Y, a6)
	a = m.M
	s = cb
	goto Z
h:
	a8 = 656
	a9 = m.G1
	Fn7008(m, a9+31583, a8, a9+4278)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bd
	if bd != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	e = c
	f = d
	g = 0
	h = a8
	goto a
u:
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aV = m.T0[b2].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aV != 0 {
		k = aV
		goto V
	}
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		z = aW
		goto h
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	z = aY
	goto h
x:
	cg = m.Env.PyObject_VectorcallDict(m, H, bf, int32(-2147483646), int32(0))
	a = m.M
	aa = cg
	goto ac
aa:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+85)))
	if cd&8 == 0 {
		goto x
	}
	ce = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	bh = ce
	goto ab
}
func Fn7843(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ag, by, b, e, bz, bA, ah, bB, bC, bD, bE, ai, S, bF, aj, bG int32
	var bH, f, ak, bI, bJ, al, am, an, ao, F, bK, ap, bL, T, G, H int32
	var I, aq, J, c, C, i, bM, bN, ar, bO, U, as, V, at, W, au int32
	var X, av, aw, bP, bQ, bR, ax, ay, bS, az, Y, bT, aA, bU, bV, g int32
	var Z, aB, aC, bW, bX, o, aD, aa, aE, aF, aG, bY, aH, K, bZ, aI int32
	var l, b0, b1, aJ, b2, b3, L, aK, aL, b4, aM, aN, n, aO, aP, ab int32
	var aQ, aR, N, aS, aT, aU, D, O, aV, aW, u, aX, b5, b6, b7, aY int32
	var aZ, a0, ac, P, a1, a2, v, a3, b8, b9, ca, j, a4, a5, cb, cc int32
	var cd, ce, a6, a7, a8, a9, cf, ba, ad, cg, bb, ch, ci, k, ae, bc int32
	var bd, be, bf, cj, ck, cl, cm, d, bg, bh, cn, co, E, bi, Q, bj int32
	var cp, cq, cr, cs, R, bk, bl, bm, bn, bo, bp, ct, w, x, y, af int32
	var bq, br, z, A, B, p, q, r, bs, bt, s, t, bu, bv, h, cu int32
	var bw, cv, bx int32
	ag = 0
	by = m.G0
	b = by - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bz {
	case 0:
		goto G
	case 1:
		goto H
	default:
		bx = ag
	}
I:
	m.G0 = b + 16
	return bx
q:
	cv = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bx = cv
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7732(m, l0)
	a = m.M
	goto q
a:
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cu == 0 {
		goto e
	}
	bw = m.G1
	Fn7825(m)
	a = m.M
	Fn7722(m, bw+78756, h, bw+1923)
	a = m.M
	goto e
f:
	if s == 0 {
		h = t
		goto a
	}
	bu = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bu {
		h = t
		goto a
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bv
	if bv != 0 {
		h = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	h = t
	goto a
c:
	bs = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bs {
		s = p
		t = q
		goto f
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bt
	if bt != 0 {
		s = p
		t = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	s = p
	t = q
	goto f
d:
	if B == 0 {
		s = z
		t = A
		goto f
	}
	p = z
	q = A
	r = B
	goto c
g:
	af = 0
	bq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bq {
		z = af
		A = x
		B = y
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = br
	if br != 0 {
		z = af
		A = x
		B = y
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	z = af
	A = x
	B = y
	goto d
h:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < bp {
		goto e
	}
	ct = m.G5
	*(*int32)(unsafe.Add(a, uint32(ct))) = bp + 1
	goto e
H:
	if l2 != 0 {
		goto h
	}
	h = 165
	goto a
G:
	bA = m.G5
	if l2 == bA {
		goto J
	}
	ah = 159
	if l2 == 0 {
		h = ah
		goto a
	}
	bB = m.G1
	bC = m.G10
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	m.Env.PyErr_SetString(m, bD, bB+32934)
	a = m.M
	h = ah
	goto a
J:
	bE = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[222])))
	S = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bF = *(*int32)(unsafe.Add(a, uint32(S)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aj == 0 {
		goto K
	}
	bG = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, S, ai)
	a = m.M
	f = bG
L:
	if f != 0 {
		goto M
	}
	h = 160
	goto a
K:
	bH = m.Env.PyObject_GetAttr(m, S, ai)
	a = m.M
	f = bH
	goto L
M:
	ak = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G30
	if ak == bI {
		goto N
	}
	bJ = m.G31
	if ak != bJ {
		goto O
	}
N:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if al <= 1073741823 {
		goto P
	}
	J = 0
	c = f
	C = 0
l:
	i = J
i:
	if C != 0 {
		goto Q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G30
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bM != bN {
		goto R
	}
	if ar <= i {
		goto j
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bO+i<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	if as < 1073741824 {
		W = U
		au = as
		goto r
	}
	X = U
s:
	aU = X
	D = i + 1
S:
	O = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aU
	if O == 0 {
		goto m
	}
	aV = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aV {
		goto m
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aX + 1
T:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b5
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[223])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	aY = m.Env.PyObject_VectorcallMethod(m, b7, b+8, int32(-2147483646), int32(0))
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	ac = 0
	if aY != 0 {
		goto U
	}
	p = ac
	q = 161
	r = c
	goto c
u:
	if 1073741823 < T {
		J = G
		c = H
		C = I
		goto l
	}
	aq = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		J = G
		c = H
		C = I
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	J = G
	c = H
	C = I
	goto l
O:
	ao = 160
	F = m.Env.PyObject_GetIter(m, f)
	a = m.M
	if F != 0 {
		goto V
	}
	w = f
	x = ao
	y = 0
	goto g
P:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	an = 0
	T = am
	G = an
	H = f
	I = an
	goto u
V:
	bK = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	if ap == 0 {
		w = f
		x = ao
		y = F
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)))
	T = bL
	G = -1
	H = F
	I = ap
	goto u
j:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bS = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[224])))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aA == 0 {
		goto W
	}
	bU = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, Y, az)
	a = m.M
	g = bU
X:
	Z = 165
	if g == 0 {
		h = Z
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aB + 1
Y:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aC
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[225])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	o = m.Env.PyObject_VectorcallMethod(m, bX, b+8, int32(-2147483647), aC)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto n
	}
	aa = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		aF = aa
		goto Z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto n
	}
	aF = aE
Z:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	if o == 0 {
		h = Z
		goto a
	}
	bY = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bY)+108))
	if aH == 0 {
		goto aa
	}
	K = m.T0[aH].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if K != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
b:
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto w
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if n == 1 {
		goto ac
	}
	if n != 0 {
		h = Z
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ab))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
	goto h
Q:
	av = m.T0[C].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if av != 0 {
		aU = av
		D = i
		goto S
	}
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto j
	}
	bP = m.G25
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn7746(m, aw, bQ)
	a = m.M
	if bR != 0 {
		goto ad
	}
	p = 0
	q = 160
	r = c
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(W))) = au + 1
	X = W
	goto s
R:
	if ar <= i {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		X = V
		goto s
	}
	W = V
	au = at
	goto r
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto j
W:
	bV = m.Env.PyObject_GetAttr(m, Y, az)
	a = m.M
	g = bV
	goto X
x:
	b0 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	aJ = m.T0[b1].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	if aJ != 0 {
		goto ae
	}
	b2 = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	b3 = Fn7743(m, b2, b+4)
	a = m.M
	if b3 != 0 {
		goto af
	}
	L = 0
ag:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= aK {
		n = L
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		n = L
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	n = L
	goto b
aa:
	aI = m.Env.PyObject_GetIter(m, o)
	a = m.M
	if aI != 0 {
		l = aI
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
	goto b
ab:
	bZ = m.Env.PyIter_Check(m, K)
	a = m.M
	if bZ != 0 {
		l = K
		goto x
	}
	Fn7844(m, K)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	n = -1
	goto b
ae:
	b4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b4)+40))
	if aM == 0 {
		goto y
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	if aN == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aN
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l
	n = 1
	goto b
af:
	L = -1
	goto ag
ac:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if N == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto q
U:
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aY
	if P == 0 {
		goto p
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto p
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(e)+16))
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = a3 + 1
ah:
	b8 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b8
	b9 = m.G1
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	j = m.Env.PyObject_VectorcallMethod(m, ca, b+8, int32(-2147483646), int32(0))
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a4 {
		goto z
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a5
	if a5 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
z:
	if j == 0 {
		p = ac
		q = 162
		r = c
		goto c
	}
	cb = m.G12
	if j == cb {
		goto A
	}
	cc = m.G11
	if j == cc {
		goto A
	}
	cd = m.G5
	if j != cd {
		goto ai
	}
A:
	ce = m.G12
	a7 = base.B2i32(j == ce)
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a8 {
		goto B
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a9
	if a9 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
B:
	if a7 == 0 {
		i = D
		goto i
	}
	cf = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(cf)+uint32(_consts[224])))
	ad = *(*int32)(unsafe.Add(a, uint32(e)+16))
	cg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(cg)+72))
	if bb == 0 {
		goto ak
	}
	ch = m.T0[bb].(func(*base.Module, int32, int32) int32)(m, ad, ba)
	a = m.M
	k = ch
al:
	if k != 0 {
		goto am
	}
	p = ac
	q = 163
	r = c
	goto c
ai:
	a6 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	if 0 <= a6 {
		a7 = a6
		goto aj
	}
	w = j
	x = 162
	y = c
	goto g
ak:
	ci = m.Env.PyObject_GetAttr(m, ad, ba)
	a = m.M
	k = ci
	goto al
am:
	ae = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bc = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+52))
	be = *(*int32)(unsafe.Add(a, uint32(bc)+56))
	if be == 0 {
		goto C
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)+4))
	if bf == 0 {
		goto C
	}
	cj = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, k, ae)
	a = m.M
	d = cj
D:
	if d != 0 {
		goto an
	}
	w = k
	x = 163
	y = c
	goto g
C:
	if bd == 0 {
		goto ao
	}
	ck = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if ck != 0 {
		cl = Fn7834(m, k, ae)
		a = m.M
		d = cl
		goto D
	}
ao:
	cm = Fn7835(m, k, ae)
	a = m.M
	d = cm
	goto D
an:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto E
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
E:
	cn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	co = m.G30
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cn != co {
		goto ap
	}
	bi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bi <= Q {
		goto F
	}
	if Q <= bi>>1 {
		goto F
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = bj + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = Q + 1
	cp = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(cp+Q<<2))) = E
k:
	bm = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bm {
		i = D
		goto i
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bn
	if bn != 0 {
		i = D
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = D
	goto i
ap:
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr)+uint32(_consts[227])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	R = m.Env.PyObject_VectorcallMethod(m, cs, b+8, int32(-2147483646), int32(0))
	a = m.M
	if R != 0 {
		goto ar
	}
	z = d
	A = 163
	B = c
	goto d
F:
	cq = m.Env.PyList_Append(m, d, E)
	a = m.M
	if 0 <= cq {
		goto k
	}
	z = d
	A = 163
	B = c
	goto d
ar:
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	goto k
}
func Fn8333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ar, bG, b, as, v, at, S, au, T, av, U, aw, bH, bI, V, ax int32
	var W, ay, X, az, w, bJ, bK, bL, bM, bN, aA, aB, Y, Z, bO, aa int32
	var ab, j, k, bP, bQ, bR, bS, aC, c, ac, x, y, ad, aD, d, aE int32
	var aF, bT, aG, aH, aI, bU, z, ae, aJ, aK, aL, aM, aN, bV, bW, bX int32
	var bY, af, aO, aP, aQ, aR, A, o, aS, ag, ah, ai, bZ, b0, aj, aT int32
	var b1, b2, ak, l, h, aU, aV, b3, al, aW, b4, b5, p, am, b6, b7 int32
	var e, B, b8, aX, b9, aY, ca, cb, C, f, aZ, a0, a1, q, an, a2 int32
	var a3, cc, cd, ao, ap, a4, a5, a6, a7, a8, r, aq, a9, s, ba, bb int32
	var bc, bd, n, be, bf, bg, bh, bi, D, bj, bk, bl, bm, bn, bo, bp int32
	var E, i, F, G, H, I, J, bq, br, bs, g, K, bt, bu, L, bv int32
	var bw, N, bx, by, t, O, ce, cf, cg, P, bz, bA, Q, bB, bC, R int32
	var bD, bE, bF, u int32
	var ch, ci int64
	_, _ = bL, cg
	ar = 0
	bG = m.G0
	b = bG - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	as = m.G1
	ch = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[228])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ch
	ci = *(*int64)(unsafe.Add(a, uint32(as)+uint32(_consts[229])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == ar {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto n
	}
	at = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 15970
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 24961
	bJ = m.G10
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, w+94797, b)
	a = m.M
e:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Q == 0 {
		goto i
	}
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bB {
		goto i
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bC
	if bC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
i:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto j
	}
	bD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bD {
		goto j
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bE
	if bE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
j:
	bF = m.G1
	Fn8063(m, bF+15945, 416, bF+1558)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if P == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bz {
		goto e
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	if bA != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	O = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O + 15970
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O + 24961
	ce = m.G10
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, O+94797, b+32)
	a = m.M
	goto d
E:
	t = k + 2
	goto b
F:
	t = k + 3
	goto b
G:
	t = l2 + Z
	goto b
g:
	c = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+80))
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ad = m.Env.PyObject_Size(m, y)
	a = m.M
	if ad != -1 {
		goto H
	}
	aE = 417
I:
	aF = 0
	aP = aE
	aQ = aF
	aR = aF
J:
	A = 0
	E = aP
	i = A
	F = A
	G = aQ
	H = aR
	I = A
	J = A
k:
	Fn8022(m, H)
	a = m.M
	Fn8022(m, G)
	a = m.M
	Fn8022(m, J)
	a = m.M
	Fn8022(m, I)
	a = m.M
	Fn8022(m, F)
	a = m.M
	bq = m.G1
	Fn8063(m, bq+15945, E, bq+1558)
	a = m.M
	if i == 0 {
		g = x
		goto c
	}
	br = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < br {
		g = x
		goto c
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bs
	if bs != 0 {
		g = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	g = x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto l
	}
	bt = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bt {
		goto l
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bu
	if bu != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bv {
		goto m
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bw
	if bw != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if N == 0 {
		u = g
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bx {
		u = g
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = by
	if by != 0 {
		u = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	u = g
	goto f
q:
	aA = 3
	aB = l2 & aA
	if aB == aA {
		ab = l2
		goto K
	}
	Y = b + 80 + l2<<2
	Z = 0
L:
	bO = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bO == 0 {
		goto G
	}
	aa = Z + 1
	if aB^aa != 3 {
		Y = Y + 4
		Z = aa
		goto L
	}
	ab = l2 + aa
K:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + ab<<2
	k = ab
M:
	bP = *(*int32)(unsafe.Add(a, uint32(j)))
	if bP == 0 {
		t = k
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bQ != 0 {
		goto N
	}
	t = k + 1
	goto b
B:
	bM = m.G1
	bN = Fn8248(m, l3, at, b+64, b+80, l2, v, bM+15970)
	a = m.M
	if bN < 0 {
		goto d
	}
	goto q
n:
	if l2 != 3 {
		goto D
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ay {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	goto g
o:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aw + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	bH = m.G1
	bI = Fn8248(m, l3, at, b+64, b+80, l2, v, bH+15970)
	a = m.M
	if bI < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto q
p:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = T
	goto o
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	au = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < au {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = au + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = S
	goto p
N:
	bR = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bR == 0 {
		goto E
	}
	bS = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bS == 0 {
		goto F
	}
	aC = k + 4
	if aC != 3 {
		j = j + 16
		k = aC
		goto M
	}
	goto g
a:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if l == 0 {
		goto U
	}
	b3 = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[230])))
	aW = *(*int32)(unsafe.Add(a, uint32(al)))
	if 1073741823 < aW {
		p = al
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(al))) = aW + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[230])))
	p = b5
V:
	am = 420
	b6 = m.G1
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[231])))
	e = Fn8058(m, b7)
	a = m.M
	if e == 0 {
		goto s
	}
	B = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if B != 0 {
		goto W
	}
	bj = e
	bk = 0
X:
	bl = am
	bm = bj
	bn = bk
	bo = 0
Y:
	bp = 0
	E = bl
	i = p
	F = bp
	G = bm
	H = bn
	I = bp
	J = bo
	goto k
t:
	if o == 0 {
		l = aH
		h = c
		goto a
	}
	if o == 1 {
		goto Z
	}
	aS = o<<2 + 8
	ag = o
	ah = c + aS
	ai = d + aS
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(ai)))
	b0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = bZ - b0
	if uint32(ag) < 2 {
		ak = aj
		goto u
	}
	aT = -4
	if aj == 0 {
		ag = ag + -1
		ah = ah + aT
		ai = ai + aT
		goto aa
	}
	ak = aj
u:
	l = base.B2i32(ak != 0)
	h = c
	goto a
ab:
	bT = m.G5
	if d != bT {
		goto ac
	}
	aG = m.G5
	if c != aG {
		goto v
	}
	l = 0
	h = aG
	goto a
H:
	aD = 418
	d = m.Env.PyLong_FromSsize_t(m, ad)
	a = m.M
	if d != 0 {
		goto ab
	}
	aE = aD
	goto I
w:
	aO = 0
	if aO <= af {
		l = af
		h = c
		goto a
	}
	aP = aD
	aQ = aO
	aR = d
	goto J
v:
	bX = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	bY = Fn8277(m, bX)
	a = m.M
	af = bY
	goto w
ac:
	aH = 0
	if d == c {
		l = aH
		h = c
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bU = m.G34
	if aI != bU {
		goto ad
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != ae {
		goto ae
	}
	o = int32(uint32(z) >> 3)
	goto t
ad:
	bV = m.G33
	if aI != bV {
		goto v
	}
	bW = Fn8272(m, d, c)
	a = m.M
	af = bW
	goto w
ae:
	aJ = 3
	aK = z & aJ
	if aK != ae&aJ {
		goto af
	}
	aL = 3
	aM = int32(uint32(z) >> (uint(aL) % 32))
	aN = 0
	if base.B2i32(aM-int32(uint32(ae)>>(uint(aL)%32)) != aN)&base.B2i32(aK != 1) == aN {
		o = aM
		goto t
	}
af:
	l = 1
	h = c
	goto a
Z:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ak = b1 - b2
	goto u
h:
	bj = 0
	bk = D
	goto X
U:
	bg = m.G5
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < bh {
		g = bg
		goto c
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = bh + 1
	g = bi
	goto c
ag:
	n = 0
	Fn8097(m, s, n, n, n)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < be {
		D = n
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bf
	if bf != 0 {
		D = n
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	D = n
	goto h
s:
	D = 0
	goto h
W:
	b8 = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[232])))
	b9 = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(b9)+72))
	if aY == 0 {
		goto ah
	}
	ca = m.T0[aY].(func(*base.Module, int32, int32) int32)(m, ac, aX)
	a = m.M
	C = ca
ai:
	if C != 0 {
		goto aj
	}
	bl = 421
	bm = e
	bn = 0
	bo = B
	goto Y
ah:
	cb = m.Env.PyObject_GetAttr(m, ac, aX)
	a = m.M
	C = cb
	goto ai
aj:
	f = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if f == 0 {
		aZ = 0
		E = am
		i = p
		F = aZ
		G = e
		H = aZ
		I = C
		J = B
		goto k
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = a0 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = y
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a1 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a1 + 1
al:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = h
	q = m.Env.PyUnicode_Format(m, p, f)
	a = m.M
	if q == 0 {
		an = 0
		E = am
		i = p
		F = f
		G = e
		H = an
		I = an
		J = an
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	cc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G21
	if cc == cd {
		goto am
	}
	a8 = b + 68
	r = e
	aq = 0
	a9 = -2147483647
an:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	s = Fn8056(m, r, a8, a9)
	a = m.M
	Fn8022(m, aq)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto y
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	bc = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bc {
		goto z
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bd
	if bd != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if s != 0 {
		goto ag
	}
	goto s
am:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a4 = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < a4 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = a4 + 1
ao:
	a5 = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < a5 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(ao))) = a5 + 1
ap:
	a6 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	a8 = b + 64
	r = ao
	aq = ap
	a9 = 2
	goto an
}
func Fn8447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, z, ai, O, aj, P, ak, bn, bo, Q, al, R, am int32
	var A, bp, bq, br, bs, bt, an, S, T, ao, bu, ap, aq, U, p, q int32
	var bv, bw, bx, by, ar, as, B, C, bz, V, bA, u, at, au, bB, bC int32
	var bD, av, d, bE, aw, bF, ax, bG, bH, e, D, ay, bI, bJ, W, X int32
	var az, aA, aB, aC, v, aD, r, aE, c, aF, aG, aH, aI, bK, bL, bM int32
	var bN, bO, bP, aJ, Y, Z, aK, aL, aM, aN, h, bQ, aa, i, bR, aO int32
	var ab, aP, ac, aQ, bS, E, j, k, bT, aR, bU, aS, bV, bW, l, ad int32
	var bX, aT, bY, aU, bZ, b0, n, w, ae, b1, b2, b3, F, aV, aW, aX int32
	var b4, aY, b5, b6, aZ, a0, a1, a2, a3, G, a4, a5, a6, a7, a8, a9 int32
	var s, t, ba, o, f, b7, af, H, ag, bb, g, I, bc, bd, J, be int32
	var bf, x, K, b8, b9, ca, L, bg, bh, N, bi, bj, bk, y int32
	var cb int64
	_, _ = br, ca
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	cb = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+94797, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bk = m.G1
	Fn8063(m, bk+79213, 1431, bk+1558)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, K+94797, b+32)
	a = m.M
	goto d
E:
	x = p + 2
	goto c
F:
	x = p + 3
	goto c
g:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[236])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if u == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
r:
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[237])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto H
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bG
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	ay = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G21
	if bI == bJ {
		goto K
	}
	v = e
	aD = -2147483646
	r = 0
	aE = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn8056(m, v, aE, aD)
	a = m.M
	if r == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if c == 0 {
		goto k
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[238])))
	if c == bL {
		goto M
	}
	bM = m.G12
	if c == bM {
		goto u
	}
	bN = m.G11
	if c == bN {
		goto u
	}
	bO = m.G5
	if c != bO {
		goto N
	}
u:
	bP = m.G12
	aL = base.B2i32(c == bP)
O:
	if aL != 0 {
		goto P
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto Q
	}
	g = c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = g
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		y = g
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = g
	goto f
v:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 56 + l2<<2
	ao = an
S:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		x = S
		goto c
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto S
	}
	U = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = U
	q = b + 56 + U<<2
T:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv == 0 {
		x = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bw != 0 {
		goto U
	}
	x = p + 1
	goto c
B:
	bs = m.G1
	bt = Fn8248(m, l3, ai, b+64, b+56, l2, z, bs+79267)
	a = m.M
	if bt < 0 {
		goto d
	}
	goto v
p:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bn = m.G1
	bo = Fn8248(m, l3, ai, b+64, b+56, l2, z, bn+79267)
	a = m.M
	if bo < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
U:
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if by == 0 {
		goto F
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto T
	}
	goto g
w:
	if 1073741823 < af {
		g = H
		goto h
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if bb != 0 {
		g = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = H
	goto h
a:
	if f == 0 {
		g = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = b7
	H = o
	ag = f
	goto w
b:
	ba = m.G1
	Fn8063(m, ba+79213, s, ba+1558)
	a = m.M
	o = 0
	f = t
	goto a
k:
	s = 1432
	t = 0
	goto b
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Z
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	av = Fn8070(m, V)
	a = m.M
	if av == 0 {
		goto k
	}
	d = av
	goto r
H:
	bH = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bH
	goto I
P:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aa = bQ
aa:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto ab
	}
	bR = m.G5
	if i != bR {
		goto ac
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO != 0 {
		aa = aO
		goto aa
	}
	ab = 0
	E = ab
	j = ab
	k = ab
ad:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto ae
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, C, aR)
	a = m.M
	l = bV
af:
	ad = 0
	if l == ad {
		ae = ad
		goto x
	}
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[239])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto ag
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, B, aT)
	a = m.M
	n = bZ
ah:
	if n == 0 {
		ae = ad
		goto x
	}
	w = Fn8350(m, l, n)
	a = m.M
	if w != 0 {
		goto ai
	}
	ae = n
x:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, ae)
	a = m.M
	b1 = m.G4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn8262(m, h, b2)
	a = m.M
	if b3 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aV
	if F == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	b4 = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aY {
		goto ak
	}
	b5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b5))) = aY + 1
ak:
	Fn8256(m, h, j, E, k)
	a = m.M
	b6 = m.G11
	o = b6
	f = c
	goto a
J:
	Y = 1432
	Z = 0
	if 1073741823 < D {
		s = Y
		t = Z
		goto b
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		s = Y
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = Y
	t = Z
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
al:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
am:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	v = W
	aD = 3
	r = X
	aE = b + 64
	goto L
N:
	aJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aJ {
		aL = aJ
		goto O
	}
	s = 1433
	t = c
	goto b
Q:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = aN
	H = c
	ag = c
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	bS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	E = i
	j = ac
	k = bS
	goto ad
ae:
	bW = m.Env.PyObject_GetAttr(m, C, aR)
	a = m.M
	l = bW
	goto af
aj:
	Fn8256(m, h, j, E, k)
	a = m.M
	s = 1436
	t = c
	goto b
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = E
	if G == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		o = w
		f = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		o = w
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		o = w
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = w
	f = c
	goto a
ag:
	b0 = m.Env.PyObject_GetAttr(m, B, aT)
	a = m.M
	n = b0
	goto ah
}
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, a8, b, a9, H, I, X, ba, bb, o, w, bc, bd, be, x, Y int32
	var p, Z, bf, aa, bg, ab, bh, y, bi, bj, bk, ac, ad, bl, j, J int32
	var bm, f, bn, bo, bp, ae, af, ag, z, K, bq, br, bs, ah, ai, bt int32
	var bu, i, aj, ak, al, am, an, bv, bw, ao, ap, L, aq, ar, as, N int32
	var bx, by, bz, at, au, av, A, O, bA, bB, bC, aw, ax, bD, bE, g int32
	var ay, az, aA, aB, bF, bG, d, aC, P, aD, aE, aF, aG, aH, aI, Q int32
	var bH, k, t, aJ, u, aK, aL, bI, h, aM, aN, R, bJ, S, aO, aP int32
	var bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, B, bV, T, aQ, bW int32
	var C, bX, bY, bZ, aR, s, D, U, aS, aT, aU, aV, E, aW, aX, b0 int32
	var b1, b2, b3, b4, e, c, F, aY, aZ, a0, V, l, n, a1, a2, q int32
	var r, a3, a4, G, a5, a6, a7, v int32
	var b5 int64
	_, _, _ = be, bk, b4
	W = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = W
	a9 = m.G1
	b5 = *(*int64)(unsafe.Add(a, uint32(a9)+uint32(_consts[240])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b5
	if l3 == W {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto b
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 50151
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 95378
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, y+94797, b+16)
	a = m.M
b:
	a7 = m.G1
	Fn8063(m, a7+50035, 1961, a7+1558)
	a = m.M
	v = 0
d:
	m.G0 = b + 96
	return v
m:
	J = 0
	if j != 0 {
		goto A
	}
	e = 1962
	c = J
a:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
e:
	a0 = m.G1
	Fn8063(m, a0+50035, e, a0+1558)
	a = m.M
	V = 0
	if j == V {
		q = V
		r = c
		goto f
	}
	l = V
	n = c
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a1 {
		q = l
		r = n
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a2
	if a2 != 0 {
		q = l
		r = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = l
	r = n
f:
	if r == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if G == 0 {
		v = q
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a5 {
		v = q
		goto d
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a6
	if a6 != 0 {
		v = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	v = q
	goto d
B:
	bl = m.Env.PyObject_GetAttr(m, p, aa)
	a = m.M
	j = bl
	goto m
C:
	if o == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
h:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[241])))
	bg = *(*int32)(unsafe.Add(a, uint32(p)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == Z {
		goto B
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, p, aa)
	a = m.M
	j = bh
	goto m
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Y {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Y + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	p = x
	goto h
l:
	ba = m.G1
	bb = Fn8248(m, l3, l1+l2<<2, b+80, b+76, l2, H, ba+50151)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if bb < 0 {
		goto C
	}
	if l2 != 0 {
		p = o
		goto h
	}
	if o != 0 {
		p = o
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 50151
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 95378
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+94797, b+48)
	a = m.M
	goto b
y:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto l
A:
	bm = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if j != bm {
		goto F
	}
	if f != 0 {
		goto G
	}
	bn = m.G1
	bo = m.G6
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	m.Env.PyErr_SetString(m, bp, bn+45664)
	a = m.M
	e = 1964
	c = J
	goto a
F:
	if f != 0 {
		goto H
	}
	bx = m.G1
	by = m.G6
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+45664)
	a = m.M
	e = 1966
	c = J
	goto a
G:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	af = b + 84
	ag = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[242])))
	K = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bq = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[243])))
	if K != bq {
		goto J
	}
	ah = 24
K:
	ai = *(*int32)(unsafe.Add(a, uint32(z+ah)))
	if ai == 0 {
		goto n
	}
	bt = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, af, -2147483646, 0)
	a = m.M
	i = bt
L:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	al = 1964
	if i != 0 {
		goto M
	}
	e = al
	c = 0
	goto a
n:
	bu = m.Env.PyObject_VectorcallDict(m, z, af, int32(-2147483646), int32(0))
	a = m.M
	i = bu
	goto L
J:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(K)+85)))
	if br&8 == 0 {
		goto n
	}
	bs = *(*int32)(unsafe.Add(a, uint32(K)+28))
	ah = bs
	goto K
M:
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
N:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	ao = m.Env.PyObject_VectorcallMethod(m, bw, b+80, int32(-2147483647), an)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if ap < 1073741824 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
i:
	N = 0
	if ao == N {
		e = al
		c = N
		goto a
	}
	l = ao
	n = N
	goto c
O:
	L = ap + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = L
	if L == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	ar = L
Q:
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	if as != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto i
P:
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if 1073741823 < aq {
		goto i
	}
	ar = aq
	goto Q
H:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	au = b + 84
	av = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[242])))
	O = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[243])))
	if O != bA {
		goto S
	}
	aw = 24
T:
	ax = *(*int32)(unsafe.Add(a, uint32(A+aw)))
	if ax == 0 {
		goto p
	}
	bD = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, A, au, -2147483646, 0)
	a = m.M
	g = bD
U:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = g
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if g != 0 {
		goto V
	}
	e = 1966
	c = 0
	goto a
p:
	bE = m.Env.PyObject_VectorcallDict(m, A, au, int32(-2147483646), int32(0))
	a = m.M
	g = bE
	goto U
S:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(O)+85)))
	if bB&8 == 0 {
		goto p
	}
	bC = *(*int32)(unsafe.Add(a, uint32(O)+28))
	aw = bC
	goto T
V:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
W:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aB
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	d = m.Env.PyObject_VectorcallMethod(m, bG, b+80, int32(-2147483647), aB)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto j
	}
	P = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		aE = P
		goto X
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD
X:
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	if d == 0 {
		aG = m.G1
		Fn8063(m, aG+50035, 1966, aG+1558)
		a = m.M
		aH = 0
		l = aH
		n = aH
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	if Q == 0 {
		goto r
	}
	bH = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if bH == 0 {
		goto r
	}
	k = 1967
	t = m.Env.PyLong_FromSsize_t(m, int32(30))
	a = m.M
	if t == 0 {
		e = k
		c = d
		goto a
	}
	aJ = m.G5
	u = m.Env.PySlice_New(m, aJ, t, aJ)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	if u == 0 {
		e = k
		c = d
		goto a
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	h = m.T0[bI].(func(*base.Module, int32, int32) int32)(m, d, u)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	if h == 0 {
		e = k
		c = d
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bJ = m.G20
	if R != bJ {
		goto Y
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < S {
		aP = S
		goto Z
	}
	aO = S + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = aO
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	T = aP
aa:
	if 1073741823 < T {
		goto u
	}
	aQ = T + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	bW = m.G1
	C = m.Env.PyObject_Str(m, j)
	a = m.M
	if C == 0 {
		e = k
		c = d
		goto a
	}
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[245])))
	bY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bZ = m.G20
	if bY == bZ {
		s = C
		goto ab
	}
	aR = Fn8249(m, C, bX)
	a = m.M
	if aR == 0 {
		e = k
		c = d
		goto a
	}
	s = aR
ab:
	D = Fn8250(m, b+92, s)
	a = m.M
	if D == 0 {
		E = s
		goto v
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aS = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aS {
		goto w
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aT
	if aT != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		l = D
		n = d
		goto c
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		l = D
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = D
	n = d
	goto c
r:
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = b0
	b1 = m.G1
	b2 = m.G10
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, b1+58379, b)
	a = m.M
	e = 1967
	c = d
	goto a
v:
	aW = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aW {
		e = k
		c = d
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aX
	if aX != 0 {
		e = k
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	e = k
	c = d
	goto a
Y:
	bK = m.G34
	if R != bK {
		goto ac
	}
	bL = m.G34
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
	bN = m.T0[bM].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	B = bN
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = B
	if B == 0 {
		E = h
		goto v
	}
	bV = *(*int32)(unsafe.Add(a, uint32(h)))
	T = bV
	goto aa
ac:
	bO = m.G33
	if R == bO {
		bP = m.G33
		bQ = *(*int32)(unsafe.Add(a, uint32(bP)+44))
		bR = m.T0[bQ].(func(*base.Module, int32) int32)(m, h)
		a = m.M
		B = bR
		goto x
	}
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[245])))
	bU = m.Env.PyObject_Format(m, h, bT)
	a = m.M
	B = bU
	goto x
}
func Fn8501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bl, b, ah, bm, z, ai, O, aj, P, ak, bn, bo, Q, al, R, am int32
	var A, bp, bq, br, bs, bt, an, S, T, ao, bu, ap, aq, U, p, q int32
	var bv, bw, bx, by, ar, as, B, C, bz, V, bA, u, at, au, bB, bC int32
	var bD, av, d, bE, aw, bF, ax, bG, bH, e, D, ay, bI, bJ, W, X int32
	var az, aA, aB, aC, v, aD, r, aE, c, aF, aG, aH, aI, bK, bL, bM int32
	var bN, bO, bP, aJ, Y, Z, aK, aL, aM, aN, h, bQ, aa, i, bR, aO int32
	var ab, aP, ac, aQ, bS, E, j, k, bT, aR, bU, aS, bV, bW, l, ad int32
	var bX, aT, bY, aU, bZ, b0, n, w, ae, b1, b2, b3, F, aV, aW, aX int32
	var b4, aY, b5, b6, aZ, a0, a1, a2, a3, G, a4, a5, a6, a7, a8, a9 int32
	var s, t, ba, o, f, b7, af, H, ag, bb, g, I, bc, bd, J, be int32
	var bf, x, K, b8, b9, ca, L, bg, bh, N, bi, bj, bk, y int32
	var cb int64
	_, _ = br, ca
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ah = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bm
	cb = *(*int64)(unsafe.Add(a, uint32(ah)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto d
	}
	if z == 0 {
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
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 24961
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, A+94797, b)
	a = m.M
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	bk = m.G1
	Fn8063(m, bk+79182, 2225, bk+1558)
	a = m.M
	y = 0
f:
	m.G0 = b + 80
	return y
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 79267
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 24961
	b8 = m.G10
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, K+94797, b+32)
	a = m.M
	goto d
E:
	x = p + 2
	goto c
F:
	x = p + 3
	goto c
g:
	as = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bz = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[235])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[246])))
	bA = *(*int32)(unsafe.Add(a, uint32(V)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bz, V, bA)
	a = m.M
	if u == 0 {
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < at {
		d = u
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = at + 1
	d = u
r:
	bE = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[237])))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ax == 0 {
		goto H
	}
	bG = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, d, aw)
	a = m.M
	e = bG
I:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto J
	}
	if 1073741823 < D {
		goto s
	}
	ay = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G21
	if bI == bJ {
		goto K
	}
	v = e
	aD = -2147483646
	r = 0
	aE = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	c = Fn8056(m, v, aE, aD)
	a = m.M
	if r == 0 {
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aF {
		goto j
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aG
	if aG != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if c == 0 {
		goto k
	}
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[238])))
	if c == bL {
		goto M
	}
	bM = m.G12
	if c == bM {
		goto u
	}
	bN = m.G11
	if c == bN {
		goto u
	}
	bO = m.G5
	if c != bO {
		goto N
	}
u:
	bP = m.G12
	aL = base.B2i32(c == bP)
O:
	if aL != 0 {
		goto P
	}
M:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if aM <= 1073741823 {
		goto Q
	}
	g = c
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = g
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		y = g
		goto f
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		y = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = g
	goto f
v:
	an = (2 - l2) & 3
	if an == 0 {
		U = l2
		goto R
	}
	S = l2
	T = b + 56 + l2<<2
	ao = an
S:
	bu = *(*int32)(unsafe.Add(a, uint32(T)))
	if bu == 0 {
		x = S
		goto c
	}
	ap = S + 1
	aq = ao + -1
	if aq != 0 {
		S = ap
		T = T + 4
		ao = aq
		goto S
	}
	U = ap
R:
	if uint32(l2+1) < 3 {
		goto g
	}
	p = U
	q = b + 56 + U<<2
T:
	bv = *(*int32)(unsafe.Add(a, uint32(q)))
	if bv == 0 {
		x = p
		goto c
	}
	bw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if bw != 0 {
		goto U
	}
	x = p + 1
	goto c
B:
	bs = m.G1
	bt = Fn8248(m, l3, ai, b+64, b+56, l2, z, bs+79267)
	a = m.M
	if bt < 0 {
		goto d
	}
	goto v
p:
	if l2 != 2 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = al + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto g
q:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bn = m.G1
	bo = Fn8248(m, l3, ai, b+64, b+56, l2, z, bn+79267)
	a = m.M
	if bo < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto q
U:
	bx = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if bx == 0 {
		goto E
	}
	by = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if by == 0 {
		goto F
	}
	ar = p + 4
	if ar != 2 {
		p = ar
		q = q + 16
		goto T
	}
	goto g
w:
	if 1073741823 < af {
		g = H
		goto h
	}
	bb = af + -1
	*(*int32)(unsafe.Add(a, uint32(ag))) = bb
	if bb != 0 {
		g = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, ag)
	a = m.M
	g = H
	goto h
a:
	if f == 0 {
		g = o
		goto h
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	af = b7
	H = o
	ag = f
	goto w
b:
	ba = m.G1
	Fn8063(m, ba+79182, s, ba+1558)
	a = m.M
	o = 0
	f = t
	goto a
k:
	s = 2226
	t = 0
	goto b
G:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto Z
	}
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, au, bC)
	a = m.M
	if bD == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	av = Fn8070(m, V)
	a = m.M
	if av == 0 {
		goto k
	}
	d = av
	goto r
H:
	bH = m.Env.PyObject_GetAttr(m, d, aw)
	a = m.M
	e = bH
	goto I
P:
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bQ = *(*int32)(unsafe.Add(a, uint32(h)+92))
	aa = bQ
aa:
	i = *(*int32)(unsafe.Add(a, uint32(aa)))
	if i == 0 {
		goto ab
	}
	bR = m.G5
	if i != bR {
		goto ac
	}
ab:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if aO != 0 {
		aa = aO
		goto aa
	}
	ab = 0
	E = ab
	j = ab
	k = ab
ad:
	bT = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[239])))
	bU = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aS == 0 {
		goto ae
	}
	bV = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, C, aR)
	a = m.M
	l = bV
af:
	ad = 0
	if l == ad {
		ae = ad
		goto x
	}
	bX = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[239])))
	bY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto ag
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, B, aT)
	a = m.M
	n = bZ
ah:
	if n == 0 {
		ae = ad
		goto x
	}
	w = Fn8350(m, l, n)
	a = m.M
	if w != 0 {
		goto ai
	}
	ae = n
x:
	Fn8022(m, l)
	a = m.M
	Fn8022(m, ae)
	a = m.M
	b1 = m.G4
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = Fn8262(m, h, b2)
	a = m.M
	if b3 == 0 {
		goto aj
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)+88))
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aV
	if F == aV {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
m:
	b4 = m.G11
	aY = *(*int32)(unsafe.Add(a, uint32(b4)))
	if 1073741823 < aY {
		goto ak
	}
	b5 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b5))) = aY + 1
ak:
	Fn8256(m, h, j, E, k)
	a = m.M
	b6 = m.G11
	o = b6
	f = c
	goto a
J:
	Y = 2226
	Z = 0
	if 1073741823 < D {
		s = Y
		t = Z
		goto b
	}
	aK = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		s = Y
		t = Z
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = Y
	t = Z
	goto b
K:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < az {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = az + 1
al:
	aA = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aA {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aA + 1
am:
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto y
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	v = W
	aD = 3
	r = X
	aE = b + 64
	goto L
N:
	aJ = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aJ {
		aL = aJ
		goto O
	}
	s = 2227
	t = c
	goto b
Q:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	af = aN
	H = c
	ag = c
	goto w
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aP + 1
an:
	ac = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aQ {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aQ + 1
ao:
	bS = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	E = i
	j = ac
	k = bS
	goto ad
ae:
	bW = m.Env.PyObject_GetAttr(m, C, aR)
	a = m.M
	l = bW
	goto af
aj:
	Fn8256(m, h, j, E, k)
	a = m.M
	s = 2230
	t = c
	goto b
ai:
	aZ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aZ {
		goto z
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	if a0 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	a1 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a1 {
		goto A
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a2
	if a2 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
A:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+92))
	G = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(a3))) = E
	if G == 0 {
		goto n
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a4 {
		goto n
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a5
	if a5 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
n:
	if j == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if k == 0 {
		o = w
		f = c
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a8 {
		o = w
		f = c
		goto a
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a9
	if a9 != 0 {
		o = w
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	o = w
	f = c
	goto a
ag:
	b0 = m.Env.PyObject_GetAttr(m, B, aT)
	a = m.M
	n = b0
	goto ah
}
func Fn10147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bl, b, E, p, Y, F, Z, G, aa, H, ab, I, ac, J, ad int32
	var bm, ae, bn, K, af, L, ag, N, ah, O, ai, P, aj, q, bo, bp int32
	var bq, br, ak, bs, al, Q, am, R, bt, an, ao, S, f, g, bu, bv int32
	var bw, bx, ap, aq, T, by, bz, bA, bB, bC, U, bD, k, ar, as, bE int32
	var bF, bG, at, d, bH, au, bI, av, bJ, bK, c, r, aw, bL, ax, bM int32
	var ay, bN, bO, h, bP, bQ, V, W, az, aA, aB, aC, aD, i, l, aE int32
	var bR, bS, aF, s, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, aW, aX, e, aY, j, t, aZ, a0, u, a1, a2, v int32
	var a3, a4, w, a5, a6, x, a7, a8, n, y, bT, bU, bV, z, a9, ba int32
	var A, bb, bc, B, bd, be, C, bf, bg, D, bh, bi, bj, o int32
	var bk, bW, bX, bY int64
	_, _ = bq, bV
	X = 0
	bl = m.G0
	b = bl - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = X
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	E = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[247])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[248])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[249])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bY
	if l3 == X {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 11858
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 24961
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, q+94797, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	bj = m.G1
	Fn10076(m, bj+11820, 274, bj+4010)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a9 {
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ba
	if ba != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 11858
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4379
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 24961
	bT = m.G10
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, y+94797, b+32)
	a = m.M
	goto c
H:
	n = g + 2
	goto b
I:
	n = g + 3
	goto b
f:
	aq = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	by = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bC = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[250])))
	U = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[251])))
	bD = *(*int32)(unsafe.Add(a, uint32(U)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bC, U, bD)
	a = m.M
	if k == 0 {
		goto J
	}
	ar = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ar {
		d = k
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ar + 1
	d = k
u:
	bH = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[252])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if av == 0 {
		goto K
	}
	bJ = m.T0[av].(func(*base.Module, int32, int32) int32)(m, d, au)
	a = m.M
	c = bJ
L:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if c == 0 {
		goto M
	}
	if 1073741823 < r {
		goto v
	}
	aw = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[253])))
	bM = *(*int32)(unsafe.Add(a, uint32(T)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ay == 0 {
		goto N
	}
	bN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, T, ax)
	a = m.M
	h = bN
O:
	if h == 0 {
		goto P
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bQ = m.G21
	if bP == bQ {
		goto Q
	}
	aD = b + 96 | 4
	i = 0
	l = c
	aE = -2147483642
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bB
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bS
	aF = 0
	s = Fn10068(m, l, aD, aE, aF)
	a = m.M
	if i == aF {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto x
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
x:
	if s != 0 {
		goto S
	}
	e = 282
a:
	aY = m.G1
	Fn10076(m, aY+11820, e, aY+4010)
	a = m.M
	j = 0
y:
	t = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if t == 0 {
		goto l
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if u == 0 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a1 {
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a2
	if a2 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto n
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a3 {
		goto n
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a4
	if a4 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
n:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
o:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		o = j
		goto e
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a7 {
		o = j
		goto e
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a8
	if a8 != 0 {
		o = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	o = j
	goto e
z:
	al = (1 - l2) & 3
	if al == 0 {
		S = l2
		goto T
	}
	Q = b + 64 + l2<<2
	am = al
	R = l2
U:
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bt == 0 {
		n = R
		goto b
	}
	an = R + 1
	ao = am + -1
	if ao != 0 {
		Q = Q + 4
		am = ao
		R = an
		goto U
	}
	S = an
T:
	if uint32(l2+-2) < 3 {
		goto f
	}
	f = b + 64 + S<<2
	g = S
V:
	bu = *(*int32)(unsafe.Add(a, uint32(f)))
	if bu == 0 {
		n = g
		goto b
	}
	bv = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bv != 0 {
		goto W
	}
	n = g + 1
	goto b
E:
	br = m.G1
	ak = 0
	bs = Fn10125(m, l3, Y, b+96, b+64, l2, p, br+11858, ak)
	a = m.M
	if bs < ak {
		goto c
	}
	goto z
p:
	if l2 != 5 {
		goto G
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	goto f
q:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bm = m.G1
	ae = 0
	bn = Fn10125(m, l3, Y, b+96, b+64, l2, p, bm+11858, ae)
	a = m.M
	if bn < ae {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto z
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto q
s:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto r
t:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto s
F:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	goto t
W:
	bw = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bw == 0 {
		goto H
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bx == 0 {
		goto I
	}
	ap = g + 4
	if ap != 5 {
		f = f + 16
		g = ap
		goto V
	}
	goto f
J:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto A
	}
	bE = m.G15
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, as, bF)
	a = m.M
	if bG != 0 {
		goto ah
	}
	e = 282
	goto a
A:
	at = Fn10078(m, U)
	a = m.M
	if at != 0 {
		d = at
		goto u
	}
	e = 282
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	bK = m.Env.PyObject_GetAttr(m, d, au)
	a = m.M
	c = bK
	goto L
B:
	m.Env.X_Py_Dealloc(m, aW)
	a = m.M
	e = aX
	goto a
P:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if aT <= 1073741823 {
		goto ai
	}
	e = 290
	goto a
M:
	if r <= 1073741823 {
		goto aj
	}
	e = 282
	goto a
N:
	bO = m.Env.PyObject_GetAttr(m, T, ax)
	a = m.M
	h = bO
	goto O
Q:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	az = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < az {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = az + 1
ak:
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aA {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
al:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto C
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	aD = b + 96
	i = W
	l = V
	aE = 7
	goto R
S:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto D
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		j = aO
		goto y
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	j = aQ
	goto y
aj:
	aR = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	aS = 282
	if aR == 0 {
		aW = d
		aX = aS
		goto B
	}
	e = aS
	goto a
ai:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	aV = 290
	if aU != 0 {
		e = aV
		goto a
	}
	aW = c
	aX = aV
	goto B
}
func Fn10319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+94797, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn10200(m, bn+71316, 356, bn+1213)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+94797, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+45664)
	a = m.M
a:
	a1 = m.G1
	Fn10200(m, a1+71316, 363, a1+1213)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+74495)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[258])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[258])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[258])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[258])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7675
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[259])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[260])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[261])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[262])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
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
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, bp, b, J, K, L, ae, N, af, O, ag, P, ah, Q, ai, bq int32
	var br, aj, bs, ak, bt, al, p, am, bu, q, an, r, ao, bv, s, ap int32
	var t, bw, R, bx, S, u, aq, ar, v, as, at, au, w, av, T, U int32
	var V, W, aw, X, ax, by, ay, bz, az, Y, bA, x, aA, Z, bB, y int32
	var aB, i, bC, aC, aD, bD, bE, bF, j, k, d, l, n, e, bG, bH int32
	var bI, aE, aF, aG, z, aa, bJ, bK, bL, aH, aI, bM, bN, c, aJ, aK int32
	var ab, aL, ac, bO, f, aM, bP, bQ, A, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, ad, aY, aZ, a0, a1, g, a2, a3, a4, a5, a6, a7 int32
	var B, a8, a9, C, ba, bb, bc, D, bR, bS, bT, E, bd, be, F, bf int32
	var bg, G, bh, bi, H, bj, bk, I, bl, bm, bn, o int32
	var bo, bU, bV, bW int64
	_, _, _ = bC, bF, bT
	h = 0
	bp = m.G0
	b = bp - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bo
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bo
	J = m.G1
	bU = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[255])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bU
	bV = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[256])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[257])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == h {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto e
	}
	if K == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 24961
	bC = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	aC = i + 7248
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aC
	if l2 < 2 {
		goto I
	}
	aD = 5
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aD
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, i+94797, b)
	a = m.M
c:
	F = *(*int32)(unsafe.Add(a, uint32(b)+100))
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if G == 0 {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto g
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if H == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if I == 0 {
		goto i
	}
	bl = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bl {
		goto i
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bm
	if bm != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	bn = m.G1
	Fn10200(m, bn+71236, 392, bn+1213)
	a = m.M
	o = 0
d:
	m.G0 = b + 128
	return o
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if E == 0 {
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto c
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 74495
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 24961
	bR = m.G10
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_Format(m, bS, D+94797, b+32)
	a = m.M
	goto e
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+100))
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto K
	}
	bG = m.G1
	bH = m.G6
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.Env.PyErr_SetString(m, bI, bG+45664)
	a = m.M
a:
	a1 = m.G1
	Fn10200(m, a1+71236, 399, a1+1213)
	a = m.M
	g = 0
t:
	if n == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if l == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a6 {
		goto u
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a7
	if a7 != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		o = g
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		o = g
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		o = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = g
	goto d
m:
	S = 0
	switch l2 + -2 {
	case 0:
		T = S
		U = h
		V = S
		goto v
	case 1:
		at = h
		au = S
		goto w
	case 2:
		ar = h
		goto x
	case 3:
		goto L
	default:
		goto F
	}
n:
	bq = m.G1
	br = Fn10285(m, l3, l1+l2<<2, b+64, b+96, l2, K, bq+74495)
	a = m.M
	if br < 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if aj != 0 {
		p = aj
		goto M
	}
	bs = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ak {
		goto N
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ak + 1
N:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = al
	p = al
M:
	am = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if am != 0 {
		r = am
		goto O
	}
	bu = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[258])))
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	r = q
O:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ao != 0 {
		t = ao
		goto Q
	}
	bv = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[258])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = s
	t = s
Q:
	if 1 < uint32(l2) {
		j = r
		k = t
		d = p
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bw == 0 {
		bc = l2
		goto s
	}
	R = l2 + 1
	if R == 2 {
		j = r
		k = t
		d = p
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b+96+R<<2)))
	if bx == 0 {
		bc = R
		goto s
	}
	j = r
	k = t
	d = p
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	goto n
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	goto o
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = O
	goto p
r:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = N
	goto q
E:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = L
	goto r
v:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ax {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	if V != 0 {
		Y = V
		goto Z
	}
	by = m.G5
	ay = *(*int32)(unsafe.Add(a, uint32(by)))
	if 1073741823 < ay {
		goto aa
	}
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(bz))) = ay + 1
aa:
	az = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = az
	Y = az
Z:
	if T != 0 {
		Z = T
		goto ab
	}
	bA = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[258])))
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = x
	Z = x
ab:
	if U != 0 {
		j = Z
		k = U
		d = Y
		goto b
	}
	bB = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[258])))
	aB = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = y
	j = Z
	k = y
	d = Y
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = w
	T = au
	U = at
	V = w
	goto v
x:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = as + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = v
	at = ar
	au = v
	goto w
L:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aq + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = u
	ar = u
	goto x
G:
	aC = i + 7675
	goto H
I:
	aD = 2
	goto J
K:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aE + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	aF = b + 68
	aG = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[259])))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[260])))
	if aa != bJ {
		goto ai
	}
	aH = 24
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(z+aH)))
	if aI == 0 {
		goto y
	}
	bM = m.T0[aI].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, aF, -2147483646, 0)
	a = m.M
	c = bM
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if c == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		ac = ab
		goto al
	}
	aL = ab + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	ac = aL
al:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bO = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[261])))
	if f == 0 {
		goto am
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aM + 1
an:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[262])))
	A = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483645), f)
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
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto C
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
C:
	if A == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto D
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
D:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		g = aV
		goto t
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	g = aX
	goto t
y:
	bN = m.Env.PyObject_VectorcallDict(m, z, aF, int32(-2147483646), int32(0))
	a = m.M
	c = bN
	goto ak
ai:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+85)))
	if bK&8 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aa)+28))
	aH = bL
	goto aj
am:
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		aZ = ad
		goto ao
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto a
	}
	aZ = aY
ao:
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bD, b, S, bE, an, T, U, ao, V, ap, W, aq, X, ar, bF, bG int32
	var as, bH, at, bI, au, t, av, u, aw, v, bJ, Y, bK, Z, w, ax int32
	var ay, x, az, aa, ab, ac, aA, ad, aB, bL, aC, bM, aD, ae, y, aE int32
	var n, bN, aF, aG, bO, bP, bQ, o, p, bR, aH, bS, af, bT, aI, bU int32
	var bV, c, aJ, bW, bX, aK, aL, aM, q, bY, aN, bZ, z, ag, A, B int32
	var aO, d, C, r, f, g, b0, b1, aP, b2, ah, aQ, ai, aR, aj, aS int32
	var ak, aT, aU, b3, b4, b5, aV, aW, aX, aY, aZ, e, D, a0, a1, a2 int32
	var b6, h, a3, b7, b8, E, a4, a5, a6, a7, a8, a9, ba, bb, bc, F int32
	var j, G, H, i, bd, be, bf, bg, al, am, bh, k, l, bi, bj, I int32
	var bk, bl, J, bm, bn, K, bo, bp, L, bq, br, bs, N, b9, ca, cb int32
	var O, bt, bu, P, bv, bw, Q, bx, by, R, bz, bA, bB, s int32
	var bC, cc, cd int64
	_, _, _ = bN, bQ, cb
	bD = m.G0
	b = bD - 112
	m.G0 = b
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bC
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bC
	S = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	cc = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[264])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[265])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if T < 0 {
		goto e
	}
	if T == 0 {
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
		goto K
	default:
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 24961
	bN = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto M
	}
	aF = n + 7248
N:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	if l2 < 2 {
		goto O
	}
	aG = 4
P:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aG
	bO = m.G10
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, n+94797, b)
	a = m.M
b:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if P == 0 {
		goto f
	}
	bv = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bv {
		goto f
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bw
	if bw != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Q == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bx {
		goto g
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = by
	if by != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
g:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		goto h
	}
	bz = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bz {
		goto h
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bA
	if bA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	bB = m.G1
	Fn10504(m, bB+12388, 42, bB+3078)
	a = m.M
	s = 0
c:
	m.G0 = b + 112
	return s
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if O == 0 {
		goto b
	}
	bt = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bt {
		goto b
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bu
	if bu != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bs
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = N + 12537
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = N + 7675
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = N + 24961
	b9 = m.G10
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = m.Env.PyErr_Format(m, ca, N+94797, b+32)
	a = m.M
	goto e
a:
	bR = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[266])))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+100))
	af = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bT = *(*int32)(unsafe.Add(a, uint32(af)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aI == 0 {
		goto Q
	}
	bU = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, af, aH)
	a = m.M
	c = bU
R:
	if c != 0 {
		goto S
	}
	al = 55
	am = 0
x:
	bh = m.G1
	Fn10504(m, bh+12388, al, bh+3078)
	a = m.M
	k = am
	l = 0
y:
	if k == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	I = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if I == 0 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		goto j
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	J = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if J == 0 {
		goto k
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bm {
		goto k
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bn
	if bn != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	K = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		goto l
	}
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		goto l
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if L == 0 {
		s = l
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bq {
		s = l
		goto c
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = br
	if br != 0 {
		s = l
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	s = l
	goto c
r:
	Z = 0
	switch l2 + -2 {
	case 0:
		aa = Z
		ab = Z
		goto z
	case 1:
		ay = Z
		goto A
	case 2:
		goto T
	default:
		goto L
	}
s:
	bF = m.G1
	bG = Fn10550(m, l3, l1+l2<<2, b+64, b+96, l2, T, bF+12537)
	a = m.M
	if bG < 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if as != 0 {
		t = as
		goto U
	}
	bH = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bH)))
	if 1073741823 < at {
		goto V
	}
	bI = m.G5
	*(*int32)(unsafe.Add(a, uint32(bI))) = at + 1
V:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	t = au
U:
	av = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if av != 0 {
		v = av
		goto W
	}
	u = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = u
	v = u
W:
	if 1 < uint32(l2) {
		o = t
		p = v
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bJ == 0 {
		bs = l2
		goto w
	}
	Y = l2 + 1
	if Y == 2 {
		o = t
		p = v
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b+96+Y<<2)))
	if bK == 0 {
		bs = Y
		goto w
	}
	o = t
	p = v
	goto a
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ar {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ar + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = X
	goto s
u:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aq {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aq + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = W
	goto t
v:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = V
	goto u
K:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ao {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ao + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = U
	goto v
z:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aA {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aA + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aB {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = aB + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ad
	if aa != 0 {
		ae = aa
		goto ae
	}
	bL = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(bL)))
	if 1073741823 < aC {
		goto af
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = aC + 1
af:
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aD
	ae = aD
ae:
	if ab != 0 {
		o = ae
		p = ab
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(an)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	o = ae
	p = y
	goto a
A:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < az {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = az + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	aa = x
	ab = ay
	goto z
T:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ax {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ax + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = w
	ay = w
	goto A
M:
	aF = n + 7675
	goto N
O:
	aG = 2
	goto P
Q:
	bV = m.Env.PyObject_GetAttr(m, af, aH)
	a = m.M
	c = bV
	goto R
S:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bW = m.G30
	if aJ == bW {
		goto aj
	}
	bX = m.G31
	if aJ != bX {
		goto ak
	}
aj:
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if aK <= 1073741823 {
		goto al
	}
	d = c
	C = 0
	r = 0
m:
	f = 0
	g = C
n:
	if r != 0 {
		goto am
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G30
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto an
	}
	if aP <= g {
		goto d
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(b2+g<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(ah)))
	if aQ < 1073741824 {
		aj = ah
		aS = aQ
		goto B
	}
	ak = ah
C:
	e = ak
	D = g + 1
ao:
	if f == 0 {
		goto o
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a2 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = a2 + 1
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bS
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	b6 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[267])))
	if h != 0 {
		goto aq
	}
	j = d
	G = e
	H = 56
	i = e
p:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bd {
		goto D
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = be
	if be != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	if i == 0 {
		goto q
	}
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bf {
		goto q
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bg
	if bg != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	al = H
	am = G
	goto x
E:
	ba = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
F:
	bc = 55
	F = 0
	if q == F {
		al = bc
		am = F
		goto x
	}
	j = q
	G = F
	H = bc
	i = F
	goto p
G:
	if 1073741823 < ag {
		d = z
		C = A
		r = B
		goto m
	}
	aO = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		d = z
		C = A
		r = B
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = z
	C = A
	r = B
	goto m
ak:
	q = m.Env.PyObject_GetIter(m, c)
	a = m.M
	if q == 0 {
		goto E
	}
	bY = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bY)+112))
	if aN == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	z = q
	ag = bZ
	A = -1
	B = aN
	goto G
al:
	aL = aK + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 0
	z = c
	ag = aL
	A = aM
	B = aM
	goto G
d:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto H
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
H:
	aX = m.G5
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aY <= 1073741823 {
		goto ar
	}
	k = f
	l = aX
	goto y
am:
	aT = m.T0[r].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aT != 0 {
		e = aT
		D = g
		goto ao
	}
	aU = m.Env.PyErr_Occurred(m)
	a = m.M
	if aU == 0 {
		goto d
	}
	b3 = m.G25
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn10556(m, aU, b4)
	a = m.M
	if b5 != 0 {
		goto as
	}
	j = d
	G = f
	H = 55
	i = 0
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(aj))) = aS + 1
	ak = aj
	goto C
an:
	if aP <= g {
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	aR = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aR {
		ak = ai
		goto C
	}
	aj = ai
	aS = aR
	goto B
as:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
ar:
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY + 1
	k = f
	l = aZ
	goto y
aq:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a3 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = a3 + 1
at:
	b7 = m.G1
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[268])))
	E = m.Env.PyObject_VectorcallMethod(m, b8, b+64, int32(-2147483645), h)
	a = m.M
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto I
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a6 {
		goto J
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a7
	if a7 != 0 {
		goto J
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
J:
	if E == 0 {
		j = d
		G = e
		H = 56
		i = 0
		goto p
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		f = e
		g = D
		goto n
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		f = e
		g = D
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	f = e
	g = D
	goto n
}
