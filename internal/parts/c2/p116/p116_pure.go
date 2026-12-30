//go:build !arm64 && !amd64

package p116

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p115"
	"unsafe"
)

func Fn991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn874(m, aW+70839, 329, aW+1234)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+122245, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 335
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G22
	if c == bk {
		goto r
	}
	bl = m.G21
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G22
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 336
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+71123)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 6849
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn874(m, aE+70839, g, aE+1234)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 67691
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn874(m, aW+67508, 499, aW+1234)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 67691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+122245, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 505
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G22
	if c == bk {
		goto r
	}
	bl = m.G21
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G22
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 506
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+67691)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 6849
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn874(m, aE+67508, g, aE+1234)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1009(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aY, b, z, aZ, A, B, O, C, P, D, Q, E, R, a0, a1, S int32
	var a2, T, a3, U, n, V, a4, W, a5, X, o, a6, F, a7, G, p int32
	var Y, Z, q, aa, H, I, J, ab, K, ac, a8, ad, a9, ae, L, ba int32
	var af, bb, ag, i, bc, ah, ai, bd, be, bf, f, j, bg, aj, k, e int32
	var bh, ak, bi, bj, c, r, bk, bl, bm, bn, al, am, an, ao, bo, ap int32
	var bp, aq, bq, br, d, ar, as, bs, bt, s, at, N, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, g, aE, h, aF, aG, aH, aI, aJ, aK, t int32
	var aL, aM, aN, u, bu, bv, bw, v, aO, aP, w, aQ, aR, x, aS, aT int32
	var y, aU, aV, aW, l int32
	var aX, bx, by int64
	_, _, _ = bc, bf, bw
	aY = m.G0
	b = aY - 112
	m.G0 = b
	aX = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aX
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aX
	z = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bx = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = by
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	case 4:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 11134
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	ah = i + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ah
	if l2 < 2 {
		goto C
	}
	ai = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, i+122245, b)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if w == 0 {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aQ {
		goto f
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aR
	if aR != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
f:
	x = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if x == 0 {
		goto g
	}
	aS = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aS {
		goto g
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aT
	if aT != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
g:
	y = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if y == 0 {
		goto h
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aU {
		goto h
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aV
	if aV != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
h:
	aW = m.G1
	Fn874(m, aW+10969, 607, aW+1234)
	a = m.M
	l = 0
d:
	m.G0 = b + 112
	return l
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+96))
	if v == 0 {
		goto c
	}
	aO = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aO {
		goto c
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aP
	if aP != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = aN
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 11134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, u+122245, b+32)
	a = m.M
	goto e
b:
	bg = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[3])))
	k = *(*int32)(unsafe.Add(a, uint32(b)+100))
	e = *(*int32)(unsafe.Add(a, uint32(b)+96))
	bh = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	if ak == 0 {
		goto E
	}
	bi = m.T0[ak].(func(*base.Module, int32, int32) int32)(m, e, aj)
	a = m.M
	c = bi
F:
	r = 613
	if c == 0 {
		g = r
		goto a
	}
	bk = m.G22
	if c == bk {
		goto r
	}
	bl = m.G21
	if c == bl {
		goto r
	}
	bm = m.G5
	if c != bm {
		goto G
	}
r:
	bn = m.G22
	am = base.B2i32(c == bn)
H:
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto s
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ao
	if ao != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
s:
	if am == 0 {
		goto i
	}
	bo = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[3])))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aq = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if aq == 0 {
		goto I
	}
	bq = m.T0[aq].(func(*base.Module, int32, int32) int32)(m, e, ap)
	a = m.M
	d = bq
J:
	ar = 614
	if d == 0 {
		g = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < as {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = as + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = k
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	s = m.Env.PyObject_VectorcallMethod(m, bt, b+64, int32(-2147483644), int32(0))
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < at {
		goto j
	}
	N = at + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = N
	if N != 0 {
		av = N
		goto L
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < au {
		goto j
	}
	av = au
L:
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
j:
	if s == 0 {
		g = ar
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto i
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
i:
	az = m.G5
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	if 1073741823 < aA {
		h = az
		goto t
	}
	aB = m.G5
	*(*int32)(unsafe.Add(a, uint32(aB))) = aA + 1
	h = aB
t:
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto u
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
u:
	if k == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aH {
		goto k
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aI
	if aI != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aJ {
		goto v
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aK
	if aK != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
v:
	t = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if t == 0 {
		l = h
		goto d
	}
	aL = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aL {
		l = h
		goto d
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aM
	if aM != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	l = h
	goto d
l:
	G = 0
	switch l2 + -2 {
	case 0:
		H = G
		I = G
		goto w
	case 1:
		Z = G
		goto x
	case 2:
		goto M
	default:
		goto z
	}
m:
	a0 = m.G1
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, A, a0+11134)
	a = m.M
	if a1 < 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if S != 0 {
		n = S
		goto N
	}
	a2 = m.G5
	T = *(*int32)(unsafe.Add(a, uint32(a2)))
	if 1073741823 < T {
		goto O
	}
	a3 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a3))) = T + 1
O:
	U = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = U
	n = U
N:
	V = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if V != 0 {
		o = V
		goto P
	}
	a4 = m.G5
	W = *(*int32)(unsafe.Add(a, uint32(a4)))
	if 1073741823 < W {
		goto Q
	}
	a5 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a5))) = W + 1
Q:
	X = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = X
	o = X
P:
	if 1 < uint32(l2) {
		f = n
		j = o
		goto b
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(b+96+l2<<2)))
	if a6 == 0 {
		aN = l2
		goto q
	}
	F = l2 + 1
	if F == 2 {
		f = n
		j = o
		goto b
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b+96+F<<2)))
	if a7 == 0 {
		aN = F
		goto q
	}
	f = n
	j = o
	goto b
n:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < R {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = R + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = E
	goto m
o:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < Q {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = Q + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = D
	goto n
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < P {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = P + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = C
	goto o
y:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	O = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < O {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = O + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = B
	goto p
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ab {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
V:
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ac {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ac + 1
W:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = K
	if H != 0 {
		L = H
		goto X
	}
	a8 = m.G5
	ad = *(*int32)(unsafe.Add(a, uint32(a8)))
	if 1073741823 < ad {
		goto Y
	}
	a9 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a9))) = ad + 1
Y:
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
X:
	if I != 0 {
		f = L
		j = I
		goto b
	}
	ba = m.G5
	af = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < af {
		goto Z
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = af + 1
Z:
	ag = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = ag
	f = L
	j = ag
	goto b
x:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aa {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = aa + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = q
	H = q
	I = Z
	goto w
M:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < Y {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = Y + 1
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = p
	Z = p
	goto x
A:
	ah = i + 6849
	goto B
C:
	ai = 2
	goto D
E:
	bj = m.Env.PyObject_GetAttr(m, e, aj)
	a = m.M
	c = bj
	goto F
a:
	aE = m.G1
	Fn874(m, aE+10969, g, aE+1234)
	a = m.M
	h = 0
	goto t
ac:
	aC = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aC {
		g = r
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	if aD != 0 {
		g = r
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = r
	goto a
G:
	al = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if al < 0 {
		goto ac
	}
	am = al
	goto H
I:
	br = m.Env.PyObject_GetAttr(m, e, ap)
	a = m.M
	d = br
	goto J
}
func Fn1144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, a0, b, R, S, A, B, T, C, U, D, V, a1, a2, W, a3 int32
	var X, a4, Y, E, Z, n, aa, F, a5, o, a6, a7, a8, p, ab, ac int32
	var q, ad, ae, r, af, G, H, I, ag, a9, ah, ba, ai, J, s, aj int32
	var t, u, ak, bb, bc, K, bd, h, al, f, be, am, an, ao, bf, bg int32
	var bh, v, ap, aq, w, ar, as, at, au, bi, bj, bk, av, d, bl, bm int32
	var L, N, aw, ax, ay, az, g, i, aA, aB, aC, c, aD, aE, aF, aG int32
	var O, aH, P, bn, e, aI, bo, bp, aJ, aK, aL, aM, aN, aO, aP, Q int32
	var aQ, aR, aS, aT, j, x, aU, aV, y, aW, aX, z, aY, aZ, k int32
	var bq, br int64
	_, _, _ = a8, be, bh
	l = 0
	a0 = m.G0
	b = a0 - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bq = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == l {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto e
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 13066
	be = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	am = f + 6388
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = am
	if l2 < 1 {
		goto B
	}
	an = 3
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	if l2 < 1 {
		goto D
	}
	ao = f + 27185
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ao
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, f+122245, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto f
	}
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ap {
		goto f
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aq
	if aq != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		goto g
	}
	ar = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < ar {
		goto g
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = as
	if as != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	at = m.G1
	Fn1097(m, at+13042, 66, at+4038)
	a = m.M
	k = 0
c:
	m.G0 = b + 96
	return k
p:
	x = *(*int32)(unsafe.Add(a, uint32(b)+64))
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
	y = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if y == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aW {
		goto i
	}
	aX = aW + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aX
	if aX != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if z == 0 {
		k = j
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aY {
		k = j
		goto c
	}
	aZ = aY + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aZ
	if aZ != 0 {
		k = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	k = j
	goto c
a:
	aT = m.G1
	Fn1097(m, aT+13042, 84, aT+4038)
	a = m.M
	j = 0
	goto p
j:
	bl = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bm = m.G27
	if bl == bm {
		goto F
	}
	g = 0
	i = d
	aA = b + 84
	aB = -2147483648
G:
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = g
	c = Fn1092(m, i, aA, aB)
	a = m.M
	if g == aC {
		goto k
	}
	aD = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aD {
		goto k
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aE
	if aE != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
k:
	aF = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aF {
		goto q
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aG
	if aG != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
q:
	if c == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		P = O
		goto H
	}
	aH = O + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	P = aH
H:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bb
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	bn = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[11])))
	if e == 0 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aI {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aI + 1
J:
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[12])))
	aJ = m.Env.PyObject_VectorcallMethod(m, bp, b+80, int32(-2147483645), e)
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
	if aJ == 0 {
		goto a
	}
	j = aJ
	goto p
K:
	au = m.Env.PyErr_Occurred(m)
	a = m.M
	if au == 0 {
		goto L
	}
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, au, bj)
	a = m.M
	if bk == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	av = Fn1099(m, K)
	a = m.M
	if av == 0 {
		goto a
	}
	d = av
	goto j
d:
	ak = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bc = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	K = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[10])))
	bd = *(*int32)(unsafe.Add(a, uint32(K)+12))
	h = m.Env.X_PyDict_GetItem_KnownHash(m, bc, K, bd)
	a = m.M
	if h == 0 {
		goto K
	}
	al = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < al {
		d = h
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = al + 1
	d = h
	goto j
l:
	switch l2 + -1 {
	case 0:
		G = 0
		H = l
		goto u
	case 1:
		ae = l
		goto v
	case 2:
		goto M
	default:
		goto y
	}
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto b
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	a1 = m.G1
	a2 = Fn1145(m, l3, l1+l2<<2, b+80, b+64, l2, A, a1+13066)
	a = m.M
	if a2 < 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if W != 0 {
		E = W
		goto N
	}
	a3 = m.G5
	X = *(*int32)(unsafe.Add(a, uint32(a3)))
	if 1073741823 < X {
		goto O
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(a4))) = X + 1
O:
	Y = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = Y
	E = Y
N:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if Z != 0 {
		F = Z
		goto P
	}
	n = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aa {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = aa + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = n
	F = n
P:
	if l2 != 0 {
		t = E
		u = F
		goto d
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if a5 != 0 {
		t = E
		u = F
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 13066
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	a6 = m.G10
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_Format(m, a7, o+122245, b+32)
	a = m.M
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	goto m
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
T:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
u:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ag {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ag + 1
U:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = I
	if G != 0 {
		J = G
		goto V
	}
	a9 = m.G5
	ah = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 1073741823 < ah {
		goto W
	}
	ba = m.G5
	*(*int32)(unsafe.Add(a, uint32(ba))) = ah + 1
W:
	ai = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ai
	J = ai
V:
	if H != 0 {
		t = J
		u = H
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aj {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = aj + 1
X:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = s
	t = J
	u = s
	goto d
v:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < af {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = af + 1
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	G = r
	H = ae
	goto u
M:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ad {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = ad + 1
Z:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = q
	ae = q
	goto v
z:
	am = f + 6849
	goto A
B:
	an = 1
	goto C
D:
	ao = f + 122704
	goto E
F:
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aw = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < aw {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = aw + 1
aa:
	ax = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ax {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ax + 1
ab:
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = az
	if az != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
w:
	g = N
	i = L
	aA = b + 80
	aB = 1
	goto G
I:
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		aR = Q
		goto ac
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aQ = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aQ {
		goto a
	}
	aR = aQ
ac:
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aS
	if aS != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aD, b, O, aE, p, P, v, Q, w, R, x, aF, aG, y, S, z int32
	var T, q, aH, aI, aJ, A, aK, aL, U, B, C, V, aM, W, X, D int32
	var g, h, aN, aO, aP, aQ, Y, c, e, i, aR, Z, aS, aT, aU, E int32
	var aV, aW, aX, aa, ab, ac, aY, ad, aZ, r, F, a0, ae, af, a1, ag int32
	var ah, j, ai, G, H, I, a2, a3, J, aj, a4, K, a5, a6, a7, ak int32
	var al, am, a8, a9, ba, bb, bc, bd, an, be, ao, bf, bg, L, bh, bi int32
	var bj, bk, bl, ap, bm, bn, bo, bp, aq, bq, br, bs, bt, bu, bv, bw int32
	var ar, as, N, bx, by, f, at, d, au, av, aw, ax, k, s, bz, bA int32
	var bB, t, ay, az, u, aA, aB, aC, l int32
	var bC int64
	var bD, bE, n, o float64
	_, _ = aJ, bB
	aD = m.G0
	b = aD - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	O = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aE
	bC = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bC
	if l3 == 0 {
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if p < 0 {
		goto e
	}
	if p == 0 {
		goto l
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto q
	case 1:
		goto m
	case 2:
		goto r
	default:
	}
s:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 62438
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 27185
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, q+122245, b)
	a = m.M
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if u == 0 {
		goto j
	}
	aA = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aA {
		goto j
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	if aB != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	aC = m.G1
	Fn2452(m, aC+62429, 39, aC+2445)
	a = m.M
	l = 0
g:
	m.G0 = b + 80
	return l
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < ay {
		goto f
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	if az != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 62438
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 27185
	bz = m.G10
	bA = *(*int32)(unsafe.Add(a, uint32(bz)))
	bB = m.Env.PyErr_Format(m, bA, s+122245, b+32)
	a = m.M
	goto e
t:
	k = g + 2
	goto d
u:
	k = g + 3
	goto d
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+76))
	e = *(*int32)(unsafe.Add(a, uint32(b)+72))
	i = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aR = m.G25
	if i != aR {
		goto v
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aS = m.G25
	if Z != aS {
		goto w
	}
	bD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	bE = *(*float64)(unsafe.Add(a, uint32(e)+8))
	aT = m.G22
	if base.F64_eq(bE, bD) != 0 {
		goto c
	}
	d = aT
a:
	au = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < au {
		goto n
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	if av != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if c == 0 {
		l = d
		goto g
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aw {
		l = d
		goto g
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ax
	if ax != 0 {
		l = d
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	l = d
	goto g
o:
	U = (2 - l2) & 3
	if U == 0 {
		D = l2
		goto x
	}
	B = l2
	C = b + 72 + l2<<2
	V = U
y:
	aM = *(*int32)(unsafe.Add(a, uint32(C)))
	if aM == 0 {
		k = B
		goto d
	}
	W = B + 1
	X = V + -1
	if X != 0 {
		B = W
		C = C + 4
		V = X
		goto y
	}
	D = W
x:
	if uint32(l2+1) < 3 {
		goto h
	}
	g = D
	h = b + 72 + D<<2
z:
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	if aN == 0 {
		k = g
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aO != 0 {
		goto A
	}
	k = g + 1
	goto d
q:
	A = 0
	aK = m.G1
	aL = Fn2566(m, l3, P, b+56, A, b+72, l2, p, aK+62438, A)
	a = m.M
	if aL < A {
		goto e
	}
	goto o
l:
	if l2 != 2 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < S {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = S + 1
B:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = z
	goto h
m:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < R {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = w
	x = 0
	aF = m.G1
	aG = Fn2566(m, l3, P, b+56, x, b+72, l2, p, aF+62438, x)
	a = m.M
	if aG < x {
		goto e
	}
	if 1 < uint32(l2) {
		goto h
	}
	goto o
r:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
E:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = v
	goto m
A:
	aP = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if aP == 0 {
		goto t
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if aQ == 0 {
		goto u
	}
	Y = g + 4
	if Y != 2 {
		g = Y
		h = h + 16
		goto z
	}
	goto h
i:
	at = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < at {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = at + 1
	d = f
	goto a
p:
	by = m.G21
	f = by
	goto i
k:
	bx = m.G22
	if N != 0 {
		f = bx
		goto i
	}
	goto p
b:
	ar = m.Env.PyObject_RichCompare(m, e, c, int32(3))
	a = m.M
	if ar != 0 {
		d = ar
		goto a
	}
	as = m.G1
	Fn2452(m, as+62429, 41, as+2445)
	a = m.M
	d = 0
	goto a
c:
	bw = m.G21
	d = bw
	goto a
v:
	aY = m.G24
	if i != aY {
		goto F
	}
	if e == c {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aZ = m.G24
	if ad != aZ {
		goto G
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r != F {
		goto H
	}
	j = int32(uint32(r) >> 3)
I:
	if j == 0 {
		goto p
	}
	if j == 1 {
		goto J
	}
	ai = j<<2 + 8
	G = j
	H = e + ai
	I = c + ai
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(H)))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)))
	J = a2 - a3
	if uint32(G) < 2 {
		N = J
		goto k
	}
	aj = -4
	if J == 0 {
		G = G + -1
		H = H + aj
		I = I + aj
		goto K
	}
	N = J
	goto k
w:
	aU = m.G24
	if Z != aU {
		goto b
	}
	n = *(*float64)(unsafe.Add(a, uint32(e)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 15 < uint32(E) {
		goto L
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aW = m.G22
	if base.F64_eq(n, base.F64_convert_i32_s(aV*(1-E&3))) != 0 {
		goto c
	}
	d = aW
	goto a
L:
	aX = m.G22
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(n)<<1) {
		d = aX
		goto a
	}
	aa = E & 3
	if base.F64_ge(n, float64(0)) == 0 {
		goto M
	}
	ab = m.G22
	if 1 < uint32(aa) {
		d = ab
		goto a
	}
	if base.F64_lt(n, float64(1.073741824e+09)) == 0 {
		goto b
	}
	d = ab
	goto a
M:
	ac = m.G22
	if aa == 0 {
		d = ac
		goto a
	}
	if base.F64_gt(n, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	d = ac
	goto a
J:
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = bu - bv
	goto k
F:
	a8 = m.G26
	if i != a8 {
		goto N
	}
	if e == c {
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ba = m.G26
	if a9 != ba {
		goto b
	}
	bb = m.G22
	bc = m.G21
	bd = m.Env.PyUnicode_Equal(m, e, c)
	a = m.M
	if bd != 0 {
		goto O
	}
	an = bb
P:
	d = an
	goto a
G:
	a4 = m.G25
	if ad != a4 {
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 15 < uint32(K) {
		goto Q
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	a6 = m.G22
	if base.F64_eq(o, base.F64_convert_i32_s(a5*(1-K&3))) != 0 {
		goto c
	}
	d = a6
	goto a
H:
	a0 = m.G22
	ae = 3
	af = r & ae
	if af != F&ae {
		f = a0
		goto i
	}
	a1 = m.G22
	ag = 3
	ah = int32(uint32(r) >> (uint(ag) % 32))
	if base.B2i32(ah-int32(uint32(F)>>(uint(ag)%32)) != 0)&base.B2i32(af != 1) != 0 {
		f = a1
		goto i
	}
	j = ah
	goto I
Q:
	a7 = m.G22
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(o)<<1) {
		d = a7
		goto a
	}
	ak = K & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto R
	}
	al = m.G22
	if 1 < uint32(ak) {
		d = al
		goto a
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		d = al
		goto a
	}
	goto b
R:
	am = m.G22
	if ak == 0 {
		d = am
		goto a
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) == 0 {
		goto b
	}
	d = am
	goto a
N:
	be = m.G30
	if i != be {
		goto S
	}
	if e == c {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bf = m.G30
	if ao != bf {
		goto T
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	L = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bh = m.G22
	if L != bg {
		d = bh
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bk = m.G22
	if bj != bi {
		d = bk
		goto a
	}
	if L == 1 {
		goto c
	}
	bl = m.G22
	ap = 16
	bm = m.Env.Memcmp(m, e+ap, c+ap, L)
	a = m.M
	if bm != 0 {
		d = bl
		goto a
	}
	goto c
O:
	an = bc
	goto P
S:
	bp = m.G31
	if i != bp {
		goto b
	}
	if e == c {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G31
	if aq != bq {
		goto U
	}
	br = Fn2585(m, e, c)
	a = m.M
	d = br
	goto a
T:
	bn = m.G31
	if ao != bn {
		goto b
	}
	bo = Fn2584(m, e, c)
	a = m.M
	d = bo
	goto a
U:
	bs = m.G30
	if aq != bs {
		goto b
	}
	bt = Fn2586(m, e, c)
	a = m.M
	d = bt
	goto a
}
func Fn2991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, P, aW, A, B, Q, C, aX, aY, R, aZ, S, a0, T, D int32
	var a1, s, a2, a3, a4, t, U, V, E, W, a5, X, a6, Y, F, i int32
	var G, Z, aa, a7, j, ab, a8, a9, c, ac, ad, ae, af, ba, ag, bb int32
	var ah, bc, u, bd, be, bf, v, ai, aj, ak, bg, g, w, al, am, bh int32
	var H, bi, o, an, ao, bj, bk, bl, ap, d, bm, aq, bn, ar, bo, bp int32
	var e, I, as, bq, br, J, K, at, au, av, aw, p, ax, n, ay, az int32
	var f, aA, aB, aC, aD, bs, aE, bt, aF, bu, bv, q, x, aG, aH, aI int32
	var L, aJ, N, O, aK, aL, aM, aN, aO, k, l, aP, aQ, h, y, aR int32
	var aS, z, aT, aU, r int32
	var bw int64
	_, _ = a4, bf
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 41478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122704
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ak = m.G1
	Fn2709(m, ak+41465, 1140, ak+4148)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		r = h
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = h
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto e
c:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		h = l
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
a:
	aO = m.G1
	Fn2709(m, aO+41465, 1145, aO+4148)
	a = m.M
	k = g
	l = 0
	goto c
z:
	if 1073741823 < x {
		goto a
	}
	aN = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	if 1073741823 < O {
		goto o
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	aL = m.G1
	Fn2709(m, aL+41465, aJ, aL+4148)
	a = m.M
	aM = 0
	if L != 0 {
		k = L
		l = aM
		goto c
	}
	h = aM
	goto b
A:
	L = 0
	aJ = 1144
	N = i
	O = aa
	goto n
f:
	aI = m.G1
	Fn2709(m, aI+41465, 1144, aI+4148)
	a = m.M
	h = 0
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto B
	}
	if 1073741823 < w {
		goto q
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	am = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[21])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
r:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[22])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ar == 0 {
		goto D
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	e = bo
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto F
	}
	L = g
	aJ = 1145
	N = d
	O = I
	goto n
G:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = bg
	goto p
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		aa = G
		goto H
	}
	Z = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = Z
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[17])))
	if j == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
I:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[18])))
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[19])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto G
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = bc
	goto p
l:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a5 = m.G22
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < X {
		goto K
	}
	a6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a6))) = X + 1
K:
	Y = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	F = Y
	goto j
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	C = 0
	aX = m.G1
	aY = Fn2835(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+41478, C)
	a = m.M
	if aY < C {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	aZ = m.G22
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < S {
		goto M
	}
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + 1
M:
	T = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	D = T
L:
	if l2 != 0 {
		F = D
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 != 0 {
		F = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 41478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122704
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+122245, b+32)
	a = m.M
	goto g
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto m
B:
	if 1073741823 < w {
		goto f
	}
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto O
	}
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ao, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ap = Fn2728(m, H)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto r
D:
	bp = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	e = bp
	goto E
F:
	if 1073741823 < I {
		goto u
	}
	as = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G27
	if bq == br {
		goto P
	}
	p = e
	ax = b + 60
	n = 0
	ay = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	az = 0
	f = Fn2720(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto a
	}
	bs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[23])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aF == 0 {
		goto R
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	q = bu
S:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto z
	}
	if 1073741823 < x {
		k = g
		l = q
		goto c
	}
	aG = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		k = g
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	l = q
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = J
	ax = b + 56
	n = K
	ay = 2
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	q = bv
	goto S
}
func Fn2992(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, x, y, K, z, aV, aW, aX, aY, L, aZ, a0, a1 int32
	var o, a2, a3, a4, p, N, O, A, P, a5, Q, a6, a7, a8, R, a9 int32
	var S, B, ba, T, bb, q, bc, bd, be, r, U, V, W, bf, c, X int32
	var Y, C, bg, Z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s int32
	var aa, ab, bs, bt, g, D, ac, ad, ae, af, bu, E, bv, i, ag, ah int32
	var bw, bx, by, ai, f, F, bz, bA, j, bB, bC, G, H, aj, ak, al int32
	var am, k, an, ao, bD, ap, l, t, aq, ar, as, at, au, av, n, aw int32
	var ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, d, e, h, u int32
	var aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, w, aR, aS int32
	var bE int64
	_, _ = a4, be
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 41478
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+122245, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn2709(m, W+41465, 1147, W+4148)
	a = m.M
c:
	m.G0 = b + 96
	return 0
n:
	X = 1151
	Y = 0
	if c != 0 {
		goto A
	}
	d = 0
	e = Y
	h = X
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aM = m.G1
	Fn2709(m, aM+41465, h, aM+4148)
	a = m.M
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
B:
	bf = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	c = bf
	goto n
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	B = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == R {
		goto B
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	c = bb
	goto n
l:
	if l2 != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	a5 = m.G22
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto D
	}
	a6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
D:
	a7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aV = m.G1
	aW = Fn2835(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aV+41478, z)
	a = m.M
	if aW < z {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aX != 0 {
		goto E
	}
	aY = m.G22
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < L {
		goto F
	}
	aZ = m.G22
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L + 1
F:
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
E:
	if l2 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 41478
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+122245, b+32)
	a = m.M
	goto e
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G26
	if C != bg {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[26])))
	g = Fn2919(m, b+92, bt)
	a = m.M
	if g != 0 {
		goto K
	}
	d = 0
	e = Y
	h = X
	goto a
p:
	d = g
	e = 0
	h = 1152
	goto a
q:
	d = aG
	e = 0
	h = aH
	goto a
r:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aG = aD
	aH = aF
	goto q
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az < 1073741824 {
		goto M
	}
	aA = m.G1
	Fn2709(m, aA+41465, 1151, aA+4148)
	a = m.M
	goto d
H:
	bh = m.G24
	if C != bh {
		goto N
	}
	bi = m.G24
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = bk
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s == 0 {
		goto L
	}
	goto J
N:
	bl = m.G25
	if C == bl {
		bm = m.G25
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = bo
		goto s
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	s = br
	goto s
K:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bu, E, bv)
	a = m.M
	if i == ae {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	f = i
u:
	F = 1152
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[28])))
	j = m.Env.PyUnicode_Concat(m, g, bA)
	a = m.M
	if j == 0 {
		d = g
		e = f
		h = F
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G27
	if bB == bC {
		goto P
	}
	k = f
	an = b + 68
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ap = 0
	l = Fn2720(m, k, an, ao, ap)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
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
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if l == 0 {
		aG = g
		aH = F
		goto q
	}
	n = 0
	Fn2757(m, l, n, n, n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = g
		e = n
		h = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = 1152
	if ax == 0 {
		aD = g
		aE = l
		aF = ay
		goto r
	}
	d = g
	e = n
	h = ay
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ah, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn2728(m, E)
	a = m.M
	if ai == 0 {
		goto p
	}
	f = ai
	goto u
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	k = H
	an = b + 64
	ao = 2
	goto Q
M:
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1151
	I = 0
	if aB != 0 {
		d = I
		e = I
		h = aC
		goto a
	}
	aD = I
	aE = c
	aF = aC
	goto r
}
func Fn2993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aV, b, P, aW, A, B, Q, C, aX, aY, R, aZ, S, a0, T, D int32
	var a1, s, a2, a3, a4, t, U, V, E, W, a5, X, a6, Y, F, i int32
	var G, Z, aa, a7, j, ab, a8, a9, c, ac, ad, ae, af, ba, ag, bb int32
	var ah, bc, u, bd, be, bf, v, ai, aj, ak, bg, g, w, al, am, bh int32
	var H, bi, o, an, ao, bj, bk, bl, ap, d, bm, aq, bn, ar, bo, bp int32
	var e, I, as, bq, br, J, K, at, au, av, aw, p, ax, n, ay, az int32
	var f, aA, aB, aC, aD, bs, aE, bt, aF, bu, bv, q, x, aG, aH, aI int32
	var L, aJ, N, O, aK, aL, aM, aN, aO, k, l, aP, aQ, h, y, aR int32
	var aS, z, aT, aU, r int32
	var bw int64
	_, _ = a4, bf
	aV = m.G0
	b = aV - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	P = m.G1
	aW = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bw = *(*int64)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bw
	if l3 == 0 {
		goto l
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A < 0 {
		goto g
	}
	if A == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 44507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 122704
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, u+122245, b)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if v == 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ai {
		goto h
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aj
	if aj != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
h:
	ak = m.G1
	Fn2709(m, ak+44494, 1155, ak+4148)
	a = m.M
	r = 0
e:
	m.G0 = b + 80
	return r
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == 0 {
		goto i
	}
	aR = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aR {
		goto i
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aS
	if aS != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
i:
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if z == 0 {
		r = h
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aT {
		r = h
		goto e
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aU
	if aU != 0 {
		r = h
		goto e
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	r = h
	goto e
c:
	aP = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aP {
		h = l
		goto b
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aQ
	if aQ != 0 {
		h = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	h = l
	goto b
a:
	aO = m.G1
	Fn2709(m, aO+44494, 1160, aO+4148)
	a = m.M
	k = g
	l = 0
	goto c
z:
	if 1073741823 < x {
		goto a
	}
	aN = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aN
	if aN != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto a
n:
	if 1073741823 < O {
		goto o
	}
	aK = O + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	if aK != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
o:
	aL = m.G1
	Fn2709(m, aL+44494, aJ, aL+4148)
	a = m.M
	aM = 0
	if L != 0 {
		k = L
		l = aM
		goto c
	}
	h = aM
	goto b
A:
	L = 0
	aJ = 1159
	N = i
	O = aa
	goto n
f:
	aI = m.G1
	Fn2709(m, aI+44494, 1159, aI+4148)
	a = m.M
	h = 0
	goto b
p:
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == 0 {
		goto B
	}
	if 1073741823 < w {
		goto q
	}
	al = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	am = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[20])))
	H = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[30])))
	bi = *(*int32)(unsafe.Add(a, uint32(H)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bh, H, bi)
	a = m.M
	if o == 0 {
		goto C
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < an {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = an + 1
	d = o
r:
	bm = m.G1
	aq = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[31])))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ar = *(*int32)(unsafe.Add(a, uint32(bn)+72))
	if ar == 0 {
		goto D
	}
	bo = m.T0[ar].(func(*base.Module, int32, int32) int32)(m, d, aq)
	a = m.M
	e = bo
E:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto F
	}
	L = g
	aJ = 1160
	N = d
	O = I
	goto n
G:
	bg = m.Env.PyObject_GetAttr(m, c, ag)
	a = m.M
	g = bg
	goto p
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		aa = G
		goto H
	}
	Z = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = Z
	aa = Z
H:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	a7 = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[17])))
	if j == 0 {
		goto A
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = ab + 1
I:
	a8 = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[18])))
	c = m.Env.PyObject_VectorcallMethod(m, a9, b+56, int32(-2147483647), j)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto s
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ad
	if ad != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
s:
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ae {
		goto t
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = af
	if af != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
t:
	if c == 0 {
		goto f
	}
	ba = m.G1
	ag = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[29])))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(bb)+72))
	if ah == 0 {
		goto G
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32) int32)(m, c, ag)
	a = m.M
	g = bc
	goto p
l:
	if l2 != 1 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = E
	a5 = m.G22
	X = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < X {
		goto K
	}
	a6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a6))) = X + 1
K:
	Y = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	F = Y
	goto j
g:
	t = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if t == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	goto d
m:
	C = 0
	aX = m.G1
	aY = Fn2835(m, l3, l1+l2<<2, b+56, C, b+72, l2, A, aX+44507, C)
	a = m.M
	if aY < C {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if R != 0 {
		D = R
		goto L
	}
	aZ = m.G22
	S = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if 1073741823 < S {
		goto M
	}
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a0))) = S + 1
M:
	T = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = T
	D = T
L:
	if l2 != 0 {
		F = D
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if a1 != 0 {
		F = D
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = s + 44507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = s + 122704
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, s+122245, b+32)
	a = m.M
	goto g
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto m
B:
	if 1073741823 < w {
		goto f
	}
	aH = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aH
	if aH != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto f
C:
	ao = m.Env.PyErr_Occurred(m)
	a = m.M
	if ao == 0 {
		goto O
	}
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ao, bk)
	a = m.M
	if bl == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	ap = Fn2728(m, H)
	a = m.M
	if ap == 0 {
		goto a
	}
	d = ap
	goto r
D:
	bp = m.Env.PyObject_GetAttr(m, d, aq)
	a = m.M
	e = bp
	goto E
F:
	if 1073741823 < I {
		goto u
	}
	as = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = as
	if as != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
u:
	bq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = m.G27
	if bq == br {
		goto P
	}
	p = e
	ax = b + 60
	n = 0
	ay = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = n
	az = 0
	f = Fn2720(m, p, ax, ay, az)
	a = m.M
	if n == az {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aA {
		goto k
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aB
	if aB != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
k:
	aC = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aC {
		goto v
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aD
	if aD != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
v:
	if f == 0 {
		goto a
	}
	bs = m.G1
	aE = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[32])))
	bt = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(bt)+72))
	if aF == 0 {
		goto R
	}
	bu = m.T0[aF].(func(*base.Module, int32, int32) int32)(m, f, aE)
	a = m.M
	q = bu
S:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if q == 0 {
		goto z
	}
	if 1073741823 < x {
		k = g
		l = q
		goto c
	}
	aG = x + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aG
	if aG != 0 {
		k = g
		l = q
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	k = g
	l = q
	goto c
P:
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	K = *(*int32)(unsafe.Add(a, uint32(e)+12))
	at = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < at {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = at + 1
T:
	au = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < au {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = au + 1
U:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < av {
		goto w
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aw
	if aw != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
w:
	p = J
	ax = b + 56
	n = K
	ay = 2
	goto Q
R:
	bv = m.Env.PyObject_GetAttr(m, f, aE)
	a = m.M
	q = bv
	goto S
}
func Fn2994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, J, aU, x, y, K, z, aV, aW, aX, aY, L, aZ, a0, a1 int32
	var o, a2, a3, a4, p, N, O, A, P, a5, Q, a6, a7, a8, R, a9 int32
	var S, B, ba, T, bb, q, bc, bd, be, r, U, V, W, bf, c, X int32
	var Y, C, bg, Z, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, s int32
	var aa, ab, bs, bt, g, D, ac, ad, ae, af, bu, E, bv, i, ag, ah int32
	var bw, bx, by, ai, f, F, bz, bA, j, bB, bC, G, H, aj, ak, al int32
	var am, k, an, ao, bD, ap, l, t, aq, ar, as, at, au, av, n, aw int32
	var ax, ay, az, aA, aB, aC, I, aD, aE, aF, aG, aH, d, e, h, u int32
	var aI, aJ, aK, aL, aM, aN, aO, v, aP, aQ, w, aR, aS int32
	var bE int64
	_, _ = a4, be
	aT = m.G0
	b = aT - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	J = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bE = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bE
	if l3 == 0 {
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x < 0 {
		goto e
	}
	if x == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 44507
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q + 122704
	bc = m.G10
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	be = m.Env.PyErr_Format(m, bd, q+122245, b)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if r == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < U {
		goto f
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = V
	if V != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
f:
	W = m.G1
	Fn2709(m, W+44494, 1162, W+4148)
	a = m.M
c:
	m.G0 = b + 96
	return 0
n:
	X = 1166
	Y = 0
	if c != 0 {
		goto A
	}
	d = 0
	e = Y
	h = X
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if u == 0 {
		goto g
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto g
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
g:
	if e == 0 {
		goto h
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto h
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
h:
	aM = m.G1
	Fn2709(m, aM+44494, h, aM+4148)
	a = m.M
	if d == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aN {
		goto d
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aO
	if aO != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto i
	}
	aP = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aP {
		goto i
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aQ
	if aQ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aR {
		goto c
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aS
	if aS != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	goto c
B:
	bf = m.Env.PyObject_GetAttr(m, B, S)
	a = m.M
	c = bf
	goto n
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[24])))
	B = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	ba = *(*int32)(unsafe.Add(a, uint32(B)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == R {
		goto B
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, B, S)
	a = m.M
	c = bb
	goto n
l:
	if l2 != 1 {
		goto z
	}
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	a5 = m.G22
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	if 1073741823 < Q {
		goto D
	}
	a6 = m.G22
	*(*int32)(unsafe.Add(a, uint32(a6))) = Q + 1
D:
	a7 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a7
	goto j
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if p == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = O
	if O != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto b
m:
	z = 0
	aV = m.G1
	aW = Fn2835(m, l3, l1+l2<<2, b+64, z, b+80, l2, x, aV+44507, z)
	a = m.M
	if aW < z {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if aX != 0 {
		goto E
	}
	aY = m.G22
	L = *(*int32)(unsafe.Add(a, uint32(aY)))
	if 1073741823 < L {
		goto F
	}
	aZ = m.G22
	*(*int32)(unsafe.Add(a, uint32(aZ))) = L + 1
F:
	a0 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
E:
	if l2 != 0 {
		goto j
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if a1 != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 44507
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, o+122245, b+32)
	a = m.M
	goto e
y:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < K {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = K + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = y
	goto m
A:
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bg = m.G26
	if C != bg {
		goto H
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Z {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Z + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = c
J:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto o
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
o:
	bs = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
	g = Fn2919(m, b+92, bt)
	a = m.M
	if g != 0 {
		goto K
	}
	d = 0
	e = Y
	h = X
	goto a
p:
	d = g
	e = 0
	h = 1167
	goto a
q:
	d = aG
	e = 0
	h = aH
	goto a
r:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	aG = aD
	aH = aF
	goto q
L:
	az = *(*int32)(unsafe.Add(a, uint32(c)))
	if az < 1073741824 {
		goto M
	}
	aA = m.G1
	Fn2709(m, aA+44494, 1166, aA+4148)
	a = m.M
	goto d
H:
	bh = m.G24
	if C != bh {
		goto N
	}
	bi = m.G24
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+44))
	bk = m.T0[bj].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	s = bk
s:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = s
	if s == 0 {
		goto L
	}
	goto J
N:
	bl = m.G25
	if C == bl {
		bm = m.G25
		bn = *(*int32)(unsafe.Add(a, uint32(bm)+44))
		bo = m.T0[bn].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		s = bo
		goto s
	}
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[25])))
	br = m.Env.PyObject_Format(m, c, bq)
	a = m.M
	s = br
	goto s
K:
	D = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ac = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ac {
		goto t
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = ad
	if ad != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
t:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ae
	af = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[20])))
	E = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[27])))
	bv = *(*int32)(unsafe.Add(a, uint32(E)+12))
	i = m.Env.X_PyDict_GetItem_KnownHash(m, bu, E, bv)
	a = m.M
	if i == ae {
		goto O
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ag {
		f = i
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ag + 1
	f = i
u:
	F = 1167
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[28])))
	j = m.Env.PyUnicode_Concat(m, g, bA)
	a = m.M
	if j == 0 {
		d = g
		e = f
		h = F
		goto a
	}
	bB = *(*int32)(unsafe.Add(a, uint32(f)+4))
	bC = m.G27
	if bB == bC {
		goto P
	}
	k = f
	an = b + 68
	ao = -2147483647
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = j
	bD = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bD
	ap = 0
	l = Fn2720(m, k, an, ao, ap)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if t == ap {
		goto k
	}
	aq = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aq {
		goto k
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = ar
	if ar != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
k:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 0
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
	au = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < au {
		goto w
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = av
	if av != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
w:
	if l == 0 {
		aG = g
		aH = F
		goto q
	}
	n = 0
	Fn2757(m, l, n, n, n)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aw {
		d = g
		e = n
		h = F
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = 1167
	if ax == 0 {
		aD = g
		aE = l
		aF = ay
		goto r
	}
	d = g
	e = n
	h = ay
	goto a
O:
	ah = m.Env.PyErr_Occurred(m)
	a = m.M
	if ah == 0 {
		goto R
	}
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, ah, bx)
	a = m.M
	if by == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
R:
	ai = Fn2728(m, E)
	a = m.M
	if ai == 0 {
		goto p
	}
	f = ai
	goto u
P:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aj {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = aj + 1
S:
	ak = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ak {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = ak + 1
T:
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		goto x
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
x:
	k = H
	an = b + 64
	ao = 2
	goto Q
M:
	aB = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aB
	aC = 1166
	I = 0
	if aB != 0 {
		d = I
		e = I
		h = aC
		goto a
	}
	aD = I
	aE = c
	aF = aC
	goto r
}
func Fn3022(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bk = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[34])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 52734
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122704
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, x+122245, b)
	a = m.M
a:
	aN = m.G1
	Fn2709(m, aN+52721, 1465, aN+4148)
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
	Fn2709(m, aK+52721, p, aK+4148)
	a = m.M
	h = 0
	goto c
z:
	a0 = m.G22
	if f == a0 {
		goto l
	}
	a1 = m.G21
	if f == a1 {
		goto l
	}
	a2 = m.G5
	if f != a2 {
		goto A
	}
l:
	a3 = m.G22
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	y = 1468
	a6 = m.G17
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	q = Fn2720(m, a7, b+68, -2147483647, F)
	a = m.M
	if q == F {
		p = y
		goto b
	}
	G = 0
	Fn2757(m, q, G, G, G)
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
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[35])))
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
	aR = Fn2835(m, l3, l1+l2<<2, b+64, E, b+60, l2, C, aQ+52734, E)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 52734
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122704
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+122245, b+32)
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
	Fn2709(m, aJ+52721, aG, aJ+4148)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[37])))
	n = Fn2704(m, a9, b+64, 1)
	a = m.M
	if n == 0 {
		p = 1469
		goto b
	}
	ba = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+uint32(_consts[36])))
	c = Fn2706(m, n, bb)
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
	bd = m.G26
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
	bf = m.G27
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
	bg = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bg
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = j
	bh = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[38])))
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
	Fn2709(m, aD+52721, 1470, aD+4148)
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
	bi = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = e
	H = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = H
	bj = m.G1
	ak = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[38])))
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
func Fn3024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[40])))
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
	bf = Fn2836(m, U, b+64, A, b+56, be+85687)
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
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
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
	Fn2709(m, aZ+85553, d, aZ+4148)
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
	Fn2709(m, a8+85553, 1494, a8+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122704
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+122245, b+32)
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
	bh = Fn2838(m, l3, b+64, b+52, z, r, bg+85687, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+122245, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1495
	goto a
p:
	ao = Fn2728(m, H)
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[25])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G26
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn2859(m, u, bv)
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
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn2926(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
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
	bC = m.G27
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
	q = Fn2720(m, p, aC, aD, aE)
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
	Fn2757(m, q, L, L, L)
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
func Fn3025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bG = *(*int64)(unsafe.Add(a, uint32(ba)+uint32(_consts[40])))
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
	bf = Fn2836(m, U, b+64, A, b+56, be+85687)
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
	bl = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[20])))
	H = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[27])))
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
	ap = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[24])))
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
	Fn2709(m, aZ+85579, d, aZ+4148)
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
	Fn2709(m, a8+85579, 1506, a8+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122704
	bD = m.G10
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = m.Env.PyErr_Format(m, bE, w+122245, b+32)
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
	bh = Fn2838(m, l3, b+64, b+52, z, r, bg+85687, 1)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 85687
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 122704
	bi = m.G10
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_Format(m, bj, t+122245, b)
	a = m.M
	goto b
L:
	an = m.Env.PyErr_Occurred(m)
	a = m.M
	if an == 0 {
		goto p
	}
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, an, bo)
	a = m.M
	if bp != 0 {
		goto U
	}
	d = 1507
	goto a
p:
	ao = Fn2728(m, H)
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
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[25])))
	bw = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bx = m.G26
	if bw == bx {
		f = u
		goto V
	}
	ar = Fn2859(m, u, bv)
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
	by = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	bA = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = Fn2926(m, b+64, 3, bA+34, av<<25>>31+int32(uint32(av)>>2)&7)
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
	bC = m.G27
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
	q = Fn2720(m, p, aC, aD, aE)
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
	Fn2757(m, q, L, L, L)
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
func Fn3134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, q, L, z, N, A, O, aT, aU, B, P, C, Q int32
	var r, aV, aW, aX, aY, aZ, R, D, E, S, a0, T, U, F, f, g int32
	var a1, a2, a3, a4, V, W, a5, a6, a7, G, a8, k, X, Y, a9, ba int32
	var bb, Z, d, bc, aa, bd, ab, be, bf, c, ac, ad, ae, bg, H, bh int32
	var l, af, ag, bi, bj, bk, ah, e, bl, ai, bm, aj, bn, bo, h, ak int32
	var al, bp, bq, I, J, am, an, ao, ap, n, i, aq, ar, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, j int32
	var u, aI, aJ, v, aK, aL, o, w, br, bs, bt, x, aM, aN, y, aO int32
	var aP, aQ, p int32
	var bu int64
	_, _ = aX, bt
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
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
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 61999
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+122245, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aQ = m.G1
	Fn3041(m, aQ+61987, 43, aQ+1693)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 61999
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+122245, b+32)
	a = m.M
	goto c
B:
	o = f + 2
	goto b
C:
	o = f + 3
	goto b
f:
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[46])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
m:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[47])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto E
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = be
F:
	if c == 0 {
		t = d
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[46])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[48])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto H
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	h = bn
I:
	if h == 0 {
		t = e
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G27
	if bp == bq {
		goto J
	}
	n = c
	i = 0
	aq = b + 64 | 4
	ar = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	s = Fn3071(m, n, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		p = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = j
	goto e
v:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		o = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 == 0 {
		o = f
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 0 {
		goto O
	}
	o = f + 1
	goto b
y:
	aY = m.G1
	aZ = Fn3122(m, l3, L, b+64, b+56, l2, q, aY+61999)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto v
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn3122(m, l3, L, b+64, b+56, l2, q, aT+61999)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a4 == 0 {
		goto C
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto N
	}
	goto f
a:
	aH = m.G1
	Fn3041(m, aH+61987, 49, aH+1693)
	a = m.M
	j = 0
	goto u
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto T
	}
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	Z = Fn3053(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bf
	goto F
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	goto j
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto U
	}
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ag, bj)
	a = m.M
	if bk == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ah = Fn3053(m, H)
	a = m.M
	if ah == 0 {
		goto j
	}
	e = ah
	goto p
H:
	bo = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	h = bo
	goto I
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	n = I
	i = J
	aq = b + 64
	ar = 4
	goto K
}
func Fn3135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aR, b, K, aS, q, L, z, N, A, O, aT, aU, B, P, C, Q int32
	var r, aV, aW, aX, aY, aZ, R, D, E, S, a0, T, U, F, f, g int32
	var a1, a2, a3, a4, V, W, a5, a6, a7, G, a8, k, X, Y, a9, ba int32
	var bb, Z, d, bc, aa, bd, ab, be, bf, c, ac, ad, ae, bg, H, bh int32
	var l, af, ag, bi, bj, bk, ah, e, bl, ai, bm, aj, bn, bo, h, ak int32
	var al, bp, bq, I, J, am, an, ao, ap, n, i, aq, ar, s, as, at int32
	var au, av, aw, ax, ay, az, aA, aB, aC, t, aD, aE, aF, aG, aH, j int32
	var u, aI, aJ, v, aK, aL, o, w, br, bs, bt, x, aM, aN, y, aO int32
	var aP, aQ, p int32
	var bu int64
	_, _ = aX, bt
	aR = m.G0
	b = aR - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	K = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bu = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bu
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
	L = l1 + l2<<2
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 64295
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, r+122245, b)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if y == 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aO {
		goto g
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aP
	if aP != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
g:
	aQ = m.G1
	Fn3041(m, aQ+64283, 55, aQ+1693)
	a = m.M
	p = 0
e:
	m.G0 = b + 80
	return p
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x == 0 {
		goto d
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto d
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 64295
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, w+122245, b+32)
	a = m.M
	goto c
B:
	o = f + 2
	goto b
C:
	o = f + 3
	goto b
f:
	W = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+60))
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	a7 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[45])))
	G = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	a8 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	k = m.Env.X_PyDict_GetItem_KnownHash(m, a7, G, a8)
	a = m.M
	if k == 0 {
		goto D
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < X {
		d = k
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = X + 1
	d = k
m:
	bc = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[50])))
	bd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+72))
	if ab == 0 {
		goto E
	}
	be = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, d, aa)
	a = m.M
	c = be
F:
	if c == 0 {
		t = d
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ac {
		goto o
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ad
	if ad != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
o:
	ae = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[45])))
	H = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[49])))
	bh = *(*int32)(unsafe.Add(a, uint32(H)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, bg, H, bh)
	a = m.M
	if l == 0 {
		goto G
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		e = l
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = af + 1
	e = l
p:
	bl = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[51])))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bm)+72))
	if aj == 0 {
		goto H
	}
	bn = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, e, ai)
	a = m.M
	h = bn
