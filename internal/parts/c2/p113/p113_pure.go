//go:build !arm64 && !amd64

package p113

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p112"
	"unsafe"
)

func Fn323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, d, f, p, q, r, s, t, I, J, K, e, L, u, v, w int32
	var k, g, x, l, h, N, O, P, n, y, z, b, o, A, B, i int32
	var Q, R, S, T, U, C, D, j, E, F, G, c int32
	H = m.G0
	d = H - 16
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if f == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
a:
	m.G0 = d + 16
	return c
g:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	r = m.Env.X_PyObject_GetDictPtr(m, l0)
	a = m.M
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	if s == 0 {
		goto b
	}
	t = 0
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0])))
	K = m.Env.PyDict_GetItemRef(m, s, J, d+4)
	a = m.M
	if K < t {
		c = t
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if e == 0 {
		goto h
	}
	L = m.G5
	if e != L {
		goto i
	}
h:
	if e == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if w != 0 {
		g = w
		goto e
	}
	k = m.Env.PyDict_New(m)
	a = m.M
	if k != 0 {
		goto j
	}
	c = 0
	goto a
i:
	l = 0
	h = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if h == l {
		b = l
		goto c
	}
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+94324)
	a = m.M
	if O != 0 {
		b = l
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	n = Fn252(m, P, d+12, -2147483647)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		b = n
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		b = n
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	b = n
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
f:
	i = 0
	if b == i {
		c = i
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&32 != 0 {
		goto k
	}
	S = m.G1
	T = m.G15
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	m.Env.PyErr_SetString(m, U, S+12337)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = x + 1
	c = g
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = k
	g = k
	goto e
k:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = b
	if j == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
d:
	c = b
	goto a
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var T, a7, b, U, I, J, V, K, W, a8, a9, X, ba, Y, bb, Z int32
	var v, bc, L, bd, N, aa, O, ab, be, ac, bf, ad, w, bg, bh, bi int32
	var x, f, ae, g, y, bj, bk, c, af, bl, bm, h, ag, ah, ai, aj int32
	var bn, ak, bo, al, bp, bq, d, am, an, br, bs, j, ao, P, ap, aq int32
	var ar, Q, k, as, at, au, av, aw, bt, ax, bu, ay, bv, bw, e, az int32
	var bx, aA, by, aB, bz, bA, l, aC, aD, bB, bC, aE, aF, aG, aH, aI int32
	var aJ, n, t, o, p, aK, aL, aM, aN, q, r, R, S, aO, z, A int32
	var aP, aQ, i, s, aR, aS, B, aT, aU, C, aV, aW, D, aX, aY, aZ int32
	var E, bD, bE, bF, F, a0, a1, G, a2, a3, H, a4, a5, a6, u int32
	var bG, bH int64
	_, _ = bi, bF
	T = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	U = m.G1
	bG = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bH
	if l3 == T {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto e
	}
	if I == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto o
	case 2:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 61718
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w + 27538
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, w+124398, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if G == 0 {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < a2 {
		goto f
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = a3
	if a3 != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if H == 0 {
		goto g
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < a4 {
		goto g
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = a5
	if a5 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
g:
	a6 = m.G1
	Fn433(m, a6+61698, 176, a6+2336)
	a = m.M
	u = 0
c:
	m.G0 = b + 96
	return u
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if F == 0 {
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < a0 {
		goto b
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = a1
	if a1 != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto b
p:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aZ
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = E + 61718
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = E + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = E + 27538
	bD = m.G15
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, E+124398, b+32)
	a = m.M
	goto e
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ae {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + 1
C:
	g = *(*int32)(unsafe.Add(a, uint32(b)+64))
	y = 0
	bj = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[3])))
	c = Fn429(m, bk, y, y)
	a = m.M
	if c == y {
		goto D
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < af {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = af + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = f
	bl = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	h = m.Env.PyObject_VectorcallMethod(m, bm, b+80, int32(-2147483646), int32(0))
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto q
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	if h != 0 {
		goto F
	}
	R = f
	S = 184
r:
	aO = m.G1
	Fn433(m, aO+61698, S, aO+2336)
	a = m.M
	z = 0
	A = R
G:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		i = z
		s = A
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		i = z
		s = A
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = z
	s = A
h:
	aR = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
s:
	B = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if B == 0 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aT {
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aU
	if aU != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if C == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	D = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if D == 0 {
		u = i
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aX {
		u = i
		goto c
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aY
	if aY != 0 {
		u = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = i
	goto c
m:
	if l2 != 2 {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aa {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aa + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ab + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = O
	be = m.G18
	ac = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < ac {
		goto J
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = ac + 1
J:
	ad = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ad
	x = ad
	goto d
n:
	a8 = m.G1
	a9 = Fn537(m, l3, l1+l2<<2, b+80, b+64, l2, I, a8+61718)
	a = m.M
	if a9 < 0 {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if X != 0 {
		v = X
		goto K
	}
	ba = m.G18
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto L
	}
	bb = m.G18
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
L:
	Z = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Z
	v = Z
K:
	if 1 < uint32(l2) {
		x = v
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(b+64+l2<<2)))
	if bc == 0 {
		aZ = l2
		goto p
	}
	L = l2 + 1
	if L == 2 {
		x = v
		goto d
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b+64+L<<2)))
	if bd == 0 {
		aZ = L
		goto p
	}
	x = v
	goto d
o:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < W {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = W + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = K
	goto n
A:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = J
	goto o
a:
	R = q
	S = r
	goto r
k:
	aK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aK {
		goto t
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aL
	if aL != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
t:
	if p == 0 {
		q = n
		r = o
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aM {
		q = n
		r = o
		goto a
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	if aN != 0 {
		q = n
		r = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	q = n
	r = o
	goto a
D:
	aJ = m.G1
	Fn433(m, aJ+61698, 182, aJ+2336)
	a = m.M
	i = y
	s = f
	goto h
F:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto u
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bn = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[5])))
	bo = *(*int32)(unsafe.Add(a, uint32(c)+4))
	al = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if al == 0 {
		goto O
	}
	bp = m.T0[al].(func(*base.Module, int32, int32) int32)(m, c, ak)
	a = m.M
	d = bp
P:
	am = 185
	if d == 0 {
		q = h
		r = am
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = an + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = h
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	j = m.Env.PyObject_VectorcallMethod(m, bs, b+80, int32(-2147483646), int32(0))
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		goto l
	}
	P = ao + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		aq = P
		goto R
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap
R:
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
l:
	if j == 0 {
		q = h
		r = am
		goto a
	}
	Q = 0
	k = Fn553(m, j, 1, Q)
	a = m.M
	if k != 0 {
		goto S
	}
	n = h
	t = j
	o = 185
	p = Q
	goto k
O:
	bq = m.Env.PyObject_GetAttr(m, c, ak)
	a = m.M
	d = bq
	goto P
S:
	as = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < as {
		goto v
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = at
	if at != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
w:
	aw = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aw {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aw + 1
T:
	bt = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[5])))
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ay = *(*int32)(unsafe.Add(a, uint32(bu)+72))
	if ay == 0 {
		goto U
	}
	bv = m.T0[ay].(func(*base.Module, int32, int32) int32)(m, c, ax)
	a = m.M
	e = bv
V:
	az = 186
	if e != 0 {
		goto W
	}
	n = k
	t = g
	o = az
	p = Q
	goto k
U:
	bw = m.Env.PyObject_GetAttr(m, c, ax)
	a = m.M
	e = bw
	goto V
W:
	bx = m.G1
	aA = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[7])))
	by = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aB = *(*int32)(unsafe.Add(a, uint32(by)+72))
	if aB == 0 {
		goto X
	}
	bz = m.T0[aB].(func(*base.Module, int32, int32) int32)(m, e, aA)
	a = m.M
	l = bz
Y:
	if l != 0 {
		goto Z
	}
	n = k
	t = g
	o = az
	p = e
	goto k
X:
	bA = m.Env.PyObject_GetAttr(m, e, aA)
	a = m.M
	l = bA
	goto Y
Z:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto x
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = k
	bB = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	aE = m.Env.PyObject_VectorcallMethod(m, bC, b+80, int32(-2147483644), int32(0))
	a = m.M
	aF = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
y:
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if aE != 0 {
		z = aE
		A = k
		goto G
	}
	R = k
	S = 186
	goto r
}
func Fn872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, g, a3, v, w, L, x, N, y, O, z, P, A, Q, B int32
	var R, a4, a5, S, a6, T, a7, U, C, a8, a9, V, ba, bb, bc, bd int32
	var W, be, bf, bg, bh, X, bi, bj, bk, bl, Y, bm, bn, bo, h, bp int32
	var bq, br, i, Z, aa, c, D, ab, ac, E, ad, ae, af, F, ag, ah int32
	var ai, aj, G, ak, al, am, an, ao, j, ap, aq, H, ar, as, at, I int32
	var au, bs, av, bt, aw, J, bu, ax, bv, bw, bx, ay, by, bz, bA, az int32
	var bB, bC, bD, aA, bE, bF, d, bG, aB, bH, k, aC, aD, aE, aF, l int32
	var aG, aH, n, aI, aJ, o, aK, aL, bI, p, aM, bJ, aN, bK, bL, e int32
	var bM, aO, aP, aQ, bN, bO, bP, q, aR, aS, r, aT, aU, s, aV, aW int32
	var t, aX, aY, u, aZ, a0, a1, f int32
	var K, bQ, bR, bS int64
	_, _, _ = br, bM, bP
	a2 = m.G0
	b = a2 - 128
	m.G0 = b
	K = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	g = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	bQ = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if v < 0 {
		goto d
	}
	if v == 0 {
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
		goto r
	case 4:
		goto s
	case 5:
		goto t
	case 6:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 93776
	bM = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto C
	}
	aO = e + 6718
D:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	if l2 < 1 {
		goto E
	}
	aP = 6
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	if l2 < 1 {
		goto G
	}
	aQ = e + 27538
H:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, e+124398, b)
	a = m.M
a:
	q = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if q == 0 {
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if r == 0 {
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aT {
		goto f
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aU
	if aU != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	s = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if s == 0 {
		goto g
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto g
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if t == 0 {
		goto h
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto h
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if u == 0 {
		goto i
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto i
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	a1 = m.G1
	Fn761(m, a1+88336, 125, a1+3916)
	a = m.M
	f = 0
b:
	m.G0 = b + 128
	return f
c:
	bG = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(bG)))
	if 1073741823 < aB {
		goto I
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(bH))) = aB + 1
I:
	k = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if k == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
j:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
k:
	n = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if n == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	o = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if o == 0 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aK {
		goto m
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aL
	if aL != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
m:
	bI = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if p == 0 {
		f = bI
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(p)))
	bJ = m.G5
	if 1073741823 < aM {
		f = bJ
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aN
	bK = m.G5
	if aN != 0 {
		f = bK
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	bL = m.G5
	f = bL
	goto b
n:
	c = 1
	switch l2 + -1 {
	case 0:
		aq = c
		H = 0
		ar = c
		as = c
		at = c
		goto v
	case 1:
		al = c
		am = c
		an = c
		ao = c
		goto w
	case 2:
		ah = c
		ai = c
		aj = c
		goto x
	case 3:
		ae = c
		af = c
		goto y
	case 4:
		ac = c
		goto z
	case 5:
		goto J
	default:
		goto B
	}
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if i == 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto a
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	goto a
o:
	a4 = m.G1
	a5 = Fn848(m, l3, l1+l2<<2, b+64, b+96, l2, v, a4+93776)
	a = m.M
	if a5 < 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if S != 0 {
		C = S
		goto K
	}
	a6 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a6)))
	if 1073741823 < T {
		goto L
	}
	a7 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a7))) = T + 1
L:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = U
	C = U
K:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if a8 != 0 {
		goto M
	}
	a9 = m.G5
	V = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < V {
		goto N
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = V + 1
N:
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bb
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bc != 0 {
		goto O
	}
	bd = m.G18
	W = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < W {
		goto P
	}
	be = m.G18
	*(*int32)(unsafe.Add(a, uint32(be))) = W + 1
P:
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bf
O:
	bg = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bg != 0 {
		goto Q
	}
	bh = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < X {
		goto R
	}
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(bi))) = X + 1
R:
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bj
Q:
	bk = *(*int32)(unsafe.Add(a, uint32(b)+116))
	if bk != 0 {
		goto S
	}
	bl = m.G17
	Y = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 1073741823 < Y {
		goto T
	}
	bm = m.G17
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y + 1
T:
	bn = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bn
S:
	if l2 != 0 {
		d = C
		goto c
	}
	bo = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if bo != 0 {
		d = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 124857
	bp = m.G15
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, h+124398, b+32)
	a = m.M
	goto d
p:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = B
	goto o
q:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = A
	goto p
r:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = z
	goto q
s:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < O {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = O + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = y
	goto r
t:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < N {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	goto s
A:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < L {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = w
	goto t
v:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	au = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < au {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = au + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = I
	if H != 0 {
		J = H
		goto ab
	}
	bs = m.G5
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto ac
	}
	bt = m.G5
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
ac:
	aw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aw
	J = aw
ab:
	if as == 0 {
		goto ad
	}
	bu = m.G5
	ax = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 1073741823 < ax {
		goto ae
	}
	bv = m.G5
	*(*int32)(unsafe.Add(a, uint32(bv))) = ax + 1
ae:
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bw
ad:
	if ar == 0 {
		goto af
	}
	bx = m.G18
	ay = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < ay {
		goto ag
	}
	by = m.G18
	*(*int32)(unsafe.Add(a, uint32(by))) = ay + 1
ag:
	bz = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
af:
	if aq == 0 {
		goto ah
	}
	bA = m.G5
	az = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < az {
		goto ai
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = az + 1
ai:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
ah:
	if at == 0 {
		d = J
		goto c
	}
	bD = m.G17
	aA = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aA {
		goto aj
	}
	bE = m.G17
	*(*int32)(unsafe.Add(a, uint32(bE))) = aA + 1
aj:
	bF = m.G17
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bF
	d = J
	goto c
w:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ap {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ap + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = j
	aq = am
	H = j
	ar = an
	as = ao
	at = al
	goto v
x:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ak {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + 1
al:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = G
	al = ah
	am = ai
	an = aj
	ao = 0
	goto w
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ag {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ag + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = F
	ah = ae
	ai = af
	aj = 0
	goto x
z:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ad {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ad + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = E
	ae = ac
	af = 0
	goto y
J:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	ab = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ab {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ab + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = D
	ac = 0
	goto z
C:
	aO = e + 7192
	goto D
E:
	aP = 1
	goto F
G:
	aQ = e + 124857
	goto H
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a2, b, P, a3, Q, B, C, R, D, S, a4, a5, T, t, U, E int32
	var a6, u, a7, a8, a9, v, V, W, w, X, F, G, Y, x, Z, c int32
	var d, aa, ab, ba, bb, i, H, ac, j, bc, ad, ae, af, bd, be, bf int32
	var y, ag, ah, ai, aj, ak, bg, bh, bi, bj, bk, bl, bm, bn, al, am int32
	var bo, k, l, I, bp, bq, br, e, an, ao, ap, aq, bs, ar, as, bt int32
	var bu, bv, bw, bx, at, au, av, aw, ax, J, ay, K, by, az, aA, o int32
	var bz, aB, aC, aD, aE, bA, L, bB, p, aF, aG, bC, bD, bE, aH, bF int32
	var bG, bH, bI, bJ, f, bK, bL, N, O, aI, aJ, aK, aL, q, n, aM int32
	var aN, aO, aP, aQ, aR, aS, h, aT, r, aU, aV, g, z, aW, aX, A int32
	var aY, aZ, s int32
	var bM, bN, bO, a0, a1 int64
	var bP, bQ float64
	_, _, _, _ = a9, bc, bf, bJ
	a2 = m.G0
	b = a2 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = a3
	bM = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bM
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == 0 {
		goto o
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto g
	}
	if B == 0 {
		goto o
	}
	switch l2 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 4941
	bc = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto E
	}
	ad = j + 6718
F:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	if l2 < 1 {
		goto G
	}
	ae = 2
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ae
	if l2 < 1 {
		goto I
	}
	af = j + 27538
J:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = af
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, j+124398, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y == 0 {
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < ag {
		goto h
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = ah
	if ah != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	ai = m.G1
	Fn992(m, ai+4907, 29, ai+4056)
	a = m.M
	s = 0
e:
	m.G0 = b + 96
	return s
b:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		s = g
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aY {
		s = g
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aZ
	if aZ != 0 {
		s = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	s = g
	goto e
j:
	aU = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aU {
		g = r
		goto b
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aV
	if aV != 0 {
		g = r
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = r
	goto b
a:
	aT = m.G1
	Fn992(m, aT+4907, h, aT+4056)
	a = m.M
	r = 0
	goto j
k:
	bK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bL = m.G12
	if bK == bL {
		goto K
	}
	q = f
	n = 0
	aM = b + 84
	aN = -2147483646
L:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = n
	aO = Fn982(m, q, aM, aN)
	a = m.M
	if n == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
l:
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aR {
		goto r
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	if aS != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
r:
	if aO != 0 {
		r = aO
		goto j
	}
	h = 34
	goto a
s:
	bF = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = m.G1
	bH = m.G15
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	bJ = m.Env.PyErr_Format(m, bI, bG+65605, b+32)
	a = m.M
	h = 33
	goto a
t:
	aE = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[20])))
	L = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[21])))
	bB = *(*int32)(unsafe.Add(a, uint32(L)+12))
	p = m.Env.X_PyDict_GetItem_KnownHash(m, bA, L, bB)
	a = m.M
	if p == 0 {
		goto M
	}
	aF = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aF {
		f = p
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = aF + 1
	f = p
	goto k
u:
	ay = *(*int32)(unsafe.Add(a, uint32(d)+4))
	K = *(*int32)(unsafe.Add(a, uint32(ay)+56))
	if K == 0 {
		goto s
	}
	by = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if by == 0 {
		goto s
	}
	az = 33
	aA = m.G5
	o = m.Env.PySlice_New(m, aA, e, aA)
	a = m.M
	if o == 0 {
		h = az
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(K)+4))
	aB = m.T0[bz].(func(*base.Module, int32, int32) int32)(m, d, o)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	if aB == 0 {
		h = az
		goto a
	}
	r = aB
	goto j
m:
	if J == 0 {
		goto t
	}
	goto u
N:
	ax = m.G1
	Fn992(m, ax+4907, 31, ax+4056)
	a = m.M
	g = 0
	goto b
O:
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	aw = m.G1
	Fn992(m, aw+4907, 31, aw+4056)
	a = m.M
	g = 0
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	I = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[17])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = d
	e = m.Env.PyObject_VectorcallMethod(m, br, b+80, int32(-2147483644), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < an {
		goto x
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	if ao != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ap {
		goto y
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aq
	if aq != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
y:
	if e == 0 {
		goto N
	}
	bs = m.G1
	ar = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[19])))
	if e == ar {
		goto t
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bt = m.G26
	if as != bt {
		goto P
	}
	bu = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bu&-6 != 10 {
		goto u
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	J = base.B2i32(bv != 1)
	goto m
c:
	if k == 0 {
		goto O
	}
	l = k
	goto n
Q:
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj != 0 {
		goto R
	}
	am = al
S:
	bo = m.Env.PyLong_FromLong(m, am+1)
	a = m.M
	k = bo
	goto c
T:
	bl = m.G10
	if ab != bl {
		goto U
	}
	bP = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bm = m.Env.PyFloat_FromDouble(m, base.F64_add(bP, float64(1)))
	a = m.M
	k = bm
	goto c
V:
	aj = H & 2
	ak = int32(uint32(H) >> 3)
	if ak == 1 {
		goto Q
	}
	if ak != 2 {
		goto W
	}
	bN = int64(*(*uint32)(unsafe.Add(a, uint32(c)+16)))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
	a0 = bN<<30 | bO
	if aj != 0 {
		goto X
	}
	a1 = a0
Y:
	bg = m.Env.PyLong_FromLongLong(m, a1+1)
	a = m.M
	k = bg
	goto c
f:
	d = *(*int32)(unsafe.Add(a, uint32(b)+72))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aa {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aa + 1
Z:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G26
	bb = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[15])))
	if ab != ba {
		goto T
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if H&1 == 0 {
		goto V
	}
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		l = i
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
	l = i
	goto n
o:
	switch l2 + -1 {
	case 0:
		F = 0
		goto z
	case 1:
		goto aa
	default:
		goto D
	}
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if v == 0 {
		goto d
	}
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
p:
	a4 = m.G1
	a5 = Fn1090(m, l3, l1+l2<<2, b+80, b+72, l2, B, a4+4941)
	a = m.M
	if a5 < 0 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if T != 0 {
		E = T
		goto ab
	}
	t = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = U + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = t
	E = t
ab:
	if l2 != 0 {
		c = E
		goto f
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a6 != 0 {
		c = E
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u + 4941
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = u + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = u + 124857
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124398, b+48)
	a = m.M
	goto g
q:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < S {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = S + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = D
	goto p
C:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < R {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = R + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	goto q
z:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	if F != 0 {
		c = F
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = Z + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = x
	c = x
	goto f
aa:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < X {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = X + 1
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
	F = w
	goto z
E:
	ad = j + 7192
	goto F
G:
	ae = 1
	goto H
I:
	af = j + 124857
	goto J
W:
	bh = m.G26
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+48))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.T0[bj].(func(*base.Module, int32, int32) int32)(m, c, i)
	a = m.M
	k = bk
	goto c
X:
	a1 = 0 - a0
	goto Y
U:
	bn = m.Env.PyNumber_Add(m, c, i)
	a = m.M
	k = bn
	goto c
R:
	am = 0 - al
	goto S
P:
	bw = m.G10
	if as == bw {
		bQ = *(*float64)(unsafe.Add(a, uint32(e)+8))
		J = base.F64_ne(bQ, float64(-1))
		goto m
	}
	bx = m.Env.PyObject_RichCompare(m, e, ar, int32(3))
	a = m.M
	at = Fn1092(m, bx)
	a = m.M
	if 0 <= at {
		J = at
		goto m
	}
	h = 32
	goto a
M:
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		goto A
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, aG, bD)
	a = m.M
	if bE != 0 {
		goto ai
	}
	h = 34
	goto a
A:
	aH = Fn995(m, L)
	a = m.M
	if aH != 0 {
		f = aH
		goto k
	}
	h = 34
	goto a
ai:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
K:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aI {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aI + 1
aj:
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aJ {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aJ + 1
ak:
	aK = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aK {
		goto B
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aL
	if aL != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
B:
	q = N
	n = O
	aM = b + 80
	aN = 3
	goto L
}
func Fn1448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[23])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 42994
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+124398, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn1382(m, a5+42910, 379, a5+4195)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 42994
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+124398, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn1429(m, ac, b+64, F, b+124, bb+42994)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn1430(m, l3, b+64, b+96, l2, j, be+42994, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7192
	goto A
B:
	aU = 2
	goto C
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 41069
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+124398, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn1486(m, a5+40981, 101, a5+4243)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 41069
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+124398, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn1533(m, ac, b+64, F, b+124, bb+41069)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn1534(m, l3, b+64, b+96, l2, j, be+41069, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7192
	goto A
B:
	aU = 2
	goto C
}
func Fn2203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, a7, b, y, j, z, W, A, X, B, Y, C, Z, D, aa, a8 int32
	var a9, E, ab, F, G, H, ac, ad, ae, I, J, ba, af, ag, bb, bc int32
	var K, ah, L, ai, bd, aj, be, bf, ak, bg, al, bh, am, k, bi, bj int32
	var an, bk, bl, bm, bn, ao, bo, bp, ap, N, O, aq, bq, ar, as, P int32
	var d, e, br, bs, bt, bu, at, f, Q, au, av, R, aw, ax, ay, l int32
	var az, aA, S, aB, T, aC, U, aD, bv, aE, bw, aF, V, bx, aG, by int32
	var bz, bA, aH, bB, bC, c, bD, aI, bE, n, aJ, aK, o, aL, aM, aN int32
	var aO, p, aP, aQ, bF, q, aR, bG, aS, bH, bI, g, bJ, aT, aU, bK int32
	var bL, bM, h, r, bN, bO, bP, s, aV, aW, t, aX, aY, u, aZ, a0 int32
	var v, a1, a2, w, a3, a4, a5, i int32
	var a6, bQ, bR, bS int64
	_, _, _ = bJ, bM, bP
	x = 0
	a7 = m.G0
	b = a7 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = x
	a6 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a6
	y = m.G1
	bQ = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bR
	bS = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bS
	if l3 == x {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto c
	}
	if j == 0 {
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
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 44620
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27538
	bJ = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto z
	}
	aT = g + 6718
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aT
	if l2 < 2 {
		goto B
	}
	aU = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aU
	bK = m.G15
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, g+124398, b)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if t == 0 {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aX {
		goto f
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aY
	if aY != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if u == 0 {
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aZ {
		goto g
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = a0
	if a0 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if v == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if w == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
i:
	a5 = m.G1
	Fn2087(m, a5+44554, 182, a5+4378)
	a = m.M
	i = 0
e:
	m.G0 = b + 128
	return i
c:
	s = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if s == 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aV {
		goto d
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aW
	if aW != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r + 44620
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r + 7192
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 27538
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, r+124398, b+32)
	a = m.M
	goto c
D:
	h = e + 2
	goto a
E:
	h = e + 3
	goto a
b:
	bD = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bD)))
	if 1073741823 < aI {
		goto F
	}
	bE = m.G5
	*(*int32)(unsafe.Add(a, uint32(bE))) = aI + 1
F:
	n = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if n == 0 {
		goto j
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aJ {
		goto j
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aK
	if aK != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if o == 0 {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto k
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
k:
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto s
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	p = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if p == 0 {
		goto l
	}
	aP = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aP {
		goto l
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aQ
	if aQ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	bF = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if q == 0 {
		i = bF
		goto e
	}
	aR = *(*int32)(unsafe.Add(a, uint32(q)))
	bG = m.G5
	if 1073741823 < aR {
		i = bG
		goto e
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aS
	bH = m.G5
	if aS != 0 {
		i = bH
		goto e
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
	bI = m.G5
	i = bI
	goto e
m:
	f = 1
	switch l2 + -2 {
	case 0:
		aA = f
		S = x
		aB = f
		goto t
	case 1:
		ax = f
		ay = f
		goto u
	case 2:
		av = f
		goto v
	case 3:
		goto G
	default:
		goto y
	}
n:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+87)))
	if a9&4 == 0 {
		goto H
	}
	E = l2 << 2
	ab = l1 + E
	F = b + 64 + E
	G = 0
I:
	H = G << 2
	ac = *(*int32)(unsafe.Add(a, uint32(l3+16+H)))
	ad = *(*int32)(unsafe.Add(a, uint32(F)))
	if ad == 0 {
		goto J
	}
	ae = ad
	I = F + 4
	J = b + 96 + E
K:
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ba == ac {
		goto L
	}
	af = 4
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if ag != 0 {
		ae = ag
		I = I + af
		J = J + af
		goto K
	}
J:
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 0
	bb = m.G1
	bc = Fn2190(m, ac, b+64, F, b+124, bb+44620)
	a = m.M
	switch bc + 1 {
	case 0:
		goto c
	default:
	case 2:
		goto M
	}
w:
	aj = G + 1
	if aj != j {
		G = aj
		goto I
	}
N:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ak != 0 {
		k = ak
		goto O
	}
	bg = m.G5
	al = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < al {
		goto P
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = al + 1
P:
	am = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = am
	k = am
O:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if bi != 0 {
		goto Q
	}
	bj = m.G5
	an = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < an {
		goto R
	}
	bk = m.G5
	*(*int32)(unsafe.Add(a, uint32(bk))) = an + 1
R:
	bl = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bl
Q:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if bm != 0 {
		goto S
	}
	bn = m.G5
	ao = *(*int32)(unsafe.Add(a, uint32(bn)))
	if 1073741823 < ao {
		goto T
	}
	bo = m.G5
	*(*int32)(unsafe.Add(a, uint32(bo))) = ao + 1
T:
	bp = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bp
S:
	if 1 < l2 {
		c = k
		goto b
	}
	ap = (2 - l2) & 3
	if ap == 0 {
		P = l2
		goto U
	}
	N = b + 96 + l2<<2
	O = l2
	aq = ap
V:
	bq = *(*int32)(unsafe.Add(a, uint32(N)))
	if bq == 0 {
		h = O
		goto a
	}
	ar = O + 1
	as = aq + -1
	if as != 0 {
		N = N + 4
		O = ar
		aq = as
		goto V
	}
	P = ar
U:
	if uint32(l2+1) < 3 {
		c = k
		goto b
	}
	d = b + 96 + P<<2
	e = P
W:
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	if br == 0 {
		h = e
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if bs != 0 {
		goto X
	}
	h = e + 1
	goto a
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aa {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Z {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = C
	goto o
q:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Y {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Y + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	goto p
r:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < X {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = X + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = A
	goto q
x:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < W {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = W + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = z
	goto r
H:
	be = m.G1
	bf = Fn2192(m, l3, b+64, b+96, l2, j, be+44620, 1)
	a = m.M
	if bf < 0 {
		goto c
	}
	goto N
M:
	L = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ai = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ai {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ai + 1
ad:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(b+96+bd<<2))) = L
	goto w
L:
	K = *(*int32)(unsafe.Add(a, uint32(ab+H)))
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ah {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ah + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto w
X:
	bt = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if bt == 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, uint32(d+12)))
	if bu == 0 {
		goto E
	}
	at = e + 4
	if at != 2 {
		d = d + 16
		e = at
		goto W
	}
	c = k
	goto b
t:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aC {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aC + 1
af:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	aD = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aD {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = aD + 1
ag:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = U
	if S != 0 {
		V = S
		goto ah
	}
	bv = m.G5
	aE = *(*int32)(unsafe.Add(a, uint32(bv)))
	if 1073741823 < aE {
		goto ai
	}
	bw = m.G5
	*(*int32)(unsafe.Add(a, uint32(bw))) = aE + 1
ai:
	aF = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aF
	V = aF
ah:
	if aA == 0 {
		goto aj
	}
	bx = m.G5
	aG = *(*int32)(unsafe.Add(a, uint32(bx)))
	if 1073741823 < aG {
		goto ak
	}
	by = m.G5
	*(*int32)(unsafe.Add(a, uint32(by))) = aG + 1
ak:
	bz = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
aj:
	if aB == 0 {
		c = V
		goto b
	}
	bA = m.G5
	aH = *(*int32)(unsafe.Add(a, uint32(bA)))
	if 1073741823 < aH {
		goto al
	}
	bB = m.G5
	*(*int32)(unsafe.Add(a, uint32(bB))) = aH + 1
al:
	bC = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = bC
	c = V
	goto b
u:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < az {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = az + 1
am:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = l
	aA = ax
	S = l
	aB = ay
	goto t
v:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aw {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aw + 1
an:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = R
	ax = 0
	ay = av
	goto u
G:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	au = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < au {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = au + 1
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = Q
	av = 0
	goto v
z:
	aT = g + 7192
	goto A
B:
	aU = 2
	goto C
}
func Fn3599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87149
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124398, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn3445(m, a6+87092, 175, a6+4445)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 87149
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+124398, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn3571(m, l3, Y, b+72, G, b+64, l2, s, be+87149, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn3571(m, l3, Y, b+72, D, b+64, l2, s, a9+87149, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 177
W:
	if i != 0 {
		goto X
	}
	P = bq + 4445
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G15
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn3462(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn3445(m, aC+87092, O, P)
	a = m.M
	Fn3446(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn3445(m, bB+87092, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G24
	T = base.B2i32(g == bz)
	goto w
}
func Fn3600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var a7, b, X, a8, s, Y, B, Z, C, aa, D, a9, ba, E, ab, F int32
	var ac, t, bb, bc, bd, G, be, bf, ad, H, I, ae, bg, af, ag, J int32
	var k, l, bh, bi, bj, bk, ah, p, f, ai, n, bl, K, h, bm, aj int32
	var L, ak, N, al, bn, u, c, d, am, bo, bp, i, an, ao, bq, ap int32
	var v, aq, ar, as, at, au, av, O, P, aw, br, j, g, bs, ax, bt int32
	var bu, bv, bw, bx, Q, ay, az, R, by, aA, S, aB, bz, bA, T, aC int32
	var o, aD, U, aE, aF, V, aG, aH, W, aI, aJ, aK, w, aL, aM, aN int32
	var aO, aP, aQ, aR, x, aS, aT, aU, aV, aW, aX, bB, e, aY, aZ, a0 int32
	var a1, q, y, bC, bD, bE, z, a2, a3, A, a4, a5, a6, r int32
	var bF int64
	_, _ = bd, bE
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	X = m.G1
	a8 = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a8
	bF = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bF
	if l3 == 0 {
		goto r
	}
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s < 0 {
		goto c
	}
	if s == 0 {
		goto r
	}
	Y = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 87051
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27538
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, t+124398, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if A == 0 {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a4 {
		goto i
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a5
	if a5 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
i:
	a6 = m.G1
	Fn3445(m, a6+86993, 181, a6+4445)
	a = m.M
	r = 0
e:
	m.G0 = b + 96
	return r
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if z == 0 {
		goto d
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a2 {
		goto d
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a3
	if a3 != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 87051
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27538
	bC = m.G15
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_Format(m, bD, y+124398, b+32)
	a = m.M
	goto c
D:
	q = k + 2
	goto b
E:
	q = k + 3
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(b)+68))
	f = *(*int32)(unsafe.Add(a, uint32(b)+64))
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = ai
	n = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bl = *(*int32)(unsafe.Add(a, uint32(n)+92))
	K = bl
F:
	h = *(*int32)(unsafe.Add(a, uint32(K)))
	if h == 0 {
		goto G
	}
	bm = m.G5
	if h != bm {
		goto H
	}
G:
	aj = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aj != 0 {
		K = aj
		goto F
	}
	L = 0
	u = L
	c = L
	d = L
I:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	am = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < am {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = am + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
	i = m.Env.PyObject_VectorcallMethod(m, bp, b+72, int32(-2147483645), int32(0))
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < an {
		goto t
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ao
	if ao != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	bq = m.G1
	if i == 0 {
		goto K
	}
	ap = *(*int32)(unsafe.Add(a, uint32(n)+92))
	v = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = u
	if v == 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aq {
		goto j
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ar
	if ar != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
j:
	if c == 0 {
		goto k
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < as {
		goto k
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = at
	if at != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
k:
	if d == 0 {
		e = i
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		e = i
		goto a
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = av
	if av != 0 {
		e = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
a:
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aY {
		goto u
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aZ
	if aZ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	if p == 0 {
		r = e
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < a0 {
		r = e
		goto e
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	if a1 != 0 {
		r = e
		goto e
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	r = e
	goto e
v:
	ad = (2 - l2) & 3
	if ad == 0 {
		J = l2
		goto L
	}
	H = l2
	I = b + 64 + l2<<2
	ae = ad
M:
	bg = *(*int32)(unsafe.Add(a, uint32(I)))
	if bg == 0 {
		q = H
		goto b
	}
	af = H + 1
	ag = ae + -1
	if ag != 0 {
		H = af
		I = I + 4
		ae = ag
		goto M
	}
	J = af
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	k = J
	l = b + 64 + J<<2
N:
	bh = *(*int32)(unsafe.Add(a, uint32(l)))
	if bh == 0 {
		q = k
		goto b
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if bi != 0 {
		goto O
	}
	q = k + 1
	goto b
A:
	G = 0
	be = m.G1
	bf = Fn3571(m, l3, Y, b+72, G, b+64, l2, s, be+87051, G)
	a = m.M
	if bf < G {
		goto c
	}
	goto v
r:
	if l2 != 2 {
		goto C
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < ab {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = ab + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < ac {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = ac + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	goto f
s:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = C
	D = 0
	a9 = m.G1
	ba = Fn3571(m, l3, Y, b+72, D, b+64, l2, s, a9+87051, D)
	a = m.M
	if ba < D {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
B:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Z {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = B
	goto s
O:
	bj = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bj == 0 {
		goto D
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bk == 0 {
		goto E
	}
	ah = k + 4
	if ah != 2 {
		k = ah
		l = l + 16
		goto N
	}
	goto f
H:
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ak + 1
T:
	N = *(*int32)(unsafe.Add(a, uint32(h)+4))
	al = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < al {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = al + 1
U:
	bn = m.Env.PyException_GetTraceback(m, h)
	a = m.M
	u = h
	c = N
	d = bn
	goto I
K:
	if i != 0 {
		goto V
	}
	O = 183
W:
	if i != 0 {
		goto X
	}
	P = bq + 4445
Y:
	aw = *(*int32)(unsafe.Add(a, uint32(n)+88))
	br = m.G15
	if aw == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	g = *(*int32)(unsafe.Add(a, uint32(br)))
	if j == g {
		goto l
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bs)+84))
	if ax&67108864 == 0 {
		goto Z
	}
	bt = Fn3462(m, j, g)
	a = m.M
	T = bt
w:
	if T == 0 {
		goto g
	}
l:
	aC = m.G1
	Fn3445(m, aC+86993, O, P)
	a = m.M
	Fn3446(m, n, b+92, b+88, b+84)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[34])))
	aD = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aD {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aD + 1
aa:
	U = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < aE {
		goto x
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = aF
	if aF != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, U)
	a = m.M
x:
	V = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aG = *(*int32)(unsafe.Add(a, uint32(V)))
	if 1073741823 < aG {
		goto y
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(V))) = aH
	if aH != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
y:
	W = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(W)))
	if 1073741823 < aI {
		goto z
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(W))) = aJ
	if aJ != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, W)
	a = m.M
z:
	aK = *(*int32)(unsafe.Add(a, uint32(n)+92))
	w = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = u
	if w == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
m:
	if c == 0 {
		goto n
	}
	aN = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aN {
		goto n
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aO
	if aO != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	if d == 0 {
		e = o
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aP {
		e = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aQ
	if aQ != 0 {
		e = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = o
	goto a
V:
	O = 0
	goto W
X:
	P = 0
	goto Y
g:
	aR = *(*int32)(unsafe.Add(a, uint32(n)+92))
	x = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = u
	if x == 0 {
		goto o
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto o
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
o:
	if c == 0 {
		goto p
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aU {
		goto p
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	if aV != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if d == 0 {
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aW {
		goto q
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	bB = m.G1
	Fn3445(m, bB+86993, O, P)
	a = m.M
	e = 0
	goto a
Z:
	bu = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+84))
	if -1 < bv {
		goto h
	}
	if -1 < ax {
		goto h
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bw&1073741824 == 0 {
		goto h
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if bx&64 == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(j)+172))
	if Q == 0 {
		goto ab
	}
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if ay < 1 {
		goto g
	}
	az = ay
	R = Q + 16
ac:
	by = *(*int32)(unsafe.Add(a, uint32(R)))
	if by == g {
		goto l
	}
	aA = az + -1
	if aA == 0 {
		goto g
	}
	az = aA
	R = R + 4
	goto ac
h:
	bA = m.Env.PyErr_GivenExceptionMatches(m, j, g)
	a = m.M
	T = bA
	goto w
ab:
	S = j
ad:
	if S == 0 {
		goto ae
	}
	aB = *(*int32)(unsafe.Add(a, uint32(S)+128))
	if aB != g {
		S = aB
		goto ad
	}
	goto l
ae:
	bz = m.G24
	T = base.B2i32(g == bz)
	goto w
}
func Fn4080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, a5, b, d, R, a6, t, S, E, T, F, U, a7, a8, G, V int32
	var H, W, u, a9, ba, bb, bc, bd, X, I, J, Y, be, Z, aa, K int32
	var h, i, bf, bg, bh, bi, ab, ac, e, ad, bj, L, bk, l, ae, af int32
	var bl, bm, bn, ag, f, bo, bp, N, O, ah, ai, aj, ak, al, n, j int32
	var am, an, v, ao, ap, aq, ar, as, at, bq, au, br, av, bs, bt, c int32
	var o, p, bu, bv, P, Q, aw, ax, ay, az, q, k, aA, aB, w, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, aK, aL, bw, bx, aM, aN, aO, aP, aQ int32
	var g, aR, x, y, aS, aT, z, aU, aV, aW, aX, r, A, by, bz, bA int32
	var B, aY, aZ, C, a0, a1, a2, a3, a4, s int32
	var bB int64
	_, _ = bb, bA
	D = 0
	a5 = m.G0
	b = a5 - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == D {
		s = D
		goto c
	}
	R = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a6
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bB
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
	S = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a9 = m.G15
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_Format(m, ba, u+124398, b)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if C == 0 {
		goto g
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto g
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a1
	if a1 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
g:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= a2 {
		goto n
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a3
	if a3 != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
n:
	a4 = m.G1
	Fn3922(m, a4+1230, 381, a4+2454)
	a = m.M
	s = D
c:
	m.G0 = b + 80
	return s
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if B == 0 {
		goto e
	}
	aY = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aY {
		goto e
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aZ
	if aZ != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 1276
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 27538
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, A+124398, b+32)
	a = m.M
	goto d
C:
	r = h + 2
	goto b
D:
	r = h + 3
	goto b
f:
	ac = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+56))
	bj = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
	L = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[38])))
	bk = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bj, L, bk)
	a = m.M
	if l == 0 {
		goto E
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		f = l
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = ae + 1
	f = l
o:
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bp = m.G12
	if bo == bp {
		goto F
	}
	al = b + 68
	n = f
	j = 0
	am = -2147483646
G:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	an = 0
	v = Fn3921(m, n, al, am, an)
	a = m.M
	if j == an {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ao {
		goto h
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ap
	if ap != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
h:
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		goto p
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	if ar != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
p:
	if v != 0 {
		goto H
	}
	g = 385
a:
	aR = m.G1
	Fn3922(m, aR+1230, g, aR+2454)
	a = m.M
	x = 0
I:
	y = *(*int32)(unsafe.Add(a, uint32(b)+56))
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
	z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if z == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aU {
		goto j
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aV
	if aV != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
j:
	aW = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= aW {
		s = x
		goto c
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	if aX != 0 {
		s = x
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	s = x
	goto c
q:
	X = (2 - l2) & 3
	if X == 0 {
		K = l2
		goto J
	}
	I = l2
	J = b + 56 + l2<<2
	Y = X
K:
	be = *(*int32)(unsafe.Add(a, uint32(J)))
	if be == 0 {
		r = I
		goto b
	}
	Z = I + 1
	aa = Y + -1
	if aa != 0 {
		I = Z
		J = J + 4
		Y = aa
		goto K
	}
	K = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = K
	i = b + 56 + K<<2
L:
	bf = *(*int32)(unsafe.Add(a, uint32(i)))
	if bf == 0 {
		r = h
		goto b
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bg != 0 {
		goto M
	}
	r = h + 1
	goto b
z:
	bc = m.G1
	bd = Fn4005(m, l3, S, b+64, d, b+56, l2, t, bc+1276, 1)
	a = m.M
	if bd < 0 {
		goto d
	}
	goto q
l:
	if l2 != 2 {
		goto B
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	goto f
m:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = F
	a7 = m.G1
	a8 = Fn4005(m, l3, S, b+64, d, b+56, l2, t, a7+1276, 1)
	a = m.M
	if a8 < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto m
M:
	bh = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bh == 0 {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bi == 0 {
		goto D
	}
	ab = h + 4
	if ab != 2 {
		h = ab
		i = i + 16
		goto L
	}
	goto f
E:
	af = m.Env.PyErr_Occurred(m)
	a = m.M
	if af == 0 {
		goto r
	}
	bl = m.G22
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_GivenExceptionMatches(m, af, bm)
	a = m.M
	if bn != 0 {
		goto R
	}
	g = 385
	goto a
r:
	ag = Fn3929(m, L)
	a = m.M
	if ag != 0 {
		f = ag
		goto o
	}
	g = 385
	goto a
R:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto r
F:
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < ah {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = ah + 1
S:
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
T:
	aj = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
s:
	al = b + 64
	n = N
	j = O
	am = 3
	goto G
H:
	as = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < as {
		goto t
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = at
	if at != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
t:
	bq = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[39])))
	br = *(*int32)(unsafe.Add(a, uint32(e)+4))
	av = *(*int32)(unsafe.Add(a, uint32(br)+72))
	if av == 0 {
		goto U
	}
	bs = m.T0[av].(func(*base.Module, int32, int32) int32)(m, e, au)
	a = m.M
	c = bs
V:
	o = 386
	if c == 0 {
		g = o
		goto a
	}
	p = m.Env.PyDict_Copy(m, d)
	a = m.M
	if p == 0 {
		goto W
	}
	bu = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = m.G12
	if bu == bv {
		goto X
	}
	q = c
	k = 0
	aA = b + 68
	aB = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	w = m.Env.PyObject_VectorcallDict(m, q, aA, aB, p)
	a = m.M
	if k == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aC {
		goto k
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aD
	if aD != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aE = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aE {
		goto u
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aF
	if aF != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	aG = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aG {
		goto v
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aH
	if aH != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
v:
	if w == 0 {
		g = o
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto w
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
w:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aK + 1
Z:
	aL = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aL
	bw = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	aM = m.Env.PyObject_VectorcallMethod(m, bx, b+64, int32(-2147483647), aL)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		goto x
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	if aM != 0 {
		x = aM
		goto I
	}
	g = 387
	goto a
U:
	bt = m.Env.PyObject_GetAttr(m, e, au)
	a = m.M
	c = bt
	goto V
W:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aP {
		g = o
		goto a
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aQ
	if aQ != 0 {
		g = o
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto a
X:
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto y
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
y:
	q = P
	k = Q
	aA = b + 64
	aB = 2
	goto Y
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, a8, b, f, U, a9, t, V, D, W, E, X, ba, bb, F, Y int32
	var G, Z, u, bc, bd, be, bf, bg, aa, H, I, ab, bh, ac, ad, J int32
	var h, i, bi, bj, bk, bl, ae, bm, g, af, bn, ag, bo, ah, bp, bq int32
	var c, br, bs, bt, bu, ai, aj, bv, v, bw, bx, by, ak, K, bz, bA int32
	var l, L, al, am, N, bB, bC, n, an, ao, ap, aq, ar, as, bD, at int32
	var bE, au, bF, bG, d, O, P, o, bH, bI, Q, R, av, aw, ax, ay int32
	var p, j, az, aA, aB, aC, aD, S, aE, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, e, w, aP, aQ, aR, T, aS, q, aT, aU, k, x, aV int32
	var aW, y, aX, aY, aZ, a0, r, z, bJ, bK, bL, A, a1, a2, B, a3 int32
	var a4, a5, a6, a7, s int32
	var bM int64
	_, _ = be, bL
	C = 0
	a8 = m.G0
	b = a8 - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == C {
		s = C
		goto c
	}
	U = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a9
	bM = *(*int64)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bM
	if l3 == 0 {
		goto m
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto d
	}
	if t == 0 {
		goto m
	}
	V = l1 + l2<<2
	switch l2 {
	case 0:
		goto B
	case 1:
		goto n
	case 2:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	bc = m.G15
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, u+124398, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto g
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto g
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
g:
	a5 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= a5 {
		goto o
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a6
	if a6 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
o:
	a7 = m.G1
	Fn3922(m, a7+45591, 389, a7+2454)
	a = m.M
	s = C
c:
	m.G0 = b + 96
	return s
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto e
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto e
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 45642
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bJ = m.G15
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_Format(m, bK, z+124398, b+32)
	a = m.M
	goto d
E:
	r = h + 2
	goto b
F:
	r = h + 3
	goto b
f:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+84))
	g = *(*int32)(unsafe.Add(a, uint32(b)+80))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = af
	bn = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[43])))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bo)+72))
	if ah == af {
		goto G
	}
	bp = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, g, ag)
	a = m.M
	c = bp
H:
	if c != 0 {
		goto I
	}
	e = 393
a:
	w = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if w == 0 {
		goto h
	}
	aP = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aP {
		goto h
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aQ
	if aQ != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	aR = m.G1
	Fn3922(m, aR+45591, e, aR+2454)
	a = m.M
	T = 0
	if c == T {
		k = T
		goto i
	}
	q = T
p:
	aT = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aT {
		k = q
		goto i
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aU
	if aU != 0 {
		k = q
		goto i
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = q
i:
	x = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if x == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
j:
	y = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if y == 0 {
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto k
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
k:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741824 <= aZ {
		s = k
		goto c
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a0
	if a0 != 0 {
		s = k
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	s = k
	goto c
q:
	aa = (2 - l2) & 3
	if aa == 0 {
		J = l2
		goto J
	}
	H = l2
	I = b + 80 + l2<<2
	ab = aa
K:
	bh = *(*int32)(unsafe.Add(a, uint32(I)))
	if bh == 0 {
		r = H
		goto b
	}
	ac = H + 1
	ad = ab + -1
	if ad != 0 {
		H = ac
		I = I + 4
		ab = ad
		goto K
	}
	J = ac
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	h = J
	i = b + 80 + J<<2
L:
	bi = *(*int32)(unsafe.Add(a, uint32(i)))
	if bi == 0 {
		r = h
		goto b
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bj != 0 {
		goto M
	}
	r = h + 1
	goto b
B:
	bf = m.G1
	bg = Fn4005(m, l3, V, b+64, f, b+80, l2, t, bf+45642, 1)
	a = m.M
	if bg < 0 {
		goto d
	}
	goto q
m:
	if l2 != 2 {
		goto D
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = G
	goto f
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = E
	ba = m.G1
	bb = Fn4005(m, l3, V, b+64, f, b+80, l2, t, ba+45642, 1)
	a = m.M
	if bb < 0 {
		goto d
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
C:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < W {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = W + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = D
	goto n
M:
	bk = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if bk == 0 {
		goto E
	}
	bl = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if bl == 0 {
		goto F
	}
	ae = h + 4
	if ae != 2 {
		h = ae
		i = i + 16
		goto L
	}
	goto f
G:
	bq = m.Env.PyObject_GetAttr(m, g, ag)
	a = m.M
	c = bq
	goto H
r:
	aS = m.G1
	Fn3922(m, aS+45591, 395, aS+2454)
	a = m.M
	q = 0
	goto p
I:
	br = m.G18
	if c == br {
		goto s
	}
	bs = m.G17
	if c == bs {
		goto s
	}
	bt = m.G5
	if c != bt {
		goto R
	}
s:
	bu = m.G18
	aj = base.B2i32(c == bu)
S:
	if aj != 0 {
		goto T
	}
	bv = m.G1
	v = m.Env.PyObject_Repr(m, g)
	a = m.M
	if v != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	goto r
R:
	ai = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ai {
		aj = ai
		goto S
	}
	e = 394
	goto a
t:
	m.Env.X_Py_Dealloc(m, aN)
	a = m.M
	e = aO
	goto a
T:
	bD = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[44])))
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bE)+72))
	if au == 0 {
		goto V
	}
	bF = m.T0[au].(func(*base.Module, int32, int32) int32)(m, g, at)
	a = m.M
	d = bF
W:
	O = 396
	if d == 0 {
		e = O
		goto a
	}
	P = m.Env.PyNumber_TrueDivide(m, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = P
	if P == 0 {
		goto u
	}
	o = m.Env.PyDict_Copy(m, f)
	a = m.M
	if o == 0 {
		goto u
	}
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G12
	if bH == bI {
		goto X
	}
	p = d
	j = 0
	az = b + 68
	aA = -2147483647
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	aB = m.Env.PyObject_VectorcallDict(m, p, az, aA, o)
	a = m.M
	if j == 0 {
		goto l
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aC {
		goto l
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aD
	if aD != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
l:
	S = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aE = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
v:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aJ
	if aJ != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
x:
	if aB == 0 {
		e = O
		goto a
	}
	q = aB
	goto p
U:
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[45])))
	bx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	by = m.G27
	if bx != by {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = v
aa:
	K = 395
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[46])))
	l = Fn4051(m, b+92, bA)
	a = m.M
	if l == 0 {
		e = K
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+92))
	al = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < al {
		goto y
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = am
	if am != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
y:
	N = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l
	bB = m.G9
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	n = Fn3921(m, bC, b+68, -2147483647, N)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < an {
		goto z
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ao
	if ao != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
z:
	if n == 0 {
		e = K
		goto a
	}
	ap = 0
	Fn3955(m, n, ap, ap)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aq {
		e = K
		goto a
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ar
	as = 395
	if ar == 0 {
		aN = n
		aO = as
		goto t
	}
	e = as
	goto a
Z:
	ak = Fn4049(m, v, bw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ak
	if ak == 0 {
		goto r
	}
	goto aa
V:
	bG = m.Env.PyObject_GetAttr(m, g, at)
	a = m.M
	d = bG
	goto W
u:
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aK {
		e = O
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aL
	aM = 396
	if aL != 0 {
		e = aM
		goto a
	}
	aN = d
	aO = aM
	goto t
X:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < av {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = av + 1
ab:
	aw = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aw {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aw + 1
ac:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto A
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
A:
	p = Q
	j = R
	az = b + 64
	aA = 2
	goto Y
}
func Fn4257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aR, c, aS, D, E, T, aT, aU, k, u, aV, aW, aX, v, U int32
	var w, F, V, aY, e, aZ, W, a0, X, a1, x, a2, a3, a4, Y, Z int32
	var a5, b, aa, ab, a6, ac, a7, l, a8, a9, G, ba, bb, bc, bd, h int32
	var be, bf, bg, bh, bi, H, ad, ae, af, ag, bj, n, bk, bl, I, bm int32
	var bn, bo, bp, i, bq, br, bs, bt, bu, J, ah, ai, K, o, aj, ak int32
	var L, bv, al, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, y, f int32
	var bH, am, bI, an, bJ, bK, d, ao, N, bL, ap, aq, bM, bN, bO, bP int32
	var bQ, bR, bS, bT, bU, bV, bW, z, bX, A, O, ar, g, bY, bZ, as int32
	var b0, b1, at, au, av, aw, ax, B, ay, az, aA, aB, aC, aD, aE, b2 int32
	var aF, b3, aG, b4, b5, P, aH, Q, R, aI, p, q, r, s, aJ, j int32
	var aK, aL, aM, aN, C, aO, aP, aQ, t int32
	var b6 int64
	_, _ = aX, a4
	S = 0
	aR = m.G0
	c = aR - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	aS = m.G1
	b6 = *(*int64)(unsafe.Add(a, uint32(aS)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = b6
	if l3 == S {
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto a
	}
	if D == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 109636
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x + 124857
	a2 = m.G15
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, x+124398, c)
	a = m.M
a:
	aQ = m.G1
	Fn4106(m, aQ+109629, 422, aQ+3479)
	a = m.M
	t = 0
b:
	m.G0 = c + 80
	return t
p:
	if b != 0 {
		goto G
	}
	Q = 0
	R = 424
q:
	aI = 0
	p = Q
	q = R
	r = aI
	s = aI
c:
	Fn4091(m, r)
	a = m.M
	Fn4091(m, p)
	a = m.M
	Fn4091(m, s)
	a = m.M
	aJ = m.G1
	Fn4106(m, aJ+109629, q, aJ+3479)
	a = m.M
	j = 0
d:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto r
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	if b == 0 {
		goto i
	}
	aM = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aM {
		goto i
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	if aN != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if C == 0 {
		t = j
		goto b
	}
	aO = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aO {
		t = j
		goto b
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aP
	if aP != 0 {
		t = j
		goto b
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	t = j
	goto b
H:
	a5 = m.Env.PyObject_GetAttr(m, e, W)
	a = m.M
	b = a5
	goto p
I:
	if k == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Y {
		goto a
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = Z
	if Z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
j:
	F = *(*int32)(unsafe.Add(a, uint32(w)+4))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		e = F
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
	aY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	e = aY
J:
	aZ = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[48])))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(a0)+72))
	if X == 0 {
		goto H
	}
	a1 = m.T0[X].(func(*base.Module, int32, int32) int32)(m, e, W)
	a = m.M
	b = a1
	goto p
n:
	if l2 != 1 {
		goto F
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < U {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = U + 1
K:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = v
	w = v
	goto j
o:
	aT = m.G1
	aU = Fn4198(m, l3, l1+l2<<2, c+64, c+60, l2, D, aT+109636)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aU < 0 {
		goto I
	}
	if l2 != 0 {
		w = k
		goto j
	}
	if k != 0 {
		w = k
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = u + 109636
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = u + 124857
	aV = m.G15
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+124398, c+32)
	a = m.M
	goto a
E:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < T {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = T + 1
L:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = E
	goto o
G:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aa {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = aa + 1
M:
	ab = 425
	a6 = m.G5
	ac = Fn4258(m, b, a6)
	a = m.M
	if ac < 0 {
		goto k
	}
	if ac != 0 {
		goto e
	}
	a7 = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[50])))
	a8 = m.G5
	if l != a8 {
		goto N
	}
	a9 = m.G5
	if b != a9 {
		goto f
	}
e:
	aD = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aD {
		goto l
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aE
	if aE != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
l:
	b2 = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[49])))
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aG = *(*int32)(unsafe.Add(a, uint32(b3)+72))
	if aG == 0 {
		goto O
	}
	b4 = m.T0[aG].(func(*base.Module, int32, int32) int32)(m, e, aF)
	a = m.M
	P = b4
P:
	if P != 0 {
		j = P
		goto d
	}
	Q = 0
	R = 426
	goto q
s:
	p = aH
	q = ab
	r = b
	s = 0
	goto c
k:
	aH = 0
	goto s
t:
	if ag != 0 {
		goto e
	}
	bj = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[51])))
	bk = m.G5
	if n != bk {
		goto Q
	}
	bl = m.G5
	if b != bl {
		goto g
	}
	o = 1
h:
	aj = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aj {
		goto u
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ak
	if ak != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
u:
	if o != 0 {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bv = m.G27
	if L != bv {
		goto R
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		f = b
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = al + 1
	f = b
v:
	bH = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[49])))
	bI = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bI)+72))
	if an == 0 {
		goto S
	}
	bJ = m.T0[an].(func(*base.Module, int32, int32) int32)(m, e, am)
	a = m.M
	d = bJ
T:
	ao = 427
	if d != 0 {
		goto U
	}
	aC = 0
V:
	p = aC
	q = ao
	r = f
	s = 0
	goto c
f:
	h = m.Env.PyObject_RichCompare(m, b, l, int32(2))
	a = m.M
	if h == 0 {
		goto k
	}
	be = m.G18
	if h == be {
		goto w
	}
	bf = m.G17
	if h == bf {
		goto w
	}
	bg = m.G5
	if h != bg {
		goto W
	}
w:
	bh = m.G18
	H = base.B2i32(h == bh)
X:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ad {
		goto x
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ae
	if ae != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
x:
	af = 0
	if H < af {
		aH = af
		goto s
	}
	ag = H
	goto t
N:
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ba = m.G10
	if G == ba {
		goto f
	}
	bb = m.G26
	if G != bb {
		goto Y
	}
	if b == l {
		goto e
	}
	goto f
Y:
	bc = m.G27
	if G != bc {
		goto f
	}
	if b == l {
		goto e
	}
	bd = m.Env.PyUnicode_Equal(m, b, l)
	a = m.M
	ag = base.B2i32(bd != 0)
	goto t
W:
	bi = m.Env.PyObject_IsTrue(m, h)
	a = m.M
	H = bi
	goto X
g:
	i = m.Env.PyObject_RichCompare(m, b, n, int32(2))
	a = m.M
	if i == 0 {
		goto k
	}
	bq = m.G18
	if i == bq {
		goto y
	}
	br = m.G17
	if i == br {
		goto y
	}
	bs = m.G5
	if i != bs {
		goto Z
	}
y:
	bt = m.G18
	J = base.B2i32(i == bt)
aa:
	ah = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ah {
		goto z
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ai
	if ai != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	K = 0
	if J < K {
		p = K
		q = ab
		r = b
		s = K
		goto c
	}
	o = J
	goto h
Q:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bm = m.G10
	if I == bm {
		goto g
	}
	bn = m.G26
	if I != bn {
		goto ab
	}
	if b != n {
		goto g
	}
	o = 1
	goto h
ab:
	bo = m.G27
	if I != bo {
		goto g
	}
	if b == n {
		o = 1
		goto h
	}
	bp = m.Env.PyUnicode_Equal(m, b, n)
	a = m.M
	o = base.B2i32(bp != 0)
	goto h
Z:
	bu = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	J = bu
	goto aa
R:
	bw = m.G26
	if L != bw {
		goto ac
	}
	bx = m.G26
	by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
	bz = m.T0[by].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	y = bz
A:
	if y != 0 {
		f = y
		goto v
	}
	Q = 0
	R = 427
	goto q
ac:
	bA = m.G10
	if L == bA {
		bB = m.G10
		bC = *(*int32)(unsafe.Add(a, uint32(bB)+44))
		bD = m.T0[bC].(func(*base.Module, int32) int32)(m, b)
		a = m.M
		y = bD
		goto A
	}
	bE = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[52])))
	bG = m.Env.PyObject_Format(m, b, bF)
	a = m.M
	y = bG
	goto A
S:
	bK = m.Env.PyObject_GetAttr(m, e, am)
	a = m.M
	d = bK
	goto T
U:
	N = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bL = m.G27
	if N != bL {
		goto ad
	}
	ap = *(*int32)(unsafe.Add(a, uint32(d)))
	if ap <= 1073741823 {
		goto ae
	}
	g = d
m:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bZ
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	as = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = g
	b0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	b1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	au = 25
	av = 31
	aw = 2
	ax = 7
	B = Fn4245(m, c+64, 3, b0+b1+1, at<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(at)>>(uint(aw)%32))&ax|(as<<(uint(au)%32)>>(uint(av)%32)+int32(uint32(as)>>(uint(aw)%32))&ax))
	a = m.M
	if B != 0 {
		goto af
	}
	p = 0
	q = ao
	r = f
	s = g
	goto c
B:
	if 1073741823 < O {
		g = A
		goto m
	}
	ar = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ar
	if ar != 0 {
		g = A
		goto m
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = A
	goto m
ad:
	bM = m.G26
	if N != bM {
		goto ag
	}
	bN = m.G26
	bO = *(*int32)(unsafe.Add(a, uint32(bN)+44))
	bP = m.T0[bO].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	z = bP
C:
	if z == 0 {
		aC = d
		goto V
	}
	bX = *(*int32)(unsafe.Add(a, uint32(d)))
	A = z
	O = bX
	goto B
ae:
	aq = ap + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	A = d
	O = aq
	goto B
ag:
	bQ = m.G10
	if N == bQ {
		bR = m.G10
		bS = *(*int32)(unsafe.Add(a, uint32(bR)+44))
		bT = m.T0[bS].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		z = bT
		goto C
	}
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[52])))
	bW = m.Env.PyObject_Format(m, d, bV)
	a = m.M
	z = bW
	goto C
af:
	ay = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ay {
		goto D
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = az
	if az != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
D:
	aA = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aA {
		j = B
		goto d
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aB
	if aB != 0 {
		j = B
		goto d
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	j = B
	goto d
O:
	b5 = m.Env.PyObject_GetAttr(m, e, aF)
	a = m.M
	P = b5
	goto P
}
func Fn4340(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a7, b, a8, K, L, Z, a9, ba, k, w, bb, bc, bd, x, aa int32
	var d, ab, ac, be, bf, l, ad, ae, af, y, bg, bh, bi, ag, ah, ai int32
	var aj, ak, bj, bk, bl, bm, bn, bo, bp, c, al, am, an, bq, br, bs int32
	var bt, ao, ap, e, bu, aq, bv, bw, bx, by, bz, g, bA, bB, ar, bC int32
	var bD, bE, z, N, as, at, au, av, aw, p, ax, O, P, Q, bF, bG int32
	var R, ay, bH, bI, S, bJ, bK, T, n, az, aA, aB, aC, aD, aE, aF int32
	var bL, bM, bN, bO, bP, bQ, bR, A, aG, aH, f, bS, bT, aI, aJ, h int32
	var bU, bV, aK, B, aL, bW, aM, bX, bY, bZ, U, C, aN, aO, aP, aQ int32
	var aR, aS, aT, aU, aV, V, W, aW, D, q, E, F, aX, aY, G, H int32
	var I, aZ, a0, o, r, a1, X, s, t, a2, a3, j, i, J, a4, a5 int32
	var a6, u, v int32
	var b0 int64
	_, _, _, _ = bd, bi, bn, bP
	Y = 0
	a7 = m.G0
	b = a7 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = Y
	a8 = m.G1
	b0 = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = b0
	if l3 == Y {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if K < 0 {
		goto a
	}
	if K == 0 {
		goto k
	}
	switch l2 {
	case 0:
		goto l
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 54663
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 124857
	bg = m.G15
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, y+124398, b+32)
	a = m.M
a:
	a6 = m.G1
	Fn4106(m, a6+54645, 1425, a6+3479)
	a = m.M
	u = 0
	v = b
d:
	m.G0 = v + 96
	return u
c:
	J = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if J == 0 {
		u = j
		v = i
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a4 {
		u = j
		v = i
		goto d
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a5
	if a5 != 0 {
		u = j
		v = i
		goto d
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	u = j
	v = i
	goto d
E:
	ai = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+56))
	if aj == 0 {
		goto F
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak != 0 {
		goto G
	}
F:
	bj = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = bj
	bk = m.G1
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+65605, b)
	a = m.M
H:
	al = 0
	D = al
	q = l
	E = 1426
	F = al
m:
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aX {
		goto n
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aY
	if aY != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
n:
	if F == 0 {
		o = D
		r = E
		goto e
	}
	G = D
	H = E
	I = F
I:
	aZ = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aZ {
		o = G
		r = H
		goto e
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a0
	if a0 != 0 {
		o = G
		r = H
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	o = G
	r = H
e:
	a1 = m.G1
	Fn4106(m, a1+54645, r, a1+3479)
	a = m.M
	X = 0
	if o == X {
		j = X
		i = b
		goto c
	}
	s = o
	t = X
o:
	a2 = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < a2 {
		j = t
		i = b
		goto c
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = a3
	if a3 != 0 {
		j = t
		i = b
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	j = t
	i = b
	goto c
J:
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
h:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ab {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ab + 1
K:
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ac
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	l = m.Env.PyObject_VectorcallMethod(m, bf, b+88, int32(-2147483647), ac)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ad {
		goto p
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
p:
	if l != 0 {
		goto E
	}
	af = m.G1
	Fn4106(m, af+54645, 1426, af+3479)
	a = m.M
	j = 0
	i = b
	goto c
k:
	if l2 != 1 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aa {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aa + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = x
	d = x
	goto h
l:
	a9 = m.G1
	ba = Fn4198(m, l3, l1+l2<<2, b+88, b+84, l2, K, a9+54663)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if ba < 0 {
		goto J
	}
	if l2 != 0 {
		d = k
		goto h
	}
	if k != 0 {
		d = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b+80))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = w + 54663
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w + 124857
	bb = m.G15
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, w+124398, b+64)
	a = m.M
	goto a
C:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = L
	goto l
N:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < am {
		goto q
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = an
	if an != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
q:
	bq = m.G18
	if c == bq {
		goto r
	}
	br = m.G17
	if c == br {
		goto r
	}
	bs = m.G5
	if c != bs {
		goto O
	}
r:
	bt = m.G18
	ap = base.B2i32(c == bt)
P:
	if ap != 0 {
		goto Q
	}
	f = c
f:
	bS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bT = m.G26
	if bS != bT {
		goto R
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		h = f
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aI + 1
	h = f
s:
	bU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bV = m.G14
	if bU != bV {
		goto S
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aK <= B {
		goto t
	}
	if B <= aK>>1 {
		goto t
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aL {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aL + 1
T:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B + 1
	bW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(bW+B<<2))) = h
g:
	aP = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aP {
		goto u
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ
	if aQ != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
u:
	aR = m.G5
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if 1073741823 < aS {
		aU = aR
		goto U
	}
	aT = m.G5
	*(*int32)(unsafe.Add(a, uint32(aT))) = aS + 1
	aU = aT
U:
	s = f
	t = aU
	goto o
G:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[56])))
	c = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, l, bp)
	a = m.M
	if c != 0 {
		goto N
	}
	goto H
O:
	ao = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ao {
		ap = ao
		goto P
	}
	o = c
	r = 1427
	goto e
v:
	G = c
	H = 1427
	I = e
	goto I
i:
	aW = m.G1
	Fn4106(m, aW+54645, W, aW+3479)
	a = m.M
	s = V
	t = 0
	goto o
w:
	V = c
	W = 1428
	goto i
Q:
	e = Fn4116(m, c, -1, 1)
	a = m.M
	if e == 0 {
		V = c
		W = 1427
		goto i
	}
	bu = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[57])))
	bv = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if bv == 0 {
		bw = m.G1
		bx = m.G21
		by = *(*int32)(unsafe.Add(a, uint32(bx)))
		m.Env.PyErr_SetString(m, by, bw+66381)
		a = m.M
		goto v
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	g = m.Env.PyLong_FromLong(m, bz)
	a = m.M
	if g == 0 {
		goto v
	}
	bA = m.G5
	if g != bA {
		goto V
	}
	bB = m.G5
	if e != bB {
		goto x
	}
	n = 1
b:
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto y
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	aB = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aB {
		goto z
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aC
	if aC != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
z:
	if n != 0 {
		goto W
	}
	f = c
	goto f
j:
	n = base.B2i32(T == 0)
	goto b
X:
	bJ = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bK = *(*int32)(unsafe.Add(a, uint32(g)+12))
	T = bJ - bK
	goto j
A:
	if 0 <= S {
		n = S
		goto b
	}
	D = c
	q = g
	E = 1427
	F = e
	goto m
x:
	bH = m.Env.PyObject_RichCompare(m, e, g, int32(2))
	a = m.M
	bI = Fn4208(m, bH)
	a = m.M
	S = bI
	goto A
V:
	if e == g {
		n = 1
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bC = m.G10
	if ar == bC {
		bD = Fn4259(m, e, g)
		a = m.M
		S = bD
		goto A
	}
	bE = m.G26
	if ar != bE {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	N = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != N {
		goto Y
	}
	p = int32(uint32(z) >> 3)
Z:
	if p == 0 {
		n = 1
		goto b
	}
	if p == 1 {
		goto X
	}
	ax = p<<2 + 8
	O = p
	P = e + ax
	Q = g + ax
aa:
	bF = *(*int32)(unsafe.Add(a, uint32(P)))
	bG = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = bF - bG
	if uint32(O) < 2 {
		T = R
		goto j
	}
	ay = -4
	if R == 0 {
		O = O + -1
		P = P + ay
		Q = Q + ay
		goto aa
	}
	T = R
	goto j
Y:
	as = 3
	at = z & as
	if at != N&as {
		n = 0
		goto b
	}
	au = 0
	av = 3
	aw = int32(uint32(z) >> (uint(av) % 32))
	if base.B2i32(aw-int32(uint32(N)>>(uint(av)%32)) != au)&base.B2i32(at != 1) != 0 {
		n = au
		goto b
	}
	p = aw
	goto Z
W:
	aD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+56))
	if aE == 0 {
		goto ab
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto ac
	}
ab:
	bL = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bL
	bM = m.G1
	bN = m.G15
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, bM+65605, b+16)
	a = m.M
	goto w
ac:
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[56])))
	A = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, c, bR)
	a = m.M
	if A == 0 {
		goto w
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aG {
		f = A
		goto f
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		f = A
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = A
	goto f
R:
	aJ = m.Env.PyNumber_Long(m, f)
	a = m.M
	if aJ != 0 {
		h = aJ
		goto s
	}
	V = f
	W = 1429
	goto i
B:
	D = f
	q = h
	E = 1429
	F = aV
	goto m
S:
	bY = m.G1
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = d
	U = 0
	C = m.Env.PyObject_VectorcallMethod(m, bZ, b+88, int32(-2147483646), U)
	a = m.M
	if C == U {
		aV = U
		goto B
	}
	aN = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aN {
		goto g
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aO
	if aO != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	goto g
t:
	aM = 0
	bX = m.Env.PyList_Append(m, d, h)
	a = m.M
	if aM <= bX {
		goto g
	}
	aV = aM
	goto B
}
func Fn4414(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, bb, b, C, D, E, V, bc, bd, W, be, X, bf, Y, F, Z int32
	var bg, l, aa, G, ab, bh, n, ac, H, ad, bi, ae, bj, af, I, bk int32
	var o, bl, bm, bn, p, ag, ah, J, ai, bo, aj, bp, bq, br, q, ak int32
	var bs, r, al, bt, am, bu, an, bv, K, L, N, O, ao, bw, bx, P int32
	var by, i, ap, s, bz, bA, bB, t, aq, ar, u, as, at, v, au, av int32
	var w, aw, ax, ay, az, bC, bD, bE, aA, e, bF, bG, Q, R, aB, aC int32
	var aD, aE, c, f, aF, aG, bH, g, aH, d, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, bI, bJ, aQ, aR, S, aS, aT, aU, aV, aW, T, aX, aY, h int32
	var aZ, j, x, a0, a1, y, a2, a3, z, a4, a5, A, a6, a7, B, a8 int32
	var a9, k int32
	var ba, bK, bL, bM int64
	_, _ = bn, bB
	U = 0
	bb = m.G0
	b = bb - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = U
	ba = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ba
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ba
	C = m.G1
	bK = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bM
	if l3 == U {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D < 0 {
		goto d
	}
	if D == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 72243
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 124857
	bz = m.G15
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, s+124398, b)
	a = m.M
b:
	t = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if t == 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto e
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if u == 0 {
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < as {
		goto f
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = at
	if at != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < au {
		goto g
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = av
	if av != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if w == 0 {
		goto h
	}
	aw = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aw {
		goto h
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = ax
	if ax != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	ay = m.G1
	Fn4106(m, ay+72236, 1904, ay+3479)
	a = m.M
	k = 0
c:
	m.G0 = b + 128
	return k
t:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if x == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < a0 {
		goto i
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = a1
	if a1 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto j
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < a2 {
		goto j
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = a3
	if a3 != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		goto k
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < a4 {
		goto k
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = a5
	if a5 != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
k:
	A = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if A == 0 {
		goto l
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a6 {
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a7
	if a7 != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if B == 0 {
		k = j
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a8 {
		k = j
		goto c
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a9
	if a9 != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	k = j
	goto c
a:
	aZ = m.G1
	Fn4106(m, aZ+72236, h, aZ+3479)
	a = m.M
	j = 0
	goto t
m:
	bF = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bG = m.G12
	if bF == bG {
		goto A
	}
	c = 0
	f = e
	aF = b + 96 | 4
	aG = -2147483647
B:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = L
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bw
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = c
	bH = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(bH)+uint32(_consts[66])))
	if g == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aH {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = aH + 1
D:
	d = m.Env.PyObject_Vectorcall(m, f, aF, aG, g)
	a = m.M
	if c == 0 {
		goto n
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aI {
		goto n
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	if aJ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
n:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto u
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aM = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aM {
		goto v
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	if d != 0 {
		goto E
	}
	h = 1906
	goto a
F:
	az = m.Env.PyErr_Occurred(m)
	a = m.M
	if az == 0 {
		goto w
	}
	bC = m.G22
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = m.Env.PyErr_GivenExceptionMatches(m, az, bD)
	a = m.M
	if bE != 0 {
		goto G
	}
	h = 1906
	goto a
o:
	ao = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bx = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[64])))
	P = *(*int32)(unsafe.Add(a, uint32(ao)+uint32(_consts[65])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bx, P, by)
	a = m.M
	if i == 0 {
		goto F
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ap {
		e = i
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ap + 1
	e = i
	goto m
r:
	if l2 != 1 {
		goto z
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ai {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ai + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = J
	bo = m.G18
	aj = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < aj {
		goto I
	}
	bp = m.G18
	*(*int32)(unsafe.Add(a, uint32(bp))) = aj + 1
I:
	bq = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bq
	br = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[62])))
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ak {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ak + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	bs = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[63])))
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = al + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = r
	bt = m.G5
	am = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < am {
		goto L
	}
	bu = m.G5
	*(*int32)(unsafe.Add(a, uint32(bu))) = am + 1
L:
	an = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = an
	bv = m.G18
	K = q
	L = r
	N = bv
	O = an
	goto o
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ag {
		goto b
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ah
	if ah != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
s:
	bc = m.G1
	bd = Fn4198(m, l3, l1+l2<<2, b+96, b+64, l2, D, bc+72243)
	a = m.M
	if bd < 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W != 0 {
		F = W
		goto M
	}
	be = m.G18
	X = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < X {
		goto N
	}
	bf = m.G18
	*(*int32)(unsafe.Add(a, uint32(bf))) = X + 1
N:
	Y = m.G18
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	F = Y
M:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		G = Z
		goto O
	}
	bg = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[62])))
	aa = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aa {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = aa + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	G = l
O:
	ab = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if ab != 0 {
		H = ab
		goto Q
	}
	bh = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[63])))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ac {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = ac + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	H = n
Q:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if ad != 0 {
		I = ad
		goto S
	}
	bi = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ae {
		goto T
	}
	bj = m.G5
	*(*int32)(unsafe.Add(a, uint32(bj))) = ae + 1
T:
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = af
	I = af
S:
	if l2 != 0 {
		K = G
		L = H
		N = F
		O = I
		goto o
	}
	bk = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bk != 0 {
		K = G
		L = H
		N = F
		O = I
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 72243
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 124857
	bl = m.G15
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, o+124398, b+32)
	a = m.M
	goto d
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	goto s
w:
	aA = Fn4119(m, P)
	a = m.M
	if aA != 0 {
		e = aA
		goto m
	}
	h = 1906
	goto a
G:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
A:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	R = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < aB {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = aB + 1
V:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aC {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aC + 1
W:
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	c = R
	f = Q
	aF = b + 96
	aG = 2
	goto B
C:
	if c == 0 {
		goto p
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aV {
		goto p
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aW
	if aW != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	T = 1906
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aX {
		h = T
		goto a
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aY
	if aY != 0 {
		h = T
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	h = T
	goto a
E:
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aO {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = aO + 1
X:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = aP
	bI = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = d
	aQ = m.Env.PyObject_VectorcallMethod(m, bJ, b+96, int32(-2147483647), aP)
	a = m.M
	aR = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aR {
		goto q
	}
	S = aR + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = S
	if S != 0 {
		aT = S
		goto Y
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	aS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aS {
		goto q
	}
	aT = aS
Y:
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aU
	if aU != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
q:
	if aQ != 0 {
		j = aQ
		goto t
	}
	h = 1907
	goto a
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var an, bp, b, bq, Y, Z, ao, aa, br, bs, o, F, bt, bu, bv, G int32
	var ap, d, ab, bw, aq, ar, as, H, bx, by, bz, at, au, e, av, bA int32
	var bB, aw, bC, ax, ay, az, aA, p, aB, aC, bD, bE, ac, ad, aD, aE int32
	var bF, I, J, z, ae, af, aF, i, aG, aH, ag, f, g, bG, u, aI int32
	var aJ, aK, c, aL, aM, aN, bH, ah, bI, A, aO, aP, bJ, bK, bL, ai int32
	var aQ, aR, aS, aT, B, aU, aV, aW, aX, aY, bM, bN, v, C, aZ, a0 int32
	var aj, ak, a1, a2, q, j, K, L, al, w, a3, a4, a5, a6, a7, a8 int32
	var a9, bO, bP, N, O, P, Q, R, ba, bb, r, s, t, S, bc, bd int32
	var x, y, D, T, be, bf, bg, bQ, U, V, W, am, bh, k, l, n int32
	var bi, bj, bk, bl, h, X, bm, bn, bo, E int32
	var bR int64
	_, _ = bv, bz
	an = 0
	bp = m.G0
	b = bp - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = an
	bq = m.G1
	bR = *(*int64)(unsafe.Add(a, uint32(bq)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bR
	if l3 == an {
		goto r
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if Y < 0 {
		goto a
	}
	if Y == 0 {
		goto r
	}
	switch l2 {
	case 0:
		goto s
	case 1:
		goto C
	default:
	}
D:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	H = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 12035
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = H + 124857
	bx = m.G15
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, H+124398, b)
	a = m.M
a:
	bo = m.G1
	Fn6524(m, bo+11996, 800, bo+2958)
	a = m.M
	E = 0
c:
	m.G0 = b + 80
	return E
b:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X == 0 {
		E = h
		goto c
	}
	bm = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < bm {
		E = h
		goto c
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(X))) = bn
	if bn != 0 {
		E = h
		goto c
	}
	m.Env.X_Py_Dealloc(m, X)
	a = m.M
	E = h
	goto c
E:
	e = m.Env.PyDict_New(m)
	a = m.M
	if e != 0 {
		goto F
	}
	r = 0
	s = ab
	t = 805
g:
	S = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if S == 0 {
		x = r
		y = s
		D = t
		goto d
	}
	bc = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < bc {
		x = r
		y = s
		D = t
		goto d
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(S))) = bd
	if bd != 0 {
		x = r
		y = s
		D = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, S)
	a = m.M
	x = r
	y = s
	D = t
d:
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if T == 0 {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < be {
		goto h
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = bf
	if bf != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, T)
	a = m.M
h:
	bg = m.G1
	Fn6524(m, bg+11996, D, bg+2958)
	a = m.M
	if e != 0 {
		goto G
	}
	k = x
	l = y
	n = 0
e:
	if l == 0 {
		goto i
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < bi {
		goto i
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bj
	if bj != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
i:
	if k == 0 {
		h = n
		goto b
	}
	bk = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < bk {
		h = n
		goto b
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = bl
	if bl != 0 {
		h = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = n
	goto b
H:
	if o == 0 {
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < at {
		goto a
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = au
	if au != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	goto a
j:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ab
	bw = m.G5
	if d != bw {
		goto E
	}
	aq = m.G5
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1073741823 < ar {
		h = aq
		goto b
	}
	as = m.G5
	*(*int32)(unsafe.Add(a, uint32(as))) = ar + 1
	h = as
	goto b
r:
	if l2 != 1 {
		goto D
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ap + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = G
	d = G
	goto j
s:
	aa = 0
	br = m.G1
	bs = Fn6625(m, l3, l1+l2<<2, b+56, aa, b+52, l2, Y, br+12035, aa)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if bs < aa {
		goto H
	}
	if l2 != 0 {
		d = o
		goto j
	}
	if o != 0 {
		d = o
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	F = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F + 12035
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = F + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = F + 124857
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, F+124398, b+32)
	a = m.M
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < ao {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = ao + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	goto s
t:
	if 1073741823 < am {
		k = U
		l = V
		n = W
		goto e
	}
	bh = am + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bh
	if bh != 0 {
		k = U
		l = V
		n = W
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	k = U
	l = V
	n = W
	goto e
F:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bA = m.G16
	bB = m.G1
	if av == bA {
		goto K
	}
	aw = *(*int32)(unsafe.Add(a, uint32(bB)+uint32(_consts[69])))
	bC = m.G35
	if av != bC {
		goto L
	}
K:
	ax = m.Env.PyDict_Size(m, d)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		z = d
		ae = 1
		af = ax
		goto u
	}
	az = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay + az
	z = d
	ae = az
	af = ax
u:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = z
	if z != 0 {
		i = z
		aG = ae
		aH = af
		goto v
	}
	aF = 0
M:
	x = aF
	y = 0
	D = 806
	goto d
v:
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ag
	f = ag
	g = ag
k:
	bG = Fn6642(m, i, aH, b+76, b+72, b+68, aG)
	a = m.M
	switch bG + 1 {
	case 0:
		P = f
		Q = g
		R = 806
		goto N
	case 1:
		goto O
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if g == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aK
	c = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if f == aK {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	aN = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[70])))
	ah = *(*int32)(unsafe.Add(a, uint32(aN)+uint32(_consts[71])))
	bI = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bH, ah, bI)
	a = m.M
	if A == 0 {
		goto P
	}
	aO = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aO {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aO + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = A
	B = A
R:
	aU = m.Env.PyObject_IsInstance(m, c, B)
	a = m.M
	if aU == -1 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aV {
		goto w
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aW
	if aW != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
w:
	aX = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = aX
	if aU == aX {
		goto S
	}
	aY = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aY {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aY + 1
T:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bN = m.G12
	if bM == bN {
		goto U
	}
	q = c
	j = 0
	K = -2147483648
	L = b + 60
o:
	al = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = j
	w = Fn6515(m, q, L, K, al)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = w
	if j == al {
		goto p
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < a3 {
		goto p
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = a4
	if a4 != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
p:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < a5 {
		goto x
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = a6
	if a6 != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
x:
	if w != 0 {
		goto V
	}
	N = c
	O = 808
q:
	P = N
	Q = u
	R = O
N:
	ba = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ba {
		r = P
		s = Q
		t = R
		goto g
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = bb
	if bb != 0 {
		r = P
		s = Q
		t = R
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	r = P
	s = Q
	t = R
	goto g
y:
	i = p
	aG = aA
	aH = 0
	goto v
L:
	if aw == 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	aA = 0
	p = m.Env.PyObject_VectorcallMethod(m, aw, b+56, int32(-2147483647), aA)
	a = m.M
	if p != 0 {
		goto X
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aB
	aF = aB
	goto M
f:
	z = I
	ae = 0
	af = J
	goto u
W:
	bF = m.Env.PyObject_GetIter(m, d)
	a = m.M
	I = bF
	J = 0
	goto f
X:
	aC = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bD = m.G13
	if aC == bD {
		goto y
	}
	bE = m.G14
	if aC == bE {
		goto y
	}
	ac = m.Env.PyObject_GetIter(m, p)
	a = m.M
	ad = 0
	aD = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aD {
		I = ac
		J = ad
		goto f
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aE
	if aE != 0 {
		I = ac
		J = ad
		goto f
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	I = ac
	J = ad
	goto f
Y:
	N = c
	O = 812
	goto q
S:
	bP = m.Env.PyDict_SetItem(m, e, u, c)
	a = m.M
	if 0 <= bP {
		f = c
		g = u
		goto k
	}
	goto Y
U:
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = v
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aZ {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = aZ + 1
Z:
	a0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = a0 + 1
aa:
	aj = 1
	ak = b + 56
	a1 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a1 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a2
	if a2 != 0 {
		q = C
		j = v
		K = aj
		L = ak
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	q = C
	j = v
	K = aj
	L = ak
	goto o
n:
	N = c
	O = 807
	goto q
O:
	aQ = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aQ {
		goto z
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aR
	if aR != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
z:
	aS = *(*int32)(unsafe.Add(a, uint32(e)))
	if aS <= 1073741823 {
		goto ab
	}
	k = f
	l = g
	n = e
	goto e
P:
	aP = m.Env.PyErr_Occurred(m)
	a = m.M
	if aP == 0 {
		goto A
	}
	bJ = m.G22
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = m.Env.PyErr_GivenExceptionMatches(m, aP, bK)
	a = m.M
	if bL != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	goto n
A:
	ai = Fn6527(m, ah)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	if ai != 0 {
		B = ai
		goto R
	}
	goto n
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto A
ab:
	aT = aS + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aT
	U = f
	V = g
	W = e
	am = aT
	goto t
V:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < a7 {
		goto B
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = a8
	if a8 != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
B:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	a9 = m.G5
	if w == a9 {
		f = a9
		g = u
		goto k
	}
	bO = m.Env.PyDict_SetItem(m, e, u, w)
	a = m.M
	if 0 <= bO {
		f = w
		g = u
		goto k
	}
	N = w
	O = 810
	goto q
G:
	bQ = *(*int32)(unsafe.Add(a, uint32(e)))
	U = x
	V = y
	W = 0
	am = bQ
	goto t
}
func Fn6982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var bP, b, c, bQ, bR, bS, bT, bU, k, au, bV, bW, bX, E, bY, bZ int32
	var av, aw, F, b0, ax, G, H, ad, ay, az, b1, ae, h, l, b2, aA int32
	var b3, af, aB, ag, aC, aD, ah, ai, s, aE, aj, aF, aG, b4, b5, b6 int32
	var t, aH, aI, aJ, aK, aL, d, g, aM, aN, aO, b7, b8, aP, aQ, I int32
	var aR, b9, aS, ak, aT, aU, u, ca, cb, cc, cd, al, aV, aW, ce, cf int32
	var cg, J, aX, am, aY, an, aZ, a0, v, w, a1, a2, f, a3, a4, ch int32
	var ao, n, x, a5, ci, cj, a6, a7, a8, a9, ba, y, z, K, bb, bc int32
	var L, bd, be, i, ck, cl, bf, ap, cm, bg, cn, co, cp, cq, cr, cs int32
	var ct, cu, cv, cw, cx, cy, e, aq, bh, bi, bj, cz, cA, N, cB, cC int32
	var cD, bk, j, cE, cF, bl, cG, cH, bm, bn, bo, bp, bq, O, br, bs int32
	var bt, bu, P, Q, bv, bw, bx, by, bz, cI, bA, bB, cJ, cK, cL, R int32
	var bC, bD, ar, A, B, C, D, S, T, U, V, W, X, Y, Z, aa int32
	var ab, bE, bF, o, p, q, r, bG, bH, bI, bJ, bK, bL, bM, bN, as int32
	var cM, bO, ac, at int32
	_, _, _, _ = bX, cd, cg, cL
	bP = m.G0
	b = bP - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch bQ {
	case 0:
		goto J
	case 1:
		goto K
	default:
		at = 0
	}
r:
	m.G0 = b + 80
	return at
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn6875(m, l0)
	a = m.M
	at = ac
	goto r
a:
	as = 0
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if cM == as {
		ac = as
		goto c
	}
	bO = m.G1
	Fn6976(m)
	a = m.M
	Fn6861(m, bO+35791, 60, bO+2570)
	a = m.M
	ac = as
	goto c
d:
	if p == 0 {
		goto j
	}
	bG = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < bG {
		goto j
	}
	bH = bG + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = bH
	if bH != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
j:
	if q == 0 {
		goto k
	}
	bI = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < bI {
		goto k
	}
	bJ = bI + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = bJ
	if bJ != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	if o == 0 {
		goto l
	}
	bK = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < bK {
		goto l
	}
	bL = bK + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = bL
	if bL != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
l:
	if r == 0 {
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < bM {
		goto a
	}
	bN = bM + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = bN
	if bN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
s:
	bE = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < bE {
		o = X
		p = Y
		q = aa
		r = ab
		goto d
	}
	bF = bE + -1
	*(*int32)(unsafe.Add(a, uint32(Z))) = bF
	if bF != 0 {
		o = X
		p = Y
		q = aa
		r = ab
		goto d
	}
	m.Env.X_Py_Dealloc(m, Z)
	a = m.M
	o = X
	p = Y
	q = aa
	r = ab
	goto d
m:
	if U == 0 {
		o = S
		p = T
		q = V
		r = W
		goto d
	}
	X = S
	Y = T
	Z = U
	aa = V
	ab = W
	goto s
b:
	S = A
	T = 0
	U = B
	V = C
	W = D
	goto m
t:
	ar = 0
	A = ar
	B = bD
	C = ar
	D = ar
	goto b
e:
	bC = 0
	S = bC
	T = d
	U = g
	V = bC
	W = R
	goto m
u:
	by = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < by {
		goto v
	}
	bz = by + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bz
	if bz != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	cI = Fn6975(m)
	a = m.M
	if cI != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bx
	bA = m.G1
	if n != 0 {
		goto M
	}
	bB = 27538
N:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bA + bB
	cJ = m.G9
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = m.Env.PyErr_Format(m, cK, bA+52812, b+48)
	a = m.M
L:
	A = 0
	B = g
	C = n
	D = 0
	goto b
w:
	A = e
	B = g
	C = 0
	D = aq
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aN
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aM
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if Q == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	bv = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < bv {
		goto n
	}
	bw = bv + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = bw
	if bw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	at = P
	goto r
O:
	cz = m.G1
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = m.Env.PyObject_Repr(m, cA)
	a = m.M
	if N == 0 {
		goto w
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cz)+uint32(_consts[72])))
	cC = *(*int32)(unsafe.Add(a, uint32(N)+4))
	cD = m.G27
	if cC == cD {
		j = N
		goto P
	}
	bk = Fn6983(m, N, cB)
	a = m.M
	if bk == 0 {
		goto w
	}
	j = bk
P:
	cE = m.G1
	cF = *(*int32)(unsafe.Add(a, uint32(cE)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = cF
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	bl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	cG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bm = *(*int32)(unsafe.Add(a, uint32(j)+16))
	bn = 25
	bo = 31
	bp = 2
	bq = 7
	O = Fn6980(m, b+68, 3, cG+cH+1, bm<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bm)>>(uint(bp)%32))&bq|(bl<<(uint(bn)%32)>>(uint(bo)%32)+int32(uint32(bl)>>(uint(bp)%32))&bq))
	a = m.M
	if O == 0 {
		A = e
		B = g
		C = j
		D = aq
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < br {
		goto x
	}
	bs = br + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = bs
	if bs != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	bt = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < bt {
		P = O
		goto f
	}
	bu = bt + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = bu
	if bu != 0 {
		P = O
		goto f
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	P = O
	goto f
y:
	bj = 0
	A = bj
	B = bh
	C = bj
	D = bi
	goto b
z:
	aO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b7 = m.G13
	if aO == b7 {
		goto Q
	}
	b8 = m.G14
	if aO != b8 {
		goto R
	}
	aP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aP != 2 {
		u = aP
		goto A
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	I = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aR = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aR {
		aS = aQ
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = aR + 1
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aS = b9
S:
	ak = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(ak)))
	if aT <= 1073741823 {
		an = ak
		aZ = I
		a0 = aT
		goto B
	}
	v = ak
	w = I
C:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a1 {
		y = v
		z = w
		goto g
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a2
	if a2 == 0 {
		a8 = v
		a9 = d
		ba = w
		goto D
	}
	y = v
	z = w
g:
	K = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = z
	if K == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < bb {
		goto o
	}
	bc = bb + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bc
	if bc != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
o:
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	if L == 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bd {
		goto p
	}
	be = bd + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = be
	if be != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
p:
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ck = m.G5
	if i != ck {
		goto T
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bf = m.Env.PyObject_Repr(m, cl)
	a = m.M
	if bf == 0 {
		bD = g
		goto t
	}
	P = bf
	goto f
h:
	aH = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aH {
		goto E
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aI
	if aI != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
E:
	aJ = m.G5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 1073741823 < aK {
		ac = aJ
		goto c
	}
	aL = m.G5
	*(*int32)(unsafe.Add(a, uint32(aL))) = aK + 1
	ac = aL
	goto c
F:
	aF = m.T0[aj].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	if aF != 0 {
		d = aF
		g = s
		aM = aE
		aN = aj
		goto z
	}
	aG = m.Env.PyErr_Occurred(m)
	a = m.M
	if aG == 0 {
		t = s
		goto h
	}
	b4 = m.G25
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	b6 = Fn6887(m, aG, b5)
	a = m.M
	if b6 == 0 {
		bD = s
		goto t
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	t = s
	goto h
q:
	b2 = m.G14
	aA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ae != b2 {
		goto U
	}
	if aA <= l {
		t = h
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	af = *(*int32)(unsafe.Add(a, uint32(b3+l<<2)))
	aB = *(*int32)(unsafe.Add(a, uint32(af)))
	if aB < 1073741824 {
		aD = aB
		ah = af
		goto G
	}
	ai = af
H:
	d = ai
	g = h
	aM = l + 1
	aN = 0
	goto z
K:
	H = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ad
	if l2 == ad {
		bh = H
		bi = ad
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+24))
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if az != 0 {
		s = H
		aE = ay
		aj = az
		goto F
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ae = b1
	h = H
	l = ay
	goto q
J:
	bR = m.G5
	if l2 == bR {
		goto V
	}
	if l2 == 0 {
		goto a
	}
	bS = m.G1
	bT = m.G15
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	m.Env.PyErr_SetString(m, bU, bS+36494)
	a = m.M
	goto a
V:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k == 0 {
		au = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = au + 117058
		bV = m.G41
		bW = *(*int32)(unsafe.Add(a, uint32(bV)))
		bX = m.Env.PyErr_Format(m, bW, au+9011, b)
		a = m.M
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bY = m.G14
	if E == bY {
		goto W
	}
	bZ = m.G13
	if E != bZ {
		goto X
	}
W:
	av = 0
	aw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aw {
		ae = E
		h = k
		l = av
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = aw + 1
	ae = E
	h = k
	l = av
	goto q
X:
	F = m.Env.PyObject_GetIter(m, k)
	a = m.M
	if F == 0 {
		goto a
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(b0)+112))
	if ax != 0 {
		s = F
		aE = -1
		aj = ax
		goto F
	}
	G = 0
	X = G
	Y = G
	Z = F
	aa = G
	ab = G
	goto s
G:
	*(*int32)(unsafe.Add(a, uint32(ah))) = aD + 1
	ai = ah
	goto H
U:
	if aA <= l {
		t = h
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h+l<<2+16)))
	aC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 1073741823 < aC {
		ai = ag
		goto H
	}
	aD = aC
	ah = ag
	goto G
D:
	m.Env.X_Py_Dealloc(m, a9)
	a = m.M
	y = a8
	z = ba
	goto g
R:
	f = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if f != 0 {
		goto Y
	}
	R = 0
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(an))) = a0 + 1
	v = an
	w = aZ
	goto C
Z:
	J = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aX = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aX {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = aX + 1
aa:
	am = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aY = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1073741824 <= aY {
		v = am
		w = J
		goto C
	}
	an = am
	aZ = J
	a0 = aY
	goto B
A:
	if u < 3 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
	ca = m.G1
	cb = m.G9
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	cd = m.Env.PyErr_Format(m, cc, ca+124482, b+16)
	a = m.M
	R = 0
	goto e
Q:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aU == 2 {
		goto Z
	}
	u = aU
	goto A
ab:
	al = 0
	if u < al {
		R = al
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	aV = m.G1
	if u != 0 {
		goto ac
	}
	aW = 27538
ad:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aV + aW
	ce = m.G9
	cf = *(*int32)(unsafe.Add(a, uint32(ce)))
	cg = m.Env.PyErr_Format(m, cf, aV+52812, b+32)
	a = m.M
	R = al
	goto e
ac:
	aW = 124857
	goto ad
Y:
	a3 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < a3 {
		goto I
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = a4
	if a4 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
I:
	ch = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(ch)+112))
	n = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if n == 0 {
		bx = 0
		goto u
	}
	x = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	if x == 0 {
		bx = 1
		goto u
	}
	a5 = 0
	ci = m.T0[ao].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	cj = Fn6974(m, ci)
	a = m.M
	if cj < a5 {
		S = x
		T = a5
		U = g
		V = n
		W = f
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < a6 {
		y = x
		z = n
		goto g
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = a7
	if a7 != 0 {
		y = x
		z = n
		goto g
	}
	a8 = x
	a9 = f
	ba = n
	goto D
T:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+4))
	cm = m.G27
	if ap != cm {
		goto ae
	}
	bg = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < bg {
		e = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bg + 1
	cn = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = cn
i:
	aq = 0
	if e != 0 {
		goto O
	}
	bh = g
	bi = aq
	goto y
ae:
	co = m.G26
	if ap == co {
		cp = m.G26
		cq = *(*int32)(unsafe.Add(a, uint32(cp)+44))
		cr = m.T0[cq].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cr
		goto i
	}
	cs = m.G10
	if ap == cs {
		ct = m.G10
		cu = *(*int32)(unsafe.Add(a, uint32(ct)+44))
		cv = m.T0[cu].(func(*base.Module, int32) int32)(m, i)
		a = m.M
		e = cv
		goto i
	}
	cw = m.G1
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+uint32(_consts[72])))
	cy = m.Env.PyObject_Format(m, i, cx)
	a = m.M
	e = cy
	goto i
M:
	bB = 124857
	goto N
}
func Fn7400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var bf, b, ag, bg, z, ah, N, ai, O, aj, P, bh, bi, Q, ak, R int32
	var al, A, bj, bk, bl, S, bm, bn, am, T, U, an, bo, ao, ap, V int32
	var q, r, bp, bq, br, bs, aq, bt, e, f, bu, W, n, bv, ar, X int32
	var as, Y, at, bw, s, c, d, bx, by, Z, au, av, bz, bA, B, aw int32
	var aa, ax, t, ay, C, az, aA, aB, aC, aD, aE, D, bB, bC, bD, aF int32
	var ab, bE, g, bF, aG, bG, aH, bH, bI, o, aI, aJ, aK, aL, aM, bJ int32
	var aN, bK, ac, aO, aP, ad, aQ, aR, ae, aS, aT, bL, bM, bN, bO, bP int32
	var u, v, E, F, aU, aV, h, i, j, G, aW, aX, H, aY, aZ, a0 int32
	var a1, a2, a3, w, a4, af, a5, k, l, a6, a7, p, I, a8, a9, x int32
	var J, bQ, bR, bS, K, ba, bb, L, bc, bd, be, y int32
	var bT int64
	_, _ = bl, bS
	bf = m.G0
	b = bf - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	ag = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	bT = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bT
	if l3 == 0 {
		goto p
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z < 0 {
		goto c
	}
	if z == 0 {
		goto p
	}
	ah = l1 + l2<<2
	switch l2 {
	case 0:
		goto A
	case 1:
		goto q
	case 2:
		goto B
	default:
	}
C:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 16172
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27538
	bj = m.G15
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, A+124398, b)
	a = m.M
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if L == 0 {
		goto i
	}
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bc {
		goto i
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bd
	if bd != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
i:
	be = m.G1
	Fn7328(m, be+16146, 102, be+2057)
	a = m.M
	y = 0
e:
	m.G0 = b + 96
	return y
c:
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K == 0 {
		goto d
	}
	ba = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ba {
		goto d
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bb
	if bb != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = x
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	J = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = J + 16172
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = J + 27538
	bQ = m.G15
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bS = m.Env.PyErr_Format(m, bR, J+124398, b+32)
	a = m.M
	goto c
D:
	x = q + 2
	goto a
E:
	x = q + 3
	goto a
f:
	bt = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bu = *(*int32)(unsafe.Add(a, uint32(f)+92))
	W = bu
F:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n == 0 {
		goto G
	}
	bv = m.G5
	if n != bv {
		goto H
	}
G:
	ar = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if ar != 0 {
		W = ar
		goto F
	}
	X = 0
	s = X
	c = X
	d = X
I:
	bx = *(*int32)(unsafe.Add(a, uint32(e)+4))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+84))
	if by < 0 {
		goto J
	}
	Z = m.G17
	au = *(*int32)(unsafe.Add(a, uint32(Z)))
	if au < 1073741824 {
		aa = Z
		ax = au
		goto r
	}
	t = Z
s:
	ay = *(*int32)(unsafe.Add(a, uint32(f)+92))
	C = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = s
	if C == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < az {
		goto j
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aA
	if aA != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
j:
	if d == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aB {
		goto k
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aC
	if aC != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if c == 0 {
		k = e
		l = t
		goto b
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		k = e
		l = t
		goto b
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		k = e
		l = t
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = e
	l = t
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a6 {
		p = l
		goto l
	}
	a7 = a6 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a7
	if a7 != 0 {
		p = l
		goto l
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	p = l
l:
	I = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if I == 0 {
		y = p
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < a8 {
		y = p
		goto e
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = a9
	if a9 != 0 {
		y = p
		goto e
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	y = p
	goto e
t:
	am = (2 - l2) & 3
	if am == 0 {
		V = l2
		goto K
	}
	T = l2
	U = b + 80 + l2<<2
	an = am
L:
	bo = *(*int32)(unsafe.Add(a, uint32(U)))
	if bo == 0 {
		x = T
		goto a
	}
	ao = T + 1
	ap = an + -1
	if ap != 0 {
		T = ao
		U = U + 4
		an = ap
		goto L
	}
	V = ao
K:
	if uint32(l2+1) < 3 {
		goto f
	}
	q = V
	r = b + 80 + V<<2
M:
	bp = *(*int32)(unsafe.Add(a, uint32(r)))
	if bp == 0 {
		x = q
		goto a
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if bq != 0 {
		goto N
	}
	x = q + 1
	goto a
A:
	S = 0
	bm = m.G1
	bn = Fn7379(m, l3, ah, b+64, S, b+80, l2, z, bm+16172, S)
	a = m.M
	if bn < S {
		goto c
	}
	goto t
p:
	if l2 != 2 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	ak = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = ak + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = al + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = R
	goto f
q:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < aj {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = aj + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	P = 0
	bh = m.G1
	bi = Fn7379(m, l3, ah, b+64, P, b+80, l2, z, bh+16172, P)
	a = m.M
	if bi < P {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto t
B:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < ai {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	goto q
N:
	br = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if br == 0 {
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(r+12)))
	if bs == 0 {
		goto E
	}
	aq = q + 4
	if aq != 2 {
		q = aq
		r = r + 16
		goto M
	}
	goto f
H:
	as = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < as {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = as + 1
S:
	Y = *(*int32)(unsafe.Add(a, uint32(n)+4))
	at = *(*int32)(unsafe.Add(a, uint32(Y)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = at + 1
T:
	bw = m.Env.PyException_GetTraceback(m, n)
	a = m.M
	s = n
	c = bw
	d = Y
	goto I
U:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	bB = m.G15
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = Fn7393(m, f, bC)
	a = m.M
	if bD != 0 {
		goto V
	}
	Fn7394(m, f, d, s, c)
	a = m.M
	aF = 0
	h = 104
	i = aF
	j = aF
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if G == 0 {
		goto m
	}
	aW = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aW {
		goto m
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aX
	if aX != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	H = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if H == 0 {
		goto n
	}
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aY {
		goto n
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aZ
	if aZ != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
n:
	if j == 0 {
		goto o
	}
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
	if i == 0 {
		w = h
		goto h
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < a2 {
		w = h
		goto h
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = a3
	if a3 != 0 {
		w = h
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	w = h
h:
	a4 = m.G1
	Fn7328(m, a4+16146, w, a4+2057)
	a = m.M
	af = 0
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a5 == af {
		p = af
		goto l
	}
	k = a5
	l = af
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(aa))) = ax + 1
	t = aa
	goto s
J:
	av = m.Env.PyObject_IsSubclass(m, e, bt)
	a = m.M
	if av == -1 {
		goto U
	}
	bz = m.G17
	bA = m.G18
	if av != 0 {
		goto W
	}
	B = bz
X:
	aw = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aw {
		t = B
		goto s
	}
	aa = B
	ax = aw
	goto r
W:
	B = bA
	goto X
V:
	ab = m.G1
	Fn7328(m, ab+16146, 104, ab+2057)
	a = m.M
	Fn7401(m, f, b+64, b+92, b+88)
	a = m.M
	bE = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[76])))
	g = Fn7317(m, bE)
	a = m.M
	if g != 0 {
		goto Y
	}
	u = 0
	v = D
u:
	E = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn7394(m, f, d, s, c)
	a = m.M
	F = 106
	if E == 0 {
		h = F
		i = u
		j = v
		goto g
	}
	aU = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aU {
		h = F
		i = u
		j = v
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aV
	if aV != 0 {
		h = F
		i = u
		j = v
		goto g
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	h = F
	i = u
	j = v
	goto g
Y:
	bF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[77])))
	bG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(bG)+72))
	if aH == 0 {
		goto Z
	}
	bH = m.T0[aH].(func(*base.Module, int32, int32) int32)(m, g, aG)
	a = m.M
	o = bH
aa:
	if o != 0 {
		goto ab
	}
	u = 0
	v = g
	goto u
Z:
	bI = m.Env.PyObject_GetAttr(m, g, aG)
	a = m.M
	o = bI
	goto aa
ab:
	aI = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aI {
		goto v
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	if aJ != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
v:
	aK = m.Env.PyObject_IsInstance(m, e, o)
	a = m.M
	if aK == -1 {
		u = o
		v = D
		goto u
	}
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aL {
		goto w
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aM
	if aM != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
w:
	if aK == 0 {
		goto ac
	}
	bJ = m.G17
	aN = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if 1073741823 < aN {
		goto ad
	}
	bK = m.G17
	*(*int32)(unsafe.Add(a, uint32(bK))) = aN + 1
ad:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 1073741823 < aO {
		goto x
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(ac))) = aP
	if aP != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, ac)
	a = m.M
x:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+92))
	aQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < aQ {
		goto y
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(ad))) = aR
	if aR != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, ad)
	a = m.M
y:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 1073741823 < aS {
		goto z
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(ae))) = aT
	if aT != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, ae)
	a = m.M
z:
	Fn7394(m, f, d, s, c)
	a = m.M
	bL = m.G17
	k = e
	l = bL
	goto b
ac:
	bM = m.Env.PyThreadState_Get(m)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bO = *(*int32)(unsafe.Add(a, uint32(b)+92))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Fn7397(m, bM, bN, bO, bP)
	a = m.M
	Fn7394(m, f, d, s, c)
	a = m.M
	w = 108
	goto h
}
func Fn7578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[79])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 182
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7462(m, bm+37191, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 182
	goto d
q:
	Q = Fn7469(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 182
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[79])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7459(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 186
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7559(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7462(m, I+37191, 186, I+1676)
	a = m.M
	Fn7560(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[81])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 188
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12755)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7469(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 188
	goto a
w:
	aY = Fn7469(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 188
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7495(m, B, t, t, t)
	a = m.M
	ae = 188
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 188
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51292)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7579(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[82])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 192
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7462(m, bm+37136, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 192
	goto d
q:
	Q = Fn7469(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 192
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[82])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7459(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 196
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7559(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7462(m, I+37136, 196, I+1676)
	a = m.M
	Fn7560(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[83])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 198
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12755)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7469(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 198
	goto a
w:
	aY = Fn7469(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 198
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7495(m, B, t, t, t)
	a = m.M
	ae = 198
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 198
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51292)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[84])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 207
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7462(m, bm+38024, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 207
	goto d
q:
	Q = Fn7469(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 207
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[84])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7459(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 211
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7559(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7462(m, I+38024, 211, I+1676)
	a = m.M
	Fn7560(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[85])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 213
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12755)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7469(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 213
	goto a
w:
	aY = Fn7469(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 213
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7495(m, B, t, t, t)
	a = m.M
	ae = 213
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 213
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51292)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7581(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 222
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7462(m, bm+37969, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 222
	goto d
q:
	Q = Fn7469(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 222
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[86])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7459(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 226
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7559(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7462(m, I+37969, 226, I+1676)
	a = m.M
	Fn7560(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[87])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 228
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12755)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7469(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 228
	goto a
w:
	aY = Fn7469(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 228
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7495(m, B, t, t, t)
	a = m.M
	ae = 228
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 228
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51292)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[88])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 232
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7462(m, bm+38470, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 232
	goto d
q:
	Q = Fn7469(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 232
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[88])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7459(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 236
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7559(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7462(m, I+38470, 236, I+1676)
	a = m.M
	Fn7560(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[89])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 238
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12755)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7469(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 238
	goto a
w:
	aY = Fn7469(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 238
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7495(m, B, t, t, t)
	a = m.M
	ae = 238
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 238
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51292)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn7583(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, bn, b, af, bo, P, bp, v, ag, ah, bq, br, bs, ai, Q, w int32
	var aj, ak, al, am, an, x, bt, R, o, bu, ao, S, ap, T, aq, bv int32
	var U, f, g, ar, as, bw, V, bx, y, at, au, by, bz, bA, W, i int32
	var bB, bC, C, D, av, aw, ax, ay, z, az, aA, r, s, aB, aC, aD int32
	var aE, aF, E, aG, aH, aI, aJ, aK, aL, F, aM, aN, j, G, aO, aP int32
	var X, aQ, bD, H, p, k, bE, aR, bF, bG, bH, bI, bJ, Y, aS, aT int32
	var Z, bK, aU, aa, aV, bL, bM, ab, I, bN, ac, bO, A, aW, aX, bP int32
	var bQ, bR, aY, e, bS, aZ, bT, a0, ad, bU, bV, a1, bW, bX, bY, bZ int32
	var a2, B, a3, a4, t, ae, a5, a6, c, d, a7, J, a8, a9, ba, bb int32
	var bc, bd, l, n, K, be, bf, h, u, L, bg, bh, N, bi, bj, bk int32
	var bl, bm, q int32
	O = 0
	bn = m.G0
	b = bn - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = O
	af = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[78])))
	P = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[90])))
	bp = *(*int32)(unsafe.Add(a, uint32(P)+12))
	v = m.Env.X_PyDict_GetItem_KnownHash(m, bo, P, bp)
	a = m.M
	if v == O {
		goto z
	}
	ag = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ag {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = ag + 1
A:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
	w = v
B:
	aj = m.Env.PyObject_IsInstance(m, l1, w)
	a = m.M
	if aj != -1 {
		goto C
	}
	l = 0
	n = 242
e:
	K = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if K == 0 {
		h = l
		u = n
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < be {
		h = l
		u = n
		goto d
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = bf
	if bf != 0 {
		h = l
		u = n
		goto d
	}
	m.Env.X_Py_Dealloc(m, K)
	a = m.M
	h = l
	u = n
d:
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if L == 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < bg {
		goto g
	}
	bh = bg + -1
	*(*int32)(unsafe.Add(a, uint32(L))) = bh
	if bh != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, L)
	a = m.M
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if N == 0 {
		goto h
	}
	bi = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < bi {
		goto h
	}
	bj = bi + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = bj
	if bj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
h:
	if h == 0 {
		goto i
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < bk {
		goto i
	}
	bl = bk + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = bl
	if bl != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
i:
	bm = m.G1
	Fn7462(m, bm+38413, u, bm+1676)
	a = m.M
	q = 0
b:
	m.G0 = b + 32
	return q
z:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto q
	}
	bq = m.G22
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ah, br)
	a = m.M
	if bs != 0 {
		goto D
	}
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ai
	h = ai
	u = 242
	goto d
q:
	Q = Fn7469(m, P)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = Q
	if Q != 0 {
		w = Q
		goto B
	}
	h = 0
	u = 242
	goto d
D:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
C:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ak {
		goto r
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = al
	if al != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
r:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = am
	if aj == am {
		goto E
	}
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < an {
		q = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = an + 1
	q = l1
	goto b
E:
	x = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	bt = *(*int32)(unsafe.Add(a, uint32(x)+92))
	R = bt
F:
	o = *(*int32)(unsafe.Add(a, uint32(R)))
	if o == 0 {
		goto G
	}
	bu = m.G5
	if o != bu {
		goto H
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if ao != 0 {
		R = ao
		goto F
	}
	S = 0
	U = S
	f = S
	g = S
I:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ar
	as = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[78])))
	V = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[90])))
	bx = *(*int32)(unsafe.Add(a, uint32(V)+12))
	y = m.Env.X_PyDict_GetItem_KnownHash(m, bw, V, bx)
	a = m.M
	if y == ar {
		goto J
	}
	at = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < at {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = at + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	i = y
L:
	bB = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bC = m.G12
	if bB == bC {
		goto M
	}
	z = i
	az = b + 16
	aA = -2147483647
	r = 0
N:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn7459(m, z, az, aA)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	if r == 0 {
		goto j
	}
	aB = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < aB {
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aC
	if aC != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aD {
		goto s
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aE
	if aE != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
s:
	if s == 0 {
		goto O
	}
	aF = *(*int32)(unsafe.Add(a, uint32(x)+92))
	E = *(*int32)(unsafe.Add(a, uint32(aF)))
	*(*int32)(unsafe.Add(a, uint32(aF))) = U
	if E == 0 {
		goto k
	}
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto k
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
k:
	if f == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aI {
		goto l
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aJ
	if aJ != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	if g == 0 {
		q = s
		goto b
	}
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		q = s
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		q = s
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	q = s
	goto b
H:
	ap = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ap {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = ap + 1
P:
	T = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < aq {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(T))) = aq + 1
Q:
	bv = m.Env.PyException_GetTraceback(m, o)
	a = m.M
	U = o
	f = T
	g = bv
	goto I
c:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if G == j {
		goto m
	}
	aO = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aO {
		goto m
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aP
	if aP != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
m:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = X
	aQ = *(*int32)(unsafe.Add(a, uint32(x)+88))
	bD = m.G9
	H = 246
	if aQ == X {
		c = j
		d = H
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	k = *(*int32)(unsafe.Add(a, uint32(bD)))
	if p == k {
		goto n
	}
	bE = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aR = *(*int32)(unsafe.Add(a, uint32(bE)+84))
	if aR&67108864 == 0 {
		goto R
	}
	bF = Fn7559(m, p, k)
	a = m.M
	ab = bF
t:
	if ab == 0 {
		c = j
		d = H
		goto a
	}
n:
	I = m.G1
	Fn7462(m, I+38413, 246, I+1676)
	a = m.M
	Fn7560(m, x, b+28, b+20, b+24)
	a = m.M
	bN = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[78])))
	ac = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[80])))
	bO = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	A = m.Env.X_PyDict_GetItem_KnownHash(m, bN, ac, bO)
	a = m.M
	if A == 0 {
		goto S
	}
	aW = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aW {
		e = A
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = aW + 1
	e = A
u:
	bS = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[91])))
	bT = *(*int32)(unsafe.Add(a, uint32(e)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(bT)+64))
	if a0 == 0 {
		goto T
	}
	ad = 248
	bU = m.G1
	bV = m.Env.Py_EnterRecursiveCall(m, bU+12755)
	a = m.M
	if bV == 0 {
		goto U
	}
	c = e
	d = ad
a:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+92))
	J = *(*int32)(unsafe.Add(a, uint32(a7)))
	*(*int32)(unsafe.Add(a, uint32(a7))) = U
	if J == 0 {
		goto o
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < a8 {
		goto o
	}
	a9 = a8 + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a9
	if a9 != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
o:
	if f == 0 {
		goto p
	}
	ba = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ba {
		goto p
	}
	bb = ba + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = bb
	if bb != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
p:
	if g == 0 {
		l = c
		n = d
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < bc {
		l = c
		n = d
		goto e
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	if bd != 0 {
		l = c
		n = d
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	l = c
	n = d
	goto e
J:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto V
	}
	by = m.G22
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_GivenExceptionMatches(m, au, bz)
	a = m.M
	if bA == 0 {
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
V:
	W = Fn7469(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = W
	if W == 0 {
		goto c
	}
	i = W
	goto L
M:
	C = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int32)(unsafe.Add(a, uint32(i)+8))
	av = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < av {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = av + 1
W:
	aw = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aw {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = aw + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = D
	ax = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ax {
		goto v
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ay
	if ay != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
v:
	z = D
	az = b + 12
	aA = 2
	r = C
	goto N
O:
	F = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if F == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aM {
		goto c
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aN
	if aN != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	goto c
R:
	bG = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+84))
	if -1 < bH {
		goto f
	}
	if -1 < aR {
		goto f
	}
	bI = *(*int32)(unsafe.Add(a, uint32(p)+84))
	if bI&1073741824 == 0 {
		goto f
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if bJ&64 == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(p)+172))
	if Y == 0 {
		goto Y
	}
	aS = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aS < 1 {
		c = j
		d = H
		goto a
	}
	aT = aS
	Z = Y + 16
Z:
	bK = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bK == k {
		goto n
	}
	aU = aT + -1
	if aU == 0 {
		c = j
		d = H
		goto a
	}
	aT = aU
	Z = Z + 4
	goto Z
f:
	bM = m.Env.PyErr_GivenExceptionMatches(m, p, k)
	a = m.M
	ab = bM
	goto t
Y:
	aa = p
aa:
	if aa == 0 {
		goto ab
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aa)+128))
	if aV != k {
		aa = aV
		goto aa
	}
	goto n
ab:
	bL = m.G24
	ab = base.B2i32(k == bL)
	goto t
S:
	aX = m.Env.PyErr_Occurred(m)
	a = m.M
	if aX == 0 {
		goto w
	}
	bP = m.G22
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)))
	bR = m.Env.PyErr_GivenExceptionMatches(m, aX, bQ)
	a = m.M
	if bR != 0 {
		goto ac
	}
	c = j
	d = 248
	goto a
w:
	aY = Fn7469(m, ac)
	a = m.M
	if aY != 0 {
		e = aY
		goto u
	}
	c = j
	d = 248
	goto a
ac:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto w
x:
	a3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < a3 {
		goto y
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = a4
	if a4 != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
y:
	t = 0
	Fn7495(m, B, t, t, t)
	a = m.M
	ae = 248
	a5 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a5 {
		c = t
		d = ae
		goto a
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a6
	if a6 != 0 {
		c = t
		d = ae
		goto a
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
	c = t
	d = ae
	goto a
T:
	a2 = m.Env.PyObject_Call(m, e, aZ, int32(0))
	a = m.M
	if a2 != 0 {
		B = a2
		goto x
	}
	c = e
	d = 248
	goto a
U:
	a1 = m.T0[a0].(func(*base.Module, int32, int32, int32) int32)(m, e, aZ, 0)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if a1 != 0 {
		B = a1
		goto x
	}
	bW = m.Env.PyErr_Occurred(m)
	a = m.M
	if bW != 0 {
		c = e
		d = ad
		goto a
	}
	bX = m.G1
	bY = m.G20
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	m.Env.PyErr_SetString(m, bZ, bX+51292)
	a = m.M
	c = e
	d = ad
	goto a
}
func Fn8022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a1, b, z, p, P, A, Q, B, R, C, S, D, T, E, U int32
	var a2, a3, F, V, G, W, H, X, I, Y, J, Z, q, a4, a5, a6 int32
	var a7, a8, aa, K, ab, L, a9, ac, ad, N, j, k, ba, bb, bc, bd int32
	var ae, be, af, e, f, g, h, c, bf, ag, bg, bh, ah, ai, bi, aj int32
	var bj, ak, bk, bl, al, bm, am, bn, an, bo, bp, ao, bq, ap, br, aq int32
	var bs, bt, ar, r, d, as, at, au, av, bu, aw, bv, ax, bw, bx, ay int32
	var s, az, aA, aB, aC, aD, i, aE, l, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, n, t, by, bz, bA, u, aP, aQ, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, aZ, o int32
	var a0, bB, bC, bD int64
	_, _ = a6, bA
	O = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	z = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[92])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[93])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[94])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == O {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aZ = m.G1
	Fn7895(m, aZ+93724, 39, aZ+2740)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+124398, b+32)
	a = m.M
	goto c
z:
	n = k + 2
	goto b
A:
	n = k + 3
	goto b
f:
	be = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ag == 0 {
		goto B
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, h)
	a = m.M
	ah = bg
C:
	ai = 0
	if ai <= ah {
		goto D
	}
	i = 40
a:
	aE = m.G1
	Fn7895(m, aE+93724, i, aE+2740)
	a = m.M
	l = ai
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		o = l
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		o = l
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto e
u:
	aa = (1 - l2) & 3
	if aa == 0 {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ab = aa
	L = l2
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		n = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		K = K + 4
		ab = ad
		L = ac
		goto F
	}
	N = ac
E:
	if uint32(l2+-2) < 3 {
		goto f
	}
	j = b + 96 + N<<2
	k = N
G:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if ba == 0 {
		n = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bb != 0 {
		goto H
	}
	n = k + 1
	goto b
w:
	a7 = m.G1
	a8 = Fn8023(m, l3, P, b+64, b+96, l2, p, a7+93776)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto u
n:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	a2 = m.G1
	a3 = Fn8023(m, l3, P, b+64, b+96, l2, p, a2+93776)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto u
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto r
H:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bc == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bd == 0 {
		goto A
	}
	ae = k + 4
	if ae != 5 {
		j = j + 16
		k = ae
		goto G
	}
	goto f
B:
	bh = m.Env.PyObject_SetAttr(m, c, af, h)
	a = m.M
	ah = bh
	goto C
D:
	bi = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if ak == 0 {
		goto S
	}
	bk = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, g)
	a = m.M
	al = bk
T:
	if 0 <= al {
		goto U
	}
	i = 41
	goto a
S:
	bl = m.Env.PyObject_SetAttr(m, c, aj, g)
	a = m.M
	al = bl
	goto T
U:
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if an == 0 {
		goto V
	}
	bo = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, f)
	a = m.M
	ao = bo
W:
	if 0 <= ao {
		goto X
	}
	i = 42
	goto a
V:
	bp = m.Env.PyObject_SetAttr(m, c, am, f)
	a = m.M
	ao = bp
	goto W
X:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[98])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aq == 0 {
		goto Y
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, e)
	a = m.M
	ar = bs
Z:
	if 0 <= ar {
		goto aa
	}
	i = 43
	goto a
Y:
	bt = m.Env.PyObject_SetAttr(m, c, ap, e)
	a = m.M
	ar = bt
	goto Z
aa:
	r = 45
	d = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if d == 0 {
		i = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[99])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ax == 0 {
		goto af
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, d)
	a = m.M
	ay = bw
ag:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay < 0 {
		goto ah
	}
	if 1073741823 < s {
		goto v
	}
	az = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto s
af:
	bx = m.Env.PyObject_SetAttr(m, c, aw, d)
	a = m.M
	ay = bx
	goto ag
ah:
	if 1073741823 < s {
		i = r
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto a
}
func Fn8494(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var P, a3, b, a4, E, F, Q, G, a5, a6, j, v, a7, a8, a9, w int32
	var R, c, ba, S, bb, T, bc, x, bd, be, bf, U, V, bg, g, y int32
	var W, bh, H, bi, q, X, Y, bj, bk, bl, Z, l, aa, ab, ac, ad int32
	var bm, ae, bn, af, bo, bp, I, bq, ag, br, bs, ah, bt, ai, bu, bv int32
	var n, bw, aj, ak, al, am, bx, J, by, r, an, ao, bz, bA, bB, bC int32
	var bD, ap, f, bE, aq, bF, ar, bG, bH, d, z, as, bI, at, bJ, au int32
	var bK, bL, o, bM, bN, K, L, av, aw, ax, ay, s, az, p, aA, aB int32
	var A, aC, aD, aE, aF, aG, aH, bO, bP, aI, bQ, aJ, bR, e, bS, aK int32
	var bT, aL, bU, bV, aM, aN, aO, aP, aQ, t, aR, bW, aS, aT, bX, aU int32
	var bY, aV, aW, bZ, aX, b0, B, k, i, aY, b1, C, N, O, aZ, h int32
	var D, a0, a1, a2, u int32
	var b2 int64
	_, _ = a9, bf
	P = 0
	a3 = m.G0
	b = a3 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = P
	a4 = m.G1
	b2 = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[100])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b2
	if l3 == P {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if E < 0 {
		goto b
	}
	if E == 0 {
		goto j
	}
	switch l2 {
	case 0:
		goto k
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 74959
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 124857
	bd = m.G15
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, x+124398, b)
	a = m.M
b:
	a2 = m.G1
	Fn8298(m, a2+74863, 1609, a2+2515)
	a = m.M
	u = 0
d:
	m.G0 = b + 64
	return u
l:
	y = 1615
	if g == 0 {
		t = y
		goto e
	}
	W = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[102])))
	H = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[103])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if q == 0 {
		goto A
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < X {
		l = q
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = X + 1
	l = q
m:
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aa {
		goto n
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ab
	if ab != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
o:
	if g == l {
		goto B
	}
	bm = m.G1
	ae = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[101])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	af = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if af == 0 {
		goto C
	}
	bo = m.T0[af].(func(*base.Module, int32, int32) int32)(m, c, ae)
	a = m.M
	I = bo
D:
	if I != 0 {
		h = I
		goto c
	}
	t = 1616
e:
	aR = m.G1
	Fn8298(m, aR+74863, t, aR+2515)
	a = m.M
	h = 0
c:
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D == 0 {
		u = h
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < a0 {
		u = h
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = a1
	if a1 != 0 {
		u = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	u = h
	goto d
E:
	bg = m.Env.PyObject_GetAttr(m, c, S)
	a = m.M
	g = bg
	goto l
F:
	if j == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = V
	if V != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto b
g:
	ba = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[101])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if T == 0 {
		goto E
	}
	bc = m.T0[T].(func(*base.Module, int32, int32) int32)(m, c, S)
	a = m.M
	g = bc
	goto l
j:
	if l2 != 1 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w
	c = w
	goto g
k:
	G = 0
	a5 = m.G1
	a6 = Fn8423(m, l3, l1+l2<<2, b+56, G, b+52, l2, E, a5+74959, G)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if a6 < G {
		goto F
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
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 74959
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 124857
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, v+124398, b+32)
	a = m.M
	goto b
y:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Q {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Q + 1
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	goto k
p:
	if 1073741823 < N {
		h = C
		goto c
	}
	aZ = N + -1
	*(*int32)(unsafe.Add(a, uint32(O))) = aZ
	if aZ != 0 {
		h = C
		goto c
	}
	m.Env.X_Py_Dealloc(m, O)
	a = m.M
	h = C
	goto c
a:
	aY = m.G1
	Fn8298(m, aY+74863, k, aY+2515)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	C = 0
	N = b1
	O = i
	goto p
f:
	k = 1620
	i = B
	goto a
q:
	m.Env.X_Py_Dealloc(m, aX)
	a = m.M
	b0 = m.G5
	B = b0
	goto f
I:
	aU = *(*int32)(unsafe.Add(a, uint32(d)))
	bY = m.G5
	aV = 1620
	if 1073741823 < aU {
		k = aV
		i = bY
		goto a
	}
	aW = aU + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	bZ = m.G5
	if aW != 0 {
		k = aV
		i = bZ
		goto a
	}
	aX = d
	goto q
J:
	bW = m.G5
	aS = 1620
	if 1073741823 < z {
		k = aS
		i = bW
		goto a
	}
	aT = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aT
	bX = m.G5
	if aT == 0 {
		aX = f
		goto q
	}
	k = aS
	i = bX
	goto a
r:
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aP {
		t = y
		goto e
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	if aQ != 0 {
		t = y
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	t = y
	goto e
A:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto K
	}
	bj = m.G22
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, Y, bk)
	a = m.M
	if bl == 0 {
		goto r
	}
	m.Env.PyErr_Clear(m)
	a = m.M
K:
	Z = Fn8301(m, H)
	a = m.M
	if Z == 0 {
		goto r
	}
	l = Z
	goto m
B:
	bq = m.G5
	ag = *(*int32)(unsafe.Add(a, uint32(bq)))
	if 1073741823 < ag {
		goto L
	}
	br = m.G5
	*(*int32)(unsafe.Add(a, uint32(br))) = ag + 1
L:
	bs = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[104])))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if ai == 0 {
		goto M
	}
	bu = m.T0[ai].(func(*base.Module, int32, int32) int32)(m, c, ah)
	a = m.M
	n = bu
N:
	bw = m.G5
	if n != 0 {
		goto O
	}
	k = 1619
	i = bw
	goto a
C:
	bp = m.Env.PyObject_GetAttr(m, c, ae)
	a = m.M
	I = bp
	goto D
M:
	bv = m.Env.PyObject_GetAttr(m, c, ah)
	a = m.M
	n = bv
	goto N
O:
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aj {
		goto s
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if ak != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	al = m.G5
	if n == al {
		e = al
		goto h
	}
	am = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[102])))
	J = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[105])))
	by = *(*int32)(unsafe.Add(a, uint32(J)+12))
	r = m.Env.X_PyDict_GetItem_KnownHash(m, bx, J, by)
	a = m.M
	if r == 0 {
		goto P
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < an {
		f = r
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = an + 1
	f = r
t:
	bE = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[106])))
	bF = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bF)+72))
	if ar == 0 {
		goto Q
	}
	bG = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, f, aq)
	a = m.M
	d = bG
R:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto J
	}
	if 1073741823 < z {
		goto u
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
u:
	bI = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[104])))
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	au = *(*int32)(unsafe.Add(a, uint32(bJ)+72))
	if au == 0 {
		goto S
	}
	bK = m.T0[au].(func(*base.Module, int32, int32) int32)(m, c, at)
	a = m.M
	o = bK
T:
	if o == 0 {
		goto I
	}
	bM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bN = m.G12
	if bM == bN {
		goto U
	}
	s = d
	az = b + 60
	p = 0
	aA = -2147483647
V:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = p
	aB = 0
	A = Fn8283(m, s, az, aA, aB)
	a = m.M
	if p == aB {
		goto i
	}
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto i
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
i:
	aE = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
w:
	bO = m.G5
	if A == 0 {
		B = bO
		goto f
	}
	bP = m.G5
	aI = *(*int32)(unsafe.Add(a, uint32(bP)))
	if 1073741823 < aI {
		e = A
		goto h
	}
	bQ = m.G5
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = aJ
	if aJ != 0 {
		e = A
		goto h
	}
	bR = m.G5
	m.Env.X_Py_Dealloc(m, bR)
	a = m.M
	e = A
h:
	bS = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(bS)+uint32(_consts[101])))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(bT)+76))
	if aL == 0 {
		goto W
	}
	bU = m.T0[aL].(func(*base.Module, int32, int32, int32) int32)(m, c, aK, e)
	a = m.M
	aM = bU
X:
	if 0 <= aM {
		goto Y
	}
	k = 1622
	i = e
	goto a
P:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto Z
	}
	bz = m.G22
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.G5
	bC = m.Env.PyErr_GivenExceptionMatches(m, ao, bA)
	a = m.M
	if bC == 0 {
		B = bB
		goto f
	}
	m.Env.PyErr_Clear(m)
	a = m.M
Z:
	bD = m.G5
	ap = Fn8301(m, J)
	a = m.M
	if ap == 0 {
		B = bD
		goto f
	}
	f = ap
	goto t
Q:
	bH = m.Env.PyObject_GetAttr(m, f, aq)
	a = m.M
	d = bH
	goto R
S:
	bL = m.Env.PyObject_GetAttr(m, c, at)
	a = m.M
	o = bL
	goto T
U:
	K = *(*int32)(unsafe.Add(a, uint32(d)+8))
	L = *(*int32)(unsafe.Add(a, uint32(d)+12))
	av = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < av {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = av + 1
aa:
	aw = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < aw {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aw + 1
ab:
	ax = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ax {
		goto x
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ay
	if ay != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
x:
	s = K
	az = b + 56
	p = L
	aA = 2
	goto V
W:
	bV = m.Env.PyObject_SetAttr(m, c, aK, e)
	a = m.M
	aM = bV
	goto X
Y:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		h = e
		goto c
	}
	aO = aN + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	C = e
	N = aO
	O = e
	goto p
}
func Fn9865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a4, b, V, t, W, E, X, F, Y, G, Z, a5, a6, H, aa int32
	var I, ab, J, ac, u, a7, a8, a9, ba, bb, ad, ae, K, L, bc, N int32
	var O, l, n, bd, be, bf, bg, af, d, ag, p, h, bh, bi, q, r int32
	var ah, ai, P, Q, aj, ak, v, f, i, w, c, al, am, an, ao, ap int32
	var bj, aq, bk, ar, bl, bm, e, as, at, bn, bo, g, au, R, av, aw int32
	var ax, ay, bp, j, az, bq, br, x, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, bs, y, S, aP, aQ, T, k, aR, aS int32
	var o, aT, aU, aV, aW, s, z, bt, bu, bv, A, aX, aY, B, aZ, a0 int32
	var C, a1, a2, a3, D int32
	var bw, bx int64
	_, _ = a9, bv
	U = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == U {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	a3 = m.G1
	Fn9626(m, a3+106213, 2587, a3+2429)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+124398, b+32)
	a = m.M
	goto c
C:
	s = n + 2
	goto a
D:
	s = n + 3
	goto a
E:
	s = l2 + L
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G12
	if bh == bi {
		goto G
	}
	v = b + 68
	f = 0
	i = d
	w = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = Fn9612(m, i, v, w)
	a = m.M
	if f == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if c == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
I:
	bj = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[109])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ar == 0 {
		goto J
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	e = bl
K:
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
L:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto m
	}
	R = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aw = R
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto m
	}
	aw = av
M:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[112])))
	if j == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
O:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[113])))
	x = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483647), j)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if x == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto P
	}
	k = c
g:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		o = k
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		o = k
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = k
n:
	if p == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		D = o
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		D = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = o
	goto j
x:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto Q
	}
	K = b + 80 + l2<<2
	L = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc == 0 {
		goto E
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
		goto e
	}
	l = b + 80 + O<<2
	n = O
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if bd == 0 {
		s = n
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if be != 0 {
		goto T
	}
	s = n + 1
	goto a
z:
	ba = m.G1
	bb = Fn9730(m, l3, W, b+64, b+80, l2, t, ba+107059)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
p:
	if l2 != 3 {
		goto B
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
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	a5 = m.G1
	a6 = Fn9730(m, l3, W, b+64, b+80, l2, t, a5+107059)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto x
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bg == 0 {
		goto D
	}
	af = n + 4
	if af != 3 {
		l = l + 16
		n = af
		goto S
	}
	goto e
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
ab:
	P = 2
	Q = b + 64
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = Q
	f = r
	i = q
	w = P
	goto k
H:
	aQ = m.G1
	Fn9626(m, aQ+106213, 2590, aQ+2429)
	a = m.M
	T = 0
	if h == T {
		o = T
		goto n
	}
	k = T
	goto g
J:
	bm = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	e = bm
	goto K
y:
	if 1073741823 < S {
		k = y
		goto g
	}
	aP = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		k = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = y
	goto g
f:
	aO = m.G1
	Fn9626(m, aO+106213, 2591, aO+2429)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 0
	S = bs
	goto y
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
P:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	y = c
	S = aJ
	goto y
}
func Fn9870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var U, a4, b, V, t, W, E, X, F, Y, G, Z, a5, a6, H, aa int32
	var I, ab, J, ac, u, a7, a8, a9, ba, bb, ad, ae, K, L, bc, N int32
	var O, l, n, bd, be, bf, bg, af, d, ag, p, h, bh, bi, q, r int32
	var ah, ai, P, Q, aj, ak, v, f, i, w, c, al, am, an, ao, ap int32
	var bj, aq, bk, ar, bl, bm, e, as, at, bn, bo, g, au, R, av, aw int32
	var ax, ay, bp, j, az, bq, br, x, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, bs, y, S, aP, aQ, T, k, aR, aS int32
	var o, aT, aU, aV, aW, s, z, bt, bu, bv, A, aX, aY, B, aZ, a0 int32
	var C, a1, a2, a3, D int32
	var bw, bx int64
	_, _ = a9, bv
	U = 0
	a4 = m.G0
	b = a4 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	V = m.G1
	bw = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[107])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bw
	bx = *(*int64)(unsafe.Add(a, uint32(V)+uint32(_consts[108])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bx
	if l3 == U {
		goto p
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto p
	}
	W = l1 + l2<<2
	switch l2 {
	case 0:
		goto z
	case 1:
		goto q
	case 2:
		goto r
	case 3:
		goto A
	default:
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27538
	a7 = m.G15
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, u+124398, b)
	a = m.M
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if B == 0 {
		goto h
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aZ {
		goto h
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a0
	if a0 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if C == 0 {
		goto i
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a1 {
		goto i
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a2
	if a2 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
i:
	a3 = m.G1
	Fn9626(m, a3+106385, 2686, a3+2429)
	a = m.M
	D = 0
j:
	m.G0 = b + 96
	return D
c:
	A = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if A == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aX {
		goto d
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aY
	if aY != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 107059
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27538
	bt = m.G15
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, z+124398, b+32)
	a = m.M
	goto c
C:
	s = n + 2
	goto a
D:
	s = n + 3
	goto a
E:
	s = l2 + L
	goto a
e:
	d = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ag + 1
F:
	p = *(*int32)(unsafe.Add(a, uint32(b)+84))
	h = *(*int32)(unsafe.Add(a, uint32(b)+80))
	bh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G12
	if bh == bi {
		goto G
	}
	v = b + 68
	f = 0
	i = d
	w = -2147483647
k:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = f
	c = Fn9612(m, i, v, w)
	a = m.M
	if f == 0 {
		goto l
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto l
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
l:
	an = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	if c == 0 {
		goto H
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ap {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ap + 1
I:
	bj = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[109])))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ar == 0 {
		goto J
	}
	bl = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, h, aq)
	a = m.M
	e = bl
K:
	if e == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < as {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = as + 1
L:
	at = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = at
	bn = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[110])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = e
	g = m.Env.PyObject_VectorcallMethod(m, bo, b+64, int32(-2147483647), at)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto m
	}
	R = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		aw = R
		goto M
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto m
	}
	aw = av
M:
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ax
	if ax != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
m:
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = g
	ay = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bp
	j = *(*int32)(unsafe.Add(a, uint32(ay)+uint32(_consts[112])))
	if j == 0 {
		goto N
	}
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < az {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = az + 1
O:
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[113])))
	x = m.Env.PyObject_VectorcallMethod(m, br, b+64, int32(-2147483647), j)
	a = m.M
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aA {
		goto t
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	if aB != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	aC = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aC {
		goto u
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aD
	if aD != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
u:
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto v
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
v:
	if x == 0 {
		goto f
	}
	aG = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aG {
		goto w
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aH
	if aH != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	aI = *(*int32)(unsafe.Add(a, uint32(c)))
	if aI <= 1073741823 {
		goto P
	}
	k = c
g:
	aR = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aR {
		o = k
		goto n
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aS
	if aS != 0 {
		o = k
		goto n
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	o = k
n:
	if p == 0 {
		goto o
	}
	aT = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aT {
		goto o
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aU
	if aU != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	aV = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aV {
		D = o
		goto j
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aW
	if aW != 0 {
		D = o
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	D = o
	goto j
x:
	ad = 3
	ae = l2 & ad
	if ae == ad {
		O = l2
		goto Q
	}
	K = b + 80 + l2<<2
	L = 0
R:
	bc = *(*int32)(unsafe.Add(a, uint32(K)))
	if bc == 0 {
		goto E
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
		goto e
	}
	l = b + 80 + O<<2
	n = O
S:
	bd = *(*int32)(unsafe.Add(a, uint32(l)))
	if bd == 0 {
		s = n
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if be != 0 {
		goto T
	}
	s = n + 1
	goto a
z:
	ba = m.G1
	bb = Fn9730(m, l3, W, b+64, b+80, l2, t, ba+107059)
	a = m.M
	if bb < 0 {
		goto c
	}
	goto x
p:
	if l2 != 3 {
		goto B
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
	goto e
q:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Z {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Z + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = G
	a5 = m.G1
	a6 = Fn9730(m, l3, W, b+64, b+80, l2, t, a5+107059)
	a = m.M
	if a6 < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto x
r:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < Y {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = Y + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = F
	goto q
A:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < X {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = X + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = E
	goto r
T:
	bf = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if bf == 0 {
		goto C
	}
	bg = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if bg == 0 {
		goto D
	}
	af = n + 4
	if af != 3 {
		l = l + 16
		n = af
		goto S
	}
	goto e
G:
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ah {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = ah + 1
aa:
	ai = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ai {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ai + 1
ab:
	P = 2
	Q = b + 64
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		v = Q
		f = r
		i = q
		w = P
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	v = Q
	f = r
	i = q
	w = P
	goto k
H:
	aQ = m.G1
	Fn9626(m, aQ+106385, 2689, aQ+2429)
	a = m.M
	T = 0
	if h == T {
		o = T
		goto n
	}
	k = T
	goto g
J:
	bm = m.Env.PyObject_GetAttr(m, h, aq)
	a = m.M
	e = bm
	goto K
y:
	if 1073741823 < S {
		k = y
		goto g
	}
	aP = S + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aP
	if aP != 0 {
		k = y
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = y
	goto g
f:
	aO = m.G1
	Fn9626(m, aO+106385, 2690, aO+2429)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	y = 0
	S = bs
	goto y
b:
	aM = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aM {
		goto f
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aN
	if aN != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
N:
	aK = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aK {
		goto b
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	if aL != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
P:
	aJ = aI + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aJ
	y = c
	S = aJ
	goto y
}
func Fn10380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, a1, b, z, p, P, A, Q, B, R, C, S, D, T, E, U int32
	var a2, a3, F, V, G, W, H, X, I, Y, J, Z, q, a4, a5, a6 int32
	var a7, a8, aa, K, ab, L, a9, ac, ad, N, j, k, ba, bb, bc, bd int32
	var ae, be, af, e, f, g, h, c, bf, ag, bg, bh, ah, ai, bi, aj int32
	var bj, ak, bk, bl, al, bm, am, bn, an, bo, bp, ao, bq, ap, br, aq int32
	var bs, bt, ar, r, d, as, at, au, av, bu, aw, bv, ax, bw, bx, ay int32
	var s, az, aA, aB, aC, aD, i, aE, l, aF, aG, aH, aI, aJ, aK, aL int32
	var aM, aN, aO, n, t, by, bz, bA, u, aP, aQ, v, aR, aS, w, aT int32
	var aU, x, aV, aW, y, aX, aY, aZ, o int32
	var a0, bB, bC, bD int64
	_, _ = a6, bA
	O = 0
	a1 = m.G0
	b = a1 - 128
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = O
	a0 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a0
	z = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[114])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[115])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[116])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	if l3 == O {
		goto n
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto c
	}
	if p == 0 {
		goto n
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	case 4:
		goto r
	case 5:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 5
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27538
	a4 = m.G15
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, q+124398, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if v == 0 {
		goto g
	}
	aR = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aR {
		goto g
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aS
	if aS != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
g:
	w = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if w == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
h:
	x = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if x == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
i:
	y = *(*int32)(unsafe.Add(a, uint32(b)+112))
	if y == 0 {
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aX {
		goto j
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aY
	if aY != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
j:
	aZ = m.G1
	Fn10248(m, aZ+93753, 33, aZ+2765)
	a = m.M
	o = 0
e:
	m.G0 = b + 128
	return o
c:
	u = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if u == 0 {
		goto d
	}
	aP = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aP {
		goto d
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aQ
	if aQ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 5
	t = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 93776
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 4654
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27538
	by = m.G15
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, t+124398, b+32)
	a = m.M
	goto c
z:
	n = k + 2
	goto b
A:
	n = k + 3
	goto b
f:
	be = m.G1
	af = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[117])))
	e = *(*int32)(unsafe.Add(a, uint32(b)+112))
	f = *(*int32)(unsafe.Add(a, uint32(b)+108))
	g = *(*int32)(unsafe.Add(a, uint32(b)+104))
	h = *(*int32)(unsafe.Add(a, uint32(b)+100))
	c = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(bf)+76))
	if ag == 0 {
		goto B
	}
	bg = m.T0[ag].(func(*base.Module, int32, int32, int32) int32)(m, c, af, h)
	a = m.M
	ah = bg
C:
	ai = 0
	if ai <= ah {
		goto D
	}
	i = 34
a:
	aE = m.G1
	Fn10248(m, aE+93753, i, aE+2765)
	a = m.M
	l = ai
s:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto t
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if h == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
k:
	if g == 0 {
		goto l
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aJ {
		goto l
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aK
	if aK != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
l:
	if f == 0 {
		goto m
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto m
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aM
	if aM != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
m:
	if e == 0 {
		o = l
		goto e
	}
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aN {
		o = l
		goto e
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aO
	if aO != 0 {
		o = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	o = l
	goto e
u:
	aa = (1 - l2) & 3
	if aa == 0 {
		N = l2
		goto E
	}
	K = b + 96 + l2<<2
	ab = aa
	L = l2
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if a9 == 0 {
		n = L
		goto b
	}
	ac = L + 1
	ad = ab + -1
	if ad != 0 {
		K = K + 4
		ab = ad
		L = ac
		goto F
	}
	N = ac
E:
	if uint32(l2+-2) < 3 {
		goto f
	}
	j = b + 96 + N<<2
	k = N
G:
	ba = *(*int32)(unsafe.Add(a, uint32(j)))
	if ba == 0 {
		n = k
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if bb != 0 {
		goto H
	}
	n = k + 1
	goto b
w:
	a7 = m.G1
	a8 = Fn10381(m, l3, P, b+64, b+96, l2, p, a7+93776)
	a = m.M
	if a8 < 0 {
		goto c
	}
	goto u
n:
	if l2 != 5 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < V {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = V + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < X {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = X + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < Y {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = Y + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < Z {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = Z + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = J
	goto f
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < U {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = U + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	a2 = m.G1
	a3 = Fn10381(m, l3, P, b+64, b+96, l2, p, a2+93776)
	a = m.M
	if a3 < 0 {
		goto c
	}
	if 4 < uint32(l2) {
		goto f
	}
	goto u
p:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < T {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = T + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto o
q:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < S {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = S + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto p
r:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < R {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto q
x:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < Q {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = A
	goto r
H:
	bc = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if bc == 0 {
		goto z
	}
	bd = *(*int32)(unsafe.Add(a, uint32(j+12)))
	if bd == 0 {
		goto A
	}
	ae = k + 4
	if ae != 5 {
		j = j + 16
		k = ae
		goto G
	}
	goto f
B:
	bh = m.Env.PyObject_SetAttr(m, c, af, h)
	a = m.M
	ah = bh
	goto C
D:
	bi = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[118])))
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+76))
	if ak == 0 {
		goto S
	}
	bk = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, c, aj, g)
	a = m.M
	al = bk
T:
	if 0 <= al {
		goto U
	}
	i = 35
	goto a
S:
	bl = m.Env.PyObject_SetAttr(m, c, aj, g)
	a = m.M
	al = bl
	goto T
U:
	bm = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[119])))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+4))
	an = *(*int32)(unsafe.Add(a, uint32(bn)+76))
	if an == 0 {
		goto V
	}
	bo = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, c, am, f)
	a = m.M
	ao = bo
W:
	if 0 <= ao {
		goto X
	}
	i = 36
	goto a
V:
	bp = m.Env.PyObject_SetAttr(m, c, am, f)
	a = m.M
	ao = bp
	goto W
X:
	bq = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[120])))
	br = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(br)+76))
	if aq == 0 {
		goto Y
	}
	bs = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, c, ap, e)
	a = m.M
	ar = bs
Z:
	if 0 <= ar {
		goto aa
	}
	i = 37
	goto a
Y:
	bt = m.Env.PyObject_SetAttr(m, c, ap, e)
	a = m.M
	ar = bt
	goto Z
aa:
	r = 39
	d = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if d == 0 {
		i = r
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < as {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = as + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h
	at = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < at {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = at + 1
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = g
	au = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < au {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = au + 1
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = av + 1
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = e
	bu = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[121])))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(bv)+76))
	if ax == 0 {
		goto af
	}
	bw = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, c, aw, d)
	a = m.M
	ay = bw
ag:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if ay < 0 {
		goto ah
	}
	if 1073741823 < s {
		goto v
	}
	az = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
v:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		l = aA
		goto s
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	l = aC
	goto s
af:
	bx = m.Env.PyObject_SetAttr(m, c, aw, d)
	a = m.M
	ay = bx
	goto ag
ah:
	if 1073741823 < s {
		i = r
		goto a
	}
	aD = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aD
	if aD != 0 {
		i = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	i = r
	goto a
}
