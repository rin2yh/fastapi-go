//go:build !arm64 && !amd64

package p100

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p99"
	"unsafe"
)

func Fn373(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, bk, Y, Z, k, t, F, aa, ab, G, bl, bm, ac, ad, ae int32
	var H, I, J, af, ag, K, ah, L, bn, ai, aj, bo, bp, N, ak, O int32
	var al, am, bq, br, n, an, ao, ap, aq, ar, as, at, au, u, av, c int32
	var aw, ax, bs, P, bt, o, ay, v, bu, bv, bw, az, aA, bx, by, bz int32
	var Q, bA, p, R, aB, aC, bB, S, bC, q, aD, aE, bD, bE, bF, aF int32
	var e, bG, aG, bH, aH, bI, bJ, d, w, aI, bK, r, bL, bM, T, bN int32
	var bO, bP, bQ, f, bR, bS, bT, bU, bV, U, aJ, aK, s, aL, aM, bW int32
	var aN, bX, V, bY, x, aO, aP, bZ, b0, b1, aQ, b2, W, b3, y, aR int32
	var aS, b4, b5, b6, aT, aU, aV, aW, aX, aY, aZ, X, a0, j, a1, a2 int32
	var g, b7, l, a3, b8, b9, a4, a5, a6, h, i, a7, z, A, a8, a9 int32
	var B, ba, bb, bc, bd, C, ca, cb, cc, D, be, bf, bg, bh, bi, E int32
	var cd int64
	_, _ = bw, cc
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bk = m.G1
	Y = 1
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	k = m.Env.PyTuple_FromArray(m, l1+4, Z+-1)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
E:
	ab = 1
	if l2 < ab {
		goto G
	}
	G = ab
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&4 == 0 {
		goto I
	}
	ac = 2
	ad = l1 + l2<<(uint(ac)%32)
	ae = G << (uint(ac) % 32)
	H = b + 72 + ae
	I = 0
J:
	J = I << 2
	af = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		goto K
	}
	K = H + 4
	ah = ag
	L = b + 64 + ae
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bn == af {
		goto M
	}
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj != 0 {
		K = K + ai
		ah = aj
		L = L + ai
		goto L
	}
K:
	bo = m.G1
	bp = Fn352(m, af, b+72, H, b+68, bo+72120)
	a = m.M
	switch bp + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto N
	}
n:
	am = I + 1
	if am != t {
		I = am
		goto J
	}
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = n
		goto i
	}
	an = (1 - l2) & 7
	if an == 0 {
		as = l2
		goto P
	}
	ao = l2
	ap = an
Q:
	if n == 0 {
		goto o
	}
	aq = ao + 1
	ar = ap + -1
	if ar != 0 {
		ao = aq
		ap = ar
		goto Q
	}
	as = aq
P:
	if uint32(l2+6) < 7 {
		c = n
		goto i
	}
	at = as + -1
R:
	if n == 0 {
		goto o
	}
	au = at + 8
	if au != 0 {
		at = au
		goto R
	}
	c = n
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	ax = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[2])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if o == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay < 1073741824 {
		goto U
	}
	if c == o {
		goto j
	}
	g = c
c:
	b7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	a4 = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if a4 == 0 {
		goto W
	}
	z = g
	A = a4
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		E = A
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		E = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	E = A
l:
	m.G0 = b + 80
	return E
C:
	Z = l2
	goto D
d:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bi = m.G1
	Fn225(m, bi+72040, 128, bi+2828)
	a = m.M
	E = 0
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104795
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, C+104387, b+32)
	a = m.M
	goto e
a:
	a7 = m.G1
	Fn225(m, a7+72040, i, a7+2828)
	a = m.M
	z = h
	A = 0
	goto X
j:
	aC = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if q == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	e = q
s:
	bG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aH == 0 {
		goto Z
	}
	bI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	d = bI
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto ab
	}
	if 1073741823 < w {
		goto t
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bK = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	bL = m.G5
	if r != bL {
		goto ac
	}
	bM = m.G5
	if d != bM {
		goto f
	}
	s = 1
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	if s == 0 {
		goto ad
	}
	bX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[8])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aN, V, bY)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= aO {
		j = x
		goto h
	}
	X = x
	a0 = aO
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	j = X
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
v:
	if 1073741823 < R {
		goto w
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto j
	}
	g = c
	goto c
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aA, by)
	a = m.M
	if bz != 0 {
		goto ag
	}
	h = c
	i = 134
	goto a
U:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	p = o
	R = az
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+104387, b)
	a = m.M
	goto d
m:
	if l2 < 1 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = u
	goto i
G:
	G = l2
	goto H
I:
	bq = m.G1
	br = Fn354(m, l3, b+72, b+64, G, t, bq+72120, 1)
	a = m.M
	if br < 0 {
		goto e
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto n
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto n
x:
	Q = Fn244(m, P)
	a = m.M
	if Q != 0 {
		goto al
	}
	h = c
	i = 134
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = Q
	R = bA
	goto v
w:
	if c == p {
		goto j
	}
	g = c
	goto c
b:
	h = c
	i = 135
	goto a
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto am
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aE, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aF = Fn244(m, S)
	a = m.M
	if aF == 0 {
		goto b
	}
	e = aF
	goto s
Z:
	bJ = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	d = bJ
	goto aa
y:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
z:
	aW = 135
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		h = c
		i = aW
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		h = c
		i = aW
		goto a
	}
	aZ = d
	goto y
ab:
	aU = 135
	if 1073741823 < w {
		h = c
		i = aU
		goto a
	}
	aV = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV == 0 {
		aZ = e
		goto y
	}
	h = c
	i = aU
	goto a
f:
	f = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if f == 0 {
		goto z
	}
	bR = m.G12
	if f == bR {
		goto A
	}
	bS = m.G11
	if f == bS {
		goto A
	}
	bT = m.G5
	if f != bT {
		goto an
	}
A:
	bU = m.G12
	U = base.B2i32(f == bU)
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if U < 0 {
		goto z
	}
	s = U
	goto g
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G23
	if T == bN {
		goto f
	}
	bO = m.G24
	if T != bO {
		goto ap
	}
	if d != r {
		goto f
	}
	s = 1
	goto g
ap:
	bP = m.G25
	if T != bP {
		goto f
	}
	if d == r {
		s = 1
		goto g
	}
	bQ = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	s = base.B2i32(bQ != 0)
	goto g
an:
	bV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = bV
	goto ao
ad:
	b2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[9])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aN, W, b3)
	a = m.M
	if y == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR < 1073741824 {
		X = y
		a0 = aR
		goto af
	}
	j = y
	goto h
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ar
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aP, b0)
	a = m.M
	if b1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aQ = Fn244(m, V)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto h
	}
	goto b
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aS, b5)
	a = m.M
	if b6 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn244(m, W)
	a = m.M
	if aT == 0 {
		goto b
	}
	j = aT
	goto h
W:
	h = g
	i = 136
	goto a
}
func Fn384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bn, b, bo, J, K, ae, L, bp, bq, p, z, br, bs, bt, A int32
	var af, c, ag, q, bu, N, r, bv, ah, O, B, bw, bx, by, ai, aj int32
	var ak, P, al, bz, u, j, k, bA, am, bB, an, bC, bD, t, ao, bE int32
	var bF, bG, ap, C, aq, ar, as, at, au, av, Q, aw, bH, ax, bI, bJ int32
	var s, v, ay, bK, bL, w, az, aA, aB, aC, aD, bM, aE, bN, bO, aF int32
	var bP, R, l, bQ, aG, aH, bR, bS, aI, aJ, aK, aL, bT, aM, aN, S int32
	var bU, T, D, h, E, bV, bW, d, aO, U, aP, aQ, aR, V, aS, bX int32
	var bY, aT, bZ, b0, b1, b2, b3, aU, b4, aV, b5, b6, aW, aX, aY, aZ int32
	var a0, b7, a1, b8, a2, b9, ca, W, X, a3, a4, Y, a5, a6, Z, a7 int32
	var a8, aa, ab, ac, e, f, g, F, a9, ba, n, o, x, G, bb, bc int32
	var H, bd, be, bf, bg, bh, bi, bj, i, I, bk, bl, bm, y int32
	var cb int64
	_, _, _ = bt, by, b2
	ad = 0
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	bo = m.G1
	cb = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cb
	if l3 == ad {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B + 48606
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+104387, b+16)
	a = m.M
a:
	bm = m.G1
	Fn225(m, bm+48589, 198, bm+2828)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
q:
	bA = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[11])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bB)+72))
	if an == 0 {
		goto C
	}
	bC = m.T0[an].(func(*base.Module, int32, int32) int32)(m, c, am)
	a = m.M
	t = bC
D:
	if t != 0 {
		goto E
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ao
	bE = m.G4
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = Fn224(m, q, bF)
	a = m.M
	if bG != 0 {
		goto F
	}
	Fn227(m, q, j, u, k)
	a = m.M
	n = ao
	o = 0
	x = 202
f:
	G = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if G == 0 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		goto g
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if H == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	if n == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
	if o == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	bj = m.G1
	Fn225(m, bj+48589, x, bj+2828)
	a = m.M
	i = 0
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if I == 0 {
		y = i
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bk {
		y = i
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bl
	if bl != 0 {
		y = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = i
	goto e
G:
	ak = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ak {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ak + 1
H:
	P = *(*int32)(unsafe.Add(a, uint32(r)+4))
	al = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < al {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = al + 1
I:
	bz = m.Env.PyException_GetTraceback(m, r)
	a = m.M
	u = r
	j = P
	k = bz
	goto q
J:
	if p == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
k:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ag
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(q)+92))
	N = bu
K:
	r = *(*int32)(unsafe.Add(a, uint32(N)))
	if r == 0 {
		goto L
	}
	bv = m.G5
	if r != bv {
		goto G
	}
L:
	ah = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ah != 0 {
		N = ah
		goto K
	}
	O = 0
	u = O
	j = O
	k = O
	goto q
o:
	if l2 != 1 {
		goto B
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	c = A
	goto k
p:
	L = 0
	bp = m.G1
	bq = Fn351(m, l3, l1+l2<<2, b+72, L, b+68, l2, J, bp+48606, L)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bq < L {
		goto J
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = z + 48606
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + 104795
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, z+104387, b+48)
	a = m.M
	goto a
A:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	goto p
C:
	bD = m.Env.PyObject_GetAttr(m, c, am)
	a = m.M
	t = bD
	goto D
F:
	Q = m.G1
	Fn225(m, Q+48589, 202, Q+2828)
	a = m.M
	Fn226(m, q, b+92, b+88, b+84)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[12])))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if ax == 0 {
		goto O
	}
	bI = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, c, aw)
	a = m.M
	s = bI
P:
	v = 0
	ay = 204
	if s != 0 {
		goto Q
	}
	e = 0
	f = v
	g = ay
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn227(m, q, j, u, k)
	a = m.M
	if F == 0 {
		n = e
		o = f
		x = g
		goto f
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		n = e
		o = f
		x = g
		goto f
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		n = e
		o = f
		x = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	n = e
	o = f
	x = g
	goto f
E:
	ap = *(*int32)(unsafe.Add(a, uint32(q)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if C == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aq {
		goto l
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
l:
	if j == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto m
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
m:
	if k == 0 {
		i = t
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		i = t
		goto c
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		i = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	i = t
	goto c
O:
	bJ = m.Env.PyObject_GetAttr(m, c, aw)
	a = m.M
	s = bJ
	goto P
Q:
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[13])))
	w = Fn233(m, bL)
	a = m.M
	if w == 0 {
		e = s
		f = v
		g = ay
		goto b
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		goto r
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aA
	if aA != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	aB = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aB {
		goto s
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	if aC != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
s:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != w {
		goto R
	}
	bM = m.G25
	if aD != bM {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = m.G25
	if 1073741823 < aE {
		R = bN
		l = c
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
	bO = m.G25
	R = bO
	l = c
t:
	bQ = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[11])))
	aH = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if aH == 0 {
		goto T
	}
	bR = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, c, aG, l)
	a = m.M
	aI = bR
U:
	aJ = 0
	if aJ <= aI {
		goto V
	}
	aa = aJ
	ab = 205
	ac = l
u:
	e = aa
	f = ac
	g = ab
	goto b
d:
	b7 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[11])))
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(b8)+72))
	if a2 == 0 {
		goto W
	}
	b9 = m.T0[a2].(func(*base.Module, int32, int32) int32)(m, c, a1)
	a = m.M
	W = b9
X:
	if W != 0 {
		goto Y
	}
	e = 0
	f = v
	g = 208
	goto b
v:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto d
R:
	bT = m.G25
	if aD != bT {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		h = c
		goto w
	}
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	T = aN
	D = c
aa:
	if 1073741823 < T {
		h = D
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
	h = D
w:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	d = m.Env.PyObject_VectorcallMethod(m, bW, b+72, int32(-2147483647), E)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aO {
		goto n
	}
	U = aO + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if U != 0 {
		aQ = U
		goto ab
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP
ab:
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	V = 207
	if d != 0 {
		goto ac
	}
	e = E
	f = 0
	g = V
	goto b
S:
	aF = m.Env.PyObject_Str(m, c)
	a = m.M
	if aF == 0 {
		e = 0
		f = v
		g = 205
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = bP
	l = aF
	goto t
T:
	bS = m.Env.PyObject_SetAttr(m, c, aG, l)
	a = m.M
	aI = bS
	goto U
V:
	aK = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aK {
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aL
	if aL == 0 {
		a0 = l
		goto v
	}
	goto d
Z:
	S = m.Env.PyObject_Str(m, c)
	a = m.M
	if S == 0 {
		e = 0
		f = v
		g = 207
		goto b
	}
	bU = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bU
	D = S
	goto aa
ac:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G25
	if aS == bX {
		goto ad
	}
	bY = m.G5
	if d != bY {
		aT = m.G1
		bZ = *(*int32)(unsafe.Add(a, uint32(aS)+12))
		*(*int32)(unsafe.Add(a, uint32(b))) = aT + 21491
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = bZ
		b0 = m.G13
		b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
		b2 = m.Env.PyErr_Format(m, b1, aT+21069, b)
		a = m.M
		aa = E
		ab = V
		ac = d
		goto u
	}
ad:
	b3 = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[11])))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(b4)+76))
	if aV == 0 {
		goto ae
	}
	b5 = m.T0[aV].(func(*base.Module, int32, int32, int32) int32)(m, c, aU, d)
	a = m.M
	aW = b5
af:
	aX = 0
	if aW < aX {
		aa = aX
		ab = V
		ac = d
		goto u
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		goto d
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		goto d
	}
	a0 = d
	goto v
ae:
	b6 = m.Env.PyObject_SetAttr(m, c, aU, d)
	a = m.M
	aW = b6
	goto af
W:
	ca = m.Env.PyObject_GetAttr(m, c, a1)
	a = m.M
	W = ca
	goto X
Y:
	X = *(*int32)(unsafe.Add(a, uint32(b)+92))
	a3 = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < a3 {
		goto x
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = a4
	if a4 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
x:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+88))
	a5 = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(Y))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, Y)
	a = m.M
y:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < a7 {
		goto z
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = a8
	if a8 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	Fn227(m, q, j, u, k)
	a = m.M
	i = W
	goto c
}
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bj, b, bk, Y, Z, k, t, F, aa, ab, G, bl, bm, ac, ad, ae int32
	var H, I, J, af, ag, K, ah, L, bn, ai, aj, bo, bp, N, ak, O int32
	var al, am, bq, br, n, an, ao, ap, aq, ar, as, at, au, u, av, c int32
	var aw, ax, bs, P, bt, o, ay, v, bu, bv, bw, az, aA, bx, by, bz int32
	var Q, bA, p, R, aB, aC, bB, S, bC, q, aD, aE, bD, bE, bF, aF int32
	var e, bG, aG, bH, aH, bI, bJ, d, w, aI, bK, r, bL, bM, T, bN int32
	var bO, bP, bQ, f, bR, bS, bT, bU, bV, U, aJ, aK, s, aL, aM, bW int32
	var aN, bX, V, bY, x, aO, aP, bZ, b0, b1, aQ, b2, W, b3, y, aR int32
	var aS, b4, b5, b6, aT, aU, aV, aW, aX, aY, aZ, X, a0, j, a1, a2 int32
	var g, b7, l, a3, b8, b9, a4, a5, a6, h, i, a7, z, A, a8, a9 int32
	var B, ba, bb, bc, bd, C, ca, cb, cc, D, be, bf, bg, bh, bi, E int32
	var cd int64
	_, _ = bw, cc
	bj = m.G0
	b = bj - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	bk = m.G1
	Y = 1
	if Y < l2 {
		goto C
	}
	Z = Y
D:
	k = m.Env.PyTuple_FromArray(m, l1+4, Z+-1)
	a = m.M
	cd = *(*int64)(unsafe.Add(a, uint32(bk)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cd
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto e
	}
	if t == 0 {
		goto m
	}
	if l2 == 0 {
		goto E
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aa {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
E:
	ab = 1
	if l2 < ab {
		goto G
	}
	G = ab
H:
	bl = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+87)))
	if bm&4 == 0 {
		goto I
	}
	ac = 2
	ad = l1 + l2<<(uint(ac)%32)
	ae = G << (uint(ac) % 32)
	H = b + 72 + ae
	I = 0
J:
	J = I << 2
	af = *(*int32)(unsafe.Add(a, uint32(l3+16+J)))
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		goto K
	}
	K = H + 4
	ah = ag
	L = b + 64 + ae
L:
	bn = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bn == af {
		goto M
	}
	ai = 4
	aj = *(*int32)(unsafe.Add(a, uint32(K)))
	if aj != 0 {
		K = K + ai
		ah = aj
		L = L + ai
		goto L
	}
K:
	bo = m.G1
	bp = Fn352(m, af, b+72, H, b+68, bo+72120)
	a = m.M
	switch bp + 1 {
	case 0:
		goto e
	default:
	case 2:
		goto N
	}
n:
	am = I + 1
	if am != t {
		I = am
		goto J
	}
O:
	n = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if 0 < l2 {
		c = n
		goto i
	}
	an = (1 - l2) & 7
	if an == 0 {
		as = l2
		goto P
	}
	ao = l2
	ap = an
Q:
	if n == 0 {
		goto o
	}
	aq = ao + 1
	ar = ap + -1
	if ar != 0 {
		ao = aq
		ap = ar
		goto Q
	}
	as = aq
P:
	if uint32(l2+6) < 7 {
		c = n
		goto i
	}
	at = as + -1
R:
	if n == 0 {
		goto o
	}
	au = at + 8
	if au != 0 {
		at = au
		goto R
	}
	c = n
i:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + 1
S:
	ax = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[1])))
	P = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[15])))
	bt = *(*int32)(unsafe.Add(a, uint32(P)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bs, P, bt)
	a = m.M
	if o == 0 {
		goto T
	}
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if ay < 1073741824 {
		goto U
	}
	if c == o {
		goto j
	}
	g = c
c:
	b7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[3])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a3 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = a3 + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	b8 = m.G1
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	a4 = m.Env.PyObject_VectorcallMethod(m, b9, b+72, int32(-2147483646), int32(0))
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < a5 {
		goto p
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = a6
	if a6 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	if a4 == 0 {
		goto W
	}
	z = g
	A = a4
X:
	a8 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a8 {
		goto q
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a9
	if a9 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
q:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto k
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto k
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	bc = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bc {
		E = A
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bd
	if bd != 0 {
		E = A
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	E = A
l:
	m.G0 = b + 80
	return E
C:
	Z = l2
	goto D
d:
	bg = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bg {
		goto r
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bh
	if bh != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	bi = m.G1
	Fn225(m, bi+72065, 831, bi+2828)
	a = m.M
	E = 0
	goto l
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104795
	ca = m.G13
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = m.Env.PyErr_Format(m, cb, C+104387, b+32)
	a = m.M
	goto e
a:
	a7 = m.G1
	Fn225(m, a7+72065, i, a7+2828)
	a = m.M
	z = h
	A = 0
	goto X
j:
	aC = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[1])))
	S = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[5])))
	bC = *(*int32)(unsafe.Add(a, uint32(S)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, S, bC)
	a = m.M
	if q == 0 {
		goto Y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aD {
		e = q
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aD + 1
	e = q
s:
	bG = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[6])))
	bH = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bH)+72))
	if aH == 0 {
		goto Z
	}
	bI = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, e, aG)
	a = m.M
	d = bI
aa:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if d == 0 {
		goto ab
	}
	if 1073741823 < w {
		goto t
	}
	aI = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aI
	if aI != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	bK = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[7])))
	bL = m.G5
	if r != bL {
		goto ac
	}
	bM = m.G5
	if d != bM {
		goto f
	}
	s = 1
g:
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto u
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aM
	if aM != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bW = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[1])))
	if s == 0 {
		goto ad
	}
	bX = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[16])))
	bY = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, aN, V, bY)
	a = m.M
	if x == 0 {
		goto ae
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741824 <= aO {
		j = x
		goto h
	}
	X = x
	a0 = aO
af:
	*(*int32)(unsafe.Add(a, uint32(X))) = a0 + 1
	j = X
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		g = j
		goto c
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		g = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = j
	goto c
v:
	if 1073741823 < R {
		goto w
	}
	aB = R + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	if c == p {
		goto j
	}
	g = c
	goto c
T:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto x
	}
	bx = m.G17
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_GivenExceptionMatches(m, aA, by)
	a = m.M
	if bz != 0 {
		goto ag
	}
	h = c
	i = 832
	goto a
U:
	az = ay + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	p = o
	R = az
	goto v
ah:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 72120
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 104795
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, v+104387, b)
	a = m.M
	goto d
m:
	if l2 < 1 {
		goto ah
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = av + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = u
	c = u
	goto i
G:
	G = l2
	goto H
I:
	bq = m.G1
	br = Fn354(m, l3, b+72, b+64, G, t, bq+72120, 1)
	a = m.M
	if br < 0 {
		goto e
	}
	goto O
N:
	O = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	goto n
M:
	N = *(*int32)(unsafe.Add(a, uint32(ad+J)))
	ak = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ak {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ak + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(L))) = N
	goto n
x:
	Q = Fn244(m, P)
	a = m.M
	if Q != 0 {
		goto al
	}
	h = c
	i = 832
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto x
al:
	bA = *(*int32)(unsafe.Add(a, uint32(Q)))
	p = Q
	R = bA
	goto v
w:
	if c == p {
		goto j
	}
	g = c
	goto c
b:
	h = c
	i = 833
	goto a
Y:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto am
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, aE, bE)
	a = m.M
	if bF == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
am:
	aF = Fn244(m, S)
	a = m.M
	if aF == 0 {
		goto b
	}
	e = aF
	goto s
Z:
	bJ = m.Env.PyObject_GetAttr(m, e, aG)
	a = m.M
	d = bJ
	goto aa
y:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	goto b
z:
	aW = 833
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		h = c
		i = aW
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		h = c
		i = aW
		goto a
	}
	aZ = d
	goto y
ab:
	aU = 833
	if 1073741823 < w {
		h = c
		i = aU
		goto a
	}
	aV = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV == 0 {
		aZ = e
		goto y
	}
	h = c
	i = aU
	goto a
f:
	f = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if f == 0 {
		goto z
	}
	bR = m.G12
	if f == bR {
		goto A
	}
	bS = m.G11
	if f == bS {
		goto A
	}
	bT = m.G5
	if f != bT {
		goto an
	}
A:
	bU = m.G12
	U = base.B2i32(f == bU)
ao:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto B
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	if U < 0 {
		goto z
	}
	s = U
	goto g
ac:
	T = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G23
	if T == bN {
		goto f
	}
	bO = m.G24
	if T != bO {
		goto ap
	}
	if d != r {
		goto f
	}
	s = 1
	goto g
ap:
	bP = m.G25
	if T != bP {
		goto f
	}
	if d == r {
		s = 1
		goto g
	}
	bQ = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	s = base.B2i32(bQ != 0)
	goto g
an:
	bV = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	U = bV
	goto ao
ad:
	b2 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[17])))
	b3 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, aN, W, b3)
	a = m.M
	if y == 0 {
		goto aq
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if aR < 1073741824 {
		X = y
		a0 = aR
		goto af
	}
	j = y
	goto h
ae:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto ar
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aP, b0)
	a = m.M
	if b1 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ar:
	aQ = Fn244(m, V)
	a = m.M
	if aQ != 0 {
		j = aQ
		goto h
	}
	goto b
aq:
	aS = m.Env.PyErr_Occurred(m)
	a = m.M
	if aS == 0 {
		goto as
	}
	b4 = m.G17
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = m.Env.PyErr_GivenExceptionMatches(m, aS, b5)
	a = m.M
	if b6 == 0 {
		goto b
	}
	m.Env.PyErr_Clear(m)
	a = m.M
as:
	aT = Fn244(m, W)
	a = m.M
	if aT == 0 {
		goto b
	}
	j = aT
	goto h
