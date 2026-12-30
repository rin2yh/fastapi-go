//go:build !arm64 && !amd64

package p106

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p105"
	"unsafe"
)

func Fn386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a4, b, Z, a5, x, aa, J, ab, K, ac, L, a6, a7, N, ad, O int32
	var ae, y, a8, a9, ba, P, bb, bc, af, Q, R, ag, bd, ah, ai, S int32
	var o, p, be, bf, bg, bh, aj, ak, i, d, bi, T, bj, r, al, am int32
	var bk, bl, bm, an, j, ao, ap, aq, bn, z, ar, bo, as, bp, at, bq int32
	var br, g, s, t, bs, au, bt, av, bu, bv, k, c, aw, ax, ay, az int32
	var bw, bx, by, bz, aA, aB, aC, l, aD, bA, aE, bB, aF, bC, bD, n int32
	var bE, aG, bF, aH, bG, bH, q, aI, aJ, aK, aL, aM, bI, bJ, u, aN int32
	var U, V, W, aO, X, aP, aQ, aR, aS, A, B, C, D, E, aT, Y int32
	var aU, e, f, aV, aW, h, F, aX, aY, v, G, bK, bL, bM, H, aZ int32
	var a0, I, a1, a2, a3, w int32
	var bN int64
	_, _ = ba, bM
	a4 = m.G0
	b = a4 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Z = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bN
	if l3 == 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto c
	}
	if x == 0 {
		goto j
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto k
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+104387, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
h:
	a3 = m.G1
	Fn225(m, a3+83505, 217, a3+2828)
	a = m.M
	w = 0
e:
	m.G0 = b + 80
	return w
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aZ {
		goto d
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a0
	if a0 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 83556
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	bK = m.G13
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+104387, b+32)
	a = m.M
	goto c
B:
	v = o + 2
	goto b
C:
	v = o + 3
	goto b
f:
	ak = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[2])))
	T = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[3])))
	bj = *(*int32)(unsafe.Add(a, uint32(T)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bi, T, bj)
	a = m.M
	if r == 0 {
		goto D
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		j = r
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
	j = r
l:
	ao = m.Env.PyObject_IsInstance(m, i, j)
	a = m.M
	if ao != -1 {
		goto E
	}
	U = j
	V = 0
	W = 218
m:
	aO = 0
	A = U
	B = aO
	C = V
	D = aO
	E = W
i:
	Fn206(m, A)
	a = m.M
	Fn206(m, C)
	a = m.M
	Fn206(m, D)
	a = m.M
	Fn206(m, B)
	a = m.M
	aT = m.G1
	Fn225(m, aT+83505, E, aT+2828)
	a = m.M
	Y = 0
	aU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aU == Y {
		h = Y
		goto g
	}
	e = Y
	f = aU
a:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		h = e
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		h = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = e
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if F == 0 {
		w = h
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aX {
		w = h
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aY
	if aY != 0 {
		w = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	w = h
	goto e
n:
	af = (2 - l2) & 3
	if af == 0 {
		S = l2
		goto F
	}
	Q = l2
	R = b + 72 + l2<<2
	ag = af
G:
	bd = *(*int32)(unsafe.Add(a, uint32(R)))
	if bd == 0 {
		v = Q
		goto b
	}
	ah = Q + 1
	ai = ag + -1
	if ai != 0 {
		Q = ah
		R = R + 4
		ag = ai
		goto G
	}
	S = ah
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = S
	p = b + 72 + S<<2
H:
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	if be == 0 {
		v = o
		goto b
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bf != 0 {
		goto I
	}
	v = o + 1
	goto b
y:
	P = 0
	bb = m.G1
	bc = Fn351(m, l3, aa, b+56, P, b+72, l2, x, bb+83556, P)
	a = m.M
	if bc < P {
		goto c
	}
	goto n
j:
	if l2 != 2 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto f
k:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = K
	L = 0
	a6 = m.G1
	a7 = Fn351(m, l3, aa, b+56, L, b+72, l2, x, a6+83556, L)
	a = m.M
	if a7 < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
z:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto k
I:
	bg = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bg == 0 {
		goto B
	}
	bh = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bh == 0 {
		goto C
	}
	aj = o + 4
	if aj != 2 {
		o = aj
		p = p + 16
		goto H
	}
	goto f
o:
	A = 0
	B = aP
	C = aQ
	D = aR
	E = aS
	goto i
p:
	X = 0
	aP = X
	aQ = X
	aR = X
	aS = 218
	goto o
D:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto N
	}
	bk = m.G17
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, am, bl)
	a = m.M
	if bm == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	an = Fn244(m, T)
	a = m.M
	if an == 0 {
		goto p
	}
	j = an
	goto l
E:
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if ao != 0 {
		goto O
	}
	bn = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = ar + 1
P:
	if d != 0 {
		e = z
		f = d
		goto a
	}
	h = z
	goto g
O:
	bo = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if at == 0 {
		goto Q
	}
	bq = m.T0[at].(func(*base.Module, int32, int32) int32)(m, d, as)
	a = m.M
	g = bq
R:
	s = 220
	t = 0
	if g == t {
		goto r
	}
	bs = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	bt = *(*int32)(unsafe.Add(a, uint32(i)+4))
	av = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if av == 0 {
		goto S
	}
	bu = m.T0[av].(func(*base.Module, int32, int32) int32)(m, i, au)
	a = m.M
	k = bu
T:
	if k == 0 {
		U = t
		V = g
		W = s
		goto m
	}
	c = Fn387(m, g, k)
	a = m.M
	if c != 0 {
		goto U
	}
	A = t
	B = 0
	C = g
	D = k
	E = s
	goto i
Q:
	br = m.Env.PyObject_GetAttr(m, d, as)
	a = m.M
	g = br
	goto R
r:
	U = t
	V = 0
	W = s
	goto m
S:
	bv = m.Env.PyObject_GetAttr(m, i, au)
	a = m.M
	k = bv
	goto T
U:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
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
	bw = m.G12
	if c == bw {
		goto u
	}
	bx = m.G11
	if c == bx {
		goto u
	}
	by = m.G5
	if c != by {
		goto V
	}
u:
	bz = m.G12
	aC = base.B2i32(c == bz)
W:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC == 0 {
		goto X
	}
	if 1073741823 < l {
		goto v
	}
	aD = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	bA = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[6])))
	bB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aF == 0 {
		goto Y
	}
	bC = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, d, aE)
	a = m.M
	n = bC
Z:
	if n == 0 {
		goto r
	}
	bE = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[6])))
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aH == 0 {
		goto aa
	}
	bG = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, i, aG)
	a = m.M
	q = bG
ab:
	if q != 0 {
		goto ac
	}
	aI = 0
	A = t
	B = n
	C = aI
	D = aI
	E = s
	goto i
V:
	aA = 0
	aB = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aA <= aB {
		aC = aB
		goto W
	}
	aP = c
	aQ = aA
	aR = 0
	aS = s
	goto o
aa:
	bH = m.Env.PyObject_GetAttr(m, i, aG)
	a = m.M
	q = bH
	goto ab
X:
	if 1073741823 < l {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l + 1
	if l == 1073741823 {
		e = c
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		e = c
		f = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	e = c
	f = d
	goto a
Y:
	bD = m.Env.PyObject_GetAttr(m, d, aE)
	a = m.M
	n = bD
	goto Z
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	bI = m.G11
	bJ = m.G12
	if n == q {
		goto ad
	}
	u = bI
ae:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		e = u
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aN + 1
	e = u
	f = d
	goto a
ad:
	u = bJ
	goto ae
}
func Fn436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, t, P, B, Q, C, R, D, aT, aU, E, S, F int32
	var T, u, aV, aW, aX, G, aY, aZ, U, H, I, V, a0, W, X, J int32
	var i, j, a1, a2, a3, a4, Y, f, c, Z, a5, aa, a6, ab, a7, a8 int32
	var d, ac, a9, ba, bb, bc, ad, ae, af, bd, be, ag, ah, ai, aj, bf int32
	var bg, bh, bi, ak, al, bj, v, bk, bl, bm, am, n, bn, bo, o, K int32
	var an, ao, w, bp, bq, p, ap, aq, k, ar, as, at, au, q, br, bs int32
	var av, aw, ax, ay, az, L, e, g, x, aA, aB, aC, aD, aE, N, aF int32
	var l, aG, aH, h, aI, aJ, aK, aL, r, y, bt, bu, bv, z, aM, aN int32
	var A, aO, aP, aQ, s int32
	var bw int64
	_, _ = aX, bv
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn225(m, aQ+39586, 420, aQ+2828)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+104387, b+32)
	a = m.M
	goto c
B:
	r = i + 2
	goto b
C:
	r = i + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[9])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == Z {
		goto D
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
E:
	ac = 0
	if d != 0 {
		goto F
	}
	e = ac
	g = 422
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aE = m.G1
	Fn225(m, aE+39586, g, aE+2828)
	a = m.M
	N = 0
	if d == N {
		h = N
		goto j
	}
	l = N
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = l
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		h = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = l
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		s = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		s = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = h
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 80 + l2<<2
	V = U
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto J
	}
	r = i + 1
	goto b
y:
	G = 0
	aY = m.G1
	aZ = Fn351(m, l3, P, b+64, G, b+80, l2, t, aY+39641, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aT = m.G1
	aU = Fn351(m, l3, P, b+64, D, b+80, l2, t, aT+39641, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto E
q:
	aF = m.G1
	Fn225(m, aF+39586, 427, aF+2828)
	a = m.M
	l = 0
	goto k
F:
	a9 = m.G12
	if d == a9 {
		goto r
	}
	ba = m.G11
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G12
	ae = base.B2i32(d == bc)
P:
	if ae != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = 0
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		l = ah
		goto k
	}
	e = ag
	g = 424
	goto a
l:
	e = 0
	g = L
	goto a
O:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	L = 423
	goto l
Q:
	bf = m.G12
	if f == bf {
		goto t
	}
	bg = m.G11
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G12
	al = base.B2i32(f == bi)
T:
	if al != 0 {
		goto U
	}
	bj = m.G1
	v = m.Env.PyObject_Repr(m, c)
	a = m.M
	if v != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
S:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		al = ak
		goto T
	}
	L = 425
	goto l
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
W:
	au = 429
	q = Fn415(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[11])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G25
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	n = 427
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[12])))
	o = Fn435(m, b+92, bo)
	a = m.M
	if o == 0 {
		e = ac
		g = n
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	p = Fn236(m, bq, b+68, -2147483647, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if p == 0 {
		e = w
		g = n
		goto a
	}
	k = 0
	Fn273(m, p, k, k, k)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		e = k
		g = n
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		e = k
		g = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	e = k
	g = n
	goto a
Y:
	am = Fn375(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if av != 0 {
		l = av
		goto k
	}
	L = au
	goto l
}
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, a7, b, a8, L, N, ab, O, a9, ba, j, A, bb, bc, bd, B int32
	var ac, c, ad, k, be, P, l, bf, ae, Q, C, bg, bh, bi, af, ag int32
	var ah, R, ai, bj, u, f, g, bk, aj, bl, ak, bm, bn, s, S, bo int32
	var bp, bq, al, am, D, an, ao, ap, aq, ar, as, T, E, br, d, bs int32
	var bt, at, au, t, bu, bv, v, w, av, aw, U, V, ax, ay, F, G int32
	var n, x, o, az, aA, aB, aC, bw, aD, bx, aE, by, bz, aF, aG, aH int32
	var aI, bA, aJ, bB, aK, bC, bD, W, X, aL, aM, Y, aN, aO, Z, aP int32
	var aQ, aR, aS, p, q, r, H, aT, aU, h, i, y, I, aV, aW, J int32
	var aX, aY, aZ, a0, a1, a2, a3, e, K, a4, a5, a6, z int32
	var bE int64
	_, _ = bd, bi
	aa = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	a8 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == aa {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if L < 0 {
		goto a
	}
	if L == 0 {
		goto n
	}
	switch l2 {
	case 0:
		goto o
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 36838
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 104795
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+104387, b)
	a = m.M
a:
	a6 = m.G1
	Fn225(m, a6+36825, 836, a6+2828)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
p:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[14])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if ak == 0 {
		goto z
	}
	bm = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, c, aj)
	a = m.M
	s = bm
A:
	if s != 0 {
		goto B
	}
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	bo = m.G4
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = Fn224(m, k, bp)
	a = m.M
	if bq != 0 {
		goto C
	}
	Fn227(m, k, f, u, g)
	a = m.M
	al = 0
	h = al
	i = al
	y = 843
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aV {
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aW
	if aW != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if J == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
f:
	if h == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
g:
	if i == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	a3 = m.G1
	Fn225(m, a3+36825, y, a3+2828)
	a = m.M
	e = 0
b:
	K = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if K == 0 {
		z = e
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a4 {
		z = e
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = a5
	if a5 != 0 {
		z = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = e
	goto c
D:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ah + 1
E:
	R = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ai {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
F:
	bj = m.Env.PyException_GetTraceback(m, l)
	a = m.M
	u = l
	f = R
	g = bj
	goto p
G:
	if j == 0 {
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ag
	if ag != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
i:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(k)+92))
	P = be
H:
	l = *(*int32)(unsafe.Add(a, uint32(P)))
	if l == 0 {
		goto I
	}
	bf = m.G5
	if l != bf {
		goto D
	}
I:
	ae = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ae != 0 {
		P = ae
		goto H
	}
	Q = 0
	u = Q
	f = Q
	g = Q
	goto p
n:
	if l2 != 1 {
		goto y
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	c = B
	goto i
o:
	O = 0
	a9 = m.G1
	ba = Fn351(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, a9+36838, O)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if ba < O {
		goto G
	}
	if l2 != 0 {
		c = j
		goto i
	}
	if j != 0 {
		c = j
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 36838
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104795
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, A+104387, b+32)
	a = m.M
	goto a
x:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ab + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto o
z:
	bn = m.Env.PyObject_GetAttr(m, c, aj)
	a = m.M
	s = bn
	goto A
C:
	T = m.G1
	Fn225(m, T+36825, 843, T+2828)
	a = m.M
	Fn226(m, k, b+76, b+72, b+68)
	a = m.M
	E = 845
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[15])))
	d = Fn233(m, br)
	a = m.M
	if d != 0 {
		goto L
	}
	p = S
	q = 0
	r = E
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn227(m, k, f, u, g)
	a = m.M
	if H == 0 {
		h = p
		i = q
		y = r
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aT {
		h = p
		i = q
		y = r
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aU
	if aU != 0 {
		h = p
		i = q
		y = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	h = p
	i = q
	y = r
	goto d
B:
	am = *(*int32)(unsafe.Add(a, uint32(k)+92))
	D = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = u
	if D == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		e = s
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		e = s
		goto b
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		e = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	e = s
	goto b
L:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G25
	if bs != bt {
		goto M
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		t = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
	t = c
q:
	bu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bv = m.G22
	if bu == bv {
		goto N
	}
	F = -2147483647
	G = b + 60
	n = d
	x = 0
m:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t
	o = Fn236(m, n, G, F, 0)
	a = m.M
	Fn206(m, x)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if o != 0 {
		goto O
	}
	aR = 0
	aS = E
P:
	p = 0
	q = aR
	r = aS
	goto j
M:
	au = m.Env.PyObject_Str(m, c)
	a = m.M
	if au == 0 {
		p = S
		q = d
		r = E
		goto j
	}
	t = au
	goto q
N:
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < av {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = av + 1
Q:
	aw = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aw + 1
R:
	U = 2
	V = b + 56
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		F = U
		G = V
		n = v
		x = w
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		F = U
		G = V
		n = v
		x = w
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	F = U
	G = V
	n = v
	x = w
	goto m
O:
	bw = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[14])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aE == 0 {
		goto S
	}
	by = m.T0[aE].(func(*base.Module, int32, int32, int32) int32)(m, c, aD, o)
	a = m.M
	aF = by
T:
	aG = 0
	if aF < aG {
		p = o
		q = aG
		r = E
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto t
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	bA = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[14])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if aK == 0 {
		goto U
	}
	bC = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	W = bC
V:
	if W != 0 {
		goto W
	}
	aR = 0
	aS = 846
	goto P
S:
	bz = m.Env.PyObject_SetAttr(m, c, aD, o)
	a = m.M
	aF = bz
	goto T
U:
	bD = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	W = bD
	goto V
W:
	X = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
u:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto v
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = aO
	if aO != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
v:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	Fn227(m, k, f, u, g)
	a = m.M
	e = W
	goto b
}
func Fn502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, D, bb, E, F, V, G, W, H, X, I, Y, J, bc, bd int32
	var Z, be, aa, bf, ab, K, ac, bg, ad, bh, ae, L, af, bi, ag, bj int32
	var ah, N, bk, p, bl, bm, bn, q, ai, aj, g, r, ak, al, s, am int32
	var an, ao, t, ap, O, P, Q, R, aq, bo, ar, bp, as, S, bq, at int32
	var br, au, T, bs, av, bt, aw, h, i, j, ax, u, U, ay, bu, az int32
	var aA, c, bv, k, bw, aB, aC, aD, bx, by, bz, v, aE, aF, w, aG int32
	var aH, x, aI, aJ, aK, bA, aL, aM, aN, aO, d, aP, aQ, aR, aS, bB int32
	var l, bC, bD, bE, bF, bG, y, aT, aU, n, aV, aW, aX, aY, aZ, a0 int32
	var e, z, a1, a2, A, a3, a4, B, a5, a6, C, a7, a8, o int32
	var a9, bH, bI, f int64
	_, _, _, _ = bn, bv, bw, bz
	ba = m.G0
	b = ba - 112
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	D = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 41617
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = k + 4536
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto B
	}
	aC = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto D
	}
	aD = k + 21106
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, k+104387, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aK = m.G1
	Fn225(m, aK+41604, 1081, aK+2828)
	a = m.M
	o = 0
c:
	m.G0 = b + 112
	return o
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		o = e
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		o = e
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	e = a0
	goto a
l:
	aV = m.G1
	Fn225(m, aV+41604, 1081, aV+2828)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		e = 0
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	aY = 0
	if aX != 0 {
		e = aY
		goto a
	}
	aZ = n
	a0 = aY
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = i
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aS + 1
I:
	bB = m.G2
	l = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25])))
	y = Fn363(m, bC, bB+23, bD, d, bE, bF, bG)
	a = m.M
	if y == 0 {
		n = d
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		aZ = d
		a0 = y
		goto r
	}
	e = y
	goto a
t:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aL = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		n = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	n = aO
	goto l
d:
	ax = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[20])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 56 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[20]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+783188+aA<<2)+3788))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(c))) = f
	bv = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto s
m:
	g = 0
	switch l2 + -1 {
	case 0:
		O = g
		P = g
		Q = g
		goto u
	case 1:
		an = g
		ao = g
		goto v
	case 2:
		al = g
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	J = 0
	bc = m.G1
	bd = Fn351(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+41617, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto N
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bi = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G11
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		h = L
		i = K
		j = N
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		h = L
		i = K
		j = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 41617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+104387, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto V
	}
	bo = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G12
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < at {
		goto Y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		h = T
		i = S
		j = Q
		goto d
	}
	bs = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	h = T
	i = S
	j = aw
	goto d
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	O = ao
	P = t
	Q = an
	goto u
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	an = al
	ao = s
	goto v
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	al = r
	goto w
z:
	aB = k + 5039
	goto A
B:
	aC = 1
	goto C
D:
	aD = k + 104795
	goto E
}
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, S, aS, t, T, F, U, G, V, H, aT, aU, I, W, J int32
	var X, u, aV, aW, aX, K, aY, aZ, Y, L, N, Z, a0, aa, ab, O int32
	var i, j, a1, a2, a3, a4, ac, P, c, ad, a5, ae, a6, af, a7, a8 int32
	var d, v, a9, ba, bb, bc, ag, ah, bd, w, be, bf, bg, ai, l, bh int32
	var bi, n, Q, aj, ak, x, bj, bk, o, al, am, k, an, ao, bl, bm int32
	var bn, ap, aq, bo, bp, ar, as, at, au, y, av, bq, br, aw, ax, ay int32
	var e, f, z, az, aA, aB, R, aC, aD, p, q, aE, aF, g, h, aG int32
	var aH, A, aI, aJ, B, aK, aL, r, C, bs, bt, bu, D, aM, aN, E int32
	var aO, aP, aQ, s int32
	var bv int64
	_, _ = aX, bu
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	S = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto l
	}
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 35621
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+104387, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aQ = m.G1
	Fn225(m, aQ+35608, 1395, aQ+2828)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 35621
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+104387, b+32)
	a = m.M
	goto c
