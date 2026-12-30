//go:build !arm64 && !amd64

package p117

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p116"
	"unsafe"
)

func Fn231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, H, I, e, o, l, J, f, b, p, q int32
	var g, K, h, L, N, r, s, O, P, Q, R, i, S, T, t, u int32
	var U, V, W, X, j, Y, Z, v, w, aa, ab, ac, ad, d, ae, af int32
	var ag, x, y, z, ah, ai, aj, k, c int32
	var n, A int64
	B = m.Env.PyThreadState_Get(m)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	n = m.Env.PyInterpreterState_GetID(m, C)
	a = m.M
	if n == -1 {
		k = 0
		goto b
	}
	D = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[0])))
	if A != -1 {
		goto j
	}
	E = m.G1
	*(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[0]))) = n
k:
	I = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[1])))
	if e == 0 {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		k = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 1
	return e
a:
	Fn232(m, c)
	a = m.M
	return 0
b:
	return k
j:
	if A == n {
		goto k
	}
	F = m.G1
	G = m.G3
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	m.Env.PyErr_SetString(m, H, F+117061)
	a = m.M
	return 0
l:
	l = 0
	J = m.G1
	f = m.Env.PyObject_GetAttrString(m, l0, J+64574)
	a = m.M
	if f == l {
		c = l
		goto a
	}
	b = m.Env.PyModule_NewObject(m, f)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
c:
	if b == 0 {
		c = l
		goto a
	}
	g = m.Env.PyModule_GetDict(m, b)
	a = m.M
	if g == 0 {
		c = b
		goto a
	}
	K = m.G1
	h = m.Env.PyObject_GetAttrString(m, l0, K+44327)
	a = m.M
	if h == 0 {
		goto m
	}
	L = m.G1
	N = m.Env.PyDict_SetItemString(m, g, L+100161, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
d:
	if !(0 <= N) {
		c = b
		goto a
	}
n:
	R = m.G1
	i = m.Env.PyObject_GetAttrString(m, l0, R+49140)
	a = m.M
	if i == 0 {
		goto o
	}
	S = m.G1
	T = m.Env.PyDict_SetItemString(m, g, S+105366, i)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
e:
	if 0 <= T {
		goto f
	}
	c = b
	goto a
m:
	O = m.G4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_ExceptionMatches(m, P)
	a = m.M
	if Q == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto n
f:
	X = m.G1
	j = m.Env.PyObject_GetAttrString(m, l0, X+8029)
	a = m.M
	if j == 0 {
		goto p
	}
	Y = m.G1
	Z = m.Env.PyDict_SetItemString(m, g, Y+105453, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
g:
	if 0 <= Z {
		goto h
	}
	c = b
	goto a
o:
	U = m.G4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = m.Env.PyErr_ExceptionMatches(m, V)
	a = m.M
	if W == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto f
h:
	ad = m.G1
	d = m.Env.PyObject_GetAttrString(m, l0, ad+19458)
	a = m.M
	if d == 0 {
		goto q
	}
	ae = m.G5
	if d != ae {
		goto r
	}
	x = 0
s:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto i
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if x == 0 {
		k = b
		goto b
	}
	c = b
	goto a
p:
	aa = m.G4
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	ac = m.Env.PyErr_ExceptionMatches(m, ab)
	a = m.M
	if ac == 0 {
		c = b
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	goto h
q:
	ah = m.G4
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = m.Env.PyErr_ExceptionMatches(m, ai)
	a = m.M
	if aj != 0 {
		goto t
	}
	c = b
	goto a
r:
	af = m.G1
	ag = m.Env.PyDict_SetItemString(m, g, af+104059, d)
	a = m.M
	x = int32(uint32(ag) >> 31)
	goto s
t:
	m.Env.PyErr_Clear(m)
	a = m.M
	k = b
	goto b
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bV = *(*int64)(unsafe.Add(a, uint32(bh)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 25476
	bk = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bk
	if -1 < l2 {
		goto E
	}
	aj = k + 7192
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if -1 < l2 {
		goto G
	}
	ak = k + 27538
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ak
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, k+124398, b)
	a = m.M
a:
	bf = m.G1
	Fn248(m, bf+25455, 1951, bf+3496)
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
	c = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ar + 20011
	bq = m.G4
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, ar+124562, b+32)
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
	Fn248(m, a8+25455, O, a8+3496)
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
	bj = Fn344(m, l3, l1+l2<<2, b+56, b+64, l2, R, bi+25476)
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
	aj = k + 6718
	goto F
G:
	ak = k + 124857
	goto H
J:
	at = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bu = m.G16
	bv = m.G1
	if at == bu {
		goto P
	}
	au = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[4])))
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
	bA = Fn413(m, h, aE, b+76, b+68, b+72, aD)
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
	bF = m.Env.PyErr_Format(m, bE, bC+65605, b+48)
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[5])))
	d = m.T0[aO].(func(*base.Module, int32, int32) int32)(m, l, bH)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d
	ab = 1953
	if d == 0 {
		u = ab
		goto d
	}
	bI = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[6])))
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
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, P, aS, u, Q, B, R, C, S, aT, aU, D, T, E, U int32
	var v, aV, aW, aX, aY, aZ, V, F, G, W, a0, X, Y, H, i, j int32
	var a1, a2, a3, a4, Z, aa, a5, a6, a7, I, a8, n, ab, ac, a9, ba int32
	var bb, ad, e, bc, bd, J, K, ae, af, ag, ah, o, ai, k, aj, c int32
	var ak, al, am, an, be, bf, bg, bh, ao, ap, h, aq, ar, bi, L, bj int32
	var p, as, at, bk, bl, bm, au, av, aw, f, bn, bo, N, O, ax, ay int32
	var az, aA, q, aB, aC, l, g, aD, aE, aF, aG, r, aH, d, w, aI int32
	var aJ, x, aK, aL, s, y, bp, bq, br, z, aM, aN, A, aO, aP, aQ int32
	var t int32
	var bs int64
	_, _ = aX, br
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aS
	bs = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bs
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
	Q = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 39585
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, v+124398, b)
	a = m.M
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto h
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto h
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aP
	if aP != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	aQ = m.G1
	Fn907(m, aQ+39563, 116, aQ+4337)
	a = m.M
	t = 0
f:
	m.G0 = b + 80
	return t
d:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aM {
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aN
	if aN != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 39585
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, y+124398, b+32)
	a = m.M
	goto d
z:
	s = i + 2
	goto c
A:
	s = i + 3
	goto c