W:
	h = g
	i = 834
	goto a
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, bh, b, g, V, bi, w, W, I, X, J, Y, bj, bk, K, Z int32
	var L, aa, x, bl, bm, bn, bo, bp, ab, N, O, ac, bq, ad, ae, P int32
	var k, l, br, bs, bt, bu, af, h, ag, j, bv, bw, bx, ah, by, bz int32
	var ai, aj, ak, al, am, c, an, bA, Q, bB, p, ao, ap, bC, bD, bE int32
	var aq, i, bF, bG, R, S, ar, as, at, au, n, av, q, aw, ax, y int32
	var ay, az, aA, aB, aC, aD, bH, aE, bI, aF, bJ, bK, d, r, s, bL int32
	var bM, T, U, aG, aH, aI, aJ, o, t, aK, aL, z, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, bN, bO, aW, aX, aY, aZ, a0, e, f, a1 int32
	var A, B, a2, a3, C, a4, a5, D, a6, a7, a8, a9, u, E, bP, bQ int32
	var bR, F, ba, bb, G, bc, bd, be, bf, bg, v int32
	var bS int64
	_, _ = bn, bR
	H = 0
	bh = m.G0
	b = bh - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	g = m.Env.PyDict_New(m)
	a = m.M
	if g == H {
		v = H
		goto c
	}
	V = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	bS = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto l
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto l
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto m
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 793
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, x+104387, b)
	a = m.M
e:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		goto g
	}
	bc = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bc {
		goto g
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bd
	if bd != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
g:
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= be {
		goto n
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bf
	if bf != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	bg = m.G1
	Fn225(m, bg+780, 1297, bg+2828)
	a = m.M
	v = H
c:
	m.G0 = b + 80
	return v
d:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 793
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 21106
	bP = m.G13
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_Format(m, bQ, E+104387, b+32)
	a = m.M
	goto d
F:
	u = k + 2
	goto b
G:
	u = k + 3
	goto b
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + 1
H:
	j = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[20])))
	bx = m.Env.PyObject_HasAttrWithError(m, h, bw)
	a = m.M
	switch bx + 1 {
	case 0:
		e = 1301
		f = h
		goto a
	case 1:
		goto I
	default:
		c = h
	}
J:
	an = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[1])))
	Q = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[21])))
	bB = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, Q, bB)
	a = m.M
	if p == 0 {
		goto K
	}
	ao = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ao {
		i = p
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = ao + 1
	i = p
o:
	bF = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bG = m.G22
	if bF == bG {
		goto L
	}
	n = 0
	av = b + 68
	q = i
	aw = -2147483646
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	ax = 0
	y = Fn236(m, q, av, aw, ax)
	a = m.M
	if n == ax {
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ay {
		goto h
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = az
	if az != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		goto p
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aB
	if aB != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	if y != 0 {
		goto N
	}
	e = 1303
	f = c
a:
	a1 = m.G1
	Fn225(m, a1+780, e, a1+2828)
	a = m.M
	A = f
	B = 0
O:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
q:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto j
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a6 {
		goto j
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a7
	if a7 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= a8 {
		v = B
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a9
	if a9 != 0 {
		v = B
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	v = B
	goto c
r:
	ab = (2 - l2) & 3
	if ab == 0 {
		P = l2
		goto P
	}
	N = l2
	O = b + 56 + l2<<2
	ac = ab
Q:
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if bq == 0 {
		u = N
		goto b
	}
	ad = N + 1
	ae = ac + -1
	if ae != 0 {
		N = ad
		O = O + 4
		ac = ae
		goto Q
	}
	P = ad
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = P
	l = b + 56 + P<<2
R:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if br == 0 {
		u = k
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bs != 0 {
		goto S
	}
	u = k + 1
	goto b
C:
	bo = m.G1
	bp = Fn351(m, l3, W, b+64, g, b+56, l2, w, bo+793, 1)
	a = m.M
	if bp < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto E
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Y {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Y + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	bj = m.G1
	bk = Fn351(m, l3, W, b+64, g, b+56, l2, w, bj+793, 1)
	a = m.M
	if bk < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
D:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < X {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = X + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto m
S:
	bt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bt == 0 {
		goto F
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bu == 0 {
		goto G
	}
	af = k + 4
	if af != 2 {
		k = af
		l = l + 16
		goto R
	}
	goto f
I:
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ah + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	ai = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	if ai == 0 {
		e = 1302
		f = h
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		goto t
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	if am != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	c = ai
	goto J
K:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto u
	}
	bC = m.G17
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, ap, bD)
	a = m.M
	if bE != 0 {
		goto Y
	}
	e = 1303
	f = c
	goto a
u:
	aq = Fn244(m, Q)
	a = m.M
	if aq != 0 {
		i = aq
		goto o
	}
	e = 1303
	f = c
	goto a
Y:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto u
L:
	R = *(*int32)(unsafe.Add(a, uint32(i)+8))
	S = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
Z:
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
aa:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto v
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = au
	if au != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	n = S
	av = b + 64
	q = R
	aw = 3
	goto M
N:
	aC = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	bH = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[22])))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aF == 0 {
		goto ab
	}
	bJ = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, aE)
	a = m.M
	d = bJ
ac:
	r = 1304
	if d == 0 {
		e = r
		f = c
		goto a
	}
	s = m.Env.PyDict_Copy(m, g)
	a = m.M
	if s == 0 {
		goto ad
	}
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G22
	if bL == bM {
		goto ae
	}
	o = 0
	t = d
	aK = b + 68
	aL = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	z = m.Env.PyObject_VectorcallDict(m, t, aK, aL, s)
	a = m.M
	if o == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aM {
		goto k
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aN
	if aN != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aO = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
y:
	if z == 0 {
		e = r
		f = c
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
z:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aU + 1
ag:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aV
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aW = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483647), aV)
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
	if aW != 0 {
		A = c
		B = aW
		goto O
	}
	e = 1305
	f = c
	goto a
ab:
	bK = m.Env.PyObject_GetAttr(m, c, aE)
	a = m.M
	d = bK
	goto ac
ad:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aZ {
		e = r
		f = c
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a0
	if a0 != 0 {
		e = r
		f = c
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = r
	f = c
	goto a
ae:
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	U = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aG {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aG + 1
ah:
	aH = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aH {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aH + 1
ai:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto B
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	o = U
	t = T
	aK = b + 64
	aL = 2
	goto af
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, bo, b, h, ab, bp, w, ac, J, ad, K, ae, bq, br, L, af int32
	var N, ag, x, bs, bt, bu, bv, bw, ah, O, P, ai, bx, aj, ak, Q int32
	var k, l, by, bz, bA, bB, al, R, d, am, bC, an, bD, ao, bE, bF int32
	var e, y, bG, bH, bI, bJ, ap, aq, bK, z, ar, bL, bM, bN, as, bO int32
	var bP, bQ, at, au, bR, bS, av, aw, ax, ay, i, bT, az, bU, aA, bV int32
	var bW, g, aB, S, bX, bY, T, U, aC, aD, aE, aF, p, n, aG, aH int32
	var aI, aJ, aK, V, aL, aM, aN, aO, aP, W, X, aQ, aR, aS, Y, bZ int32
	var b0, q, Z, aT, aU, A, b1, b2, r, aV, aW, B, aX, aY, aZ, a0 int32
	var a1, a2, a3, c, f, C, a4, a5, a6, aa, s, t, a7, a8, o, j int32
	var a9, ba, D, bb, bc, E, bd, be, bf, bg, u, F, b3, b4, b5, G int32
	var bh, bi, H, bj, bk, bl, bm, bn, v int32
	var b6 int64
	_, _ = bu, b5
	I = 0
	bo = m.G0
	b = bo - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == I {
		v = I
		goto c
	}
	ab = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bp
	b6 = *(*int64)(unsafe.Add(a, uint32(ab)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b6
	if l3 == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto d
	}
	if w == 0 {
		goto n
	}
	ac = l1 + l2<<2
	switch l2 {
	case 0:
		goto D
	case 1:
		goto o
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35598
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 21106
	bs = m.G13
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+104387, b)
	a = m.M
e:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		goto g
	}
	bj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bj {
		goto g
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bk
	if bk != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	bl = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bl {
		goto p
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bm
	if bm != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
p:
	bn = m.G1
	Fn225(m, bn+35585, 1307, bn+2828)
	a = m.M
	v = I
c:
	m.G0 = b + 80
	return v
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 35598
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 21106
	b3 = m.G13
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, F+104387, b+32)
	a = m.M
	goto d
G:
	u = k + 2
	goto b
H:
	u = k + 3
	goto b
f:
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = am
	bC = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[6])))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ao == am {
		goto I
	}
	bE = m.T0[ao].(func(*base.Module, int32, int32) int32)(m, d, an)
	a = m.M
	e = bE
J:
	y = 0
	if e != 0 {
		goto K
	}
	c = y
	f = 1311
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
h:
	a6 = m.G1
	Fn225(m, a6+35585, f, a6+2828)
	a = m.M
	aa = 0
	if e == aa {
		o = aa
		j = c
		goto i
	}
	s = aa
	t = c
q:
	a7 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a7 {
		o = s
		j = t
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a8
	if a8 != 0 {
		o = s
		j = t
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = s
	j = t
i:
	if j == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if D == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
l:
	bf = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741824 <= bf {
		v = o
		goto c
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bg
	if bg != 0 {
		v = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = o
	goto c
r:
	ah = (2 - l2) & 3
	if ah == 0 {
		Q = l2
		goto L
	}
	O = l2
	P = b + 56 + l2<<2
	ai = ah
M:
	bx = *(*int32)(unsafe.Add(a, uint32(P)))
	if bx == 0 {
		u = O
		goto b
	}
	aj = O + 1
	ak = ai + -1
	if ak != 0 {
		O = aj
		P = P + 4
		ai = ak
		goto M
	}
	Q = aj
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = Q
	l = b + 56 + Q<<2
N:
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	if by == 0 {
		u = k
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bz != 0 {
		goto O
	}
	u = k + 1
	goto b
D:
	bv = m.G1
	bw = Fn351(m, l3, ac, b+64, h, b+56, l2, w, bv+35598, 1)
	a = m.M
	if bw < 0 {
		goto d
	}
	goto r
n:
	if l2 != 2 {
		goto F
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto f
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	bq = m.G1
	br = Fn351(m, l3, ac, b+64, h, b+56, l2, w, bq+35598, 1)
	a = m.M
	if br < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
E:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto o
O:
	bA = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bA == 0 {
		goto G
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bB == 0 {
		goto H
	}
	al = k + 4
	if al != 2 {
		k = al
		l = l + 16
		goto N
	}
	goto f
I:
	bF = m.Env.PyObject_GetAttr(m, d, an)
	a = m.M
	e = bF
	goto J
K:
	bG = m.G12
	if e == bG {
		goto s
	}
	bH = m.G11
	if e == bH {
		goto s
	}
	bI = m.G5
	if e != bI {
		goto T
	}
s:
	bJ = m.G12
	aq = base.B2i32(e == bJ)
U:
	if aq != 0 {
		goto V
	}
	bK = m.G1
	z = m.Env.PyObject_Repr(m, d)
	a = m.M
	if z != 0 {
		goto W
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ar
	W = 1313
	X = ar
t:
	aQ = m.G1
	Fn225(m, aQ+35585, W, aQ+2828)
	a = m.M
	s = 0
	t = X
	goto q
T:
	ap = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ap {
		aq = ap
		goto U
	}
	c = 0
	f = 1312
	goto a
u:
	m.Env.X_Py_Dealloc(m, a1)
	a = m.M
	c = a2
	f = a3
	goto a
v:
	Y = 1313
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[26])))
	q = Fn435(m, b+76, b0)
	a = m.M
	if q == 0 {
		c = y
		f = Y
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aT = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aT {
		goto w
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aU
	if aU != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
w:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	b1 = m.G26
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	r = Fn236(m, b2, b+68, -2147483647, A)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aV {
		goto x
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aW
	if aW != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if r == 0 {
		c = A
		f = Y
		goto a
	}
	B = 0
	Fn273(m, r, B, B, B)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aX {
		c = B
		f = Y
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aY
	aZ = 1313
	a0 = 0
	if aY != 0 {
		c = a0
		f = aZ
		goto a
	}
	a1 = r
	a2 = a0
	a3 = aZ
	goto u
X:
	aR = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aR
	aS = 1318
	if aR != 0 {
		c = i
		f = aS
		goto a
	}
	a1 = g
	a2 = i
	a3 = aS
	goto u
V:
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[20])))
	bQ = m.Env.PyObject_HasAttrWithError(m, R, bP)
	a = m.M
	switch bQ + 1 {
	case 0:
		c = y
		f = 1314
		goto a
	case 1:
		goto Y
	default:
	}
	at = m.Env.PyNumber_TrueDivide(m, R, e)
	a = m.M
	if at != 0 {
		i = at
		goto y
	}
	c = y
	f = 1315
	goto a
W:
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[27])))
	bM = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bN = m.G25
	if bM == bN {
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
		goto v
	}
	as = Fn375(m, z, bL)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = as
	if as != 0 {
		goto v
	}
	W = 1313
	X = 0
	goto t
y:
	bT = m.G1
	az = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[28])))
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aA == 0 {
		goto Z
	}
	bV = m.T0[aA].(func(*base.Module, int32, int32) int32)(m, d, az)
	a = m.M
	g = bV
aa:
	aB = 1318
	if g == 0 {
		c = i
		f = aB
		goto a
	}
	S = m.Env.PyDict_Copy(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	if S == 0 {
		goto ab
	}
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bY = m.G22
	if bX == bY {
		goto ac
	}
	p = g
	n = 0
	aG = b + 68
	aH = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aI = m.Env.PyObject_VectorcallDict(m, p, aG, aH, S)
	a = m.M
	if n == 0 {
		goto m
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto m
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	V = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aL = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aL {
		goto z
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aM
	if aM != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aN {
		goto A
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	if aO != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
A:
	if aI == 0 {
		c = i
		f = aB
		goto a
	}
	s = aI
	t = i
	goto q
Y:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = au + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = R
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	av = 0
	aw = m.Env.PyObject_VectorcallMethod(m, bS, b+64, int32(-2147483645), av)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto B
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	if aw != 0 {
		i = aw
		goto y
	}
	c = av
	f = 1317
	goto a
Z:
	bW = m.Env.PyObject_GetAttr(m, d, az)
	a = m.M
	g = bW
	goto aa
ab:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if aP <= 1073741823 {
		goto X
	}
	W = 1318
	X = i
	goto t
ac:
	T = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aC + 1
af:
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
ag:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto C
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	p = T
	n = U
	aG = b + 64
	aH = 2
	goto ad
}
func Fn654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bn, b, ad, bo, C, ae, L, af, N, ag, bp, bq, O, ah, P, ai int32
	var D, br, bs, bt, bu, bv, aj, Q, R, ak, bw, al, am, S, o, p int32
	var bx, by, bz, bA, an, ao, bB, ap, bC, T, bD, w, aq, ar, bE, bF int32
	var bG, as, h, bH, bI, U, V, at, au, av, aw, q, ax, x, ay, f int32
	var az, aA, aB, aC, bJ, W, aD, bK, bL, aE, c, e, aF, bM, X, bN int32
	var y, aG, aH, bO, bP, bQ, aI, g, bR, aJ, bS, aK, bT, bU, i, E int32
	var aL, bV, bW, Y, Z, aM, aN, aO, aP, z, r, aQ, aR, d, aS, aT int32
	var aU, aV, aW, aX, bX, aY, aZ, bY, bZ, b0, b1, a0, aa, a1, ab, F int32
	var a2, a3, a4, a5, a6, ac, j, k, l, n, a7, s, t, u, v, a8 int32
	var a9, ba, bb, bc, bd, G, be, bf, H, bg, bh, A, I, b2, b3, b4 int32
	var J, bi, bj, K, bk, bl, bm, B int32
	var b5 int64
	var b6 float64
	_, _ = bt, b4
	bn = m.G0
	b = bn - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bo
	b5 = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == 0 {
		goto r
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto c
	}
	if C == 0 {
		goto r
	}
	ae = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto s
	case 2:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 52261
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, D+104387, b)
	a = m.M
d:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
g:
	bm = m.G1
	Fn557(m, bm+52249, 87, bm+1090)
	a = m.M
	B = 0
e:
	m.G0 = b + 96
	return B
c:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bi {
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bj
	if bj != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = A
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = I + 52261
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = I + 21106
	b2 = m.G13
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	b4 = m.Env.PyErr_Format(m, b3, I+104387, b+32)
	a = m.M
	goto c
H:
	A = o + 2
	goto b
I:
	A = o + 3
	goto b
f:
	ao = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ap = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bC = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[31])))
	T = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[32])))
	bD = *(*int32)(unsafe.Add(a, uint32(T)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bC, T, bD)
	a = m.M
	if w == 0 {
		goto J
	}
	aq = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aq {
		h = w
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aq + 1
	h = w
t:
	bH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bI = m.G22
	if bH == bI {
		goto K
	}
	q = 0
	ax = -2147483647
	x = h
	ay = b + 68
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	f = Fn587(m, x, ay, ax)
	a = m.M
	if q == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < az {
		goto h
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	if aA != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
h:
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto u
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	if f == 0 {
		goto i
	}
	bJ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[33])))
	aD = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aD {
		aE = W
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aD + 1
	bK = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[33])))
	aE = bL
M:
	c = aE
	e = 0
j:
	aF = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[31])))
	X = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[34])))
	bN = *(*int32)(unsafe.Add(a, uint32(X)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bM, X, bN)
	a = m.M
	if y == 0 {
		goto N
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		g = y
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aG + 1
	g = y
v:
	bR = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[35])))
	bS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aK == 0 {
		goto O
	}
	bT = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, g, aJ)
	a = m.M
	i = bT
P:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto Q
	}
	if 1073741823 < E {
		goto w
	}
	aL = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	bV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bW = m.G22
	if bV == bW {
		goto R
	}
	z = i
	r = 0
	aQ = -2147483644
	aR = b + 64 | 4
S:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	d = Fn587(m, z, aR, aQ)
	a = m.M
	if r == 0 {
		goto k
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto k
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
k:
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto x
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
x:
	if d != 0 {
		goto T
	}
	j = 95
	k = c
	l = e
	n = f
a:
	a7 = m.G1
	Fn557(m, a7+52249, j, a7+1090)
	a = m.M
	s = 0
	t = k
	u = l
	v = n
y:
	if v == 0 {
		goto l
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
l:
	if t == 0 {
		goto m
	}
	ba = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ba {
		goto m
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bb
	if bb != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
m:
	if u == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	G = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if G == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
o:
	H = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if H == 0 {
		B = s
		goto e
	}
	bg = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bg {
		B = s
		goto e
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bh
	if bh != 0 {
		B = s
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	B = s
	goto e
z:
	aj = (2 - l2) & 3
	if aj == 0 {
		S = l2
		goto U
	}
	Q = l2
	R = b + 56 + l2<<2
	ak = aj
V:
	bw = *(*int32)(unsafe.Add(a, uint32(R)))
	if bw == 0 {
		A = Q
		goto b
	}
	al = Q + 1
	am = ak + -1
	if am != 0 {
		Q = al
		R = R + 4
		ak = am
		goto V
	}
	S = al
U:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = S
	p = b + 56 + S<<2
W:
	bx = *(*int32)(unsafe.Add(a, uint32(p)))
	if bx == 0 {
		A = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if by != 0 {
		goto X
	}
	A = o + 1
	goto b
E:
	bu = m.G1
	bv = Fn638(m, l3, ae, b+64, b+56, l2, C, bu+52261)
	a = m.M
	if bv < 0 {
		goto c
	}
	goto z
r:
	if l2 != 2 {
		goto G
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto f
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ag {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ag + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	bp = m.G1
	bq = Fn638(m, l3, ae, b+64, b+56, l2, C, bp+52261)
	a = m.M
	if bq < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto z
F:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = L
	goto s
X:
	bz = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bz == 0 {
		goto H
	}
	bA = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bA == 0 {
		goto I
	}
	an = o + 4
	if an != 2 {
		o = an
		p = p + 16
		goto W
	}
	goto f
i:
	ac = 0
	j = 92
	k = ac
	l = ac
	n = ac
	goto a
J:
	ar = m.Env.PyErr_Occurred(m)
	a = m.M
	if ar == 0 {
		goto ac
	}
	bE = m.G17
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, ar, bF)
	a = m.M
	if bG == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ac:
	as = Fn569(m, T)
	a = m.M
	if as == 0 {
		goto i
	}
	h = as
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(h)+8))
	V = *(*int32)(unsafe.Add(a, uint32(h)+12))
	at = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < at {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = at + 1
ad:
	au = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < au {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = au + 1
ae:
	av = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < av {
		goto A
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aw
	if aw != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	q = V
	ax = 2
	x = U
	ay = b + 64
	goto L
af:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if a5 <= 1073741823 {
		goto ag
	}
	s = a4
	t = c
	u = d
	v = f
	goto y
N:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto B
	}
	bO = m.G17
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_GivenExceptionMatches(m, aH, bP)
	a = m.M
	if bQ != 0 {
		goto ah
	}
	j = 95
	k = c
	l = e
	n = f
	goto a
B:
	aI = Fn569(m, X)
	a = m.M
	if aI != 0 {
		g = aI
		goto v
	}
	j = 95
	k = c
	l = e
	n = f
	goto a
ah:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto B
O:
	bU = m.Env.PyObject_GetAttr(m, g, aJ)
	a = m.M
	i = bU
	goto P
C:
	goto af
p:
	if ab != 0 {
		goto C
	}
	F = Fn653(m, c, d)
	a = m.M
	if F != 0 {
		goto ai
	}
	j = 98
	k = c
	l = d
	n = f
	goto a
Q:
	aa = 95
	if 1073741823 < E {
		j = aa
		k = c
		l = e
		n = f
		goto a
	}
	a1 = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		j = aa
		k = c
		l = e
		n = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = aa
	k = c
	l = e
	n = f
	goto a
R:
	Y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aM = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aM {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aM + 1
aj:
	aN = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aN {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aN + 1
ak:
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto D
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aP
	if aP != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
D:
	z = Y
	r = Z
	aQ = 5
	aR = b + 64
	goto S
T:
	if e == 0 {
		goto q
	}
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
	bX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(bX)+uint32(_consts[33])))
	if d == aY {
		goto C
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bY = m.G24
	if aZ == bY {
		bZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
		ab = bZ & 1
		goto p
	}
	b0 = m.G23
	if aZ == b0 {
		b6 = *(*float64)(unsafe.Add(a, uint32(d)+8))
		ab = base.F64_eq(b6, float64(0))
		goto p
	}
	b1 = m.Env.PyObject_RichCompare(m, d, aY, int32(2))
	a = m.M
	a0 = Fn640(m, b1)
	a = m.M
	if 0 <= a0 {
		ab = a0
		goto p
	}
	j = 96
	k = c
	l = d
	n = f
	goto a
ai:
	a2 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a2 {
		c = F
		e = d
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a3
	if a3 != 0 {
		c = F
		e = d
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = F
	e = d
	goto j
ag:
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	s = a6
	t = c
	u = d
	v = f
	goto y
}
func Fn1075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bp, b, X, bq, u, Y, J, Z, K, aa, br, bs, L, ab, N, ac int32
	var v, bt, bu, bv, bw, bx, ad, O, P, ae, by, af, ag, Q, n, o int32
	var bz, bA, bB, bC, ah, bD, ai, e, c, bE, aj, bF, bG, f, ak, bH int32
	var bI, al, w, am, bJ, bK, bL, bM, an, ao, bN, bO, x, ap, aq, ar int32
	var as, at, bP, bQ, y, au, av, aw, ax, ay, az, aA, aB, aC, r, aD int32
	var aE, bR, aF, bS, g, aG, bT, bU, z, aH, aI, aJ, aK, aL, aM, aN int32
	var bV, A, h, bW, bX, bY, i, aO, bZ, b0, B, aP, aQ, aR, aS, aT int32
	var aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4, R, a5, S, a6, a7 int32
	var T, U, V, C, D, E, a8, a9, j, k, ba, bb, bc, bd, d, be int32
	var W, bf, p, q, bg, bh, l, F, bi, bj, s, G, b1, b2, b3, H int32
	var bk, bl, I, bm, bn, bo, t int32
	var b4 int64
	_, _ = bv, b3
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	X = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bq
	b4 = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == 0 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto l
	}
	Y = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 3237
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, v+104387, b)
	a = m.M
e:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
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
	bo = m.G1
	Fn886(m, bo+3221, 896, bo+2447)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto e
	}
	bk = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bk {
		goto e
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = bl
	if bl != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 3237
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 21106
	b1 = m.G13
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = m.Env.PyErr_Format(m, b2, G+104387, b+32)
	a = m.M
	goto d
J:
	s = n + 2
	goto b
K:
	s = n + 3
	goto b
g:
	bD = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[38])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aj == 0 {
		goto L
	}
	bF = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	f = bF
M:
	ak = 897
	if f == 0 {
		d = ak
		goto a
	}
	bH = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[39])))
	al = Fn1003(m, f, bI)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if al < 0 {
		goto N
	}
	if 1073741823 < w {
		goto n
	}
	am = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
n:
	if al == 0 {
		goto O
	}
	bJ = m.G12
	if e == bJ {
		goto o
	}
	bK = m.G11
	if e == bK {
		goto o
	}
	bL = m.G5
	if e != bL {
		goto P
	}
o:
	bM = m.G12
	aC = base.B2i32(e == bM)
Q:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if aC != 0 {
		goto R
	}
	if 1073741823 < r {
		aE = r
		goto S
	}
	aD = r + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	aE = aD
S:
	bR = m.G40
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bR
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	aF = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bS
	g = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[41])))
	if g == 0 {
		goto T
	}
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aG + 1
U:
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[42])))
	z = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483645), g)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	if z != 0 {
		goto V
	}
	d = 899
