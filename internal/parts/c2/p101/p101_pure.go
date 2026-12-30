//go:build !arm64 && !amd64

package p101

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p100"
	"unsafe"
)

func Fn520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a6, b, a7, A, B, L, C, a8, a9, j, q, ba, bb, bc, r int32
	var N, c, O, P, bd, be, e, Q, R, S, bf, bg, bh, bi, s, bj int32
	var bk, bl, T, U, V, W, X, Y, Z, D, aa, bm, bn, f, ab, ac int32
	var bo, bp, bq, br, ad, ae, af, ag, ah, E, F, ai, bs, bt, t, aj int32
	var ak, al, am, an, bu, bv, g, ao, ap, bw, bx, by, bz, aq, ar, as int32
	var at, au, bA, G, bB, n, av, aw, bC, bD, bE, ax, ay, az, bF, bG int32
	var u, aA, aB, aC, aD, h, bH, aE, bI, aF, bJ, bK, i, v, aG, bL int32
	var bM, H, I, aH, aI, aJ, aK, o, aL, k, aM, aN, w, aO, aP, aQ int32
	var aR, aS, aT, J, aU, aV, aW, aX, aY, x, y, aZ, a0, a1, a2, d int32
	var a3, l, z, a4, a5, p int32
	var bN int64
	_, _ = bc, bl
	K = 0
	a6 = m.G0
	b = a6 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = K
	a7 = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(a7)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == K {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto c
	}
	if A == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 47366
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+104387, b)
	a = m.M
c:
	W = m.G1
	Fn225(m, W+47353, 1256, W+2828)
	a = m.M
	p = 0
d:
	m.G0 = b + 64
	return p
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if z == 0 {
		p = l
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		p = l
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	p = l
	goto d
a:
	a3 = m.G1
	Fn225(m, a3+47353, d, a3+2828)
	a = m.M
	l = 0
	goto e
k:
	m.Env.X_Py_Dealloc(m, a2)
	a = m.M
	d = a1
	goto a
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		d = x
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		d = x
		goto a
	}
	a1 = x
	a2 = y
	goto k
I:
	if v <= 1073741823 {
		goto J
	}
	d = 1263
	goto a
b:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		l = aU
		goto e
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	l = aW
	goto e
f:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto b
K:
	if 1073741823 < E {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = E + 1
L:
	an = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = an
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, bv, b+56, int32(-2147483647), an)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto m
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if g != 0 {
		goto M
	}
	d = 1262
	goto a
n:
	if 1073741823 < F {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
N:
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ai
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	t = m.Env.PyObject_VectorcallMethod(m, bt, b+56, int32(-2147483647), ai)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto o
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if t != 0 {
		goto O
	}
	d = 1261
	goto a
p:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if af == 0 {
		goto K
	}
	F = E
	goto n
r:
	x = 1260
	y = ae
	goto l
s:
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Y {
		goto t
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = Z
	if Z != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != 0 {
		F = D
		goto n
	}
	if 1073741823 < D {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
P:
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto u
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if f == 0 {
		d = S
		goto a
	}
	bo = m.G12
	if f == bo {
		goto v
	}
	bp = m.G11
	if f == bp {
		goto v
	}
	bq = m.G5
	if f != bq {
		goto Q
	}
v:
	br = m.G12
	af = base.B2i32(f == br)
	goto p
R:
	V = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= V {
		X = V
		goto s
	}
	ae = e
	goto r
S:
	if j == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto c
g:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
T:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[1])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, be, b+56, int32(-2147483647), P)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto w
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	S = 1260
	if e == 0 {
		d = S
		goto a
	}
	bf = m.G12
	if e == bf {
		goto x
	}
	bg = m.G11
	if e == bg {
		goto x
	}
	bh = m.G5
	if e != bh {
		goto R
	}
x:
	bi = m.G12
	X = base.B2i32(e == bi)
	goto s
i:
	if l2 != 1 {
		goto H
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = N + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = r
	c = r
	goto g
j:
	C = 0
	a8 = m.G1
	a9 = Fn351(m, l3, l1+l2<<2, b+56, C, b+52, l2, A, a8+47366, C)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a9 < C {
		goto S
	}
	if l2 != 0 {
		c = j
		goto g
	}
	if j != 0 {
		c = j
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 47366
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = q + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = q + 104795
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, q+104387, b+32)
	a = m.M
	goto c
G:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < L {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = L + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	goto j
Q:
	ad = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ad {
		af = ad
		goto p
	}
	ae = f
	goto r
O:
	al = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = am
	if am == 0 {
		J = t
		goto f
	}
	goto b
M:
	bw = m.G12
	if g == bw {
		goto y
	}
	bx = m.G11
	if g == bx {
		goto y
	}
	by = m.G5
	if g != by {
		goto W
	}
y:
	bz = m.G12
	ar = base.B2i32(g == bz)
X:
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if ar == 0 {
		goto Y
	}
	au = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[5])))
	G = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(G)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bA, G, bB)
	a = m.M
	if n == 0 {
		goto Z
	}
	av = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < av {
		h = n
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = av + 1
	h = n
A:
	bH = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[7])))
	bI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aF == 0 {
		goto aa
	}
	bJ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, h, aE)
	a = m.M
	i = bJ
ab:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto I
	}
	if 1073741823 < v {
		goto B
	}
	aG = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
B:
	bL = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bM = m.G22
	if bL == bM {
		goto ac
	}
	o = i
	aL = b + 60
	k = 0
	aM = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aN = 0
	w = Fn236(m, o, aL, aM, aN)
	a = m.M
	if k == aN {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto C
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	if w != 0 {
		goto ae
	}
	d = 1263
	goto a
W:
	aq = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= aq {
		ar = aq
		goto X
	}
	x = 1262
	y = g
	goto l
Y:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
af:
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = az
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483647), az)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto D
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	if u != 0 {
		goto ag
	}
	d = 1265
	goto a
Z:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto E
	}
	bC = m.G17
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aw, bD)
	a = m.M
	if bE != 0 {
		goto ah
	}
	d = 1263
	goto a
E:
	ax = Fn244(m, G)
	a = m.M
	if ax != 0 {
		h = ax
		goto A
	}
	d = 1263
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
ag:
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto b
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto b
	}
	J = u
	goto f
aa:
	bK = m.Env.PyObject_GetAttr(m, h, aE)
	a = m.M
	i = bK
	goto ab
ac:
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	I = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aH + 1
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aI + 1
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aJ {
		goto F
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aK
	if aK != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	o = H
	aL = b + 56
	k = I
	aM = 2
	goto ad
ae:
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto b
	}
	J = w
	goto f
J:
	aX = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	aY = 1263
	if aX != 0 {
		d = aY
		goto a
	}
	a1 = aY
	a2 = h
	goto k
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bd, b, S, z, A, T, B, U, C, V, D, be, bf, bg, bh int32
	var W, bi, bj, bk, E, bl, F, X, Y, G, Z, H, aa, bm, ab, bn int32
	var bo, i, bp, ac, ad, bq, br, bs, bt, ae, bu, af, I, bv, ag, bw int32
	var bx, c, ah, ai, J, by, aj, bz, bA, bB, bC, bD, bE, bF, bG, bH int32
	var bI, bJ, p, ak, al, bK, bL, g, K, am, an, ao, ap, bM, L, bN int32
	var j, aq, ar, bO, bP, bQ, as, f, N, bR, bS, k, bT, bU, O, P int32
	var at, au, av, aw, l, ax, ay, bV, az, n, q, aA, aB, aC, aD, aE int32
	var aF, o, aG, aH, aI, aJ, aK, aL, aM, Q, aN, aO, aP, aQ, aR, d int32
	var e, h, r, aS, aT, aU, aV, aW, aX, aY, s, aZ, a0, t, a1, a2 int32
	var u, a3, a4, a5, v, bW, bX, bY, w, a6, a7, x, a8, a9, y, ba int32
	var bb, bc int32
	var bZ, b0 int64
	_, _, _ = bp, bs, bY
	R = 0
	bd = m.G0
	b = bd - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	S = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == R {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto f
	}
	if z == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 35683
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	bp = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ac = i + 4536
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ac
	if l2 < 2 {
		goto H
	}
	ad = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ad
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, i+104387, b)
	a = m.M
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if x == 0 {
		goto g
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a8 {
		goto g
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a9
	if a9 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if y == 0 {
		goto h
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ba {
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bb
	if bb != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	bc = m.G1
	Fn225(m, bc+35670, 1416, bc+2828)
	a = m.M
d:
	m.G0 = b + 96
	return 0
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a6 {
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a7
	if a7 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
r:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 35683
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 21106
	bW = m.G13
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, v+104387, b+32)
	a = m.M
	goto f
b:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[10])))
	I = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == ae {
		goto J
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, I, af)
	a = m.M
	c = bw
K:
	ah = 1421
	ai = 0
	if c != 0 {
		goto L
	}
	d = ai
	e = 0
	h = ah
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if r == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aW = m.G1
	Fn225(m, aW+35670, h, aW+2828)
	a = m.M
	if e == 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if s == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if t == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
l:
	u = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if u == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a3 {
		goto d
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a4
	if a4 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
n:
	switch l2 + -2 {
	case 0:
		Y = 1
		goto s
	case 1:
		goto M
	default:
		goto E
	}
o:
	D = 0
	be = m.G1
	bf = Fn351(m, l3, l1+l2<<2, b+64, D, b+80, l2, z, be+35683, D)
	a = m.M
	if bf < D {
		goto f
	}
	bg = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if bg != 0 {
		goto N
	}
	bh = m.G11
	W = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < W {
		goto O
	}
	bi = m.G11
	*(*int32)(unsafe.Add(a, uint32(bi))) = W + 1
O:
	bj = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bj
N:
	if 1 < uint32(l2) {
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bk == 0 {
		a5 = l2
		goto r
	}
	E = l2 + 1
	if E == 2 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b+80+E<<2)))
	if bl == 0 {
		a5 = E
		goto r
	}
	goto b
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto p
D:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = A
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	if Y == 0 {
		goto b
	}
	bm = m.G11
	ab = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < ab {
		goto U
	}
	bn = m.G11
	*(*int32)(unsafe.Add(a, uint32(bn))) = ab + 1
U:
	bo = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bo
	goto b
M:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	Y = 0
	goto s
F:
	ac = i + 5039
	goto G
H:
	ad = 2
	goto I
J:
	bx = m.Env.PyObject_GetAttr(m, I, af)
	a = m.M
	c = bx
	goto K
L:
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G25
	if J != by {
		goto W
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
Y:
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
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[12])))
	g = Fn435(m, b+92, bL)
	a = m.M
	if g != 0 {
		goto Z
	}
	d = ai
	e = 0
	h = ah
	goto a
u:
	d = 0
	e = g
	h = 1422
	goto a
v:
	d = 0
	e = aQ
	h = aR
	goto a
w:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	aQ = aO
	aR = aP
	goto v
aa:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if aJ < 1073741824 {
		goto ab
	}
	aK = m.G1
	Fn225(m, aK+35670, 1421, aK+2828)
	a = m.M
	goto e
W:
	bz = m.G24
	if J != bz {
		goto ac
	}
	bA = m.G24
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
	bC = m.T0[bB].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	p = bC
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = p
	if p == 0 {
		goto aa
	}
	goto Y
ac:
	bD = m.G23
	if J == bD {
		bE = m.G23
		bF = *(*int32)(unsafe.Add(a, uint32(bE)+44))
		bG = m.T0[bF].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		p = bG
		goto x
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[11])))
	bJ = m.Env.PyObject_Format(m, c, bI)
	a = m.M
	p = bJ
	goto x
Z:
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		goto y
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	if an != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
y:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	ap = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[5])))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[13])))
	bN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bM, L, bN)
	a = m.M
	if j == ao {
		goto ad
	}
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		f = j
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aq + 1
	f = j
z:
	N = 1422
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[14])))
	k = m.Env.PyUnicode_Concat(m, g, bS)
	a = m.M
	if k == 0 {
		d = f
		e = g
		h = N
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bU = m.G22
	if bT == bU {
		goto ae
	}
	l = f
	ax = b + 68
	ay = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bV = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bV
	az = 0
	n = Fn236(m, l, ax, ay, az)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if q == az {
		goto m
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto m
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto A
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aE = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aE {
		goto B
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aF
	if aF != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	if n == 0 {
		aQ = g
		aR = N
		goto v
	}
	o = 0
	Fn273(m, n, o, o, o)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		d = o
		e = g
		h = N
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	aI = 1422
	if aH == 0 {
		aN = n
		aO = g
		aP = aI
		goto w
	}
	d = o
	e = g
	h = aI
	goto a
ad:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ag
	}
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, ar, bP)
	a = m.M
	if bQ == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	as = Fn244(m, L)
	a = m.M
	if as == 0 {
		goto u
	}
	f = as
	goto z
ae:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = O
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < at {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = at + 1
ah:
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < au {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = au + 1
ai:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto C
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	l = P
	ax = b + 64
	ay = 2
	goto af
ab:
	aL = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	aM = 1421
	Q = 0
	if aL != 0 {
		d = Q
		e = Q
		h = aM
		goto a
	}
	aN = c
	aO = Q
	aP = aM
	goto w
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bg, b, bh, P, Q, ae, bi, bj, k, z, bk, bl, bm, A, af int32
	var s, R, S, ag, bn, d, t, bo, T, l, bp, ah, U, B, bq, br int32
	var bs, ai, aj, ak, V, al, bt, W, f, g, bu, am, bv, an, bw, bx int32
	var c, X, by, bz, bA, ao, bB, bC, o, p, ap, aq, Y, Z, ar, as int32
	var n, h, C, D, q, at, au, av, aw, ax, ay, E, az, aA, aB, aC int32
	var aD, u, aE, aF, aa, aG, bD, aH, bE, bF, e, ab, bG, aI, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, F, v, bS, bT, w, ac, aJ int32
	var aK, aL, bU, bV, x, aM, aN, aO, bW, aP, aQ, r, G, H, aR, I int32
	var aS, aT, aU, aV, aW, aX, J, aY, aZ, K, a0, a1, L, a2, a3, N int32
	var a4, a5, a6, i, j, a7, a8, a9, ba, bb, bc, O, bd, be, bf, y int32
	var bX int64
	_, _ = bm, bs
	ad = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ad
	bh = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bX
	if l3 == ad {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if P < 0 {
		goto a
	}
	if P == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 35026
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, B+104387, b)
	a = m.M
a:
	bf = m.G1
	Fn557(m, bf+35014, 168, bf+1090)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
v:
	bu = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[16])))
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if an == 0 {
		goto D
	}
	bw = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	c = bw
E:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = X
	if c != 0 {
		goto F
	}
	by = m.G4
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn556(m, t, bz)
	a = m.M
	if bA != 0 {
		goto G
	}
	G = X
	H = 171
e:
	aR = *(*int32)(unsafe.Add(a, uint32(t)+92))
	I = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = W
	if I == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
f:
	if f == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
g:
	if g == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
h:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
j:
	L = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if L == 0 {
		goto k
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a2 {
		goto k
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a3
	if a3 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if N == 0 {
		goto l
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a4 {
		goto l
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a5
	if a5 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
l:
	a6 = m.G1
	Fn557(m, a6+35014, H, a6+1090)
	a = m.M
	i = G
	j = 0
d:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto w
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if c == 0 {
		goto m
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a9 {
		goto m
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	if ba != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if i == 0 {
		goto n
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bb {
		goto n
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bc
	if bc != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
n:
	O = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if O == 0 {
		y = j
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bd {
		y = j
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = be
	if be != 0 {
		y = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = j
	goto c
H:
	ak = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ak + 1
I:
	V = *(*int32)(unsafe.Add(a, uint32(l)+4))
	al = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = al + 1
J:
	bt = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	W = l
	f = V
	g = bt
	goto v
K:
	if k == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
o:
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(s)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		d = S
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
	bn = *(*int32)(unsafe.Add(a, uint32(s)+4))
	d = bn
L:
	t = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bo = *(*int32)(unsafe.Add(a, uint32(t)+92))
	T = bo
M:
	l = *(*int32)(unsafe.Add(a, uint32(T)))
	if l == 0 {
		goto N
	}
	bp = m.G5
	if l != bp {
		goto H
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ah != 0 {
		T = ah
		goto M
	}
	U = 0
	W = U
	f = U
	g = U
	goto v
t:
	if l2 != 1 {
		goto C
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A
	s = A
	goto o
u:
	bi = m.G1
	bj = Fn638(m, l3, l1+l2<<2, b+56, b+52, l2, P, bi+35026)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bj < 0 {
		goto K
	}
	if l2 != 0 {
		s = k
		goto o
	}
	if k != 0 {
		s = k
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 35026
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, z+104387, b+32)
	a = m.M
	goto a
B:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ae + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto u
D:
	bx = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	c = bx
	goto E
G:
	aa = m.G1
	Fn557(m, aa+35014, 171, aa+1090)
	a = m.M
	Fn558(m, t, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aH == 0 {
		goto Q
	}
	bE = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, d, aG)
	a = m.M
	e = bE
R:
	if e != 0 {
		goto S
	}
	G = X
	H = 173
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G22
	if bB == bC {
		goto U
	}
	n = c
	h = 0
	C = b + 60
	D = -2147483647
p:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	q = Fn587(m, n, C, D)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q
	if h == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if q != 0 {
		goto V
	}
	G = av
	H = 176
	goto e
U:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	Y = 2
	Z = b + 56
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		n = p
		h = o
		C = Z
		D = Y
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		n = p
		h = o
		C = Z
		D = Y
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = p
	h = o
	C = Z
	D = Y
	goto p
V:
	ay = *(*int32)(unsafe.Add(a, uint32(t)+92))
	E = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = W
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if E == az {
		goto r
	}
	aA = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
r:
	if f == 0 {
		goto s
	}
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
	u = 0
	if g == u {
		i = u
		j = q
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		i = u
		j = q
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		i = u
		j = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	i = u
	j = q
	goto d
Q:
	bF = m.Env.PyObject_GetAttr(m, d, aG)
	a = m.M
	e = bF
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G25
	if ab != bG {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
aa:
	v = 174
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[18])))
	w = Fn665(m, b+64, bT)
	a = m.M
	if w == 0 {
		r = v
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aJ = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
y:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	x = Fn587(m, bV, b+60, -2147483647)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
z:
	if x == 0 {
		r = v
		goto b
	}
	aO = 0
	bW = m.G5
	Fn595(m, x, aO, aO, bW)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		r = v
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		r = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = v
b:
	G = e
	H = r
	goto e
Y:
	bH = m.G24
	if ab != bH {
		goto ab
	}
	bI = m.G24
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+44))
	bK = m.T0[bJ].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	F = bK
A:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	if F != 0 {
		goto aa
	}
	r = 174
	goto b
ab:
	bL = m.G23
	if ab == bL {
		bM = m.G23
		bN = *(*int32)(unsafe.Add(a, uint32(bM)+44))
		bO = m.T0[bN].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		F = bO
		goto A
	}
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[19])))
	bR = m.Env.PyObject_Format(m, e, bQ)
	a = m.M
	F = bR
	goto A
}
func Fn676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bf, b, bg, R, S, ad, bh, bi, o, D, bj, bk, bl, E, ae int32
	var v, af, T, ag, bm, f, w, bn, U, p, bo, ah, V, F, bp, bq int32
	var br, ai, aj, ak, W, al, bs, X, g, h, bt, am, bu, an, bv, bw int32
	var c, G, bx, by, bz, ao, bA, bB, s, t, ap, aq, Y, Z, ar, as int32
	var q, k, H, I, u, at, au, av, aw, ax, ay, J, az, aA, aB, aC int32
	var aD, x, aE, aF, aa, aG, bC, aH, bD, bE, d, ab, bF, aI, bG, bH int32
	var bI, bJ, bK, bL, bM, bN, bO, bP, bQ, K, r, y, bR, bS, z, aJ int32
	var aK, aL, bT, bU, A, aM, aN, B, bV, aO, aP, i, e, j, aQ, L int32
	var aR, aS, aT, aU, aV, aW, N, aX, aY, O, aZ, a0, P, a1, a2, a3 int32
	var a4, a5, l, n, a6, a7, a8, a9, ba, bb, Q, bc, bd, be, C int32
	var bW int64
	_, _ = bl, br
	ac = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bg = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == ac {
		goto s
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto s
	}
	switch l2 {
	case 0:
		goto t
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = F + 41909
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F + 104795
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, F+104387, b)
	a = m.M
b:
	be = m.G1
	Fn557(m, be+41897, 250, be+1090)
	a = m.M
	C = 0
c:
	m.G0 = b + 80
	return C
u:
	bt = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[20])))
	bu = *(*int32)(unsafe.Add(a, uint32(f)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if an == 0 {
		goto D
	}
	bv = m.T0[an].(func(*base.Module, int32, int32) int32)(m, f, am)
	a = m.M
	c = bv
E:
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	if c != 0 {
		goto F
	}
	bx = m.G4
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn556(m, w, by)
	a = m.M
	if bz != 0 {
		goto G
	}
	i = 0
	e = G
	j = 256
a:
	aQ = *(*int32)(unsafe.Add(a, uint32(w)+92))
	L = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = X
	if L == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
e:
	if g == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
j:
	if e == 0 {
		goto k
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto k
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	a5 = m.G1
	Fn557(m, a5+41897, j, a5+1090)
	a = m.M
	l = i
	n = 0
d:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		goto v
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if c == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		C = n
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bc {
		C = n
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bd
	if bd != 0 {
		C = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	C = n
	goto c
H:
	ak = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ak + 1
I:
	W = *(*int32)(unsafe.Add(a, uint32(p)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
J:
	bs = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	X = p
	g = W
	h = bs
	goto u
K:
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
n:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = af
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	T = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ag {
		f = T
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ag + 1
	bm = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = bm
L:
	w = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bn = *(*int32)(unsafe.Add(a, uint32(w)+92))
	U = bn
M:
	p = *(*int32)(unsafe.Add(a, uint32(U)))
	if p == 0 {
		goto N
	}
	bo = m.G5
	if p != bo {
		goto H
	}
N:
	ah = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if ah != 0 {
		U = ah
		goto M
	}
	V = 0
	X = V
	g = V
	h = V
	goto u
s:
	if l2 != 1 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E
	v = E
	goto n
t:
	bh = m.G1
	bi = Fn638(m, l3, l1+l2<<2, b+56, b+52, l2, R, bh+41909)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto K
	}
	if l2 != 0 {
		v = o
		goto n
	}
	if o != 0 {
		v = o
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 41909
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, D+104387, b+32)
	a = m.M
	goto b
B:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto t
D:
	bw = m.Env.PyObject_GetAttr(m, f, am)
	a = m.M
	c = bw
	goto E
G:
	aa = m.G1
	Fn557(m, aa+41897, 256, aa+1090)
	a = m.M
	Fn558(m, w, b+76, b+68, b+72)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[17])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if aH == 0 {
		goto Q
	}
	bD = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, f, aG)
	a = m.M
	d = bD
R:
	if d != 0 {
		goto S
	}
	i = 0
	e = G
	j = 258
	goto a
F:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G22
	if bA == bB {
		goto U
	}
	q = c
	k = 0
	H = b + 60
	I = -2147483647
o:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	u = Fn587(m, q, H, I)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = u
	if k == 0 {
		goto p
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto p
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	av = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	if u != 0 {
		goto V
	}
	i = 0
	e = av
	j = 261
	goto a
U:
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
W:
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aq + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	Y = 2
	Z = b + 56
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		q = t
		k = s
		H = Z
		I = Y
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		q = t
		k = s
		H = Z
		I = Y
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = t
	k = s
	H = Z
	I = Y
	goto o
V:
	ay = *(*int32)(unsafe.Add(a, uint32(w)+92))
	J = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = X
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = az
	if J == az {
		goto q
	}
	aA = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
q:
	if g == 0 {
		goto r
	}
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto r
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	x = 0
	if h == x {
		l = x
		n = u
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		l = x
		n = u
		goto d
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		l = x
		n = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	l = x
	n = u
	goto d
Q:
	bE = m.Env.PyObject_GetAttr(m, f, aG)
	a = m.M
	d = bE
	goto R
S:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = m.G25
	if ab != bF {
		goto Y
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		r = d
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
	r = d
x:
	y = 259
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[21])))
	z = m.Env.PyUnicode_Concat(m, bS, r)
	a = m.M
	if z != 0 {
		goto Z
	}
	i = d
	e = r
	j = y
	goto a
Y:
	bG = m.G24
	if ab != bG {
		goto aa
	}
	bH = m.G24
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+44))
	bJ = m.T0[bI].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	K = bJ
y:
	if K != 0 {
		r = K
		goto x
	}
	i = d
	e = G
	j = 259
	goto a
aa:
	bK = m.G23
	if ab == bK {
		bL = m.G23
		bM = *(*int32)(unsafe.Add(a, uint32(bL)+44))
		bN = m.T0[bM].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		K = bN
		goto y
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[19])))
	bQ = m.Env.PyObject_Format(m, d, bP)
	a = m.M
	K = bQ
	goto y
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	A = Fn587(m, bU, b+60, -2147483647)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto A
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if A == 0 {
		i = d
		e = aL
		j = y
		goto a
	}
	B = 0
	bV = m.G5
	Fn595(m, A, B, B, bV)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		i = d
		e = B
		j = y
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		i = d
		e = B
		j = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	i = d
	e = B
	j = y
	goto a
}
func Fn842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, ab, aY, x, ac, F, ad, G, ae, H, aZ, a0, I, af, J int32
	var ag, y, a1, a2, a3, K, a4, a5, ah, L, N, ai, a6, aj, ak, O int32
	var l, n, a7, a8, a9, ba, al, c, e, p, bb, am, bc, bd, be, P int32
	var an, bf, bg, ao, bh, bi, ap, bj, z, Q, aq, ar, as, at, q, bk int32
	var au, R, S, T, bl, bm, U, av, bn, V, aw, bo, bp, ax, bq, br int32
	var bs, bt, bu, bv, bw, ay, bx, by, az, bz, W, bA, bB, bC, X, bD int32
	var bE, aA, bF, bG, bH, bI, bJ, aB, bK, bL, bM, bN, bO, bP, bQ, aC int32
	var Y, bR, bS, o, aD, f, aE, Z, bT, bU, aF, d, g, j, aG, bV int32
	var aH, bW, aI, bX, bY, k, aJ, aK, aL, bZ, b0, r, aM, aa, aN, i int32
	var h, A, aO, aP, B, aQ, aR, s, C, b1, b2, b3, D, aS, aT, E int32
	var aU, aV, aW, t, u int32
	var b4 int64
	var b5, b6, v, w float64
	_, _ = a3, b3
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ab = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aY
	b4 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == 0 {
		goto q
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto g
	}
	if x == 0 {
		goto q
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto r
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 35779
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, y+104387, b)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto k
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	aW = m.G1
	Fn702(m, aW+35751, 259, aW+1578)
	a = m.M
	t = 0
	u = b
i:
	m.G0 = u + 80
	return t
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 35779
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, C+104387, b+32)
	a = m.M
	goto g
z:
	s = l + 2
	goto f
A:
	s = l + 3
	goto f
j:
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	e = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bb = m.G23
	if p != bb {
		goto B
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bc = m.G23
	if am != bc {
		goto C
	}
	b5 = *(*float64)(unsafe.Add(a, uint32(c)+8))
	b6 = *(*float64)(unsafe.Add(a, uint32(e)+8))
	bd = m.G12
	if base.F64_ne(b6, b5) != 0 {
		goto a
	}
	d = bd
	g = 1
b:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if g != 0 {
		goto D
	}
	if 1073741823 < j {
		goto s
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	bV = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[24])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aI == 0 {
		goto E
	}
	bX = m.T0[aI].(func(*base.Module, int32, int32) int32)(m, c, aH)
	a = m.M
	k = bX
F:
	if k == 0 {
		goto t
	}
	aJ = m.Env.PySequence_Contains(m, k, e)
	a = m.M
	if aJ < 0 {
		aa = k
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	bZ = m.G11
	b0 = m.G12
	if aJ == 1 {
		goto G
	}
	r = bZ
H:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		i = r
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aM + 1
	i = r
	h = b
e:
	A = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if A == 0 {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(h)+76))
	if B == 0 {
		t = i
		u = h
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = i
		u = h
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = i
		u = h
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = i
	u = h
	goto i
v:
	ah = (2 - l2) & 3
	if ah == 0 {
		O = l2
		goto I
	}
	L = l2
	N = b + 72 + l2<<2
	ai = ah
J:
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a6 == 0 {
		s = L
		goto f
	}
	aj = L + 1
	ak = ai + -1
	if ak != 0 {
		L = aj
		N = N + 4
		ai = ak
		goto J
	}
	O = aj
I:
	if uint32(l2+1) < 3 {
		goto j
	}
	l = O
	n = b + 72 + O<<2
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(n)))
	if a7 == 0 {
		s = l
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if a8 != 0 {
		goto L
	}
	s = l + 1
	goto f
w:
	K = 0
	a4 = m.G1
	a5 = Fn785(m, l3, ac, b+56, K, b+72, l2, x, a4+35779, K)
	a = m.M
	if a5 < K {
		goto g
	}
	goto v
q:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto j
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	aZ = m.G1
	a0 = Fn785(m, l3, ac, b+56, H, b+72, l2, x, aZ+35779, H)
	a = m.M
	if a0 < H {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto r
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a9 == 0 {
		goto z
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if ba == 0 {
		goto A
	}
	al = l + 4
	if al != 2 {
		l = al
		n = n + 16
		goto K
	}
	goto j
l:
	Fn684(m, aa)
	a = m.M
	aN = m.G1
	Fn702(m, aN+35751, 262, aN+1578)
	a = m.M
	i = 0
	h = b
	goto e
t:
	aa = 0
	goto l
d:
	aE = m.G12
	Z = base.B2i32(f == aE)
	if f == aE {
		d = f
		g = Z
		goto b
	}
	bT = m.G11
	if f == bT {
		d = f
		g = Z
		goto b
	}
	bU = m.G5
	if f == bU {
		d = f
		g = Z
		goto b
	}
	aF = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aF < 0 {
		aa = f
		goto l
	}
	d = f
	g = aF
	goto b
n:
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		f = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
	f = o
	goto d
o:
	bS = m.G11
	o = bS
	goto n
p:
	bR = m.G12
	if Y == 0 {
		o = bR
		goto n
	}
	goto o
c:
	aC = m.Env.PyObject_RichCompare(m, e, c, int32(2))
	a = m.M
	if aC != 0 {
		f = aC
		goto d
	}
	goto t
a:
	bQ = m.G11
	d = bQ
	g = 0
	goto b
B:
	bh = m.G24
	if p != bh {
		goto Q
	}
	bi = m.G12
	if e != c {
		goto R
	}
	d = bi
	g = 1
	goto b
C:
	be = m.G24
	if am != be {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(P) {
		goto S
	}
	an = 1
	bf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bg = m.G12
	if base.F64_ne(v, base.F64_convert_i32_s(bf*(an-P&3))) != 0 {
		goto a
	}
	d = bg
	g = an
	goto b
S:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(v)<<1) {
		goto a
	}
	ao = P & 3
	if base.F64_ge(v, float64(0)) == 0 {
		goto T
	}
	if 1 < uint32(ao) {
		goto a
	}
	if base.F64_lt(v, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto a
T:
	if ao == 0 {
		goto a
	}
	if base.F64_gt(v, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
U:
	bO = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Y = bO - bP
	goto p
Q:
	bq = m.G25
	if p != bq {
		goto V
	}
	br = m.G12
	if e != c {
		goto W
	}
	d = br
	g = 1
	goto b
R:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G24
	if ap != bj {
		goto X
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if z != Q {
		goto Y
	}
	q = int32(uint32(z) >> 3)
Z:
	bk = m.G12
	if q == 0 {
		o = bk
		goto n
	}
	if q == 1 {
		goto U
	}
	au = q<<2 + 8
	R = e + au
	S = q
	T = c + au
aa:
	bl = *(*int32)(unsafe.Add(a, uint32(R)))
	bm = *(*int32)(unsafe.Add(a, uint32(T)))
	U = bl - bm
	if uint32(S) < 2 {
		Y = U
		goto p
	}
	av = -4
	if U == 0 {
		R = R + av
		S = S + -1
		T = T + av
		goto aa
	}
	Y = U
	goto p
X:
	bn = m.G23
	if ap != bn {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(V) {
		goto ab
	}
	aw = 1
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = m.G12
	if base.F64_ne(w, base.F64_convert_i32_s(bo*(aw-V&3))) != 0 {
		goto a
	}
	d = bp
	g = aw
	goto b
Y:
	aq = 3
	ar = z & aq
	if ar != Q&aq {
		goto o
	}
	as = 3
	at = int32(uint32(z) >> (uint(as) % 32))
	if base.B2i32(at-int32(uint32(Q)>>(uint(as)%32)) != 0)&base.B2i32(ar != 1) != 0 {
		goto o
	}
	q = at
	goto Z
ab:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(w)<<1) {
		goto a
	}
	ax = V & 3
	if base.F64_ge(w, float64(0)) == 0 {
		goto ac
	}
	if 1 < uint32(ax) {
		goto a
	}
	if base.F64_lt(w, float64(1.073741824e+09)) != 0 {
		goto a
	}
	goto c
ac:
	if ax == 0 {
		goto a
	}
	if base.F64_gt(w, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto a
V:
	bx = m.G39
	if p != bx {
		goto ad
	}
	by = m.G12
	if e != c {
		goto ae
	}
	d = by
	g = 1
	goto b
W:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G25
	if bs != bt {
		goto c
	}
	bu = m.G11
	bv = m.G12
	bw = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	if bw != 0 {
		goto af
	}
	ay = bu
ag:
	f = ay
	goto d
af:
	ay = bv
	goto ag
ad:
	bI = m.G40
	if p != bI {
		goto c
	}
	bJ = m.G12
	if e != c {
		goto ah
	}
	d = bJ
	g = 1
	goto b
ae:
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bz = m.G39
	if az != bz {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if W != bA {
		goto a
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bB != bC {
		goto a
	}
	X = 1
	bD = m.G12
	if W == X {
		d = bD
		g = X
		goto b
	}
	bE = m.G12
	aA = 16
	bF = m.Env.Memcmp(m, e+aA, c+aA, W)
	a = m.M
	if bF != 0 {
		goto a
	}
	d = bE
	g = X
	goto b
ai:
	bG = m.G40
	if az != bG {
		goto c
	}
	bH = Fn843(m, e, c)
	a = m.M
	f = bH
	goto d
ah:
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G40
	if aB == bK {
		bL = Fn844(m, e, c)
		a = m.M
		f = bL
		goto d
	}
	bM = m.G39
	if aB != bM {
		goto c
	}
	bN = Fn845(m, e, c)
	a = m.M
	f = bN
	goto d
D:
	if 1073741823 < j {
		i = d
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	if j == 1073741823 {
		i = d
		h = b
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		i = d
		h = b
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = d
	h = b
	goto e
E:
	bY = m.Env.PyObject_GetAttr(m, c, aH)
	a = m.M
	k = bY
	goto F
G:
	r = b0
	goto H
}
func Fn1067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, o, U, D, V, E, W, bd, be, F, X, G, Y int32
	var p, bf, bg, bh, bi, bj, Z, H, I, aa, bk, ab, ac, J, i, j int32
	var bl, bm, bn, bo, ad, bp, ae, d, c, bq, af, br, bs, f, ag, bt int32
	var bu, ah, q, ai, r, bv, bw, bx, by, aj, ak, bz, al, bA, K, bB int32
	var s, am, an, bC, bD, bE, ao, bF, L, bG, t, ap, aq, bH, bI, bJ int32
	var ar, bK, bL, bM, bN, as, at, bO, au, bP, N, bQ, u, av, aw, bR int32
	var bS, bT, ax, bU, O, bV, v, ay, az, bW, bX, bY, aA, aB, aC, aD int32
	var aE, aF, P, aG, g, bZ, b0, w, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, Q, R, S, aQ, h, b1, b2, x, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, e, a1, k, y, a2, a3, z, a4, a5, l, A, b3, b4 int32
	var b5, B, a6, a7, C, a8, a9, ba, n int32
	var b6 int64
	_, _ = bh, b5
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	b6 = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto g
	}
	if o == 0 {
		goto o
	}
	U = l1 + l2<<2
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
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 40165
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, p+104387, b)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	ba = m.G1
	Fn886(m, ba+40149, 815, ba+2447)
	a = m.M
	n = 0
i:
	m.G0 = b + 80
	return n
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto h
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto h
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto h
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 40165
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, A+104387, b+32)
	a = m.M
	goto g
E:
	l = i + 2
	goto b
F:
	l = i + 3
	goto b
j:
	bp = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[27])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if af == 0 {
		goto G
	}
	br = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	f = br
H:
	ag = 816
	if f == 0 {
		e = ag
		goto a
	}
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[28])))
	ah = Fn1057(m, f, bu)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if ah < 0 {
		goto I
	}
	if 1073741823 < q {
		goto q
	}
	ai = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if ah == 0 {
		goto J
	}
	if 1073741823 < r {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
K:
	bv = m.G12
	if d == bv {
		goto r
	}
	bw = m.G11
	if d == bw {
		goto r
	}
	bx = m.G5
	if d != bx {
		goto L
	}
r:
	by = m.G12
	ak = base.B2i32(d == by)
M:
	bz = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[29])))
	if ak == 0 {
		goto N
	}
	bA = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[30])))
	bB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, al, K, bB)
	a = m.M
	if s == 0 {
		goto O
	}
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741824 <= am {
		h = s
		goto k
	}
	S = s
	aQ = am
P:
	*(*int32)(unsafe.Add(a, uint32(S))) = aQ + 1
	h = S
k:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	b1 = m.G1
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	x = m.Env.PyObject_VectorcallMethod(m, b2, b+56, int32(-2147483646), int32(0))
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto t
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if x != 0 {
		goto Q
	}
	e = 817
a:
	a1 = m.G1
	Fn886(m, a1+40149, e, a1+2447)
	a = m.M
	k = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		n = k
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		n = k
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		n = k
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = k
	goto i
v:
	Z = (2 - l2) & 3
	if Z == 0 {
		J = l2
		goto R
	}
	H = l2
	I = b + 72 + l2<<2
	aa = Z
S:
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if bk == 0 {
		l = H
		goto b
	}
	ab = H + 1
	ac = aa + -1
	if ac != 0 {
		H = ab
		I = I + 4
		aa = ac
		goto S
	}
	J = ab
R:
	if uint32(l2+1) < 3 {
		goto j
	}
	i = J
	j = b + 72 + J<<2
T:
	bl = *(*int32)(unsafe.Add(a, uint32(j)))
	if bl == 0 {
		l = i
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bm != 0 {
		goto U
	}
	l = i + 1
	goto b
B:
	bi = m.G1
	bj = Fn978(m, l3, U, b+56, b+72, l2, o, bi+40165)
	a = m.M
	if bj < 0 {
		goto g
	}
	goto v
o:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto j
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	bd = m.G1
	be = Fn978(m, l3, U, b+56, b+72, l2, o, bd+40165)
	a = m.M
	if be < 0 {
		goto g
	}
	if 1 < uint32(l2) {
		goto j
	}
	goto v
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto p
U:
	bn = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bo == 0 {
		goto F
	}
	ad = i + 4
	if ad != 2 {
		i = ad
		j = j + 16
		goto T
	}
	goto j
G:
	bs = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	f = bs
	goto H
c:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		k = aY
		goto u
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	k = a0
	goto u
w:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	goto c
n:
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	e = R
	goto a
d:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if aN <= 1073741823 {
		goto Z
	}
	e = 817
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	w = m.Env.PyObject_VectorcallMethod(m, b0, b+56, int32(-2147483646), int32(0))
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto x
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto y
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	if w != 0 {
		goto aa
	}
	e = 819
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(P))) = aG + 1
	g = P
	goto e
f:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD <= 1073741823 {
		goto ab
	}
	e = 819
	goto a
I:
	if 1073741823 < q {
		e = ag
		goto a
	}
	aB = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	aC = 816
	if aB == 0 {
		Q = f
		R = aC
		goto n
	}
	e = aC
	goto a
J:
	if 1073741823 < r {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
ac:
	bK = m.G12
	if d == bK {
		goto A
	}
	bL = m.G11
	if d == bL {
		goto A
	}
	bM = m.G5
	if d != bM {
		goto ad
	}
A:
	bN = m.G12
	at = base.B2i32(d == bN)
ae:
	bO = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[29])))
	if at == 0 {
		goto af
	}
	bP = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[32])))
	bQ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, au, N, bQ)
	a = m.M
	if u == 0 {
		goto ag
	}
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741824 <= av {
		g = u
		goto e
	}
	P = u
	aG = av
	goto z
L:
	aj = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aj < 0 {
		goto d
	}
	ak = aj
	goto M
N:
	bF = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[33])))
	bG = *(*int32)(unsafe.Add(a, uint32(L)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, al, L, bG)
	a = m.M
	if t == 0 {
		goto ah
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap < 1073741824 {
		S = t
		aQ = ap
		goto P
	}
	h = t
	goto k
O:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto ai
	}
	bC = m.G17
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, an, bD)
	a = m.M
	if bE == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	ao = Fn899(m, K)
	a = m.M
	if ao != 0 {
		h = ao
		goto k
	}
	goto d
ah:
	aq = m.Env.PyErr_Occurred(m)
	a = m.M
	if aq == 0 {
		goto aj
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aq, bI)
	a = m.M
	if bJ == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ar = Fn899(m, L)
	a = m.M
	if ar == 0 {
		goto d
	}
	h = ar
	goto k
ad:
	as = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if as < 0 {
		goto f
	}
	at = as
	goto ae
af:
	bU = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[34])))
	bV = *(*int32)(unsafe.Add(a, uint32(O)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, au, O, bV)
	a = m.M
	if v == 0 {
		goto ak
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if ay < 1073741824 {
		P = v
		aG = ay
		goto z
	}
	g = v
	goto e
ag:
	aw = m.Env.PyErr_Occurred(m)
	a = m.M
	if aw == 0 {
		goto al
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aw, bS)
	a = m.M
	if bT == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	ax = Fn899(m, N)
	a = m.M
	if ax != 0 {
		g = ax
		goto e
	}
	goto f
ak:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto am
	}
	bW = m.G17
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_GivenExceptionMatches(m, az, bX)
	a = m.M
	if bY == 0 {
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aA = Fn899(m, O)
	a = m.M
	if aA == 0 {
		goto f
	}
	g = aA
	goto e
ab:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	aF = 819
	if aE != 0 {
		e = aF
		goto a
	}
	Q = c
	R = aF
	goto n
aa:
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto c
	}
	aX = w
	goto w
Z:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	aP = 817
	if aO != 0 {
		e = aP
		goto a
	}
	Q = c
	R = aP
	goto n
Q:
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto c
	}
	aX = x
	goto w
}
func Fn1924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, ae, bo, z, af, P, ag, Q, ah, bp, bq, R, ai, S, aj int32
	var A, br, bs, bt, bu, bv, ak, T, U, al, bw, am, an, V, l, n int32
	var bx, by, bz, bA, ao, bB, W, X, bC, ap, bD, aq, bE, bF, c, ar int32
	var bG, as, bH, bI, bJ, at, bK, bL, au, bM, av, aw, ax, ay, h, az int32
	var aA, bN, bO, Y, Z, aB, aC, bP, B, C, r, aa, ab, e, aD, aE int32
	var aF, aG, D, f, g, bQ, ac, aH, aI, aJ, s, aK, aL, aM, bR, aN int32
	var bS, aO, bT, bU, d, aP, bV, bW, t, aQ, ad, aR, aS, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, E, F, G, a1, a2, a3, a4, i, j, k, H int32
	var a5, a6, u, v, w, I, a7, a8, a9, o, p, q, ba, bb, bc, bd int32
	var J, be, bf, K, bg, bh, x, L, bX, bY, bZ, N, bi, bj, O, bk int32
	var bl, bm, y int32
	var b0 int64
	_, _, _ = bt, bJ, bZ
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ae = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bo
	b0 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	if l3 == 0 {
		goto q
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto q
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto r
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 44397
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, A+104387, b+16)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if O == 0 {
		goto h
	}
	bk = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bk {
		goto h
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bl
	if bl != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
h:
	bm = m.G1
	Fn1782(m, bm+44303, 522, bm+798)
	a = m.M
	y = 0
d:
	m.G0 = b + 112
	return y
b:
	N = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if N == 0 {
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto c
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = L + 44397
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L + 21106
	bX = m.G13
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = m.Env.PyErr_Format(m, bY, L+104387, b+48)
	a = m.M
	goto b
F:
	x = l + 2
	goto a
G:
	x = l + 3
	goto a
e:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	W = *(*int32)(unsafe.Add(a, uint32(b)+80))
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = X
	bC = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[37])))
	bD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if aq == X {
		goto H
	}
	bE = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, W, ap)
	a = m.M
	c = bE
I:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = c
	if c != 0 {
		goto J
	}
	ar = 0
	u = ar
	v = 524
	w = ar
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if I == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	a9 = m.G1
	Fn1782(m, a9+44303, v, a9+798)
	a = m.M
	o = u
	p = w
	q = 0