g:
	aa = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	a7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[10])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+12))
	n = m.Env.X_PyDict_GetItem_KnownHash(m, a7, I, a8)
	a = m.M
	if n == 0 {
		goto B
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ab {
		e = n
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ab + 1
	e = n
n:
	bc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bd = m.G12
	if bc == bd {
		goto C
	}
	o = e
	ai = b + 60
	k = 0
	aj = -2147483647
D:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = k
	c = Fn902(m, o, ai, aj)
	a = m.M
	if k == 0 {
		goto i
	}
	ak = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ak {
		goto i
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = al
	if al != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	am = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < am {
		goto o
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = an
	if an != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
o:
	if c == 0 {
		goto a
	}
	be = m.G18
	if c == be {
		goto p
	}
	bf = m.G17
	if c == bf {
		goto p
	}
	bg = m.G5
	if c != bg {
		goto E
	}
p:
	bh = m.G18
	ap = base.B2i32(c == bh)
F:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap == 0 {
		goto G
	}
	if 1073741823 < h {
		goto q
	}
	aq = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	ar = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[11])))
	bj = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bi, L, bj)
	a = m.M
	if p == 0 {
		goto H
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < as {
		f = p
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = as + 1
	f = p
r:
	bn = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bo = m.G12
	if bn == bo {
		goto I
	}
	q = f
	aB = -2147483647
	aC = b + 60
	l = 0
J:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l
	g = Fn902(m, q, aC, aB)
	a = m.M
	if l == 0 {
		goto j
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aD {
		goto j
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aE
	if aE != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
j:
	aF = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
s:
	if g == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	if r == 1073741823 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		d = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = g
b:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto k
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto k
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
k:
	x = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if x == 0 {
		t = d
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aK {
		t = d
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aL
	if aL != 0 {
		t = d
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	t = d
	goto f
t:
	V = (2 - l2) & 3
	if V == 0 {
		H = l2
		goto K
	}
	F = l2
	G = b + 72 + l2<<2
	W = V
L:
	a0 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a0 == 0 {
		s = F
		goto c
	}
	X = F + 1
	Y = W + -1
	if Y != 0 {
		F = X
		G = G + 4
		W = Y
		goto L
	}
	H = X
K:
	if uint32(l2+1) < 3 {
		goto g
	}
	i = H
	j = b + 72 + H<<2
M:
	a1 = *(*int32)(unsafe.Add(a, uint32(j)))
	if a1 == 0 {
		s = i
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if a2 != 0 {
		goto N
	}
	s = i + 1
	goto c
w:
	aY = m.G1
	aZ = Fn946(m, l3, Q, b+56, b+72, l2, u, aY+39585)
	a = m.M
	if aZ < 0 {
		goto d
	}
	goto t
l:
	if l2 != 2 {
		goto y
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = E
	goto g
m:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	aT = m.G1
	aU = Fn946(m, l3, Q, b+56, b+72, l2, u, aT+39585)
	a = m.M
	if aU < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto g
	}
	goto t
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = B
	goto m
N:
	a3 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if a3 == 0 {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if a4 == 0 {
		goto A
	}
	Z = i + 4
	if Z != 2 {
		i = Z
		j = j + 16
		goto M
	}
	goto g
a:
	aH = m.G1
	Fn907(m, aH+39563, 117, aH+4337)
	a = m.M
	d = 0
	goto b
B:
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac == 0 {
		goto S
	}
	a9 = m.G22
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, ac, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
S:
	ad = Fn904(m, I)
	a = m.M
	if ad == 0 {
		goto a
	}
	e = ad
	goto n
C:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ae {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ae + 1
T:
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < af {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = af + 1
U:
	ag = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ag {
		goto u
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ah
	if ah != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	o = J
	ai = b + 56
	k = K
	aj = 2
	goto D
V:
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto a
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
E:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if ao < 0 {
		goto V
	}
	ap = ao
	goto F
G:
	if 1073741823 < h {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
	if h == 1073741823 {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		d = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = c
	goto b
H:
	at = m.Env.PyErr_Occurred(m)
	a = m.M
	if at == 0 {
		goto W
	}
	bk = m.G22
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, at, bl)
	a = m.M
	if bm == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	au = Fn904(m, L)
	a = m.M
	if au != 0 {
		f = au
		goto r
	}
	goto a
I:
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
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	q = N
	aB = 2
	aC = b + 56
	l = O
	goto J
}
func Fn1340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	by = *(*int64)(unsafe.Add(a, uint32(a1)+uint32(_consts[12])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 124857
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, y+124398, b)
	a = m.M
b:
	aZ = m.G1
	Fn1300(m, aZ+87654, 18, aZ+1336)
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
	Fn1300(m, aW+87654, 19, aW+1336)
	a = m.M
	p = 0
	goto e
f:
	bf = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[15])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[13])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[16])))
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
	j = Fn1303(m, s, ae, af)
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
	T = Fn1302(m, F)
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
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	F = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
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
	a3 = Fn1341(m, l3, l1+l2<<2, b+64, b+60, l2, D, a2+93776)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 124857
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, w+124398, b+32)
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
	Z = Fn1302(m, G)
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[17])))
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
	aE = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[18])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[17])))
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
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6718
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
	bf = m.Env.PyErr_Format(m, be, g+124398, b)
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
	Fn1610(m, aW+71855, 256, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124398, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+51173)
	a = m.M
a:
	aE = m.G1
	Fn1610(m, aE+71855, 262, aE+1428)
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
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+72198)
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
	aj = g + 7192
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[22])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[24])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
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
func Fn1726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6718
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
	bf = m.Env.PyErr_Format(m, be, g+124398, b)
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
	Fn1610(m, aW+71981, 319, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 72198
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124398, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+51173)
	a = m.M
a:
	aE = m.G1
	Fn1610(m, aE+71981, 325, aE+1428)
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
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+72198)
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
	aj = g + 7192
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[22])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[24])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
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
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 68760
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6718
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
	bf = m.Env.PyErr_Format(m, be, g+124398, b)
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
	Fn1610(m, aW+68643, 477, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 68760
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124398, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+51173)
	a = m.M
a:
	aE = m.G1
	Fn1610(m, aE+68643, 483, aE+1428)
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
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+68760)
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
	aj = g + 7192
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[22])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[24])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[26])))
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
func Fn1744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[21])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6718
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
	bf = m.Env.PyErr_Format(m, be, g+124398, b)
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
	Fn1610(m, aW+11323, 594, aW+1428)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11429
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	br = m.G15
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+124398, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+51173)
	a = m.M
