//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p114"
	"unsafe"
)

func Fn985(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+122245, b)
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
	Fn874(m, aW+70780, 256, aW+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+122245, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+50908)
	a = m.M
a:
	aE = m.G1
	Fn874(m, aE+70780, 262, aE+1234)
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
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+71123)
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
	aj = g + 6849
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6])))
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
func Fn990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+122245, b)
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
	Fn874(m, aW+70906, 319, aW+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 71123
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+122245, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+50908)
	a = m.M
a:
	aE = m.G1
	Fn874(m, aE+70906, 325, aE+1234)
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
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+71123)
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
	aj = g + 6849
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[6])))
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
func Fn1000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 67691
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+122245, b)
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
	Fn874(m, aW+67574, 477, aW+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 67691
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+122245, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+50908)
	a = m.M
a:
	aE = m.G1
	Fn874(m, aE+67574, 483, aE+1234)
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
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+67691)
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
	aj = g + 6849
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[7])))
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
func Fn1008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aZ
	bu = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[1])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bu
	bv = *(*int64)(unsafe.Add(a, uint32(y)+uint32(_consts[2])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 11134
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 27185
	bc = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto A
	}
	aj = g + 6388
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aj
	if l2 < 2 {
		goto C
	}
	ak = 4
D:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	bd = m.G10
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = m.Env.PyErr_Format(m, be, g+122245, b)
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
	Fn874(m, aW+11028, 594, aW+1234)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = t + 11134
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = t + 27185
	br = m.G10
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	bt = m.Env.PyErr_Format(m, bs, t+122245, b+32)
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
	m.Env.PyErr_SetString(m, bi, bg+50908)
	a = m.M
a:
	aE = m.G1
	Fn874(m, aE+11028, 600, aE+1234)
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
	a1 = Fn959(m, l3, l1+l2<<2, b+64, b+96, l2, z, a0+11134)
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
	aj = g + 6849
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
	r = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[3])))
	L = *(*int32)(unsafe.Add(a, uint32(r)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[4])))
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
	f = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[5])))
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[8])))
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
func Fn1150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bv
	bw = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[10])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 12441
	bj = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto A
	}
	an = f + 6388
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
	ap = f + 27185
F:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ap
	bk = m.G10
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_Format(m, bl, f+122245, b)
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
	Fn1097(m, au+12417, 87, au+4038)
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
	Fn1097(m, aY+12417, 104, aY+4038)
	a = m.M
	h = 0
	goto h
k:
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	br = m.G27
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
	c = Fn1092(m, j, aB, aC)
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
	e = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[13])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[14])))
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
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, av, bo)
	a = m.M
	if bp == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
M:
	aw = Fn1099(m, L)
	a = m.M
	if aw == 0 {
		goto a
	}
	d = aw
	goto k
d:
	al = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	bh = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[11])))
	L = *(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[12])))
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
	a7 = Fn1145(m, l3, l1+l2<<2, b+80, b+64, l2, B, a6+12441)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 12441
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, o+122245, b+32)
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
	an = f + 6849
	goto B
C:
	ao = 1
	goto D
E:
	ap = f + 122704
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
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bc
	bG = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[17])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49986
	bx = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 6388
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
	aD = j + 27185
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, j+122245, b)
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
	Fn1351(m, aK+49966, 610, aK+4081)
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
	Fn1351(m, aW+49966, 610, aW+4081)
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
	bD = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	bE = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[21])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[22])))
	bF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[23])))
	y = Fn1477(m, bD, bC+644, bE, c, aT, aT, bF)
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
	t = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[18])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[19])))
	if ay < 1 {
		goto t
	}
	bv = *(*int32)(unsafe.Add(a, uint32(t)+16))
	if bv != 44 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[19]))) = aA
	d = *(*int32)(unsafe.Add(a, uint32(az+908596+aA<<2)+1336))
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
	be = Fn1453(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bd+49986, J)
	a = m.M
	if be < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	bf = m.G21
	aa = *(*int32)(unsafe.Add(a, uint32(bf)))
	if 1073741823 < aa {
		goto L
	}
	bg = m.G21
	*(*int32)(unsafe.Add(a, uint32(bg))) = aa + 1
L:
	ab = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = ab
	K = ab
K:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if ac != 0 {
		L = ac
		goto M
	}
	bh = m.G22
	ad = *(*int32)(unsafe.Add(a, uint32(bh)))
	if 1073741823 < ad {
		goto N
	}
	bi = m.G22
	*(*int32)(unsafe.Add(a, uint32(bi))) = ad + 1
N:
	ae = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = ae
	L = ae
M:
	af = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if af != 0 {
		N = af
		goto O
	}
	bj = m.G22
	ag = *(*int32)(unsafe.Add(a, uint32(bj)))
	if 1073741823 < ag {
		goto P
	}
	bk = m.G22
	*(*int32)(unsafe.Add(a, uint32(bk))) = ag + 1
P:
	ah = m.G22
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 49986
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = o + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = o + 122704
	bm = m.G10
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_Format(m, bn, o+122245, b+32)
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
	bp = m.G21
	ar = *(*int32)(unsafe.Add(a, uint32(bp)))
	if 1073741823 < ar {
		goto W
	}
	bq = m.G21
	*(*int32)(unsafe.Add(a, uint32(bq))) = ar + 1
W:
	as = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = as
	S = as
V:
	if O != 0 {
		T = O
		goto X
	}
	br = m.G22
	at = *(*int32)(unsafe.Add(a, uint32(br)))
	if 1073741823 < at {
		goto Y
	}
	bs = m.G22
	*(*int32)(unsafe.Add(a, uint32(bs))) = at + 1
Y:
	au = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = au
	T = au
X:
	if Q != 0 {
		g = T
		h = S
		i = Q
		goto d
	}
	bt = m.G22
	av = *(*int32)(unsafe.Add(a, uint32(bt)))
	if 1073741823 < av {
		goto Z
	}
	bu = m.G22
	*(*int32)(unsafe.Add(a, uint32(bu))) = av + 1
