//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p112"
	"unsafe"
)

func Fn410(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bd, b, af, be, u, ag, J, ah, K, ai, L, bf, bg, N, aj, O int32
	var ak, v, bh, bi, bj, P, bk, bl, al, Q, R, am, bm, an, ao, S int32
	var k, l, bn, bo, bp, bq, ap, aq, ar, f, br, T, i, bs, as, U int32
	var at, V, au, bt, w, c, d, W, bu, av, x, X, bv, bw, bx, aw int32
	var ax, by, bz, g, bA, ay, y, az, aA, aB, aC, aD, aE, n, bB, j int32
	var h, bC, aF, bD, bE, bF, bG, bH, Y, aG, Z, aH, bI, aI, aa, aJ int32
	var bJ, bK, ab, bL, z, aK, A, aL, aM, aN, B, aO, aP, aQ, aR, aS int32
	var aT, ac, bM, aU, C, ad, bN, aV, D, aW, aX, aY, aZ, o, p, a0 int32
	var a1, bO, bP, a2, a3, bQ, bR, ae, bS, q, r, bT, e, E, a4, a5 int32
	var F, a6, a7, s, G, bU, bV, bW, H, a8, a9, I, ba, bb, bc, t int32
	var bX int64
	_, _ = bj, bW
	bd = m.G0
	b = bd - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	af = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	bX = *(*int64)(unsafe.Add(a, uint32(af)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bX
	if l3 == 0 {
		goto t
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto t
	}
	ag = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto u
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 70348
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, v+106516, b)
	a = m.M
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ba {
		goto j
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bb
	if bb != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
j:
	bc = m.G1
	Fn277(m, bc+70344, 73, bc+2009)
	a = m.M
	t = 0
e:
	m.G0 = b + 80
	return t
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if H == 0 {
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a8 {
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a9
	if a9 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 70348
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 29060
	bU = m.G16
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	bW = m.Env.PyErr_Format(m, bV, G+106516, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto a
E:
	s = k + 3
	goto a
f:
	aq = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ar = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(f)+92))
	T = br
F:
	i = *(*int32)(unsafe.Add(a, uint32(T)))
	if i == 0 {
		goto G
	}
	bs = m.G5
	if i != bs {
		goto H
	}
G:
	as = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if as != 0 {
		T = as
		goto F
	}
	U = 0
	w = U
	c = U
	d = U
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	W = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bu
	av = b + 64 | 4
	x = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[3])))
	X = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[4])))
	if X != bv {
		goto J
	}
	aw = 24
K:
	ax = *(*int32)(unsafe.Add(a, uint32(x+aw)))
	if ax == 0 {
		goto v
	}
	by = m.T0[ax].(func(*base.Module, int32, int32, int32, int32) int32)(m, x, av, -2147483645, 0)
	a = m.M
	g = by
L:
	bA = m.G1
	if g == 0 {
		goto M
	}
	ay = *(*int32)(unsafe.Add(a, uint32(f)+92))
	y = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = w
	if y == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < az {
		goto k
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	if c == 0 {
		goto l
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto l
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aC
	if aC != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	if d == 0 {
		e = g
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		e = g
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		e = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = g
b:
	E = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if E == 0 {
		goto m
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto m
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
m:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		t = e
		goto e
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a6 {
		t = e
		goto e
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a7
	if a7 != 0 {
		t = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	t = e
	goto e
w:
	al = (2 - l2) & 3
	if al == 0 {
		S = l2
		goto N
	}
	Q = l2
	R = b + 56 + l2<<2
	am = al
O:
	bm = *(*int32)(unsafe.Add(a, uint32(R)))
	if bm == 0 {
		s = Q
		goto a
	}
	an = Q + 1
	ao = am + -1
	if ao != 0 {
		Q = an
		R = R + 4
		am = ao
		goto O
	}
	S = an
N:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = S
	l = b + 56 + S<<2
P:
	bn = *(*int32)(unsafe.Add(a, uint32(l)))
	if bn == 0 {
		s = k
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bo != 0 {
		goto Q
	}
	s = k + 1
	goto a
A:
	P = 0
	bk = m.G1
	bl = Fn411(m, l3, ag, b+64, P, b+56, l2, u, bk+70348, P)
	a = m.M
	if bl < P {
		goto c
	}
	goto w
t:
	if l2 != 2 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aj {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ak {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ak + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = O
	goto f
u:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ai + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = K
	L = 0
	bf = m.G1
	bg = Fn411(m, l3, ag, b+64, L, b+56, l2, u, bf+70348, L)
	a = m.M
	if bg < L {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto w
B:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = J
	goto u
Q:
	bp = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bp == 0 {
		goto D
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bq == 0 {
		goto E
	}
	ap = k + 4
	if ap != 2 {
		k = ap
		l = l + 16
		goto P
	}
	goto f
H:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < at {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = at + 1
V:
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	au = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < au {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = au + 1
W:
	bt = m.Env.PyException_GetTraceback(m, i)
	a = m.M
	w = i
	c = V
	d = bt
	goto I
v:
	bz = m.Env.PyObject_VectorcallDict(m, x, av, int32(-2147483645), int32(0))
	a = m.M
	g = bz
	goto L
J:
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(X)+85)))
	if bw&8 == 0 {
		goto v
	}
	bx = *(*int32)(unsafe.Add(a, uint32(X)+28))
	aw = bx
	goto K
M:
	n = *(*int32)(unsafe.Add(a, uint32(f)+88))
	bB = m.G37
	if n == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(n)+4))
	h = *(*int32)(unsafe.Add(a, uint32(bB)))
	if j != h {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = 0
	A = n
Y:
	aL = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aL {
		goto n
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aM
	if aM != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
n:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+92))
	B = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = w
	if B == 0 {
		goto o
	}
	aO = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aO {
		goto o
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aP
	if aP != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto p
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aR
	if aR != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aT
	if aT != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aq
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ac = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bM
	aU = b + 64 | 4
	C = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[3])))
	ad = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[4])))
	if ad != bN {
		goto Z
	}
	a2 = 24
aa:
	a3 = *(*int32)(unsafe.Add(a, uint32(C+a2)))
	if a3 == 0 {
		goto x
	}
	bQ = m.T0[a3].(func(*base.Module, int32, int32, int32, int32) int32)(m, C, aU, -2147483645, 0)
	a = m.M
	ae = bQ
ab:
	bS = m.G1
	if ae != 0 {
		e = ae
		goto b
	}
	q = bS + 2009
	r = 84
h:
	bT = m.G1
	Fn277(m, bT+70344, r, q)
	a = m.M
	e = 0
	goto b
x:
	bR = m.Env.PyObject_VectorcallDict(m, C, aU, int32(-2147483645), int32(0))
	a = m.M
	ae = bR
	goto ab
Z:
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+85)))
	if bO&8 == 0 {
		goto x
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	a2 = bP
	goto aa
g:
	aV = *(*int32)(unsafe.Add(a, uint32(f)+92))
	D = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = w
	if D == 0 {
		goto r
	}
	aW = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aW {
		goto r
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aX
	if aX != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
r:
	if c == 0 {
		goto s
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if g != 0 {
		goto ac
	}
	o = 81
ad:
	if g != 0 {
		goto ae
	}
	p = bA + 2009
af:
	if d == 0 {
		q = p
		r = o
		goto h
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		q = p
		r = o
		goto h
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		q = p
		r = o
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	q = p
	r = o
	goto h
X:
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bC)+84))
	if aF&67108864 == 0 {
		goto ag
	}
	bD = Fn412(m, j, h)
	a = m.M
	ab = bD
y:
	if ab == 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+88))
	z = bL
z:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aK
	if z == aK {
		goto n
	}
	A = z
	goto Y
ag:
	bE = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if -1 < bF {
		goto i
	}
	if -1 < aF {
		goto i
	}
	bG = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bG&1073741824 == 0 {
		goto i
	}
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+87)))
	if bH&64 == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Y == 0 {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aG < 1 {
		goto g
	}
	Z = Y + 16
	aH = aG
ai:
	bI = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bI == h {
		z = n
		goto z
	}
	aI = aH + -1
	if aI == 0 {
		goto g
	}
	Z = Z + 4
	aH = aI
	goto ai
i:
	bK = m.Env.PyErr_GivenExceptionMatches(m, j, h)
	a = m.M
	ab = bK
	goto y
ah:
	aa = j
aj:
	if aa == 0 {
		goto ak
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aJ != h {
		aa = aJ
		goto aj
	}
	z = n
	goto z
ak:
	bJ = m.G23
	ab = base.B2i32(h == bJ)
	goto y
ac:
	o = 0
	goto ad
ae:
	p = 0
	goto af
}
func Fn1012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ac, bn, b, bo, S, T, ad, U, bp, bq, j, B, br, bs, bt, C int32
	var ae, c, bu, af, bv, ag, bw, D, bx, by, bz, ah, ai, bA, k, aj int32
	var l, ak, al, V, am, an, bB, W, bC, v, ao, ap, bD, bE, bF, aq int32
	var ar, h, r, E, as, at, au, av, aw, ax, bG, X, bH, w, ay, az int32
	var bI, bJ, bK, aA, e, bL, aB, bM, aC, bN, bO, s, bP, bQ, Y, Z int32
	var aD, aE, aF, aG, aH, x, t, aI, aJ, aK, aL, aM, aN, aO, aP, bR int32
	var aQ, bS, aR, bT, bU, aa, aS, aT, aU, d, bV, aV, bW, aW, bX, bY int32
	var u, aX, aY, bZ, b0, b1, n, b2, aZ, b3, a0, b4, b5, o, a1, F int32
	var a2, a3, a4, a5, a6, G, H, I, a7, a8, a9, ba, J, y, K, L int32
	var bb, bc, N, O, P, bd, be, z, Q, bf, ab, f, g, bg, bh, p int32
	var q, bi, bj, i, R, bk, bl, bm, A int32
	var b6 int64
	_, _ = bt, bz
	ac = 0
	bn = m.G0
	b = bn - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = ac
	bo = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(bo)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b6
	if l3 == ac {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto b
	}
	if S == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 79929
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 107136
	bx = m.G16
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, D+106516, b)
	a = m.M
b:
	bm = m.G1
	Fn780(m, bm+79893, 561, bm+2244)
	a = m.M
	A = 0
c:
	m.G0 = b + 64
	return A
n:
	if k != 0 {
		goto E
	}
	aj = m.G1
	Fn780(m, aj+79893, 563, aj+2244)
	a = m.M
	i = 0
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if R == 0 {
		A = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bk {
		A = i
		goto c
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bl
	if bl != 0 {
		A = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	A = i
	goto c
F:
	bA = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	k = bA
	goto n
G:
	if j == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	bu = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[7])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ag == 0 {
		goto F
	}
	bw = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	k = bw
	goto n
l:
	if l2 != 1 {
		goto D
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ae {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = ae + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	c = C
	goto g
m:
	U = 0
	bp = m.G1
	bq = Fn927(m, l3, l1+l2<<2, b+56, U, b+52, l2, S, bp+79929, U)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bq < U {
		goto G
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
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79929
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 107136
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, B+106516, b+32)
	a = m.M
	goto b
C:
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ad {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ad + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = T
	goto m
E:
	l = m.Env.PySet_New(m, k)
	a = m.M
	if l != 0 {
		goto J
	}
	a8 = k
	a9 = 563
	ba = 0
K:
	J = 0
	y = a8
	K = a9
	L = ba
o:
	bb = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < bb {
		goto p
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = bc
	if bc != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
p:
	if L == 0 {
		z = J
		Q = K
		goto h
	}
	N = J
	O = K
	P = L
L:
	bd = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < bd {
		z = N
		Q = O
		goto h
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = be
	if be != 0 {
		z = N
		Q = O
		goto h
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
	z = N
	Q = O
h:
	bf = m.G1
	Fn780(m, bf+79893, Q, bf+2244)
	a = m.M
	ab = 0
	if l == ab {
		p = z
		q = ab
		goto i
	}
	f = z
	g = ab
a:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		p = f
		q = g
		goto i
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		p = f
		q = g
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	p = f
	q = g
i:
	if p == 0 {
		i = q
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bi {
		i = q
		goto d
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bj
	if bj != 0 {
		i = q
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	i = q
	goto d
J:
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
	V = 564
	am = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if am == -1 {
		G = V
		goto e
	}
	an = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[8])))
	W = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[9])))
	bC = *(*int32)(unsafe.Add(a, uint32(W)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bB, W, bC)
	a = m.M
	if v == 0 {
		goto M
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ao {
		h = v
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ao + 1
	h = v
r:
	r = m.Env.PyNumber_Subtract(m, l, h)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(h)))
	if r == 0 {
		goto N
	}
	if 1073741823 < E {
		goto s
	}
	as = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	at = 0
	au = m.Env.PyObject_Size(m, r)
	a = m.M
	if au != -1 {
		goto O
	}
	a8 = r
	a9 = 564
	ba = at
	goto K
f:
	a7 = m.G1
	Fn780(m, a7+79893, I, a7+2244)
	a = m.M
	f = H
	g = 0
	goto a
e:
	H = 0
	I = G
	goto f
M:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto P
	}
	bD = m.G20
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_GivenExceptionMatches(m, ap, bE)
	a = m.M
	if bF == 0 {
		G = V
		goto e
	}
	m.Env.PyErr_Clear(m)
	a = m.M
P:
	aq = 0
	ar = Fn783(m, W)
	a = m.M
	if ar == aq {
		H = aq
		I = V
		goto f
	}
	h = ar
	goto r
j:
	G = 565
	goto e
t:
	bV = m.G1
	aV = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[10])))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aW = *(*int32)(unsafe.Add(a, uint32(bW)+72))
	if aW == 0 {
		goto Q
	}
	bX = m.T0[aW].(func(*base.Module, int32, int32) int32)(m, c, aV)
	a = m.M
	u = bX
R:
	if u != 0 {
		goto S
	}
	H = d
	I = 568
	goto f
N:
	if 1073741823 < E {
		goto u
	}
	aS = E + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aT = m.G1
	Fn780(m, aT+79893, 564, aT+2244)
	a = m.M
	aU = 0
	f = aU
	g = aU
	goto a
O:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
v:
	if am <= au {
		goto T
	}
	ax = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[8])))
	X = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[11])))
	bH = *(*int32)(unsafe.Add(a, uint32(X)+12))
	w = m.Env.X_PyDict_GetItem_KnownHash(m, bG, X, bH)
	a = m.M
	if w == 0 {
		goto U
	}
	ay = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ay {
		e = w
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ay + 1
	e = w
w:
	bL = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[7])))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(bM)+72))
	if aC == 0 {
		goto V
	}
	bN = m.T0[aC].(func(*base.Module, int32, int32) int32)(m, c, aB)
	a = m.M
	s = bN
W:
	if s != 0 {
		goto X
	}
	N = 0
	O = 565
	P = e
	goto L
T:
	bR = m.G1
	aQ = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[7])))
	bS = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bS)+72))
	if aR == 0 {
		goto Y
	}
	bT = m.T0[aR].(func(*base.Module, int32, int32) int32)(m, c, aQ)
	a = m.M
	aa = bT
Z:
	if aa != 0 {
		d = aa
		goto t
	}
	G = 567
	goto e
U:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto aa
	}
	bI = m.G20
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_GivenExceptionMatches(m, az, bJ)
	a = m.M
	if bK == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	aA = Fn783(m, X)
	a = m.M
	if aA == 0 {
		goto j
	}
	e = aA
	goto w
V:
	bO = m.Env.PyObject_GetAttr(m, c, aB)
	a = m.M
	s = bO
	goto W
X:
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bQ = m.G32
	if bP == bQ {
		goto ab
	}
	aH = b + 60
	x = e
	t = 0
	aI = -2147483647
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = t
	aJ = Fn772(m, x, aH, aI)
	a = m.M
	if t == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	aM = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
x:
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto y
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
y:
	if aJ == 0 {
		goto j
	}
	d = aJ
	goto t
ab:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aD {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aD + 1
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aE {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aE + 1
ae:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto z
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
z:
	aH = b + 56
	x = Y
	t = Z
	aI = 2
	goto ac
Y:
	bU = m.Env.PyObject_GetAttr(m, c, aQ)
	a = m.M
	aa = bU
	goto Z
Q:
	bY = m.Env.PyObject_GetAttr(m, c, aV)
	a = m.M
	u = bY
	goto R
S:
	aX = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aX {
		goto A
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aY
	if aY != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
A:
	bZ = m.G5
	if u == bZ {
		goto af
	}
	b0 = m.G1
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+uint32(_consts[12])))
	n = m.Env.PyNumber_Add(m, d, b1)
	a = m.M
	if n != 0 {
		goto ag
	}
	H = d
	I = 569
	goto f
af:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a6 <= 1073741823 {
		goto ah
	}
	f = d
	g = d
	goto a
ag:
	b2 = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[10])))
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if a0 == 0 {
		goto ai
	}
	b4 = m.T0[a0].(func(*base.Module, int32, int32) int32)(m, c, aZ)
	a = m.M
	o = b4
aj:
	a1 = 569
	if o == 0 {
		J = d
		y = n
		K = a1
		L = at
		goto o
	}
	F = Fn1000(m, n, o, 0)
	a = m.M
	if F != 0 {
		goto ak
	}
	J = d
	y = n
	K = a1
	L = o
	goto o
ai:
	b5 = m.Env.PyObject_GetAttr(m, c, aZ)
	a = m.M
	o = b5
	goto aj
ak:
	a2 = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < a2 {
		goto B
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = a3
	if a3 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
B:
	a4 = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < a4 {
		f = d
		g = F
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = a5
	if a5 != 0 {
		f = d
		g = F
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	f = d
	g = F
	goto a
ah:
	*(*int32)(unsafe.Add(a, uint32(d))) = a6 + 1
	f = d
	g = d
	goto a
}
func Fn1446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a3, b, T, u, U, D, V, E, W, F, X, G, a4, a5, H int32
	var Y, I, Z, J, aa, v, a6, a7, a8, K, a9, ba, ab, ac, L, N int32
	var bb, O, P, l, n, bc, bd, be, bf, ad, c, ae, bg, bh, bi, af int32
	var bj, ag, bk, bl, d, ah, bm, r, bn, bo, bp, Q, bq, br, bs, bt int32
	var bu, bv, bw, bx, ai, aj, f, ak, al, by, g, am, bz, bA, h, an int32
	var ao, ap, aq, ar, as, bB, at, bC, au, bD, bE, e, bF, av, bG, aw int32
	var bH, bI, ax, bJ, bK, bL, bM, ay, az, w, aA, aB, aC, aD, aE, aF int32
	var o, aG, aH, p, q, aI, aJ, aK, aL, aM, aN, aO, R, aP, i, j int32
	var aQ, aR, k, x, aS, aT, y, aU, aV, s, z, bN, bO, bP, A, aW int32
	var aX, B, aY, aZ, C, a0, a1, a2, t int32
	var bQ, bR int64
	_, _ = a8, bP
	S = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	T = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bR
	if l3 == S {
		goto r
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto b
	}
	if u == 0 {
		goto r
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto C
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
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 563
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, v+106516, b)
	a = m.M
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if B == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if C == 0 {
		goto j
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto j
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	a2 = m.G1
	Fn1332(m, a2+536, 346, a2+2799)
	a = m.M
	t = 0
d:
	m.G0 = b + 96
	return t
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if A == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 563
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 29060
	bN = m.G16
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, z+106516, b+32)
	a = m.M
	goto b
F:
	s = n + 2
	goto a
G:
	s = n + 3
	goto a
H:
	s = l2 + N
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ae + 1
I:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bi = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[15])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bj)+72))
	if ag == 0 {
		goto J
	}
	bk = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, c, af)
	a = m.M
	d = bk
K:
	ah = 0
	if d != 0 {
		goto L
	}
	p = 0
	q = ah
u:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if q == 0 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aK {
		goto k
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aL
	if aL != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if p == 0 {
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto l
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	aO = m.G1
	Fn1332(m, aO+536, 355, aO+2799)
	a = m.M
	R = 0
	aP = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aP == R {
		k = R
		goto m
	}
	i = aP
	j = R
f:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		k = j
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		k = j
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	k = j
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if x == 0 {
		goto n
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto n
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
n:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		t = k
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		t = k
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		t = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	t = k
	goto d
w:
	ab = 3
	ac = l2 & ab
	if ac == ab {
		P = l2
		goto M
	}
	L = b + 64 + l2<<2
	N = 0
N:
	bb = *(*int32)(unsafe.Add(a, uint32(L)))
	if bb == 0 {
		goto H
	}
	O = N + 1
	if ac^O != 3 {
		L = L + 4
		N = O
		goto N
	}
	P = l2 + O
M:
	if uint32(l2) < 3 {
		goto e
	}
	l = b + 64 + P<<2
	n = P
O:
	bc = *(*int32)(unsafe.Add(a, uint32(l)))
	if bc == 0 {
		s = n
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bd != 0 {
		goto P
	}
	s = n + 1
	goto a
C:
	K = 0
	a9 = m.G1
	ba = Fn1408(m, l3, U, b+80, K, b+64, l2, u, a9+563, K)
	a = m.M
	if ba < K {
		goto b
	}
	goto w
r:
	if l2 != 3 {
		goto E
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Z {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Z + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = J
	goto e
s:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	G = 0
	a4 = m.G1
	a5 = Fn1408(m, l3, U, b+80, G, b+64, l2, u, a4+563, G)
	a = m.M
	if a5 < G {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto w
t:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = E
	goto s
D:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto t
P:
	be = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if be == 0 {
		goto F
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bf == 0 {
		goto G
	}
	ad = n + 4
	if ad != 3 {
		l = l + 16
		n = ad
		goto O
	}
	goto e
J:
	bl = m.Env.PyObject_GetAttr(m, c, af)
	a = m.M
	d = bl
	goto K
L:
	bm = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[16])))
	bn = m.G5
	if r != bn {
		goto W
	}
	bo = m.G5
	bp = m.G26
	if d != bo {
		goto g
	}
	f = bp
h:
	ak = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ak {
		goto x
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = al
	if al != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	by = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[17])))
	if g == 0 {
		p = f
		q = ah
		goto u
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
X:
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[18])))
	h = m.Env.PyObject_VectorcallMethod(m, bA, b+80, int32(-2147483645), g)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	ap = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ap {
		goto z
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aq
	if aq != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
z:
	ar = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ar {
		goto A
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
A:
	if h == 0 {
		goto Y
	}
	bB = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[19])))
	bC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bC)+72))
	if au == 0 {
		goto Z
	}
	bD = m.T0[au].(func(*base.Module, int32, int32) int32)(m, h, at)
	a = m.M
	e = bD