a:
	aE = m.G1
	Fn1610(m, aE+11323, 600, aE+1428)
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
	a1 = Fn1695(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+11429)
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
	aj = g + 7192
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[22])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[23])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[24])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[27])))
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
func Fn3301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, a8, ah, K, ai, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 9954
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124398, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn3188(m, aI+9945, 27, aI+2677)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 9954
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+124398, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G10
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G10
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G18
	if base.F64_lt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn3302(m, l3, U, b+56, E, b+72, l2, r, aQ+9954, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn3302(m, l3, U, b+56, B, b+72, l2, r, aL+9954, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G17
	h = bF
	goto k
q:
	bE = m.G18
	if ay < 0 {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn3188(m, aw+9945, 29, aw+2677)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(0))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G17
	e = bD
	goto a
y:
	a6 = m.G26
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G26
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G26
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G18
	if base.F64_lt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G18
	if base.F64_lt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	if 1 < uint32(af) {
		goto b
	}
	a4 = m.G18
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	e = a4
	goto a
S:
	a5 = m.G18
	if af == 0 {
		e = a5
		goto a
	}
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G27
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G17
	bm = m.G18
	if ap < 0 {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G10
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G18
	if base.F64_gt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	a8 = m.G18
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		h = a8
		goto k
	}
	if uint32(K) < uint32(ai) {
		goto i
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G18
	if base.F64_gt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	bf = m.G18
	if 1 < uint32(ao) {
		e = bf
		goto a
	}
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		goto b
	}
	goto c
Z:
	if ao == 0 {
		goto b
	}
	bg = m.G18
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = bg
	goto a
T:
	bn = m.G31
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G31
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G18
	if t != 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G32
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G32
	if au != bx {
		goto af
	}
	by = Fn3304(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G32
	if ar != bu {
		goto c
	}
	bv = Fn3303(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G18
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if at < 0 {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G31
	if au != bz {
		goto c
	}
	bA = Fn3305(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aJ, b, T, aK, r, U, z, V, A, W, B, aL, aM, C, X, D int32
	var Y, s, aN, aO, aP, E, aQ, aR, Z, F, G, aa, aS, ab, ac, H int32
	var f, g, aT, aU, aV, aW, ad, c, d, k, aX, ae, aY, aZ, a0, I int32
	var a1, a2, a3, af, a4, a5, a6, ag, a7, l, J, ah, K, ai, a8, aj int32
	var ak, al, n, am, L, N, O, a9, ba, P, an, bb, Q, bc, bd, be int32
	var ao, bf, bg, bh, bi, bj, ap, bk, bl, bm, aq, bn, ar, bo, t, R int32
	var u, bp, bq, br, S, as, bs, v, bt, at, bu, bv, bw, au, bx, by int32
	var bz, bA, bB, bC, bD, av, aw, o, ax, ay, bE, bF, h, az, e, aA int32
	var aB, aC, aD, p, w, bG, bH, bI, x, aE, aF, y, aG, aH, aI, q int32
	var bJ int64
	var bK, bL, i, j float64
	_, _ = aP, bI
	aJ = m.G0
	b = aJ - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	T = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aK
	bJ = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bJ
	if l3 == 0 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if r < 0 {
		goto e
	}
	if r == 0 {
		goto m
	}
	U = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto n
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 10744
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aN = m.G15
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	aP = m.Env.PyErr_Format(m, aO, s+124398, b)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aG {
		goto j
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aH
	if aH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aI = m.G1
	Fn3188(m, aI+10735, 47, aI+2677)
	a = m.M
	q = 0
g:
	m.G0 = b + 80
	return q
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aE {
		goto f
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aF
	if aF != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = p
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 10744
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bG = m.G15
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	bI = m.Env.PyErr_Format(m, bH, w+124398, b+32)
	a = m.M
	goto e
w:
	p = f + 2
	goto d
x:
	p = f + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aX = m.G10
	if k != aX {
		goto y
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aY = m.G10
	if ae != aY {
		goto z
	}
	bK = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bL = *(*float64)(unsafe.Add(a, uint32(d)+8))
	aZ = m.G18
	if base.F64_gt(bL, bK) == 0 {
		goto b
	}
	e = aZ
a:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aA {
		goto o
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aB
	if aB != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	if c == 0 {
		q = e
		goto g
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		q = e
		goto g
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		q = e
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = e
	goto g
p:
	Z = (2 - l2) & 3
	if Z == 0 {
		H = l2
		goto A
	}
	F = l2
	G = b + 72 + l2<<2
	aa = Z
B:
	aS = *(*int32)(unsafe.Add(a, uint32(G)))
	if aS == 0 {
		p = F
		goto d
	}
	ab = F + 1
	ac = aa + -1
	if ac != 0 {
		F = ab
		G = G + 4
		aa = ac
		goto B
	}
	H = ab
A:
	if uint32(l2+1) < 3 {
		goto h
	}
	f = H
	g = b + 72 + H<<2
C:
	aT = *(*int32)(unsafe.Add(a, uint32(g)))
	if aT == 0 {
		p = f
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if aU != 0 {
		goto D
	}
	p = f + 1
	goto d
t:
	E = 0
	aQ = m.G1
	aR = Fn3302(m, l3, U, b+56, E, b+72, l2, r, aQ+10744, E)
	a = m.M
	if aR < E {
		goto e
	}
	goto p
m:
	if l2 != 2 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < X {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = X + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Y {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Y + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = D
	goto h
n:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < W {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = W + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	B = 0
	aL = m.G1
	aM = Fn3302(m, l3, U, b+56, B, b+72, l2, r, aL+10744, B)
	a = m.M
	if aM < B {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto p
u:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto n
D:
	aV = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if aV == 0 {
		goto w
	}
	aW = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if aW == 0 {
		goto x
	}
	ad = f + 4
	if ad != 2 {
		f = ad
		g = g + 16
		goto C
	}
	goto h
k:
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		e = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = az + 1
	e = h
	goto a
i:
	bF = m.G17
	h = bF
	goto k
q:
	bE = m.G18
	if 0 < ay {
		h = bE
		goto k
	}
	goto i
l:
	if o == 0 {
		goto i
	}
	if l&2 != 0 {
		goto I
	}
	ax = o
J:
	ay = ax
	goto q
r:
	aw = m.G1
	Fn3188(m, aw+10735, 49, aw+2677)
	a = m.M
	e = 0
	goto a
c:
	av = m.Env.PyObject_RichCompare(m, d, c, int32(4))
	a = m.M
	if av != 0 {
		e = av
		goto a
	}
	goto r
b:
	bD = m.G17
	e = bD
	goto a
y:
	a6 = m.G26
	if k != a6 {
		goto K
	}
	if d == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = m.G26
	if ag != a7 {
		goto L
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l != J {
		goto M
	}
	n = int32(uint32(l) >> 3)
N:
	if n == 0 {
		goto i
	}
	if n == 1 {
		goto O
	}
	am = n<<2 + 8
	L = d + am
	N = n
	O = c + am
P:
	a9 = *(*int32)(unsafe.Add(a, uint32(L)))
	ba = *(*int32)(unsafe.Add(a, uint32(O)))
	P = a9 - ba
	if uint32(N) < 2 {
		o = P
		goto l
	}
	an = -4
	if P == 0 {
		L = L + an
		N = N + -1
		O = O + an
		goto P
	}
	o = P
	goto l
z:
	a0 = m.G26
	if ae != a0 {
		goto c
	}
	i = *(*float64)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(I) {
		goto Q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = m.G18
	if base.F64_gt(i, base.F64_convert_i32_s(a1*(1-I&3))) == 0 {
		goto b
	}
	e = a2
	goto a
Q:
	if uint64(base.I64_reinterpret_f64(i)<<1) < 18437736874454810624 {
		goto R
	}
	a3 = m.G18
	if base.F64_gt(i, float64(0)) == 0 {
		goto b
	}
	e = a3
	goto a
R:
	af = I & 3
	if base.F64_ge(i, float64(0)) == 0 {
		goto S
	}
	a4 = m.G18
	if 1 < uint32(af) {
		e = a4
		goto a
	}
	if base.F64_lt(i, float64(1.073741824e+09)) == 0 {
		goto c
	}
	goto b
S:
	if af == 0 {
		goto b
	}
	a5 = m.G18
	if base.F64_gt(i, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	e = a5
	goto a
O:
	bB = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = bB - bC
	goto l
K:
	bh = m.G27
	if k != bh {
		goto T
	}
	if d == c {
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bj = m.G27
	if bi != bj {
		goto c
	}
	ap = m.Env.PyUnicode_Compare(m, d, c)
	a = m.M
	if ap != -1 {
		goto U
	}
	bk = m.Env.PyErr_Occurred(m)
	a = m.M
	if bk != 0 {
		goto r
	}
U:
	bl = m.G17
	bm = m.G18
	if 0 < ap {
		goto V
	}
	aq = bl
W:
	e = aq
	goto a
L:
	bb = m.G10
	if ag != bb {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 15 < uint32(Q) {
		goto X
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = m.G18
	if base.F64_lt(j, base.F64_convert_i32_s(bc*(1-Q&3))) == 0 {
		goto b
	}
	e = bd
	goto a
M:
	ah = 3
	K = l & ah
	ai = J & ah
	if uint32(ai) < uint32(K) {
		goto i
	}
	a8 = m.G18
	if uint32(K) < uint32(ai) {
		h = a8
		goto k
	}
	aj = 3
	ak = int32(uint32(l) >> (uint(aj) % 32))
	al = (ak - int32(uint32(J)>>(uint(aj)%32))) * (1 - K)
	if al != 0 {
		ay = al
		goto q
	}
	n = ak
	goto N
X:
	if uint64(base.I64_reinterpret_f64(j)<<1) < 18437736874454810624 {
		goto Y
	}
	be = m.G18
	if base.F64_lt(j, float64(0)) == 0 {
		goto b
	}
	e = be
	goto a
Y:
	ao = Q & 3
	if base.F64_ge(j, float64(0)) == 0 {
		goto Z
	}
	if 1 < uint32(ao) {
		goto b
	}
	bf = m.G18
	if base.F64_lt(j, float64(1.073741824e+09)) != 0 {
		e = bf
		goto a
	}
	goto c
Z:
	bg = m.G18
	if ao == 0 {
		e = bg
		goto a
	}
	if base.F64_gt(j, float64(-1.073741824e+09)) == 0 {
		goto c
	}
	goto b
T:
	bn = m.G31
	if k != bn {
		goto aa
	}
	if d == c {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bo = m.G31
	if ar != bo {
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t < R {
		goto ac
	}
	u = R
ad:
	if u != 0 {
		goto ae
	}
	bp = m.G18
	if t == 0 {
		goto b
	}
	e = bp
	goto a
V:
	aq = bm
	goto W
aa:
	bw = m.G32
	if k != bw {
		goto c
	}
	if d == c {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bx = m.G32
	if au != bx {
		goto af
	}
	by = Fn3329(m, d, c)
	a = m.M
	e = by
	goto a
ab:
	bu = m.G32
	if ar != bu {
		goto c
	}
	bv = Fn3328(m, d, c)
	a = m.M
	e = bv
	goto a
ae:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	S = bq - br
	if u < 2 {
		v = S
		goto s
	}
	if S != 0 {
		v = S
		goto s
	}
	as = 16
	bs = m.Env.Memcmp(m, d+as, c+as, u)
	a = m.M
	v = bs
s:
	bt = m.G18
	if v != 0 {
		goto ag
	}
	at = t - R
ah:
	if 0 < at {
		e = bt
		goto a
	}
	goto b
ac:
	u = t
	goto ad
ag:
	at = v
	goto ah
af:
	bz = m.G31
	if au != bz {
		goto c
	}
	bA = Fn3330(m, d, c)
	a = m.M
	e = bA
	goto a
I:
	ax = 0 - o
	goto J
}
func Fn3364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bb, b, ag, bc, z, ah, O, ai, P, aj, Q, bd, be, R, ak, S int32
	var al, A, bf, bg, bh, T, bi, bj, am, U, V, an, bk, ao, ap, W int32
	var j, k, bl, bm, bn, bo, aq, bp, ar, p, X, as, bq, br, B, at int32
	var bs, bt, au, av, C, bu, aw, ax, d, Y, D, E, c, i, e, bv int32
	var bw, ay, bx, Z, az, aa, aA, ab, aB, ac, aC, aD, by, bz, bA, aE int32
	var aF, aG, aH, q, f, aI, aJ, aK, aL, bB, bC, l, ad, aM, aN, aO int32
	var bD, bE, bF, bG, bH, bI, bJ, bK, aP, aQ, bL, n, r, aR, aS, aT int32
	var s, t, u, v, aU, aV, F, w, o, aW, bM, ae, G, H, af, aX int32
	var g, h, aY, aZ, I, a0, a1, J, a2, a3, x, K, bN, bO, bP, L int32
	var a4, a5, N, a6, a7, a8, y int32
	var bQ, bR, bS, a9, ba int64
	var bT float64
	_, _ = bh, bP
	bb = m.G0
	b = bb - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	ag = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bQ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bQ
	if l3 == 0 {
		goto o
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto o
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto y
	case 1:
		goto p
	case 2:
		goto z
	default:
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 57899
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27538
	bf = m.G15
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+124398, b)
	a = m.M
d:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		goto i
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a6 {
		goto i
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a7
	if a7 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
i:
	a8 = m.G1
	Fn3188(m, a8+57890, 165, a8+2677)
	a = m.M
	y = 0
e:
	m.G0 = b + 80
	return y
c:
	L = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if L == 0 {
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < a4 {
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = a5
	if a5 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 57899
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+124398, b+32)
	a = m.M
	goto c
B:
	x = j + 2
	goto a
C:
	x = j + 3
	goto a
f:
	bp = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(b)+76))
	p = *(*int32)(unsafe.Add(a, uint32(b)+72))
	X = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[30])))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		B = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[30])))
	B = br
D:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = m.G14
	if at == bs {
		goto E
	}
	bt = m.G13
	if at != bt {
		goto F
	}
E:
	au = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < au {
		av = 0
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = au + 1
	av = 0
G:
	ax = 0
	d = p
	Y = av
H:
	D = ax
	E = 0
	c = B
j:
	i = D
	e = E
I:
	if Y != 0 {
		goto J
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G14
	ay = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bv != bw {
		goto K
	}
	if ay <= i {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(bx+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(Z)))
	if az < 1073741824 {
		ab = Z
		aB = az
		goto q
	}
	ac = Z
r:
	q = i + 1
	f = ac
L:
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
	if f == ar {
		goto s
	}
	aK = Fn3365(m, f, ar)
	a = m.M
	if 0 <= aK {
		goto M
	}
	aT = 169
N:
	s = aT
	t = f
	u = d
	v = c
t:
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aU {
		F = s
		w = t
		o = v
		goto l
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aV
	if aV != 0 {
		F = s
		w = t
		o = v
		goto l
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	F = s
	w = t
	o = v
l:
	aW = m.G1
	Fn3188(m, aW+57890, F, aW+2677)
	a = m.M
	if o != 0 {
		goto O
	}
	g = w
	h = 0
h:
	if g == 0 {
		goto m
	}
	aY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aY {
		goto m
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aZ
	if aZ != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
m:
	I = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if I == 0 {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a0 {
		goto n
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a1
	if a1 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
n:
	J = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if J == 0 {
		y = h
		goto e
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a2 {
		y = h
		goto e
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a3
	if a3 != 0 {
		y = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	y = h
	goto e
u:
	am = (2 - l2) & 3
	if am == 0 {
		W = l2
		goto P
	}
	U = l2
	V = b + 72 + l2<<2
	an = am
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(V)))
	if bk == 0 {
		x = U
		goto a
	}
	ao = U + 1
	ap = an + -1
	if ap != 0 {
		U = ao
		V = V + 4
		an = ap
		goto Q
	}
	W = ao
P:
	if uint32(l2+1) < 3 {
		goto f
	}
	j = W
	k = b + 72 + W<<2
R:
	bl = *(*int32)(unsafe.Add(a, uint32(k)))
	if bl == 0 {
		x = j
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if bm != 0 {
		goto S
	}
	x = j + 1
	goto a
y:
	T = 0
	bi = m.G1
	bj = Fn3302(m, l3, ah, b+56, T, b+72, l2, z, bi+57899, T)
	a = m.M
	if bj < T {
		goto c
	}
	goto u
o:
	if l2 != 2 {
		goto A
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = ak + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = al + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = S
	goto f
p:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aj {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = aj + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = P
	Q = 0
	bd = m.G1
	be = Fn3302(m, l3, ah, b+56, Q, b+72, l2, z, bd+57899, Q)
	a = m.M
	if be < Q {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto u
z:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ai {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ai + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = O
	goto p
S:
	bn = *(*int32)(unsafe.Add(a, uint32(k+8)))
	if bn == 0 {
		goto B
	}
	bo = *(*int32)(unsafe.Add(a, uint32(k+12)))
	if bo == 0 {
		goto C
	}
	aq = j + 4
	if aq != 2 {
		j = aq
		k = k + 16
		goto R
	}
	goto f
v:
	if 1073741823 < ae {
		g = G
		h = H
		goto h
	}
	aX = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af))) = aX
	if aX != 0 {
		g = G
		h = H
		goto h
	}
	m.Env.X_Py_Dealloc(m, af)
	a = m.M
	g = G
	h = H
	goto h
F:
	C = m.Env.PyObject_GetIter(m, p)
	a = m.M
	if C == 0 {
		F = 168
		w = 0
		o = B
		goto l
	}
	bu = *(*int32)(unsafe.Add(a, uint32(C)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+112))
	if aw != 0 {
		ax = -1
		d = C
		Y = aw
		goto H
	}
	s = 168
	t = 0
	u = C
	v = B
	goto t
X:
	aL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G26
	bC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[31])))
	if aL != bB {
		goto Y
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ad&1 == 0 {
		goto Z
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aM {
		r = l
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aM + 1
	r = l
w:
	aR = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aR {
		D = q
		E = f
		c = r
		goto j
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		D = q
		E = f
		c = r
		goto j
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	D = q
	E = f
	c = r
	goto j
g:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if aG <= 1073741823 {
		goto aa
	}
	g = e
	h = c
	goto h
J:
	aC = m.T0[Y].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if aC != 0 {
		q = i
		f = aC
		goto L
	}
	aD = m.Env.PyErr_Occurred(m)
	a = m.M
	if aD == 0 {
		goto g
	}
	by = m.G25
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn3213(m, aD, bz)
	a = m.M
	if bA != 0 {
		goto ab
	}
	s = 168
	t = e
	u = d
	v = c
	goto t
q:
	*(*int32)(unsafe.Add(a, uint32(ab))) = aB + 1
	ac = ab
	goto r
K:
	if ay <= i {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d+16+i<<2)))
	aA = *(*int32)(unsafe.Add(a, uint32(aa)))
	if 1073741823 < aA {
		ac = aa
		goto r
	}
	ab = aa
	aB = aA
	goto q
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
aa:
	aH = aG + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	ae = aH
	G = e
	H = c
	af = c
	goto v
s:
	goto X
M:
	if aK == 0 {
		i = q
		e = f
		goto I
	}
	goto s
b:
	if n != 0 {
		r = n
		goto w
	}
	aT = 170
	goto N
ac:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aN != 0 {
		goto ad
	}
	aQ = aP
ae:
	bL = m.Env.PyLong_FromLong(m, aQ+1)
	a = m.M
	n = bL
	goto b
Y:
	bI = m.G10
	if aL != bI {
		goto af
	}
	bT = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bJ = m.Env.PyFloat_FromDouble(m, base.F64_add(bT, float64(1)))
	a = m.M
	n = bJ
	goto b
Z:
	aN = ad & 2
	aO = int32(uint32(ad) >> 3)
	if aO == 1 {
		goto ac
	}
	if aO != 2 {
		goto ag
	}
	bR = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bS = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a9 = bR<<30 | bS
	if aN != 0 {
		goto ah
	}
	ba = a9
ai:
	bD = m.Env.PyLong_FromLongLong(m, ba+1)
	a = m.M
	n = bD
	goto b
ag:
	bE = m.G26
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+48))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.T0[bG].(func(*base.Module, int32, int32) int32)(m, c, l)
	a = m.M
	n = bH
	goto b
ah:
	ba = 0 - a9
	goto ai
af:
	bK = m.Env.PyNumber_InPlaceAdd(m, c, l)
	a = m.M
	n = bK
	goto b
ad:
	aQ = 0 - aP
	goto ae
O:
	bM = *(*int32)(unsafe.Add(a, uint32(o)))
	ae = bM
	G = w
	H = 0
	af = o
	goto v
}
func Fn3606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[33])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27538
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+124398, b)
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
	Fn3445(m, a3+100649, 217, a3+4445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 100700
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27538
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+124398, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[34])))
	T = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[35])))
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
	Fn3426(m, A)
	a = m.M
	Fn3426(m, C)
	a = m.M
	Fn3426(m, D)
	a = m.M
	Fn3426(m, B)
	a = m.M
	aT = m.G1
	Fn3445(m, aT+100649, E, aT+4445)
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
	bc = Fn3571(m, l3, aa, b+56, P, b+72, l2, x, bb+100700, P)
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
	a7 = Fn3571(m, l3, aa, b+56, L, b+72, l2, x, a6+100700, L)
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
	an = Fn3464(m, T)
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
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[36])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[37])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[37])))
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
	c = Fn3607(m, g, k)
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
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[38])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[38])))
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
func Fn3656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[40])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124398, b)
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
	Fn3445(m, aQ+50386, 420, aQ+4445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+124398, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[41])))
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
	Fn3445(m, aE+50386, g, aE+4445)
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
	aZ = Fn3571(m, l3, P, b+64, G, b+80, l2, t, aY+50441, G)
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
	aU = Fn3571(m, l3, P, b+64, D, b+80, l2, t, aT+50441, D)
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
	Fn3445(m, aF+50386, 427, aF+4445)
	a = m.M
	l = 0
	goto k
F:
	a9 = m.G18
	if d == a9 {
		goto r
	}
	ba = m.G17
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G18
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[42])))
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
	bf = m.G18
	if f == bf {
		goto t
	}
	bg = m.G17
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G18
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
	q = Fn3635(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[43])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G27
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	n = 427
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[44])))
	o = Fn3655(m, b+92, bo)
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
	bp = m.G9
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	p = Fn3456(m, bq, b+68, -2147483647, w)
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
	Fn3493(m, p, k, k, k)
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
	am = Fn3595(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[42])))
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
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 22536
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+124398, b+16)
	a = m.M