a:
	be = m.G1
	Fn886(m, be+3221, d, be+2447)
	a = m.M
	W = 0
	bf = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bf == W {
		l = W
		goto j
	}
	p = W
	q = bf
k:
	bg = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bg {
		l = p
		goto j
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bh
	if bh != 0 {
		l = p
		goto j
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	l = p
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = l
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		t = l
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		t = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = l
	goto f
r:
	ad = (2 - l2) & 3
	if ad == 0 {
		Q = l2
		goto W
	}
	O = l2
	P = b + 56 + l2<<2
	ae = ad
X:
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if by == 0 {
		s = O
		goto b
	}
	af = O + 1
	ag = ae + -1
	if ag != 0 {
		O = af
		P = P + 4
		ae = ag
		goto X
	}
	Q = af
W:
	if uint32(l2+1) < 3 {
		goto g
	}
	n = Q
	o = b + 56 + Q<<2
Y:
	bz = *(*int32)(unsafe.Add(a, uint32(o)))
	if bz == 0 {
		s = n
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bA != 0 {
		goto Z
	}
	s = n + 1
	goto b
G:
	bw = m.G1
	bx = Fn978(m, l3, Y, b+64, b+56, l2, u, bw+3237)
	a = m.M
	if bx < 0 {
		goto d
	}
	goto r
l:
	if l2 != 2 {
		goto I
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ab {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ab + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto g
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aa {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aa + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	br = m.G1
	bs = Fn978(m, l3, Y, b+64, b+56, l2, u, br+3237)
	a = m.M
	if bs < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto r
H:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto m
Z:
	bB = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bB == 0 {
		goto J
	}
	bC = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bC == 0 {
		goto K
	}
	ah = n + 4
	if ah != 2 {
		n = ah
		o = o + 16
		goto Y
	}
	goto g
L:
	bG = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	f = bG
	goto M
s:
	m.Env.X_Py_Dealloc(m, bc)
	a = m.M
	d = bd
	goto a
h:
	if j == 0 {
		d = k
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		d = k
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		d = k
		goto a
	}
	bc = j
	bd = k
	goto s
t:
	a8 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a8 {
		j = C
		k = E
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a9
	if a9 != 0 {
		j = C
		k = E
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	j = C
	k = E
	goto h
u:
	if U == 0 {
		j = T
		k = V
		goto h
	}
	C = T
	D = U
	E = V
	goto t
v:
	if 1073741823 < R {
		goto w
	}
	a7 = R + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = a7
	if a7 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
w:
	T = 0
	U = a5
	V = a6
	goto u
T:
	R = aE
	a5 = 0
	S = c
	a6 = 899
	goto v
x:
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = a3 + 1
	p = a4
	q = c
	goto k
N:
	if 1073741823 < w {
		d = ak
		goto a
	}
	aA = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = 897
	if aA == 0 {
		bc = f
		bd = aB
		goto s
	}
	d = aB
	goto a
O:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	x = m.Env.PyObject_VectorcallMethod(m, bO, b+64, int32(-2147483646), int32(0))
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if x != 0 {
		goto af
	}
	d = 903
	goto a
P:
	an = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= an {
		aC = an
		goto Q
	}
	d = 898
	goto a
af:
	ar = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ar {
		goto z
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = as
	if as != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
z:
	at = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < at {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = at + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	y = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto A
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if y == 0 {
		d = 904
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aw {
		goto B
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ax
	if ax != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
B:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az < 1073741824 {
		a3 = az
		goto x
	}
	p = ay
	q = c
	goto k
c:
	a1 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741824 <= a2 {
		p = a1
		q = c
		goto k
	}
	a3 = a2
	goto x
C:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	goto c
R:
	if 1073741823 < r {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aN
	bV = m.G39
	A = Fn895(m, bV, b+68, -2147483647)
	a = m.M
	if A != 0 {
		goto ai
	}
	C = aN
	D = c
	E = 901
	goto t
V:
	aL = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aL {
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aM
	if aM == 0 {
		a0 = z
		goto C
	}
	goto c
ai:
	h = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if h == 0 {
		bW = *(*int32)(unsafe.Add(a, uint32(A)))
		R = bW
		a5 = c
		S = A
		a6 = 901
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	bX = m.G40
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bY = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[41])))
	if i == 0 {
		aW = h
		aX = c
		goto aj
	}
	aO = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aO {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aO + 1
ak:
	bZ = m.G1
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+uint32(_consts[42])))
	B = m.Env.PyObject_VectorcallMethod(m, b0, b+64, int32(-2147483645), i)
	a = m.M
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
D:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
E:
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	if B != 0 {
		goto al
	}
	aV = 0
	aW = aV
	aX = aV
aj:
	T = aW
	U = aX
	V = 901
	goto u
al:
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto c
	}
	a0 = B
	goto C
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, bg, b, bh, G, H, S, bi, bj, h, w, bk, bl, bm, x, T int32
	var c, U, V, bn, bo, i, W, X, Y, Z, aa, bp, bq, br, bs, bt int32
	var ab, y, bu, bv, bw, ac, ad, bx, by, d, ae, af, ag, ah, ai, bz int32
	var bA, n, aj, I, ak, al, am, an, J, bB, bC, f, ao, ap, aq, ar int32
	var as, at, bD, bE, bF, bG, bH, bI, bJ, e, au, av, aw, ax, bK, bL int32
	var ay, o, az, K, aA, aB, aC, aD, aE, bM, bN, aF, t, aG, aH, z int32
	var aI, bO, bP, u, aJ, aK, bQ, bR, A, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, aV, B, C, D, aW, aX, aY, aZ, L, a0, a1, a2, a3 int32
	var N, E, O, P, a4, a5, a6, a7, Q, p, q, r, s, a8, a9, j int32
	var k, l, ba, bb, bc, bd, g, F, be, bf, v int32
	var bS int64
	_, _, _, _ = bm, bt, bw, bH
	R = 0
	bg = m.G0
	b = bg - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bh = m.G1
	bS = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bS
	if l3 == R {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto a
	}
	if G == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 4815
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 104795
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, y+104387, b+32)
	a = m.M
a:
	a0 = m.G1
	Fn886(m, a0+4797, 1635, a0+2447)
	a = m.M
	v = 0
c:
	m.G0 = b + 112
	return v
b:
	F = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if F == 0 {
		v = g
		goto c
	}
	be = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < be {
		v = g
		goto c
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bf
	if bf != 0 {
		v = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	v = g
	goto c
d:
	if j == 0 {
		goto g
	}
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ba {
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bb
	if bb != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if l == 0 {
		g = k
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		g = k
		goto b
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		g = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	g = k
	goto b
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a8 {
		j = p
		k = q
		l = s
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	if a9 != 0 {
		j = p
		k = q
		l = s
		goto d
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	j = p
	k = q
	l = s
	goto d
m:
	a5 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	a7 = m.G1
	Fn886(m, a7+4797, a4, a7+2447)
	a = m.M
	Q = 0
	if O == Q {
		j = N
		k = Q
		l = P
		goto d
	}
	p = N
	q = Q
	r = O
	s = P
	goto e
o:
	N = a1
	E = i
	O = a2
	P = 0
	a4 = a3
	goto m
p:
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		goto q
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	aZ = m.G1
	Fn886(m, aZ+4797, 1637, aZ+2447)
	a = m.M
	L = 0
	p = L
	q = L
	r = n
	s = L
	goto e
f:
	aW = m.G1
	Fn886(m, aW+4797, D, aW+2447)
	a = m.M
	p = B
	q = 0
	r = n
	s = C
	goto e
r:
	p = o
	q = aV
	r = n
	s = t
	goto e
s:
	aU = m.G1
	Fn886(m, aU+4797, 1636, aU+2447)
	a = m.M
	g = 0
	goto b
F:
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[47])))
	d = m.T0[aa].(func(*base.Module, int32, int32) int32)(m, i, by)
	a = m.M
	if d != 0 {
		goto G
	}
	ae = 0
	a1 = ae
	a2 = ae
	a3 = 1636
	goto o
H:
	if h == 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ac {
		goto a
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ad
	if ad != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = U + 1
I:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = V
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	i = m.Env.PyObject_VectorcallMethod(m, bo, b+96, int32(-2147483647), V)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		goto t
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	if X != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if i == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+56))
	if Z == 0 {
		goto J
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa != 0 {
		goto F
	}
J:
	bp = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bp
	bq = m.G1
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, bq+52717, b)
	a = m.M
	ab = 0
	a1 = ab
	a2 = ab
	a3 = 1636
	goto o
k:
	if l2 != 1 {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = x
	c = x
	goto h
l:
	bi = m.G1
	bj = Fn978(m, l3, l1+l2<<2, b+96, b+92, l2, G, bi+4815)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if bj < 0 {
		goto H
	}
	if l2 != 0 {
		c = h
		goto h
	}
	if h != 0 {
		c = h
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 4815
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 104795
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, w+104387, b+64)
	a = m.M
	goto a
D:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = H
	goto l
G:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ah {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ah + 1
M:
	ai = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(ai)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	n = m.Env.PyObject_VectorcallMethod(m, bA, b+96, int32(-2147483646), int32(0))
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto i
	}
	I = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		al = I
		goto N
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto i
	}
	al = ak
N:
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	if am != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if n == 0 {
		goto s
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	f = m.Env.PyObject_VectorcallMethod(m, bC, b+96, int32(-2147483647), J)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aq = 1637
	if f == 0 {
		B = J
		C = 0
		D = aq
		goto f
	}
	ar = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+56))
	if as == 0 {
		goto P
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at != 0 {
		goto Q
	}
P:
	bD = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bD
	bE = m.G1
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, bE+52717, b+16)
	a = m.M
	goto p
Q:
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[47])))
	e = m.T0[at].(func(*base.Module, int32, int32) int32)(m, f, bJ)
	a = m.M
	if e == 0 {
		goto p
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aw {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aw + 1
R:
	ax = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	ay = 0
	o = m.Env.PyObject_VectorcallMethod(m, bL, b+96, int32(-2147483646), ay)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto j
	}
	K = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		aB = K
		goto S
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA
S:
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
j:
	aD = 0
	if o == aD {
		B = ay
		C = aD
		D = aq
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aE + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = n
	bM = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	aF = 0
	t = m.Env.PyObject_VectorcallMethod(m, bN, b+96, int32(-2147483645), aF)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto x
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if t == 0 {
		B = o
		C = aF
		D = 1638
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 1
	if z == 1073741823 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = z + 2
y:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aI
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	u = m.Env.PyObject_VectorcallMethod(m, bP, b+96, int32(-2147483647), aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto z
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	if u == 0 {
		N = o
		E = c
		O = n
		P = t
		a4 = 1639
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = t
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	A = m.Env.PyObject_VectorcallMethod(m, bR, b+96, int32(-2147483645), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		goto A
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	if aM != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	aN = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aN {
		goto B
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aO
	if aO != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	if A == 0 {
		B = o
		C = t
		D = 1639
		goto f
	}
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
C:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aV = aR
		goto r
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aV = aT
	goto r
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, T, b, U, o, p, s, V, W, f, i, X, Y, Z, j, t int32
	var c, u, v, aa, ab, d, w, x, ac, ad, ae, q, af, k, ag, ah int32
	var ai, y, z, aj, ak, al, am, an, ao, e, A, ap, aq, l, B, C int32
	var D, E, F, G, H, I, J, K, h, L, N, O, P, g, Q, R int32
	var S, n int32
	var ar int64
	_, _ = Z, ai
	r = 0
	T = m.G0
	b = T - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	U = m.G1
	ar = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	if l3 == r {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto g
	}
	switch l2 {
	case 0:
		goto h
	case 1:
		goto n
	default:
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 41822
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 104795
	ag = m.G13
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = m.Env.PyErr_Format(m, ah, k+104387, b)
	a = m.M
a:
	S = m.G1
	Fn886(m, S+41804, 1642, S+2447)
	a = m.M
	n = 0
d:
	m.G0 = b + 80
	return n
b:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		n = g
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		n = g
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	n = g
	goto d
e:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto i
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if e == 0 {
		g = h
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < O {
		g = h
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = P
	if P != 0 {
		g = h
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = h
	goto b
j:
	K = m.G1
	Fn886(m, K+41804, J, K+2447)
	a = m.M
	h = 0
	goto e
p:
	I = m.G1
	Fn886(m, I+41804, 1644, I+2447)
	a = m.M
	g = 0
	goto b
f:
	if e != 0 {
		goto q
	}
	J = 1645
	goto j
r:
	aj = m.G5
	if q != aj {
		goto s
	}
	ak = m.Env.PyLong_FromSsize_t(m, int32(0))
	a = m.M
	al = Fn1092(m, d, ak)
	a = m.M
	e = al
	goto f
t:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
c:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
u:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = v
	aa = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	d = m.Env.PyObject_VectorcallMethod(m, ab, b+64, int32(-2147483647), v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto k
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		goto p
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = m.G37
	ae = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[53])))
	if ac != ad {
		goto r
	}
	af = Fn1091(m, d, q)
	a = m.M
	e = af
	goto f
g:
	if l2 != 1 {
		goto o
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		c = j
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
	c = j
	goto c
h:
	V = m.G1
	W = Fn978(m, l3, l1+l2<<2, b+64, b+60, l2, o, V+41822)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W < 0 {
		goto t
	}
	if l2 != 0 {
		c = f
		goto c
	}
	if f != 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 41822
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = i + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i + 104795
	X = m.G13
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	Z = m.Env.PyErr_Format(m, Y, i+104387, b+32)
	a = m.M
	goto a
n:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < s {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = s + 1
v:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = p
	goto h
s:
	am = m.G1
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ao = m.Env.PyObject_VectorcallMethod(m, an, b+64, int32(-2147483646), int32(0))
	a = m.M
	e = ao
	goto f
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	ap = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	l = m.Env.PyObject_VectorcallMethod(m, aq, b+64, int32(-2147483645), int32(0))
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto l
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if l == 0 {
		J = 1646
		goto j
	}
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < D {
		goto m
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	if E != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	F = m.G5
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < G {
		h = F
		goto e
	}
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = G + 1
	h = H
	goto e
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, bm, b, H, I, J, W, K, X, L, Y, bn, bo, Z, bp, aa int32
	var bq, ab, n, ac, br, ad, bs, ae, o, af, bt, ag, bu, ah, p, bv int32
	var N, bw, q, ai, O, P, aj, Q, ak, bx, al, by, am, an, bz, ao int32
	var bA, bB, bC, ap, bD, aq, bE, j, bF, ar, as, bG, bH, bI, r, s int32
	var t, at, bJ, bK, bL, R, bM, k, au, av, bN, bO, bP, aw, e, bQ int32
	var bR, S, T, ax, ay, az, aA, c, aB, f, aC, bS, g, aD, d, aE int32
	var aF, aG, aH, aI, aJ, aK, bT, bU, u, aL, U, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, aW, aX, h, aY, i, v, aZ, a0, w, a1 int32
	var a2, x, a3, a4, y, a5, a6, z, a7, a8, a9, A, bV, bW, bX, B int32
	var ba, bb, C, bc, bd, D, be, bf, E, bg, bh, F, bi, bj, bk, l int32
	var bl, bY, bZ, b0 int64
	_, _, _ = bF, bI, bX
	G = 0
	bm = m.G0
	b = bm - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	bl = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bl
	H = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bZ
	b0 = *(*int64)(unsafe.Add(a, uint32(H)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == G {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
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
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 35203
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 21106
	bF = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto F
	}
	ar = j + 4536
G:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ar
	if l2 < 2 {
		goto H
	}
	as = 3
I:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, j+104387, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if C == 0 {
		goto f
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto f
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if D == 0 {
		goto g
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto g
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if E == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if F == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bk = m.G1
	Fn886(m, bk+35196, 1892, bk+2447)
	a = m.M
	l = 0
c:
	m.G0 = b + 128
	return l
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if B == 0 {
		goto b
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto b
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 35203
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+104387, b+32)
	a = m.M
	goto e
d:
	at = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bK = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bL = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[58])))
	R = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[59])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if k == 0 {
		goto J
	}
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		e = k
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = au + 1
	e = k
v:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bR = m.G22
	if bQ == bR {
		goto K
	}
	c = 0
	aB = b + 64 | 4
	f = e
	aC = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bJ
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bS = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[60])))
	if g == 0 {
		goto M
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aD + 1
N:
	d = m.Env.PyObject_Vectorcall(m, f, aB, aC, g)
	a = m.M
	if c == 0 {
		goto j
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto j
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aG = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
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
	if d != 0 {
		goto O
	}
	h = 1893
a:
	aY = m.G1
	Fn886(m, aY+35196, h, aY+2447)
	a = m.M
	i = 0
y:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto k
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto k
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a0
	if a0 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto l
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a1 {
		goto l
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a2
	if a2 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
l:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto m
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a3 {
		goto m
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a4
	if a4 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
m:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a5 {
		goto n
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a6
	if a6 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	z = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if z == 0 {
		l = i
		goto c
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a7 {
		l = i
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a8
	if a8 != 0 {
		l = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	l = i
	goto c
q:
	switch l2 + -2 {
	case 0:
		O = G
		goto z
	case 1:
		goto P
	default:
		goto E
	}
r:
	bn = m.G1
	bo = Fn978(m, l3, l1+l2<<2, b+64, b+96, l2, I, bn+35203)
	a = m.M
	if bo < 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if Z != 0 {
		n = Z
		goto Q
	}
	bp = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < aa {
		goto R
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = aa + 1
R:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ab
	n = ab
Q:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ac != 0 {
		o = ac
		goto S
	}
	br = m.G12
	ad = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < ad {
		goto T
	}
	bs = m.G12
	*(*int32)(unsafe.Add(a, uint32(bs))) = ad + 1
T:
	ae = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ae
	o = ae
S:
	af = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if af != 0 {
		p = af
		goto U
	}
	bt = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ag {
		goto V
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ag + 1
V:
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ah
	p = ah
U:
	if 1 < uint32(l2) {
		r = o
		s = n
		t = p
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bv == 0 {
		a9 = l2
		goto u
	}
	N = l2 + 1
	if N == 2 {
		r = o
		s = n
		t = p
		goto d
	}
	bw = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bw == 0 {
		a9 = N
		goto u
	}
	r = o
	s = n
	t = p
	goto d
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Y {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Y + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = L
	goto r
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < X {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = X + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = K
	goto s
D:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < W {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = W + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = J
	goto t
z:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = Q
	if O != 0 {
		an = O
		goto ab
	}
	bx = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < al {
		goto ac
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = al + 1
ac:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	an = am
ab:
	bz = m.G12
	ao = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ao {
		goto ad
	}
	bA = m.G12
	*(*int32)(unsafe.Add(a, uint32(bA))) = ao + 1
ad:
	bB = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bB
	bC = m.G5
	ap = *(*int32)(unsafe.Add(a, uint32(bC)))
	if 1073741823 < ap {
		goto ae
	}
	bD = m.G5
	*(*int32)(unsafe.Add(a, uint32(bD))) = ap + 1
ae:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aq
	bE = m.G12
	r = bE
	s = an
	t = aq
	goto d
P:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	O = q
	goto z
F:
	ar = j + 5039
	goto G
H:
	as = 2
	goto I
J:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto A
	}
	bN = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, av, bO)
	a = m.M
	if bP != 0 {
		goto ag
	}
	h = 1893
	goto a
A:
	aw = Fn899(m, R)
	a = m.M
	if aw != 0 {
		e = aw
		goto v
	}
	h = 1893
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ax {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ax + 1
ah:
	ay = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ay {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ay + 1
ai:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto B
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	c = T
	aB = b + 64
	f = S
	aC = 3
	goto L
M:
	if c == 0 {
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto o
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	V = 1893
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		h = V
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		h = V
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = V
	goto a
O:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aK + 1
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bK
	bT = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	u = m.Env.PyObject_VectorcallMethod(m, bU, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aL {
		goto p
	}
	U = aL + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		aN = U
		goto ak
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM
ak:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if u == 0 {
		h = 1894
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto C
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		i = aR
		goto y
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	i = aT
	goto y
}
func Fn1399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, bh, b, i, bi, bj, V, bk, bl, bm, bn, bo, bp, W, bq, C int32
	var X, Y, br, Z, aa, ab, ac, bs, J, bt, y, ad, ae, bu, bv, bw int32
	var af, l, ag, bx, ah, K, by, ai, L, bz, aj, N, bA, ak, bB, bC int32
	var f, bD, bE, al, bF, am, bG, bH, bI, bJ, u, an, ao, ap, aq, ar int32
	var as, at, O, g, bK, bL, au, bM, av, bN, bO, bP, aw, bQ, z, ax int32
	var ay, az, aA, bR, bS, bT, bU, bV, bW, D, bX, bY, bZ, b0, o, b1 int32
	var b2, aB, p, b3, aC, aD, aE, aF, b4, P, b5, A, aG, aH, b6, b7 int32
	var b8, aI, j, b9, ca, Q, R, aJ, aK, aL, aM, k, aN, h, aO, cb int32
	var cc, cd, q, aP, aQ, aR, aS, aT, aU, aV, aW, S, aX, aY, ce, aZ int32
	var T, cf, a0, cg, ch, e, ci, cj, B, a1, E, a2, ck, cl, cm, cn int32
	var F, a3, a4, a5, a6, co, a7, cp, G, a8, a9, cq, H, ba, bb, r int32
	var s, t, bc, bd, v, w, be, bf, c, d, U, cr, bg, x, I int32
	n = 0
	bh = m.G0
	b = bh - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bi {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		I = n
	}
g:
	m.G0 = b + 48
	return I
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn1293(m, l0)
	a = m.M
	I = x
	goto g
a:
	U = 0
	cr = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if cr == U {
		x = U
		goto b
	}
	bg = m.G1
	Fn1395(m)
	a = m.M
	Fn1282(m, bg+42789, d, bg+2208)
	a = m.M
	x = U
	goto b
d:
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		c = l1
		d = w
		goto a
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		c = l1
		d = w
		goto a
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	c = l1
	d = w
	goto a
c:
	bc = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bc {
		c = r
		d = t
		goto a
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bd
	if bd != 0 {
		c = r
		d = t
		goto a
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	c = r
	d = t
	goto a
h:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aC = m.Env.PyObject_IsInstance(m, b3, p)
	a = m.M
	if aC != -1 {
		goto D
	}
	v = p
	w = 251
	goto d
C:
	if l2 != 0 {
		goto E
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ag
	Fn1400(m, l, b+32, b+28, b+24)
	a = m.M
	Fn1376(m, l, b+44, b+40, b+36)
	a = m.M
	bx = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[64])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if ai == ag {
		goto F
	}
	L = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, K, ah)
	a = m.M
	if L == 0 {
		D = L
		goto i
	}
	g = L
G:
	bK = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bL = m.G37
	if bK != bL {
		goto H
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if au <= bM>>1 {
		goto I
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = av
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(bN+av<<2)))
	aw = bO
J:
	z = aw
K:
	if z == 0 {
		D = g
		goto i
	}
	ax = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ay
	if ay != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto n
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
n:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1375(m, l, bR, bS, bT)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	bV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1305(m, l, bU, bV, bW)
	a = m.M
	c = l
	d = 256
	goto a
L:
	ac = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[62])))
	J = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[63])))
	bt = *(*int32)(unsafe.Add(a, uint32(J)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bs, J, bt)
	a = m.M
	if y == 0 {
		goto M
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ad {
		p = y
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ad + 1
	p = y
	goto h
B:
	if l2 != 0 {
		goto N
	}
	c = l1
	d = 248
	goto a
A:
	bj = m.G5
	if l2 == bj {
		goto O
	}
	V = 245
	if l2 == 0 {
		c = l1
		d = V
		goto a
	}
	bk = m.G1
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetString(m, bm, bk+29677)
	a = m.M
	c = l1
	d = V
	goto a
O:
	bn = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bo = m.G5
	if bn != bo {
		goto L
	}
	bp = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < W {
		goto P
	}
	bq = m.G5
	*(*int32)(unsafe.Add(a, uint32(bq))) = W + 1
P:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto j
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = Y
	if Y != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	br = m.G5
	I = br
	goto g
N:
	Z = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aa {
		x = Z
		goto b
	}
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa + 1
	x = ab
	goto b
M:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto o
	}
	bu = m.G17
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_GivenExceptionMatches(m, ae, bv)
	a = m.M
	if bw != 0 {
		goto Q
	}
	c = l1
	d = 251
	goto a
o:
	af = Fn1285(m, J)
	a = m.M
	if af != 0 {
		p = af
		goto h
	}
	c = l1
	d = 251
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto o
i:
	bX = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bY = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bZ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn1375(m, l, bX, bY, bZ)
	a = m.M
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn1265(m, b0)
	a = m.M
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	Fn1265(m, b1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	Fn1265(m, b2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	aB = 258
	if D == o {
		c = l
		d = aB
		goto a
	}
	r = l
	s = D
	t = aB
	goto c
F:
	O = m.Env.PyObject_GetAttr(m, K, ah)
	a = m.M
	if O == 0 {
		D = O
		goto i
	}
	g = O
	goto G
E:
	bz = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[64])))
	N = *(*int32)(unsafe.Add(a, uint32(i)+12))
	bA = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bA)+72))
	if ak == 0 {
		goto R
	}
	bB = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, N, aj)
	a = m.M
	f = bB
S:
	if f != 0 {
		goto T
	}
	c = l1
	d = 258
	goto a
R:
	bC = m.Env.PyObject_GetAttr(m, N, aj)
	a = m.M
	f = bC
	goto S
T:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bE = m.G37
	if bD != bE {
		goto U
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if al <= bF>>1 {
		goto V
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = am
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = *(*int32)(unsafe.Add(a, uint32(bG+am<<2)))
	u = bH
p:
	if u != 0 {
		goto W
	}
	v = f
	w = 258
	goto d
U:
	bJ = Fn1402(m, f)
	a = m.M
	u = bJ
	goto p
V:
	bI = Fn1401(m, f)
	a = m.M
	u = bI
	goto p
W:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	ap = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ap {
		goto r
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aq
	if aq != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
r:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		x = ar
		goto b
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	x = at
	goto b
H:
	bQ = Fn1402(m, g)
	a = m.M
	z = bQ
	goto K
I:
	bP = Fn1401(m, g)
	a = m.M
	aw = bP
	goto J
D:
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if aC != 0 {
		goto e
	}
	aF = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[62])))
	P = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[63])))
	b5 = *(*int32)(unsafe.Add(a, uint32(P)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, b4, P, b5)
	a = m.M
	if A == 0 {
		goto X
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		j = A
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	j = A
t:
	b9 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ca = m.G22
	if b9 == ca {
		goto Y
	}
	k = j
	aN = b + 16
	h = 0
	aO = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	cb = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cc = m.G11
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cc
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cb
	cd = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[66])))
	if q == 0 {
		goto aa
	}
	aP = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aP {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aP + 1
ab:
	aQ = m.Env.PyObject_Vectorcall(m, k, aN, aO, q)
	a = m.M
	if h == 0 {
		goto k
	}
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto k
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	aT = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aT {
		goto u
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aU
	if aU != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
u:
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto v
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if aQ != 0 {
		goto ac
	}
	c = l1
	d = 252
	goto a
aa:
	H = 252
	if h == 0 {
		r = l1
		s = k
		t = H
		goto c
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		r = l1
		s = k
		t = H
		goto c
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	if bb != 0 {
		r = l1
		s = k
		t = H
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	r = l1
	s = k
	t = H
	goto c
e:
	ce = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[64])))
	T = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(T)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(cf)+72))
	if a0 == 0 {
		goto ad
	}
	cg = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, T, aZ)
	a = m.M
	e = cg
ae:
	if e != 0 {
		goto af
	}
	c = l1
	d = 254
	goto a
X:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto w
	}
	b6 = m.G17
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	b8 = m.Env.PyErr_GivenExceptionMatches(m, aH, b7)
	a = m.M
	if b8 != 0 {
		goto ag
	}
	c = l1
	d = 252
	goto a
w:
	aI = Fn1285(m, P)
	a = m.M
	if aI != 0 {
		j = aI
		goto t
	}
	c = l1
	d = 252
	goto a
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
Y:
	Q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	R = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aJ = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aJ + 1
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
ai:
	aL = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
x:
	k = Q
	aN = b + 12
	h = R
	aO = 2
	goto Z
ac:
	S = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aQ
	aX = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aX {
		goto e
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aY
	if aY != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	goto e
ad:
	ch = m.Env.PyObject_GetAttr(m, T, aZ)
	a = m.M
	e = ch
	goto ae
af:
	ci = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cj = m.G37
	B = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ci != cj {
		goto aj
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	E = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if a1 <= E {
		goto y
	}
	if E <= a1>>1 {
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a2 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = a2 + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E + 1
	ck = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(ck+E<<2))) = B
f:
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		goto z
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	if a6 != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	co = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(co)))
	if 1073741823 < a7 {
		goto al
	}
	cp = m.G5
	*(*int32)(unsafe.Add(a, uint32(cp))) = a7 + 1
al:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if G == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a8 {
		goto l
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a9
	if a9 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	cq = m.G5
	I = cq
	goto g
aj:
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	F = m.Env.PyObject_VectorcallMethod(m, cn, b+12, int32(-2147483646), int32(0))
	a = m.M
	if F != 0 {
		goto am
	}
	v = e
	w = 254
	goto d
y:
	cl = m.Env.PyList_Append(m, e, B)
	a = m.M
	if 0 <= cl {
		goto f
	}
	v = e
	w = 254
	goto d
am:
	a3 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a3 {
		goto f
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a4
	if a4 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto f
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var E, bn, b, V, F, G, W, H, X, I, Y, J, bo, bp, Z, bq int32
	var aa, br, ab, v, bs, K, bt, w, ac, L, N, ad, O, ae, bu, af int32
	var bv, ag, n, bw, ah, ai, bx, by, bz, o, aj, bA, p, bB, P, bC int32
	var q, ak, al, bD, bE, bF, am, d, bG, bH, Q, R, an, ao, ap, aq int32
	var k, r, ar, as, s, at, au, av, aw, ax, bI, S, bJ, t, ay, az int32
	var bK, bL, bM, aA, e, bN, bO, T, U, aB, aC, aD, aE, f, c, aF int32
	var aG, bP, h, aH, l, aI, aJ, aK, aL, aM, aN, aO, bQ, aP, bR, aQ int32
	var bS, bT, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3, a4 int32
	var i, j, a5, a6, a7, a8, g, x, a9, ba, y, bb, bc, z, bd, be int32
	var bf, A, bU, bV, bW, B, bg, bh, C, bi, bj, D, bk, bl, bm, u int32
	var bX, bY int64
	_, _, _ = bw, bz, bW
	E = 0
	bn = m.G0
	b = bn - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	V = m.G1
	bX = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == E {
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto e
	}
	if F == 0 {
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
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 19944
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 21106
	bw = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto H
	}
	ah = n + 4536
I:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto J
	}
	ai = 3
K:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bx = m.G13
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, n+104387, b)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bi {
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bj
	if bj != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto g
	}
	bk = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bk {
		goto g
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bl
	if bl != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	bm = m.G1
	Fn1653(m, bm+19912, 65, bm+1412)
	a = m.M
	u = 0
c:
	m.G0 = b + 112
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bg {
		goto b
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bh
	if bh != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = bf
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 19944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	bU = m.G13
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, A+104387, b+32)
	a = m.M
	goto e
a:
	aj = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(b)+68))
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bB = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[69])))
	P = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[70])))
	bC = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bB, P, bC)
	a = m.M
	if q == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		d = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
	d = q
t:
	bG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bH = m.G22
	if bG == bH {
		goto M
	}
	k = 0
	r = d
	ar = b + 84
	as = -2147483647
N:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = k
	s = Fn1652(m, r, ar, as)
	a = m.M
	if k == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
h:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto u
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if s == 0 {
		goto i
	}
	ax = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[69])))
	S = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[71])))
	bJ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bI, S, bJ)
	a = m.M
	if t == 0 {
		goto O
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		e = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ay + 1
	e = t
v:
	bN = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bO = m.G22
	if bN == bO {
		goto P
	}
	f = e
	c = 0
	aF = b + 80 | 4
	aG = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bA
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bP = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[72])))
	if h == 0 {
		goto R
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aH + 1
S:
	l = m.Env.PyObject_Vectorcall(m, f, aF, aG, h)
	a = m.M
	if c == 0 {
		goto j
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
j:
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	if l != 0 {
		goto T
	}
	aO = m.G1
	Fn1653(m, aO+19912, 78, aO+1412)
	a = m.M
U:
	a1 = 0
	i = a1
	j = a1
k:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a5 {
		goto y
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a6
	if a6 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
y:
	if j == 0 {
		g = i
		goto d
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a7 {
		g = i
		goto d
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a8
	if a8 != 0 {
		g = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = i
d:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		u = g
		goto c
	}
	bd = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bd {
		u = g
		goto c
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = be
	if be != 0 {
		u = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = g
	goto c
o:
	switch l2 + -2 {
	case 0:
		L = E
		goto z
	case 1:
		goto V
	default:
		goto G
	}
p:
	J = 0
	bo = m.G1
	bp = Fn1730(m, l3, l1+l2<<2, b+80, J, b+64, l2, F, bo+19944, J)
	a = m.M
	if bp < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		v = Z
		goto W
	}
	bq = m.G5
	aa = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < aa {
		goto X
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = aa + 1
X:
	ab = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	v = ab
W:
	if 1 < uint32(l2) {
		o = v
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bs == 0 {
		bf = l2
		goto s
	}
	K = l2 + 1
	if K == 2 {
		o = v
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(b+64+K<<2)))
	if bt == 0 {
		bf = K
		goto s
	}
	o = v
	goto a
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	goto p
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
z:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ad {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ad + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ae {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ae + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = O
	if L != 0 {
		o = L
		goto a
	}
	bu = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < af {
		goto ad
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = af + 1
ad:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	o = ag
	goto a
V:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ac {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ac + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	L = w
	goto z
H:
	ah = n + 5039
	goto I
J:
	ai = 2
	goto K
A:
	a4 = m.G1
	Fn1653(m, a4+19912, a2, a4+1412)
	a = m.M
	i = 0
	j = a3
	goto k
B:
	a2 = 78
	a3 = 0
	goto A
i:
	a0 = m.G1
	Fn1653(m, a0+19912, 77, a0+1412)
	a = m.M
	g = 0
	goto d
L:
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		goto af
	}
	bD = m.G17
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, al, bE)
	a = m.M
	if bF == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
af:
	am = Fn1655(m, P)
	a = m.M
	if am == 0 {
		goto i
	}
	d = am
	goto t
M:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	an = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < an {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = an + 1
ag:
	ao = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ao {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ao + 1
ah:
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto C
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	if aq != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
C:
	k = R
	r = Q
	ar = b + 80
	as = 2
	goto N
O:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto ai
	}
	bK = m.G17
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, az, bL)
	a = m.M
	if bM == 0 {
		goto B
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aA = Fn1655(m, S)
	a = m.M
	if aA == 0 {
		goto B
	}
	e = aA
	goto v
P:
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aB {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aB + 1
aj:
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
ak:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto D
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	f = T
	c = U
	aF = b + 80
	aG = 2
	goto Q
R:
	aV = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aV {
		goto E
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	if c == 0 {
		goto n
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aZ = m.G1
	Fn1653(m, aZ+19912, 78, aZ+1412)
	a = m.M
	goto U
T:
	bQ = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[73])))
	bR = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if aQ == 0 {
		goto al
	}
	bS = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, p, aP, l)
	a = m.M
	aR = bS
am:
	if 0 <= aR {
		goto an
	}
	a2 = 82
	a3 = l
	goto A
al:
	bT = m.Env.PyObject_SetAttr(m, p, aP, l)
	a = m.M
	aR = bT
	goto am
an:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		i = aS
		j = l
		goto k
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	i = aU
	j = l
	goto k
}
func Fn1898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var V, bi, b, W, x, X, G, Y, H, Z, I, aa, bj, bk, J, ab int32
	var K, ac, L, ad, y, bl, bm, bn, bo, bp, ae, af, N, O, bq, P int32
	var Q, l, n, br, bs, bt, bu, ag, c, ah, bv, bw, bx, ai, by, aj int32
	var bz, bA, d, R, bB, ak, bC, al, bD, bE, e, am, bF, S, bG, r int32
	var an, ao, bH, bI, bJ, ap, f, bK, aq, bL, ar, bM, bN, o, as, bO int32
	var bP, T, U, at, au, av, aw, ax, s, p, ay, q, az, aA, aB, aC int32
	var aD, aE, aF, bQ, k, aG, bR, bS, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, g, h, i, j, aU, aV, aW, aX, aY, aZ, a0 int32
	var a1, a2, a3, t, a4, u, z, a5, a6, A, a7, a8, B, a9, ba, v int32
	var C, bT, bU, bV, D, bb, bc, E, bd, be, F, bf, bg, bh, w int32
	var bW, bX int64
	_, _ = bn, bV
	V = 0
	bi = m.G0
	b = bi - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bW = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bW
	bX = *(*int64)(unsafe.Add(a, uint32(W)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bX
	if l3 == V {
		goto p
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto b
	}
	if x == 0 {
		goto p
	}
	X = l1 + l2<<2
	switch l2 {
	case 0:
		goto E
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto F
	default:
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 15730
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 21106
	bl = m.G13
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, y+104387, b)
	a = m.M
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		goto h
	}
	bd = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bd {
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = be
	if be != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	F = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if F == 0 {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bf {
		goto i
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bg
	if bg != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
i:
	bh = m.G1
	Fn1782(m, bh+15689, 272, bh+798)
	a = m.M
	w = 0
d:
	m.G0 = b + 112
	return w
b:
	D = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if D == 0 {
		goto c
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bb {
		goto c
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bc
	if bc != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 15730
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bT = m.G13
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, C+104387, b+32)
	a = m.M
	goto b
H:
	v = n + 2
	goto a
I:
	v = n + 3
	goto a
J:
	v = l2 + O
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ah + 1
K:
	bv = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bx = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[76])))
	by = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aj == 0 {
		goto L
	}
	bz = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, c, ai)
	a = m.M
	d = bz
M:
	R = 0
	if d != 0 {
		goto N
	}
	aS = 285
O:
	aT = 0
	g = R
	h = aT
	i = aT
	j = aS
f:
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto s
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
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
	if i == 0 {
		goto k
	}
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto k
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if h == 0 {
		t = j
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < a2 {
		t = j
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a3
	if a3 != 0 {
		t = j
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	t = j
g:
	a4 = m.G1
	Fn1782(m, a4+15689, t, a4+798)
	a = m.M
	u = 0
P:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto m
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a5 {
		goto m
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a6
	if a6 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
m:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto n
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a7 {
		goto n
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a8
	if a8 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		w = u
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a9 {
		w = u
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ba
	if ba != 0 {
		w = u
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	w = u
	goto d
t:
	ae = 3
	af = l2 & ae
	if af == ae {
		Q = l2
		goto Q
	}
	N = b + 64 + l2<<2
	O = 0
R:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		goto J
	}
	P = O + 1
	if af^P != 3 {
		N = N + 4
		O = P
		goto R
	}
	Q = l2 + P
Q:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 64 + Q<<2
	n = Q
S:
	br = *(*int32)(unsafe.Add(a, uint32(l)))
	if br == 0 {
		v = n
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bs != 0 {
		goto T
	}
	v = n + 1
	goto a
E:
	bo = m.G1
	bp = Fn1884(m, l3, X, b+80, b+64, l2, x, bo+15730)
	a = m.M
	if bp < 0 {
		goto b
	}
	goto t
p:
	if l2 != 3 {
		goto G
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = L
	goto e
q:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	bj = m.G1
	bk = Fn1884(m, l3, X, b+80, b+64, l2, x, bj+15730)
	a = m.M
	if bk < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto t
r:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = H
	goto q
F:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto r
T:
	bt = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bu == 0 {
		goto I
	}
	ag = n + 4
	if ag != 3 {
		l = l + 16
		n = ag
		goto S
	}
	goto e
L:
	bA = m.Env.PyObject_GetAttr(m, c, ai)
	a = m.M
	d = bA
	goto M
N:
	bB = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[77])))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if al == 0 {
		goto aa
	}
	bD = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	e = bD
ab:
	if e != 0 {
		goto ac
	}
	aS = 286
	goto O
aa:
	bE = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	e = bE
	goto ab
ac:
	am = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[78])))
	S = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[79])))
	bG = *(*int32)(unsafe.Add(a, uint32(S)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bF, S, bG)
	a = m.M
	if r == 0 {
		goto ad
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
u:
	bK = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[80])))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if ar == 0 {
		goto ae
	}
	bM = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, c, aq)
	a = m.M
	o = bM
af:
	as = 287
	if o == 0 {
		g = R
		h = f
		i = e
		j = as
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bP = m.G22
	if bO == bP {
		goto ag
	}
	ax = b + 84
	s = f
	p = 0
	ay = -2147483647
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	q = Fn1776(m, s, ax, ay)
	a = m.M
	if p == 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < az {
		goto o
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aA
	if aA != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aB = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aB {
		goto v
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aC
	if aC != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aD = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	aF = 0
	if q != 0 {
		goto ai
	}
	g = 0
	h = aF
	i = e
	j = as
	goto f
x:
	g = R
	h = 0
	i = e
	j = 287
	goto f
ad:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto aj
	}
	bH = m.G17
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_GivenExceptionMatches(m, ao, bI)
	a = m.M
	if bJ == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	ap = Fn1785(m, S)
	a = m.M
	if ap == 0 {
		goto x
	}
	f = ap
	goto u
ae:
	bN = m.Env.PyObject_GetAttr(m, c, aq)
	a = m.M
	o = bN
	goto af
ag:
	T = *(*int32)(unsafe.Add(a, uint32(f)+8))
	U = *(*int32)(unsafe.Add(a, uint32(f)+12))
	at = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < at {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = at + 1
ak:
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
al:
	av = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
y:
	ax = b + 80
	s = T
	p = U
	ay = 2
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bQ = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[81])))
	if k == 0 {
		goto am
	}
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aG + 1
an:
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[82])))
	aH = m.Env.PyObject_VectorcallMethod(m, bS, b+80, int32(-2147483646), k)
	a = m.M
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto A
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aM {
		goto B
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aN
	if aN != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
B:
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto C
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	aQ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aQ {
		goto D
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aR
	if aR != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
D:
	if aH != 0 {
		u = aH
		goto P
	}
	t = 282
	goto g
am:
	g = q
	h = aF
	i = e
	j = 282
	goto f
}
func Fn2672(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bs, b, ad, bt, A, ae, K, af, L, ag, bu, bv, N, ah, O, ai int32
	var B, bw, bx, by, bz, bA, aj, P, Q, ak, bB, al, am, R, r, s int32
	var bC, bD, bE, bF, an, bG, t, S, e, ao, bH, bI, ap, aq, ar, C int32
	var as, at, bJ, au, T, d, D, f, i, bK, bL, av, bM, U, aw, V int32
	var ax, ay, W, X, az, aA, bN, bO, bP, aB, aC, aD, aE, Y, c, E int32
	var aF, aG, aH, bQ, Z, bR, w, aI, aJ, bS, bT, bU, aK, g, bV, aL int32
	var bW, aM, bX, bY, u, bZ, b0, aa, ab, aN, aO, aP, aQ, x, aR, v int32
	var aS, h, aT, aU, aV, aW, aX, aY, aZ, b1, b2, b3, b4, a0, a1, a2 int32
	var a3, a4, b5, ac, a5, b6, a6, b7, a7, n, o, p, a8, a9, j, k int32
	var l, ba, bb, bc, bd, be, bf, bg, bh, bi, q, F, bj, bk, G, bl int32
	var bm, y, H, b8, b9, ca, I, bn, bo, J, bp, bq, br, z int32
	var cb int64
	_, _ = by, ca
	bs = m.G0
	b = bs - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ad = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bt
	cb = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = cb
	if l3 == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto d
	}
	if A == 0 {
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 55663
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, B+104387, b)
	a = m.M
e:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bp {
		goto k
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bq
	if bq != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
k:
	br = m.G1
	Fn2460(m, br+55627, 258, br+2690)
	a = m.M
	z = 0
f:
	m.G0 = b + 80
	return z
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto e
	}
	bn = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bn {
		goto e
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bo
	if bo != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 55663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 21106
	b8 = m.G13
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_Format(m, b9, H+104387, b+32)
	a = m.M
	goto d
J:
	y = r + 2
	goto a
K:
	y = r + 3
	goto a
g:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+60))
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = 0
	e = m.Env.PyList_New(m, S)
	a = m.M
	if e == S {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bH = m.G37
	if ao == bH {
		goto L
	}
	bI = m.G32
	if ao != bI {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if ap <= 1073741823 {
		goto N
	}
	T = 0
	d = t
	D = 0
t:
	f = 0
	i = T
l:
	if D != 0 {
		goto O
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G37
	av = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bK != bL {
		goto P
	}
	if av <= i {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+12))
	U = *(*int32)(unsafe.Add(a, uint32(bM+i<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	if aw < 1073741824 {
		ay = aw
		W = U
		goto u
	}
	X = U
v:
	c = X
	E = i + 1
Q:
	if f == 0 {
		goto m
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto m
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aH = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[85])))
	Z = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[86])))
	bR = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bQ, Z, bR)
	a = m.M
	if w == 0 {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		g = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aI + 1
	g = w
w:
	bV = m.G1
	aL = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[87])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aM == 0 {
		goto S
	}
	bX = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, c, aL)
	a = m.M
	u = bX
T:
	if u != 0 {
		goto U
	}
	n = g
	o = c
	p = 0
b:
	a8 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a8 {
		j = n
		k = p
		l = d
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a9
	if a9 != 0 {
		j = n
		k = p
		l = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	j = n
	k = p
	l = d
c:
	ba = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ba {
		goto x
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bb
	if bb != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if l == 0 {
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bc {
		goto n
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	if k == 0 {
		goto o
	}
	be = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < be {
		goto o
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bf
	if bf != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		goto h
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	if bh != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	bi = m.G1
	Fn2460(m, bi+55627, 261, bi+2690)
	a = m.M
	q = S
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto p
	}
	bj = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bj {
		goto p
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bk
	if bk != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
p:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		z = q
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bl {
		z = q
		goto f
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bm
	if bm != 0 {
		z = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	z = q
	goto f
y:
	aj = (2 - l2) & 3
	if aj == 0 {
		R = l2
		goto V
	}
	P = l2
	Q = b + 56 + l2<<2
	ak = aj
W:
	bB = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bB == 0 {
		y = P
		goto a
	}
	al = P + 1
	am = ak + -1
	if am != 0 {
		P = al
		Q = Q + 4
		ak = am
		goto W
	}
	R = al
V:
	if uint32(l2+1) < 3 {
		goto g
	}
	r = R
	s = b + 56 + R<<2
X:
	bC = *(*int32)(unsafe.Add(a, uint32(s)))
	if bC == 0 {
		y = r
		goto a
	}
	bD = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if bD != 0 {
		goto Y
	}
	y = r + 1
	goto a
G:
	bz = m.G1
	bA = Fn2662(m, l3, ae, b+64, b+56, l2, A, bz+55663)
	a = m.M
	if bA < 0 {
		goto d
	}
	goto y
r:
	if l2 != 2 {
		goto I
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto g
s:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = L
	bu = m.G1
	bv = Fn2662(m, l3, ae, b+64, b+56, l2, A, bu+55663)
	a = m.M
	if bv < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto y
H:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto s
Y:
	bE = *(*int32)(unsafe.Add(a, uint32(s+8)))
	if bE == 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(s+12)))
	if bF == 0 {
		goto K
	}
	an = r + 4
	if an != 2 {
		r = an
		s = s + 16
		goto X
	}
	goto g
M:
	ar = 0
	C = m.Env.PyObject_GetIter(m, t)
	a = m.M
	if C != 0 {
		goto ad
	}
	as = 0
	j = ar
	k = as
	l = as
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(t))) = ap + 1
	aq = 0
	T = aq
	d = t
	D = aq
	goto t
ad:
	at = 0
	bJ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	if au == at {
		j = ar
		k = at
		l = C
		goto c
	}
	T = -1
	d = C
	D = au
	goto t
ae:
	a7 = 0
	n = a7
	o = c
	p = a7
	goto b
af:
	Y = 0
	if f != 0 {
		n = Y
		o = f
		p = Y
		goto b
	}
	j = 0
	k = Y
	l = d
	goto c
i:
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if f != 0 {
		goto ag
	}
	q = e
	goto j
O:
	az = m.T0[D].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if az != 0 {
		c = az
		E = i
		goto Q
	}
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto i
	}
	bN = m.G27
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = Fn2484(m, aA, bO)
	a = m.M
	if bP == 0 {
		goto af
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
u:
	*(*int32)(unsafe.Add(a, uint32(W))) = ay + 1
	X = W
	goto v
P:
	if av <= i {
		goto i
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		X = V
		goto v
	}
	ay = ax
	W = V
	goto u
ag:
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(aD <= 1073741823) {
		q = e
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aE
	if aE != 0 {
		q = e
		goto j
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	q = e
	goto j
A:
	goto ae
R:
	aJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if aJ == 0 {
		goto ah
	}
	bS = m.G17
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_GivenExceptionMatches(m, aJ, bT)
	a = m.M
	if bU == 0 {
		goto A
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ah:
	aK = Fn2463(m, Z)
	a = m.M
	if aK == 0 {
		goto A
	}
	g = aK
	goto w
S:
	bY = m.Env.PyObject_GetAttr(m, c, aL)
	a = m.M
	u = bY
	goto T
U:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	b0 = m.G22
	if bZ == b0 {
		goto ai
	}
	x = g
	aR = -2147483646
	v = 0
	aS = b + 68
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bG
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = v
	h = Fn2447(m, x, aS, aR)
	a = m.M
	if v == 0 {
		goto q
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto q
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aV = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
B:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		goto C
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
C:
	aZ = 0
	if h != 0 {
		goto ak
	}
	n = 0
	o = c
	p = aZ
	goto b
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aN + 1
al:
	aO = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aO {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aO + 1
am:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	x = aa
	aR = 3
	v = ab
	aS = b + 64
	goto aj
ak:
	b1 = m.G12
	if h == b1 {
		goto E
	}
	b2 = m.G11
	if h == b2 {
		goto E
	}
	b3 = m.G5
	if h != b3 {
		goto an
	}
E:
	b4 = m.G12
	a2 = base.B2i32(h == b4)
ao:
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
	if a2 == 0 {
		f = c
		i = E
		goto l
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if b5 <= ac {
		goto ap
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a5 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = a5 + 1
aq:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ac + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(b6+ac<<2))) = c
	f = c
	i = E
	goto l
an:
	a0 = 0
	a1 = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if a0 <= a1 {
		a2 = a1
		goto ao
	}
	n = a0
	o = c
	p = h
	goto b
ap:
	a6 = 0
	b7 = m.Env.PyList_Append(m, e, c)
	a = m.M
	if b7 == a6 {
		f = c
		i = E
		goto l
	}
	n = a6
	o = c
	p = aZ
	goto b
}
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, bo, b, U, G, H, V, I, W, J, X, bp, bq, Y, br, Z int32
	var bs, aa, K, ab, bt, ac, bu, ad, L, bv, v, bw, bx, by, w, ae int32
	var af, x, ag, ah, y, ai, N, O, P, aj, bz, ak, bA, al, Q, bB int32
	var am, bC, an, c, o, bD, g, bE, bF, bG, k, bH, ao, ap, aq, bI int32
	var bJ, bK, z, ar, as, A, at, au, av, aw, ax, ay, az, bL, R, bM int32
	var p, aA, aB, bN, bO, bP, aC, d, h, q, bQ, bR, S, T, aD, aE int32
	var aF, aG, aH, r, l, aI, i, aJ, aK, aL, aM, aN, aO, aP, aQ, s int32
	var f, bS, aR, bT, aS, bU, bV, aT, aU, aV, bW, aW, bX, aX, bY, bZ int32
	var aY, j, b0, aZ, b1, a0, b2, b3, a1, a2, a3, a4, a5, a6, a7, a8 int32
	var a9, ba, bb, bc, B, C, bd, be, bf, bg, e, bh, n, D, bi, bj int32
	var E, bk, bl, F, bm, bn, t int32
	var b4, b5 int64
	_, _, _ = by, bH, bK
	u = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	b4 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[88])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b4
	b5 = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[89])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b5
	if l3 == u {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if G < 0 {
		goto f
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
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 77019
	bH = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ao = k + 4536
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ao
	if l2 < 1 {
		goto I
	}
	ap = 3
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ap
	if l2 < 1 {
		goto K
	}
	aq = k + 21106
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aq
	bI = m.G13
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, k+104387, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if z == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto h
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < at {
		goto h
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = au
	if au != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	av = m.G1
	Fn3507(m, av+74620, 230, av+1196)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
i:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto j
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bi {
		goto j
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bj
	if bj != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
j:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		t = n
		goto d
	}
	bm = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bm {
		t = n
		goto d
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bn
	if bn != 0 {
		t = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = n
	goto d
a:
	bh = m.G1
	Fn3507(m, bh+74620, e, bh+1196)
	a = m.M
	n = 0
	goto i
q:
	if ax == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		f = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ay + 1
	f = c
b:
	bS = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[92])))
	bT = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aS = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aS == 0 {
		goto N
	}
	bU = m.T0[aS].(func(*base.Module, int32, int32, int32) int32)(m, g, aR, f)
	a = m.M
	aT = bU
O:
	if 0 <= aT {
		goto P
	}
	B = f
	C = 235
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		e = C
		goto a
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		e = C
		goto a
	}
	bf = B
	bg = C
R:
	m.Env.X_Py_Dealloc(m, bf)
	a = m.M
	e = bg
	goto a
S:
	aw = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= aw {
		ax = aw
		goto q
	}
	e = 235
	goto a
e:
	bD = m.G12
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if c == bD {
		goto r
	}
	bE = m.G11
	if c == bE {
		goto r
	}
	bF = m.G5
	if c != bF {
		goto S
	}
r:
	bG = m.G12
	ax = base.B2i32(c == bG)
	goto q
m:
	switch l2 + -1 {
	case 0:
		N = 0
		O = u
		goto s
	case 1:
		ah = u
		goto t
	case 2:
		goto T
	default:
		goto F
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ae {
		goto c
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = af
	if af != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
n:
	bp = m.G1
	bq = Fn3589(m, l3, l1+l2<<2, b+64, b+80, l2, G, bp+77019)
	a = m.M
	if bq < 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if Y != 0 {
		K = Y
		goto U
	}
	br = m.G5
	Z = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < Z {
		goto V
	}
	bs = m.G5
	*(*int32)(unsafe.Add(a, uint32(bs))) = Z + 1
V:
	aa = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aa
	K = aa
U:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if ab != 0 {
		L = ab
		goto W
	}
	bt = m.G5
	ac = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < ac {
		goto X
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = ac + 1
X:
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ad
	L = ad
W:
	if l2 != 0 {
		c = K
		o = L
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if bv != 0 {
		c = K
		o = L
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 77019
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 5039
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 104795
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_Format(m, bx, v+104387, b+32)
	a = m.M
	goto f
o:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < X {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = X + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	goto n
p:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < W {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = W + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	goto o
E:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < V {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = V + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = H
	goto p
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = P
	if N != 0 {
		Q = N
		goto ac
	}
	bz = m.G5
	ak = *(*int32)(unsafe.Add(a, uint32(bz)))
	if 1073741823 < ak {
		goto ad
	}
	bA = m.G5
	*(*int32)(unsafe.Add(a, uint32(bA))) = ak + 1
ad:
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = al
	Q = al
ac:
	if O != 0 {
		c = Q
		o = O
		goto e
	}
	bB = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bB)))
	if 1073741823 < am {
		goto ae
	}
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(bC))) = am + 1
ae:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = an
	c = Q
	o = an
	goto e
t:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = ai + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = y
	N = y
	O = ah
	goto s
T:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ag {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ag + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	ah = x
	goto t
G:
	ao = k + 5039
	goto H
I:
	ap = 1
	goto J
K:
	aq = k + 104795
	goto L
u:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto v
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	a9 = 235
	if h == 0 {
		e = a9
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ba {
		e = a9
		goto a
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bb
	bc = 235
	if bb != 0 {
		e = bc
		goto a
	}
	bf = h
	bg = bc
	goto R
M:
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[90])))
	R = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[91])))
	bM = *(*int32)(unsafe.Add(a, uint32(R)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bL, R, bM)
	a = m.M
	if p == 0 {
		goto ah
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		d = p
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
	d = p
w:
	h = m.Env.PyDict_New(m)
	a = m.M
	if h == 0 {
		goto u
	}
	q = m.Env.PyDict_New(m)
	a = m.M
	if q == 0 {
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bR = m.G22
	if bQ == bR {
		goto ai
	}
	aH = b + 68
	r = d
	l = 0
	aI = -2147483646
aj:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l
	i = Fn3506(m, r, aH, aI)
	a = m.M
	if l == 0 {
		goto l
	}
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
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aP {
		goto z
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aQ
	if aQ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
z:
	if i != 0 {
		goto ak
	}
	e = 235
	goto a
ah:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto A
	}
	bN = m.G17
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_GivenExceptionMatches(m, aB, bO)
	a = m.M
	if bP != 0 {
		goto al
	}
	e = 235
	goto a
A:
	aC = Fn3509(m, R)
	a = m.M
	if aC != 0 {
		d = aC
		goto w
	}
	e = 235
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ai:
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	T = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aD {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aD + 1
am:
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = aE + 1
an:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
B:
	aH = b + 64
	r = S
	l = T
	aI = 3
	goto aj
ak:
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
	if s == 1073741823 {
		f = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s
	if s != 0 {
		f = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	f = i
	goto b
N:
	bV = m.Env.PyObject_SetAttr(m, g, aR, f)
	a = m.M
	aT = bV
	goto O
P:
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto C
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aV
	if aV != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
C:
	bW = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[93])))
	bX = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(bX)+76))
	if aX == 0 {
		goto ao
	}
	bY = m.T0[aX].(func(*base.Module, int32, int32, int32) int32)(m, g, aW, o)
	a = m.M
	aY = bY
ap:
	if 0 <= aY {
		goto aq
	}
	e = 236
	goto a
ao:
	bZ = m.Env.PyObject_SetAttr(m, g, aW, o)
	a = m.M
	aY = bZ
	goto ap
aq:
	j = m.Env.PyList_New(m, int32(0))
	a = m.M
	if j == 0 {
		e = 237
		goto a
	}
	b0 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[94])))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b1)+76))
	if a0 == 0 {
		goto ar
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, g, aZ, j)
	a = m.M
	a1 = b2
as:
	if 0 <= a1 {
		goto at
	}
	B = j
	C = 237
	goto Q
ar:
	b3 = m.Env.PyObject_SetAttr(m, g, aZ, j)
	a = m.M
	a1 = b3
	goto as
at:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a2 {
		goto D
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a3
	if a3 != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
D:
	a4 = m.G5
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < a5 {
		n = a4
		goto i
	}
	a6 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a6))) = a5 + 1
	n = a6
	goto i
}
func Fn5733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bq, b, ag, br, A, ah, P, ai, Q, aj, bs, bt, R, ak, S, al int32
	var B, bu, bv, bw, bx, by, am, T, U, an, bz, ao, ap, V, n, o int32
	var bA, bB, bC, bD, aq, bE, d, c, ar, C, as, bF, bG, bH, bI, at int32
	var bJ, au, bK, bL, f, bM, av, bN, aw, bO, bP, e, ax, ay, bQ, q int32
	var bR, bS, W, bT, bU, bV, g, bW, bX, bY, bZ, b0, X, az, aA, aB int32
	var b1, r, aC, aD, aE, Y, aF, aG, Z, aH, aI, aJ, aK, b2, j, aL int32
	var b3, b4, b5, aM, aN, aO, b6, aP, b7, aQ, b8, b9, h, aR, aS, ca int32
	var aT, cb, aU, cc, cd, p, aV, aW, ce, cf, D, aX, aY, aZ, a0, a1 int32
	var a2, a3, a4, a5, aa, ab, E, F, G, a6, a7, ac, a8, s, t, u int32
	var v, w, a9, ba, x, k, l, H, bb, bc, bd, be, bf, ad, cg, ae int32
	var I, af, bg, i, J, bh, bi, K, bj, bk, y, L, ch, ci, cj, N int32
	var bl, bm, O, bn, bo, bp, z int32
	var ck int64
	_, _ = bw, cj
	bq = m.G0
	b = bq - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ag = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = br
	ck = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ck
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
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto H
	case 1:
		goto q
	case 2:
		goto I
	default:
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 62561
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = B + 21106
	bu = m.G13
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, B+104387, b)
	a = m.M