aa:
	if e == 0 {
		goto o
	}
	bF = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[20])))
	bG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bG)+64))
	if aw == 0 {
		goto ab
	}
	bH = m.G1
	bI = m.Env.Py_EnterRecursiveCall(m, bH+14034)
	a = m.M
	if bI != 0 {
		goto p
	}
	ax = m.T0[aw].(func(*base.Module, int32, int32, int32) int32)(m, e, av, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if ax != 0 {
		w = ax
		goto B
	}
	bJ = m.Env.PyErr_Occurred(m)
	a = m.M
	if bJ != 0 {
		goto p
	}
	bK = m.G1
	bL = m.G24
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	m.Env.PyErr_SetString(m, bM, bK+53068)
	a = m.M
p:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto o
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aF = m.G1
	Fn1332(m, aF+536, 356, aF+2799)
	a = m.M
	o = 0
q:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		i = c
		j = o
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		i = c
		j = o
		goto f
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = c
	j = o
	goto f
g:
	aj = m.Env.PyObject_RichCompare(m, d, r, int32(2))
	a = m.M
	if aj != 0 {
		f = aj
		goto h
	}
	p = 0
	q = d
	goto u
W:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bq = m.G25
	if Q == bq {
		goto g
	}
	br = m.G27
	if Q != br {
		goto ac
	}
	bs = m.G26
	if d == r {
		f = bs
		goto h
	}
	goto g
ac:
	bt = m.G33
	if Q != bt {
		goto g
	}
	bu = m.G26
	if d == r {
		f = bu
		goto h
	}
	bv = m.G14
	bw = m.G26
	bx = m.Env.PyUnicode_Equal(m, d, r)
	a = m.M
	if bx != 0 {
		goto ad
	}
	ai = bv
ae:
	f = ai
	goto h
ad:
	ai = bw
	goto ae
Y:
	aC = m.G1
	Fn1332(m, aC+536, 355, aC+2799)
	a = m.M
	i = c
	j = 0
	goto f
Z:
	bE = m.Env.PyObject_GetAttr(m, h, at)
	a = m.M
	e = bE
	goto aa
B:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		o = w
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		o = w
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = w
	goto q
ab:
	ay = 0
	az = m.Env.PyObject_Call(m, e, av, ay)
	a = m.M
	if az == ay {
		goto p
	}
	w = az
	goto B
}
func Fn2413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, bc, b, d, J, K, i, L, N, bd, E, F, O, P, Q, be int32
	var bf, j, R, S, T, U, V, W, X, Y, Z, aa, x, ab, y, bg int32
	var bh, bi, c, bj, ac, bk, bl, bm, p, bn, ad, bo, ae, bp, bq, af int32
	var ag, ah, ai, br, aj, bs, bt, bu, q, bv, ak, bw, al, bx, by, am int32
	var an, ao, ap, bz, aq, bA, bB, bC, r, bD, ar, bE, as, bF, bG, at int32
	var au, av, aw, s, bH, bI, bJ, ax, ay, az, z, G, bK, bL, bM, aA int32
	var aB, bN, bO, k, aC, aD, bP, aE, bQ, aF, bR, bS, e, aG, aH, g int32
	var bT, aI, H, bU, bV, aJ, bW, bX, bY, bZ, aK, A, aL, aM, aN, aO int32
	var aP, aQ, aR, aS, aT, h, l, n, aU, aV, B, C, aW, aX, f, aY int32
	var I, aZ, v, w, a0, a1, u, a2, a3, a4, a5, a6, D, b0, b1, b2 int32
	var a7, a8, a9, ba, bb, t int32
	var b3 int64
	_, _ = bi, b2
	o = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == o {
		t = o
		goto d
	}
	J = 1
	if J < l2 {
		goto z
	}
	K = J
A:
	i = m.Env.PyTuple_FromArray(m, l1+4, K+-1)
	a = m.M
	if i != 0 {
		goto B
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		t = o
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N == 0 {
		a6 = o
		goto g
	}
	t = o
d:
	m.G0 = b + 80
	return t
b:
	a7 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a9 {
		goto i
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ba
	if ba != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	bb = m.G1
	Fn2266(m, bb+11562, 418, bb+777)
	a = m.M
	t = o
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = D + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = D + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D + 107136
	b0 = m.G16
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	b2 = m.Env.PyErr_Format(m, b1, D+106516, b+32)
	a = m.M
	goto b
g:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = a6
	goto d
B:
	bd = m.G1
	b3 = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b3
	if l3 == 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto k
	}
	if l2 == 0 {
		goto C
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
C:
	P = 1
	if l2 < P {
		goto E
	}
	Q = P
F:
	be = m.G1
	bf = Fn2356(m, l3, l1+l2<<2, b+64, d, b+60, Q, E, be+11825, 1)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bf < 0 {
		goto G
	}
	if 0 < l2 {
		c = j
		goto e
	}
	R = (1 - l2) & 7
	if R == 0 {
		W = l2
		goto H
	}
	S = l2
	T = R
I:
	if j == 0 {
		goto j
	}
	U = S + 1
	V = T + -1
	if V != 0 {
		S = U
		T = V
		goto I
	}
	W = U
H:
	if uint32(l2+6) < 7 {
		c = j
		goto e
	}
	X = W + -1
J:
	if j == 0 {
		goto j
	}
	Y = X + 8
	if Y != 0 {
		X = Y
		goto J
	}
	c = j
e:
	bj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[22])))
	bk = m.Env.PyDict_Pop(m, d, ac, b+64)
	a = m.M
	if bk != 0 {
		goto K
	}
	bl = m.G21
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	m.Env.PyErr_SetObject(m, bm, ac)
	a = m.M
	f = 419
a:
	aY = m.G1
	Fn2266(m, aY+11562, f, aY+777)
	a = m.M
	I = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aZ == I {
		u = I
		goto f
	}
	v = aZ
	w = I
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		u = w
		goto f
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		u = w
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	u = w
f:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto m
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a4 {
		t = u
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a5
	if a5 != 0 {
		t = u
		goto d
	}
	a6 = u
	goto g
z:
	K = l2
	goto A
k:
	if l2 < 1 {
		goto L
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	c = x
	goto e
E:
	Q = l2
	goto F
G:
	if j == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
L:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 11825
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 107136
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+106516, b)
	a = m.M
	goto b
K:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		f = 419
		goto a
	}
	bn = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[23])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bo)+76))
	if ae == 0 {
		goto N
	}
	bp = m.T0[ae].(func(*base.Module, int32, int32, int32) int32)(m, c, ad, p)
	a = m.M
	af = bp
O:
	ag = 0
	if ag <= af {
		goto P
	}
	h = p
	l = 419
	n = ag
c:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
n:
	if n == 0 {
		f = l
		goto a
	}
	B = l
	C = n
Q:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		f = B
		goto a
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		f = B
		goto a
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	f = B
	goto a
N:
	bq = m.Env.PyObject_SetAttr(m, c, ad, p)
	a = m.M
	af = bq
	goto O
o:
	f = 422
	goto a
P:
	ah = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ah {
		goto p
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ai
	if ai != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
p:
	br = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[24])))
	bs = m.Env.PyDict_Pop(m, d, aj, b+64)
	a = m.M
	if bs == 0 {
		bt = m.G21
		bu = *(*int32)(unsafe.Add(a, uint32(bt)))
		m.Env.PyErr_SetObject(m, bu, aj)
		a = m.M
		f = 420
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if q == 0 {
		f = 420
		goto a
	}
	bv = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[25])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bw)+76))
	if al == 0 {
		goto R
	}
	bx = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, c, ak, q)
	a = m.M
	am = bx
S:
	an = 0
	if an <= am {
		goto T
	}
	h = q
	l = 420
	n = an
	goto c
R:
	by = m.Env.PyObject_SetAttr(m, c, ak, q)
	a = m.M
	am = by
	goto S
T:
	ao = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ao {
		goto q
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ap
	if ap != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
q:
	bz = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[26])))
	bA = m.Env.PyDict_Pop(m, d, aq, b+64)
	a = m.M
	if bA == 0 {
		bB = m.G21
		bC = *(*int32)(unsafe.Add(a, uint32(bB)))
		m.Env.PyErr_SetObject(m, bC, aq)
		a = m.M
		f = 421
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if r == 0 {
		f = 421
		goto a
	}
	bD = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[27])))
	bE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bE)+76))
	if as == 0 {
		goto U
	}
	bF = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, c, ar, r)
	a = m.M
	at = bF
V:
	au = 0
	if au <= at {
		goto W
	}
	h = r
	l = 421
	n = au
	goto c
U:
	bG = m.Env.PyObject_SetAttr(m, c, ar, r)
	a = m.M
	at = bG
	goto V
W:
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
r:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if s == 0 {
		bH = m.G1
		bI = m.G6
		bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
		m.Env.PyErr_SetString(m, bJ, bH+52915)
		a = m.M
		goto o
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ax + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ay = b + 68
	az = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[28])))
	G = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bK = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[29])))
	if G != bK {
		goto Y
	}
	aA = 24
Z:
	aB = *(*int32)(unsafe.Add(a, uint32(z+aA)))
	if aB == 0 {
		goto s
	}
	bN = m.T0[aB].(func(*base.Module, int32, int32, int32, int32) int32)(m, z, ay, -2147483646, 0)
	a = m.M
	k = bN
aa:
	aC = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aC {
		goto t
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aD
	if aD != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	if k == 0 {
		goto o
	}
	bP = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[30])))
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aF == 0 {
		goto ab
	}
	bR = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, k, aE)
	a = m.M
	e = bR
ac:
	if e != 0 {
		goto ad
	}
	h = k
	l = 422
	n = 0
	goto c
s:
	bO = m.Env.PyObject_VectorcallDict(m, z, ay, int32(-2147483646), int32(0))
	a = m.M
	k = bO
	goto aa
Y:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(G)+85)))
	if bL&8 == 0 {
		goto s
	}
	bM = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aA = bM
	goto Z
ab:
	bS = m.Env.PyObject_GetAttr(m, k, aE)
	a = m.M
	e = bS
	goto ac
ad:
	aG = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aG {
		goto u
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aH
	if aH != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	g = m.Env.PyDict_Copy(m, d)
	a = m.M
	if g == 0 {
		B = 422
		C = e
		goto Q
	}
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if aI == 0 {
		goto ae
	}
	H = 422
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+14034)
	a = m.M
	if bV != 0 {
		h = g
		l = H
		n = e
		goto c
	}
	aJ = m.T0[aI].(func(*base.Module, int32, int32, int32) int32)(m, e, i, g)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if aJ != 0 {
		A = aJ
		goto v
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		h = g
		l = H
		n = e
		goto c
	}
	bX = m.G1
	bY = m.G24
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+53068)
	a = m.M
	h = g
	l = H
	n = e
	goto c
v:
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	aN = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
x:
	aP = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aP {
		goto y
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aQ
	if aQ != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
y:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		v = c
		w = aR
		goto l
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	v = c
	w = aT
	goto l
ae:
	aK = m.Env.PyObject_Call(m, e, i, g)
	a = m.M
	if aK != 0 {
		A = aK
		goto v
	}
	h = g
	l = 422
	n = e
	goto c
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+106516, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2266(m, a2+64644, 508, a2+777)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+106516, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn2266(m, ai+64644, 510, ai+777)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn2356(m, l3, V, b+64, J, b+80, l2, r, a9+64873, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn2356(m, l3, V, b+64, F, b+80, l2, r, a4+64873, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 510
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn2266(m, aN+64644, aK, aN+777)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G33
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 511
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn2266(m, aJ+64644, Q, aJ+777)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 511
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2392(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 512
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn2266(m, aI+64644, 512, aI+777)
	a = m.M
	goto v
}
func Fn2429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+106516, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2266(m, a2+64836, 528, a2+777)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+106516, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn2266(m, ai+64836, 530, ai+777)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn2356(m, l3, V, b+64, J, b+80, l2, r, a9+64873, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn2356(m, l3, V, b+64, F, b+80, l2, r, a4+64873, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 530
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn2266(m, aN+64836, aK, aN+777)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G33
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 531
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn2266(m, aJ+64836, Q, aJ+777)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 531
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2392(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 532
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn2266(m, aI+64836, 532, aI+777)
	a = m.M
	goto v
}
func Fn2430(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a3, b, U, r, V, C, W, D, X, E, Y, F, a4, a5, G int32
	var Z, H, aa, I, ab, s, a6, a7, a8, J, a9, ba, ac, ad, K, L int32
	var bb, N, O, g, h, bc, bd, be, bf, ae, bg, i, af, n, bh, bi int32
	var c, ag, ah, ai, bj, bk, bl, o, bm, bn, aj, ak, f, bo, bp, bq int32
	var al, am, an, br, bs, ao, bt, bu, bv, d, ap, aq, bw, ar, bx, as int32
	var by, bz, j, bA, bB, t, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, P, aF, aG, aH, aI, Q, aJ, R, aK, u, aL, aM, aN, S int32
	var k, l, aO, aP, e, v, aQ, aR, w, aS, aT, x, aU, aV, p, y int32
	var bC, bD, bE, z, aW, aX, A, aY, aZ, B, a0, a1, a2, q int32
	var bF, bG int64
	_, _ = a8, bE
	T = 0
	a3 = m.G0
	b = a3 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	U = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == T {
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto b
	}
	if r == 0 {
		goto o
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto p
	case 2:
		goto q
	case 3:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 29060
	a6 = m.G16
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, s+106516, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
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
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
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
	Fn2266(m, a2+64555, 540, a2+777)
	a = m.M
	q = 0
d:
	m.G0 = b + 96
	return q
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 64873
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bC = m.G16
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+106516, b+32)
	a = m.M
	goto b
E:
	p = h + 2
	goto a
F:
	p = h + 3
	goto a
G:
	p = l2 + L
	goto a
e:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+84))
	i = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = af + 1
H:
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bg
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	c = m.Env.PyObject_VectorcallMethod(m, bi, b+64, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		goto r
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
r:
	if c != 0 {
		goto I
	}
	ai = m.G1
	Fn2266(m, ai+64555, 542, ai+777)
	a = m.M
	e = 0
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto i
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto j
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		q = e
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		q = e
		goto d
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		q = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	q = e
	goto d
s:
	ac = 3
	ad = l2 & ac
	if ad == ac {
		O = l2
		goto J
	}
	K = b + 80 + l2<<2
	L = 0
K:
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if bb == 0 {
		goto G
	}
	N = L + 1
	if ad^N != 3 {
		K = K + 4
		L = N
		goto K
	}
	O = l2 + N
J:
	if uint32(l2) < 3 {
		goto e
	}
	g = b + 80 + O<<2
	h = O
L:
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if bc == 0 {
		p = h
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if bd != 0 {
		goto M
	}
	p = h + 1
	goto a
B:
	J = 0
	a9 = m.G1
	ba = Fn2356(m, l3, V, b+64, J, b+80, l2, r, a9+64873, J)
	a = m.M
	if ba < J {
		goto b
	}
	goto s
o:
	if l2 != 3 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aa {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aa + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = I
	goto e
p:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Y {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = Y + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	F = 0
	a4 = m.G1
	a5 = Fn2356(m, l3, V, b+64, F, b+80, l2, r, a4+64873, F)
	a = m.M
	if a5 < F {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto s
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	goto q
M:
	be = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if be == 0 {
		goto E
	}
	bf = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if bf == 0 {
		goto F
	}
	ae = h + 4
	if ae != 3 {
		g = g + 16
		h = ae
		goto L
	}
	goto e
I:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[34])))
	bl = m.Env.PyObject_SetItem(m, n, bk, c)
	a = m.M
	if 0 <= bl {
		goto T
	}
	R = 0
	aK = 542
	u = c
U:
	aL = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aL {
		goto t
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aM
	if aM != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	aN = m.G1
	Fn2266(m, aN+64555, aK, aN+777)
	a = m.M
	S = 0
	if R == S {
		e = S
		goto f
	}
	k = R
	l = S
k:
	aO = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aO {
		e = l
		goto f
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aP
	if aP != 0 {
		e = l
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	e = l
	goto f
T:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
	if o == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bn = m.G33
	if bm != bn {
		goto V
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		f = c
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aj + 1
	f = c
u:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[35])))
	bq = m.Env.PyObject_SetItem(m, n, bp, f)
	a = m.M
	if 0 <= bq {
		goto W
	}
	R = c
	aK = 543
	u = f
	goto U
v:
	k = c
	l = 0
	goto k
m:
	aJ = m.G1
	Fn2266(m, aJ+64555, Q, aJ+777)
	a = m.M
	goto v
V:
	ak = m.Env.PyObject_Str(m, c)
	a = m.M
	if ak == 0 {
		Q = 543
		goto m
	}
	f = ak
	goto u
W:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto w
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	br = m.G9
	bs = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[36])))
	if an == br {
		goto X
	}
	bt = m.G10
	if an != bt {
		goto Y
	}
X:
	bu = Fn2392(m, n, ao)
	a = m.M
	d = bu
Z:
	ap = 544
	if d == 0 {
		Q = ap
		goto m
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aq + 1
aa:
	bw = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[37])))
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if as == 0 {
		goto ab
	}
	by = m.T0[as].(func(*base.Module, int32, int32) int32)(m, c, ar)
	a = m.M
	j = by
ac:
	if j == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	t = m.Env.PyObject_VectorcallMethod(m, bB, b+64, int32(-2147483646), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto x
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = au
	if au != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	av = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < av {
		goto y
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aw
	if aw != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
y:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto z
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	if t == 0 {
		Q = ap
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < az {
		goto A
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aA
	if aA != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
A:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		k = c
		l = aB
		goto k
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	k = c
	l = aD
	goto k
Y:
	bv = m.Env.PyObject_GetItem(m, n, ao)
	a = m.M
	d = bv
	goto Z
ab:
	bz = m.Env.PyObject_GetAttr(m, c, ar)
	a = m.M
	j = bz
	goto ac
ad:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto n
	}
	P = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aG = P
		goto ae
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto n
	}
	aG = aF
ae:
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	aI = m.G1
	Fn2266(m, aI+64555, 544, aI+777)
	a = m.M
	goto v
}
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, U, a8, u, V, F, W, G, X, H, a9, ba, I, Y, J int32
	var Z, v, bb, bc, bd, K, be, bf, aa, L, N, ab, bg, ac, ad, O int32
	var l, n, bh, bi, bj, bk, ae, d, e, P, bl, af, bm, ag, bn, bo int32
	var o, ah, ai, bp, f, aj, bq, br, ak, bs, al, bt, bu, am, an, ao int32
	var q, bv, Q, g, bw, ap, R, aq, S, ar, bx, h, i, j, by, as int32
	var bz, at, bA, bB, c, bC, bD, au, w, av, bE, bF, bG, aw, x, ax int32
	var ay, bH, bI, bJ, bK, T, az, bL, bM, bN, r, aA, aB, aC, aD, aE int32
	var y, z, aF, aG, k, A, aH, aI, B, aJ, aK, aL, aM, aN, aO, aP int32
	var aQ, aR, aS, aT, aU, aV, aW, aX, p, aY, aZ, a0, a1, s, C, bO int32
	var bP, bQ, D, a2, a3, E, a4, a5, a6, t int32
	var bR int64
	_, _ = bd, bQ
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	U = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	bR = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == 0 {
		goto p
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto e
	}
	if u == 0 {
		goto p
	}
	V = l1 + l2<<2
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 57986
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, v+106516, b)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
i:
	a6 = m.G1
	Fn2591(m, a6+57964, 233, a6+2886)
	a = m.M
	t = 0
g:
	m.G0 = b + 96
	return t
e:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 57986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29060
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, C+106516, b+32)
	a = m.M
	goto e
C:
	s = l + 2
	goto c
D:
	s = l + 3
	goto c
h:
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bl = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[41])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ag == P {
		goto E
	}
	bn = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, e, af)
	a = m.M
	o = bn
F:
	if o != 0 {
		goto G
	}
	k = 240
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if A == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto k
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto k
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	aL = m.G1
	Fn2591(m, aL+57964, k, aL+2886)
	a = m.M
	p = 0