z:
	r = i + 2
	goto b
A:
	r = i + 3
	goto b
f:
	P = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	a5 = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[28])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if af == ad {
		goto B
	}
	a7 = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	d = a7
C:
	v = 0
	if d != 0 {
		goto D
	}
	e = v
	f = 1399
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
h:
	aB = m.G1
	Fn225(m, aB+35608, f, aB+2828)
	a = m.M
	R = 0
	if d == R {
		g = R
		h = e
		goto i
	}
	p = R
	q = e
n:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		g = p
		h = q
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		g = p
		h = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = p
	h = q
i:
	if h == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		s = g
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aK {
		s = g
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aL
	if aL != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = g
	goto e
o:
	Y = (2 - l2) & 3
	if Y == 0 {
		O = l2
		goto E
	}
	L = l2
	N = b + 56 + l2<<2
	Z = Y
F:
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if a0 == 0 {
		r = L
		goto b
	}
	aa = L + 1
	ab = Z + -1
	if ab != 0 {
		L = aa
		N = N + 4
		Z = ab
		goto F
	}
	O = aa
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = O
	j = b + 56 + O<<2
G:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto H
	}
	r = i + 1
	goto b
w:
	K = 0
	aY = m.G1
	aZ = Fn351(m, l3, T, b+64, K, b+56, l2, t, aY+35621, K)
	a = m.M
	if aZ < K {
		goto c
	}
	goto o
l:
	if l2 != 2 {
		goto y
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = 0
	aT = m.G1
	aU = Fn351(m, l3, T, b+64, H, b+56, l2, t, aT+35621, H)
	a = m.M
	if aU < H {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto m
H:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	ac = i + 4
	if ac != 2 {
		i = ac
		j = j + 16
		goto G
	}
	goto f
B:
	a8 = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	d = a8
	goto C
p:
	aC = m.G1
	Fn225(m, aC+35608, 1401, aC+2828)
	a = m.M
	aD = 0
	p = aD
	q = aD
	goto n
D:
	a9 = m.G12
	if d == a9 {
		goto q
	}
	ba = m.G11
	if d == ba {
		goto q
	}
	bb = m.G5
	if d != bb {
		goto M
	}
q:
	bc = m.G12
	ah = base.B2i32(d == bc)
N:
	if ah != 0 {
		goto O
	}
	bd = m.G1
	w = m.Env.PyObject_Repr(m, c)
	a = m.M
	if w != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	goto p
M:
	ag = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ag {
		ah = ag
		goto N
	}
	e = 0
	f = 1400
	goto a
O:
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[29])))
	bn = m.Env.PyObject_HasAttrWithError(m, P, bm)
	a = m.M
	switch bn + 1 {
	case 0:
		e = v
		f = 1402
		goto a
	case 1:
		goto Q
	default:
	}
	ap = m.Env.PyNumber_TrueDivide(m, P, d)
	a = m.M
	if ap != 0 {
		y = ap
		goto r
	}
	e = v
	f = 1403
	goto a
P:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[11])))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bg = m.G25
	if bf != bg {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
S:
	l = 1401
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[30])))
	n = Fn435(m, b+76, bi)
	a = m.M
	if n == 0 {
		e = v
		f = l
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
s:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bj = m.G26
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	o = Fn236(m, bk, b+68, -2147483647, x)
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	if o == 0 {
		e = x
		f = l
		goto a
	}
	k = 0
	Fn273(m, o, k, k, k)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		e = k
		f = l
		goto a
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ao
	if ao != 0 {
		e = k
		f = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	f = l
	goto a
R:
	ai = Fn375(m, w, be)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ai
	if ai == 0 {
		goto p
	}
	goto S
r:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = av + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = y
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if aw == 0 {
		goto U
	}
	p = aw
	q = y
	goto n
Q:
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ar = 0
	as = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483645), ar)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if as != 0 {
		y = as
		goto r
	}
	e = ar
	f = 1405
	goto a
U:
	e = y
	f = 1406
	goto a
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, O, aS, t, P, B, Q, C, R, D, aT, aU, E, S, F int32
	var T, u, aV, aW, aX, G, aY, aZ, U, H, I, V, a0, W, X, J int32
	var i, j, a1, a2, a3, a4, Y, f, c, Z, a5, aa, a6, ab, a7, a8 int32
	var d, ac, a9, ba, bb, bc, ad, ae, af, bd, be, ag, ah, ai, aj, bf int32
	var bg, bh, bi, ak, al, bj, v, bk, bl, bm, am, l, bn, bo, n, K int32
	var an, ao, w, bp, bq, o, ap, aq, p, ar, as, at, au, q, br, bs int32
	var av, aw, ax, ay, az, L, e, g, x, aA, aB, aC, aD, aE, N, aF int32
	var k, aG, aH, h, aI, aJ, aK, aL, r, y, bt, bu, bv, z, aM, aN int32
	var A, aO, aP, aQ, s int32
	var bw int64
	_, _ = aX, bv
	aR = m.G0
	b = aR - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto n
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 39641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aV = m.G13
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aQ = m.G1
	Fn702(m, aQ+39613, 161, aQ+1578)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39641
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+104387, b+32)
	a = m.M
	goto c
B:
	r = i + 2
	goto b
C:
	r = i + 3
	goto b
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = Z
	a5 = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[34])))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(a6)+72))
	if ab == Z {
		goto D
	}
	a7 = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, c, aa)
	a = m.M
	d = a7
E:
	ac = 0
	if d != 0 {
		goto F
	}
	e = ac
	g = 163
a:
	x = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if x == 0 {
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aA {
		goto h
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aB
	if aB != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	if e == 0 {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	aE = m.G1
	Fn702(m, aE+39613, g, aE+1578)
	a = m.M
	N = 0
	if d == N {
		h = N
		goto j
	}
	k = N
k:
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aG {
		h = k
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		h = k
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = k
j:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if f == 0 {
		s = h
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		s = h
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = h
	goto e
p:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 80 + l2<<2
	V = U
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a0 == 0 {
		r = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 80 + J<<2
I:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		r = i
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto J
	}
	r = i + 1
	goto b
y:
	G = 0
	aY = m.G1
	aZ = Fn785(m, l3, P, b+64, G, b+80, l2, t, aY+39641, G)
	a = m.M
	if aZ < G {
		goto c
	}
	goto p
m:
	if l2 != 2 {
		goto A
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto f
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	D = 0
	aT = m.G1
	aU = Fn785(m, l3, P, b+64, D, b+80, l2, t, aT+39641, D)
	a = m.M
	if aU < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto p
z:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	goto n
J:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	a8 = m.Env.PyObject_GetAttr(m, c, aa)
	a = m.M
	d = a8
	goto E
q:
	aF = m.G1
	Fn702(m, aF+39613, 168, aF+1578)
	a = m.M
	k = 0
	goto k
F:
	a9 = m.G12
	if d == a9 {
		goto r
	}
	ba = m.G11
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G12
	ae = base.B2i32(d == bc)
P:
	if ae != 0 {
		goto Q
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	ag = 0
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483646), ag)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if ah != 0 {
		k = ah
		goto k
	}
	e = ag
	g = 165
	goto a
l:
	e = 0
	g = L
	goto a
O:
	ad = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= ad {
		ae = ad
		goto P
	}
	L = 164
	goto l
Q:
	bf = m.G12
	if f == bf {
		goto t
	}
	bg = m.G11
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G12
	al = base.B2i32(f == bi)
T:
	if al != 0 {
		goto U
	}
	bj = m.G1
	v = m.Env.PyObject_Repr(m, c)
	a = m.M
	if v != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto q
S:
	ak = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= ak {
		al = ak
		goto T
	}
	L = 166
	goto l
U:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
W:
	au = 170
	q = Fn812(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[36])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G25
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	l = 168
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[37])))
	n = Fn831(m, b+92, bo)
	a = m.M
	if n == 0 {
		e = ac
		g = l
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+92))
	an = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < an {
		goto u
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = ao
	if ao != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
u:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	bp = m.G26
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = Fn701(m, bq, b+68, -2147483647, w)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
v:
	if o == 0 {
		e = w
		g = l
		goto a
	}
	p = 0
	Fn735(m, o, p, p)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ar {
		e = p
		g = l
		goto a
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = as
	if as != 0 {
		e = p
		g = l
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = p
	g = l
	goto a
Y:
	am = Fn829(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	av = m.Env.PyObject_VectorcallMethod(m, bs, b+64, int32(-2147483646), int32(0))
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto w
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ay {
		goto x
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = az
	if az != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if av != 0 {
		k = av
		goto k
	}
	L = au
	goto l
}
func Fn853(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, b, D, bb, E, F, V, G, W, H, X, I, Y, J, bc, bd int32
	var Z, be, aa, bf, ab, K, ac, bg, ad, bh, ae, L, af, bi, ag, bj int32
	var ah, N, bk, p, bl, bm, bn, q, ai, aj, f, r, ak, al, s, am int32
	var an, ao, t, ap, O, P, Q, R, aq, bo, ar, bp, as, S, bq, at int32
	var br, au, T, bs, av, bt, aw, g, h, i, ax, u, U, ay, bu, az int32
	var aA, c, bv, j, bw, aB, aC, aD, bx, by, bz, v, aE, aF, w, aG int32
	var aH, x, aI, aJ, aK, bA, aL, aM, aN, aO, d, aP, aQ, aR, aS, bB int32
	var l, bC, bD, bE, bF, bG, y, aT, aU, n, aV, aW, aX, aY, aZ, a0 int32
	var e, z, a1, a2, A, a3, a4, B, a5, a6, C, a7, a8, o int32
	var a9, bH, bI, k int64
	_, _, _, _ = bn, bv, bw, bz
	ba = m.G0
	b = ba - 112
	m.G0 = b
	a9 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a9
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a9
	D = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bI
	if l3 == 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto e
	}
	if E == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 41617
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 4536
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aB
	if l2 < 1 {
		goto B
	}
	aC = 4
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if l2 < 1 {
		goto D
	}
	aD = j + 21106
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, j+104387, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aK = m.G1
	Fn702(m, aK+41571, 343, aK+1578)
	a = m.M
	o = 0
c:
	m.G0 = b + 112
	return o
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		goto j
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		goto k
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		o = e
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a7 {
		o = e
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a8
	if a8 != 0 {
		o = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	o = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	e = a0
	goto a
l:
	aV = m.G1
	Fn702(m, aV+41571, 343, aV+1578)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		e = 0
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	aY = 0
	if aX != 0 {
		e = aY
		goto a
	}
	aZ = n
	a0 = aY
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = h
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
I:
	bB = m.G2
	l = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[45])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[47])))
	y = Fn808(m, bC, bB+291, bD, d, bE, bF, bG)
	a = m.M
	if y == 0 {
		n = d
		goto l
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		e = y
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU == 0 {
		aZ = d
		a0 = y
		goto r
	}
	e = y
	goto a
t:
	bA = *(*int32)(unsafe.Add(a, uint32(u)+152))
	aL = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, u, 0)
	a = m.M
	if aL != 0 {
		d = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		n = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	n = aO
	goto l
d:
	ax = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[41])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[42])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 52 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[42]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+787972+aA<<2)+1540))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	k = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(c))) = k
	bv = m.Env.PyObject_Init(m, c, u)
	a = m.M
	m.Env.PyObject_GC_Track(m, c)
	a = m.M
	d = c
	goto s
m:
	f = 0
	switch l2 + -1 {
	case 0:
		O = f
		P = f
		Q = f
		goto u
	case 1:
		an = f
		ao = f
		goto v
	case 2:
		al = f
		goto w
	case 3:
		goto J
	default:
		goto y
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if q == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto b
n:
	J = 0
	bc = m.G1
	bd = Fn785(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+41617, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G12
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G12
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bg = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ad {
		goto N
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ad + 1
N:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bi = m.G11
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G11
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bk != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 41617
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+104387, b+32)
	a = m.M
	goto e
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto n
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto o
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto p
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto q
u:
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if P != 0 {
		S = P
		goto V
	}
	bo = m.G12
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G12
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	bq = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < at {
		goto Y
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = at + 1
Y:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		g = T
		h = S
		i = Q
		goto d
	}
	bs = m.G11
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G11
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	g = T
	h = S
	i = aw
	goto d
v:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	O = ao
	P = t
	Q = an
	goto u
w:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = s
	an = al
	ao = s
	goto v
J:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = r
	al = r
	goto w
z:
	aB = j + 5039
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 104795
	goto E
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, aX, b, aY, D, E, P, aZ, a0, i, s, a1, a2, a3, t, Q int32
	var c, R, S, a4, a5, e, T, U, V, a6, F, a7, o, W, u, a8 int32
	var a9, ba, X, Y, Z, bb, bc, bd, aa, f, ab, ac, ad, be, bf, bg int32
	var bh, bi, bj, bk, l, ae, af, ag, ah, ai, G, aj, ak, bl, H, bm int32
	var p, al, am, bn, bo, bp, an, g, ao, ap, aq, bq, br, bs, bt, bu int32
	var bv, bw, n, ar, as, at, au, av, I, aw, bx, by, ax, ay, az, v int32
	var w, aA, aB, x, J, d, bz, bA, aC, y, aD, bB, bC, bD, bE, z int32
	var aE, aF, aG, aH, aI, A, B, aJ, aK, aL, aM, q, aN, aO, K, L int32
	var N, aP, j, k, aQ, aR, aS, aT, h, C, aU, aV, aW, r int32
	var bF int64
	_, _, _, _ = a3, ba, bi, bu
	O = 0
	aX = m.G0
	b = aX - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = O
	aY = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bF
	if l3 == O {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 5549
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 104795
	a8 = m.G13
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+104387, b+32)
	a = m.M
a:
	aW = m.G1
	Fn886(m, aW+5531, 1402, aW+2447)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		r = h
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		r = h
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	r = h
	goto e
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto o
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	if j == 0 {
		h = k
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aS {
		h = k
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aT
	if aT != 0 {
		h = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	h = k
	goto b
h:
	aP = m.G1
	Fn886(m, aP+5531, N, aP+2447)
	a = m.M
	j = L
	k = 0
	goto f
i:
	L = 0
	N = K
	goto h
p:
	K = 1404
	goto i
c:
	aN = m.G1
	Fn886(m, aN+5531, q, aN+2447)
	a = m.M
	aO = 0
	j = aO
	k = aO
	goto f
q:
	m.Env.X_Py_Dealloc(m, aL)
	a = m.M
	q = aM
	goto c
r:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aJ {
		q = B
		goto c
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aK
	if aK != 0 {
		q = B
		goto c
	}
	aL = A
	aM = B
	goto q
s:
	A = f
	B = 1404
	goto r
d:
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bA = m.G37
	if bz != bA {
		goto F
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aC <= y {
		goto t
	}
	if y <= aC>>1 {
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aD + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + 1
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bB+y<<2))) = d
g:
	aG = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 1073741823 < aH {
		j = d
		k = aG
		goto f
	}
	aI = m.G5
	*(*int32)(unsafe.Add(a, uint32(aI))) = aH + 1
	j = d
	k = aI
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	d = x
	goto d
u:
	K = 1406
	goto i
v:
	aA = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aA {
		q = w
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aB
	if aB != 0 {
		q = w
		goto c
	}
	aL = v
	aM = w
	goto q
w:
	v = g
	w = 1406
	goto v
H:
	az = m.G1
	Fn886(m, az+5531, 1403, az+2447)
	a = m.M
	h = 0
	goto b
k:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+56))
	if ac == 0 {
		goto I
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad != 0 {
		goto J
	}
I:
	be = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = m.G1
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, bf+52717, b)
	a = m.M
	goto s
K:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto L
	}
	bb = m.G17
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Z, bc)
	a = m.M
	if bd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn899(m, F)
	a = m.M
	if aa == 0 {
		goto p
	}
	f = aa
	goto k
M:
	if i == 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = Y
	if Y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
N:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = S
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	e = m.Env.PyObject_VectorcallMethod(m, a5, b+88, int32(-2147483647), S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		goto x
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if e == 0 {
		goto H
	}
	V = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[51])))
	a7 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, a6, F, a7)
	a = m.M
	if o == 0 {
		goto K
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		f = o
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = W + 1
	f = o
	goto k
m:
	if l2 != 1 {
		goto E
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = t
	c = t
	goto l
n:
	aZ = m.G1
	a0 = Fn978(m, l3, l1+l2<<2, b+88, b+84, l2, D, aZ+5549)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if a0 < 0 {
		goto M
	}
	if l2 != 0 {
		c = i
		goto l
	}
	if i != 0 {
		c = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 5549
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 104795
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+104387, b+64)
	a = m.M
	goto a
D:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	goto n
J:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[52])))
	l = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, bk)
	a = m.M
	if l == 0 {
		goto s
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto y
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = af
	if af != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	ag = Fn1038(m, e, l)
	a = m.M
	if !(0 <= ag) {
		v = l
		w = 1404
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ah {
		goto z
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ai
	if ai != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if ag == 0 {
		goto Q
	}
	G = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741824 <= aj {
		d = G
		goto d
	}
	x = G
	J = aj
	goto j
Q:
	ak = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[50])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[53])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if p == 0 {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		g = p
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = al + 1
	g = p
A:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+56))
	if ap == 0 {
		goto S
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	if aq != 0 {
		goto T
	}
S:
	bq = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bq
	br = m.G1
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+52717, b+16)
	a = m.M
	goto w
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto U
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	an = Fn899(m, H)
	a = m.M
	if an == 0 {
		goto u
	}
	g = an
	goto A
T:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[52])))
	n = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, g, bw)
	a = m.M
	if n == 0 {
		goto w
	}
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto B
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	at = Fn1038(m, e, n)
	a = m.M
	if !(0 <= at) {
		A = n
		B = 1406
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto C
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
C:
	if at == 0 {
		goto V
	}
	I = m.G12
	aw = *(*int32)(unsafe.Add(a, uint32(I)))
	if aw < 1073741824 {
		x = I
		J = aw
		goto j
	}
	d = I
	goto d
V:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = m.G24
	if bx != by {
		goto W
	}
	ax = *(*int32)(unsafe.Add(a, uint32(e)))
	if ax < 1073741824 {
		x = e
		J = ax
		goto j
	}
	d = e
	goto d
W:
	ay = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ay != 0 {
		d = ay
		goto d
	}
	K = 1409
	goto i
F:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	z = m.Env.PyObject_VectorcallMethod(m, bE, b+88, int32(-2147483646), int32(0))
	a = m.M
	if z != 0 {
		goto X
	}
	L = d
	N = 1410
	goto h
t:
	bC = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bC {
		goto g
	}
	L = d
	N = 1410
	goto h
X:
	aE = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto g
}
func Fn1162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bf, b, bg, O, P, Z, bh, bi, k, C, bj, bk, bl, D, aa int32
	var c, bm, ab, bn, ac, bo, E, bp, bq, br, ad, ae, bs, e, af, ag int32
	var bt, bu, ah, bv, ai, bw, bx, by, bz, d, aj, ak, u, al, am, bA int32
	var an, bB, ao, bC, bD, f, Q, bE, bF, ap, bG, aq, bH, bI, bJ, bK int32
	var g, ar, as, at, au, R, av, aw, bL, ax, bM, ay, bN, bO, h, v int32
	var az, i, aA, bP, bQ, aB, aC, l, n, aD, aE, aF, aG, aH, bR, aI int32
	var bS, bT, S, aJ, bU, bV, bW, bX, T, aK, j, aL, aM, aN, aO, bY int32
	var bZ, aP, F, aQ, b0, aR, b1, b2, b3, U, G, aS, aT, aU, aV, aW int32
	var aX, aY, H, aZ, V, W, X, a0, a1, a2, a3, a4, w, x, r, s int32
	var y, z, t, A, a5, I, J, K, L, a6, a7, o, p, q, a8, a9 int32
	var ba, bb, N, bc, bd, be, B int32
	var b4 int64
	_, _ = bl, br
	Y = 0
	bf = m.G0
	b = bf - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Y
	bg = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b4
	if l3 == Y {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 41731
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104795
	bp = m.G13
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+104387, b)
	a = m.M