Z:
	aw = m.G22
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
	aB = j + 6849
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 122704
	goto E
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, h, O, d, P, Q, R, i, S, j, k, T, U, V, W int32
	var l, n, X, o, p, Y, q, Z, r, aa, s, ab, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak, al, e, am, t, an, u, v, w, ao, x, y int32
	var ap, aq, z, ar, A, B, as, at, C, au, D, E, av, aw, F, G int32
	var ax, H, ay, I, az, J, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, b int32
	var aM, aN, K, f, aO, L, g, aP float64
	_, _ = ak, aJ
	N = m.G0
	c = N - 32
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G25
	if h != O {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = m.G25
	if d != P {
		goto j
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aN = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	Q = m.Env.PyFloat_FromDouble(m, base.F64_add(aM, aN))
	a = m.M
	b = Q
a:
	m.G0 = c + 32
	return b
i:
	al = m.G24
	if h != al {
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	am = m.G24
	if e != am {
		goto l
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(t) {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	u = an * (1 - t&3)
	if u != 0 {
		goto n
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v <= 1073741823 {
		goto o
	}
	b = l1
	goto a
j:
	R = m.G24
	if d != R {
		goto p
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(i) {
		goto q
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = S * (1 - i&3)
	if j != 0 {
		goto r
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto s
	}
	b = l0
	goto a
p:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if V&1 == 0 {
		goto d
	}
	W = m.G25
	l = *(*int32)(unsafe.Add(a, uint32(W)+48))
	if l == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
		goto d
	}
	X = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = X
	goto a
e:
	aO = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	U = m.Env.PyFloat_FromDouble(m, base.F64_add(f, aO))
	a = m.M
	b = U
	goto a
r:
	f = base.F64_convert_i32_s(j)
	goto e
q:
	K = m.Env.PyLong_AsDouble(m, l1)
	a = m.M
	if base.F64_ne(K, float64(-1)) != 0 {
		f = K
		goto e
	}
	T = m.Env.PyErr_Occurred(m)
	a = m.M
	if T == 0 {
		f = float64(-1)
		goto e
	}
	b = 0
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto b
	}
	Y = m.G32
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if Y != q {
		b = q
		goto a
	}
	Z = m.G32
	r = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1073741823 < r {
		goto b
	}
	aa = m.G32
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(aa))) = s
	if s != 0 {
		goto b
	}
	ab = m.G32
	m.Env.X_Py_Dealloc(m, ab)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto t
	}
	ac = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(ac)
t:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ae
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 28
	ai = m.G10
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	ak = m.Env.PyErr_Format(m, aj, ah+122549, c)
	a = m.M
	b = 0
	goto a
k:
	if l2 == 0 {
		goto u
	}
	aK = m.Env.PyNumber_InPlaceAdd(m, l0, l1)
	a = m.M
	b = aK
	goto a
f:
	F = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if F == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 0 {
		goto c
	}
	ax = m.G32
	H = m.T0[G].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if ax != H {
		b = H
		goto a
	}
	ay = m.G32
	I = *(*int32)(unsafe.Add(a, uint32(ay)))
	if 1073741823 < I {
		goto c
	}
	az = m.G32
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(az))) = J
	if J != 0 {
		goto c
	}
	aA = m.G32
	m.Env.X_Py_Dealloc(m, aA)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 43
	if l2 == 0 {
		goto v
	}
	aB = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+29)) = uint8(aB)
v:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aD
	aG = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 28
	aH = m.G10
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	aJ = m.Env.PyErr_Format(m, aI, aG+122549, c+16)
	a = m.M
	b = 0
	goto a
l:
	at = m.G25
	if e != at {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(C) {
		goto w
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = au * (1 - C&3)
	if D != 0 {
		goto x
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	if E <= 1073741823 {
		goto y
	}
	b = l1
	goto a
h:
	ar = m.G24
	A = *(*int32)(unsafe.Add(a, uint32(ar)+48))
	if A == 0 {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B == 0 {
		goto f
	}
	as = m.T0[B].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = as
	goto a
m:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if aq&1 == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z <= 1073741823 {
		goto z
	}
	b = l0
	goto a
n:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(w) {
		goto h
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	x = ao * (1 - w&3)
	if x != 0 {
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y <= 1073741823 {
		goto B
	}
	b = l0
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
	b = l1
	goto a
A:
	ap = m.Env.PyLong_FromSsize_t(m, x+u)
	a = m.M
	b = ap
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y + 1
	b = l0
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
	b = l0
	goto a
g:
	aP = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	aw = m.Env.PyFloat_FromDouble(m, base.F64_add(g, aP))
	a = m.M
	b = aw
	goto a
x:
	g = base.F64_convert_i32_s(D)
	goto g
w:
	L = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(L, float64(-1)) != 0 {
		g = L
		goto g
	}
	av = m.Env.PyErr_Occurred(m)
	a = m.M
	if av == 0 {
		g = float64(-1)
		goto g
	}
	b = 0
	goto a
y:
	*(*int32)(unsafe.Add(a, uint32(l1))) = E + 1
	b = l1
	goto a
u:
	aL = m.Env.PyNumber_Add(m, l0, l1)
	a = m.M
	b = aL
	goto a
}
func Fn2628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bc = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bc
	bQ = *(*int64)(unsafe.Add(a, uint32(ag)+uint32(_consts[25])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 57469
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A + 27185
	bf = m.G10
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_Format(m, bg, A+122245, b)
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
	Fn2452(m, a8+57460, 165, a8+2445)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K + 57469
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = K + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K + 27185
	bN = m.G10
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = m.Env.PyErr_Format(m, bO, K+122245, b+32)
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
	X = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[26])))
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	if 1073741823 < as {
		B = X
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
	bq = m.G1
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[26])))
	B = br
D:
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bs = m.G28
	if at == bs {
		goto E
	}
	bt = m.G29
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
	bw = m.G28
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
	aK = Fn2629(m, f, ar)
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
	Fn2452(m, aW+57460, F, aW+2445)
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
	bj = Fn2566(m, l3, ah, b+56, T, b+72, l2, z, bi+57469, T)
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
	be = Fn2566(m, l3, ah, b+56, Q, b+72, l2, z, bd+57469, Q)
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
	bB = m.G24
	bC = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[27])))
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
	by = m.G18
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = Fn2477(m, aD, bz)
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
	bI = m.G25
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
	bE = m.G24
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
func Fn2870(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a5 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a5
	bN = *(*int64)(unsafe.Add(a, uint32(Z)+uint32(_consts[29])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = y + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y + 27185
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, y+122245, b)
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
	Fn2709(m, a3+99081, 217, a3+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G + 99132
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = G + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G + 27185
	bK = m.G10
	bL = *(*int32)(unsafe.Add(a, uint32(bK)))
	bM = m.Env.PyErr_Format(m, bL, G+122245, b+32)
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
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[30])))
	T = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[31])))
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
	Fn2690(m, A)
	a = m.M
	Fn2690(m, C)
	a = m.M
	Fn2690(m, D)
	a = m.M
	Fn2690(m, B)
	a = m.M
	aT = m.G1
	Fn2709(m, aT+99081, E, aT+4148)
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
	bc = Fn2835(m, l3, aa, b+56, P, b+72, l2, x, bb+99132, P)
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
	a7 = Fn2835(m, l3, aa, b+56, L, b+72, l2, x, a6+99132, L)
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
	bk = m.G13
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	bm = m.Env.PyErr_GivenExceptionMatches(m, am, bl)
	a = m.M
	if bm == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