d:
	O = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if O == 0 {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bn {
		goto i
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bo
	if bo != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
i:
	bp = m.G1
	Fn5516(m, bp+62521, 836, bp+2659)
	a = m.M
	z = 0
e:
	m.G0 = b + 80
	return z
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if N == 0 {
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bl {
		goto d
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bm
	if bm != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = L + 62561
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = L + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L + 21106
	ch = m.G13
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	cj = m.Env.PyErr_Format(m, ci, L+104387, b+32)
	a = m.M
	goto c
K:
	y = n + 2
	goto a
L:
	y = n + 3
	goto a
f:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+60))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	c = m.Env.PyDict_New(m)
	a = m.M
	if c != 0 {
		goto M
	}
	ar = m.G1
	Fn5516(m, ar+62521, 845, ar+2659)
	a = m.M
	i = 0
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if J == 0 {
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bh {
		goto j
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bi
	if bi != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
j:
	K = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if K == 0 {
		z = i
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bj {
		z = i
		goto e
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bk
	if bk != 0 {
		z = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	z = i
	goto e
r:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto N
	}
	T = l2
	U = b + 56 + l2<<2
	an = am
O:
	bz = *(*int32)(unsafe.Add(a, uint32(U)))
	if bz == 0 {
		y = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto O
	}
	V = ao
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = V
	o = b + 56 + V<<2
P:
	bA = *(*int32)(unsafe.Add(a, uint32(o)))
	if bA == 0 {
		y = n
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bB != 0 {
		goto Q
	}
	y = n + 1
	goto a
H:
	bx = m.G1
	by = Fn5653(m, l3, ah, b+64, b+56, l2, A, bx+62561)
	a = m.M
	if by < 0 {
		goto c
	}
	goto r
p:
	if l2 != 2 {
		goto J
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = S
	goto f
q:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	bs = m.G1
	bt = Fn5653(m, l3, ah, b+64, b+56, l2, A, bs+62561)
	a = m.M
	if bt < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto r
I:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ai {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ai + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P
	goto q
Q:
	bC = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bC == 0 {
		goto K
	}
	bD = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bD == 0 {
		goto L
	}
	aq = n + 4
	if aq != 2 {
		n = aq
		o = o + 16
		goto P
	}
	goto f
M:
	C = 0
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[97])))
	bG = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[98])))
	bH = m.Env.PyDict_SetItem(m, c, bF, bG)
	a = m.M
	if bH < C {
		goto s
	}
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[99])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto V
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, d, at)
	a = m.M
	f = bK
W:
	if f == 0 {
		goto s
	}
	bM = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bM)+uint32(_consts[100])))
	bN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)+72))
	if aw == 0 {
		goto X
	}
	bO = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, f, av)
	a = m.M
	e = bO