a:
	be = m.G1
	Fn886(m, be+41713, 1649, be+2447)
	a = m.M
	B = 0
b:
	m.G0 = b + 64
	return B
l:
	af = 0
	if e != 0 {
		goto B
	}
	ag = 0
	aj = ag
	ak = ag
C:
	u = 0
	w = u
	x = aj
	r = u
	s = u
	y = u
	z = 1650
	t = ak
	A = u
c:
	Fn871(m, x)
	a = m.M
	Fn871(m, w)
	a = m.M
	Fn871(m, y)
	a = m.M
	Fn871(m, A)
	a = m.M
	a5 = m.G1
	Fn886(m, a5+41713, z, a5+2447)
	a = m.M
	if s == 0 {
		o = r
		p = af
		q = t
		goto e
	}
	I = r
	J = s
	K = af
	L = t
D:
	a6 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a6 {
		o = I
		p = K
		q = L
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a7
	if a7 != 0 {
		o = I
		p = K
		q = L
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	o = I
	p = K
	q = L
e:
	if o == 0 {
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	if q == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if N == 0 {
		B = p
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bc {
		B = p
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bd
	if bd != 0 {
		B = p
		goto b
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	B = p
	goto b
E:
	bs = m.Env.PyObject_GetAttr(m, c, ab)
	a = m.M
	e = bs
	goto l
F:
	if k == 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto a
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
h:
	bm = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[55])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ac == 0 {
		goto E
	}
	bo = m.T0[ac].(func(*base.Module, int32, int32) int32)(m, c, ab)
	a = m.M
	e = bo
	goto l
j:
	if l2 != 1 {
		goto A
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	c = D
	goto h
k:
	bh = m.G1
	bi = Fn978(m, l3, l1+l2<<2, b+56, b+52, l2, O, bh+41731)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bi < 0 {
		goto F
	}
	if l2 != 0 {
		c = k
		goto h
	}
	if k != 0 {
		c = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 41731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104795
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+104387, b+32)
	a = m.M
	goto a
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	goto k
I:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto m
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = am
	if am != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	bA = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[55])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if ao == 0 {
		goto J
	}
	bC = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, c, an)
	a = m.M
	f = bC
K:
	if f != 0 {
		goto L
	}
	Q = 0
	as = Q
	at = Q
	au = Q
M:
	R = 0
	w = as
	x = at
	r = R
	s = d
	y = R
	z = 1651
	t = au
	A = R
	goto c
B:
	bt = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bu = m.G37
	if bt != bu {
		goto N
	}
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if ah <= bv>>1 {
		goto O
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ai
	bw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(bw+ai<<2)))
	d = bx
n:
	if d != 0 {
		goto I
	}
	aj = e
	ak = 0
	goto C
N:
	bz = Fn1099(m, e)
	a = m.M
	d = bz
	goto n
O:
	by = Fn1098(m, e)
	a = m.M
	d = by
	goto n
J:
	bD = m.Env.PyObject_GetAttr(m, c, an)
	a = m.M
	f = bD
	goto K
P:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto o
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	bL = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[56])))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if ay == 0 {
		goto Q
	}
	bN = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, g, ax)
	a = m.M
	h = bN
R:
	v = 1652
	if h != 0 {
		goto S
	}
	az = 0
	V = az
	W = v
	X = az
p:
	a0 = 0
	a1 = V
	a2 = W
	a3 = X
T:
	a4 = 0
	w = a0
	x = a1
	r = g
	s = d
	y = a4
	z = a2
	t = a3
	A = a4
	goto c
L:
	bE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bF = m.G37
	if bE != bF {
		goto U
	}
	ap = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ap <= bG>>1 {
		goto V
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aq
	bH = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(bH+aq<<2)))
	g = bI
q:
	if g != 0 {
		goto P
	}
	ar = 0
	as = f
	at = ar
	au = ar
	goto M
U:
	bK = Fn1099(m, f)
	a = m.M
	g = bK
	goto q
V:
	bJ = Fn1098(m, f)
	a = m.M
	g = bJ
	goto q
Q:
	bO = m.Env.PyObject_GetAttr(m, g, ax)
	a = m.M
	h = bO
	goto R
S:
	i = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if i == 0 {
		V = h
		W = v
		X = 0
		goto p
	}
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aA + 1
W:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = g
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bQ = m.G32
	if bP != bQ {
		goto X
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		l = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aB + 1
	l = d
r:
	n = m.Env.PyNumber_Add(m, i, l)
	a = m.M
	if n != 0 {
		goto Y
	}
	aD = 0
	w = i
	x = h
	r = g
	s = d
	y = l
	z = v
	t = aD
	A = aD
	goto c
X:
	aC = m.Env.PySequence_Tuple(m, d)
	a = m.M
	if aC != 0 {
		l = aC
		goto r
	}
	a0 = i
	a1 = h
	a2 = v
	a3 = 0
	goto T
Y:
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
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	bR = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bR)+64))
	if aI == 0 {
		goto Z
	}
	bS = m.G1
	bT = m.Env.Py_EnterRecursiveCall(m, bS+8445)
	a = m.M
	if bT == 0 {
		goto aa
	}
	H = 0
i:
	aZ = 0
	w = aZ
	x = h
	r = g
	s = d
	y = aZ
	z = v
	t = H
	A = n
	goto c
u:
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
v:
	aN = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aN {
		goto w
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aO
	if aO != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = m.G37
	if bY != bZ {
		goto ab
	}
	aP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if aP <= F {
		goto x
	}
	if F <= aP>>1 {
		goto x
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = F + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b0+F<<2))) = j
d:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		aX = aU
		goto ad
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	aX = aW
ad:
	I = g
	J = d
	K = aX
	L = j
	goto D
Z:
	T = 0
	aK = m.Env.PyObject_Call(m, h, n, T)
	a = m.M
	if aK == T {
		H = T
		goto i
	}
	j = aK
	goto u
aa:
	S = 0
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, h, n, S)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		j = aJ
		goto u
	}
	bU = m.Env.PyErr_Occurred(m)
	a = m.M
	if bU != 0 {
		H = S
		goto i
	}
	bV = m.G1
	bW = m.G18
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+40250)
	a = m.M
	H = S
	goto i
y:
	V = aY
	W = 1653
	X = j
	goto p
ab:
	b2 = m.G1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	U = 0
	G = m.Env.PyObject_VectorcallMethod(m, b3, b+56, int32(-2147483646), U)
	a = m.M
	if G == U {
		aY = U
		goto y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto d
x:
	aR = 0
	b1 = m.Env.PyList_Append(m, c, j)
	a = m.M
	if aR <= b1 {
		goto d
	}
	aY = aR
	goto y
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aX, b, O, aY, u, P, D, Q, E, R, aZ, a0, F, S, G, T int32
	var v, a1, a2, a3, a4, a5, U, H, I, V, a6, W, X, J, i, j int32
	var a7, a8, a9, ba, Y, bb, Z, aa, d, bc, ab, bd, be, ac, K, f int32
	var bf, bg, bh, ad, ae, af, w, L, bi, bj, bk, ag, ah, bl, bm, c int32
	var ai, aj, k, ak, bn, al, bo, am, bp, bq, g, an, br, x, bs, bt int32
	var bu, ao, l, ap, aq, bv, bw, p, ar, as, bx, by, y, at, au, av int32
	var aw, ax, ay, az, aA, aB, aC, aD, n, o, aE, N, aF, aG, aH, aI int32
	var aJ, aK, aL, e, aM, aN, q, r, aO, aP, h, z, aQ, aR, s, A int32
	var bz, bA, bB, B, aS, aT, C, aU, aV, aW, t int32
	var bC int64
	_, _ = a3, bB
	aX = m.G0
	b = aX - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	O = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[57])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bC = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bC
	if l3 == 0 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto k
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	a1 = m.G13
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+104387, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aW = m.G1
	Fn1960(m, aW+76129, 23, aW+2131)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bz = m.G13
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+104387, b+32)
	a = m.M
	goto c
B:
	s = i + 2
	goto b
C:
	s = i + 3
	goto b
f:
	bb = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[59])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bc)+76))
	if ab == 0 {
		goto D
	}
	bd = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, aa)
	a = m.M
	ac = bd
E:
	K = 0
	if K <= ac {
		goto F
	}
	e = 24
a:
	aM = m.G1
	Fn1960(m, aM+76129, e, aM+2131)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aN == 0 {
		h = K
		goto h
	}
	q = K
	r = aN
m:
	aO = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aO {
		h = q
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aP
	if aP != 0 {
		h = q
		goto h
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	h = q
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		t = h
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		t = h
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		t = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	t = h
	goto e
n:
	U = (2 - l2) & 3
	if U == 0 {
		J = l2
		goto G
	}
	H = l2
	I = b + 56 + l2<<2
	V = U
H:
	a6 = *(*int32)(unsafe.Add(a, uint32(I)))
	if a6 == 0 {
		s = H
		goto b
	}
	W = H + 1
	X = V + -1
	if X != 0 {
		H = W
		I = I + 4
		V = X
		goto H
	}
	J = W
G:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = J
	j = b + 56 + J<<2
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a7 == 0 {
		s = i
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a8 != 0 {
		goto J
	}
	s = i + 1
	goto b
y:
	a4 = m.G1
	a5 = Fn2001(m, l3, P, b+64, b+56, l2, u, a4+77019)
	a = m.M
	if a5 < 0 {
		goto c
	}
	goto n
k:
	if l2 != 2 {
		goto A
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto f
l:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
	aZ = m.G1
	a0 = Fn2001(m, l3, P, b+64, b+56, l2, u, aZ+77019)
	a = m.M
	if a0 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto n
z:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto l
J:
	a9 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a9 == 0 {
		goto B
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if ba == 0 {
		goto C
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto I
	}
	goto f
D:
	be = m.Env.PyObject_SetAttr(m, d, Z, aa)
	a = m.M
	ac = be
	goto E
F:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		bf = m.G1
		bg = m.G6
		bh = *(*int32)(unsafe.Add(a, uint32(bg)))
		m.Env.PyErr_SetString(m, bh, bf+40175)
		a = m.M
		e = 25
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = b + 68
	af = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[60])))
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[61])))
	if L != bi {
		goto P
	}
	ag = 24
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(w+ag)))
	if ah == 0 {
		goto o
	}
	bl = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, ae, -2147483646, 0)
	a = m.M
	c = bl
R:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto p
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	k = 25
	if c == 0 {
		e = k
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ak + 1
S:
	bn = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[59])))
	bo = *(*int32)(unsafe.Add(a, uint32(d)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if am == 0 {
		goto T
	}
	bp = m.T0[am].(func(*base.Module, int32, int32) int32)(m, d, al)
	a = m.M
	g = bp
U:
	an = 0
	if g != 0 {
		goto V
	}
	n = 0
	o = an
q:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto i
	}
	N = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		aG = N
		goto W
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF
W:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if n == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	if o == 0 {
		e = k
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		e = k
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		e = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	e = k
	goto a
o:
	bm = m.Env.PyObject_VectorcallDict(m, w, ae, int32(-2147483646), int32(0))
	a = m.M
	c = bm
	goto R
P:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bj&8 == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ag = bk
	goto Q
T:
	bq = m.Env.PyObject_GetAttr(m, d, al)
	a = m.M
	g = bq
	goto U
V:
	br = m.G1
	x = m.Env.PyObject_Repr(m, g)
	a = m.M
	if x == 0 {
		goto r
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[62])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = m.G25
	if bt == bu {
		l = x
		goto X
	}
	ao = Fn2002(m, x, bs)
	a = m.M
	if ao == 0 {
		goto r
	}
	l = ao
X:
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
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[63])))
	p = m.Env.PyUnicode_Concat(m, bw, l)
	a = m.M
	if p == 0 {
		n = l
		o = an
		goto q
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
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
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	if y == 0 {
		e = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		q = aB
		r = d
		goto m
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	q = aD
	r = d
	goto m
r:
	n = 0
	o = g
	goto q
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, aY, b, aZ, x, N, C, O, a0, a1, a2, a3, a4, y, a5, a6 int32
	var a7, D, P, Q, a8, E, a9, r, R, z, ba, bb, bc, S, bd, be int32
	var bf, T, e, bg, U, bh, V, bi, bj, c, W, X, Y, bk, F, bl int32
	var s, Z, aa, bm, bn, bo, ab, f, bp, ac, bq, ad, br, bs, g, ae int32
	var af, ag, bt, bu, G, H, ah, ai, aj, ak, t, al, n, am, bv, h int32
	var an, ao, ap, aq, bw, bx, I, J, ar, as, at, au, i, av, d, aw int32
	var K, by, bz, k, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int32
	var o, l, aJ, aK, aL, aM, aN, u, p, q, aO, aP, aQ, aR, j, aS int32
	var v, A, aT, aU, B, aV, aW, aX, w int32
	var bA int64
	_, _ = a7, bc
	L = 0
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	aZ = m.G1
	bA = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bA
	if l3 == L {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto i
	}
	N = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 68315
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 104795
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+104387, b)
	a = m.M
b:
	aX = m.G1
	Fn2460(m, aX+68264, 1836, aX+2690)
	a = m.M
	w = 0
c:
	m.G0 = b + 80
	return w
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		w = v
		goto c
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		w = v
		goto c
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		w = v
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	w = v
	goto c
a:
	aS = m.G1
	Fn2460(m, aS+68264, j, aS+2690)
	a = m.M
	v = 0
	goto k
e:
	bg = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[68])))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if V == 0 {
		goto C
	}
	bi = m.T0[V].(func(*base.Module, int32, int32) int32)(m, e, U)
	a = m.M
	c = bi
D:
	if c != 0 {
		goto E
	}
	o = 0
	l = e
d:
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	aL = 1837
	if o == 0 {
		j = aL
		goto a
	}
	aM = o
	aN = aL
F:
	u = aM
	p = 0
	q = aN
m:
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	if p == 0 {
		j = q
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		j = q
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		j = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	j = q
	goto a
G:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto o
	}
	bd = m.G17
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_GivenExceptionMatches(m, S, be)
	a = m.M
	if bf != 0 {
		goto H
	}
	j = 1837
	goto a
f:
	Q = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
	a9 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, a8, E, a9)
	a = m.M
	if r == 0 {
		goto G
	}
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		e = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
	e = r
	goto e
i:
	if l2 != 1 {
		goto B
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto f
z:
	a2 = m.G1
	a3 = Fn2662(m, l3, N, b+64, b+60, l2, x, a2+68315)
	a = m.M
	if a3 < 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a4 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 68315
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	a5 = m.G13
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+104387, b+32)
	a = m.M
	goto b
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	a0 = m.G1
	a1 = Fn2662(m, l3, N, b+64, b+60, l2, x, a0+68315)
	a = m.M
	if 0 <= a1 {
		goto f
	}
	goto j
o:
	T = Fn2463(m, E)
	a = m.M
	if T != 0 {
		e = T
		goto e
	}
	j = 1837
	goto a
H:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
C:
	bj = m.Env.PyObject_GetAttr(m, e, U)
	a = m.M
	c = bj
	goto D
p:
	u = c
	p = 0
	q = 1838
	goto m
E:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto q
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	Y = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	bl = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bk, F, bl)
	a = m.M
	if s == 0 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < Z {
		f = s
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = Z + 1
	f = s
r:
	bp = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[69])))
	bq = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if ad == 0 {
		goto L
	}
	br = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, f, ac)
	a = m.M
	g = br
M:
	ae = 1838
	if g == 0 {
		u = c
		p = f
		q = ae
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto s
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bu = m.G22
	if bt == bu {
		goto N
	}
	t = g
	al = b + 68
	n = 0
	am = -2147483647
O:
	bv = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	h = Fn2447(m, t, al, am)
	a = m.M
	if n == 0 {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto g
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
g:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if h == 0 {
		aM = c
		aN = ae
		goto F
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G22
	if bw == bx {
		goto P
	}
	i = c
	av = b + 64 | 4
	d = 0
	aw = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	K = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	k = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[72])))
	if k == 0 {
		goto R
	}
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ax + 1
S:
	ay = m.Env.PyObject_Vectorcall(m, i, av, aw, k)
	a = m.M
	if d == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	if ay != 0 {
		v = ay
		goto k
	}
	j = 1837
	goto a
K:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto T
	}
	bm = m.G17
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, aa, bn)
	a = m.M
	if bo == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn2463(m, F)
	a = m.M
	if ab == 0 {
		goto p
	}
	f = ab
	goto r
L:
	bs = m.Env.PyObject_GetAttr(m, f, ac)
	a = m.M
	g = bs
	goto M
N:
	G = *(*int32)(unsafe.Add(a, uint32(g)+8))
	H = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ah + 1
U:
	ai = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ai {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ai + 1
V:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	t = G
	al = b + 64
	n = H
	am = 2
	goto O
P:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ar {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ar + 1
W:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < as {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = as + 1
X:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto y
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = au
	if au != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	i = I
	av = b + 64
	d = J
	aw = 2
	goto Q
R:
	if d == 0 {
		o = i
		l = h
		goto d
	}
	aH = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aH {
		o = i
		l = h
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		o = i
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	o = i
	l = h
	goto d
}
func Fn3248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, I, b, J, k, l, p, K, L, e, f, N, O, P, g, q int32
	var c, r, s, Q, R, d, t, u, v, w, S, T, x, y, n, z int32
	var A, B, C, h, D, E, i, U, V, W, F, G, H, j int32
	var X int64
	_, _ = P, W
	o = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = o
	J = m.G1
	X = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	if l3 == o {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 104795
	U = m.G13
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_Format(m, V, i+104387, b)
	a = m.M
a:
	H = m.G1
	Fn3157(m, H+83881, 48, H+1858)
	a = m.M
	j = 0
c:
	m.G0 = b + 64
	return j
j:
	if e == 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
k:
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	d = m.Env.PyObject_VectorcallMethod(m, R, b+56, int32(-2147483647), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = v + 1
m:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	S = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	x = m.Env.PyObject_VectorcallMethod(m, T, b+56, int32(-2147483647), w)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto d
	}
	n = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		A = n
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto d
	}
	A = z
n:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	if x != 0 {
		h = x
		goto o
	}
l:
	C = m.G1
	Fn3157(m, C+83881, 49, C+1858)
	a = m.M
	h = 0
o:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		j = h
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		j = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = h
	goto c
e:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	c = g
	goto b
f:
	K = m.G1
	L = Fn3241(m, l3, l1+l2<<2, b+56, b+52, l2, k, K+83929)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if L < 0 {
		goto j
	}
	if l2 != 0 {
		c = e
		goto b
	}
	if e != 0 {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 83929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 104795
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, f+104387, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto f
}
func Fn3486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, H, P, bg, bh, bi, p, af, Q, bj, bk, c, v, ag, ah, ai int32
	var bl, R, bm, w, aj, ak, bn, bo, bp, al, k, am, bq, S, br, x int32
	var an, ao, bs, bt, bu, ap, q, aq, bv, T, bw, y, ar, as, bx, by int32
	var bz, at, I, b, au, bA, U, av, bB, V, bC, W, aw, bD, X, bE int32
	var Y, ax, bF, J, ay, bG, Z, az, bH, aa, bI, z, aA, aB, bJ, bK int32
	var bL, aC, e, bM, aD, bN, aE, bO, bP, j, aF, aG, aH, bQ, bR, f int32
	var bS, bT, bU, bV, bW, ab, aI, aJ, aK, aL, aM, bX, ac, bY, A, aN int32
	var aO, bZ, b0, b1, aP, g, b2, aQ, b3, aR, b4, b5, d, aS, aT, aU int32
	var K, aV, b6, b7, L, N, aW, aX, aY, aZ, a0, h, i, a1, a2, a3 int32
	var r, B, C, l, a4, a5, a6, a7, ad, s, t, u, a8, a9, O, D int32
	var ba, ae, E, F, bb, bc, n, o, bd, be, G int32
	bf = m.G0
	H = bf - 16
	m.G0 = H
	P = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[77])))
	bi = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[78])))
	p = Fn3292(m, bh, H+12, 1, bi, 2)
	a = m.M
	if p != 0 {
		goto D
	}
	af = m.G1
	Fn3304(m, af+19190, 818, af+2006)
	a = m.M
	G = 0