N:
	an = Fn2728(m, T)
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
	z = *(*int32)(unsafe.Add(a, uint32(bn)+uint32(_consts[32])))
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
	as = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[33])))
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
	au = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[33])))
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
	c = Fn2871(m, g, k)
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
	bw = m.G22
	if c == bw {
		goto u
	}
	bx = m.G21
	if c == bx {
		goto u
	}
	by = m.G5
	if c != by {
		goto V
	}
u:
	bz = m.G22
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
	aE = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[34])))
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
	aG = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[34])))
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
	bI = m.G21
	bJ = m.G22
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
func Fn2924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(a2)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y + 22293
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = y + 122704
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, y+122245, b+16)
	a = m.M
b:
	a0 = m.G1
	Fn2709(m, a0+22239, 470, a0+4148)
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
	Fn2709(m, aX+22239, 477, aX+4148)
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
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bf
	bg = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[37])))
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
	bh = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bh
	bi = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[38])))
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
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, bk+64768, b)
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
	X = *(*int32)(unsafe.Add(a, uint32(a8)+uint32(_consts[39])))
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
	a4 = Fn2835(m, l3, l1+l2<<2, b+72, H, b+68, l2, F, a3+22293, H)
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
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = w + 22293
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + 122704
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, w+122245, b+48)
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[40])))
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
	bq = m.G28
	if au == bq {
		goto M
	}
	br = m.G29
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
	bv = m.G28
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
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[36])))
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
	bx = m.G18
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = Fn2747(m, aF, by)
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
func Fn2959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bE = *(*int64)(unsafe.Add(a, uint32(a8)+uint32(_consts[35])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 46383
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C + 122704
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, C+122245, b)
	a = m.M
a:
	a6 = m.G1
	Fn2709(m, a6+46370, 836, a6+4148)
	a = m.M
	z = 0
c:
	m.G0 = b + 80
	return z
p:
	bk = m.G1
	aj = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[41])))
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
	bq = Fn2708(m, k, bp)
	a = m.M
	if bq != 0 {
		goto C
	}
	Fn2711(m, k, f, u, g)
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
	Fn2709(m, a3+46370, y, a3+4148)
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
	ba = Fn2835(m, l3, l1+l2<<2, b+56, O, b+52, l2, L, a9+46383, O)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = A + 46383
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = A + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = A + 122704
	bb = m.G10
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_Format(m, bc, A+122245, b+32)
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
	Fn2709(m, T+46370, 843, T+4148)
	a = m.M
	Fn2710(m, k, b+76, b+72, b+68)
	a = m.M
	E = 845
	br = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[42])))
	d = Fn2717(m, br)
	a = m.M
	if d != 0 {
		goto L
	}
	p = S
	q = 0
	r = E
j:
	H = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Fn2711(m, k, f, u, g)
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
	bt = m.G26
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
	bv = m.G27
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
	o = Fn2720(m, n, G, F, 0)
	a = m.M
	Fn2690(m, x)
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
	aD = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[41])))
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
	aJ = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[41])))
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
	Fn2711(m, k, f, u, g)
	a = m.M
	e = W
	goto b
}
func Fn2986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[45])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 52483
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = k + 6388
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
	aD = k + 27185
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, k+122245, b)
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
	Fn2709(m, aK+52470, 1081, aK+4148)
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
	Fn2709(m, aV+52470, 1081, aV+4148)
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
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[49])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[50])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	y = Fn2847(m, bC, bB+1417, bD, d, bE, bF, bG)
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
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[46])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[47])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 56 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[47]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+917572+aA<<2)+3788))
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
	bd = Fn2835(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+52483, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G22
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G22
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G22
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
	bi = m.G21
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G21
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G21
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+122245, b+32)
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
	bo = m.G22
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G22
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G22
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
	bs = m.G21
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G21
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G21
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
	aB = k + 6849
	goto A
B:
	aC = 1
	goto C
D:
	aD = k + 122704
	goto E
}
func Fn3015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aS = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = aS
	bv = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[54])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	aV = m.G10
	aW = *(*int32)(unsafe.Add(a, uint32(aV)))
	aX = m.Env.PyErr_Format(m, aW, u+122245, b)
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
	Fn2709(m, aQ+45300, 1395, aQ+4148)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 45313
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, C+122245, b+32)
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
	ae = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[39])))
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
	Fn2709(m, aB+45300, f, aB+4148)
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
	aZ = Fn2835(m, l3, T, b+64, K, b+56, l2, t, aY+45313, K)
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
	aU = Fn2835(m, l3, T, b+64, H, b+56, l2, t, aT+45313, H)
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
	Fn2709(m, aC+45300, 1401, aC+4148)
	a = m.M
	aD = 0
	p = aD
	q = aD
	goto n
D:
	a9 = m.G22
	if d == a9 {
		goto q
	}
	ba = m.G21
	if d == ba {
		goto q
	}
	bb = m.G5
	if d != bb {
		goto M
	}
q:
	bc = m.G22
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
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[55])))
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
	be = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[56])))
	bf = *(*int32)(unsafe.Add(a, uint32(w)+4))
	bg = m.G26
	if bf != bg {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = w
S:
	l = 1401
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[57])))
	n = Fn2919(m, b+76, bi)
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
	bj = m.G17
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	o = Fn2720(m, bk, b+68, -2147483647, x)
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
	Fn2757(m, o, k, k, k)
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
	ai = Fn2859(m, w, be)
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
	br = *(*int32)(unsafe.Add(a, uint32(bq)+uint32(_consts[58])))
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
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[55])))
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
func Fn3337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bb = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = bb
	bH = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(D)+uint32(_consts[61])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 52483
	bw = base.B2i32(l2 < 1)
	if l2 < 1 {
		goto z
	}
	aB = j + 6388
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
	aD = j + 27185
E:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aD
	bx = m.G10
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = m.Env.PyErr_Format(m, by, j+122245, b)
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
	Fn3186(m, aK+52437, 343, aK+2222)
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
	Fn3186(m, aV+52437, 343, aV+2222)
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
	bC = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[64])))
	bD = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[65])))
	bE = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[66])))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[67])))
	bG = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	y = Fn3292(m, bC, bB+1685, bD, d, bE, bF, bG)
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
	u = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[62])))
	U = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[63])))
	if ay < 1 {
		goto t
	}
	bu = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if bu != 52 {
		goto t
	}
	az = m.G1
	aA = ay + -1
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[63]))) = aA
	c = *(*int32)(unsafe.Add(a, uint32(az+922356+aA<<2)+1540))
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
	bd = Fn3269(m, l3, l1+l2<<2, b+64, J, b+96, l2, E, bc+52483, J)
	a = m.M
	if bd < J {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	if Z != 0 {
		K = Z
		goto K
	}
	be = m.G22
	aa = *(*int32)(unsafe.Add(a, uint32(be)))
	if 1073741823 < aa {
		goto L
	}
	bf = m.G22
	*(*int32)(unsafe.Add(a, uint32(bf))) = aa + 1
L:
	ab = m.G22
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
	bi = m.G21
	ag = *(*int32)(unsafe.Add(a, uint32(bi)))
	if 1073741823 < ag {
		goto P
	}
	bj = m.G21
	*(*int32)(unsafe.Add(a, uint32(bj))) = ag + 1
P:
	ah = m.G21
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = p + 52483
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p + 122704
	bl = m.G10
	bm = *(*int32)(unsafe.Add(a, uint32(bl)))
	bn = m.Env.PyErr_Format(m, bm, p+122245, b+32)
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
	bo = m.G22
	ar = *(*int32)(unsafe.Add(a, uint32(bo)))
	if 1073741823 < ar {
		goto W
	}
	bp = m.G22
	*(*int32)(unsafe.Add(a, uint32(bp))) = ar + 1
W:
	as = m.G22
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
	bs = m.G21
	av = *(*int32)(unsafe.Add(a, uint32(bs)))
	if 1073741823 < av {
		goto Z
	}
	bt = m.G21
	*(*int32)(unsafe.Add(a, uint32(bt))) = av + 1
Z:
	aw = m.G21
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
	aB = j + 6849
	goto A
B:
	aC = 1
	goto C
D:
	aD = j + 122704
	goto E
}
func Fn3600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bF = *(*int64)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 7353
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = u + 122704
	a8 = m.G10
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = m.Env.PyErr_Format(m, a9, u+122245, b+32)
	a = m.M
a:
	aW = m.G1
	Fn3370(m, aW+7335, 1402, aW+3301)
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
	Fn3370(m, aP+7335, N, aP+3301)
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
	Fn3370(m, aN+7335, q, aN+3301)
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
	bA = m.G28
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
	Fn3370(m, az+7335, 1403, az+3301)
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
	bg = m.G10
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	bi = m.Env.PyErr_Format(m, bh, bf+64768, b)
	a = m.M
	goto s
K:
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z == 0 {
		goto L
	}
	bb = m.G13
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	bd = m.Env.PyErr_GivenExceptionMatches(m, Z, bc)
	a = m.M
	if bd == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
L:
	aa = Fn3383(m, F)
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
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+uint32(_consts[70])))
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
	a6 = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[71])))
	F = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[72])))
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
	a0 = Fn3462(m, l3, l1+l2<<2, b+88, b+84, l2, D, aZ+7353)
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
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = s + 7353
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = s + 122704
	a1 = m.G10
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	a3 = m.Env.PyErr_Format(m, a2, s+122245, b+64)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[73])))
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
	ag = Fn3522(m, e, l)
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
	G = m.G21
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
	bl = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[71])))
	H = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[74])))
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
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, br+64768, b+16)
	a = m.M
	goto w
R:
	am = m.Env.PyErr_Occurred(m)
	a = m.M
	if am == 0 {
		goto U
	}
	bn = m.G13
	bo = *(*int32)(unsafe.Add(a, uint32(bn)))
	bp = m.Env.PyErr_GivenExceptionMatches(m, am, bo)
	a = m.M
	if bp == 0 {
		goto u
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	an = Fn3383(m, H)
	a = m.M
	if an == 0 {
		goto u
	}
	g = an
	goto A
T:
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+uint32(_consts[73])))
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
	at = Fn3522(m, e, n)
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
	I = m.G22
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
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+uint32(_consts[75])))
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
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b4 = *(*int64)(unsafe.Add(a, uint32(bg)+uint32(_consts[69])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = E + 52597
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = E + 122704
	bp = m.G10
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	br = m.Env.PyErr_Format(m, bq, E+122245, b)
	a = m.M
a:
	be = m.G1
	Fn3370(m, be+52579, 1649, be+3301)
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
	Fn3355(m, x)
	a = m.M
	Fn3355(m, w)
	a = m.M
	Fn3355(m, y)
	a = m.M
	Fn3355(m, A)
	a = m.M
	a5 = m.G1
	Fn3370(m, a5+52579, z, a5+3301)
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
	ab = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[76])))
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
	bi = Fn3462(m, l3, l1+l2<<2, b+56, b+52, l2, O, bh+52597)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 52597
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 122704
	bj = m.G10
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	bl = m.Env.PyErr_Format(m, bk, C+122245, b+32)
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
	an = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[76])))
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
	bu = m.G28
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
	bz = Fn3583(m, e)
	a = m.M
	d = bz
	goto n
O:
	by = Fn3582(m, e)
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
	ax = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[77])))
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
	bF = m.G28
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
	bK = Fn3583(m, f)
	a = m.M
	g = bK
	goto q