I:
	if h == 0 {
		t = e
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ak {
		goto q
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = al
	if al != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bq = m.G27
	if bp == bq {
		goto J
	}
	n = c
	i = 0
	aq = b + 64 | 4
	ar = -2147483645
K:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = i
	s = Fn3071(m, n, aq, ar)
	a = m.M
	if i == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < as {
		goto h
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	au = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < au {
		goto r
	}
	av = au + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = av
	if av != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		goto s
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	if ax != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	if s == 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ay {
		goto t
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = az
	if az != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
t:
	aA = m.G5
	aB = *(*int32)(unsafe.Add(a, uint32(aA)))
	if 1073741823 < aB {
		j = aA
		goto u
	}
	aC = m.G5
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB + 1
	j = aC
u:
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
i:
	v = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if v == 0 {
		p = j
		goto e
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aK {
		p = j
		goto e
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aL
	if aL != 0 {
		p = j
		goto e
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	p = j
	goto e
v:
	R = (2 - l2) & 3
	if R == 0 {
		F = l2
		goto L
	}
	D = l2
	E = b + 56 + l2<<2
	S = R
M:
	a0 = *(*int32)(unsafe.Add(a, uint32(E)))
	if a0 == 0 {
		o = D
		goto b
	}
	T = D + 1
	U = S + -1
	if U != 0 {
		D = T
		E = E + 4
		S = U
		goto M
	}
	F = T
L:
	if uint32(l2+1) < 3 {
		goto f
	}
	f = F
	g = b + 56 + F<<2
N:
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	if a1 == 0 {
		o = f
		goto b
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 0 {
		goto O
	}
	o = f + 1
	goto b
y:
	aY = m.G1
	aZ = Fn3122(m, l3, L, b+64, b+56, l2, q, aY+64295)
	a = m.M
	if aZ < 0 {
		goto c
	}
	goto v
k:
	if l2 != 2 {
		goto A
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < P {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = P + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < Q {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto f
l:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < O {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = O + 1
R:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = A
	aT = m.G1
	aU = Fn3122(m, l3, L, b+64, b+56, l2, q, aT+64295)
	a = m.M
	if aU < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto v
z:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < N {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = N + 1
S:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z
	goto l
O:
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if a3 == 0 {
		goto B
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if a4 == 0 {
		goto C
	}
	V = f + 4
	if V != 2 {
		f = V
		g = g + 16
		goto N
	}
	goto f
a:
	aH = m.G1
	Fn3041(m, aH+64283, 60, aH+1693)
	a = m.M
	j = 0
	goto u
D:
	Y = m.Env.PyErr_Occurred(m)
	a = m.M
	if Y == 0 {
		goto T
	}
	a9 = m.G13
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	bb = m.Env.PyErr_GivenExceptionMatches(m, Y, ba)
	a = m.M
	if bb == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	Z = Fn3053(m, G)
	a = m.M
	if Z == 0 {
		goto a
	}
	d = Z
	goto m
E:
	bf = m.Env.PyObject_GetAttr(m, d, aa)
	a = m.M
	c = bf
	goto F
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aF {
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aG
	if aG != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
n:
	aD = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < aD {
		goto w
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = aE
	if aE != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
w:
	if c == 0 {
		goto a
	}
	goto j
G:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto U
	}
	bi = m.G13
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	bk = m.Env.PyErr_GivenExceptionMatches(m, ag, bj)
	a = m.M
	if bk == 0 {
		goto j
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	ah = Fn3053(m, H)
	a = m.M
	if ah == 0 {
		goto j
	}
	e = ah
	goto p
H:
	bo = m.Env.PyObject_GetAttr(m, e, ai)
	a = m.M
	h = bo
	goto I
J:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < am {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = am + 1
V:
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < an {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = an + 1
W:
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto x
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if ap != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
x:
	n = I
	i = J
	aq = b + 64
	ar = 4
	goto K
}
func Fn3564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, K, L, f, N, O, P, Q, g, h, R, S, i, T, j, U int32
	var k, V, W, X, l, Y, Z, n, aa, o, p, q, ab, r, s, ac int32
	var ad, t, ae, u, v, af, w, x, y, ag, z, ah, A, ai, B, aj int32
	var C, D, E, ak, F, al, am, G, an, b, c, ao, H, ap int32
	var I, d, J float64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = m.G25
	if e != K {
		goto i
	}
	L = m.G5
	if l1 == L {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(f) {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = base.F64_convert_i32_s(N * (1 - f&3))
f:
	J = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_ne(J, float64(0)) != 0 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	if H <= 1073741823 {
		goto m
	}
	return l0
c:
	ao = m.T0[D].(func(*base.Module, int32, int32) int32)(m, l1, c)
	a = m.M
	return ao
d:
	return b
i:
	Y = m.G24
	if e != Y {
		goto n
	}
	Z = m.G5
	if l1 == Z {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = aa * (1 - n&3)
	if o != 0 {
		goto p
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p <= 1073741823 {
		goto q
	}
	return l0
j:
	P = m.G5
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	g = *(*int32)(unsafe.Add(a, uint32(Q)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h == 0 {
		goto a
	}
	R = m.G32
	S = m.G5
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, S)
	a = m.M
	if R != i {
		b = i
		goto d
	}
	T = m.G32
	j = *(*int32)(unsafe.Add(a, uint32(T)))
	if 1073741823 < j {
		goto a
	}
	U = m.G32
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(U))) = k
	if k != 0 {
		goto a
	}
	V = m.G32
	m.Env.X_Py_Dealloc(m, V)
	a = m.M
a:
	W = m.G1
	X = m.G5
	l = 0
	Fn3482(m, l0, X, W+122200, l)
	a = m.M
	return l
k:
	I = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(I, float64(-1)) != 0 {
		d = I
		goto f
	}
	O = m.Env.PyErr_Occurred(m)
	a = m.M
	if O == 0 {
		d = float64(-1)
		goto f
	}
	return 0
n:
	an = m.Env.PyNumber_Multiply(m, l0, l1)
	a = m.M
	b = an
	goto d
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+48))
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y == 0 {
		goto b
	}
	ag = m.G32
	z = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ag != z {
		b = z
		goto d
	}
	ah = m.G32
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	if 1073741823 < A {
		goto b
	}
	ai = m.G32
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(ai))) = B
	if B != 0 {
		goto b
	}
	aj = m.G32
	m.Env.X_Py_Dealloc(m, aj)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if C == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if D == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(E) {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = ak * (1 - E&3)
	goto c
h:
	ae = m.G24
	u = *(*int32)(unsafe.Add(a, uint32(ae)+48))
	if u == 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v == 0 {
		goto e
	}
	af = m.T0[v].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return af
o:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if ad&1 == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if t <= 1073741823 {
		goto s
	}
	return l1
p:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(q) {
		goto h
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	r = ab * (1 - q&3)
	if r != 0 {
		goto t
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s <= 1073741823 {
		goto u
	}
	return l1
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
	return l0
t:
	ac = m.Env.PyLong_FromLongLong(m, base.I64_extend_i32_s(r)*base.I64_extend_i32_s(o))
	a = m.M
	return ac
u:
	*(*int32)(unsafe.Add(a, uint32(l1))) = s + 1
	return l1
s:
	*(*int32)(unsafe.Add(a, uint32(l1))) = t + 1
	return l1
g:
	am = m.G1
	G = 0
	Fn3482(m, l0, l1, am+122200, G)
	a = m.M
	return G
r:
	F = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if F != -1 {
		c = F
		goto c
	}
	al = m.Env.PyErr_Occurred(m)
	a = m.M
	if al == 0 {
		c = -1
		goto c
	}
	return 0
l:
	ap = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, J))
	a = m.M
	return ap
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = H + 1
	return l0
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aP = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aP
	bq = *(*int64)(unsafe.Add(a, uint32(J)+uint32(_consts[53])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 60997
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, t+122245, b)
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
	Fn3370(m, aN+60981, 1255, aN+3301)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 60997
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bn = m.G10
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_Format(m, bo, w+122245, b+32)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[54])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a5
	f = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[55])))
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
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+uint32(_consts[56])))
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
	Fn3370(m, aD+60981, d, aD+3301)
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
	aW = Fn3462(m, l3, K, b+64, b+56, l2, s, aV+60997)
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
	aR = Fn3462(m, l3, K, b+64, b+56, l2, s, aQ+60997)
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[57])))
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
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[58])))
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
	bc = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bc
	g = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[55])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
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
	bf = m.G47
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
	bi = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bi
	h = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[55])))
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[56])))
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
func Fn3664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bT = *(*int64)(unsafe.Add(a, uint32(bd)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G + 6359
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = G + 122704
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, G+122245, b+16)
	a = m.M
b:
	bb = m.G1
	Fn3370(m, bb+6341, 1777, bb+3301)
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
	bq = m.G10
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_Format(m, br, bp+64768, b)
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
	Fn3370(m, a6+6341, i, a6+3301)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[62])))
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
	Fn3370(m, ag+6341, 1778, ag+3301)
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
	bf = Fn3462(m, l3, l1+l2<<2, b+72, b+68, l2, O, be+6359)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E + 6359
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E + 122704
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, E+122245, b+48)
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
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[63])))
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
	bw = m.G24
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
	q = *(*int32)(unsafe.Add(a, uint32(bz)+uint32(_consts[64])))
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
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bH
	aG = 1780
	bI = m.G17
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	x = Fn3379(m, bJ, b+76, -2147483647)
	a = m.M
	if x == aF {
		i = aG
		f = b
		g = c
		goto a
	}
	X = 0
	Fn3418(m, x, X, X, X)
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
	aK = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[66])))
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
	aB = Fn3472(m, bD)
	a = m.M
	if -1 < aB {
		aE = aB
		goto P
	}
	aC = m.G1
	Fn3370(m, aC+6341, 1779, aC+3301)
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
	o = Fn3380(m, n, -1, 1)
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
	aO = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[67])))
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
func Fn4424(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn4279(m, l0)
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
	Fn4390(m)
	a = m.M
	Fn4266(m, a5+35496, n, a5+1361)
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
	bi = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[68])))
	I = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[69])))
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
	bo = m.G27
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
	i = Fn4260(m, u, al, ak)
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
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	m.Env.PyErr_SetString(m, bb, a9+36199)
	a = m.M
	n = T
	goto b
K:
	s = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if s == 0 {
		U = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = U + 115234
		bc = m.G41
		bd = *(*int32)(unsafe.Add(a, uint32(bc)))
		be = m.Env.PyErr_Format(m, bd, U+8717, h)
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
	aA = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[70])))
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
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, ae, bl)
	a = m.M
	if bm == 0 {
		goto o
	}
	m.Env.PyErr_Clear(m)
	a = m.M
O:
	af = Fn4269(m, I)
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
	bq = m.G22
	if i == bq {
		goto t
	}
	br = m.G21
	if i == br {
		goto t
	}
	bs = m.G5
	if i != bs {
		goto R
	}
t:
	bt = m.G22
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
	by = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[68])))
	N = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[71])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[72])))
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
	bA = m.G13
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
	aF = Fn4269(m, N)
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
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = aO + 18256
	bI = m.G11
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = m.Env.PyErr_Format(m, bJ, aO+61685, h+16)
	a = m.M
	c = 0
	d = o
	g = b
	e = q
	goto a
c:
	bT = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(bT)+uint32(_consts[73])))
	aU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < aU {
		aV = Q
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = aU + 1
	bU = m.G1
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[73])))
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
		bN = m.G10
		bO = *(*int32)(unsafe.Add(a, uint32(bN)))
		m.Env.PyErr_SetString(m, bO, bM+64605)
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
	O = Fn4366(m, w, aR)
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
func Fn5282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aT, b, R, aU, t, S, B, T, C, U, aV, aW, D, V, E, W int32
	var u, aX, aY, aZ, a0, a1, X, F, G, Y, a2, Z, aa, H, o, p int32
	var a3, a4, a5, a6, ab, I, i, ac, a7, ad, a8, ae, a9, ba, c, af int32
	var ag, ah, bb, bc, j, ai, J, aj, ak, al, am, an, bd, be, bf, bg int32
	var f, g, bh, bi, K, L, ao, ap, aq, ar, h, as, at, k, N, bj int32
	var bk, l, au, q, av, aw, ax, ay, bl, O, az, bm, aA, bn, aB, aC int32
	var aD, aE, bo, aF, bp, aG, bq, aH, br, d, e, aI, bs, v, P, Q int32
	var aJ, n, w, aK, aL, x, aM, aN, r, y, bt, bu, bv, z, aO, aP int32
	var A, aQ, aR, aS, s int32
	var bw int64
	_, _ = aZ, bv
	aT = m.G0
	b = aT - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	R = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bw
	if l3 == 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if t < 0 {
		goto c
	}
	if t == 0 {
		goto k
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto t
	case 1:
		goto l
	case 2:
		goto u
	default:
	}
v:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 60962
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, u+122245, b)
	a = m.M
d:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto g
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aQ {
		goto g
	}
	aR = aQ + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aR
	if aR != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aS = m.G1
	Fn4944(m, aS+60911, 1025, aS+3579)
	a = m.M
	s = 0
e:
	m.G0 = b + 80
	return s
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if z == 0 {
		goto d
	}
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aO {
		goto d
	}
	aP = aO + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aP
	if aP != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = r
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 2
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 60962
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, y+122245, b+32)
	a = m.M
	goto c
w:
	r = o + 2
	goto b
x:
	r = o + 3
	goto b
f:
	I = *(*int32)(unsafe.Add(a, uint32(b)+56))
	i = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ac = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < ac {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = ac + 1
y:
	a7 = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(a7)+uint32(_consts[76])))
	a8 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(a8)+72))
	if ae == 0 {
		goto z
	}
	a9 = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, I, ad)
	a = m.M
	c = a9
A:
	af = 1026
	if c == 0 {
		d = i
		e = af
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ag + 1
B:
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ah
	bb = m.G1
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+uint32(_consts[77])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	j = m.Env.PyObject_VectorcallMethod(m, bc, b+64, int32(-2147483647), ah)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ai {
		goto h
	}
	J = ai + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		ak = J
		goto C
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aj {
		goto h
	}
	ak = aj
C:
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	if j == 0 {
		d = i
		e = af
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < am {
		goto m
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = an
	if an != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
m:
	bd = m.G5
	if j != bd {
		goto D
	}
	be = m.G1
	bf = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[78])))
	bg = m.G5
	f = 1028
	g = Fn4925(m, bf)
	a = m.M
	if g == 0 {
		d = bg
		e = f
		goto a
	}
	bh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bi = m.G27
	if bh == bi {
		goto E
	}
	h = g
	as = -2147483647
	at = b + 68
	k = 0
F:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = k
	N = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[80])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bk
	l = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[81])))
	if l == 0 {
		goto G
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < au {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = au + 1
H:
	q = m.Env.PyObject_Vectorcall(m, h, at, as, l)
	a = m.M
	Fn4894(m, k)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < av {
		goto n
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aw
	if aw != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
n:
	ax = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ax {
		goto o
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ay
	if ay != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
o:
	bl = m.G5
	if q == 0 {
		d = bl
		e = f
		goto a
	}
	O = 0
	Fn4979(m, q, O, O, O)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	bm = m.G5
	if 1073741823 < az {
		d = bm
		e = f
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aA
	bn = m.G5
	if aA == 0 {
		aH = q
		goto p
	}
	d = bn
	e = f
a:
	aI = m.G1
	Fn4944(m, aI+60911, e, aI+3579)
	a = m.M
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	v = 0
	P = bs
	Q = d
I:
	if 1073741823 < P {
		n = v
		goto i
	}
	aJ = P + -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aJ
	if aJ != 0 {
		n = v
		goto i
	}
	m.Env.X_Py_Dealloc(m, Q)
	a = m.M
	n = v
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto j
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto j
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if x == 0 {
		s = n
		goto e
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		s = n
		goto e
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		s = n
		goto e
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	s = n
	goto e
q:
	X = (2 - l2) & 3
	if X == 0 {
		H = l2
		goto J
	}
	F = l2
	G = b + 56 + l2<<2
	Y = X
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if a2 == 0 {
		r = F
		goto b
	}
	Z = F + 1
	aa = Y + -1
	if aa != 0 {
		F = Z
		G = G + 4
		Y = aa
		goto K
	}
	H = Z
J:
	if uint32(l2+1) < 3 {
		goto f
	}
	o = H
	p = b + 56 + H<<2
L:
	a3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if a3 == 0 {
		r = o
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if a4 != 0 {
		goto M
	}
	r = o + 1
	goto b
t:
	a0 = m.G1
	a1 = Fn5146(m, l3, S, b+64, b+56, l2, t, a0+60962)
	a = m.M
	if a1 < 0 {
		goto c
	}
	goto q
k:
	if l2 != 2 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = E
	goto f
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = C
	aV = m.G1
	aW = Fn5146(m, l3, S, b+64, b+56, l2, t, aV+60962)
	a = m.M
	if aW < 0 {
		goto c
	}
	if 1 < uint32(l2) {
		goto f
	}
	goto q
u:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = B
	goto l
M:
	a5 = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if a5 == 0 {
		goto w
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if a6 == 0 {
		goto x
	}
	ab = o + 4
	if ab != 2 {
		o = ab
		p = p + 16
		goto L
	}
	goto f
z:
	ba = m.Env.PyObject_GetAttr(m, I, ad)
	a = m.M
	c = ba
	goto A
p:
	m.Env.X_Py_Dealloc(m, aH)
	a = m.M
	br = m.G5
	d = br
	e = f
	goto a
G:
	aD = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aD {
		goto r
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	if aE != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	bo = m.G5
	if k == 0 {
		d = bo
		e = f
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(k)))
	bp = m.G5
	if 1073741823 < aF {
		d = bp
		e = f
		goto a
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aG
	bq = m.G5
	if aG != 0 {
		d = bq
		e = f
		goto a
	}
	aH = k
	goto p
D:
	aB = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aB {
		n = j
		goto i
	}
	aC = aB + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = aC
	v = j
	P = aC
	Q = j
	goto I
E:
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	L = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ao = *(*int32)(unsafe.Add(a, uint32(L)))
	if 1073741823 < ao {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = ao + 1
R:
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < ap {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = ap + 1
S:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		goto s
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	if ar != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	h = K
	as = 2
	at = b + 64
	k = L
	goto F
}
func Fn7509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aP, b, O, q, P, y, Q, z, R, A, S, aQ, aR, B, T int32
	var C, U, D, V, r, aS, aT, aU, aV, aW, W, X, E, F, aX, G int32
	var H, h, i, aY, aZ, a0, a1, Y, a2, Z, n, j, e, a3, aa, a4 int32
	var a5, ab, ac, f, a6, a7, a8, ad, ae, af, s, I, a9, ba, bb, ag int32
	var ah, bc, bd, c, ai, aj, k, J, ak, K, al, be, g, am, bf, bg int32
	var t, an, ao, ap, aq, ar, as, at, au, av, aw, ax, L, ay, az, aA int32
	var d, aB, l, aC, aD, aE, aF, aG, aH, o, u, bh, bi, bj, v, aI int32
	var aJ, w, aK, aL, x, aM, aN, aO, p int32
	var bk, bl int64
	_, _ = aU, bj
	N = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 0
	O = m.G1
	bk = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[82])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(O)+uint32(_consts[83])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bl
	if l3 == N {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q < 0 {
		goto c
	}
	if q == 0 {
		goto j
	}
	P = l1 + l2<<2
	switch l2 {
	case 0:
		goto v
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto w
	default:
	}
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, r+122245, b)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+84))
	if w == 0 {
		goto g
	}
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aK {
		goto g
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aL
	if aL != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if x == 0 {
		goto h
	}
	aM = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aM {
		goto h
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aN
	if aN != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
h:
	aO = m.G1
	Fn7458(m, aO+90357, 113, aO+1523)
	a = m.M
	p = 0
e:
	m.G0 = b + 96
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if v == 0 {
		goto d
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aI {
		goto d
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aJ
	if aJ != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 27185
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, u+122245, b+32)
	a = m.M
	goto c
y:
	o = i + 2
	goto b
z:
	o = i + 3
	goto b
A:
	o = l2 + F
	goto b
f:
	a2 = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[84])))
	n = *(*int32)(unsafe.Add(a, uint32(b)+88))
	j = *(*int32)(unsafe.Add(a, uint32(b)+84))
	e = *(*int32)(unsafe.Add(a, uint32(b)+80))
	a3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a3)+76))
	if aa == 0 {
		goto B
	}
	a4 = m.T0[aa].(func(*base.Module, int32, int32, int32) int32)(m, e, Z, j)
	a = m.M
	ab = a4
C:
	ac = 0
	if ac <= ab {
		goto D
	}
	d = 114
a:
	aB = m.G1
	Fn7458(m, aB+90357, d, aB+1523)
	a = m.M
	l = ac
m:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aC {
		goto n
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	if aD != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	if j == 0 {
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aE {
		goto i
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aF
	if aF != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if n == 0 {
		p = l
		goto e
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aG {
		p = l
		goto e
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aH
	if aH != 0 {
		p = l
		goto e
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
	p = l
	goto e
o:
	W = 3
	X = l2 & W
	if X == W {
		H = l2
		goto E
	}
	E = b + 80 + l2<<2
	F = 0
F:
	aX = *(*int32)(unsafe.Add(a, uint32(E)))
	if aX == 0 {
		goto A
	}
	G = F + 1
	if X^G != 3 {
		E = E + 4
		F = G
		goto F
	}
	H = l2 + G
E:
	if uint32(l2) < 3 {
		goto f
	}
	h = b + 80 + H<<2
	i = H
G:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	if aY == 0 {
		o = i
		goto b
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if aZ != 0 {
		goto H
	}
	o = i + 1
	goto b
v:
	aV = m.G1
	aW = Fn7503(m, l3, P, b+64, b+80, l2, q, aV+92332)
	a = m.M
	if aW < 0 {
		goto c
	}
	goto o
j:
	if l2 != 3 {
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = C
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = D
	goto f
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < S {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = S + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = A
	aQ = m.G1
	aR = Fn7503(m, l3, P, b+64, b+80, l2, q, aQ+92332)
	a = m.M
	if aR < 0 {
		goto c
	}
	if 2 < uint32(l2) {
		goto f
	}
	goto o
l:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < R {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = R + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = z
	goto k
w:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < Q {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = Q + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = y
	goto l
H:
	a0 = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if a0 == 0 {
		goto y
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h+12)))
	if a1 == 0 {
		goto z
	}
	Y = i + 4
	if Y != 3 {
		h = h + 16
		i = Y
		goto G
	}
	goto f
B:
	a5 = m.Env.PyObject_SetAttr(m, e, Z, j)
	a = m.M
	ab = a5
	goto C
D:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		a6 = m.G1
		a7 = m.G6
		a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
		m.Env.PyErr_SetString(m, a8, a6+50908)
		a = m.M
		d = 115
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ad {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = ad + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	ae = b + 68
	af = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[85])))
	I = *(*int32)(unsafe.Add(a, uint32(s)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[86])))
	if I != a9 {
		goto P
	}
	ag = 24
Q:
	ah = *(*int32)(unsafe.Add(a, uint32(s+ag)))
	if ah == 0 {
		goto p
	}
	bc = m.T0[ah].(func(*base.Module, int32, int32, int32, int32) int32)(m, s, ae, -2147483646, 0)
	a = m.M
	c = bc
R:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ai {
		goto q
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aj
	if aj != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
q:
	k = 115
	if c == 0 {
		d = k
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		K = J
		goto S
	}
	ak = J + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = ak
	K = ak
S:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = c
	al = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[87])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = be
	g = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[88])))
	if g == 0 {
		goto T
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = am + 1
U:
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[89])))
	t = m.Env.PyObject_VectorcallMethod(m, bg, b+64, int32(-2147483647), g)
	a = m.M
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
	ar = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ar {
		goto t
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	if as != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
t:
	if t == 0 {
		d = k
		goto a
	}
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto u
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
u:
	av = m.G5
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	if 1073741823 < aw {
		l = av
		goto m
	}
	ax = m.G5
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw + 1
	l = ax
	goto m
p:
	bd = m.Env.PyObject_VectorcallDict(m, s, ae, int32(-2147483646), int32(0))
	a = m.M
	c = bd
	goto R
P:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(I)+85)))
	if ba&8 == 0 {
		goto p
	}
	bb = *(*int32)(unsafe.Add(a, uint32(I)+28))
	ag = bb
	goto Q
T:
	if 1073741823 < K {
		d = k
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		az = L
		goto V
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		d = k
		goto a
	}
	az = ay
V:
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aA
	if aA != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
}
func Fn7617(m *base.Module, l0 int32) {
	a := m.M
	var a1, a2, a3, a4, a5, a6, a7, b, K, L, c, N, O, d, P, Q int32
	var e, R, S, f, T, U, g, V, W, h, X, Y, i, Z, aa, j int32
	var ab, ac, k, ad, ae, l, af, ag, n, ah, ai, o, aj, ak, p, al int32
	var am, q, an, ao, r, ap, aq, s, ar, as, t, at, au, u, av, aw int32
	var v, ax, ay, w, az, aA, x, aB, aC, y, aD, aE, z, aF, aG, A int32
	var aH, aI, B, aJ, aK, C, aL, aM, D, aN, aO, E, aP, aQ, F, aR int32
	var aS, G, aT, aU, H, aV, aW, I, aX, aY, J, aZ, a0, a8, a9 int32
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+196))
	if a2 == 0 {
		goto a
	}
	a3 = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if a3 != 0 {
		goto a
	}
	a4 = m.G2
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+24))
	if a6 != a4+4077 {
		goto a
	}
	a7 = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if a7 != 0 {
		goto J
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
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
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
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
	P = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < P {
		goto d
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Q
	if Q != 0 {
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
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < R {
		goto e
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	if S != 0 {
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
	T = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < T {
		goto f
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = U
	if U != 0 {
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
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < V {
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = W
	if W != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if h == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto h
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if i == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < Z {
		goto i
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aa
	if aa != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
i:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if j == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < ab {
		goto j
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = ac
	if ac != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if k == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ad {
		goto k
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = ae
	if ae != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
k:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < af {
		goto l
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ag
	if ag != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if n == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
	ah = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < ah {
		goto m
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ai
	if ai != 0 {
		goto m
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if o == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
	aj = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aj {
		goto n
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ak
	if ak != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
n:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if p == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = 0
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < al {
		goto o
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = am
	if am != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
	an = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < an {
		goto p
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	if ao != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
p:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if r == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
	ap = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < ap {
		goto q
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = aq
	if aq != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if s == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = 0
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if t == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
s:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if u == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
t:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if v == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
u:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if w == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	az = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
v:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if x == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < aB {
		goto w
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aC
	if aC != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
w:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if y == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aD {
		goto x
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aE
	if aE != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
x:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if z == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = 0
	aF = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aF {
		goto y
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aG
	if aG != 0 {
		goto y
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
y:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if A == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	aH = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aH {
		goto z
	}
	aI = aH + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aI
	if aI != 0 {
		goto z
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
z:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if B == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aJ {
		goto A
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = aK
	if aK != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
A:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if C == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aL {
		goto B
	}
	aM = aL + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = aM
	if aM != 0 {
		goto B
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
B:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if D == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	aN = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aN {
		goto C
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aO
	if aO != 0 {
		goto C
	}
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
C:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if E == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = 0
	aP = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aP {
		goto D
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aQ
	if aQ != 0 {
		goto D
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
D:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if F == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < aR {
		goto E
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = aS
	if aS != 0 {
		goto E
	}
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
E:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if G == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = 0
	aT = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < aT {
		goto F
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = aU
	if aU != 0 {
		goto F
	}
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
F:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if H == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = 0
	aV = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aV {
		goto G
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aW
	if aW != 0 {
		goto G
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
G:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if I == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < aX {
		goto H
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(I))) = aY
	if aY != 0 {
		goto H
	}
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
H:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if J == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = 0
	aZ = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < aZ {
		goto I
	}
	a0 = aZ + -1
	*(*int32)(unsafe.Add(a, uint32(J))) = a0
	if a0 != 0 {
		goto I
	}
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
I:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+160))
	m.T0[a9].(func(*base.Module, int32))(m, l0)
	a = m.M
J:
	return
}
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Y, a3, b, a4, O, P, Z, Q, a5, a6, p, B, a7, a8, a9, C int32
	var aa, f, g, D, ba, bb, bc, ab, ac, bd, ad, be, ae, bf, bg, q int32
	var E, af, bh, bi, bj, ag, ah, bk, ai, bl, aj, bm, bn, r, ak, bo int32
	var bp, bq, al, am, F, j, an, br, R, bs, x, ao, ap, bt, bu, bv int32
	var aq, d, ar, bw, bx, as, at, au, G, by, av, bz, H, S, I, J int32
	var aw, K, c, y, i, e, bA, bB, ax, bC, T, ay, U, az, aA, V int32
	var W, aB, aC, bD, bE, bF, aD, aE, aF, aG, aH, bG, bH, bI, aI, aJ int32
	var L, h, aK, aL, bJ, bK, bL, aM, bM, bN, s, bO, aN, aO, aP, u int32
	var v, w, aQ, X, k, l, n, o, aR, aS, aT, aU, aV, aW, aX, aY int32
	var z, aZ, t, N, a0, a1, a2, A int32
	var bP int64
	_, _ = a9, bc
	Y = 0
	a3 = m.G0
	b = a3 - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = Y
	a4 = m.G1
	bP = *(*int64)(unsafe.Add(a, uint32(a4)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bP
	if l3 == Y {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if O < 0 {
		goto a
	}
	if O == 0 {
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
	D = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = D + 11731
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D + 122704
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, D+122245, b)
	a = m.M
a:
	a2 = m.G1
	Fn7562(m, a2+11705, 978, a2+2283)
	a = m.M
	A = 0
d:
	m.G0 = b + 80
	return A
e:
	N = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if N == 0 {
		A = t
		goto d
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < a0 {
		A = t
		goto d
	}
	a1 = a0 + -1
	*(*int32)(unsafe.Add(a, uint32(N))) = a1
	if a1 != 0 {
		A = t
		goto d
	}
	m.Env.X_Py_Dealloc(m, N)
	a = m.M
	A = t
	goto d
b:
	aZ = m.G1
	Fn7562(m, aZ+11705, z, aZ+2283)
	a = m.M
	t = 0
	goto e
D:
	bd = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[91])))
	be = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(be)+72))
	if ae == 0 {
		goto E
	}
	bf = m.T0[ae].(func(*base.Module, int32, int32) int32)(m, f, ad)
	a = m.M
	q = bf
F:
	E = 988
	if q == 0 {
		aQ = E
		goto r
	}
	af = 0
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[91])))
	bj = m.Env.PyDict_SetItem(m, g, bi, q)
	a = m.M
	if af <= bj {
		goto G
	}
	k = af
	l = 0
	n = E
	o = q
f:
	aR = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aR {
		goto s
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aS
	if aS != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
s:
	if o == 0 {
		goto h
	}
	aT = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aT {
		goto h
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aU
	if aU != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
h:
	if k == 0 {
		goto i
	}
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aV {
		goto i
	}
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aW
	if aW != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
i:
	if l == 0 {
		z = n
		goto b
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aX {
		z = n
		goto b
	}
	aY = aX + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = aY
	if aY != 0 {
		z = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	z = n
	goto b
H:
	if p == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ab {
		goto a
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = ac
	if ac != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	goto a
j:
	g = m.Env.PyDict_New(m)
	a = m.M
	if g != 0 {
		goto D
	}
	z = 988
	goto b
p:
	if l2 != 1 {
		goto C
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < aa {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = aa + 1
I:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = C
	f = C
	goto j
q:
	Q = 0
	a5 = m.G1
	a6 = Fn7687(m, l3, l1+l2<<2, b+64, Q, b+76, l2, O, a5+11731, Q)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if a6 < Q {
		goto H
	}
	if l2 != 0 {
		f = p
		goto j
	}
	if p != 0 {
		f = p
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 11731
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 122704
	a7 = m.G10
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	a9 = m.Env.PyErr_Format(m, a8, B+122245, b+32)
	a = m.M
	goto a
B:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Z {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Z + 1
J:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = P
	goto q
E:
	bg = m.Env.PyObject_GetAttr(m, f, ad)
	a = m.M
	q = bg
	goto F
r:
	X = 0
	k = X
	l = X
	n = aQ
	o = X
	goto f
G:
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
t:
	bk = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[92])))
	bl = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aj = *(*int32)(unsafe.Add(a, uint32(bl)+72))
	if aj == 0 {
		goto K
	}
	bm = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, f, ai)
	a = m.M
	r = bm
L:
	if r != 0 {
		goto M
	}
	aQ = 989
	goto r
K:
	bn = m.Env.PyObject_GetAttr(m, f, ai)
	a = m.M
	r = bn
	goto L
M:
	ak = 0
	bo = m.G1
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[92])))
	bq = m.Env.PyDict_SetItem(m, g, bp, r)
	a = m.M
	if !(ak <= bq) {
		k = ak
		l = 0
		n = E
		o = r
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < al {
		goto u
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = am
	if am != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
u:
	F = 0
	j = m.Env.PyDict_New(m)
	a = m.M
	if j == F {
		goto k
	}
	an = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[93])))
	R = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[94])))
	bs = *(*int32)(unsafe.Add(a, uint32(R)+12))
	x = m.Env.X_PyDict_GetItem_KnownHash(m, br, R, bs)
	a = m.M
	if x == 0 {
		goto N
	}
	ao = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ao {
		d = x
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = ao + 1
	d = x
v:
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bw = m.G28
	if ar == bw {
		goto O
	}
	bx = m.G29
	if ar != bx {
		goto P
	}
O:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	if as <= 1073741823 {
		goto Q
	}
	K = 0
	c = d
	y = 0
l:
	i = K
	e = 0
m:
	if y != 0 {
		goto R
	}
	bA = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bB = m.G28
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bA != bB {
		goto S
	}
	if ax <= i {
		goto g
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	T = *(*int32)(unsafe.Add(a, uint32(bC+i<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(T)))
	if ay < 1073741824 {
		aA = ay
		V = T
		goto w
	}
	W = T
x:
	L = i + 1
	h = W
T:
	if e == 0 {
		goto n
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aK {
		goto n
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aL
	if aL != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
n:
	bJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+87)))
	if bK&16 == 0 {
		goto y
	}
	bL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(bL)+72))
	if aM == 0 {
		goto y
	}
	bM = m.T0[aM].(func(*base.Module, int32, int32) int32)(m, f, h)
	a = m.M
	s = bM
U:
	if s != 0 {
		goto V
	}
	u = 0
	v = h
	w = c
c:
	Fn7518(m, v)
	a = m.M
	k = u
	l = w
	n = 990
	o = j
	goto f
k:
	aP = 0
	u = aP
	v = F
	w = aP
	goto c
N:
	ap = m.Env.PyErr_Occurred(m)
	a = m.M
	if ap == 0 {
		goto W
	}
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, ap, bu)
	a = m.M
	if bv == 0 {
		goto k
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aq = Fn7565(m, R)
	a = m.M
	if aq == 0 {
		goto k
	}
	d = aq
	goto v
z:
	if 1073741823 < S {
		K = H
		c = I
		y = J
		goto l
	}
	aw = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		K = H
		c = I
		y = J
		goto l
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	K = H
	c = I
	y = J
	goto l
P:
	G = m.Env.PyObject_GetIter(m, d)
	a = m.M
	if G != 0 {
		goto X
	}
	u = d
	v = F
	w = 0
	goto c
Q:
	at = as + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = at
	au = 0
	H = au
	S = at
	I = d
	J = au
	goto z
X:
	by = *(*int32)(unsafe.Add(a, uint32(G)+4))
	av = *(*int32)(unsafe.Add(a, uint32(by)+112))
	if av == 0 {
		u = d
		v = F
		w = G
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(d)))
	H = -1
	S = bz
	I = G
	J = av
	goto z
g:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aD {
		goto A
	}
	aE = aD + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aE
	if aE != 0 {
		goto A
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
A:
	if e == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aF {
		goto o
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aG
	if aG != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aH = 0
	bG = m.G1
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+uint32(_consts[95])))
	bI = m.Env.PyDict_SetItem(m, g, bH, j)
	a = m.M
	if aH <= bI {
		goto Y
	}
	k = aH
	l = 0
	n = E
	o = j
	goto f
R:
	aB = m.T0[y].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	if aB != 0 {
		L = i
		h = aB
		goto T
	}
	aC = m.Env.PyErr_Occurred(m)
	a = m.M
	if aC == 0 {
		goto g
	}
	bD = m.G18
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	bF = Fn7585(m, aC, bE)
	a = m.M
	if bF != 0 {
		goto Z
	}
	u = 0
	v = e
	w = c
	goto c
w:
	*(*int32)(unsafe.Add(a, uint32(V))) = aA + 1
	W = V
	goto x
S:
	if ax <= i {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+16+i<<2)))
	az = *(*int32)(unsafe.Add(a, uint32(U)))
	if 1073741823 < az {
		W = U
		goto x
	}
	aA = az
	V = U
	goto w
Z:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto g
Y:
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		t = g
		goto e
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		t = g
		goto e
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	t = g
	goto e
y:
	bN = m.Env.PyObject_GetAttr(m, f, h)
	a = m.M
	s = bN
	goto U
V:
	bO = m.Env.PyDict_SetItem(m, j, h, s)
	a = m.M
	if bO != 0 {
		u = s
		v = h
		w = c
		goto c
	}
	aN = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < aN {
		i = L
		e = h
		goto m
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = aO
	if aO != 0 {
		i = L
		e = h
		goto m
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
	i = L
	e = h
	goto m
}
func Fn7768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, a7, b, T, U, D, E, V, F, a8, a9, g, t, W, G, X int32
	var ba, Y, bb, Z, H, bc, bd, aa, be, bf, I, ab, J, ac, K, ad int32
	var u, bg, ae, bh, bi, bj, af, bk, bl, bm, h, bn, ag, ah, bo, bp int32
	var bq, ai, aj, v, ak, al, w, am, an, ao, j, k, ap, br, L, bs int32
	var l, aq, ar, as, bt, bu, bv, N, bw, O, i, at, x, bx, P, by int32
	var bz, au, bA, bB, n, av, aw, ax, ay, az, bC, Q, bD, o, aA, aB int32
	var bE, bF, bG, aC, d, bH, bI, y, e, aD, aE, aF, aG, bJ, aH, R int32
	var bK, aI, p, q, f, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT int32
	var aU, z, aV, aW, aX, aY, aZ, c, a0, r, A, a1, a2, B, a3, a4 int32
	var C, a5, a6, s int32
	var bL, bM int64
	_ = bq
	S = 0
	a7 = m.G0
	b = a7 - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 0
	T = m.G1
	bL = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[96])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[97])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l3 == S {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if D <= -1 {
		goto b
	}
	if D == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 27388
	bn = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bn
	if -1 < l2 {
		goto A
	}
	ag = h + 6849
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	if -1 < l2 {
		goto C
	}
	ah = h + 27185
D:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ah
	bo = m.G10
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_Format(m, bp, h+122245, b)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if v == 0 {
		goto d
	}
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < ak {
		goto d
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = al
	if al != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto e
	}
	am = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < am {
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = an
	if an != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
e:
	ao = m.G1
	Fn7562(m, ao+27341, 1687, ao+2283)
	a = m.M
	s = 0
c:
	m.G0 = b + 64
	return s
f:
	ap = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[93])))
	L = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[98])))
	bs = *(*int32)(unsafe.Add(a, uint32(L)+12))
	l = m.Env.X_PyDict_GetItem_KnownHash(m, br, L, bs)
	a = m.M
	if l == 0 {
		goto E
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < aq {
		x = l
		goto g
	}
	ar = aq + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = ar
	O = ar
	i = l
F:
	if 1073741823 < O {
		x = i
		goto g
	}
	at = O + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = at
	if at != 0 {
		x = i
		goto g
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	x = i
g:
	bx = m.G5
	if k == bx {
		goto n
	}
	if j == x {
		goto n
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = P
	by = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(by)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bz
	au = 1717
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	n = Fn7547(m, bB, b+36, -2147483647, P)
	a = m.M
	if n == P {
		c = au
		goto a
	}
	av = 0
	Fn7596(m, n, av, av)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < aw {
		c = au
		goto a
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	ay = 1717
	if ax == 0 {
		aY = ay
		aZ = n
		goto o
	}
	c = ay
a:
	a0 = m.G1
	Fn7562(m, a0+27341, c, a0+2283)
	a = m.M
	r = 0
G:
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A == 0 {
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a1 {
		goto h
	}
	a2 = a1 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a2
	if a2 != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
h:
	B = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B == 0 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < a3 {
		goto i
	}
	a4 = a3 + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = a4
	if a4 != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, B)
	a = m.M
i:
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		s = r
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < a5 {
		s = r
		goto c
	}
	a6 = a5 + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = a6
	if a6 != 0 {
		s = r
		goto c
	}
	m.Env.X_Py_Dealloc(m, C)
	a = m.M
	s = r
	goto c
H:
	if g == 0 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ai {
		goto b
	}
	aj = ai + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = aj
	if aj != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	goto b
l:
	switch l2 {
	case 0:
		goto I
	case 1:
		goto J
	default:
		goto z
	}
m:
	F = 0
	a8 = m.G1
	a9 = Fn7687(m, l3, l1+l2<<2, b+32, F, b+48, l2, D, a8+27388, F)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if a9 < F {
		goto H
	}
	if g != 0 {
		G = g
		goto K
	}
	t = *(*int32)(unsafe.Add(a, uint32(U)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = t
	G = t
K:
	X = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if X != 0 {
		H = X
		goto M
	}
	ba = m.G5
	Y = *(*int32)(unsafe.Add(a, uint32(ba)))
	if 1073741823 < Y {
		goto N
	}
	bb = m.G5
	*(*int32)(unsafe.Add(a, uint32(bb))) = Y + 1
N:
	Z = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Z
	H = Z
M:
	bc = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if bc != 0 {
		j = G
		k = H
		goto f
	}
	bd = m.G21
	aa = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 1073741823 < aa {
		goto O
	}
	be = m.G21
	*(*int32)(unsafe.Add(a, uint32(be))) = aa + 1
O:
	bf = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bf
	j = G
	k = H
	goto f
y:
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < V {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = V + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = E
	goto m
j:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	bg = m.G5
	ae = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 1073741823 < ae {
		goto Q
	}
	bh = m.G5
	*(*int32)(unsafe.Add(a, uint32(bh))) = ae + 1
Q:
	bi = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bi
	bj = m.G21
	af = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < af {
		goto R
	}
	bk = m.G21
	*(*int32)(unsafe.Add(a, uint32(bk))) = af + 1
R:
	bl = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = bl
	bm = m.G5
	j = u
	k = bm
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(K))) = ad + 1
	u = K
	goto j
I:
	J = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ac {
		u = J
		goto j
	}
	K = J
	ad = ac
	goto p
J:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	ab = *(*int32)(unsafe.Add(a, uint32(I)))
	if ab < 1073741824 {
		K = I
		ad = ab
		goto p
	}
	u = I
	goto j
A:
	ag = h + 6388
	goto B
C:
	ah = h + 122704
	goto D
E:
	as = m.Env.PyErr_Occurred(m)
	a = m.M
	if as == 0 {
		goto q
	}
	bt = m.G13
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_GivenExceptionMatches(m, as, bu)
	a = m.M
	if bv != 0 {
		goto S
	}
	c = 1716
	goto a
q:
	N = Fn7565(m, L)
	a = m.M
	if N != 0 {
		goto T
	}
	c = 1716
	goto a
S:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto q
T:
	bw = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bw
	i = N
	goto F
o:
	m.Env.X_Py_Dealloc(m, aZ)
	a = m.M
	c = aY
	goto a
n:
	az = m.G1
	bC = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[93])))
	Q = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[99])))
	bD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	o = m.Env.X_PyDict_GetItem_KnownHash(m, bC, Q, bD)
	a = m.M
	if o == 0 {
		goto U
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < aA {
		d = o
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = aA + 1
	d = o
r:
	bH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bI = m.G27
	if bH != bI {
		goto V
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aD = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aD {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = aD + 1
W:
	aE = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aE {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aE + 1
X:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aF {
		goto s
	}
	aG = aF + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aG
	if aG != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
s:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	bJ = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(bJ)+uint32(_consts[100])))
	if aH == 0 {
		goto Y
	}
	p = y
	q = e
	f = aH
	aJ = b + 32
	aK = 2
Z:
	aL = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aL {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = aL + 1
aa:
	aM = m.Env.PyObject_Vectorcall(m, p, aJ, aK, f)
	a = m.M
	if q == 0 {
		goto k
	}
	aN = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < aN {
		goto k
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = aO
	if aO != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, q)
	a = m.M
k:
	aP = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aP {
		goto t
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aQ
	if aQ != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
t:
	aR = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aR {
		goto u
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aS
	if aS != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
u:
	if aM != 0 {
		r = aM
		goto G
	}
	c = 1719
	goto a
U:
	aB = m.Env.PyErr_Occurred(m)
	a = m.M
	if aB == 0 {
		goto v
	}
	bE = m.G13
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = m.Env.PyErr_GivenExceptionMatches(m, aB, bF)
	a = m.M
	if bG != 0 {
		goto ab
	}
	c = 1719
	goto a
v:
	aC = Fn7565(m, Q)
	a = m.M
	if aC != 0 {
		d = aC
		goto r
	}
	c = 1719
	goto a
ab:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto v
w:
	aV = *(*int32)(unsafe.Add(a, uint32(z)))
	if aV <= 1073741823 {
		goto ac
	}
	c = 1719
	goto a
Y:
	aT = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aT {
		goto x
	}
	aU = aT + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aU
	if aU != 0 {
		goto x
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
x:
	z = y
	goto w
V:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = j
	R = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = R
	bK = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(bK)+uint32(_consts[100])))
	if aI == R {
		z = d
		goto w
	}
	p = d
	q = R
	f = aI
	aJ = b + 36
	aK = -2147483647
	goto Z
ac:
	aW = aV + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aW
	aX = 1719
	if aW != 0 {
		c = aX
		goto a
	}
	aY = aX
	aZ = z
	goto o
}
func Fn8319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, aP, b, R, n, S, B, T, C, U, D, V, aQ, aR, E, W int32
	var F, X, G, Y, o, aS, aT, aU, aV, aW, Z, aa, H, I, aX, J int32
	var K, i, j, aY, aZ, a0, a1, ab, a2, ac, f, d, L, a3, ad, a4 int32
	var a5, g, ae, N, af, ag, ah, ai, aj, ak, O, a6, al, a7, a8, a9 int32
	var ba, bb, bc, bd, be, bf, bg, bh, p, am, an, c, P, bi, ao, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, bt, q, e, ap, bu, bv, aq int32
	var bw, bx, ar, as, at, au, av, aw, r, s, t, ax, ay, az, aA, aB int32
	var h, u, aC, aD, v, aE, aF, w, aG, aH, k, x, by, bz, bA, y int32
	var aI, aJ, z, aK, aL, A, aM, aN, aO, l int32
	var bB, bC int64
	_, _ = aU, bA
	Q = 0
	aP = m.G0
	b = aP - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	R = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(R)+uint32(_consts[103])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bC
	if l3 == Q {
		goto m
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto b
	}
	if n == 0 {
		goto m
	}
	S = l1 + l2<<2
	switch l2 {
	case 0:
		goto w
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 3
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + 65594
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o + 27185
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, o+122245, b)
	a = m.M
c:
	z = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if z == 0 {
		goto f
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < aK {
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aL
	if aL != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if A == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aM {
		goto g
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aN
	if aN != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
g:
	aO = m.G1
	Fn8000(m, aO+65554, 2674, aO+3548)
	a = m.M
	l = 0
d:
	m.G0 = b + 96
	return l
b:
	y = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if y == 0 {
		goto c
	}
	aI = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aI {
		goto c
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aJ
	if aJ != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b+48))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 65594
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27185
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, x+122245, b+32)
	a = m.M
	goto b
z:
	k = j + 2
	goto a
A:
	k = j + 3
	goto a
B:
	k = l2 + I
	goto a
e:
	a2 = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[104])))
	f = *(*int32)(unsafe.Add(a, uint32(b)+72))
	d = *(*int32)(unsafe.Add(a, uint32(b)+68))
	L = *(*int32)(unsafe.Add(a, uint32(b)+64))
	a3 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(a3)+72))
	if ad == 0 {
		goto C
	}
	a4 = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, L, ac)
	a = m.M
	g = a4
D:
	ae = 2691
	if g != 0 {
		goto E
	}
	am = ae
	an = 0
F:
	r = 0
	s = am
	t = an
h:
	Fn7968(m, r)
	a = m.M
	Fn7968(m, t)
	a = m.M
	ax = m.G1
	Fn8000(m, ax+65554, s, ax+3548)
	a = m.M
	h = 0
i:
	u = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if u == 0 {
		goto j
	}
	aC = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < aC {
		goto j
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = aD
	if aD != 0 {
		goto j
	}
	m.Env.X_Py_Dealloc(m, u)
	a = m.M
j:
	v = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if v == 0 {
		goto k
	}
	aE = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aE {
		goto k
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aF
	if aF != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if w == 0 {
		l = h
		goto d
	}
	aG = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aG {
		l = h
		goto d
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aH
	if aH != 0 {
		l = h
		goto d
	}
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
	l = h
	goto d
p:
	Z = 3
	aa = l2 & Z
	if aa == Z {
		K = l2
		goto G
	}
	H = b + 64 + l2<<2
	I = 0
H:
	aX = *(*int32)(unsafe.Add(a, uint32(H)))
	if aX == 0 {
		goto B
	}
	J = I + 1
	if aa^J != 3 {
		H = H + 4
		I = J
		goto H
	}
	K = l2 + J
G:
	if uint32(l2) < 3 {
		goto e
	}
	i = b + 64 + K<<2
	j = K
I:
	aY = *(*int32)(unsafe.Add(a, uint32(i)))
	if aY == 0 {
		k = j
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if aZ != 0 {
		goto J
	}
	k = j + 1
	goto a
w:
	aV = m.G1
	aW = Fn8137(m, l3, S, b+80, b+64, l2, n, aV+65594)
	a = m.M
	if aW < 0 {
		goto b
	}
	goto p
m:
	if l2 != 3 {
		goto y
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < W {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = W + 1
K:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < X {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = X + 1
L:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = F
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < Y {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = Y + 1
M:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = G
	goto e
n:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < V {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = V + 1
N:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = D
	aQ = m.G1
	aR = Fn8137(m, l3, S, b+80, b+64, l2, n, aQ+65594)
	a = m.M
	if aR < 0 {
		goto b
	}
	if 2 < uint32(l2) {
		goto e
	}
	goto p
o:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < U {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = U + 1
O:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = C
	goto n
x:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < T {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = T + 1
P:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = B
	goto o
J:
	a0 = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if a0 == 0 {
		goto z
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(i+12)))
	if a1 == 0 {
		goto A
	}
	ab = j + 4
	if ab != 3 {
		i = i + 16
		j = ab
		goto I
	}
	goto e
C:
	a5 = m.Env.PyObject_GetAttr(m, L, ac)
	a = m.M
	g = a5
	goto D
Q:
	ay = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ay {
		goto q
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = az
	if az != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
q:
	aA = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aA {
		goto r
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aB
	if aB != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
r:
	h = aw
	goto i
l:
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bi = m.G26
	if P != bi {
		goto R
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ao {
		e = d
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = ao + 1
	e = d
s:
	ap = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[105])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = c
	aq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = e
	bw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(e)+16))
	as = 25
	at = 31
	au = 2
	av = 7
	aw = Fn8172(m, b+80, 4, bw+bx+3, ar<<(uint(as)%32)>>(uint(at)%32)+int32(uint32(ar)>>(uint(au)%32))&av|(aq<<(uint(as)%32)>>(uint(at)%32)+int32(uint32(aq)>>(uint(au)%32))&av))
	a = m.M
	if aw != 0 {
		goto Q
	}
	r = c
	s = 2693
	t = e
	goto h
E:
	N = 0
	af = m.Env.PySequence_Contains(m, g, d)
	a = m.M
	if !(N <= af) {
		r = g
		s = ae
		t = N
		goto h
	}
	ag = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ag {
		goto t
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ah
	if ah != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
t:
	if af != 1 {
		goto S
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		h = ai
		goto i
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	h = ak
	goto i
S:
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	a6 = m.G26
	if O != a6 {
		goto T
	}
	al = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < al {
		c = f
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = al + 1
	c = f
	goto l
T:
	a7 = m.G24
	if O != a7 {
		goto U
	}
	a8 = m.G24
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	ba = m.T0[a9].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	p = ba
u:
	if p != 0 {
		c = p
		goto l
	}
	am = 2693
	an = 0
	goto F
U:
	bb = m.G25
	if O == bb {
		bc = m.G25
		bd = *(*int32)(unsafe.Add(a, uint32(bc)+44))
		be = m.T0[bd].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		p = be
		goto u
	}
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[107])))
	bh = m.Env.PyObject_Format(m, f, bg)
	a = m.M
	p = bh
	goto u
R:
	bj = m.G24
	if P != bj {
		goto V
	}
	bk = m.G24
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+44))
	bm = m.T0[bl].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	q = bm
v:
	if q != 0 {
		e = q
		goto s
	}
	r = c
	s = 2693
	t = N
	goto h
V:
	bn = m.G25
	if P == bn {
		bo = m.G25
		bp = *(*int32)(unsafe.Add(a, uint32(bo)+44))
		bq = m.T0[bp].(func(*base.Module, int32) int32)(m, d)
		a = m.M
		q = bq
		goto v
	}
	br = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(br)+uint32(_consts[107])))
	bt = m.Env.PyObject_Format(m, d, bs)
	a = m.M
	q = bt
	goto v
}
func Fn10446(m *base.Module) int32 {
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
	ac = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110])))
	af = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[111])))
	ag = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[112])))
	A = Fn10463(m, b+76, b+80, ae, af, ag, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[113]))) = A
	if A == 0 {
		goto a
	}
	s = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110])))
	ak = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	al = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	B = Fn10463(m, b+72, b+80, aj, ak, al, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))) = B
	if B == 0 {
		goto a
	}
	k = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = an
	ao = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[110])))
	aq = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[111])))
	ar = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[120])))
	C = Fn10463(m, b+68, b+80, ap, aq, ar, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[121]))) = C
	if C == 0 {
		goto a
	}
	e = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = at
	au = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = au
	av = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
	az = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	D = Fn10463(m, b+64, b+80, ay, az, aA, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = D
	if D == 0 {
		goto a
	}
	g = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[110])))
	aG = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[134])))
	aH = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135])))
	E = Fn10463(m, b+60, b+80, aF, aG, aH, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[136]))) = E
	if E == 0 {
		goto a
	}
	t = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	aL = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[138])))
	aM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[139])))
	F = Fn10463(m, b+56, b+80, aK, aL, aM, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[140]))) = F
	if F == 0 {
		goto a
	}
	u = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[110])))
	aQ = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[142])))
	aR = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[143])))
	G = Fn10463(m, b+52, b+80, aP, aQ, aR, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[144]))) = G
	if G == 0 {
		goto a
	}
	h = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	aX = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[134])))
	aY = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[147])))
	H = Fn10463(m, b+48, b+80, aW, aX, aY, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[148]))) = H
	if H == 0 {
		goto a
	}
	l = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	a0 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a0
	a1 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = a1
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[110])))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[122])))
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	I = Fn10463(m, b+44, b+80, a2, a3, a4, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[151]))) = I
	if I == 0 {
		goto a
	}
	n = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = a5
	a6 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = a6
	a7 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110])))
	a9 = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[154])))
	ba = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[155])))
	J = Fn10463(m, b+40, b+80, a8, a9, ba, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[156]))) = J
	if J == 0 {
		goto a
	}
	i = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bd
	be = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = be
	bf = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	bg = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[159])))
	bh = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	K = Fn10463(m, b+36, b+80, bf, bg, bh, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = K
	if K == 0 {
		goto a
	}
	v = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	bl = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[142])))
	bm = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[163])))
	L = Fn10463(m, b+32, b+80, bk, bl, bm, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[164]))) = L
	if L == 0 {
		goto a
	}
	o = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bn
	N = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = N
	bo = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[110])))
	bq = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[166])))
	br = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	O = Fn10463(m, b+28, b+80, bp, bq, br, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[168]))) = O
	if O == 0 {
		goto a
	}
	p = m.G1
	bs = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bs
	P = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = P
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[171])))
	Q = Fn10463(m, b+24, b+80, bu, bv, bw, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[172]))) = Q
	if Q == 0 {
		goto a
	}
	f = m.G1
	bx = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bz
	R = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = R
	bA = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
	bC = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[176])))
	bD = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177])))
	S = Fn10463(m, b+20, b+80, bB, bC, bD, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178]))) = S
	if S == 0 {
		goto a
	}
	d = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bE
	bF = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = bH
	bI = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = bI
	bJ = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[181])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[110])))
	bN = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[183])))
	bO = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[184])))
	bP = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[185])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bP
	T = Fn10463(m, b+16, b+80, bM, bN, bO, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[186]))) = T
	if T == 0 {
		goto a
	}
	q = m.G1
	bQ = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[188])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bR
	bS = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[110])))
	bU = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[190])))
	bV = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[191])))
	U = Fn10463(m, b+12, b+80, bT, bU, bV, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[192]))) = U
	if U == 0 {
		goto a
	}
	j = m.G1
	bW = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[187])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[193])))
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[194])))
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bY
	bZ = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[195])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bZ
	b0 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	b1 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[196])))
	b2 = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[197])))
	V = Fn10463(m, b+8, b+80, b0, b1, b2, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198]))) = V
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
func Fn10587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, aQ, b, aR, I, J, O, aS, aT, j, y, aU, aV, aW, z, P int32
	var e, Q, aX, aY, R, aZ, a0, A, a1, a2, a3, S, T, a4, k, U int32
	var a5, a6, d, V, W, X, Y, a7, a8, c, Z, aa, a9, ba, bb, bc int32
	var ab, ac, ad, B, ae, bd, af, ag, n, be, bf, ah, ai, aj, ak, al int32
	var am, l, an, bg, s, bh, bi, bj, bk, bl, f, ao, ap, bm, bn, aq int32
	var bo, bp, bq, t, C, ar, as, at, u, au, br, bs, bt, av, o, aw int32
	var ax, bu, bv, p, ay, az, D, aA, aB, v, aC, aD, aE, bw, E, K int32
	var aF, aG, aH, aI, L, F, G, bx, q, r, w, aJ, g, h, aK, aL int32
	var i, H, aM, aN, aO, x int32
	var by, aP int64
	_, _, _, _ = aW, a3, be, bt
	N = 0
	aQ = m.G0
	b = aQ - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	aR = m.G1
	by = *(*int64)(unsafe.Add(a, uint32(aR)+uint32(_consts[199])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = by
	if l3 == N {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I < 0 {
		goto a
	}
	if I == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 4936
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 122704
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, A+122245, b)
	a = m.M
a:
	aO = m.G1
	Fn10462(m, aO+4909, 90, aO+1578)
	a = m.M
	x = 0
b:
	m.G0 = b + 64
	return x
m:
	if k != 0 {
		goto y
	}
	U = m.G1
	Fn10462(m, U+4909, 91, U+1578)
	a = m.M
	i = 0
c:
	H = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if H == 0 {
		x = i
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aM {
		x = i
		goto b
	}
	aN = aM + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = aN
	if aN != 0 {
		x = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	x = i
	goto b
z:
	a4 = m.Env.PyObject_GetItem(m, e, R)
	a = m.M
	k = a4
	goto m
A:
	if j == 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	goto a
f:
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aX = m.G9
	aY = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[200])))
	if Q == aX {
		goto B
	}
	aZ = m.G33
	if Q != aZ {
		goto z
	}
B:
	a0 = Fn10583(m, e, R)
	a = m.M
	k = a0
	goto m
k:
	if l2 != 1 {
		goto x
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < P {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = z
	e = z
	goto f
l:
	aS = m.G1
	aT = Fn10563(m, l3, l1+l2<<2, b+56, b+52, l2, I, aS+4936)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if aT < 0 {
		goto A
	}
	if l2 != 0 {
		e = j
		goto f
	}
	if j != 0 {
		e = j
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 4936
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, y+122245, b+32)
	a = m.M
	goto a
w:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < O {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = O + 1
D:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = J
	goto l
y:
	a5 = m.G1
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[201])))
	d = m.Env.PyNumber_Add(m, a6, k)
	a = m.M
	if d != 0 {
		goto E
	}
	E = k
	K = 0
	aF = 91
F:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aG {
		goto n
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aH
	if aH != 0 {
		goto n
	}
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
n:
	aI = m.G1
	Fn10462(m, aI+4909, aF, aI+1578)
	a = m.M
	L = 0
	if d == L {
		g = L
		h = K
		goto d
	}
	F = L
	G = K
g:
	bx = *(*int32)(unsafe.Add(a, uint32(d)))
	q = F
	r = G
	w = bx
h:
	if 1073741823 < w {
		g = q
		h = r
		goto d
	}
	aJ = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aJ
	if aJ != 0 {
		g = q
		h = r
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = q
	h = r
d:
	if h == 0 {
		i = g
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aK {
		i = g
		goto c
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	if aL != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	i = g
	goto c
E:
	V = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < V {
		goto o
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = W
	if W != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
o:
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
G:
	Y = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a7
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[202])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	c = m.Env.PyObject_VectorcallMethod(m, a8, b+56, int32(-2147483646), int32(0))
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Z {
		goto p
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	if aa != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
p:
	if c != 0 {
		goto H
	}
	u = 92
e:
	au = m.G1
	Fn10462(m, au+4909, u, au+1578)
	a = m.M
	br = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = c
	w = br
	goto h
i:
	aC = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < aC {
		goto q
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = aD
	if aD != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
q:
	aE = m.G1
	Fn10462(m, aE+4909, 94, aE+1578)
	a = m.M
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	q = 0
	r = c
	w = bw
	goto h
I:
	bs = m.G5
	bt = Fn10481(m, f, bs, b+56)
	a = m.M
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(av)
	o = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if o == av {
		v = f
		goto i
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
	bu = m.G1
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+uint32(_consts[203])))
	p = m.Env.PyUnicode_Join(m, bv, o)
	a = m.M
	if p != 0 {
		goto J
	}
	E = o
	K = c
	aF = 94
	goto F
H:
	a9 = m.G22
	if c == a9 {
		goto s
	}
	ba = m.G21
	if c == ba {
		goto s
	}
	bb = m.G5
	if c != bb {
		goto K
	}
s:
	bc = m.G22
	ac = base.B2i32(c == bc)
L:
	if ac == 0 {
		goto M
	}
	ad = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[204])))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[205])))
	if ae < 1 {
		goto t
	}
	bd = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if bd != 20 {
		goto t
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[205]))) = ag
	n = *(*int32)(unsafe.Add(a, uint32(af+1000884+ag<<2)+1036))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = 0
	aP = 0
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = aP
	*(*int64)(unsafe.Add(a, uint32(n))) = aP
	be = m.Env.PyObject_Init(m, n, B)
	a = m.M
	m.Env.PyObject_GC_Track(m, n)
	a = m.M
	l = n
N:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < an {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = an + 1
O:
	bg = m.G2
	s = m.G1
	bh = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[206])))
	bi = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[121])))
	bj = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[111])))
	bk = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[207])))
	bl = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[208])))
	f = Fn10582(m, bh, bg+5747, bi, l, bj, bk, bl)
	a = m.M
	if f == 0 {
		t = l
		goto j
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ao {
		goto u
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ap
	if ap != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
u:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+60)))
	bn = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(bn)
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = aq
	if bm == aq {
		goto I
	}
	bo = m.G1
	bp = m.G17
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	m.Env.PyErr_SetString(m, bq, bo+54409)
	a = m.M
	v = f
	goto i
K:
	ab = m.Env.PyObject_IsTrue(m, c)
	a = m.M
	if 0 <= ab {
		ac = ab
		goto L
	}
	u = 93
	goto e
j:
	C = 94
	ar = m.G1
	Fn10462(m, ar+32198, C, ar+1578)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < as {
		u = C
		goto e
	}
	at = as + -1
	*(*int32)(unsafe.Add(a, uint32(t))) = at
	if at != 0 {
		u = C
		goto e
	}
	m.Env.X_Py_Dealloc(m, t)
	a = m.M
	u = C
	goto e
M:
	al = *(*int32)(unsafe.Add(a, uint32(d)))
	if al <= 1073741823 {
		goto P
	}
	g = d
	h = c
	goto d