r:
	aY = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aY {
		goto s
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aZ
	if aZ != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
s:
	if d == 0 {
		t = p
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a0 {
		t = p
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a1
	if a1 != 0 {
		t = p
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	t = p
	goto g
t:
	aa = (2 - l2) & 3
	if aa == 0 {
		O = l2
		goto H
	}
	L = l2
	N = b + 72 + l2<<2
	ab = aa
I:
	bg = *(*int32)(unsafe.Add(a, uint32(N)))
	if bg == 0 {
		s = L
		goto c
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		L = ac
		N = N + 4
		ab = ad
		goto I
	}
	O = ac
H:
	if uint32(l2+1) < 3 {
		goto h
	}
	l = O
	n = b + 72 + O<<2
J:
	bh = *(*int32)(unsafe.Add(a, uint32(n)))
	if bh == 0 {
		s = l
		goto c
	}
	bi = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if bi != 0 {
		goto K
	}
	s = l + 1
	goto c
z:
	K = 0
	be = m.G1
	bf = Fn2694(m, l3, V, b+56, K, b+72, l2, u, be+57986, K)
	a = m.M
	if bf < K {
		goto e
	}
	goto t
p:
	if l2 != 2 {
		goto B
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = J
	goto h
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < X {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = X + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = 0
	a9 = m.G1
	ba = Fn2694(m, l3, V, b+56, H, b+72, l2, u, a9+57986, H)
	a = m.M
	if ba < H {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto t
A:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = F
	goto q
K:
	bj = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if bj == 0 {
		goto C
	}
	bk = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if bk == 0 {
		goto D
	}
	ae = l + 4
	if ae != 2 {
		l = ae
		n = n + 16
		goto J
	}
	goto h
E:
	bo = m.Env.PyObject_GetAttr(m, e, af)
	a = m.M
	o = bo
	goto F
b:
	aV = m.G5
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	if 1073741823 < aW {
		p = aV
		goto r
	}
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(aX))) = aW + 1
	p = aX
	goto r
u:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	goto b
d:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	if j == 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aO {
		goto l
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aP
	if aP != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	if h == 0 {
		goto m
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto m
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aR
	if aR != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
m:
	if i == 0 {
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto b
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aT
	if aT != 0 {
		goto b
	}
	aU = i
	goto u
G:
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto w
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	bp = m.G5
	if o != bp {
		goto P
	}
	f = m.Env.PyList_New(m, int32(1))
	a = m.M
	if f != 0 {
		goto Q
	}
	k = 241
	goto a
x:
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		k = y
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		k = y
		goto a
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = y
	goto a
P:
	q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bv = *(*int32)(unsafe.Add(a, uint32(q)+92))
	Q = bv
R:
	g = *(*int32)(unsafe.Add(a, uint32(Q)))
	if g == 0 {
		goto S
	}
	bw = m.G5
	if g != bw {
		goto T
	}
S:
	ap = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ap != 0 {
		Q = ap
		goto R
	}
	R = 0
	h = R
	i = R
	j = R
U:
	by = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[41])))
	bz = *(*int32)(unsafe.Add(a, uint32(e)+4))
	at = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if at == 0 {
		goto V
	}
	bA = m.T0[at].(func(*base.Module, int32, int32) int32)(m, e, as)
	a = m.M
	c = bA
W:
	if c == 0 {
		goto n
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G11
	if bC != bD {
		goto X
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if au <= w {
		goto y
	}
	if w <= au>>1 {
		goto y
	}
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = av + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w + 1
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bE+w<<2))) = d
	goto d
Q:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aj + 1
Z:
	bq = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(bq))) = d
	br = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[41])))
	bs = *(*int32)(unsafe.Add(a, uint32(e)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bs)+76))
	if al == 0 {
		goto aa
	}
	bt = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, e, ak, f)
	a = m.M
	am = bt
ab:
	if 0 <= am {
		goto ac
	}
	y = 241
	z = f
	goto x
aa:
	bu = m.Env.PyObject_SetAttr(m, e, ak, f)
	a = m.M
	am = bu
	goto ab
ac:
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto b
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao == 0 {
		aU = f
		goto u
	}
	goto b
T:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + 1
ad:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ar {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ar + 1
ae:
	bx = m.Env.PyException_GetTraceback(m, g)
	a = m.M
	h = g
	i = bx
	j = S
	goto U
V:
	bB = m.Env.PyObject_GetAttr(m, e, as)
	a = m.M
	c = bB
	goto W
n:
	Fn2567(m, c)
	a = m.M
	bI = m.G4
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = Fn2713(m, q, bJ)
	a = m.M
	if bK != 0 {
		goto af
	}
	Fn2714(m, q, j, h, i)
	a = m.M
	k = 244
	goto a
y:
	bH = m.Env.PyList_Append(m, c, d)
	a = m.M
	if 0 <= bH {
		goto d
	}
	goto n
X:
	bF = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	aw = 0
	x = m.Env.PyObject_VectorcallMethod(m, bG, b+56, int32(-2147483646), aw)
	a = m.M
	if x == aw {
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto d
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
af:
	T = m.G1
	Fn2591(m, T+57964, 244, T+2886)
	a = m.M
	Fn2705(m, q, b+92, b+88, b+84)
	a = m.M
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = az
	bL = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bL
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	r = Fn2583(m, bN, b+60, -2147483647)
	a = m.M
	if r == az {
		goto o
	}
	aA = 0
	Fn2626(m, r, aA, aA)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto o
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
o:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	Fn2714(m, q, j, h, i)
	a = m.M
	aE = 246
	if aD == 0 {
		k = aE
		goto a
	}
	y = aE
	z = aD
	goto x
}
func Fn2774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var R, ba, b, bb, F, G, S, H, bc, bd, i, w, be, bf, bg, x int32
	var T, d, bh, bi, U, q, V, W, bj, bk, y, j, X, Y, z, bl int32
	var bm, bn, Z, aa, ab, A, bo, bp, ac, ad, ae, af, bq, I, br, s int32
	var ag, ah, bs, bt, bu, ai, aj, g, bv, bw, J, K, ak, al, am, an int32
	var t, ao, r, ap, k, aq, ar, as, at, au, L, N, f, B, av, aw int32
	var O, bx, by, c, ax, P, ay, az, aA, aB, aC, bz, bA, e, aD, aE int32
	var bB, aF, aG, bC, bD, bE, bF, bG, aH, u, aI, aJ, bH, Q, aK, bI int32
	var bJ, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, C, D int32
	var aY, aZ, l, n, a0, a1, o, p, a2, a3, a4, a5, a6, a7, h, E int32
	var a8, a9, v int32
	var bK int64
	var bL float64
	_, _ = bg, bn
	R = 0
	ba = m.G0
	b = ba - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	bb = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(bb)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == R {
		goto m
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto b
	}
	if F == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 66459
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 107136
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, z+106516, b)
	a = m.M
b:
	aZ = m.G1
	Fn2591(m, aZ+66437, 608, aZ+2886)
	a = m.M
	v = 0
d:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if E == 0 {
		v = h
		goto d
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a8 {
		v = h
		goto d
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a9
	if a9 != 0 {
		v = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = h
	goto d
e:
	a2 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a2 {
		goto o
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a3
	if a3 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
o:
	if j == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if p == 0 {
		h = o
		goto c
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a6 {
		h = o
		goto c
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a7
	if a7 != 0 {
		h = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	h = o
	goto c
p:
	o = 0
	p = a1
	goto e
a:
	a0 = m.G1
	Fn2591(m, a0+66437, n, a0+2886)
	a = m.M
	a1 = l
	goto p
i:
	bv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bw = m.G32
	if bv == bw {
		goto D
	}
	t = g
	ao = U
	r = 0
	ap = -2147483647
E:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = r
	k = Fn2583(m, t, ao, ap)
	a = m.M
	if r == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		goto q
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	au = 626
	L = 0
	if k == L {
		l = L
		n = au
		goto a
	}
	N = 0
	f = Fn2708(m, k, N, N)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if f == N {
		goto F
	}
	if 1073741823 < B {
		goto r
	}
	av = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aw + 1
G:
	O = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = m.Env.PyObject_VectorcallMethod(m, by, b+64, int32(-2147483647), O)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto k
	}
	P = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	if P != 0 {
		az = P
		goto H
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto k
	}
	az = ay
H:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
k:
	if c == 0 {
		l = O
		n = au
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aB + 1
I:
	aC = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[51])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	e = m.Env.PyObject_VectorcallMethod(m, bA, b+64, int32(-2147483646), int32(0))
	a = m.M
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if e != 0 {
		goto J
	}
	l = c
	n = 628
	goto a
K:
	aj = m.G1
	Fn2591(m, aj+66437, 621, aj+2886)
	a = m.M
	h = 0
	goto c
L:
	if j != q {
		goto M
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
N:
	A = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	ac = m.Env.PyObject_VectorcallMethod(m, bp, b+64, int32(-2147483647), A)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto t
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	if ac != 0 {
		o = ac
		p = A
		goto e
	}
	l = A
	n = 625
	goto a
O:
	if i == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[45])))
	U = b + 68
	q = Fn2583(m, bi, U, -2147483648)
	a = m.M
	if q == 0 {
		goto K
	}
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[47])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	y = 0
	j = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), y)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < X {
		goto u
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	if j != 0 {
		goto L
	}
	l = y
	n = 622
	goto a
m:
	if l2 != 1 {
		goto C
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	d = x
	goto l
n:
	H = 0
	bc = m.G1
	bd = Fn2694(m, l3, l1+l2<<2, b+64, H, b+60, l2, F, bc+66459, H)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if bd < H {
		goto O
	}
	if l2 != 0 {
		d = i
		goto l
	}
	if i != 0 {
		d = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 66459
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 107136
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = m.Env.PyErr_Format(m, bf, w+106516, b+32)
	a = m.M
	goto b
B:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < S {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = S + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = G
	goto n
M:
	af = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[48])))
	I = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[49])))
	br = *(*int32)(unsafe.Add(a, uint32(I)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bq, I, br)
	a = m.M
	if s == 0 {
		goto S
	}
	ag = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ag {
		g = s
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ag + 1
	g = s
	goto i
S:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto v
	}
	bs = m.G20
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_GivenExceptionMatches(m, ah, bt)
	a = m.M
	if bu != 0 {
		goto T
	}
	l = y
	n = 626
	goto a
v:
	ai = Fn2594(m, I)
	a = m.M
	if ai != 0 {
		g = ai
		goto i
	}
	l = y
	n = 626
	goto a
T:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
D:
	J = *(*int32)(unsafe.Add(a, uint32(g)+8))
	K = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ak {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ak + 1
U:
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < al {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = al + 1
V:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto w
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
w:
	t = J
	ao = b + 64
	r = K
	ap = 2
	goto E
x:
	o = c
	p = c
	goto e
f:
	aY = m.G1
	Fn2591(m, aY+66437, C, aY+2886)
	a = m.M
	a1 = D
	goto p
y:
	C = aW
	D = aX
	goto f
z:
	m.Env.X_Py_Dealloc(m, aU)
	a = m.M
	aW = aT
	aX = aV
	goto y
F:
	if B <= 1073741823 {
		goto W
	}
	C = 626
	D = L
	goto f
J:
	bB = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[54])))
	if e != aF {
		goto X
	}
	u = 0
g:
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto A
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ
	if aJ != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	if u == 0 {
		goto Y
	}
	bH = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[55])))
	aK = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aK {
		aL = Q
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aK + 1
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[55])))
	aL = bJ
Z:
	o = aL
	p = c
	goto e
aa:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if aN <= 1073741823 {
		goto ab
	}
	aW = 628
	aX = c
	goto y
X:
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G27
	if aG != bC {
		goto ac
	}
	bD = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bD&-6 == 8 {
		goto ad
	}
	u = 1
	goto g
ac:
	bF = m.G25
	if aG != bF {
		goto ae
	}
	bL = *(*float64)(unsafe.Add(a, uint32(e)+8))
	u = base.F64_ne(bL, float64(1))
	goto g
ad:
	bE = *(*int32)(unsafe.Add(a, uint32(e)+12))
	u = base.B2i32(bE != 1)
	goto g
ae:
	bG = m.Env.PyObject_RichCompare(m, e, aF, int32(3))
	a = m.M
	aH = Fn2717(m, bG)
	a = m.M
	if aH < 0 {
		goto aa
	}
	u = aH
	goto g
Y:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aM + 1
	goto x
ab:
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	aP = 628
	if aO == 0 {
		aT = aP
		aU = e
		aV = c
		goto z
	}
	C = aP
	D = c
	goto f
W:
	aQ = B + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	aR = 0
	aS = 626
	if aQ != 0 {
		C = aS
		D = aR
		goto f
	}
	aT = aS
	aU = k
	aV = aR
	goto z
}
func Fn4598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var af, bl, b, bm, S, ag, bn, bo, f, ah, bp, bq, br, bs, bt, T int32
	var bu, bv, bw, bx, ai, aj, by, ak, bz, al, bA, bB, k, bC, bD, bE int32
	var bF, am, an, C, bG, bH, bI, ao, ap, aq, bJ, ar, bK, as, bL, bM int32
	var l, at, au, bN, bO, av, aw, U, ax, ay, az, aA, aB, c, bP, aC int32
	var bQ, aD, bR, bS, e, bT, bU, bV, bW, aE, aF, r, aG, aH, n, t int32
	var V, d, aI, bX, bY, aJ, aK, aL, D, bZ, aM, b0, E, F, W, G int32
	var aN, h, H, u, j, i, b1, b2, aO, b3, X, aP, Y, aQ, Z, aR int32
	var aa, aS, aT, b4, b5, b6, aU, aV, aW, aX, s, g, aY, aZ, a0, b7 int32
	var b8, a1, I, a2, b9, ca, cb, cc, a3, J, a4, a5, a6, a7, a8, K int32
	var L, N, ab, a9, v, w, x, y, ba, bb, O, z, A, bc, bd, ac int32
	var cd, ad, P, Q, ae, be, o, p, bf, bg, bh, q, R, bi, bj, bk int32
	var B int32
	var ce int64
	_, _, _ = bt, bx, bI
	af = 0
	bl = m.G0
	b = bl - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = af
	bm = m.G1
	ce = *(*int64)(unsafe.Add(a, uint32(bm)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ce
	if l3 == af {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if S < 0 {
		goto a
	}
	if S == 0 {
		goto p
	}
	if l2 != 0 {
		goto q
	}
	ag = 0
	bn = m.G1
	bo = Fn4584(m, l3, l1+l2<<2, b+72, b+68, ag, S, bn+25829)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bo < ag {
		goto J
	}
	if f != 0 {
		goto K
	}
	ah = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ah + 25829
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bq
	br = m.G16
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, ah+96628, b+48)
	a = m.M
a:
	bk = m.G1
	Fn4497(m, bk+25801, 76, bk+1938)
	a = m.M
	B = 0
f:
	m.G0 = b + 80
	return B
d:
	R = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if R == 0 {
		B = q
		goto f
	}
	bi = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < bi {
		B = q
		goto f
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = bj
	if bj != 0 {
		B = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, R)
	a = m.M
	B = q
	goto f
g:
	bh = m.G1
	Fn4497(m, bh+25801, 78, bh+1938)
	a = m.M
	q = 0
	goto d
e:
	if p == 0 {
		q = o
		goto d
	}
	bf = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bf {
		q = o
		goto d
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bg
	if bg != 0 {
		q = o
		goto d
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = o
	goto d
r:
	if 1073741823 < ad {
		o = P
		p = Q
		goto e
	}
	be = ad + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = be
	if be != 0 {
		o = P
		p = Q
		goto e
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
	o = P
	p = Q
	goto e
s:
	cd = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = cd
	P = 0
	Q = bd
	ae = ac
	goto r
h:
	bc = m.G1
	Fn4497(m, bc+25801, O, bc+1938)
	a = m.M
	if A != 0 {
		bd = z
		ac = A
		goto s
	}
	o = 0
	p = z
	goto e
j:
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ba {
		O = v
		z = w
		A = y
		goto h
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = bb
	if bb != 0 {
		O = v
		z = w
		A = y
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	O = v
	z = w
	A = y
	goto h
t:
	v = a9
	w = g
	x = h
	y = c
	goto j
k:
	a9 = 83
	goto t
l:
	ab = 0
	if L == ab {
		O = K
		z = ab
		A = N
		goto h
	}
	v = K
	w = ab
	x = L
	y = N
	goto j
u:
	ap = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ap {
		goto v
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aq
	if aq != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
v:
	if ao == 0 {
		goto L
	}
	bJ = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[57])))
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	as = *(*int32)(unsafe.Add(a, uint32(bK)+72))
	if as == 0 {
		goto M
	}
	bL = m.T0[as].(func(*base.Module, int32, int32) int32)(m, f, ar)
	a = m.M
	l = bL
N:
	if l == 0 {
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
O:
	au = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = au
	bN = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	av = m.Env.PyObject_VectorcallMethod(m, bO, b+72, int32(-2147483647), au)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto m
	}
	U = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		ay = U
		goto P
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ax {
		goto m
	}
	ay = ax
P:
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = az
	if az != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
m:
	if av != 0 {
		c = av
		goto w
	}
	goto g
q:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C + 25829
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = C + 29060
	bG = m.G16
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, C+106516, b+16)
	a = m.M
	goto a
K:
	by = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[57])))
	bz = *(*int32)(unsafe.Add(a, uint32(f)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bz)+72))
	if al == 0 {
		goto Q
	}
	bA = m.T0[al].(func(*base.Module, int32, int32) int32)(m, f, ak)
	a = m.M
	k = bA
R:
	if k == 0 {
		goto g
	}
	bC = m.G26
	if k == bC {
		goto x
	}
	bD = m.G14
	if k == bD {
		goto x
	}
	bE = m.G5
	if k != bE {
		goto S
	}
x:
	bF = m.G26
	ao = base.B2i32(k == bF)
	goto u
J:
	if f == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto a
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
p:
	if l2 != 0 {
		goto q
	}
	T = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = T + 25829
	bu = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bu
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, T+96628, b)
	a = m.M
	goto a
Q:
	bB = m.Env.PyObject_GetAttr(m, f, ak)
	a = m.M
	k = bB
	goto R
S:
	am = 0
	an = m.Env.PyObject_IsTrue(m, k)
	a = m.M
	if am <= an {
		ao = an
		goto u
	}
	K = 78
	L = k
	N = am
	goto l
w:
	bP = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[60])))
	bQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bQ)+72))
	if aD == 0 {
		goto T
	}
	bR = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, f, aC)
	a = m.M
	e = bR
U:
	if e == 0 {
		goto y
	}
	bT = m.G26
	if e == bT {
		goto z
	}
	bU = m.G14
	if e == bU {
		goto z
	}
	bV = m.G5
	if e != bV {
		goto V
	}
z:
	bW = m.G26
	aF = base.B2i32(e == bW)
W:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if aF != 0 {
		goto X
	}
	if 1073741823 < r {
		goto A
	}
	aG = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	aH = 0
	n = m.Env.PyList_New(m, aH)
	a = m.M
	if n == aH {
		goto y
	}
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	if t == 1073741823 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	if t == 0 {
		V = n
		goto B
	}
	d = n
b:
	aI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bX = m.G11
	if aI == bX {
		goto Y
	}
	bY = m.G13
	if aI != bY {
		goto Z
	}
Y:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if aJ <= 1073741823 {
		goto aa
	}
	h = d
	H = 0
	u = 0
n:
	j = H
	i = 0
c:
	if u != 0 {
		goto ab
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = m.G11
	aO = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if b1 != b2 {
		goto ac
	}
	if aO <= j {
		goto i
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	X = *(*int32)(unsafe.Add(a, uint32(b3+j<<2)))
	aP = *(*int32)(unsafe.Add(a, uint32(X)))
	if aP < 1073741824 {
		Z = X
		aR = aP
		goto C
	}
	aa = X
D:
	s = j + 1
	g = aa
ad:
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
	a0 = m.Env.PySequence_Contains(m, c, g)
	a = m.M
	if 0 <= a0 {
		goto ae
	}
	a9 = 82
	goto t
L:
	aA = 0
	aB = m.Env.PyList_New(m, aA)
	a = m.M
	if aB == aA {
		goto g
	}
	c = aB
	goto w
M:
	bM = m.Env.PyObject_GetAttr(m, f, ar)
	a = m.M
	l = bM
	goto N
T:
	bS = m.Env.PyObject_GetAttr(m, f, aC)
	a = m.M
	e = bS
	goto U
E:
	a7 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a7 {
		goto F
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a8
	if a8 != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
F:
	K = 81
	L = D
	N = c
	goto l
y:
	a6 = m.G1
	Fn4497(m, a6+25801, 81, a6+1938)
	a = m.M
	bd = 0
	ac = c
	goto s
V:
	aE = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= aE {
		aF = aE
		goto W
	}
	K = 81
	L = e
	N = c
	goto l
B:
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
	d = V
	goto b
X:
	if 1073741823 < r {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r + 1
	if r == 1073741823 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		d = e
		goto b
	}
	V = e
	goto B
G:
	if 1073741823 < W {
		h = E
		H = F
		u = G
		goto n
	}
	aN = W + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	if aN != 0 {
		h = E
		H = F
		u = G
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	h = E
	H = F
	u = G
	goto n
Z:
	D = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if D == 0 {
		goto E
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bZ)+112))
	if aM == 0 {
		goto E
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)))
	E = D
	F = -1
	W = b0
	G = aM
	goto G
aa:
	aK = aJ + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	aL = 0
	E = d
	F = aL
	W = aK
	G = aL
	goto G
i:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto H
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
H:
	aW = *(*int32)(unsafe.Add(a, uint32(c)))
	if aW <= 1073741823 {
		goto af
	}
	o = c
	p = i
	goto e
ab:
	aS = m.T0[u].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if aS != 0 {
		s = j
		g = aS
		goto ad
	}
	aT = m.Env.PyErr_Occurred(m)
	a = m.M
	if aT == 0 {
		goto i
	}
	b4 = m.G15
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn4521(m, aT, b5)
	a = m.M
	if b6 != 0 {
		goto ag
	}
	v = 81
	w = i
	x = h
	y = c
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aR + 1
	aa = Z
	goto D
ac:
	if aO <= j {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h+16+j<<2)))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aQ {
		aa = Y
		goto D
	}
	Z = Y
	aR = aQ
	goto C
ag:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto i
af:
	aX = aW + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	ad = aX
	P = c
	Q = i
	ae = c
	goto r
ae:
	if a0 != 0 {
		j = s
		i = g
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b8 = m.G11
	if b7 != b8 {
		goto ah
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a1 <= I {
		goto I
	}
	if I <= a1>>1 {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < a2 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = a2 + 1
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b9+I<<2))) = g
	j = s
	i = g
	goto c