V:
	bJ = Fn3582(m, f)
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
	bQ = m.G29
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
	bT = m.Env.Py_EnterRecursiveCall(m, bS+12537)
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
	bZ = m.G28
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
	bW = m.G16
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	m.Env.PyErr_SetString(m, bX, bV+50997)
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
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[75])))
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
func Fn5322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bA = *(*int64)(unsafe.Add(a, uint32(aZ)+uint32(_consts[78])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 81907
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = z + 122704
	ba = m.G10
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_Format(m, bb, z+122245, b)
	a = m.M
b:
	aX = m.G1
	Fn4944(m, aX+81856, 1836, aX+3579)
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
	Fn4944(m, aS+81856, j, aS+3579)
	a = m.M
	v = 0
	goto k
e:
	bg = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(bg)+uint32(_consts[81])))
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
	bd = m.G13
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[79])))
	E = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[80])))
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
	a3 = Fn5146(m, l3, N, b+64, b+60, l2, x, a2+81907)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 81907
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 122704
	a5 = m.G10
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = m.Env.PyErr_Format(m, a6, y+122245, b+32)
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
	a1 = Fn5146(m, l3, N, b+64, b+60, l2, x, a0+81907)
	a = m.M
	if 0 <= a1 {
		goto f
	}
	goto j
o:
	T = Fn4947(m, E)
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
	bk = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[79])))
	F = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[80])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[82])))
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
	bu = m.G27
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
	h = Fn4931(m, t, al, am)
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
	bx = m.G27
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
	by = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = by
	bz = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[84])))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bz
	k = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[85])))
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
	bm = m.G13
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	bo = m.Env.PyErr_GivenExceptionMatches(m, aa, bn)
	a = m.M
	if bo == 0 {
		goto p
	}
	m.Env.PyErr_Clear(m)
	a = m.M
T:
	ab = Fn4947(m, F)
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
func Fn7508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	b0 = *(*int64)(unsafe.Add(a, uint32(aP)+uint32(_consts[86])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 122704
	aY = m.G10
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	a0 = m.Env.PyErr_Format(m, aZ, x+122245, b)
	a = m.M
a:
	aN = m.G1
	Fn7458(m, aN+96090, 94, aN+1523)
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
	Fn7438(m, q)
	a = m.M
	Fn7438(m, n)
	a = m.M
	Fn7438(m, o)
	a = m.M
	Fn7438(m, p)
	a = m.M
	aK = m.G1
	Fn7458(m, aK+96090, r, aK+1523)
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
	ae = *(*int32)(unsafe.Add(a, uint32(aV)+uint32(_consts[87])))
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
	aR = Fn7503(m, l3, l1+l2<<2, b+64, b+60, l2, J, aQ+96386)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v + 96386
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = v + 122704
	aS = m.G10
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = m.Env.PyErr_Format(m, aT, v+122245, b+32)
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
	a9 = m.G26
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
	bm = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[90])))
	S = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[91])))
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
	br = m.G26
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
	av = *(*int32)(unsafe.Add(a, uint32(bE)+uint32(_consts[87])))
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
	z = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[88])))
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
	ba = m.G24
	if P != ba {
		goto S
	}
	bb = m.G24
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
	be = m.G25
	if P == be {
		bf = m.G25
		bg = *(*int32)(unsafe.Add(a, uint32(bf)+44))
		bh = m.T0[bg].(func(*base.Module, int32) int32)(m, c)
		a = m.M
		B = bh
		goto p
	}
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[89])))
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
	bo = m.G13
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	bq = m.Env.PyErr_GivenExceptionMatches(m, ap, bp)
	a = m.M
	if bq == 0 {
		goto q
	}
	m.Env.PyErr_Clear(m)
	a = m.M