b:
	m.G0 = H + 16
	return G
D:
	Q = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[76])))
	c = Fn3293(m, p, bk)
	a = m.M
	if c != 0 {
		goto E
	}
	a2 = p
	a3 = 818
F:
	r = a2
	B = Q
	C = a3
	l = 0
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	if l == 0 {
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a6 {
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	ad = 0
	if B == ad {
		O = C
		D = ad
		goto f
	}
	s = B
	t = C
	u = ad
g:
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a8 {
		O = t
		D = u
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a9
	if a9 != 0 {
		O = t
		D = u
		goto f
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	O = t
	D = u
f:
	ba = m.G1
	Fn3304(m, ba+19190, O, ba+2006)
	a = m.M
	ae = 0
	if c == ae {
		n = ae
		o = D
		goto h
	}
	E = ae
	F = D
k:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		n = E
		o = F
		goto h
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		n = E
		o = F
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = E
	o = F
h:
	if o == 0 {
		G = n
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bd {
		G = n
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = be
	if be != 0 {
		G = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	G = n
	goto b
E:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v + 1
	if v == 1073741823 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ai = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[79])))
	R = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[80])))
	bm = *(*int32)(unsafe.Add(a, uint32(R)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bl, R, bm)
	a = m.M
	if w == 0 {
		goto G
	}
	aj = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aj {
		k = w
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aj + 1
	k = w
m:
	am = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[81])))
	br = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bq, S, br)
	a = m.M
	if x == 0 {
		goto H
	}
	an = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < an {
		q = x
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = an + 1
	q = x
n:
	aq = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[79])))
	T = *(*int32)(unsafe.Add(a, uint32(aq)+uint32(_consts[82])))
	bw = *(*int32)(unsafe.Add(a, uint32(T)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bv, T, bw)
	a = m.M
	if y == 0 {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ar {
		I = y
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ar + 1
	I = y
o:
	b = m.Env.PyList_New(m, int32(7))
	a = m.M
	if b != 0 {
		goto J
	}
	r = k
	B = I
	C = 820
	l = q
	goto d
a:
	a1 = m.G1
	Fn3304(m, a1+19190, h, a1+2006)
	a = m.M
	E = 0
	F = i
	goto k
p:
	h = 821
	i = 0
	goto a
G:
	ak = m.Env.PyErr_Occurred(m)
	a = m.M
	if ak == 0 {
		goto K
	}
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, ak, bo)
	a = m.M
	if bp == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	al = Fn3307(m, R)
	a = m.M
	if al == 0 {
		goto p
	}
	k = al
	goto m
q:
	a2 = k
	a3 = 825
	goto F
H:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto L
	}
	bs = m.G17
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ao, bt)
	a = m.M
	if bu == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	ap = Fn3307(m, S)
	a = m.M
	if ap == 0 {
		goto q
	}
	q = ap
	goto n
I:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto r
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, as, by)
	a = m.M
	if bz != 0 {
		goto M
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
r:
	at = Fn3307(m, T)
	a = m.M
	if at != 0 {
		I = at
		goto o
	}
	r = k
	B = Q
	C = 827
	l = q
	goto d
M:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
J:
	au = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(au))) = k
	bA = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[83])))
	av = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < av {
		V = au
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = av + 1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = bB
N:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = U
	bC = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[84])))
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		X = V
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
	bD = *(*int32)(unsafe.Add(a, uint32(b)+12))
	X = bD
O:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = W
	bE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[85])))
	ax = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ax {
		J = X
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ax + 1
	bF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	J = bF
P:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = Y
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		Z = J
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	bG = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = bG
Q:
	*(*int32)(unsafe.Add(a, uint32(Z)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = c
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79])))
	aa = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[86])))
	bI = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bH, aa, bI)
	a = m.M
	if z == 0 {
		goto R
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		e = z
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aA + 1
	e = z
s:
	bM = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[87])))
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aE == 0 {
		goto S
	}
	bO = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, e, aD)
	a = m.M
	j = bO
T:
	if j != 0 {
		goto U
	}
	L = e
	N = 830
V:
	aW = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aW {
		h = N
		i = b
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = aX
	if aX != 0 {
		h = N
		i = b
		goto a
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	h = N
	i = b
	goto a
R:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto t
	}
	bJ = m.G17
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aB, bK)
	a = m.M
	if bL != 0 {
		goto W
	}
	h = 830
	i = b
	goto a
t:
	aC = Fn3307(m, aa)
	a = m.M
	if aC != 0 {
		e = aC
		goto s
	}
	h = 830
	i = b
	goto a
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
S:
	bP = m.Env.PyObject_GetAttr(m, e, aD)
	a = m.M
	j = bP
	goto T
c:
	a0 = m.Env.PyList_AsTuple(m, b)
	a = m.M
	if a0 != 0 {
		E = a0
		F = b
		goto k
	}
	h = 833
	i = b
	goto a
u:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
U:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aH = 830
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[88])))
	f = m.Env.PyObject_RichCompare(m, j, bR, int32(5))
	a = m.M
	if f == 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	bS = m.G12
	if f == bS {
		goto w
	}
	bT = m.G11
	if f == bT {
		goto w
	}
	bU = m.G5
	if f != bU {
		goto X
	}
w:
	bV = m.G12
	ab = base.B2i32(f == bV)
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if ab < 0 {
		s = j
		t = aH
		u = b
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto y
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	if ab == 0 {
		goto c
	}
	aM = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[79])))
	ac = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[89])))
	bY = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, ac, bY)
	a = m.M
	if A == 0 {
		goto Z
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		g = A
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aN + 1
	g = A
z:
	b2 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[82])))
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aR == 0 {
		goto aa
	}
	b4 = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, g, aQ)
	a = m.M
	d = b4
ab:
	if d != 0 {
		goto ac
	}
	s = g
	t = 831
	u = b
	goto g
X:
	bW = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	ab = bW
	goto Y
Z:
	aO = m.Env.PyErr_Occurred(m)
	a = m.M
	if aO == 0 {
		goto A
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aO, b0)
	a = m.M
	if b1 != 0 {
		goto ad
	}
	h = 831
	i = b
	goto a
A:
	aP = Fn3307(m, ac)
	a = m.M
	if aP != 0 {
		g = aP
		goto z
	}
	h = 831
	i = b
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
aa:
	b5 = m.Env.PyObject_GetAttr(m, g, aQ)
	a = m.M
	d = b5
	goto ab
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aS {
		goto B
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aT
	if aT != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	aU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aU <= K {
		goto C
	}
	if K <= aU>>1 {
		goto C
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aV + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+K<<2))) = d
	goto u
C:
	b7 = m.Env.PyList_Append(m, b, d)
	a = m.M
	if b7 != -1 {
		goto u
	}
	L = d
	N = 831
	goto V
}
func Fn5436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Q, a1, w, R, F, S, G, T, a2, a3, H, U, I, V int32
	var x, a4, a5, a6, a7, a8, W, J, K, X, a9, Y, Z, L, o, p int32
	var ba, bb, bc, bd, aa, q, c, ab, be, ac, bf, ad, bg, bh, d, N int32
	var bi, ae, bj, af, bk, bl, e, ag, bm, ah, bn, ai, bo, bp, f, aj int32
	var ak, bq, br, y, j, al, am, an, ao, bs, ap, O, bt, aq, k, r int32
	var ar, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, l, g, h, i, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, P int32
	var aQ, z, A, aR, aS, n, B, aT, aU, u, C, bu, bv, bw, D, aV int32
	var aW, E, aX, aY, aZ, v int32
	var bx int64
	_, _ = a6, bw
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+104387, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aZ = m.G1
	Fn5325(m, aZ+29396, 149, aZ+878)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+104387, b+32)
	a = m.M
	goto b
A:
	u = o + 2
	goto a
B:
	u = o + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto D
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, q, ac)
	a = m.M
	d = bg
E:
	N = 0
	if d != 0 {
		goto F
	}
	l = c
	g = 0
	h = N
	i = 152
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		t = i
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		t = i
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		t = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = i
g:
	aP = m.G1
	Fn5325(m, aP+29396, t, aP+878)
	a = m.M
	P = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == P {
		n = P
		goto k
	}
	z = aQ
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = A
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		v = n
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		v = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto d
p:
	W = (2 - l2) & 3
	if W == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	X = W
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		u = J
		goto a
	}
	Y = J + 1
	Z = X + -1
	if Z != 0 {
		J = Y
		K = K + 4
		X = Z
		goto I
	}
	L = Y
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = L
	p = b + 56 + L<<2
J:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		u = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto K
	}
	u = o + 1
	goto a
x:
	a7 = m.G1
	a8 = Fn5429(m, l3, R, b+64, b+56, l2, w, a7+29443)
	a = m.M
	if a8 < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a2 = m.G1
	a3 = Fn5429(m, l3, R, b+64, b+56, l2, w, a2+29443)
	a = m.M
	if a3 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto B
	}
	aa = o + 4
	if aa != 2 {
		o = aa
		p = p + 16
		goto J
	}
	goto e
D:
	bh = m.Env.PyObject_GetAttr(m, q, ac)
	a = m.M
	d = bh
	goto E
F:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if af == 0 {
		goto P
	}
	bk = m.T0[af].(func(*base.Module, int32, int32) int32)(m, q, ae)
	a = m.M
	e = bk
Q:
	ag = 153
	if e != 0 {
		goto R
	}
	l = c
	g = 0
	h = N
	i = ag
	goto f
P:
	bl = m.Env.PyObject_GetAttr(m, q, ae)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto S
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	f = bo
T:
	if f != 0 {
		goto U
	}
	l = c
	g = 0
	h = e
	i = ag
	goto f
S:
	bp = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	f = bp
	goto T
U:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G22
	if bq != br {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
X:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
	if ap == 0 {
		goto Y
	}
	k = ap
	r = y
	ar = b + 64
	s = j
	as = 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
aa:
	au = m.Env.PyObject_Vectorcall(m, r, ar, as, k)
	a = m.M
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if au != 0 {
		z = c
		A = au
		goto G
	}
	t = 151
	goto g
ab:
	l = c
	g = f
	h = 0
	i = 151
	goto f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	l = y
	g = f
	h = N
	i = 151
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	if aq == O {
		goto ab
	}
	k = aq
	r = c
	ar = b + 68
	s = O
	as = -2147483648
	goto Z
}
func Fn5440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Q, a1, w, R, F, S, G, T, a2, a3, H, U, I, V int32
	var x, a4, a5, a6, a7, a8, W, J, K, X, a9, Y, Z, L, o, p int32
	var ba, bb, bc, bd, aa, q, c, ab, be, ac, bf, ad, bg, bh, d, N int32
	var bi, ae, bj, af, bk, bl, e, ag, bm, ah, bn, ai, bo, bp, f, aj int32
	var ak, bq, br, y, j, al, am, an, ao, bs, ap, O, bt, aq, k, r int32
	var ar, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, l, g, h, i, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, P int32
	var aQ, z, A, aR, aS, n, B, aT, aU, u, C, bu, bv, bw, D, aV int32
	var aW, E, aX, aY, aZ, v int32
	var bx int64
	_, _ = a6, bw
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+104387, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aZ = m.G1
	Fn5325(m, aZ+29334, 249, aZ+878)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+104387, b+32)
	a = m.M
	goto b
A:
	u = o + 2
	goto a
B:
	u = o + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto D
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, q, ac)
	a = m.M
	d = bg
E:
	N = 0
	if d != 0 {
		goto F
	}
	l = c
	g = 0
	h = N
	i = 252
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		t = i
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		t = i
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		t = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = i
g:
	aP = m.G1
	Fn5325(m, aP+29334, t, aP+878)
	a = m.M
	P = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == P {
		n = P
		goto k
	}
	z = aQ
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = A
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		v = n
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		v = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto d
p:
	W = (2 - l2) & 3
	if W == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	X = W
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		u = J
		goto a
	}
	Y = J + 1
	Z = X + -1
	if Z != 0 {
		J = Y
		K = K + 4
		X = Z
		goto I
	}
	L = Y
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = L
	p = b + 56 + L<<2
J:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		u = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto K
	}
	u = o + 1
	goto a
x:
	a7 = m.G1
	a8 = Fn5429(m, l3, R, b+64, b+56, l2, w, a7+29443)
	a = m.M
	if a8 < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a2 = m.G1
	a3 = Fn5429(m, l3, R, b+64, b+56, l2, w, a2+29443)
	a = m.M
	if a3 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto B
	}
	aa = o + 4
	if aa != 2 {
		o = aa
		p = p + 16
		goto J
	}
	goto e
D:
	bh = m.Env.PyObject_GetAttr(m, q, ac)
	a = m.M
	d = bh
	goto E
F:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if af == 0 {
		goto P
	}
	bk = m.T0[af].(func(*base.Module, int32, int32) int32)(m, q, ae)
	a = m.M
	e = bk
Q:
	ag = 253
	if e != 0 {
		goto R
	}
	l = c
	g = 0
	h = N
	i = ag
	goto f
P:
	bl = m.Env.PyObject_GetAttr(m, q, ae)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto S
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	f = bo
T:
	if f != 0 {
		goto U
	}
	l = c
	g = 0
	h = e
	i = ag
	goto f
S:
	bp = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	f = bp
	goto T
U:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G22
	if bq != br {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
X:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
	if ap == 0 {
		goto Y
	}
	k = ap
	r = y
	ar = b + 64
	s = j
	as = 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
aa:
	au = m.Env.PyObject_Vectorcall(m, r, ar, as, k)
	a = m.M
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if au != 0 {
		z = c
		A = au
		goto G
	}
	t = 251
	goto g
ab:
	l = c
	g = f
	h = 0
	i = 251
	goto f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	l = y
	g = f
	h = N
	i = 251
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	if aq == O {
		goto ab
	}
	k = aq
	r = c
	ar = b + 68
	s = O
	as = -2147483648
	goto Z
}
func Fn5442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a0, b, Q, a1, w, R, F, S, G, T, a2, a3, H, U, I, V int32
	var x, a4, a5, a6, a7, a8, W, J, K, X, a9, Y, Z, L, o, p int32
	var ba, bb, bc, bd, aa, q, c, ab, be, ac, bf, ad, bg, bh, d, N int32
	var bi, ae, bj, af, bk, bl, e, ag, bm, ah, bn, ai, bo, bp, f, aj int32
	var ak, bq, br, y, j, al, am, an, ao, bs, ap, O, bt, aq, k, r int32
	var ar, s, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int32
	var aG, l, g, h, i, aH, aI, aJ, aK, aL, aM, aN, aO, t, aP, P int32
	var aQ, z, A, aR, aS, n, B, aT, aU, u, C, bu, bv, bw, D, aV int32
	var aW, E, aX, aY, aZ, v int32
	var bx int64
	_, _ = a6, bw
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	Q = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[91])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto b
	}
	if w == 0 {
		goto m
	}
	R = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto n
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	a4 = m.G13
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+104387, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	aZ = m.G1
	Fn5325(m, aZ+29273, 324, aZ+878)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto c
	}
	aV = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aV {
		goto c
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aW
	if aW != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 29443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+104387, b+32)
	a = m.M
	goto b
A:
	u = o + 2
	goto a
B:
	u = o + 3
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
C:
	be = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[92])))
	bf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bf)+72))
	if ad == 0 {
		goto D
	}
	bg = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, q, ac)
	a = m.M
	d = bg
E:
	N = 0
	if d != 0 {
		goto F
	}
	l = c
	g = 0
	h = N
	i = 327
f:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto o
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if d == 0 {
		goto i
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto i
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if h == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto j
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
j:
	if g == 0 {
		t = i
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		t = i
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		t = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = i
g:
	aP = m.G1
	Fn5325(m, aP+29273, t, aP+878)
	a = m.M
	P = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aQ == P {
		n = P
		goto k
	}
	z = aQ
	A = P
G:
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		n = A
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		n = A
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	n = A
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		v = n
		goto d
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		v = n
		goto d
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		v = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = n
	goto d
p:
	W = (2 - l2) & 3
	if W == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 56 + l2<<2
	X = W
I:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		u = J
		goto a
	}
	Y = J + 1
	Z = X + -1
	if Z != 0 {
		J = Y
		K = K + 4
		X = Z
		goto I
	}
	L = Y
H:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = L
	p = b + 56 + L<<2
J:
	ba = *(*int32)(unsafe.Add(a, uint32(p)))
	if ba == 0 {
		u = o
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bb != 0 {
		goto K
	}
	u = o + 1
	goto a
x:
	a7 = m.G1
	a8 = Fn5429(m, l3, R, b+64, b+56, l2, w, a7+29443)
	a = m.M
	if a8 < 0 {
		goto b
	}
	goto p
m:
	if l2 != 2 {
		goto z
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < U {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = U + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < V {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = V + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto e
n:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	a2 = m.G1
	a3 = Fn5429(m, l3, R, b+64, b+56, l2, w, a2+29443)
	a = m.M
	if a3 < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto p
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < S {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = S + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	goto n
K:
	bc = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bc == 0 {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bd == 0 {
		goto B
	}
	aa = o + 4
	if aa != 2 {
		o = aa
		p = p + 16
		goto J
	}
	goto e
D:
	bh = m.Env.PyObject_GetAttr(m, q, ac)
	a = m.M
	d = bh
	goto E
F:
	bi = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[93])))
	bj = *(*int32)(unsafe.Add(a, uint32(q)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if af == 0 {
		goto P
	}
	bk = m.T0[af].(func(*base.Module, int32, int32) int32)(m, q, ae)
	a = m.M
	e = bk
Q:
	ag = 328
	if e != 0 {
		goto R
	}
	l = c
	g = 0
	h = N
	i = ag
	goto f
P:
	bl = m.Env.PyObject_GetAttr(m, q, ae)
	a = m.M
	e = bl
	goto Q
R:
	bm = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[94])))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ai == 0 {
		goto S
	}
	bo = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, e, ah)
	a = m.M
	f = bo
T:
	if f != 0 {
		goto U
	}
	l = c
	g = 0
	h = e
	i = ag
	goto f
S:
	bp = m.Env.PyObject_GetAttr(m, e, ah)
	a = m.M
	f = bp
	goto T
U:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G22
	if bq != br {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = am + 1
X:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[95])))
	if ap == 0 {
		goto Y
	}
	k = ap
	r = y
	ar = b + 64
	s = j
	as = 1
Z:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = at + 1
aa:
	au = m.Env.PyObject_Vectorcall(m, r, ar, as, k)
	a = m.M
	if s == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto l
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto t
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	aD = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aD {
		goto v
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aE
	if aE != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if au != 0 {
		z = c
		A = au
		goto G
	}
	t = 326
	goto g
ab:
	l = c
	g = f
	h = 0
	i = 326
	goto f
Y:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto w
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	l = y
	g = f
	h = N
	i = 326
	goto f
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[95])))
	if aq == O {
		goto ab
	}
	k = aq
	r = c
	ar = b + 68
	s = O
	as = -2147483648
	goto Z
}
func Fn5488(m *base.Module) int32 {
	a := m.M
	var aC, b, h, aD, aE, s, t, aF, u, aG, v, aH, w, i, aI, aJ int32
	var x, j, aK, aL, y, z, aM, A, e, aN, aO, aP, aQ, B, c, aR int32
	var aS, aT, aU, aV, aW, C, aX, D, aY, E, F, aZ, G, a0, H, a1 int32
	var I, a2, J, a3, K, a4, L, a5, N, a6, O, a7, P, a8, Q, a9 int32
	var R, k, ba, S, T, bb, U, bc, V, bd, W, l, be, bf, X, n int32
	var bg, bh, Y, o, bi, bj, Z, p, bk, bl, aa, ab, bm, ac, ad, ae int32
	var af, bn, ag, q, bo, bp, ah, f, bq, br, bs, ai, aj, bt, ak, al int32
	var am, r, bu, bv, an, g, bw, bx, by, ao, ap, bz, aq, d, bA, bB int32
	var bC, bD, bE, ar, as, bF, at, au, bG, av, bH, bI, aw, ax, bJ, ay int32
	var bK, az, bL, aA, aB int32
	var bM, bN, bO int64
	aC = m.G0
	b = aC - 32
	m.G0 = b
	h = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[100]))) = u
	if u == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	v = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[105]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[109]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = C
	if C == 0 {
		goto a
	}
	aX = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	D = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[120]))) = G
	if G == 0 {
		goto a
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[122]))) = I
	if I == 0 {
		goto a
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[124]))) = K
	if K == 0 {
		goto a
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[126]))) = N
	if N == 0 {
		goto a
	}
	a6 = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[128]))) = P
	if P == 0 {
		goto a
	}
	a8 = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[130]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bM = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[133]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[134]))) = U
	if U == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	V = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[136]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[139]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[141]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[144]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[149]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[150])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[151]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[153]))) = ag
	if ag == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[159]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[160])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	am = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[161]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	an = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[164]))) = an
	if an == 0 {
		goto a
	}
	g = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168]))) = ao
	if ao == 0 {
		goto a
	}
	ap = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	aq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[170]))) = aq
	if aq == 0 {
		goto a
	}
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	ar = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[178]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[179]))) = av
	if av == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = m.G1
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[180]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[182]))) = ay
	if ay == 0 {
		goto a
	}
	bK = m.G49
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	aA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[184]))) = aA
	if aA != 0 {
		aB = 0
		goto b
	}