b:
	a0 = m.G1
	Fn3445(m, a0+22482, 470, a0+4445)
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
	Fn3445(m, aX+22482, 477, aX+4445)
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
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[47])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[46])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[48])))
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
	bn = m.Env.PyErr_Format(m, bm, bk+65605, b)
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
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[49])))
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
	a4 = Fn3571(m, l3, l1+l2<<2, b+72, H, b+68, l2, F, a3+22536, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 22536
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 124857
	a5 = m.G15
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, w+124398, b+48)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[50])))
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[46])))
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
	bz = Fn3483(m, aF, by)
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
func Fn3695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 46735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 124857
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+124398, b)
	a = m.M
a:
	a6 = m.G1
	Fn3445(m, a6+46722, 836, a6+4445)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
p:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[51])))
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
	bq = Fn3444(m, k, bp)
	a = m.M
	if bq != 0 {
		goto C
	}
	Fn3447(m, k, f, u, g)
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
	Fn3445(m, a3+46722, y, a3+4445)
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
	ba = Fn3571(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, a9+46735, O)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 46735
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, A+124398, b+32)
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
	Fn3445(m, T+46722, 843, T+4445)
	a = m.M
	Fn3446(m, k, b+76, b+72, b+68)
	a = m.M
	E = 845
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[52])))
	d = Fn3453(m, br)
	a = m.M
	if d != 0 {
		goto L
	}
	p = S
	q = 0
	r = E
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn3447(m, k, f, u, g)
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
	bt = m.G27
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
	bv = m.G12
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
	o = Fn3456(m, n, G, F, 0)
	a = m.M
	Fn3426(m, x)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[51])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[51])))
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
	Fn3447(m, k, f, u, g)
	a = m.M
	e = W
	goto b
}
func Fn4050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bw = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 50441
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124398, b)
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
	Fn3922(m, aQ+50413, 161, aQ+2454)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 50441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+124398, b+32)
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
	aa = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[55])))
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
	Fn3922(m, aE+50413, g, aE+2454)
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
	aZ = Fn4005(m, l3, P, b+64, G, b+80, l2, t, aY+50441, G)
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
	aU = Fn4005(m, l3, P, b+64, D, b+80, l2, t, aT+50441, D)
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
	Fn3922(m, aF+50413, 168, aF+2454)
	a = m.M
	k = 0
	goto k