U:
	aq = Fn7460(m, S)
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
	bs = m.G24
	if T != bs {
		goto V
	}
	bt = m.G24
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
	bw = m.G25
	if T == bw {
		bx = m.G25
		by = *(*int32)(unsafe.Add(a, uint32(bx)+44))
		bz = m.T0[by].(func(*base.Module, int32) int32)(m, e)
		a = m.M
		D = bz
		goto s
	}
	bA = m.G1
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[89])))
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
	bI = m.G26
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
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[92])))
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
	H = Fn7449(m, b+64, 4, bX+bY+bZ+32, aB<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aB)>>(uint(Z)%32))&aa|(aA<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aA)>>(uint(Z)%32))&aa)|(aC<<(uint(X)%32)>>(uint(Y)%32)+int32(uint32(aC)>>(uint(Z)%32))&aa))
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
	bJ = m.G24
	if V != bJ {
		goto Z
	}
	bK = m.G24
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
	bN = m.G25
	if V == bN {
		bO = m.G25
		bP = *(*int32)(unsafe.Add(a, uint32(bO)+44))
		bQ = m.T0[bP].(func(*base.Module, int32) int32)(m, f)
		a = m.M
		F = bQ
		goto w
	}
	bR = m.G1
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+uint32(_consts[89])))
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
func Fn7920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+122245, b)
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
	Fn7809(m, aZ+35869, 149, aZ+1441)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+122245, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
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
	Fn7809(m, aP+35869, t, aP+1441)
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
	a8 = Fn7913(m, l3, R, b+64, b+56, l2, w, a7+35916)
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
	a3 = Fn7913(m, l3, R, b+64, b+56, l2, w, a2+35916)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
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
	br = m.G27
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[98])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[98])))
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
func Fn7924(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+122245, b)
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
	Fn7809(m, aZ+35807, 249, aZ+1441)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+122245, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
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
	Fn7809(m, aP+35807, t, aP+1441)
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
	a8 = Fn7913(m, l3, R, b+64, b+56, l2, w, a7+35916)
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
	a3 = Fn7913(m, l3, R, b+64, b+56, l2, w, a2+35916)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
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
	br = m.G27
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[98])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[98])))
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
func Fn7926(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	a1 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = a1
	bx = *(*int64)(unsafe.Add(a, uint32(Q)+uint32(_consts[94])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	a4 = m.G10
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)))
	a6 = m.Env.PyErr_Format(m, a5, x+122245, b)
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
	Fn7809(m, aZ+35746, 324, aZ+1441)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 35916
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	bu = m.G10
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	bw = m.Env.PyErr_Format(m, bv, C+122245, b+32)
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
	ac = *(*int32)(unsafe.Add(a, uint32(be)+uint32(_consts[95])))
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
	Fn7809(m, aP+35746, t, aP+1441)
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
	a8 = Fn7913(m, l3, R, b+64, b+56, l2, w, a7+35916)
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
	a3 = Fn7913(m, l3, R, b+64, b+56, l2, w, a2+35916)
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
	ae = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[96])))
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
	ah = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[97])))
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
	br = m.G27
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
	ap = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[98])))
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
	aq = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[98])))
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
func Fn7972(m *base.Module) int32 {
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
	aD = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aE
	s = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[101]))) = s
	if s == 0 {
		goto a
	}
	t = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aF
	u = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[103]))) = u
	if u == 0 {
		goto a
	}
	aG = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aG
	v = m.G1
	aH = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aH
	w = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[105]))) = w
	if w == 0 {
		goto a
	}
	i = m.G1
	aI = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	x = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[108]))) = x
	if x == 0 {
		goto a
	}
	j = m.G1
	aK = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[109])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[107])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aL
	y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))) = y
	if y == 0 {
		goto a
	}
	z = m.G1
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aM
	A = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[112]))) = A
	if A == 0 {
		goto a
	}
	e = m.G1
	aN = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aQ
	B = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117]))) = B
	if B == 0 {
		goto a
	}
	c = m.G1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aW
	C = m.Env.PyTuple_FromArray(m, b, int32(6))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = C
	if C == 0 {
		goto a
	}
	aX = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aX
	D = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aY
	E = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[121]))) = E
	if E == 0 {
		goto a
	}
	F = m.G1
	aZ = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = aZ
	G = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[123]))) = G
	if G == 0 {
		goto a
	}
	a0 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a0
	H = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a1
	I = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[125]))) = I
	if I == 0 {
		goto a
	}
	a2 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a2
	J = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a3
	K = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[127]))) = K
	if K == 0 {
		goto a
	}
	a4 = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a4
	L = m.G1
	a5 = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a5
	N = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[129]))) = N
	if N == 0 {
		goto a
	}
	a6 = m.G21
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a6
	O = m.G1
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a7
	P = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[131]))) = P
	if P == 0 {
		goto a
	}
	a8 = m.G22
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = a8
	Q = m.G1
	a9 = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = a9
	R = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[133]))) = R
	if R == 0 {
		goto a
	}
	k = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba
	bM = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[135])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bM
	S = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[136]))) = S
	if S == 0 {
		goto a
	}
	T = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bb
	U = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[137]))) = U
	if U == 0 {
		goto a
	}
	bc = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bc
	V = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bd
	W = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[139]))) = W
	if W == 0 {
		goto a
	}
	l = m.G1
	be = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bf
	X = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[142]))) = X
	if X == 0 {
		goto a
	}
	n = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bh
	Y = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[144]))) = Y
	if Y == 0 {
		goto a
	}
	o = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[146])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bj
	Z = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147]))) = Z
	if Z == 0 {
		goto a
	}
	p = m.G1
	bk = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bk
	bl = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bl
	aa = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[150]))) = aa
	if aa == 0 {
		goto a
	}
	ab = m.G1
	bm = *(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bm
	ac = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ab)+uint32(_consts[152]))) = ac
	if ac == 0 {
		goto a
	}
	ad = m.G1
	bN = *(*int64)(unsafe.Add(a, uint32(ad)+uint32(_consts[153])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	ae = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[154]))) = ae
	if ae == 0 {
		goto a
	}
	af = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[155])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bn
	ag = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[156]))) = ag
	if ag == 0 {
		goto a
	}
	q = m.G1
	bo = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bo
	bp = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bp
	ah = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[158]))) = ah
	if ah == 0 {
		goto a
	}
	f = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bs
	ai = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = ai
	if ai == 0 {
		goto a
	}
	aj = m.G1
	bt = *(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bt
	ak = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(aj)+uint32(_consts[162]))) = ak
	if ak == 0 {
		goto a
	}
	al = m.G1
	bO = *(*int64)(unsafe.Add(a, uint32(al)+uint32(_consts[163])))
	*(*int64)(unsafe.Add(a, uint32(b))) = bO
	am = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(al)+uint32(_consts[164]))) = am
	if am == 0 {
		goto a
	}
	r = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[166])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bv
	an = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[167]))) = an
	if an == 0 {
		goto a
	}
	g = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[168])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bw
	bx = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bx
	by = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[170])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = by
	ao = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[171]))) = ao
	if ao == 0 {
		goto a
	}
	ap = m.G1
	bz = *(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[172])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bz
	aq = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ap)+uint32(_consts[173]))) = aq
	if aq == 0 {
		goto a
	}
	d = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[174])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA
	bB = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[175])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[176])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[177])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = bE
	ar = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179]))) = ar
	if ar == 0 {
		goto a
	}
	as = m.G1
	bF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[180])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bF
	at = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[181]))) = at
	if at == 0 {
		goto a
	}
	au = m.G1
	bG = *(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[165])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bG
	av = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(au)+uint32(_consts[182]))) = av
	if av == 0 {
		goto a
	}
	bH = m.G5
	*(*int32)(unsafe.Add(a, uint32(b))) = bH
	bI = m.G1
	aw = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(bI)+uint32(_consts[183]))) = aw
	if aw == 0 {
		goto a
	}
	ax = m.G1
	bJ = *(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[184])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bJ
	ay = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(ax)+uint32(_consts[185]))) = ay
	if ay == 0 {
		goto a
	}
	bK = m.G47
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bK
	az = m.G1
	bL = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[186])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bL
	aA = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[187]))) = aA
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
func Fn8222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(X)+uint32(_consts[189])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 79781
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x + 27185
	aO = m.G10
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = m.Env.PyErr_Format(m, aP, x+122245, b)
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
	Fn8000(m, aK+79741, 899, aK+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = B + 79781
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = B + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = B + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, B+122245, b+32)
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
	ai = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[140])))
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
	p = *(*int32)(unsafe.Add(a, uint32(a3)+uint32(_consts[166])))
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
	r = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[190])))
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
	Fn8000(m, aw+79741, f, aw+3548)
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
	aS = Fn8137(m, l3, Y, b+64, b+80, l2, w, aR+79781)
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
	aN = Fn8137(m, l3, Y, b+64, b+80, l2, w, aM+79781)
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
	a6 = m.G25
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
	a8 = m.G26
	if R != a8 {
		goto h
	}
	if c != p {
		goto V
	}
	q = 1
	goto i