Y:
	if e == 0 {
		aa = C
		ab = f
		goto k
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto t
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bQ = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[101])))
	bR = m.G5
	if q != bR {
		goto Z
	}
	bS = m.G5
	if e != bS {
		goto g
	}
	r = 1
h:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if r == 0 {
		goto aa
	}
	aE = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[102])))
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741824 <= aF {
		j = Y
		goto v
	}
	aI = Y
	aJ = aF
	aK = aE + 842136
ab:
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ + 1
	b2 = *(*int32)(unsafe.Add(a, uint32(aK)))
	j = b2
v:
	aL = 0
	b3 = m.G1
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[103])))
	b5 = m.Env.PyDict_SetItem(m, c, b4, j)
	a = m.M
	if b5 < aL {
		aa = j
		ab = aL
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
ac:
	b6 = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(b6)+uint32(_consts[104])))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(b7)+72))
	if aQ == 0 {
		goto ad
	}
	b8 = m.T0[aQ].(func(*base.Module, int32, int32) int32)(m, d, aP)
	a = m.M
	h = b8
ae:
	aR = 846
	aS = 0
	if h != 0 {
		goto af
	}
	s = c
	t = d
	u = 0
	v = aS
	w = aR
x:
	a9 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a9 {
		x = s
		k = u
		l = v
		H = w
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ba
	if ba != 0 {
		x = s
		k = u
		l = v
		H = w
		goto l
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	x = s
	k = u
	l = v
	H = w
l:
	if l == 0 {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto m
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if k == 0 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bd {
		goto n
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = be
	if be != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
n:
	bf = m.G1
	Fn5516(m, bf+62521, H, bf+2659)
	a = m.M
	if x != 0 {
		ad = x
		goto y
	}
	i = 0
	goto b
z:
	if 1073741823 < af {
		i = I
		goto b
	}
	bg = af + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bg
	if bg != 0 {
		i = I
		goto b
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	i = I
	goto b
y:
	cg = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = ad
	I = 0
	af = cg
	goto z
o:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a6 {
		goto A
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a7
	if a7 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	ac = 0
	a8 = 845
	if E == ac {
		x = ac
		k = F
		l = G
		H = a8
		goto l
	}
	s = ac
	t = E
	u = F
	v = G
	w = a8
	goto x
k:
	E = aa
	F = 0
	G = ab
	goto o
s:
	aa = C
	ab = 0
	goto k
V:
	bL = m.Env.PyObject_GetAttr(m, d, at)
	a = m.M
	f = bL
	goto W
X:
	bP = m.Env.PyObject_GetAttr(m, f, av)
	a = m.M
	e = bP
	goto Y
ag:
	b1 = m.Env.PyUnicode_Equal(m, e, q)
	a = m.M
	r = base.B2i32(b1 != 0)
	goto h
g:
	g = m.Env.PyObject_RichCompare(m, e, q, int32(2))
	a = m.M
	if g != 0 {
		goto ah
	}
	E = C
	F = e
	G = 0
	goto o
Z:
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bT = m.G23
	if W == bT {
		goto g
	}
	bU = m.G24
	if W != bU {
		goto ai
	}
	if e != q {
		goto g
	}
	r = 1
	goto h
ai:
	bV = m.G25
	if W != bV {
		goto g
	}
	if e != q {
		goto ag
	}
	r = 1
	goto h
ah:
	bW = m.G12
	if g == bW {
		goto B
	}
	bX = m.G11
	if g == bX {
		goto B
	}
	bY = m.G5
	if g != bY {
		goto aj
	}
B:
	bZ = m.G12
	X = base.B2i32(g == bZ)
ak:
	az = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < az {
		goto C
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	if aA != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
C:
	aB = 0
	if aB <= X {
		r = X
		goto h
	}
	E = aB
	F = e
	G = 0
	goto o
aj:
	b0 = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	X = b0
	goto ak
aa:
	aG = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[105])))
	aH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aH {
		j = Z
		goto v
	}
	aI = Z
	aJ = aH
	aK = aG + 842140
	goto ab
ad:
	b9 = m.Env.PyObject_GetAttr(m, d, aP)
	a = m.M
	h = b9
	goto ae
af:
	ca = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(ca)+uint32(_consts[106])))
	cb = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(cb)+72))
	if aU == 0 {
		goto al
	}
	cc = m.T0[aU].(func(*base.Module, int32, int32) int32)(m, h, aT)
	a = m.M
	p = cc
am:
	if p != 0 {
		goto an
	}
	s = c
	t = d
	u = h
	v = aS
	w = aR
	goto x
al:
	cd = m.Env.PyObject_GetAttr(m, h, aT)
	a = m.M
	p = cd
	goto am
an:
	aV = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
D:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = c
	ce = m.G1
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	D = m.Env.PyObject_VectorcallMethod(m, cf, b+64, int32(-2147483644), int32(0))
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aX {
		goto E
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aY
	if aY != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aZ {
		goto F
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a0
	if a0 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
F:
	if D == 0 {
		a1 = m.G1
		Fn5516(m, a1+62521, 846, a1+2659)
		a = m.M
		ad = c
		goto y
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto G
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
G:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a4 <= 1073741823) {
		i = c
		goto b
	}
	a5 = a4 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = a5
	ae = c
	I = c
	af = a5
	goto z
}
func Fn5828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bC, b, U, bD, z, am, V, an, W, ao, X, ap, Y, aq, bE, bF int32
	var Z, ar, aa, as, ab, at, ac, au, A, bG, bH, bI, bJ, bK, av, aw int32
	var ad, ax, ae, bL, ay, az, af, n, o, bM, bN, bO, bP, aA, aB, s int32
	var bQ, c, B, bR, aC, bS, bT, bU, aD, bV, bW, aE, bX, aF, aG, aH int32
	var aI, h, aJ, aK, bY, bZ, ag, ah, aL, aM, b0, C, D, t, ai, aj int32
	var aN, f, aO, aP, ak, d, e, b1, i, aQ, aR, aS, E, aT, aU, aV int32
	var aW, aX, aY, aZ, a0, b2, b3, b4, b5, g, a1, b6, a2, a3, a4, a5 int32
	var a6, a7, a8, al, F, G, H, a9, ba, j, k, l, I, bb, bc, u int32
	var v, w, J, bd, be, bf, p, q, r, bg, bh, bi, bj, K, bk, bl int32
	var L, bm, bn, N, bo, bp, O, bq, br, x, P, b7, b8, b9, Q, bs int32
	var bt, R, bu, bv, S, bw, bx, T, by, bz, bA, y int32
	var bB, ca, cb int64
	_, _, _ = bI, bU, b9
	bC = m.G0
	b = bC - 144
	m.G0 = b
	bB = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bB
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bB
	U = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bD
	ca = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ca
	cb = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cb
	if l3 == 0 {
		goto t
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto t
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto I
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	case 4:
		goto J
	default:
	}
K:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = A + 14496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = A + 21106
	bG = m.G13
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, A+104387, b+16)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if R == 0 {
		goto h
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		goto h
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if S == 0 {
		goto i
	}
	bw = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bw {
		goto i
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bx
	if bx != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
i:
	T = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if T == 0 {
		goto j
	}
	by = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < by {
		goto j
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bz
	if bz != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
j:
	bA = m.G1
	Fn5516(m, bA+14456, 2570, bA+2659)
	a = m.M
	y = 0
d:
	m.G0 = b + 144
	return y
b:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if Q == 0 {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bs {
		goto c
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bt
	if bt != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = P + 14496
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = P + 21106
	b7 = m.G13
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, P+104387, b+48)
	a = m.M
	goto b
L:
	x = o + 2
	goto a
M:
	x = o + 3
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c = *(*int32)(unsafe.Add(a, uint32(b)+124))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = B
	bR = m.G5
	if c != bR {
		goto N
	}
	aC = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC + 14935
	bS = m.G4
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, aC+104551, b)
	a = m.M
	j = 0
	k = B
	l = 2581
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if I == 0 {
		u = j
		v = k
		w = l
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		u = j
		v = k
		w = l
		goto f
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		u = j
		v = k
		w = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = j
	v = k
	w = l
f:
	J = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if J == 0 {
		goto l
	}
	bd = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bd {
		goto l
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = be
	if be != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	bf = m.G1
	Fn5516(m, bf+14456, w, bf+2659)
	a = m.M
	p = 0
	q = u
	r = v
x:
	if r == 0 {
		goto m
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bg {
		goto m
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	if q == 0 {
		goto n
	}
	bi = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bi {
		goto n
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bj
	if bj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	K = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if K == 0 {
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bk {
		goto o
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bl
	if bl != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if L == 0 {
		goto p
	}
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bm {
		goto p
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bn
	if bn != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	N = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if N == 0 {
		goto q
	}
	bo = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bo {
		goto q
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bp
	if bp != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
q:
	O = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if O == 0 {
		y = p
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < bq {
		y = p
		goto d
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = br
	if br != 0 {
		y = p
		goto d
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	y = p
	goto d
y:
	av = 0
	aw = (av - l2) & 3
	if aw == av {
		af = l2
		goto O
	}
	ad = b + 112 + l2<<2
	ax = aw
	ae = l2
P:
	bL = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bL == 0 {
		x = ae
		goto a
	}
	ay = ae + 1
	az = ax + -1
	if az != 0 {
		ad = ad + 4
		ax = az
		ae = ay
		goto P
	}
	af = ay
O:
	if uint32(l2+-1) < 3 {
		goto e
	}
	n = b + 112 + af<<2
	o = af
Q:
	bM = *(*int32)(unsafe.Add(a, uint32(n)))
	if bM == 0 {
		x = o
		goto a
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bN != 0 {
		goto R
	}
	x = o + 1
	goto a
I:
	bJ = m.G1
	bK = Fn5653(m, l3, am, b+80, b+112, l2, z, bJ+14496)
	a = m.M
	if bK < 0 {
		goto b
	}
	goto y
t:
	if l2 != 4 {
		goto K
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ar = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ar {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ar + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	as = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < as {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = as + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = at + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	au = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < au {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = au + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ac
	goto e
u:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aq {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aq + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Y
	bE = m.G1
	bF = Fn5653(m, l3, am, b+80, b+112, l2, z, bE+14496)
	a = m.M
	if bF < 0 {
		goto b
	}
	if 3 < uint32(l2) {
		goto e
	}
	goto y
v:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < ap {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = ap + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = X
	goto u
w:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < ao {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = ao + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = W
	goto v
J:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = V
	goto w
R:
	bO = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bO == 0 {
		goto L
	}
	bP = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bP == 0 {
		goto M
	}
	aA = 4
	aB = o + aA
	if aB != aA {
		n = n + 16
		o = aB
		goto Q
	}
	goto e
N:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bV = m.G10
	bW = m.G1
	if aD == bV {
		goto aa
	}
	aE = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[111])))
	bX = m.G38
	if aD != bX {
		goto ab
	}
aa:
	aF = m.Env.PyDict_Size(m, c)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		t = c
		ai = 1
		aj = aF
		goto z
	}
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + aH
	t = c
	ai = aH
	aj = aF
z:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = t
	if t != 0 {
		f = t
		aO = ai
		aP = aj
		goto A
	}
	aN = 0
ac:
	u = aN
	v = 0
	w = 2581
	goto f
A:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ak
	d = ak
	e = ak
B:
	b1 = Fn5673(m, f, aP, b+140, b+136, b+132, aO)
	a = m.M
	switch b1 + 1 {
	case 0:
		F = d
		G = e
		H = 2581
		goto ad
	case 1:
		goto ae
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if e == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	aS = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aS
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if d == aS {
		goto s
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		goto s
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = aV
	aW = m.Env.PySequence_Contains(m, s, i)
	a = m.M
	if aV <= aW {
		goto af
	}
	al = 2582
C:
	F = E
	G = i
	H = al
ad:
	a9 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a9 {
		j = F
		k = G
		l = H
		goto k
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ba
	if ba != 0 {
		j = F
		k = G
		l = H
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	j = F
	k = G
	l = H
	goto k
D:
	f = h
	aO = aI
	aP = 0
	goto A
ab:
	if aE == 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aI = 0
	h = m.Env.PyObject_VectorcallMethod(m, aE, b+80, int32(-2147483647), aI)
	a = m.M
	if h != 0 {
		goto ah
	}
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = aJ
	aN = aJ
	goto ac
g:
	t = C
	ai = 0
	aj = D
	goto z
ag:
	b0 = m.Env.PyObject_GetIter(m, c)
	a = m.M
	C = b0
	D = 0
	goto g
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bY = m.G32
	if aK == bY {
		goto D
	}
	bZ = m.G37
	if aK == bZ {
		goto D
	}
	ag = m.Env.PyObject_GetIter(m, h)
	a = m.M
	ah = 0
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		C = ag
		D = ah
		goto g
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aM
	if aM != 0 {
		C = ag
		D = ah
		goto g
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	C = ag
	D = ah
	goto g
ae:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a4 {
		goto E
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a5
	if a5 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a6 = m.G5
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < a7 {
		p = a6
		q = d
		r = e
		goto x
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = a7 + 1
	p = a8
	q = d
	r = e
	goto x
af:
	if aW != 1 {
		d = E
		e = i
		goto B
	}
	aX = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	aZ = *(*int32)(unsafe.Add(a, uint32(aX)+56))
	if aZ == 0 {
		goto F
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto F
	}
	b2 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, s, i)
	a = m.M
	g = b2
G:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = g
	a1 = 2583
	if g == 0 {
		al = a1
		goto C
	}
	b6 = m.Env.PyObject_SetItem(m, bQ, E, g)
	a = m.M
	if b6 < 0 {
		al = a1
		goto C
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto H
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
H:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 0
	d = E
	e = i
	goto B
F:
	if aY == 0 {
		goto ai
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if b3 != 0 {
		b4 = Fn5520(m, s, i)
		a = m.M
		g = b4
		goto G
	}
ai:
	b5 = Fn5521(m, s, i)
	a = m.M
	g = b5
	goto G
}
func Fn5867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bk, b, V, v, W, E, X, F, Y, G, Z, bl, bm, H, aa int32
	var I, ab, J, ac, w, bn, bo, bp, bq, br, ad, ae, K, L, bs, N int32
	var O, j, k, bt, bu, bv, bw, af, bx, ag, d, by, c, bz, ah, bA int32
	var bB, l, x, ai, aj, bC, bD, ak, bE, al, bF, bG, h, bH, am, bI int32
	var an, bJ, bK, g, ao, ap, aq, ar, as, at, bL, bM, P, Q, au, av int32
	var aw, ax, r, n, ay, az, aA, aB, aC, aD, aE, bN, aF, bO, aG, bP int32
	var bQ, o, aH, aI, bR, aJ, bS, bT, s, R, aK, aL, aM, bU, aN, bV int32
	var aO, bW, bX, f, aP, aQ, aR, bY, bZ, aS, aT, S, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, e, a2, a3, a4, a5, a6, T, p, q, a7, a8, i int32
	var y, a9, ba, z, bb, bc, t, A, b0, b1, b2, B, bd, be, C, bf int32
	var bg, D, bh, bi, bj, u int32
	var b3, b4 int64
	_, _ = bp, b2
	U = 0
	bk = m.G0
	b = bk - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[112])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b3
	b4 = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[113])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b4
	if l3 == U {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto c
	}
	if v == 0 {
		goto n
	}
	W = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 21106
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+104387, b)
	a = m.M
d:
	C = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if C == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	D = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if D == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
h:
	bj = m.G1
	Fn5516(m, bj+89223, 3056, bj+2659)
	a = m.M
	u = 0
e:
	m.G0 = b + 96
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 21106
	b0 = m.G13
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, A+104387, b+32)
	a = m.M
	goto c
E:
	t = k + 2
	goto b
F:
	t = k + 3
	goto b
G:
	t = l2 + L
	goto b
f:
	bx = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[114])))
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	by = *(*int32)(unsafe.Add(a, uint32(b)+84))
	c = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if ah == 0 {
		goto H
	}
	bA = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	l = bA
I:
	x = 3059
	if l == 0 {
		e = x
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bC = m.G5
	if l == bC {
		goto r
	}
	bD = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[114])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if al == 0 {
		goto J
	}
	bF = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	h = bF
K:
	if h == 0 {
		e = x
		goto a
	}
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[114])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if an == 0 {
		goto L
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, d, am)
	a = m.M
	g = bJ
M:
	if g == 0 {
		goto s
	}
	ao = Fn5703(m, h, g)
	a = m.M
	if ao < 0 {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ap {
		goto t
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aq
	if aq != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	if ao == 0 {
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = at + 1
N:
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bM = m.G22
	if bL == bM {
		goto O
	}
	r = d
	n = 0
	ay = b + 68
	az = -2147483647
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = n
	aA = Fn5509(m, r, ay, az)
	a = m.M
	if n == 0 {
		goto i
	}
	aB = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aB {
		goto i
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aC
	if aC != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
i:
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
	if aA != 0 {
		p = c
		q = aA
		goto j
	}
	e = 3060
a:
	a2 = m.G1
	Fn5516(m, a2+89223, e, a2+2659)
	a = m.M
	p = c
	q = 0
j:
	a7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a7 {
		i = q
		goto k
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	if a8 != 0 {
		i = q
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto l
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		goto l
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
l:
	z = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if z == 0 {
		u = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		u = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		u = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto e
w:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto Q
	}
	K = b + 80 + l2<<2
	L = 0
R:
	bs = *(*int32)(unsafe.Add(a, uint32(K)))
	if bs == 0 {
		goto G
	}
	N = L + 1
	if ae^N != 3 {
		K = K + 4
		L = N
		goto R
	}
	O = l2 + N
Q:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + O<<2
	k = O
S:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt == 0 {
		t = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bu != 0 {
		goto T
	}
	t = k + 1
	goto b
B:
	bq = m.G1
	br = Fn5653(m, l3, W, b+64, b+80, l2, v, bq+89259)
	a = m.M
	if br < 0 {
		goto c
	}
	goto w
n:
	if l2 != 3 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = J
	goto f
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	bl = m.G1
	bm = Fn5653(m, l3, W, b+64, b+80, l2, v, bl+89259)
	a = m.M
	if bm < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto w
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
C:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
T:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bv == 0 {
		goto E
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bw == 0 {
		goto F
	}
	af = k + 4
	if af != 3 {
		j = j + 16
		k = af
		goto S
	}
	goto f
H:
	bB = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	l = bB
	goto I
x:
	m.Env.X_Py_Dealloc(m, a3)
	a = m.M
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn5516(m, a5+89223, a4, a5+2659)
	a = m.M
	T = 0
	if a6 == T {
		i = T
		goto k
	}
	p = a6
	q = T
	goto j
s:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto y
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	if g == 0 {
		e = x
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		e = x
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	a1 = 3059
	if a0 == 0 {
		a3 = g
		a4 = a1
		goto x
	}
	e = a1
	goto a
r:
	bN = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[115])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if aG == 0 {
		goto aa
	}
	bP = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, c, aF)
	a = m.M
	o = bP
ab:
	if o != 0 {
		goto ac
	}
	e = 3061
	goto a
J:
	bG = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	h = bG
	goto K
L:
	bK = m.Env.PyObject_GetAttr(m, d, am)
	a = m.M
	g = bK
	goto M
O:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ad:
	av = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = av + 1
ae:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto z
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	r = P
	n = Q
	ay = b + 64
	az = 2
	goto P
aa:
	bQ = m.Env.PyObject_GetAttr(m, c, aF)
	a = m.M
	o = bQ
	goto ab
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto A
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
A:
	bR = m.G5
	if o != bR {
		goto af
	}
	aJ = 3063
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[116])))
	s = Fn5503(m, bT)
	a = m.M
	if s == 0 {
		e = aJ
		goto a
	}
	R = 0
	Fn5551(m, s, R, R, R)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aK {
		e = aJ
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aL
	aM = 3063
	if aL != 0 {
		e = aM
		goto a
	}
	a3 = s
	a4 = aM
	goto x
af:
	bU = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[115])))
	bV = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(bV)+72))
	if aO == 0 {
		goto ag
	}
	bW = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, c, aN)
	a = m.M
	f = bW
ah:
	aP = 3065
	if f == 0 {
		e = aP
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aQ {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ + 1
ai:
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aR
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	aS = m.Env.PyObject_VectorcallMethod(m, bZ, b+64, int32(-2147483647), aR)
	a = m.M
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		goto m
	}
	S = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S != 0 {
		aV = S
		goto aj
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	aU = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU
aj:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aW
	if aW != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if aS == 0 {
		e = aP
		goto a
	}
	p = c
	q = aS
	goto j
ag:
	bX = m.Env.PyObject_GetAttr(m, c, aN)
	a = m.M
	f = bX
	goto ah
}
func Fn6540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, bo, b, Z, u, aa, G, ab, H, ac, I, ad, bp, bq, J, ae int32
	var K, af, L, ag, v, br, bs, bt, bu, bv, ah, ai, N, O, bw, P int32
	var Q, n, o, bx, by, bz, bA, aj, e, ak, bB, R, bC, bD, S, T int32
	var al, am, an, ao, q, p, ap, aq, c, ar, as, at, au, av, aw, d int32
	var ax, ay, bE, bF, bG, az, bH, bI, bJ, aA, bK, aB, bL, aC, bM, bN int32
	var f, r, bO, bP, aD, bQ, g, aE, aF, aG, aH, bR, l, aI, bS, bT int32
	var w, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, U, aV, aW int32
	var aX, h, aY, aZ, a0, a1, a2, a3, a4, a5, a6, i, j, a7, bU, V int32
	var W, X, a8, x, y, a9, ba, k, z, bb, bc, A, bd, be, B, bf int32
	var bg, s, C, bV, bW, bX, D, bh, bi, E, bj, bk, F, bl, bm, bn int32
	var t int32
	var bY, bZ int64
	_, _ = bt, bX
	Y = 0
	bo = m.G0
	b = bo - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Z = m.G1
	bY = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[118])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bY
	bZ = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[119])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bZ
	if l3 == Y {
		goto n
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto d
	}
	if u == 0 {
		goto n
	}
	aa = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 21106
	br = m.G13
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, v+104387, b)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	bn = m.G1
	Fn6406(m, bn+89042, 1296, bn+1553)
	a = m.M
	t = 0
f:
	m.G0 = b + 96
	return t
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < bh {
		goto e
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bi
	if bi != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 89259
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 21106
	bV = m.G13
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, C+104387, b+32)
	a = m.M
	goto d
F:
	s = o + 2
	goto b
G:
	s = o + 3
	goto b
H:
	s = l2 + O
	goto b
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ak + 1
I:
	bB = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = m.G22
	if bC == bD {
		goto J
	}
	q = e
	p = 0
	ap = b + 68
	aq = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	c = Fn6392(m, q, ap, aq)
	a = m.M
	if p == 0 {
		goto k
	}
	ar = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ar {
		goto k
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = as
	if as != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	at = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < at {
		goto q
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = au
	if au != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	if c != 0 {
		goto L
	}
	av = m.G1
	Fn6406(m, av+89042, 1299, av+1553)
	a = m.M
	k = 0
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto l
	}
	bb = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < bb {
		goto l
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = bc
	if bc != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto m
	}
	bd = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bd {
		goto m
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = be
	if be != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		t = k
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < bf {
		t = k
		goto f
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bg
	if bg != 0 {
		t = k
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	t = k
	goto f
r:
	ah = 3
	ai = l2 & ah
	if ai == ah {
		Q = l2
		goto M
	}
	N = b + 80 + l2<<2
	O = 0
N:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	if bw == 0 {
		goto H
	}
	P = O + 1
	if ai^P != 3 {
		N = N + 4
		O = P
		goto N
	}
	Q = l2 + P
M:
	if uint32(l2) < 3 {
		goto g
	}
	n = b + 80 + Q<<2
	o = Q
O:
	bx = *(*int32)(unsafe.Add(a, uint32(n)))
	if bx == 0 {
		s = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if by != 0 {
		goto P
	}
	s = o + 1
	goto b
C:
	bu = m.G1
	bv = Fn6510(m, l3, aa, b+64, b+80, l2, u, bu+89259)
	a = m.M
	if bv < 0 {
		goto d
	}
	goto r
n:
	if l2 != 3 {
		goto E
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < af {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = af + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto g
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	bp = m.G1
	bq = Fn6510(m, l3, aa, b+64, b+80, l2, u, bp+89259)
	a = m.M
	if bq < 0 {
		goto d
	}
	if 2 < uint32(l2) {
		goto g
	}
	goto r
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto o
D:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto p
P:
	bz = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bz == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bA == 0 {
		goto G
	}
	aj = o + 4
	if aj != 3 {
		n = n + 16
		o = aj
		goto O
	}
	goto g
J:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
W:
	am = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = am + 1
X:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	q = S
	p = T
	ap = b + 64
	aq = 2
	goto K
L:
	aw = 1300
	d = m.Env.PyDict_New(m)
	a = m.M
	if d != 0 {
		goto Y
	}
	i = 0
	j = aw
a:
	a7 = m.G1
	Fn6406(m, a7+89042, j, a7+1553)
	a = m.M
	bU = *(*int32)(unsafe.Add(a, uint32(c)))
	V = 0
	W = i
	X = bU
Z:
	if 1073741823 < X {
		goto t
	}
	a8 = X + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if W == 0 {
		k = V
		goto h
	}
	x = V
	y = W
aa:
	a9 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a9 {
		k = x
		goto h
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ba
	if ba != 0 {
		k = x
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	k = x
	goto h
Y:
	ax = 0
	ay = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[120])))
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[121])))
	bG = m.Env.PyDict_SetItem(m, d, bE, bF)
	a = m.M
	if bG < ax {
		goto u
	}
	az = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[122])))
	bI = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[123])))
	bJ = m.Env.PyDict_SetItem(m, d, bH, bI)
	a = m.M
	if bJ < 0 {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aA + 1
ab:
	bK = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[124])))
	bL = *(*int32)(unsafe.Add(a, uint32(R)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aC == 0 {
		goto ac
	}
	bM = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, R, aB)
	a = m.M
	f = bM
ad:
	r = 0
	if f == r {
		h = r
		goto c
	}
	bO = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[125])))
	aD = m.Env.PyDict_GetItemWithError(m, d, f)
	a = m.M
	if aD != 0 {
		g = aD
		goto ae
	}
	bQ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bQ != 0 {
		goto af
	}
	g = bP
ae:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aE + 1
ag:
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aF {
		goto v
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aH = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bR
	l = *(*int32)(unsafe.Add(a, uint32(aH)+uint32(_consts[127])))
	if l == 0 {
		goto ah
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aI + 1
ai:
	bS = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[128])))
	w = m.Env.PyObject_VectorcallMethod(m, bT, b+64, int32(-2147483647), l)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aJ {
		goto w
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aK
	if aK != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	aL = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aL {
		goto x
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aM
	if aM != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aN = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aN {
		goto y
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aO
	if aO != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if w != 0 {
		goto aj
	}
	i = d
	j = 1301
	goto a
z:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	i = a4
	j = a6
	goto a
c:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto A
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	a0 = 1301
	if h != 0 {
		goto ak
	}
	i = d
	j = a0
	goto a
ah:
	h = g
	goto c
af:
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		h = r
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		h = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = r
	goto c
u:
	aT = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aT {
		i = ax
		j = aw
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	U = 0
	aV = 1300
	if aU == U {
		a4 = U
		a5 = d
		a6 = aV
		goto z
	}
	i = U
	j = aV
	goto a
ac:
	bN = m.Env.PyObject_GetAttr(m, R, aB)
	a = m.M
	f = bN
	goto ad
aj:
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
B:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(aR <= 1073741823) {
		x = c
		y = d
		goto aa
	}
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	V = c
	W = d
	X = aS
	goto Z
ak:
	a1 = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(a1 <= 1073741823) {
		i = d
		j = a0
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a2
	a3 = 1301
	if a2 != 0 {
		i = d
		j = a3
		goto a
	}
	a4 = d
	a5 = h
	a6 = a3
	goto z
}
func Fn6574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, X, bg, t, Y, F, Z, G, aa, bh, bi, H, ab, I, ac int32
	var u, bj, bk, bl, bm, bn, ad, J, K, ae, bo, af, ag, L, k, l int32
	var bp, bq, br, bs, ah, bt, c, ai, v, aj, bu, bv, bw, bx, ak, by int32
	var al, bz, bA, n, bB, bC, N, O, am, an, ao, ap, aq, o, p, ar int32
	var e, as, at, au, av, aw, ax, ay, az, bD, P, bE, q, aA, aB, bF int32
	var bG, bH, aC, d, bI, aD, bJ, aE, bK, bL, f, w, aF, bM, bN, Q int32
	var R, aG, aH, aI, aJ, aK, h, i, aL, bO, S, bP, bQ, j, aM, x int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, aZ, y, T, a0 int32
	var a1, a2, a3, a4, U, bR, V, z, W, a5, g, A, a6, a7, B, a8 int32
	var a9, r, C, bS, bT, bU, D, ba, bb, E, bc, bd, be, s int32
	var bV int64
	_, _, _ = bl, bw, bU
	bf = m.G0
	b = bf - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	X = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	bV = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bV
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
	Y = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto m
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u + 64384
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = u + 21106
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, u+104387, b+16)
	a = m.M
e:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto h
	}
	bc = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bc {
		goto h
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bd
	if bd != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
h:
	be = m.G1
	Fn6406(m, be+64327, 1770, be+1553)
	a = m.M
	s = 0
f:
	m.G0 = b + 112
	return s
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ba {
		goto e
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bb
	if bb != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = C + 64384
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + 21106
	bS = m.G13
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	bU = m.Env.PyErr_Format(m, bT, C+104387, b+48)
	a = m.M
	goto d
E:
	r = k + 2
	goto b
F:
	r = k + 3
	goto b
g:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ai + 1
G:
	v = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if v != 0 {
		goto H
	}
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aj + 15851
	bu = m.G14
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, aj+50000, b)
	a = m.M
I:
	aZ = 1771
	y = c
	T = 0
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
n:
	a2 = m.G1
	Fn6406(m, a2+64327, aZ, a2+1553)
	a = m.M
	if T != 0 {
		U = T
		goto o
	}
	g = 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if B == 0 {
		s = g
		goto f
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		s = g
		goto f
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		s = g
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	s = g
	goto f
p:
	ad = (2 - l2) & 3
	if ad == 0 {
		L = l2
		goto K
	}
	J = l2
	K = b + 72 + l2<<2
	ae = ad
L:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if bo == 0 {
		r = J
		goto b
	}
	af = J + 1
	ag = ae + -1
	if ag != 0 {
		J = af
		K = K + 4
		ae = ag
		goto L
	}
	L = af
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	k = L
	l = b + 72 + L<<2
M:
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if bp == 0 {
		r = k
		goto b
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bq != 0 {
		goto N
	}
	r = k + 1
	goto b
B:
	bm = m.G1
	bn = Fn6510(m, l3, Y, b+80, b+72, l2, t, bm+64384)
	a = m.M
	if bn < 0 {
		goto d
	}
	goto p
l:
	if l2 != 2 {
		goto D
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = I
	goto g
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	bh = m.G1
	bi = Fn6510(m, l3, Y, b+80, b+72, l2, t, bh+64384)
	a = m.M
	if bi < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto p
C:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto m
N:
	br = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if br == 0 {
		goto E
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bs == 0 {
		goto F
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto M
	}
	goto g
q:
	if 1073741823 < V {
		g = z
		goto c
	}
	a5 = V + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = a5
	if a5 != 0 {
		g = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
	g = z
	goto c
o:
	bR = *(*int32)(unsafe.Add(a, uint32(U)))
	V = bR
	z = 0
	W = U
	goto q
a:
	a4 = m.G1
	Fn6406(m, a4+64327, 1772, a4+1553)
	a = m.M
	U = e
	goto o
S:
	if 1073741823 < w {
		goto a
	}
	a3 = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
T:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G22
	if bB == bC {
		goto U
	}
	aq = -2147483647
	o = 0
	p = c
	ar = b + 84
V:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = o
	e = Fn6392(m, p, ar, aq)
	a = m.M
	if o == 0 {
		goto j
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < as {
		goto j
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = at
	if at != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
j:
	au = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
s:
	if e != 0 {
		goto W
	}
	ay = m.G1
	Fn6406(m, ay+64327, 1771, ay+1553)
	a = m.M
	g = 0
	goto c
H:
	bx = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[131])))
	by = *(*int32)(unsafe.Add(a, uint32(v)+4))
	al = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if al == 0 {
		goto X
	}
	bz = m.T0[al].(func(*base.Module, int32, int32) int32)(m, v, ak)
	a = m.M
	n = bz
Y:
	if n != 0 {
		goto T
	}
	goto I
X:
	bA = m.Env.PyObject_GetAttr(m, v, ak)
	a = m.M
	n = bA
	goto Y
U:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < am {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = am + 1
Z:
	an = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < an {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = an + 1
aa:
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
	aq = 2
	o = O
	p = N
	ar = b + 80
	goto V
W:
	az = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[132])))
	P = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[133])))
	bE = *(*int32)(unsafe.Add(a, uint32(P)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bD, P, bE)
	a = m.M
	if q == 0 {
		goto ab
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aA {
		d = q
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aA + 1
	d = q
u:
	bI = m.G1
	aD = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[134])))
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if aE == 0 {
		goto ac
	}
	bK = m.T0[aE].(func(*base.Module, int32, int32) int32)(m, d, aD)
	a = m.M
	f = bK
ad:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if f == 0 {
		goto S
	}
	if 1073741823 < w {
		goto v
	}
	aF = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	bM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bN = m.G22
	if bM == bN {
		goto ae
	}
	aK = b + 80 | 4
	h = f
	i = 0
	aL = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = i
	bO = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bO
	S = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bQ
	j = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[136])))
	if j == 0 {
		goto ag
	}
	aM = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aM {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aM + 1
ah:
	x = m.Env.PyObject_Vectorcall(m, h, aK, aL, j)
	a = m.M
	if i == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		goto x
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	if x == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aT {
		goto y
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aU
	if aU != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if aV <= 1073741823 {
		goto ai
	}
	g = e
	goto c
ab:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto aj
	}
	bF = m.G17
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, aB, bG)
	a = m.M
	if bH == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aj:
	aC = Fn6409(m, P)
	a = m.M
	if aC == 0 {
		goto a
	}
	d = aC
	goto u
ac:
	bL = m.Env.PyObject_GetAttr(m, d, aD)
	a = m.M
	f = bL
	goto ad
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aG = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aG {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aG + 1
ak:
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aH {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH + 1
al:
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	aK = b + 80
	h = Q
	i = R
	aL = 2
	goto af
ag:
	aX = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
A:
	if i == 0 {
		goto a
	}
	aZ = 1772
	y = i
	T = e
	goto J
ai:
	aW = aV + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aW
	V = aW
	z = e
	W = e
	goto q
}
func Fn6944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ah, bw, b, bx, S, T, ai, by, bz, j, D, bA, bB, bC, E, aj int32
	var U, ak, w, bD, V, bE, x, al, F, bF, bG, bH, am, an, ao, bI int32
	var bJ, bK, ap, e, bL, aq, bM, bN, bO, W, bP, bQ, X, Y, ar, as int32
	var at, au, p, y, av, aw, bR, c, ax, ay, az, aA, aB, bS, Z, bT int32
	var z, aC, aD, bU, bV, bW, aE, f, aF, bX, aa, bY, A, aG, aH, bZ int32
	var b0, b1, aI, d, b2, aJ, b3, aK, b4, b5, g, G, H, b6, aL, b7 int32
	var b8, b9, ca, aM, cb, cc, cd, ce, cf, ab, ac, aN, aO, aP, aQ, q int32
	var aR, k, aS, cg, l, aT, r, aU, aV, aW, aX, aY, aZ, a0, a1, ad int32
	var a2, a3, a4, ch, a5, a6, a7, a8, a9, ba, bb, bc, bd, be, bf, bg int32
	var I, s, t, u, i, v, bh, bi, bj, bk, J, K, L, N, O, bl int32
	var bm, n, B, o, P, bn, bo, bp, bq, br, ae, ci, af, ag, Q, bs int32
	var h, R, bt, bu, bv, C int32
	var cj, ck int64
	_, _, _, _, _ = bC, bH, bO, b9, cd
	ah = 0
	bw = m.G0
	b = bw - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	bx = m.G1
	cj = *(*int64)(unsafe.Add(a, uint32(bx)+uint32(_consts[137])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = cj
	if l3 == ah {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = F + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + 104795
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, F+104387, b+48)
	a = m.M
a:
	bv = m.G1
	Fn6807(m, bv+58415, 133, bv+839)
	a = m.M
	C = 0
d:
	m.G0 = b + 128
	return C
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if R == 0 {
		C = h
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bt {
		C = h
		goto d
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bu
	if bu != 0 {
		C = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	C = h
	goto d
p:
	if 1073741823 < ag {
		h = Q
		goto b
	}
	bs = ag + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = bs
	if bs != 0 {
		h = Q
		goto b
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	h = Q
	goto b
q:
	ci = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ae
	ag = ci
	Q = 0
	goto p
e:
	if n == 0 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bn {
		goto f
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bo
	if bo != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
f:
	if o == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	br = m.G1
	Fn6807(m, br+58415, P, br+839)
	a = m.M
	if B != 0 {
		ae = B
		goto q
	}
	h = 0
	goto b
r:
	bl = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bl {
		n = J
		B = K
		o = N
		P = O
		goto e
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bm
	if bm != 0 {
		n = J
		B = K
		o = N
		P = O
		goto e
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	n = J
	B = K
	o = N
	P = O
	goto e
c:
	bh = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bh {
		goto s
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bi
	if bi != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	if i == 0 {
		goto h
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bj {
		goto h
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bk
	if bk != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if t == 0 {
		n = s
		B = c
		o = u
		P = v
		goto e
	}
	J = s
	K = c
	L = t
	N = u
	O = v
	goto r
t:
	I = 0
	s = I
	t = I
	u = I
	i = I
	v = 136
	goto c
u:
	bg = 0
	s = bd
	t = be
	u = bg
	i = bg
	v = bf
	goto c
v:
	bc = m.G1
	Fn6807(m, bc+58415, 136, bc+839)
	a = m.M
	ae = c
	goto q
i:
	bb = m.G1
	Fn6807(m, bb+58415, 134, bb+839)
	a = m.M
	h = 0
	goto b
j:
	bL = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bL != 0 {
		goto I
	}
	aq = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = aq + 48454
	bM = m.G14
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, aq+50000, b)
	a = m.M
	W = 0
	J = W
	K = W
	L = e
	N = W
	O = 134
	goto r
J:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto K
	}
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, ao, bJ)
	a = m.M
	if bK == 0 {
		goto i
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	ap = Fn6810(m, V)
	a = m.M
	if ap == 0 {
		goto i
	}
	e = ap
	goto j
L:
	if j == 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto a
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = an
	if an != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
k:
	ak = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bD = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[138])))
	V = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[139])))
	bE = *(*int32)(unsafe.Add(a, uint32(V)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bD, V, bE)
	a = m.M
	if x == 0 {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		e = x
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	e = x
	goto j
n:
	if l2 != 1 {
		goto H
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = aj + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	U = E
	goto k
o:
	by = m.G1
	bz = Fn6927(m, l3, l1+l2<<2, b+112, b+108, l2, S, by+58639)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bz < 0 {
		goto L
	}
	if l2 != 0 {
		U = j
		goto k
	}
	if j != 0 {
		U = j
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+96))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = D + 58639
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D + 104795
	bA = m.G13
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, D+104387, b+80)
	a = m.M
	goto a
G:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ai {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ai + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = T
	goto o
I:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = m.G22
	if bP == bQ {
		goto O
	}
	p = 0
	y = e
	av = b + 116
	aw = -2147483646
P:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = U
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = p
	bR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bR
	c = Fn6806(m, y, av, aw)
	a = m.M
	if p == 0 {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ax {
		goto l
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ay
	if ay != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
w:
	if c == 0 {
		goto i
	}
	aB = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[138])))
	Z = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[140])))
	bT = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	z = m.Env.X_PyDict_GetItem_KnownHash(m, bS, Z, bT)
	a = m.M
	if z == 0 {
		goto Q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aC {
		f = z
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = aC + 1
	f = z
x:
	aF = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[138])))
	aa = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[141])))
	bY = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bX, aa, bY)
	a = m.M
	if A == 0 {
		goto R
	}
	aG = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aG {
		d = A
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aG + 1
	d = A
y:
	b2 = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[142])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aK == 0 {
		goto S
	}
	b4 = m.T0[aK].(func(*base.Module, int32, int32) int32)(m, c, aJ)
	a = m.M
	g = b4
T:
	G = 136
	H = 0
	if g == H {
		bd = d
		be = H
		bf = G
		goto u
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if b6 != 0 {
		goto U
	}
	aL = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aL + 48902
	b7 = m.G14
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	b9 = m.Env.PyErr_Format(m, b8, aL+50000, b+16)
	a = m.M
	s = d
	t = H
	u = g
	i = 0
	v = G
	goto c
O:
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < ar {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = ar + 1
V:
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
W:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto z
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	p = Y
	y = X
	av = b + 112
	aw = 3
	goto P
Q:
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto X
	}
	bU = m.G17
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_GivenExceptionMatches(m, aD, bV)
	a = m.M
	if bW == 0 {
		goto v
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	aE = Fn6810(m, Z)
	a = m.M
	if aE == 0 {
		goto v
	}
	f = aE
	goto x
R:
	aH = m.Env.PyErr_Occurred(m)
	a = m.M
	if aH == 0 {
		goto Y
	}
	bZ = m.G17
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b1 = m.Env.PyErr_GivenExceptionMatches(m, aH, b0)
	a = m.M
	if b1 == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Y:
	aI = Fn6810(m, aa)
	a = m.M
	if aI == 0 {
		goto t
	}
	d = aI
	goto y
S:
	b5 = m.Env.PyObject_GetAttr(m, c, aJ)
	a = m.M
	g = b5
	goto T
U:
	ca = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if ca == 0 {
		aM = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = aM + 48886
		cb = m.G14
		cc = *(*int32)(unsafe.Add(a, uint32(cb)))
		cd = m.Env.PyErr_Format(m, cc, aM+50000, b+32)
		a = m.M
		s = d
		t = H
		u = g
		i = 0
		v = G
		goto c
	}
	ce = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cf = m.G22
	if ce == cf {
		goto Z
	}
	q = d
	aR = b + 112 | 4
	k = 0
	aS = -2147483648
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = k
	ck = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ck
	cg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[143])))
	if l == 0 {
		a2 = q
		a3 = g
		a4 = k
		goto ab
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aT {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aT + 1
ac:
	r = m.Env.PyObject_Vectorcall(m, q, aR, aS, l)
	a = m.M
	if k == 0 {
		goto m
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aU {
		goto m
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aV
	if aV != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
m:
	aW = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aW {
		goto A
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aX
	if aX != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	aY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto C
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
C:
	if r != 0 {
		goto ad
	}
	ad = 0
	a2 = ad
	a3 = ad
	a4 = ad
ab:
	s = a2
	t = 0
	u = a3
	i = a4
	v = G
	goto c
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aN {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aN + 1
ae:
	aO = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aO {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aO + 1
af:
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
	q = ab
	aR = b + 112
	k = ac
	aS = 1
	goto aa
ad:
	ch = m.Env.PyObject_SetAttr(m, c, f, r)
	a = m.M
	if ch == -1 {
		bd = 0
		be = r
		bf = 135
		goto u
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a5 {
		goto E
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(a9 <= 1073741823) {
		h = c
		goto b
	}
	ba = a9 + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ba
	af = c
	ag = ba
	Q = c
	goto p
}
func Fn8097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bB, c, bC, w, am, h, r, an, bD, bE, bF, ao, bG, bH, ap, aq int32
	var ar, A, B, bI, as, b, C, N, at, s, bJ, bK, au, bL, O, av int32
	var P, aw, ax, Q, R, ay, az, bM, bN, bO, aA, aB, aC, aD, D, aE int32
	var aF, aG, bP, S, bQ, x, aH, aI, bR, bS, bT, aJ, t, bU, q, f int32
	var aK, aL, T, bV, aM, aN, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5 int32
	var b6, E, b7, F, U, aO, d, V, aP, b8, b9, aQ, ca, cb, cc, e int32
	var W, cd, aR, aS, ce, cf, cg, ch, ci, cj, ck, cl, cm, cn, co, G int32
	var cp, H, X, aT, i, aU, cq, Y, cr, y, aV, aW, cs, ct, cu, aX int32
	var u, cv, aY, g, aZ, a0, Z, cw, a1, a2, cx, cy, cz, cA, cB, cC int32
	var cD, cE, cF, cG, cH, I, aa, cI, J, ab, a3, j, ac, cJ, cK, cL int32
	var a4, a5, cM, cN, cO, a6, ad, ae, af, ag, a7, v, a8, a9, ba, bb int32
	var bc, bd, cP, ah, cQ, ai, be, bf, K, aj, ak, bg, L, bh, bi, bj int32
	var bk, bl, bm, k, l, n, o, p, bn, bo, bp, bq, br, bs, bt, bu int32
	var bv, bw, bx, by, al, cR, bz, z, bA int32
	_ = bF
	bB = m.G0
	c = bB - 48
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if bC != 0 {
		bA = 0
		goto H
	}
	if l2 == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = 0
	h = m.Env.PyList_New(m, am)
	a = m.M
	if h == am {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if r != 0 {
		goto I
	}
	an = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 99464
	bD = m.G35
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, an+5851, c)
	a = m.M
	L = 0
f:
	bh = L
	bi = 0
J:
	bj = 0
	bk = bh
	bl = bi
K:
	bm = 0
	k = bj
	l = bk
	n = bl
	o = bm
	p = bm
a:
	bn = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bn {
		goto q
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	if bo != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
q:
	if l == 0 {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bp {
		goto g
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bq
	if bq != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	if n == 0 {
		goto h
	}
	br = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < br {
		goto h
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bs
	if bs != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bt {
		goto i
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bu
	if bu != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if p == 0 {
		goto j
	}
	bv = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bv {
		goto j
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bw
	if bw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bx {
		goto b
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = by
	if by != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
b:
	al = 0
	cR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cR == al {
		z = al
		goto c
	}
	bz = m.G1
	Fn8100(m)
	a = m.M
	Fn7978(m, bz+29050, 83, bz+1015)
	a = m.M
	z = al
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn7992(m, l0)
	a = m.M
	bA = z
H:
	m.G0 = c + 48
	return bA
I:
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bG = m.G37
	if ao == bG {
		goto L
	}
	bH = m.G32
	if ao != bH {
		goto M
	}
L:
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if ap <= 1073741823 {
		goto N
	}
	b = r
	C = 0
	N = 0
r:
	at = c + 44
	s = N
O:
	if C != 0 {
		goto P
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bK = m.G37
	au = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bJ != bK {
		goto Q
	}
	if au <= s {
		goto d
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(bL+s<<2)))
	av = *(*int32)(unsafe.Add(a, uint32(O)))
	if av < 1073741824 {
		ax = av
		Q = O
		goto s
	}
	R = O
t:
	aC = s + 1
	aD = R
R:
	D = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = aD
	if D == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	aG = m.G1
	bP = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[144])))
	S = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[145])))
	bQ = *(*int32)(unsafe.Add(a, uint32(S)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, bP, S, bQ)
	a = m.M
	if x == 0 {
		goto S
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		t = x
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aH + 1
	t = x
u:
	bU = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bU
	q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = q
	f = Fn7984(m, t, at, -2147483647, q)
	a = m.M
	if f == q {
		aj = t
		ak = q
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto v
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
v:
	T = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bV = m.G25
	if T != bV {
		goto T
	}
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if aM <= 1073741823 {
		goto U
	}
	d = f
m:
	V = *(*int32)(unsafe.Add(a, uint32(w)+12))
	aP = *(*int32)(unsafe.Add(a, uint32(V)+4))
	b8 = m.G10
	b9 = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[146])))
	if aP == b8 {
		goto V
	}
	ca = m.G38
	if aP != ca {
		goto W
	}
V:
	cb = Fn8099(m, V, aQ)
	a = m.M
	e = cb
X:
	if e == 0 {
		aj = d
		ak = q
		goto l
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	cd = m.G25
	if W != cd {
		goto Y
	}
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if aR <= 1073741823 {
		goto Z
	}
	i = e
n:
	aU = m.G1
	cq = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[144])))
	Y = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[147])))
	cr = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, cq, Y, cr)
	a = m.M
	if y == 0 {
		goto aa
	}
	aV = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aV {
		u = y
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aV + 1
	u = y
w:
	cv = *(*int32)(unsafe.Add(a, uint32(w)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cv
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aY
	g = Fn7984(m, u, at, -2147483647, aY)
	a = m.M
	if g != 0 {
		goto ab
	}
	k = u
	l = b
	n = d
	o = 0
	p = i
	goto a
M:
	ar = 0
	A = m.Env.PyObject_GetIter(m, r)
	a = m.M
	if A != 0 {
		goto ac
	}
	bh = 0
	bi = ar
	goto J
N:
	*(*int32)(unsafe.Add(a, uint32(r))) = ap + 1
	aq = 0
	b = r
	C = aq
	N = aq
	goto r
ac:
	B = 0
	bI = *(*int32)(unsafe.Add(a, uint32(A)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if as == B {
		k = B
		l = A
		n = ar
		o = B
		p = B
		goto a
	}
	b = A
	C = as
	N = -1
	goto r
l:
	bg = 0
	k = bg
	l = b
	n = aj
	o = ak
	p = bg
	goto a
ad:
	aj = 0
	ak = v
	goto l
d:
	aA = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aA {
		z = h
		goto c
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aB
	if aB != 0 {
		z = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	z = h
	goto c
P:
	ay = m.T0[C].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if ay != 0 {
		aC = s
		aD = ay
		goto R
	}
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto d
	}
	bM = m.G27
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = Fn8005(m, az, bN)
	a = m.M
	if bO == 0 {
		L = b
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(Q))) = ax + 1
	R = Q
	goto t
Q:
	if au <= s {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+16+s<<2)))
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		R = P
		goto t
	}
	ax = aw
	Q = P
	goto s
S:
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto ae
	}
	bR = m.G17
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	bT = m.Env.PyErr_GivenExceptionMatches(m, aI, bS)
	a = m.M
	if bT == 0 {
		L = b
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aJ = Fn7981(m, S)
	a = m.M
	if aJ == 0 {
		L = b
		goto f
	}
	t = aJ
	goto u
x:
	if 1073741823 < U {
		d = F
		goto m
	}
	aO = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		d = F
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	d = F
	goto m
T:
	bW = m.G24
	if T != bW {
		goto af
	}
	bX = m.G24
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+44))
	bZ = m.T0[bY].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	E = bZ
y:
	if E != 0 {
		goto ag
	}
	bj = f
	bk = b
	bl = 0
	goto K
U:
	aN = aM + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	F = f
	U = aN
	goto x
af:
	b0 = m.G23
	if T == b0 {
		b1 = m.G23
		b2 = *(*int32)(unsafe.Add(a, uint32(b1)+44))
		b3 = m.T0[b2].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		E = b3
		goto y
	}
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[148])))
	b6 = m.Env.PyObject_Format(m, f, b5)
	a = m.M
	E = b6
	goto y
ag:
	b7 = *(*int32)(unsafe.Add(a, uint32(f)))
	F = E
	U = b7
	goto x
W:
	cc = m.Env.PyObject_GetItem(m, V, aQ)
	a = m.M
	e = cc
	goto X
z:
	if 1073741823 < X {
		i = H
		goto n
	}
	aT = X + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		i = H
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = H
	goto n
Y:
	ce = m.G24
	if W != ce {
		goto ah
	}
	cf = m.G24
	cg = *(*int32)(unsafe.Add(a, uint32(cf)+44))
	ch = m.T0[cg].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	G = ch
A:
	if G != 0 {
		goto ai
	}
	k = e
	l = b
	n = d
	o = q
	p = 0
	goto a
Z:
	aS = aR + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	H = e
	X = aS
	goto z
ah:
	ci = m.G23
	if W == ci {
		cj = m.G23
		ck = *(*int32)(unsafe.Add(a, uint32(cj)+44))
		cl = m.T0[ck].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		G = cl
		goto A
	}
	cm = m.G1
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+uint32(_consts[148])))
	co = m.Env.PyObject_Format(m, e, cn)
	a = m.M
	G = co
	goto A
ai:
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	H = G
	X = cp
	goto z
e:
	ac = m.G1
	cJ = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cK
	cL = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	a5 = 6
	cM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	cO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	a6 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ad = 25
	ae = 31
	af = 2
	ag = 7
	a7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	v = Fn8094(m, c+16, a5, cM+cN+cO+a5, a6<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a6)>>(uint(af)%32))&ag|(a4<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a4)>>(uint(af)%32))&ag)|(a7<<(uint(ad)%32)>>(uint(ae)%32)+int32(uint32(a7)>>(uint(af)%32))&ag))
	a = m.M
	if v != 0 {
		goto aj
	}
	k = j
	l = b
	n = d
	o = 0
	p = i
	goto a