t:
	bf = *(*int32)(unsafe.Add(a, uint32(B)+152))
	ah = m.T0[bf].(func(*base.Module, int32, int32) int32)(m, B, 0)
	a = m.M
	if ah != 0 {
		l = ah
		goto N
	}
	ai = m.G5
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		t = ai
		goto j
	}
	ak = m.G5
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj + 1
	t = ak
	goto j
P:
	am = al + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = am
	q = d
	r = c
	w = am
	goto h
J:
	ay = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ay {
		goto v
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = az
	if az != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
v:
	D = m.Env.PyNumber_Add(m, d, p)
	a = m.M
	if D == 0 {
		v = p
		goto i
	}
	aA = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < aA {
		F = D
		G = c
		goto g
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aB
	if aB != 0 {
		F = D
		G = c
		goto g
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
	F = D
	G = c
	goto g
}
func Fn10735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[209])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[210])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+122245, b+16)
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
	Fn10618(m, Q+88507, 512, Q+1549)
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
	m.Env.PyErr_SetString(m, ba, a8+50908)
	a = m.M
b:
	aH = m.G1
	Fn10618(m, aH+88507, 513, aH+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+107563, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn10701(m, l3, H, b+96, A, b+88, l2, o, aX+92332, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 122704
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+122245, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92332
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[211])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+107563, b)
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
	aP = Fn10701(m, l3, H, b+96, y, b+88, l2, o, aO+92332, y)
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
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[214])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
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
	bn = m.G27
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
	h = Fn10626(m, k, ah, ai)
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[216])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[217])))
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
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn10621(m, C)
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
func Fn10736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aN = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[218])))
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = aN
	br = *(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[219])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p + 122704
	aU = m.G10
	aV = *(*int32)(unsafe.Add(a, uint32(aU)))
	aW = m.Env.PyErr_Format(m, aV, p+122245, b+16)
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
	Fn10618(m, Q+87786, 525, Q+1549)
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
	m.Env.PyErr_SetString(m, ba, a8+50908)
	a = m.M
b:
	aH = m.G1
	Fn10618(m, aH+87786, 526, aH+1549)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = K + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = a4
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, K+107563, b+48)
	a = m.M
	goto a
x:
	A = 0
	aX = m.G1
	aY = Fn10701(m, l3, H, b+96, A, b+88, l2, o, aX+92332, A)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = q + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = q + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = q + 122704
	a0 = m.G10
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = m.Env.PyErr_Format(m, a1, q+122245, b+64)
	a = m.M
	goto a
j:
	if l2 != 1 {
		goto z
	}
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 92332
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[220])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aQ
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, z+107563, b)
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
	aP = Fn10701(m, l3, H, b+96, y, b+88, l2, o, aO+92332, y)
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
	t = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[212])))
	B = *(*int32)(unsafe.Add(a, uint32(t)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[213])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[214])))
	C = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[215])))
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
	bn = m.G27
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
	h = Fn10626(m, k, ah, ai)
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[221])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[217])))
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
	bj = m.G13
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_GivenExceptionMatches(m, ab, bk)
	a = m.M
	if bl == 0 {
		goto h
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	ac = Fn10621(m, C)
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
func Fn11054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var S, aM, c, aN, F, G, T, aO, aP, l, w, aQ, aR, aS, x, U int32
	var b, V, W, aT, aU, g, X, Y, Z, aV, aa, aW, ab, aX, y, aY int32
	var aZ, a0, ac, ad, a1, d, z, ae, a2, h, a3, A, af, a4, H, ag int32
	var a5, ah, ai, i, a6, a7, a8, a9, ba, B, aj, ak, bb, q, I, al int32
	var J, am, an, ao, ap, r, aq, K, L, N, bc, bd, O, ar, be, bf int32
	var s, as, at, bg, bh, t, au, C, e, av, aw, n, bi, ax, ay, bj int32
	var az, bk, aA, bl, bm, bn, bo, bp, bq, br, bs, bt, bu, bv, bw, bx int32
	var u, by, bz, bA, P, aB, D, E, aC, aD, aE, aF, f, aG, Q, aH int32
	var aI, j, k, aJ, aK, aL, v int32
	var bB int64
	var o, bC, bD, bE, bF, bG, p, R float64
	_, _ = aS, a0
	S = 0
	aM = m.G0
	c = aM - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = S
	aN = m.G1
	bB = *(*int64)(unsafe.Add(a, uint32(aN)+uint32(_consts[222])))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bB
	if l3 == S {
		goto l
	}
	F = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if F < 0 {
		goto d
	}
	if F == 0 {
		goto l
	}
	switch l2 {
	case 0:
		goto m
	case 1:
		goto y
	default:
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 43119
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 122704
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, y+122245, c)
	a = m.M
d:
	aL = m.G1
	Fn11008(m, aL+43102, 23, aL+2726)
	a = m.M
	v = 0
f:
	m.G0 = c + 80
	return v
c:
	aJ = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aJ {
		v = j
		goto f
	}
	aK = aJ + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aK
	if aK != 0 {
		v = j
		goto f
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	v = j
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = aI + 1
	j = b
	k = b
	goto c
a:
	aG = m.G1
	Fn11008(m, aG+43102, f, aG+2726)
	a = m.M
	Q = 0
	aH = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aH == Q {
		v = Q
		goto f
	}
	j = Q
	k = aH
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
		goto A
	}
	if 1073741823 < z {
		goto p
	}
	ae = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	if ae != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
p:
	a2 = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(a2)+uint32(_consts[223])))
	a3 = m.G5
	if h == a3 {
		goto q
	}
	A = 1
	if d == h {
		e = A
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a4 = m.G25
	if af != a4 {
		goto B
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if 15 < uint32(H) {
		goto C
	}
	ag = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if base.F64_ge(o, base.F64_convert_i32_s(a5*(ag-H&3))) != 0 {
		e = ag
		goto b
	}
i:
	e = 0
b:
	av = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < av {
		goto r
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = aw
	if aw != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
r:
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e == 0 {
		goto D
	}
	bi = m.G24
	if n != bi {
		goto E
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= ax {
		j = b
		k = b
		goto c
	}
	aI = ax
	goto n
F:
	a1 = m.Env.PyObject_GetAttr(m, g, aa)
	a = m.M
	d = a1
	goto o
G:
	if l == 0 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ac {
		goto d
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = ad
	if ad != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = V + 1
H:
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = W
	aT = m.G1
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+uint32(_consts[224])))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b
	g = m.Env.PyObject_VectorcallMethod(m, aU, c+64, int32(-2147483647), W)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto s
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
s:
	Z = 38
	if g == 0 {
		f = Z
		goto a
	}
	aV = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[225])))
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aW)+72))
	if ab == 0 {
		goto F
	}
	aX = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, g, aa)
	a = m.M
	d = aX
	goto o