a:
	aB = -1
b:
	m.G0 = b + 32
	return aB
}
func Fn5738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, aL, b, X, w, Y, F, Z, G, aa, H, ab, aM, aN, I, ac int32
	var J, ad, K, ae, x, aO, aP, aQ, aR, aS, af, ag, L, N, aT, O int32
	var P, j, k, aU, aV, aW, aX, ah, aY, ai, l, aZ, o, a0, aj, a1 int32
	var a2, c, Q, a3, p, a4, a5, R, a6, a7, a8, d, a9, ba, bb, bc int32
	var bd, S, ak, al, be, q, am, an, bf, r, bg, bh, T, bi, bj, bk int32
	var bl, e, bm, bn, bo, bp, bq, U, ao, ap, aq, y, ar, br, bs, bt int32
	var n, as, at, bu, bv, bw, bx, by, bz, g, h, au, av, f, aw, V int32
	var ax, s, t, ay, az, i, z, aA, aB, A, aC, aD, u, B, bA, bB int32
	var bC, C, aE, aF, D, aG, aH, E, aI, aJ, aK, v int32
	var bD, bE int64
	_, _ = aQ, bC
	W = 0
	aL = m.G0
	b = aL - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	X = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[185])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[186])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == W {
		goto p
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto p
	}
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 66115
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	aO = m.G13
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+104387, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if D == 0 {
		goto l
	}
	aG = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aG {
		goto l
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aH
	if aH != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
l:
	E = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if E == 0 {
		goto m
	}
	aI = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aI {
		goto m
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aJ
	if aJ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	aK = m.G1
	Fn5516(m, aK+66075, 899, aK+2659)
	a = m.M
	v = 0
f:
	m.G0 = b + 96
	return v
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if C == 0 {
		goto e
	}
	aE = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aE {
		goto e
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aF
	if aF != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 66115
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+104387, b+32)
	a = m.M
	goto d
D:
	u = k + 2
	goto b
E:
	u = k + 3
	goto b
F:
	u = l2 + N
	goto b
g:
	aY = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[137])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	o = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a0 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if aj == 0 {
		goto G
	}
	a1 = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, o, ai)
	a = m.M
	c = a1
H:
	Q = 902
	if c == 0 {
		f = Q
		goto a
	}
	a3 = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[163])))
	a4 = m.G5
	if p != a4 {
		goto I
	}
	a5 = m.G5
	if c != a5 {
		goto h
	}
	q = 1
i:
	am = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < am {
		goto s
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = an
	if an != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if q == 0 {
		goto j
	}
	bf = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[187])))
	bg = m.G5
	if r != bg {
		goto J
	}
	bh = m.G5
	if l != bh {
		goto k
	}
j:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		goto K
	}
	f = 905
a:
	aw = m.G1
	Fn5516(m, aw+66075, f, aw+2659)
	a = m.M
	V = 0
	ax = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ax == V {
		i = V
		goto n
	}
	s = V
	t = ax
t:
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		i = s
		goto n
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		i = s
		goto n
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = s
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto o
	}
	aA = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
o:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		v = i
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aC {
		v = i
		goto f
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aD
	if aD != 0 {
		v = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	v = i
	goto f
u:
	af = 3
	ag = l2 & af
	if ag == af {
		P = l2
		goto L
	}
	L = b + 80 + l2<<2
	N = 0
M:
	aT = *(*int32)(unsafe.Add(a, uint32(L)))
	if aT == 0 {
		goto F
	}
	O = N + 1
	if ag^O != 3 {
		L = L + 4
		N = O
		goto M
	}
	P = l2 + O
L:
	if uint32(l2) < 3 {
		goto g
	}
	j = b + 80 + P<<2
	k = P
N:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if aU == 0 {
		u = k
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if aV != 0 {
		goto O
	}
	u = k + 1
	goto b
A:
	aR = m.G1
	aS = Fn5653(m, l3, Y, b+64, b+80, l2, w, aR+66115)
	a = m.M
	if aS < 0 {
		goto d
	}
	goto u
p:
	if l2 != 3 {
		goto C
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = K
	goto g
q:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	aM = m.G1
	aN = Fn5653(m, l3, Y, b+64, b+80, l2, w, aM+66115)
	a = m.M
	if aN < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto u
r:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto q
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = F
	goto r
O:
	aW = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if aW == 0 {
		goto D
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if aX == 0 {
		goto E
	}
	ah = k + 4
	if ah != 3 {
		j = j + 16
		k = ah
		goto N
	}
	goto g
G:
	a2 = m.Env.PyObject_GetAttr(m, o, ai)
	a = m.M
	c = a2
	goto H
c:
	au = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < au {
		f = h
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = av
	if av != 0 {
		f = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	f = h
	goto a
V:
	be = m.Env.PyUnicode_Equal(m, c, p)
	a = m.M
	q = base.B2i32(be != 0)
	goto i
h:
	d = m.Env.PyObject_RichCompare(m, c, p, int32(2))
	a = m.M
	if d != 0 {
		goto W
	}
	g = c
	h = 902
	goto c
I:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a6 = m.G23
	if R == a6 {
		goto h
	}
	a7 = m.G24
	if R != a7 {
		goto X
	}
	if c != p {
		goto h
	}
	q = 1
	goto i
X:
	a8 = m.G25
	if R != a8 {
		goto h
	}
	if c != p {
		goto V
	}
	q = 1
	goto i
W:
	a9 = m.G12
	if d == a9 {
		goto v
	}
	ba = m.G11
	if d == ba {
		goto v
	}
	bb = m.G5
	if d != bb {
		goto Y
	}
v:
	bc = m.G12
	S = base.B2i32(d == bc)
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if 0 <= S {
		q = S
		goto i
	}
	g = c
	h = 902
	goto c
Y:
	bd = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	S = bd
	goto Z
x:
	if aq == 0 {
		goto j
	}
	y = m.Env.PyDict_New(m)
	a = m.M
	if y != 0 {
		goto aa
	}
	f = 904
	goto a
k:
	e = m.Env.PyObject_RichCompare(m, l, r, int32(3))
	a = m.M
	if e == 0 {
		f = Q
		goto a
	}
	bm = m.G12
	if e == bm {
		goto y
	}
	bn = m.G11
	if e == bn {
		goto y
	}
	bo = m.G5
	if e != bo {
		goto ab
	}
y:
	bp = m.G12
	U = base.B2i32(e == bp)
ac:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto z
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ap
	if ap != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	if U < 0 {
		f = Q
		goto a
	}
	aq = U
	goto x
J:
	T = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bi = m.G23
	if T == bi {
		goto k
	}
	bj = m.G24
	if T != bj {
		goto ad
	}
	if l == r {
		goto j
	}
	goto k
ad:
	bk = m.G25
	if T != bk {
		goto k
	}
	if l == r {
		goto j
	}
	bl = m.Env.PyUnicode_Equal(m, l, r)
	a = m.M
	aq = base.B2i32(bl == 0)
	goto x
ab:
	bq = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	U = bq
	goto ac
aa:
	ar = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[125])))
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[175])))
	bt = m.Env.PyDict_SetItem(m, y, br, bs)
	a = m.M
	if 0 <= bt {
		s = y
		t = o
		goto t
	}
	g = y
	h = 904
	goto c
K:
	as = 905
	at = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[125])))
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[171])))
	bw = m.Env.PyDict_SetItem(m, n, bu, bv)
	a = m.M
	if bw < 0 {
		g = n
		h = as
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[188])))
	bz = m.Env.PyDict_SetItem(m, n, by, aZ)
	a = m.M
	if -1 < bz {
		s = n
		t = o
		goto t
	}
	g = n
	h = as
	goto c
}
func Fn5769(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, N, aW, q, O, z, P, A, Q, aX, aY, B, R, C, S int32
	var r, aZ, a0, a1, a2, a3, T, D, E, U, a4, V, W, F, k, l int32
	var a5, a6, a7, a8, X, G, c, d, Y, a9, ba, bb, Z, aa, bc, bd int32
	var ab, be, bf, bg, n, bh, bi, e, ac, ad, ae, af, ag, f, bj, bk int32
	var bl, bm, bn, H, ah, ai, aj, ak, al, j, am, an, ao, bo, ap, bp int32
	var bq, aq, ar, as, at, au, av, aw, ax, ay, I, az, aA, aB, aC, aD int32
	var aE, g, h, aF, aG, aH, br, J, K, L, aI, s, t, aJ, aK, aL int32
	var i, u, aM, aN, v, aO, aP, o, w, bs, bt, bu, x, aQ, aR, y int32
	var aS, aT, aU, p int32
	var bv int64
	_, _ = a1, bu
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bv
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
		goto y
	case 1:
		goto l
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 68956
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 21106
	aZ = m.G13
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+104387, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto i
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	aU = m.G1
	Fn5516(m, aU+68916, 1392, aU+2659)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto d
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto d
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 68956
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+104387, b+32)
	a = m.M
	goto c
B:
	o = k + 2
	goto b
C:
	o = k + 3
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+76))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto g
	}
	Y = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[173])))
	bb = m.Env.PyDict_SetItem(m, d, a9, ba)
	a = m.M
	if bb < 0 {
		goto D
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
E:
	aa = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bc = m.G10
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[191])))
	if aa == bc {
		goto F
	}
	be = m.G38
	if aa != be {
		goto G
	}
F:
	bf = Fn5674(m, G, ab)
	a = m.M
	n = bf
H:
	if n == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bi, b+56, int32(-2147483646), int32(0))
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ac {
		goto m
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ad
	if ad != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto n
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = af
	if af != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
	if e == 0 {
		goto o
	}
	ag = 1404
	f = m.Env.PyObject_RichCompare(m, e, d, int32(2))
	a = m.M
	if f == 0 {
		g = e
		h = ag
		goto a
	}
	bj = m.G12
	if f == bj {
		goto p
	}
	bk = m.G11
	if f == bk {
		goto p
	}
	bl = m.G5
	if f != bl {
		goto J
	}
p:
	bm = m.G12
	H = base.B2i32(f == bm)
K:
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ah {
		goto q
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ai
	if ai != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if H < 0 {
		g = e
		h = ag
		goto a
	}
	if H == 0 {
		goto L
	}
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if aj <= 1073741823 {
		goto M
	}
	s = d
	t = e
N:
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aJ {
		i = s
		goto h
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aK
	if aK != 0 {
		i = s
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	i = s
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto j
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aM {
		goto j
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aN
	if aN != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		p = i
		goto e
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		p = i
		goto e
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		p = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = i
	goto e
r:
	T = (2 - l2) & 3
	if T == 0 {
		F = l2
		goto O
	}
	D = l2
	E = b + 72 + l2<<2
	U = T
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a4 == 0 {
		o = D
		goto b
	}
	V = D + 1
	W = U + -1
	if W != 0 {
		D = V
		E = E + 4
		U = W
		goto P
	}
	F = V
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = F
	l = b + 72 + F<<2
Q:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if a5 == 0 {
		o = k
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if a6 != 0 {
		goto R
	}
	o = k + 1
	goto b
y:
	a2 = m.G1
	a3 = Fn5653(m, l3, O, b+56, b+72, l2, q, a2+68956)
	a = m.M
	if a3 < 0 {
		goto c
	}
	goto r
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	aX = m.G1
	aY = Fn5653(m, l3, O, b+56, b+72, l2, q, aX+68956)
	a = m.M
	if aY < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto l
R:
	a7 = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if a7 == 0 {
		goto B
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if a8 == 0 {
		goto C
	}
	X = k + 4
	if X != 2 {
		k = X
		l = l + 16
		goto Q
	}
	goto f
g:
	aL = m.G1
	Fn5516(m, aL+68916, 1401, aL+2659)
	a = m.M
	i = 0
	goto h
s:
	if 1073741823 < J {
		goto t
	}
	aI = J + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if L == 0 {
		i = K
		goto h
	}
	s = K
	t = L
	goto N
u:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	J = br
	K = aG
	L = aH
	goto s
a:
	aF = m.G1
	Fn5516(m, aF+68916, h, aF+2659)
	a = m.M
	aG = 0
	aH = g
	goto u
o:
	g = 0
	h = 1402
	goto a
v:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = aD
	h = aE
	goto a
W:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if aA <= 1073741823 {
		goto X
	}
	g = e
	h = 1407
	goto a
I:
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	I = 0
	az = 1402
	if ay == I {
		aD = I
		aE = az
		goto v
	}
	g = I
	h = az
	goto a
D:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto g
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto g
G:
	bg = m.Env.PyObject_GetItem(m, G, ab)
	a = m.M
	n = bg
	goto H
J:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	H = bn
	goto K
L:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = al + 1
Y:
	j = m.Env.PyList_New(m, int32(2))
	a = m.M
	if j == 0 {
		goto W
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(an))) = e
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		ap = an
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	bo = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ap = bo
aa:
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aq = m.Env.PyObject_VectorcallMethod(m, bq, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto w
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	if aq != 0 {
		aG = aq
		aH = e
		goto u
	}
	g = e
	h = 1407
	goto a
M:
	ak = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	J = ak
	K = d
	L = e
	goto s
X:
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1407
	if aB != 0 {
		g = e
		h = aC
		goto a
	}
	aD = e
	aE = aC
	goto v
}
func Fn5781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aN, b, K, aO, s, L, B, N, C, O, aP, aQ, D, P, E, Q int32
	var t, aR, aS, aT, aU, aV, R, F, G, S, aW, T, U, H, h, i int32
	var aX, aY, aZ, a0, V, a1, W, c, f, a2, X, a3, a4, d, Y, a5 int32
	var Z, a6, aa, a7, a8, ab, a9, ba, bb, bc, ac, e, ad, ae, bd, be int32
	var bf, bg, af, ag, u, ah, bh, bi, ai, bj, bk, bl, j, p, v, I int32
	var aj, ak, al, am, bm, bn, an, ao, ap, aq, ar, as, bo, bp, at, bq int32
	var br, bs, k, bt, bu, au, av, aw, ax, ay, J, az, aA, l, aB, n int32
	var o, aC, aD, g, w, aE, aF, x, aG, aH, q, y, bv, bw, bx, z int32
	var aI, aJ, A, aK, aL, aM, r int32
	var by int64
	_, _ = aT, bx
	aN = m.G0
	b = aN - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	K = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	by = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[190])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == 0 {
		goto k
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto k
	}
	L = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto l
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 60832
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 21106
	aR = m.G13
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+104387, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto i
	}
	aK = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aK {
		goto i
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aL
	if aL != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	aM = m.G1
	Fn5516(m, aM+60792, 1570, aM+2659)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60832
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 21106
	bv = m.G13
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, y+104387, b+32)
	a = m.M
	goto c
A:
	q = h + 2
	goto b
B:
	q = h + 3
	goto b
f:
	a1 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[194])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+72))
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a2)+72))
	if X == 0 {
		goto C
	}
	a3 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f, W)
	a = m.M
	d = a3
D:
	if d != 0 {
		goto E
	}
	Y = m.G1
	Fn5516(m, Y+60792, 1581, Y+2659)
	a = m.M
	g = 0
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		r = g
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		r = g
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		r = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = g
	goto e
m:
	R = (2 - l2) & 3
	if R == 0 {
		H = l2
		goto F
	}
	F = l2
	G = b + 72 + l2<<2
	S = R
G:
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if aW == 0 {
		q = F
		goto b
	}
	T = F + 1
	U = S + -1
	if U != 0 {
		F = T
		G = G + 4
		S = U
		goto G
	}
	H = T
F:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = H
	i = b + 72 + H<<2
H:
	aX = *(*int32)(unsafe.Add(a, uint32(i)))
	if aX == 0 {
		q = h
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aY != 0 {
		goto I
	}
	q = h + 1
	goto b
x:
	aU = m.G1
	aV = Fn5653(m, l3, L, b+56, b+72, l2, s, aU+60832)
	a = m.M
	if aV < 0 {
		goto c
	}
	goto m
k:
	if l2 != 2 {
		goto z
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < O {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = O + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aP = m.G1
	aQ = Fn5653(m, l3, L, b+56, b+72, l2, s, aP+60832)
	a = m.M
	if aQ < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto m
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < N {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = N + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto l
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if aZ == 0 {
		goto A
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a0 == 0 {
		goto B
	}
	V = h + 4
	if V != 2 {
		h = V
		i = i + 16
		goto H
	}
	goto f
C:
	a4 = m.Env.PyObject_GetAttr(m, f, W)
	a = m.M
	d = a4
	goto D
E:
	a5 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[128])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	if aa == 0 {
		goto N
	}
	a7 = m.G1
	a8 = m.Env.Py_EnterRecursiveCall(m, a7+8445)
	a = m.M
	if a8 != 0 {
		goto n
	}
	ab = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, d, Z, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ab != 0 {
		e = ab
		goto o
	}
	a9 = m.Env.PyErr_Occurred(m)
	a = m.M
	if a9 != 0 {
		goto n
	}
	ba = m.G1
	bb = m.G18
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+40250)
	a = m.M
n:
	p = d
	v = 0
	I = 1581
p:
	aj = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aj {
		goto q
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ak
	if ak != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
q:
	al = m.G1
	Fn5516(m, al+60792, I, al+2659)
	a = m.M
	am = 0
	if v != 0 {
		n = am
		o = v
		goto h
	}
	g = am
	goto g
h:
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		g = n
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		g = n
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto g
a:
	aB = m.G1
	Fn5516(m, aB+60792, l, aB+2659)
	a = m.M
	n = 0
	o = e
	goto h
O:
	if 1073741823 < u {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
P:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G10
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[195])))
	if as == bo {
		goto Q
	}
	bq = m.G38
	if as != bq {
		goto R
	}
Q:
	br = Fn5674(m, f, at)
	a = m.M
	k = br
S:
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	au = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483646), int32(0))
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ax {
		goto s
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ay
	if ay != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
s:
	if au != 0 {
		n = au
		o = e
		goto h
	}
	l = 1587
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	an = m.Env.PyObject_VectorcallMethod(m, bn, b+56, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto t
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aq = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	if an != 0 {
		n = an
		o = e
		goto h
	}
	l = 1585
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto v
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bd = m.G12
	if e == bd {
		goto w
	}
	be = m.G11
	if e == be {
		goto w
	}
	bf = m.G5
	if e != bf {
		goto V
	}
w:
	bg = m.G12
	ag = base.B2i32(e == bg)
W:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag == 0 {
		goto O
	}
	if 1073741823 < u {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
X:
	ah = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bh = m.G10
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[196])))
	if ah == bh {
		goto Y
	}
	bj = m.G38
	if ah != bj {
		goto Z
	}
Y:
	bk = Fn5674(m, f, ai)
	a = m.M
	j = bk
aa:
	if j != 0 {
		goto U
	}
	p = c
	v = e
	I = 1585
	goto p
N:
	ac = m.Env.PyObject_Call(m, d, Z, int32(0))
	a = m.M
	if ac != 0 {
		e = ac
		goto o
	}
	p = d
	v = 0
	I = 1581
	goto p