B:
	if 1073741823 < ab {
		j = J
		goto e
	}
	a3 = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	if a3 != 0 {
		j = J
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = J
	goto e
ak:
	cI = *(*int32)(unsafe.Add(a, uint32(g)))
	J = I
	ab = cI
	goto B
o:
	k = 0
	l = b
	n = d
	o = aa
	p = i
	goto a
aa:
	aW = m.Env.PyErr_Occurred(m)
	a = m.M
	if aW == 0 {
		goto al
	}
	cs = m.G17
	ct = *(*int32)(unsafe.Add(a, uint32(cs)))
	cu = m.Env.PyErr_GivenExceptionMatches(m, aW, ct)
	a = m.M
	if cu == 0 {
		aa = q
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aX = Fn7981(m, Y)
	a = m.M
	if aX == 0 {
		aa = q
		goto o
	}
	u = aX
	goto w
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto C
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
C:
	Z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cw = m.G25
	if Z != cw {
		goto am
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 <= 1073741823 {
		goto an
	}
	j = g
	goto e
am:
	cx = m.G24
	if Z != cx {
		goto ao
	}
	cy = m.G24
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+44))
	cA = m.T0[cz].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	I = cA
D:
	if I != 0 {
		goto ak
	}
	aa = g
	goto o
an:
	a2 = a1 + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	J = g
	ab = a2
	goto B
ao:
	cB = m.G23
	if Z == cB {
		cC = m.G23
		cD = *(*int32)(unsafe.Add(a, uint32(cC)+44))
		cE = m.T0[cD].(func(*base.Module, int32) int32)(m, g)
		a = m.M
		I = cE
		goto D
	}
	cF = m.G1
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+uint32(_consts[148])))
	cH = m.Env.PyObject_Format(m, g, cG)
	a = m.M
	I = cH
	goto D
aj:
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a8 {
		goto E
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a9
	if a9 != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
E:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		goto F
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
F:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bc {
		goto G
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bd
	if bd != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
G:
	cP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ah = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if cP <= ah {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ah + 1
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(cQ+ah<<2))) = v
	K = 0
p:
	if K == 0 {
		s = aC
		goto O
	}
	goto ad
ap:
	ai = m.Env.PyList_Append(m, h, v)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < be {
		K = ai
		goto p
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bf
	if bf != 0 {
		K = ai
		goto p
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	K = ai
	goto p
}
func Fn8113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var at, bx, b, by, S, T, au, bz, bA, p, C, bB, bC, bD, D, av int32
	var c, q, bE, bF, bG, E, bH, bI, bJ, aw, ax, bK, U, ay, bL, bM int32
	var v, bN, bO, bP, az, V, aA, aB, W, aC, aD, aE, aF, bQ, d, aG int32
	var aH, bR, bS, i, bT, bU, bV, bW, bX, X, aI, aJ, Y, bY, bZ, j int32
	var b0, b1, b2, b3, b4, Z, aK, aL, aM, aN, aO, b5, b6, b7, b8, aP int32
	var b9, ca, aQ, aR, aS, aT, aU, f, aV, aW, aa, cb, cc, aX, aY, e int32
	var w, r, aZ, cd, a0, ce, a1, cf, cg, k, ab, ac, ch, a2, ci, a3 int32
	var cj, ck, l, a4, a5, a6, cl, a7, cm, a8, cn, co, ad, a9, cp, cq int32
	var cr, cs, ae, ba, g, bb, bc, bd, af, ct, cu, o, be, ag, bf, bg int32
	var bh, x, ah, n, cv, cw, ai, cx, cy, cz, s, bi, bj, bk, bl, bm int32
	var F, bn, bo, aj, y, z, A, bp, ak, al, am, an, ao, G, H, I int32
	var J, K, L, N, bq, ap, O, aq, cA, P, ar, as, Q, br, t, u int32
	var bs, bt, h, R, bu, bv, bw, B int32
	var cB int64
	_, _ = bD, bJ
	at = 0
	bx = m.G0
	b = bx - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = at
	by = m.G1
	cB = *(*int64)(unsafe.Add(a, uint32(by)+uint32(_consts[152])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cB
	if l3 == at {
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto c
	}
	if S == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 49457
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 104795
	bH = m.G13
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, E+104387, b)
	a = m.M
c:
	bw = m.G1
	Fn7978(m, bw+49430, 149, bw+1015)
	a = m.M
	B = 0
d:
	m.G0 = b + 64
	return B
a:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		B = h
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bu {
		B = h
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bv
	if bv != 0 {
		B = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = h
	goto d
e:
	if t == 0 {
		h = u
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < bs {
		h = u
		goto a
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = bt
	if bt != 0 {
		h = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	h = u
	goto a
p:
	if 1073741823 < as {
		t = P
		u = Q
		goto e
	}
	br = as + -1
	*(*int32)(unsafe.Add(a, uint32(ar))) = br
	if br != 0 {
		t = P
		u = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ar)
	a = m.M
	t = P
	u = Q
	goto e
q:
	if O == 0 {
		t = ap
		u = aq
		goto e
	}
	cA = *(*int32)(unsafe.Add(a, uint32(O)))
	P = ap
	ar = O
	as = cA
	Q = aq
	goto p
f:
	Fn7958(m, K)
	a = m.M
	Fn7958(m, I)
	a = m.M
	Fn7958(m, L)
	a = m.M
	Fn7958(m, N)
	a = m.M
	bq = m.G1
	Fn7978(m, bq+49430, J, bq+1015)
	a = m.M
	ap = G
	O = H
	aq = q
	goto q
G:
	v = 0
	bN = m.G13
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyObject_IsSubclass(m, c, bO)
	a = m.M
	switch bP + 1 {
	case 0:
		G = v
		H = v
		I = v
		J = 153
		K = v
		L = v
		N = v
		goto f
	case 1:
		goto H
	default:
	}
	az = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[153])))
	aA = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= aA {
		d = V
		goto r
	}
	aD = aA
	aE = V
	aF = az + 867352
I:
	*(*int32)(unsafe.Add(a, uint32(aE))) = aD + 1
	bQ = *(*int32)(unsafe.Add(a, uint32(aF)))
	d = bQ
r:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aG + 1
J:
	aH = 154
	bR = m.G13
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	i = m.Env.PyObject_RichCompare(m, c, bS, int32(2))
	a = m.M
	if i != 0 {
		goto K
	}
	y = 0
	z = aH
	A = c
g:
	bp = 0
	ak = y
	al = z
	am = A
	an = bp
	ao = bp
s:
	G = 0
	H = d
	I = ak
	J = al
	K = am
	L = an
	N = ao
	goto f
L:
	bK = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[154])))
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		h = U
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
	bL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[154])))
	h = bM
	goto a
M:
	if p == 0 {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aw {
		goto c
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ax
	if ax != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto c
k:
	q = 0
	bE = m.G52
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyObject_IsSubclass(m, c, bF)
	a = m.M
	switch bG + 1 {
	case 0:
		G = q
		H = q
		I = q
		J = 150
		K = q
		L = q
		N = q
		goto f
	case 1:
		goto G
	default:
		goto L
	}
n:
	if l2 != 1 {
		goto F
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < av {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = av + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = D
	c = D
	goto k
o:
	bz = m.G1
	bA = Fn8079(m, l3, l1+l2<<2, b+56, b+52, l2, S, bz+49457)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bA < 0 {
		goto M
	}
	if l2 != 0 {
		c = p
		goto k
	}
	if p != 0 {
		c = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 49457
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 104795
	bB = m.G13
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, C+104387, b+32)
	a = m.M
	goto c
E:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < au {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = au + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto o
H:
	aB = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[155])))
	aC = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aC {
		d = W
		goto r
	}
	aD = aC
	aE = W
	aF = aB + 867372
	goto I
K:
	bT = m.G12
	if i == bT {
		goto t
	}
	bU = m.G11
	if i == bU {
		goto t
	}
	bV = m.G5
	if i != bV {
		goto P
	}
t:
	bW = m.G12
	X = base.B2i32(i == bW)
Q:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		goto u
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
u:
	Y = 0
	if X < Y {
		aj = Y
		goto l
	}
	if X != 0 {
		goto R
	}
	bY = m.G26
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	j = m.Env.PyObject_RichCompare(m, c, bZ, int32(2))
	a = m.M
	if j == 0 {
		aj = Y
		goto l
	}
	b0 = m.G12
	if j == b0 {
		goto v
	}
	b1 = m.G11
	if j == b1 {
		goto v
	}
	b2 = m.G5
	if j != b2 {
		goto S
	}
v:
	b3 = m.G12
	Z = base.B2i32(j == b3)
T:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
w:
	aM = 0
	if Z < aM {
		aj = aM
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if Z != 0 {
		goto h
	}
	b5 = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+uint32(_consts[156])))
	b7 = m.Env.PyObject_GetOptionalAttr(m, c, b6, b+56)
	a = m.M
	if b7 != 0 {
		goto U
	}
	b8 = m.G5
	aP = *(*int32)(unsafe.Add(a, uint32(b8)))
	if 1073741823 < aP {
		goto V
	}
	b9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b9))) = aP + 1