l:
	if l2 != 1 {
		goto z
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < U {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = U + 1
I:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = x
	b = x
	goto j
m:
	aO = m.G1
	aP = Fn11049(m, l3, l1+l2<<2, c+64, c+60, l2, F, aO+43119)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aP < 0 {
		goto G
	}
	if l2 != 0 {
		b = l
		goto j
	}
	if l != 0 {
		b = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = w + 43119
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = w + 122704
	aQ = m.G10
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = m.Env.PyErr_Format(m, aR, w+122245, c+32)
	a = m.M
	goto d
y:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < T {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = T + 1
J:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = G
	goto m
t:
	m.Env.X_Py_Dealloc(m, aE)
	a = m.M
	f = aF
	goto a
u:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < aC {
		f = E
		goto a
	}
	aD = aC + -1
	*(*int32)(unsafe.Add(a, uint32(D))) = aD
	if aD != 0 {
		f = E
		goto a
	}
	aE = D
	aF = E
	goto t
v:
	D = d
	E = 38
	goto u
g:
	e = int32(uint32(C^-1) >> 31)
	goto b
k:
	if t != 0 {
		goto K
	}
	e = 1
	goto b
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	t = bg - bh
	goto k
A:
	if 1073741823 < z {
		f = Z
		goto a
	}
	as = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	at = 38
	if as != 0 {
		f = at
		goto a
	}
	aE = g
	aF = at
	goto t
h:
	if s < 0 {
		goto v
	}
	e = s
	goto b
q:
	be = m.Env.PyObject_RichCompare(m, d, h, int32(5))
	a = m.M
	bf = Fn11055(m, be)
	a = m.M
	s = bf
	goto h
B:
	bb = m.G24
	if af != bb {
		goto q
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if q != I {
		goto M
	}
	r = int32(uint32(q) >> 3)
N:
	if r == 0 {
		e = A
		goto b
	}
	if r == 1 {
		goto L
	}
	aq = r<<2 + 8
	K = r
	L = d + aq
	N = h + aq
O:
	bc = *(*int32)(unsafe.Add(a, uint32(L)))
	bd = *(*int32)(unsafe.Add(a, uint32(N)))
	O = bc - bd
	if uint32(K) < 2 {
		t = O
		goto k
	}
	ar = -4
	if O == 0 {
		K = K + -1
		L = L + ar
		N = N + ar
		goto O
	}
	t = O
	goto k
C:
	if uint64(base.I64_reinterpret_f64(o)<<1) < 18437736874454810624 {
		goto P
	}
	if base.F64_ge(o, float64(0)) == 0 {
		goto i
	}
	e = A
	goto b
P:
	ah = H & 3
	if base.F64_ge(o, float64(0)) == 0 {
		goto Q
	}
	ai = 1
	if uint32(ai) < uint32(ah) {
		e = ai
		goto b
	}
	if base.F64_lt(o, float64(1.073741824e+09)) != 0 {
		goto i
	}
R:
	i = m.Env.PyObject_RichCompare(m, d, h, int32(5))
	a = m.M
	if i == 0 {
		goto v
	}
	a6 = m.G22
	if i == a6 {
		goto w
	}
	a7 = m.G21
	if i == a7 {
		goto w
	}
	a8 = m.G5
	if i != a8 {
		goto S
	}
w:
	a9 = m.G22
	B = base.B2i32(i == a9)
T:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aj {
		s = B
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = ak
	if ak != 0 {
		s = B
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
	s = B
	goto h
Q:
	if ah == 0 {
		goto i
	}
	if base.F64_gt(o, float64(-1.073741824e+09)) != 0 {
		e = A
		goto b
	}
	goto R
S:
	ba = m.Env.PyObject_IsTrue(m, i)
	a = m.M
	B = ba
	goto T
M:
	al = 3
	J = q & al
	am = I & al
	if !(uint32(J) <= uint32(am)) {
		C = -1
		goto g
	}
	if !(uint32(am) <= uint32(J)) {
		C = 1
		goto g
	}
	an = 3
	ao = int32(uint32(q) >> (uint(an) % 32))
	ap = (ao - int32(uint32(I)>>(uint(an)%32))) * (1 - J)
	if ap != 0 {
		C = ap
		goto g
	}
	r = ao
	goto N
K:
	if q&2 != 0 {
		goto U
	}
	au = t
V:
	C = au
	goto g
U:
	au = 0 - t
	goto V
D:
	bj = m.G25
	if n != bj {
		goto W
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)))
	if az < 1073741824 {
		aI = az
		goto n
	}
	j = b
	k = b
	goto c
E:
	ay = m.Env.PyNumber_Long(m, b)
	a = m.M
	if ay != 0 {
		j = ay
		k = b
		goto c
	}
	f = 39
	goto a
W:
	bk = m.G24
	if n != bk {
		goto X
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(aA) {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = base.F64_convert_i32_s(bl * (1 - aA&3))
x:
	bx = m.Env.PyFloat_FromDouble(m, R)
	a = m.M
	u = bx
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = u
	if u != 0 {
		goto aa
	}
	f = 41
	goto a
e:
	if base.F64_ne(p, float64(-1)) != 0 {
		R = p
		goto x
	}
	bw = m.Env.PyErr_Occurred(m)
	a = m.M
	if bw == 0 {
		R = float64(-1)
		goto x
	}
	f = 41
	goto a
Y:
	bG = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	p = bG
	goto e
X:
	bm = m.G26
	if n != bm {
		goto ab
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if bn&64 == 0 {
		goto ac
	}
	bo = m.Env.PyUnicode_AsUTF8AndSize(m, b, c+64)
	a = m.M
	bp = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bC = Fn11056(m, b, bo, bp)
	a = m.M
	p = bC
	goto e
ab:
	bq = m.G30
	if n != bq {
		goto ad
	}
	br = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bE = Fn11056(m, b, b+16, br)
	a = m.M
	p = bE
	goto e
ac:
	bD = Fn11057(m, b)
	a = m.M
	p = bD
	goto e
ad:
	bs = m.G31
	if n == bs {
		bt = *(*int32)(unsafe.Add(a, uint32(b)+20))
		bu = *(*int32)(unsafe.Add(a, uint32(b)+8))
		bF = Fn11056(m, b, bt, bu)
		a = m.M
		p = bF
		goto e
	}
	bv = m.Env.PyNumber_Float(m, b)
	a = m.M
	u = bv
	goto Z
aa:
	by = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bz = m.G25
	if by == bz {
		j = u
		k = b
		goto c
	}
	bA = Fn11058(m, c+76)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if 0 <= bA {
		j = P
		k = b
		goto c
	}
	aB = 41
	if P == 0 {
		f = aB
		goto a
	}
	D = P
	E = aB
	goto u
}
func Fn11287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(d))) = T + 115234
	bm = m.G41
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, T+8717, d)
	a = m.M
a:
	S = 0
	b1 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if b1 == S {
		i = S
		goto b
	}
	bi = m.G1
	Fn11292(m)
	a = m.M
	Fn11121(m, bi+35496, 210, bi+2982)
	a = m.M
	i = S
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn11132(m, l0)
	a = m.M
	bj = i
B:
	m.G0 = d + 16
	return bj
C:
	U = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bp = m.G28
	if U == bp {
		goto D
	}
	bq = m.G29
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
	bt = m.G28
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
	by = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[226])))
	K = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[227])))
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
	bD = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[226])))
	L = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[228])))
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
	bJ = m.G27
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
	h = Fn11107(m, t, aC, aB, aD)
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
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[226])))
	P = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[229])))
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
	bR = m.G27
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
	e = Fn11107(m, v, aR, aQ, aS)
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
	bS = m.G22
	if e == bS {
		goto u
	}
	bT = m.G21
	if e == bT {
		goto u
	}
	bU = m.G5
	if e != bU {
		goto S
	}
u:
	bV = m.G22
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
	bW = m.G22
	a6 = *(*int32)(unsafe.Add(a, uint32(bW)))
	if 1073741823 < a6 {
		goto U
	}
	bX = m.G22
	*(*int32)(unsafe.Add(a, uint32(bX))) = a6 + 1
U:
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	bY = m.G22
	if 1073741823 < a7 {
		i = bY
		goto b
	}
	a8 = a7 + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = a8
	bZ = m.G22
	if a8 != 0 {
		i = bZ
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	b0 = m.G22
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
	ai = m.G21
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 1073741823 < aj {
		i = ai
		goto b
	}
	ak = m.G21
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
	bv = m.G18
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = Fn11145(m, af, bw)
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
	bA = m.G13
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
	as = Fn11124(m, K)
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
	bF = m.G13
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = m.Env.PyErr_GivenExceptionMatches(m, av, bG)
	a = m.M
	if bH == 0 {
		goto x
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	aw = Fn11124(m, L)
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
	bN = m.G13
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
	aL = Fn11124(m, P)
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
func Fn11339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, aU, b, e, aV, B, C, J, aW, aX, l, w, aY, aZ, a0, x int32
	var K, f, L, a1, D, a2, q, N, y, a3, a4, a5, O, P, Q, a6 int32
	var a7, a8, R, c, a9, S, ba, T, bb, bc, d, E, U, r, bd, be int32
	var h, V, F, W, X, Y, Z, bf, aa, bg, ab, bh, bi, g, bj, ac int32
	var bk, ad, bl, bm, n, ae, af, o, bn, G, ag, bo, bp, ah, bq, br int32
	var H, I, ai, aj, ak, al, s, p, am, an, ao, z, ap, aq, ar, as int32
	var at, au, av, aw, ax, ay, az, aA, aB, aC, aD, i, j, k, aE, aF int32
	var aG, aH, aI, aJ, aK, aL, aM, t, A, aN, aO, aP, aQ, aR, aS, aT int32
	var u int32
	var bs int64
	_, _ = a0, a5
	v = 0
	aU = m.G0
	b = aU - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	e = m.Env.PyDict_New(m)
	a = m.M
	if e == v {
		u = v
		goto c
	}
	aV = m.G1
	bs = *(*int64)(unsafe.Add(a, uint32(aV)+uint32(_consts[230])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bs
	if l3 == 0 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if B < 0 {
		goto b
	}
	if B == 0 {
		goto m
	}
	switch l2 {
	case 0:
		goto n
	case 1:
		goto x
	default:
	}
y:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 94990
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 122704
	a3 = m.G10
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	a5 = m.Env.PyErr_Format(m, a4, y+122245, b)
	a = m.M
b:
	aR = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aR {
		goto o
	}
	aS = aR + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aS
	if aS != 0 {
		goto o
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
o:
	aT = m.G1
	Fn11121(m, aT+94963, 824, aT+2982)
	a = m.M
	u = v
c:
	m.G0 = b + 96
	return u
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if A == 0 {
		goto f
	}
	aN = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < aN {
		goto f
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = aO
	if aO != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
f:
	aP = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < aP {
		u = t
		goto c
	}
	aQ = aP + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aQ
	if aQ != 0 {
		u = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	u = t
	goto c
a:
	aM = m.G1
	Fn11121(m, aM+94963, 830, aM+2982)
	a = m.M
	t = 0
	goto e
g:
	a9 = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[232])))
	ba = *(*int32)(unsafe.Add(a, uint32(f)+4))
	T = *(*int32)(unsafe.Add(a, uint32(ba)+72))
	if T == 0 {
		goto z
	}
	bb = m.T0[T].(func(*base.Module, int32, int32) int32)(m, f, S)
	a = m.M
	d = bb
A:
	if d != 0 {
		goto B
	}
	E = 0
	i = E
	j = E
	k = E
d:
	aE = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aE {
		goto p
	}
	aF = aE + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	if aF != 0 {
		goto p
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
p:
	if i == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		goto h
	}
	aH = aG + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
h:
	if j == 0 {
		goto i
	}
	aI = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aI {
		goto i
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aJ
	if aJ != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
i:
	if k == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < aK {
		goto a
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = aL
	if aL != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto a
C:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q == 0 {
		goto D
	}
	a6 = m.G13
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	a8 = m.Env.PyErr_GivenExceptionMatches(m, Q, a7)
	a = m.M
	if a8 == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
D:
	R = Fn11124(m, D)
	a = m.M
	if R == 0 {
		goto a
	}
	c = R
	goto g
E:
	if l == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	goto b
j:
	L = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[226])))
	D = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[231])))
	a2 = *(*int32)(unsafe.Add(a, uint32(D)+12))
	q = m.Env.X_PyDict_GetItem_KnownHash(m, a1, D, a2)
	a = m.M
	if q == 0 {
		goto C
	}
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		c = q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = N + 1
	c = q
	goto g
m:
	if l2 != 1 {
		goto y
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < K {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = K + 1
F:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = x
	f = x
	goto j
n:
	aW = m.G1
	aX = Fn11252(m, l3, l1+l2<<2, b+64, e, b+60, l2, B, aW+94990, 1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aX < 0 {
		goto E
	}
	if l2 != 0 {
		f = l
		goto j
	}
	if l != 0 {
		f = l
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 94990
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 122704
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, w+122245, b+32)
	a = m.M
	goto b
x:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < J {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = J + 1
G:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C
	goto n
z:
	bc = m.Env.PyObject_GetAttr(m, f, S)
	a = m.M
	d = bc
	goto A
B:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < U {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = U + 1
H:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = r
	bd = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[233])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	h = m.Env.PyObject_VectorcallMethod(m, be, b+64, int32(-2147483647), r)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < V {
		goto k
	}
	F = V + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		X = F
		goto I
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < W {
		goto k
	}
	X = W
I:
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Y
	if Y != 0 {
		goto k
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
k:
	if h == 0 {
		Z = 0
		i = Z
		j = Z
		k = r
		goto d
	}
	bf = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[234])))
	bg = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(bg)+72))
	if ab == 0 {
		goto J
	}
	bh = m.T0[ab].(func(*base.Module, int32, int32) int32)(m, f, aa)
	a = m.M
	g = bh
K:
	if g != 0 {
		goto L
	}
	i = h
	j = 0
	k = r
	goto d
J:
	bi = m.Env.PyObject_GetAttr(m, f, aa)
	a = m.M
	g = bi
	goto K
L:
	bj = m.G1
	ac = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[235])))
	bk = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(bk)+72))
	if ad == 0 {
		goto M
	}
	bl = m.T0[ad].(func(*base.Module, int32, int32) int32)(m, g, ac)
	a = m.M
	n = bl
N:
	if n != 0 {
		goto O
	}
	i = h
	j = 0
	k = g
	goto d
M:
	bm = m.Env.PyObject_GetAttr(m, g, ac)
	a = m.M
	n = bm
	goto N
O:
	ae = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ae {
		goto q
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = af
	if af != 0 {
		goto q
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
q:
	o = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if o == 0 {
		i = h
		j = n
		k = r
		goto d
	}
	bn = m.G11
	G = *(*int32)(unsafe.Add(a, uint32(bn)))
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ag {
		ah = G
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + 1
	bo = m.G11
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	ah = bp
P:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ah
	bq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = m.G27
	if bq == br {
		goto Q
	}
	s = c
	p = 0
	am = b + 64 | 4
	an = -2147483643
R:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = p
	ao = 0
	z = Fn11107(m, s, am, an, ao)
	a = m.M
	if p == ao {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < ap {
		goto l
	}
	aq = ap + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = aq
	if aq != 0 {
		goto l
	}
	m.Env.X_Py_Dealloc(m, p)
	a = m.M
l:
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		goto r
	}
	as = ar + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = as
	if as != 0 {
		goto r
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
r:
	at = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < at {
		goto s
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = au
	if au != 0 {
		goto s
	}
	m.Env.X_Py_Dealloc(m, n)
	a = m.M
s:
	av = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < av {
		goto t
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = aw
	if aw != 0 {
		goto t
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
t:
	ax = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ax {
		goto u
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ay
	if ay != 0 {
		goto u
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
u:
	if z == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < az {
		goto v
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = aA
	if aA != 0 {
		goto v
	}
	m.Env.X_Py_Dealloc(m, z)
	a = m.M
v:
	aB = m.G5
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		t = aB
		goto e
	}
	aD = m.G5
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC + 1
	t = aD
	goto e
Q:
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < ai {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = ai + 1
S:
	aj = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < aj {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = aj + 1
T:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ak {
		goto w
	}
	al = ak + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = al
	if al != 0 {
		goto w
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
w:
	s = H
	p = I
	am = b + 64
	an = 6
	goto R
}