W:
	a9 = m.G22
	if d == a9 {
		goto v
	}
	ba = m.G21
	if d == ba {
		goto v
	}
	bb = m.G5
	if d != bb {
		goto Y
	}
v:
	bc = m.G22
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
	bm = m.G22
	if e == bm {
		goto y
	}
	bn = m.G21
	if e == bn {
		goto y
	}
	bo = m.G5
	if e != bo {
		goto ab
	}
y:
	bp = m.G22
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
	bi = m.G25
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
	bk = m.G26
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
	br = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[128])))
	bs = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[178])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[128])))
	bv = *(*int32)(unsafe.Add(a, uint32(at)+uint32(_consts[174])))
	bw = m.Env.PyDict_SetItem(m, n, bu, bv)
	a = m.M
	if bw < 0 {
		g = n
		h = as
		goto c
	}
	bx = m.G1
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[191])))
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
func Fn8253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aW = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aW
	bv = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 82548
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r + 27185
	aZ = m.G10
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = m.Env.PyErr_Format(m, a0, r+122245, b)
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
	Fn8000(m, aU+82508, 1392, aU+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 82548
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bs = m.G10
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	bu = m.Env.PyErr_Format(m, bt, w+122245, b+32)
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
	a9 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[128])))
	ba = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[176])))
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
	bc = m.G9
	bd = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[194])))
	if aa == bc {
		goto F
	}
	be = m.G33
	if aa != be {
		goto G
	}
F:
	bf = Fn8158(m, G, ab)
	a = m.M
	n = bf
H:
	if n == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n
	bh = m.G1
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[195])))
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
	bj = m.G22
	if f == bj {
		goto p
	}
	bk = m.G21
	if f == bk {
		goto p
	}
	bl = m.G5
	if f != bl {
		goto J
	}
p:
	bm = m.G22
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
	a3 = Fn8137(m, l3, O, b+56, b+72, l2, q, a2+82548)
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
	aY = Fn8137(m, l3, O, b+56, b+72, l2, q, aX+82548)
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
	Fn8000(m, aL+82508, 1401, aL+3548)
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
	Fn8000(m, aF+82508, h, aF+3548)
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
	bq = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[196])))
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
func Fn8265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aO = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[192])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aO
	by = *(*int64)(unsafe.Add(a, uint32(K)+uint32(_consts[193])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = t + 74844
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t + 27185
	aR = m.G10
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = m.Env.PyErr_Format(m, aS, t+122245, b)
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
	Fn8000(m, aM+74804, 1570, aM+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y + 74844
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = y + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = y + 27185
	bv = m.G10
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = m.Env.PyErr_Format(m, bw, y+122245, b+32)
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
	W = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[197])))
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
	Fn8000(m, Y+74804, 1581, Y+3548)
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
	aV = Fn8137(m, l3, L, b+56, b+72, l2, s, aU+74844)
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
	aQ = Fn8137(m, l3, L, b+56, b+72, l2, s, aP+74844)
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
	Z = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[131])))
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(a6)+64))
	if aa == 0 {
		goto N
	}
	a7 = m.G1
	a8 = m.Env.Py_EnterRecursiveCall(m, a7+12537)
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
	bb = m.G16
	bc = *(*int32)(unsafe.Add(a, uint32(bb)))
	m.Env.PyErr_SetString(m, bc, ba+50997)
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
	Fn8000(m, al+74804, I, al+3548)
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
	Fn8000(m, aB+74804, l, aB+3548)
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
	bo = m.G9
	bp = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[198])))
	if as == bo {
		goto Q
	}
	bq = m.G33
	if as != bq {
		goto R
	}
Q:
	br = Fn8158(m, f, at)
	a = m.M
	k = br
S:
	if k == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = k
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[195])))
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
	bn = *(*int32)(unsafe.Add(a, uint32(bm)+uint32(_consts[195])))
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
	bd = m.G22
	if e == bd {
		goto w
	}
	be = m.G21
	if e == be {
		goto w
	}
	bf = m.G5
	if e != bf {
		goto V
	}
w:
	bg = m.G22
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
	bh = m.G9
	bi = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(bi)+uint32(_consts[199])))
	if ah == bh {
		goto Y
	}
	bj = m.G33
	if ah != bj {
		goto Z
	}