V:
	ca = m.G5
	e = ca
	w = 0
i:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if w != 0 {
		goto W
	}
	if 1073741823 < r {
		goto y
	}
	aZ = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	cd = m.G1
	a0 = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[157])))
	ce = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(ce)+72))
	if a1 == 0 {
		goto X
	}
	cf = m.T0[a1].(func(*base.Module, int32, int32) int32)(m, c, a0)
	a = m.M
	k = cf
Y:
	ab = 160
	ac = 0
	if k != 0 {
		goto Z
	}
	bo = ac
aa:
	y = 0
	z = ab
	A = bo
	goto g
P:
	bX = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	X = bX
	goto Q
l:
	y = aj
	z = aH
	A = c
	goto g
U:
	aU = 160
	f = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if f != 0 {
		goto ab
	}
	aV = 0
	y = aV
	z = aU
	A = aV
	goto g
h:
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if aS <= 1073741823 {
		goto ac
	}
	h = d
	goto a
R:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto h
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto h
S:
	b4 = m.Env.PyObject_IsTrue(m, j)
	a = m.M
	Z = b4
	goto T
ac:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	P = 0
	ar = d
	as = aT
	Q = d
	goto p
ab:
	aW = m.G12
	aa = base.B2i32(f == aW)
	if f == aW {
		e = f
		w = aa
		goto i
	}
	cb = m.G11
	if f == cb {
		e = f
		w = aa
		goto i
	}
	cc = m.G5
	if f == cc {
		e = f
		w = aa
		goto i
	}
	aX = 0
	aY = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if aX <= aY {
		e = f
		w = aY
		goto i
	}
	y = f
	z = aU
	A = aX
	goto g
j:
	bn = 0
	ak = bn
	al = ab
	am = F
	an = bn
	ao = l
	goto s
b:
	cv = m.G5
	cw = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[158])))
	if d == cv {
		goto ad
	}
	cx = m.G5
	if ai != cx {
		goto ae
	}
ad:
	cy = m.Env.PyNumber_Add(m, d, ai)
	a = m.M
	s = cy
af:
	if s != 0 {
		goto ag
	}
	bj = 0
ah:
	bk = 0
	G = n
	H = d
	I = 0
	J = 161
	K = bj
	L = bk
	N = bk
	goto f
z:
	m.Env.X_Py_Dealloc(m, ah)
	a = m.M
	n = ah
	goto b
Z:
	ch = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(ch)+uint32(_consts[159])))
	ci = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a3 = *(*int32)(unsafe.Add(a, uint32(ci)+72))
	if a3 == 0 {
		goto ai
	}
	cj = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, k, a2)
	a = m.M
	l = cj
aj:
	if l != 0 {
		goto ak
	}
	a4 = 0
	ak = a4
	al = ab
	am = ac
	an = k
	ao = a4
	goto s
W:
	if 1073741823 < r {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		n = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r == 0 {
		ah = e
		goto z
	}
	n = e
	goto b
X:
	cg = m.Env.PyObject_GetAttr(m, c, a0)
	a = m.M
	k = cg
	goto Y
ai:
	ck = m.Env.PyObject_GetAttr(m, k, a2)
	a = m.M
	l = ck
	goto aj
ak:
	a5 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a5 {
		goto A
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a6
	if a6 != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
A:
	cl = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(cl)+uint32(_consts[160])))
	cm = *(*int32)(unsafe.Add(a, uint32(l)+4))
	a8 = *(*int32)(unsafe.Add(a, uint32(cm)+64))
	if a8 == 0 {
		goto al
	}
	cn = m.G1
	co = m.Env.Py_EnterRecursiveCall(m, cn+8445)
	a = m.M
	if co != 0 {
		F = ac
		goto j
	}
	ad = 0
	a9 = m.T0[a8].(func(*base.Module, int32, int32, int32) int32)(m, l, a7, ad)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a9 != 0 {
		g = a9
		goto B
	}
	cp = m.Env.PyErr_Occurred(m)
	a = m.M
	if cp != 0 {
		F = ad
		goto j
	}
	cq = m.G1
	cr = m.G18
	cs = *(*int32)(unsafe.Add(a, uint32(cr)))
	m.Env.PyErr_SetString(m, cs, cq+40250)
	a = m.M
	F = ad
	goto j
B:
	bb = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bb {
		goto C
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bc
	if bc != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	bd = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bd {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = bd + 1
am:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = af
	ct = m.G1
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+uint32(_consts[161])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	o = m.Env.PyObject_VectorcallMethod(m, cu, b+56, int32(-2147483647), af)
	a = m.M
	be = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < be {
		goto m
	}
	ag = be + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ag
	if ag != 0 {
		bg = ag
		goto an
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	bf = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bf {
		goto m
	}
	bg = bf
an:
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bh
	if bh != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	if o == 0 {
		bo = af
		goto aa
	}
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	if x == 1073741823 {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x
	if x != 0 {
		n = o
		goto b
	}
	ah = o
	goto z
al:
	ae = 0
	ba = m.Env.PyObject_Call(m, l, a7, ae)
	a = m.M
	if ba == ae {
		F = ae
		goto j
	}
	g = ba
	goto B
ae:
	cz = m.Env.PyUnicode_Concat(m, d, ai)
	a = m.M
	s = cz
	goto af
ao:
	bl = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bl {
		goto D
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bm
	if bm != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
D:
	ap = n
	O = d
	aq = bi
	goto q
ag:
	bi = m.Env.PyNumber_Add(m, s, n)
	a = m.M
	if bi != 0 {
		goto ao
	}
	bj = s
	goto ah
}
func Fn9106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bz, b, af, bA, y, ag, N, ah, O, ai, P, bB, bC, Q, aj, R int32
	var ak, z, bD, bE, bF, S, bG, bH, al, T, U, am, bI, an, ao, V int32
	var n, o, bJ, bK, bL, bM, ap, c, aq, A, bN, ar, bO, as, bP, bQ int32
	var k, at, au, av, aw, ax, ay, bR, W, bS, r, az, aA, bT, bU, bV int32
	var aB, h, bW, bX, X, Y, aC, aD, aE, aF, s, aG, p, aH, aI, d int32
	var aJ, aK, aL, aM, aN, aO, aP, bY, Z, bZ, t, aQ, aR, b0, b1, b2 int32
	var aS, i, b3, b4, aa, ab, aT, aU, aV, aW, aX, u, q, aY, aZ, e int32
	var a0, a1, a2, a3, a4, b5, b6, a5, a6, a7, b7, ac, a8, a9, j, b8 int32
	var ba, b9, ca, bb, cb, cc, cd, ce, bc, bd, B, be, bf, bg, bh, bi int32
	var C, D, E, bj, bk, bl, bm, bn, f, g, bo, v, F, cf, ad, ae int32
	var G, bp, l, H, bq, br, I, bs, bt, w, J, cg, ch, ci, K, bu int32
	var bv, L, bw, bx, by, x int32
	var cj int64
	_, _ = bF, ci
	bz = m.G0
	b = bz - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	af = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bA
	cj = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = cj
	if l3 == 0 {
		goto o
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y < 0 {
		goto c
	}
	if y == 0 {
		goto o
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
	case 1:
		goto p
	case 2:
		goto D
	default:
	}
E:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 21106
	bD = m.G13
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, z+104387, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if L == 0 {
		goto g
	}
	bw = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bw {
		goto g
	}
	bx = bw + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bx
	if bx != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	by = m.G1
	Fn8910(m, by+48211, 621, by+1306)
	a = m.M
	x = 0
e:
	m.G0 = b + 80
	return x
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if K == 0 {
		goto d
	}
	bu = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bu {
		goto d
	}
	bv = bu + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bv
	if bv != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 48407
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 21106
	cg = m.G13
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	ci = m.Env.PyErr_Format(m, ch, J+104387, b+32)
	a = m.M
	goto c
F:
	w = n + 2
	goto b
G:
	w = n + 3
	goto b
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
H:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bN = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[164])))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bO)+72))
	if as == 0 {
		goto I
	}
	bP = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	k = bP
J:
	if k != 0 {
		goto K
	}
	f = c
	g = 623
a:
	bo = m.G1
	Fn8910(m, bo+48211, g, bo+1306)
	a = m.M
	v = f
	F = 0
h:
	cf = *(*int32)(unsafe.Add(a, uint32(v)))
	ad = cf
	ae = v
	G = F
L:
	if 1073741823 < ad {
		l = G
		goto i
	}
	bp = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = bp
	if bp != 0 {
		l = G
		goto i
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	l = G
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < bq {
		goto j
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = br
	if br != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if I == 0 {
		x = l
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bs {
		x = l
		goto e
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bt
	if bt != 0 {
		x = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	x = l
	goto e
q:
	al = (2 - l2) & 3
	if al == 0 {
		V = l2
		goto M
	}
	T = l2
	U = b + 72 + l2<<2
	am = al
N:
	bI = *(*int32)(unsafe.Add(a, uint32(U)))
	if bI == 0 {
		w = T
		goto b
	}
	an = T + 1
	ao = am + -1
	if ao != 0 {
		T = an
		U = U + 4
		am = ao
		goto N
	}
	V = an
M:
	if uint32(l2+1) < 3 {
		goto f
	}
	n = V
	o = b + 72 + V<<2
O:
	bJ = *(*int32)(unsafe.Add(a, uint32(o)))
	if bJ == 0 {
		w = n
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if bK != 0 {
		goto P
	}
	w = n + 1
	goto b
C:
	S = 0
	bG = m.G1
	bH = Fn9038(m, l3, ag, b+56, S, b+72, l2, y, bG+48407, S)
	a = m.M
	if bH < S {
		goto c
	}
	goto q
o:
	if l2 != 2 {
		goto E
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = R
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	P = 0
	bB = m.G1
	bC = Fn9038(m, l3, ag, b+56, P, b+72, l2, y, bB+48407, P)
	a = m.M
	if bC < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
D:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = N
	goto p
P:
	bL = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if bL == 0 {
		goto F
	}
	bM = *(*int32)(unsafe.Add(a, uint32(o+12)))
	if bM == 0 {
		goto G
	}
	ap = n + 4
	if ap != 2 {
		n = ap
		o = o + 16
		goto O
	}
	goto f
I:
	bQ = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	k = bQ
	goto J
K:
	at = Fn9068(m, k, A)
	a = m.M
	if 0 <= at {
		goto U
	}
	C = k
	D = c
	E = 623
V:
	bj = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bj {
		f = D
		g = E
		goto a
	}
	bk = bj + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bk
	if bk != 0 {
		f = D
		g = E
		goto a
	}
	bl = C
	bm = D
	bn = E
W:
	m.Env.X_Py_Dealloc(m, bl)
	a = m.M
	f = bm
	g = bn
	goto a
U:
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	if at == 0 {
		goto X
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = c
		goto i
	}
	ax = aw + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	ad = ax
	ae = c
	G = c
	goto L
X:
	ay = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[165])))
	W = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[166])))
	bS = *(*int32)(unsafe.Add(a, uint32(W)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bR, W, bS)
	a = m.M
	if r == 0 {
		goto Y
	}
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < az {
		h = r
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = az + 1
	h = r
s:
	bW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bX = m.G22
	if bW == bX {
		goto Z
	}
	s = h
	aG = b + 60
	p = 0
	aH = -2147483647
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aI = 0
	d = Fn8906(m, s, aG, aH, aI)
	a = m.M
	if p == aI {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
k:
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if d == 0 {
		goto l
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto u
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	aP = m.G1
	bY = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[165])))
	Z = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[167])))
	bZ = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bY, Z, bZ)
	a = m.M
	if t == 0 {
		goto ab
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		i = t
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	i = t
v:
	b3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	b4 = m.G22
	if b3 == b4 {
		goto ac
	}
	aX = b + 60
	u = i
	q = 0
	aY = -2147483647
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	aZ = 0
	e = Fn8906(m, u, aX, aY, aZ)
	a = m.M
	if q == aZ {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
m:
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < a2 {
		goto w
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a3
	if a3 != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
w:
	a4 = 626
	if e == 0 {
		f = d
		g = a4
		goto a
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	b6 = m.G32
	if b5 != b6 {
		goto ae
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a5 {
		j = e
		goto af
	}
	a6 = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = a6
	ac = a6
	a8 = e
ag:
	if 1073741823 < ac {
		goto x
	}
	a9 = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a9
	if a9 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	j = a8
af:
	b8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(b8)+64))
	if ba == 0 {
		goto ah
	}
	b9 = m.G1
	ca = m.Env.Py_EnterRecursiveCall(m, b9+8445)
	a = m.M
	if ca != 0 {
		goto n
	}
	bb = m.T0[ba].(func(*base.Module, int32, int32, int32) int32)(m, A, j, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if bb != 0 {
		B = bb
		goto y
	}
	cb = m.Env.PyErr_Occurred(m)
	a = m.M
	if cb != 0 {
		goto n
	}
	cc = m.G1
	cd = m.G18
	ce = *(*int32)(unsafe.Add(a, uint32(cd)))
	m.Env.PyErr_SetString(m, ce, cc+40250)
	a = m.M
n:
	bg = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bg {
		f = d
		g = a4
		goto a
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bh
	bi = 626
	if bh != 0 {
		f = d
		g = bi
		goto a
	}
	bl = j
	bm = d
	bn = bi
	goto W
l:
	f = c
	g = 625
	goto a
Y:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ai
	}
	bT = m.G17
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_GivenExceptionMatches(m, aA, bU)
	a = m.M
	if bV == 0 {
		goto l
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ai:
	aB = Fn8913(m, W)
	a = m.M
	if aB == 0 {
		goto l
	}
	h = aB
	goto s
Z:
	X = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aC {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aC + 1
aj:
	aD = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aD {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aD + 1
ak:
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
	s = X
	aG = b + 56
	p = Y
	aH = 2
	goto aa
ab:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto A
	}
	b0 = m.G17
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_GivenExceptionMatches(m, aR, b1)
	a = m.M
	if b2 != 0 {
		goto al
	}
	f = d
	g = 626
	goto a
A:
	aS = Fn8913(m, Z)
	a = m.M
	if aS != 0 {
		i = aS
		goto v
	}
	f = d
	g = 626
	goto a
al:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aV {
		goto B
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
B:
	aX = b + 56
	u = aa
	q = ab
	aY = 2
	goto ad
ae:
	a7 = m.Env.PySequence_Tuple(m, e)
	a = m.M
	if a7 == 0 {
		C = e
		D = d
		E = 626
		goto V
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)))
	ac = b7
	a8 = a7
	goto ag
y:
	be = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < be {
		v = d
		F = B
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bf
	if bf != 0 {
		v = d
		F = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	v = d
	F = B
	goto h
ah:
	bc = 0
	bd = m.Env.PyObject_Call(m, A, j, bc)
	a = m.M
	if bd == bc {
		goto n
	}
	B = bd
	goto y
}
func Fn9398(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bI, b, al, bJ, z, am, O, an, P, ao, bK, bL, Q, ap, R, aq int32
	var A, bM, bN, bO, bP, bQ, ar, S, T, as, bR, at, au, U, o, p int32
	var bS, bT, bU, bV, av, bW, s, aw, B, ax, ay, bX, bY, az, aA, C int32
	var bZ, aB, aC, d, V, c, e, f, b0, b1, aD, b2, W, aE, X, aF int32
	var aG, Y, Z, aH, aI, b3, b4, b5, aJ, aK, aL, aM, h, D, aN, aO int32
	var aP, b6, aa, b7, t, aQ, aR, b8, b9, ca, aS, g, cb, cc, ab, ac int32
	var aT, aU, aV, aW, q, aX, j, aY, cd, k, aZ, r, a0, a1, a2, a3 int32
	var a4, a5, a6, a7, a8, E, a9, ba, bb, bc, bd, be, bf, bg, ad, ae int32
	var af, ag, ah, bh, bi, u, v, bj, w, bk, F, bl, bm, bn, bo, bp int32
	var bq, br, bs, ai, bt, bu, bv, ce, aj, G, ak, H, bw, l, n, bx int32
	var by, i, I, bz, bA, J, bB, bC, x, K, cf, cg, ch, L, bD, bE int32
	var N, bF, bG, bH, y int32
	var ci int64
	_, _ = bO, ch
	bI = m.G0
	b = bI - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	al = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bJ
	ci = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ci
	if l3 == 0 {
		goto r
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto r
	}
	am = l1 + l2<<2
	switch l2 {
	case 0:
		goto F
	case 1:
		goto s
	case 2:
		goto G
	default:
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 20088
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 21106
	bM = m.G13
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, A+104387, b)
	a = m.M
c:
	N = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if N == 0 {
		goto h
	}
	bF = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bF {
		goto h
	}
	bG = bF + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bG
	if bG != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	bH = m.G1
	Fn9234(m, bH+20069, 398, bH+2736)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
b:
	L = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		goto c
	}
	bD = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bD {
		goto c
	}
	bE = bD + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bE
	if bE != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 20088
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 3037
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 21106
	cf = m.G13
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	ch = m.Env.PyErr_Format(m, cg, K+104387, b+32)
	a = m.M
	goto b
I:
	x = o + 2
	goto a
J:
	x = o + 3
	goto a
e:
	bW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	aw = 0
	B = m.Env.PySet_New(m, aw)
	a = m.M
	if B != 0 {
		goto K
	}
	ax = m.G1
	Fn9234(m, ax+20069, 410, ax+2736)
	a = m.M
	i = aw
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto i
	}
	bz = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bz {
		goto i
	}
	bA = bz + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bA
	if bA != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		y = i
		goto d
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bB {
		y = i
		goto d
	}
	bC = bB + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bC
	if bC != 0 {
		y = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = i
	goto d
t:
	ar = (2 - l2) & 3
	if ar == 0 {
		U = l2
		goto L
	}
	S = l2
	T = b + 56 + l2<<2
	as = ar
M:
	bR = *(*int32)(unsafe.Add(a, uint32(T)))
	if bR == 0 {
		x = S
		goto a
	}
	at = S + 1
	au = as + -1
	if au != 0 {
		S = at
		T = T + 4
		as = au
		goto M
	}
	U = at
L:
	if uint32(l2+1) < 3 {
		goto e
	}
	o = U
	p = b + 56 + U<<2
N:
	bS = *(*int32)(unsafe.Add(a, uint32(p)))
	if bS == 0 {
		x = o
		goto a
	}
	bT = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if bT != 0 {
		goto O
	}
	x = o + 1
	goto a
F:
	bP = m.G1
	bQ = Fn9374(m, l3, am, b+64, b+56, l2, z, bP+20088)
	a = m.M
	if bQ < 0 {
		goto b
	}
	goto t
r:
	if l2 != 2 {
		goto H
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ap + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aq + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	goto e
s:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ao + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = P
	bK = m.G1
	bL = Fn9374(m, l3, am, b+64, b+56, l2, z, bK+20088)
	a = m.M
	if bL < 0 {
		goto b
	}
	if 1 < uint32(l2) {
		goto e
	}
	goto t
G:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < an {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = an + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto s
O:
	bU = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if bU == 0 {
		goto I
	}
	bV = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if bV == 0 {
		goto J
	}
	av = o + 4
	if av != 2 {
		o = av
		p = p + 16
		goto N
	}
	goto e
K:
	ay = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bX = m.G37
	if ay == bX {
		goto T
	}
	bY = m.G32
	if ay != bY {
		goto U
	}
T:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		aA = 0
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	aA = 0
V:
	aC = 0
	d = s
	V = aA
W:
	c = B
	e = 0
	f = aC
j:
	if V != 0 {
		goto X
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b1 = m.G37
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 != b1 {
		goto Y
	}
	if aD <= f {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	W = *(*int32)(unsafe.Add(a, uint32(b2+f<<2)))
	aE = *(*int32)(unsafe.Add(a, uint32(W)))
	if aE < 1073741824 {
		aG = aE
		Y = W
		goto u
	}
	Z = W
v:
	h = Z
	D = f + 1
Z:
	if e == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	aP = m.G1
	b6 = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[170])))
	aa = *(*int32)(unsafe.Add(a, uint32(aP)+uint32(_consts[171])))
	b7 = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, b6, aa, b7)
	a = m.M
	if t == 0 {
		goto aa
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aQ {
		g = t
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aQ + 1
	g = t
w:
	cb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cc = m.G22
	if cb == cc {
		goto ab
	}
	q = g
	aX = -2147483647
	j = 0
	aY = b + 68
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	cd = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(cd)+uint32(_consts[172])))
	if k == 0 {
		a7 = q
		a8 = j
		goto ad
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aZ {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ + 1
ae:
	r = m.Env.PyObject_Vectorcall(m, q, aY, aX, k)
	a = m.M
	if j == 0 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto l
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a2 {
		goto x
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a3
	if a3 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	a4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a4 {
		goto y
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a5
	if a5 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
y:
	if r != 0 {
		goto af
	}
	a6 = 0
	a7 = a6
	a8 = a6
ad:
	bi = h
	u = a7
	v = 0
	bj = 412
	w = a8
	bk = c
	F = d
ag:
	bl = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < bl {
		goto z
	}
	bm = bl + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = bm
	if bm != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
z:
	if v == 0 {
		goto m
	}
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < bn {
		goto m
	}
	bo = bn + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = bo
	if bo != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
m:
	if w == 0 {
		goto n
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < bp {
		goto n
	}
	bq = bp + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = bq
	if bq != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
n:
	if u == 0 {
		goto o
	}
	br = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < br {
		goto o
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = bs
	if bs != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
o:
	ai = bk
	bt = bi
	bu = bj
ah:
	bv = m.G1
	Fn9234(m, bv+20069, bu, bv+2736)
	a = m.M
	ce = *(*int32)(unsafe.Add(a, uint32(ai)))
	aj = ai
	G = bt
	ak = ce
	H = 0
ai:
	if 1073741823 < ak {
		l = G
		n = H
		goto p
	}
	bw = ak + -1
	*(*int32)(unsafe.Add(a, uint32(aj))) = bw
	if bw != 0 {
		l = G
		n = H
		goto p
	}
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
	l = G
	n = H
p:
	if l == 0 {
		i = n
		goto f
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bx {
		i = n
		goto f
	}
	by = bx + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = by
	if by != 0 {
		i = n
		goto f
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	i = n
	goto f
q:
	bh = 0
	bi = ad
	u = bh
	v = ae
	bj = af
	w = bh
	bk = ag
	F = ah
	goto ag
A:
	ad = bd
	ae = 0
	af = be
	ag = bf
	ah = bg
	goto q
U:
	C = m.Env.PyObject_GetIter(m, s)
	a = m.M
	if C == 0 {
		ai = B
		bt = 0
		bu = 411
		goto ah
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aB != 0 {
		aC = -1
		d = C
		V = aB
		goto W
	}
	bd = 0
	be = 411
	bf = B
	bg = C
	goto A
aj:
	bd = h
	be = 412
	bf = c
	bg = d
	goto A
g:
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
	aL = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aL {
		l = e
		n = c
		goto p
	}
	aM = aL + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aM
	aj = c
	G = e
	ak = aM
	H = c
	goto ai
X:
	aH = m.T0[V].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aH != 0 {
		h = aH
		D = f
		goto Z
	}
	aI = m.Env.PyErr_Occurred(m)
	a = m.M
	if aI == 0 {
		goto g
	}
	b3 = m.G27
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = Fn9259(m, aI, b4)
	a = m.M
	if b5 != 0 {
		goto ak
	}
	ad = e
	ae = 0
	af = 411
	ag = c
	ah = d
	goto q
u:
	*(*int32)(unsafe.Add(a, uint32(Y))) = aG + 1
	Z = Y
	goto v
Y:
	if aD <= f {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+16+f<<2)))
	aF = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aF {
		Z = X
		goto v
	}
	aG = aF
	Y = X
	goto u
ak:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
C:
	goto aj
aa:
	aR = m.Env.PyErr_Occurred(m)
	a = m.M
	if aR == 0 {
		goto al
	}
	b8 = m.G17
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = m.Env.PyErr_GivenExceptionMatches(m, aR, b9)
	a = m.M
	if ca == 0 {
		goto C
	}
	m.Env.PyErr_Clear(m)
	a = m.M
al:
	aS = Fn9237(m, aa)
	a = m.M
	if aS == 0 {
		goto C
	}
	g = aS
	goto w
ab:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aT {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = aT + 1
am:
	aU = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < aU {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = aU + 1
an:
	aV = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aV {
		goto D
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aW
	if aW != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
D:
	q = ab
	aX = 2
	j = ac
	aY = b + 64
	goto ac
af:
	E = Fn9396(m, c, r)
	a = m.M
	if E == 0 {
		ad = h
		ae = r
		af = 412
		ag = c
		ah = d
		goto q
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a9 {
		goto E
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ba
	if ba != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
E:
	bb = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < bb {
		c = E
		e = h
		f = D
		goto j
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = bc
	if bc != 0 {
		c = E
		e = h
		f = D
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = E
	e = h
	f = D
	goto j
}