F:
	a9 = m.G18
	if d == a9 {
		goto r
	}
	ba = m.G17
	if d == ba {
		goto r
	}
	bb = m.G5
	if d != bb {
		goto O
	}
r:
	bc = m.G18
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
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
	bf = m.G18
	if f == bf {
		goto t
	}
	bg = m.G17
	if f == bg {
		goto t
	}
	bh = m.G5
	if f != bh {
		goto S
	}
t:
	bi = m.G18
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
	q = Fn4032(m, f, d)
	a = m.M
	if q != 0 {
		goto X
	}
	e = c
	g = au
	goto a
V:
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[57])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bm = m.G27
	if bl != bm {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
Z:
	l = 168
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[58])))
	n = Fn4051(m, b+92, bo)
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
	bp = m.G9
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	o = Fn3921(m, bq, b+68, -2147483647, w)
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
	Fn3955(m, o, p, p)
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
	am = Fn4049(m, v, bk)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = am
	if am == 0 {
		goto q
	}
	goto Z
X:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[56])))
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
func Fn4336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7647
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 124857
	a8 = m.G15
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+124398, b+32)
	a = m.M
a:
	aW = m.G1
	Fn4106(m, aW+7629, 1402, aW+3479)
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
	Fn4106(m, aP+7629, N, aP+3479)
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
	Fn4106(m, aN+7629, q, aN+3479)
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
	Fn4106(m, az+7629, 1403, az+3479)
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
	bi = m.Env.PyErr_Format(m, bh, bf+65605, b)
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
	aa = Fn4119(m, F)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[60])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[61])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[62])))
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
	a0 = Fn4198(m, l3, l1+l2<<2, b+88, b+84, l2, D, aZ+7647)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 7647
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 124857
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+124398, b+64)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[63])))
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
	ag = Fn4258(m, e, l)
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
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[61])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[64])))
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
	bu = m.Env.PyErr_Format(m, bt, br+65605, b+16)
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
	an = Fn4119(m, H)
	a = m.M
	if an == 0 {
		goto u
	}
	g = an
	goto A
T:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[63])))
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
	at = Fn4258(m, e, n)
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[65])))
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
func Fn4382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[59])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 52869
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 124857
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+124398, b)
	a = m.M
a:
	be = m.G1
	Fn4106(m, be+52851, 1649, be+3479)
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
	Fn4091(m, x)
	a = m.M
	Fn4091(m, w)
	a = m.M
	Fn4091(m, y)
	a = m.M
	Fn4091(m, A)
	a = m.M
	a5 = m.G1
	Fn4106(m, a5+52851, z, a5+3479)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[66])))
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
	bi = Fn4198(m, l3, l1+l2<<2, b+56, b+52, l2, O, bh+52869)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52869
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 124857
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+124398, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[66])))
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
	bu = m.G14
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
	bz = Fn4319(m, e)
	a = m.M
	d = bz
	goto n
O:
	by = Fn4318(m, e)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[67])))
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
	bF = m.G14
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
	bK = Fn4319(m, f)
	a = m.M
	g = bK
	goto q
V:
	bJ = Fn4318(m, f)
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
	bQ = m.G13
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
	bT = m.Env.Py_EnterRecursiveCall(m, bS+12755)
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
	bZ = m.G14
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
	bW = m.G20
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+51292)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[65])))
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
func Fn5220(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aY = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aY
	bC = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27538
	a1 = m.G15
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, v+124398, b)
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
	Fn5180(m, aW+92619, 23, aW+3137)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, A+124398, b+32)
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
	Z = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[70])))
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
	Fn5180(m, aM+92619, e, aM+3137)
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
	a5 = Fn5221(m, l3, P, b+64, b+56, l2, u, a4+93776)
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
	a0 = Fn5221(m, l3, P, b+64, b+56, l2, u, aZ+93776)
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
		m.Env.PyErr_SetString(m, bh, bf+51173)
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
	w = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[71])))
	L = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[72])))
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
	al = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[70])))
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
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[73])))
	bt = *(*int32)(unsafe.Add(a, uint32(x)+4))
	bu = m.G27
	if bt == bu {
		l = x
		goto X
	}
	ao = Fn5222(m, x, bs)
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
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[74])))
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
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[75])))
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
func Fn8244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[76])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 97821
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 124857
	aY = m.G15
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+124398, b)
	a = m.M