V:
	af = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= af {
		ag = af
		goto W
	}
	l = 1584
	goto a
Z:
	bl = m.Env.PyObject_GetItem(m, f, ai)
	a = m.M
	j = bl
	goto aa
R:
	bs = m.Env.PyObject_GetItem(m, f, at)
	a = m.M
	k = bs
	goto S
T:
	J = 1587
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		l = J
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		l = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = J
	goto a
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, S, aZ, u, T, F, U, G, V, a0, a1, H, W, I, X int32
	var v, a2, a3, a4, a5, a6, Y, J, K, Z, a7, aa, ab, L, h, i int32
	var a8, a9, ba, bb, ac, ad, w, bc, N, ae, bd, af, ag, j, be, bf int32
	var ah, ai, aj, ak, al, c, am, an, bg, O, bh, n, ao, ap, bi, bj int32
	var bk, aq, g, bl, bm, P, Q, ar, as, at, au, o, av, k, aw, ax int32
	var ay, az, aA, aB, aC, x, d, aD, bn, bo, bp, aE, bq, br, bs, p int32
	var aF, bt, bu, bv, bw, y, q, z, aG, aH, R, aI, bx, aJ, aK, e int32
	var f, aL, l, r, aM, aN, A, aO, aP, B, aQ, aR, s, C, by, bz int32
	var bA, D, aS, aT, E, aU, aV, aW, t int32
	var bB, aX int64
	_, _, _ = a4, be, bA
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	S = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[197])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[198])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bB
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
	T = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto m
	case 2:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 10020
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+104387, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	aW = m.G1
	Fn5516(m, aW+9980, 2629, aW+2659)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto d
	}
	aS = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aS {
		goto d
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aT
	if aT != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 10020
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	by = m.G13
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+104387, b+32)
	a = m.M
	goto c
z:
	s = h + 2
	goto b
A:
	s = h + 3
	goto b
f:
	ad = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[199])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[200])))
	if ae < 1 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bd != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[200]))) = ag
	j = *(*int32)(unsafe.Add(a, uint32(af+838996+ag<<2)+uint32(_consts[201])))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = aX
	*(*int64)(unsafe.Add(a, uint32(j))) = aX
	be = m.Env.PyObject_Init(m, j, w)
	a = m.M
	m.Env.PyObject_GC_Track(m, j)
	a = m.M
	c = j
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = N
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
C:
	an = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[202])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[203])))
	bh = *(*int32)(unsafe.Add(a, uint32(O)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bg, O, bh)
	a = m.M
	if n == 0 {
		goto D
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ao {
		g = n
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ao + 1
	g = n
o:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bm = m.G22
	if bl == bm {
		goto E
	}
	o = g
	av = b + 60
	k = 0
	aw = -2147483648
F:
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = Fn5509(m, o, av, aw)
	a = m.M
	if k == ax {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto p
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if ay != 0 {
		goto G
	}
	e = c
	f = 2631
a:
	aL = m.G1
	Fn5516(m, aL+9980, f, aL+2659)
	a = m.M
	l = 0
	r = e
q:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto r
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		t = l
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aQ {
		t = l
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aR
	if aR != 0 {
		t = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = l
	goto e
s:
	Y = (2 - l2) & 3
	if Y == 0 {
		L = l2
		goto H
	}
	J = l2
	K = b + 72 + l2<<2
	Z = Y
I:
	a7 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a7 == 0 {
		s = J
		goto b
	}
	aa = J + 1
	ab = Z + -1
	if ab != 0 {
		J = aa
		K = K + 4
		Z = ab
		goto I
	}
	L = aa
H:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = L
	i = b + 72 + L<<2
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 0 {
		s = h
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a9 != 0 {
		goto K
	}
	s = h + 1
	goto b
w:
	a5 = m.G1
	a6 = Fn5653(m, l3, T, b+56, b+72, l2, u, a5+10020)
	a = m.M
	if a6 < 0 {
		goto c
	}
	goto s
l:
	if l2 != 2 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	a0 = m.G1
	a1 = Fn5653(m, l3, T, b+56, b+72, l2, u, a0+10020)
	a = m.M
	if a1 < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto s
x:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
K:
	ba = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ba == 0 {
		goto z
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bb == 0 {
		goto A
	}
	ac = h + 4
	if ac != 2 {
		h = ac
		i = i + 16
		goto J
	}
	goto f
n:
	bf = *(*int32)(unsafe.Add(a, uint32(w)+152))
	ah = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, w, 0)
	a = m.M
	if ah != 0 {
		c = ah
		goto B
	}
	ai = 2629
	aj = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1073741823 < ak {
		e = aj
		f = ai
		goto a
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = ak + 1
	e = al
	f = ai
	goto a
D:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto t
	}
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ap, bj)
	a = m.M
	if bk != 0 {
		goto P
	}
	e = c
	f = 2631
	goto a
t:
	aq = Fn5519(m, O)
	a = m.M
	if aq != 0 {
		g = aq
		goto o
	}
	e = c
	f = 2631
	goto a
P:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
E:
	P = *(*int32)(unsafe.Add(a, uint32(g)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ar {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ar + 1
Q:
	as = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < as {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = as + 1
R:
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	o = P
	av = b + 56
	k = Q
	aw = 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	x = 2633
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		e = c
		f = x
		goto a
	}
	aD = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[191])))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[204])))
	bp = m.Env.PyDict_SetItem(m, d, bn, bo)
	a = m.M
	if bp < 0 {
		goto j
	}
	aE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[205])))
	br = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[206])))
	bs = m.Env.PyDict_SetItem(m, d, bq, br)
	a = m.M
	if bs < 0 {
		goto j
	}
	p = m.G1
	aF = 0
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[207])))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[208])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[202])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[209])))
	y = Fn5510(m, p+727724, aF, bt, c, bu, bv, bw)
	a = m.M
	if y == aF {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(y)+76)) = d
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
	if q == 1073741823 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = Fn5831(m, y, bc)
	a = m.M
	if z != 0 {
		goto S
	}
	e = c
	f = 2662
	goto a
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		e = c
		f = x
		goto a
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		e = c
		f = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = c
	f = x
	goto a
S:
	aG = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aI {
		l = R
		r = c
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aI + 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	l = bx
	r = c
	goto q
}
func Fn5863(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, bc, b, bd, K, L, ab, be, bf, n, A, bg, bh, bi, B, ac int32
	var i, c, ad, bj, bk, ae, C, bl, bm, bn, af, ag, ah, ai, D, bo int32
	var aj, N, d, E, e, g, bp, bq, ak, br, O, al, P, am, an, Q int32
	var R, ao, ap, bs, bt, bu, aq, ar, as, at, bv, q, bw, S, bx, au int32
	var by, T, bz, bA, bB, bC, bD, bE, bF, U, bG, t, av, aw, bH, bI int32
	var ax, bJ, ay, V, bK, u, az, aA, bL, bM, aB, bN, aC, f, aD, W int32
	var aE, aF, F, aG, aH, j, G, aI, aJ, aK, bO, X, bP, v, aL, aM int32
	var bQ, bR, bS, aN, h, bT, bU, Y, Z, aO, aP, aQ, aR, aS, w, r int32
	var aT, s, aU, aV, aW, aX, bV, aY, aZ, x, y, a0, a1, k, l, a2 int32
	var a3, H, I, a4, a5, o, a6, a7, a8, p, J, a9, ba, bb, z int32
	var bW int64
	_, _ = bi, bn
	aa = 0
	bc = m.G0
	b = bc - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aa
	bd = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[210])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bW
	if l3 == aa {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto b
	}
	if K == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 20925
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 104795
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, C+104387, b)
	a = m.M
b:
	bb = m.G1
	Fn5516(m, bb+20904, 2976, bb+2659)
	a = m.M
	z = 0
e:
	m.G0 = b + 64
	return z
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 0 {
		z = p
		goto e
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a9 {
		z = p
		goto e
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = ba
	if ba != 0 {
		z = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	z = p
	goto e
d:
	a8 = m.G1
	Fn5516(m, a8+20904, 2977, a8+2659)
	a = m.M
	p = 0
	goto f
g:
	if o == 0 {
		goto d
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a6 {
		goto d
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a7
	if a7 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto d
r:
	a4 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a4 {
		o = H
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a5
	if a5 != 0 {
		o = H
		goto g
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = H
	goto g
a:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		goto s
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if l == 0 {
		o = k
		goto g
	}
	H = k
	I = l
	goto r
i:
	e = 0
	g = N
j:
	if E != 0 {
		goto D
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G37
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != bq {
		goto E
	}
	if ak <= g {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(d)+12))
	O = *(*int32)(unsafe.Add(a, uint32(br+g<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al < 1073741824 {
		an = al
		Q = O
		goto t
	}
	R = O
u:
	j = R
	G = g + 1
F:
	if e == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aK = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[202])))
	X = *(*int32)(unsafe.Add(a, uint32(aK)+uint32(_consts[211])))
	bP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bO, X, bP)
	a = m.M
	if v == 0 {
		goto G
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		h = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aL + 1
	h = v
v:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bU = m.G22
	if bT == bU {
		goto H
	}
	aS = -2147483647
	w = h
	r = 0
	aT = b + 60
I:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = r
	s = Fn5509(m, w, aT, aS)
	a = m.M
	if r == 0 {
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aU {
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aV
	if aV != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
l:
	aW = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aW {
		goto w
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aX
	if aX != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	if s == 0 {
		goto m
	}
	bV = m.Env.PyDict_SetItem(m, c, s, j)
	a = m.M
	if bV == 0 {
		goto J
	}
	x = s
	y = j
x:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		k = x
		l = d
		goto a
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		k = x
		l = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	l = d
	goto a
K:
	ai = 0
	D = m.Env.PyObject_GetIter(m, i)
	a = m.M
	if D != 0 {
		goto L
	}
	k = ai
	l = 0
	goto a
M:
	*(*int32)(unsafe.Add(a, uint32(i))) = ae + 1
	ah = 0
	N = ah
	d = i
	E = ah
	goto i
N:
	if n == 0 {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < af {
		goto b
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ag
	if ag != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	goto b
n:
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		goto d
	}
	ad = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bj = m.G37
	if ad == bj {
		goto O
	}
	bk = m.G32
	if ad != bk {
		goto K
	}
O:
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if ae <= 1073741823 {
		goto M
	}
	N = 0
	d = i
	E = 0
	goto i
p:
	if l2 != 1 {
		goto C
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = B
	i = B
	goto n
q:
	be = m.G1
	bf = Fn5653(m, l3, l1+l2<<2, b+56, b+52, l2, K, be+20925)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bf < 0 {
		goto N
	}
	if l2 != 0 {
		i = n
		goto n
	}
	if n != 0 {
		i = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 20925
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104795
	bg = m.G13
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, A+104387, b+32)
	a = m.M
	goto b
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = L
	goto q
L:
	bo = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bo)+112))
	if aj == 0 {
		k = ai
		l = D
		goto a
	}
	N = -1
	d = D
	E = aj
	goto i
R:
	x = 0
	y = j
	goto x
S:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto y
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	F = m.Env.PySequence_List(m, f)
	a = m.M
	if F != 0 {
		goto T
	}
	H = 0
	I = f
	goto r
U:
	W = 0
	if e == W {
		k = W
		l = d
		goto a
	}
	x = W
	y = e
	goto x
h:
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto z
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if e == 0 {
		goto o
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto o
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	if at != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	bv = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[212])))
	if q == 0 {
		goto V
	}
	bw = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[213])))
	if S == 4 {
		goto W
	}
	switch S + -128 {
	case 0:
		goto X
	case 1:
		goto Y
	case 2:
		goto Z
	default:
	}
	switch S + -1 {
	case 0:
		goto aa
	default:
	case 2:
		goto ab
	}
Y:
	U = m.G1
	bG = m.G0
	t = bG - 16
	m.G0 = t
	av = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[214])))
	if av != 0 {
		ax = av
		goto ac
	}
	aw = 0
	bH = Fn5777(m, U+839160)
	a = m.M
	if bH < aw {
		ay = aw
		goto ad
	}
	bI = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[214])))
	ax = bI
ac:
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 0
	bJ = Fn5509(m, ax, t+12, -2147483647)
	a = m.M
	ay = bJ
ad:
	m.G0 = t + 16
	f = ay
c:
	if f != 0 {
		goto S
	}
	aD = 0
	k = aD
	l = aD
	goto a
D:
	ao = m.T0[E].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if ao != 0 {
		j = ao
		G = g
		goto F
	}
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto h
	}
	bs = m.G27
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = Fn5540(m, ap, bt)
	a = m.M
	if bu == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
t:
	*(*int32)(unsafe.Add(a, uint32(Q))) = an + 1
	R = Q
	goto u
E:
	if ak <= g {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+16+g<<2)))
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < am {
		R = P
		goto u
	}
	an = am
	Q = P
	goto t
V:
	V = m.G1
	bK = m.G0
	u = bK - 16
	m.G0 = u
	az = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[214])))
	if az != 0 {
		aB = az
		goto ae
	}
	aA = 0
	bL = Fn5777(m, V+839160)
	a = m.M
	if bL < aA {
		aC = aA
		goto af
	}
	bM = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[214])))
	aB = bM
ae:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 0
	bN = Fn5509(m, aB, u+12, -2147483647)
	a = m.M
	aC = bN
af:
	m.G0 = u + 16
	f = aC
	goto c
aa:
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[104])))
	bF = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, bE)
	a = m.M
	f = bF
	goto c
ab:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[104])))
	bC = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, bB, 0)
	a = m.M
	f = bC
	goto c
Z:
	T = 0
	bz = m.T0[q].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, T, T, T)
	a = m.M
	f = bz
	goto c
X:
	au = 0
	by = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, au, au)
	a = m.M
	f = by
	goto c
W:
	bx = m.T0[q].(func(*base.Module, int32, int32) int32)(m, c, 0)
	a = m.M
	f = bx
	goto c
T:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		p = F
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		p = F
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = F
	goto f
m:
	goto R
G:
	aM = m.Env.PyErr_Occurred(m)
	a = m.M
	if aM == 0 {
		goto ag
	}
	bQ = m.G17
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aM, bR)
	a = m.M
	if bS == 0 {
		goto m
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ag:
	aN = Fn5519(m, X)
	a = m.M
	if aN == 0 {
		goto m
	}
	h = aN
	goto v
H:
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aO {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aO + 1
ah:
	aP = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aP {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aP + 1
ai:
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto A
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	aS = 2
	w = Y
	r = Z
	aT = b + 56
	goto I
J:
	aY = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aY {
		e = j
		g = G
		goto j
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aZ
	if aZ != 0 {
		e = j
		g = G
		goto j
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	e = j
	g = G
	goto j
}
func Fn5878(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a2, b, a3, F, G, T, a4, a5, j, t, a6, a7, a8, u, U int32
	var v, a9, h, ba, H, k, bb, V, I, w, bc, bd, be, W, X, Y int32
	var J, Z, bf, x, c, d, aa, bg, K, bh, o, ab, ac, bi, bj, bk int32
	var ad, e, bl, ae, bm, af, bn, bo, g, y, ag, bp, bq, L, N, ah int32
	var ai, aj, ak, al, p, n, am, br, bs, q, an, ao, ap, aq, ar, z int32
	var as, at, au, av, aw, ax, ay, r, bt, l, i, bu, az, bv, bw, bx int32
	var by, bz, O, aA, aB, P, bA, aC, Q, aD, bB, bC, R, bD, A, aE int32
	var B, aF, aG, aH, C, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, D int32
	var aS, aT, aU, aV, aW, aX, aY, f, E, aZ, a0, a1, s int32
	var bE int64
	_, _ = a8, be
	S = 0
	a2 = m.G0
	b = a2 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	a3 = m.G1
	bE = *(*int64)(unsafe.Add(a, uint32(a3)+uint32(_consts[215])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == S {
		goto r
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 44226
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 104795
	bc = m.G13
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, w+104387, b)
	a = m.M
b:
	a1 = m.G1
	Fn5516(m, a1+44205, 3239, a1+2659)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
a:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		s = f
		goto e
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		s = f
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		s = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	s = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(h)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = x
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
h:
	if c == 0 {
		goto i
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto i
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aY = m.G1
	Fn5516(m, aY+44205, 3244, aY+2659)
	a = m.M
	f = 0
	goto a
d:
	aO = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if 1073741823 < aP {
		f = aO
		goto a
	}
	aQ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aP + 1
	f = aQ
	goto a
t:
	aa = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[202])))
	K = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[216])))
	bh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bg, K, bh)
	a = m.M
	if o == 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ab {
		e = o
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ab + 1
	e = o
u:
	bl = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[217])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if af == 0 {
		goto D
	}
	bn = m.T0[af].(func(*base.Module, int32, int32) int32)(m, e, ae)
	a = m.M
	g = bn
E:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == 0 {
		goto F
	}
	if 1073741823 < y {
		goto v
	}
	ag = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	bp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G22
	if bp == bq {
		goto G
	}
	al = -2147483646
	p = g
	n = 0
	am = b + 68
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bs
	q = Fn5509(m, p, am, al)
	a = m.M
	if n == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < an {
		goto k
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ao
	if ao != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto w
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if q == 0 {
		goto c
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)+92))
	z = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = x
	if z == 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < as {
		goto l
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = at
	if at != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	if c == 0 {
		goto m
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto m
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
m:
	if d == 0 {
		f = q
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		f = q
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		f = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
I:
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = Y + 1
J:
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
K:
	bf = m.Env.PyException_GetTraceback(m, k)
	a = m.M
	x = k
	c = J
	d = bf
	goto t
L:
	if j == 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
n:
	a9 = m.G5
	if v == a9 {
		goto d
	}
	h = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ba = *(*int32)(unsafe.Add(a, uint32(h)+92))
	H = ba
M:
	k = *(*int32)(unsafe.Add(a, uint32(H)))
	if k == 0 {
		goto N
	}
	bb = m.G5
	if k != bb {
		goto I
	}
N:
	V = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if V != 0 {
		H = V
		goto M
	}
	I = 0
	x = I
	c = I
	d = I
	goto t
r:
	if l2 != 1 {
		goto B
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u
	v = u
	goto n
s:
	a4 = m.G1
	a5 = Fn5653(m, l3, l1+l2<<2, b+64, b+60, l2, F, a4+44226)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a5 < 0 {
		goto L
	}
	if l2 != 0 {
		v = j
		goto n
	}
	if j != 0 {
		v = j
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 44226
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 104795
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, t+104387, b+32)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto s
c:
	r = *(*int32)(unsafe.Add(a, uint32(h)+88))
	bt = m.G4
	if r == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(r)+4))
	i = *(*int32)(unsafe.Add(a, uint32(bt)))
	if l != i {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = 0
	B = r
R:
	aF = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	aH = *(*int32)(unsafe.Add(a, uint32(h)+92))
	C = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = x
	if C == 0 {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aI {
		goto p
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aJ
	if aJ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
p:
	if c == 0 {
		goto q
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto q
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if d == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto d
C:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	bi = m.G17
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ac, bj)
	a = m.M
	if bk == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn5519(m, K)
	a = m.M
	if ad == 0 {
		goto c
	}
	e = ad
	goto u
D:
	bo = m.Env.PyObject_GetAttr(m, e, ae)
	a = m.M
	g = bo
	goto E
F:
	if 1073741823 < y {
		goto c
	}
	ay = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ay
	if ay != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto c
G:
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
T:
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
U:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto x
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	al = 3
	p = L
	n = N
	am = b + 64
	goto H
Q:
	bu = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if az&67108864 == 0 {
		goto V
	}
	bv = Fn5692(m, l, i)
	a = m.M
	R = bv
y:
	if R == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(h)+88))
	A = bD
z:
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = aE
	if A == aE {
		goto o
	}
	B = A
	goto R
V:
	bw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if -1 < bx {
		goto g
	}
	if -1 < az {
		goto g
	}
	by = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if by&1073741824 == 0 {
		goto g
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+87)))
	if bz&64 == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+172))
	if O == 0 {
		goto W
	}
	aA = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aA < 1 {
		goto f
	}
	aB = aA
	P = O + 16
