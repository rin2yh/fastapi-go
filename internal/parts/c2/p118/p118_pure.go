//go:build !arm64 && !amd64

package p118

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p117"
	"unsafe"
)

func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ae, bg, b, bh, af, R, S, ag, bi, bj, j, T, ah, U, ai, k int32
	var bk, aj, ak, bl, bm, bn, al, am, V, an, W, z, q, ao, ap, bo int32
	var c, aq, bp, ar, bq, br, bs, bt, as, at, bu, bv, au, bw, av, aw int32
	var ax, ay, i, az, aA, bx, by, X, Y, aB, aC, bz, A, B, r, Z int32
	var aa, h, aD, aE, aF, aG, C, e, f, bA, l, aH, aI, aJ, D, aK int32
	var aL, aM, aN, aO, bB, bC, bD, bE, bF, bG, bH, d, ab, bI, s, bJ int32
	var bK, ac, bL, bM, bN, g, bO, bP, bQ, bR, bS, ad, aP, aQ, bT, t int32
	var aR, aS, aT, bU, aU, aV, aW, aX, aY, u, E, F, G, aZ, a0, a1 int32
	var a2, v, w, x, a3, H, I, J, K, a4, a5, L, N, O, P, a6 int32
	var a7, a8, n, o, p, a9, ba, bb, bc, Q, bd, be, bf, y int32
	var bV int64
	_, _, _ = bn, bs, bF
	ae = 0
	bg = m.G0
	b = bg - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	bh = m.G1
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[0])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bV
	af = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == ae {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if R <= -1 {
		goto a
	}
	if R == 0 {
		goto p
	}
	switch l2 {
	case 0:
		goto q
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 25567
	bk = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if -1 < l2 {
		goto E
	}
	aj = k + 7219
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if -1 < l2 {
		goto G
	}
	ak = k + 27635
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+124861, b)
	a = m.M
a:
	bf = m.G1
	Fn249(m, bf+25546, 1951, bf+3523)
	a = m.M
	y = 0
b:
	m.G0 = b + 80
	return y
r:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ap
	bo = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[1])))
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aq {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aq + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = c
	bp = m.G5
	if c != bp {
		goto J
	}
	ar = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 20102
	bq = m.G4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, ar+125025, b+32)
	a = m.M
	bt = m.G5
	as = 0
	H = bt
	I = as
	J = as
	K = 1952
K:
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		L = I
		N = J
		O = K
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		L = I
		N = J
		O = K
		goto h
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	L = I
	N = J
	O = K
h:
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if P == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, P)
	a = m.M
i:
	a8 = m.G1
	Fn249(m, a8+25546, O, a8+3523)
	a = m.M
	n = 0
	o = L
	p = N
s:
	if p == 0 {
		goto j
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a9 {
		goto j
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ba
	if ba != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if o == 0 {
		goto k
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bb {
		goto k
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bc
	if bc != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	Q = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if Q == 0 {
		y = n
		goto b
	}
	bd = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bd {
		y = n
		goto b
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = be
	if be != 0 {
		y = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	y = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q
	ao = q
	goto r
l:
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
	q = z
	goto c
L:
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	an = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741824 <= an {
		q = V
		goto c
	}
	W = an
	z = V
	goto l
M:
	if j == 0 {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto a
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = am
	if am != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
p:
	switch l2 {
	case 0:
		goto N
	case 1:
		goto L
	default:
		goto D
	}
q:
	bi = m.G1
	bj = Fn346(m, l3, l1+l2<<2, b+56, b+64, l2, R, bi+25567)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bj < 0 {
		goto M
	}
	if j != 0 {
		ao = j
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	if ah < 1073741824 {
		W = ah
		z = T
		goto l
	}
	q = T
	goto c
C:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < ag {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = ag + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = S
	goto q
N:
	U = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(U)))
	if ai < 1073741824 {
		W = ai
		z = U
		goto l
	}
	q = U
	goto c
E:
	aj = k + 6745
	goto F
G:
	ak = k + 125320
	goto H
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G16
	bv = m.G1
	if at == bu {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[2])))
	bw = m.G35
	if at != bw {
		goto Q
	}
P:
	av = m.Env.PyDict_Size(m, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if aw <= 1073741823 {
		goto R
	}
	r = c
	Z = 1
	aa = av
t:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	if r != 0 {
		h = r
		aD = Z
		aE = aa
		goto u
	}
	a1 = 0
	a2 = 1952
S:
	v = 0
	w = a1
	x = a2
m:
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a3 == 0 {
		L = v
		N = w
		O = x
		goto h
	}
	H = a3
	I = v
	J = w
	K = x
	goto K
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
	C = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	e = C
	f = C
w:
	bA = Fn415(m, h, aE, b+76, b+68, b+72, aD)
	a = m.M
	switch bA + 1 {
	case 0:
		E = e
		F = f
		G = 1952
		goto T
	case 1:
		goto U
	default:
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+68))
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
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aJ
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if e == aJ {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto o
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aM = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+56))
	if aN == 0 {
		goto V
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if aO != 0 {
		goto W
	}
V:
	bB = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	bC = m.G1
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, bC+65850, b+48)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	u = 1953
d:
	E = D
	F = l
	G = u
T:
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aZ {
		v = E
		w = F
		x = G
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = a0
	if a0 != 0 {
		v = E
		w = F
		x = G
		goto m
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	v = E
	w = F
	x = G
	goto m
x:
	h = i
	aD = ay
	aE = 0
	goto u
Q:
	if au == 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	ay = 0
	i = m.Env.PyObject_VectorcallMethod(m, au, b+56, int32(-2147483647), ay)
	a = m.M
	if i != 0 {
		goto Y
	}
	az = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = az
	a1 = az
	a2 = 1952
	goto S
R:
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + ax
	r = c
	Z = ax
	aa = av
	goto t
e:
	r = A
	Z = 0
	aa = B
	goto t
X:
	bz = m.Env.PyObject_GetIter(m, c)
	a = m.M
	A = bz
	B = 0
	goto e
Y:
	aA = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bx = m.G13
	if aA == bx {
		goto x
	}
	by = m.G14
	if aA == by {
		goto x
	}
	X = m.Env.PyObject_GetIter(m, i)
	a = m.M
	Y = 0
	aB = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aB {
		A = X
		B = Y
		goto e
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aC
	if aC != 0 {
		A = X
		B = Y
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	A = X
	B = Y
	goto e
U:
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		goto y
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	if aV != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
y:
	aW = m.G5
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	if 1073741823 < aX {
		n = aW
		o = e
		p = f
		goto s
	}
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(aY))) = aX + 1
	n = aY
	o = e
	p = f
	goto s
Z:
	u = 1954
	goto d
W:
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[3])))
	d = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ab = 1953
	if d == 0 {
		u = ab
		goto d
	}
	bI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[4])))
	bJ = m.G5
	if s != bJ {
		goto aa
	}
	bK = m.G5
	if d != bK {
		goto f
	}
	t = 1
g:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto z
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
z:
	aT = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aT
	if t == aT {
		e = D
		f = l
		goto w
	}
	bU = m.Env.PyObject_SetItem(m, ao, l, D)
	a = m.M
	if 0 <= bU {
		e = D
		f = l
		goto w
	}
	goto Z
ab:
	bT = m.Env.PyUnicode_Equal(m, d, s)
	a = m.M
	t = base.B2i32(bT != 0)
	goto g
f:
	g = m.Env.PyObject_RichCompare(m, d, s, int32(2))
	a = m.M
	if g == 0 {
		u = ab
		goto d
	}
	bO = m.G18
	if g == bO {
		goto A
	}
	bP = m.G17
	if g == bP {
		goto A
	}
	bQ = m.G5
	if g != bQ {
		goto ac
	}
A:
	bR = m.G18
	ad = base.B2i32(g == bR)
ad:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		goto B
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
B:
	if ad < 0 {
		u = ab
		goto d
	}
	t = ad
	goto g
aa:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G10
	if ac == bL {
		goto f
	}
	bM = m.G26
	if ac != bM {
		goto ae
	}
	if d != s {
		goto f
	}
	t = 1
	goto g
ae:
	bN = m.G27
	if ac != bN {
		goto f
	}
	if d != s {
		goto ab
	}
	t = 1
	goto g
ac:
	bS = m.Env.PyObject_IsTrue(m, g)
	a = m.M
	ad = bS
	goto ad
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, a0, b, a1, D, E, L, a2, a3, i, w, a4, a5, a6, x, N int32
	var f, O, a7, F, a8, q, P, y, a9, ba, bb, Q, R, S, bc, bd int32
	var be, T, c, bf, U, bg, V, bh, bi, d, z, W, bj, G, bk, r int32
	var X, Y, bl, bm, bn, Z, e, bo, bp, H, I, aa, ab, ac, ad, o int32
	var s, ae, af, ag, j, ah, ai, aj, ak, bq, br, A, k, al, am, an int32
	var ao, bs, ap, J, bt, aq, ar, l, t, u, as, at, g, au, av, aw int32
	var ax, ay, az, aA, aB, aC, aD, bu, aE, bv, aF, bw, bx, aG, B, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, h, n, aP, aQ, aR, aS, aT, aU, aV int32
	var aW, p, C, aX, aY, aZ, v int32
	var by int64
	_, _ = a6, bb
	K = 0
	a0 = m.G0
	b = a0 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	a1 = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == K {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto b
	}
	if D == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 125320
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124861, b)
	a = m.M
b:
	aZ = m.G1
	Fn1305(m, aZ+87923, 18, aZ+1336)
	a = m.M
	v = 0
c:
	m.G0 = b + 80
	return v
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		v = p
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aX {
		v = p
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aY
	if aY != 0 {
		v = p
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	v = p
	goto c
a:
	aW = m.G1
	Fn1305(m, aW+87923, 19, aW+1336)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[8])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	V = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if V == 0 {
		goto A
	}
	bh = m.T0[V].(func(*base.Module, int32, int32) int32)(m, f, U)
	a = m.M
	d = bh
B:
	z = 0
	if d == z {
		h = z
		n = c
		goto d
	}
	W = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[6])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[9])))
	bk = *(*int32)(unsafe.Add(a, uint32(G)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bj, G, bk)
	a = m.M
	if r == 0 {
		goto C
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < X {
		e = r
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = X + 1
	e = r
m:
	bo = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bp = m.G12
	if bo == bp {
		goto D
	}
	o = 0
	s = e
	ae = b + 68
	af = -2147483648
E:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = o
	j = Fn1308(m, s, ae, af)
	a = m.M
	if o == ag {
		goto g
	}
	ah = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ah {
		goto g
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ai
	if ai != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
g:
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	if j != 0 {
		goto F
	}
	h = 0
	n = c
d:
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto o
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
o:
	if d == 0 {
		goto h
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto h
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	if h == 0 {
		goto a
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aT {
		goto a
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aU
	if aU != 0 {
		goto a
	}
	aV = h
G:
	m.Env.X_Py_Dealloc(m, aV)
	a = m.M
	goto a
H:
	S = m.Env.PyErr_Occurred(m)
	a = m.M
	if S == 0 {
		goto I
	}
	bc = m.G22
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_GivenExceptionMatches(m, S, bd)
	a = m.M
	if be == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
I:
	T = Fn1307(m, F)
	a = m.M
	if T == 0 {
		goto a
	}
	c = T
	goto f
J:
	if i == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto b
i:
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[6])))
	F = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[7])))
	a8 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a7, F, a8)
	a = m.M
	if q == 0 {
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < P {
		c = q
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 1
	c = q
	goto f
k:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	f = x
	goto i
l:
	a2 = m.G1
	a3 = Fn1346(m, l3, l1+l2<<2, b+64, b+60, l2, D, a2+94045)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if a3 < 0 {
		goto J
	}
	if l2 != 0 {
		f = i
		goto i
	}
	if i != 0 {
		f = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+124861, b+32)
	a = m.M
	goto b
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto l
A:
	bi = m.Env.PyObject_GetAttr(m, f, U)
	a = m.M
	d = bi
	goto B
C:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto M
	}
	bl = m.G22
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, Y, bm)
	a = m.M
	if bn == 0 {
		h = z
		n = c
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	Z = Fn1307(m, G)
	a = m.M
	if Z == 0 {
		h = z
		n = c
		goto d
	}
	e = Z
	goto m
D:
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	I = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aa {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aa + 1
N:
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ab {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ab + 1
O:
	ac = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ac {
		goto p
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ad
	if ad != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	o = I
	s = H
	ae = b + 64
	af = 1
	goto E
F:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G12
	if bq != br {
		goto P
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = al + 1
Q:
	am = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < am {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = am + 1
R:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto q
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	bs = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[10])))
	if ap == 0 {
		goto S
	}
	ar = b + 64
	l = ap
	t = A
	u = k
	as = 2
T:
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < at {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = at + 1
U:
	g = m.Env.PyObject_Vectorcall(m, t, ar, as, l)
	a = m.M
	if u == 0 {
		goto j
	}
	au = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < au {
		goto j
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = av
	if av != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ay {
		goto s
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = az
	if az != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	aA = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	if g == 0 {
		goto a
	}
	bu = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[11])))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if aF == 0 {
		goto V
	}
	bw = m.T0[aF].(func(*base.Module, int32, int32, int32) int32)(m, f, aE, g)
	a = m.M
	aG = bw
W:
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if aG < 0 {
		goto X
	}
	if 1073741823 < B {
		goto v
	}
	aH = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aI = m.G5
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < aJ {
		p = aI
		goto e
	}
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(aK))) = aJ + 1
	p = aK
	goto e
w:
	h = j
	n = aO
	goto d
S:
	aM = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
x:
	aO = A
	goto w
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = d
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bt = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[10])))
	if aq == J {
		aO = c
		goto w
	}
	ar = b + 68
	l = aq
	t = c
	u = J
	as = -2147483647
	goto T
V:
	bx = m.Env.PyObject_SetAttr(m, f, aE, g)
	a = m.M
	aG = bx
	goto W
X:
	if 1073741823 < B {
		goto a
	}
	aL = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL == 0 {
		aV = g
		goto G
	}
	goto a
	goto a
}
func Fn1727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6745
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn1615(m, aW+72100, 256, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124861, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+51400)
	a = m.M