ah:
	cb = m.G1
	cc = *(*int32)(unsafe.Add(a, uint32(cb)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	a3 = 0
	J = m.Env.PyObject_VectorcallMethod(m, cc, b+72, int32(-2147483646), a3)
	a = m.M
	if J == a3 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		j = s
		i = g
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		j = s
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	j = s
	i = g
	goto c
I:
	ca = m.Env.PyList_Append(m, c, g)
	a = m.M
	if 0 <= ca {
		j = s
		i = g
		goto c
	}
	goto k
	goto k
}
func Fn4613(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var L, a7, b, a8, z, N, a9, ba, c, O, bb, bc, bd, be, bf, A int32
	var bg, bh, bi, bj, P, Q, bk, R, bl, S, bm, bn, g, bo, bp, bq int32
	var br, T, x, bs, bt, bu, U, V, W, bv, X, bw, Y, bx, by, B int32
	var Z, bz, C, bA, p, aa, ab, bB, bC, bD, ac, e, bE, ad, bF, ae int32
	var bG, bH, k, bI, bJ, D, E, af, ag, ah, ai, q, aj, l, ak, h int32
	var al, am, an, ao, ap, aq, r, bK, bL, bM, bN, ar, as, at, au, av int32
	var aw, ax, ay, bO, F, bP, s, az, aA, bQ, bR, bS, aB, f, bT, aC int32
	var bU, aD, bV, bW, n, bX, bY, G, H, aE, aF, aG, aH, aI, t, o int32
	var aJ, i, aK, aL, aM, aN, aO, aP, bZ, b0, b1, b2, aQ, u, v, aR int32
	var aS, aT, aU, aV, I, J, d, aW, aX, aY, aZ, a0, a1, a2, b3, K int32
	var a3, b4, b5, j, y, a4, a5, a6, w int32
	var b6 int64
	_, _, _ = bf, bj, bu
	L = 0
	a7 = m.G0
	b = a7 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = L
	a8 = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = b6
	if l3 == L {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto b
	}
	if z == 0 {
		goto i
	}
	if l2 != 0 {
		goto j
	}
	N = 0
	a9 = m.G1
	ba = Fn4584(m, l3, l1+l2<<2, b+72, b+68, N, z, a9+67599)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if ba < N {
		goto C
	}
	if c != 0 {
		goto D
	}
	O = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = O + 67599
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, O+96628, b+48)
	a = m.M
b:
	a6 = m.G1
	Fn4497(m, a6+67571, 240, a6+1938)
	a = m.M
	w = 0
d:
	m.G0 = b + 80
	return w
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		w = j
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		w = j
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		w = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	w = j
	goto d
k:
	b3 = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(b3)+uint32(_consts[62])))
	a3 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < a3 {
		j = K
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = a3 + 1
	b4 = m.G1
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+uint32(_consts[62])))
	j = b5
	goto c
l:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	if aX != 0 {
		goto k
	}
	a0 = m.G5
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 1073741823 < a1 {
		j = a0
		goto c
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a2))) = a1 + 1
	j = a2
	goto c
a:
	aW = m.G1
	Fn4497(m, aW+67571, d, aW+1938)
	a = m.M
	j = 0
	goto c
e:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	d = I
	goto a
E:
	aT = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aT {
		d = r
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aU
	aV = 243
	if aU != 0 {
		d = aV
		goto a
	}
	I = aV
	J = f
	goto e
f:
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		d = u
		goto a
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS == 0 {
		I = u
		J = v
		goto e
	}
	d = u
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
o:
	if U == 0 {
		goto F
	}
	bv = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[63])))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if Y == 0 {
		goto G
	}
	bx = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, c, X)
	a = m.M
	B = bx
H:
	if B != 0 {
		j = B
		goto c
	}
	d = 242
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x + 67599
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = x + 29060
	bs = m.G16
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, x+106516, b+16)
	a = m.M
	goto b
D:
	bk = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[63])))
	bl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if S == 0 {
		goto I
	}
	bm = m.T0[S].(func(*base.Module, int32, int32) int32)(m, c, R)
	a = m.M
	g = bm
J:
	if g != 0 {
		goto K
	}
	d = 241
	goto a
C:
	if c == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
i:
	if l2 != 0 {
		goto j
	}
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 67599
	bg = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bg
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, A+96628, b)
	a = m.M
	goto b
I:
	bn = m.Env.PyObject_GetAttr(m, c, R)
	a = m.M
	g = bn
	goto J
K:
	bo = m.G26
	if g == bo {
		goto p
	}
	bp = m.G14
	if g == bp {
		goto p
	}
	bq = m.G5
	if g != bq {
		goto L
	}
p:
	br = m.G26
	U = base.B2i32(g == br)
	goto n
L:
	T = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	if 0 <= T {
		U = T
		goto n
	}
	u = 241
	v = g
	goto f
F:
	Z = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[64])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[65])))
	bA = *(*int32)(unsafe.Add(a, uint32(C)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bz, C, bA)
	a = m.M
	if p == 0 {
		goto M
	}
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		e = p
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
	e = p
q:
	bE = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[66])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ae == 0 {
		goto N
	}
	bG = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, c, ad)
	a = m.M
	k = bG
O:
	if k == 0 {
		goto P
	}
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = m.G32
	if bI == bJ {
		goto Q
	}
	q = e
	aj = b + 76
	l = 0
	ak = -2147483647
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	h = Fn4495(m, q, aj, ak)
	a = m.M
	if l == 0 {
		goto g
	}
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto g
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = am
	if am != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto r
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if ao != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	ap = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	r = 243
	if h == 0 {
		d = r
		goto a
	}
	bK = m.G26
	if h == bK {
		goto t
	}
	bL = m.G14
	if h == bL {
		goto t
	}
	bM = m.G5
	if h != bM {
		goto S
	}
t:
	bN = m.G26
	av = base.B2i32(h == bN)
T:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		goto u
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	if av != 0 {
		goto k
	}
	ay = m.G1
	bO = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[64])))
	F = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[67])))
	bP = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bO, F, bP)
	a = m.M
	if s == 0 {
		goto U
	}
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < az {
		f = s
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = az + 1
	f = s
v:
	bT = m.G1
	aC = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[66])))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(bU)+72))
	if aD == 0 {
		goto V
	}
	bV = m.T0[aD].(func(*base.Module, int32, int32) int32)(m, c, aC)
	a = m.M
	n = bV
W:
	if n == 0 {
		goto E
	}
	bX = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bY = m.G32
	if bX == bY {
		goto X
	}
	aI = b + 76
	t = f
	o = 0
	aJ = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = o
	i = Fn4495(m, t, aI, aJ)
	a = m.M
	if o == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto w
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
w:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
x:
	if i == 0 {
		d = r
		goto a
	}
	bZ = m.G26
	if i == bZ {
		goto y
	}
	b0 = m.G14
	if i == b0 {
		goto y
	}
	b1 = m.G5
	if i != b1 {
		goto Z
	}
y:
	b2 = m.G26
	aX = base.B2i32(i == b2)
	goto l
G:
	by = m.Env.PyObject_GetAttr(m, c, X)
	a = m.M
	B = by
	goto H
M:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto z
	}
	bB = m.G20
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_GivenExceptionMatches(m, ab, bC)
	a = m.M
	if bD != 0 {
		goto aa
	}
	d = 243
	goto a
z:
	ac = Fn4500(m, C)
	a = m.M
	if ac != 0 {
		e = ac
		goto q
	}
	d = 243
	goto a
aa:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto z
N:
	bH = m.Env.PyObject_GetAttr(m, c, ad)
	a = m.M
	k = bH
	goto O
P:
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if as <= 1073741823 {
		goto ab
	}
	d = 243
	goto a
Q:
	D = *(*int32)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < af {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = af + 1
ac:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
ad:
	ah = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ah {
		goto A
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ai
	if ai != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
A:
	q = D
	aj = b + 72
	l = E
	ak = 2
	goto R
S:
	ar = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	if 0 <= ar {
		av = ar
		goto T
	}
	u = 243
	v = h
	goto f
ab:
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = at
	au = 243
	if at == 0 {
		I = au
		J = e
		goto e
	}
	d = au
	goto a
U:
	aA = m.Env.PyErr_Occurred(m)
	a = m.M
	if aA == 0 {
		goto ae
	}
	bQ = m.G20
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_GivenExceptionMatches(m, aA, bR)
	a = m.M
	if bS == 0 {
		d = r
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ae:
	aB = Fn4500(m, F)
	a = m.M
	if aB == 0 {
		d = r
		goto a
	}
	f = aB
	goto v
V:
	bW = m.Env.PyObject_GetAttr(m, c, aC)
	a = m.M
	n = bW
	goto W
X:
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aE {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aE + 1
af:
	aF = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aF {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aF + 1
ag:
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto B
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	aI = b + 72
	t = G
	o = H
	aJ = 2
	goto Y
Z:
	aQ = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aQ {
		aX = aQ
		goto l
	}
	u = 243
	v = i
	goto f
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, be, b, j, k, ab, J, ac, K, ad, L, ae, N, af, O, bf int32
	var bg, P, bh, bi, bj, bk, l, bl, bm, bn, Q, bo, bp, ag, ah, ai int32
	var R, S, bq, aj, ak, T, e, f, br, bs, bt, bu, al, am, n, g int32
	var o, bv, bw, bx, p, q, an, r, U, V, W, X, ao, by, ap, aq int32
	var s, bz, bA, ar, as, at, au, c, av, aw, ax, ay, az, aA, aB, bB int32
	var t, bC, bD, bE, bF, u, aC, aD, h, aE, aF, aG, aH, aI, aJ, d int32
	var v, aK, aL, w, aM, aN, x, aO, aP, y, aQ, aR, z, aS, aT, A int32
	var aU, aV, B, aW, aX, Y, aY, bG, bH, bI, bJ, bK, C, aZ, a0, D int32
	var a1, a2, E, a3, a4, F, a5, a6, G, a7, a8, H, a9, ba, I, bb int32
	var bc, bd, i int32
	var Z, bL, bM, bN, bO int64
	_, _, _, _, _ = bk, bn, bx, bz, bK
	aa = 0
	be = m.G0
	b = be - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = aa
	Z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	j = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bN
	bO = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bO
	if l3 == aa {
		goto u
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto u
	}
	ab = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto v
	case 2:
		goto w
	case 3:
		goto x
	case 4:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 4
	l = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l + 26875
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + 29060
	bl = m.G16
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, l+106516, b+16)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if D == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
f:
	E = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if E == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(b)+140))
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
	G = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if G == 0 {
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a7 {
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a8
	if a8 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if H == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
k:
	bd = m.G1
	Fn6255(m, bd+26839, 2595, bd+2714)
	a = m.M
	i = 0
d:
	m.G0 = b + 160
	return i
a:
	C = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if C == 0 {
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aZ {
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a0
	if a0 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto c
l:
	aY = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(Y)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aY + 26875
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bH
	bI = m.G16
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aY+96628, b+48)
	a = m.M
	goto a
E:
	p = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if p != 0 {
		goto F
	}
	Y = b + 116
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 4
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o + 26875
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = o + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o + 29060
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, o+106516, b+64)
	a = m.M
	goto a
G:
	g = e + 3
	goto b
H:
	g = e + 2
	goto b
I:
	g = e + 1
	goto b
m:
	n = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if n != 0 {
		goto E
	}
	Y = b + 112
	goto l
y:
	ag = 0
	ah = (ag - l2) & 3
	if ah == ag {
		T = l2
		goto J
	}
	ai = ah
	R = l2
	S = b + 128 + l2<<2
K:
	bq = *(*int32)(unsafe.Add(a, uint32(S)))
	if bq == 0 {
		g = R
		goto b
	}
	aj = R + 1
	ak = ai + -1
	if ak != 0 {
		ai = ak
		R = aj
		S = S + 4
		goto K
	}
	T = aj
J:
	if uint32(l2+-1) < 3 {
		goto m
	}
	e = T
	f = b + 128 + T<<2
L:
	br = *(*int32)(unsafe.Add(a, uint32(f)))
	if br == 0 {
		g = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if bs == 0 {
		goto I
	}
	bt = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if bt == 0 {
		goto H
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if bu == 0 {
		goto G
	}
	al = 4
	am = e + al
	if am != al {
		e = am
		f = f + 16
		goto L
	}
	goto m
B:
	Q = 0
	bo = m.G1
	bp = Fn6687(m, l3, ab, b+96, Q, b+128, l2, k, bo+26875, Q)
	a = m.M
	if bp < Q {
		goto a
	}
	goto y
u:
	if l2 != 4 {
		goto D
	}
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = P + 26875
	bh = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, P+96628, b)
	a = m.M
	goto a
v:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < af {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = af + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = N
	O = 0
	bf = m.G1
	bg = Fn6687(m, l3, ab, b+96, O, b+128, l2, k, bf+26875, O)
	a = m.M
	if bg < O {
		goto a
	}
	if 3 < uint32(l2) {
		goto m
	}
	goto y
w:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ae + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = L
	goto v
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = K
	goto w
C:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ac + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	goto x
F:
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if q == 0 {
		Y = b + 120
		goto l
	}
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[73])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+140))
	V = *(*int32)(unsafe.Add(a, uint32(b)+136))
	W = *(*int32)(unsafe.Add(a, uint32(b)+132))
	X = *(*int32)(unsafe.Add(a, uint32(b)+128))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[74])))
	if ao < 1 {
		goto z
	}
	by = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if by != 108 {
		goto z
	}
	ap = m.G1
	aq = ao + -1
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[74]))) = aq
	s = *(*int32)(unsafe.Add(a, uint32(ap+960100+aq<<2)+uint32(_consts[75])))
	base.MemoryFill(m, s, int32(0), int32(108))
	bz = m.Env.PyObject_Init(m, s, r)
	a = m.M
	m.Env.PyObject_GC_Track(m, s)
	a = m.M
	c = s
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = X
	av = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < av {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = av + 1
R:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = W
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aw {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aw + 1
S:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < ax {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
T:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = U
	ay = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ay {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ay + 1
U:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	az = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < az {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = az + 1
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aA + 1
W:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = q
	aB = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aB {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aB + 1
X:
	bB = m.G2
	t = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[76])))
	bD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[77])))
	bE = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[78])))
	bF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[79])))
	u = Fn6723(m, bB+3544, bC, c, bD, bE, bF)
	a = m.M
	if u == 0 {
		h = c
		goto n
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		d = u
		goto e
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD == 0 {
		aI = u
		aJ = c
		goto A
	}
	d = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if v == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
o:
	w = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if w == 0 {
		goto p
	}
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aM {
		goto p
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aN
	if aN != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if x == 0 {
		goto q
	}
	aO = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
q:
	y = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if y == 0 {
		goto r
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aQ {
		goto r
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aR
	if aR != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
r:
	z = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if z == 0 {
		goto s
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aS {
		goto s
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aT
	if aT != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	A = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if A == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aU {
		goto t
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aV
	if aV != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
t:
	B = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if B == 0 {
		i = d
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aW {
		i = d
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aX
	if aX != 0 {
		i = d
		goto d
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	i = d
	goto d
A:
	m.Env.X_Py_Dealloc(m, aJ)
	a = m.M
	d = aI
	goto e
n:
	aE = m.G1
	Fn6255(m, aE+26839, 2595, aE+2714)
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		d = 0
		goto e
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	aH = 0
	if aG != 0 {
		d = aH
		goto e
	}
	aI = aH
	aJ = h
	goto A
z:
	bA = *(*int32)(unsafe.Add(a, uint32(r)+152))
	ar = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, r, 0)
	a = m.M
	if ar != 0 {
		c = ar
		goto Q
	}
	as = m.G5
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < at {
		h = as
		goto n
	}
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(au))) = at + 1
	h = au
	goto n
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bw, c, d, bx, by, ae, bz, bA, bB, bC, af, L, bD, ag, bE int32
	var bF, g, ah, bG, bH, ai, aj, ak, al, D, bI, am, bJ, N, E, F int32
	var G, an, ao, ap, bK, bL, t, n, b, O, h, bM, bN, aq, bO, P int32
	var ar, Q, as, R, at, S, au, av, bP, bQ, bR, aw, ax, ay, az, bS int32
	var aA, p, H, aB, aC, aD, bT, T, bU, u, aE, aF, bV, bW, bX, aG int32
	var j, bY, bZ, U, V, aH, aI, aJ, aK, v, aL, aM, q, b0, aN, i int32
	var aO, aP, aQ, aR, b1, b2, b3, b4, aS, aT, aU, aV, w, I, b5, k int32
	var b6, b7, W, X, aW, aX, aY, aZ, a0, x, a1, r, Y, y, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, Z, ba, bb, J, bc, bd, b8, l, b9, ca int32
	var aa, ab, be, bf, bg, bh, s, z, bi, bj, ac, K, bk, bl, bm, bn int32
	var bo, bp, A, B, C, bq, br, e, f, bs, bt, o, cb, bu, cc, bv int32
	ad = 0
	bw = m.G0
	c = bw - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bv = ad
	}
F:
	m.G0 = c + 16
	return bv
m:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cc
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	bu = m.G1
	Fn6255(m, bu+44912, o, bu+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		o = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		o = e
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
g:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		e = B
		f = C
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		e = B
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	f = C
	goto a
c:
	O = c + 8
	h = t
e:
	if n != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM != bN {
		goto H
	}
	if aq <= h {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar < 1073741824 {
		R = P
		at = ar
		goto n
	}
	S = P
o:
	aA = S
	p = h + 1
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	if H == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if u == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	j = u
p:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = m.G32
	if bY == bZ {
		goto K
	}
	v = j
	aL = -2147483647
	aM = O
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = 0
	i = Fn6235(m, v, aM, aL, aN)
	a = m.M
	if q == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i != 0 {
		goto M
	}
	e = 7176
	f = b
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if l2 == ap {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bL
	n = bK
	b = ao
	goto c
D:
	by = m.G5
	if l2 == by {
		goto O
	}
	ae = 7166
	if l2 == 0 {
		o = ae
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+68209)
	a = m.M
	o = ae
	goto b
O:
	bC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[82])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ag == 0 {
		goto P
	}
	bE = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, L, af)
	a = m.M
	g = bE
Q:
	if g != 0 {
		goto R
	}
	o = 7175
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, L, af)
	a = m.M
	g = bF
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if ah == bG {
		goto S
	}
	bH = m.G13
	if ah != bH {
		goto T
	}
S:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai <= 1073741823 {
		goto U
	}
	t = 0
	n = 0
	b = g
	goto c
r:
	if 1073741823 < N {
		t = E
		n = F
		b = G
		goto c
	}
	an = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		t = E
		n = F
		b = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = E
	n = F
	b = G
	goto c
T:
	al = 7175
	D = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if D != 0 {
		goto V
	}
	A = g
	B = al
	C = 0
	goto g
U:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 0
	N = aj
	E = ak
	F = ak
	G = g
	goto r
V:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if am == 0 {
		A = g
		B = al
		C = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = bJ
	E = -1
	F = am
	G = D
	goto r
N:
	e = 7177
	f = ao
	goto a
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto d
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = az + 1
	goto d
G:
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if au != 0 {
		aA = au
		p = h
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn6292(m, av, bQ)
	a = m.M
	if bR != 0 {
		goto W
	}
	e = 7175
	f = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	S = R
	goto o
H:
	if aq <= h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		S = Q
		goto o
	}
	R = Q
	at = as
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto t
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aF, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	e = 7176
	f = b
	goto a
t:
	aG = Fn6258(m, T)
	a = m.M
	if aG != 0 {
		j = aG
		goto p
	}
	e = 7176
	f = b
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	v = U
	aL = 2
	aM = c + 4
	q = V
	goto L
M:
	b1 = m.G26
	if i == b1 {
		goto v
	}
	b2 = m.G14
	if i == b2 {
		goto v
	}
	b3 = m.G5
	if i != b3 {
		goto aa
	}
v:
	b4 = m.G26
	aT = base.B2i32(i == b4)
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == 0 {
		goto ac
	}
	if 1073741823 < I {
		k = w
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = b5
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	a0 = -2147483648
	x = k
	a1 = O
	r = 0
af:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	y = Fn6235(m, x, a1, a0, Y)
	a = m.M
	if r == Y {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	a6 = 7177
	if y == 0 {
		e = a6
		f = b
		goto a
	}
	a7 = Fn6701(m, l0, y, c+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if a7 == 1 {
		goto ag
	}
	if a7 != 0 {
		e = a6
		f = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = p
	goto e
aa:
	aS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ab
	}
	A = i
	B = 7176
	C = b
	goto g
ac:
	if 1073741823 < I {
		l = w
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G32
	if b9 == ca {
		goto ai
	}
	s = 0
	z = l
	bi = O
	bj = -2147483648
aj:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	K = Fn6235(m, z, bi, bj, ac)
	a = m.M
	if s == ac {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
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
	if K != 0 {
		goto ak
	}
	e = 7179
	f = b
	goto a
ae:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a0 = 1
	x = W
	a1 = c + 4
	r = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	s = ab
	z = aa
	bi = c + 4
	bj = 1
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		h = p
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = p
	goto e
}
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ad, bw, c, d, bx, by, ae, bz, bA, bB, bC, af, L, bD, ag, bE int32
	var bF, g, ah, bG, bH, ai, aj, ak, al, D, bI, am, bJ, N, E, F int32
	var G, an, ao, ap, bK, bL, t, n, b, O, h, bM, bN, aq, bO, P int32
	var ar, Q, as, R, at, S, au, av, bP, bQ, bR, aw, ax, ay, az, bS int32
	var aA, p, H, aB, aC, aD, bT, T, bU, u, aE, aF, bV, bW, bX, aG int32
	var j, bY, bZ, U, V, aH, aI, aJ, aK, v, aL, aM, q, b0, aN, i int32
	var aO, aP, aQ, aR, b1, b2, b3, b4, aS, aT, aU, aV, w, I, b5, k int32
	var b6, b7, W, X, aW, aX, aY, aZ, a0, x, a1, r, Y, y, a2, a3 int32
	var a4, a5, a6, a7, a8, a9, Z, ba, bb, J, bc, bd, b8, l, b9, ca int32
	var aa, ab, be, bf, bg, bh, s, z, bi, bj, ac, K, bk, bl, bm, bn int32
	var bo, bp, A, B, C, bq, br, e, f, bs, bt, o, cb, bu, cc, bv int32
	ad = 0
	bw = m.G0
	c = bw - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bx {
	case 0:
		goto D
	case 1:
		goto E
	default:
		bv = ad
	}
F:
	m.G0 = c + 16
	return bv
m:
	cc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bv = cc
	goto F
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6268(m, l0)
	a = m.M
	goto m
b:
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cb == 0 {
		goto d
	}
	Fn6696(m, 0)
	a = m.M
	bu = m.G1
	Fn6255(m, bu+47342, o, bu+2714)
	a = m.M
	goto d
a:
	if f == 0 {
		o = e
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < bs {
		o = e
		goto b
	}
	bt = bs + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bt
	if bt != 0 {
		o = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	o = e
	goto b
g:
	bq = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < bq {
		e = B
		f = C
		goto a
	}
	br = bq + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = br
	if br != 0 {
		e = B
		f = C
		goto a
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	e = B
	f = C
	goto a
c:
	O = c + 8
	h = t
e:
	if n != 0 {
		goto G
	}
	bM = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bN = m.G11
	aq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bM != bN {
		goto H
	}
	if aq <= h {
		goto f
	}
	bO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(bO+h<<2)))
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if ar < 1073741824 {
		R = P
		at = ar
		goto n
	}
	S = P
o:
	aA = S
	p = h + 1
I:
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aA
	if H == 0 {
		goto h
	}
	aB = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aB {
		goto h
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aC
	if aC != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
h:
	aD = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[80])))
	T = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[81])))
	bU = *(*int32)(unsafe.Add(a, uint32(T)+12))
	u = m.Env.X_PyDict_GetItem_KnownHash(m, bT, T, bU)
	a = m.M
	if u == 0 {
		goto J
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		j = u
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = aE + 1
	j = u
p:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bZ = m.G32
	if bY == bZ {
		goto K
	}
	v = j
	aL = -2147483647
	aM = O
	q = 0
L:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b0
	aN = 0
	i = Fn6235(m, v, aM, aL, aN)
	a = m.M
	if q == aN {
		goto i
	}
	aO = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aO {
		goto i
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aP
	if aP != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
i:
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto q
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	if i != 0 {
		goto M
	}
	e = 7192
	f = b
	goto a
E:
	ao = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ap
	if l2 == ap {
		goto N
	}
	bK = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	t = bL
	n = bK
	b = ao
	goto c
D:
	by = m.G5
	if l2 == by {
		goto O
	}
	ae = 7182
	if l2 == 0 {
		o = ae
		goto b
	}
	bz = m.G1
	bA = m.G16
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	m.Env.PyErr_SetString(m, bB, bz+68209)
	a = m.M
	o = ae
	goto b
O:
	bC = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[83])))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bD = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bD)+72))
	if ag == 0 {
		goto P
	}
	bE = m.T0[ag].(func(*base.Module, int32, int32) int32)(m, L, af)
	a = m.M
	g = bE
Q:
	if g != 0 {
		goto R
	}
	o = 7191
	goto b
P:
	bF = m.Env.PyObject_GetAttr(m, L, af)
	a = m.M
	g = bF
	goto Q
R:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bG = m.G11
	if ah == bG {
		goto S
	}
	bH = m.G13
	if ah != bH {
		goto T
	}
S:
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if ai <= 1073741823 {
		goto U
	}
	t = 0
	n = 0
	b = g
	goto c
r:
	if 1073741823 < N {
		t = E
		n = F
		b = G
		goto c
	}
	an = N + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an != 0 {
		t = E
		n = F
		b = G
		goto c
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = E
	n = F
	b = G
	goto c
T:
	al = 7191
	D = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if D != 0 {
		goto V
	}
	A = g
	B = al
	C = 0
	goto g
U:
	aj = ai + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	ak = 0
	N = aj
	E = ak
	F = ak
	G = g
	goto r
V:
	bI = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bI)+112))
	if am == 0 {
		A = g
		B = al
		C = D
		goto g
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	N = bJ
	E = -1
	F = am
	G = D
	goto r
N:
	e = 7193
	f = ao
	goto a
f:
	aw = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		goto d
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = az + 1
	goto d
G:
	au = m.T0[n].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if au != 0 {
		aA = au
		p = h
		goto I
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto f
	}
	bP = m.G15
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = Fn6292(m, av, bQ)
	a = m.M
	if bR != 0 {
		goto W
	}
	e = 7191
	f = b
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	S = R
	goto o
H:
	if aq <= h {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+16+h<<2)))
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < as {
		S = Q
		goto o
	}
	R = Q
	at = as
	goto n
W:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
J:
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto t
	}
	bV = m.G20
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_GivenExceptionMatches(m, aF, bW)
	a = m.M
	if bX != 0 {
		goto X
	}
	e = 7192
	f = b
	goto a
t:
	aG = Fn6258(m, T)
	a = m.M
	if aG != 0 {
		j = aG
		goto p
	}
	e = 7192
	f = b
	goto a
X:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto t
K:
	U = *(*int32)(unsafe.Add(a, uint32(j)+8))
	V = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aH = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aH {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aH + 1
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aI {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aI + 1
Z:
	aJ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aJ {
		goto u
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aK
	if aK != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
u:
	v = U
	aL = 2
	aM = c + 4
	q = V
	goto L
M:
	b1 = m.G26
	if i == b1 {
		goto v
	}
	b2 = m.G14
	if i == b2 {
		goto v
	}
	b3 = m.G5
	if i != b3 {
		goto aa
	}
v:
	b4 = m.G26
	aT = base.B2i32(i == b4)
ab:
	aU = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	if aT == 0 {
		goto ac
	}
	if 1073741823 < I {
		k = w
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	k = b5
ad:
	b6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	b7 = m.G32
	if b6 == b7 {
		goto ae
	}
	a0 = -2147483648
	x = k
	a1 = O
	r = 0
af:
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	y = Fn6235(m, x, a1, a0, Y)
	a = m.M
	if r == Y {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto x
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
x:
	a6 = 7193
	if y == 0 {
		e = a6
		f = b
		goto a
	}
	a7 = Fn6701(m, l0, y, c+12)
	a = m.M
	a8 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a8 {
		goto y
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a9
	if a9 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
y:
	if a7 == 1 {
		goto ag
	}
	if a7 != 0 {
		e = a6
		f = b
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ba {
		goto z
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bb
	if bb != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
z:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = p
	goto e
aa:
	aS = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= aS {
		aT = aS
		goto ab
	}
	A = i
	B = 7192
	C = b
	goto g
ac:
	if 1073741823 < I {
		l = w
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = b8
ah:
	b9 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ca = m.G32
	if b9 == ca {
		goto ai
	}
	s = 0
	z = l
	bi = O
	bj = -2147483648
aj:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	K = Fn6235(m, z, bi, bj, ac)
	a = m.M
	if s == ac {
		goto k
	}
	bk = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < bk {
		goto k
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = bl
	if bl != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
k:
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
	if K != 0 {
		goto ak
	}
	e = 7195
	f = b
	goto a
ae:
	W = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aW {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aW + 1
al:
	aX = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aX {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aX + 1
am:
	aY = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aY {
		goto B
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aZ
	if aZ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
B:
	a0 = 1
	x = W
	a1 = c + 4
	r = X
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = p
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if J == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bc {
		goto l
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bd
	if bd != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto m
ai:
	aa = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(l)+12))
	be = *(*int32)(unsafe.Add(a, uint32(ab)))
	if 1073741823 < be {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ab))) = be + 1
an:
	bf = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < bf {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = bf + 1
ao:
	bg = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bg {
		goto C
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bh
	if bh != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
C:
	s = ab
	z = aa
	bi = c + 4
	bj = 1
	goto aj
ak:
	bo = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bo {
		h = p
		goto e
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bp
	if bp != 0 {
		h = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = p
	goto e
}
func Fn7417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, a1, b, n, B, C, G, a2, a3, H, a4, I, a5, J, g, K int32
	var a6, o, L, d, N, a7, O, a8, P, h, Q, a9, R, ba, S, i int32
	var bb, j, k, D, bc, bd, be, bf, p, bg, bh, bi, q, bj, bk, bl int32
	var bm, T, c, bn, U, bo, bp, V, W, bq, X, br, Y, bs, bt, Z int32
	var bu, aa, bv, ab, bw, bx, ac, ad, ae, by, bz, f, af, ag, r, bA int32
	var ah, bB, ai, bC, bD, aj, s, ak, bE, al, bF, am, bG, bH, an, bI int32
	var ao, bJ, ap, bK, bL, aq, ar, as, at, au, e, av, l, aw, ax, ay int32
	var az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, bM, bN, bO int32
	var bP, bQ, t, aM, aN, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU int32
	var aV, y, aW, aX, z, aY, aZ, a0, A int32
	var E, bR, bS, bT, bU int64
	_, _, _, _ = bf, bi, bl, bQ
	F = 0
	a1 = m.G0
	b = a1 - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = F
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	n = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[84])))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[85])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bS
	bT = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bU
	if l3 == F {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 107136
	bg = m.G16
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, p+106516, b+16)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+132))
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
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if v == 0 {
		goto e
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto e
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if w == 0 {
		goto f
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto f
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if x == 0 {
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if y == 0 {
		goto h
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto h
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if z == 0 {
		goto i
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		goto i
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	a0 = m.G1
	Fn7312(m, a0+85335, 59, a0+3488)
	a = m.M
	A = 0
j:
	m.G0 = b + 160
	return A
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if t == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto c
m:
	aL = m.G1
	bM = *(*int32)(unsafe.Add(a, uint32(aK)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aL + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bN
	bO = m.G16
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	bQ = m.Env.PyErr_Format(m, bP, aL+96628, b+80)
	a = m.M
	goto b
y:
	bm = m.G1
	T = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[89])))
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if U == 0 {
		goto z
	}
	bo = m.T0[U].(func(*base.Module, int32, int32, int32) int32)(m, c, T, g)
	a = m.M
	V = bo
A:
	W = 0
	if W <= V {
		goto B
	}
	e = 154
a:
	av = m.G1
	Fn7312(m, av+85335, e, av+3488)
	a = m.M
	l = W
n:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		goto o
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto p
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto q
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
q:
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
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto s
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aG {
		goto t
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aH
	if aH != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	aI = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aI {
		A = l
		goto j
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aJ
	if aJ != 0 {
		A = l
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = l
	goto j
C:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = q + 86993
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = q + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + 107136
	bj = m.G16
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, q+106516, b+48)
	a = m.M
	goto b
k:
	if l2 != 1 {
		goto x
	}
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 86993
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, D+96628, b)
	a = m.M
	goto b
l:
	a2 = m.G1
	a3 = Fn7418(m, l3, l1+l2<<2, b+96, b+128, l2, B, a2+86993)
	a = m.M
	if a3 < 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if H != 0 {
		g = H
		goto D
	}
	a4 = m.G5
	I = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < I {
		goto E
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = I + 1
E:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = J
	g = J
D:
	K = *(*int32)(unsafe.Add(a, uint32(b)+144))
	if K != 0 {
		d = K
		goto F
	}
	a6 = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[90])))
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = L + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = o
	d = o
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if N != 0 {
		h = N
		goto H
	}
	a7 = m.G5
	O = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < O {
		goto I
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = O + 1
I:
	P = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = P
	h = P
H:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Q != 0 {
		i = Q
		goto J
	}
	a9 = m.G5
	R = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < R {
		goto K
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = R + 1
K:
	S = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = S
	i = S
J:
	if l2 != 0 {
		goto L
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if bb == 0 {
		goto C
	}
L:
	j = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if j != 0 {
		goto M
	}
	aK = b + 96 | 4
	goto m
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < G {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = G + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = C
	goto l
M:
	k = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if k != 0 {
		goto y
	}
	aK = b + 96 | 8
	goto m
z:
	bp = m.Env.PyObject_SetAttr(m, c, T, g)
	a = m.M
	V = bp
	goto A
B:
	bq = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[88])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if Y == 0 {
		goto O
	}
	bs = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, c, X, j)
	a = m.M
	Z = bs
P:
	if 0 <= Z {
		goto Q
	}
	e = 155
	goto a
O:
	bt = m.Env.PyObject_SetAttr(m, c, X, j)
	a = m.M
	Z = bt
	goto P
Q:
	bu = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[91])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ab == 0 {
		goto R
	}
	bw = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, c, aa, k)
	a = m.M
	ac = bw
S:
	if 0 <= ac {
		goto T
	}
	e = 156
	goto a
R:
	bx = m.Env.PyObject_SetAttr(m, c, aa, k)
	a = m.M
	ac = bx
	goto S
T:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ad + 1
U:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ae
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	f = m.Env.PyObject_VectorcallMethod(m, bz, b+96, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto u
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	r = 157
	if f == 0 {
		e = r
		goto a
	}
	bA = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[93])))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bB)+76))
	if ai == 0 {
		goto V
	}
	bC = m.T0[ai].(func(*base.Module, int32, int32, int32) int32)(m, c, ah, f)
	a = m.M
	aj = bC
W:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if aj < 0 {
		goto X
	}
	if 1073741823 < s {
		goto v
	}
	ak = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	bE = m.G1
	al = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[94])))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+4))
	am = *(*int32)(unsafe.Add(a, uint32(bF)+76))
	if am == 0 {
		goto Y
	}
	bG = m.T0[am].(func(*base.Module, int32, int32, int32) int32)(m, c, al, h)
	a = m.M
	an = bG
Z:
	if 0 <= an {
		goto aa
	}
	e = 158
	goto a
V:
	bD = m.Env.PyObject_SetAttr(m, c, ah, f)
	a = m.M
	aj = bD
	goto W
X:
	if 1073741823 < s {
		e = r
		goto a
	}
	au = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	if au != 0 {
		e = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = r
	goto a
Y:
	bH = m.Env.PyObject_SetAttr(m, c, al, h)
	a = m.M
	an = bH
	goto Z
aa:
	bI = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[95])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bJ)+76))
	if ap == 0 {
		goto ab
	}
	bK = m.T0[ap].(func(*base.Module, int32, int32, int32) int32)(m, c, ao, i)
	a = m.M
	aq = bK
ac:
	if 0 <= aq {
		goto ad
	}
	e = 159
	goto a
ab:
	bL = m.Env.PyObject_SetAttr(m, c, ao, i)
	a = m.M
	aq = bL
	goto ac
ad:
	ar = m.G5
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	if 1073741823 < as {
		l = ar
		goto n
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = as + 1
	l = at
	goto n
}
func Fn9067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var i, j, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, k int32
	var bz, bA, P, Q, aq, ar, as, at, l, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, bL, q, S, bM, aG, T, aH, aI, aJ, aK, r, aL, U int32
	var V, W, bN, bO, X, aM, aN, aO, aP, aQ, bP, bQ, s, aR, aS, bR int32
	var bS, n, aT, aU, aV, aW, e, aX, aY, aZ, h, y, a0, a1, z, a2 int32
	var a3, t, A, bT, bU, bV, B, a4, a5, C, a6, a7, a8, u int32
	var bW int64
	var o float64
	_, _, _ = bf, bp, bV
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 82188
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29060
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+106516, b+16)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn8862(m, a8+82165, 212, a8+1770)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 82188
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29060
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+106516, b+48)
	a = m.M
	goto d
D:
	t = i + 2
	goto c
E:
	t = i + 3
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 46104
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67619, b)
	a = m.M
a:
	aZ = m.G1
	Fn8862(m, aZ+82165, 213, aZ+1770)
	a = m.M
	h = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = h
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = h
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = h
	goto f
t:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		t = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto J
	}
	t = i + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn9023(m, l3, Z, b+80, I, b+72, l2, v, bg+82188, I)
	a = m.M
	if bh < I {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn9023(m, l3, Z, b+80, F, b+72, l2, v, bb+82188, F)
	a = m.M
	if bc < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
J:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	ai = i + 4
	if ai != 2 {
		i = ai
		j = j + 16
		goto I
	}
	goto g
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto u
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	k = bx
S:
	if k == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	l = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = Fn8850(m, p, au, av)
	a = m.M
	if l == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if c == 0 {
		goto a
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	bC = m.G5
	if g == bC {
		goto h
	}
	bD = m.G14
	if c == g {
		e = bD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G25
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G26
	if base.F64_lt(o, base.F64_convert_i32_s(bF*(1-R&3))) == 0 {
		goto i
	}
	e = bG
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		h = e
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		h = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto l
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
h:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(0))
	a = m.M
	if aU != 0 {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
o:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto b
j:
	bS = m.G14
	n = bS
	goto o
y:
	bR = m.G26
	if aS < 0 {
		n = bR
		goto o
	}
	goto j
p:
	if s == 0 {
		goto j
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bP - bQ
	goto p
u:
	if d == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	k = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	l = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bL = m.G27
	if aE != bL {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	if r == 0 {
		goto j
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bN - bO
	if uint32(V) < 2 {
		s = X
		goto p
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto p
i:
	bK = m.G14
	e = bK
	goto b
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_lt(o, float64(0)) == 0 {
		goto i
	}
	e = bH
	goto b
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aF) {
		goto i
	}
	bI = m.G26
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		e = bI
		goto b
	}
	goto h
ag:
	bJ = m.G26
	if aF == 0 {
		e = bJ
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto h
	}
	goto i
ac:
	bM = m.G26
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		n = bM
		goto o
	}
	if uint32(T) < uint32(aH) {
		goto j
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var i, j, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, k int32
	var bz, bA, P, Q, aq, ar, as, at, l, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, q, S, aG, T, aH, bL, aI, aJ, aK, r, aL, U, V int32
	var W, bM, bN, X, aM, aN, aO, aP, aQ, bO, bP, s, aR, aS, bQ, bR int32
	var n, aT, aU, aV, aW, aX, bS, e, aY, aZ, h, y, a0, a1, z, a2 int32
	var a3, t, A, bT, bU, bV, B, a4, a5, C, a6, a7, a8, u int32
	var bW int64
	var o float64
	_, _, _ = bf, bp, bV
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bW = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bW
	if l3 == 0 {
		goto r
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
		goto r
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto s
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 87104
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29060
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+106516, b+16)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn8862(m, a8+87081, 214, a8+1770)
	a = m.M
	u = 0
f:
	m.G0 = b + 96
	return u
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto e
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto e
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 87104
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29060
	bT = m.G16
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = m.Env.PyErr_Format(m, bU, A+106516, b+48)
	a = m.M
	goto d
D:
	t = i + 2
	goto c
E:
	t = i + 3
	goto c
g:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 46104
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67619, b)
	a = m.M
b:
	aX = m.G1
	Fn8862(m, aX+87081, 215, aX+1770)
	a = m.M
	h = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = h
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = h
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = h
	goto f
t:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = L
	j = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(j)))
	if bj == 0 {
		t = i
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bk != 0 {
		goto J
	}
	t = i + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn9023(m, l3, Z, b+80, I, b+72, l2, v, bg+87104, I)
	a = m.M
	if bh < I {
		goto d
	}
	goto t
r:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto g
s:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn9023(m, l3, Z, b+80, F, b+72, l2, v, bb+87104, F)
	a = m.M
	if bc < F {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto s
J:
	bl = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bm == 0 {
		goto E
	}
	ai = i + 4
	if ai != 2 {
		i = ai
		j = j + 16
		goto I
	}
	goto g
a:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		h = e
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		h = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = e
	goto l
h:
	bS = m.G14
	e = bS
	goto a
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto u
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	k = bx
S:
	if k == 0 {
		goto u
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	l = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l
	c = Fn8850(m, p, au, av)
	a = m.M
	if l == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	aA = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aA {
		goto w
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aB
	if aB != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if c == 0 {
		goto b
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	bC = m.G5
	if g == bC {
		goto i
	}
	bD = m.G14
	if c == g {
		e = bD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G25
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G26
	if base.F64_gt(o, base.F64_convert_i32_s(bF*(1-R&3))) != 0 {
		e = bG
		goto a
	}
	goto h
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
i:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(4))
	a = m.M
	if aU != 0 {
		e = aU
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
o:
	aT = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aT {
		e = n
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aT + 1
	e = n
	goto a
j:
	bR = m.G14
	n = bR
	goto o
y:
	bQ = m.G26
	if 0 < aS {
		n = bQ
		goto o
	}
	goto j
p:
	if s == 0 {
		goto j
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bO - bP
	goto p
u:
	if d == 0 {
		goto q
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto q
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if f == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	k = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	l = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bK = m.G27
	if aE != bK {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	if r == 0 {
		goto j
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(U)))
	bN = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bM - bN
	if uint32(V) < 2 {
		s = X
		goto p
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto p
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_gt(o, float64(0)) == 0 {
		goto h
	}
	e = bH
	goto a
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	bI = m.G26
	if 1 < uint32(aF) {
		e = bI
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto h
	}
	goto i
ag:
	if aF == 0 {
		goto h
	}
	bJ = m.G26
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	e = bJ
	goto a
ac:
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		goto j
	}
	bL = m.G26
	if uint32(T) < uint32(aH) {
		n = bL
		goto o
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn9070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var j, k, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, l int32
	var bz, bA, P, Q, aq, ar, as, at, n, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, bL, q, S, bM, aG, T, aH, aI, aJ, aK, r, bN, aL int32
	var U, V, W, bO, bP, X, aM, aN, aO, aP, aQ, bQ, bR, s, bS, aR int32
	var aS, bT, bU, h, aT, aU, aV, aW, e, aX, aY, aZ, i, y, a0, a1 int32
	var z, a2, a3, t, A, bV, bW, bX, B, a4, a5, C, a6, a7, a8, u int32
	var bY int64
	var o float64
	_, _, _ = bf, bp, bX
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 95525
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29060
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+106516, b+16)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn8862(m, a8+95502, 218, a8+1770)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 95525
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29060
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+106516, b+48)
	a = m.M
	goto e
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 46104
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67619, b)
	a = m.M
a:
	aZ = m.G1
	Fn8862(m, aZ+95502, 219, aZ+1770)
	a = m.M
	i = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = i
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = i
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto g
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = L
	k = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto J
	}
	t = j + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn9023(m, l3, Z, b+80, I, b+72, l2, v, bg+95525, I)
	a = m.M
	if bh < I {
		goto e
	}
	goto s
q:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn9023(m, l3, Z, b+80, F, b+72, l2, v, bb+95525, F)
	a = m.M
	if bc < F {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto r
J:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto I
	}
	goto h
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto t
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	l = bx
S:
	if l == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	n = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	c = Fn8850(m, p, au, av)
	a = m.M
	if n == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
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
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	bC = m.G5
	if g == bC {
		goto i
	}
	bD = m.G26
	if c == g {
		e = bD
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G25
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G26
	if base.F64_le(o, base.F64_convert_i32_s(bF*(1-R&3))) == 0 {
		goto j
	}
	e = bG
b:
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aX {
		i = e
		goto l
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	if aY != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto l
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
i:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(1))
	a = m.M
	if aU != 0 {
		e = aU
		goto b
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
	e = h
	goto b
x:
	bU = m.G14
	h = bU
	goto d
y:
	bT = m.G26
	if aS < 1 {
		h = bT
		goto d
	}
	goto x
o:
	bS = m.G26
	if s == 0 {
		h = bS
		goto d
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bR = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bQ - bR
	goto o
t:
	if d == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if f == 0 {
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	l = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	n = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bL = m.G27
	if aE != bL {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	bN = m.G26
	if r == 0 {
		h = bN
		goto d
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bO = *(*int32)(unsafe.Add(a, uint32(U)))
	bP = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bO - bP
	if uint32(V) < 2 {
		s = X
		goto o
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto o
j:
	bK = m.G14
	e = bK
	goto b
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_le(o, float64(0)) == 0 {
		goto j
	}
	e = bH
	goto b
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	if 1 < uint32(aF) {
		goto j
	}
	bI = m.G26
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		e = bI
		goto b
	}
	goto i
ag:
	bJ = m.G26
	if aF == 0 {
		e = bJ
		goto b
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto i
	}
	goto j
ac:
	bM = m.G26
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		h = bM
		goto d
	}
	if uint32(T) < uint32(aH) {
		goto x
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn9071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, Y, ba, v, Z, D, aa, E, ab, F, bb, bc, G, ac, H int32
	var ad, w, bd, be, bf, I, bg, bh, ae, J, K, af, bi, ag, ah, L int32
	var j, k, bj, bk, bl, bm, ai, aj, x, ak, bn, bo, bp, N, al, bq int32
	var d, O, br, am, bs, an, bt, bu, f, bv, ao, bw, ap, bx, by, l int32
	var bz, bA, P, Q, aq, ar, as, at, n, au, p, av, c, aw, ax, ay int32
	var az, aA, aB, aC, aD, bB, g, bC, bD, aE, bE, R, bF, bG, bH, aF int32
	var bI, bJ, bK, q, S, aG, T, aH, bL, aI, aJ, aK, r, bM, aL, U int32
	var V, W, bN, bO, X, aM, aN, aO, aP, aQ, bP, bQ, s, bR, aR, aS int32
	var bS, bT, h, aT, aU, aV, aW, aX, bU, e, aY, aZ, i, y, a0, a1 int32
	var z, a2, a3, t, A, bV, bW, bX, B, a4, a5, C, a6, a7, a8, u int32
	var bY int64
	var o float64
	_, _, _ = bf, bp, bX
	a9 = m.G0
	b = a9 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	Y = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ba
	bY = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bY
	if l3 == 0 {
		goto q
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto e
	}
	if v == 0 {
		goto q
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto r
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = w + 95593
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = w + 29060
	bd = m.G16
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, w+106516, b+16)
	a = m.M
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if C == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
k:
	a8 = m.G1
	Fn8862(m, a8+95570, 220, a8+1770)
	a = m.M
	u = 0
g:
	m.G0 = b + 96
	return u
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if B == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto f
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b+64))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = A + 95593
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = A + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = A + 29060
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, A+106516, b+48)
	a = m.M
	goto e
D:
	t = j + 2
	goto c
E:
	t = j + 3
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if x != 0 {
		goto F
	}
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak + 46104
	bn = m.G17
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, ak+67619, b)
	a = m.M
b:
	aX = m.G1
	Fn8862(m, aX+95570, 221, aX+1770)
	a = m.M
	i = 0
l:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto m
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a0 {
		goto m
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a1
	if a1 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		u = i
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		u = i
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		u = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	u = i
	goto g
s:
	ae = (2 - l2) & 3
	if ae == 0 {
		L = l2
		goto G
	}
	J = l2
	K = b + 72 + l2<<2
	af = ae
H:
	bi = *(*int32)(unsafe.Add(a, uint32(K)))
	if bi == 0 {
		t = J
		goto c
	}
	ag = J + 1
	ah = af + -1
	if ah != 0 {
		J = ag
		K = K + 4
		af = ah
		goto H
	}
	L = ag
G:
	if uint32(l2+1) < 3 {
		goto h
	}
	j = L
	k = b + 72 + L<<2
I:
	bj = *(*int32)(unsafe.Add(a, uint32(k)))
	if bj == 0 {
		t = j
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bk != 0 {
		goto J
	}
	t = j + 1
	goto c
A:
	I = 0
	bg = m.G1
	bh = Fn9023(m, l3, Z, b+80, I, b+72, l2, v, bg+95593, I)
	a = m.M
	if bh < I {
		goto e
	}
	goto s
q:
	if l2 != 2 {
		goto C
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ad {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ad + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = H
	goto h
r:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	F = 0
	bb = m.G1
	bc = Fn9023(m, l3, Z, b+80, F, b+72, l2, v, bb+95593, F)
	a = m.M
	if bc < F {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto s
B:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto r
J:
	bl = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bl == 0 {
		goto D
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bm == 0 {
		goto E
	}
	ai = j + 4
	if ai != 2 {
		j = ai
		k = k + 16
		goto I
	}
	goto h
a:
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		i = e
		goto l
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aZ
	if aZ != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto l
i:
	bU = m.G14
	e = bU
	goto a
F:
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	al = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < al {
		d = x
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = al + 1
	bq = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	d = bq
O:
	O = *(*int32)(unsafe.Add(a, uint32(b)+76))
	br = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(N)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	if an == 0 {
		goto P
	}
	bt = m.T0[an].(func(*base.Module, int32, int32) int32)(m, N, am)
	a = m.M
	f = bt
Q:
	if f == 0 {
		goto t
	}
	bv = m.G1
	ao = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
	bw = *(*int32)(unsafe.Add(a, uint32(O)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+72))
	if ap == 0 {
		goto R
	}
	bx = m.T0[ap].(func(*base.Module, int32, int32) int32)(m, O, ao)
	a = m.M
	l = bx
S:
	if l == 0 {
		goto t
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G32
	if bz == bA {
		goto T
	}
	n = 0
	au = b + 84
	p = d
	av = -2147483646
U:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	c = Fn8850(m, p, au, av)
	a = m.M
	if n == 0 {
		goto n
	}
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
n:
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
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto v
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto w
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
w:
	if c == 0 {
		goto b
	}
	bB = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[99])))
	bC = m.G5
	if g == bC {
		goto j
	}
	bD = m.G26
	if c == g {
		e = bD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = m.G25
	if aE != bE {
		goto V
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 15 < uint32(R) {
		goto W
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bG = m.G26
	if base.F64_ge(o, base.F64_convert_i32_s(bF*(1-R&3))) != 0 {
		e = bG
		goto a
	}
	goto i
P:
	bu = m.Env.PyObject_GetAttr(m, N, am)
	a = m.M
	f = bu
	goto Q
j:
	aU = m.Env.PyObject_RichCompare(m, c, g, int32(5))
	a = m.M
	if aU != 0 {
		e = aU
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto b
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
d:
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aT + 1
	e = h
	goto a
x:
	bT = m.G14
	h = bT
	goto d
y:
	bS = m.G26
	if -1 < aS {
		h = bS
		goto d
	}
	goto x
o:
	bR = m.G26
	if s == 0 {
		h = bR
		goto d
	}
	if q&2 != 0 {
		goto X
	}
	aR = s
Y:
	aS = aR
	goto y
Z:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	s = bP - bQ
	goto o
t:
	if d == 0 {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto p
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if f == 0 {
		goto b
	}
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto b
R:
	by = m.Env.PyObject_GetAttr(m, O, ao)
	a = m.M
	l = by
	goto S
T:
	P = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aq {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aq + 1
aa:
	ar = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ar {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ar + 1
ab:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto z
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	if at != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	n = Q
	au = b + 80
	p = P
	av = 3
	goto U
V:
	bK = m.G27
	if aE != bK {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if q != S {
		goto ac
	}
	r = int32(uint32(q) >> 3)
ad:
	bM = m.G26
	if r == 0 {
		h = bM
		goto d
	}
	if r == 1 {
		goto Z
	}
	aL = r<<2 + 8
	U = c + aL
	V = r
	W = g + aL
ae:
	bN = *(*int32)(unsafe.Add(a, uint32(U)))
	bO = *(*int32)(unsafe.Add(a, uint32(W)))
	X = bN - bO
	if uint32(V) < 2 {
		s = X
		goto o
	}
	aM = -4
	if X == 0 {
		U = U + aM
		V = V + -1
		W = W + aM
		goto ae
	}
	s = X
	goto o
W:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto af
	}
	bH = m.G26
	if base.F64_ge(o, float64(0)) == 0 {
		goto i
	}
	e = bH
	goto a
af:
	aF = R & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto ag
	}
	bI = m.G26
	if 1 < uint32(aF) {
		e = bI
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto i
	}
	goto j
ag:
	if aF == 0 {
		goto i
	}
	bJ = m.G26
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto j
	}
	e = bJ
	goto a
ac:
	aG = 3
	T = q & aG
	aH = S & aG
	if uint32(aH) < uint32(T) {
		goto x
	}
	bL = m.G26
	if uint32(T) < uint32(aH) {
		h = bL
		goto d
	}
	aI = 3
	aJ = int32(uint32(q) >> (uint(aI) % 32))
	aK = (aJ - int32(uint32(S)>>(uint(aI)%32))) * (1 - T)
	if aK != 0 {
		aS = aK
		goto y
	}
	r = aJ
	goto ad
X:
	aR = 0 - s
	goto Y
}
func Fn9168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ad, bk, b, ae, u, af, L, ag, N, ah, O, ai, P, bl, bm, Q int32
	var aj, R, ak, S, al, v, bn, bo, bp, T, bq, br, am, an, U, V int32
	var bs, W, X, j, k, bt, bu, bv, bw, ao, bx, ap, w, d, by, aq int32
	var bz, bA, l, ar, as, bB, bC, x, at, au, bD, bE, av, aw, bF, bG int32
	var f, ax, ay, y, az, bH, aA, bI, aB, bJ, bK, g, bL, aC, z, bM int32
	var bN, bO, aD, e, aE, aF, bP, aG, A, bQ, bR, bS, aH, h, Y, bT int32
	var bU, bV, aI, bW, bX, aJ, aK, aL, aM, aN, n, o, B, C, aO, aP int32
	var p, q, aQ, aR, aS, aT, aU, aV, bY, bZ, r, aW, aX, aY, Z, aZ int32
	var a0, a1, b0, a2, b1, b2, a3, a4, aa, ab, c, a5, ac, a6, D, E int32
	var a7, a8, i, F, a9, ba, G, bb, bc, s, H, b3, b4, b5, I, bd int32
	var be, J, bf, bg, K, bh, bi, bj, t int32
	var b6, b7 int64
	_, _ = bp, b5
	ad = 0
	bk = m.G0
	b = bk - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	ae = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b6
	b7 = *(*int64)(unsafe.Add(a, uint32(ae)+uint32(_consts[101])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = b7
	if l3 == ad {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if u < 0 {
		goto c
	}
	if u == 0 {
		goto l
	}
	af = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 95434
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 29060
	bn = m.G16
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, v+106516, b)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if J == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < bf {
		goto g
	}
	bg = bf + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = bg
	if bg != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if K == 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bh {
		goto h
	}
	bi = bh + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bi
	if bi != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
h:
	bj = m.G1
	Fn8862(m, bj+95408, 1144, bj+1770)
	a = m.M
	t = 0
e:
	m.G0 = b + 112
	return t
c:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if I == 0 {
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < bd {
		goto d
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = be
	if be != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H + 95434
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H + 29060
	b3 = m.G16
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	b5 = m.Env.PyErr_Format(m, b4, H+106516, b+32)
	a = m.M
	goto c
D:
	s = k + 2
	goto b
E:
	s = k + 3
	goto b
F:
	s = l2 + V
	goto b
f:
	bx = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[102])))
	w = *(*int32)(unsafe.Add(a, uint32(b)+64))
	d = *(*int32)(unsafe.Add(a, uint32(b)+56))
	by = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aq == 0 {
		goto G
	}
	bz = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, d, ap)
	a = m.M
	l = bz
H:
	if l != 0 {
		goto I
	}
	c = 1145
a:
	a5 = m.G1
	Fn8862(m, a5+95408, c, a5+1770)
	a = m.M
	ac = 0
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if a6 == ac {
		i = ac
		goto i
	}
	D = a6
	E = ac
J:
	a7 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a7 {
		i = E
		goto i
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a8
	if a8 != 0 {
		i = E
		goto i
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	i = E
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if F == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if G == 0 {
		t = i
		goto e
	}
	bb = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < bb {
		t = i
		goto e
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = bc
	if bc != 0 {
		t = i
		goto e
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	t = i
	goto e
o:
	am = 3
	an = l2 & am
	if an == am {
		X = l2
		goto K
	}
	U = b + 56 + l2<<2
	V = 0
L:
	bs = *(*int32)(unsafe.Add(a, uint32(U)))
	if bs == 0 {
		goto F
	}
	W = V + 1
	if an^W != 3 {
		U = U + 4
		V = W
		goto L
	}
	X = l2 + W
K:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 56 + X<<2
	k = X
M:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if bt == 0 {
		s = k
		goto b
	}
	bu = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bu != 0 {
		goto N
	}
	s = k + 1
	goto b
A:
	T = 0
	bq = m.G1
	br = Fn9023(m, l3, af, b+80, T, b+56, l2, u, bq+95434, T)
	a = m.M
	if br < T {
		goto c
	}
	goto o
l:
	if l2 != 3 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aj {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto f
m:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = O
	P = 0
	bl = m.G1
	bm = Fn9023(m, l3, af, b+80, P, b+56, l2, u, bl+95434, P)
	a = m.M
	if bm < P {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
n:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = N
	goto m
B:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = L
	goto n
N:
	bv = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bv == 0 {
		goto D
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bw == 0 {
		goto E
	}
	ao = k + 4
	if ao != 3 {
		j = j + 16
		k = ao
		goto M
	}
	goto f
G:
	bA = m.Env.PyObject_GetAttr(m, d, ap)
	a = m.M
	l = bA
	goto H
I:
	ar = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ar {
		goto p
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = as
	if as != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
p:
	bB = m.G5
	bC = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[102])))
	at = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if l != bB {
		goto U
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+76))
	if au == 0 {
		goto V
	}
	bD = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, d, x, w)
	a = m.M
	av = bD
W:
	if 0 <= av {
		goto q
	}
	c = 1146
	goto a
k:
	m.Env.X_Py_Dealloc(m, aa)
	a = m.M
	c = ab
	goto a
X:
	if 1073741823 < y {
		c = ax
		goto a
	}
	a3 = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a3
	a4 = 1147
	if a3 != 0 {
		c = a4
		goto a
	}
	aa = f
	ab = a4
	goto k
q:
	b0 = m.G5
	a2 = *(*int32)(unsafe.Add(a, uint32(b0)))
	if 1073741823 < a2 {
		goto Y
	}
	b1 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b1))) = a2 + 1
Y:
	b2 = m.G5
	D = d
	E = b2
	goto J
U:
	aw = *(*int32)(unsafe.Add(a, uint32(at)+72))
	if aw == 0 {
		goto Z
	}
	bF = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, d, x)
	a = m.M
	f = bF
aa:
	ax = 1147
	if f == 0 {
		c = ax
		goto a
	}
	ay = Fn9136(m, w, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if ay < 0 {
		goto X
	}
	if 1073741823 < y {
		goto r
	}
	az = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	if ay == 0 {
		goto q
	}
	bH = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[102])))
	bI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if aB == 0 {
		goto ab
	}
	bJ = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, d, aA)
	a = m.M
	g = bJ
ac:
	if g != 0 {
		goto ad
	}
	c = 1150
	goto a
V:
	bE = m.Env.PyObject_SetAttr(m, d, x, w)
	a = m.M
	av = bE
	goto W
Z:
	bG = m.Env.PyObject_GetAttr(m, d, x)
	a = m.M
	f = bG
	goto aa
ab:
	bK = m.Env.PyObject_GetAttr(m, d, aA)
	a = m.M
	g = bK
	goto ac
ad:
	bL = m.G1
	aC = 1150
	z = m.Env.PyObject_Repr(m, g)
	a = m.M
	if z != 0 {
		goto ae
	}
	o = g
	B = 0
	C = aC
s:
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
	if B == 0 {
		c = C
		goto a
	}
	p = B
	q = C
u:
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		c = q
		goto a
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR == 0 {
		aa = p
		ab = q
		goto k
	}
	c = q
	goto a
af:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
v:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto w
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	bY = m.G16
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	r = Fn8850(m, bZ, b+76, -2147483647)
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aW {
		goto x
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aX
	if aX != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
x:
	aY = 1148
	if r == 0 {
		c = aY
		goto a
	}
	Z = 0
	Fn8895(m, r, Z, Z, Z)
	a = m.M
	aZ = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aZ {
		c = aY
		goto a
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a0
	a1 = 1148
	if a0 == 0 {
		aa = r
		ab = a1
		goto k
	}
	c = a1
	goto a
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[103])))
	bN = *(*int32)(unsafe.Add(a, uint32(z)+4))
	bO = m.G33
	if bN == bO {
		e = z
		goto y
	}
	aD = Fn9085(m, z, bM)
	a = m.M
	if aD != 0 {
		e = aD
		goto y
	}
	o = g
	B = 0
	C = aC
	goto s
y:
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto z
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	bP = m.G1
	aG = 1150
	A = m.Env.PyObject_Repr(m, w)
	a = m.M
	if A == 0 {
		p = e
		q = aG
		goto u
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[103])))
	bR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bS = m.G33
	if bR == bS {
		h = A
		goto ag
	}
	aH = Fn9085(m, A, bQ)
	a = m.M
	if aH == 0 {
		p = e
		q = aG
		goto u
	}
	h = aH
ag:
	Y = m.G1
	bT = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bT
	bU = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bU
	bV = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bV
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = e
	aI = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	bW = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aK = 25
	aL = 31
	aM = 2
	aN = 7
	n = Fn9077(m, b+80, 5, bW+bX+70, aJ<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aJ)>>(uint(aM)%32))&aN|(aI<<(uint(aK)%32)>>(uint(aL)%32)+int32(uint32(aI)>>(uint(aM)%32))&aN))
	a = m.M
	if n != 0 {
		goto af
	}
	o = h
	B = e
	C = 1149
	goto s
}
func Fn9367(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bh, b, k, bi, E, F, ac, G, ad, H, ae, I, af, J, ag, K int32
	var ah, bj, bk, ai, bl, aj, bm, ak, f, bn, L, bo, N, bp, O, bq int32
	var P, br, l, al, Q, R, am, S, an, T, ao, U, ap, V, aq, bs int32
	var ar, bt, as, g, bu, at, au, bv, bw, bx, d, av, n, W, X, Y int32
	var Z, aa, aw, by, ax, ay, o, bz, bA, az, aA, aB, aC, c, aD, aE int32
	var aF, aG, aH, aI, bB, p, bC, bD, aJ, bE, q, aK, aL, h, aM, aN int32
	var aO, aP, aQ, aR, e, r, aS, aT, s, aU, aV, t, aW, aX, u, aY int32
	var aZ, v, a0, a1, w, a2, a3, i, x, bF, bG, bH, y, a4, a5, z int32
	var a6, a7, A, a8, a9, B, ba, bb, C, bc, bd, D, be, bf, bg, j int32
	var ab, bI, bJ, bK int64
	_, _, _, _ = bu, bx, bz, bH
	bh = m.G0
	b = bh - 128
	m.G0 = b
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ab
	k = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bi
	bI = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[109])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bK
	if l3 == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto f
	}
	if E == 0 {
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
		goto x
	case 6:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 80186
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 29060
	bu = base.B2i32(l2 < 5)
	if l2 < 5 {
		goto D
	}
	at = g + 7696
E:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = at
	if l2 < 5 {
		goto F
	}
	au = 6
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = au
	bv = m.G16
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, g+106516, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if z == 0 {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a6 {
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a7
	if a7 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if A == 0 {
		goto h
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a8 {
		goto h
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a9
	if a9 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if B == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ba {
		goto i
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	if bb != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if C == 0 {
		goto j
	}
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto j
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if D == 0 {
		goto k
	}
	be = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < be {
		goto k
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = bf
	if bf != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
k:
	bg = m.G1
	Fn9206(m, bg+80181, 90, bg+3054)
	a = m.M
	j = 0
d:
	m.G0 = b + 128
	return j
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if y == 0 {
		goto c
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a4 {
		goto c
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a5
	if a5 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 80186
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 29060
	bF = m.G16
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_Format(m, bG, x+106516, b+32)
	a = m.M
	goto f
a:
	av = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[111])))
	W = *(*int32)(unsafe.Add(a, uint32(b)+112))
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+104))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[112])))
	if aw < 1 {
		goto y
	}
	by = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if by != 76 {
		goto y
	}
	ax = m.G1
	ay = aw + -1
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[112]))) = ay
	o = *(*int32)(unsafe.Add(a, uint32(ax+987284+ay<<2)+1520))
	base.MemoryFill(m, o, int32(0), int32(76))
	bz = m.Env.PyObject_Init(m, o, n)
	a = m.M
	m.Env.PyObject_GC_Track(m, o)
	a = m.M
	c = o
H:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aa
	aD = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aD {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = aD + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < aE {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = aE + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Y
	aF = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < aF {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = aF + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = X
	aG = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < aG {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = aG + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = W
	aH = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aH {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = aH + 1
M:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aI {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aI + 1
N:
	bB = m.G2
	p = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[113])))
	bD = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[114])))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[115])))
	bE = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
	q = Fn9369(m, bC, bB+5273, bD, c, aJ, aJ, bE)
	a = m.M
	if q == 0 {
		h = c
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		e = q
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL == 0 {
		aQ = c
		aR = q
		goto z
	}
	e = q
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if r == 0 {
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aS {
		goto m
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aT
	if aT != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if s == 0 {
		goto n
	}
	aU = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aU {
		goto n
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aV
	if aV != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	t = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if t == 0 {
		goto o
	}
	aW = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aW {
		goto o
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aX
	if aX != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
o:
	u = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if u == 0 {
		goto p
	}
	aY = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aY {
		goto p
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aZ
	if aZ != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
p:
	v = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if v == 0 {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto q
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	w = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if w == 0 {
		j = e
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		j = e
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		j = e
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	j = e
	goto d
r:
	switch l2 + -5 {
	case 0:
		Q = 0
		goto A
	case 1:
		goto O
	default:
		goto C
	}
s:
	bj = m.G1
	bk = Fn9357(m, l3, l1+l2<<2, b+64, b+96, l2, E, bj+80186)
	a = m.M
	if bk < 0 {
		goto f
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if ai != 0 {
		f = ai
		goto P
	}
	bl = m.G14
	aj = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < aj {
		goto Q
	}
	bm = m.G14
	*(*int32)(unsafe.Add(a, uint32(bm))) = aj + 1
Q:
	ak = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ak
	f = ak
P:
	if 4 < uint32(l2) {
		d = f
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if bn != 0 {
		goto R
	}
	i = l2
	goto b
t:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	goto s
u:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ag {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	goto u
w:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = H
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ad {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = G
	goto w
B:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = F
	goto x
R:
	L = l2 + 1
	if L == 5 {
		d = f
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b+96+L<<2)))
	if bo == 0 {
		i = L
		goto b
	}
	N = l2 + 2
	if N == 5 {
		d = f
		goto a
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b+96+N<<2)))
	if bp == 0 {
		i = N
		goto b
	}
	O = l2 + 3
	if O == 5 {
		d = f
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b+96+O<<2)))
	if bq == 0 {
		i = O
		goto b
	}
	P = l2 + 4
	if P == 5 {
		d = f
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(b+96+P<<2)))
	if br == 0 {
		i = P
		goto b
	}
	d = f
	goto a
A:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	am = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < am {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = am + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	an = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < an {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = an + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = S
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < ao {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = ao + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < ap {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = ap + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aq {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aq + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = V
	if Q != 0 {
		d = Q
		goto a
	}
	bs = m.G14
	ar = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < ar {
		goto ad
	}
	bt = m.G14
	*(*int32)(unsafe.Add(a, uint32(bt))) = ar + 1
ad:
	as = m.G14
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = as
	d = as
	goto a
O:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	al = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < al {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = al + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l
	Q = l
	goto A
D:
	at = g + 8377
	goto E
F:
	au = 5
	goto G
z:
	m.Env.X_Py_Dealloc(m, aQ)
	a = m.M
	e = aR
	goto e
l:
	aM = m.G1
	Fn9206(m, aM+80181, 90, aM+3054)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aN {
		e = 0
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	aP = 0
	if aO != 0 {
		e = aP
		goto e
	}
	aQ = h
	aR = aP
	goto z
y:
	bA = *(*int32)(unsafe.Add(a, uint32(n)+152))
	az = m.T0[bA].(func(*base.Module, int32, int32) int32)(m, n, 0)
	a = m.M
	if az != 0 {
		c = az
		goto H
	}
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		h = aA
		goto l
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	h = aC
	goto l
}
func Fn9386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, ba, b, k, bb, bc, N, bd, be, bf, bg, bh, y, bi, bj, i int32
	var bk, bl, z, A, O, P, Q, R, S, o, B, T, bm, d, U, V int32
	var bn, bo, bp, bq, W, X, Y, Z, br, bs, aa, p, bt, bu, bv, bw int32
	var ab, ac, ad, bx, C, by, q, ae, af, bz, bA, bB, ag, g, bC, bD int32
	var D, E, ah, ai, aj, ak, al, r, n, am, e, an, ao, ap, aq, bE int32
	var bF, bG, bH, ar, as, at, au, av, bI, F, bJ, s, aw, ax, bK, bL int32
	var bM, ay, h, bN, bO, G, H, az, aA, aB, aC, aD, j, f, aE, bP int32
	var bQ, bR, l, aF, t, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, I int32
	var aQ, aR, aS, aT, bS, u, aU, aV, aW, aX, J, aY, aZ, a0, a1, a2 int32
	var a3, bT, bU, bV, bW, bX, bY, bZ, a4, v, a5, a6, w, x, a7, a8 int32
	var c, b0, a9, b1, K int32
	var b2, b3 int64
	_ = bX
	L = 0
	ba = m.G0
	b = ba - 48
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = L
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bb {
	case 0:
		goto G
	case 1:
		goto H
	case 2:
		goto I
	default:
		K = L
	}
i:
	m.G0 = b + 48
	return K
j:
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	K = b1
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn9217(m, l0)
	a = m.M
	goto j
a:
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b0 == 0 {
		goto b
	}
	a9 = m.G1
	Fn9374(m)
	a = m.M
	Fn9206(m, a9+97614, c, a9+3054)
	a = m.M
	goto b
k:
	a7 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a7 {
		c = x
		goto a
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a8
	if a8 != 0 {
		c = x
		goto a
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	c = x
	goto a
l:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+56))
	if a2 == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 != 0 {
		goto K
	}
J:
	bT = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bT
	bU = m.G1
	bV = m.G16
	bW = *(*int32)(unsafe.Add(a, uint32(bV)))
	bX = m.Env.PyErr_Format(m, bW, bU+71579, b)
	a = m.M
	c = 158
	goto a
L:
	if f == 0 {
		goto d
	}
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aW {
		goto d
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aX
	if aX != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	J = 159
	aY = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aY {
		c = J
		goto a
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aZ
	if aZ != 0 {
		c = J
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	c = J
	goto a
M:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if u == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		goto e
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 2
	goto j
c:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		goto b
	}
	bS = m.G5
	*(*int32)(unsafe.Add(a, uint32(bS))) = aT + 1
	goto b
m:
	av = m.G1
	bI = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[119])))
	F = *(*int32)(unsafe.Add(a, uint32(av)+uint32(_consts[120])))
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+12))
	s = m.Env.X_PyDict_GetItem_KnownHash(m, bI, F, bJ)
	a = m.M
	if s == 0 {
		goto N
	}
	aw = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aw {
		h = s
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aw + 1
	h = s
n:
	bN = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bO = m.G32
	if bN == bO {
		goto O
	}
	aD = b + 16 | 4
	j = h
	f = 0
	aE = -2147483645
P:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	b3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bP = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bP
	bQ = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(b3, int64(32))
	bR = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[121])))
	if l == 0 {
		goto L
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aF + 1
Q:
	t = m.Env.PyObject_Vectorcall(m, j, aD, aE, l)
	a = m.M
	if f == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aG {
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto o
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	aK = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aK {
		goto p
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aL
	if aL != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	aM = 159
	if t == 0 {
		c = aM
		goto a
	}
	aN = Fn9372(m, l0, t, b+44)
	a = m.M
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		goto q
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
q:
	if aN == 1 {
		goto M
	}
	if aN != 0 {
		c = aM
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aQ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aQ {
		goto c
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aR
	if aR != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	goto c
r:
	p = *(*int32)(unsafe.Add(a, uint32(k)+12))
	bt = m.G26
	if p == bt {
		goto s
	}
	bu = m.G14
	if p == bu {
		goto s
	}
	bv = m.G5
	if p != bv {
		goto R
	}
s:
	bw = m.G26
	ac = base.B2i32(p == bw)
S:
	if ac == 0 {
		goto l
	}
	ad = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[119])))
	C = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[122])))
	by = *(*int32)(unsafe.Add(a, uint32(C)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bx, C, by)
	a = m.M
	if q == 0 {
		goto T
	}
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		g = q
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
	g = q
t:
	bC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bD = m.G32
	if bC == bD {
		goto U
	}
	al = b + 20
	r = g
	n = 0
	am = -2147483646
V:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	b2 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = base.I64_rotl(b2, int64(32))
	e = Fn9199(m, r, al, am)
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
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto u
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	if e != 0 {
		goto W
	}
	c = 157
	goto a
v:
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto w
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	if X != 0 {
		goto r
	}
	br = m.G12
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	aa = 0
	Fn9241(m, bs, aa, aa)
	a = m.M
	c = y
	goto a
I:
	if l2 != 0 {
		goto c
	}
	c = 159
	goto a
H:
	if l2 != 0 {
		goto m
	}
	c = 158
	goto a
G:
	bc = m.G5
	if l2 == bc {
		goto X
	}
	N = 155
	if l2 == 0 {
		c = N
		goto a
	}
	bd = m.G1
	be = m.G16
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	m.Env.PyErr_SetString(m, bf, bd+38801)
	a = m.M
	c = N
	goto a
X:
	bg = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[117])))
	if bh == 0 {
		goto r
	}
	y = 156
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[123])))
	i = Fn9198(m, bj)
	a = m.M
	if i == 0 {
		c = y
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bl = m.G32
	if bk == bl {
		goto Y
	}
	S = b + 20
	o = i
	B = 0
	T = -2147483647
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	bm = *(*int32)(unsafe.Add(a, uint32(k)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bm
	d = Fn9199(m, o, S, T)
	a = m.M
	Fn9174(m, B)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto x
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
x:
	if d == 0 {
		c = y
		goto a
	}
	bn = m.G26
	if d == bn {
		goto y
	}
	bo = m.G14
	if d == bo {
		goto y
	}
	bp = m.G5
	if d != bp {
		goto aa
	}
y:
	bq = m.G26
	X = base.B2i32(d == bq)
	goto v
Y:
	z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	A = *(*int32)(unsafe.Add(a, uint32(i)+12))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
ab:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
ac:
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto z
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	S = b + 16
	o = z
	B = A
	T = 2
	goto Z
aa:
	W = m.Env.PyObject_IsTrue(m, d)
	a = m.M
	if 0 <= W {
		X = W
		goto v
	}
	w = d
	x = 156
	goto k
R:
	ab = m.Env.PyObject_IsTrue(m, p)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto S
	}
	c = 157
	goto a
T:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto A
	}
	bz = m.G20
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_GivenExceptionMatches(m, af, bA)
	a = m.M
	if bB != 0 {
		goto ad
	}
	c = 157
	goto a
A:
	ag = Fn9213(m, C)
	a = m.M
	if ag != 0 {
		g = ag
		goto t
	}
	c = 157
	goto a
ad:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
U:
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	E = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ah + 1
ae:
	ai = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ai {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ai + 1
af:
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto B
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	al = b + 16
	r = D
	n = E
	am = 3
	goto V
W:
	bE = m.G26
	if e == bE {
		goto C
	}
	bF = m.G14
	if e == bF {
		goto C
	}
	bG = m.G5
	if e != bG {
		goto ag
	}
C:
	bH = m.G26
	as = base.B2i32(e == bH)
ah:
	at = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < at {
		goto D
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
D:
	if as != 0 {
		goto l
	}
	goto m
ag:
	ar = m.Env.PyObject_IsTrue(m, e)
	a = m.M
	if 0 <= ar {
		as = ar
		goto ah
	}
	w = e
	x = 157
	goto k
N:
	ax = m.Env.PyErr_Occurred(m)
	a = m.M
	if ax == 0 {
		goto E
	}
	bK = m.G20
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_GivenExceptionMatches(m, ax, bL)
	a = m.M
	if bM != 0 {
		goto ai
	}
	c = 159
	goto a
E:
	ay = Fn9213(m, F)
	a = m.M
	if ay != 0 {
		h = ay
		goto n
	}
	c = 159
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto E
O:
	G = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+12))
	az = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < az {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = az + 1
aj:
	aA = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aA {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aA + 1
ak:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aB {
		goto F
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	if aC != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
F:
	aD = b + 16
	j = G
	f = H
	aE = 4
	goto P
K:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[118])))
	a4 = m.T0[a3].(func(*base.Module, int32, int32) int32)(m, a0, bZ)
	a = m.M
	if a4 == 0 {
		c = 158
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a5 {
		goto h
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a6
	if a6 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	K = a4
	goto i
}
func Fn9427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var X, a4, b, Y, w, Z, G, aa, H, ab, I, ac, a5, a6, J, ad int32
	var K, ae, L, af, x, a7, a8, a9, ba, bb, ag, ah, N, O, bc, P int32
	var Q, j, k, bd, be, bf, bg, ai, aj, y, l, d, R, ak, bh, al int32
	var am, n, bi, bj, an, ao, ap, aq, ar, c, as, bk, at, bl, bm, bn int32
	var bo, q, S, au, av, bp, aw, bq, br, bs, bt, bu, ax, bv, ay, bw int32
	var r, bx, az, aA, aB, aC, o, aD, by, bz, aE, aF, aG, T, bA, bB int32
	var bC, bD, aH, U, aI, p, aJ, bE, bF, aK, aL, aM, s, bG, bH, bI int32
	var bJ, e, bK, V, aN, t, g, h, aO, i, f, aP, aQ, z, aR, aS int32
	var A, aT, aU, B, aV, aW, u, C, bL, bM, bN, D, aX, aY, E, aZ int32
	var a0, F, a1, a2, a3, v int32
	var bO, bP, W int64
	_, _, _ = a9, bi, bN
	X = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	Y = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[124])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(Y)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == X {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if w < 0 {
		goto c
	}
	if w == 0 {
		goto n
	}
	Z = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 37785
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 29060
	a7 = m.G16
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, x+106516, b)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if E == 0 {
		goto j
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aZ {
		goto j
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = a0
	if a0 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
j:
	F = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if F == 0 {
		goto k
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a1 {
		goto k
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a2
	if a2 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
k:
	a3 = m.G1
	Fn9206(m, a3+37767, 433, a3+3054)
	a = m.M
	v = 0
e:
	m.G0 = b + 96
	return v
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if D == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = u
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	C = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 37785
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 29060
	bL = m.G16
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	bN = m.Env.PyErr_Format(m, bM, C+106516, b+32)
	a = m.M
	goto c
C:
	u = k + 2
	goto b
D:
	u = k + 3
	goto b
E:
	u = l2 + O
	goto b
f:
	aj = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[126])))
	l = *(*int32)(unsafe.Add(a, uint32(b)+88))
	d = *(*int32)(unsafe.Add(a, uint32(b)+84))
	R = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[127])))
	if ak < 1 {
		goto q
	}
	bh = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bh != 24 {
		goto q
	}
	al = m.G1
	am = ak + -1
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[127]))) = am
	n = *(*int32)(unsafe.Add(a, uint32(al+987284+am<<2)+1772))
	W = 0
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = W
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(n))) = W
	bi = m.Env.PyObject_Init(m, n, y)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	c = n
F:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	as = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < as {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = as + 1
G:
	bk = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[128])))
	if d == at {
		goto r
	}
	bl = m.G5
	if d == bl {
		goto g
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G33
	if bm != bn {
		goto H
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bo != 1 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = q & 32
	au = int32(uint32(q)>>2) & 7
	if au == 1 {
		goto I
	}
	if au != 2 {
		goto J
	}
	if S == 0 {
		goto K
	}
	if q&64 != 0 {
		goto L
	}
	av = 28
M:
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(d+av))))
	r = bp
h:
	if r != 42 {
		goto g
	}
r:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		T = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	T = aC
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	bA = m.G26
	if l == bA {
		goto t
	}
	bB = m.G14
	if l == bB {
		goto t
	}
	bC = m.G5
	if l != bC {
		goto N
	}
t:
	bD = m.G26
	U = base.B2i32(l == bD)
O:
	aI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = base.B2i32(U != aI)
	if U == aI {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aK = m.Env.PyObject_VectorcallMethod(m, bF, b+64, int32(-2147483646), int32(0))
	a = m.M
	aL = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aL {
		goto v
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aM
	if aM != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if aK != 0 {
		goto Q
	}
	g = c
	h = 441
a:
	aO = m.G1
	Fn9206(m, aO+37767, h, aO+3054)
	a = m.M
	i = g
	f = 0
i:
	aP = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aP {
		goto w
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aQ
	if aQ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
w:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto l
	}
	aR = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aR {
		goto l
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aS
	if aS != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto m
	}
	aT = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aT {
		goto m
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aU
	if aU != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		v = f
		goto e
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		v = f
		goto e
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		v = f
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	v = f
	goto e
x:
	ag = 3
	ah = l2 & ag
	if ah == ag {
		Q = l2
		goto R
	}
	N = b + 80 + l2<<2
	O = 0
S:
	bc = *(*int32)(unsafe.Add(a, uint32(N)))
	if bc == 0 {
		goto E
	}
	P = O + 1
	if ah^P != 3 {
		N = N + 4
		O = P
		goto S
	}
	Q = l2 + P
R:
	if uint32(l2) < 3 {
		goto f
	}
	j = b + 80 + Q<<2
	k = Q
T:
	bd = *(*int32)(unsafe.Add(a, uint32(j)))
	if bd == 0 {
		u = k
		goto b
	}
	be = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if be != 0 {
		goto U
	}
	u = k + 1
	goto b
z:
	ba = m.G1
	bb = Fn9357(m, l3, Z, b+64, b+80, l2, w, ba+37785)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
n:
	if l2 != 3 {
		goto B
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ad {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ad + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	af = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < af {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = af + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = L
	goto f
o:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ac {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ac + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = I
	a5 = m.G1
	a6 = Fn9357(m, l3, Z, b+64, b+80, l2, w, a5+37785)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto x
p:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = H
	goto o
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = G
	goto p
U:
	bf = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bg == 0 {
		goto D
	}
	ai = k + 4
	if ai != 3 {
		j = j + 16
		k = ai
		goto T
	}
	goto f
q:
	bj = *(*int32)(unsafe.Add(a, uint32(y)+152))
	an = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, y, 0)
	a = m.M
	if an != 0 {
		c = an
		goto F
	}
	ao = 433
	ap = m.G5
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if 1073741823 < aq {
		g = ap
		h = ao
		goto a
	}
	ar = m.G5
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq + 1
	g = ar
	h = ao
	goto a
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	aE = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
y:
	if aE != 0 {
		T = aE
		goto s
	}
	g = c
	h = 438
	goto a
H:
	bx = m.Env.PyObject_RichCompare(m, d, at, int32(2))
	a = m.M
	az = Fn9381(m, bx)
	a = m.M
	if 0 <= az {
		goto ac
	}
	g = c
	h = 438
	goto a
J:
	if S == 0 {
		goto ad
	}
	if q&64 != 0 {
		goto ae
	}
	ax = 28
af:
	ay = d + ax
ag:
	bw = *(*int32)(unsafe.Add(a, uint32(ay)))
	r = bw
	goto h
K:
	bt = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	r = bu
	goto h
I:
	if S == 0 {
		goto ah
	}
	if q&64 != 0 {
		goto ai
	}
	aw = 28
aj:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d+aw))))
	r = bq
	goto h
L:
	av = 20
	goto M
ah:
	br = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	r = bs
	goto h
ai:
	aw = 20
	goto aj
ad:
	bv = *(*int32)(unsafe.Add(a, uint32(d)+28))
	ay = bv
	goto ag
ae:
	ax = 20
	goto af
ac:
	if az == 0 {
		goto g
	}
	goto r
N:
	aH = m.Env.PyObject_IsTrue(m, l)
	a = m.M
	if 0 <= aH {
		U = aH
		goto O
	}
	g = c
	h = 439
	goto a
u:
	s = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[131])))
	bH = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	bI = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[119])))
	bJ = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[132])))
	e = Fn9197(m, s+860028, 0, bG, c, bH, bI, bJ)
	a = m.M
	if e != 0 {
		goto ak
	}
	g = c
	h = 443
	goto a
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aK
	goto u
ak:
	bK = m.G1
	V = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = V
	aN = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aN {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(V))) = aN + 1
al:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= t {
		i = c
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t + 1
	if t == 1073741823 {
		i = c
		f = e
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		i = c
		f = e
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = c
	f = e
	goto i
}
func Fn9756(m *base.Module, l0 int32) {
	a := m.M
	var c, h, i, j, f, d, k, l, n, o, b, p, e, q, g, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if h == 0 {
		b = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if i&64 == 0 {
		d = c
		goto d
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if j != 0 {
		b = f
		goto a
	}
	d = f
d:
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if l != k+5524 {
		b = d
		goto a
	}
	n = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = o
a:
	p = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	if 7 < e {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q != 16 {
		goto c
	}
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(g+990836+e<<2+812))) = l0
	return
b:
	return
c:
	r = *(*int32)(unsafe.Add(a, uint32(b)+160))
	m.T0[r].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto b
}
func Fn10228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a7, b, T, D, E, U, F, V, G, W, H, a8, a9, X, ba int32
	var Y, bb, Z, s, bc, I, bd, t, aa, J, K, ab, L, ac, be, ad int32
	var bf, ae, n, bg, af, ag, bh, bi, bj, f, bk, ah, bl, k, bm, ai int32
	var bn, bo, l, aj, ak, bp, o, bq, br, g, bs, bt, N, O, al, am int32
	var an, ao, P, ap, aq, p, ar, q, as, at, Q, au, av, bu, aw, bv int32
	var ax, bw, bx, e, ay, az, by, bz, c, aA, R, aB, aC, aD, bA, bB int32
	var bC, bD, aE, aF, j, aG, aH, d, bE, bF, bG, bH, bI, aI, aJ, bJ int32
	var bK, aK, aL, aM, aN, bL, aO, aP, aQ, S, u, aR, h, aS, i, v int32
	var aT, aU, w, aV, aW, x, aX, aY, aZ, y, bM, bN, bO, z, a0, a1 int32
	var A, a2, a3, B, a4, a5, a6, r int32
	var bP, bQ int64
	_, _, _ = bg, bj, bO
	C = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	T = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bQ
	if l3 == C {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto f
	}
	if D == 0 {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 43715
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n + 29060
	bg = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto C
	}
	af = n + 7696
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = af
	if l2 < 2 {
		goto E
	}
	ag = 3
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ag
	bh = m.G16
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, n+106516, b)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if A == 0 {
		goto g
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto g
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if B == 0 {
		goto h
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a4 {
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a5
	if a5 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	a6 = m.G1
	Fn10030(m, a6+43690, 780, a6+1036)
	a = m.M
	r = 0
d:
	m.G0 = b + 96
	return r
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if z == 0 {
		goto c
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a0 {
		goto c
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a1
	if a1 != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 43715
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 29060
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, y+106516, b+32)
	a = m.M
	goto f
b:
	bk = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[137])))
	bl = *(*int32)(unsafe.Add(a, uint32(b)+84))
	k = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bm = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if ai == 0 {
		goto G
	}
	bn = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, k, ah)
	a = m.M
	l = bn
H:
	if l != 0 {
		goto I
	}
	h = 792
a:
	aS = m.G1
	Fn10030(m, aS+43690, h, aS+1036)
	a = m.M
J:
	i = 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		r = i
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aX {
		r = i
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	if aY != 0 {
		r = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	r = i
	goto d
m:
	switch l2 + -2 {
	case 0:
		J = C
		goto r
	case 1:
		goto K
	default:
		goto B
	}
n:
	H = 0
	a8 = m.G1
	a9 = Fn10131(m, l3, l1+l2<<2, b+64, H, b+80, l2, D, a8+43715, H)
	a = m.M
	if a9 < H {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if X != 0 {
		s = X
		goto L
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto M
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
M:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = Z
	s = Z
L:
	if 1 < uint32(l2) {
		f = s
		goto b
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+80+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto q
	}
	I = l2 + 1
	if I == 2 {
		f = s
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+80+I<<2)))
	if bd == 0 {
		aZ = I
		goto q
	}
	f = s
	goto b
o:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	goto n
p:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto o
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto p
r:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ab {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = K
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = L
	if J != 0 {
		f = J
		goto b
	}
	be = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ad {
		goto S
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ad + 1
S:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	f = ae
	goto b
K:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aa {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = aa + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	J = t
	goto r
C:
	af = n + 8377
	goto D
E:
	ag = 2
	goto F
G:
	bo = m.Env.PyObject_GetAttr(m, k, ah)
	a = m.M
	l = bo
	goto H
I:
	aj = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
s:
	bp = m.G5
	if l != bp {
		goto U
	}
	o = 793
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[139])))
	g = Fn10011(m, br)
	a = m.M
	if g == 0 {
		h = o
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bt = m.G32
	if bs == bt {
		goto V
	}
	P = 0
	ap = b + 68
	aq = -2147483648
	p = g
W:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ar
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P
	q = Fn10014(m, p, ap, aq, ar)
	a = m.M
	Fn9997(m, P)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	if q == 0 {
		h = o
		goto a
	}
	Q = 0
	Fn10067(m, q, Q, Q, Q)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < au {
		h = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = av
	if av != 0 {
		h = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	h = o
	goto a
U:
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[137])))
	bv = *(*int32)(unsafe.Add(a, uint32(k)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if ax == 0 {
		goto X
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32) int32)(m, k, aw)
	a = m.M
	e = bw
Y:
	ay = 794
	if e == 0 {
		h = ay
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = az + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bl
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	c = m.Env.PyObject_VectorcallMethod(m, bz, b+64, int32(-2147483646), int32(0))
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto k
	}
	R = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aC = R
		goto aa
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB
aa:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
k:
	if c == 0 {
		h = ay
		goto a
	}
	bA = m.G26
	if c == bA {
		goto u
	}
	bB = m.G14
	if c == bB {
		goto u
	}
	bC = m.G5
	if c != bC {
		goto ab
	}
u:
	bD = m.G26
	aF = base.B2i32(c == bD)
ac:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if aF != 0 {
		goto ad
	}
	if 1073741823 < j {
		goto v
	}
	aG = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
v:
	aH = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aH {
		d = f
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aH + 1
	d = f
w:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+87)))
	if bF&16 != 0 {
		goto x
	}
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[140])))
	bI = m.Env.PyObject_HasAttrWithError(m, d, bH)
	a = m.M
	switch bI + 1 {
	case 0:
		aL = 795
		goto ae
	case 1:
		goto x
	default:
	}
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[141])))
	aK = m.Env.PyUnicode_Join(m, bK, d)
	a = m.M
	if aK != 0 {
		aN = aK
		goto af
	}
	aL = 798
ae:
	aM = m.G1
	Fn10030(m, aM+43690, aL, aM+1036)
	a = m.M
	aN = 0
af:
	bL = *(*int32)(unsafe.Add(a, uint32(d)))
	S = bL
	u = aN
ag:
	if 1073741823 < S {
		i = u
		goto e
	}
	aR = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aR
	if aR != 0 {
		i = u
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = u
	goto e
V:
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	O = *(*int32)(unsafe.Add(a, uint32(g)+12))
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < al {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = al + 1
ah:
	am = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < am {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = am + 1
ai:
	an = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < an {
		goto y
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ao
	if ao != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	P = O
	ap = b + 64
	aq = 1
	p = N
	goto W
X:
	bx = m.Env.PyObject_GetAttr(m, k, aw)
	a = m.M
	e = bx
	goto Y
aj:
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
z:
	aQ = m.G1
	Fn10030(m, aQ+43690, 794, aQ+1036)
	a = m.M
	goto J
ab:
	aE = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if aE < 0 {
		goto aj
	}
	aF = aE
	goto ac
ad:
	if 1073741823 < j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	if j == 1073741823 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	d = c
	goto w
x:
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if !(aI <= 1073741823) {
		i = d
		goto e
	}
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	S = aJ
	u = d
	goto ag
}
func Fn10451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, T, bc, H, I, U, J, V, bd, be, W, bf, X, bg, Y int32
	var K, bh, z, bi, bj, bk, A, Z, aa, B, ab, L, N, ac, bl, ad int32
	var bm, ae, C, af, p, bn, O, bo, t, ag, q, bp, ah, ai, aj, bq int32
	var br, bs, D, ak, al, am, an, bt, bu, bv, ao, e, bw, ap, bx, aq int32
	var by, bz, c, u, ar, as, at, bA, P, bB, v, au, av, bC, bD, bE int32
	var aw, f, bF, ax, bG, ay, bH, bI, k, az, aA, bJ, bK, g, aB, aC int32
	var bL, bM, Q, R, aD, aE, aF, aG, h, d, aH, aI, S, bN, bO, l int32
	var aJ, E, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, bP, bQ, aV int32
	var aW, aX, aY, aZ, j, n, o, a0, a1, w, r, s, a2, a3, a4, a5 int32
	var i, a6, x, F, a7, a8, G, a9, ba, y int32
	var bR int64
	_, _, _ = bk, bp, bs
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	T = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	bR = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bR
	if l3 == 0 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H < 0 {
		goto f
	}
	if H == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto E
	default:
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 7349
	bp = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto G
	}
	ah = q + 7696
H:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 1 {
		goto I
	}
	ai = 2
J:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	if l2 < 1 {
		goto K
	}
	aj = q + 29060
L:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aj
	bq = m.G16
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, q+106516, b)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if D == 0 {
		goto g
	}
	ak = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ak {
		goto g
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = al
	if al != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
g:
	am = m.G1
	Fn10311(m, am+7295, 412, am+2132)
	a = m.M
	y = 0
d:
	m.G0 = b + 80
	return y
n:
	F = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if F == 0 {
		goto h
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a7 {
		goto h
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a8
	if a8 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
h:
	G = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if G == 0 {
		y = x
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a9 {
		y = x
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ba
	if ba != 0 {
		y = x
		goto d
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
	y = x
	goto d
a:
	a6 = m.G1
	Fn10311(m, a6+7295, i, a6+2132)
	a = m.M
	x = 0
	goto n
i:
	bw = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[146])))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	if aq == 0 {
		goto M
	}
	by = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	c = by
N:
	u = 413
	if c != 0 {
		goto O
	}
	j = e
	n = 0
	o = u
b:
	a0 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a0 {
		goto o
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a1
	if a1 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
o:
	if n == 0 {
		i = o
		goto a
	}
	w = n
	r = 0
	s = o
p:
	a2 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a2 {
		goto q
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a3
	if a3 != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
q:
	if r == 0 {
		i = s
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < a4 {
		i = s
		goto a
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = a5
	if a5 != 0 {
		i = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	i = s
	goto a
P:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto r
	}
	bt = m.G20
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, an, bu)
	a = m.M
	if bv != 0 {
		goto Q
	}
	i = 413
	goto a
e:
	af = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[144])))
	O = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	bo = *(*int32)(unsafe.Add(a, uint32(O)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bn, O, bo)
	a = m.M
	if t == 0 {
		goto P
	}
	ag = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ag {
		e = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ag + 1
	e = t
	goto i
k:
	switch l2 + -1 {
	case 0:
		L = 0
		goto s
	case 1:
		goto R
	default:
		goto F
	}
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if A == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aa
	if aa != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto c
l:
	bd = m.G1
	be = Fn10403(m, l3, l1+l2<<2, b+64, b+56, l2, H, bd+7349)
	a = m.M
	if be < 0 {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if W != 0 {
		K = W
		goto S
	}
	bf = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < X {
		goto T
	}
	bg = m.G5
	*(*int32)(unsafe.Add(a, uint32(bg))) = X + 1
T:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = Y
	K = Y
S:
	if l2 != 0 {
		C = K
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bh != 0 {
		C = K
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 7349
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 8377
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 107136
	bi = m.G16
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, z+106516, b+32)
	a = m.M
	goto f
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = J
	goto l
E:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < U {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = U + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	goto m
s:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = N
	if L != 0 {
		C = L
		goto e
	}
	bl = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < ad {
		goto X
	}
	bm = m.G5
	*(*int32)(unsafe.Add(a, uint32(bm))) = ad + 1
X:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	C = ae
	goto e
R:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < ab {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	L = B
	goto s
G:
	ah = q + 8377
	goto H
I:
	ai = 1
	goto J
K:
	aj = q + 107136
	goto L
r:
	ao = Fn10304(m, O)
	a = m.M
	if ao != 0 {
		e = ao
		goto i
	}
	i = 413
	goto a
Q:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
M:
	bz = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	c = bz
	goto N
t:
	w = c
	r = 0
	s = 415
	goto p
O:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto u
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	at = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[144])))
	P = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[145])))
	bB = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bA, P, bB)
	a = m.M
	if v == 0 {
		goto Z
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		f = v
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = au + 1
	f = v
v:
	bF = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[147])))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if ay == 0 {
		goto aa
	}
	bH = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, f, ax)
	a = m.M
	k = bH
ab:
	if k != 0 {
		goto ac
	}
	j = f
	n = c
	o = 415
	goto b
Z:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto ad
	}
	bC = m.G20
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, av, bD)
	a = m.M
	if bE == 0 {
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ad:
	aw = Fn10304(m, P)
	a = m.M
	if aw == 0 {
		goto t
	}
	f = aw
	goto v
aa:
	bI = m.Env.PyObject_GetAttr(m, f, ax)
	a = m.M
	k = bI
	goto ab
ac:
	az = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	bJ = m.G1
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[148])))
	g = m.Env.PyNumber_Add(m, k, bK)
	a = m.M
	if g == 0 {
		w = c
		r = k
		s = 415
		goto p
	}
	aB = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aB {
		goto x
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aC
	if aC != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bM = m.G32
	if bL == bM {
		goto ae
	}
	h = c
	d = 0
	aH = b + 64 | 4
	aI = -2147483647
af:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	S = m.G1
	bN = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bN
	bO = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	l = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[151])))
	if l == 0 {
		goto ag
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aJ {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ + 1
ah:
	E = m.Env.PyObject_Vectorcall(m, h, aH, aI, l)
	a = m.M
	if d == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	aM = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aM {
		goto y
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aN
	if aN != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aO = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aO {
		goto z
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aP
	if aP != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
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
	if E != 0 {
		goto ai
	}
	i = 413
	goto a
ae:
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aD {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aD + 1
aj:
	aE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aE {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aE + 1
ak:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto B
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	h = Q
	d = R
	aH = b + 64
	aI = 2
	goto af
ag:
	if d == 0 {
		j = g
		n = h
		o = u
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aY {
		j = g
		n = h
		o = u
		goto b
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aZ
	if aZ != 0 {
		j = g
		n = h
		o = u
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	j = g
	n = h
	o = u
	goto b
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aS {
		goto C
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aT
	if aT != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
C:
	aU = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aU {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aU + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	bP = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	aV = m.Env.PyObject_VectorcallMethod(m, bQ, b+64, int32(-2147483646), int32(0))
	a = m.M
	aW = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aW {
		goto D
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aX
	if aX != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
D:
	if aV != 0 {
		x = aV
		goto n
	}
	i = 418
	goto a
}
func Fn11736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aS, b, O, aT, s, P, y, Q, z, R, aU, aV, A, S, B, T int32
	var t, aW, aX, aY, aZ, a0, U, C, D, V, a1, W, X, E, j, k int32
	var a2, a3, a4, a5, Y, g, Z, f, aa, a6, a7, d, ab, ac, ad, ae int32
	var a8, a9, c, af, ag, l, ba, ah, bb, bc, bd, F, be, bf, bg, ai int32
	var aj, ak, bh, al, bi, u, G, bj, am, an, bk, ao, ap, n, aq, H int32
	var I, J, bl, bm, K, ar, bn, L, bo, bp, bq, as, at, au, br, bs int32
	var bt, bu, bv, bw, av, bx, aw, by, bz, bA, bB, bC, ax, bD, bE, bF int32
	var bG, bH, bI, ay, bJ, N, bK, bL, h, az, e, aA, aB, aC, aD, aE int32
	var aF, aG, aH, aI, i, aJ, aK, aL, aM, o, v, bM, bN, bO, w, aN int32
	var aO, x, aP, aQ, aR, p int32
	var bP int64
	var bQ, bR, q, r float64
	_, _ = aY, bO
	aS = m.G0
	b = aS - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aT = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aT
	bP = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[154])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bP
	if l3 == 0 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto f
	}
	if s == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto o
	case 2:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 95388
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 29060
	aW = m.G16
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = m.Env.PyErr_Format(m, aX, t+106516, b)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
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
	aR = m.G1
	Fn11677(m, aR+95352, 76, aR+934)
	a = m.M
	p = 0
h:
	m.G0 = b + 80
	return p
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto g
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 95388
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 3522
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 29060
	bM = m.G16
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = m.Env.PyErr_Format(m, bN, v+106516, b+32)
	a = m.M
	goto f
A:
	o = j + 2
	goto d
B:
	o = j + 3
	goto d
i:
	g = *(*int32)(unsafe.Add(a, uint32(b)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < Z {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = Z + 1
C:
	f = *(*int32)(unsafe.Add(a, uint32(b)+76))
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aa
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	d = m.Env.PyObject_VectorcallMethod(m, a7, b+56, int32(-2147483647), aa)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ab {
		goto p
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ac
	if ac != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	if d == 0 {
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
D:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ae
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), ae)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < af {
		goto q
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ag
	if ag != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	if c == 0 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ba = m.G25
	if l != ba {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = m.G25
	if ah != bb {
		goto F
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bR = *(*float64)(unsafe.Add(a, uint32(d)+8))
	bc = m.G26
	if base.F64_eq(bR, bQ) != 0 {
		goto c
	}
	e = bc
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto s
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		i = e
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		i = e
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
l:
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if f == 0 {
		p = i
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		p = i
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		p = i
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	p = i
	goto h
u:
	U = (2 - l2) & 3
	if U == 0 {
		E = l2
		goto G
	}
	C = l2
	D = b + 72 + l2<<2
	V = U
H:
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	if a1 == 0 {
		o = C
		goto d
	}
	W = C + 1
	X = V + -1
	if X != 0 {
		C = W
		D = D + 4
		V = X
		goto H
	}
	E = W
G:
	if uint32(l2+1) < 3 {
		goto i
	}
	j = E
	k = b + 72 + E<<2
I:
	a2 = *(*int32)(unsafe.Add(a, uint32(k)))
	if a2 == 0 {
		o = j
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if a3 != 0 {
		goto J
	}
	o = j + 1
	goto d
x:
	aZ = m.G1
	a0 = Fn11717(m, l3, P, b+56, b+72, l2, s, aZ+95388)
	a = m.M
	if a0 < 0 {
		goto f
	}
	goto u
n:
	if l2 != 2 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto i
o:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	aU = m.G1
	aV = Fn11717(m, l3, P, b+56, b+72, l2, s, aU+95388)
	a = m.M
	if aV < 0 {
		goto f
	}
	if 1 < uint32(l2) {
		goto i
	}
	goto u
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = y
	goto o
J:
	a4 = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if a4 == 0 {
		goto A
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if a5 == 0 {
		goto B
	}
	Y = j + 4
	if Y != 2 {
		j = Y
		k = k + 16
		goto I
	}
	goto i
e:
	aI = m.G1
	Fn11677(m, aI+95352, 77, aI+934)
	a = m.M
	i = 0
	goto l
r:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	if c == 0 {
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto e
j:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
w:
	bL = m.G14
	h = bL
	goto j
m:
	bK = m.G26
	if N != 0 {
		h = bK
		goto j
	}
	goto w
c:
	bJ = m.G14
	e = bJ
	goto a
b:
	ay = m.Env.PyObject_RichCompare(m, d, c, int32(3))
	a = m.M
	if ay == 0 {
		goto r
	}
	e = ay
	goto a
E:
	bh = m.G27
	if l != bh {
		goto O
	}
	if d == c {
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bi = m.G27
	if al != bi {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+8))
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u != G {
		goto Q
	}
	n = int32(uint32(u) >> 3)
R:
	if n == 0 {
		goto w
	}
	if n == 1 {
		goto S
	}
	aq = n<<2 + 8
	H = d + aq
	I = n
	J = c + aq
T:
	bl = *(*int32)(unsafe.Add(a, uint32(H)))
	bm = *(*int32)(unsafe.Add(a, uint32(J)))
	K = bl - bm
	if uint32(I) < 2 {
		N = K
		goto m
	}
	ar = -4
	if K == 0 {
		H = H + ar
		I = I + -1
		J = J + ar
		goto T
	}
	N = K
	goto m
F:
	bd = m.G27
	if ah != bd {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(F) {
		goto U
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bf = m.G26
	if base.F64_eq(q, base.F64_convert_i32_s(be*(1-F&3))) != 0 {
		goto c
	}
	e = bf
	goto a
U:
	bg = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(q)<<1) {
		e = bg
		goto a
	}
	ai = F & 3
	if base.F64_ge(q, float64(0)) == 0 {
		goto V
	}
	aj = m.G26
	if 1 < uint32(ai) {
		e = aj
		goto a
	}
	if base.F64_lt(q, float64(1.073741824e+09)) == 0 {
		goto b
	}
	e = aj
	goto a
V:
	ak = m.G26
	if ai == 0 {
		e = ak
		goto a
	}
	if base.F64_gt(q, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = ak
	goto a
S:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bH - bI
	goto m
O:
	br = m.G33
	if l != br {
		goto W
	}
	if d == c {
		goto c
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bt = m.G33
	if bs != bt {
		goto b
	}
	bu = m.G26
	bv = m.G14
	bw = m.Env.PyUnicode_Equal(m, d, c)
	a = m.M
	if bw != 0 {
		goto X
	}
	av = bu
Y:
	e = av
	goto a
P:
	bn = m.G25
	if al != bn {
		goto b
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(L) {
		goto Z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bp = m.G26
	if base.F64_ne(r, base.F64_convert_i32_s(bo*(1-L&3))) != 0 {
		e = bp
		goto a
	}
	goto c
Q:
	bj = m.G26
	am = 3
	an = u & am
	if an != G&am {
		h = bj
		goto j
	}
	bk = m.G26
	ao = 3
	ap = int32(uint32(u) >> (uint(ao) % 32))
	if base.B2i32(ap-int32(uint32(G)>>(uint(ao)%32)) != 0)&base.B2i32(an != 1) != 0 {
		h = bk
		goto j
	}
	n = ap
	goto R
Z:
	bq = m.G26
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		e = bq
		goto a
	}
	as = L & 3
	if base.F64_ge(r, float64(0)) == 0 {
		goto aa
	}
	at = m.G26
	if 1 < uint32(as) {
		e = at
		goto a
	}
	if base.F64_lt(r, float64(1.073741824e+09)) != 0 {
		e = at
		goto a
	}
	goto b
aa:
	au = m.G26
	if as == 0 {
		e = au
		goto a
	}
	if base.F64_gt(r, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	e = au
	goto a
W:
	bx = m.G42
	if l != bx {
		goto ab
	}
	if d == c {
		goto c
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	by = m.G42
	if aw != by {
		goto ac
	}
	bz = Fn11737(m, d, c)
	a = m.M
	e = bz
	goto a
X:
	av = bv
	goto Y
ab:
	bC = m.G38
	if l != bC {
		goto b
	}
	if d == c {
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = m.G38
	if ax != bD {
		goto ad
	}
	bE = Fn11739(m, d, c)
	a = m.M
	e = bE
	goto a
ac:
	bA = m.G38
	if aw != bA {
		goto b
	}
	bB = Fn11738(m, d, c)
	a = m.M
	e = bB
	goto a
ad:
	bF = m.G42
	if ax != bF {
		goto b
	}
	bG = Fn11740(m, d, c)
	a = m.M
	e = bG
	goto a
}