s:
	if o == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	if p == 0 {
		goto k
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto k
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if J == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < be {
		goto l
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bf
	if bf != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	K = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if K == 0 {
		y = q
		goto d
	}
	bg = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bg {
		y = q
		goto d
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bh
	if bh != 0 {
		y = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	y = q
	goto d
t:
	ak = (2 - l2) & 3
	if ak == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 80 + l2<<2
	al = ak
L:
	bw = *(*int32)(unsafe.Add(a, uint32(U)))
	if bw == 0 {
		x = T
		goto a
	}
	am = T + 1
	an = al + -1
	if an != 0 {
		T = am
		U = U + 4
		al = an
		goto L
	}
	V = am
K:
	if uint32(l2+1) < 3 {
		goto e
	}
	l = V
	n = b + 80 + V<<2
M:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		x = l
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto N
	}
	x = l + 1
	goto a
C:
	bu = m.G1
	bv = Fn1884(m, l3, af, b+88, b+80, l2, z, bu+44397)
	a = m.M
	if bv < 0 {
		goto b
	}
	goto t
q:
	if l2 != 2 {
		goto E
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aj {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aj + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = S
	goto e
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	bp = m.G1
	bq = Fn1884(m, l3, af, b+88, b+80, l2, z, bp+44397)
	a = m.M
	if bq < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
D:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	goto r
N:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto G
	}
	ao = l + 4
	if ao != 2 {
		l = ao
		n = n + 16
		goto M
	}
	goto e
H:
	bF = m.Env.PyObject_GetAttr(m, W, ap)
	a = m.M
	c = bF
	goto I
J:
	bG = m.G5
	if c != bG {
		goto S
	}
	as = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = as + 14935
	bH = m.G4
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, as+104551, b)
	a = m.M
T:
	a3 = 0
	a4 = 524
U:
	i = a3
	j = a4
	k = 0
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if H == 0 {
		u = i
		v = j
		w = k
		goto f
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a5 {
		u = i
		v = j
		w = k
		goto f
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a6
	if a6 != 0 {
		u = i
		v = j
		w = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	u = i
	v = j
	w = k
	goto f
u:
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
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = D
	f = D
	g = D
V:
	bQ = Fn1915(m, e, aE, b+108, b+100, b+104, aD)
	a = m.M
	switch bQ + 1 {
	case 0:
		E = f
		F = 524
		G = g
		goto w
	case 1:
		goto W
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if f == 0 {
		goto n
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto n
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aJ
	s = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == aJ {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	aM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aM
	bR = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[38])))
	bS = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aO == aM {
		goto X
	}
	bT = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, s, aN)
	a = m.M
	d = bT
Y:
	if d == 0 {
		goto x
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aP + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = ac
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bB
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bW, b+88, int32(-2147483645), int32(0))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = t
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ < 1073741824 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
p:
	if t == 0 {
		goto x
	}
	aU = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	f = ac
	g = s
	goto V
z:
	e = h
	aD = ay
	aE = 0
	goto u
S:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bK = m.G10
	bL = m.G1
	if at == bK {
		goto ab
	}
	au = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[40])))
	bM = m.G38
	if at != bM {
		goto ac
	}
ab:
	av = m.Env.PyDict_Size(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= 1073741823 {
		goto ad
	}
	r = c
	aa = 1
	ab = av
A:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	if r != 0 {
		e = r
		aD = aa
		aE = ab
		goto u
	}
	goto T
ac:
	if au == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	ay = 0
	h = m.Env.PyObject_VectorcallMethod(m, au, b+88, int32(-2147483647), ay)
	a = m.M
	if h != 0 {
		goto af
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = az
	a3 = az
	a4 = 524
	goto U
ad:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + ax
	r = c
	aa = ax
	ab = av
	goto A
g:
	r = B
	aa = 0
	ab = C
	goto A
ae:
	bP = m.Env.PyObject_GetIter(m, c)
	a = m.M
	B = bP
	C = 0
	goto g
af:
	aA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bN = m.G32
	if aA == bN {
		goto z
	}
	bO = m.G37
	if aA == bO {
		goto z
	}
	Y = m.Env.PyObject_GetIter(m, h)
	a = m.M
	Z = 0
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		B = Y
		C = Z
		goto g
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		B = Y
		C = Z
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	B = Y
	C = Z
	goto g
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a1 {
		i = E
		j = F
		k = G
		goto m
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a2
	if a2 != 0 {
		i = E
		j = F
		k = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = E
	j = F
	k = G
	goto m
x:
	E = ac
	F = 525
	G = s
	goto w
W:
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aW {
		goto B
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aX
	if aX != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aY = m.G5
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < aZ {
		o = f
		p = g
		q = aY
		goto s
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = aZ + 1
	o = f
	p = g
	q = a0
	goto s
X:
	bU = m.Env.PyObject_GetAttr(m, s, aN)
	a = m.M
	d = bU
	goto Y
aa:
	ad = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aS = ad
ah:
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto p
ag:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR
	goto ah
}
func Fn1933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, P, a3, s, Q, B, R, C, S, a4, a5, D, T, E, U int32
	var t, a6, a7, a8, a9, ba, V, F, G, W, bb, X, Y, H, l, n int32
	var bc, bd, be, bf, Z, bg, o, bh, c, d, bi, I, bj, bk, bl, bm int32
	var aa, i, bn, bo, bp, bq, br, J, ab, ac, ad, ae, bs, af, ag, bt int32
	var bu, bv, bw, ah, bx, ai, by, bz, u, k, bA, bB, aj, bC, v, bD int32
	var bE, bF, ak, j, al, bG, bH, bI, am, p, an, ao, w, bJ, bK, ap int32
	var aq, bL, ar, as, bM, bN, bO, bP, at, bQ, au, K, av, aw, ax, bR int32
	var ay, az, bS, bT, bU, bV, aA, bW, aB, L, aC, aD, aE, N, aF, aG int32
	var aH, bX, aI, aJ, bY, bZ, b0, b1, aK, b2, aL, g, h, aM, b3, O int32
	var aN, aO, aP, aQ, aR, aS, e, f, aT, aU, x, aV, aW, q, y, b4 int32
	var b5, b6, z, aX, aY, A, aZ, a0, a1, r int32
	var b7 int64
	var b8, b9, ca, cb float64
	_, _ = a8, b6
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	P = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a3
	b7 = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto d
	}
	if s == 0 {
		goto n
	}
	Q = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 43049
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+104387, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	a1 = m.G1
	Fn1782(m, a1+43018, 718, a1+798)
	a = m.M
	r = 0
f:
	m.G0 = b + 80
	return r
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43049
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, y+104387, b+32)
	a = m.M
	goto d
E:
	q = l + 2
	goto c
F:
	q = l + 3
	goto c
g:
	bg = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[43])))
	bh = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o != bh {
		goto G
	}
	bi = m.G5
	if d != bi {
		goto h
	}
k:
	bs = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[44])))
	if c == af {
		goto H
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G24
	if ag != bt {
		goto I
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu&-6 != 8 {
		goto p
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = base.B2i32(bv == 1)
q:
	if N == 0 {
		goto p
	}
H:
	aF = m.G11
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if 1073741823 < aG {
		e = aF
		f = d
		goto b
	}
	aH = m.G11
	*(*int32)(unsafe.Add(a, uint32(aH))) = aG + 1
	e = aH
	f = d
b:
	if f == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		r = e
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		r = e
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		r = e
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = e
	goto f
r:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	W = V
K:
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if bb == 0 {
		q = F
		goto c
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto K
	}
	H = X
J:
	if uint32(l2+1) < 3 {
		goto g
	}
	l = H
	n = b + 56 + H<<2
L:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc == 0 {
		q = l
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bd != 0 {
		goto M
	}
	q = l + 1
	goto c
B:
	a9 = m.G1
	ba = Fn1884(m, l3, Q, b+64, b+56, l2, s, a9+43049)
	a = m.M
	if ba < 0 {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto D
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto g
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	a4 = m.G1
	a5 = Fn1884(m, l3, Q, b+64, b+56, l2, s, a4+43049)
	a = m.M
	if a5 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
C:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto o
M:
	be = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bf == 0 {
		goto F
	}
	Z = l + 4
	if Z != 2 {
		l = Z
		n = n + 16
		goto L
	}
	goto g
i:
	aQ = m.G5
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if 1073741823 < aR {
		e = aQ
		f = d
		goto b
	}
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(aS))) = aR + 1
	e = aS
	f = d
	goto b
s:
	aN = m.G12
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	if 1073741823 < aO {
		e = aN
		f = d
		goto b
	}
	aP = m.G12
	*(*int32)(unsafe.Add(a, uint32(aP))) = aO + 1
	e = aP
	f = d
	goto b
m:
	if O == 0 {
		goto i
	}
	goto s
a:
	Fn1760(m, g)
	a = m.M
	aM = m.G1
	Fn1782(m, aM+43018, h, aM+798)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = 0
	f = b3
	goto b
p:
	bX = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[45])))
	if c == aI {
		goto s
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bY = m.G24
	if aJ != bY {
		goto R
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bZ&-6 != 8 {
		goto i
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	O = base.B2i32(b0 == 2)
	goto m
S:
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[46])))
	if bz == 0 {
		goto t
	}
	u = 0
	k = 727
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[47])))
	aj = Fn1928(m, d, bB)
	a = m.M
	if aj < u {
		g = u
		h = k
		goto a
	}
	if aj != 0 {
		goto t
	}
	bC = m.G1
	v = m.Env.PyObject_Repr(m, d)
	a = m.M
	if v == 0 {
		g = u
		h = k
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[48])))
	bE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bF = m.G25
	if bE == bF {
		j = v
		goto T
	}
	ak = Fn1923(m, v, bD)
	a = m.M
	if ak == 0 {
		g = u
		h = k
		goto a
	}
	j = ak
T:
	al = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bI = *(*int32)(unsafe.Add(a, uint32(j)+8))
	am = *(*int32)(unsafe.Add(a, uint32(j)+16))
	p = Fn1909(m, b+64, 3, bI+42, am<<25>>31+int32(uint32(am)>>2)&7)
	a = m.M
	if p != 0 {
		goto U
	}
	g = j
	h = k
	goto a
u:
	if ae == 0 {
		goto S
	}
	goto k
h:
	aa = 719
	i = m.Env.PyObject_RichCompare(m, d, o, int32(2))
	a = m.M
	if i != 0 {
		goto V
	}
	g = 0
	h = aa
	goto a
G:
	I = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bj = m.G23
	if I == bj {
		goto h
	}
	bk = m.G24
	if I != bk {
		goto W
	}
	if d == o {
		goto k
	}
	goto h
W:
	bl = m.G25
	if I != bl {
		goto h
	}
	if d == o {
		goto k
	}
	bm = m.Env.PyUnicode_Equal(m, d, o)
	a = m.M
	ae = base.B2i32(bm != 0)
	goto u
V:
	bn = m.G12
	if i == bn {
		goto v
	}
	bo = m.G11
	if i == bo {
		goto v
	}
	bp = m.G5
	if i != bp {
		goto X
	}
v:
	bq = m.G12
	J = base.B2i32(i == bq)
Y:
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto w
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	if ac != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	ad = 0
	if J < ad {
		g = ad
		h = aa
		goto a
	}
	ae = J
	goto u
X:
	br = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = br
	goto Y
I:
	bw = m.G23
	if ag == bw {
		b8 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		N = base.F64_eq(b8, float64(1))
		goto q
	}
	ah = 0
	bx = m.Env.PyObject_RichCompare(m, c, af, int32(2))
	a = m.M
	ai = Fn1907(m, bx)
	a = m.M
	if ah <= ai {
		N = ai
		goto q
	}
	g = ah
	h = 720
	goto a
t:
	bL = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[45])))
	if c == ar {
		goto Z
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G24
	if as != bM {
		goto aa
	}
	bN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bN&-6 != 8 {
		goto x
	}
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = base.B2i32(bO == 2)
y:
	if K == 0 {
		goto x
	}
Z:
	av = m.G11
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		e = av
		f = d
		goto b
	}
	ax = m.G11
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	e = ax
	f = d
	goto b
U:
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	w = 0
	bJ = m.G52
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	Fn1817(m, bK, p, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		g = w
		h = k
		goto a
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		g = w
		h = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	g = w
	h = k
	goto a
x:
	bR = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[51])))
	if c == ay {
		goto ab
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G24
	if az != bS {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bT&-6 != 8 {
		goto i
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = base.B2i32(bU == 3)
A:
	if L == 0 {
		goto i
	}
ab:
	aC = m.G12
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		e = aC
		f = d
		goto b
	}
	aE = m.G12
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	e = aE
	f = d
	goto b
aa:
	bP = m.G23
	if as == bP {
		b9 = *(*float64)(unsafe.Add(a, uint32(c)+8))
		K = base.F64_eq(b9, float64(2))
		goto y
	}
	at = 0
	bQ = m.Env.PyObject_RichCompare(m, c, ar, int32(2))
	a = m.M
	au = Fn1907(m, bQ)
	a = m.M
	if at <= au {
		K = au
		goto y
	}
	g = at
	h = 728
	goto a
ac:
	bV = m.G23
	if az == bV {
		ca = *(*float64)(unsafe.Add(a, uint32(c)+8))
		L = base.F64_eq(ca, float64(3))
		goto A
	}
	aA = 0
	bW = m.Env.PyObject_RichCompare(m, c, ay, int32(2))
	a = m.M
	aB = Fn1907(m, bW)
	a = m.M
	if aA <= aB {
		L = aB
		goto A
	}
	g = aA
	h = 731
	goto a
R:
	b1 = m.G23
	if aJ == b1 {
		cb = *(*float64)(unsafe.Add(a, uint32(c)+8))
		O = base.F64_eq(cb, float64(2))
		goto m
	}
	aK = 0
	b2 = m.Env.PyObject_RichCompare(m, c, aI, int32(2))
	a = m.M
	aL = Fn1907(m, b2)
	a = m.M
	if aK <= aL {
		O = aL
		goto m
	}
	g = aK
	h = 723
	goto a
}
func Fn2309(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bM, t, Z, F, aa, bN, ab, ac, u, bO, bP, ad, ae, af, ag, ah int32
	var b, ai, bQ, R, bR, w, aj, ak, bS, bT, bU, al, j, bV, bW, S int32
	var T, am, an, ao, ap, x, v, aq, ar, as, at, au, av, aw, ax, ay int32
	var bX, U, bY, y, az, aA, bZ, b0, b1, aB, c, aC, G, aD, b2, aE int32
	var aF, p, b3, b4, aG, aH, aI, aJ, l, aK, aL, b5, z, b6, b7, b8 int32
	var b9, ca, d, aM, aN, aO, aP, cb, cc, aQ, A, aR, aS, aT, aU, aV int32
	var cd, V, H, aW, i, aX, ce, W, cf, B, aY, aZ, cg, ch, ci, a0 int32
	var e, a1, I, a2, cj, a3, a4, q, ck, cl, a5, a6, a7, a8, a9, ba int32
	var X, n, bb, bc, cm, C, cn, co, cp, cq, cr, f, bd, be, bf, bg int32
	var cs, ct, bh, D, bi, bj, bk, bl, bm, bn, bo, bp, cu, Y, J, bq int32
	var E, K, br, bs, bt, bu, bv, bw, bx, by, bz, bA, r, s, o, k int32
	var bB, bC, bD, bE, L, N, bF, bG, g, h, bH, O, bI, bJ, bK int32
	var bL, P, Q int64
	_, _, _ = bO, b3, ck
	bM = m.G0
	t = bM - 16
	m.G0 = t
	Z = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[52])))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[53])))
	if aa < 1 {
		goto i
	}
	bN = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if bN != 20 {
		goto i
	}
	ab = m.G1
	ac = aa + -1
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[53]))) = ac
	u = *(*int32)(unsafe.Add(a, uint32(ab+803396+ac<<2)+1964))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 0
	bL = 0
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = bL
	*(*int64)(unsafe.Add(a, uint32(u))) = bL
	bO = m.Env.PyObject_Init(m, u, F)
	a = m.M
	m.Env.PyObject_GC_Track(m, u)
	a = m.M
	b = u
D:
	ai = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[54])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[55])))
	bR = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, R, bR)
	a = m.M
	if w == 0 {
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		j = w
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	j = w
j:
	bV = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bW = m.G22
	if bV == bW {
		goto F
	}
	x = j
	v = 0
	aq = t + 12
	ar = -2147483648
G:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = as
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = v
	at = Fn2168(m, x, aq, ar)
	a = m.M
	if v == as {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
c:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto k
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	if at != 0 {
		goto H
	}
	g = b
	h = 263
a:
	bH = m.G1
	Fn2171(m, bH+20768, h, bH+1602)
	a = m.M
	O = g
	bI = 0
I:
	bJ = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bJ {
		goto l
	}
	bK = bJ + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bK
	if bK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
l:
	m.G0 = t + 16
	return bI
i:
	bP = *(*int32)(unsafe.Add(a, uint32(F)+152))
	ad = m.T0[bP].(func(*base.Module, int32, int32) int32)(m, F, 0)
	a = m.M
	if ad != 0 {
		b = ad
		goto D
	}
	ae = 255
	af = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if 1073741823 < ag {
		g = af
		h = ae
		goto a
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = ag + 1
	g = ah
	h = ae
	goto a
E:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto m
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, ak, bT)
	a = m.M
	if bU != 0 {
		goto J
	}
	g = b
	h = 263
	goto a
m:
	al = Fn2174(m, R)
	a = m.M
	if al != 0 {
		j = al
		goto j
	}
	g = b
	h = 263
	goto a
J:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto m
F:
	S = *(*int32)(unsafe.Add(a, uint32(j)+8))
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	am = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < am {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = am + 1
K:
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
L:
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	x = S
	v = T
	aq = t + 8
	ar = 1
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	ay = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[54])))
	U = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[56])))
	bY = *(*int32)(unsafe.Add(a, uint32(U)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bX, U, bY)
	a = m.M
	if y == 0 {
		goto M
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		c = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = az + 1
	c = y
o:
	aC = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[57])))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[58])))
	if aD < 1 {
		goto p
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if b2 != 32 {
		goto p
	}
	aE = m.G1
	aF = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[58]))) = aF
	p = *(*int32)(unsafe.Add(a, uint32(aE+803396+aF<<2)+2000))
	P = 0
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(p))) = P
	b3 = m.Env.PyObject_Init(m, p, G)
	a = m.M
	m.Env.PyObject_GC_Track(m, p)
	a = m.M
	l = p
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	aK = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aK {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aK + 1
O:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aL + 1
P:
	b5 = m.G2
	z = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[59])))
	b7 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[60])))
	b8 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[61])))
	b9 = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[62])))
	ca = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[63])))
	d = Fn2311(m, b6, b5+1059, b7, l, b8, b9, ca)
	a = m.M
	if d == 0 {
		A = l
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		goto q
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aN
	if aN != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto r
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	cb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cc = m.G48
	if cb != cc {
		goto Q
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aQ <= 1073741823 {
		goto R
	}
	i = d
e:
	aX = m.G1
	ce = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[54])))
	W = *(*int32)(unsafe.Add(a, uint32(aX)+uint32(_consts[64])))
	cf = *(*int32)(unsafe.Add(a, uint32(W)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, ce, W, cf)
	a = m.M
	if B == 0 {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		e = B
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aY + 1
	e = B
s:
	a1 = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[65])))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[66])))
	if a2 < 1 {
		goto t
	}
	cj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if cj != 32 {
		goto t
	}
	a3 = m.G1
	a4 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[66]))) = a4
	q = *(*int32)(unsafe.Add(a, uint32(a3+803396+a4<<2)+2036))
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(q))) = Q
	ck = m.Env.PyObject_Init(m, q, I)
	a = m.M
	m.Env.PyObject_GC_Track(m, q)
	a = m.M
	n = q
T:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = b
	bb = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < bb {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = bb + 1
U:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = e
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bc {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = bc + 1
V:
	cm = m.G2
	C = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	co = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[67])))
	cp = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	cq = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[62])))
	cr = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[63])))
	f = Fn2311(m, cn, cm+1060, co, n, cp, cq, cr)
	a = m.M
	if f == 0 {
		D = n
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bd {
		goto u
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	if be != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
u:
	bf = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < bf {
		goto v
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bg
	if bg != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	cs = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ct = m.G48
	if cs != ct {
		goto W
	}
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if bh <= 1073741823 {
		goto X
	}
	E = f
g:
	K = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if K != 0 {
		goto Y
	}
	bv = E
	bw = 265
	bx = i
Z:
	r = bv
	s = bw
	o = bx
	k = 0
b:
	bB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bB {
		goto w
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bC
	if bC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if k == 0 {
		goto h
	}
	bD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bD {
		goto h
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bE
	if bE != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	if r == 0 {
		g = b
		h = s
		goto a
	}
	L = r
	N = s
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bF {
		g = b
		h = N
		goto a
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bG
	if bG != 0 {
		g = b
		h = N
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	g = b
	h = N
	goto a
M:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aA, b0)
	a = m.M
	if b1 != 0 {
		goto ab
	}
	g = b
	h = 266
	goto a
x:
	aB = Fn2174(m, U)
	a = m.M
	if aB != 0 {
		c = aB
		goto o
	}
	g = b
	h = 266
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
y:
	bA = 0
	r = bA
	s = by
	o = bz
	k = bA
	goto b
z:
	by = 270
	bz = i
	goto y
A:
	m.Env.X_Py_Dealloc(m, br)
	a = m.M
	bv = bs
	bw = bt
	bx = bu
	goto Z
B:
	if 1073741823 < Y {
		E = J
		goto g
	}
	bq = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	if bq != 0 {
		E = J
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	E = J
	goto g
W:
	bp = m.Env.PyFrozenSet_New(m, f)
	a = m.M
	if bp != 0 {
		goto ac
	}
	r = 0
	s = 268
	o = i
	k = f
	goto b
X:
	bo = bh + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = bo
	Y = bo
	J = f
	goto B
f:
	bi = 269
	bj = m.G1
	Fn2171(m, bj+26664, bi, bj+1602)
	a = m.M
	bk = 0
	bl = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bl {
		r = e
		s = bi
		o = i
		k = bk
		goto b
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bm
	bn = 269
	if bm == 0 {
		br = D
		bs = e
		bt = bn
		bu = i
		goto A
	}
	r = e
	s = bn
	o = i
	k = bk
	goto b
ad:
	a9 = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	ba = 266
	X = 0
	if a9 != 0 {
		r = X
		s = ba
		o = c
		k = X
		goto b
	}
	br = A
	bs = X
	bt = ba
	bu = c
	goto A
C:
	if 1073741823 < V {
		i = H
		goto e
	}
	aW = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		i = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = H
	goto e
Q:
	aV = m.Env.PyFrozenSet_New(m, d)
	a = m.M
	if aV != 0 {
		goto ae
	}
	L = d
	N = 265
	goto aa
R:
	aU = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	V = aU
	H = d
	goto C
d:
	aR = 266
	aS = m.G1
	Fn2171(m, aS+26664, aR, aS+1602)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if aT <= 1073741823 {
		goto ad
	}
	by = aR
	bz = c
	goto y
p:
	b4 = *(*int32)(unsafe.Add(a, uint32(G)+152))
	aG = m.T0[b4].(func(*base.Module, int32, int32) int32)(m, G, 0)
	a = m.M
	if aG != 0 {
		l = aG
		goto N
	}
	aH = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if 1073741823 < aI {
		A = aH
		goto d
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aI + 1
	A = aJ
	goto d
ae:
	cd = *(*int32)(unsafe.Add(a, uint32(d)))
	V = cd
	H = aV
	goto C
S:
	aZ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aZ == 0 {
		goto af
	}
	cg = m.G17
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_GivenExceptionMatches(m, aZ, ch)
	a = m.M
	if ci == 0 {
		goto z
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	a0 = Fn2174(m, W)
	a = m.M
	if a0 == 0 {
		goto z
	}
	e = a0
	goto s
t:
	cl = *(*int32)(unsafe.Add(a, uint32(I)+152))
	a5 = m.T0[cl].(func(*base.Module, int32, int32) int32)(m, I, 0)
	a = m.M
	if a5 != 0 {
		n = a5
		goto T
	}
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		D = a6
		goto f
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	D = a8
	goto f
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(f)))
	Y = cu
	J = bp
	goto B
Y:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = E
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = i
	O = b
	bI = K
	goto I
}
func Fn2756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bg, b, V, bh, w, W, G, X, H, Y, bi, bj, I, Z, J, aa int32
	var x, bk, bl, bm, bn, bo, ab, K, L, ac, bp, ad, ae, N, i, j int32
	var bq, br, bs, bt, af, ag, bu, k, bv, O, bw, o, ah, ai, bx, by int32
	var bz, aj, d, bA, ak, bB, al, bC, bD, c, am, an, ao, bE, bF, ap int32
	var e, aq, ar, as, bG, P, bH, p, at, au, bI, bJ, bK, av, f, bL int32
	var aw, bM, ax, bN, bO, g, ay, az, bP, bQ, Q, R, aA, aB, aC, aD int32
	var l, q, aE, aF, aG, r, aH, aI, aJ, aK, bR, bS, S, T, aL, aM int32
	var aN, aO, aP, s, n, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, y int32
	var U, z, a0, a1, A, a2, a3, h, a4, a5, a6, t, B, a7, a8, C int32
	var a9, ba, u, D, bT, bU, bV, E, bb, bc, F, bd, be, bf, v int32
	var bW int64
	_, _ = bm, bV
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	V = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bh
	bW = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bW
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto m
	}
	W = l1 + l2<<2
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
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 63031
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, x+104387, b)
	a = m.M
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto i
	}
	bd = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bd {
		goto i
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = be
	if be != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bf = m.G1
	Fn2460(m, bf+62980, 560, bf+2690)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto d
	}
	bb = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bb {
		goto d
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bc
	if bc != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 63031
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 21106
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, D+104387, b+32)
	a = m.M
	goto c
G:
	u = i + 2
	goto b
H:
	u = i + 3
	goto b
f:
	ag = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(b)+60))
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[70])))
	O = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[71])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bv, O, bw)
	a = m.M
	if o == 0 {
		goto I
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
o:
	bA = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[72])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if al == 0 {
		goto J
	}
	bC = m.T0[al].(func(*base.Module, int32, int32) int32)(m, d, ak)
	a = m.M
	c = bC