a:
	aE = m.G1
	Fn1615(m, aE+72100, 262, aE+1428)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+72443)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7219
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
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
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6745
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn1615(m, aW+72226, 319, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72443
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124861, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+51400)
	a = m.M
a:
	aE = m.G1
	Fn1615(m, aE+72226, 325, aE+1428)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+72443)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7219
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[18])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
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
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1742(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 69005
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6745
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn1615(m, aW+68888, 477, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 69005
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124861, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+51400)
	a = m.M
a:
	aE = m.G1
	Fn1615(m, aE+68888, 483, aE+1428)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+69005)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7219
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[19])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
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
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1750(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, y, aZ, z, A, Q, B, R, C, S, D, T, a0, a1, U int32
	var a2, V, a3, W, n, X, a4, Y, a5, Z, o, a6, E, a7, F, p int32
	var aa, ab, q, ac, G, H, I, ad, J, ae, a8, af, a9, ag, K, ba int32
	var ah, bb, ai, g, bc, aj, ak, bd, be, bf, d, h, i, j, e, bg int32
	var bh, bi, al, am, an, r, L, bj, bk, bl, ao, ap, bm, bn, c, aq int32
	var ar, N, as, O, bo, f, at, bp, bq, au, av, aw, ax, ay, az, aA int32
	var P, aB, aC, aD, aE, k, aF, aG, aH, aI, aJ, aK, s, aL, aM, aN int32
	var t, br, bs, bt, u, aO, aP, v, aQ, aR, w, aS, aT, x, aU, aV int32
	var aW, l int32
	var aX, bu, bv int64
	_, _, _ = bc, bf, bt
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	y = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bv
	if l3 == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto e
	}
	if z == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6745
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+124861, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aW = m.G1
	Fn1615(m, aW+11350, 594, aW+1428)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto c
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11456
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27635
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124861, b+32)
	a = m.M
	goto e
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+100))
	j = *(*int32)(unsafe.Add(a, uint32(b)+96))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto E
	}
	bg = m.G1
	bh = m.G6
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	m.Env.PyErr_SetString(m, bi, bg+51400)
	a = m.M
a:
	aE = m.G1
	Fn1615(m, aE+11350, 600, aE+1428)
	a = m.M
	k = 0
F:
	if j == 0 {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if i == 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		goto j
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
j:
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aJ {
		goto q
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aK
	if aK != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		l = k
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aL {
		l = k
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aM
	if aM != 0 {
		l = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	l = k
	goto d
k:
	F = 0
	switch l2 + -2 {
	case 0:
		G = F
		H = F
		goto r
	case 1:
		ab = F
		goto s
	case 2:
		goto G
	default:
		goto z
	}
l:
	a0 = m.G1
	a1 = Fn1701(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+11456)
	a = m.M
	if a1 < 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if U != 0 {
		n = U
		goto H
	}
	a2 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < V {
		goto I
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = V + 1
I:
	W = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = W
	n = W
H:
	X = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if X != 0 {
		o = X
		goto J
	}
	a4 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < Y {
		goto K
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = Y + 1
K:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = Z
	o = Z
J:
	if 1 < uint32(l2) {
		d = n
		h = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto p
	}
	E = l2 + 1
	if E == 2 {
		d = n
		h = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+E<<2)))
	if a7 == 0 {
		aN = E
		goto p
	}
	d = n
	h = o
	goto b
m:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto l
n:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto m
o:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto n
y:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto o
r:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ad {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ad + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ae {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ae + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = J
	if G != 0 {
		K = G
		goto R
	}
	a8 = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < af {
		goto S
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = af + 1
S:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ag
	K = ag
R:
	if H != 0 {
		d = K
		h = H
		goto b
	}
	ba = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < ah {
		goto T
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = ah + 1
T:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ai
	d = K
	h = ai
	goto b
s:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ac {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ac + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	G = q
	H = ab
	goto r
G:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aa {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aa + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	ab = p
	goto s
A:
	aj = g + 7219
	goto B
C:
	ak = 2
	goto D
E:
	al = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < al {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = al + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	am = b + 68
	an = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[15])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[16])))
	if L != bj {
		goto X
	}
	ao = 24
Y:
	ap = *(*int32)(unsafe.Add(a, uint32(r+ao)))
	if ap == 0 {
		goto t
	}
	bm = m.T0[ap].(func(*base.Module, int32, int32, int32, int32) int32)(m, r, am, -2147483646, 0)
	a = m.M
	c = bm
Z:
	aq = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aq {
		goto u
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	if ar != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if c == 0 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		O = N
		goto aa
	}
	as = N + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	O = as
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[17])))
	if f == 0 {
		goto ab
	}
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
ac:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[20])))
	au = m.Env.PyObject_VectorcallMethod(m, bq, b+64, int32(-2147483646), f)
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
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ax {
		goto w
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	if ay != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
w:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	if au == 0 {
		goto a
	}
	k = au
	goto F
t:
	bn = m.Env.PyObject_VectorcallDict(m, r, am, int32(-2147483646), int32(0))
	a = m.M
	c = bn
	goto Z
X:
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(L)+85)))
	if bk&8 == 0 {
		goto t
	}
	bl = *(*int32)(unsafe.Add(a, uint32(L)+28))
	ao = bl
	goto Y
ab:
	if 1073741823 < O {
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		aC = P
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto a
	}
	aC = aB
ad:
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1892(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a5, b, S, T, B, C, U, D, V, E, W, a6, a7, X, a8 int32
	var Y, a9, Z, F, aa, n, ab, G, ba, o, bb, bc, bd, p, ac, ad int32
	var q, ae, af, r, ag, H, I, J, ah, be, ai, bf, aj, K, s, ak int32
	var t, u, al, bg, bh, L, bi, i, am, f, bj, an, ao, ap, bk, bl int32
	var bm, v, aq, ar, w, as, at, au, av, bn, bo, bp, aw, d, bq, br int32
	var N, O, ax, ay, az, aA, g, j, aB, aC, aD, c, aE, aF, aG, aH int32
	var P, aI, Q, bs, e, aJ, bt, bu, x, aK, aL, aM, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, R, aV, aW, aX, aY, h, y, aZ, a0, z, a1, a2 int32
	var A, a3, a4, k int32
	var bv, bw int64
	_, _, _ = bd, bj, bm
	l = 0
	a5 = m.G0
	b = a5 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	S = m.G1
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bw
	T = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == l {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto e
	}
	if B == 0 {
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
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12686
	bj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	an = f + 6745
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 1 {
		goto C
	}
	ao = 3
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	if l2 < 1 {
		goto E
	}
	ap = f + 27635
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bk = m.G15
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, f+124861, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto f
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < as {
		goto g
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	if at != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	au = m.G1
	Fn1839(m, au+12662, 87, au+4321)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
h:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a1 {
		goto j
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a2
	if a2 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		k = h
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a3 {
		k = h
		goto c
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a4
	if a4 != 0 {
		k = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	k = h
	goto c
a:
	aY = m.G1
	Fn1839(m, aY+12662, 104, aY+4321)
	a = m.M
	h = 0
	goto h
k:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G12
	if bq == br {
		goto G
	}
	g = 0
	j = d
	aB = b + 84
	aC = -2147483648
H:
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = Fn1834(m, j, aB, aC)
	a = m.M
	if g == aD {
		goto l
	}
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aE {
		goto l
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aF
	if aF != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aG {
		goto q
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aH
	if aH != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		Q = P
		goto I
	}
	aI = P + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aI
	Q = aI
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bs = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[25])))
	if e == 0 {
		goto J
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aJ {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aJ + 1
K:
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[26])))
	x = m.Env.PyObject_VectorcallMethod(m, bu, b+80, int32(-2147483646), e)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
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
	aO = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aO {
		goto t
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if x == 0 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
u:
	aS = m.G5
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if 1073741823 < aT {
		h = aS
		goto h
	}
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(aU))) = aT + 1
	h = aU
	goto h
L:
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		goto M
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, av, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aw = Fn1841(m, L)
	a = m.M
	if aw == 0 {
		goto a
	}
	d = aw
	goto k
d:
	al = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[23])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[24])))
	bi = *(*int32)(unsafe.Add(a, uint32(L)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bh, L, bi)
	a = m.M
	if i == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		d = i
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = am + 1
	d = i
	goto k
m:
	switch l2 + -1 {
	case 0:
		H = 0
		I = l
		goto v
	case 1:
		af = l
		goto w
	case 2:
		goto N
	default:
		goto z
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ad
	if ad != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	a6 = m.G1
	a7 = Fn1887(m, l3, l1+l2<<2, b+80, b+64, l2, B, a6+12686)
	a = m.M
	if a7 < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if X != 0 {
		F = X
		goto O
	}
	a8 = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < Y {
		goto P
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = Y + 1
P:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	F = Z
O:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if aa != 0 {
		G = aa
		goto Q
	}
	n = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	G = n
Q:
	if l2 != 0 {
		t = F
		u = G
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if ba != 0 {
		t = F
		u = G
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 12686
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+124861, b+32)
	a = m.M
	goto e
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto n
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = D
	goto o
y:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	goto p
v:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	if H != 0 {
		K = H
		goto W
	}
	be = m.G5
	ai = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ai {
		goto X
	}
	bf = m.G5
	*(*int32)(unsafe.Add(a, uint32(bf))) = ai + 1
X:
	aj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aj
	K = aj
W:
	if I != 0 {
		t = K
		u = I
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = K
	u = s
	goto d
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ag {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ag + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	H = r
	I = af
	goto v
N:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ae + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	af = q
	goto w
A:
	an = f + 7219
	goto B
C:
	ao = 1
	goto D
E:
	ap = f + 125320
	goto F
G:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ay {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ay + 1
ac:
	az = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < az {
		goto x
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	if aA != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	g = O
	j = N
	aB = b + 80
	aC = 1
	goto H
J:
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		aW = R
		goto ad
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto a
	}
	aW = aV
ad:
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aX
	if aX != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, D, bc, E, F, V, G, W, H, X, I, Y, J, bd, be int32
	var Z, bf, aa, bg, ab, K, ac, bh, ad, bi, ae, L, af, bj, ag, bk int32
	var ah, N, bl, o, bm, bn, bo, p, ai, aj, f, q, ak, al, r, am int32
	var an, ao, s, ap, O, P, Q, R, aq, bp, ar, bq, as, S, br, at int32
	var bs, au, T, bt, av, bu, aw, g, h, i, ax, t, U, ay, bv, az int32
	var aA, d, bw, j, bx, aB, aC, aD, by, bz, bA, u, aE, aF, v, aG int32
	var aH, w, aI, aJ, aK, bB, aL, aM, aN, aO, c, aP, aQ, aR, aS, bC int32
	var x, bD, bE, aT, bF, y, aU, aV, k, aW, aX, aY, aZ, a0, a1, e int32
	var z, a2, a3, A, a4, a5, B, a6, a7, C, a8, a9, l int32
	var ba, bG, bH, n int64
	_, _, _, _ = bo, bw, bx, bA
	bb = m.G0
	b = bb - 112
	m.G0 = b
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ba
	D = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bH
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 50482
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 6745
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
	aD = j + 27635
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, j+124861, b)
	a = m.M
b:
	u = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if u == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if v == 0 {
		goto g
	}
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aG {
		goto g
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aH
	if aH != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if w == 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto h
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aK = m.G1
	Fn2093(m, aK+50462, 610, aK+4405)
	a = m.M
	l = 0
c:
	m.G0 = b + 112
	return l
a:
	z = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if z == 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto i
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if A == 0 {
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto j
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
j:
	B = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if B == 0 {
		goto k
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a6 {
		goto k
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a7
	if a7 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if C == 0 {
		l = e
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a8 {
		l = e
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a9
	if a9 != 0 {
		l = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	l = e
	goto c
r:
	m.Env.X_Py_Dealloc(m, a0)
	a = m.M
	e = a1
	goto a
l:
	aW = m.G1
	Fn2093(m, aW+50462, 610, aW+4405)
	a = m.M
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aX {
		e = 0
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	aZ = 0
	if aY != 0 {
		e = aZ
		goto a
	}
	a0 = k
	a1 = aZ
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = U
	aP = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aP {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aP + 1
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	aQ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aQ {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + 1
G:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aR + 1
H:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i
	aS = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aS {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aS + 1
I:
	bC = m.G2
	x = m.G1
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[32])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[33])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[34])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[35])))
	y = Fn2220(m, bD, bC+1040, bE, c, aT, aT, bF)
	a = m.M
	if y == 0 {
		k = c
		goto l
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		e = y
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV == 0 {
		a0 = c
		a1 = y
		goto r
	}
	e = y
	goto a
t:
	bB = *(*int32)(unsafe.Add(a, uint32(t)+152))
	aL = m.T0[bB].(func(*base.Module, int32, int32) int32)(m, t, 0)
	a = m.M
	if aL != 0 {
		c = aL
		goto s
	}
	aM = m.G5
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < aN {
		k = aM
		goto l
	}
	aO = m.G5
	*(*int32)(unsafe.Add(a, uint32(aO))) = aN + 1
	k = aO
	goto l
d:
	ax = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[30])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[31])))
	if ay < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bv != 44 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[31]))) = aA
	d = *(*int32)(unsafe.Add(a, uint32(az+968340+aA<<2)+1336))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 0
	n = 0
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	bw = m.Env.PyObject_Init(m, d, t)
	a = m.M
	m.Env.PyObject_GC_Track(m, d)
	a = m.M
	c = d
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
	p = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if p == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
n:
	J = 0
	bd = m.G1
	be = Fn2196(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bd+50482, J)
	a = m.M
	if be < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	bf = m.G17
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto L
	}
	bg = m.G17
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
L:
	ab = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bh = m.G18
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad {
		goto N
	}
	bi = m.G18
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad + 1
N:
	ae = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bj = m.G18
	ag = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ag {
		goto P
	}
	bk = m.G18
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag + 1
P:
	ah = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ah
	N = ah
O:
	if l2 != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bl != 0 {
		g = L
		h = K
		i = N
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 50482
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 125320
	bm = m.G15
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, o+124861, b+32)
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
	bp = m.G17
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ar {
		goto W
	}
	bq = m.G17
	*(*int32)(unsafe.Add(a, uint32(bq))) = ar + 1
W:
	as = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	br = m.G18
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < at {
		goto Y
	}
	bs = m.G18
	*(*int32)(unsafe.Add(a, uint32(bs))) = at + 1
Y:
	au = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		g = T
		h = S
		i = Q
		goto d
	}
	bt = m.G18
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto Z
	}
	bu = m.G18
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
Z:
	aw = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aw
	g = T
	h = S
	i = aw
	goto d
v:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ap {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ap + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = s
	O = ao
	P = s
	Q = an
	goto u
w:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	am = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < am {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = am + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = r
	an = al
	ao = r
	goto v
J:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = q
	al = q
	goto w
z:
	aB = j + 7219
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 125320
	goto E
}
func Fn3619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[37])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27635
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+124861, b)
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
	Fn3457(m, a3+100918, 217, a3+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 100969
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27635
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+124861, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38])))
	T = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[39])))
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
	Fn3438(m, A)
	a = m.M
	Fn3438(m, C)
	a = m.M
	Fn3438(m, D)
	a = m.M
	Fn3438(m, B)
	a = m.M
	aT = m.G1
	Fn3457(m, aT+100918, E, aT+4472)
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
	bc = Fn3584(m, l3, aa, b+56, P, b+72, l2, x, bb+100969, P)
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
	a7 = Fn3584(m, l3, aa, b+56, L, b+72, l2, x, a6+100969, L)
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
	bk = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, am, bl)
	a = m.M
	if bm == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	an = Fn3476(m, T)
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
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[40])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[41])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[41])))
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
	c = Fn3620(m, g, k)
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
	bw = m.G18
	if c == bw {
		goto u
	}
	bx = m.G17
	if c == bx {
		goto u
	}
	by = m.G5
	if c != by {
		goto V
	}