a:
	aN = m.G1
	Fn8194(m, aN+97525, 94, aN+1717)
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
	Fn8174(m, q)
	a = m.M
	Fn8174(m, n)
	a = m.M
	Fn8174(m, o)
	a = m.M
	Fn8174(m, p)
	a = m.M
	aK = m.G1
	Fn8194(m, aK+97525, r, aK+1717)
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
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[77])))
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
	aR = Fn8239(m, l3, l1+l2<<2, b+64, b+60, l2, J, aQ+97821)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 97821
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	aS = m.G15
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+124398, b+32)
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
	bm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[80])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[81])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[77])))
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
	z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[78])))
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
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[79])))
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
	aq = Fn8196(m, S)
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[79])))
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[82])))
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
	H = Fn8185(m, b+64, 4, bX+bY+bZ+32, aB<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aB)>>(uint(Z)%32))&aa|(aA<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aA)>>(uint(Z)%32))&aa)|(aC<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aC)>>(uint(Z)%32))&aa))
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
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[79])))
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
func Fn8656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124398, b)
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
	Fn8545(m, aZ+36164, 149, aZ+1635)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124398, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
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
	Fn8545(m, aP+36164, t, aP+1635)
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
	a8 = Fn8649(m, l3, R, b+64, b+56, l2, w, a7+36211)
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
	a3 = Fn8649(m, l3, R, b+64, b+56, l2, w, a2+36211)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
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
	br = m.G12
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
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
func Fn8660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124398, b)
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
	Fn8545(m, aZ+36102, 249, aZ+1635)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124398, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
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
	Fn8545(m, aP+36102, t, aP+1635)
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
	a8 = Fn8649(m, l3, R, b+64, b+56, l2, w, a7+36211)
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
	a3 = Fn8649(m, l3, R, b+64, b+56, l2, w, a2+36211)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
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
	br = m.G12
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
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
func Fn8662(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[84])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 36211
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+124398, b)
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
	Fn8545(m, aZ+36041, 324, aZ+1635)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 36211
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	bu = m.G15
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+124398, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[85])))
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
	Fn8545(m, aP+36041, t, aP+1635)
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
	a8 = Fn8649(m, l3, R, b+64, b+56, l2, w, a7+36211)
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
	a3 = Fn8649(m, l3, R, b+64, b+56, l2, w, a2+36211)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[86])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[87])))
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
	br = m.G12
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[88])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[88])))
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
func Fn8708(m *base.Module) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[93]))) = u
	if u == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	v = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[95]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[102]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = C
	if C == 0 {
		goto a
	}
	aX = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	D = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[111]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[113]))) = G
	if G == 0 {
		goto a
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[115]))) = I
	if I == 0 {
		goto a
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[117]))) = K
	if K == 0 {
		goto a
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[119]))) = N
	if N == 0 {
		goto a
	}
	a6 = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[121]))) = P
	if P == 0 {
		goto a
	}
	a8 = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[123]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bM = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[125])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[126]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[127]))) = U
	if U == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	V = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[129]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[132]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[134]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[142]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[143])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[144]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[146]))) = ag
	if ag == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[148]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[152]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	am = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[154]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[156])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	an = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[157]))) = an
	if an == 0 {
		goto a
	}
	g = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[161]))) = ao
	if ao == 0 {
		goto a
	}
	ap = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	aq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[163]))) = aq
	if aq == 0 {
		goto a
	}
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[164])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[167])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	ar = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[171]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[172]))) = av
	if av == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = m.G1
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[173]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[175]))) = ay
	if ay == 0 {
		goto a
	}
	bK = m.G52
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	aA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[177]))) = aA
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
func Fn9001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	by = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[179])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 75944
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	aR = m.G15
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+124398, b)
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
	Fn8736(m, aM+75904, 1570, aM+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 75944
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bv = m.G15
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, y+124398, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[180])))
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
	Fn8736(m, Y+75904, 1581, Y+3760)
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
	aV = Fn8873(m, l3, L, b+56, b+72, l2, s, aU+75944)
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
	aQ = Fn8873(m, l3, L, b+56, b+72, l2, s, aP+75944)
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
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[121])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	if aa == 0 {
		goto N
	}
	a7 = m.G1
	a8 = m.Env.Py_EnterRecursiveCall(m, a7+12755)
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
	bb = m.G20
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+51292)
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
	Fn8736(m, al+75904, I, al+3760)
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
	Fn8736(m, aB+75904, l, aB+3760)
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
	bo = m.G16
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[181])))
	if as == bo {
		goto Q
	}
	bq = m.G35
	if as != bq {
		goto R
	}