X:
	bA = *(*int32)(unsafe.Add(a, uint32(P)))
	if bA == i {
		A = r
		goto z
	}
	aC = aB + -1
	if aC == 0 {
		goto f
	}
	aB = aC
	P = P + 4
	goto X
g:
	bC = m.Env.PyErr_GivenExceptionMatches(m, l, i)
	a = m.M
	R = bC
	goto y
W:
	Q = l
Y:
	if Q == 0 {
		goto Z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(Q)+128))
	if aD != i {
		Q = aD
		goto Y
	}
	A = r
	goto z
Z:
	bB = m.G19
	R = base.B2i32(i == bB)
	goto y
}
func Fn5978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, N, aU, r, O, A, P, B, Q, aV, aW, C, R, D, S int32
	var s, aX, aY, aZ, a0, a1, T, E, F, U, a2, V, W, G, g, h int32
	var a3, a4, a5, a6, X, Y, a7, i, a8, H, a9, n, Z, aa, ba, bb int32
	var bc, ab, c, bd, ac, be, ad, bf, bg, j, bh, bi, I, J, ae, af int32
	var ag, ah, ai, k, o, aj, d, ak, al, am, an, ao, ap, aq, bj, bk int32
	var e, ar, K, as, at, au, bl, av, bm, aw, bn, bo, f, t, ax, bp int32
	var ay, bq, az, br, bs, aA, u, aB, aC, aD, aE, aF, aG, aH, aI, L int32
	var aJ, l, v, aK, aL, w, aM, aN, p, x, bt, bu, bv, y, aO, aP int32
	var z, aQ, aR, aS, q int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+104387, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aS = m.G1
	Fn5905(m, aS+75741, 162, aS+1278)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+104387, b+32)
	a = m.M
	goto c
y:
	p = g + 2
	goto b
z:
	p = g + 3
	goto b
f:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[221])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[222])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a8, H, a9)
	a = m.M
	if n == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
n:
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[223])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ad == 0 {
		goto B
	}
	bf = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	j = bf
C:
	if j == 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G22
	if bh == bi {
		goto E
	}
	ai = b + 60
	k = 0
	o = c
	aj = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn5898(m, o, ai, aj)
	a = m.M
	if k == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	K = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		at = K
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto i
	}
	at = as
H:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	bl = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[225])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aw == 0 {
		goto I
	}
	bn = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	f = bn
J:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto K
	}
	if 1073741823 < t {
		goto q
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[225])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if az == 0 {
		goto L
	}
	br = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, i, ay, f)
	a = m.M
	aA = br
M:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA < 0 {
		goto N
	}
	if 1073741823 < u {
		goto r
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		l = aC
		goto s
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	l = aE
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = l
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		q = l
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto e
t:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	U = T
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		p = E
		goto b
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto P
	}
	G = V
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = G
	h = b + 72 + G<<2
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 0 {
		p = g
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a4 != 0 {
		goto R
	}
	p = g + 1
	goto b
v:
	a0 = m.G1
	a1 = Fn5962(m, l3, O, b+56, b+72, l2, r, a0+77019)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aV = m.G1
	aW = Fn5962(m, l3, O, b+56, b+72, l2, r, aV+77019)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto m
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a5 == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a6 == 0 {
		goto z
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto Q
	}
	goto f
a:
	aJ = m.G1
	Fn5905(m, aJ+75741, 163, aJ+1278)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn5908(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto n
B:
	bg = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	j = bg
	goto C
k:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
D:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	L = c
	goto k
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
X:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = b + 56
	k = J
	o = I
	aj = 2
	goto F
I:
	bo = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	f = bo
	goto J
N:
	if 1073741823 < u {
		goto a
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		L = f
		goto k
	}
	goto a
K:
	if 1073741823 < t {
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF == 0 {
		L = e
		goto k
	}
	goto a
L:
	bs = m.Env.PyObject_SetAttr(m, i, ay, f)
	a = m.M
	aA = bs
	goto M
}
func Fn6028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, N, aU, r, O, A, P, B, Q, aV, aW, C, R, D, S int32
	var s, aX, aY, aZ, a0, a1, T, E, F, U, a2, V, W, G, g, h int32
	var a3, a4, a5, a6, X, Y, a7, i, a8, H, a9, n, Z, aa, ba, bb int32
	var bc, ab, c, bd, ac, be, ad, bf, bg, j, bh, bi, I, J, ae, af int32
	var ag, ah, ai, k, o, aj, d, ak, al, am, an, ao, ap, aq, bj, bk int32
	var e, ar, K, as, at, au, bl, av, bm, aw, bn, bo, f, t, ax, bp int32
	var ay, bq, az, br, bs, aA, u, aB, aC, aD, aE, aF, aG, aH, aI, L int32
	var aJ, l, v, aK, aL, w, aM, aN, p, x, bt, bu, bv, y, aO, aP int32
	var z, aQ, aR, aS, q int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	N = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[219])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto l
	}
	O = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto m
	case 2:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 21106
	aX = m.G13
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+104387, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	aS = m.G1
	Fn5905(m, aS+75696, 392, aS+1278)
	a = m.M
	q = 0
e:
	m.G0 = b + 80
	return q
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+104387, b+32)
	a = m.M
	goto c
y:
	p = g + 2
	goto b
z:
	p = g + 3
	goto b
f:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[221])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[222])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a8, H, a9)
	a = m.M
	if n == 0 {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		c = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	c = n
n:
	bd = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[223])))
	be = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ad == 0 {
		goto B
	}
	bf = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, i, ac)
	a = m.M
	j = bf
C:
	if j == 0 {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G22
	if bh == bi {
		goto E
	}
	ai = b + 60
	k = 0
	o = c
	aj = -2147483647
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	d = Fn5898(m, o, ai, aj)
	a = m.M
	if k == 0 {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto h
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ao {
		goto p
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ap
	if ap != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
p:
	if d == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	e = m.Env.PyObject_VectorcallMethod(m, bk, b+56, int32(-2147483646), int32(0))
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ar {
		goto i
	}
	K = ar + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	if K != 0 {
		at = K
		goto H
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto i
	}
	at = as
H:
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		goto a
	}
	bl = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[225])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aw == 0 {
		goto I
	}
	bn = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, e, av)
	a = m.M
	f = bn
J:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto K
	}
	if 1073741823 < t {
		goto q
	}
	ax = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[225])))
	bq = *(*int32)(unsafe.Add(a, uint32(i)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bq)+76))
	if az == 0 {
		goto L
	}
	br = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, i, ay, f)
	a = m.M
	aA = br
M:
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if aA < 0 {
		goto N
	}
	if 1073741823 < u {
		goto r
	}
	aB = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	aC = m.G5
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if 1073741823 < aD {
		l = aC
		goto s
	}
	aE = m.G5
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	l = aE
s:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		q = l
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		q = l
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		q = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	q = l
	goto e
t:
	T = (2 - l2) & 3
	if T == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	U = T
P:
	a2 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a2 == 0 {
		p = E
		goto b
	}
	V = E + 1
	W = U + -1
	if W != 0 {
		E = V
		F = F + 4
		U = W
		goto P
	}
	G = V
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	g = G
	h = b + 72 + G<<2
Q:
	a3 = *(*int32)(unsafe.Add(a, uint32(h)))
	if a3 == 0 {
		p = g
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if a4 != 0 {
		goto R
	}
	p = g + 1
	goto b
v:
	a0 = m.G1
	a1 = Fn5962(m, l3, O, b+56, b+72, l2, r, a0+77019)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto t
l:
	if l2 != 2 {
		goto x
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aV = m.G1
	aW = Fn5962(m, l3, O, b+56, b+72, l2, r, aV+77019)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
w:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto m
R:
	a5 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a5 == 0 {
		goto y
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a6 == 0 {
		goto z
	}
	X = g + 4
	if X != 2 {
		g = X
		h = h + 16
		goto Q
	}
	goto f
a:
	aJ = m.G1
	Fn5905(m, aJ+75696, 393, aJ+1278)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G17
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn5908(m, H)
	a = m.M
	if ab == 0 {
		goto a
	}
	c = ab
	goto n
B:
	bg = m.Env.PyObject_GetAttr(m, i, ac)
	a = m.M
	j = bg
	goto C
k:
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto a
D:
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto a
	}
	L = c
	goto k
E:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
X:
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
Y:
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	ai = b + 56
	k = J
	o = I
	aj = 2
	goto F
I:
	bo = m.Env.PyObject_GetAttr(m, e, av)
	a = m.M
	f = bo
	goto J
N:
	if 1073741823 < u {
		goto a
	}
	aG = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG == 0 {
		L = f
		goto k
	}
	goto a
K:
	if 1073741823 < t {
		goto a
	}
	aF = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aF
	if aF == 0 {
		L = e
		goto k
	}
	goto a
L:
	bs = m.Env.PyObject_SetAttr(m, i, ay, f)
	a = m.M
	aA = bs
	goto M
}
func Fn6572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aU, b, O, aV, t, P, A, Q, B, R, aW, aX, C, S, D, T int32
	var u, aY, aZ, a0, a1, a2, U, E, F, V, a3, W, X, G, i, j int32
	var a4, a5, a6, a7, Y, a8, Z, e, H, a9, aa, ba, bb, c, ab, bc int32
	var l, bd, be, I, bf, bg, bh, bi, f, bj, bk, bl, bm, bn, J, ac int32
	var ad, n, ae, af, ag, bo, K, bp, o, ah, ai, bq, br, bs, aj, ak int32
	var al, am, an, d, ao, ap, bt, bu, p, aq, ar, bv, bw, L, N, as int32
	var at, au, av, aw, k, q, ax, ay, az, aA, aB, aC, aD, aE, aF, aG int32
	var aH, aI, aJ, g, aK, h, v, aL, aM, w, aN, aO, r, x, bx, by int32
	var bz, y, aP, aQ, z, aR, aS, aT, s int32
	var bA int64
	_, _ = a0, bz
	aU = m.G0
	b = aU - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aV
	bA = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[227])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bA
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto m
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto n
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 55715
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	aY = m.G13
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, u+104387, b)
	a = m.M
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	aT = m.G1
	Fn6406(m, aT+55700, 1753, aT+1553)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 55715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 21106
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, x+104387, b+32)
	a = m.M
	goto c
D:
	r = i + 2
	goto b
E:
	r = i + 3
	goto b
f:
	a8 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[228])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if aa == 0 {
		goto F
	}
	ba = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, H, Z)
	a = m.M
	c = ba
G:
	ab = 1756
	if c == 0 {
		g = ab
		goto a
	}
	bc = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[229])))
	bd = m.G5
	if l != bd {
		goto H
	}
	be = m.G5
	if c != be {
		goto g
	}
	n = 1
h:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	if n == 0 {
		goto I
	}
	ag = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[230])))
	K = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[231])))
	bp = *(*int32)(unsafe.Add(a, uint32(K)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bo, K, bp)
	a = m.M
	if o == 0 {
		goto J
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		d = o
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ah + 1
	d = o
p:
	ao = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ao {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ao + 1
K:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ap
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[232])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	p = m.Env.PyObject_VectorcallMethod(m, bu, b+56, int32(-2147483647), ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto q
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	if p == 0 {
		goto L
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G22
	if bv == bw {
		goto M
	}
	aw = b + 60
	k = 0
	q = d
	ax = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	ay = Fn6392(m, q, aw, ax)
	a = m.M
	if k == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aB = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aB {
		goto r
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aC
	if aC != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
r:
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if ay != 0 {
		h = ay
		goto k
	}
	g = 1759
a:
	aK = m.G1
	Fn6406(m, aK+55700, g, aK+1553)
	a = m.M
	h = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto l
	}
	aL = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aL {
		goto l
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aM
	if aM != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if w == 0 {
		s = h
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		s = h
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		s = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	s = h
	goto e
t:
	U = (2 - l2) & 3
	if U == 0 {
		G = l2
		goto O
	}
	E = l2
	F = b + 72 + l2<<2
	V = U
P:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if a3 == 0 {
		r = E
		goto b
	}
	W = E + 1
	X = V + -1
	if X != 0 {
		E = W
		F = F + 4
		V = X
		goto P
	}
	G = W
O:
	if uint32(l2+1) < 3 {
		goto f
	}
	i = G
	j = b + 72 + G<<2
Q:
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a4 == 0 {
		r = i
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a5 != 0 {
		goto R
	}
	r = i + 1
	goto b
A:
	a1 = m.G1
	a2 = Fn6510(m, l3, P, b+56, b+72, l2, t, a1+55715)
	a = m.M
	if a2 < 0 {
		goto c
	}
	goto t
m:
	if l2 != 2 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto f
n:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	aW = m.G1
	aX = Fn6510(m, l3, P, b+56, b+72, l2, t, aW+55715)
	a = m.M
	if aX < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
B:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	goto n
R:
	a6 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a6 == 0 {
		goto D
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a7 == 0 {
		goto E
	}
	Y = i + 4
	if Y != 2 {
		i = Y
		j = j + 16
		goto Q
	}
	goto f
F:
	bb = m.Env.PyObject_GetAttr(m, H, Z)
	a = m.M
	c = bb
	goto G
u:
	m.Env.X_Py_Dealloc(m, aI)
	a = m.M
	g = aJ
	goto a
v:
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		g = ab
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	an = 1756
	if am == 0 {
		aI = c
		aJ = an
		goto u
	}
	g = an
	goto a
g:
	f = m.Env.PyObject_RichCompare(m, c, l, int32(2))
	a = m.M
	if f == 0 {
		goto v
	}
	bj = m.G12
	if f == bj {
		goto w
	}
	bk = m.G11
	if f == bk {
		goto w
	}
	bl = m.G5
	if f != bl {
		goto W
	}
w:
	bm = m.G12
	J = base.B2i32(f == bm)
X:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		goto x
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if J < 0 {
		goto v
	}
	n = J
	goto h
H:
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G23
	if I == bf {
		goto g
	}
	bg = m.G24
	if I != bg {
		goto Y
	}
	if c != l {
		goto g
	}
	n = 1
	goto h
Y:
	bh = m.G25
	if I != bh {
		goto g
	}
	if c == l {
		n = 1
		goto h
	}
	bi = m.Env.PyUnicode_Equal(m, c, l)
	a = m.M
	n = base.B2i32(bi != 0)
	goto h
W:
	bn = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	J = bn
	goto X
I:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		h = e
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
	h = e
	goto k
J:
	ai = m.Env.PyErr_Occurred(m)
	a = m.M
	if ai == 0 {
		goto y
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ai, br)
	a = m.M
	if bs != 0 {
		goto Z
	}
	g = 1759
	goto a
y:
	aj = Fn6409(m, K)
	a = m.M
	if aj != 0 {
		d = aj
		goto p
	}
	g = 1759
	goto a
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto y
L:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if aF <= 1073741823 {
		goto aa
	}
	g = 1759
	goto a
M:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = as + 1
ab:
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = at + 1
ac:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto z
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aw = b + 56
	k = N
	q = L
	ax = 2
	goto N
aa:
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	aH = 1759
	if aG != 0 {
		g = aH
		goto a
	}
	aI = d
	aJ = aH
	goto u
}
func Fn7923(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, a4, b, C, D, E, U, F, V, G, W, H, X, I, Y, J int32
	var a5, a6, Z, a7, aa, a8, ab, g, ac, a9, l, ad, h, ba, K, bb int32
	var L, bc, n, ae, af, o, ag, N, O, P, ah, Q, ai, R, aj, bd int32
	var ak, be, al, S, bf, p, am, i, bg, an, ao, bh, bi, bj, d, e int32
	var bk, ap, aq, ar, c, bl, as, bm, bn, at, au, bo, av, bp, aw, bq int32
	var br, ax, bs, ay, bt, az, bu, bv, aA, bw, aB, bx, aC, by, bz, aD int32
	var aE, aF, aG, q, aH, f, r, aI, aJ, s, aK, aL, t, aM, aN, u int32
	var aO, aP, v, aQ, aR, T, w, bA, bB, bC, x, aS, aT, y, aU, aV int32
	var z, aW, aX, A, aY, aZ, B, a0, a1, a2, j int32
	var a3, bD, bE, bF int64
	_, _, _ = bg, bj, bC
	k = 0
	a4 = m.G0
	b = a4 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	a3 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a3
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a3
	C = m.G1
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[233])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[234])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[235])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
	if l3 == k {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 21106
	bg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	an = i + 4536
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto B
	}
	ao = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, i+104387, b)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if y == 0 {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if z == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto f
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if A == 0 {
		goto g
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		goto g
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if B == 0 {
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a0 {
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a1
	if a1 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a2 = m.G1
	Fn7795(m, a2+76362, 154, a2+1337)
	a = m.M
	j = 0
c:
	m.G0 = b + 128
	return j
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if x == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = T
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 21106
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, w+104387, b+32)
	a = m.M
	goto d
a:
	bk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[237])))
	aq = *(*int32)(unsafe.Add(a, uint32(b)+104))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bl)+76))
	if as == 0 {
		goto D
	}
	bm = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, ar)
	a = m.M
	at = bm
E:
	au = 0
	if au <= at {
		goto F
	}
	q = 161
j:
	aH = m.G1
	Fn7795(m, aH+76362, q, aH+1337)
	a = m.M
	f = au
u:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto m
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto m
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto n
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto n
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		j = f
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		j = f
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		j = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	j = f
	goto c
o:
	switch l2 + -3 {
	case 0:
		N = k
		O = 0
		goto v
	case 1:
		af = k
		goto w
	case 2:
		goto G
	default:
		goto y
	}
p:
	J = 0
	a5 = m.G1
	a6 = Fn7900(m, l3, l1+l2<<2, b+64, J, b+96, l2, D, a5+77019, J)
	a = m.M
	if a6 < J {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if Z != 0 {
		g = Z
		goto H
	}
	a7 = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < aa {
		goto I
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = aa + 1
I:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ab
	g = ab
H:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if ac != 0 {
		h = ac
		goto J
	}
	a9 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[236])))
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ad {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ad + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	h = l
J:
	if 2 < uint32(l2) {
		d = h
		e = g
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if ba != 0 {
		goto L
	}
	T = l2
	goto i
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	goto q
s:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	goto r
t:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	goto s
x:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	goto t
L:
	K = l2 + 1
	if K == 3 {
		d = h
		e = g
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+96+K<<2)))
	if bb == 0 {
		T = K
		goto i
	}
	L = l2 + 2
	if L == 3 {
		d = h
		e = g
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bc == 0 {
		T = L
		goto i
	}
	d = h
	e = g
	goto a
v:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ah {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ah + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	if O != 0 {
		S = O
		goto U
	}
	bd = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < ak {
		goto V
	}
	be = m.G5
	*(*int32)(unsafe.Add(a, uint32(be))) = ak + 1
V:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = al
	S = al
U:
	if N != 0 {
		d = N
		e = S
		goto a
	}
	bf = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[236])))
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = am + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	d = p
	e = S
	goto a
w:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = o
	N = af
	O = o
	goto v
G:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ae {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ae + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = n
	af = n
	goto w
z:
	an = i + 5039
	goto A
B:
	ao = 3
	goto C
D:
	bn = m.Env.PyObject_SetAttr(m, c, ap, ar)
	a = m.M
	at = bn
	goto E
F:
	bo = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[238])))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bp)+76))
	if aw == 0 {
		goto Z
	}
	bq = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, c, av, aq)
	a = m.M
	ax = bq
aa:
	if 0 <= ax {
		goto ab
	}
	q = 162
	goto j
Z:
	br = m.Env.PyObject_SetAttr(m, c, av, aq)
	a = m.M
	ax = br
	goto aa
ab:
	bs = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[239])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bt)+76))
	if az == 0 {
		goto ac
	}
	bu = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, c, ay, e)
	a = m.M
	aA = bu
ad:
	if 0 <= aA {
		goto ae
	}
	q = 163
	goto j
ac:
	bv = m.Env.PyObject_SetAttr(m, c, ay, e)
	a = m.M
	aA = bv
	goto ad
ae:
	bw = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[240])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if aC == 0 {
		goto af
	}
	by = m.T0[aC].(func(*base.Module, int32, int32, int32) int32)(m, c, aB, d)
	a = m.M
	aD = by
ag:
	if 0 <= aD {
		goto ah
	}
	q = 164
	goto j
af:
	bz = m.Env.PyObject_SetAttr(m, c, aB, d)
	a = m.M
	aD = bz
	goto ag