u:
	bz = m.G18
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
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[42])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[42])))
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
	bI = m.G17
	bJ = m.G18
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
func Fn3673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a1, b, a2, F, G, V, H, a3, a4, o, w, a5, a6, a7, x int32
	var W, r, I, d, a8, X, a9, Y, ba, y, bb, bc, bd, Z, aa, be int32
	var i, ab, ac, bf, bg, ad, j, ae, J, af, ag, ah, ai, aj, ak, bh int32
	var bi, k, al, K, am, an, ao, ap, aq, ar, bj, bk, bl, bm, bn, bo int32
	var bp, g, as, at, au, bq, br, av, aw, ax, z, bs, ay, bt, A, B int32
	var L, C, az, D, c, s, l, h, bu, bv, aA, bw, N, aB, O, aC int32
	var P, aD, Q, aE, aF, bx, by, bz, aG, aH, aI, aJ, R, S, q, aK int32
	var aL, bA, bB, p, bC, T, bD, bE, aM, aN, t, u, aO, aP, aQ, e int32
	var f, aR, aS, aT, aU, aV, aW, aX, n, E, aY, aZ, a0, v int32
	var bF int64
	_, _, _ = a7, bd, bn
	U = 0
	a1 = m.G0
	b = a1 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = U
	a2 = m.G1
	bF = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == U {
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
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 22627
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 125320
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+124861, b+16)
	a = m.M
b:
	a0 = m.G1
	Fn3457(m, a0+22573, 470, a0+4472)
	a = m.M
	v = 0
e:
	m.G0 = b + 80
	return v
c:
	E = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if E == 0 {
		v = n
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aY {
		v = n
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aZ
	if aZ != 0 {
		v = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	v = n
	goto e
d:
	aX = m.G1
	Fn3457(m, aX+22573, 477, aX+4472)
	a = m.M
	n = I
	goto c
o:
	if i == 0 {
		goto p
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ab {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ab + 1
C:
	ac = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[45])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = i
	ad = 0
	j = m.Env.PyObject_VectorcallMethod(m, bg, b+72, int32(-2147483646), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ae {
		goto g
	}
	J = ae + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		ag = J
		goto D
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < af {
		goto g
	}
	ag = af
D:
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ah
	if ah != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
g:
	ai = 0
	if j == ai {
		e = ai
		f = ad
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aj {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aj + 1
E:
	ak = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[44])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = j
	k = m.Env.PyObject_VectorcallMethod(m, bi, b+72, int32(-2147483646), int32(0))
	a = m.M
	al = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < al {
		goto h
	}
	K = al + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		an = K
		goto F
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < am {
		goto h
	}
	an = am
F:
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ao
	if ao != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	if k == 0 {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+56))
	if aq == 0 {
		goto G
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar != 0 {
		goto H
	}
G:
	bj = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+65850, b)
	a = m.M
	e = k
	f = 0
a:
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	if aS != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if e == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	if f == 0 {
		goto d
	}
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
I:
	be = m.Env.PyObject_GetAttr(m, r, X)
	a = m.M
	i = be
	goto o
J:
	if o == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < Z {
		goto b
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aa
	if aa != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto b
j:
	I = 0
	d = m.Env.PyList_New(m, I)
	a = m.M
	if d == I {
		goto d
	}
	a8 = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[47])))
	a9 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(a9)+72))
	if Y == 0 {
		goto I
	}
	ba = m.T0[Y].(func(*base.Module, int32, int32) int32)(m, r, X)
	a = m.M
	i = ba
	goto o
m:
	if l2 != 1 {
		goto B
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = x
	r = x
	goto j
n:
	H = 0
	a3 = m.G1
	a4 = Fn3584(m, l3, l1+l2<<2, b+72, H, b+68, l2, F, a3+22627, H)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if a4 < H {
		goto J
	}
	if l2 != 0 {
		r = o
		goto j
	}
	if o != 0 {
		r = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 22627
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 125320
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, w+124861, b+48)
	a = m.M
	goto b
A:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = G
	goto n
p:
	aQ = 0
	e = aQ
	f = aQ
	goto a
H:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[48])))
	g = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, k, bp)
	a = m.M
	if g == 0 {
		e = k
		f = 0
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
r:
	au = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bq = m.G14
	if au == bq {
		goto M
	}
	br = m.G13
	if au != br {
		goto N
	}
M:
	av = *(*int32)(unsafe.Add(a, uint32(g)))
	if av <= 1073741823 {
		goto O
	}
	D = 0
	c = g
	s = 0
k:
	l = D
	h = 0
s:
	if s != 0 {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G14
	aA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bu != bv {
		goto Q
	}
	if aA <= l {
		goto f
	}
	bw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(bw+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(N)))
	if aB < 1073741824 {
		P = N
		aD = aB
		goto t
	}
	Q = N
u:
	S = l + 1
	q = Q
R:
	if h == 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		goto l
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
l:
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[44])))
	p = m.Env.PyNumber_Add(m, bB, q)
	a = m.M
	if p != 0 {
		goto S
	}
	t = q
	u = 0
v:
	aO = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aO {
		e = c
		f = u
		goto a
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aP
	if aP != 0 {
		e = c
		f = u
		goto a
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	e = c
	f = u
	goto a
w:
	if 1073741823 < L {
		D = A
		c = B
		s = C
		goto k
	}
	az = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = az
	if az != 0 {
		D = A
		c = B
		s = C
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	D = A
	c = B
	s = C
	goto k
N:
	z = m.Env.PyObject_GetIter(m, g)
	a = m.M
	if z != 0 {
		goto T
	}
	e = 0
	f = g
	goto a
O:
	aw = av + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = aw
	ax = 0
	A = ax
	B = g
	L = aw
	C = ax
	goto w
T:
	bs = *(*int32)(unsafe.Add(a, uint32(z)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+112))
	if ay == 0 {
		e = z
		f = g
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(g)))
	A = -1
	B = z
	L = bt
	C = ay
	goto w
x:
	t = q
	u = p
	goto v
U:
	R = 0
	if h == R {
		e = c
		f = R
		goto a
	}
	t = h
	u = R
	goto v
f:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	if h != 0 {
		goto V
	}
	n = d
	goto c
P:
	aE = m.T0[s].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aE != 0 {
		S = l
		q = aE
		goto R
	}
	aF = m.Env.PyErr_Occurred(m)
	a = m.M
	if aF == 0 {
		goto f
	}
	bx = m.G25
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn3495(m, aF, by)
	a = m.M
	if bz == 0 {
		goto U
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
t:
	*(*int32)(unsafe.Add(a, uint32(P))) = aD + 1
	Q = P
	goto u
Q:
	if aA <= l {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+16+l<<2)))
	aC = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aC {
		Q = O
		goto u
	}
	P = O
	aD = aC
	goto t
V:
	aI = *(*int32)(unsafe.Add(a, uint32(h)))
	if !(aI <= 1073741823) {
		n = d
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aJ
	if aJ != 0 {
		n = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	n = d
	goto c
S:
	bC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(bC <= T) {
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = T + 1
		bD = *(*int32)(unsafe.Add(a, uint32(d)+12))
		*(*int32)(unsafe.Add(a, uint32(bD+T<<2))) = p
		l = S
		h = q
		goto s
	}
	bE = m.Env.PyList_Append(m, d, p)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		goto z
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
z:
	if bE == 0 {
		l = S
		h = q
		goto s
	}
	goto x
	goto x
}
func Fn3735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[51])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52982
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = k + 6745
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
	aD = k + 27635
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, k+124861, b)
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
	Fn3457(m, aK+52969, 1081, aK+4472)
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
	Fn3457(m, aV+52969, 1081, aV+4472)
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
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[54])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[56])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[57])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58])))
	y = Fn3596(m, bC, bB+1819, bD, d, bE, bF, bG)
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
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[52])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[53])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 56 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[53]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+977316+aA<<2)+3788))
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
	bd = Fn3584(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+52982, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G18
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G18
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
	bi = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G17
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+124861, b+32)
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
	bo = m.G18
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G18
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G18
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
	bs = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G17
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G17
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
	aB = k + 7219
	goto A
B:
	aC = 1
	goto C
D:
	aD = k + 125320
	goto E
}
func Fn3764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[60])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27635
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124861, b)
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
	Fn3457(m, aQ+45857, 1395, aQ+4472)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 45870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+124861, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[47])))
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
	Fn3457(m, aB+45857, f, aB+4472)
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
	aZ = Fn3584(m, l3, T, b+64, K, b+56, l2, t, aY+45870, K)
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
	aU = Fn3584(m, l3, T, b+64, H, b+56, l2, t, aT+45870, H)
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
	Fn3457(m, aC+45857, 1401, aC+4472)
	a = m.M
	aD = 0
	p = aD
	q = aD
	goto n
D:
	a9 = m.G18
	if d == a9 {
		goto q
	}
	ba = m.G17
	if d == ba {
		goto q
	}
	bb = m.G5
	if d != bb {
		goto M
	}