K:
	if c == 0 {
		y = d
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < am {
		goto p
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = an
	if an != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ao {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ao + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bu
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	ap = 0
	e = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	if e == 0 {
		A = ap
		goto r
	}
	as = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[70])))
	P = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[71])))
	bH = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bG, P, bH)
	a = m.M
	if p == 0 {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < at {
		f = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = at + 1
	f = p
s:
	bL = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[74])))
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ax == 0 {
		goto N
	}
	bN = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, f, aw)
	a = m.M
	g = bN
O:
	if g == 0 {
		U = f
		z = e
		goto t
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto u
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bQ = m.G22
	if bP == bQ {
		goto P
	}
	l = 0
	q = g
	aE = b + 68
	aF = -2147483648
Q:
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	r = Fn2447(m, q, aE, aF)
	a = m.M
	if l == aG {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if r == 0 {
		y = e
		goto g
	}
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bS = m.G22
	if bR == bS {
		goto R
	}
	aP = b + 68
	s = c
	n = 0
	aQ = -2147483646
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aR = Fn2447(m, s, aP, aQ)
	a = m.M
	if n == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aW = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		goto y
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if aR != 0 {
		t = aR
		goto T
	}
a:
	a6 = m.G1
	Fn2460(m, a6+62980, 561, a6+2690)
	a = m.M
	t = 0
T:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a7 {
		goto l
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a8
	if a8 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
l:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		v = t
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a9 {
		v = t
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ba
	if ba != 0 {
		v = t
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = t
	goto e
z:
	ab = (2 - l2) & 3
	if ab == 0 {
		N = l2
		goto U
	}
	K = l2
	L = b + 56 + l2<<2
	ac = ab
V:
	bp = *(*int32)(unsafe.Add(a, uint32(L)))
	if bp == 0 {
		u = K
		goto b
	}
	ad = K + 1
	ae = ac + -1
	if ae != 0 {
		K = ad
		L = L + 4
		ac = ae
		goto V
	}
	N = ad
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = N
	j = b + 56 + N<<2
W:
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq == 0 {
		u = i
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if br != 0 {
		goto X
	}
	u = i + 1
	goto b
D:
	bn = m.G1
	bo = Fn2662(m, l3, W, b+64, b+56, l2, w, bn+63031)
	a = m.M
	if bo < 0 {
		goto c
	}
	goto z
m:
	if l2 != 2 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
n:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	bi = m.G1
	bj = Fn2662(m, l3, W, b+64, b+56, l2, w, bi+63031)
	a = m.M
	if bj < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
E:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
X:
	bs = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bs == 0 {
		goto G
	}
	bt = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bt == 0 {
		goto H
	}
	af = i + 4
	if af != 2 {
		i = af
		j = j + 16
		goto W
	}
	goto f
I:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto ac
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, ai, by)
	a = m.M
	if bz == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	aj = Fn2463(m, O)
	a = m.M
	if aj == 0 {
		goto a
	}
	d = aj
	goto o
J:
	bD = m.Env.PyObject_GetAttr(m, d, ak)
	a = m.M
	c = bD
	goto K
h:
	if h == 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a4 {
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a5
	if a5 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
r:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		h = A
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		h = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = A
	goto h
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto A
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
A:
	if c == 0 {
		h = U
		goto h
	}
	A = U
	goto r
g:
	U = 0
	z = y
	goto t
M:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto ad
	}
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, au, bJ)
	a = m.M
	if bK == 0 {
		y = e
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	av = Fn2463(m, P)
	a = m.M
	if av == 0 {
		y = e
		goto g
	}
	f = av
	goto s
N:
	bO = m.Env.PyObject_GetAttr(m, f, aw)
	a = m.M
	g = bO
	goto O
P:
	Q = *(*int32)(unsafe.Add(a, uint32(g)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aA = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aA {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aA + 1
ae:
	aB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aB {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aB + 1
af:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto B
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	l = R
	q = Q
	aE = b + 64
	aF = 1
	goto Q
R:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aM + 1
ah:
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
	aP = b + 64
	s = S
	n = T
	aQ = 3
	goto S
}
func Fn2908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, bb, b, e, bc, bd, Q, be, bf, bg, bh, R, C, bi, S, bj int32
	var bk, l, q, bl, T, U, V, bm, W, D, bn, X, bo, bp, n, bq int32
	var Y, Z, aa, ab, br, E, bs, r, ac, ad, bt, bu, bv, ae, bw, af int32
	var F, bx, ag, by, bz, f, ah, ai, bA, bB, bC, t, aj, G, ak, al int32
	var am, an, ao, bD, ap, bE, u, aq, ar, bF, o, as, bG, at, H, bH int32
	var au, av, bI, aw, I, bJ, ax, bK, bL, g, ay, az, bM, bN, bO, v int32
	var aA, J, aB, aC, aD, aE, aF, aG, aH, aI, aJ, w, aK, aL, h, aM int32
	var bP, bQ, bR, x, aN, K, aO, aP, aQ, aR, aS, bS, bT, bU, bV, bW int32
	var bX, bY, bZ, b0, b1, b2, b3, i, b4, aT, b5, aU, b6, b7, j, y int32
	var aV, b8, b9, L, N, aW, aX, aY, aZ, s, a0, p, a1, ca, a2, a3 int32
	var a4, a5, a6, z, a7, a8, O, a9, c, d, P, cb, ba, A, B int32
	k = 0
	bb = m.G0
	b = bb - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bc {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		B = k
	}
d:
	m.G0 = b + 32
	return B
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn2473(m, l0)
	a = m.M
	B = A
	goto d
a:
	P = 0
	cb = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cb == P {
		A = P
		goto b
	}
	ba = m.G1
	Fn2807(m)
	a = m.M
	Fn2460(m, ba+66840, d, ba+2690)
	a = m.M
	A = P
	goto b
e:
	b4 = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[76])))
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b5)+72))
	if aU == 0 {
		goto z
	}
	b6 = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, i, aT)
	a = m.M
	j = b6
A:
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto B
	}
	if 1073741823 < y {
		goto m
	}
	aV = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	b9 = m.G22
	if b8 == b9 {
		goto C
	}
	s = j
	a0 = b + 4
	p = 0
	a1 = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	ca = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ca
	a2 = Fn2447(m, s, a0, a1)
	a = m.M
	if p == 0 {
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if a2 != 0 {
		goto E
	}
	c = l1
	d = 2893
	goto a
g:
	bY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+12))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2774(m, o, bY, bZ, b0)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn2410(m, b1)
	a = m.M
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn2410(m, b2)
	a = m.M
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2410(m, b3)
	a = m.M
	c = o
	d = 2899
	goto a
o:
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aM {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aM + 1
F:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bP
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	x = m.Env.PyObject_VectorcallMethod(m, bR, b, int32(-2147483646), int32(0))
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		goto h
	}
	K = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		aP = K
		goto G
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO
G:
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	if x == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aR {
		goto p
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aS
	if aS != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
p:
	bS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn2774(m, o, bS, bT, bU)
	a = m.M
	bV = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	bX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2485(m, o, bV, bW, bX)
	a = m.M
	c = o
	d = 2897
	goto a
q:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		c = l1
		d = q
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		c = l1
		d = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = l1
	d = q
	goto a
H:
	aJ = m.Env.PyObject_GetAttr(m, H, at)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto o
	}
	goto g
c:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		A = aG
		goto b
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	A = aI
	goto b
y:
	if l2 != 0 {
		goto I
	}
	o = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	as = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = as
	Fn2773(m, o, b+16, b+12, b+8)
	a = m.M
	Fn2770(m, o, b+28, b+24, b+20)
	a = m.M
	bG = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[75])))
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(H)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if au == as {
		goto H
	}
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, H, at)
	a = m.M
	if av == 0 {
		goto g
	}
	h = av
	goto o
J:
	bw = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[75])))
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if ag == 0 {
		goto K
	}
	by = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, F, af)
	a = m.M
	f = by
L:
	ah = 2895
	if f == 0 {
		c = l1
		d = ah
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ai + 1
M:
	bA = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bA
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	t = m.Env.PyObject_VectorcallMethod(m, bC, b, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto i
	}
	G = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = G
	if G != 0 {
		al = G
		goto N
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
N:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
i:
	if t == 0 {
		c = l1
		d = ah
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	bD = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < ap {
		goto O
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = ap + 1
O:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	bF = m.G5
	B = bF
	goto d
x:
	if l2 != 0 {
		goto c
	}
	c = l1
	d = 2893
	goto a
w:
	bd = m.G5
	if l2 == bd {
		goto P
	}
	Q = 2874
	if l2 == 0 {
		c = l1
		d = Q
		goto a
	}
	be = m.G1
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+29677)
	a = m.M
	c = l1
	d = Q
	goto a
P:
	bh = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[75])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if S == 0 {
		goto Q
	}
	bj = m.T0[S].(func(*base.Module, int32, int32) int32)(m, C, R)
	a = m.M
	l = bj
R:
	q = 2892
	if l == 0 {
		c = l1
		d = q
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = m.Env.PySequence_Contains(m, l, bl)
	a = m.M
	if T < 0 {
		w = l
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		goto s
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	if T == 1 {
		goto S
	}
	bm = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[79])))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	X = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if X == 0 {
		goto T
	}
	bo = m.T0[X].(func(*base.Module, int32, int32) int32)(m, D, W)
	a = m.M
	n = bo
U:
	if n == 0 {
		c = l1
		d = q
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = m.Env.PySequence_Contains(m, n, bq)
	a = m.M
	if Y < 0 {
		w = n
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto t
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if Y != 1 {
		goto J
	}
S:
	ab = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[70])))
	E = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[71])))
	bs = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, br, E, bs)
	a = m.M
	if r == 0 {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ac {
		i = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ac + 1
	i = r
	goto e
Q:
	bk = m.Env.PyObject_GetAttr(m, C, R)
	a = m.M
	l = bk
	goto R
T:
	bp = m.Env.PyObject_GetAttr(m, D, W)
	a = m.M
	n = bp
	goto U
V:
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad == 0 {
		goto u
	}
	bt = m.G17
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ad, bu)
	a = m.M
	if bv != 0 {
		goto W
	}
	c = l1
	d = 2893
	goto a
u:
	ae = Fn2463(m, E)
	a = m.M
	if ae != 0 {
		i = ae
		goto e
	}
	c = l1
	d = 2893
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
K:
	bz = m.Env.PyObject_GetAttr(m, F, af)
	a = m.M
	f = bz
	goto L
I:
	bI = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[75])))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if ax == 0 {
		goto X
	}
	bK = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, I, aw)
	a = m.M
	g = bK
Y:
	ay = 2899
	if g == 0 {
		c = l1
		d = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = az + 1
Z:
	bM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bM
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	v = m.Env.PyObject_VectorcallMethod(m, bO, b, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto k
	}
	J = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		aC = J
		goto aa
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	if v == 0 {
		c = l1
		d = ay
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
X:
	bL = m.Env.PyObject_GetAttr(m, I, aw)
	a = m.M
	g = bL
	goto Y
z:
	b7 = m.Env.PyObject_GetAttr(m, i, aT)
	a = m.M
	j = b7
	goto A
B:
	O = 2893
	if 1073741823 < y {
		c = l1
		d = O
		goto a
	}
	a9 = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a9
	if a9 != 0 {
		c = l1
		d = O
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	c = l1
	d = O
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(j)+8))
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aW {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aW + 1
ab:
	aX = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aX {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aX + 1
ac:
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		goto v
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	s = L
	a0 = b
	p = N
	a1 = 2
	goto D
E:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	B = a2
	goto d
}
func Fn3250(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bf, b, bg, F, G, S, bh, bi, l, z, bj, bk, bl, A, T int32
	var c, bm, U, bn, V, bo, B, bp, bq, br, W, X, bs, q, Y, Z int32
	var bt, bu, C, bv, aa, bw, bx, H, by, ab, bz, bA, f, ac, bB, bC int32
	var bD, bE, ad, ae, af, ag, ah, ai, I, bF, bG, j, aj, ak, al, bH int32
	var am, bI, an, bJ, bK, ao, ap, aq, ar, as, J, h, at, bL, K, bM int32
	var s, au, av, bN, bO, bP, aw, g, bQ, ax, bR, ay, bS, bT, i, L int32
	var bU, az, bV, aA, bW, bX, k, bY, bZ, D, n, aB, aC, aD, aE, b0 int32
	var aF, N, b1, aG, aH, o, t, u, aI, aJ, v, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, p, r, a0, a1, a2 int32
	var a3, a4, a5, a6, a7, O, P, Q, d, e, a8, w, a9, ba, bb, x int32
	var E, bc, bd, be, y int32
	var b2 int64
	_, _ = bl, br
	R = 0
	bf = m.G0
	b = bf - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bg = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b2
	if l3 == R {
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 6663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, B+104387, b)
	a = m.M
b:
	be = m.G1
	Fn3157(m, be+6615, 54, be+1858)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
l:
	if q != 0 {
		goto C
	}
	d = 0
	e = 55
a:
	a8 = m.G1
	Fn3157(m, a8+6615, e, a8+1858)
	a = m.M
	w = d
	a9 = 0
D:
	if w == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	x = a9
E:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		y = x
		goto c
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		y = x
		goto c
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		y = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	y = x
	goto c
F:
	bs = m.Env.PyObject_GetAttr(m, c, U)
	a = m.M
	q = bs
	goto l
G:
	if l == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
f:
	bm = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[81])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if V == 0 {
		goto F
	}
	bo = m.T0[V].(func(*base.Module, int32, int32) int32)(m, c, U)
	a = m.M
	q = bo
	goto l
j:
	if l2 != 1 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < T {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = T + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A
	c = A
	goto f
k:
	bh = m.G1
	bi = Fn3241(m, l3, l1+l2<<2, b+64, b+60, l2, F, bh+6663)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bi < 0 {
		goto G
	}
	if l2 != 0 {
		c = l
		goto f
	}
	if l != 0 {
		c = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 6663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, z+104387, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto k
C:
	Y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < Y {
		goto m
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = Z
	if Z != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	bt = m.G5
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if q == bt {
		goto J
	}
	bv = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[81])))
	if C == 0 {
		goto K
	}
	bw = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	H = bw
L:
	if H != 0 {
		x = H
		goto E
	}
	d = 0
	e = 56
	goto a
J:
	by = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[82])))
	if C == 0 {
		goto M
	}
	bz = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	f = bz
N:
	ac = 58
	if f != 0 {
		goto O
	}
	d = 0
	e = ac
	goto a
K:
	bx = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	H = bx
	goto L
M:
	bA = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	f = bA
	goto N
O:
	bB = m.G12
	if f == bB {
		goto n
	}
	bC = m.G11
	if f == bC {
		goto n
	}
	bD = m.G5
	if f != bD {
		goto P
	}
n:
	bE = m.G12
	af = base.B2i32(f == bE)
Q:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		goto o
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	if ah != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	if af != 0 {
		goto R
	}
	h = 0
S:
	at = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[83])))
	K = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[84])))
	bM = *(*int32)(unsafe.Add(a, uint32(K)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bL, K, bM)
	a = m.M
	if s == 0 {
		goto T
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		g = s
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	g = s
p:
	bQ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[85])))
	bR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bR)+72))
	if ay == 0 {
		goto U
	}
	bS = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	i = bS
V:
	L = 0
	if i == L {
		p = L
		r = g
		goto d
	}
	bU = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[86])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aA == 0 {
		goto W
	}
	bW = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, c, az)
	a = m.M
	k = bW
X:
	if k == 0 {
		p = L
		r = g
		goto d
	}
	bY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = m.G22
	if bY != bZ {
		goto Y
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	n = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aB + 1
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aC + 1
aa:
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto q
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	b0 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[87])))
	if aF == 0 {
		goto ab
	}
	aH = b + 64
	o = aF
	t = D
	u = n
	aI = 2
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aJ {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aJ + 1
ad:
	v = m.Env.PyObject_Vectorcall(m, t, aH, aI, o)
	a = m.M
	if u == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	aM = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		goto s
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aQ {
		goto t
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aR
	if aR != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	aS = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aS {
		goto u
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	aU = 63
	if v == 0 {
		d = h
		e = aU
		goto a
	}
	Fn3251(m, v)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aV {
		d = h
		e = aU
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aW
	aX = 63
	if aW == 0 {
		O = h
		P = v
		Q = aX
		goto h
	}
	d = h
	e = aX
	goto a
h:
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	d = O
	e = Q
	goto a
v:
	w = j
	a9 = j
	goto D
ae:
	aq = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aq {
		d = ad
		e = ac
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ar
	as = 58
	J = 0
	if ar == J {
		O = J
		P = f
		Q = as
		goto h
	}
	d = J
	e = as
	goto a
P:
	ad = 0
	ae = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if ae < ad {
		goto ae
	}
	af = ae
	goto Q
R:
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
af:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[82])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bG, b+64, int32(-2147483647), I)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto w
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	if ak != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if j == 0 {
		d = I
		e = 59
		goto a
	}
	al = m.G5
	if j == al {
		h = al
		goto S
	}
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[81])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+76))
	if an == 0 {
		goto ag
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, j)
	a = m.M
	ao = bJ
ah:
	if 0 <= ao {
		goto ai
	}
	d = j
	e = 61
	goto a
ag:
	bK = m.Env.PyObject_SetAttr(m, c, am, j)
	a = m.M
	ao = bK
	goto ah
ai:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
	goto v
T:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto x
	}
	bN = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP != 0 {
		goto aj
	}
	d = h
	e = 63
	goto a
x:
	aw = Fn3160(m, K)
	a = m.M
	if aw != 0 {
		g = aw
		goto p
	}
	d = h
	e = 63
	goto a
aj:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
U:
	bT = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	i = bT
	goto V
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a0 {
		goto y
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a1
	if a1 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
y:
	if i == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	a4 = 63
	if p == 0 {
		d = h
		e = a4
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a5 {
		d = h
		e = a4
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a6
	a7 = 63
	if a6 != 0 {
		d = h
		e = a7
		goto a
	}
	O = h
	P = p
	Q = a7
	goto h
W:
	bX = m.Env.PyObject_GetAttr(m, c, az)
	a = m.M
	k = bX
	goto X
ak:
	p = k
	r = g
	goto d
ab:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aY {
		goto z
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aZ
	if aZ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
z:
	p = k
	r = D
	goto d
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	b1 = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[87])))
	if aG == N {
		goto ak
	}
	aH = b + 68
	o = aG
	t = g
	u = N
	aI = -2147483647
	goto ac
}
func Fn3255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ad, br, N, O, ae, bs, bt, af, bu, z, ag, P, bv, A int32
	var bw, bx, by, B, ah, ai, Q, aj, bz, C, ak, R, bA, al, c, bB int32
	var am, bC, D, bD, bE, bF, E, an, ao, ap, bG, d, bH, bI, bJ, bK int32
	var aq, ar, as, at, au, bL, h, av, bM, bN, i, aw, ax, ay, az, aA int32
	var F, bO, aB, aC, bP, bQ, e, bR, aD, bS, aE, bT, bU, g, aF, aG int32
	var bV, aH, bW, aI, bX, aJ, bY, bZ, j, b0, b1, b2, S, T, aK, aL int32
	var aM, aN, aO, G, aP, p, b3, k, aQ, q, aR, aS, aT, aU, aV, aW int32
	var aX, aY, H, aZ, a0, a1, a2, b4, U, V, W, X, Y, Z, r, s int32
	var t, u, v, w, a3, a4, l, x, n, o, I, a5, a6, a7, a8, a9 int32
	var ba, bb, bc, bd, be, b5, aa, b6, bf, bg, bh, bi, bj, bk, ab, J int32
	var ac, bl, f, K, bm, bn, L, bo, bp, y int32
	var b7 int64
	_, _ = by, bF
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	b7 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b7
	if l3 == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto f
	}
	if N == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 55324
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 104795
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, D+104387, b)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	ap = m.G1
	Fn3157(m, ap+55224, 111, ap+1858)
	a = m.M
	y = 0
c:
	m.G0 = b + 80
	return y
p:
	if d == 0 {
		goto d
	}
	bH = m.G12
	if d == bH {
		goto q
	}
	bI = m.G11
	if d == bI {
		goto q
	}
	bJ = m.G5
	if d != bJ {
		goto E
	}
q:
	bK = m.G12
	ar = base.B2i32(d == bK)
F:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	if ar == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = au + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bL = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[91])))
	if h == 0 {
		aA = c
		goto I
	}
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = av + 1
J:
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[82])))
	i = m.Env.PyObject_VectorcallMethod(m, bN, b+64, int32(-2147483647), h)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if i != 0 {
		goto K
	}
	aA = 0
I:
	F = 0
	U = F
	V = aA
	W = F
	X = F
	Y = F
	Z = 113
L:
	if V == 0 {
		l = U
		x = W
		n = X
		o = Y
		I = Z
		goto h
	}
	r = U
	s = V
	t = W
	u = X
	v = Y
	w = Z
u:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a3 {
		l = r
		x = t
		n = u
		o = v
		I = w
		goto h
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a4
	if a4 != 0 {
		l = r
		x = t
		n = u
		o = v
		I = w
		goto h
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = r
	x = t
	n = u
	o = v
	I = w
h:
	if o == 0 {
		goto i
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a5 {
		goto i
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a6
	if a6 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a7 {
		goto j
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a8
	if a8 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		goto k
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a9 {
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ba
	if ba != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	bb = m.G1
	Fn3157(m, bb+55224, I, bb+1858)
	a = m.M
	if x != 0 {
		aa = x
		goto v
	}
M:
	f = 0
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if K == 0 {
		goto l
	}
	bm = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bm {
		goto l
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bn
	if bn != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
l:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		y = f
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bo {
		y = f
		goto c
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bp
	if bp != 0 {
		y = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	y = f
	goto c
N:
	bG = m.Env.PyObject_GetAttr(m, c, al)
	a = m.M
	d = bG
	goto p
m:
	bA = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[82])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if am == 0 {
		goto N
	}
	bC = m.T0[am].(func(*base.Module, int32, int32) int32)(m, c, al)
	a = m.M
	d = bC
	goto p
n:
	if l2 != 1 {
		goto D
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bz = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[90])))
	ak = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	R = C
	goto m
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
o:
	bs = m.G1
	bt = Fn3241(m, l3, l1+l2<<2, b+64, b+56, l2, N, bs+55324)
	a = m.M
	if bt < 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if af != 0 {
		P = af
		goto Q
	}
	bu = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[90])))
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ag + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	P = z
Q:
	if l2 != 0 {
		R = P
		goto m
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bv != 0 {
		R = P
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 55324
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, A+104387, b+32)
	a = m.M
	goto f
C:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	goto o
w:
	if 1073741823 < ab {
		f = J
		goto a
	}
	bl = ab + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = bl
	if bl != 0 {
		f = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
	f = J
	goto a
d:
	bk = m.G1
	Fn3157(m, bk+55224, 112, bk+1858)
	a = m.M
	goto M
T:
	bi = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
E:
	aq = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aq < 0 {
		goto T
	}
	ar = aq
	goto F
G:
	bf = m.G5
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < bg {
		f = bf
		goto a
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg + 1
	f = bh
	goto a
v:
	b6 = *(*int32)(unsafe.Add(a, uint32(aa)))
	ab = b6
	J = 0
	ac = aa
	goto w
e:
	be = m.G1
	Fn3157(m, be+55224, 117, be+1858)
	a = m.M
	b5 = m.G5
	aa = b5
	goto v
U:
	Fn3251(m, q)
	a = m.M
	bc = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bc {
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bd
	if bd != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto e
K:
	bO = m.G5
	if i == bO {
		goto V
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if aB <= 1073741823 {
		goto W
	}
	f = i
	goto a
V:
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[84])))
	e = Fn3148(m, bQ)
	a = m.M
	if e == 0 {
		goto e
	}
	bR = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[85])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aE == 0 {
		goto X
	}
	bT = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, c, aD)
	a = m.M
	g = bT
Y:
	aF = 0
	aG = 117
	bV = m.G5
	if g != 0 {
		goto Z
	}
	aH = 0
	r = aH
	s = e
	t = bV
	u = aH
	v = aF
	w = aG
	goto u
W:
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	ab = aC
	J = i
	ac = i
	goto w
X:
	bU = m.Env.PyObject_GetAttr(m, c, aD)
	a = m.M
	g = bU
	goto Y
Z:
	bW = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[86])))
	bX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(bX)+72))
	if aJ == 0 {
		goto aa
	}
	bY = m.T0[aJ].(func(*base.Module, int32, int32) int32)(m, c, aI)
	a = m.M
	j = bY
ab:
	b0 = m.G5
	if j != 0 {
		goto ac
	}
	r = g
	s = e
	t = b0
	u = 0
	v = aF
	w = aG
	goto u
aa:
	bZ = m.Env.PyObject_GetAttr(m, c, aI)
	a = m.M
	j = bZ
	goto ab
ac:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b2 = m.G22
	if b1 == b2 {
		goto ad
	}
	aO = b + 68
	G = 0
	aP = -2147483647
	p = e
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = G
	b3 = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[87])))
	if k != 0 {
		goto af
	}
	aZ = g
	a0 = p
	a1 = j
	a2 = G
ag:
	b4 = m.G5
	U = aZ
	V = a0
	W = b4
	X = a1
	Y = a2
	Z = 117
	goto L
ad:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aK = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aK {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aK + 1
ah:
	aL = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aL {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aL + 1
ai:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aO = b + 64
	G = T
	aP = 2
	p = S
	goto ae
af:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ + 1
aj:
	q = m.Env.PyObject_Vectorcall(m, p, aO, aP, k)
	a = m.M
	Fn3134(m, G)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto y
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aT = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aT {
		goto z
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aU
	if aU != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
z:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto A
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	aX = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aX {
		goto B
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aY
	if aY != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
B:
	if q != 0 {
		goto U
	}
	H = 0
	aZ = H
	a0 = H
	a1 = H
	a2 = H
	goto ag
}
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bc, b, W, bd, w, X, E, Y, F, Z, G, be, bf, H, aa, I int32
	var ab, x, bg, bh, bi, J, bj, bk, ac, K, L, ad, bl, ae, af, N int32
	var j, k, bm, bn, bo, bp, ag, bq, br, y, bs, ah, ai, bt, bu, aj int32
	var bv, bw, bx, O, ak, by, P, bz, p, al, am, bA, bB, bC, an, d int32
	var bD, bE, Q, R, ao, ap, aq, ar, l, q, as, at, S, i, au, av int32
	var aw, ax, ay, bF, T, bG, r, az, aA, bH, bI, bJ, aB, e, bK, bL int32
	var U, V, aC, aD, aE, aF, aG, s, n, aH, bM, bN, aI, c, aJ, aK int32
	var aL, aM, bO, aN, bP, aO, bQ, bR, o, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, aX, g, h, aY, aZ, a0, a1, t, a2, f, z, a3, a4, A, a5 int32
	var a6, u, B, bS, bT, bU, C, a7, a8, D, a9, ba, bb, v int32
	var bV int64
	_, _ = bi, bU
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	W = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bd
	bV = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bV
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 6947
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, x+104387, b)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto i
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
i:
	bb = m.G1
	Fn3304(m, bb+6908, 385, bb+2006)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 6947
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, B+104387, b+32)
	a = m.M
	goto c
C:
	u = j + 2
	goto a
D:
	u = j + 3
	goto a
f:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(b)+60))
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bs = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[94])))
	ah = m.Env.PySequence_Contains(m, y, bs)
	a = m.M
	if 0 <= ah {
		goto E
	}
	t = 387
g:
	a2 = m.G1
	Fn3304(m, a2+6908, t, a2+2006)
	a = m.M
	f = 0
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		v = f
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a5 {
		v = f
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a6
	if a6 != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = f
	goto e
p:
	ac = (2 - l2) & 3
	if ac == 0 {
		N = l2
		goto F
	}
	K = l2
	L = b + 56 + l2<<2
	ad = ac
G:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if bl == 0 {
		u = K
		goto a
	}
	ae = K + 1
	af = ad + -1
	if af != 0 {
		K = ae
		L = L + 4
		ad = af
		goto G
	}
	N = ae
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = N
	k = b + 56 + N<<2
H:
	bm = *(*int32)(unsafe.Add(a, uint32(k)))
	if bm == 0 {
		u = j
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bn != 0 {
		goto I
	}
	u = j + 1
	goto a
z:
	J = 0
	bj = m.G1
	bk = Fn3405(m, l3, X, b+64, J, b+56, l2, w, bj+6947, J)
	a = m.M
	if bk < J {
		goto c
	}
	goto p
n:
	if l2 != 2 {
		goto B
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto f
o:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = 0
	be = m.G1
	bf = Fn3405(m, l3, X, b+64, G, b+56, l2, w, be+6947, G)
	a = m.M
	if bf < G {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto o
I:
	bo = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bo == 0 {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bp == 0 {
		goto D
	}
	ag = j + 4
	if ag != 2 {
		j = ag
		k = k + 16
		goto H
	}
	goto f
E:
	if ah != 1 {
		goto N
	}
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	bt = m.G10
	bu = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[94])))
	if ai == bt {
		goto O
	}
	bv = m.G38
	if ai != bv {
		goto P
	}
O:
	bw = Fn3457(m, y, aj)
	a = m.M
	O = bw
Q:
	if O != 0 {
		f = O
		goto b
	}
	t = 388
	goto g
N:
	ak = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[95])))
	P = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[96])))
	bz = *(*int32)(unsafe.Add(a, uint32(P)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, by, P, bz)
	a = m.M
	if p == 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		d = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	d = p
q:
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bE = m.G22
	if bD == bE {
		goto S
	}
	l = 0
	q = d
	as = b + 68
	at = -2147483648
T:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn3295(m, q, as, at, S)
	a = m.M
	if l == S {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto k
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = av
	if av != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	aw = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if i != 0 {
		goto U
	}
	t = 390
	goto g
P:
	bx = m.Env.PyObject_GetItem(m, y, aj)
	a = m.M
	O = bx
	goto Q
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto s
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, am, bB)
	a = m.M
	if bC != 0 {
		goto V
	}
	t = 390
	goto g
s:
	an = Fn3307(m, P)
	a = m.M
	if an != 0 {
		d = an
		goto q
	}
	t = 390
	goto g
V:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto s
S:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ao {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ao + 1
W:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
X:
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
	l = R
	q = Q
	as = b + 64
	at = 1
	goto T
U:
	ay = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[95])))
	T = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[97])))
	bG = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, T, bG)
	a = m.M
	if r == 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		e = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	e = r
u:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G22
	if bK == bL {
		goto Z
	}
	aG = b + 68
	s = e
	n = 0
	aH = -2147483646
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bN
	aI = 0
	c = Fn3295(m, s, aG, aH, aI)
	a = m.M
	if n == aI {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if c == 0 {
		goto m
	}
	bO = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[94])))
	bP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aO == 0 {
		goto ab
	}
	bQ = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, i, aN)
	a = m.M
	o = bQ
ac:
	if o != 0 {
		goto ad
	}
	aV = c
	aW = 393
ae:
	aX = m.G1
	Fn3304(m, aX+6908, aW, aX+2006)
	a = m.M
	g = aV
	h = 0
h:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto w
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if g == 0 {
		f = h
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		f = h
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		f = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = h
	goto b
m:
	aV = 0
	aW = 392
	goto ae
Y:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto af
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, aA, bI)
	a = m.M
	if bJ == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	aB = Fn3307(m, T)
	a = m.M
	if aB == 0 {
		goto m
	}
	e = aB
	goto u
Z:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aC {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aC + 1
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ah:
	aE = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	aG = b + 64
	s = U
	n = V
	aH = 3
	goto aa
ab:
	bR = m.Env.PyObject_GetAttr(m, i, aN)
	a = m.M
	o = bR
	goto ac
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if c == o {
		goto ai
	}
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if aR <= 1073741823 {
		goto aj
	}
	g = c
	h = c
	goto h
ai:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		g = c
		h = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	g = c
	h = aU
	goto h
aj:
	*(*int32)(unsafe.Add(a, uint32(c))) = aR + 1
	g = c
	h = c
	goto h
}
func Fn5737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, Y, bc, y, Z, J, aa, K, ab, bd, be, L, ac, N, ad int32
	var z, bf, bg, bh, bi, bj, ae, O, P, af, bk, ag, ah, Q, n, o int32
	var bl, bm, bn, bo, ai, bp, aj, c, bq, ak, br, bs, e, al, am, bt int32
	var an, bu, ao, bv, bw, j, A, ap, R, bx, by, aq, ar, as, bz, B int32
	var bA, C, bB, bC, f, bD, at, bE, au, bF, bG, p, av, aw, bH, bI int32
	var g, bJ, ax, bK, ay, bL, bM, d, az, aA, bN, q, bO, bP, S, bQ int32
	var bR, bS, bT, h, bU, bV, bW, bX, bY, T, aB, aC, r, aD, aE, aF int32
	var U, aG, aH, V, aI, aJ, aK, aL, bZ, i, aM, aN, b0, b1, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, s, t, aX, aY, W, X, D, k, l int32
	var aZ, u, v, a0, a1, E, a2, a3, F, a4, a5, w, G, b2, b3, b4 int32
	var H, a6, a7, I, a8, a9, ba, x int32
	var b5 int64
	_, _ = bh, b4
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Y = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	b5 = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[99])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == 0 {
		goto n
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto d
	}
	if y == 0 {
		goto n
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto o
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 70470
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, z+104387, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	ba = m.G1
	Fn5516(m, ba+70430, 882, ba+2659)
	a = m.M
	x = 0
f:
	m.G0 = b + 80
	return x
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 70470
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, G+104387, b+32)
	a = m.M
	goto d
E:
	w = n + 2
	goto c
F:
	w = n + 3
	goto c
g:
	bp = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[100])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ak == 0 {
		goto G
	}
	br = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	e = br
H:
	al = 891
	am = 0
	if e == am {
		D = al
		goto k
	}
	bt = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	bu = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ao == 0 {
		goto I
	}
	bv = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, e, an)
	a = m.M
	j = bv
J:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if j == 0 {
		goto K
	}
	if 1073741823 < A {
		goto p
	}
	ap = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	R = 0
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[102])))
	aq = m.Env.PySequence_Contains(m, j, by)
	a = m.M
	if R <= aq {
		goto L
	}
	s = j
	t = 891
q:
	aX = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aX {
		k = R
		l = t
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aY
	if aY != 0 {
		k = R
		l = t
		goto a
	}
	W = s
	X = t
r:
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	D = X
k:
	k = 0
	l = D
a:
	aZ = m.G1
	Fn5516(m, aZ+70430, l, aZ+2659)
	a = m.M
	u = k
	v = am
M:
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
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		x = v
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a4 {
		x = v
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a5
	if a5 != 0 {
		x = v
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	x = v
	goto f
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		Q = l2
		goto N
	}
	O = l2
	P = b + 56 + l2<<2
	af = ae
O:
	bk = *(*int32)(unsafe.Add(a, uint32(P)))
	if bk == 0 {
		w = O
		goto c
	}
	ag = O + 1
	ah = af + -1
	if ah != 0 {
		O = ag
		P = P + 4
		af = ah
		goto O
	}
	Q = ag
N:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = Q
	o = b + 56 + Q<<2
P:
	bl = *(*int32)(unsafe.Add(a, uint32(o)))
	if bl == 0 {
		w = n
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bm != 0 {
		goto Q
	}
	w = n + 1
	goto c
B:
	bi = m.G1
	bj = Fn5653(m, l3, Z, b+64, b+56, l2, y, bi+70470)
	a = m.M
	if bj < 0 {
		goto d
	}
	goto s
n:
	if l2 != 2 {
		goto D
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto g
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bd = m.G1
	be = Fn5653(m, l3, Z, b+64, b+56, l2, y, bd+70470)
	a = m.M
	if be < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto s
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto o
Q:
	bn = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bn == 0 {
		goto E
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bo == 0 {
		goto F
	}
	ai = n + 4
	if ai != 2 {
		n = ai
		o = o + 16
		goto P
	}
	goto g
G:
	bs = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	e = bs
	goto H
I:
	bw = m.Env.PyObject_GetAttr(m, e, an)
	a = m.M
	j = bw
	goto J
t:
	D = 896
	goto k
u:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aV
	aW = 896
	if aV != 0 {
		k = 0
		l = aW
		goto a
	}
	W = d
	X = aW
	goto r
K:
	if 1073741823 < A {
		k = 0
		l = al
		goto a
	}
	aR = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	aS = 891
	aT = 0
	if aR == aT {
		W = e
		X = aS
		goto r
	}
	k = aT
	l = aS
	goto a
L:
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ar {
		goto v
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	if as != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	bz = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[100])))
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if aq != 1 {
		goto V
	}
	if C == 0 {
		goto W
	}
	bB = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	f = bB
X:
	if f != 0 {
		goto Y
	}
	D = 892
	goto k
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	aN = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aO = m.Env.PyObject_VectorcallMethod(m, b1, b+64, int32(-2147483645), int32(0))
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if aO == 0 {
		goto aa
	}
	u = i
	v = aO
	goto M
V:
	if C == 0 {
		goto ab
	}
	bH = m.T0[C].(func(*base.Module, int32, int32) int32)(m, c, B)
	a = m.M
	g = bH
ac:
	if g == 0 {
		goto t
	}
	bJ = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[105])))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if ay == 0 {
		goto ad
	}
	bL = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	d = bL
ae:
	if d != 0 {
		goto af
	}
	s = g
	t = 896
	goto q
W:
	bC = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	f = bC
	goto X
Y:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[102])))
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto ag
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, f, at)
	a = m.M
	p = bF
ah:
	if p != 0 {
		goto ai
	}
	s = f
	t = 892
	goto q
ag:
	bG = m.Env.PyObject_GetAttr(m, f, at)
	a = m.M
	p = bG
	goto ah
ai:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		i = p
		goto b
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		i = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = p
	goto b
ab:
	bI = m.Env.PyObject_GetAttr(m, c, B)
	a = m.M
	g = bI
	goto ac
ad:
	bM = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	d = bM
	goto ae
af:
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
	bN = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[106])))
	bO = m.G5
	if q != bO {
		goto aj
	}
	bP = m.G5
	if d != bP {
		goto h
	}
	r = 1
i:
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto y
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
y:
	if r == 0 {
		goto ak
	}
	aF = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[107])))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741824 <= aG {
		i = U
		goto b
	}
	aJ = aF + 843668
	aK = aG
	aL = U
al:
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	bZ = *(*int32)(unsafe.Add(a, uint32(aJ)))
	i = bZ
	goto b
h:
	h = m.Env.PyObject_RichCompare(m, d, q, int32(2))
	a = m.M
	if h == 0 {
		goto u
	}
	bU = m.G12
	if h == bU {
		goto z
	}
	bV = m.G11
	if h == bV {
		goto z
	}
	bW = m.G5
	if h != bW {
		goto am
	}
z:
	bX = m.G12
	T = base.B2i32(h == bX)
an:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto A
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if T < 0 {
		goto u
	}
	r = T
	goto i
aj:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G23
	if S == bQ {
		goto h
	}
	bR = m.G24
	if S != bR {
		goto ao
	}
	if d != q {
		goto h
	}
	r = 1
	goto i
ao:
	bS = m.G25
	if S != bS {
		goto h
	}
	if d == q {
		r = 1
		goto i
	}
	bT = m.Env.PyUnicode_Equal(m, d, q)
	a = m.M
	r = base.B2i32(bT != 0)
	goto i
am:
	bY = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	T = bY
	goto an
ak:
	aH = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[108])))
	aI = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aI {
		i = V
		goto b
	}
	aJ = aH + 842912
	aK = aI
	aL = V
	goto al
aa:
	k = i
	l = 897
	goto a
}
func Fn5871(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, bh, b, V, G, H, W, I, X, J, Y, bi, bj, Z, bk, aa int32
	var bl, ab, v, bm, K, bn, w, ac, L, N, ad, O, ae, bo, af, bp int32
	var ag, p, bq, ah, ai, br, bs, bt, k, l, P, bu, bv, aj, bw, Q int32
	var bx, q, ak, al, by, bz, bA, am, f, bB, an, bC, ao, bD, bE, c int32
	var ap, aq, ar, bF, R, bG, r, as, at, bH, bI, bJ, au, d, bK, bL int32
	var S, T, av, aw, ax, ay, g, e, az, aA, U, bM, bN, i, aB, x int32
	var aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bO, aM, bP, aN, bQ, bR int32
	var aO, bS, aP, bT, aQ, bU, bV, aR, aS, aT, aU, aV, aW, j, n, aX int32
	var aY, aZ, s, t, a0, a1, h, a2, o, y, a3, a4, z, a5, a6, A int32
	var a7, a8, a9, B, bW, bX, bY, C, ba, bb, D, bc, bd, E, be, bf int32
	var bg, u int32
	var bZ, b0 int64
	_, _, _ = bq, bt, bY
	F = 0
	bh = m.G0
	b = bh - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bZ = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b0
	if l3 == F {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto g
	}
	if G == 0 {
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
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 21106
	bq = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto G
	}
	ah = p + 4536
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto I
	}
	ai = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, p+104387, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if D == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if E == 0 {
		goto i
	}
	be = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < be {
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bf
	if bf != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	bg = m.G1
	Fn5516(m, bg+72856, 3090, bg+2659)
	a = m.M
	u = 0
d:
	m.G0 = b + 96
	return u
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if C == 0 {
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ba {
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bb
	if bb != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bW = m.G13
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	bY = m.Env.PyErr_Format(m, bX, B+104387, b+32)
	a = m.M
	goto g
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+64))
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bu = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+87)))
	if bv&32 == 0 {
		goto e
	}
	aj = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[113])))
	Q = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[114])))
	bx = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bw, Q, bx)
	a = m.M
	if q == 0 {
		goto K
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		f = q
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	f = q
r:
	bB = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[115])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if ao == 0 {
		goto L
	}
	bD = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, f, an)
	a = m.M
	c = bD
M:
	if c != 0 {
		goto N
	}
	j = f
	n = 0
f:
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aZ = 3094
	if n == 0 {
		h = aZ
		goto a
	}
	s = aZ
	t = n
t:
	a0 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a0 {
		h = s
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a1
	if a1 != 0 {
		h = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = s
a:
	a2 = m.G1
	Fn5516(m, a2+72856, h, a2+2659)
	a = m.M
	o = 0
u:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		u = o
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		u = o
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		u = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	u = o
	goto d
m:
	switch l2 + -2 {
	case 0:
		L = F
		goto v
	case 1:
		goto O
	default:
		goto F
	}
n:
	bi = m.G1
	bj = Fn5653(m, l3, l1+l2<<2, b+80, b+64, l2, G, bi+77019)
	a = m.M
	if bj < 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		v = Z
		goto P
	}
	bk = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bk)))
	if 1073741823 < aa {
		goto Q
	}
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(bl))) = aa + 1
Q:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	v = ab
P:
	if 1 < uint32(l2) {
		k = v
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bm == 0 {
		a9 = l2
		goto q
	}
	K = l2 + 1
	if K == 2 {
		k = v
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bn == 0 {
		a9 = K
		goto q
	}
	k = v
	goto b
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	goto o
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	goto p
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if L != 0 {
		k = L
		goto b
	}
	bo = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < af {
		goto W
	}
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(bp))) = af + 1
W:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	k = ag
	goto b
O:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	L = w
	goto v
G:
	ah = p + 5039
	goto H
I:
	ai = 2
	goto J
Y:
	if e == 0 {
		j = d
		n = g
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aV {
		j = d
		n = g
		goto f
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	if aW != 0 {
		j = d
		n = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = d
	n = g
	goto f
e:
	bO = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[111])))
	bP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(bP)+76))
	if aN == 0 {
		goto Z
	}
	bQ = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, l, aM, P)
	a = m.M
	aO = bQ
aa:
	if 0 <= aO {
		goto ab
	}
	h = 3099
	goto a
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto w
	}
	by = m.G17
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, al, bz)
	a = m.M
	if bA != 0 {
		goto ac
	}
	h = 3094
	goto a
w:
	am = Fn5519(m, Q)
	a = m.M
	if am != 0 {
		f = am
		goto r
	}
	h = 3094
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
L:
	bE = m.Env.PyObject_GetAttr(m, f, an)
	a = m.M
	c = bE
	goto M
N:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	ar = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[113])))
	R = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[116])))
	bG = *(*int32)(unsafe.Add(a, uint32(R)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, R, bG)
	a = m.M
	if r == 0 {
		goto ad
	}
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < as {
		d = r
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = as + 1
	d = r
y:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bL = m.G22
	if bK == bL {
		goto ae
	}
	g = c
	e = 0
	az = b + 80 | 4
	aA = -2147483646
af:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bN
	i = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	if i == 0 {
		goto Y
	}
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aB + 1
ag:
	x = m.Env.PyObject_Vectorcall(m, g, az, aA, i)
	a = m.M
	if e == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
l:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto A
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
A:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if x != 0 {
		goto ah
	}
	h = 3094
	goto a
ad:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto C
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, at, bI)
	a = m.M
	if bJ != 0 {
		goto ai
	}
	s = 3096
	t = c
	goto t
C:
	au = Fn5519(m, R)
	a = m.M
	if au != 0 {
		d = au
		goto y
	}
	s = 3096
	t = c
	goto t
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto C
ae:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	av = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < av {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = av + 1
aj:
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aw {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aw + 1
ak:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto D
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	g = S
	e = T
	az = b + 80
	aA = 3
	goto af
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto e
Z:
	bR = m.Env.PyObject_SetAttr(m, l, aM, P)
	a = m.M
	aO = bR
	goto aa
ab:
	bS = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[112])))
	bT = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aQ == 0 {
		goto al
	}
	bU = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, l, aP, k)
	a = m.M
	aR = bU
am:
	if 0 <= aR {
		goto an
	}
	h = 3100
	goto a
al:
	bV = m.Env.PyObject_SetAttr(m, l, aP, k)
	a = m.M
	aR = bV
	goto am
an:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		o = aS
		goto u
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	o = aU
	goto u
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, br, b, bs, R, S, af, bt, bu, t, H, bv, bw, bx, I, ag int32
	var v, T, o, ah, by, U, bz, B, ai, J, bA, bB, bC, aj, ak, al int32
	var bD, bE, bF, am, p, bG, bH, V, W, an, ao, ap, aq, ar, w, C int32
	var as, h, at, au, av, aw, X, ax, bI, bJ, ay, az, aA, K, aB, bK int32
	var aC, bL, Y, L, N, O, aD, P, d, D, aE, c, f, i, bM, bN int32
	var aF, bO, Z, aG, aa, aH, ab, aI, ac, aJ, aK, bP, bQ, bR, aL, aM int32
	var aN, aO, ad, g, E, aP, aQ, bS, aR, bT, aS, bU, bV, q, aT, bW int32
	var bX, bY, aU, bZ, b0, e, aV, aW, aX, aY, aZ, a0, a1, b1, b2, a2 int32
	var b3, a3, b4, b5, u, b6, a4, a5, a6, x, y, z, A, a7, a8, a9 int32
	var ba, bb, bc, j, k, l, n, bd, be, bf, bg, bh, bi, bj, bk, F int32
	var bl, r, s, bm, bn, Q, bo, bp, bq, G int32
	var b7 int64
	_, _ = bx, bC
	ae = 0
	br = m.G0
	b = br - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ae
	bs = m.G1
	b7 = *(*int64)(unsafe.Add(a, uint32(bs)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b7
	if l3 == ae {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R < 0 {
		goto b
	}
	if R == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 10258
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = J + 104795
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, J+104387, b)
	a = m.M
b:
	bq = m.G1
	Fn5905(m, bq+10225, 137, bq+1278)
	a = m.M
	G = 0
e:
	m.G0 = b + 64
	return G
c:
	if r == 0 {
		goto h
	}
	bm = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bm {
		goto h
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bn
	if bn != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if Q == 0 {
		G = s
		goto e
	}
	bo = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bo {
		G = s
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bp
	if bp != 0 {
		G = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	G = s
	goto e
d:
	bl = m.G1
	Fn5905(m, bl+10225, 140, bl+1278)
	a = m.M
	r = F
	s = T
	goto c
a:
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		goto t
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	if j == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if l == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	if n == 0 {
		F = k
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		F = k
		goto d
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk != 0 {
		F = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	F = k
	goto d
u:
	bc = 0
	j = bc
	k = bc
	l = ba
	n = bb
	goto a
v:
	a9 = 0
	ba = a9
	bb = a9
	goto u
k:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = m.G22
	if bG == bH {
		goto H
	}
	ar = b + 60
	w = 0
	C = p
	as = -2147483647
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = w
	h = Fn5898(m, C, ar, as)
	a = m.M
	if w == 0 {
		goto l
	}
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < at {
		goto l
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = au
	if au != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
w:
	X = 0
	if h != 0 {
		goto J
	}
	ba = X
	bb = 0
	goto u
K:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto L
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, al, bE)
	a = m.M
	if bF == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	am = Fn5908(m, U)
	a = m.M
	if am == 0 {
		goto v
	}
	p = am
	goto k
M:
	if t == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aj {
		goto b
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ak
	if ak != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto b
m:
	T = 0
	o = m.Env.PyDict_New(m)
	a = m.M
	if o == T {
		F = T
		goto d
	}
	ah = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[121])))
	U = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[122])))
	bz = *(*int32)(unsafe.Add(a, uint32(U)+12))
	B = m.Env.X_PyDict_GetItem_KnownHash(m, by, U, bz)
	a = m.M
	if B == 0 {
		goto K
	}
	ai = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ai {
		p = B
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ai + 1
	p = B
	goto k
r:
	if l2 != 1 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = I
	v = I
	goto m
s:
	bt = m.G1
	bu = Fn5962(m, l3, l1+l2<<2, b+56, b+52, l2, R, bt+10258)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bu < 0 {
		goto M
	}
	if l2 != 0 {
		v = t
		goto m
	}
	if t != 0 {
		v = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 10258
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 104795
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, H+104387, b+32)
	a = m.M
	goto b
F:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < af {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = af + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = S
	goto s
H:
	V = *(*int32)(unsafe.Add(a, uint32(p)+8))
	W = *(*int32)(unsafe.Add(a, uint32(p)+12))
	an = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = an + 1
P:
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + 1
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto x
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	ar = b + 56
	w = W
	C = V
	as = 2
	goto I
J:
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = m.G37
	if ax == bI {
		goto R
	}
	bJ = m.G32
	if ax != bJ {
		goto S
	}
R:
	ay = *(*int32)(unsafe.Add(a, uint32(h)))
	if ay <= 1073741823 {
		goto T
	}
	P = 0
	d = h
	D = 0
n:
	aE = 0
	c = aE
	f = aE
	i = P
f:
	if D != 0 {
		goto U
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G37
	aF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bM != bN {
		goto V
	}
	if aF <= i {
		goto g
	}
	bO = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bO+i<<2)))
	aG = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aG < 1073741824 {
		ab = Z
		aI = aG
		goto y
	}
	ac = Z
z:
	g = ac
	E = i + 1
W:
	if f == 0 {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[123])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+72))
	if aS == 0 {
		goto X
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32) int32)(m, g, aR)
	a = m.M
	q = bU
Y:
	aT = 0
	if q != 0 {
		goto Z
	}
	a6 = c
aa:
	x = 0
	y = a6
	z = g
	A = aT
p:
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		j = x
		k = y
		l = A
		n = d
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		j = x
		k = y
		l = A
		n = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	j = x
	k = y
	l = A
	n = d
	goto a
A:
	if 1073741823 < Y {
		P = L
		d = N
		D = O
		goto n
	}
	aD = Y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aD
	if aD != 0 {
		P = L
		d = N
		D = O
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	P = L
	d = N
	D = O
	goto n
S:
	K = m.Env.PyObject_GetIter(m, h)
	a = m.M
	if K != 0 {
		goto ab
	}
	aB = 0
	j = h
	k = aB
	l = X
	n = aB
	goto a
T:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	aA = 0
	Y = az
	L = aA
	N = h
	O = aA
	goto A
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bK)+112))
	if aC == 0 {
		j = h
		k = 0
		l = X
		n = K
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(h)))
	Y = bL
	L = -1
	N = K
	O = aC
	goto A
ac:
	ad = 0
	if f != 0 {
		x = ad
		y = c
		z = f
		A = ad
		goto p
	}
	j = ad
	k = c
	l = 0
	n = d
	goto a
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if f != 0 {
		goto ad
	}
	r = c
	s = o
	goto c
U:
	aJ = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aJ != 0 {
		g = aJ
		E = i
		goto W
	}
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto g
	}
	bP = m.G27
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn5968(m, aK, bQ)
	a = m.M
	if bR == 0 {
		goto ac
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
y:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aI + 1
	ac = ab
	goto z
V:
	if aF <= i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aH {
		ac = aa
		goto z
	}
	ab = aa
	aI = aH
	goto y
ad:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aN <= 1073741823) {
		r = c
		s = o
		goto c
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		r = c
		s = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	r = c
	s = o
	goto c
X:
	bV = m.Env.PyObject_GetAttr(m, g, aR)
	a = m.M
	q = bV
	goto Y
Z:
	bW = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(bW)+87)))
	if bX&16 == 0 {
		goto C
	}
	bY = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(bY)+72))
	if aU == 0 {
		goto C
	}
	bZ = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, v, q)
	a = m.M
	e = bZ
ae:
	if e != 0 {
		goto af
	}
	x = q
	y = c
	z = g
	A = aT
	goto p
C:
	b0 = m.Env.PyObject_GetAttr(m, v, q)
	a = m.M
	e = b0
	goto ae
af:
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
D:
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aX {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aX + 1
ag:
	if c == 0 {
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto q
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	a0 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a0 {
		goto E
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a1
	if a1 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	b1 = m.G5
	if e == b1 {
		c = e
		f = g
		i = E
		goto f
	}
	b2 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[123])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if a3 == 0 {
		goto ah
	}
	b4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, g, a2)
	a = m.M
	u = b4
ai:
	if u != 0 {
		goto aj
	}
	a6 = e
	goto aa
ah:
	b5 = m.Env.PyObject_GetAttr(m, g, a2)
	a = m.M
	u = b5
	goto ai
aj:
	b6 = m.Env.PyDict_SetItem(m, o, u, e)
	a = m.M
	if b6 != 0 {
		x = 0
		y = e
		z = g
		A = u
		goto p
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a4 {
		c = e
		f = g
		i = E
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a5
	if a5 != 0 {
		c = e
		f = g
		i = E
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	c = e
	f = g
	i = E
	goto f
}
func Fn6072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, ba, b, bb, N, O, ae, bc, bd, r, w, be, bf, bg, x, af int32
	var c, bh, ag, bi, ah, bj, y, bk, bl, bm, ai, aj, bn, s, ak, P int32
	var al, bo, bp, am, an, ao, bq, z, br, A, bs, bt, d, t, B, Q int32
	var bu, ap, aq, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, C, ar int32
	var bG, R, D, as, h, bH, at, bI, au, bJ, bK, e, S, bL, av, aw int32
	var bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, E, bX, F, T, ax int32
	var j, U, bY, bZ, b0, ay, az, b1, b2, aA, aB, aC, aD, aE, G, aF int32
	var aG, aH, aI, b3, b4, f, u, V, aJ, aK, W, b5, aL, aM, b6, b7 int32
	var b8, b9, ca, cb, cc, cd, ce, cf, cg, H, aN, ch, I, X, aO, i int32
	var ci, aP, cj, aQ, ck, cl, g, Y, cm, aR, aS, cn, co, cp, cq, cr int32
	var cs, ct, cu, cv, cw, cx, J, cy, K, Z, aT, k, aU, cz, cA, aV int32
	var cB, cC, aW, aX, aY, aZ, a0, a1, a2, a3, a4, a5, aa, ab, ac, l int32
	var n, o, p, a6, q, L, a7, a8, a9, v int32
	var cD int64
	_, _ = bg, bm
	ad = 0
	ba = m.G0
	b = ba - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	bb = m.G1
	cD = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cD
	if l3 == ad {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if N < 0 {
		goto b
	}
	if N == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 104795
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, y+104387, b)
	a = m.M
b:
	a9 = m.G1
	Fn5905(m, a9+81071, 1178, a9+1278)
	a = m.M
	v = 0
c:
	m.G0 = b + 96
	return v
m:
	ak = 1179
	if s != 0 {
		goto C
	}
	P = 0
	l = P
	n = P
	o = P
	p = ak
a:
	Fn5883(m, l)
	a = m.M
	Fn5883(m, o)
	a = m.M
	Fn5883(m, n)
	a = m.M
	a6 = m.G1
	Fn5905(m, a6+81071, p, a6+1278)
	a = m.M
	q = 0
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if L == 0 {
		v = q
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a7 {
		v = q
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a8
	if a8 != 0 {
		v = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	v = q
	goto c
D:
	bn = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	s = bn
	goto m
E:
	if r == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto b
e:
	bh = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[123])))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bi)+72))
	if ah == 0 {
		goto D
	}
	bj = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	s = bj
	goto m
k:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < af {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = af + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
l:
	bc = m.G1
	bd = Fn5962(m, l3, l1+l2<<2, b+64, b+60, l2, N, bc+81238)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd < 0 {
		goto E
	}
	if l2 != 0 {
		c = r
		goto e
	}
	if r != 0 {
		c = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 81238
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 104795
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+104387, b+32)
	a = m.M
	goto b
A:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto l
C:
	al = 0
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[124])))
	am = m.Env.PySequence_Contains(m, s, bp)
	a = m.M
	if am < al {
		aa = s
		ab = al
		ac = ak
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < an {
		goto n
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ao
	if ao != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	bq = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[123])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	A = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if am != 1 {
		goto H
	}
	if A == 0 {
		goto I
	}
	bs = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	d = bs
J:
	t = 1180
	B = 0
	if d == B {
		aJ = B
		aK = t
		goto o
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bu = m.G25
	if Q != bu {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto L
	}
	h = d
g:
	bH = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[126])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if au == 0 {
		goto M
	}
	bJ = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	e = bJ
N:
	if e != 0 {
		goto O
	}
	l = B
	n = 0
	o = h
	p = t
	goto a
f:
	l = aa
	n = ab
	o = 0
	p = ac
	goto a
P:
	W = *(*int32)(unsafe.Add(a, uint32(f)+4))
	b5 = m.G25
	if W != b5 {
		goto Q
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if aL <= 1073741823 {
		goto R
	}
	i = f
h:
	ci = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(ci)+uint32(_consts[126])))
	cj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(cj)+72))
	if aQ == 0 {
		goto S
	}
	ck = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, c, aP)
	a = m.M
	g = ck
T:
	if g == 0 {
		aa = V
		ab = i
		ac = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cm = m.G25
	if Y != cm {
		goto U
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if aR <= 1073741823 {
		goto V
	}
	k = g
i:
	aU = m.G1
	cz = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cA
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	aV = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = k
	cB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cC = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aW = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aX = 25
	aY = 31
	aZ = 2
	a0 = 7
	a1 = Fn5973(m, b+64, 4, cB+cC+3, aW<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(aW)>>(uint(aZ)%32))&a0|(aV<<(uint(aX)%32)>>(uint(aY)%32)+int32(uint32(aV)>>(uint(aZ)%32))&a0))
	a = m.M
	if a1 == 0 {
		l = V
		n = i
		o = k
		p = u
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto p
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		goto q
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	if a5 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	q = a1
	goto d
o:
	aa = aJ
	ab = 0
	ac = aK
	goto f
H:
	if A == 0 {
		goto W
	}
	b3 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, c, z)
	a = m.M
	f = b3
X:
	u = 1182
	V = 0
	if f != 0 {
		goto P
	}
	aJ = V
	aK = u
	goto o
I:
	bt = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	d = bt
	goto J
r:
	if 1073741823 < R {
		h = D
		goto g
	}
	as = R + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		h = D
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = D
	goto g
K:
	bv = m.G24
	if Q != bv {
		goto Y
	}
	bw = m.G24
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+44))
	by = m.T0[bx].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	C = by
s:
	if C != 0 {
		goto Z
	}
	ar = 0
	l = d
	n = ar
	o = ar
	p = t
	goto a
L:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	R = aq
	D = d
	goto r
Y:
	bz = m.G23
	if Q == bz {
		bA = m.G23
		bB = *(*int32)(unsafe.Add(a, uint32(bA)+44))
		bC = m.T0[bB].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		C = bC
		goto s
	}
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[125])))
	bF = m.Env.PyObject_Format(m, d, bE)
	a = m.M
	C = bF
	goto s
Z:
	bG = *(*int32)(unsafe.Add(a, uint32(d)))
	R = bG
	D = C
	goto r
M:
	bK = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	e = bK
	goto N
O:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = m.G25
	if S != bL {
		goto aa
	}
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av <= 1073741823 {
		goto ab
	}
	j = e
j:
	U = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	ay = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	az = 5
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aB = 25
	aC = 31
	aD = 2
	aE = 7
	G = Fn5973(m, b+64, az, b1+b2+az, aA<<(uint(aB)%32)>>(uint(aC)%32)+int32(uint32(aA)>>(uint(aD)%32))&aE|(ay<<(uint(aB)%32)>>(uint(aC)%32)+int32(uint32(ay)>>(uint(aD)%32))&aE))
	a = m.M
	if G == 0 {
		l = B
		n = j
		o = h
		p = t
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aH = *(*int32)(unsafe.Add(a, uint32(j)))
	if aH <= 1073741823 {
		goto ac
	}
	q = G
	goto d
u:
	if 1073741823 < T {
		j = F
		goto j
	}
	ax = T + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		j = F
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = F
	goto j
aa:
	bM = m.G24
	if S != bM {
		goto ad
	}
	bN = m.G24
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	E = bP
v:
	if E != 0 {
		goto ae
	}
	l = e
	n = 0
	o = h
	p = t
	goto a
ab:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	F = e
	T = aw
	goto u
ad:
	bQ = m.G23
	if S == bQ {
		bR = m.G23
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		E = bT
		goto v
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[125])))
	bW = m.Env.PyObject_Format(m, e, bV)
	a = m.M
	E = bW
	goto v
ae:
	bX = *(*int32)(unsafe.Add(a, uint32(e)))
	F = E
	T = bX
	goto u
ac:
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aI
	if aI != 0 {
		q = G
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	q = G
	goto d
W:
	b4 = m.Env.PyObject_GetAttr(m, c, z)
	a = m.M
	f = b4
	goto X
w:
	if 1073741823 < X {
		i = I
		goto h
	}
	aO = X + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		i = I
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = I
	goto h
Q:
	b6 = m.G24
	if W != b6 {
		goto af
	}
	b7 = m.G24
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+44))
	b9 = m.T0[b8].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	H = b9
x:
	if H != 0 {
		goto ag
	}
	aN = 0
	l = f
	n = aN
	o = aN
	p = u
	goto a
R:
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	I = f
	X = aM
	goto w
af:
	ca = m.G23
	if W == ca {
		cb = m.G23
		cc = *(*int32)(unsafe.Add(a, uint32(cb)+44))
		cd = m.T0[cc].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		H = cd
		goto x
	}
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[125])))
	cg = m.Env.PyObject_Format(m, f, cf)
	a = m.M
	H = cg
	goto x
ag:
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	I = H
	X = ch
	goto w
S:
	cl = m.Env.PyObject_GetAttr(m, c, aP)
	a = m.M
	g = cl
	goto T
y:
	if 1073741823 < Z {
		k = K
		goto i
	}
	aT = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		k = K
		goto i
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	k = K
	goto i
U:
	cn = m.G24
	if Y != cn {
		goto ah
	}
	co = m.G24
	cp = *(*int32)(unsafe.Add(a, uint32(co)+44))
	cq = m.T0[cp].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	J = cq
z:
	if J != 0 {
		goto ai
	}
	l = g
	n = i
	o = 0
	p = u
	goto a
V:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	K = g
	Z = aS
	goto y
ah:
	cr = m.G23
	if Y == cr {
		cs = m.G23
		ct = *(*int32)(unsafe.Add(a, uint32(cs)+44))
		cu = m.T0[ct].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		J = cu
		goto z
	}
	cv = m.G1
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+uint32(_consts[125])))
	cx = m.Env.PyObject_Format(m, g, cw)
	a = m.M
	J = cx
	goto z
ai:
	cy = *(*int32)(unsafe.Add(a, uint32(g)))
	K = J
	Z = cy
	goto y
}
func Fn6150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, a3, b, i, j, W, B, X, C, Y, D, Z, E, aa, F, ab int32
	var G, ac, H, ad, a4, a5, I, ae, J, af, K, ag, L, ah, N, ai int32
	var O, aj, P, ak, k, a6, a7, a8, a9, ba, al, am, Q, R, bb, S int32
	var T, d, e, bc, bd, be, bf, an, ao, bg, bh, bi, bj, c, ap, aq int32
	var bk, ar, g, f, as, at, au, bl, bm, bn, bo, bp, bq, br, bs, av int32
	var aw, ax, ay, az, l, aA, aB, n, aC, aD, o, aE, aF, p, aG, aH int32
	var q, aI, aJ, r, aK, aL, s, aM, aN, h, t, bt, bu, bv, u, aO int32
	var aP, v, aQ, aR, w, aS, aT, x, aU, aV, y, aW, aX, z, aY, aZ int32
	var A, a0, a1, a2 int32
	var U, bw, bx, by, bz int64
	_, _, _ = a8, bp, bv
	V = 0
	a3 = m.G0
	b = a3 - 144
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = V
	U = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	i = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bz
	if l3 == V {
		goto t
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
		goto t
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto x
	case 5:
		goto y
	case 6:
		goto z
	case 7:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 7
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 31847
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k + 21106
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, k+104387, b+16)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if v == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if w == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto h
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if x == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if y == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if z == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if A == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	a2 = m.G1
	Fn6105(m, a2+31808, 40, a2+2765)
	a = m.M
e:
	m.G0 = b + 144
	return 0
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if u == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 7
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t + 31847
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, t+104387, b+48)
	a = m.M
	goto c
G:
	h = e + 2
	goto b
H:
	h = e + 3
	goto b
I:
	h = l2 + R
	goto b