Q:
	br = Fn8894(m, f, at)
	a = m.M
	k = br
S:
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[182])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[182])))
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
	bd = m.G18
	if e == bd {
		goto w
	}
	be = m.G17
	if e == be {
		goto w
	}
	bf = m.G5
	if e != bf {
		goto V
	}
w:
	bg = m.G18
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
	bh = m.G16
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[183])))
	if ah == bh {
		goto Y
	}
	bj = m.G35
	if ah != bj {
		goto Z
	}
Y:
	bk = Fn8894(m, f, ai)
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
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[185])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 14494
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27538
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+124398, b)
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
	Fn8736(m, aW+14454, 2629, aW+3760)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 14494
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27538
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+124398, b+32)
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
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[186])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[187])))
	if ae < 1 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bd != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[187]))) = ag
	j = *(*int32)(unsafe.Add(a, uint32(af+1028484+ag<<2)+uint32(_consts[188])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[189])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[190])))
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
	ay = Fn8729(m, o, av, aw)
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
	Fn8736(m, aL+14454, f, aL+3760)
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
	a6 = Fn8873(m, l3, T, b+56, b+72, l2, u, a5+14494)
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
	a1 = Fn8873(m, l3, T, b+56, b+72, l2, u, a0+14494)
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
	aq = Fn8739(m, O)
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
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[192])))
	bp = m.Env.PyDict_SetItem(m, d, bn, bo)
	a = m.M
	if bp < 0 {
		goto j
	}
	aE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[193])))
	br = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[194])))
	bs = m.Env.PyDict_SetItem(m, d, bq, br)
	a = m.M
	if bs < 0 {
		goto j
	}
	p = m.G1
	aF = 0
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[195])))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[196])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[189])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[197])))
	y = Fn8730(m, p+899868, aF, bt, c, bu, bv, bw)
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
	z = Fn9051(m, y, bc)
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
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+124398, b)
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
	Fn9125(m, aS+92273, 162, aS+2093)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+124398, b+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[202])))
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
	bi = m.G12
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
	d = Fn9118(m, o, ai, aj)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[203])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[204])))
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
	a1 = Fn9182(m, l3, O, b+56, b+72, l2, r, a0+93776)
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
	aW = Fn9182(m, l3, O, b+56, b+72, l2, r, aV+93776)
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
	Fn9125(m, aJ+92273, 163, aJ+2093)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn9128(m, H)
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
func Fn9248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[198])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[199])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27538
	aX = m.G15
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+124398, b)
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
	Fn9125(m, aS+92228, 392, aS+2093)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+124398, b+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[200])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[201])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[202])))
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
	bi = m.G12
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
	d = Fn9118(m, o, ai, aj)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[203])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[204])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[204])))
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
	a1 = Fn9182(m, l3, O, b+56, b+72, l2, r, a0+93776)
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
	aW = Fn9182(m, l3, O, b+56, b+72, l2, r, aV+93776)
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
	Fn9125(m, aJ+92228, 393, aJ+2093)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G22
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn9128(m, H)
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
func Fn11143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[205])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[206])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[207])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27538
	bg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	an = i + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto B
	}
	ao = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bh = m.G15
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, i+124398, b)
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
	Fn11015(m, a2+93070, 154, a2+2158)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27538
	bA = m.G15
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, w+124398, b+32)
	a = m.M
	goto d
a:
	bk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[209])))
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
	Fn11015(m, aH+93070, q, aH+2158)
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
	a6 = Fn11120(m, l3, l1+l2<<2, b+64, J, b+96, l2, D, a5+93776, J)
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
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[208])))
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
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[208])))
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
	an = i + 7192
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
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[210])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[211])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[212])))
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
func Fn11731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[214])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 51679
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+124398, b)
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
	Fn11507(m, aX+51660, 1252, aX+2541)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 51679
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+124398, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[215])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[216])))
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
	bj = m.G12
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
	c = Fn11494(m, l, am, an, ao)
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
	bk = m.G18
	if c == bk {
		goto p
	}
	bl = m.G17
	if c == bl {
		goto p
	}
	bm = m.G5
	if c != bm {
		goto H
	}
p:
	bn = m.G18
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
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[215])))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[217])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[215])))
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[218])))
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
	bz = m.G18
	bA = m.G17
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
	a6 = Fn11625(m, l3, U, b+56, H, b+72, l2, t, a5+51679, H)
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
	a1 = Fn11625(m, l3, U, b+56, E, b+72, l2, t, a0+51679, E)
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
	Fn11507(m, aO+51660, 1253, aO+2541)
	a = m.M
	d = 0
	goto b
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto X
	}
	bf = m.G22
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ah = Fn11510(m, L)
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
	aB = m.G17
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		d = aB
		goto b
	}
	aD = m.G17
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
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ay, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	Q = Fn11510(m, P)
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
	bw = m.G22
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aG, bx)
	a = m.M
	if by == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aH = Fn11510(m, S)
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