q:
	bc = m.G18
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[61])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[62])))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bg = m.G27
	if bf != bg {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
S:
	l = 1401
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[63])))
	n = Fn3668(m, b+76, bi)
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
	bj = m.G9
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	o = Fn3468(m, bk, b+68, -2147483647, x)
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
	Fn3505(m, o, k, k, k)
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
	ai = Fn3608(m, w, be)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[64])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[61])))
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
func Fn3771(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, aO, b, aP, C, D, J, E, aQ, aR, i, v, aS, aT, aU, w int32
	var K, d, L, N, aV, aW, f, O, P, x, aX, aY, aZ, Q, R, a0 int32
	var a1, a2, a3, S, T, U, V, F, a4, a5, y, a6, a7, q, G, W int32
	var X, Y, a8, a9, n, ba, bb, c, r, Z, aa, ab, bc, bd, ac, ad int32
	var ae, e, be, bf, o, j, af, ag, ah, ai, bg, bh, aj, bi, H, bj int32
	var ak, al, k, s, t, am, an, ao, ap, aq, ar, as, at, au, av, aw int32
	var ax, ay, g, l, az, aA, aB, aC, aD, z, aE, aF, A, aG, aH, aI int32
	var aJ, p, aK, h, B, aL, aM, aN, u int32
	var bk int64
	_, _ = aU, aZ
	I = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = I
	aP = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bk
	if l3 == I {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C < 0 {
		goto a
	}
	if C == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 53196
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+124861, b)
	a = m.M
a:
	aN = m.G1
	Fn3457(m, aN+53183, 1465, aN+4472)
	a = m.M
	u = 0
f:
	m.G0 = b + 80
	return u
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if B == 0 {
		u = h
		goto f
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aL {
		u = h
		goto f
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aM
	if aM != 0 {
		u = h
		goto f
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	u = h
	goto f
b:
	aK = m.G1
	Fn3457(m, aK+53183, p, aK+4472)
	a = m.M
	h = 0
	goto c
z:
	a0 = m.G18
	if f == a0 {
		goto l
	}
	a1 = m.G17
	if f == a1 {
		goto l
	}
	a2 = m.G5
	if f != a2 {
		goto A
	}
l:
	a3 = m.G18
	T = base.B2i32(f == a3)
B:
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < U {
		goto m
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = V
	if V != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if T != 0 {
		goto C
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = F
	a4 = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	y = 1468
	a6 = m.G9
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = Fn3468(m, a7, b+68, -2147483647, F)
	a = m.M
	if q == F {
		p = y
		goto b
	}
	G = 0
	Fn3505(m, q, G, G, G)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < W {
		p = y
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = X
	if X != 0 {
		p = y
		goto b
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	p = y
	goto b
D:
	if i == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = R
	if R != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
g:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < L {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = L + 1
E:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = N
	aV = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	f = m.Env.PyObject_VectorcallMethod(m, aW, b+64, int32(-2147483647), N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		goto n
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	if f != 0 {
		goto z
	}
	p = 1467
	goto b
j:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	d = w
	goto g
k:
	E = 0
	aQ = m.G1
	aR = Fn3584(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aQ+53196, E)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < E {
		goto D
	}
	if l2 != 0 {
		d = i
		goto g
	}
	if i != 0 {
		d = i
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 53196
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+124861, b+32)
	a = m.M
	goto a
x:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = D
	goto k
o:
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto p
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
p:
	aJ = m.G1
	Fn3457(m, aJ+53183, aG, aJ+4472)
	a = m.M
	h = 0
	goto c
A:
	S = m.Env.PyObject_IsTrue(m, f)
	a = m.M
	if 0 <= S {
		T = S
		goto B
	}
	A = f
	aG = 1467
	goto o
C:
	Y = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[67])))
	n = Fn3452(m, a9, b+64, 1)
	a = m.M
	if n == 0 {
		p = 1469
		goto b
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[66])))
	c = Fn3454(m, n, bb)
	a = m.M
	if c == 0 {
		A = n
		aG = 1469
		goto o
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	if r == 1073741823 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto q
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
q:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ab + 1
H:
	bc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bd = m.G27
	if bc != bd {
		goto I
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		e = d
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
	e = d
r:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G12
	if be != bf {
		goto J
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < af {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = af + 1
K:
	ag = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ag {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ag + 1
L:
	ah = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ah {
		goto s
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	if ai != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	bg = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[68])))
	if aj == 0 {
		goto M
	}
	al = b + 64
	k = aj
	s = o
	t = j
	am = 2
N:
	an = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = an + 1
O:
	ao = m.Env.PyObject_Vectorcall(m, s, al, am, k)
	a = m.M
	if t == 0 {
		goto i
	}
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ap {
		goto i
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aq
	if aq != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
i:
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
t:
	at = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
u:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < av {
		goto v
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aw
	if aw != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
v:
	if ao == 0 {
		goto d
	}
	z = ao
P:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		h = z
		goto c
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		h = z
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = z
	goto c
d:
	aD = m.G1
	Fn3457(m, aD+53183, 1470, aD+4472)
	a = m.M
	z = 0
	goto P
e:
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto w
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aA
	if aA != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
w:
	if g == 0 {
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto d
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto d
I:
	ad = 0
	ae = m.Env.PyObject_Str(m, d)
	a = m.M
	if ae == ad {
		g = ad
		l = c
		goto e
	}
	e = ae
	goto r
Q:
	g = e
	l = c
	goto e
M:
	ax = *(*int32)(unsafe.Add(a, uint32(j)))
	if ax <= 1073741823 {
		goto R
	}
	g = e
	l = o
	goto e
J:
	bi = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[68])))
	if ak == H {
		goto Q
	}
	al = b + 68
	k = ak
	s = c
	t = H
	am = -2147483647
	goto N
R:
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ay
	if ay != 0 {
		g = e
		l = o
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	g = e
	l = o
	goto e
}
func Fn3773(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ba, N, O, i, r, y, P, Q, z, bb, bc, R, S, T int32
	var A, B, C, U, V, D, W, E, bd, X, Y, be, bf, F, Z, G int32
	var aa, ab, bg, bh, l, ac, ad, ae, af, ag, ah, ai, aj, s, ak, t int32
	var bi, bj, bk, j, al, bl, H, bm, n, am, an, bn, bo, bp, ao, c int32
	var bq, ap, br, aq, bs, bt, e, I, bu, u, bv, bw, bx, ar, f, as int32
	var at, au, by, bz, bA, av, o, aw, ax, bB, bC, J, K, ay, az, aA int32
	var aB, p, k, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, g, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, aZ int32
	var v, a0, a1, a2, a3, w, bD, bE, bF, x, a4, a5, a6, a7, a8 int32
	var bG int64
	_, _ = bk, bF
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ba = m.G1
	N = 1
	if N < l2 {
		goto v
	}
	O = N
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, O+-1)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	if l2 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
x:
	Q = 1
	if l2 < Q {
		goto z
	}
	z = Q
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto B
	}
	R = 2
	S = l1 + l2<<(uint(R)%32)
	T = z << (uint(R) % 32)
	A = b + 64 + T
	B = 0
C:
	C = B << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto D
	}
	D = A + 4
	W = V
	E = b + 52 + T
E:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if bd == U {
		goto F
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != 0 {
		D = D + X
		W = Y
		E = E + X
		goto E
	}
D:
	be = m.G1
	bf = Fn3585(m, U, b+64, A, b+56, be+87172)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	}
k:
	ab = B + 1
	if ab != r {
		B = ab
		goto C
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		j = l
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto I
	}
	ad = l2
	ae = ac
J:
	if l == 0 {
		goto l
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto J
	}
	ah = af
I:
	if uint32(l2+6) < 7 {
		j = l
		goto d
	}
	ai = ah + -1
K:
	if l == 0 {
		goto l
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto K
	}
	j = l
d:
	al = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[38])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if n == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	c = n
m:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto M
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, j, ap)
	a = m.M
	e = bs
N:
	I = 0
	if e != 0 {
		goto O
	}
	g = 0
	h = I
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aT = 1496
	if h == 0 {
		d = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		d = aT
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 1496
	if aV != 0 {
		d = aW
		goto a
	}
	aX = aW
	aY = h
P:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aX
a:
	aZ = m.G1
	Fn3457(m, aZ+87038, d, aZ+4472)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	m.G0 = b + 80
	return 0
v:
	O = l2
	goto w
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = m.G1
	Fn3457(m, a8+87038, 1494, a8+4472)
	a = m.M
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+124861, b+32)
	a = m.M
	goto c
j:
	if l2 < 1 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	j = s
	goto d
z:
	z = l2
	goto A
B:
	bg = m.G1
	bh = Fn3587(m, l3, b+64, b+52, z, r, bg+87172, 1)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto H
G:
	G = *(*int32)(unsafe.Add(a, uint32(S+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
F:
	F = *(*int32)(unsafe.Add(a, uint32(S+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+124861, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1495
	goto a
p:
	ao = Fn3476(m, H)
	a = m.M
	if ao != 0 {
		c = ao
		goto m
	}
	d = 1495
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bt = m.Env.PyObject_GetAttr(m, j, ap)
	a = m.M
	e = bt
	goto N
O:
	bu = m.G1
	u = m.Env.PyObject_Repr(m, e)
	a = m.M
	if u == 0 {
		g = e
		h = I
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[62])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G27
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn3608(m, u, bv)
	a = m.M
	if ar == 0 {
		g = e
		h = I
		goto e
	}
	f = ar
V:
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
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn3675(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
	a = m.M
	if o == 0 {
		g = 0
		h = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G12
	if bB == bC {
		goto W
	}
	p = c
	k = 0
	aC = b + 60
	aD = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	q = Fn3468(m, p, aC, aD, aE)
	a = m.M
	if k == aE {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aL = 1495
	if q == 0 {
		d = aL
		goto a
	}
	L = 0
	Fn3505(m, q, L, L, L)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		d = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	aO = 1495
	if aN != 0 {
		d = aO
		goto a
	}
	aX = aO
	aY = q
	goto P
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = J
	k = K
	aC = b + 56
	aD = 2
	goto X
}
func Fn3774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a9, b, ba, N, O, i, r, y, P, Q, z, bb, bc, R, S, T int32
	var A, B, C, U, V, D, W, E, bd, X, Y, be, bf, F, Z, G int32
	var aa, ab, bg, bh, l, ac, ad, ae, af, ag, ah, ai, aj, s, ak, t int32
	var bi, bj, bk, j, al, bl, H, bm, n, am, an, bn, bo, bp, ao, c int32
	var bq, ap, br, aq, bs, bt, e, I, bu, u, bv, bw, bx, ar, f, as int32
	var at, au, by, bz, bA, av, o, aw, ax, bB, bC, J, K, ay, az, aA int32
	var aB, p, k, aC, aD, aE, q, aF, aG, aH, aI, aJ, aK, aL, L, aM int32
	var aN, aO, g, h, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, d, aZ int32
	var v, a0, a1, a2, a3, w, bD, bE, bF, x, a4, a5, a6, a7, a8 int32
	var bG int64
	_, _ = bk, bF
	a9 = m.G0
	b = a9 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
	ba = m.G1
	N = 1
	if N < l2 {
		goto v
	}
	O = N
w:
	i = m.Env.PyTuple_FromArray(m, l1+4, O+-1)
	a = m.M
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bG
	if l3 == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto c
	}
	if r == 0 {
		goto j
	}
	if l2 == 0 {
		goto x
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < P {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = P + 1
y:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
x:
	Q = 1
	if l2 < Q {
		goto z
	}
	z = Q
A:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+87)))
	if bc&4 == 0 {
		goto B
	}
	R = 2
	S = l1 + l2<<(uint(R)%32)
	T = z << (uint(R) % 32)
	A = b + 64 + T
	B = 0
C:
	C = B << 2
	U = *(*int32)(unsafe.Add(a, uint32(l3+16+C)))
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	if V == 0 {
		goto D
	}
	D = A + 4
	W = V
	E = b + 52 + T
E:
	bd = *(*int32)(unsafe.Add(a, uint32(W)))
	if bd == U {
		goto F
	}
	X = 4
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if Y != 0 {
		D = D + X
		W = Y
		E = E + X
		goto E
	}
D:
	be = m.G1
	bf = Fn3585(m, U, b+64, A, b+56, be+87172)
	a = m.M
	switch bf + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto G
	}
k:
	ab = B + 1
	if ab != r {
		B = ab
		goto C
	}
H:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if 0 < l2 {
		j = l
		goto d
	}
	ac = (1 - l2) & 7
	if ac == 0 {
		ah = l2
		goto I
	}
	ad = l2
	ae = ac
J:
	if l == 0 {
		goto l
	}
	af = ad + 1
	ag = ae + -1
	if ag != 0 {
		ad = af
		ae = ag
		goto J
	}
	ah = af
I:
	if uint32(l2+6) < 7 {
		j = l
		goto d
	}
	ai = ah + -1
K:
	if l == 0 {
		goto l
	}
	aj = ai + 8
	if aj != 0 {
		ai = aj
		goto K
	}
	j = l
d:
	al = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[38])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[71])))
	bm = *(*int32)(unsafe.Add(a, uint32(H)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, bl, H, bm)
	a = m.M
	if n == 0 {
		goto L
	}
	am = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < am {
		c = n
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = am + 1
	c = n
m:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[72])))
	br = *(*int32)(unsafe.Add(a, uint32(j)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if aq == 0 {
		goto M
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, j, ap)
	a = m.M
	e = bs
N:
	I = 0
	if e != 0 {
		goto O
	}
	g = 0
	h = I
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		goto n
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if g == 0 {
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto f
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
f:
	aT = 1508
	if h == 0 {
		d = aT
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aU {
		d = aT
		goto a
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aV
	aW = 1508
	if aV != 0 {
		d = aW
		goto a
	}
	aX = aW
	aY = h
P:
	m.Env.X_Py_Dealloc(m, aY)
	a = m.M
	d = aX
a:
	aZ = m.G1
	Fn3457(m, aZ+87064, d, aZ+4472)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	m.G0 = b + 80
	return 0
v:
	O = l2
	goto w
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a6 {
		goto o
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	if a7 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
o:
	a8 = m.G1
	Fn3457(m, a8+87064, 1506, a8+4472)
	a = m.M
	goto h
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if x == 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a4 {
		goto b
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a5
	if a5 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 125320
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+124861, b+32)
	a = m.M
	goto c
j:
	if l2 < 1 {
		goto Q
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ak {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = ak + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = s
	j = s
	goto d
z:
	z = l2
	goto A
B:
	bg = m.G1
	bh = Fn3587(m, l3, b+64, b+52, z, r, bg+87172, 1)
	a = m.M
	if bh < 0 {
		goto c
	}
	goto H
G:
	G = *(*int32)(unsafe.Add(a, uint32(S+C)))
	aa = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aa {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aa + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	goto k
F:
	F = *(*int32)(unsafe.Add(a, uint32(S+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Z {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Z + 1
T:
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	goto k
Q:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 125320
	bi = m.G15
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+124861, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1507
	goto a
p:
	ao = Fn3476(m, H)
	a = m.M
	if ao != 0 {
		c = ao
		goto m
	}
	d = 1507
	goto a
U:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto p
M:
	bt = m.Env.PyObject_GetAttr(m, j, ap)
	a = m.M
	e = bt
	goto N
O:
	bu = m.G1
	u = m.Env.PyObject_Repr(m, e)
	a = m.M
	if u == 0 {
		g = e
		h = I
		goto e
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[62])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G27
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn3608(m, u, bv)
	a = m.M
	if ar == 0 {
		g = e
		h = I
		goto e
	}
	f = ar
V:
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
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn3675(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
	a = m.M
	if o == 0 {
		g = 0
		h = f
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aw {
		goto r
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	if ax != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
r:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bC = m.G12
	if bB == bC {
		goto W
	}
	p = c
	k = 0
	aC = b + 60
	aD = -2147483647
X:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	aE = 0
	q = Fn3468(m, p, aC, aD, aE)
	a = m.M
	if k == aE {
		goto i
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aF {
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	if aG != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	aH = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aH {
		goto s
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aI
	if aI != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
s:
	aJ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aJ {
		goto t
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aK
	if aK != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
t:
	aL = 1507
	if q == 0 {
		d = aL
		goto a
	}
	L = 0
	Fn3505(m, q, L, L, L)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aM {
		d = aL
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aN
	aO = 1507
	if aN != 0 {
		d = aO
		goto a
	}
	aX = aO
	aY = q
	goto P
W:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ay {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ay + 1
Y:
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < az {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = az + 1
Z:
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto u
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	p = J
	k = K
	aC = b + 56
	aD = 2
	goto X
}
func Fn4088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[77])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52982
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 6745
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
	aD = j + 27635
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, j+124861, b)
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
	Fn3936(m, aK+52936, 343, aK+2454)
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
	Fn3936(m, aV+52936, 343, aV+2454)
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
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[80])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[81])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[82])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[83])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[84])))
	y = Fn4043(m, bC, bB+2089, bD, d, bE, bF, bG)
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
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[78])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[79])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 52 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[79]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+982100+aA<<2)+1540))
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
	bd = Fn4020(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+52982, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G18
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G18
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
	bi = m.G17
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G17
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G17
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52982
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 7219
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 125320
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+124861, b+32)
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
	bo = m.G18
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G18
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G18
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
	bs = m.G17
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G17
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G17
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
	aB = j + 7219
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 125320
	goto E
}
func Fn4330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aO, b, J, aP, s, K, z, L, A, N, aQ, aR, B, O, C, P int32
	var t, aS, aT, aU, aV, aW, Q, D, E, R, aX, S, T, F, l, n int32
	var aY, aZ, a0, a1, U, a2, c, e, a3, V, a4, W, a5, f, X, a6 int32
	var a7, Y, Z, aa, ab, ac, ad, a8, a9, ba, G, ae, H, bb, af, bc int32
	var g, ag, bd, be, ah, ai, aj, ak, al, bf, u, bg, bh, am, bi, h int32
	var an, bj, bk, ao, ap, aq, ar, as, at, o, p, au, av, bl, bm, aw int32
	var ax, ay, az, aA, aB, aC, d, aD, I, aE, i, j, aF, aG, k, v int32
	var aH, aI, q, w, bn, bo, bp, x, aJ, aK, y, aL, aM, aN, r int32
	var bq int64
	_, _ = aU, bp
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	J = m.G1
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bq = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[86])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bq
	if l3 == 0 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto j
	}
	K = l1 + l2<<2
	switch l2 {
	case 0:
		goto u
	case 1:
		goto k
	case 2:
		goto v
	default:
	}
w:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 61870
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27635
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+124861, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto h
	}
	aL = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aL {
		goto h
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aM
	if aM != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aN = m.G1
	Fn4121(m, aN+61854, 1255, aN+3506)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aJ {
		goto d
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aK
	if aK != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 61870
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bn = m.G15
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+124861, b+32)
	a = m.M
	goto c
x:
	q = l + 2
	goto b
y:
	q = l + 3
	goto b
f:
	a2 = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(b)+56))
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if e != a3 {
		goto z
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = V + 1
A:
	a4 = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[88])))
	if f == 0 {
		ad = c
		goto B
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < X {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
C:
	a6 = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[89])))
	Y = m.Env.PyObject_VectorcallMethod(m, a7, b+64, int32(-2147483645), f)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto l
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aa
	if aa != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
l:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ab {
		goto m
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	if ac != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if Y != 0 {
		i = Y
		j = c
		goto g
	}
	ad = 0
B:
	o = 1257
	p = ad
D:
	if p == 0 {
		d = o
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		d = o
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = av
	if av == 0 {
		aB = o
		aC = p
		goto n
	}
	d = o
a:
	aD = m.G1
	Fn4121(m, aD+61854, d, aD+3506)
	a = m.M
	I = 0
	aE = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if aE == I {
		k = I
		goto i
	}
	i = I
	j = aE
g:
	aF = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aF {
		k = i
		goto i
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aG
	if aG != 0 {
		k = i
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	k = i
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		r = k
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aH {
		r = k
		goto e
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aI
	if aI != 0 {
		r = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	r = k
	goto e
o:
	Q = (2 - l2) & 3
	if Q == 0 {
		F = l2
		goto E
	}
	D = l2
	E = b + 56 + l2<<2
	R = Q
F:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		q = D
		goto b
	}
	S = D + 1
	T = R + -1
	if T != 0 {
		D = S
		E = E + 4
		R = T
		goto F
	}
	F = S
E:
	if uint32(l2+1) < 3 {
		goto f
	}
	l = F
	n = b + 56 + F<<2
G:
	aY = *(*int32)(unsafe.Add(a, uint32(n)))
	if aY == 0 {
		q = l
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if aZ != 0 {
		goto H
	}
	q = l + 1
	goto b
u:
	aV = m.G1
	aW = Fn4214(m, l3, K, b+64, b+56, l2, s, aV+61870)
	a = m.M
	if aW < 0 {
		goto c
	}
	goto o
j:
	if l2 != 2 {
		goto w
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < N {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = N + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aQ = m.G1
	aR = Fn4214(m, l3, K, b+64, b+56, l2, s, aQ+61870)
	a = m.M
	if aR < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto o
v:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < L {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = L + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto k
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if a0 == 0 {
		goto x
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(n+12)))
	if a1 == 0 {
		goto y
	}
	U = l + 4
	if U != 2 {
		l = U
		n = n + 16
		goto G
	}
	goto f
n:
	m.Env.X_Py_Dealloc(m, aC)
	a = m.M
	d = aB
	goto a
M:
	if H <= 1073741823 {
		goto N
	}
	d = 1259
	goto a
O:
	if 1073741823 < u {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	aw = m.Env.PyObject_VectorcallMethod(m, bm, b+64, int32(-2147483646), int32(0))
	a = m.M
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ax {
		goto p
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ay
	if ay != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if aw != 0 {
		i = aw
		j = c
		goto g
	}
	d = 1262
	goto a
z:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[91])))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	if e != ba {
		goto Q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < G {
		H = G
		goto R
	}
	ae = G + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ae
	H = ae
R:
	bb = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	af = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	g = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	if g == 0 {
		goto M
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ag + 1
S:
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[89])))
	ah = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483645), g)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
r:
	if ah != 0 {
		i = ah
		j = c
		goto g
	}
	d = 1259
	goto a
Q:
	bf = m.G52
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if e != bg {
		goto O
	}
	if 1073741823 < u {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
T:
	bh = m.G8
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bh
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
	am = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[88])))
	if h == 0 {
		at = c
		goto U
	}
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < an {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = an + 1
V:
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[89])))
	ao = m.Env.PyObject_VectorcallMethod(m, bk, b+64, int32(-2147483645), h)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto s
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
t:
	if ao != 0 {
		i = ao
		j = c
		goto g
	}
	at = 0
U:
	o = 1261
	p = at
	goto D
N:
	az = H + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	aA = 1259
	if az != 0 {
		d = aA
		goto a
	}
	aB = aA
	aC = c
	goto n
}
func Fn4352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7674
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 125320
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+124861, b+32)
	a = m.M
a:
	aW = m.G1
	Fn4121(m, aW+7656, 1402, aW+3506)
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
	Fn4121(m, aP+7656, N, aP+3506)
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
	Fn4121(m, aN+7656, q, aN+3506)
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
	bA = m.G14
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
	Fn4121(m, az+7656, 1403, az+3506)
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
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, bf+65850, b)
	a = m.M
	goto s
K:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto L
	}
	bb = m.G22
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Z, bc)
	a = m.M
	if bd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn4134(m, F)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[95])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[97])))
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
	a0 = Fn4214(m, l3, l1+l2<<2, b+88, b+84, l2, D, aZ+7674)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 7674
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 125320
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+124861, b+64)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[98])))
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
	ag = Fn4274(m, e, l)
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
	G = m.G17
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
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[96])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[99])))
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
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+65850, b+16)
	a = m.M
	goto w
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto U
	}
	bn = m.G22
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	an = Fn4134(m, H)
	a = m.M
	if an == 0 {
		goto u
	}
	g = an
	goto A
T:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[98])))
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
	at = Fn4274(m, e, n)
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
	I = m.G18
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
	by = m.G26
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[100])))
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
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Z, bc, b, bd, O, P, aa, be, bf, k, E, bg, bh, bi, F, ab int32
	var d, ac, ad, bj, bk, l, ae, af, ag, G, bl, bm, bn, ah, ai, aj int32
	var ak, al, bo, bp, bq, br, bs, am, bt, bu, e, an, ao, bv, bw, ap int32
	var aq, ar, bx, Q, H, as, c, by, bz, q, bA, u, R, at, S, au int32
	var av, aw, ax, v, ay, T, U, V, bB, bC, W, az, aA, bD, aB, aC int32
	var bE, bF, w, aD, I, aE, aF, bG, bH, aG, bI, bJ, x, X, aH, aI int32
	var aJ, bK, aK, bL, aL, bM, bN, n, o, aM, aN, bO, aO, bP, aP, bQ int32
	var bR, p, bS, aQ, aR, aS, aT, aU, aV, aW, aX, aY, J, y, K, L int32
	var aZ, a0, z, A, B, a1, a2, a3, a4, a5, i, f, g, a6, Y, r int32
	var s, t, a7, a8, j, h, N, a9, ba, bb, C, D int32
	var bT int64
	_, _, _ = bi, bn, bs
	Z = 0
	bc = m.G0
	b = bc - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Z
	bd = m.G1
	bT = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bT
	if l3 == Z {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto b
	}
	if O == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	G = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 6716
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 125320
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, G+124861, b+16)
	a = m.M
b:
	bb = m.G1
	Fn4121(m, bb+6698, 1777, bb+3506)
	a = m.M
	C = 0
	D = b
d:
	m.G0 = D + 80
	return C
c:
	N = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if N == 0 {
		C = j
		D = h
		goto d
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a9 {
		C = j
		D = h
		goto d
	}
	ba = a9 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = ba
	if ba != 0 {
		C = j
		D = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	C = j
	D = h
	goto d
y:
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+56))
	if ak == 0 {
		goto z
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if al != 0 {
		goto A
	}
z:
	bo = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = m.G1
	bq = m.G15
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, bp+65850, b)
	a = m.M
	aX = 1778
	aY = 0
B:
	J = aX
	y = l
	K = 0
	L = aY
l:
	aZ = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aZ {
		goto m
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a0
	if a0 != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
m:
	if L == 0 {
		i = J
		f = b
		g = K
		goto a
	}
	z = J
	A = K
	B = L
n:
	a1 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a1 {
		i = z
		f = b
		g = A
		goto a
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a2
	if a2 != 0 {
		i = z
		f = b
		g = A
		goto a
	}
	a3 = z
	a4 = A
	a5 = B
C:
	m.Env.X_Py_Dealloc(m, a5)
	a = m.M
	i = a3
	f = b
	g = a4
a:
	a6 = m.G1
	Fn4121(m, a6+6698, i, a6+3506)
	a = m.M
	Y = 0
	if g == Y {
		j = Y
		h = f
		goto c
	}
	r = Y
	s = f
	t = g
f:
	a7 = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < a7 {
		j = r
		h = s
		goto c
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = a8
	if a8 != 0 {
		j = r
		h = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	j = r
	h = s
	goto c
D:
	if k == 0 {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ah {
		goto b
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ai
	if ai != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
g:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ac + 1
E:
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bk, b+72, int32(-2147483647), ad)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto o
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if l != 0 {
		goto y
	}
	ag = m.G1
	Fn4121(m, ag+6698, 1778, ag+3506)
	a = m.M
	j = 0
	h = b
	goto c
j:
	if l2 != 1 {
		goto x
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	d = F
	goto g
k:
	be = m.G1
	bf = Fn4214(m, l3, l1+l2<<2, b+72, b+68, l2, O, be+6716)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if bf < 0 {
		goto D
	}
	if l2 != 0 {
		d = k
		goto g
	}
	if k != 0 {
		d = k
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 6716
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 125320
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, E+124861, b+48)
	a = m.M
	goto b
w:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aa + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	goto k
A:
	am = 0
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[101])))
	e = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l, bu)
	a = m.M
	if e == 0 {
		aX = 1778
		aY = am
		goto B
	}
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
	bv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bw = m.G26
	if bv != bw {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(e)))
	if ap <= 1073741823 {
		goto I
	}
	c = e
h:
	by = m.G5
	bz = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[102])))
	if c == by {
		goto q
	}
	bA = m.G5
	if q == bA {
		goto q
	}
	if c == q {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if u != R {
		goto J
	}
	v = int32(uint32(u) >> 3)
K:
	if v == 0 {
		goto e
	}
	if v == 1 {
		goto L
	}
	ay = v<<2 + 8
	T = c + ay
	U = v
	V = q + ay
M:
	bB = *(*int32)(unsafe.Add(a, uint32(T)))
	bC = *(*int32)(unsafe.Add(a, uint32(V)))
	W = bB - bC
	if uint32(U) < 2 {
		w = W
		goto r
	}
	az = -4
	if W == 0 {
		T = T + az
		U = U + -1
		V = V + az
		goto M
	}
	w = W
r:
	if w == 0 {
		goto e
	}
	if u&2 != 0 {
		goto N
	}
	aD = w
O:
	I = aD
i:
	aE = int32(uint32(I) >> 31)
P:
	if aE == 0 {
		goto e
	}
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aF
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	aG = 1780
	bI = m.G9
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	x = Fn4130(m, bJ, b+76, -2147483647)
	a = m.M
	if x == aF {
		i = aG
		f = b
		g = c
		goto a
	}
	X = 0
	Fn4169(m, x, X, X, X)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aH {
		i = aG
		f = b
		g = c
		goto a
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aI
	aJ = 1780
	if aI != 0 {
		i = aJ
		f = b
		g = c
		goto a
	}
	a3 = aJ
	a4 = c
	a5 = x
	goto C
s:
	if 1073741823 < Q {
		c = H
		goto h
	}
	as = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	if as != 0 {
		c = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	c = H
	goto h
H:
	ar = m.Env.PyNumber_Long(m, e)
	a = m.M
	if ar != 0 {
		goto Q
	}
	z = 1778
	A = 0
	B = e
	goto n
I:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	Q = aq
	H = e
	goto s
Q:
	bx = *(*int32)(unsafe.Add(a, uint32(e)))
	Q = bx
	H = ar
	goto s
e:
	bK = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[104])))
	bL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aL == 0 {
		goto R
	}
	bM = m.T0[aL].(func(*base.Module, int32, int32) int32)(m, d, aK)
	a = m.M
	n = bM
S:
	if n != 0 {
		goto T
	}
	i = 1781
	f = b
	g = c
	goto a
L:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(q)+12))
	w = bE - bF
	goto r
q:
	aA = 0
	bD = m.Env.PyObject_RichCompare(m, c, q, aA)
	a = m.M
	aB = Fn4224(m, bD)
	a = m.M
	if -1 < aB {
		aE = aB
		goto P
	}
	aC = m.G1
	Fn4121(m, aC+6698, 1779, aC+3506)
	a = m.M
	r = aA
	s = b
	t = c
	goto f
J:
	at = 3
	S = u & at
	au = R & at
	if !(uint32(S) <= uint32(au)) {
		I = -1
		goto i
	}
	if !(uint32(au) <= uint32(S)) {
		I = 1
		goto i
	}
	av = 3
	aw = int32(uint32(u) >> (uint(av) % 32))
	ax = (aw - int32(uint32(R)>>(uint(av)%32))) * (1 - S)
	if ax != 0 {
		I = ax
		goto i
	}
	v = aw
	goto K