Y:
	bk = Fn8158(m, f, ai)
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
func Fn8314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[200])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bB = *(*int64)(unsafe.Add(a, uint32(S)+uint32(_consts[201])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = v + 14368
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 27185
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, v+122245, b)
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
	Fn8000(m, aW+14328, 2629, aW+3548)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = C + 14368
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = C + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = C + 27185
	by = m.G10
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	bA = m.Env.PyErr_Format(m, bz, C+122245, b+32)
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
	w = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[202])))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+76))
	N = *(*int32)(unsafe.Add(a, uint32(b)+72))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[203])))
	if ae < 1 {
		goto n
	}
	bd = *(*int32)(unsafe.Add(a, uint32(w)+16))
	if bd != 20 {
		goto n
	}
	af = m.G1
	ag = ae + -1
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[203]))) = ag
	j = *(*int32)(unsafe.Add(a, uint32(af+973380+ag<<2)+uint32(_consts[204])))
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
	bg = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[205])))
	O = *(*int32)(unsafe.Add(a, uint32(an)+uint32(_consts[206])))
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
	bm = m.G27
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
	ay = Fn7993(m, o, av, aw)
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
	Fn8000(m, aL+14328, f, aL+3548)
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
	a6 = Fn8137(m, l3, T, b+56, b+72, l2, u, a5+14368)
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
	a1 = Fn8137(m, l3, T, b+56, b+72, l2, u, a0+14368)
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
	bi = m.G13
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
	aq = Fn8003(m, O)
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
	bn = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[194])))
	bo = *(*int32)(unsafe.Add(a, uint32(aD)+uint32(_consts[207])))
	bp = m.Env.PyDict_SetItem(m, d, bn, bo)
	a = m.M
	if bp < 0 {
		goto j
	}
	aE = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[208])))
	br = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[209])))
	bs = m.Env.PyDict_SetItem(m, d, bq, br)
	a = m.M
	if bs < 0 {
		goto j
	}
	p = m.G1
	aF = 0
	bt = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[210])))
	bu = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[211])))
	bv = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[205])))
	bw = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[212])))
	y = Fn7994(m, p+853708, aF, bt, c, bu, bv, bw)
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
	z = Fn8315(m, y, bc)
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
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+122245, b)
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
	Fn8389(m, aS+90793, 162, aS+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+122245, b+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[215])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[216])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[217])))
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
	bi = m.G27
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
	d = Fn8382(m, o, ai, aj)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[218])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[219])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[219])))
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
	a1 = Fn8446(m, l3, O, b+56, b+72, l2, r, a0+92332)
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
	aW = Fn8446(m, l3, O, b+56, b+72, l2, r, aV+92332)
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
	Fn8389(m, aJ+90793, 163, aJ+1881)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn8392(m, H)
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
func Fn8512(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aU = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[213])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aU
	bw = *(*int64)(unsafe.Add(a, uint32(N)+uint32(_consts[214])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s + 27185
	aX = m.G10
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = m.Env.PyErr_Format(m, aY, s+122245, b)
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
	Fn8389(m, aS+90748, 392, aS+1881)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = x + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = x + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = x + 27185
	bt = m.G10
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	bv = m.Env.PyErr_Format(m, bu, x+122245, b+32)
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
	a8 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[215])))
	H = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[216])))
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
	ac = *(*int32)(unsafe.Add(a, uint32(bd)+uint32(_consts[217])))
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
	bi = m.G27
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
	d = Fn8382(m, o, ai, aj)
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
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+uint32(_consts[218])))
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
	av = *(*int32)(unsafe.Add(a, uint32(bl)+uint32(_consts[219])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bp)+uint32(_consts[219])))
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
	a1 = Fn8446(m, l3, O, b+56, b+72, l2, r, a0+92332)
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
	aW = Fn8446(m, l3, O, b+56, b+72, l2, r, aV+92332)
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
	Fn8389(m, aJ+90748, 393, aJ+1881)
	a = m.M
	l = 0
	goto s
A:
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa == 0 {
		goto W
	}
	ba = m.G13
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	bc = m.Env.PyErr_GivenExceptionMatches(m, aa, bb)
	a = m.M
	if bc == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
W:
	ab = Fn8392(m, H)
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
func Fn10407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	bD = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[220])))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[221])))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[222])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 27185
	bg = base.B2i32(l2 < 3)
	if l2 < 3 {
		goto z
	}
	an = i + 6388
A:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = an
	if l2 < 3 {
		goto B
	}
	ao = 5
C:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ao
	bh = m.G10
	bi = *(*int32)(unsafe.Add(a, uint32(bh)))
	bj = m.Env.PyErr_Format(m, bi, i+122245, b)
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
	Fn10279(m, a2+91626, 154, a2+1946)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = w + 92332
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = w + 6849
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = w + 27185
	bA = m.G10
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	bC = m.Env.PyErr_Format(m, bB, w+122245, b+32)
	a = m.M
	goto d
a:
	bk = m.G1
	ap = *(*int32)(unsafe.Add(a, uint32(bk)+uint32(_consts[224])))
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
	Fn10279(m, aH+91626, q, aH+1946)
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
	a6 = Fn10384(m, l3, l1+l2<<2, b+64, J, b+96, l2, D, a5+92332, J)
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
	l = *(*int32)(unsafe.Add(a, uint32(a9)+uint32(_consts[223])))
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
	p = *(*int32)(unsafe.Add(a, uint32(bf)+uint32(_consts[223])))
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
	an = i + 6849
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
	av = *(*int32)(unsafe.Add(a, uint32(bo)+uint32(_consts[225])))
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
	ay = *(*int32)(unsafe.Add(a, uint32(bs)+uint32(_consts[226])))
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
	aB = *(*int32)(unsafe.Add(a, uint32(bw)+uint32(_consts[227])))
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
func Fn10995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	aZ = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[228])))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aZ
	bE = *(*int64)(unsafe.Add(a, uint32(T)+uint32(_consts[229])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 51446
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 27185
	a2 = m.G10
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)))
	a4 = m.Env.PyErr_Format(m, a3, u+122245, b)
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
	Fn10771(m, aX+51427, 1252, aX+2309)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = z + 51446
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = z + 4357
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z + 27185
	bB = m.G10
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = m.Env.PyErr_Format(m, bC, z+122245, b+32)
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
	bd = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[230])))
	L = *(*int32)(unsafe.Add(a, uint32(ae)+uint32(_consts[231])))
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
	bj = m.G27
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
	c = Fn10758(m, l, am, an, ao)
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
	bk = m.G22
	if c == bk {
		goto p
	}
	bl = m.G21
	if c == bl {
		goto p
	}
	bm = m.G5
	if c != bm {
		goto H
	}
p:
	bn = m.G22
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
	bo = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[230])))
	P = *(*int32)(unsafe.Add(a, uint32(aw)+uint32(_consts[232])))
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
	bu = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[230])))
	S = *(*int32)(unsafe.Add(a, uint32(aE)+uint32(_consts[233])))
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
	bz = m.G22
	bA = m.G21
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
	a6 = Fn10889(m, l3, U, b+56, H, b+72, l2, t, a5+51446, H)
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
	a1 = Fn10889(m, l3, U, b+56, E, b+72, l2, t, a0+51446, E)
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
	Fn10771(m, aO+51427, 1253, aO+2309)
	a = m.M
	d = 0
	goto b
E:
	ag = m.Env.PyErr_Occurred(m)
	a = m.M
	if ag == 0 {
		goto X
	}
	bf = m.G13
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	bh = m.Env.PyErr_GivenExceptionMatches(m, ag, bg)
	a = m.M
	if bh == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
X:
	ah = Fn10774(m, L)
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
	aB = m.G21
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	if 1073741823 < aC {
		d = aB
		goto b
	}
	aD = m.G21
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
	bq = m.G13
	br = *(*int32)(unsafe.Add(a, uint32(bq)))
	bs = m.Env.PyErr_GivenExceptionMatches(m, ay, br)
	a = m.M
	if bs == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
aa:
	Q = Fn10774(m, P)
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
	bw = m.G13
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = m.Env.PyErr_GivenExceptionMatches(m, aG, bx)
	a = m.M
	if by == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
ab:
	aH = Fn10774(m, S)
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