f:
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ao
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	bi = m.G9
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	c = Fn6108(m, bj, b+84, -2147483647)
	a = m.M
	if c == ao {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+84))
	if aq&1073741824 == 0 {
		goto J
	}
	m.Env.PyErr_SetObject(m, ap, c)
	a = m.M
a:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	az = m.G1
	Fn6105(m, az+31808, 69, az+2765)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if l == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto n
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	n = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if n == 0 {
		goto o
	}
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aC {
		goto o
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aD
	if aD != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	o = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if o == 0 {
		goto p
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	p = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if p == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if q == 0 {
		goto r
	}
	aI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aI {
		goto r
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aJ
	if aJ != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	r = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if r == 0 {
		goto s
	}
	aK = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aK {
		goto s
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aL
	if aL != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
s:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto e
A:
	al = 3
	am = l2 & al
	if am == al {
		T = l2
		goto K
	}
	Q = b + 112 + l2<<2
	R = 0
L:
	bb = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bb == 0 {
		goto I
	}
	S = R + 1
	if am^S != 3 {
		Q = Q + 4
		R = S
		goto L
	}
	T = l2 + S
K:
	if uint32(l2+-4) < 3 {
		goto f
	}
	d = b + 112 + T<<2
	e = T
M:
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	if bc == 0 {
		h = e
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bd != 0 {
		goto N
	}
	h = e + 1
	goto b
D:
	a9 = m.G1
	ba = Fn6151(m, l3, W, b+80, b+112, l2, j, a9+31847)
	a = m.M
	if ba < 0 {
		goto c
	}
	goto A
t:
	if l2 != 7 {
		goto F
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ak + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = P
	goto f
u:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	a4 = m.G1
	a5 = Fn6151(m, l3, W, b+80, b+112, l2, j, a4+31847)
	a = m.M
	if a5 < 0 {
		goto c
	}
	if 6 < uint32(l2) {
		goto f
	}
	goto A
v:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	goto u
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = F
	goto v
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = E
	goto w
y:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = D
	goto x
z:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = C
	goto y
E:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	goto z
N:
	be = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if be == 0 {
		goto G
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bf == 0 {
		goto H
	}
	an = e + 4
	if an != 7 {
		d = d + 16
		e = an
		goto M
	}
	goto f
J:
	if -1 < aq {
		goto B
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if bk&64 == 0 {
		goto B
	}
	ar = 0
	g = m.Env.PyTuple_New(m, ar)
	a = m.M
	if g == ar {
		goto a
	}
	f = m.Env.PyObject_Call(m, c, g, int32(0))
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < as {
		goto C
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = at
	if at != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	if f == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(au)+87)))
	if bl&64 != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = au
	bm = m.G1
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, bm+91861, b)
	a = m.M
ad:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
ac:
	m.Env.PyErr_SetObject(m, c, f)
	a = m.M
	goto ad
B:
	bq = m.G1
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	m.Env.PyErr_SetString(m, bs, bq+37524)
	a = m.M
	goto a
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aW, b, e, C, D, O, E, P, aX, aY, Q, aZ, R, a0, S int32
	var g, a1, a2, T, a3, a4, a5, a6, U, a7, a8, a9, ba, V, bb, bc int32
	var bd, be, W, bf, bg, bh, bi, X, bj, bk, bl, bm, Y, bn, bo, bp int32
	var F, bq, G, Z, H, aa, br, c, bs, ab, ac, bt, ad, bu, bv, ae int32
	var I, bw, bx, af, h, by, bz, bA, bB, bC, J, bD, bE, ag, bF, bG int32
	var K, bH, bI, ah, bJ, bK, L, bL, bM, ai, d, bN, aj, bO, i, ak int32
	var al, j, am, an, ao, ap, k, aq, ar, l, as, at, n, au, av, o int32
	var aw, ax, p, ay, az, bP, q, aA, bQ, aB, bR, bS, aC, r, bT, bU int32
	var bV, s, aD, aE, t, aF, aG, u, aH, aI, v, aJ, aK, w, aL, aM int32
	var x, aN, aO, y, aP, aQ, z, aR, aS, A, aT, aU, aV, f int32
	var B, bW, bX, bY, bZ, b0 int64
	_, _ = bA, bV
	N = 0
	aW = m.G0
	b = aW - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = N
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	e = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == N {
		goto t
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto d
	}
	if C == 0 {
		goto t
	}
	switch l2 {
	case 0:
		goto u
	case 1:
		goto v
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 33060
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, h+104387, b)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if t == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aF {
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aG
	if aG != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if u == 0 {
		goto f
	}
	aH = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aH {
		goto f
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aI
	if aI != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if v == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aJ {
		goto g
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aK
	if aK != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if w == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if x == 0 {
		goto i
	}
	aN = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aN {
		goto i
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aO
	if aO != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if y == 0 {
		goto j
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto j
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if z == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if A == 0 {
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto l
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	aV = m.G1
	Fn6105(m, aV+33014, 110, aV+2765)
	a = m.M
	f = 0
b:
	m.G0 = b + 160
	return f
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if s == 0 {
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto a
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 33060
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 21106
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, r+104387, b+32)
	a = m.M
	goto d
c:
	bN = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(bN)))
	if 1073741823 < aj {
		goto C
	}
	bO = m.G5
	*(*int32)(unsafe.Add(a, uint32(bO))) = aj + 1
C:
	i = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if i == 0 {
		goto m
	}
	ak = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ak {
		goto m
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = al
	if al != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	j = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if j == 0 {
		goto n
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto n
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
n:
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	k = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if k == 0 {
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aq {
		goto o
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ar
	if ar != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	l = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if l == 0 {
		goto p
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < as {
		goto p
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = at
	if at != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	n = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if n == 0 {
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto q
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	o = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if o == 0 {
		goto r
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
r:
	p = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if p == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	bP = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if q == 0 {
		f = bP
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	bQ = m.G5
	if 1073741823 < aA {
		f = bQ
		goto b
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	bR = m.G5
	if aB != 0 {
		f = bR
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bS = m.G5
	f = bS
	goto b
y:
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bD
	if 1073741823 < J {
		goto D
	}
	bE = m.G5
	ag = J + 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ag
	K = ag
E:
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bH
	if 1073741823 < K {
		goto F
	}
	bI = m.G5
	ah = K + 1
	*(*int32)(unsafe.Add(a, uint32(bI))) = ah
	L = ah
G:
	bL = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bL
	if 1073741823 < L {
		goto H
	}
	bM = m.G5
	*(*int32)(unsafe.Add(a, uint32(bM))) = L + 1
H:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ai
	d = ai
	goto c
z:
	bB = m.G5
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	J = bC
	goto y
t:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = H
	br = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(br)))
	if c < 1073741824 {
		goto K
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bs
L:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	bt = *(*int32)(unsafe.Add(a, uint32(ac)))
	I = bt
M:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bw
	if 1073741823 < I {
		goto z
	}
	bx = m.G5
	af = I + 1
	*(*int32)(unsafe.Add(a, uint32(bx))) = af
	J = af
	goto y
u:
	aX = m.G1
	aY = Fn6151(m, l3, l1+l2<<2, b+64, b+112, l2, C, aX+33060)
	a = m.M
	if aY < 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if Q != 0 {
		g = Q
		goto N
	}
	aZ = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < R {
		goto O
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a0))) = R + 1
O:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	g = S
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if a1 != 0 {
		goto P
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto Q
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
Q:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = a4
P:
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if a5 != 0 {
		goto R
	}
	a6 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < U {
		goto S
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = U + 1
S:
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a8
R:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if a9 != 0 {
		goto T
	}
	ba = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < V {
		goto U
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = V + 1
U:
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
T:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if bd != 0 {
		goto V
	}
	be = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < W {
		goto W
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = W + 1
W:
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bg
V:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bh != 0 {
		goto X
	}
	bi = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < X {
		goto Y
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = X + 1
Y:
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = bk
X:
	bl = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bl != 0 {
		goto Z
	}
	bm = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(bm)))
	if 1073741823 < Y {
		goto aa
	}
	bn = m.G5
	*(*int32)(unsafe.Add(a, uint32(bn))) = Y + 1
aa:
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = bo
Z:
	if 1 < uint32(l2) {
		d = g
		goto c
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+112+l2<<2)))
	if bp == 0 {
		aC = l2
		goto w
	}
	F = l2 + 1
	if F == 2 {
		d = g
		goto c
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+112+F<<2)))
	if bq == 0 {
		aC = F
		goto w
	}
	d = g
	goto c
v:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto u
A:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	O = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < O {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = O + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	goto v
ad:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ad
	if c < 1073741822 {
		goto ae
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = bu
	goto z
K:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	if c != 1073741823 {
		goto ad
	}
	goto L
ae:
	bv = m.G5
	ae = c + 3
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae
	I = ae
	goto M
D:
	bF = m.G5
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	K = bG
	goto E
F:
	bJ = m.G5
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	L = bK
	goto G
}
func Fn6524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, H, I, Z, bq, br, aa, bs, ab, bt, ac, J, ad int32
	var bu, ae, bv, af, K, bw, y, bx, by, bz, z, ag, ah, L, ai, bA int32
	var A, bB, aj, bC, N, d, O, ak, P, bD, Q, bE, r, al, B, bF int32
	var bG, bH, C, am, an, D, ao, ap, aq, ar, bI, bJ, bK, as, c, bL int32
	var at, au, av, aw, bM, bN, bO, bP, bQ, bR, bS, f, R, ax, ay, bT int32
	var S, bU, s, az, aA, bV, bW, bX, aB, h, bY, aC, bZ, aD, b0, b1 int32
	var e, aE, aF, b2, b3, b4, b5, aG, aH, aI, aJ, T, aK, o, b6, b7 int32
	var U, V, aL, aM, aN, aO, p, t, aP, aQ, W, aR, aS, aT, aU, aV int32
	var aW, aX, aY, g, aZ, a0, a1, a2, b8, b9, ca, cb, q, a3, a4, a5 int32
	var a6, a7, u, v, w, i, j, k, l, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, E, bj, bk, F, bl, bm, G, bn, bo, x int32
	var cc, cd int64
	_, _ = bz, bH
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7293
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, B+104387, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aq = m.G1
	Fn6406(m, aq+7278, 852, aq+1553)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		x = n
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = n
	goto c
a:
	bi = m.G1
	Fn6406(m, bi+7278, 865, bi+1553)
	a = m.M
	n = 0
	goto d
k:
	bL = m.G47
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto t
	}
	bM = m.G47
	bN = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, bM, P)
	a = m.M
	f = bN
u:
	R = 0
	if f != 0 {
		goto K
	}
	ax = 0
	u = ax
	v = R
	w = ax
e:
	i = 0
	j = u
	k = v
	l = w
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto M
	}
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ar, bJ)
	a = m.M
	if bK == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	as = Fn6409(m, Q)
	a = m.M
	if as == 0 {
		goto a
	}
	c = as
	goto k
p:
	ak = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[143])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, Q, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	c = r
	goto k
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bA = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	if A < 1073741824 {
		goto O
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	d = N
	O = N
	goto p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	bq = m.G1
	br = Fn6510(m, l3, l1+l2<<2, b+64, b+80, l2, H, bq+7293)
	a = m.M
	if br < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa != 0 {
		J = aa
		goto P
	}
	bs = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ab {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	J = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad != 0 {
		K = ad
		goto R
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	K = af
R:
	if l2 != 0 {
		d = J
		O = K
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw != 0 {
		d = J
		O = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 7293
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+104387, b+32)
	a = m.M
	goto f
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto s
O:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	if A == 1073741823 {
		goto w
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = A + 2
	goto w
t:
	if au == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bO != 0 {
		bP = m.G47
		bQ = Fn6414(m, bP, P)
		a = m.M
		f = bQ
		goto u
	}
U:
	bR = m.G47
	bS = Fn6415(m, bR, P)
	a = m.M
	f = bS
	goto u
K:
	ay = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	h = s
x:
	bY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aD == 0 {
		goto W
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	e = b0
X:
	if e != 0 {
		goto Y
	}
	i = h
	j = 0
	k = R
	l = f
	goto l
y:
	u = 0
	v = R
	w = f
	goto e
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Z
	}
	bV = m.G17
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aA, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aB = Fn6409(m, S)
	a = m.M
	if aB == 0 {
		goto y
	}
	h = aB
	goto x
W:
	b1 = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	e = b1
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b2 = m.G12
	if d == b2 {
		goto A
	}
	b3 = m.G11
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto aa
	}
A:
	b5 = m.G12
	aI = base.B2i32(d == b5)
ab:
	if aI == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		o = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	o = d
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G22
	if b6 == b7 {
		goto ad
	}
	p = 0
	t = e
	aP = b + 68
	aQ = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = Fn6392(m, t, aP, aQ)
	a = m.M
	if p == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if W != 0 {
		goto af
	}
	aY = 0
	i = aX
	j = aY
	k = aY
	l = f
	goto l
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH < aG {
		u = e
		v = aG
		w = f
		goto e
	}
	aI = aH
	goto ab
ac:
	T = 0
	aK = m.Env.PyLong_FromLong(m, T)
	a = m.M
	if aK == T {
		u = e
		v = T
		w = f
		goto e
	}
	o = aK
	goto B
ad:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	p = V
	t = U
	aP = b + 64
	aQ = 3
	goto ae
af:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		i = aX
		j = 0
		k = W
		l = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	q = b8
G:
	if q != 0 {
		goto ai
	}
	a3 = 0
	u = g
	v = a3
	w = a3
	goto e
F:
	if a0 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if b9 != 0 {
		ca = Fn6414(m, c, g)
		a = m.M
		q = ca
		goto G
	}
aj:
	cb = Fn6415(m, c, g)
	a = m.M
	q = cb
	goto G
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		n = q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = q
	goto d
}
func Fn6525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, bp, b, Y, H, I, Z, bq, br, aa, bs, ab, bt, ac, J, ad int32
	var bu, ae, bv, af, K, bw, y, bx, by, bz, z, ag, ah, L, ai, bA int32
	var A, bB, aj, bC, N, d, O, ak, P, bD, Q, bE, r, al, B, bF int32
	var bG, bH, C, am, an, D, ao, ap, aq, ar, bI, bJ, bK, as, c, bL int32
	var at, au, av, aw, bM, bN, bO, bP, bQ, bR, bS, f, R, ax, ay, bT int32
	var S, bU, s, az, aA, bV, bW, bX, aB, h, bY, aC, bZ, aD, b0, b1 int32
	var e, aE, aF, b2, b3, b4, b5, aG, aH, aI, aJ, T, aK, o, b6, b7 int32
	var U, V, aL, aM, aN, aO, p, t, aP, aQ, W, aR, aS, aT, aU, aV int32
	var aW, aX, aY, g, aZ, a0, a1, a2, b8, b9, ca, cb, q, a3, a4, a5 int32
	var a6, a7, u, v, w, i, j, k, l, a8, a9, ba, bb, bc, bd, be int32
	var bf, bg, bh, bi, n, E, bj, bk, F, bl, bm, G, bn, bo, x int32
	var cc, cd int64
	_, _ = bz, bH
	X = 0
	bp = m.G0
	b = bp - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	cc = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[141])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cc
	cd = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[142])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cd
	if l3 == X {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 7315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 104795
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, B+104387, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < am {
		goto g
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = an
	if an != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	aq = m.G1
	Fn6406(m, aq+7300, 868, aq+1553)
	a = m.M
	x = 0
c:
	m.G0 = b + 96
	return x
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if E == 0 {
		goto i
	}
	bj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bj {
		goto i
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bk
	if bk != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if F == 0 {
		goto j
	}
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto j
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		x = n
		goto c
	}
	bn = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bn {
		x = n
		goto c
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bo
	if bo != 0 {
		x = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	x = n
	goto c
a:
	bi = m.G1
	Fn6406(m, bi+7300, 881, bi+1553)
	a = m.M
	n = 0
	goto d
k:
	bL = m.G48
	at = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	au = *(*int32)(unsafe.Add(a, uint32(at)+52))
	av = *(*int32)(unsafe.Add(a, uint32(at)+56))
	if av == 0 {
		goto t
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto t
	}
	bM = m.G48
	bN = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, bM, P)
	a = m.M
	f = bN
u:
	R = 0
	if f != 0 {
		goto K
	}
	ax = 0
	u = ax
	v = R
	w = ax
e:
	i = 0
	j = u
	k = v
	l = w
l:
	a8 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a8 {
		goto v
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a9
	if a9 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if l == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	if i == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	if j == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto M
	}
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ar, bJ)
	a = m.M
	if bK == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	as = Fn6409(m, Q)
	a = m.M
	if as == 0 {
		goto a
	}
	c = as
	goto k
p:
	ak = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[143])))
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[144])))
	bE = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bD, Q, bE)
	a = m.M
	if r == 0 {
		goto L
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		c = r
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	c = r
	goto k
r:
	if l2 != 1 {
		goto J
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	bA = m.G5
	A = *(*int32)(unsafe.Add(a, uint32(bA)))
	if A < 1073741824 {
		goto O
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bB
w:
	N = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	d = N
	O = N
	goto p
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto b
s:
	bq = m.G1
	br = Fn6510(m, l3, l1+l2<<2, b+64, b+80, l2, H, bq+7315)
	a = m.M
	if br < 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aa != 0 {
		J = aa
		goto P
	}
	bs = m.G5
	ab = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ab {
		goto Q
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = ab + 1
Q:
	ac = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ac
	J = ac
P:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ad != 0 {
		K = ad
		goto R
	}
	bu = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ae {
		goto S
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ae + 1
S:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = af
	K = af
R:
	if l2 != 0 {
		d = J
		O = K
		goto p
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bw != 0 {
		d = J
		O = K
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 7315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, y+104387, b+32)
	a = m.M
	goto f
I:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	goto s
O:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(aj))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aj
	if A == 1073741823 {
		goto w
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = A + 2
	goto w
t:
	if au == 0 {
		goto U
	}
	bO = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if bO != 0 {
		bP = m.G48
		bQ = Fn6414(m, bP, P)
		a = m.M
		f = bQ
		goto u
	}
U:
	bR = m.G48
	bS = Fn6415(m, bR, P)
	a = m.M
	f = bS
	goto u
K:
	ay = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[143])))
	S = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[145])))
	bU = *(*int32)(unsafe.Add(a, uint32(S)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bT, S, bU)
	a = m.M
	if s == 0 {
		goto V
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		h = s
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	h = s
x:
	bY = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[146])))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bZ)+72))
	if aD == 0 {
		goto W
	}
	b0 = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, h, aC)
	a = m.M
	e = b0
X:
	if e != 0 {
		goto Y
	}
	i = h
	j = 0
	k = R
	l = f
	goto l
y:
	u = 0
	v = R
	w = f
	goto e
V:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto Z
	}
	bV = m.G17
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aA, bW)
	a = m.M
	if bX == 0 {
		goto y
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aB = Fn6409(m, S)
	a = m.M
	if aB == 0 {
		goto y
	}
	h = aB
	goto x
W:
	b1 = m.Env.PyObject_GetAttr(m, h, aC)
	a = m.M
	e = b1
	goto X
Y:
	aE = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
z:
	b2 = m.G12
	if d == b2 {
		goto A
	}
	b3 = m.G11
	if d == b3 {
		goto A
	}
	b4 = m.G5
	if d != b4 {
		goto aa
	}
A:
	b5 = m.G12
	aI = base.B2i32(d == b5)
ab:
	if aI == 0 {
		goto ac
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		o = d
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ + 1
	o = d
B:
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b7 = m.G22
	if b6 == b7 {
		goto ad
	}
	p = 0
	t = e
	aP = b + 68
	aQ = -2147483646
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	W = Fn6392(m, t, aP, aQ)
	a = m.M
	if p == 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto C
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
C:
	aV = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
	aX = 0
	if W != 0 {
		goto af
	}
	aY = 0
	i = aX
	j = aY
	k = aY
	l = f
	goto l
aa:
	aG = 0
	aH = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if aH < aG {
		u = e
		v = aG
		w = f
		goto e
	}
	aI = aH
	goto ab
ac:
	T = 0
	aK = m.Env.PyLong_FromLong(m, T)
	a = m.M
	if aK == T {
		u = e
		v = T
		w = f
		goto e
	}
	o = aK
	goto B
ad:
	U = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aL + 1
ag:
	aM = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aM + 1
ah:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto E
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
E:
	p = V
	t = U
	aP = b + 64
	aQ = 3
	goto ae
af:
	g = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if g == 0 {
		i = aX
		j = 0
		k = W
		l = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = f
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+52))
	a1 = *(*int32)(unsafe.Add(a, uint32(aZ)+56))
	if a1 == 0 {
		goto F
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if a2 == 0 {
		goto F
	}
	b8 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, g)
	a = m.M
	q = b8
G:
	if q != 0 {
		goto ai
	}
	a3 = 0
	u = g
	v = a3
	w = a3
	goto e
F:
	if a0 == 0 {
		goto aj
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	if b9 != 0 {
		ca = Fn6414(m, c, g)
		a = m.M
		q = ca
		goto G
	}
aj:
	cb = Fn6415(m, c, g)
	a = m.M
	q = cb
	goto G
ai:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a4 {
		goto H
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	if a5 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a6 {
		n = q
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a7
	if a7 != 0 {
		n = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	n = q
	goto d
}
func Fn6966(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, aj, bA, E, ak, W, al, X, am, bB, bC, Y, an, Z, ao int32
	var F, bD, bE, bF, bG, bH, ap, aa, ab, aq, bI, ar, as, ac, q, r int32
	var bJ, bK, bL, bM, at, d, e, G, bN, au, bO, bP, bQ, av, aw, bR int32
	var bS, ax, bT, ay, az, aA, aB, k, aC, aD, bU, bV, ad, ae, aE, aF int32
	var bW, H, I, x, af, ag, aG, aH, aI, f, aJ, aK, J, g, h, bX int32
	var c, aL, aM, aN, ah, aO, aP, aQ, aR, aS, s, aT, bY, aU, aV, aW int32
	var aX, aY, aZ, a0, bZ, b0, b1, b2, i, ai, t, a1, a2, a3, b3, a4 int32
	var a5, a6, a7, a8, a9, ba, y, bb, bc, K, L, N, O, bd, be, l int32
	var n, o, p, P, bf, bg, z, A, B, j, Q, bh, bi, bj, bk, bl int32
	var u, v, w, bm, bn, bo, bp, R, bq, br, S, bs, bt, C, T, b4 int32
	var b5, b6, U, bu, bv, V, bw, bx, by, D int32
	var b7 int64
	_, _, _ = bF, bQ, b6
	bz = m.G0
	b = bz - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	aj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bA
	b7 = *(*int64)(unsafe.Add(a, uint32(aj)+uint32(_consts[148])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b7
	if l3 == 0 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto s
	}
	ak = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto t
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = F + 12351
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F + 21106
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, F+104387, b+16)
	a = m.M
c:
	V = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if V == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
i:
	by = m.G1
	Fn6807(m, by+12322, 234, by+839)
	a = m.M
	D = 0
d:
	m.G0 = b + 112
	return D
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if U == 0 {
		goto c
	}
	bu = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < bu {
		goto c
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = bv
	if bv != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = C
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = T + 12351
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T + 21106
	b4 = m.G13
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_Format(m, b5, T+104387, b+48)
	a = m.M
	goto b
I:
	C = q + 2
	goto a
J:
	C = q + 3
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+92))
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	G = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	bN = m.G5
	if e != bN {
		goto K
	}
	au = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = au + 14935
	bO = m.G4
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, au+104551, b)
	a = m.M
	av = 0
	l = G
	n = av
	o = 235
	p = av
j:
	P = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if P == 0 {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bf {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = bg
	if bg != 0 {
		z = l
		A = n
		B = o
		j = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = l
	A = n
	B = o
	j = p
f:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Q == 0 {
		goto k
	}
	bh = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bh {
		goto k
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bi
	if bi != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
k:
	if j == 0 {
		goto l
	}
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bj {
		goto l
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bk
	if bk != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	bl = m.G1
	Fn6807(m, bl+12322, B, bl+839)
	a = m.M
	u = z
	v = 0
	w = A
u:
	if u == 0 {
		goto m
	}
	bm = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bm {
		goto m
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bn
	if bn != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bo = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bo {
		goto n
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bp
	if bp != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	R = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if R == 0 {
		goto o
	}
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bq {
		goto o
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = br
	if br != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
o:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if S == 0 {
		D = v
		goto d
	}
	bs = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bs {
		D = v
		goto d
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bt
	if bt != 0 {
		D = v
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	D = v
	goto d
v:
	ap = (2 - l2) & 3
	if ap == 0 {
		ac = l2
		goto L
	}
	aa = l2
	ab = b + 88 + l2<<2
	aq = ap
M:
	bI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if bI == 0 {
		C = aa
		goto a
	}
	ar = aa + 1
	as = aq + -1
	if as != 0 {
		aa = ar
		ab = ab + 4
		aq = as
		goto M
	}
	ac = ar
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	q = ac
	r = b + 88 + ac<<2
N:
	bJ = *(*int32)(unsafe.Add(a, uint32(r)))
	if bJ == 0 {
		C = q
		goto a
	}
	bK = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bK != 0 {
		goto O
	}
	C = q + 1
	goto a
F:
	bG = m.G1
	bH = Fn6927(m, l3, ak, b+72, b+88, l2, E, bG+12351)
	a = m.M
	if bH < 0 {
		goto b
	}
	goto v
s:
	if l2 != 2 {
		goto H
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < an {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = an + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	goto e
t:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = am + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	bB = m.G1
	bC = Fn6927(m, l3, ak, b+72, b+88, l2, E, bB+12351)
	a = m.M
	if bC < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto v
G:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = W
	goto t
O:
	bL = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if bL == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bM == 0 {
		goto J
	}
	at = q + 4
	if at != 2 {
		q = at
		r = r + 16
		goto N
	}
	goto e
K:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G10
	bS = m.G1
	if aw == bR {
		goto T
	}
	ax = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[149])))
	bT = m.G38
	if aw != bT {
		goto U
	}
T:
	ay = m.Env.PyDict_Size(m, e)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		x = e
		af = 1
		ag = ay
		goto w
	}
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(e))) = az + aA
	x = e
	af = aA
	ag = ay
w:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = x
	if x != 0 {
		f = x
		aJ = af
		aK = ag
		goto x
	}
	aG = 235
	aH = 0
V:
	aI = 0
	z = aI
	A = aI
	B = aG
	j = aH
	goto f
x:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	g = J
	h = J
W:
	bX = Fn6959(m, f, aK, b+108, b+104, b+100, aJ)
	a = m.M
	switch bX + 1 {
	case 0:
		K = g
		L = h
		N = 235
		O = J
		goto X
	case 1:
		goto Y
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if g == 0 {
		goto p
	}
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto p
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if h == aN {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aQ
	aR = m.Env.PySequence_Contains(m, d, c)
	a = m.M
	if aQ <= aR {
		goto Z
	}
	y = 236
g:
	bb = y
	bc = 0
aa:
	K = c
	L = ah
	N = bb
	O = bc
X:
	bd = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bd {
		l = K
		n = L
		o = N
		p = O
		goto j
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = be
	if be != 0 {
		l = K
		n = L
		o = N
		p = O
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	l = K
	n = L
	o = N
	p = O
	goto j
y:
	f = k
	aJ = aB
	aK = 0
	goto x
U:
	if ax == 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	aB = 0
	k = m.Env.PyObject_VectorcallMethod(m, ax, b+72, int32(-2147483647), aB)
	a = m.M
	if k != 0 {
		goto ac
	}
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
	aG = 235
	aH = aC
	goto V
h:
	x = H
	af = 0
	ag = I
	goto w
ab:
	bW = m.Env.PyObject_GetIter(m, e)
	a = m.M
	H = bW
	I = 0
	goto h
ac:
	aD = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bU = m.G32
	if aD == bU {
		goto y
	}
	bV = m.G37
	if aD == bV {
		goto y
	}
	ad = m.Env.PyObject_GetIter(m, k)
	a = m.M
	ae = 0
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		H = ad
		I = ae
		goto h
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		H = ad
		I = ae
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	H = ad
	I = ae
	goto h
Y:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a8 {
		goto z
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a9
	if a9 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ba {
		u = g
		v = d
		w = h
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ba + 1
	u = g
	v = d
	w = h
	goto u
Z:
	if aR != 0 {
		goto r
	}
	aS = 0
	s = m.Env.PyList_New(m, aS)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	aT = 237
	if s == aS {
		y = aT
		goto g
	}
	bY = m.Env.PyObject_SetItem(m, d, c, s)
	a = m.M
	if bY < 0 {
		y = aT
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto r
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aW {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aW + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = c
	aX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto A
	}
	bZ = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, d, c)
	a = m.M
	i = bZ
B:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = i
	ai = 238
	if i == 0 {
		y = ai
		goto g
	}
	t = Fn6947(m, i, ah, 1)
	a = m.M
	if t == 0 {
		y = ai
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto C
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
C:
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = a3
	b3 = m.Env.PyObject_SetItem(m, d, c, t)
	a = m.M
	if a3 <= b3 {
		goto ae
	}
	bb = ai
	bc = t
	goto aa
A:
	if aY == 0 {
		goto af
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if b0 != 0 {
		b1 = Fn6815(m, d, c)
		a = m.M
		i = b1
		goto B
	}
af:
	b2 = Fn6816(m, d, c)
	a = m.M
	i = b2
	goto B
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a4 {
		goto D
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a5
	if a5 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
D:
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
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 0
	g = c
	h = ah
	goto W
}
func Fn7765(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, V, bb, t, W, F, X, G, Y, H, bc, bd, I, Z, J int32
	var aa, u, be, bf, bg, K, bh, bi, ab, L, N, ac, bj, ad, ae, O int32
	var k, l, bk, bl, bm, bn, af, bo, P, ag, ah, ai, bp, aj, ak, Q int32
	var al, am, R, an, ao, ap, aq, bq, i, ar, br, as, bs, n, at, au int32
	var bt, bu, bv, bw, bx, av, aw, v, S, by, bz, bA, ax, ay, bB, bC int32
	var j, az, aA, w, bD, bE, g, x, aB, bF, bG, bH, e, aC, bI, bJ int32
	var bK, f, aD, T, bL, bM, bN, bO, bP, aE, aF, aG, aH, aI, aJ, o int32
	var y, aK, aL, aM, aN, bQ, bR, p, aO, aP, z, aQ, aR, aS, aT, U int32
	var aU, aV, d, c, aW, aX, aY, q, aZ, a0, h, A, a1, a2, B, a3 int32
	var a4, r, C, bS, bT, bU, D, a5, a6, E, a7, a8, a9, s int32
	var bV int64
	_, _, _, _ = bg, bs, bx, bU
	ba = m.G0
	b = ba - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	bV = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[151])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bV
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto k
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto l
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 3199
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 21106
	be = m.G13
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, u+104387, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	a9 = m.G1
	Fn7649(m, a9+3127, 243, a9+1729)
	a = m.M
	s = 0
f:
	m.G0 = b + 128
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a5 {
		goto e
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a6
	if a6 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 3199
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 21106
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, C+104387, b+48)
	a = m.M
	goto d
y:
	r = k + 2
	goto c
z:
	r = k + 3
	goto c
g:
	bo = m.G5
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if bo != P {
		goto A
	}
	ag = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < ah {
		h = ag
		goto b
	}
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah + 1
	h = ai
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		s = h
		goto f
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		s = h
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		s = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = h
	goto f
m:
	ab = (2 - l2) & 3
	if ab == 0 {
		O = l2
		goto B
	}
	L = l2
	N = b + 80 + l2<<2
	ac = ab
C:
	bj = *(*int32)(unsafe.Add(a, uint32(N)))
	if bj == 0 {
		r = L
		goto c
	}
	ad = L + 1
	ae = ac + -1
	if ae != 0 {
		L = ad
		N = N + 4
		ac = ae
		goto C
	}
	O = ad
B:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = O
	l = b + 80 + O<<2
D:
	bk = *(*int32)(unsafe.Add(a, uint32(l)))
	if bk == 0 {
		r = k
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bl != 0 {
		goto E
	}
	r = k + 1
	goto c
v:
	K = 0
	bh = m.G1
	bi = Fn7715(m, l3, W, b+96, K, b+80, l2, t, bh+3199, K)
	a = m.M
	if bi < K {
		goto d
	}
	goto m
k:
	if l2 != 2 {
		goto x
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	goto g
l:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = 0
	bc = m.G1
	bd = Fn7715(m, l3, W, b+96, H, b+80, l2, t, bc+3199, H)
	a = m.M
	if bd < H {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto m
w:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto l
E:
	bm = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bm == 0 {
		goto y
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bn == 0 {
		goto z
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto D
	}
	goto g
A:
	bp = m.Env.PyObject_Size(m, P)
	a = m.M
	switch bp + 1 {
	case 0:
		goto J
	default:
	case 2:
		goto K
	}
	am = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[152])))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		i = R
		goto n
	}
	ao = an
	ap = am + 864584
	aq = R
L:
	*(*int32)(unsafe.Add(a, uint32(aq))) = ao + 1
	bq = *(*int32)(unsafe.Add(a, uint32(ap)))
	i = bq
n:
	ar = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[153])))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[154])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, as, b+96)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n != 0 {
		goto M
	}
	at = 0
	au = 249
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt != 0 {
		d = au
		c = at
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	bu = m.G1
	bv = m.G14
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+56908, b)
	a = m.M
	d = au
	c = at
a:
	aW = m.G1
	Fn7649(m, aW+3127, d, aW+1729)
	a = m.M
	if i == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	q = 0
	if c == q {
		h = q
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aZ {
		h = q
		goto b
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a0
	if a0 != 0 {
		h = q
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = q
	goto b
K:
	ak = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[155])))
	al = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741824 <= al {
		i = Q
		goto n
	}
	ao = al
	ap = ak + 863884
	aq = Q
	goto L
J:
	aj = m.G1
	Fn7649(m, aj+3127, 248, aj+1729)
	a = m.M
	h = 0
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	av = b + 100
	aw = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[156])))
	S = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[157])))
	if S != by {
		goto N
	}
	ax = 24
O:
	ay = *(*int32)(unsafe.Add(a, uint32(v+ax)))
	if ay == 0 {
		goto o
	}
	bB = m.T0[ay].(func(*base.Module, int32, int32, int32, int32) int32)(m, v, av, -2147483646, 0)
	a = m.M
	j = bB
P:
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto p
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aA
	if aA != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	w = 249
	if j != 0 {
		goto Q
	}
	d = w
	c = 0
	goto a
o:
	bC = m.Env.PyObject_VectorcallDict(m, v, av, int32(-2147483646), int32(0))
	a = m.M
	j = bC
	goto P
N:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(S)+85)))
	if bz&8 == 0 {
		goto o
	}
	bA = *(*int32)(unsafe.Add(a, uint32(S)+28))
	ax = bA
	goto O
Q:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[158])))
	g = m.Env.PyUnicode_Join(m, bE, j)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == 0 {
		goto R
	}
	if 1073741823 < x {
		goto q
	}
	aB = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	bF = m.G5
	if i != bF {
		e = i
		goto S
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[159])))
	e = bH
S:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aC + 1
T:
	bI = m.G5
	if g != bI {
		f = g
		goto U
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[159])))
	f = bK
U:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aD {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aD + 1
V:
	T = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bL
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = e
	bM = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = f
	bO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aF = 25
	aG = 31
	aH = 2
	aI = 7
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	o = Fn7729(m, b+96, 6, bO+bP<<1+53, aE<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aE)>>(uint(aH)%32))&aI|(aJ<<(uint(aF)%32)>>(uint(aG)%32)+int32(uint32(aJ)>>(uint(aH)%32))&aI))
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto W
	}
	if 1073741823 < y {
		goto r
	}
	aK = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aK
	if aK != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto s
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = o
	bQ = m.G13
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	p = Fn7646(m, bR, b+92, -2147483647, aN)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	z = 250
	if p == 0 {
		d = z
		c = g
		goto a
	}
	Fn7730(m, p, 0)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		d = z
		c = g
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		d = z
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	d = z
	c = g
	goto a
W:
	if 1073741823 < y {
		goto u
	}
	aT = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	U = 250
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		d = U
		c = g
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		d = U
		c = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = U
	c = g
	goto a
R:
	if !(x <= 1073741823) {
		d = w
		c = 0
		goto a
	}
	aS = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aS
	if aS != 0 {
		d = w
		c = 0
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	d = w
	c = 0
	goto a
}
func Fn8253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a5, b, D, a6, q, P, E, Q, F, a7, a8, G, a9, ba, bb, bc int32
	var r, bd, be, bf, H, bg, bh, bi, s, bj, bk, bl, R, S, T, g int32
	var I, U, V, W, t, J, bm, bn, bo, X, Y, bp, bq, c, Z, aa int32
	var ab, ac, ad, br, ae, bs, o, K, af, bt, bu, bv, bw, bx, ag, ah int32
	var u, L, by, bz, bA, ai, aj, bB, bC, h, ak, al, am, bD, bE, k int32
	var an, ao, bF, i, ap, bG, bH, v, aq, ar, as, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, d, e, f, aD, N, aE, aF, aG, aH, aI, aJ int32
	var aK, bI, bJ, bK, j, aL, bL, l, n, aM, aN, w, aO, aP, x, aQ int32
	var aR, y, aS, aT, O, aU, bM, bN, bO, bP, bQ, z, aV, aW, A, aX int32
	var aY, B, aZ, a0, C, a1, a2, a3, p int32
	var a4, bR, bS int64
	_, _, _, _, _, _ = bc, bf, bl, bs, bx, bQ
	a5 = m.G0
	b = a5 - 160
	m.G0 = b
	a4 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a4
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a4
	D = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = a6
	bR = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[164])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[165])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	if l3 == 0 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto a
	}
	if q == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = r + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = r + 104795
	bd = m.G13
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, r+104387, b+16)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if A == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if B == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if C == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a3 = m.G1
	Fn8134(m, a3+73209, 641, a3+986)
	a = m.M
	p = 0
d:
	m.G0 = b + 160
	return p
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
o:
	R = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if R != 0 {
		goto E
	}
	O = b + 112 | 4
p:
	aU = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(O)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aU + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bN
	bO = m.G13
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aU+91793, b+48)
	a = m.M
	goto a
B:
	H = 0
	bg = m.G1
	bh = Fn8217(m, l3, P, b+112, H, b+144, l2, q, bg+77019, H)
	a = m.M
	if bh < H {
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if bi != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = s + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, s+104387, b+80)
	a = m.M
	goto a
n:
	if l2 != 1 {
		goto D
	}
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = G + 77019
	a9 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a9
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, G+91793, b)
	a = m.M
	goto a
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = E
	F = 0
	a7 = m.G1
	a8 = Fn8217(m, l3, P, b+112, F, b+144, l2, q, a7+77019, F)
	a = m.M
	if a8 < F {
		goto a
	}
	goto o
E:
	S = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if S == 0 {
		O = b + 112 | 8
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if T == 0 {
		O = b + 112 | 12
		goto p
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto G
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+144))
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = U + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	V = b + 116
	W = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[167])))
	J = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[168])))
	if J != bm {
		goto I
	}
	X = 24
J:
	Y = *(*int32)(unsafe.Add(a, uint32(t+X)))
	if Y == 0 {
		goto q
	}
	bp = m.T0[Y].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, V, -2147483646, 0)
	a = m.M
	c = bp
K:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto r
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aa
	if aa != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	ab = 642
	if c == 0 {
		j = ab
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ac + 1
L:
	ad = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[169])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[170])))
	bs = m.Env.PyObject_GetOptionalAttr(m, br, ae, b+112)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o != 0 {
		goto M
	}
	K = 0
	af = 645
	bt = m.Env.PyErr_Occurred(m)
	a = m.M
	if bt == K {
		goto N
	}
	d = K
	e = af
	f = 0
e:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto i
	}
	N = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aF = N
		goto O
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE
O:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if f == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
j:
	if d == 0 {
		j = e
		goto b
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		j = e
		goto b
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		j = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = e
b:
	aL = m.G1
	Fn8134(m, aL+73209, j, aL+986)
	a = m.M
	bL = *(*int32)(unsafe.Add(a, uint32(b)+144))
	l = 0
	n = bL
s:
	if n == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if w == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if x == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if y == 0 {
		p = l
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		p = l
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		p = l
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	p = l
	goto d
G:
	bI = m.G1
	bJ = m.G6
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	m.Env.PyErr_SetString(m, bK, bI+40175)
	a = m.M
	j = 642
	goto b
q:
	bq = m.Env.PyObject_VectorcallDict(m, t, V, int32(-2147483646), int32(0))
	a = m.M
	c = bq
	goto K
I:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bn&8 == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(J)+28))
	X = bo
	goto J
M:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 0
	ag = b + 116
	ah = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[171])))
	L = *(*int32)(unsafe.Add(a, uint32(u)+4))
	by = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[168])))
	if L != by {
		goto P
	}
	ai = 24
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(u+ai)))
	if aj == 0 {
		goto t
	}
	bB = m.T0[aj].(func(*base.Module, int32, int32, int32, int32) int32)(m, u, ag, -2147483646, 0)
	a = m.M
	h = bB
R:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ak {
		goto u
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = al
	if al != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
u:
	am = 0
	if h != 0 {
		goto S
	}
	d = 0
	e = 645
	f = am
	goto e
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bu = m.G1
	bv = m.G14
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, bu+56908, b+64)
	a = m.M
	d = K
	e = af
	f = 0
	goto e
t:
	bC = m.Env.PyObject_VectorcallDict(m, u, ag, int32(-2147483646), int32(0))
	a = m.M
	h = bC
	goto R
P:
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bz&8 == 0 {
		goto t
	}
	bA = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ai = bA
	goto Q
S:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[172])))
	k = m.Env.PyUnicode_Join(m, bE, h)
	a = m.M
	if k == 0 {
		d = 0
		e = 645
		f = h
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto v
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ao
	if ao != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = c
	bF = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[173])))
	if i == 0 {
		goto T
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
U:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[174])))
	v = m.Env.PyObject_VectorcallMethod(m, bH, b+112, int32(-2147483647), i)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto w
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ar
	if ar != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto x
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < au {
		goto y
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = av
	if av != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
y:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if v == 0 {
		j = ab
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ay {
		goto A
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = az
	if az != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
A:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		n = I
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	n = I
	goto s
T:
	d = k
	e = 642
	f = am
	goto e
}
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var al, b, D, am, i, E, r, F, s, G, t, an, ao, u, H, v int32
	var I, j, ap, aq, ar, w, as, at, J, x, y, K, au, L, N, z int32
	var e, f, av, aw, ax, ay, O, c, A, P, B, C, az, aA, d, Q int32
	var aB, aC, k, R, S, T, U, V, W, X, Y, Z, aa, ab, g, l int32
	var ac, ad, ae, af, h, n, aD, aE, aF, o, ag, ah, p, ai, aj, ak int32
	var q int32
	var aG int64
	_, _ = ar, aF
	al = m.G0
	b = al - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	D = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	aG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[176])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	if l3 == 0 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if i < 0 {
		goto b
	}
	if i == 0 {
		goto i
	}
	E = l1 + l2<<2
	switch l2 {
	case 0:
		goto p
	case 1:
		goto j
	case 2:
		goto q
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	ap = m.G13
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	ar = m.Env.PyErr_Format(m, aq, j+104387, b)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if p == 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto f
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
f:
	ak = m.G1
	Fn8910(m, ak+88059, 584, ak+1306)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == 0 {
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ah
	if ah != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n + 88334
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n + 21106
	aD = m.G13
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	aF = m.Env.PyErr_Format(m, aE, n+104387, b+32)
	a = m.M
	goto b
s:
	h = e + 2
	goto a
t:
	h = e + 3
	goto a
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+60))
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		B = A
		goto u
	}
	P = A + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	B = P
u:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	C = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aA
	d = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[179])))
	if d == 0 {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Q {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = Q + 1
w:
	aB = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[180])))
	k = m.Env.PyObject_VectorcallMethod(m, aC, b+64, int32(-2147483647), d)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto k
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto l
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if k == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto m
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	X = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < Y {
		g = X
		goto n
	}
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(Z))) = Y + 1
	g = Z
n:
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l == 0 {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto h
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		q = g
		goto g
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		q = g
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = g
	goto g
o:
	J = (2 - l2) & 3
	if J == 0 {
		z = l2
		goto x
	}
	x = l2
	y = b + 56 + l2<<2
	K = J
y:
	au = *(*int32)(unsafe.Add(a, uint32(y)))
	if au == 0 {
		h = x
		goto a
	}
	L = x + 1
	N = K + -1
	if N != 0 {
		x = L
		y = y + 4
		K = N
		goto y
	}
	z = L
x:
	if uint32(l2+1) < 3 {
		goto d
	}
	e = z
	f = b + 56 + z<<2
z:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if av == 0 {
		h = e
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if aw != 0 {
		goto A
	}
	h = e + 1
	goto a
p:
	w = 0
	as = m.G1
	at = Fn9038(m, l3, E, b+64, w, b+56, l2, i, as+88334, w)
	a = m.M
	if at < w {
		goto b
	}
	goto o
i:
	if l2 != 2 {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < H {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = H + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	goto d
j:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < G {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = G + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	an = m.G1
	ao = Fn9038(m, l3, E, b+64, t, b+56, l2, i, an+88334, t)
	a = m.M
	if ao < t {
		goto b
	}
	if 1 < uint32(l2) {
		goto d
	}
	goto o
q:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	goto j
A:
	ax = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ax == 0 {
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if ay == 0 {
		goto t
	}
	O = e + 4
	if O != 2 {
		e = O
		f = f + 16
		goto z
	}
	goto d
e:
	ab = m.G1
	Fn8910(m, ab+88059, 586, ab+1306)
	a = m.M
	g = 0
	goto n
v:
	if 1073741823 < B {
		goto e
	}
	aa = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
}