N:
	aD = 0 - w
	goto O
R:
	bN = m.Env.PyObject_GetAttr(m, d, aK)
	a = m.M
	n = bN
	goto S
T:
	o = Fn4131(m, n, -1, 1)
	a = m.M
	if o == 0 {
		J = 1781
		y = n
		K = c
		L = am
		goto l
	}
	aM = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aM {
		goto t
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aN
	if aN != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
t:
	bO = m.G1
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[105])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aP = *(*int32)(unsafe.Add(a, uint32(bP)+72))
	if aP == 0 {
		goto U
	}
	bQ = m.T0[aP].(func(*base.Module, int32, int32) int32)(m, d, aO)
	a = m.M
	p = bQ
V:
	if p != 0 {
		goto W
	}
	z = 1781
	A = c
	B = o
	goto n
U:
	bR = m.Env.PyObject_GetAttr(m, d, aO)
	a = m.M
	p = bR
	goto V
W:
	bS = m.Env.PyObject_SetItem(m, p, c, o)
	a = m.M
	if !(0 <= bS) {
		J = 1781
		y = p
		K = c
		L = o
		goto l
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aQ {
		goto u
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aR
	if aR != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aS = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aS {
		goto v
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aT
	if aT != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aU = m.G5
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	if 1073741823 < aV {
		r = aU
		s = b
		t = c
		goto f
	}
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(aW))) = aV + 1
	r = aW
	s = b
	t = c
	goto f
}
func Fn5179(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var a6, h, f, a7, a8, T, a9, ba, bb, s, U, bc, bd, be, V, W int32
	var E, F, bf, X, Y, b, y, z, G, bg, bh, H, Z, A, aa, ab int32
	var ac, bi, I, bj, t, ad, ae, bk, bl, bm, af, j, bn, bo, J, K int32
	var ag, ah, ai, aj, u, ak, al, p, bp, i, am, an, ao, ap, aq, q int32
	var bq, br, bs, bt, ar, as, at, au, av, aw, ax, ay, az, bu, aA, L int32
	var bv, aB, bw, bx, k, o, aC, by, N, bz, v, aD, aE, bA, bB, bC int32
	var aF, l, bD, aG, bE, aH, bF, bG, r, aI, aJ, aK, aL, aM, aN, bH int32
	var w, aO, bI, bJ, bK, bL, bM, bN, bO, bP, bQ, B, aP, bR, aQ, aR int32
	var O, bS, P, x, aS, aT, bT, Q, aU, bU, bV, aV, C, aW, aX, aY int32
	var c, d, g, e, aZ, a0, a1, a2, a3, a4, n, R, bW, a5, D, S int32
	_, _ = be, bK
	a6 = m.G0
	h = a6 - 32
	m.G0 = h
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch a7 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		S = 0
	}
k:
	m.G0 = h + 32
	return S
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5033(m, l0)
	a = m.M
	S = D
	goto k
b:
	R = 0
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if bW == R {
		D = R
		goto d
	}
	a5 = m.G1
	Fn5145(m)
	a = m.M
	Fn5020(m, a5+35888, n, a5+1555)
	a = m.M
	D = R
	goto d
a:
	aZ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aZ {
		goto l
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = a0
	if a0 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if c == 0 {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		goto f
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if e == 0 {
		n = d
		goto b
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		n = d
		goto b
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		n = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	n = d
	goto b
g:
	z = y
	G = y << 2
C:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if bg <= z {
		goto D
	}
	bh = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = *(*int32)(unsafe.Add(a, uint32(bh+G)))
	Z = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < Z {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = Z + 1
E:
	A = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = H
	if A == 0 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aa {
		goto h
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = ab
	if ab != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	ac = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[106])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[107])))
	bj = *(*int32)(unsafe.Add(a, uint32(I)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bi, I, bj)
	a = m.M
	if t == 0 {
		goto F
	}
	ad = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ad {
		j = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ad + 1
	j = t
m:
	bn = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bo = m.G12
	if bn == bo {
		goto G
	}
	u = j
	ak = -2147483647
	al = h + 28
	p = 0
H:
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = p
	bp = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = bp
	i = Fn5014(m, u, al, ak)
	a = m.M
	if p == 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < am {
		goto i
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	if an != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	ao = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ao {
		goto n
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ap
	if ap != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
n:
	aq = 886
	q = 0
	if i != 0 {
		goto I
	}
	c = 0
	d = aq
	g = b
	e = q
	goto a
B:
	E = *(*int32)(unsafe.Add(a, uint32(f)+20))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = F
	if l2 == F {
		goto J
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+24))
	b = E
	y = bf
	goto g
A:
	a8 = m.G5
	if l2 == a8 {
		goto K
	}
	T = 884
	if l2 == 0 {
		n = T
		goto b
	}
	a9 = m.G1
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+36591)
	a = m.M
	n = T
	goto b
K:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = U + 117444
		bc = m.G41
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		be = m.Env.PyErr_Format(m, bd, U+9038, h)
		a = m.M
		n = 885
		goto b
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < W {
		b = s
		y = V
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = W + 1
	b = s
	y = V
	goto g
J:
	X = 884
	Y = 0
	if E == Y {
		n = X
		goto b
	}
	c = F
	d = X
	g = E
	e = Y
	goto a
o:
	aY = 0
	c = aY
	d = 886
	g = b
	e = aY
	goto a
p:
	ay = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if ax == 0 {
		goto e
	}
	bu = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[108])))
	L = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(bv)+72))
	if aB == 0 {
		goto L
	}
	bw = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, L, aA)
	a = m.M
	k = bw
M:
	o = 890
	if k != 0 {
		goto N
	}
	c = 0
	d = o
	g = b
	e = q
	goto a
D:
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < as {
		goto r
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = at
	if at != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
r:
	au = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if 1073741823 < av {
		D = au
		goto d
	}
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(aw))) = av + 1
	D = aw
	goto d
F:
	ae = m.Env.PyErr_Occurred(m)
	a = m.M
	if ae == 0 {
		goto O
	}
	bk = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ae, bl)
	a = m.M
	if bm == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn5023(m, I)
	a = m.M
	if af == 0 {
		goto o
	}
	j = af
	goto m
G:
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ag {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ag + 1
P:
	ah = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ah {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ah + 1
Q:
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ai {
		goto s
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aj
	if aj != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
s:
	u = J
	ak = 2
	al = h + 24
	p = K
	goto H
I:
	bq = m.G18
	if i == bq {
		goto t
	}
	br = m.G17
	if i == br {
		goto t
	}
	bs = m.G5
	if i != bs {
		goto R
	}
t:
	bt = m.G18
	ax = base.B2i32(i == bt)
	goto p
R:
	ar = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	if 0 <= ar {
		ax = ar
		goto p
	}
	c = i
	d = aq
	g = b
	e = 0
	goto a
e:
	z = z + 1
	G = G + 4
	goto C
L:
	bx = m.Env.PyObject_GetAttr(m, L, aA)
	a = m.M
	k = bx
	goto M
N:
	aC = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[106])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[109])))
	bz = *(*int32)(unsafe.Add(a, uint32(N)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, by, N, bz)
	a = m.M
	if v == 0 {
		goto S
	}
	aD = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aD {
		l = v
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aD + 1
	l = v
u:
	bD = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[110])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if aH == 0 {
		goto T
	}
	bF = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, l, aG)
	a = m.M
	r = bF
U:
	if r != 0 {
		goto V
	}
	c = k
	d = o
	g = b
	e = l
	goto a
S:
	aE = m.Env.PyErr_Occurred(m)
	a = m.M
	if aE == 0 {
		goto W
	}
	bA = m.G22
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_GivenExceptionMatches(m, aE, bB)
	a = m.M
	if bC == 0 {
		c = k
		d = o
		g = b
		e = q
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aF = Fn5023(m, N)
	a = m.M
	if aF == 0 {
		c = k
		d = o
		g = b
		e = q
		goto a
	}
	l = aF
	goto u
T:
	bG = m.Env.PyObject_GetAttr(m, l, aG)
	a = m.M
	r = bG
	goto U
V:
	aI = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
v:
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto w
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	aM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aM {
		goto x
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aN
	if aN != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
x:
	if k == r {
		goto c
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	if w != 0 {
		goto X
	}
	aO = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO + 18402
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aO+62705, h+16)
	a = m.M
	c = 0
	d = o
	g = b
	e = q
	goto a
c:
	bT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[111])))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		aV = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[111])))
	aV = bV
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = z + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if C == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aW {
		goto j
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aX
	if aX != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	S = aV
	goto k
X:
	bL = m.G5
	if w == bL {
		bM = m.G1
		bN = m.G15
		bO = *(*int32)(unsafe.Add(a, uint32(bN)))
		m.Env.PyErr_SetString(m, bO, bM+65687)
		a = m.M
		c = 0
		d = o
		g = b
		e = q
		goto a
	}
	bP = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if bP == 0 {
		goto Z
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(w)+12))
	B = *(*int32)(unsafe.Add(a, uint32(bQ)))
	aP = *(*int32)(unsafe.Add(a, uint32(B)))
	if aP < 1073741824 {
		goto aa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if bR != B {
		goto e
	}
	goto c
y:
	aS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if 1073741823 < P {
		goto z
	}
	aT = P + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	if aS == x {
		goto c
	}
	goto e
Z:
	aR = 0
	O = Fn5121(m, w, aR)
	a = m.M
	if O != 0 {
		goto ab
	}
	c = 0
	d = o
	g = b
	e = aR
	goto a
aa:
	aQ = aP + 1
	*(*int32)(unsafe.Add(a, uint32(B))) = aQ
	P = aQ
	x = B
	goto y
ab:
	bS = *(*int32)(unsafe.Add(a, uint32(O)))
	P = bS
	x = O
	goto y
z:
	if aS != x {
		goto e
	}
	goto c
	goto c
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[112])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 83252
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 125320
	ba = m.G15
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+124861, b)
	a = m.M
b:
	aX = m.G1
	Fn5700(m, aX+83201, 1836, aX+3818)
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
	Fn5700(m, aS+83201, j, aS+3818)
	a = m.M
	v = 0
	goto k
e:
	bg = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[115])))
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
	bd = m.G22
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[113])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[114])))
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
	a3 = Fn5903(m, l3, N, b+64, b+60, l2, x, a2+83252)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 83252
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 125320
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+124861, b+32)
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
	a1 = Fn5903(m, l3, N, b+64, b+60, l2, x, a0+83252)
	a = m.M
	if 0 <= a1 {
		goto f
	}
	goto j
o:
	T = Fn5703(m, E)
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
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[113])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[114])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[116])))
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
	bu = m.G12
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
	h = Fn5687(m, t, al, am)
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
	bx = m.G12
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
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	k = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[119])))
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
	bm = m.G22
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, aa, bn)
	a = m.M
	if bo == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn5703(m, F)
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
func Fn8271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ab, aO, b, aP, J, K, ac, aQ, aR, k, v, aS, aT, aU, w, ad int32
	var g, aV, ae, aW, af, aX, x, aY, aZ, a0, ag, ah, a1, s, y, ai int32
	var aj, a2, a3, z, a4, A, a5, a6, L, a7, a8, c, l, N, O, P int32
	var a9, ak, al, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, bk, B, Q int32
	var bl, C, R, am, d, an, bm, S, bn, t, ao, ap, bo, bp, bq, aq int32
	var e, T, br, ar, as, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, bC int32
	var D, at, bD, E, U, au, h, bE, av, bF, aw, bG, bH, f, V, bI int32
	var ax, ay, bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, F, bU, W int32
	var G, az, i, bV, bW, aA, aB, bX, bY, bZ, X, Y, Z, aa, aC, H int32
	var aD, aE, aF, aG, aH, aI, aJ, n, o, p, q, r, aK, j, I, aL int32
	var aM, aN, u int32
	var b0 int64
	_, _ = aU, a0
	ab = 0
	aO = m.G0
	b = aO - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ab
	aP = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = b0
	if l3 == ab {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if J < 0 {
		goto a
	}
	if J == 0 {
		goto i
	}
	switch l2 {
	case 0:
		goto j
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 125320
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+124861, b)
	a = m.M
a:
	aN = m.G1
	Fn8221(m, aN+97794, 94, aN+1717)
	a = m.M
	u = 0
c:
	m.G0 = b + 80
	return u
k:
	y = 0
	if s != 0 {
		goto z
	}
	N = 95
l:
	O = 0
	n = O
	o = O
	p = O
	q = y
	r = N
b:
	Fn8201(m, q)
	a = m.M
	Fn8201(m, n)
	a = m.M
	Fn8201(m, o)
	a = m.M
	Fn8201(m, p)
	a = m.M
	aK = m.G1
	Fn8221(m, aK+97794, r, aK+1717)
	a = m.M
	j = 0
d:
	I = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if I == 0 {
		u = j
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aL {
		u = j
		goto c
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aM
	if aM != 0 {
		u = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	u = j
	goto c
A:
	a1 = m.Env.PyObject_GetAttr(m, g, ae)
	a = m.M
	s = a1
	goto k
B:
	if k == 0 {
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ag {
		goto a
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ah
	if ah != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
e:
	aV = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[121])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	af = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if af == 0 {
		goto A
	}
	aX = m.T0[af].(func(*base.Module, int32, int32) int32)(m, g, ae)
	a = m.M
	s = aX
	goto k
i:
	if l2 != 1 {
		goto y
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ad {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = ad + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w
	g = w
	goto e
j:
	aQ = m.G1
	aR = Fn8266(m, l3, l1+l2<<2, b+64, b+60, l2, J, aQ+98090)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aR < 0 {
		goto B
	}
	if l2 != 0 {
		g = k
		goto e
	}
	if k != 0 {
		g = k
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 98090
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 125320
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+124861, b+32)
	a = m.M
	goto a
x:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = K
	goto j
E:
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a9 = m.G27
	if P != a9 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak <= 1073741823 {
		goto G
	}
	d = c
f:
	an = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[124])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[125])))
	bn = *(*int32)(unsafe.Add(a, uint32(S)+12))
	t = m.Env.X_PyDict_GetItem_KnownHash(m, bm, S, bn)
	a = m.M
	if t == 0 {
		goto H
	}
	ao = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ao {
		e = t
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = ao + 1
	e = t
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G27
	if T != br {
		goto I
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)))
	if ar <= 1073741823 {
		goto J
	}
	h = e
g:
	bE = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[121])))
	bF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if aw == 0 {
		goto K
	}
	bG = m.T0[aw].(func(*base.Module, int32, int32) int32)(m, g, av)
	a = m.M
	f = bG