ah:
	aE = m.G5
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < aF {
		f = aE
		goto u
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(aG))) = aF + 1
	f = aG
	goto u
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, T, aZ, t, U, C, V, D, W, E, a0, a1, F, X, G int32
	var Y, u, a2, a3, a4, H, a5, a6, Z, I, J, aa, a7, ab, ac, K int32
	var h, i, a8, a9, ba, bb, ad, ae, v, bc, bd, L, be, k, af, ag int32
	var bf, bg, bh, ah, e, bi, bj, N, O, ai, aj, ak, al, l, am, j int32
	var an, ao, c, ap, aq, ar, as, bk, bl, bm, bn, at, au, f, av, aw int32
	var bo, P, bp, n, ax, ay, bq, br, bs, Q, bt, az, R, o, aA, aB int32
	var aC, aD, aE, bu, S, bv, p, aF, aG, bw, bx, by, aH, g, aI, aJ int32
	var aK, bz, bA, q, aL, w, aM, aN, aO, d, x, aP, aQ, y, aR, aS int32
	var r, z, bB, bC, bD, A, aT, aU, B, aV, aW, aX, s int32
	var bE int64
	_, _ = a4, bD
	aY = m.G0
	b = aY - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[241])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[242])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bE
	if l3 == 0 {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto l
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto m
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 40781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 21106
	a2 = m.G13
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+104387, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		goto h
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto h
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	aX = m.G1
	Fn8287(m, aX+40762, 1252, aX+1665)
	a = m.M
	s = 0
f:
	m.G0 = b + 80
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 40781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 21106
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+104387, b+32)
	a = m.M
	goto d
C:
	r = h + 2
	goto c
D:
	r = h + 3
	goto c
g:
	ae = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[243])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[244])))
	be = *(*int32)(unsafe.Add(a, uint32(L)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bd, L, be)
	a = m.M
	if k == 0 {
		goto E
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < af {
		e = k
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = af + 1
	e = k
n:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bj = m.G22
	if bi == bj {
		goto F
	}
	l = e
	am = b + 60
	j = 0
	an = -2147483647
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	ao = 0
	c = Fn8274(m, l, am, an, ao)
	a = m.M
	if j == ao {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto o
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	bk = m.G12
	if c == bk {
		goto p
	}
	bl = m.G11
	if c == bl {
		goto p
	}
	bm = m.G5
	if c != bm {
		goto H
	}
p:
	bn = m.G12
	au = base.B2i32(c == bn)
I:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if au == 0 {
		goto J
	}
	if 1073741823 < f {
		goto q
	}
	av = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aw = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[243])))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[245])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if n == 0 {
		goto K
	}
	ax = *(*int32)(unsafe.Add(a, uint32(n)))
	if ax < 1073741824 {
		goto L
	}
	if v == n {
		goto j
	}
r:
	aE = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[243])))
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[246])))
	bv = *(*int32)(unsafe.Add(a, uint32(S)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bu, S, bv)
	a = m.M
	if p == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		g = p
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	g = p
s:
	aI = m.Env.PyObject_IsInstance(m, v, g)
	a = m.M
	if aI == -1 {
		w = g
		goto t
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	bz = m.G12
	bA = m.G11
	if aI != 0 {
		goto N
	}
	q = bz
O:
	aL = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aL {
		d = q
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aL + 1
	d = q
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto k
	}
	aP = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aP {
		goto k
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aQ
	if aQ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		s = d
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		s = d
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		s = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	s = d
	goto f
v:
	Z = (2 - l2) & 3
	if Z == 0 {
		K = l2
		goto P
	}
	I = l2
	J = b + 72 + l2<<2
	aa = Z
Q:
	a7 = *(*int32)(unsafe.Add(a, uint32(J)))
	if a7 == 0 {
		r = I
		goto c
	}
	ab = I + 1
	ac = aa + -1
	if ac != 0 {
		I = ab
		J = J + 4
		aa = ac
		goto Q
	}
	K = ab
P:
	if uint32(l2+1) < 3 {
		goto g
	}
	h = K
	i = b + 72 + K<<2
R:
	a8 = *(*int32)(unsafe.Add(a, uint32(i)))
	if a8 == 0 {
		r = h
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if a9 != 0 {
		goto S
	}
	r = h + 1
	goto c
z:
	H = 0
	a5 = m.G1
	a6 = Fn8405(m, l3, U, b+56, H, b+72, l2, t, a5+40781, H)
	a = m.M
	if a6 < H {
		goto d
	}
	goto v
l:
	if l2 != 2 {
		goto B
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = G
	goto g
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = 0
	a0 = m.G1
	a1 = Fn8405(m, l3, U, b+56, E, b+72, l2, t, a0+40781, E)
	a = m.M
	if a1 < E {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto v
A:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < V {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = V + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto m
S:
	ba = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if ba == 0 {
		goto C
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bb == 0 {
		goto D
	}
	ad = h + 4
	if ad != 2 {
		h = ad
		i = i + 16
		goto R
	}
	goto g
a:
	aO = m.G1
	Fn8287(m, aO+40762, 1253, aO+1665)
	a = m.M
	d = 0
	goto b
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto X
	}
	bf = m.G17
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ah = Fn8290(m, L)
	a = m.M
	if ah == 0 {
		goto a
	}
	e = ah
	goto n
F:
	N = *(*int32)(unsafe.Add(a, uint32(e)+8))
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
Y:
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
Z:
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	l = N
	am = b + 56
	j = O
	an = 2
	goto G
t:
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto a
H:
	at = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if at < 0 {
		w = c
		goto t
	}
	au = at
	goto I
j:
	aB = m.G11
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		d = aB
		goto b
	}
	aD = m.G11
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	d = aD
	goto b
x:
	if 1073741823 < R {
		goto y
	}
	aA = R + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	if v != o {
		goto r
	}
	goto j
L:
	az = ax + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	R = az
	o = n
	goto x
J:
	if 1073741823 < f {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	if f == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
K:
	ay = m.Env.PyErr_Occurred(m)
	a = m.M
	if ay == 0 {
		goto aa
	}
	bq = m.G17
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ay, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	Q = Fn8290(m, P)
	a = m.M
	if Q == 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bt
	o = Q
	goto x
y:
	if v != o {
		goto r
	}
	goto j
M:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto ab
	}
	bw = m.G17
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aG, bx)
	a = m.M
	if by == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aH = Fn8290(m, S)
	a = m.M
	if aH == 0 {
		goto a
	}
	g = aH
	goto s
N:
	q = bA
	goto O
}
func Fn8803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bk, d, bl, y, j, T, bm, bn, bo, U, bp, bq, V, W, z, br int32
	var X, b, F, Y, Z, g, bs, bt, aa, bu, G, ab, H, ac, I, ad int32
	var J, ae, af, bv, bw, bx, ag, ah, ai, aj, ak, al, am, A, an, ao int32
	var ap, by, K, bz, r, aq, ar, bA, bB, bC, as, c, at, bD, L, bE int32
	var s, au, av, bF, bG, bH, aw, f, bI, bJ, N, O, ax, ay, az, aA int32
	var t, k, aB, aC, bK, aD, h, aE, aF, aG, aH, B, aI, bL, P, bM int32
	var u, aJ, aK, bN, bO, bP, aL, l, bQ, bR, Q, R, aM, aN, aO, aP int32
	var v, aQ, n, aR, aS, e, aT, aU, aV, aW, aX, aY, aZ, a0, bS, bT int32
	var bU, bV, a1, a2, a3, a4, a5, bW, a6, bX, a7, bY, a8, bZ, b0, w int32
	var a9, C, D, E, o, p, x, q, ba, bb, bc, bd, be, bf, bg, bh int32
	var S, b1, bi, i, bj int32
	_ = bo
	bk = m.G0
	d = bk - 16
	m.G0 = d
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bl != 0 {
		bj = 0
		goto B
	}
	if l2 == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if j != 0 {
		goto C
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 99464
	bm = m.G35
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, T+5851, d)
	a = m.M
a:
	S = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == S {
		i = S
		goto b
	}
	bi = m.G1
	Fn8808(m)
	a = m.M
	Fn8637(m, bi+29050, 210, bi+2181)
	a = m.M
	i = S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn8648(m, l0)
	a = m.M
	bj = i
B:
	m.G0 = d + 16
	return bj
C:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = m.G37
	if U == bp {
		goto D
	}
	bq = m.G32
	if U != bq {
		goto E
	}
D:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		W = 0
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = V + 1
	W = 0
F:
	b = j
	F = W
	Y = 0
G:
	Z = d + 8
	g = Y
H:
	if F != 0 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bt = m.G37
	aa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bs != bt {
		goto J
	}
	if aa <= g {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = *(*int32)(unsafe.Add(a, uint32(bu+g<<2)))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if ab < 1073741824 {
		I = G
		ad = ab
		goto l
	}
	J = G
m:
	al = J
	am = g + 1
K:
	A = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = al
	if A == 0 {
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < an {
		goto f
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ao
	if ao != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	ap = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[247])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[248])))
	bz = *(*int32)(unsafe.Add(a, uint32(K)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, by, K, bz)
	a = m.M
	if r == 0 {
		goto L
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		c = r
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = aq + 1
	c = r
n:
	at = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[247])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[249])))
	bE = *(*int32)(unsafe.Add(a, uint32(L)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bD, L, bE)
	a = m.M
	if s == 0 {
		goto M
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < au {
		f = s
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = au + 1
	f = s
o:
	bI = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bJ = m.G22
	if bI == bJ {
		goto N
	}
	t = f
	k = 0
	aB = -2147483647
	aC = Z
O:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	bK = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bK
	aD = 0
	h = Fn8623(m, t, aC, aB, aD)
	a = m.M
	if k == aD {
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aE {
		goto g
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aF
	if aF != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
g:
	aG = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aG {
		goto p
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aH
	if aH != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
p:
	B = 0
	if h == B {
		C = c
		D = B
		E = b
		goto e
	}
	aI = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[247])))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[250])))
	bM = *(*int32)(unsafe.Add(a, uint32(P)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bL, P, bM)
	a = m.M
	if u == 0 {
		goto P
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aJ {
		l = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ + 1
	l = u
q:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bR = m.G22
	if bQ == bR {
		goto Q
	}
	v = c
	aQ = -2147483646
	n = 0
	aR = Z
R:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	aS = 0
	e = Fn8623(m, v, aR, aQ, aS)
	a = m.M
	if n == aS {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto r
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		goto s
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto t
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	if e == 0 {
		w = b
		goto c
	}
	bS = m.G12
	if e == bS {
		goto u
	}
	bT = m.G11
	if e == bT {
		goto u
	}
	bU = m.G5
	if e != bU {
		goto S
	}
u:
	bV = m.G12
	a3 = base.B2i32(e == bV)
T:
	a4 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a4 {
		goto v
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a5
	if a5 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	if a3 == 0 {
		g = am
		goto H
	}
	bW = m.G12
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < a6 {
		goto U
	}
	bX = m.G12
	*(*int32)(unsafe.Add(a, uint32(bX))) = a6 + 1
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = m.G12
	if 1073741823 < a7 {
		i = bY
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	bZ = m.G12
	if a8 != 0 {
		i = bZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b0 = m.G12
	i = b0
	goto b
i:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		goto w
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	if p == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	if q == 0 {
		goto a
	}
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	goto a
e:
	o = C
	p = D
	x = E
	q = 0
	goto i
c:
	a9 = 0
	C = a9
	D = a9
	E = w
	goto e
E:
	z = m.Env.PyObject_GetIter(m, j)
	a = m.M
	if z == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+4))
	X = *(*int32)(unsafe.Add(a, uint32(br)+112))
	if X == 0 {
		w = z
		goto c
	}
	b = z
	F = X
	Y = -1
	goto G
x:
	C = c
	D = 0
	E = b
	goto e
d:
	ag = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ag {
		goto y
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ah
	if ah != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
y:
	ai = m.G11
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		i = ai
		goto b
	}
	ak = m.G11
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	i = ak
	goto b
I:
	ae = m.T0[F].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ae != 0 {
		al = ae
		am = g
		goto K
	}
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto d
	}
	bv = m.G27
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn8661(m, af, bw)
	a = m.M
	if bx == 0 {
		w = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
l:
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
	J = I
	goto m
J:
	if aa <= g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(b+16+g<<2)))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		J = H
		goto m
	}
	I = H
	ad = ac
	goto l
L:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto V
	}
	bA = m.G17
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, ar, bB)
	a = m.M
	if bC == 0 {
		w = b
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	as = Fn8640(m, K)
	a = m.M
	if as == 0 {
		w = b
		goto c
	}
	c = as
	goto n
M:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto W
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, av, bG)
	a = m.M
	if bH == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aw = Fn8640(m, L)
	a = m.M
	if aw == 0 {
		goto x
	}
	f = aw
	goto o
N:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
X:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto z
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	t = N
	k = O
	aB = 2
	aC = d + 4
	goto O
P:
	aK = m.Env.PyErr_Occurred(m)
	a = m.M
	if aK == 0 {
		goto Z
	}
	bN = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aK, bO)
	a = m.M
	if bP == 0 {
		o = c
		p = B
		x = b
		q = h
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	aL = Fn8640(m, P)
	a = m.M
	if aL == 0 {
		o = c
		p = B
		x = b
		q = h
		goto i
	}
	l = aL
	goto q
Q:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aM {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aM + 1
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aN {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aN + 1
ab:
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
	v = Q
	aQ = 3
	n = R
	aR = d + 4
	goto R
S:
	a1 = 0
	a2 = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if a2 < a1 {
		C = a1
		D = e
		E = b
		goto e
	}
	a3 = a2
	goto T
}
func Fn9087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a1, b, d, K, L, f, N, O, P, a2, D, E, Q, R, S int32
	var a3, a4, T, a5, U, a6, V, t, W, F, G, X, a7, Y, Z, H int32
	var n, o, a8, a9, ba, bb, aa, I, ab, bc, ac, bd, ad, p, h, be int32
	var bf, bg, u, bh, bi, bj, v, ae, af, ag, w, J, bk, bl, bm, ah int32
	var ai, bn, bo, g, aj, ak, q, bp, al, bq, am, br, bs, c, an, ao int32
	var e, bt, ap, bu, bv, aq, bw, bx, by, bz, ar, x, as, at, au, av int32
	var aw, ax, bA, ay, bB, az, bC, bD, aA, aB, aC, aD, i, aE, aF, aG int32
	var aH, j, aI, r, y, aJ, aK, z, aL, aM, aN, aO, aP, aQ, aR, s int32
	var A, bE, bF, bG, B, aS, aT, C, aU, aV, aW, aX, aY, aZ, a0, k int32
	var bH int64
	_, _ = bj, bG
	l = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == l {
		k = l
		goto b
	}
	K = 1
	if K < l2 {
		goto y
	}
	L = K
z:
	f = m.Env.PyTuple_FromArray(m, l1+4, L+-1)
	a = m.M
	if f != 0 {
		goto A
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < N {
		k = l
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	if O == 0 {
		aR = l
		goto l
	}
	k = l
b:
	m.G0 = b + 80
	return k
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a0 = m.G1
	Fn8910(m, a0+75423, 426, a0+1306)
	a = m.M
	k = l
	goto b
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aS {
		goto c
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aT
	if aT != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 104795
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_Format(m, bF, A+104387, b+32)
	a = m.M
	goto h
B:
	s = n + 2
	goto d
C:
	s = n + 3
	goto d
l:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	k = aR
	goto b
A:
	P = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[251])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a2
	bH = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[252])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
	if l3 == 0 {
		goto o
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto h
	}
	if D == 0 {
		goto o
	}
	if l2 == 0 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = E
D:
	R = 1
	if l2 < R {
		goto F
	}
	S = R
G:
	a3 = m.G1
	a4 = Fn9038(m, l3, l1+l2<<2, b+64, d, b+56, S, D, a3+77019, 1)
	a = m.M
	if a4 < 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if T != 0 {
		t = T
		goto H
	}
	a5 = m.G5
	U = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < U {
		goto I
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = U + 1
I:
	V = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = V
	t = V
H:
	if 0 < l2 {
		p = t
		goto e
	}
	W = (1 - l2) & 3
	if W == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	X = W
K:
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a7 == 0 {
		s = F
		goto d
	}
	Y = F + 1
	Z = X + -1
	if Z != 0 {
		F = Y
		G = G + 4
		X = Z
		goto K
	}
	H = Y
J:
	if uint32(l2+2) < 3 {
		p = t
		goto e
	}
	n = H
	o = b + 56 + H<<2
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if a8 == 0 {
		s = n
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if a9 != 0 {
		goto M
	}
	s = n + 1
	goto d
y:
	L = l2
	goto z
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if y == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		k = r
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		k = r
		goto b
	}
	aR = r
	goto l
a:
	aI = m.G1
	Fn8910(m, aI+75423, j, aI+1306)
	a = m.M
	r = 0
	goto i
N:
	v = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ae {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ae + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	af = b + 68
	ag = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[253])))
	J = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[254])))
	if J != bk {
		goto P
	}
	ah = 24
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(w+ah)))
	if ai == 0 {
		goto q
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, w, af, -2147483646, 0)
	a = m.M
	g = bn
R:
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
	q = 427
	if g == 0 {
		j = q
		goto a
	}
	bp = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[255])))
	bq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bq)+72))
	if am == 0 {
		goto S
	}
	br = m.T0[am].(func(*base.Module, int32, int32) int32)(m, g, al)
	a = m.M
	c = br
T:
	if c == 0 {
		i = g
		goto f
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	e = m.Env.PyDict_Copy(m, d)
	a = m.M
	if e == 0 {
		goto U
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bt)+64))
	if ap == 0 {
		goto V
	}
	bu = m.G1
	bv = m.Env.Py_EnterRecursiveCall(m, bu+8445)
	a = m.M
	if bv != 0 {
		i = e
		goto f
	}
	aq = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, f, e)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aq != 0 {
		x = aq
		goto t
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw != 0 {
		i = e
		goto f
	}
	bx = m.G1
	by = m.G18
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	m.Env.PyErr_SetString(m, bz, bx+40250)
	a = m.M
	i = e
f:
	aE = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	if c == 0 {
		j = q
		goto a
	}
U:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		j = q
		goto a
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		j = q
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = q
	goto a
W:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 104795
	bh = m.G13
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+104387, b)
	a = m.M
	goto c
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h != 0 {
		goto N
	}
	be = m.G1
	bf = m.G6
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	m.Env.PyErr_SetString(m, bg, be+40175)
	a = m.M
	j = 427
	goto a
o:
	if l2 < 1 {
		goto W
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = I
	bc = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bc)))
	if 1073741823 < ac {
		goto Y
	}
	bd = m.G5
	*(*int32)(unsafe.Add(a, uint32(bd))) = ac + 1
Y:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	p = ad
	goto e
F:
	S = l2
	goto G
M:
	ba = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if ba == 0 {
		goto B
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bb == 0 {
		goto C
	}
	aa = n + 4
	if aa != 1 {
		n = aa
		o = o + 16
		goto L
	}
	p = t
	goto e
q:
	bo = m.Env.PyObject_VectorcallDict(m, w, af, int32(-2147483646), int32(0))
	a = m.M
	g = bo
	goto R
P:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(J)+85)))
	if bl&8 == 0 {
		goto q
	}
	bm = *(*int32)(unsafe.Add(a, uint32(J)+28))
	ah = bm
	goto Q
S:
	bs = m.Env.PyObject_GetAttr(m, g, al)
	a = m.M
	c = bs
	goto T
t:
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aw {
		goto x
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ax
	if ax != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	bA = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[256])))
	bB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	az = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if az == 0 {
		goto Z
	}
	bC = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, v, ay, p)
	a = m.M
	aA = bC
aa:
	if 0 <= aA {
		goto ab
	}
	j = 428
	goto a
V:
	ar = m.Env.PyObject_Call(m, c, f, e)
	a = m.M
	if ar == 0 {
		i = e
		goto f
	}
	x = ar
	goto t
Z:
	bD = m.Env.PyObject_SetAttr(m, v, ay, p)
	a = m.M
	aA = bD
	goto aa
ab:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		r = aB
		goto i
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	r = aD
	goto i
}