L:
	if f != 0 {
		goto M
	}
	n = d
	o = h
	p = 0
	q = y
	r = l
	goto b
z:
	ai = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ai {
		goto n
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aj
	if aj != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
n:
	a2 = m.G5
	a3 = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[122])))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	A = *(*int32)(unsafe.Add(a, uint32(a4)+72))
	if s != a2 {
		goto N
	}
	if A == 0 {
		goto O
	}
	a5 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	L = a5
P:
	if L != 0 {
		j = L
		goto d
	}
	N = 96
	goto l
N:
	if A == 0 {
		goto Q
	}
	a7 = m.T0[A].(func(*base.Module, int32, int32) int32)(m, g, z)
	a = m.M
	c = a7
R:
	l = 98
	if c != 0 {
		goto E
	}
	N = l
	goto l
O:
	a6 = m.Env.PyObject_GetAttr(m, g, z)
	a = m.M
	L = a6
	goto P
Q:
	a8 = m.Env.PyObject_GetAttr(m, g, z)
	a = m.M
	c = a8
	goto R
o:
	if 1073741823 < R {
		d = C
		goto f
	}
	am = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		d = C
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = C
	goto f
F:
	ba = m.G26
	if P != ba {
		goto S
	}
	bb = m.G26
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+44))
	bd = m.T0[bc].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	B = bd
p:
	if B != 0 {
		goto T
	}
	Q = 0
	n = Q
	o = Q
	p = Q
	q = c
	r = l
	goto b
G:
	al = ak + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	C = c
	R = al
	goto o
S:
	be = m.G10
	if P == be {
		bf = m.G10
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		B = bh
		goto p
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[123])))
	bk = m.Env.PyObject_Format(m, c, bj)
	a = m.M
	B = bk
	goto p
T:
	bl = *(*int32)(unsafe.Add(a, uint32(c)))
	C = B
	R = bl
	goto o
q:
	aJ = 0
	n = d
	o = aJ
	p = aJ
	q = y
	r = l
	goto b
H:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto U
	}
	bo = m.G22
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ap, bp)
	a = m.M
	if bq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn8223(m, S)
	a = m.M
	if aq == 0 {
		goto q
	}
	e = aq
	goto m
r:
	if 1073741823 < U {
		h = E
		goto g
	}
	au = U + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = au
	if au != 0 {
		h = E
		goto g
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = E
	goto g
I:
	bs = m.G26
	if T != bs {
		goto V
	}
	bt = m.G26
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+44))
	bv = m.T0[bu].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	D = bv
s:
	if D != 0 {
		goto W
	}
	at = 0
	n = d
	o = at
	p = at
	q = e
	r = l
	goto b
J:
	as = ar + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	E = e
	U = as
	goto r
V:
	bw = m.G10
	if T == bw {
		bx = m.G10
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = bz
		goto s
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[123])))
	bC = m.Env.PyObject_Format(m, e, bB)
	a = m.M
	D = bC
	goto s
W:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	E = D
	U = bD
	goto r
K:
	bH = m.Env.PyObject_GetAttr(m, g, av)
	a = m.M
	f = bH
	goto L
M:
	V = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bI = m.G27
	if V != bI {
		goto X
	}
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	if ax <= 1073741823 {
		goto Y
	}
	i = f
h:
	bV = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	aA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	aB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	bX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	X = 25
	Y = 31
	Z = 2
	aa = 7
	aC = *(*int32)(unsafe.Add(a, uint32(i)+16))
	H = Fn8212(m, b+64, 4, bX+bY+bZ+32, aB<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aB)>>(uint(Z)%32))&aa|(aA<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aA)>>(uint(Z)%32))&aa)|(aC<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aC)>>(uint(Z)%32))&aa))
	a = m.M
	if H == 0 {
		n = d
		o = h
		p = i
		q = y
		r = l
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aD {
		goto t
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aE
	if aE != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
t:
	aF = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aH = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aH {
		j = H
		goto d
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aI
	if aI != 0 {
		j = H
		goto d
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	j = H
	goto d
v:
	if 1073741823 < W {
		i = G
		goto h
	}
	az = W + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		i = G
		goto h
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	i = G
	goto h
X:
	bJ = m.G26
	if V != bJ {
		goto Z
	}
	bK = m.G26
	bL = *(*int32)(unsafe.Add(a, uint32(bK)+44))
	bM = m.T0[bL].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	F = bM
w:
	if F != 0 {
		goto aa
	}
	n = d
	o = h
	p = 0
	q = f
	r = l
	goto b
Y:
	ay = ax + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = ay
	W = ay
	G = f
	goto v
Z:
	bN = m.G10
	if V == bN {
		bO = m.G10
		bP = *(*int32)(unsafe.Add(a, uint32(bO)+44))
		bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		F = bQ
		goto w
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[123])))
	bT = m.Env.PyObject_Format(m, f, bS)
	a = m.M
	F = bT
	goto w
aa:
	bU = *(*int32)(unsafe.Add(a, uint32(f)))
	W = bU
	G = F
	goto v
}
func Fn8540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, Y, b, d, q, j, f, Z, aa, ab, ac, r, ad, ae, af, ag int32
	var s, ah, ai, aj, ak, t, al, am, an, ao, u, ap, aq, ar, as, v int32
	var at, au, av, aw, w, ax, ay, az, aA, x, aB, aC, aD, aE, y, aF int32
	var aG, aH, aI, z, aJ, aK, aL, aM, A, aN, aO, aP, k, B, aQ, c int32
	var aR, C, aS, D, aT, E, aU, F, aV, G, aW, H, aX, I, aY, J int32
	var aZ, a0, a1, K, a2, a3, l, L, N, g, a4, a5, a6, O, n, h int32
	var P, Q, R, S, a7, T, a8, o, i, U, V, a9, W, X int32
	var e, ba, bb, bc, bd, be, bf int64
	_ = a6
	p = 0
	Y = m.G0
	b = Y - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	d = m.G1
	ba = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[130])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bd
	be = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = be
	bf = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bf
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == p {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto d
	}
	if j == 0 {
		goto c
	}
	if l2 != 0 {
		goto e
	}
	f = 0
	Z = m.G1
	aa = Fn8451(m, l3, l1+l2<<2, b+32, f, b+80, f, j, Z+70475, f)
	a = m.M
	if aa < f {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ab != 0 {
		goto j
	}
	ac = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < r {
		goto k
	}
	ad = m.G5
	*(*int32)(unsafe.Add(a, uint32(ad))) = r + 1
k:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ae
j:
	af = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if af != 0 {
		goto l
	}
	ag = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < s {
		goto m
	}
	ah = m.G5
	*(*int32)(unsafe.Add(a, uint32(ah))) = s + 1
m:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
l:
	aj = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aj != 0 {
		goto n
	}
	ak = m.G5
	t = *(*int32)(unsafe.Add(a, uint32(ak)))
	if 1073741823 < t {
		goto o
	}
	al = m.G5
	*(*int32)(unsafe.Add(a, uint32(al))) = t + 1
o:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = am
n:
	an = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if an != 0 {
		goto p
	}
	ao = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(ao)))
	if 1073741823 < u {
		goto q
	}
	ap = m.G5
	*(*int32)(unsafe.Add(a, uint32(ap))) = u + 1
q:
	aq = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aq
p:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if ar != 0 {
		goto r
	}
	as = m.G5
	v = *(*int32)(unsafe.Add(a, uint32(as)))
	if 1073741823 < v {
		goto s
	}
	at = m.G5
	*(*int32)(unsafe.Add(a, uint32(at))) = v + 1
s:
	au = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = au
r:
	av = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if av != 0 {
		goto t
	}
	aw = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	if 1073741823 < w {
		goto u
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = w + 1
u:
	ay = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ay
t:
	az = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if az != 0 {
		goto v
	}
	aA = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < x {
		goto w
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = x + 1
w:
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aC
v:
	aD = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if aD != 0 {
		goto x
	}
	aE = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(aE)))
	if 1073741823 < y {
		goto y
	}
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(aF))) = y + 1
y:
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aG
x:
	aH = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if aH != 0 {
		goto z
	}
	aI = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 1073741823 < z {
		goto A
	}
	aJ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aJ))) = z + 1
A:
	aK = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aK
z:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if aL != 0 {
		goto B
	}
	aM = m.G18
	A = *(*int32)(unsafe.Add(a, uint32(aM)))
	if 1073741823 < A {
		goto C
	}
	aN = m.G18
	*(*int32)(unsafe.Add(a, uint32(aN))) = A + 1
C:
	aO = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aO
B:
	aP = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if aP != 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < B {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = B + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = k
f:
	a7 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 1073741823 < T {
		goto E
	}
	a8 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a8))) = T + 1
E:
	o = 0
F:
	i = *(*int32)(unsafe.Add(a, uint32(b+80+o)))
	if i == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < U {
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = V
	if V != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
a:
	a9 = m.G5
	W = o + 4
	if W != 44 {
		o = W
		goto F
	}
	X = a9
G:
	m.G0 = b + 128
	return X
g:
	n = O
H:
	h = *(*int32)(unsafe.Add(a, uint32(b+80+n)))
	if h == 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < P {
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Q
	if Q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	R = n + 4
	if R != 44 {
		n = R
		goto H
	}
	S = m.G1
	Fn8325(m, S+70459, 1848, S+2515)
	a = m.M
	X = 0
	goto G
d:
	O = 0
	goto g
e:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 70475
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27635
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, g+124861, b)
	a = m.M
	O = N
	goto g
c:
	if l2 != 0 {
		goto e
	}
	aQ = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if c < 1073741824 {
		goto I
	}
	aR = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aR
h:
	aS = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aS
J:
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
K:
	aU = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aU
L:
	aV = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aV
M:
	aW = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aW
N:
	aX = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aX
O:
	aY = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = aY
i:
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = a0
	a1 = m.G18
	K = *(*int32)(unsafe.Add(a, uint32(a1)))
	if 1073741823 < K {
		goto P
	}
	a2 = m.G18
	*(*int32)(unsafe.Add(a, uint32(a2))) = K + 1
P:
	a3 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = a3
	l = *(*int32)(unsafe.Add(a, uint32(q)+8))
	L = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < L {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = L + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l
	goto f
R:
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = J
	if 1073741815 < c {
		goto i
	}
	aZ = m.G5
	*(*int32)(unsafe.Add(a, uint32(aZ))) = c + 9
	goto i
S:
	I = m.G5
	*(*int32)(unsafe.Add(a, uint32(I))) = c + 7
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = I
	if c != 1073741817 {
		goto R
	}
	goto O
T:
	H = m.G5
	*(*int32)(unsafe.Add(a, uint32(H))) = c + 6
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = H
	if c < 1073741818 {
		goto S
	}
	goto N
U:
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(G))) = c + 5
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = G
	if c != 1073741819 {
		goto T
	}
	goto M
V:
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = c + 4
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	if c < 1073741820 {
		goto U
	}
	goto L
W:
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(E))) = c + 3
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	if c != 1073741821 {
		goto V
	}
	goto K
X:
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(D))) = c + 2
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	if c < 1073741822 {
		goto W
	}
	goto J
I:
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = C
	if c != 1073741823 {
		goto X
	}
	goto h
	goto h
}
func Fn8737(m *base.Module) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137]))) = u
	if u == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	v = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[142]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[146]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = C
	if C == 0 {
		goto a
	}
	aX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	D = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[155]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[157]))) = G
	if G == 0 {
		goto a
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[159]))) = I
	if I == 0 {
		goto a
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[161]))) = K
	if K == 0 {
		goto a
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[163]))) = N
	if N == 0 {
		goto a
	}
	a6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[165]))) = P
	if P == 0 {
		goto a
	}
	a8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[167]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bM = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[169])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[170]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[171]))) = U
	if U == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	V = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[173]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[176]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[178]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[183])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[184]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[186]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[188]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[190]))) = ag
	if ag == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[191])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[196]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[197])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	am = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[198]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	an = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[201]))) = an
	if an == 0 {
		goto a
	}
	g = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[205]))) = ao
	if ao == 0 {
		goto a
	}
	ap = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[206])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	aq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[207]))) = aq
	if aq == 0 {
		goto a
	}
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[208])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[210])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[212])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	ar = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[213]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[214])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[215]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[199])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[216]))) = av
	if av == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = m.G1
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[217]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[219]))) = ay
	if ay == 0 {
		goto a
	}
	bK = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	aA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[221]))) = aA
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
func Fn8988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[223])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 81126
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27635
	aO = m.G15
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+124861, b)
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
	Fn8765(m, aK+81086, 899, aK+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 81126
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27635
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+124861, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[174])))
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
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[200])))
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
	r = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[224])))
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
	Fn8765(m, aw+81086, f, aw+3787)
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
	aS = Fn8903(m, l3, Y, b+64, b+80, l2, w, aR+81126)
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
	aN = Fn8903(m, l3, Y, b+64, b+80, l2, w, aM+81126)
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
	a6 = m.G10
	if R == a6 {
		goto h
	}
	a7 = m.G26
	if R != a7 {
		goto X
	}
	if c != p {
		goto h
	}
	q = 1
	goto i
X:
	a8 = m.G27
	if R != a8 {
		goto h
	}
	if c != p {
		goto V
	}
	q = 1
	goto i
W:
	a9 = m.G18
	if d == a9 {
		goto v
	}
	ba = m.G17
	if d == ba {
		goto v
	}
	bb = m.G5
	if d != bb {
		goto Y
	}
v:
	bc = m.G18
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
	bm = m.G18
	if e == bm {
		goto y
	}
	bn = m.G17
	if e == bn {
		goto y
	}
	bo = m.G5
	if e != bo {
		goto ab
	}
y:
	bp = m.G18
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
	bi = m.G10
	if T == bi {
		goto k
	}
	bj = m.G26
	if T != bj {
		goto ad
	}
	if l == r {
		goto j
	}
	goto k
ad:
	bk = m.G27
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
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[162])))
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[212])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[162])))
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[208])))
	bw = m.Env.PyDict_SetItem(m, n, bu, bv)
	a = m.M
	if bw < 0 {
		g = n
		h = as
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[225])))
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
func Fn9019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[226])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[227])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 83893
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27635
	aZ = m.G15
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+124861, b)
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
	Fn8765(m, aU+83853, 1392, aU+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 83893
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27635
	bs = m.G15
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+124861, b+32)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[162])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[210])))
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
	bc = m.G16
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[228])))
	if aa == bc {
		goto F
	}
	be = m.G35
	if aa != be {
		goto G
	}
F:
	bf = Fn8924(m, G, ab)
	a = m.M
	n = bf
H:
	if n == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[229])))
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
	bj = m.G18
	if f == bj {
		goto p
	}
	bk = m.G17
	if f == bk {
		goto p
	}
	bl = m.G5
	if f != bl {
		goto J
	}
p:
	bm = m.G18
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
	a3 = Fn8903(m, l3, O, b+56, b+72, l2, q, a2+83893)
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
	aY = Fn8903(m, l3, O, b+56, b+72, l2, q, aX+83893)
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
	Fn8765(m, aL+83853, 1401, aL+3787)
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
	Fn8765(m, aF+83853, h, aF+3787)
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[230])))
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
func Fn9080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[231])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[232])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 14585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27635
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+124861, b)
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
	Fn8765(m, aW+14545, 2629, aW+3787)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 14585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27635
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+124861, b+32)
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
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[233])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[234])))
	if ae < 1 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bd != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[234]))) = ag
	j = *(*int32)(unsafe.Add(a, uint32(af+1033124+ag<<2)+uint32(_consts[235])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[236])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[237])))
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
	bm = m.G12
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
	ay = Fn8758(m, o, av, aw)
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
	Fn8765(m, aL+14545, f, aL+3787)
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
	a6 = Fn8903(m, l3, T, b+56, b+72, l2, u, a5+14585)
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
	a1 = Fn8903(m, l3, T, b+56, b+72, l2, u, a0+14585)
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
	bi = m.G22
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
	aq = Fn8768(m, O)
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
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[228])))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[238])))
	bp = m.Env.PyDict_SetItem(m, d, bn, bo)
	a = m.M
	if bp < 0 {
		goto j
	}
	aE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[239])))
	br = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[240])))
	bs = m.Env.PyDict_SetItem(m, d, bq, br)
	a = m.M
	if bs < 0 {
		goto j
	}
	p = m.G1
	aF = 0
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[241])))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[242])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[236])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[243])))
	y = Fn8759(m, p+903340, aF, bt, c, bu, bv, bw)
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
	z = Fn9081(m, y, bc)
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
func Fn11219(m *base.Module) int32 {
	a := m.M
	var ab, b, z, c, r, ac, ad, ae, af, ag, A, s, ah, ai, aj, ak int32
	var al, B, k, am, an, ao, ap, aq, ar, C, e, as, at, au, av, aw int32
	var ax, ay, az, aA, D, g, aB, aC, aD, aE, aF, aG, aH, E, t, aI int32
	var aJ, aK, aL, aM, F, u, aN, aO, aP, aQ, aR, G, h, aS, aT, aU int32
	var aV, aW, aX, aY, H, l, aZ, a0, a1, a2, a3, a4, I, n, a5, a6 int32
	var a7, a8, a9, ba, J, i, bb, bc, bd, be, bf, bg, bh, K, v, bi int32
	var bj, bk, bl, bm, L, o, bn, N, bo, bp, bq, br, O, p, bs, P int32
	var bt, bu, bv, bw, Q, f, bx, by, bz, R, bA, bB, bC, bD, S, d int32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP, T, q, bQ, bR int32
	var bS, bT, bU, bV, U, j, bW, bX, bY, bZ, b0, b1, b2, V, W, X int32
	var x, Y, y, Z, aa, w int32
	ab = m.G0
	b = ab - 112
	m.G0 = b
	z = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		w = z
		goto b
	}
	r = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[245])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[246])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[247])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[248])))
	A = Fn11236(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[249]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[244])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[250])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[246])))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[247])))
	al = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[251])))
	B = Fn11236(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[252]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[253])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[254])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[255])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[246])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[247])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[256])))
	C = Fn11236(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[257]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
	D = Fn11236(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[269])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[246])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[270])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[271])))
	E = Fn11236(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[272]))) = E
	if E == 0 {
		goto a
	}
	t = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[273])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[246])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[274])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[275])))
	F = Fn11236(m, b+56, b+80, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276]))) = F
	if F == 0 {
		goto a
	}
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[277])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[246])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[278])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[279])))
	G = Fn11236(m, b+52, b+80, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[280]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[281])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[282])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	H = Fn11236(m, b+48, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[284]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[285])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[246])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[258])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[286])))
	I = Fn11236(m, b+44, b+80, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[287]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[288])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[289])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[246])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[290])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[291])))
	J = Fn11236(m, b+40, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[292]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[293])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[294])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[246])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[295])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[296])))
	K = Fn11236(m, b+36, b+80, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[297]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[267])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[298])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[246])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[278])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[299])))
	L = Fn11236(m, b+32, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[300]))) = L
	if L == 0 {
		goto a
	}
	o = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[258])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[301])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[246])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[303])))
	O = Fn11236(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[304]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	P = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[305])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[246])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[306])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[307])))
	Q = Fn11236(m, b+24, b+80, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[308]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[309])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[246])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[313])))
	S = Fn11236(m, b+20, b+80, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[268])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[259])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[260])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[315])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[316])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[310])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[317])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[318])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[246])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[319])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[320])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[321])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	T = Fn11236(m, b+16, b+80, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[322]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[324])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[325])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[246])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[326])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[327])))
	U = Fn11236(m, b+12, b+80, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[328]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[323])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[329])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[331])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[332])))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[333])))
	V = Fn11236(m, b+8, b+80, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[334]))) = V
	if V == 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < W {
		w = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	x = 0
	if X == x {
		aa = x
		goto c
	}
	w = x
b:
	m.G0 = b + 112
	return w
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	w = aa
	goto b
a:
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		w = z
		goto b
	}
	y = -1
	Z = Y + y
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	if Z != 0 {
		w = y
		goto b
	}
	aa = y
	goto c
}
func Fn11510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, G, aN, o, H, x, I, y, aO, aP, z, aQ, aR, aS, aT int32
	var p, aU, aV, aW, A, aX, aY, aZ, q, a0, a1, a2, J, K, a3, a4 int32
	var a5, a6, a7, r, L, N, s, O, P, Q, e, a8, a9, ba, bb, R int32
	var S, T, t, B, bc, bd, be, U, V, bf, bg, c, W, X, Y, Z int32
	var bh, C, bi, j, aa, ab, bj, bk, bl, ac, d, bm, bn, D, E, ad int32
	var ae, af, ag, ah, g, k, ai, h, aj, ak, al, am, bo, f, an, bp int32
	var bq, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l int32
	var aB, F, aC, aD, aE, aF, aG, aH, i, v, aI, aJ, w, aK, aL, n int32
	var br int64
	_, _, _, _ = aT, aW, a2, a7
	aM = m.G0
	b = aM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[335])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[336])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+124861, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Q = m.G1
	Fn11392(m, Q+90256, 512, Q+1743)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51400)
	a = m.M
b:
	aH = m.G1
	Fn11392(m, aH+90256, 513, aH+1743)
	a = m.M
	i = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		n = i
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = i
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = i
	goto d
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto A
	}
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+109862, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn11476(m, l3, H, b+96, A, b+88, l2, o, aX+94045, A)
	a = m.M
	if aY < A {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 125320
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+124861, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 94045
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[337])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+109862, b)
	a = m.M
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = 0
	aO = m.G1
	aP = Fn11476(m, l3, H, b+96, y, b+88, l2, o, aO+94045, y)
	a = m.M
	if aP < y {
		goto a
	}
	goto l
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	S = b + 100
	T = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[338])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[339])))
	if B != bc {
		goto E
	}
	U = 24
F:
	V = *(*int32)(unsafe.Add(a, uint32(t+U)))
	if V == 0 {
		goto m
	}
	bf = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, S, -2147483646, 0)
	a = m.M
	c = bf
G:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	Z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[340])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[341])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if j == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto J
	}
	ah = b + 100
	g = 0
	k = d
	ai = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = Fn11400(m, k, ah, ai)
	a = m.M
	if g == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[342])))
	if f == 0 {
		l = h
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[343])))
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+96, int32(-2147483647), f)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		i = ay
		goto k
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	i = aA
	goto k
m:
	bg = m.Env.PyObject_VectorcallDict(m, t, S, int32(-2147483646), int32(0))
	a = m.M
	c = bg
	goto G
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if bd&8 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = be
	goto F
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto i
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aD = F
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
M:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	l = 0
	goto q
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto N
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn11395(m, C)
	a = m.M
	if ac == 0 {
		goto h
	}
	d = ac
	goto o
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ah = b + 96
	g = E
	k = D
	ai = 2
	goto K
}
func Fn11511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aM, b, G, aN, o, H, x, I, y, aO, aP, z, aQ, aR, aS, aT int32
	var p, aU, aV, aW, A, aX, aY, aZ, q, a0, a1, a2, J, K, a3, a4 int32
	var a5, a6, a7, r, L, N, s, O, P, Q, e, a8, a9, ba, bb, R int32
	var S, T, t, B, bc, bd, be, U, V, bf, bg, c, W, X, Y, Z int32
	var bh, C, bi, j, aa, ab, bj, bk, bl, ac, d, bm, bn, D, E, ad int32
	var ae, af, ag, ah, g, k, ai, h, aj, ak, al, am, bo, f, an, bp int32
	var bq, u, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, l int32
	var aB, F, aC, aD, aE, aF, aG, aH, i, v, aI, aJ, w, aK, aL, n int32
	var br int64
	_, _, _, _ = aT, aW, a2, a7
	aM = m.G0
	b = aM - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 0
	G = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[344])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[345])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = br
	if l3 == 0 {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o < 0 {
		goto a
	}
	if o == 0 {
		goto j
	}
	H = l1 + l2<<2
	switch l2 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 1
	p = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 125320
	aU = m.G15
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+124861, b+16)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if s == 0 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		goto e
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
e:
	Q = m.G1
	Fn11392(m, Q+89535, 525, Q+1743)
	a = m.M
	n = 0
d:
	m.G0 = b + 112
	return n
A:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e != 0 {
		goto B
	}
	a8 = m.G1
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetString(m, ba, a8+51400)
	a = m.M
b:
	aH = m.G1
	Fn11392(m, aH+89535, 526, aH+1743)
	a = m.M
	i = 0
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if v == 0 {
		goto f
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto f
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		n = i
		goto d
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		n = i
		goto d
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		n = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	n = i
	goto d
a:
	r = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if r == 0 {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < L {
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	if N != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto c
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if J != 0 {
		goto A
	}
	K = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+100))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+109862, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn11476(m, l3, H, b+96, A, b+88, l2, o, aX+94045, A)
	a = m.M
	if aY < A {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if aZ != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 94045
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4681
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 125320
	a0 = m.G15
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+124861, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 94045
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[346])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+109862, b)
	a = m.M
	goto a
y:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < I {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	y = 0
	aO = m.G1
	aP = Fn11476(m, l3, H, b+96, y, b+88, l2, o, aO+94045, y)
	a = m.M
	if aP < y {
		goto a
	}
	goto l
B:
	bb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	S = b + 100
	T = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[338])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[339])))
	if B != bc {
		goto E
	}
	U = 24
F:
	V = *(*int32)(unsafe.Add(a, uint32(t+U)))
	if V == 0 {
		goto m
	}
	bf = m.T0[V].(func(*base.Module, int32, int32, int32, int32) int32)(m, t, S, -2147483646, 0)
	a = m.M
	c = bf
G:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		goto n
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Y {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y + 1
H:
	Z = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[340])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[341])))
	bi = *(*int32)(unsafe.Add(a, uint32(C)+12))
	j = m.Env.X_PyDict_GetItem_KnownHash(m, bh, C, bi)
	a = m.M
	if j == 0 {
		goto I
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aa {
		d = j
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = aa + 1
	d = j
o:
	bm = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bn = m.G12
	if bm == bn {
		goto J
	}
	ah = b + 100
	g = 0
	k = d
	ai = -2147483647
K:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	h = Fn11400(m, k, ah, ai)
	a = m.M
	if g == 0 {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aj {
		goto g
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ak
	if ak != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	al = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < al {
		goto p
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = am
	if am != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
p:
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bo = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[347])))
	if f == 0 {
		l = h
		goto q
	}
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = an + 1
L:
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[343])))
	u = m.Env.PyObject_VectorcallMethod(m, bq, b+96, int32(-2147483647), f)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto r
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
r:
	aq = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
s:
	as = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	au = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < au {
		goto u
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	if av != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
u:
	if u == 0 {
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aw {
		goto v
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = ax
	if ax != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
v:
	ay = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < az {
		i = ay
		goto k
	}
	aA = m.G5
	*(*int32)(unsafe.Add(a, uint32(aA))) = az + 1
	i = aA
	goto k
m:
	bg = m.Env.PyObject_VectorcallDict(m, t, S, int32(-2147483646), int32(0))
	a = m.M
	c = bg
	goto G
E:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(B)+85)))
	if bd&8 == 0 {
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(B)+28))
	U = be
	goto F
q:
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aB {
		goto i
	}
	F = aB + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		aD = F
		goto M
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC
M:
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
i:
	if l == 0 {
		goto b
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aF {
		goto b
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aG
	if aG != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
h:
	l = 0
	goto q
I:
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab == 0 {
		goto N
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn11395(m, C)
	a = m.M
	if ac == 0 {
		goto h
	}
	d = ac
	goto o
J:
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
O:
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ae {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + 1
P:
	af = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < af {
		goto w
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	if ag != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	ah = b + 96
	g = E
	k = D
	ai = 2
	goto K
}
